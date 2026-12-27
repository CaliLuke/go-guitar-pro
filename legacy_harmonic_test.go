// SPDX-License-Identifier: MIT

package goguitarpro

import "testing"

func TestLegacyHarmonicsAreIndependent(t *testing.T) {
	s := Song{Version: Version{Number: [3]byte{3}}, Tracks: []Track{{Strings: []GuitarString{{1, 64}, {2, 59}}}}}
	c := newCursor([]byte{4, 0x60, 0x20, 1, 5, 0x20, 1, 12})
	_, eff, err := s.readBeatEffectsV3(c, &NoteEffect{})
	if err != nil {
		t.Fatal(err)
	}
	b := defaultBeat()
	if err := s.readNotes(c, 0, &b, &Voice{}, eff); err != nil {
		t.Fatal(err)
	}
	first, second := b.Notes[0].Effect.Harmonic, b.Notes[1].Effect.Harmonic
	if first == second || *first.FretFloat != 5 || *second.FretFloat != 12 {
		t.Errorf("harmonics share state or fret: %v and %v", *first.FretFloat, *second.FretFloat)
	}
}
