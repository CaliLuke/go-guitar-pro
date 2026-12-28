// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

func gpifApplyBeatEffects(b *gpifBeat, beat *Beat) {
	if b.Timer != nil {
		beat.Timer = &BeatTimer{}
		if value, err := parseGPIFBeatTimer(*b.Timer); err == nil {
			beat.Timer.Milliseconds = value
		}
		// The source audit reports invalid values; permissive import keeps the request.
	}
	beat.DeadSlapped = b.DeadSlapped != nil
	beat.Effect.WahPedal = gpifWah(b.Wah)
	beat.Effect.rememberWah()
	beat.Slashed = b.Slashed != nil
	beat.Effect.Golpe = gpifGolpe(b.Golpe)
	if b.Lyrics != nil {
		beat.Lyrics = append([]string{}, b.Lyrics.Lines...)
	}
	if b.Legato != nil {
		beat.Legato = &BeatLegato{
			Origin:      b.Legato.Origin == "true",
			Destination: b.Legato.Destination == "true",
		}
	}

	if b.Whammy != nil {
		values := []struct {
			position string
			value    string
		}{
			{b.Whammy.OriginOffset, b.Whammy.OriginValue},
			{b.Whammy.MiddleOffset1, b.Whammy.MiddleValue},
			{b.Whammy.MiddleOffset2, b.Whammy.MiddleValue},
			{b.Whammy.DestinationOffset, b.Whammy.DestinationValue},
		}
		bend := &BendEffect{}
		for _, point := range values {
			position, positionValid := gpifParseBendNumber(point.position, true)
			value, valueValid := gpifParseBendNumber(point.value, false)
			if !positionValid || !valueValid {
				continue
			}
			bend.Points = append(bend.Points, importedBendPoint(position, int8(math.Round(value/float64(GPBendSemitone))), false))
		}
		if len(bend.Points) > 0 {
			complete := len(bend.Points) == 4
			bend.Points = canonicalizeImportedWhammyPoints(bend.Points)
			beat.Effect.TremoloBar = bend
			if complete {
				beat.whammySource = &nativeWhammySource{points: cloneCurvePoints(bend.Points), curve: *b.Whammy}
			}
		}
	} else if bend := gpifBeatWhammyProperties(b.Properties.Properties, beat); bend != nil {
		beat.Effect.TremoloBar = bend
	}

	// Arpeggio / brush stroke
	switch b.Arpeggio {
	case "Up":
		beat.Effect.Stroke.Kind = BeatStrokeKindArpeggio
		beat.Effect.Stroke.Direction = BeatStrokeDirectionUp
		beat.Effect.Stroke.Duration = NoteValue(DurationEighth)
	case "Down":
		beat.Effect.Stroke.Kind = BeatStrokeKindArpeggio
		beat.Effect.Stroke.Direction = BeatStrokeDirectionDown
		beat.Effect.Stroke.Duration = NoteValue(DurationEighth)
	}

	// Ottavia
	switch b.Ottavia {
	case "8va":
		beat.Octave = OctaveOttava
	case "8vb":
		beat.Octave = OctaveOttavaBassa
	case "15ma":
		beat.Octave = OctaveQuindicesima
	case "15mb":
		beat.Octave = OctaveQuindicesimaBassa
	}

	// Free text
	if b.FreeText != "" {
		beat.Text = b.FreeText
	}

	// Beat properties
	for _, p := range b.Properties.Properties {
		switch p.Name {
		case "BarreFret":
			if p.Fret != nil {
				if fret, err := NewFret(int64(*p.Fret)); err == nil {
					beat.BarreFret = &fret
				}
			}
		case "BarreString":
			if p.String != nil {
				switch *p.String {
				case 0:
					beat.BarreShape = BarreShapeFull
				case 1:
					beat.BarreShape = BarreShapeHalf
				}
			}
		case "Brush":
			if p.Direction != nil {
				switch *p.Direction {
				case "Up":
					beat.Effect.Stroke.Kind = BeatStrokeKindBrush
					beat.Effect.Stroke.Direction = BeatStrokeDirectionUp
					beat.Effect.Stroke.Duration = NoteValue(DurationEighth)
				case "Down":
					beat.Effect.Stroke.Kind = BeatStrokeKindBrush
					beat.Effect.Stroke.Direction = BeatStrokeDirectionDown
					beat.Effect.Stroke.Duration = NoteValue(DurationEighth)
				}
			}
		case "PickStroke":
			if p.Direction != nil {
				switch *p.Direction {
				case "Up":
					beat.Effect.PickStroke = BeatStrokeDirectionUp
				case "Down":
					beat.Effect.PickStroke = BeatStrokeDirectionDown
				}
			}
		case "Rasgueado":
			if p.Rasgueado != nil {
				beat.Effect.RasgueadoPattern = gpifRasgueado(*p.Rasgueado)
				beat.Effect.HasRasgueado = beat.Effect.RasgueadoPattern != RasgueadoNone
			}
		case "Slapped":
			if p.Enable != nil {
				beat.Effect.Slap = true
			}
		case "Popped":
			if p.Enable != nil {
				beat.Effect.Pop = true
			}
		case "VibratoWTremBar":
			if p.Strength != nil {
				switch *p.Strength {
				case "Slight":
					beat.Effect.setImportedVibrato(BeatVibratoSlight)
				case "Wide":
					beat.Effect.setImportedVibrato(BeatVibratoWide)
				}
			}
		}
	}
	beat.Effect.rememberRasgueado()
	beat.strokeTiming = readNativeStrokeTiming(b)
	if beat.Effect.Stroke.Kind != BeatStrokeKindNone {
		gpifApplyBrushDuration(b, &beat.Effect.Stroke)
		beat.Effect.Stroke.importedDuration = beat.Effect.Stroke.Duration
		beat.Effect.Stroke.hasImported = true
	}
}

