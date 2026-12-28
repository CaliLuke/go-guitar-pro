// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"testing"
)

func TestConformanceNotePlayback(t *testing.T) { runConformanceNotePlayback(newConformanceRun(t)) }

func runConformanceNotePlayback(run *conformanceRun) {
	t := run.t
	song := conformanceNoteTargetSong(t)
	note := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	main := NotePlayback{Offset: -30, Velocity: 60, RelativeVelocity: -2}
	grace := NotePlayback{Offset: 60, RelativeVelocity: 3}
	note.Playback = main
	note.Effect.Graces = []GraceEffect{{Fret: 2, Velocity: Forte, Duration: 32, Playback: grace}}
	data, err := Export(song, ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	wire := conformanceWireDocument(t, data).Notes.Notes
	run.Wire("gpifNote.Offset", wire[1].Offset, int32(-30))
	run.Wire("gpifNote.Velocity", wire[1].Velocity, uint8(60))
	run.Wire("gpifNote.RelativeVelocity", wire[1].RelativeVelocity, int32(-2))
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	n := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	run.Preserved("Note.Playback", n.Playback, main)
	run.Preserved("GraceEffect.Playback", n.Effect.Graces[0].Playback, grace)
	run.Preserved("NotePlayback.Offset", n.Playback.Offset, int32(-30))
	run.Preserved("NotePlayback.Velocity", n.Playback.Velocity, uint8(60))
	run.Preserved("NotePlayback.RelativeVelocity", n.Playback.RelativeVelocity, int32(-2))
}

type playbackFact struct {
	Start, End, Gain, Velocity, Trill int
	Duration                          float64
}

func TestAlphaTabNotePlayback(t *testing.T) {
	requireAlphaTabConformance(t)
	song := conformanceNoteTargetSong(t)
	n := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	n.Effect.LetRing = false
	n.DurationPercent = .75
	n.Playback = NotePlayback{Offset: -30, Velocity: 60, RelativeVelocity: -2}
	data, err := Export(song, ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	var facts []playbackFact
	readAlphaTabOracleFacts(t, "--playback", writeConformanceFixture(t, data), &facts)
	if len(facts) != 1 || facts[0].Start != -60 || facts[0].End != -60 || facts[0].Gain != -2 || facts[0].Velocity != 60 || facts[0].Duration != .75 {
		t.Fatalf("playback %+v", facts)
	}
}
