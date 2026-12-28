// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"slices"
	"strconv"
)

type nativeWhammySource struct {
	binaryVersion byte
	points        []BendPoint
	curve         gpifWhammy
}

func cloneCurvePoints(p []BendPoint) []BendPoint {
	out := make([]BendPoint, len(p))
	for i := range p {
		out[i] = cloneBendPoint(p[i])
	}
	return out
}

func (builder *gp8Builder) convertWhammy(beat *Beat) gp8WhammyConversion {
	bend := beat.Effect.TremoloBar
	if s := beat.whammySource; s != nil && bend != nil && sameBendPoints(s.points, bend.Points) {
		// The GP3 scalar dip is inactive in Guitar Pro 8. Edited
		// points use the regular GPIF curve conversion below.
		if s.binaryVersion == 3 {
			return gp8WhammyConversion{inactiveGP3: true}
		}
		if s.binaryVersion >= 4 {
			return legacyWhammyConversion(bend, builder.whammyStart)
		}
		curve := s.curve
		return gp8WhammyConversion{whammy: &curve}
	}
	return gp8ConvertWhammy(bend)
}

type gp8WhammyConversion struct {
	inactiveGP3 bool
	whammy      *gpifWhammy
	omitted     bool
	normalized  bool
}

func gp8PitchControls(bend *BendEffect) []BendPoint {
	// Point vibrato is reported separately. It must not consume a pitch
	// control or cause an otherwise representable bend to disappear.
	controls := slices.Clone(bend.Points)
	for i := range controls {
		controls[i].Vibrato = false
	}
	return simplifyNoteBendPoints(controls)
}

func gp8ConvertWhammy(bend *BendEffect) gp8WhammyConversion {
	if bend == nil {
		return gp8WhammyConversion{}
	}
	points := bend.Points
	controls := gp8PitchControls(bend)
	if len(controls) < 2 || len(controls) > 4 {
		return gp8WhammyConversion{omitted: len(controls) != 0}
	}
	origin := controls[0]
	destination := controls[len(controls)-1]
	middle1, middle2 := origin, destination
	switch len(controls) {
	case 4:
		middle1, middle2 = controls[1], controls[2]
	case 3:
		middle1, middle2 = controls[1], controls[1]
	case 2:
		middle1 = bendPointWithOffset((resolvedBendOffset(origin)+resolvedBendOffset(destination))/2, int8((int16(origin.Value)+int16(destination.Value))/2))
		middle2 = middle1
	}
	whammy := &gpifWhammy{
		OriginValue:       gp8WhammyValue(origin.Value),
		MiddleValue:       gp8WhammyValue(middle1.Value),
		DestinationValue:  gp8WhammyValue(destination.Value),
		OriginOffset:      gp8WhammyOffset(origin),
		MiddleOffset1:     gp8WhammyOffset(middle1),
		MiddleOffset2:     gp8WhammyOffset(middle2),
		DestinationOffset: gp8WhammyOffset(destination),
	}
	encoded := []BendPoint{cloneBendPoint(origin), cloneBendPoint(middle1), cloneBendPoint(middle2), cloneBendPoint(destination)}
	encoded[2].Value = middle1.Value

	return gp8WhammyConversion{
		whammy:     whammy,
		normalized: !sameBendPoints(simplifyCurvePoints(canonicalizeStandardWhammyPoints(encoded), true), simplifyCurvePoints(points, true)),
	}
}

func gp8WhammyOffset(point BendPoint) string {
	offset := resolvedBendOffset(point)
	text := strconv.FormatFloat(offset, 'f', 6, 64)
	value, _ := strconv.ParseFloat(text, 64)
	if value != offset {
		return strconv.FormatFloat(offset, 'f', -1, 64)
	}
	return text
}

func gp8WhammyValue(value int8) string {
	return strconv.FormatFloat(float64(value)*float64(GPBendSemitone), 'f', 6, 64)
}

type gp8BendConversion struct {
	properties []gpifProperty
	omitted    bool
	normalized bool
}

// GP3–5 can alternate between pitches many times in one note. Guitar Pro
// uses the first and last peak of an immediate rise as the middle
// controls, and the first arrival at the final pitch as the destination.
// These offsets describe roles, so the destination can precede a peak.
func legacyBendControls(points []BendPoint) []BendPoint {
	origin, end := points[0], points[len(points)-1]
	if resolvedBendOffset(origin) != 0 || resolvedBendOffset(end) != 100 {
		return nil
	}
	// A complex release on a tied continuation must start at the pitch
	// reached on the preceding beat. Report the discarded interior motion.
	if origin.Value != 0 {
		if origin.Value != end.Value {
			return []BendPoint{origin, end}
		}
		return nil
	}
	firstPeak, lastPeak, arrival := -1, -1, len(points)-1
	initialPeak := true
	for i := 1; i < len(points); i++ {
		p := points[i]
		if p.Value < 0 || resolvedBendOffset(p) <= resolvedBendOffset(points[i-1]) {
			return nil
		}
		if i < arrival && p.Value == end.Value {
			arrival = i
		}
		if p.Value == 0 {
			continue
		}
		if firstPeak < 0 {
			firstPeak = i
		}
		if p.Value > points[firstPeak].Value {
			initialPeak = false
		}
		if p.Value == points[firstPeak].Value {
			lastPeak = i
		}
	}
	if initialPeak && firstPeak >= 0 {
		return []BendPoint{origin, points[firstPeak], points[lastPeak], points[arrival]}
	}
	// If later rises exceed the initial one, retain the net change.
	if end.Value > 0 {
		return []BendPoint{origin, end}
	}
	return nil
}

