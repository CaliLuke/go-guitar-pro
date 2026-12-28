// SPDX-License-Identifier: MIT

package integration_test

import (
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8TrillSpeedPolicy(t *testing.T) {
	for _, speed := range []uint16{16, 32, 64} {
		s := noteTargetPolicySong(t)
		note := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
		note.Effect.Trill = &gp.TrillEffect{Fret: 7, Duration: gp.Duration{Value: speed, TupletEnters: 1, TupletTimes: 1}}
		note.Effect.PalmMute = true
		note.Effect.Staccato = true
		parsed := assertNoteTargetPolicy(t, s, "", gp.ExportDispositionNormalized)
		got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1]
		want := s.Tracks[0].Measures[0].Voices[0].Beats[1]
		n := got.Notes[0]
		if got.Duration != want.Duration || !reflect.DeepEqual(got.ExactStart, want.ExactStart) || n.Value != 3 || n.Effect.Trill == nil || n.Effect.Trill.Fret != 7 || n.Effect.Trill.Duration != (gp.Duration{Value: speed, TupletEnters: 1, TupletTimes: 1}) || !n.Effect.LetRing || !n.Effect.PalmMute || !n.Effect.Staccato {
			t.Fatalf("trill speed%d changed unrelated semantics %#v", speed, got)
		}
	}
}

var trillProperty = regexp.MustCompile(`<XProperty id="688062467">\s*<Int>([^<]*)</Int>\s*</XProperty>`)

func TestGP8TrillPeriodRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		duration gp.Duration
		ticks    string
	}{
		{gp.Duration{Value: 16}, "120"},
		{gp.Duration{Value: 32}, "60"},
		{gp.Duration{Value: 64}, "30"},
		{gp.Duration{Value: 32, TupletEnters: 3, TupletTimes: 2}, "40"},
		{gp.Duration{Value: 16, TupletEnters: 3, TupletTimes: 2}, "80"},
		{gp.Duration{Value: 32, Dotted: true}, "90"},
		{gp.Duration{Value: 8}, "240"},
		{gp.Duration{Value: 4}, "480"},
	} {
		t.Run(tc.ticks, func(t *testing.T) {
			s := noteTargetPolicySong(t)
			note := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
			note.Effect.Trill = &gp.TrillEffect{Fret: 127, Duration: tc.duration}
			data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
			if err != nil {
				t.Fatal(err)
			}
			if slices.Contains(textReportCodes(report), "gp8.normalize.trill-duration") {
				t.Errorf("unexpected trill policy: %v", report)
			}
			if match := trillProperty.FindStringSubmatch(boundaryGPIF(t, data)); match == nil || match[1] != tc.ticks {
				t.Errorf("missing period %s", tc.ticks)
			}
			got := boundaryParse(t, data).Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Trill
			if got == nil || got.Fret != 127 {
				t.Fatalf("trill target: %v", got)
			}
			want, err := tc.duration.ExactScoreTime()
			if err != nil {
				t.Fatal(err)
			}
			actual, err := got.Duration.ExactScoreTime()
			if err != nil || actual != want {
				t.Fatalf("duration %v became %v (%v)", tc.duration, got.Duration, err)
			}
		})
	}
}

func TestTrillValueBoundaries(t *testing.T) {
	raw := mustReadFixture(t, "../testdata/gp5/trills.gp5")
	s := boundaryParse(t, raw)
	xml := boundaryGPIF(t, boundaryExport(t, s))
	for _, target := range []int{-1, 128, 256, 317} {
		altered := strings.Replace(xml, "<Trill>61</Trill>", "<Trill>"+strconv.Itoa(target)+"</Trill>", 1)
		if _, err := gp.Parse(boundaryArchive(t, altered)); err == nil {
			t.Errorf("accepted trill pitch %d", target)
		}
	}
	property := trillProperty.FindString(xml)
	if !strings.Contains(property, "<Int>120</Int>") || !strings.Contains(xml, "<Trill>61</Trill>") {
		t.Fatal("unexpected control trill")
	}
	absent := boundaryParse(t, boundaryArchive(t, strings.Replace(xml, property, "", 1)))
	if got := absent.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Trill; got == nil || got.Duration.Value != 16 {
		t.Fatalf("missing period: %v", got)
	}
	for _, replacement := range []string{
		property + property,
		strings.Replace(property, "120", "0", 1),
		strings.Replace(property, "120", "oops", 1),
		strings.Replace(property, "120", "-5", 1),
		strings.Replace(property, "120", "2147483647", 1),
	} {
		if _, err := gp.Parse(boundaryArchive(t, strings.Replace(xml, property, replacement, 1))); err == nil {
			t.Errorf("accepted invalid period %s", replacement)
		}
	}
	raw[len(raw)-50] = 255
	if _, err := gp.Parse(raw); err == nil {
		t.Error("unsigned GP5 trill fret wrapped before tuning was applied")
	}
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Trill.Fret = -1
	if data, err := gp.Export(s, gp.ExportFormatGP8); err == nil || len(data) != 0 {
		t.Fatal("exported a negative trill pitch")
	}
}

func TestGP6TrillPlayback(t *testing.T) {
	s := nativeFixture(t, "gp6/trills.gpx")
	trill := func(song *gp.Song) *gp.TrillEffect {
		return song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Trill
	}
	n := trill(s)
	if n == nil || n.Fret != 61 || n.Duration.Value != 16 {
		t.Fatalf("GP6 trill source %+v", n)
	}
	data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(textReportCodes(report), "gp8.omit.gp6-trill-target") || trill(boundaryParse(t, data)) != nil || !strings.Contains(trillProperty.FindString(boundaryGPIF(t, data)), "<Int>120</Int>") {
		t.Error("GP6 unedited trill must retain only its period in GP8")
	}
	n.Fret = 64
	data, report, err = gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got := trill(boundaryParse(t, data)); got == nil || *got != *n || slices.Contains(textReportCodes(report), "gp8.omit.gp6-trill-target") {
		t.Errorf("edited trill: %+v", got)
	}
}
