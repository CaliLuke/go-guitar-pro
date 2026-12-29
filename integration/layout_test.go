// SPDX-License-Identifier: MIT
package integration_test

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

type layoutWire struct {
	Score struct {
		Default string `xml:"ScoreSystemsDefaultLayout"`
		Systems string `xml:"ScoreSystemsLayout"`
	} `xml:"Score"`
	Tracks []struct {
		Default string `xml:"SystemsDefautLayout"`
		Systems string `xml:"SystemsLayout"`
	} `xml:"Tracks>Track"`
}

func publicLayoutWire(t *testing.T, data []byte) layoutWire {
	t.Helper()
	z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if e != nil {
		t.Fatal(e)
	}
	for _, f := range z.File {
		if f.Name != "Content/score.gpif" {
			continue
		}
		r, e := f.Open()
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(r)
		_ = r.Close()
		if e != nil {
			t.Fatal(e)
		}
		var v layoutWire
		if e = xml.Unmarshal(b, &v); e != nil {
			t.Fatal(e)
		}
		return v
	}
	t.Fatal("missing GPIF")
	return layoutWire{}
}
func TestPublicLayoutPreservesSourceFields(t *testing.T) {
	for _, name := range []string{"multi-track-different.gp", "resized.gp"} {
		t.Run(name, func(t *testing.T) {
			data, e := os.ReadFile("../testdata/gp7/" + name)
			if e != nil {
				t.Fatal(e)
			}
			song, e := gp.Parse(data)
			if e != nil {
				t.Fatal(e)
			}
			out, e := gp.Export(song, gp.ExportFormatGP8)
			if e != nil {
				t.Fatal(e)
			}
			if got, want := publicLayoutWire(t, out), publicLayoutWire(t, data); !reflect.DeepEqual(got, want) {
				t.Fatalf("layout=%#v want %#v", got, want)
			}
		})
	}
}

func TestPublicLayoutEditsAndInheritance(t *testing.T) {
	s := notationPublicSong(t)
	s.SystemLayout = &gp.SystemLayout{DefaultBarsPerSystem: 5, BarsPerSystem: []int{2, 4}}
	s.Tracks[0].SystemLayout = &gp.SystemLayout{DefaultBarsPerSystem: 2, BarsPerSystem: []int{1, 3, 2}}
	s.Tracks[1].SystemLayout = &gp.SystemLayout{DefaultBarsPerSystem: 6, BarsPerSystem: []int{4, 2}}
	a, b, c := .5, 2.0, .75
	s.MeasureHeaders[0].DisplayScale = &a
	s.Tracks[0].Measures[0].DisplayScale = &b
	s.Tracks[1].Measures[0].DisplayScale = &c
	data, r, e := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
	if e != nil || len(r.Entries) != 0 {
		t.Fatal(e, r)
	}
	p, e := gp.Parse(data)
	if e != nil {
		t.Fatal(e)
	}
	if !reflect.DeepEqual(p.SystemLayout, s.SystemLayout) || !reflect.DeepEqual(p.Tracks[0].SystemLayout, s.Tracks[0].SystemLayout) || *p.MeasureHeaders[0].DisplayScale != a || *p.Tracks[0].Measures[0].DisplayScale != b || *p.Tracks[1].Measures[0].DisplayScale != c {
		t.Fatal("authored layout changed")
	}
	p.Tracks[0].SystemLayout.BarsPerSystem[0] = 4
	*p.Tracks[0].Measures[0].DisplayScale = 1.25
	if s.Tracks[0].SystemLayout.BarsPerSystem[0] != 1 || *s.Tracks[0].Measures[0].DisplayScale != 2 || p.Tracks[1].SystemLayout.BarsPerSystem[0] != 4 {
		t.Fatal("layout ownership alias")
	}
	p.Tracks[1].SystemLayout = nil
	p.Version = gp.Version{}
	for i := range p.Tracks {
		p.Tracks[i].Settings = gp.TrackSettings{Notation: true, Tablature: true}
	}
	for _, allowed := range [][]string{nil, {"unrelated"}, {"gp8.normalize.track-layout-inheritance"}} {
		out, report, err := gp.ExportWithReport(p, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true, AllowedCodes: allowed}})
		if len(allowed) == 1 && allowed[0] == "gp8.normalize.track-layout-inheritance" {
			if err != nil {
				t.Fatal(err, report)
			}
			q, e := gp.Parse(out)
			if e != nil || !reflect.DeepEqual(q.Tracks[1].SystemLayout, p.SystemLayout) {
				t.Fatal("inheritance", e)
			}
			if p.Tracks[1].SystemLayout != nil {
				t.Fatal("overwrote authored absence")
			}
		} else if err == nil || len(out) != 0 {
			t.Fatal("unallowed inheritance accepted")
		}
	}
}
func TestPublicLayoutRejectsInvalidValues(t *testing.T) {
	for _, count := range []int64{-1, 0, math.MaxInt32 + 1} {
		if count > math.MaxInt {
			continue // BarsPerSystem cannot express this case on 32-bit platforms.
		}
		s := notationPublicSong(t)
		s.SystemLayout = &gp.SystemLayout{BarsPerSystem: []int{int(count)}}
		out, _, e := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if e == nil || len(out) != 0 {
			t.Fatalf("invalid count %d accepted", count)
		}
	}
	for _, scale := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		s := notationPublicSong(t)
		s.Tracks[0].Measures[0].DisplayScale = &scale
		out, _, e := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if e == nil || len(out) != 0 {
			t.Fatalf("invalid scale %v accepted", scale)
		}
	}
}

