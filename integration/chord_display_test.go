// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"reflect"
	"strings"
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
				if pos == [2]int{7, 0} && (after == nil || len(after.Barres) != 3 || after.Barres[0].Fret != 1 || after.Barres[1].Fret != 2 || after.Barres[2].Fret != 3) {
					t.Errorf("barre order changed at bar 7: %+v", after)
				}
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
	data := boundaryExport(t, s)
	if strings.Count(boundaryGPIF(t, data), `<Chord><![CDATA[0]]></Chord>`) != 2 {
		t.Fatal("missing native staff chord references")
	}
	var wire struct {
		Staves []struct {
			Properties []struct {
				Name  string `xml:"name,attr"`
				Items []struct {
					Name string `xml:"name,attr"`
				} `xml:"Items>Item"`
			} `xml:"Properties>Property"`
		} `xml:"Tracks>Track>Staves>Staff"`
	}
	if err := xml.Unmarshal([]byte(boundaryGPIF(t, data)), &wire); err != nil {
		t.Fatal(err)
	}
	if len(wire.Staves) != 2 {
		t.Fatal("expected two staves")
	}
	for i, staff := range wire.Staves {
		count := 0
		for _, p := range staff.Properties {
			if p.Name == "DiagramCollection" {
				for _, item := range p.Items {
					if item.Name == chord.Name {
						count++
					}
				}
			}
		}
		if count != 1 {
			t.Errorf("staff %d has %d definitions of shared chord", i, count)
		}
	}
	after := boundaryParse(t, data)
	for i, staff := range after.Tracks[0].Staves {
		got := staff.Measures[0].Voices[0].Beats[0].Effect.Chord
		if got == nil || got.Name != chord.Name || len(got.Strings) != 6+i {
			t.Errorf("wrong width for staff %d", i)
		}
	}
}

func TestGP3BarreDisplay(t *testing.T) {
	song := nativeFixture(t, "gp3/Chords.gp3")
	chord := func(s *gp.Song) *gp.Chord {
		return s.Tracks[0].Measures[1].Voices[0].Beats[1].Effect.Chord
	}
	before := chord(song)
	raw := append([]gp.Barre(nil), before.Barres...)
	data, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	after := chord(boundaryParse(t, data))
	if len(raw) == 0 || !reflect.DeepEqual(before.Barres, raw) || !reflect.DeepEqual(before.Strings, after.Strings) || len(after.Barres) != 0 || after.Fingerings != nil {
		t.Errorf("GP3 chord has invented positions or lost string states: %+v", after)
	}
	found := false
	for _, e := range report.Entries {
		if e.Code == "gp8.omit.gp3-chord-barres" {
			found = true
		}
	}
	if !found {
		t.Error("no GP3 barre omission report")
	}
	show := false
	before.ShowFingering = &show
	if got := chord(boundaryParse(t, boundaryExport(t, song))).Barres; len(got) != 0 {
		t.Errorf("hidden fingerings added positions %v", got)
	}
	show = true
	want := []gp.Barre{{Fret: 5, Start: 3, End: 4}}
	if got := chord(boundaryParse(t, boundaryExport(t, song))).Barres; !reflect.DeepEqual(got, want) {
		t.Errorf("requested positions %v, want %v", got, want)
	}
	before.ShowFingering = nil
	before.Barres = want
	if got := chord(boundaryParse(t, boundaryExport(t, song))).Barres; !reflect.DeepEqual(got, want) {
		t.Errorf("edited positions %v, want %v", got, want)
	}
}

func TestGP5MixedDiagramLists(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/hide-diagrams.gp5")
	if err != nil {
		t.Fatal(err)
	}
	chord := func(s *gp.Song, i int) *gp.Chord { return s.Tracks[i].Measures[0].Voices[0].Beats[0].Effect.Chord }
	check := func(want bool) {
		t.Helper()
		data := boundaryExport(t, song)
		if strings.Count(boundaryGPIF(t, data), `baseFret="0"`) != 2 {
			t.Error("expected both open chord diagrams to specify their base fret")
		}
		got := boundaryParse(t, data)
		for i := range got.Tracks {
			before, after := chord(song, i), chord(got, i)
			if after == nil || (after.ShowDiagram == nil || *after.ShowDiagram) != (want || i == 1) || before.Name != after.Name || !reflect.DeepEqual(before.Fingerings, after.Fingerings) {
				t.Errorf("track %d diagram changed: %+v", i, after)
			}
		}
	}
	check(true)
	if chord(song, 0).ShowDiagram != nil {
		t.Fatal("export mutated chord")
	}
	show := false
	chord(song, 0).ShowDiagram = &show
	check(false)
	show = true
	chord(song, 0).ShowDiagram = &show
	check(true)
	chord(song, 0).ShowDiagram = nil
	song.Style = &gp.ScoreStyle{ChordDiagramsOnTop: &show}
	check(true)
	song.Style = nil
	song.Tracks[0].Settings.DiagramInScore = true
	check(true)
}