func (builder *gp8Builder) convertBend(note *Note) gp8BendConversion {
	bend := note.Effect.Bend
	if bend == nil {
		return gp8BendConversion{}
	}
	points := gp8PitchControls(bend)
	// GPIF holds the origin up to its offset and the destination from
	// its offset onward. Reserve controls for the moving part of the curve.
	if len(points) >= 3 && !nonmonotonicBendControlRoles(points) {
		if points[0].Value == points[1].Value && points[1].Value != points[2].Value {
			points = points[1:]
		}
		if last := len(points) - 1; last >= 3 && points[last].Value == points[last-1].Value {
			start, turn, end := points[0].Value, points[last-2].Value, points[last].Value
			if turn > max(start, end) || turn < min(start, end) {
				points = points[:last]
			}
		}
	}
	if version := builder.song.Version.Number[0]; len(points) > 4 && version >= 3 && version <= 5 {
		if controls := legacyBendControls(bend.Points); controls != nil {
			points = controls
		}
	}
	if controls, midpoint := note.sourceBendControls(); controls != nil {
		return encodeBendControls(bend, controls[0], controls[1], controls[2], controls[3], midpoint, note.bendSource.native)
	}
	if len(points) < 2 || len(points) > 4 {
		return gp8BendConversion{omitted: len(points) != 0}
	}
	origin := points[0]
	destination := points[len(points)-1]
	var middle1, middle2 BendPoint
	switch len(points) {
	case 4:
		middle1, middle2 = points[1], points[2]
	case 3:
		middle1, middle2 = points[1], cloneBendPoint(points[1])
		if points[1].Value == points[2].Value {
			// A destination before the end denotes a bend followed by a hold.
			destination = cloneBendPoint(points[1])
		}
	default:
		// Round toward the origin so a one-step release does not look like
		// a hold that reaches its destination halfway through the note.
		height := int16(origin.Value) + (int16(destination.Value)-int16(origin.Value))/2
		middle1 = bendPointWithOffset((resolvedBendOffset(origin)+resolvedBendOffset(destination))/2, int8(height))
		middle2 = cloneBendPoint(middle1)
		if arrival, ok := bendArrival(bend.Points); ok {
			// In a native held bend the destination records the arrival,
			// and the second middle control records the end of the hold.
			middle1, middle2, destination = arrival, destination, arrival
		}
	}
	return encodeBendControls(bend, origin, middle1, middle2, destination, false, nil)
}

func encodeBendControls(bend *BendEffect, origin, middle1, middle2, destination BendPoint, midpoint bool, source *gpifBendProperties) gp8BendConversion {
	middleValue := gp8BendValue(middle1.Value)
	if midpoint {
		v := strconv.FormatFloat((float64(origin.Value)+float64(destination.Value))*float64(GPBendSemitone)/2, 'f', 6, 64)
		middleValue = &v
	}
	if source != nil {
		middleValue = source.sourceMiddle
	}
	originOffset := gp8BendOffset(origin)
	middleOffset1 := gp8BendOffset(middle1)
	middleOffset2 := gp8BendOffset(middle2)
	destinationOffset := gp8BendOffset(destination)
	enable := ""
	properties := []gpifProperty{
		{Name: "Bended", Enable: &enable},
		{Name: "BendDestinationOffset", Float: destinationOffset.text},
		{Name: "BendDestinationValue", Float: gp8BendValue(destination.Value)},
		{Name: "BendMiddleOffset1", Float: middleOffset1.text},
	}
	// A missing second offset does not mean an explicit repeat.
	if source == nil || source.hasMiddleOffset2 {
		properties = append(properties, gpifProperty{Name: "BendMiddleOffset2", Float: middleOffset2.text})
	}
	properties = append(properties, gpifProperty{Name: "BendMiddleValue", Float: middleValue}, gpifProperty{Name: "BendOriginOffset", Float: originOffset.text}, gpifProperty{Name: "BendOriginValue", Float: gp8BendValue(origin.Value)})
	if source != nil {
		return gp8BendConversion{properties: properties, normalized: source.interiorDip()}
	}
	encoded := gpifBendProperties{
		enabled:              true,
		originOffset:         originOffset.value,
		originValue:          origin.Value,
		middleOffset1:        middleOffset1.value,
		hasMiddleOffset1:     true,
		middleOffset2:        middleOffset2.value,
		hasMiddleOffset2:     true,
		middleValue:          middle1.Value,
		exactMiddleValue:     !midpoint || (int(origin.Value)+int(destination.Value))%2 == 0,
		destinationOffset:    destinationOffset.value,
		hasDestinationOffset: true,
		destinationValue:     destination.Value,
	}
	restored := encoded.effect()
	same := sameBendPoints(simplifyNoteBendPoints(restored.Points), simplifyNoteBendPoints(bend.Points))
	if _, held := bendArrival(bend.Points); held {
		same = sameBendPoints(restored.PlaybackPoints(), bend.PlaybackPoints())
	}
	return gp8BendConversion{
		properties: properties,
		normalized: encoded.interiorDip() || !same,
	}
}

