// SPDX-License-Identifier: MIT

package integration_test

import (
	"slices"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestLegacyGraceDuration(t *testing.T) {
	for _, file := range []string{"gp3/grace.gp3", "gp4/grace.gp4", "gp5/grace.gp5"} {
		t.Run(file, func(t *testing.T) {
			s := nativeFixture(t, file)
			grace := func(song *gp.Song) *gp.GraceEffect {
				return &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Graces[0]
			}
			if grace(s).Duration != 16 {
				t.Fatalf("raw duration %d", grace(s).Duration)
			}
			for _, tc := range []struct{ raw, want uint8 }{{16, 32}, {64, 64}} {
				grace(s).Duration = tc.raw
				data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
				if err != nil {
					t.Fatal(err)
				}
				if got := grace(boundaryParse(t, data)); got.Duration != tc.want || got.IsOnBeat != grace(s).IsOnBeat || grace(s).Duration != tc.raw {
					t.Errorf("grace duration %d from %d, want %d", got.Duration, tc.raw, tc.want)
				}
				if slices.Contains(textReportCodes(report), "gp8.normalize.grace-duration") != (tc.raw != tc.want) {
					t.Error("incorrect grace duration report")
				}
			}
		})
	}
}

func TestLegacyGP3TremoloBar(t *testing.T) {
	s := nativeFixture(t, "gp3/Effects.gp3")
	dip := func(song *gp.Song) *gp.BendEffect {
		return song.Tracks[0].Measures[8].Voices[0].Beats[0].Effect.TremoloBar
	}
	if h := dip(s); h == nil || len(h.Points) != 3 || h.Points[1].Value != -4 {
		t.Fatalf("source dip %+v", h)
	}
	data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if dip(boundaryParse(t, data)) != nil || !slices.Contains(textReportCodes(report), "gp8.omit.gp3-tremolo-bar") {
		t.Error("expected GP3 source dip to be inactive")
	}
	dip(s).Points[1].Value = -2
	if got := dip(boundaryParse(t, boundaryExport(t, s))); got == nil || len(got.Points) < 3 || got.Points[1].Value != -2 {
		t.Errorf("edited dip %+v", got)
	}
}
