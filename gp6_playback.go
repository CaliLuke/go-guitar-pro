// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"cmp"
	"fmt"
	"slices"
)

type nativeBankChange struct {
	Bar  int    `xml:"barIndex,attr"`
	Tick int    `xml:"tickOffset,attr"`
	Bank string `xml:"bankId,attr"`
}

type gp6SoundKey struct {
	bank      string
	variation int
}

// GP6 selects the soundbank and the effects rail independently. GP8 names
// their combination and selects it with a track-level automation. Use the
// principal voice's display clock, so grace notes don't move the switch.
func (track *Track) resolveGP6Sounds(headers []MeasureHeader) {
	p := &track.playback
	src := p.gp6
	p.gp6 = nil
	if src == nil || len(track.Sounds) != 0 {
		return
	}
	indices := map[gp6SoundKey]int{}
	names := make(map[TrackSound]bool)
	active := gp6SoundKey{bank: src.Bank}
	changes := slices.Clone(src.Changes)
	slices.SortStableFunc(changes, func(a, b nativeBankChange) int {
		if a.Bar != b.Bar {
			return cmp.Compare(a.Bar, b.Bar)
		}
		return cmp.Compare(a.Tick, b.Tick)
	})
	current := -1
	selectSound := func(bar int, pos float64) {
		index, ok := indices[active]
		if !ok {
			if active.variation < 0 || active.variation >= len(src.Chains) {
				return
			}
			index = len(track.Sounds)
			sound, patch := track.gp6Sound(active, src.Chains[active.variation])
			for suffix := index + 1; names[sound]; suffix++ {
				sound.Name = fmt.Sprintf("%s (%d)", sound.Label, suffix)
			}
			names[sound] = true
			track.Sounds = append(track.Sounds, sound)
			p.remember(sound, patch)
			indices[active] = index
		}
		if current >= 0 && current != index && validSoundAutomationPosition(bar, pos) {
			track.SoundAutomations = append(track.SoundAutomations, SoundAutomation{Bar: bar, Position: pos, Sound: index, Hidden: true})
		}
		current = index
	}
	selectSound(0, 0)
	for mi, m := range track.Measures {
		if mi >= len(headers) || len(m.Voices) == 0 {
			continue
		}
		h := headers[mi]
		length := barQuarterNotes(h.TimeSignature) * float64(DurationQuarterTime)
		for _, b := range m.Voices[0].Beats {
			if b.isGrace || b.ExactStart == nil {
				continue
			}
			off, err := b.ExactStart.Subtract(h.ExactStart)
			if err != nil {
				continue
			}
			tick := float64(off.Numerator()) / float64(off.Denominator())
			for len(changes) > 0 && (changes[0].Bar < mi || changes[0].Bar == mi && float64(changes[0].Tick) <= tick) {
				if changes[0].Bank != "" {
					active.bank = changes[0].Bank
				}
				changes = changes[1:]
			}
			active.variation = b.gp6Variation
			selectSound(mi, tick/length)
		}
	}
}

func (track *Track) gp6Sound(key gp6SoundKey, chain nativeChain) (TrackSound, *nativePatch) {
	channel := track.playback.channel
	sound := TrackSound{Name: chain.Name, Label: chain.Name, Role: "User", Program: channel.Instrument, Bank: channel.Bank}
	// GP8 substitutes the default effect chain when a sound has no path.
	profile := playbackProfile(int(channel.Instrument), track.PercussionTrack)
	if profile != nil {
		sound.Path = profile.path
	}
	if profile == nil || profile.bank != key.bank {
		for i := range legacyPlaybackDefaults {
			if legacyPlaybackDefaults[i].bank == key.bank {
				sound.Path = legacyPlaybackDefaults[i].path
				break
			}
		}
	}
	patch := &nativePatch{Bank: key.bank, Pickups: &nativePickups{"0", "1 1", "1 1"}}
	for _, effect := range chain.Effects {
		if effect.ID != "" {
			patch.Effects = append(patch.Effects, effect)
		}
	}
	return sound, patch
}

// GP6 writes an MF placeholder on rests. Guitar Pro carries the last
// attack across the rest, within the same voice and staff.
func (track *Track) resolveGP6RestDynamics() {
	for si := range track.Staves {
		last := make(map[int]int16)
		for _, m := range track.Staves[si].Measures {
			for v, voice := range m.Voices {
				for i := range voice.Beats {
					b := &voice.Beats[i]
					if b.isGrace || b.Status == BeatStatusEmpty {
						continue
					}
					if b.Status == BeatStatusRest && b.Dynamics == Forte-VelocityIncrement && last[v] != 0 {
						b.Dynamics = last[v]
					}
					last[v] = b.Dynamics
				}
			}
		}
	}
}