func gpifGolpe(value string) GolpeType {
	switch value {
	case "Thumb":
		return GolpeTypeThumb
	case "Finger":
		return GolpeTypeFinger
	default:
		return GolpeTypeNone
	}
}

// gpifBeatWhammyProperties decodes the named-property representation used by
// GP6. Later GPIF revisions use the Whammy element handled above instead.
func gpifBeatWhammyProperties(properties []gpifProperty, beat *Beat) *BendEffect {
	enabled := false
	var originValue, destinationValue int8
	originOffset, destinationOffset := 0.0, 100.0
	var middleValue int8
	var middleOffset1, middleOffset2 float64
	var middleValueSet, middleOffset1Set, middleOffset2Set bool

	for _, property := range properties {
		switch property.Name {
		case "WhammyBar":
			enabled = true
		case "WhammyBarOriginValue":
			originValue = gpifBendValue(property.Float)
		case "WhammyBarOriginOffset":
			originOffset, _ = gpifBendOffset(property.Float)
		case "WhammyBarMiddleValue":
			middleValue = gpifBendValue(property.Float)
			middleValueSet = property.Float != nil
		case "WhammyBarMiddleOffset1":
			middleOffset1, middleOffset1Set = gpifBendOffset(property.Float)
		case "WhammyBarMiddleOffset2":
			middleOffset2, middleOffset2Set = gpifBendOffset(property.Float)
		case "WhammyBarDestinationValue":
			destinationValue = gpifBendValue(property.Float)
		case "WhammyBarDestinationOffset":
			destinationOffset, _ = gpifBendOffset(property.Float)
		}
	}
	if !enabled {
		return nil
	}

	points := []BendPoint{importedBendPoint(originOffset, originValue, false)}
	if middleOffset1Set && middleValueSet {
		points = append(points, importedBendPoint(middleOffset1, middleValue, false))
	}
	if middleOffset2Set && middleValueSet {
		points = append(points, importedBendPoint(middleOffset2, middleValue, false))
	}
	if !middleOffset1Set && !middleOffset2Set && middleValueSet {
		points = append(points, BendPoint{Position: uint8(BendEffectMaxPosition / 2), Value: middleValue})
	}
	points = append(points, importedBendPoint(destinationOffset, destinationValue, false))
	// GP6 can supply the offsets without a height. Its native importer
	// interpolates the height halfway between the two endpoint values.
	if beat != nil && !middleValueSet && middleOffset1Set && middleOffset2Set {
		c := gp8ConvertWhammy(&BendEffect{Points: points})
		if c.whammy != nil {
			c.whammy.MiddleOffset1 = gp8WhammyOffset(importedBendPoint(middleOffset1, 0, false))
			c.whammy.MiddleOffset2 = gp8WhammyOffset(importedBendPoint(middleOffset2, 0, false))
			c.whammy.MiddleValue = strconv.FormatFloat(float64(int(originValue)+int(destinationValue))*float64(GPBendSemitone)/2, 'f', 6, 64)
			beat.whammySource = &nativeWhammySource{curve: *c.whammy, points: cloneCurvePoints(points)}
		}
	}
	return &BendEffect{Points: canonicalizeImportedWhammyPoints(points)}
}

