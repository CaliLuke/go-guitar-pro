// SPDX-License-Identifier: MIT

package integration_test

import (
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8NotePlaybackSource(t *testing.T) {
	base := boundaryGPIF(t, boundaryExport(t, noteTargetPolicySong(t)))
	const settings = "<RelativeVelocity>-2</RelativeVelocity><Velocity>60</Velocity><Offset>-30</Offset>"
	raw := strings.Replace(base, "</Note>", settings+"</Note>", 1)
	song := boundaryParse(t, boundaryArchive(t, raw))
	got := boundaryGPIF(t, boundaryExport(t, song))
	// The first beat is a rest. Check the dynamic inside the sounded beat.
	at := strings.Index(got, "<Notes>")
	if at < 0 {
		t.Fatal("missing note references")
	}
	start := strings.LastIndex(got[:at], "<Beat ")
	if start < 0 || !strings.Contains(got[start:at], "<Dynamic>") {
		t.Fatal("Guitar Pro clears relative gain if Dynamic follows Notes")
	}
	for _, field := range []string{"<Offset>-30</Offset>", "<Velocity>60</Velocity>", "<RelativeVelocity>-2</RelativeVelocity>"} {
		if !strings.Contains(got, field) {
			t.Errorf("missing %s on exported note", field)
		}
	}
	for _, bad := range []string{"<Velocity>128</Velocity>", "<Velocity>-1</Velocity>", "<Offset>2147483648</Offset>", "<RelativeVelocity>1.5</RelativeVelocity>"} {
		if _, err := gp.Parse(boundaryArchive(t, strings.Replace(raw, settings, bad, 1))); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

func TestGP8NotePlaybackEdits(t *testing.T) {
	song := noteTargetPolicySong(t)
	note := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	note.Playback = gp.NotePlayback{Offset: 60, Velocity: 127}
	grace := gp.GraceEffect{Fret: 2, Duration: 32, Velocity: gp.Forte, Playback: gp.NotePlayback{Offset: -30, RelativeVelocity: 3}}
	note.Effect.Graces = []gp.GraceEffect{grace}
	got := boundaryParse(t, boundaryExport(t, song))
	result := &got.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	if result.Playback != note.Playback || len(result.Effect.Graces) != 1 || result.Effect.Graces[0].Playback != grace.Playback {
		t.Fatalf("playback changed %+v", result)
	}
	result.Playback = gp.NotePlayback{}
	raw := boundaryGPIF(t, boundaryExport(t, got))
	if strings.Contains(raw, "<Velocity>") || strings.Contains(raw, "<Offset>60</Offset>") {
		t.Fatal("cleared playback settings reappeared")
	}
	for _, playback := range []*gp.NotePlayback{&result.Playback, &result.Effect.Graces[0].Playback} {
		playback.Velocity = 128
		if data, err := gp.Export(got, gp.ExportFormatGP8); err == nil || len(data) != 0 {
			t.Fatal("invalid velocity exported")
		}
		playback.Velocity = 0
	}
}

func TestGP8GracePlaybackDuration(t *testing.T) {
	s := noteTargetPolicySong(t)
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	n.Effect.Graces = []gp.GraceEffect{{Fret: 2, Duration: 32, Velocity: gp.Forte}}
	raw := boundaryGPIF(t, boundaryExport(t, s))
	raw = strings.Replace(raw, "</Note>", "<Duration>0.75</Duration></Note>", 1)
	got := boundaryGPIF(t, boundaryExport(t, boundaryParse(t, boundaryArchive(t, raw))))
	if pos := strings.Index(got, "</Note>"); pos < 0 || !strings.Contains(got[:pos], "<Duration>0.75</Duration>") {
		t.Error("grace lost custom playback length")
	}
}
