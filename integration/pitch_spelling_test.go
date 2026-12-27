// SPDX-License-Identifier: MIT

package integration_test

import (
	"reflect"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8AuthoredAccidentals(t *testing.T) {
	for _, test := range []struct {
		mode gp.NoteAccidentalMode
		midi int16
	}{
		{gp.NoteAccidentalDefault, 61}, {gp.NoteAccidentalNatural, 60}, {gp.NoteAccidentalSharp, 61}, {gp.NoteAccidentalFlat, 61}, {gp.NoteAccidentalDoubleSharp, 62}, {gp.NoteAccidentalDoubleFlat, 60},
	} {
		s := accidentalPublicSong(t)
		notes := s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes
		for i := range notes {
			notes[i].String = int8(i + 1)
			notes[i].Value = test.midi - 60
			notes[i].Velocity = 47
			notes[i].AccidentalMode = test.mode
		}
		if ds := gp.ValidateSong(s); len(ds) != 0 {
			t.Fatalf("mode %v rejected %#v", test.mode, ds)
		}
		before := append([]gp.Note(nil), notes...)
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
		if err != nil || len(report.Entries) != 0 {
			t.Fatalf("mode %v export %v %#v", test.mode, err, report)
		}
		parsed, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes
		for _, note := range got {
			wantMode := test.mode
			if wantMode == gp.NoteAccidentalDefault {
				wantMode = gp.NoteAccidentalSharp
			}
			if note.AccidentalMode != wantMode || note.Value != test.midi-60 || note.String == 0 {
				t.Fatalf("mode %v changed %#v", test.mode, note)
			}
		}
		if !reflect.DeepEqual(before, notes) {
			t.Fatal("export mutated notes")
		}
	}
}

func TestGP8EnharmonicChordEdits(t *testing.T) {
	s := accidentalPublicSong(t)
	notes := s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes
	for i := range notes {
		notes[i].String = int8(i + 1)
		notes[i].Value = 1
		notes[i].Velocity = 47
	}
	notes[0].AccidentalMode = gp.NoteAccidentalSharp
	notes[1].AccidentalMode = gp.NoteAccidentalFlat
	for _, clear := range []bool{false, true} {
		if clear {
			notes[0].AccidentalMode = gp.NoteAccidentalDefault
			notes[1].AccidentalMode = gp.NoteAccidentalDoubleFlat
			notes[1].Value = 0
		}
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
		if err != nil || len(report.Entries) != 0 {
			t.Fatalf("edited chord %v %#v", err, report)
		}
		got, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		for i, n := range got.Tracks[0].Measures[0].Voices[0].Beats[1].Notes {
			wantMode := notes[i].AccidentalMode
			if wantMode == gp.NoteAccidentalDefault {
				wantMode = gp.NoteAccidentalSharp
			}
			if n.AccidentalMode != wantMode || n.Value != notes[i].Value {
				t.Fatalf("spelling or pitch changed %#v", n)
			}
		}
	}
}

func TestGP8AccidentalContradictions(t *testing.T) {
	for _, test := range []struct {
		mode gp.NoteAccidentalMode
		midi int16
	}{{gp.NoteAccidentalNatural, 61}, {gp.NoteAccidentalSharp, 62}, {gp.NoteAccidentalFlat, 60}, {gp.NoteAccidentalDoubleSharp, 60}, {gp.NoteAccidentalDoubleFlat, 61}, {gp.NoteAccidentalMode(255), 60}} {
		s := accidentalPublicSong(t)
		note := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		note.String = 1
		note.Value = test.midi - 60
		note.AccidentalMode = test.mode
		if ds := gp.ValidateSong(s); len(ds) == 0 {
			t.Fatalf("mode%v pitch%d accepted", test.mode, test.midi)
		}
		if data, _, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{}); err == nil || len(data) != 0 {
			t.Fatalf("contradiction exported mode%v pitch%d", test.mode, test.midi)
		}
	}
}

func accidentalPublicSong(t *testing.T) *gp.Song {
	t.Helper()
	s := dynamicPolicySong(t, 47, false)
	for i := range s.Tracks[0].Staves[0].Strings {
		s.Tracks[0].Staves[0].Strings[i].Value = 60
	}
	return s
}

