// SPDX-License-Identifier: MIT

package integration_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8NoteDurationPercentagePolicy(t *testing.T) {
	for _, value := range []float32{.5, .75, 1} {
		s := noteTargetPolicySong(t)
		voice := &s.Tracks[0].Measures[0].Voices[0]
		origin := &voice.Beats[1].Notes[0]
		origin.DurationPercent = value
		origin.TieOrigin = true
		dest := *origin
		dest.Kind = gp.NoteTypeTie
		dest.TieOrigin = false
		dest.DurationPercent = 1
		voice.Beats = append(voice.Beats, gp.Beat{Duration: gp.Duration{Value: 4, TupletEnters: 1, TupletTimes: 1}, Status: gp.BeatStatusNormal, Dynamics: 95, Notes: []gp.Note{dest}})
		code := "gp8.omit.note-duration-percent"
		if value == 1 {
			code = ""
		}
		parsed := assertNoteTargetPolicy(t, s, code, gp.ExportDispositionOmitted)
		got := parsed.Tracks[0].Measures[0].Voices[0].Beats
		for bi := range got {
			want := voice.Beats[bi]
			if got[bi].Duration != want.Duration || !reflect.DeepEqual(got[bi].ExactStart, want.ExactStart) {
				t.Fatalf("rhythm changed at beat%d", bi)
			}
			for ni, n := range got[bi].Notes {
				src := want.Notes[ni]
				if n.DurationPercent != 1 || n.Value != src.Value || n.String != src.String || n.Kind != src.Kind || n.TieOrigin != src.TieOrigin || n.Effect.LetRing != src.Effect.LetRing {
					t.Fatalf("note semantics changed %#v", n)
				}
			}
		}
	}
}
func TestGP8RejectsInvalidDurationPercentages(t *testing.T) {
	for _, value := range []float32{-.01, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		s := noteTargetPolicySong(t)
		s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].DurationPercent = value
		diagnostics := gp.ValidateSong(s)
		found := false
		for _, d := range diagnostics {
			if d.Code == "score.note.duration-percent" && d.Location == (gp.ScoreLocation{Beat: 1}) {
				found = true
			}
		}
		if !found {
			t.Fatalf("invalid fraction %v lacks scoped diagnostic %#v", value, diagnostics)
		}
		data, _, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if err == nil || len(data) != 0 {
			t.Fatalf("invalid fraction %v exported", value)
		}
	}
}

func TestGP8NotePlaybackDuration(t *testing.T) {
	s := noteTargetPolicySong(t)
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	n.Effect.LetRing = false
	for _, v := range []float32{.5, .75, 2, 12, 1} {
		n.DurationPercent = v
		data := boundaryExport(t, s)
		parsed := boundaryParse(t, data)
		beat := parsed.Tracks[0].Measures[0].Voices[0].Beats[1]
		if beat.Notes[0].DurationPercent != v || beat.Duration != s.Tracks[0].Measures[0].Voices[0].Beats[1].Duration {
			t.Fatalf("duration %g became %g, beat %+v", v, beat.Notes[0].DurationPercent, beat.Duration)
		}
		s = parsed
		n = &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	}
}

func TestGP8MalformedPlaybackDuration(t *testing.T) {
	s := noteTargetPolicySong(t)
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	n.Effect.LetRing = false
	n.DurationPercent = .75
	base := boundaryGPIF(t, boundaryExport(t, s))
	for _, v := range []string{"-1", "0", "NaN", "Inf", "1e40", "1e-50", "bad"} {
		raw := strings.Replace(base, "<Duration>0.75</Duration>", "<Duration>"+v+"</Duration>", 1)
		if raw == base {
			t.Fatal("missing note duration")
		}
		if _, err := gp.Parse(boundaryArchive(t, raw)); err == nil {
			t.Errorf("accepted invalid note duration %s", v)
		}
	}
}

func TestGP5DurationPlaybackAndEdit(t *testing.T) {
	s := nativeFixture(t, "gp5/other-effects.gp5")
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	if n.DurationPercent != .75 {
		t.Fatalf("legacy duration %g", n.DurationPercent)
	}
	for _, tc := range []struct{ raw, want float32 }{{.75, 1}, {.625, .625}} {
		n.DurationPercent = tc.raw
		data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got := boundaryParse(t, data).Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].DurationPercent; got != tc.want || n.DurationPercent != tc.raw {
			t.Errorf("GP5 %g after export %g, GP8 playback %g want %g", tc.raw, n.DurationPercent, got, tc.want)
		}
		found := false
		for _, entry := range report.Entries {
			if entry.Code == "gp8.normalize.legacy-note-duration" && entry.Location == (gp.ScoreLocation{}) && entry.Disposition == gp.ExportDispositionNormalized {
				found = true
			}
		}
		if found != (tc.raw == .75) {
			t.Errorf("duration %g normalization reported %t", tc.raw, found)
		}
	}
}
