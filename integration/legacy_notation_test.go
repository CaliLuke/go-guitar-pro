// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"fmt"
	"os"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestLegacyInstrumentDisplayPitch(t *testing.T) {
	// Guitar Pro 8.1.5 conversions of bends with only channel one's program changed.
	for _, version := range []int{3, 4, 5} {
		raw, err := os.ReadFile(fmt.Sprintf("../testdata/gp%d/bends.gp%d", version, version))
		if err != nil {
			t.Fatal(err)
		}
		offset := bytes.Index(raw, bytes.Repeat([]byte{25, 0, 0, 0, 13, 8, 0, 0, 0, 0, 0, 0}, 2))
		if offset < 0 {
			t.Fatal("missing channel table")
		}
		for program, want := range map[byte]int32{25: -12, 47: 12, 55: 0, 56: -2, 58: -9, 60: -7, 64: -2, 66: -14, 72: 0, 105: 0} {
			raw[offset] = program
			s, err := gp.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			st := s.Tracks[0].Staves[0]
			if st.DisplayTranspositionPitch != want || st.TranspositionPitch != 0 {
				t.Errorf("GP%d program %d display %d sounding %d, want %d and 0", version, program, st.DisplayTranspositionPitch, st.TranspositionPitch, want)
			}
		}
	}
}

func TestLegacyNativeNotation(t *testing.T) {
	for path, check := range map[string]func(*testing.T, *gp.Song){
		"gp6/serenade.gpx": func(t *testing.T, s *gp.Song) {
			for m, header := range s.MeasureHeaders {
				if header.KeySignature.Key != -2 || s.Tracks[0].Measures[m].KeySignature != header.KeySignature {
					t.Fatalf("measure %d: expected concert B flat, got %+v", m, header.KeySignature)
				}
			}
		},
		"gp6/chords.gpx": func(t *testing.T, s *gp.Song) {
			n := s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[1]
			if n.AccidentalMode != gp.NoteAccidentalFlat {
				t.Errorf("lost direct flat, got %v", n.AccidentalMode)
			}
		},
		"gp3/Effects.gp3": func(t *testing.T, s *gp.Song) {
			h := s.Tracks[0].Measures[3].Voices[0].Beats[1].Notes[0].Effect.Harmonic
			if h == nil || h.FretFloat == nil || *h.FretFloat != 12 {
				t.Errorf("expected octave artificial harmonic, got %+v", h)
			}
		},
		"gp5/Harmonics.gp5": func(t *testing.T, s *gp.Song) {
			h := s.Tracks[0].Measures[0].Voices[0].Beats[2].Notes[0].Effect.Harmonic
			if h == nil || h.FretFloat == nil || *h.FretFloat != 12 {
				t.Errorf("expected tapped interval of 12, got %+v", h)
			}
		},
		"gp5/canon.gp5": func(t *testing.T, s *gp.Song) {
			beats := s.Tracks[0].Measures[202].Voices[0].Beats
			for _, beat := range beats[:2] {
				h := beat.Notes[0].Effect.Harmonic
				if h == nil || h.FretFloat == nil || *h.FretFloat != 19 || h.Kind != gp.HarmonicTypePinch {
					t.Fatalf("expected sustained pinch harmonic at 19, got %+v", h)
				}
			}
			if beats[0].Notes[0].Effect.Harmonic.FretFloat == beats[1].Notes[0].Effect.Harmonic.FretFloat {
				t.Fatal("shared harmonic position")
			}
			for m := 211; m <= 220; m++ {
				beats := s.Tracks[2].Measures[m].Voices[0].Beats
				if len(beats) != 2 || beats[0].Duration.Value != 4 || beats[1].Duration.Value != 2 || !beats[1].Duration.Dotted {
					t.Fatalf("bar %d: missing sustained quarter and dotted half", m)
				}
				for _, b := range beats {
					if len(b.Notes) != 1 || b.Notes[0].Kind != gp.NoteTypeTie || !b.Notes[0].TieOrigin || b.Notes[0].Value != 10 {
						t.Fatalf("bar %d: wrong tie", m)
					}
				}
			}
		},
		"gp4/fade-to-black.gp4": func(t *testing.T, s *gp.Song) {
			for _, m := range []int{152, 155} {
				found := false
				for _, n := range s.Tracks[4].Measures[m].Voices[0].Beats[0].Notes {
					if n.String == 4 && n.Kind == gp.NoteTypeTie && n.Value == 5 {
						found = true
					}
				}
				if !found {
					t.Errorf("missing held note at measure %d", m)
				}
			}
		},
	} {
		t.Run(path, func(t *testing.T) {
			s, err := gp.ParseFile("../testdata/" + path)
			if err != nil {
				t.Fatal(err)
			}
			check(t, s)
			b, err := gp.Export(s, gp.ExportFormatGP8)
			if err != nil {
				t.Fatal(err)
			}
			after, err := gp.Parse(b)
			if err != nil {
				t.Fatal(err)
			}
			check(t, after)
		})
	}
}
