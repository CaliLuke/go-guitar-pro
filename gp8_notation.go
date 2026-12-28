// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

func gp8MasterBar(header *MeasureHeader, bars string) gpifMasterBar {
	mode := "Major"
	if header.KeySignature.IsMinor {
		mode = "Minor"
	}
	result := gpifMasterBar{
		Key:  gpifKey{Mode: mode, TransposeAs: header.transposeAs, AccidentalCount: int(header.KeySignature.Key)},
		Time: fmt.Sprintf("%d/%d", header.TimeSignature.Numerator, header.TimeSignature.Denominator.Value),
		Bars: bars,
	}
	result.XProperties = gp8DisplayScale(gp8BeamingRules(header.BeamingRules, header.beamingSlots), gpifMasterScaleID, header.DisplayScale)
	if header.FreeTime {
		result.FreeTime = &struct{}{}
	}
	if len(header.Fermatas) > 0 {
		result.Fermatas = &gpifFermatas{Fermatas: make([]gpifFermata, 0, len(header.Fermatas))}
		for _, fermata := range header.Fermatas {
			result.Fermatas.Fermatas = append(result.Fermatas.Fermatas, gpifFermata{
				Type: gp8FermataType(fermata.Type), Offset: gp8FermataOffset(fermata.Offset),
				Length: strconv.FormatFloat(fermata.Length, 'g', -1, 64),
			})
		}
	}
	for _, direction := range header.resolvedDirections() {
		if token, ok := directionTargetToken(direction); ok {
			if result.Directions == nil {
				result.Directions = &gpifDirections{}
			}
			result.Directions.Targets = append(result.Directions.Targets, token)
		} else if token, ok := directionJumpToken(direction); ok {
			if result.Directions == nil {
				result.Directions = &gpifDirections{}
			}
			result.Directions.Jumps = append(result.Directions.Jumps, token)
		}
	}
	if header.Marker != nil {
		letter, text := header.Marker.sectionValues()
		result.Section = &gpifSection{Letter: letter, Text: text}
	}
	if header.RepeatStart || header.RepeatCount > 0 {
		result.Repeat = &gpifRepeat{}
	}
	if header.RepeatStart {
		result.Repeat.Start = "true"
		result.Repeat.Count = int(header.openingRepeatCount)
	}
	if header.RepeatCount > 0 {
		result.Repeat.End = "true"
		result.Repeat.Count = int(header.RepeatCount)
	}
	if header.RepeatAlternative != 0 {
		endings := make([]string, 0, 8)
		for index := range 8 {
			if header.RepeatAlternative&(1<<index) != 0 {
				endings = append(endings, strconv.Itoa(index+1))
			}
		}
		result.AlternateEndings = strings.Join(endings, " ")
	}
	if header.DoubleBar {
		result.DoubleBar = &struct{}{}
	}
	switch header.TripletFeel {
	case TripletFeelEighth:
		result.TripletFeel = "Triplet8th"
	case TripletFeelSixteenth:
		result.TripletFeel = "Triplet16th"
	case TripletFeelDottedEighth:
		result.TripletFeel = "Dotted8th"
	case TripletFeelDottedSixteenth:
		result.TripletFeel = "Dotted16th"
	case TripletFeelScottishEighth:
		result.TripletFeel = "Scottish8th"
	case TripletFeelScottishSixteenth:
		result.TripletFeel = "Scottish16th"
	}
	return result
}

func gp8FermataType(value FermataType) string {
	switch value {
	case FermataTypeShort:
		return "Short"
	case FermataTypeMedium:
		return "Medium"
	case FermataTypeLong:
		return "Long"
	default:
		return ""
	}
}

func gp8FermataOffset(offset ScoreTime) string {
	numerator := big.NewInt(offset.Numerator())
	denominator := big.NewInt(offset.Denominator())
	denominator.Mul(denominator, big.NewInt(DurationQuarterTime))
	ratio := new(big.Rat).SetFrac(numerator, denominator)
	return ratio.Num().String() + "/" + ratio.Denom().String()
}

type graceBeatKey struct {
	sequence uint8
	duration Duration
	velocity int16
	onBeat   bool
}

type gp8GraceGroup struct {
	graceBeatKey
	timer               *BeatTimer
	stem, automaticStem VoiceDirection
	notes               []Note
}

