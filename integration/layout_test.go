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
		{"gp8/faulty.gp", nil},
	} {
		t.Run(test.path, func(t *testing.T) {
			s, err := gp.ParseFile("../testdata/" + test.path)
			if err != nil {
				t.Fatal(err)
			}
			for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
				if test.visible != nil && len(song.Tracks) != len(test.visible) {
					t.Fatal("wrong track count")
				}
				for i, tr := range song.Tracks {
					want := test.visible == nil || test.visible[i]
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
	song, err := gp.ParseFile("../testdata/gp5/key-signatures.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for i := range 3 {
		data := boundaryExport(t, song)
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, f := range z.File {
			if f.Name == "Content/Stylesheets/score.gpss" && f.UncompressedSize64 > 0 {
				found = true
			}
		}
		if found != (i < 2) {
			t.Errorf("pass %d renderer stylesheet present=%t", i, found)
		}
		song = boundaryParse(t, data)
		if i == 1 {
			hide := false
			song.Style.HideDynamics = &hide
		}
	}
	if *song.Style.HideDynamics {
		t.Fatal("renderer defaults overrode an edit")
	}
}

func TestLegacyRendererHeaderEdit(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/header-footer.gp5")
	if err != nil {
		t.Fatal(err)
	}
	title := "New title Ω"
	song.Style.HeaderFooter.Title.Template = &title
	for range 2 {
		data := boundaryExport(t, song)
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if e != nil {
			t.Fatal(e)
		}
		file, e := z.Open("Content/Stylesheets/score.gpss")
		if e != nil {
			t.Fatal(e)
		}
		raw, e := io.ReadAll(file)
		file.Close()
		if e != nil || !bytes.Contains(raw, []byte(title)) || !bytes.Contains(raw, []byte("Copyright2")) {
			t.Fatal("lost renderer header or footer")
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
