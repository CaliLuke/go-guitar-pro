// SPDX-License-Identifier: MIT

package integration_test

import (
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestLegacyGuitarDisplayOctave(t *testing.T) {
	for _, path := range []string{"gp3/bends.gp3", "gp4/bends.gp4", "gp5/bends.gp5"} {
		t.Run(path, func(t *testing.T) {
			song, err := gp.ParseFile("../testdata/" + path)
			if err != nil {
				t.Fatal(err)
			}
			staff := &song.Tracks[0].Staves[0]
			if staff.DisplayTranspositionPitch != -12 || staff.TranspositionPitch != 0 {
				t.Fatalf("display and sounding offsets = %d, %d, want -12, 0", staff.DisplayTranspositionPitch, staff.TranspositionPitch)
			}
			staff.DisplayTranspositionPitch = 0
			data, _, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
			if err != nil {
				t.Fatal(err)
			}
			reopened, err := gp.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			if got := reopened.Tracks[0].Staves[0].DisplayTranspositionPitch; got != 0 {
				t.Fatalf("explicit unison edit reverted to %d", got)
			}
		})
	}
}