func graceBeatIdentity(grace *GraceEffect) graceBeatKey {
	duration := defaultDuration()
	duration.Value = grace.gp8Duration()
	velocity := grace.playbackVelocity()
	if velocity == 0 {
		velocity = DefaultVelocity
	}
	return graceBeatKey{sequence: grace.Sequence, duration: duration, velocity: velocity, onBeat: grace.IsOnBeat}
}

func (builder *gp8Builder) addGraceBeats(trackIndex int, staffStrings []GuitarString, beat *Beat) ([]string, error) {
	var ids []string
	sequences := graceSequences(beat)
	if len(sequences) == 0 {
		return nil, nil
	}
	// A generated grace has no octave shift of its own.
	owner := builder.spellingBeat
	builder.spellingBeat = &Beat{}
	defer func() { builder.spellingBeat = owner }()
	for _, sequence := range sequences {
		groups := builder.graceGroups(trackIndex, beat, sequence)
		groupIDs, err := builder.addGraceGroups(trackIndex, staffStrings, groups)
		if err != nil {
			return nil, err
		}
		ids = append(ids, groupIDs...)
	}
	return ids, nil
}

func graceSequences(beat *Beat) []uint8 {
	seen := make(map[uint8]struct{})
	for noteIndex := range beat.Notes {
		for _, grace := range beat.Notes[noteIndex].Effect.Graces {
			seen[grace.Sequence] = struct{}{}
		}
	}
	result := make([]uint8, 0, len(seen))
	for sequence := range seen {
		result = append(result, sequence)
	}
	slices.Sort(result)
	return result
}

func (builder *gp8Builder) graceGroups(trackIndex int, beat *Beat, sequence uint8) []gp8GraceGroup {
	var groups []gp8GraceGroup
	for noteIndex := range beat.Notes {
		note := &beat.Notes[noteIndex]
		for graceIndex := range note.Effect.Graces {
			grace := &note.Effect.Graces[graceIndex]
			if grace.Sequence != sequence {
				continue
			}
			key := graceBeatIdentity(grace)
			groupIndex := -1
			for index := range groups {
				if groups[index].graceBeatKey == key {
					groupIndex = index
					break
				}
			}
			if groupIndex < 0 {
				groups = append(groups, gp8GraceGroup{graceBeatKey: key, timer: grace.Timer, stem: grace.PreferredBeamDirection, automaticStem: grace.automaticStem})
				groupIndex = len(groups) - 1
			}
			// A generated grace owns only its grace fields and string context.
			// It must not inherit its owner's ornament, display marks, or ties.
			graceNote := grace.pitchedNote(note.String)
			if builder.song.Tracks[trackIndex].PercussionTrack {
				percussionGrace := gp8PercussionGraceNote(note, grace)
				graceNote.Value = percussionGrace.Value
				if grace.percussionString > 0 {
					graceNote.String = grace.percussionString
				} else if builder.song.binaryImport() && grace.RawFret != nil {
					graceNote.String = legacyDrumGraceString(graceNote.Value, len(builder.song.Tracks[trackIndex].Strings))
				}
				graceNote.percussionPitchPlaceholder = grace.percussionPitchPlaceholder
				graceNote.percussionStaffPosition = grace.percussionStaffPosition
				graceNote.PercussionArticulation = percussionGrace.PercussionArticulation
				graceNote.HasPercussionArticulation = percussionGrace.HasPercussionArticulation
			}
			graceNote.Velocity = key.velocity
			groups[groupIndex].notes = append(groups[groupIndex].notes, graceNote)
		}
	}
	return groups
}

func (builder *gp8Builder) addGraceGroups(trackIndex int, staffStrings []GuitarString, groups []gp8GraceGroup) ([]string, error) {
	ids := make([]string, 0, len(groups))
	for _, group := range groups {
		rhythmID, err := builder.addRhythm(group.duration)
		if err != nil {
			return nil, err
		}
		id := strconv.Itoa(len(builder.doc.Beats.Beats))
		graceKind := "BeforeBeat"
		if group.onBeat {
			graceKind = "OnBeat"
		}
		result := gpifBeat{
			Timer:      gp8BeatTimer(group.timer),
			ID:         id,
			Rhythm:     gpifRhythmRef{Ref: rhythmID},
			Dynamic:    gp8VelocityToDynamic(group.velocity),
			GraceNotes: graceKind,
		}
		gp8StemDirection(group.stem, group.automaticStem, &result)
		noteIDs := make([]string, 0, len(group.notes))
		for noteIndex := range group.notes {
			noteID, err := builder.addNote(trackIndex, staffStrings, &group.notes[noteIndex])
			if err != nil {
				return nil, err
			}
			noteIDs = append(noteIDs, noteID)
		}
		result.Notes = strings.Join(noteIDs, " ")
		builder.doc.Beats.Beats = append(builder.doc.Beats.Beats, result)
		ids = append(ids, id)
	}
	return ids, nil
}