type gp8BendOffsetEncoding struct {
	text  *string
	value float64
}

func gp8BendOffset(point BendPoint) gp8BendOffsetEncoding {
	text := strconv.FormatFloat(resolvedBendOffset(point), 'f', -1, 64)
	value, _ := strconv.ParseFloat(text, 64)
	return gp8BendOffsetEncoding{text: &text, value: value}
}

func gp8BendValue(value int8) *string {
	encoded := strconv.FormatFloat(float64(value)*float64(GPBendSemitone), 'f', 6, 64)
	return &encoded
}

func gp8NoteMIDI(track *Track, staffStrings []GuitarString, note *Note) int {
	midi := int(note.Value)
	if !track.PercussionTrack && note.String > 0 && int(note.String) <= len(staffStrings) {
		midi += int(staffStrings[int(note.String)-1].Value)
	}
	return midi
}

func gp8NoteValue(value uint16) (string, bool) {
	switch value {
	case 1:
		return "Whole", true
	case 2:
		return "Half", true
	case 4:
		return "Quarter", true
	case 8:
		return "Eighth", true
	case 16:
		return "16th", true
	case 32:
		return "32nd", true
	case 64:
		return "64th", true
	case 128:
		return "128th", true
	default:
		return "", false
	}
}

func gp8VelocityToDynamic(velocity int16) string {
	index := int((velocity-MinVelocity+VelocityIncrement/2)/VelocityIncrement) + 1
	switch min(8, max(1, index)) {
	case 1:
		return "PPP"
	case 2:
		return "PP"
	case 3:
		return "P"
	case 4:
		return "MP"
	case 5:
		return "MF"
	case 6:
		return "F"
	case 7:
		return "FF"
	default:
		return "FFF"
	}
}

func gp8ResolveNoteVibrato(effect NoteEffect) string {
	strength := effect.VibratoStrength
	if strength == NoteVibratoNone && effect.Vibrato {
		strength = NoteVibratoSlight
	}
	switch strength {
	case NoteVibratoSlight:
		return "Slight"
	case NoteVibratoWide:
		return "Wide"
	default:
		return ""
	}
}

func gp8ResolveNoteAccent(effect NoteEffect) (int, bool) {
	legacyFlags := 0
	if effect.HeavyAccentuatedNote {
		legacyFlags |= 0x04
	}
	if effect.AccentuatedNote {
		legacyFlags |= 0x08
	}
	if effect.Accent == NoteAccentNone {
		return legacyFlags, false
	}
	typedFlags := 0
	switch effect.Accent {
	case NoteAccentNormal:
		typedFlags = 0x08
	case NoteAccentHeavy:
		typedFlags = 0x04
	case NoteAccentTenuto:
		typedFlags = 0x10
	}
	return typedFlags, legacyFlags != 0 && legacyFlags != typedFlags
}

type gp8BeatDynamicConversion struct {
	marking                  string
	velocity                 int16
	authoredNormalized       bool
	noteVelocitiesNormalized bool
}

func gp8ConvertBeatDynamic(beat *Beat) gp8BeatDynamicConversion {
	source := beat.Dynamics
	if source == 0 && len(beat.Notes) > 0 {
		source = beat.Notes[0].Velocity
	}
	if source == 0 {
		return gp8BeatDynamicConversion{}
	}
	marking := gp8VelocityToDynamic(source)
	target := gpifDynamicToVelocity(marking)
	conversion := gp8BeatDynamicConversion{
		marking:            marking,
		velocity:           target,
		authoredNormalized: beat.Dynamics != 0 && beat.Dynamics != target,
	}
	conversion.noteVelocitiesNormalized = slices.ContainsFunc(beat.Notes, func(note Note) bool {
		return note.Velocity != conversion.velocity
	})
	return conversion
}

// Guitar Pro reduces GP4/5 tremolo-bar samples to a single excursion
// at mid-beat. The starting height carries over from the preceding beat.
// Keep the full source samples available for edits and strict export.
func legacyWhammyConversion(bend *BendEffect, start int8) gp8WhammyConversion {
	p := bend.Points
	if p[0].Value != 0 {
		start = p[0].Value
	}
	end := p[len(p)-1].Value
	peak := p[1].Value
	for _, pt := range p[2 : len(p)-1] {
		if int(pt.Value)*int(pt.Value) > int(peak)*int(peak) {
			peak = pt.Value
		}
	}
	reduced := &BendEffect{Points: []BendPoint{{Value: start}, {Position: 6, Value: peak}, {Position: 12, Value: end}}}
	out := gp8ConvertWhammy(reduced)
	out.normalized = out.normalized || !sameBendPoints(p, reduced.Points)
	return out
}
