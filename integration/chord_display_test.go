// SPDX-License-Identifier: MIT

package integration_test

import (
	"reflect"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestChordDisplayPublicOwnership(t *testing.T) {
	data := mustReadFixture(t, "../testdata/gp8/chord-display.gp")
	parsed, err := gp.ParseWithOptions(data, gp.ParseOptions{Strict: true})
	if err != nil {
		t.Fatal(err)
	}
	song := parsed.Song
	for st := range song.Tracks[0].Staves {
		for n := 0; n < 8; n++ {
			chord := song.Tracks[0].Staves[st].Measures[n/4].Voices[0].Beats[n%4].Effect.Chord
			flags := n
			if st == 1 {
				flags = 7 - n
			}
			if chord.ShowName == nil || chord.ShowDiagram == nil || chord.ShowFingering == nil {
				t.Fatal("missing display values")
			}
			if *chord.ShowName != (flags&1 != 0) || *chord.ShowDiagram != (flags&2 != 0) || *chord.ShowFingering != (flags&4 != 0) {
				t.Fatalf("staff %d chord %d flags changed", st, n)
			}
		}
	}
	first := song.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[0].Effect.Chord
	repeated := song.Tracks[0].Staves[0].Measures[2].Voices[0].Beats[2].Effect.Chord
	opposite := song.Tracks[0].Staves[1].Measures[0].Voices[0].Beats[0].Effect.Chord
	*first.ShowName = true
	*first.ShowDiagram = true
	*first.ShowFingering = true
	if *repeated.ShowName || *repeated.ShowDiagram || *repeated.ShowFingering || !*opposite.ShowName {
		t.Fatal("display fields alias another occurrence")
	}
	song.Version = gp.Version{}
	song.Tracks[0].Settings = gp.TrackSettings{Notation: true}
	before := append([]int8(nil), first.Strings...)
	exported, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
	if err != nil || len(report.Entries) != 0 {
		t.Fatalf("strict export: %v %#v", err, report)
	}
	got, err := gp.Parse(exported)
	if err != nil {
		t.Fatal(err)
	}
	actual := got.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[0].Effect.Chord
	if !*actual.ShowName || !*actual.ShowDiagram || !*actual.ShowFingering || !reflect.DeepEqual(before, actual.Strings) {
		t.Fatal("edited display or chord contents changed")
	}
}

func TestNameOnlyChordKeepsDiagramAbsent(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp8/chord-display.gp")
	if err != nil {
		t.Fatal(err)
	}
	for _, enable := range []bool{false, true} {
		chord := song.Tracks[0].Staves[0].Measures[2].Voices[0].Beats[1].Effect.Chord
		if chord == nil || chord.FirstFret != nil || len(chord.Strings) != 0 {
			t.Fatalf("expected a name-only chord, got %+v", chord)
		}
		*chord.ShowDiagram = enable
		data, err := gp.Export(song, gp.ExportFormatGP8)
		if err != nil {
			t.Fatal(err)
		}
		result, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := result.Tracks[0].Staves[0].Measures[2].Voices[0].Beats[1].Effect.Chord
		if got == nil || got.Name != chord.Name || *got.ShowDiagram != enable || (got.FirstFret != nil) != enable || (len(got.Strings) > 0) != enable {
			t.Fatalf("show diagram %v, got %+v", enable, got)
		}
	}
}

func TestLegacyChordFingeringsWithinBarre(t *testing.T) {
	for _, tc := range []struct {
		path      string
		locations [][2]int
	}{
		{"../testdata/gp4/Chords.gp4", [][2]int{{1, 1}, {2, 1}, {6, 1}, {7, 0}}},
		{"../testdata/gp5/Demo v5.gp5", [][2]int{{5, 0}, {11, 0}}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			song, err := gp.ParseFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			wire, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, entry := range report.Entries {
				if entry.Code == "gp8.omit.chord-diagram-conflict" {
					found = true
				}
			}
			if !found {
				t.Fatal("unrepresentable barre endpoints were not reported")
			}
			result := boundaryParse(t, wire)
			for _, pos := range tc.locations {
				chord := func(s *gp.Song) *gp.Chord { return s.Tracks[0].Measures[pos[0]].Voices[0].Beats[pos[1]].Effect.Chord }
				before, after := chord(song), chord(result)
				if before == nil || after == nil || len(before.Fingerings) == 0 || !reflect.DeepEqual(before.Fingerings, after.Fingerings) || !reflect.DeepEqual(before.Strings, after.Strings) {
					t.Errorf("lost fret or finger assignment at bar %d beat %d", pos[0], pos[1])
				}
			}
		})
	}
}

func TestGP3ChordWithoutDiagram(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp3/mix-table-events.gp3")
	if err != nil {
		t.Fatal(err)
	}
	c := song.Tracks[0].Measures[3].Voices[0].Beats[0].Effect.Chord
	if c == nil || c.Name != "C" || len(c.Strings) != 0 || c.FirstFret != nil || c.Length != 0 {
		t.Fatal("GP3 includes no diagram slots")
	}
	native, err := gp.ParseFile("../conformance/capabilities/evidence/guitar-pro-native/original-native.gp")
	if err != nil {
		t.Fatal(err)
	}
	want := native.Tracks[0].Measures[3].Voices[0].Beats[0].Effect.Chord
	got := boundaryParse(t, boundaryExport(t, song)).Tracks[0].Measures[3].Voices[0].Beats[0].Effect.Chord
	if got == nil || want == nil || got.Name != want.Name || !reflect.DeepEqual(got.Strings, want.Strings) || !reflect.DeepEqual(got.FirstFret, want.FirstFret) || !reflect.DeepEqual(got.ShowDiagram, want.ShowDiagram) || !reflect.DeepEqual(got.ShowFingering, want.ShowFingering) {
		t.Fatal("GP3 diagram defaults disagree with native GP8 save")
	}
}

func TestSharedChordUsesOwningStaffWidth(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp8/chord-display.gp")
	if err != nil {
		t.Fatal(err)
	}
	staves := s.Tracks[0].Staves
	staves[1].Strings = append(staves[1].Strings, gp.GuitarString{Number: 7, Value: 35})
	chord := &gp.Chord{Name: "Shared"}
	for i := range staves {
		staves[i].Measures[0].Voices[0].Beats[0].Effect.Chord = chord
	}
	after := boundaryParse(t, boundaryExport(t, s))
	for i, staff := range after.Tracks[0].Staves {
		got := staff.Measures[0].Voices[0].Beats[0].Effect.Chord
		if got == nil || got.Name != chord.Name || len(got.Strings) != 6+i {
			t.Errorf("wrong width for staff %d", i)
		}
	}
}

func TestGP3BarreSoundingPositions(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp3/Chords.gp3")
	if err != nil {
		t.Fatal(err)
	}
	after := boundaryParse(t, boundaryExport(t, song))
	for _, tc := range []struct {
		bar, beat int
		want      []gp.Barre
	}{
		{1, 1, []gp.Barre{{Fret: 5, Start: 3, End: 4}}},
		{6, 1, []gp.Barre{{Fret: 2, Start: 4, End: 5}, {Fret: 4, Start: 1, End: 3}}},
	} {
		c := after.Tracks[0].Measures[tc.bar].Voices[0].Beats[tc.beat].Effect.Chord
		if c == nil || !reflect.DeepEqual(c.Barres, tc.want) {
			t.Errorf("lost GP3 barre at bar %d beat %d", tc.bar, tc.beat)
		}
	}
}
