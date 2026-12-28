// SPDX-License-Identifier: MIT

package integration_test

import (
	"strings"
	"testing"
)

func TestGP8TuningLabelNativeText(t *testing.T) {
	song := noteTargetPolicySong(t)
	const label = "Guitar & Bass <custom>"
	song.Tracks[0].Staves[0].TuningName = label
	data := boundaryExport(t, song)
	if !strings.Contains(boundaryGPIF(t, data), "<Label><![CDATA["+label+"]]></Label>") {
		t.Error("Guitar Pro discards the tuning label without CDATA")
	}
	if got := boundaryParse(t, data).Tracks[0].Staves[0].TuningName; got != label {
		t.Errorf("label = %q", got)
	}
}

func TestGPIFTuningPresentation(t *testing.T) {
	for _, tc := range []struct{ fixture, tag string }{
		{"gp7/bends-advanced.gp", "<Instrument>Guitar</Instrument>"},
		{"gp7/track-balance.gp", "<LabelVisible>false</LabelVisible>"},
	} {
		s := nativeFixture(t, tc.fixture)
		raw := boundaryGPIF(t, boundaryExport(t, s))
		if !strings.Contains(raw, tc.tag) {
			t.Errorf("%s: missing %s", tc.fixture, tc.tag)
		}
	}
}

func TestLegacyTuningSpelling(t *testing.T) {
	s := nativeFixture(t, "gp5/No Wah.gp5")
	for _, tc := range []struct {
		low, shift int
		flat       bool
	}{{40, 0, false}, {39, -1, true}, {38, -2, true}, {36, -2, false}} {
		for i, pitch := range []int{64, 59, 55, 50, 45, 40} {
			v := pitch + tc.shift
			if i == 5 {
				v = tc.low
			}
			s.Tracks[0].Staves[0].Strings[i].Value = int8(v)
			s.Tracks[0].Strings[i].Value = int8(v)
		}
		raw := boundaryGPIF(t, boundaryExport(t, s))
		if strings.Contains(raw, `name="TuningFlat"`) != tc.flat {
			t.Errorf("low %d shift %d: expected flat spelling %v", tc.low, tc.shift, tc.flat)
		}
	}
}