func (builder *gp8Builder) addBeat(trackIndex, staffIndex int, staffStrings []GuitarString, beat *Beat) (string, error) {
	rhythmID, err := builder.addRhythm(beat.Duration)
	if err != nil {
		return "", err
	}
	beatID := strconv.Itoa(len(builder.doc.Beats.Beats))
	result := gpifBeat{Timer: gp8BeatTimer(beat.Timer), ID: beatID, Rhythm: gpifRhythmRef{Ref: rhythmID}, FreeText: beat.Text}
	if beat.placeholderRest && beat.Status == BeatStatusRest && len(beat.Notes) == 0 && !beat.DeadSlapped {
		result.PlaceHolder = &struct{}{}
	}
	if beat.Slashed {
		result.Slashed = &struct{}{}
	}
	if beat.DeadSlapped {
		result.DeadSlapped = &struct{}{}
	}
	result.Golpe = gp8Golpe(beat.Effect.Golpe)
	result.Wah = gp8Wah(beat.Effect.resolvedWah().state)
	techniques, _ := beat.Effect.resolvedTechniques()
	enableTechnique := ""
	if techniques.slap {
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Slapped", Enable: &enableTechnique})
	}
	if techniques.pop {
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Popped", Enable: &enableTechnique})
	}
	pattern, _, _ := beat.Effect.resolvedRasgueado()
	if token := gp8Rasgueado(pattern); token != "" {
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Rasgueado", Rasgueado: &token})
	}
	if beat.Lyrics != nil {
		result.Lyrics = &gpifBeatLyrics{Lines: append([]string{}, beat.Lyrics...)}
	}
	gp8BeatBeaming(beat, &result)
	if beat.Legato != nil {
		result.Legato = &gpifLegato{
			Origin:      strconv.FormatBool(beat.Legato.Origin),
			Destination: strconv.FormatBool(beat.Legato.Destination),
		}
	}
	if beat.isGrace {
		result.GraceNotes = "BeforeBeat"
		if beat.graceOnBeat {
			result.GraceNotes = "OnBeat"
		}
	}
	result.Dynamic = gp8ConvertBeatDynamic(beat).marking
	if beat.BarreFret != nil {
		fret := int(*beat.BarreFret)
		barreString := float64(0)
		if beat.BarreShape == BarreShapeHalf {
			barreString = 1
		}
		result.Properties.Properties = append(result.Properties.Properties,
			gpifProperty{Name: "BarreFret", Fret: &fret},
			gpifProperty{Name: "BarreString", String: &barreString},
		)
	}
	resolvedVibrato, _ := beat.Effect.resolvedVibrato()
	if strength := gp8BeatVibratoStrength(resolvedVibrato); strength != "" {
		result.Properties.Properties = append(result.Properties.Properties,
			gpifProperty{Name: "VibratoWTremBar", Strength: &strength},
		)
	}
	if beat.Effect.Chord != nil {
		result.Chord = builder.chordIDs[trackIndex][staffIndex][beat.Effect.Chord]
	}
	if fade := gp8BeatFadeValue(beat.Effect); fade != "" {
		result.Fadding = fade
	}
	if tremolo, _ := beat.resolvedTremoloPicking(); tremolo != nil {
		result.Tremolo, _ = gp8TremoloPickingValue(tremolo)
	}
	result.Whammy = builder.convertWhammy(beat).whammy
	switch beat.Effect.Hairpin {
	case HairpinCrescendo:
		result.Hairpin = "Crescendo"
	case HairpinDiminuendo:
		result.Hairpin = "Decrescendo"
	}
	if pick := beat.Effect.PickStroke; pick != BeatStrokeDirectionNone {
		direction := "Up"
		if pick == BeatStrokeDirectionDown {
			direction = "Down"
		}
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "PickStroke", Direction: &direction})
	}
	stroke := beat.Effect.Stroke.resolved()
	direction := "Up"
	if stroke.direction == BeatStrokeDirectionDown {
		direction = "Down"
	}
	if stroke.direction != BeatStrokeDirectionNone {
		switch stroke.kind {
		case BeatStrokeKindBrush:
			result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Brush", Direction: &direction})
		case BeatStrokeKindArpeggio:
			result.Arpeggio = direction
		}
	}
	if stroke.emitDuration {
		if result.XProperties == nil {
			result.XProperties = &gpifXProperties{}
		}
		result.XProperties.Properties = append(result.XProperties.Properties, gp8IntXProperty(gpifBeatBrushDurationID, stroke.ticks))
	}
	beat.strokeTiming.write(&result, stroke)
	switch beat.Octave {
	case OctaveOttava:
		result.Ottavia = "8va"
	case OctaveOttavaBassa:
		result.Ottavia = "8vb"
	case OctaveQuindicesima:
		result.Ottavia = "15ma"
	case OctaveQuindicesimaBassa:
		result.Ottavia = "15mb"
	}

	noteIDs := make([]string, 0, len(beat.Notes))
	for noteIndex := range beat.Notes {
		note := beat.Notes[noteIndex]
		if noteIndex == 0 && techniques.tap && !beat.hasTappedNote() {
			note.Effect.Tapped = true
		}
		noteID, err := builder.addNote(trackIndex, staffStrings, &note)
		if err != nil {
			return "", err
		}
		noteIDs = append(noteIDs, noteID)
	}
	result.Notes = strings.Join(noteIDs, " ")
	builder.doc.Beats.Beats = append(builder.doc.Beats.Beats, result)
	return beatID, nil
}