func TestGP8AccidentalSwapPolicy(t *testing.T) {
	s := accidentalPublicSong(t)
	notes := s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes
	for i := range notes {
		notes[i].Velocity = 47
	}
	notes[0].Value = 1
	notes[0].AccidentalMode = gp.NoteAccidentalFlat
	notes[0].SwapAccidentals = true
	want := gp.PreflightExport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if len(want.Entries) != 1 || want.Entries[0].Code != "gp8.omit.swap-accidentals" || want.Entries[0].Location.Beat != 1 || want.Entries[0].Location.Note != 0 {
		t.Fatalf("swap report %#v", want)
	}
	for _, allow := range [][]string{nil, {"gp8.omit.harmonic-pitch"}, {"gp8.omit.swap-accidentals"}} {
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true, AllowedCodes: allow}})
		if !reflect.DeepEqual(report, want) {
			t.Fatal("preflight differs from export")
		}
		if len(allow) == 0 || allow[0] != "gp8.omit.swap-accidentals" {
			if err == nil || len(data) != 0 {
				t.Fatal("unapproved swap loss")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		note := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		if note.AccidentalMode != gp.NoteAccidentalFlat || note.Value != 1 || note.SwapAccidentals {
			t.Fatalf("typed and legacy spelling reconciliation %#v", note)
		}
	}
}

func TestGP8AccidentalWrittenPitchBounds(t *testing.T) {
	for _, offset := range []int32{-96, -84, -72, 72, 84, 96} {
		song := accidentalPublicSong(t)
		song.Tracks[0].Staves[0].DisplayTranspositionPitch = offset
		for i := range song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes {
			song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[i].Velocity = 47
		}
		note := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		note.String, note.Value, note.AccidentalMode = 1, 0, gp.NoteAccidentalNatural
		before := *note
		valid := offset == -72 || offset == 72
		diagnostics := gp.ValidateSong(song)
		data, _, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
		if valid {
			if len(diagnostics) != 0 || err != nil {
				t.Fatalf("boundary offset %d: %v, %v", offset, diagnostics, err)
			}
			if _, parseErr := gp.ParseWithOptions(data, gp.ParseOptions{Strict: true, StrictKinds: []gp.ParseDiagnosticKind{gp.ParseDiagnosticInvalidData}}); parseErr != nil {
				t.Fatalf("boundary offset %d emits invalid pitch: %v", offset, parseErr)
			}
		} else if len(diagnostics) != 1 || diagnostics[0].Code != "score.note.accidental-pitch" || diagnostics[0].Location.Beat != 1 || diagnostics[0].Location.Note != 0 || err == nil || len(data) != 0 {
			t.Fatalf("invalid offset %d accepted: %v, %v", offset, diagnostics, err)
		}
		if !reflect.DeepEqual(before, *note) || song.Tracks[0].Staves[0].DisplayTranspositionPitch != offset {
			t.Fatal("validation or export changed authored pitch")
		}
	}
}

func TestNaturalHarmonicSpelling(t *testing.T) {
	for _, tc := range []struct {
		value int16
		fret  float64
	}{{5, 5}, {2, 2.4}} {
		song := accidentalPublicSong(t)
		song.Tracks[0].Staves[0].Strings[0].Value = 61 - int8(tc.value)
		n := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		fret := tc.fret
		n.String, n.Value, n.AccidentalMode = 1, tc.value, gp.NoteAccidentalFlat
		n.Effect.Harmonic = &gp.HarmonicEffect{Kind: gp.HarmonicTypeNatural, FretFloat: &fret}
		result := boundaryParse(t, boundaryExport(t, song))
		got := result.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		if got.Value != tc.value || got.AccidentalMode != gp.NoteAccidentalFlat || got.Effect.Harmonic == nil || got.Effect.Harmonic.Kind != gp.HarmonicTypeNatural {
			t.Errorf("natural harmonic lost fret spelling: fret %d mode %d", got.Value, got.AccidentalMode)
		}
	}
}
