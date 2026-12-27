// SPDX-License-Identifier: MIT

package integration_test

import (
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