func TestOpenStringsAboveNut(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp4/Chords.gp4")
	if err != nil {
		t.Fatal(err)
	}
	out := boundaryExport(t, song)
	if strings.Contains(boundaryGPIF(t, out), `fret="-`) {
		t.Fatal("negative diagram frets drop open strings when Guitar Pro reopens the file")
	}
	got := boundaryParse(t, out).Tracks[0].Measures[4].Voices[0].Beats[0].Effect.Chord
	if got == nil || got.FirstFret == nil || *got.FirstFret != 5 || !reflect.DeepEqual(got.Strings, []int8{6, 5, 0, 0, 0, 8}) {
		t.Fatalf("changed shifted diagram: %+v", got)
	}
}

func TestSavedChordLibrary(t *testing.T) {
	for _, tc := range []struct {
		path, first string
		want        int
	}{{"gp6/chords.gpx", "C", 12}, {"gp7/chords-duplicates.gp", "C", 2}, {"gp7/timer.gp", "c", 1}, {"gp8/show-diagrams-in-score.gp", "C", 1}} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			for range 2 {
				data := boundaryExport(t, s)
				var score struct {
					Properties []struct {
						Name  string `xml:"name,attr"`
						Items []struct {
							Name    string `xml:"name,attr"`
							Diagram struct {
								Strings   int        `xml:"stringCount,attr"`
								Positions []struct{} `xml:"Fingering>Position"`
							} `xml:"Diagram"`
						} `xml:"Items>Item"`
					} `xml:"Tracks>Track>Staves>Staff>Properties>Property"`
				}
				if err := xml.Unmarshal([]byte(boundaryGPIF(t, data)), &score); err != nil {
					t.Fatal(err)
				}
				count := 0
				for _, p := range score.Properties {
					if p.Name != "DiagramWorkingSet" {
						continue
					}
					count += len(p.Items)
					if len(p.Items) == 0 || p.Items[0].Name != tc.first || p.Items[0].Diagram.Strings != 6 || len(p.Items[0].Diagram.Positions) == 0 {
						t.Fatalf("lost first library diagram in %s", tc.path)
					}
				}
				if count != tc.want {
					t.Fatalf("saved diagrams %d, want %d", count, tc.want)
				}
				s = boundaryParse(t, data)
			}
		})
	}
}

func TestLegacyAutomaticChordFingering(t *testing.T) {
	data := mustReadFixture(t, "../testdata/gp5/hide-diagrams.gp5")
	// The C shape's six strings and unused slot precede the fingering table.
	var pattern bytes.Buffer
	if err := binary.Write(&pattern, binary.LittleEndian, []int32{0, 1, 0, 2, 3, -1}); err != nil {
		t.Fatal(err)
	}
	start := bytes.Index(data, pattern.Bytes())
	if start < 0 || start+60 > len(data) || data[start+59] != 0 {
		t.Fatal("missing automatic GP5 chord")
	}
	clear(data[start+52 : start+59])
	s := boundaryParse(t, data)
	chord := func(s *gp.Song) *gp.Chord { return s.Tracks[0].Measures[0].Voices[0].Beats[0].Effect.Chord }
	after := chord(boundaryParse(t, boundaryExport(t, s)))
	want := []gp.Fingering{gp.FingeringOpen, gp.FingeringIndex, gp.FingeringOpen, gp.FingeringMiddle, gp.FingeringAnnular, gp.FingeringOpen}
	if !reflect.DeepEqual(after.Fingerings, want) || chord(s).Fingerings[1] != gp.FingeringThumb {
		t.Fatalf("auto fingers %v, source %v", after.Fingerings, chord(s).Fingerings)
	}
	want[1], want[3] = gp.FingeringMiddle, gp.FingeringIndex
	chord(s).Fingerings = want
	if got := chord(boundaryParse(t, boundaryExport(t, s))).Fingerings; !reflect.DeepEqual(got, want) {
		t.Fatalf("edited fingering %v", got)
	}
}