func gpifApplyTremoloPicking(value string, beat *Beat) {
	if value == "" {
		return
	}
	effect := TremoloPickingEffect{Duration: defaultDuration()}
	switch value {
	case "1/2":
		effect.Duration.Value = uint16(DurationEighth)
	case "1/4":
		effect.Duration.Value = uint16(DurationSixteenth)
	case "1/8":
		effect.Duration.Value = uint16(DurationThirtySecond)
	}
	beat.Effect.TremoloPicking = cloneTremoloPickingEffect(&effect)
	for noteIndex := range beat.Notes {
		noteEffect := effect
		beat.Notes[noteIndex].Effect.TremoloPicking = &noteEffect
	}
}

func gpifHairpin(value string) Hairpin {
	switch value {
	case "Crescendo":
		return HairpinCrescendo
	case "Decrescendo", "Diminuendo":
		return HairpinDiminuendo
	default:
		return HairpinNone
	}
}

// gpifDynamicToVelocity converts a GPIF dynamic string to a velocity value.
func gpifDynamicToVelocity(dynamic string) int16 {
	switch dynamic {
	case "PPP":
		return MinVelocity
	case "PP":
		return MinVelocity + VelocityIncrement
	case "P":
		return MinVelocity + VelocityIncrement*2
	case "MP":
		return MinVelocity + VelocityIncrement*3
	case "MF":
		return MinVelocity + VelocityIncrement*4
	case "F":
		return MinVelocity + VelocityIncrement*5
	case "FF":
		return MinVelocity + VelocityIncrement*6
	case "FFF":
		return MinVelocity + VelocityIncrement*7
	default:
		return DefaultVelocity
	}
}

func splitIDs(s string) []string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return strings.Fields(s)
}

func gpifRhythmToDuration(r *gpifRhythm) (Duration, error) {
	d := defaultDuration()
	switch r.NoteValue {
	case "Whole":
		d.Value = 1
	case "Half":
		d.Value = 2
	case "Quarter":
		d.Value = 4
	case "Eighth":
		d.Value = 8
	case "16th":
		d.Value = 16
	case "32nd":
		d.Value = 32
	case "64th":
		d.Value = 64
	case "128th":
		d.Value = 128
	}
	if r.AugmentationDot != nil {
		switch r.AugmentationDot.Count {
		case 0:
		case 1:
			d.Dotted = true
		case 2:
			d.DoubleDotted = true
		default:
			return Duration{}, fmt.Errorf("augmentation-dot count %d is outside 0..2", r.AugmentationDot.Count)
		}
	}
	if r.PrimaryTuplet != nil {
		if r.PrimaryTuplet.Num <= 0 || r.PrimaryTuplet.Num > math.MaxUint8 || r.PrimaryTuplet.Den <= 0 || r.PrimaryTuplet.Den > math.MaxUint8 {
			return Duration{}, fmt.Errorf("tuplet ratio %d:%d is outside legacy boundary 1..255", r.PrimaryTuplet.Num, r.PrimaryTuplet.Den)
		}
		d.TupletEnters = uint8(r.PrimaryTuplet.Num)
		d.TupletTimes = uint8(r.PrimaryTuplet.Den)
	}
	return d, nil
}

type gpifPercussionFallbacks struct {
	gp6         bool
	tableLength int
	ids         map[int]int
}

func gpifNormalizePercussionArticulation(track *Track, note *Note, fallbacks *gpifPercussionFallbacks, builtin bool) {
	// An empty GP6 drum property list means element 0, variation 0.
	// Later formats can leave a kit assignment explicitly absent.
	if fallbacks.gp6 && note.isUnassignedDrum() {
		note.unassignedPercussion = false
		note.Value = gp6PercussionInputs[0][0]
		note.PercussionArticulation, note.HasPercussionArticulation = int(note.Value), true
	}
	if !note.HasPercussionArticulation || (!builtin && note.PercussionArticulation < fallbacks.tableLength) {
		return
	}
	sourceID := note.PercussionArticulation
	if sourceID < 29 || sourceID > 127 {
		return
	}
	if fallbacks.ids != nil {
		if index, ok := fallbacks.ids[sourceID]; ok {
			note.PercussionArticulation = index
			return
		}
	} else {
		fallbacks.ids = make(map[int]int)
	}
	element := gp8DrumElement(int16(sourceID), GP8ExportOptions{})
	if element.Type == "percussion" {
		return
	}
	definitions := gpifReadPercussionArticulations(&gpifInstrumentSet{
		Elements: gpifElements{Elements: []gpifElement{element}},
	}, nil)
	if len(definitions) == 0 {
		return
	}
	definition := definitions[0]
	for index, existing := range track.PercussionArticulations {
		if gpifSamePercussionArticulation(existing, definition) {
			fallbacks.ids[sourceID] = index
			note.PercussionArticulation = index
			return
		}
	}
	index := len(track.PercussionArticulations)
	track.PercussionArticulations = append(track.PercussionArticulations, definition)
	fallbacks.ids[sourceID] = index
	note.PercussionArticulation = index
}

