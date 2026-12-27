// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"strings"
)

func (track *gpifTrack) staffCount() int {
	count := max(1, len(track.Staves.Staff))
	if track.Instrument != nil && (strings.HasSuffix(track.Instrument.Ref, "-gs") || strings.HasSuffix(track.Instrument.Ref, "GrandStaff")) {
		return max(2, count)
	}
	return count
}

// The XML size alone cannot bound the expanded score. Count references from
// leaves to roots before building occurrence slices or auditing chord scopes.
func checkGPIFStructure(doc *gpifDocument) error {
	const limit = 1 << 20
	cost := func(list string, children map[string]int) int {
		n := 1
		for _, id := range splitIDs(list) {
			n += max(1, children[id])
			if n > limit {
				return limit + 1
			}
		}
		return n
	}
	beats := make(map[string]int)
	for _, beat := range doc.Beats.Beats {
		beats[beat.ID] = max(beats[beat.ID], cost(beat.Notes, nil))
	}
	voices := make(map[string]int)
	for _, voice := range doc.Voices.Voices {
		voices[voice.ID] = max(voices[voice.ID], cost(voice.Beats, beats))
	}
	bars := make(map[string]int)
	for _, bar := range doc.Bars.Bars {
		bars[bar.ID] = max(bars[bar.ID], cost(bar.Voices, voices))
	}
	tracks := make(map[string]int)
	for _, track := range doc.Tracks.Tracks {
		tracks[track.ID] = max(tracks[track.ID], track.staffCount())
		route := track.MidiConnection
		if g := track.GeneralMidi; g != nil {
			route = gpifMidiConnection{Port: g.Port, PrimaryChannel: g.PrimaryChannel, SecondaryChannel: g.SecondaryChannel}
		}
		if route.Port < 0 || route.Port > 15 || route.PrimaryChannel < 0 || route.SecondaryChannel < 0 || route.PrimaryChannel > 255-route.Port*16 || route.SecondaryChannel > 255-route.Port*16 {
			return fmt.Errorf("track %q MIDI port %d and channels %d/%d exceed channel range 0..255", track.ID, route.Port, route.PrimaryChannel, route.SecondaryChannel)
		}
		for _, sound := range track.Sounds.Sounds {
			if sound.Program < 0 || sound.Program > 127 {
				return fmt.Errorf("track %q program %d outside 0..127", track.ID, sound.Program)
			}
		}
		if g := track.GeneralMidi; g != nil && g.Program != nil && (*g.Program < 0 || *g.Program > 127) {
			return fmt.Errorf("track %q GeneralMidi program %d outside 0..127", track.ID, *g.Program)
		}
	}
	count := cost(doc.MasterTrack.Tracks, tracks) - 1
	if count > 4096 || count > limit/max(1, len(doc.MasterBars.MasterBars)) {
		return fmt.Errorf("too many staff occurrences")
	}
	total := 0
	for _, mb := range doc.MasterBars.MasterBars {
		total += cost(mb.Bars, bars)
		if total > limit {
			return fmt.Errorf("expanded score exceeds %d occurrences", limit)
		}
	}
	return nil
}
