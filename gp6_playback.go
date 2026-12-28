// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type gp6PickupSet struct {
	Entries []struct {
		ID     int            `xml:"id,attr"`
		Volume gp6PickupLevel `xml:"volume,attr"`
		Tone   gp6PickupLevel `xml:"tone,attr"`
	} `xml:"Pickup"`
}

type gp6PickupLevel string

func (level *gp6PickupLevel) UnmarshalText(text []byte) error {
	value, err := strconv.ParseFloat(strings.TrimSpace(string(text)), 64)
	if err != nil || !(value >= 0 && value <= 1) {
		return fmt.Errorf("invalid GP6 pickup level %q", text)
	}
	*level = gp6PickupLevel(strconv.FormatFloat(value, 'g', -1, 64))
	return nil
}

// GP6 lists the active pickups in switch order. The second slot is -1
// for a single pickup. GP8 stores the switch position and two knob pairs.
func (set *gp6PickupSet) patch() *nativePickups {
	ids := [2]int{0, -1}
	volumes, tones := [2]string{"1", "1"}, [2]string{"1", "1"}
	if set != nil {
		for i, p := range set.Entries[:min(len(set.Entries), 2)] {
			ids[i] = p.ID
			if p.Volume != "" {
				volumes[i] = string(p.Volume)
			}
			if p.Tone != "" {
				tones[i] = string(p.Tone)
			}
		}
	}
	positions := map[[2]int]int{{0, 1}: 1, {1, -1}: 2, {1, 2}: 3, {2, -1}: 4}
	return &nativePickups{strconv.Itoa(positions[ids]), strings.Join(volumes[:], " "), strings.Join(tones[:], " ")}
}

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
	selectSound := func(bar int, pos float64, reselect bool) {
		index, ok := indices[active]
		if !ok {
			if active.variation < 0 || active.variation >= len(src.Chains) {
				return
			}
			index = len(track.Sounds)
			sound, patch := track.gp6Sound(active, src.Chains[active.variation], src.Pickups)
			for suffix := index + 1; names[sound]; suffix++ {
				sound.Name = fmt.Sprintf("%s (%d)", sound.Label, suffix)
			}
			names[sound] = true
			track.Sounds = append(track.Sounds, sound)
			p.remember(sound, patch)
			indices[active] = index
		}
		if current >= 0 && (current != index || reselect) && validSoundAutomationPosition(bar, pos) {
			track.SoundAutomations = append(track.SoundAutomations, SoundAutomation{Bar: bar, Position: pos, Sound: index})
		}
		current = index
	}
	selectSound(0, 0, false)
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
			reselect := false
			for len(changes) > 0 && (changes[0].Bar < mi || changes[0].Bar == mi && float64(changes[0].Tick) <= tick) {
				if changes[0].Bank != "" {
					active.bank = changes[0].Bank
					reselect = changes[0].Bar > 0 || changes[0].Tick > 0
				}
				changes = changes[1:]
			}
			active.variation = b.gp6Variation
			selectSound(mi, tick/length, reselect)
		}
	}
	track.selectLegacyOpeningSound()
	// The GP6 importer lists patches by name, independently of which one
	// plays first. Resolve all selections against the reordered definitions.
	if len(track.Sounds) > 1 {
		original := slices.Clone(track.Sounds)
		slices.SortStableFunc(track.Sounds, func(a, b TrackSound) int { return cmp.Compare(a.Name, b.Name) })
		bySound := make(map[TrackSound]int, len(original))
		for i, s := range track.Sounds {
			bySound[s] = i
		}
		for i, a := range track.SoundAutomations {
			track.SoundAutomations[i].Sound = bySound[original[a.Sound]]
		}
	}
}

func (track *Track) gp6Sound(key gp6SoundKey, chain nativeChain, pickups *gp6PickupSet) (TrackSound, *nativePatch) {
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
	// GP6 identifies the instrument by bank. The effect rail carries
	// distortion independently of the electric guitar category.
	if key.bank == "Classic-Guitar" {
		sound.Path = "Stringed/Electric Guitars/Clean Guitar"
	}
	sound.Path = strings.Replace(sound.Path, "Orchestra/Winds/", "Orchestra/Wind/", 1)
	patch := &nativePatch{Bank: key.bank, Pickups: pickups.patch()}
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