func gp8Golpe(value GolpeType) string {
	switch value {
	case GolpeTypeThumb:
		return "Thumb"
	case GolpeTypeFinger:
		return "Finger"
	default:
		return ""
	}
}

func (builder *gp8Builder) addRhythm(duration Duration) (string, error) {
	if id, ok := builder.rhythmIDs[duration]; ok {
		return id, nil
	}
	noteValue, ok := gp8NoteValue(duration.Value)
	if !ok {
		return "", fmt.Errorf("unsupported duration value %d", duration.Value)
	}
	id := strconv.Itoa(len(builder.doc.Rhythms.Rhythms))
	rhythm := gpifRhythm{ID: id, NoteValue: noteValue}
	switch {
	case duration.DoubleDotted:
		rhythm.AugmentationDot = &gpifAugDot{Count: 2}
	case duration.Dotted:
		rhythm.AugmentationDot = &gpifAugDot{Count: 1}
	}
	if duration.TupletEnters > 0 && duration.TupletTimes > 0 && (duration.TupletEnters != 1 || duration.TupletTimes != 1) {
		rhythm.PrimaryTuplet = &gpifTuplet{Num: int(duration.TupletEnters), Den: int(duration.TupletTimes)}
	}
	builder.rhythmIDs[duration] = id
	builder.doc.Rhythms.Rhythms = append(builder.doc.Rhythms.Rhythms, rhythm)
	return id, nil
}

