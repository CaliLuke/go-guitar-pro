// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"os"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP6DrumArticulations(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp6/full-song.gpx")
	if err != nil {
		t.Fatal(err)
	}
	check := func(song *gp.Song) {
		track := song.Tracks[10]
		if len(track.Strings) != 0 || len(track.Staves[0].Strings) != 0 {
			t.Error("GP6 drum kit acquired a guitar tuning")
		}
		count, missing, kicks := 0, 0, 0
		for _, bar := range track.Measures {
			for _, voice := range bar.Voices {
				for _, beat := range voice.Beats {
					for _, note := range beat.Notes {
						if !note.HasPercussionArticulation {
							missing++
							continue
						}
						if track.PercussionArticulations[note.PercussionArticulation].OutputMIDINumber == 0 {
							t.Fatal("missing percussion mapping")
						}
						if track.PercussionArticulations[note.PercussionArticulation].OutputMIDINumber == 36 {
							kicks++
						}
						count++
					}
				}
			}
		}
		if count != 1106 || missing != 0 || kicks != 304 {
			t.Fatalf("mapped %d unassigned %d kicks %d", count, missing, kicks)
		}
	}
	check(song)
	check(boundaryParse(t, boundaryExport(t, song)))
}

func TestUnmappedPercussionInputs(t *testing.T) {
	song := nativeFixture(t, "gp7/percussion.gp")
	track := &song.Tracks[0]
	track.PercussionArticulations = nil
	track.Measures = track.Measures[:1]
	track.Staves = track.Staves[:1]
	song.Tracks = song.Tracks[:1]
	song.MeasureHeaders = song.MeasureHeaders[:1]
	var beats []gp.Beat
	for _, value := range []int16{27, 28, 32, 0} {
		note := gp.Note{Kind: gp.NoteTypeNormal, Value: value, Velocity: gp.Forte, DurationPercent: 1}
		beats = append(beats, gp.Beat{Duration: gp.Duration{Value: 4}, Status: gp.BeatStatusNormal, Dynamics: gp.Forte, Notes: []gp.Note{note}})
	}
	track.Measures[0].Voices = []gp.Voice{{Beats: beats}}
	track.Staves[0].Measures = track.Measures
	if err := gp.FinalizeSong(song); err != nil {
		t.Fatal(err)
	}
	for cycle := 1; cycle <= 2; cycle++ {
		data := boundaryExport(t, song)
		result, err := gp.ParseWithOptions(data, gp.ParseOptions{Strict: true, StrictKinds: []gp.ParseDiagnosticKind{gp.ParseDiagnosticInvalidData}})
		if err != nil {
			t.Fatalf("cycle %d: %v", cycle, err)
		}
		song = result.Song
		got := song.Tracks[0]
		if !got.PercussionTrack || len(got.PercussionArticulations) != 0 {
			t.Fatalf("cycle %d invented kit definitions", cycle)
		}
		for i, b := range beats {
			n := got.Measures[0].Voices[0].Beats[i].Notes[0]
			if n.HasPercussionArticulation || n.Value != b.Notes[0].Value {
				t.Fatalf("cycle %d beat %d got %d assigned %t", cycle, i, n.Value, n.HasPercussionArticulation)
			}
		}
	}
}

func TestLegacyDrumPlayback(t *testing.T) {
	for _, format := range []string{"gp3", "gp4"} {
		t.Run(format, func(t *testing.T) {
			// Convert the first four slots of the single-track note exercise to
			// drums, retaining the binary track layout and ordinary fret bytes.
			data, err := os.ReadFile("../testdata/" + format + "/notes." + format)
			if err != nil {
				t.Fatal(err)
			}
			start := bytes.Index(data, []byte("\x07Track 1")) - 1
			if start < 0 || start+98+4+24 > len(data) {
				t.Fatal("unexpected note exercise layout")
			}
			data[start] |= 1
			data[start+78], data[start+82] = 10, 10
			keys := []byte{38, 40, 82, 122}
			for i, key := range keys {
				data[start+98+4+i*6+5] = key
			}
			source := boundaryParse(t, data)
			song := boundaryParse(t, boundaryExport(t, source))
			track := song.Tracks[0]
			for i, output := range []int{38, 38, 54, 54} {
				n := track.Measures[0].Voices[0].Beats[i].Notes[0]
				if !n.HasPercussionArticulation || n.Value != int16(keys[i]) {
					t.Fatalf("lost input %d", keys[i])
				}
				a := track.PercussionArticulations[n.PercussionArticulation]
				if a.OutputMIDINumber != output || (keys[i] == 40 && a.ElementSoundbankName != "Master-Snare") {
					t.Errorf("input %d plays %d on %s, want MIDI %d", keys[i], a.OutputMIDINumber, a.ElementSoundbankName, output)
				}
			}
		})
	}
}
