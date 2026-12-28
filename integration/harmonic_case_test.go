// SPDX-License-Identifier: MIT

package integration_test

import (
	"slices"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGPIFHarmonicCase(t *testing.T) {
	s := nativeFixture(t, "gp5/No Wah.gp5")
	fret := 2.4
	s.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Harmonic = &gp.HarmonicEffect{Kind: gp.HarmonicTypeNatural, FretFloat: &fret}
	xml := boundaryGPIF(t, boundaryExport(t, s))
	for _, spelling := range []string{"natural", "NATural"} {
		doc := strings.Replace(xml, "<HType>Natural</HType>", "<HType>"+spelling+"</HType>", 1)
		if doc == xml {
			t.Fatal("missing control harmonic")
		}
		result, err := gp.ParseWithOptions(boundaryArchive(t, doc), gp.ParseOptions{Strict: true})
		if err != nil {
			t.Fatal(err)
		}
		h := result.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Harmonic
		if h == nil || h.Kind != gp.HarmonicTypeNatural || h.FretFloat == nil || *h.FretFloat != fret {
			t.Errorf("%s: %+v", spelling, h)
		}
		if !strings.Contains(boundaryGPIF(t, boundaryExport(t, result.Song)), "<HType>Natural</HType>") {
			t.Error("missing canonical harmonic type")
		}
	}
}

func TestGP5TapOutsideHarmonicNodes(t *testing.T) {
	s := nativeFixture(t, "gp5/Effects.gp5")
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		h := song.Tracks[0].Measures[3].Voices[0].Beats[2].Notes[0].Effect.Harmonic
		if h == nil || h.Kind != gp.HarmonicTypeArtificial || h.FretFloat == nil || *h.FretFloat != 12 {
			t.Errorf("expected artificial octave, got %+v", h)
		}
	}
}

func TestLegacyHarmonicPlayback(t *testing.T) {
	for _, tc := range []struct {
		path      string
		bar, beat int
		kind      gp.HarmonicType
	}{
		{"gp4/Harmonics.gp4", 0, 0, gp.HarmonicTypeNatural},
		{"gp4/Harmonics.gp4", 0, 3, gp.HarmonicTypeSemi},
		{"gp4/Harmonics.gp4", 0, 4, gp.HarmonicTypePinch},
		{"gp5/canon.gp5", 92, 2, gp.HarmonicTypeArtificial},
	} {
		s := nativeFixture(t, tc.path)
		note := func(song *gp.Song) *gp.Note {
			return &song.Tracks[0].Measures[tc.bar].Voices[0].Beats[tc.beat].Notes[0]
		}
		h := note(s).Effect.Harmonic
		if h == nil || h.Kind != tc.kind {
			t.Fatalf("lost source harmonic %v", h)
		}
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if note(boundaryParse(t, data)).Effect.Harmonic != nil || !slices.Contains(textReportCodes(report), "gp8.omit.legacy-harmonic") {
			t.Errorf("%s beat %d: expected inactive source harmonic with omission report", tc.path, tc.beat+1)
		}
		pos := float64(5)
		note(s).Effect.Harmonic = &gp.HarmonicEffect{Kind: tc.kind, FretFloat: &pos}
		got := note(boundaryParse(t, boundaryExport(t, s))).Effect.Harmonic
		if got == nil || got.Kind != tc.kind || got.FretFloat == nil || *got.FretFloat != pos {
			t.Errorf("harmonic edit lost: %+v", got)
		}
	}
}
