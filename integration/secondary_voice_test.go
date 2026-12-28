// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"os"
	"testing"
)

func gp5VoiceControl(t *testing.T, secondary []byte) []byte {
	t.Helper()
	src, err := os.ReadFile("../testdata/gp5/No Wah.gp5")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(src, []byte{1, 0, 0, 0, 0x40, 0, 0, 0, 0, 0}) {
		t.Fatal("expected single empty second voice")
	}
	return append(src[:len(src)-6], secondary...)
}

func TestGP5SecondaryVoiceRhythm(t *testing.T) {
	for _, raw := range [][]byte{
		{0x60, 0, 0, 3, 0, 0, 0, 0, 0, 0},
		{0x41, 0, 1, 0, 0, 0},
		{0x61, 0, 1, 5, 0, 0, 0, 0, 0x40, 0},
	} {
		s := boundaryParse(t, gp5VoiceControl(t, raw))
		if len(s.Tracks[0].Measures[0].Voices[1].Beats) != 0 {
			t.Errorf("placeholder became timed content for %x", raw)
		}
		got := boundaryParse(t, boundaryExport(t, s))
		if len(got.Tracks[0].Measures[0].Voices) != 1 {
			t.Errorf("phantom GP8 rest for %x", raw)
		}
	}
}

func TestGP5SecondaryVoiceTempo(t *testing.T) {
	// A 90 BPM change and a sounded note in the second voice.
	raw := append([]byte{0x10, 0}, bytes.Repeat([]byte{0xff}, 23)...)
	raw = append(raw, 1, 0, 0, 0, 0, 90, 0, 0, 0, 0, 1, 0, 0xff, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0x40, 0x20, 1, 2, 0, 0, 0)
	s := boundaryParse(t, gp5VoiceControl(t, raw))
	change := s.Tracks[0].Measures[0].Voices[1].Beats[0].Effect.MixTableChange
	if change == nil || change.Tempo == nil || change.Tempo.Value != 90 {
		t.Fatal("lost source tempo")
	}
	if len(s.TempoAutomations) != 0 {
		t.Errorf("promoted inactive tempo %+v", s.TempoAutomations)
	}
	got := boundaryParse(t, boundaryExport(t, s))
	if got.Tempo != 120 || len(got.TempoAutomations) != 1 || got.TempoAutomations[0].Tempo != 120 {
		t.Errorf("opening tempo changed to %+v", got.TempoAutomations)
	}
}

func TestGP5SecondaryVoiceMixer(t *testing.T) {
	raw := append([]byte{0x10, 0, 30}, bytes.Repeat([]byte{0xff}, 16)...)
	raw = append(raw, 7, 9, 255, 255, 255, 255, 1, 0, 0, 0, 0, 90, 0, 0, 0, 0, 0, 0, 1, 0, 255, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 64, 32, 1, 2, 0, 0, 0)
	s := boundaryParse(t, gp5VoiceControl(t, raw))
	m := s.Tracks[0].Measures[0].Voices[1].Beats[0].Effect.MixTableChange
	if m == nil || m.Instrument == nil || m.Instrument.Value != 30 || m.Volume == nil || m.Volume.Value != 7 || m.Balance == nil || m.Balance.Value != 9 {
		t.Fatal("missing secondary voice mix data")
	}
	for range 2 {
		tr := s.Tracks[0]
		if len(tr.Sounds) != 2 || tr.Sounds[1].Program != 30 || len(tr.SoundAutomations) != 1 || tr.SoundAutomations[0].Sound != 0 || len(s.PanAutomations) != 0 || len(s.VolumeAutomations) != 0 {
			t.Fatal("GP5 secondary voice must add the sound without switching instruments or levels")
		}
		s = boundaryParse(t, boundaryExport(t, s))
	}
}
