// SPDX-License-Identifier: MIT

package goguitarpro

import "slices"

// NoteAccidentalMode selects the authored enharmonic spelling of a note.
// It does not change the numeric sounding pitch.
type NoteAccidentalMode uint8

const (
	// NoteAccidentalDefault selects spelling from the key during export.
	// GPIF stores concrete pitch names; reparsing returns the resolved mode.
	NoteAccidentalDefault NoteAccidentalMode = iota
	// NoteAccidentalNatural requests a natural note name.
	NoteAccidentalNatural
	// NoteAccidentalSharp requests a note name with one sharp.
	NoteAccidentalSharp
	// NoteAccidentalDoubleSharp requests a note name with two sharps.
	NoteAccidentalDoubleSharp
	// NoteAccidentalFlat requests a note name with one flat.
	NoteAccidentalFlat
	// NoteAccidentalDoubleFlat requests a note name with two flats.
	NoteAccidentalDoubleFlat
)

func accidentalToken(mode NoteAccidentalMode) (string, bool) {
	switch mode {
	case NoteAccidentalDefault, NoteAccidentalNatural:
		return "", true
	case NoteAccidentalSharp:
		return "#", true
	case NoteAccidentalDoubleSharp:
		return "x", true
	case NoteAccidentalFlat:
		return "b", true
	case NoteAccidentalDoubleFlat:
		return "bb", true
	default:
		return "", false
	}
}

func accidentalMode(token *string) (NoteAccidentalMode, bool) {
	if token == nil {
		return NoteAccidentalDefault, true
	}
	switch *token {
	case "":
		return NoteAccidentalNatural, true
	case "#":
		return NoteAccidentalSharp, true
	case "x":
		return NoteAccidentalDoubleSharp, true
	case "b":
		return NoteAccidentalFlat, true
	case "bb":
		return NoteAccidentalDoubleFlat, true
	default:
		return NoteAccidentalDefault, false
	}
}

func accidentalSemitones(mode NoteAccidentalMode) int64 {
	switch mode {
	case NoteAccidentalSharp:
		return 1
	case NoteAccidentalDoubleSharp:
		return 2
	case NoteAccidentalFlat:
		return -1
	case NoteAccidentalDoubleFlat:
		return -2
	default:
		return 0
	}
}

func spelledPitch(midi int64, mode NoteAccidentalMode) (gpifPitch, bool) {
	token, valid := accidentalToken(mode)
	if !valid {
		return gpifPitch{}, false
	}
	natural := midi - accidentalSemitones(mode)
	chroma := (natural%12 + 12) % 12
	steps := map[int64]string{0: "C", 2: "D", 4: "E", 5: "F", 7: "G", 9: "A", 11: "B"}
	step, valid := steps[chroma]
	if !valid {
		return gpifPitch{}, false
	}
	octave := (natural - chroma) / 12
	if octave < -1 || octave > 11 {
		return gpifPitch{}, false
	}
	return gpifPitch{Step: step, Accidental: &token, Octave: int(octave)}, true
}

func octavePitch(octave Octave) int64 {
	switch octave {
	case OctaveOttava:
		return 12
	case OctaveOttavaBassa:
		return -12
	case OctaveQuindicesima:
		return 24
	case OctaveQuindicesimaBassa:
		return -24
	default:
		return 0
	}
}

func writtenNoteMIDI(staff *Staff, measure *Measure, beat *Beat, note *Note) int64 {
	return soundingNoteMIDI(staff, note) - int64(staff.DisplayTranspositionPitch) - octavePitch(measure.ClefOctave) - octavePitch(beat.Octave)
}

func accidentalContextLimit(staff *Staff, note *Note) string {
	if staff.PercussionTrack {
		return "percussion notation does not retain an authored pitched accidental mode"
	}
	if staff.TranspositionPitch != 0 {
		return "GP8 omits the sounding transposition needed to realize the authored accidental spelling"
	}
	if h := note.Effect.Harmonic; h != nil && h.Kind == HarmonicTypeNatural {
		// Guitar Pro spells the touched fret, not the sounding overtone.
		fret := h.exactFret()
		mapped, known := mappedHarmonicFret(int(note.Value))
		if note.String <= 0 || int(note.String) > len(staff.Strings) || fret == nil ||
			(*fret != float64(note.Value) && (!known || *fret != mapped)) {
			return "natural-harmonic spelling requires a matching string fret and harmonic position"
		}
	}
	return ""
}