func (builder *gp8Builder) addNote(trackIndex int, staffStrings []GuitarString, note *Note) (string, error) {
	track := &builder.song.Tracks[trackIndex]
	noteID := strconv.Itoa(len(builder.doc.Notes.Notes))
	fret := int(note.Value)
	midi := gp8NoteMIDI(track, staffStrings, note)
	properties := []gpifProperty{
		{Name: "Fret", Fret: &fret},
		{Name: "Midi", Number: &midi},
	}
	if track.PercussionTrack && note.isUnassignedDrum() {
		properties = nil
	} else if !track.PercussionTrack && note.String == 0 {
		if pos := note.numberedPosition; pos.matches(staffStrings) && pos.midi == note.Value && int(pos.midi) == midi {
			fret = pos.fret
			raw := float64(len(staffStrings) - int(pos.str))
			properties = append(properties, gpifProperty{Name: "String", String: &raw})
		}
		octave, tone := midi/12, midi%12
		// Native GP8 persists Fret and Midi for absolute notes. Also
		// supply the octave and tone read by GP6-compatible consumers.
		properties = append(properties, gpifProperty{Name: "Octave", Number: &octave}, gpifProperty{Name: "Tone", Step: &tone})
	}
	if note.ShowStringNumber {
		enable := ""
		properties = append(properties, gpifProperty{Name: "ShowStringNumber", Enable: &enable})
	}
	if note.String > 0 {
		stringValue := float64(int(note.String) - 1)
		if !track.PercussionTrack && int(note.String) <= len(staffStrings) {
			stringValue = float64(len(staffStrings) - int(note.String))
		}
		properties = append(properties, gpifProperty{Name: "String", String: &stringValue})
	}
	if !track.PercussionTrack && builder.spellingStaff != nil {
		pitches, nativeMIDI, err := builder.nativeNotePitch(note)
		if err != nil {
			return "", fmt.Errorf("note %s: %w", noteID, err)
		}
		midi = nativeMIDI
		// Native GP8 assigns the numeric octave as it encounters Octave.
		// Apply the final spelling afterwards for C-flat and B-sharp.
		if note.numberedPosition != nil && fret < 0 {
			properties = append(properties, pitches...)
		} else {
			properties = append(pitches, properties...)
		}
	} else if track.PercussionTrack && (note.percussionPitchPlaceholder || (builder.song.binaryImport() && note.String > 0)) {
		empty := ""
		pitch := gpifPitch{Step: "C", Accidental: &empty, Octave: -1}
		properties = append([]gpifProperty{{Name: "ConcertPitch", Pitch: &pitch}, {Name: "TransposedPitch", Pitch: &pitch}}, properties...)
	}

	articulation := 0
	result := gpifNote{
		Ornament: gp8NoteOrnament(note.Ornament), ID: noteID, InstrumentArticulation: &articulation,
		Properties: gpifProperties{Properties: properties},
		Offset:     note.Playback.Offset, Velocity: note.Playback.Velocity, RelativeVelocity: note.Playback.RelativeVelocity,
	}
	result.Properties.Properties = append(result.Properties.Properties, builder.convertBend(note).properties...)
	if note.Effect.Harmonic != nil && !note.hasInactiveHarmonic() {
		harmonicType := gp8HarmonicType(note.Effect.Harmonic.Kind)
		if harmonicType != "" {
			result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "HarmonicType", HType: &harmonicType})
		}
		if harmonicFret := note.Effect.Harmonic.exactFret(); harmonicFret != nil {
			value := strconv.FormatFloat(*harmonicFret, 'f', -1, 64)
			result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "HarmonicFret", HFret: &value})
		}
	}
	if track.PercussionTrack && note.isUnassignedDrum() {
		result.InstrumentArticulation = nil
	} else if track.PercussionTrack {
		if index, ok := gp8PercussionArticulationIndex(track, note); ok {
			articulation = index
			if note.percussionStaffPosition.present && note.String == 0 {
				position := note.percussionStaffPosition.atLine(track.PercussionArticulations[index].StaffLine)
				result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "String", String: &position})
			}
		} else if unmappedDrumInput(note.Value) {
			articulation = -1
		} else {
			var ok bool
			articulation, ok = builder.articulationIDs[trackIndex][note.Value]
			if !ok {
				return "", fmt.Errorf("percussion MIDI value %d has no exported articulation resource", note.Value)
			}
		}
		result.InstrumentArticulation = &articulation
	}
	if note.TieOrigin || note.Kind == NoteTypeTie {
		result.Tie = &gpifTie{
			Origin:      strconv.FormatBool(note.TieOrigin),
			Destination: strconv.FormatBool(note.Kind == NoteTypeTie),
		}
	}
	if note.Kind == NoteTypeDead || note.Effect.DeadNote || note.Effect.GhostNote {
		if note.Kind == NoteTypeDead || note.Effect.DeadNote {
			enable := ""
			result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Muted", Enable: &enable})
		}
		if note.Effect.GhostNote {
			result.AntiAccent = "Normal"
		}
	}
	if note.gp8LetRing() {
		value := ""
		result.LetRing = &value
	}
	if note.Effect.PalmMute {
		value := ""
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "PalmMuted", Enable: &value})
	}
	if note.Effect.HammerDestination {
		enable := ""
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "HopoDestination", Enable: &enable})
	}
	if note.Effect.Hammer {
		enable := ""
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "HopoOrigin", Enable: &enable})
	}
	if note.Effect.Tapped {
		enable := ""
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Tapped", Enable: &enable})
	}
	if note.Effect.LeftHandTapped {
		enable := ""
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "LeftHandTapped", Enable: &enable})
	}
	if len(note.Effect.Slides) > 0 {
		flags := 0
		for _, slide := range note.Effect.Slides {
			switch slide {
			case SlideShiftSlideTo:
				flags |= 0x01
			case SlideLegatoSlideTo:
				flags |= 0x02
			case SlideOutDownwards:
				flags |= 0x04
			case SlideOutUpwards:
				flags |= 0x08
			case SlideIntoFromBelow:
				flags |= 0x10
			case SlideIntoFromAbove:
				flags |= 0x20
			case SlidePickSlideDown:
				flags |= 0x40
			case SlidePickSlideUp:
				flags |= 0x80
			}
		}
		value := strconv.Itoa(flags)
		result.Properties.Properties = append(result.Properties.Properties, gpifProperty{Name: "Slide", Flags: &value})
	}
	result.Vibrato = gp8ResolveNoteVibrato(note.Effect)
	if value, present := gp8NoteFingering(note.Effect.LeftHandFinger, note.Effect.HasLeftHandFinger); present {
		result.LeftFingering = &value
	}
	if value, present := gp8NoteFingering(note.Effect.RightHandFinger, note.Effect.HasRightHandFinger); present {
		result.RightFingering = &value
	}
	if note.Effect.Trill != nil {
		if !note.inactiveGP6Trill() {
			result.Trill = &gpifTrill{Fret: int(note.Effect.Trill.Fret)}
		}
		if ticks := nativeTrillTicks(note.Effect.Trill.Duration); ticks > 0 {
			result.XProperties = &gpifXProperties{Properties: []gpifXProperty{gp8IntXProperty(nativeTrillPeriodID, ticks)}}
		}
	}
	if note.accentBitTwo {
		result.Accent |= 2
	}
	if note.Effect.Staccato {
		result.Accent |= 0x01
	}
	accentFlags, _ := gp8ResolveNoteAccent(note.Effect)
	result.Accent |= accentFlags
	// Guitar Pro treats let ring and a custom playback length as exclusive.
	if duration := note.playbackDuration(); duration > 0 && duration != 1 && !note.gp8LetRing() {
		result.Duration = &duration
	}
	builder.doc.Notes.Notes = append(builder.doc.Notes.Notes, result)
	return noteID, nil
}