func TestPublicLayoutEmptyScopeRemainsExplicit(t *testing.T) {
	for _, scope := range []string{"score", "track"} {
		t.Run(scope, func(t *testing.T) {
			s := notationPublicSong(t)
			s.SystemLayout = &gp.SystemLayout{DefaultBarsPerSystem: 5, BarsPerSystem: []int{2, 4}}
			for i := range s.Tracks {
				s.Tracks[i].SystemLayout = &gp.SystemLayout{DefaultBarsPerSystem: 2}
			}
			target := &s.SystemLayout
			if scope == "track" {
				target = &s.Tracks[0].SystemLayout
			}
			*target = &gp.SystemLayout{}
			code := "gp8.normalize.empty-layout-array"
			for _, allowed := range [][]string{nil, {"unrelated"}, {code}} {
				data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true, AllowedCodes: allowed}})
				if len(report.Entries) != 1 || report.Entries[0].Code != code {
					t.Fatal(report)
				}
				if (*target).BarsPerSystem != nil || (*target).DefaultBarsPerSystem != 0 {
					t.Fatal("export mutated explicit scope")
				}
				if len(allowed) == 0 || allowed[0] != code {
					if err == nil || len(data) != 0 {
						t.Fatal("unallowed normalization accepted")
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				p, err := gp.Parse(data)
				if err != nil {
					t.Fatal(err)
				}
				retained := p.SystemLayout
				if scope == "track" {
					retained = p.Tracks[0].SystemLayout
				}
				if retained == nil || retained.DefaultBarsPerSystem != 0 || retained.BarsPerSystem == nil || len(retained.BarsPerSystem) != 0 {
					t.Fatalf("lost explicit scope: %#v", retained)
				}
				p.Version = gp.Version{}
				for i := range p.Tracks {
					p.Tracks[i].Settings = gp.TrackSettings{Notation: true, Tablature: true}
				}
				second, r, e := gp.ExportWithReport(p, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
				if e != nil || len(r.Entries) != 0 {
					t.Fatal(e, r)
				}
				if !reflect.DeepEqual(publicLayoutWire(t, data), publicLayoutWire(t, second)) {
					t.Fatal("second export changed layout authority")
				}
			}
		})
	}
}

func TestLayoutTrackVisibility(t *testing.T) {
	for _, test := range []struct {
		path    string
		visible []bool
	}{
		{"gp6/layout-configuration-multi-track-1-3.gpx", []bool{true, false, true}},
		{"gp7/multibar-rest.gp", []bool{true, true, false}},
		{"gp7/faulty.gp", []bool{true, true, false, false, false, false}},
		{"gp8/faulty.gp", []bool{true, true, false, false, false, false}},
	} {
		t.Run(test.path, func(t *testing.T) {
			s, err := gp.ParseFile("../testdata/" + test.path)
			if err != nil {
				t.Fatal(err)
			}
			for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
				if len(song.Tracks) != len(test.visible) {
					t.Fatal("wrong track count")
				}
				for i, tr := range song.Tracks {
					want := test.visible[i]
					if tr.Visible != want {
						t.Errorf("track %d visibility=%v, want %v", i, tr.Visible, want)
					}
				}
			}
		})
	}
}