func gpifAuthoredAccidental(properties []gpifProperty) (NoteAccidentalMode, *gpifProperty) {
	var selected *gpifProperty
	transposed := false
	for _, p := range properties {
		if p.Name == "TransposedPitch" {
			selected = &p
			transposed = true
		} else if p.Name == "ConcertPitch" && !transposed {
			selected = &p
		}
	}
	if selected == nil || selected.Pitch == nil {
		return NoteAccidentalDefault, selected
	}
	mode, _ := accidentalMode(selected.Pitch.Accidental)
	return mode, selected
}

// This immutable source receipt keeps an authored notation coordinate system
// without adding a second public pitch authority. Any relevant public edit
// invalidates it, so the writer then derives spelling from the edited model.
type noteAccidentalSource struct {
	mode                    NoteAccidentalMode
	propertyName            string
	pitch, concert          *noteAccidentalPitch
	value                   int16
	stringNumber            int8
	tuning                  []GuitarString
	partialOffset           int64
	capo, sounding, display int32
	clef, octave            Octave
}

func (note *Note) sourceAccidental(staff *Staff, measure *Measure, beat *Beat) *noteAccidentalSource {
	source := note.accidentalSource
	if source == nil || source.mode != note.AccidentalMode || source.value != note.Value || source.stringNumber != note.String ||
		source.capo != staff.CapoFret || source.partialOffset != partialCapoOffset(staff, note) || source.sounding != staff.TranspositionPitch || source.display != staff.DisplayTranspositionPitch ||
		source.clef != measure.ClefOctave || source.octave != beat.Octave || !slices.Equal(source.tuning, staff.Strings) {
		return nil
	}
	return source
}

// noteAccidentalPitch is immutable source spelling, not a public pitch authority.
type noteAccidentalPitch struct {
	step       string
	accidental *string
	octave     int
}

func rememberAccidentalPitch(pitch *gpifPitch) *noteAccidentalPitch {
	if pitch == nil {
		return nil
	}
	copied := &noteAccidentalPitch{step: pitch.Step, octave: pitch.Octave}
	if pitch.Accidental != nil {
		value := *pitch.Accidental
		copied.accidental = &value
	}
	return copied
}

func (pitch *noteAccidentalPitch) gpif() *gpifPitch {
	if pitch == nil {
		return nil
	}
	return &gpifPitch{Step: pitch.step, Accidental: pitch.accidental, Octave: pitch.octave}
}

func (note *Note) rememberAccidentalSource(property gpifProperty, concert *gpifPitch, staff *Staff, measure *Measure, beat *Beat) {
	note.accidentalSource = &noteAccidentalSource{mode: note.AccidentalMode, propertyName: property.Name,
		pitch: rememberAccidentalPitch(property.Pitch), concert: rememberAccidentalPitch(concert),
		value: note.Value, stringNumber: note.String, tuning: slices.Clone(staff.Strings), partialOffset: partialCapoOffset(staff, note), capo: staff.CapoFret, sounding: staff.TranspositionPitch,
		display: staff.DisplayTranspositionPitch, clef: measure.ClefOctave, octave: beat.Octave}
}

func validateNoteAccidental(staff *Staff, measure *Measure, beat *Beat, note *Note, percussion bool, location ScoreLocation, diagnostics *[]ScoreDiagnostic) {
	if _, valid := accidentalToken(note.AccidentalMode); !valid {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: "score.note.accidental-mode", Kind: ScoreDiagnosticValue, Location: location, Reason: "note accidental mode is not defined"})
		return
	}
	if percussion || note.AccidentalMode == NoteAccidentalDefault || accidentalContextLimit(staff, note) != "" {
		return
	}
	if note.sourceAccidental(staff, measure, beat) != nil {
		return
	}
	if _, valid := spelledPitch(writtenNoteMIDI(staff, measure, beat, note), note.AccidentalMode); !valid {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: "score.note.accidental-pitch", Kind: ScoreDiagnosticValue, Location: location, Reason: "authored accidental cannot spell the written numeric pitch within GPIF octave bounds"})
	}
}