func gpifSamePercussionArticulation(a, b PercussionArticulation) bool {
	if a.ElementName != b.ElementName || a.ElementType != b.ElementType || a.ElementSoundbankName != b.ElementSoundbankName ||
		a.Name != b.Name || a.StaffLine != b.StaffLine || a.NoteheadDefault != b.NoteheadDefault ||
		a.NoteheadHalf != b.NoteheadHalf || a.NoteheadWhole != b.NoteheadWhole ||
		a.TechniquePlacement != b.TechniquePlacement || a.TechniqueSymbol != b.TechniqueSymbol ||
		a.OutputRSESound != b.OutputRSESound || a.OutputMIDINumber != b.OutputMIDINumber ||
		len(a.InputMIDINumbers) != len(b.InputMIDINumbers) {
		return false
	}
	for index := range a.InputMIDINumbers {
		if a.InputMIDINumbers[index] != b.InputMIDINumbers[index] {
			return false
		}
	}
	return true
}

func gpifNoteToNote(n *gpifNote, stringCount int, percussion bool) (Note, error) {
	note := defaultNote()
	note.Kind = NoteTypeNormal
	note.Ornament = gpifNoteOrnament(*n)
	if n.Velocity > 127 {
		return Note{}, fmt.Errorf("GPIF note %s velocity %d outside 0..127", n.ID, n.Velocity)
	}
	note.Playback = NotePlayback{Offset: n.Offset, Velocity: n.Velocity, RelativeVelocity: n.RelativeVelocity}
	if n.Duration != nil {
		if *n.Duration <= 0 {
			return Note{}, fmt.Errorf("GPIF note %s duration must be positive", n.ID)
		}
		if err := note.setPlaybackDuration(*n.Duration); err != nil {
			return Note{}, fmt.Errorf("GPIF note %s: %w", n.ID, err)
		}
	}

	hasGP6Input := false
	if percussion {
		note.percussionPitchPlaceholder = gpifPercussionPlaceholder(n.Properties.Properties)
		note.unassignedPercussion = len(n.Properties.Properties) == 0 && n.InstrumentArticulation == nil
		if input, present, err := gpifDrumInput(n.Properties.Properties); err != nil {
			return Note{}, err
		} else if present && (n.InstrumentArticulation == nil || *n.InstrumentArticulation < 0) {
			hasGP6Input = true
			note.Value = int16(input)
			note.PercussionArticulation, note.HasPercussionArticulation = input, true
		}
	} else {
		mode, selected := gpifAuthoredAccidental(n.Properties.Properties)
		if selected == nil && n.Accidental != nil {
			mode, _ = gpifDirectAccidental(*n.Accidental)
		}
		note.AccidentalMode = mode
	}
	if percussion && n.InstrumentArticulation != nil && *n.InstrumentArticulation >= 0 {
		if _, err := NewPercussionArticulationID(int64(*n.InstrumentArticulation)); err != nil {
			return Note{}, err
		}
		note.PercussionArticulation = *n.InstrumentArticulation
		note.HasPercussionArticulation = true
	}
	hasFret, negativeFret := false, 0
	var octave, tone, sourceMIDI *int
	bend := gpifBendProperties{}
	var harmonicFret *float64

	// Parse properties
	for _, p := range n.Properties.Properties {
		switch p.Name {
		case "Fret":
			if p.Fret != nil {
				// Numbered-notation GPIF can persist a negative derived fret beside
				// its usable absolute MIDI value. Let that MIDI property supply Value.
				if *p.Fret < 0 {
					negativeFret = *p.Fret
					continue
				}
				fret, err := NewFret(int64(*p.Fret))
				if err != nil {
					return Note{}, err
				}
				note.Value = int16(fret)
				hasFret = true
			}
		case "ShowStringNumber":
			note.ShowStringNumber = p.Enable != nil
		case "String":
			if p.String != nil {
				if math.IsNaN(*p.String) || *p.String < -1 || *p.String >= math.MaxInt8 {
					return Note{}, fmt.Errorf("source string index %v is not a representable integer", *p.String)
				}
				sourceString := int(*p.String)
				if !percussion && sourceString >= 0 && sourceString < stringCount {
					// GPIF counts from the lowest string while the parser model,
					// like GP3-5, counts from the highest string.
					modelString := stringCount - sourceString
					if modelString > math.MaxInt8 {
						return Note{}, fmt.Errorf("string number %d exceeds legacy int8 boundary", modelString)
					}
					note.String = int8(modelString)
				} else {
					if sourceString < -1 || sourceString >= math.MaxInt8 {
						return Note{}, fmt.Errorf("source string index %d exceeds legacy int8 boundary", sourceString)
					}
					note.String = int8(sourceString + 1)
				}
			}
		case "Octave":
			if p.Number == nil || octave != nil || *p.Number < 0 || *p.Number > 10 {
				return Note{}, fmt.Errorf("invalid or repeated absolute note octave")
			}
			octave = p.Number
		case "Tone":
			if p.Step == nil || tone != nil || *p.Step < 0 || *p.Step > 11 {
				return Note{}, fmt.Errorf("invalid or repeated absolute note tone")
			}
			tone = p.Step
		case "Midi":
			if hasGP6Input && p.Number != nil && *p.Number == 0 {
				continue // GP6 placeholder, the element and variation supply the input.
			}
			if sourceMIDI != nil && p.Number != nil && *sourceMIDI != *p.Number {
				return Note{}, fmt.Errorf("conflicting MIDI values")
			}
			if p.Number != nil {
				sourceMIDI = p.Number
			}
			if p.Number != nil && !hasFret {
				midi, err := NewMIDINote(int64(*p.Number))
				if err != nil {
					return Note{}, err
				}
				note.Value = int16(midi)
			}
		case "Muted":
			note.Kind = NoteTypeDead
			note.Effect.DeadNote = true
		case "Bended":
			bend.enabled = true
		case "BendOriginOffset":
			bend.originOffset, _ = gpifBendOffset(p.Float)
		case "BendOriginValue":
			bend.originValue = gpifBendValue(p.Float)
		case "BendMiddleOffset1":
			bend.middleOffset1, bend.hasMiddleOffset1 = gpifBendOffset(p.Float)
		case "BendMiddleOffset2":
			bend.middleOffset2, bend.hasMiddleOffset2 = gpifBendOffset(p.Float)
		case "BendMiddleValue":
			bend.middleValue, bend.exactMiddleValue = gpifBendHeight(p.Float)
			if _, valid := gpifParseBendNumberPointer(p.Float, false); valid {
				bend.sourceMiddle = cloneSemanticPointer(p.Float)
			}
		case "BendDestinationOffset":
			bend.destinationOffset, bend.hasDestinationOffset = gpifBendOffset(p.Float)
		case "BendDestinationValue":
			bend.destinationValue = gpifBendValue(p.Float)
		case "PalmMuted":
			note.Effect.PalmMute = true
		case "Tapped":
			note.Effect.Tapped = true
		case "HopoOrigin":
			note.Effect.Hammer = true
		case "HopoDestination":
			note.Effect.HammerDestination = p.Enable != nil
		case "LeftHandTapped":
			note.Effect.LeftHandTapped = true
		case "HarmonicType":
			if p.HType != nil {
				switch strings.ToLower(*p.HType) {
				case "natural":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeNatural}
				case "artificial":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeArtificial}
				case "pinch":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypePinch}
				case "tap":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeTapped}
				case "semi":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeSemi}
				case "feedback":
					note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeFeedback}
				}
			}
		case "HarmonicFret":
			value := p.HFret
			if value == nil {
				value = p.Float
			}
			if parsed, valid := gpifHarmonicFret(value); valid {
				harmonicFret = parsed
			}
		case "Slide":
			if p.Flags != nil {
				if flags, err := strconv.Atoi(*p.Flags); err == nil {
					if flags&0x01 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideShiftSlideTo)
					}
					if flags&0x02 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideLegatoSlideTo)
					}
					if flags&0x04 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideOutDownwards)
					}
					if flags&0x08 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideOutUpwards)
					}
					if flags&0x10 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideIntoFromBelow)
					}
					if flags&0x20 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlideIntoFromAbove)
					}
					if flags&0x40 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlidePickSlideDown)
					}
					if flags&0x80 != 0 {
						note.Effect.Slides = append(note.Effect.Slides, SlidePickSlideUp)
					}
				}
			}
		}
	}
	if hasGP6Input {
		if int(note.Value) != note.PercussionArticulation || sourceMIDI != nil && *sourceMIDI != note.PercussionArticulation {
			return Note{}, fmt.Errorf("GP6 drum element conflicts with numeric input")
		}
	}
	// A negative derived fret on numbered notation is not a playable
	// position. The accompanying MIDI pitch is already absolute. Clear
	// the string only after reading every property, regardless of order.
	if negativeFret < 0 {
		if hasFret || percussion || sourceMIDI == nil && octave == nil {
			return Note{}, fmt.Errorf("negative fret requires an unambiguous absolute pitch")
		}
		if negativeFret >= -127 && note.String > 0 && int(note.String) <= stringCount {
			note.numberedPosition = &nativeNumberedPosition{fret: negativeFret, str: note.String}
		}
		note.String = 0
	}
	// GP6 may omit a zero Tone. A Tone without an octave has no
	// absolute pitch. Preserve the string/fret authority for fretted notes.
	if !percussion && note.String == 0 && (octave != nil || tone != nil) {
		if octave == nil {
			return Note{}, fmt.Errorf("absolute note tone requires an octave")
		}
		value := 12 * *octave
		if tone != nil {
			value += *tone
		}
		if value > 127 || sourceMIDI != nil && *sourceMIDI != value || hasFret && int(note.Value) != value {
			return Note{}, fmt.Errorf("absolute note pitch %d out of range or inconsistent with numeric pitch", value)
		}
		note.Value = int16(value)
	}
	if note.numberedPosition != nil {
		note.numberedPosition.midi = note.Value
	} else if !percussion && note.String > 0 && hasFret && sourceMIDI != nil && octave != nil && tone != nil && *sourceMIDI == 12*(*octave)+*tone && *sourceMIDI <= 127 {
		// Only standard-only parts can interpret a complete redundant
		// pitch tuple as a hidden position. The owning staff decides.
		note.numberedPosition = &nativeNumberedPosition{fret: int(note.Value), str: note.String, midi: int16(*sourceMIDI)}
	}
	if harmonicFret != nil && note.Effect.Harmonic != nil {
		fret := int8(*harmonicFret)
		note.Effect.Harmonic.Fret = &fret
		note.Effect.Harmonic.FretFloat = harmonicFret
	}
	if bend.enabled {
		note.Effect.Bend = bend.effect()
	}

	// Tie
	if n.Tie != nil {
		note.TieOrigin = n.Tie.Origin == "true"
		if n.Tie.Destination == "true" {
			note.Kind = NoteTypeTie
		}
	}

	// The public curve may collapse a collinear midpoint. Preserve
	// the authored controls for unedited curves, even if the midpoint
	// does not sit exactly halfway between the endpoint offsets.
	if bend.enabled && bend.sourceMiddle != nil && bend.hasMiddleOffset1 && bend.hasDestinationOffset {
		note.bendSource = &noteBendSource{native: &bend, points: note.Effect.Bend.PlaybackPoints(), tied: note.TieOrigin || note.Kind == NoteTypeTie}
	}

	// Let ring
	if n.LetRing != nil {
		note.Effect.LetRing = true
	}

	// Ghost note (AntiAccent)
	if strings.EqualFold(n.AntiAccent, "normal") {
		note.Effect.GhostNote = true
	}

	// Accent (bit flags: 0x01=Staccato, 0x04=Heavy, 0x08=Normal, 0x10=Tenuto)
	note.accentBitTwo = n.Accent&2 != 0
	if n.Accent&0x01 != 0 {
		note.Effect.Staccato = true
	}
	if n.Accent&0x04 != 0 {
		note.Effect.HeavyAccentuatedNote = true
		note.Effect.Accent = NoteAccentHeavy
	}
	if n.Accent&0x08 != 0 {
		note.Effect.AccentuatedNote = true
		note.Effect.Accent = NoteAccentNormal
	}
	if n.Accent&0x10 != 0 {
		note.Effect.Accent = NoteAccentTenuto
	}

	// Vibrato
	switch n.Vibrato {
	case "Slight":
		note.Effect.VibratoStrength = NoteVibratoSlight
		note.Effect.Vibrato = true
	case "Wide":
		note.Effect.VibratoStrength = NoteVibratoWide
		note.Effect.Vibrato = true
	}
	if fingering, ok := gpifNoteFingering(n.LeftFingering); ok {
		note.Effect.LeftHandFinger = fingering
		note.Effect.HasLeftHandFinger = true
	}
	if fingering, ok := gpifNoteFingering(n.RightFingering); ok {
		note.Effect.RightHandFinger = fingering
		note.Effect.HasRightHandFinger = true
	}

	// Trill
	if n.Trill != nil {
		if n.Trill.Fret < 0 || n.Trill.Fret > 127 {
			return Note{}, fmt.Errorf("trill MIDI pitch %d is outside 0..127", n.Trill.Fret)
		}
		duration, err := nativeTrillDuration(n.XProperties)
		if err != nil {
			return Note{}, err
		}
		note.Effect.Trill = &TrillEffect{Fret: int8(n.Trill.Fret), Duration: duration}
	}

	// Dynamic → velocity
	note.Velocity = DefaultVelocity

	return note, nil
}