func TestGP5UniformDisplaySettings(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/repeat-close-alternate-endings.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for _, show := range []bool{false, true} {
		track := &song.Tracks[0]
		if show {
			// An explicit score setting also expresses a request equal to the raw flag.
			song.Style.ChordDiagramsInScore = &show
		}
		track.IndicateTuning = show
		track.Settings.DiagramList = !show
		track.Settings.DiagramInScore = show
		style := boundaryParse(t, boundaryExport(t, song)).Style
		if style == nil || style.DisplayTuning == nil || *style.DisplayTuning != show ||
			style.ChordDiagramsOnTop == nil || *style.ChordDiagramsOnTop == show ||
			style.ChordDiagramsInScore == nil || *style.ChordDiagramsInScore != show {
			t.Fatalf("uniform GP5 display flags lost for tuning=%v", show)
		}
	}
	hide := false
	song.Style = &gp.ScoreStyle{DisplayTuning: &hide}
	if *boundaryParse(t, boundaryExport(t, song)).Style.DisplayTuning {
		t.Fatal("track overrode an explicit score preference")
	}
	multi, err := gp.ParseFile("../testdata/gp5/colors.gp5")
	if err != nil {
		t.Fatal(err)
	}
	multi.Tracks[0].IndicateTuning, multi.Tracks[1].IndicateTuning = true, false
	if style := boundaryParse(t, boundaryExport(t, multi)).Style; style != nil && style.DisplayTuning != nil {
		t.Fatal("mixed tuning preferences forced a global value")
	}
}

func TestGP5PitchedTuningPreference(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/001_Funky_Guy.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for _, show := range []bool{true, false} {
		song.Tracks[0].IndicateTuning = show
		song.Tracks[1].IndicateTuning = !show
		style := boundaryParse(t, boundaryExport(t, song)).Style
		if style == nil || style.DisplayTuning == nil || *style.DisplayTuning != show {
			t.Errorf("drums overrode bass tuning display %v", show)
		}
	}
}

func TestGP5NativeDisplayDefaults(t *testing.T) {
	for _, path := range []string{"bends.gp5", "repeat-close-alternate-endings.gp5"} {
		t.Run(path, func(t *testing.T) {
			song, err := gp.ParseFile("../testdata/gp5/" + path)
			if err != nil {
				t.Fatal(err)
			}
			style := boundaryParse(t, boundaryExport(t, song)).Style
			if style == nil || style.DisplayTuning == nil || !*style.DisplayTuning || style.ChordDiagramsOnTop == nil || !*style.ChordDiagramsOnTop || style.ChordDiagramsInScore == nil || *style.ChordDiagramsInScore {
				t.Error("GP5 import changed Guitar Pro display defaults")
			}
		})
	}
}

func TestBinaryInstrumentLayout(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/nightwish.gp5")
	if err != nil {
		t.Fatal(err)
	}
	out := boundaryParse(t, boundaryExport(t, song))
	tr := out.Tracks[9]
	if tr.ShortName == nil || *tr.ShortName != "timp." || tr.Measures[0].Clef != gp.MeasureClefBass {
		t.Error("missing timpani abbreviation or bass clef")
	}
	if out.Style.HideDynamics == nil || !*out.Style.HideDynamics || out.Style.FirstSystemHorizontalNames == nil || *out.Style.FirstSystemHorizontalNames {
		t.Error("legacy dynamics or first system labels changed")
	}
}

