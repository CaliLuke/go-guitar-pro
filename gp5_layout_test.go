// SPDX-License-Identifier: MIT

package goguitarpro

import "testing"

// Desktop control: repeat a single 4/4 sixteenth-note bar. The opening
// meter consumes space. With F sharp, a three-digit system number is
// enough to push the last bar onto the next line. E on either octave
// continues to fit. No score metadata or saved layout is involved.
func TestGP5SystemNumberClearance(t *testing.T) {
	for _, tc := range []struct {
		name  string
		fret  int16
		after int
	}{
		{"open", 0, 3}, {"sharp", 2, 2}, {"octave", 12, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			song := &Song{Version: Version{Number: [3]byte{5}}}
			track := &Track{Settings: TrackSettings{Notation: true, Tablature: true}, Staves: []Staff{{Strings: []GuitarString{{Value: 64}}}}}
			for range 144 {
				beats := make([]Beat, 16)
				for j := range beats {
					beats[j] = Beat{Duration: Duration{Value: 16}, Notes: []Note{{String: 1, Value: tc.fret}}}
				}
				track.Measures = append(track.Measures, Measure{Voices: []Voice{{Beats: beats}}})
				song.MeasureHeaders = append(song.MeasureHeaders, MeasureHeader{TimeSignature: defaultTimeSignature()})
			}
			layout := legacyPartLayout(track, song)
			if layout == nil {
				t.Fatal("missing GP5 systems")
			}
			first := 1
			for _, got := range layout.BarsPerSystem {
				want := 3
				if first == 1 {
					want = 2
				} else if first >= 100 {
					want = tc.after
				}
				if got != min(want, 145-first) {
					t.Fatalf("bar %d: got %d bars in system, want %d", first, got, min(want, 145-first))
				}
				first += got
			}
			if first != 145 {
				t.Errorf("layout covered %d of 144 bars", first-1)
			}
		})
	}
}