func gp8NoteFingering(value Fingering, explicit bool) (string, bool) {
	if !explicit && (value == FingeringOpen || value == FingeringThumb) {
		return "", false
	}
	switch value {
	case FingeringThumb:
		return "P", true
	case FingeringIndex:
		return "I", true
	case FingeringMiddle:
		return "M", true
	case FingeringAnnular:
		return "A", true
	case FingeringLittle:
		return "C", true
	default:
		return "", false
	}
}

func gp8BarClef(song *Song, trackIndex int, measure *Measure) string {
	if measure.Clef == MeasureClefTreble && measure.sourceClef == "G2" {
		return "G2"
	}
	if song.Tracks[trackIndex].PercussionTrack {
		return "Neutral"
	}
	switch measure.Clef {
	case MeasureClefBass:
		return "F4"
	case MeasureClefTenor:
		return "C4"
	case MeasureClefAlto:
		return "C3"
	}
	track := &song.Tracks[trackIndex]
	if track.ChannelIndex >= 0 && track.ChannelIndex < len(song.Channels) {
		program := song.Channels[track.ChannelIndex].Instrument
		if program >= 32 && program <= 39 {
			return "F4"
		}
	}
	return "G2"
}

func gp8Octave(value Octave) string {
	switch value {
	case OctaveOttava:
		return "8va"
	case OctaveQuindicesima:
		return "15ma"
	case OctaveOttavaBassa:
		return "8vb"
	case OctaveQuindicesimaBassa:
		return "15mb"
	default:
		return ""
	}
}

func gp8HarmonicType(kind HarmonicType) string {
	switch kind {
	case HarmonicTypeNatural:
		return "Natural"
	case HarmonicTypeArtificial:
		return "Artificial"
	case HarmonicTypePinch:
		return "Pinch"
	case HarmonicTypeTapped:
		return "Tap"
	case HarmonicTypeSemi:
		return "Semi"
	case HarmonicTypeFeedback:
		return "Feedback"
	default:
		return ""
	}
}