func gpifNoteFingering(raw *string) (Fingering, bool) {
	if raw == nil {
		return FingeringOpen, false
	}
	switch *raw {
	case "P":
		return FingeringThumb, true
	case "I":
		return FingeringIndex, true
	case "M":
		return FingeringMiddle, true
	case "A":
		return FingeringAnnular, true
	case "C":
		return FingeringLittle, true
	default:
		return FingeringOpen, false
	}
}

func gpifHarmonicFret(raw *string) (*float64, bool) {
	if raw == nil {
		return nil, false
	}
	value, err := strconv.ParseFloat(*raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > math.MaxInt8 {
		return nil, false
	}
	return &value, true
}

type gpifBendProperties struct {
	enabled              bool
	originOffset         float64
	originValue          int8
	middleOffset1        float64
	hasMiddleOffset1     bool
	middleOffset2        float64
	hasMiddleOffset2     bool
	middleValue          int8
	sourceMiddle         *string
	exactMiddleValue     bool
	destinationOffset    float64
	hasDestinationOffset bool
	destinationValue     int8
}

// A zero middle height can be an explicit return to pitch between two
// prebends. Default zero offsets are not evidence of a dip.
func (bend gpifBendProperties) interiorDip() bool {
	return bend.exactMiddleValue && bend.hasMiddleOffset1 && bend.hasMiddleOffset2 &&
		bend.middleValue < min(bend.originValue, bend.destinationValue) &&
		bend.originOffset < bend.middleOffset1 && bend.middleOffset1 <= bend.middleOffset2 &&
		bend.middleOffset2 < bend.endOffset()
}

func (bend gpifBendProperties) endOffset() float64 {
	if bend.hasDestinationOffset {
		return bend.destinationOffset
	}
	return 100
}

func (bend gpifBendProperties) effect() *BendEffect {
	destinationOffset := bend.endOffset()
	points := []BendPoint{importedBendPoint(bend.originOffset, bend.originValue, false)}
	if bend.middleValue != 0 {
		switch {
		case !bend.hasMiddleOffset1 && !bend.hasMiddleOffset2:
			points = append(points, importedBendPoint(50, bend.middleValue, false))
		default:
			if bend.hasMiddleOffset1 {
				points = append(points, importedBendPoint(bend.middleOffset1, bend.middleValue, false))
			}
			if bend.hasMiddleOffset2 {
				points = append(points, importedBendPoint(bend.middleOffset2, bend.middleValue, false))
			}
		}
	}
	points = append(points, importedBendPoint(destinationOffset, bend.destinationValue, false))
	if bend.middleValue == 0 && bend.hasMiddleOffset1 && bend.hasMiddleOffset2 {
		roles := []BendPoint{points[0], importedBendPoint(bend.middleOffset1, 0, false), importedBendPoint(bend.middleOffset2, 0, false), points[len(points)-1]}
		if nonmonotonicBendControlRoles(roles) || bend.interiorDip() || bend.exactMiddleValue && bend.destinationValue == 0 {
			points = roles
		}
	}
	if !bend.interiorDip() {
		points = canonicalizeStandardBendPoints(points)
		// A projected midpoint can round to the destination without the
		// source ever having reached it at that offset.
		if len(points) == 2 && !bend.exactMiddleValue {
			points[1].hold = nil
		}
	}
	maximum := int8(0)
	for _, point := range points {
		if point.Value > maximum {
			maximum = point.Value
		}
	}
	kind := BendTypePrebend
	origin := points[0].Value
	destination := points[len(points)-1].Value
	switch {
	case destination > origin:
		kind = BendTypeBend
	case destination < origin:
		kind = BendTypePrebendRelease
	case maximum > origin:
		kind = BendTypeBendRelease
	}
	return &BendEffect{Points: points, Value: int16(maximum) * int16(GPBendSemitone), Kind: kind}
}

func simplifyBendPoints(points []BendPoint) []BendPoint {
	return simplifyCurvePoints(points, false)
}

func simplifyNoteBendPoints(points []BendPoint) []BendPoint {
	if nonmonotonicBendControlRoles(points) {
		return points
	}
	return simplifyCurvePoints(points, true)
}

func simplifyCurvePoints(points []BendPoint, exactOffsets bool) []BendPoint {
	result := make([]BendPoint, 0, len(points))
	for _, point := range points {
		if len(result) > 0 && ((exactOffsets && sameBendPoint(result[len(result)-1], point)) || (!exactOffsets && result[len(result)-1] == point)) {
			continue
		}
		result = append(result, point)
	}
	if len(result) < 3 {
		return result
	}
	kept := 1
	for index := 1; index+1 < len(result); index++ {
		left := result[kept-1]
		middle := result[index]
		right := result[index+1]
		leftOffset, middleOffset, rightOffset := curveOffsets(left, middle, right, exactOffsets)
		leftSpan := rightOffset - leftOffset
		if !middle.Vibrato && leftSpan > 0 && float64(int(middle.Value)-int(left.Value))*leftSpan == float64(int(right.Value)-int(left.Value))*(middleOffset-leftOffset) {
			continue
		}
		result[kept] = middle
		kept++
	}
	result[kept] = result[len(result)-1]
	clear(result[kept+1:])
	return result[:kept+1]
}

// Use integer coordinates for legacy curves. Converting thirds to
// percentages before comparing slopes can break a straight ramp. Switch
// grids only when all three offsets round-trip exactly, including edits.
func curveOffsets(a, b, c BendPoint, exact bool) (float64, float64, float64) {
	if !exact || a.ExactOffset == nil && b.ExactOffset == nil && c.ExactOffset == nil {
		return float64(a.Position), float64(b.Position), float64(c.Position)
	}
	x, y, z := resolvedBendOffset(a), resolvedBendOffset(b), resolvedBendOffset(c)
	const ticks = float64(GPBendPosition)
	i, j, k := math.Round(x*ticks/100), math.Round(y*ticks/100), math.Round(z*ticks/100)
	if i*100/ticks == x && j*100/ticks == y && k*100/ticks == z {
		return i, j, k
	}
	return x, y, z
}

func gpifBendOffset(value *string) (float64, bool) {
	return gpifParseBendNumberPointer(value, true)
}

func gpifBendValue(value *string) int8 {
	height, _ := gpifBendHeight(value)
	return height
}

func gpifBendHeight(value *string) (int8, bool) {
	parsed, valid := gpifParseBendNumberPointer(value, false)
	height := parsed / float64(GPBendSemitone)
	return int8(math.Round(height)), valid && height == math.Trunc(height)
}

func gpifParseBendNumberPointer(value *string, offset bool) (float64, bool) {
	if value == nil {
		return 0, false
	}
	return gpifParseBendNumber(*value, offset)
}

func gpifParseBendNumber(value string, offset bool) (float64, bool) {
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return 0, false
	}
	minimum, maximum := gpifBendNumberBounds(offset)
	if parsed < minimum || parsed > maximum {
		return 0, false
	}
	return parsed, true
}

