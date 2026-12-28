// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"os"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func mixerTransitionControl(t *testing.T, all, collision bool) *gp.Song {
	t.Helper()
	data, err := os.ReadFile("../testdata/gp5/No Wah.gp5")
	if err != nil {
		t.Fatal(err)
	}
	// Replace the single whole note with four quarters. Beat two changes
	// volume and pan over two quarters. All other controllers are absent.
	normal := []byte{0, 0, 0x40, 0x20, 1, 2, 0, 0, 0}
	beat := append([]byte{0x10, 0}, bytes.Repeat([]byte{255}, 17)...)
	beat = append(beat, 8, 5, 255, 255, 255, 255, 1, 0, 0, 0, 0, 255, 255, 255, 255, 2, 2)
	flags := byte(0)
	if all {
		flags = 3
	}
	beat = append(beat, flags, 255, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0)
	beat = append(beat, normal[2:]...)
	last := normal
	if collision {
		last = bytes.Clone(beat)
		last[19], last[20], last[34], last[35] = 1, 1, 0, 0
	}
	prefix := data[:len(data)-23]
	suffix := data[len(data)-10:]
	return boundaryParse(t, bytes.Join([][]byte{prefix, {4, 0, 0, 0}, normal, beat, normal, last, suffix}, nil))
}

func TestGP5MixerTransitions(t *testing.T) {
	for _, all := range []bool{false, true} {
		s := mixerTransitionControl(t, all, false)
		out := boundaryExport(t, s)
		raw := boundaryGPIF(t, out)
		if all && (!strings.Contains(raw, "<Type>DSPParam_00</Type>") || !strings.Contains(raw, `<Effect id="I01_VolumeAndPan">`)) {
			t.Error("missing master automation")
		}
		for _, v := range []*gp.Song{s, boundaryParse(t, out)} {
			if len(v.VolumeAutomations) != 2 || len(v.PanAutomations) != 2 {
				t.Errorf("expected two points, got %+v %+v", v.VolumeAutomations, v.PanAutomations)
				continue
			}
			start, end := v.VolumeAutomations[0], v.VolumeAutomations[1]
			if start.Master != all || end.Master != all || v.PanAutomations[0].Master != all || v.PanAutomations[1].Master != all {
				t.Fatalf("wrong mixer target: %+v %+v", v.VolumeAutomations, v.PanAutomations)
			}
			if start.Position != .25 || !start.Linear || start.Value != .5 || end.Position != .75 || end.Linear || end.Value != .43 || v.PanAutomations[1].Value != .3125 {
				t.Error("wrong transition", v.VolumeAutomations, v.PanAutomations)
			}
		}

		edited := boundaryParse(t, out)
		edited.VolumeAutomations = nil
		edited.PanAutomations[1].Value = .125
		round := boundaryParse(t, boundaryExport(t, edited))
		if len(round.VolumeAutomations) != 0 || len(round.PanAutomations) != 2 || round.PanAutomations[1].Value != .125 {
			t.Errorf("mixer edits lost: %+v %+v", round.VolumeAutomations, round.PanAutomations)
		}
	}
}

func TestGP5CoincidentMixerChanges(t *testing.T) {
	s := mixerTransitionControl(t, false, true)
	for _, out := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		v, p := out.VolumeAutomations, out.PanAutomations
		if len(v) != 3 || v[1].Position != .7499 || v[1].Value != .43 || v[2].Position != .75 || v[2].Value != .05 || len(p) != 3 || p[1].Position != .7499 || p[2].Value != .0625 {
			t.Fatalf("coincident mixer changes: %+v %+v", v, p)
		}
	}
}

func TestGP8MasterAndTrackAreIndependent(t *testing.T) {
	s := mixerTransitionControl(t, true, false)
	s.VolumeAutomations = append(s.VolumeAutomations, gp.VolumeAutomation{Position: .25, Value: .9})
	out := boundaryParse(t, boundaryExport(t, s))
	if len(out.VolumeAutomations) != 3 || !out.VolumeAutomations[0].Master || out.VolumeAutomations[2].Master || out.VolumeAutomations[2].Value != .9 {
		t.Fatalf("mixer targets merged: %+v", out.VolumeAutomations)
	}
	s.VolumeAutomations[0].Track = 1
	if _, err := gp.Export(s, gp.ExportFormatGP8); err == nil {
		t.Error("accepted ambiguous master target")
	}
}

func TestGP7MasterFaderEdit(t *testing.T) {
	s := nativeFixture(t, "gp7/beat-tempo-change.gp")
	if len(s.VolumeAutomations) == 0 || !s.VolumeAutomations[0].Master || s.VolumeAutomations[0].Value != .76 {
		t.Fatal("missing named master fader point")
	}
	s.VolumeAutomations[0].Value = .4
	out := boundaryParse(t, boundaryExport(t, s))
	if len(out.VolumeAutomations) == 0 || !out.VolumeAutomations[0].Master || out.VolumeAutomations[0].Value != .4 {
		t.Fatal("named master edit lost")
	}
}