func TestLegacyRendererStyleRespectsEdits(t *testing.T) {
	song := nativeFixture(t, "gp5/key-signatures.gp5")
	original := boundaryExport(t, song)
	preset := legacyRendererBytes(t, original)
	for _, tc := range []struct {
		name  string
		field func(*gp.ScoreStyle) **bool
		want  bool
	}{
		{"dynamics", func(s *gp.ScoreStyle) **bool { return &s.HideDynamics }, false},
		{"tuning", func(s *gp.ScoreStyle) **bool { return &s.DisplayTuning }, false},
		{"top chords", func(s *gp.ScoreStyle) **bool { return &s.ChordDiagramsOnTop }, false},
		{"inline chords", func(s *gp.ScoreStyle) **bool { return &s.ChordDiagramsInScore }, true},
		{"first name", func(s *gp.ScoreStyle) **bool { return &s.FirstSystemHorizontalNames }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := boundaryParse(t, original)
			*tc.field(s.Style) = &tc.want
			edited := boundaryExport(t, s)
			renderer := legacyRendererBytes(t, edited)
			if bytes.Equal(renderer, preset) {
				t.Fatal("renderer ignored display edit")
			}
			s = boundaryParse(t, edited)
			if **tc.field(s.Style) != tc.want || !bytes.Equal(renderer, legacyRendererBytes(t, boundaryExport(t, s))) {
				t.Fatal("display edit changed on reimport")
			}
			*tc.field(s.Style) = new(bool)
			**tc.field(s.Style) = !tc.want
			if !bytes.Equal(preset, legacyRendererBytes(t, boundaryExport(t, s))) {
				t.Fatal("reverting the edit changed unrelated engraving")
			}
		})
	}
}

func legacyRendererBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	file, err := z.Open("Content/Stylesheets/score.gpss")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestLegacyRendererHeaderEdit(t *testing.T) {
	song := nativeFixture(t, "gp5/header-footer.gp5")
	want := legacyRendererBytes(t, boundaryExport(t, nativeFixture(t, "gp5/beaming-mode.gp5")))
	for range 2 {
		data := boundaryExport(t, song)
		if !bytes.Equal(legacyRendererBytes(t, data), want) {
			t.Error("unchanged GP5 templates overrode the native renderer defaults")
		}
		song = boundaryParse(t, data)
		if *song.Style.HeaderFooter.Copyright2.Template != "Copyright2" {
			t.Fatal("lost the editable GP5 footer")
		}
	}
	title := "New title Ω"
	song.Style.HeaderFooter.Title.Template = &title
	for range 2 {
		data := boundaryExport(t, song)
		raw := legacyRendererBytes(t, data)
		if !bytes.Contains(raw, []byte(title)) || bytes.Contains(raw, []byte("Copyright2")) {
			t.Fatal("title edit changed unrelated renderer fields")
		}
		song = boundaryParse(t, data)
	}
}

func TestGP5RestSystemLayout(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp5/key-signatures.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"6 6 6 6 6 3", "2 4"} {
		wire := publicLayoutWire(t, boundaryExport(t, s))
		if wire.Tracks[0].Systems != want {
			t.Errorf("track layout %q, want %q", wire.Tracks[0].Systems, want)
		}
		s.SystemLayout = &gp.SystemLayout{BarsPerSystem: []int{2, 4}}
	}
}

func TestGP5CompactSystemLayout(t *testing.T) {
	s := nativeFixture(t, "gp5/beaming-mode.gp5")
	if got := publicLayoutWire(t, boundaryExport(t, s)).Tracks[0].Systems; got != "6" {
		t.Errorf("compact system = %q, want 6", got)
	}
	if s.Tracks[0].SystemLayout != nil {
		t.Fatal("export mutated track layout")
	}
	s.Tracks[0].SystemLayout = &gp.SystemLayout{BarsPerSystem: []int{2, 4}}
	if got := publicLayoutWire(t, boundaryExport(t, s)).Tracks[0].Systems; got != "2 4" {
		t.Errorf("explicit layout = %q", got)
	}
	s.Tracks[0].SystemLayout = nil
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Lyrics = []string{"a long line across the bar"}
	if got := publicLayoutWire(t, boundaryExport(t, s)).Tracks[0].Systems; got != "" {
		t.Errorf("forced layout on lyrics: %q", got)
	}
}

