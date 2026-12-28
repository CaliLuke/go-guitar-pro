// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"encoding/xml"
	"os"
	"slices"
	"strconv"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP5PercussionGraceInputs(t *testing.T) {
	data, err := os.ReadFile("../testdata/gp5/motherload-percussion-grace.gp5")
	if err != nil {
		t.Fatal(err)
	}
	// Eight identical five-byte GP5 graces are attached to snare notes.
	pattern := []byte{0, 5, 0, 2, 2}
	inputs := []byte{0, 35, 36, 38, 40, 42, 48, 53}
	if bytes.Count(data, pattern) != len(inputs) {
		t.Fatal("expected eight source grace records")
	}
	off := 0
	for _, value := range inputs {
		off += bytes.Index(data[off:], pattern)
		data[off] = value
		off += len(pattern)
	}
	s := boundaryParse(t, data)
	assertDrumGraceInputs(t, s, inputs)
	out := boundaryExport(t, s)
	assertDrumGraceInputs(t, boundaryParse(t, out), inputs)
	var doc struct {
		Notes []struct {
			Articulation int `xml:"InstrumentArticulation"`
			Properties   []struct {
				String *int `xml:"String"`
			} `xml:"Properties>Property"`
		} `xml:"Notes>Note"`
		Beats []struct {
			Grace string `xml:"GraceNotes"`
			Notes string `xml:"Notes"`
		} `xml:"Beats>Beat"`
	}
	if err := xml.Unmarshal([]byte(boundaryGPIF(t, out)), &doc); err != nil {
		t.Fatal(err)
	}
	slots := []int{0, 1, 0, 4, 0, 5, 3, 6}
	i := 0
	for _, beat := range doc.Beats {
		if beat.Grace != "OnBeat" {
			continue
		}
		id, err := strconv.Atoi(beat.Notes)
		if err != nil {
			t.Fatal(err)
		}
		n := doc.Notes[id]
		if i == 0 && n.Articulation != -1 {
			t.Error("unassigned grace acquired a sound")
		}
		slot := -1
		for _, p := range n.Properties {
			if p.String != nil {
				slot = *p.String
			}
		}
		if i >= len(slots) || slot != slots[i] {
			t.Errorf("grace %d: slot %d", i, slot)
		}
		i++
	}
	if i != len(inputs) {
		t.Fatalf("got %d grace beats", i)
	}
}

func assertDrumGraceInputs(t *testing.T, s *gp.Song, inputs []byte) {
	t.Helper()
	var got []byte
	for _, m := range s.Tracks[6].Measures {
		for _, b := range m.Voices[0].Beats {
			for _, n := range b.Notes {
				for _, g := range n.Effect.Graces {
					if n.Value != 38 {
						t.Errorf("owner changed to %d", n.Value)
					}
					got = append(got, byte(g.Fret))
				}
			}
		}
	}
	if !bytes.Equal(got, inputs) {
		t.Errorf("grace inputs %v, want %v", got, inputs)
	}
}

func TestBinaryDrumLetRing(t *testing.T) {
	s := nativeFixture(t, "gp4/fade-to-black.gp4")
	n := &s.Tracks[9].Measures[25].Voices[0].Beats[0].Notes[0]
	if !s.Tracks[9].PercussionTrack || !n.Effect.LetRing {
		t.Fatal("missing legacy drum flag")
	}
	data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(textReportCodes(report), "gp8.omit.legacy-drum-let-ring") {
		t.Error("missing drum let-ring report")
	}
	for _, n := range boundaryParse(t, data).Tracks[9].Measures[25].Voices[0].Beats[0].Notes {
		if n.Effect.LetRing {
			t.Error("GP8 sustains a legacy drum hit")
		}
	}
}
