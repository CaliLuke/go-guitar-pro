// SPDX-License-Identifier: MIT

package integration_test

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"io/fs"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func nativeFixture(t *testing.T, path string) *gp.Song {
	t.Helper()
	s, err := gp.ParseFile("../testdata/" + path)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestNativeGraceRhythmOrder(t *testing.T) {
	s := nativeFixture(t, "gp7/grace-beats.gp")
	raw := textContractGPIF(t, boundaryExport(t, s))
	var doc struct {
		Beats []struct {
			Content string `xml:",innerxml"`
		} `xml:"Beats>Beat"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, b := range doc.Beats {
		if i := strings.Index(b.Content, "<GraceNotes>"); i >= 0 {
			found++
			if strings.Index(b.Content, "<Rhythm ") < i {
				t.Fatal("Guitar Pro resets the rhythm when it reads GraceNotes after Rhythm")
			}
		}
	}
	if found != 2 {
		t.Fatal(found)
	}
}

func TestNativeNameOnlyChordCollection(t *testing.T) {
	for _, path := range []string{"gp7/chord-no-diagram.gp", "gp8/chord-display.gp"} {
		t.Run(path, func(t *testing.T) {
			data := boundaryExport(t, nativeFixture(t, path))
			raw := textContractGPIF(t, data)
			var doc struct {
				Props []struct {
					Name  string `xml:"name,attr"`
					Items []struct {
						Diagram *struct{} `xml:"Diagram"`
					} `xml:"Items>Item"`
				} `xml:"Tracks>Track>Staves>Staff>Properties>Property"`
			}
			if err := xml.Unmarshal(raw, &doc); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, p := range doc.Props {
				for _, item := range p.Items {
					if item.Diagram == nil {
						if p.Name != "ChordCollection" {
							t.Errorf("name-only item in %s", p.Name)
						}
						found = true
					}
				}
			}
			if !found {
				t.Fatal("missing name-only chord")
			}
			if path == "gp7/chord-no-diagram.gp" && !bytes.Contains(raw, []byte(`<Degree interval="Third" alteration="Major"`)) {
				t.Fatal("lost chord degrees")
			}
		})
	}
}

func TestNativeLegacyGestures(t *testing.T) {
	s := nativeFixture(t, "gp3/Effects.gp3")
	b := s.Tracks[0].Measures[15].Voices[0].Beats
	if !b[0].Notes[0].Effect.Vibrato || b[0].Effect.Vibrato || b[2].Effect.VibratoStrength != gp.BeatVibratoWide {
		t.Error("finger and bar vibrato conflated")
	}
	s = nativeFixture(t, "gp4/Repeat.gp4")
	if s.MeasureHeaders[3].RepeatAlternative != 0xf0 {
		t.Error("last ending reused passes 1-3")
	}
	s = nativeFixture(t, "gp5/Wah-m.gp5")
	for i, b := range s.Tracks[0].Measures[2].Voices[0].Beats {
		want := gp.WahPedalOpen
		if i >= 4 {
			want = gp.WahPedalClosed
		}
		if b.Effect.WahPedal != want {
			t.Errorf("wah at %d = %d, want %d", i, b.Effect.WahPedal, want)
		}
	}
}

func TestNativeTrillPeriods(t *testing.T) {
	for i, speed := range []uint16{16, 32, 64} {
		raw := mustReadFixture(t, "../testdata/gp5/trills.gp5")
		raw[len(raw)-49] = byte(i + 1)
		song := boundaryParse(t, raw)
		data := boundaryExport(t, song)
		want := []string{"120", "60", "30"}[i]
		if !strings.Contains(string(textContractGPIF(t, data)), "<Int>"+want+"</Int>") {
			t.Errorf("missing trill period %s", want)
		}
		trill := boundaryParse(t, data).Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Trill
		if trill == nil || trill.Duration.Value != speed {
			t.Errorf("speed %d lost", speed)
		}
	}
}

func TestNativeTrackPerformance(t *testing.T) {
	song := nativeFixture(t, "gp7/grace-beats.gp")
	data := boundaryExport(t, song)
	for range 2 {
		raw := string(textContractGPIF(t, data))
		for _, tag := range []string{"<AutoBrush", "<PalmMute>0.3</PalmMute>", "<AutoAccentuation>0.2</AutoAccentuation>", "<PlayingStyle>StringedPick</PlayingStyle>"} {
			if !strings.Contains(raw, tag) {
				t.Error("missing " + tag)
			}
		}
		if strings.Contains(raw, "<UserTransposedPitchStemOrientation>") {
			t.Error("automatic stem forced by export")
		}
		data = boundaryExport(t, boundaryParse(t, data))
	}
}

func TestNativeBinaryNoteDynamics(t *testing.T) {
	s := nativeFixture(t, "gp5/Effects.gp5")
	beats := s.Tracks[0].Measures[2].Voices[0].Beats
	for i, want := range []int16{gp.Forte - gp.VelocityIncrement, gp.Forte, gp.Forte} {
		if beats[i].Dynamics != want {
			t.Errorf("beat %d dynamic %d, want %d", i, beats[i].Dynamics, want)
		}
	}
	demo := nativeFixture(t, "gp5/Demo v5.gp5")
	opening := demo.Tracks[0].Measures[0].Voices[0].Beats[0]
	if opening.Dynamics != gp.Forte || opening.Notes[2].Velocity != 127 {
		t.Errorf("chord dynamic %d, accent velocity %d", opening.Dynamics, opening.Notes[2].Velocity)
	}
}

func TestNativeBinaryContinuations(t *testing.T) {
	s := nativeFixture(t, "gp4/fade-to-black.gp4")
	note := func(track, bar, beat int) gp.Note {
		return s.Tracks[track].Measures[bar].Voices[0].Beats[beat].Notes[0]
	}
	if !note(0, 26, 0).Effect.LetRing || !note(4, 155, 0).Effect.PalmMute || !note(2, 9, 0).Effect.Vibrato {
		t.Error("lost a sustained effect at a bar line")
	}
	if !note(0, 25, 1).Effect.HammerDestination {
		t.Error("missing hammer destination")
	}
	if s.Tracks[0].Measures[0].Voices[0].Beats[0].Dynamics != gp.Forte-gp.VelocityIncrement {
		t.Error("binary rest dynamic should be MF")
	}
}

func TestNativeGPIFRendering(t *testing.T) {
	for _, tc := range []struct{ path, fragment string }{
		{"gp6/beaming-mode.gpx", "<AutoBrush"},
		{"gp7/brushes-ukulele.gp", `id="687931393"`},
		{"gp7/brushes.gp", `id="687935490"`},
		{"gp7/notation-legend.gp", "<Accent>2</Accent>"},
		{"gp7/numbered.gp", "<Fret>-5</Fret>"},
		{"gp5/Demo v5.gp5", "<PlayingStyle>StringedPick</PlayingStyle>"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			data := boundaryExport(t, s)
			if !bytes.Contains(textContractGPIF(t, data), []byte(tc.fragment)) {
				t.Errorf("missing %s", tc.fragment)
			}
			if _, err := gp.Parse(data); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestNativeLegacyTempoAndDynamics(t *testing.T) {
	for _, source := range []struct {
		path   string
		offset int
	}{{"gp3/Effects.gp3", 83}, {"gp4/Repeat.gp4", 120}} {
		raw := mustReadFixture(t, "../testdata/"+source.path)
		for _, bpm := range []uint32{360, 361, 400} {
			binary.LittleEndian.PutUint32(raw[source.offset:], bpm)
			s := boundaryParse(t, raw)
			result := boundaryParse(t, boundaryExport(t, s))
			want := gp.BPM(bpm)
			if bpm > 360 {
				want = 120
			}
			if s.InitialTempo.Value != gp.BPM(bpm) || result.InitialTempo.Value != want {
				t.Errorf("%s opening %v exported as %v", source.path, bpm, result.InitialTempo)
			}
		}
	}
	gp4 := nativeFixture(t, "gp4/accentuations.gp4")
	if gp4.Tracks[0].Measures[0].Voices[0].Beats[1].Dynamics != gp.Forte-gp.VelocityIncrement {
		t.Error("GP4 normal accent must compensate two steps")
	}
	gp6 := nativeFixture(t, "gp6/notes.gpx")
	b := gp6.Tracks[0].Measures[0].Voices[0].Beats
	if b[4].Status != gp.BeatStatusRest || b[4].Dynamics != gp.Forte {
		t.Error("GP6 rest should continue the previous dynamic")
	}
}

func TestNativeSharedRouting(t *testing.T) {
	s := nativeFixture(t, "gp7/canon-audio-track.gp")
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		c := song.Channels[song.Tracks[2].ChannelIndex]
		if c.Channel != 4 || c.EffectChannel != 4 {
			t.Errorf("shared channel became %d/%d", c.Channel, c.EffectChannel)
		}
	}
}

func TestNativeGraceVelocityAuthority(t *testing.T) {
	raw := mustReadFixture(t, "../testdata/gp3/grace.gp3")
	s := boundaryParse(t, raw)
	grace := func(song *gp.Song) *gp.GraceEffect {
		t.Helper()
		for _, b := range song.Tracks[0].Measures[0].Voices[0].Beats {
			for _, n := range b.Notes {
				if len(n.Effect.Graces) > 0 {
					return &n.Effect.Graces[0]
				}
			}
		}
		t.Fatal("missing grace")
		return nil
	}
	g := grace(s)
	if g.Velocity != gp.Forte {
		t.Fatalf("binary grace velocity %d", g.Velocity)
	}
	if got := grace(boundaryParse(t, boundaryExport(t, s))).Velocity; got != gp.Forte-gp.VelocityIncrement {
		t.Errorf("native grace marking %d", got)
	}
	g.Velocity = gp.Forte + gp.VelocityIncrement
	if got := grace(boundaryParse(t, boundaryExport(t, s))).Velocity; got != g.Velocity {
		t.Error("attenuated an explicit edit")
	}
}

func TestNativeCurveControlEdits(t *testing.T) {
	s := nativeFixture(t, "gp7/bend-vibrato.gp")
	middle := func() string {
		parts := strings.SplitN(boundaryGPIF(t, boundaryExport(t, s)), `name="BendMiddleOffset1">`, 2)
		if len(parts) < 2 {
			t.Fatal("missing first bend middle offset")
		}
		return strings.TrimSpace(strings.SplitN(parts[1], "</Property>", 2)[0])
	}
	if got := middle(); got != "<Float>12</Float>" {
		t.Errorf("native midpoint %s", got)
	}
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	n.Effect.Bend = &gp.BendEffect{Points: []gp.BendPoint{{}, {Position: 12, Value: 4}}}
	if got := middle(); got != "<Float>50</Float>" {
		t.Errorf("edited midpoint %s", got)
	}
	s = nativeFixture(t, "gp7/colors.gp")
	if !strings.Contains(boundaryGPIF(t, boundaryExport(t, s)), `middleOffset1="35.000000"`) {
		t.Error("lost whammy control at 35 percent")
	}
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Effect.TremoloBar = nil
	if strings.Contains(boundaryGPIF(t, boundaryExport(t, s)), `middleOffset1="35.000000"`) {
		t.Error("restored a cleared whammy")
	}
}

func TestNativeLyricPlacement(t *testing.T) {
	for _, tc := range []struct {
		file  string
		count int
	}{{"gp7/beat-lyrics.gp", 6}, {"gp5/Demo v5.gp5", 9}} {
		s := nativeFixture(t, tc.file)
		raw := boundaryGPIF(t, boundaryExport(t, s))
		if count := strings.Count(raw, "<Line><![CDATA["); count < tc.count {
			t.Errorf("%s: %d native lyric lines, want at least %d", tc.file, count, tc.count)
		}
		if tc.count == 9 && s.Tracks[2].Measures[2].Voices[0].Beats[0].Lyrics != nil {
			t.Fatal("wrote derived syllables into source")
		}
	}
}

func TestNativeWhammyReduction(t *testing.T) {
	s := nativeFixture(t, "gp5/tremolo.gp5")
	for _, previous := range []int8{-4, -8} {
		prev := s.Tracks[0].Measures[2].Voices[0].Beats[0].Effect.TremoloBar
		prev.Points[len(prev.Points)-1].Value = previous
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		reduced := boundaryParse(t, data).Tracks[0].Measures[3].Voices[0].Beats[0].Effect.TremoloBar
		if reduced == nil || len(reduced.Points) < 3 {
			t.Fatal("complex whammy omitted")
		}
		p := reduced.Points
		if p[0].Value != previous || p[1].Value != 24 || p[len(p)-1].Value != -2 {
			t.Errorf("wrong release controls %+v", p)
		}
		found := false
		for _, e := range report.Entries {
			if e.Code == "gp8.normalize.whammy-curve" && e.Location.Measure == 3 {
				found = true
			}
		}
		if !found {
			t.Error("missing normalization report")
		}
	}
}

func TestNativeWhammyTiming(t *testing.T) {
	s := nativeFixture(t, "gp6/tremolo.gpx")
	if !strings.Contains(boundaryGPIF(t, boundaryExport(t, s)), `middleOffset2="25.000000"`) {
		t.Error("lost implicit midpoint at 25 percent")
	}
	s = nativeFixture(t, "gp4/tremolo.gp4")
	second := boundaryParse(t, boundaryExport(t, s)).Tracks[0].Measures[1].Voices[0].Beats[0].Effect.TremoloBar
	if second == nil || second.Points[0].Value != -4 {
		t.Error("lost the release's initial position")
	}
}

func TestNativePercussionTieOrigins(t *testing.T) {
	s := nativeFixture(t, "gp5/motherload-percussion-grace.gp5")
	for _, score := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		origins, destinations := 0, 0
		for _, m := range score.Tracks[6].Measures {
			for _, v := range m.Voices {
				for _, b := range v.Beats {
					for _, n := range b.Notes {
						if n.TieOrigin {
							origins++
						}
						if n.Kind == gp.NoteTypeTie {
							destinations++
						}
					}
				}
			}
		}
		if origins != 35 || destinations != 35 {
			t.Errorf("cymbal ties have %d origins and %d destinations", origins, destinations)
		}
	}
}

func TestNativePlaceholderRestAndFlatTuning(t *testing.T) {
	s := nativeFixture(t, "gp7/chord-no-diagram.gp")
	type wire struct {
		Beats []struct {
			Placeholder *struct{} `xml:"PlaceHolder"`
		} `xml:"Beats>Beat"`
		Properties []struct {
			Name   string    `xml:"name,attr"`
			Flat   *struct{} `xml:"Flat"`
			Enable *struct{} `xml:"Enable"`
		} `xml:"Tracks>Track>Staves>Staff>Properties>Property"`
	}
	export := func() wire {
		var w wire
		if err := xml.Unmarshal(textContractGPIF(t, boundaryExport(t, s)), &w); err != nil {
			t.Fatal(err)
		}
		return w
	}
	w := export()
	if len(w.Beats) != 2 || w.Beats[0].Placeholder != nil || w.Beats[1].Placeholder == nil {
		t.Error("expected only the second rest to be a gray placeholder")
	}
	var flat, mirror bool
	for _, p := range w.Properties {
		if p.Name == "Tuning" {
			flat = p.Flat != nil
		}
		if p.Name == "TuningFlat" {
			mirror = p.Enable != nil
		}
	}
	if !flat || !mirror {
		t.Errorf("native flat spelling = %v, companion flag = %v", flat, mirror)
	}
	b := &s.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[1]
	b.Status = gp.BeatStatusNormal
	b.Notes = []gp.Note{{String: 1, Value: 3, Kind: gp.NoteTypeNormal, Velocity: 79, DurationPercent: 1}}
	if export().Beats[1].Placeholder != nil {
		t.Error("placeholder leaked onto an edited note")
	}
}

func TestNativeSavedView(t *testing.T) {
	for _, tc := range []struct {
		path   string
		header [6]byte
	}{
		{"gp7/bend-vibrato.gp", [6]byte{0, 0, 0, 8, 1, 0}},
		{"gp7/chord-no-diagram.gp", [6]byte{0, 0, 0, 4, 1, 0}},
	} {
		s := nativeFixture(t, tc.path)
		s.Tracks[0].Visible = false
		data := boundaryExport(t, s)
		z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			t.Fatal(err)
		}
		raw, err := fs.ReadFile(z, "Content/LayoutConfiguration")
		if err != nil || len(raw) < 7 || [6]byte(raw) != tc.header || raw[6] != 0 {
			t.Errorf("%s saved view and visibility %x, %v", tc.path, raw, err)
		}
	}
}

func TestNativeGP7UserDefinedStems(t *testing.T) {
	s := nativeFixture(t, "gp7/chords.gp")
	raw := textContractGPIF(t, boundaryExport(t, s))
	if got := bytes.Count(raw, []byte("<UserTransposedPitchStemOrientation>Downward</UserTransposedPitchStemOrientation>")); got != 2 {
		t.Errorf("got %d user stem overrides, want 2", got)
	}
	s.Tracks[0].Staves[0].Measures[1].Voices[0].Beats[3].PreferredBeamDirection = gp.VoiceDirectionNone
	raw = textContractGPIF(t, boundaryExport(t, s))
	if got := bytes.Count(raw, []byte("<UserTransposedPitchStemOrientation>")); got != 1 {
		t.Errorf("got %d user stem overrides after clearing one", got)
	}
}

func TestNativeGP7BarLayoutFloat(t *testing.T) {
	s := nativeFixture(t, "gp7/beams-advanced.gp")
	raw := textContractGPIF(t, boundaryExport(t, s))
	var doc struct {
		Bars []struct {
			Props []struct {
				ID    string `xml:"id,attr"`
				Float string `xml:"Float"`
			} `xml:"XProperties>XProperty"`
		} `xml:"Bars>Bar"`
	}
	if err := xml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	found := 0
	for i, b := range doc.Bars {
		for _, p := range b.Props {
			if p.ID == "1124139521" {
				if (i != 9 && i != 10) || p.Float != "0.924269" {
					t.Fatalf("bar %d float = %q", i, p.Float)
				}
				found++
			}
		}
	}
	if found != 2 {
		t.Fatalf("preserved %d of two native bar layout values", found)
	}
}

func TestNativeScoreViewSettings(t *testing.T) {
	for _, tc := range []struct{ path, zoom, voices string }{
		{"gp7/bend-vibrato.gp", "2.14359", "0"},
		{"gp7/grand-staff.gp", "1", "1"},
	} {
		s := nativeFixture(t, tc.path)
		raw := textContractGPIF(t, boundaryExport(t, s))
		var doc struct {
			Policy string `xml:"Score>ScoreZoomPolicy"`
			Value  string `xml:"Score>ScoreZoom"`
			Voices string `xml:"Score>MultiVoice"`
		}
		if err := xml.Unmarshal(raw, &doc); err != nil {
			t.Fatal(err)
		}
		if doc.Policy != "Value" || doc.Value != tc.zoom || doc.Voices != tc.voices {
			t.Errorf("%s saved view = %+v", tc.path, doc)
		}
	}
}

func TestNativePercussionNotationPatches(t *testing.T) {
	s := nativeFixture(t, "gp7/percussion.gp")
	type patch struct {
		Name     string `xml:"Name"`
		Lines    int    `xml:"LineCount"`
		Elements []struct {
			Name  string `xml:"Name"`
			Notes []struct {
				Name string `xml:"Name"`
				Line int    `xml:"StaffLine"`
				MIDI *int   `xml:"OutputMidiNumber"`
			} `xml:"Articulations>Articulation"`
		} `xml:"Elements>Element"`
	}
	export := func() []patch {
		var d struct {
			Patches []patch `xml:"Tracks>Track>NotationPatch"`
		}
		if err := xml.Unmarshal(textContractGPIF(t, boundaryExport(t, s)), &d); err != nil {
			t.Fatal(err)
		}
		if len(d.Patches) < 3 {
			t.Fatalf("only %d notation patches", len(d.Patches))
		}
		return d.Patches
	}
	patches := export()
	for i, name := range []string{"Cabasa", "Maracas", "Cowbell"} {
		p := patches[i]
		if p.Name != name || p.Lines != i+1 || len(p.Elements) != i+1 {
			t.Fatalf("track %d: %s, lines %d, elements %d", i, p.Name, p.Lines, len(p.Elements))
		}
		for _, el := range p.Elements {
			if len(el.Notes) != 2 || el.Notes[0].MIDI != nil {
				t.Fatalf("expected two notation-only entries for %s", el.Name)
			}
		}
	}
	tr := &s.Tracks[0]
	tr.Staves[0].StandardNotationLineCount = 4
	for i := range tr.PercussionArticulations {
		a := &tr.PercussionArticulations[i]
		if a.ElementName == "Cabasa" && a.Name == "Cabasa (hit)" {
			a.StaffLine = 2
		}
	}
	p := export()[0]
	if p.Lines != 4 || p.Elements[0].Notes[0].Line != 2 {
		t.Fatal("native patch ignored staff or articulation edits")
	}
}

func TestGP5TiedUnisonOverRingingNote(t *testing.T) {
	s := nativeFixture(t, "gp5/motherload-percussion-grace.gp5")
	source := s.Tracks[0].Measures[113].Voices[0].Beats
	data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	out := boundaryParse(t, data)
	count := 0
	for _, entry := range report.Entries {
		if entry.Code == "gp8.normalize.gp5-ringing-unison" {
			count++
		}
	}
	if count != 2 {
		t.Errorf("unison reports %d", count)
	}
	for _, track := range []int{0, 1} {
		beats := out.Tracks[track].Measures[113].Voices[0].Beats
		for i, idx := range []int{0, 1, 0, 0, 0} {
			ns := beats[2+i].Notes
			if idx >= len(ns) {
				t.Errorf("missing held note on beat %d", i+2)
				continue
			}
			n := ns[idx]
			if n.Value != 5 || n.String != 2 || !n.Effect.LetRing || n.TieOrigin != (i < 4) || (n.Kind == gp.NoteTypeTie) != (i > 0) {
				t.Errorf("incorrect ringing unison on track %d beat %d", track, i+2)
			}
		}
		if len(beats[5].Notes) != 1 || len(beats[6].Notes) != 3 || beats[6].Notes[1].String != 2 || beats[6].Notes[1].Effect.LetRing {
			t.Error("unison tie endpoints changed")
		}
	}
	if source[4].Notes[0].String != 1 || source[4].Notes[0].Kind != gp.NoteTypeNormal || len(source[5].Notes) != 2 {
		t.Fatal("export mutated GP5 attacks")
	}
	source[2].Notes[0].Effect.LetRing = false
	edited := boundaryParse(t, boundaryExport(t, s)).Tracks[0].Measures[113].Voices[0].Beats
	if edited[4].Notes[0].String != 1 || len(edited[5].Notes) != 2 {
		t.Error("unison normalization ignored an edit")
	}
}