func TestGP6NativeSystemCounts(t *testing.T) {
	s := nativeFixture(t, "gp6/file-system-compressed.gpx")
	wire := publicLayoutWire(t, boundaryExport(t, s))
	if wire.Score.Systems != "1" || wire.Tracks[0].Systems != "1" {
		t.Errorf("single bar score %q, part %q", wire.Score.Systems, wire.Tracks[0].Systems)
	}
	if !reflect.DeepEqual(s.SystemLayout.BarsPerSystem, []int{4}) || !reflect.DeepEqual(s.Tracks[0].SystemLayout.BarsPerSystem, []int{4, -3}) {
		t.Fatal("export changed legacy source counts")
	}

	s = nativeFixture(t, "gp6/score-info.gpx")
	wire = publicLayoutWire(t, boundaryExport(t, s))
	if wire.Score.Systems != "3 2" || wire.Tracks[0].Systems != "4 1" || wire.Tracks[1].Systems != "3 2" {
		t.Errorf("five-bar layout %+v", wire)
	}
	s.Tracks[0].SystemLayout.BarsPerSystem[0] = 1
	s.SystemLayout.BarsPerSystem = []int{2}
	s.Tracks[1].SystemLayout.DefaultBarsPerSystem = 4
	wire = publicLayoutWire(t, boundaryExport(t, s))
	if wire.Score.Systems != "2" || wire.Tracks[0].Systems != "1 1" || wire.Tracks[1].Systems != "" || wire.Tracks[1].Default != "4" {
		t.Errorf("overwrote edited layout %+v", wire)
	}
}

