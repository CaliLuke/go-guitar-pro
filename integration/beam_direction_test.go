// SPDX-License-Identifier: MIT

package integration_test

import (
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP5StemInversion(t *testing.T) {
	s := nativeFixture(t, "gp5/beaming-mode.gp5")
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		for _, m := range []int{4, 5} {
			for i, b := range song.Tracks[0].Measures[m].Voices[0].Beats[:2] {
				if b.PreferredBeamDirection != gp.VoiceDirectionNone || b.InvertBeamDirection != (m == 5) {
					t.Errorf("bar %d beat %d got preferred %d inversion %v", m+1, i+1, b.PreferredBeamDirection, b.InvertBeamDirection)
				}
			}
		}
	}
}

func TestGP5BeamOverrides(t *testing.T) {
	for _, tc := range []struct {
		file      string
		bar, beat int
		want      gp.BeatBeamingMode
	}{
		{"beaming-mode", 1, 1, gp.BeatBeamingForceMerge},
		{"beaming-mode", 2, 0, gp.BeatBeamingForceSplit},
		{"beaming-mode", 3, 0, gp.BeatBeamingAuto},
		{"Unknown", 3, 0, gp.BeatBeamingAuto},
	} {
		s := nativeFixture(t, "gp5/"+tc.file+".gp5")
		next := s.Tracks[0].Measures[tc.bar].Voices[0].Beats[tc.beat+1].Display
		if tc.want == gp.BeatBeamingAuto && next.BreakSecondary == 0 && !next.ForceBeam {
			t.Fatalf("missing legacy control in %s: %+v", tc.file, next)
		}
		for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
			if got := song.Tracks[0].Measures[tc.bar].Voices[0].Beats[tc.beat].BeamingMode; got != tc.want {
				t.Errorf("%s bar %d beat %d with next display %+v got %v want %v", tc.file, tc.bar+1, tc.beat+1, next, got, tc.want)
			}
		}
	}
}