func gpifBendNumberBounds(offset bool) (float64, float64) {
	if offset {
		return 0, 100
	}
	return float64(math.MinInt8) * float64(GPBendSemitone), float64(math.MaxInt8) * float64(GPBendSemitone)
}

func gpifMeasureClef(value string) MeasureClef {
	switch value {
	case "F4":
		return MeasureClefBass
	case "C4":
		return MeasureClefTenor
	case "C3":
		return MeasureClefAlto
	default:
		return MeasureClefTreble
	}
}

func gpifSimileMark(value string) SimileMark {
	switch value {
	case "Simple":
		return SimileMarkSimple
	case "FirstOfDouble":
		return SimileMarkFirstOfDouble
	case "SecondOfDouble":
		return SimileMarkSecondOfDouble
	default:
		return SimileMarkNone
	}
}

func gp8SimileMark(value SimileMark) string {
	switch value {
	case SimileMarkSimple:
		return "Simple"
	case SimileMarkFirstOfDouble:
		return "FirstOfDouble"
	case SimileMarkSecondOfDouble:
		return "SecondOfDouble"
	default:
		return ""
	}
}

func canonicalizeImportedWhammyPoints(points []BendPoint) []BendPoint {
	if nonmonotonicBendControlRoles(points) {
		return points
	}
	return canonicalizeStandardWhammyPoints(points)
}

// A full-length straight bend can have a fractional midpoint even though
// both public endpoints are integral. Keep all other fractional controls
// on the normal quantization and diagnostic path.
func gpifLinearMidpoint(properties []gpifProperty) bool {
	var values [7]float64
	var seen [7]bool
	enabled := false
	for _, p := range properties {
		if p.Name == "Bended" {
			enabled = true
		}
		for i, field := range [...]string{"BendOriginOffset", "BendOriginValue", "BendMiddleOffset1", "BendMiddleOffset2", "BendMiddleValue", "BendDestinationOffset", "BendDestinationValue"} {
			if p.Name != field {
				continue
			}
			v, valid := gpifParseBendNumberPointer(p.Float, i == 0 || i == 2 || i == 3 || i == 5)
			if !valid || seen[i] {
				return false
			}
			seen[i], values[i] = true, v
		}
	}
	for _, found := range seen {
		if !found {
			return false
		}
	}
	return enabled && values[0] == 0 && values[2] == 50 && values[3] == 50 && values[5] == 100 &&
		math.Mod(values[1], float64(GPBendSemitone)) == 0 && math.Mod(values[6], float64(GPBendSemitone)) == 0 &&
		values[4] == (values[1]+values[6])/2
}