func TestLegacySparseSystems(t *testing.T) {
	for _, tc := range []struct{ path, want string }{
		{"gp3/Chords.gp3", "8"},
		{"gp4/Chords.gp4", "8"},
		{"gp3/Duration.gp3", "5 1"},
		{"gp4/Repeat.gp4", "7 1"},
		{"gp5/Unknown.gp5", "3 1 1"},
		{"gp5/beat-text-lyrics.gp5", "5 3"},
		{"gp5/Demo v5.gp5", "4 4 4 4 4 4 4 4 4 4 4 4 1"},
		{"gp5/serenade.gp5", "4 4 4 4 3 4 5 6 5 5 4 4 5 5 6 5 5"},
		{"gp5/Directions.gp5", "8 8 3"},
		{"gp5/Repeat.gp5", "7 1"},
		{"gp5/time-signatures.gp5", "6"},
		{"gp5/tremolo.gp5", "5"},
		{"gp5/repeat-close-alternate-endings.gp5", "5"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			if got := publicLayoutWire(t, boundaryExport(t, s)).Tracks[0].Systems; got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLegacyVariableSystemWidths(t *testing.T) {
	for _, path := range []string{"gp3/Effects.gp3", "gp4/Effects.gp4", "gp5/Effects.gp5"} {
		t.Run(path, func(t *testing.T) {
			song := nativeFixture(t, path)
			wire := publicLayoutWire(t, boundaryExport(t, song))
			if wire.Score.Default != "4" || wire.Tracks[0].Systems != "5 8 6 5 5 3" {
				t.Errorf("default %s, part %q", wire.Score.Default, wire.Tracks[0].Systems)
			}
			song.MeasureHeaders[0].DisplayScale = new(float64)
			*song.MeasureHeaders[0].DisplayScale = 1.5
			if got := publicLayoutWire(t, boundaryExport(t, song)).Tracks[0].Systems; got != "" {
				t.Errorf("imposed layout with authored bar width: %s", got)
			}
		})
	}
}

// Compare every system of the opening part with a desktop GP5 import saved
// by Guitar Pro 8. Other parts have a default but no automatic break list.
func TestGP5AutomaticSystems(t *testing.T) {
	const withTab = "7 5 5 5 5 5 4 5 5 5 7 8 5 4 4 4 4 5 4"
	const withoutTab = "7 5 5 5 5 5 4 5 5 5 7 8 5 4 5 5 4 6 1"
	for _, tc := range []struct{ path, want string }{
		{"gp5/canon.gp5", "9 5 3 4 3 4 5 6 6 6 5 5 4 4 4 4 4 4 4 6 3 6 3 4 3 5 3 4 4 4 3 3 5 5 3 3 3 3 4 4 4 4 4 3 4 4 4 5 7 5 5 2 3"},
		{"gp5/full-song.gp5", withTab},
		{"gp5/motherload-percussion-grace.gp5", "5 4 3 4 3 4 3 4 4 4 4 4 4 4 4 3 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 4 7"},
		{"gp5/nightwish.gp5", withoutTab},
	} {
		t.Run(tc.path, func(t *testing.T) {
			song := nativeFixture(t, tc.path)
			wire := publicLayoutWire(t, boundaryExport(t, song))
			if wire.Tracks[0].Systems != tc.want {
				t.Errorf("got %q, want %q", wire.Tracks[0].Systems, tc.want)
			}
			if wire.Tracks[1].Default != "3" || wire.Tracks[1].Systems != "" || song.Tracks[0].SystemLayout != nil {
				t.Error("automatic layout escaped the exported opening part")
			}
		})
	}

	// Toggling only GP5's tablature flag in a control copy changes the breaks.
	// Verify the same edit through the public API and then restore it.
	song := nativeFixture(t, "gp5/full-song.gp5")
	song.Tracks[0].Name = "Layout control"
	for _, tc := range []struct {
		show bool
		want string
	}{{false, withoutTab}, {true, withTab}} {
		song.Tracks[0].Settings.Tablature = tc.show
		if got := publicLayoutWire(t, boundaryExport(t, song)).Tracks[0].Systems; got != tc.want {
			t.Errorf("tablature %t got %q, want %q", tc.show, got, tc.want)
		}
	}
	song.Tracks[0].SystemLayout = &gp.SystemLayout{BarsPerSystem: []int{2, 3}}
	if got := publicLayoutWire(t, boundaryExport(t, song)).Tracks[0].Systems; got != "2 3" {
		t.Errorf("overrode explicit systems %q", got)
	}
}

func TestNativeEngravingLayers(t *testing.T) {
	for _, path := range []string{"gp7/accentuations.gp", "gp8/gp6-percussion-elements.gp"} {
		t.Run(path, func(t *testing.T) {
			src := mustReadFixture(t, "../testdata/"+path)
			layers := func(data []byte) map[string][]byte {
				z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
				if err != nil {
					t.Fatal(err)
				}
				m := map[string][]byte{}
				for _, f := range z.File {
					if strings.HasSuffix(f.Name, ".gpss") || f.Name == "Content/PartConfiguration" {
						p, err := z.Open(f.Name)
						if err != nil {
							t.Fatal(err)
						}
						m[f.Name], err = io.ReadAll(p)
						p.Close()
						if err != nil {
							t.Fatal(err)
						}
					}
				}
				return m
			}
			expected := layers(src)
			if len(expected) != 4 {
				t.Fatal("incomplete control")
			}
			s := boundaryParse(t, src)
			for range 2 {
				data := boundaryExport(t, s)
				got := layers(data)
				for key, v := range expected {
					if !bytes.Equal(got[key], v) {
						t.Errorf("lost %s", key)
					}
				}
				s = boundaryParse(t, data)
			}
			hide := s.Style.HideDynamics == nil || !*s.Style.HideDynamics
			s.Style.HideDynamics = &hide
			edited := boundaryExport(t, s)
			if bytes.Equal(layers(edited)["Content/Stylesheets/score.gpss"], expected["Content/Stylesheets/score.gpss"]) {
				t.Fatal("stale renderer overrides dynamics edit")
			}
			if got := boundaryParse(t, edited).Style.HideDynamics; got == nil || *got != hide {
				t.Fatal("lost dynamics edit")
			}
		})
	}
}

func TestRendererRevisionUpgrade(t *testing.T) {
	// GP revision 13007 made 43.1 explicit. A native save of a 13006
	// source adds it ahead of the existing size, exactly once.
	s := nativeFixture(t, "gp7/chords-duplicates.gp")
	for range 2 {
		data := boundaryExport(t, s)
		if bytes.Count(legacyRendererBytes(t, data), []byte{0xda, 2, 7, 8, 3, 26, 3, 8, 0xf2, 12}) != 1 {
			t.Fatal("missing native renderer migration")
		}
		s = boundaryParse(t, data)
	}
}

func TestMalformedScoreViewIDs(t *testing.T) {
	source := boundaryGPIF(t, mustReadFixture(t, "../testdata/gp8/gp6-percussion-elements.gp"))
	for _, id := range []string{"-1", "1", "2147483648"} {
		t.Run(id, func(t *testing.T) {
			invalid := strings.Replace(source, `<ScoreView id="2"`, `<ScoreView id="`+id+`"`, 1)
			if invalid == source {
				t.Fatal("missing view ID in control")
			}
			if _, err := gp.Parse(boundaryArchive(t, invalid)); err == nil {
				t.Fatalf("accepted invalid view ID %s", id)
			}
		})
	}
}
