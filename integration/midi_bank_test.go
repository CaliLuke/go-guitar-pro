// SPDX-License-Identifier: MIT

package integration_test

import (
	"slices"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP5ChannelBankPlayback(t *testing.T) {
	data := mustReadFixture(t, "../testdata/gp5/No Wah.gp5")
	const bankOffset = 0x54c
	if data[bankOffset] != 0 {
		t.Fatal("bank control changed")
	}
	data[bankOffset] = 77
	s := boundaryParse(t, data)
	channel := func(song *gp.Song) *gp.MidiChannel { return &song.Channels[song.Tracks[0].ChannelIndex] }
	if channel(s).Bank != 77 {
		t.Fatal("lost GP5 bank")
	}
	for _, tc := range []struct{ source, want int32 }{{77, 0}, {256, 256}} {
		channel(s).Bank = tc.source
		out, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if got := channel(boundaryParse(t, out)).Bank; got != tc.want || channel(s).Bank != tc.source {
			t.Errorf("bank %d reopened as %d, want %d", tc.source, got, tc.want)
		}
		if slices.Contains(textReportCodes(report), "gp8.normalize.gp5-midi-bank") != (tc.source != tc.want) {
			t.Errorf("unexpected bank report for %d", tc.source)
		}
	}
}
