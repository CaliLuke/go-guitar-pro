// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

// automaticPitch resolves an unspecified spelling against the key signature.
// The resulting records are required by Guitar Pro even for automatic notes.
func automaticPitch(midi int64, key KeySignature) (gpifPitch, bool) {
	steps := [...]string{"C", "D", "E", "F", "G", "A", "B"}
	naturals := [...]int64{0, 2, 4, 5, 7, 9, 11}
	for i, step := range steps {
		delta := keyStepAlteration(step, key)
		if (midi-naturals[i]-delta)%12 != 0 {
			continue
		}
		octave := (midi - naturals[i] - delta) / 12
		if octave < -1 || octave > 11 {
			continue
		}
		token := ""
		if delta < 0 {
			token = "b"
		} else if delta > 0 {
			token = "#"
		}
		return gpifPitch{Step: step, Accidental: &token, Octave: int(octave)}, true
	}
	preferred := NoteAccidentalSharp
	if key.Key < 0 {
		preferred = NoteAccidentalFlat
	}
	for _, mode := range []NoteAccidentalMode{NoteAccidentalNatural, preferred} {
		if pitch, ok := spelledPitch(midi, mode); ok {
			return pitch, true
		}
	}
	return gpifPitch{}, false
}

func (builder *gp8Builder) nativeNotePitch(note *Note) ([]gpifProperty, int, error) {
	concert, written, concertMIDI, err := gp8NotePitches(builder.spellingStaff, builder.spellingMeasure, builder.spellingBeat, note, builder.spellingKey)
	if err != nil {
		return nil, 0, err
	}
	return []gpifProperty{{Name: "ConcertPitch", Pitch: &concert}, {Name: "TransposedPitch", Pitch: &written}}, concertMIDI, nil
}

// Use the same written spelling for horizontal spacing and serialization.
func gp8NotePitches(staff *Staff, measure *Measure, beat *Beat, note *Note, key KeySignature) (gpifPitch, gpifPitch, int, error) {
	// Sounding transposition has an existing explicit omission. Derive metadata
	// from the actual exported tuning, capo and fret, never from an omitted offset.
	concertMIDI := soundingNoteMIDI(staff, note) + int64(staff.TranspositionPitch)
	if concertMIDI < 0 || concertMIDI > 127 || note.Value < 0 {
		return gpifPitch{}, gpifPitch{}, 0, fmt.Errorf("native pitch records cannot represent fret or pitch %d with concert MIDI %d", note.Value, concertMIDI)
	}
	writtenMIDI := concertMIDI - int64(staff.DisplayTranspositionPitch) - octavePitch(measure.ClefOctave) - octavePitch(beat.Octave)
	concert, concertOK := automaticPitch(concertMIDI, key)
	writtenKey := transposeKeySignature(key, staff.DisplayTranspositionPitch)
	written, writtenOK := automaticPitch(writtenMIDI, writtenKey)
	if note.AccidentalMode != NoteAccidentalDefault && accidentalContextLimit(staff, note) == "" {
		if source := note.sourceAccidental(staff, measure, beat); source != nil {
			if source.propertyName == "ConcertPitch" {
				concert, concertOK = *source.pitch.gpif(), true
				written, writtenOK = spelledPitch(writtenMIDI, note.AccidentalMode)
			} else {
				written, writtenOK = *source.pitch.gpif(), true
				if source.concert != nil {
					concert, concertOK = *source.concert.gpif(), true
				}
			}
		} else {
			written, writtenOK = spelledPitch(writtenMIDI, note.AccidentalMode)
		}
		// Reuse the selected spelling where both coordinates can express it.
		if source := note.sourceAccidental(staff, measure, beat); source == nil || (source.concert == nil && source.propertyName != "ConcertPitch") {
			if pitch, ok := spelledPitch(concertMIDI, note.AccidentalMode); ok {
				concert, concertOK = pitch, true
			}
		}
	}
	// A missing accidental leaves an unaltered step automatic. An empty
	// one explicitly forces a natural. Never drop a chromatic alteration
	// or a cancellation required by the key signature.
	if note.AccidentalMode == NoteAccidentalDefault {
		if automaticNatural(concert, key) {
			concert.Accidental = nil
		}
		if automaticNatural(written, writtenKey) {
			written.Accidental = nil
		}
	}
	if !concertOK || !writtenOK {
		return gpifPitch{}, gpifPitch{}, 0, fmt.Errorf("native pitch records cannot represent concert pitch %d and written pitch %d within GPIF octave bounds", concertMIDI, writtenMIDI)
	}
	return concert, written, int(concertMIDI), nil
}

func automaticNatural(pitch gpifPitch, key KeySignature) bool {
	return pitch.Accidental != nil && *pitch.Accidental == "" && keyStepAlteration(pitch.Step, key) == 0
}

func keyStepAlteration(step string, key KeySignature) int64 {
	order, count, delta := "FCGDAEB", int(key.Key), int64(1)
	if count < 0 {
		order, count, delta = "BEADGCF", -count, -1
	}
	for i := 0; i < count && i < len(order); i++ {
		if step == string(order[i]) {
			return delta
		}
	}
	return 0
}
