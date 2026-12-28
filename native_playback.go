// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"slices"
	"strconv"
	"strings"
)

// Keep the sound engine's settings distinct from the old GP5 RseInstrument
// identifiers. Encoding a typed subtree also keeps XML escaping and bounds
// checks in the normal GPIF reader and writer.
type nativeEffect struct {
	ID           string           `xml:"id,attr,omitempty"`
	Bypass       *struct{}        `xml:"Bypass,omitempty"`
	MasterBypass *struct{}        `xml:"ByPass,omitempty"`
	Parameters   string           `xml:"Parameters"`
	Automations  *gpifAutomations `xml:"Automations,omitempty"`
}
type nativeMaster struct {
	Effects []nativeEffect `xml:"Master>Effect"`
}
type nativePickups struct {
	Position string `xml:"OverloudPosition"`
	Volumes  string `xml:"Volumes"`
	Tones    string `xml:"Tones"`
}
type nativePatch struct {
	Bank    string         `xml:"SoundbankPatch"`
	Pickups *nativePickups `xml:"Pickups,omitempty"`
	Effects []nativeEffect `xml:"EffectChain>Effect"`
}
type nativeChain struct {
	Name    string         `xml:"Name"`
	Effects []nativeEffect `xml:"Rail>Effect"`
}
type legacyPlaybackProfile struct {
	name, path, bank, position, tuning, strip, icon string
	perString                                       bool
	effects                                         []nativeEffect
}

func (p *legacyPlaybackProfile) label() string {
	if p == &legacyPlaybackDefaults[128] {
		return "000 Drum Kit"
	}
	return strings.TrimSuffix(p.name, "_Edit")
}

func (s *TrackSound) useLegacyProfile(percussion bool) {
	if profile := playbackProfile(int(s.Program), percussion); profile != nil {
		s.Name, s.Label, s.Path, s.Role = profile.name, profile.label(), profile.path, "User"
	}
}

func playbackProfile(program int, percussion bool) *legacyPlaybackProfile {
	if percussion {
		return &legacyPlaybackDefaults[128]
	}
	if program < 0 || program > 127 {
		return nil
	}
	return &legacyPlaybackDefaults[program]
}

// The source strip contains EQ and exact gain/pan fractions which cannot
// be recovered from two rounded MIDI values. Edits replace only their slot.
type nativePlayback struct {
	autoBrush                                bool
	palmMute, autoAccentuation, playingStyle string
	instrument, icon, strip                  string
	perString                                bool
	channel                                  MidiChannel
	gp6                                      *gpifTrackRSE
	patches                                  map[TrackSound]*nativePatch
}

// Label edits never change sound identity. Keep each patch bound to its
// original program and bank even when the caller reorders sounds.
func (p *nativePlayback) remember(sound TrackSound, patch *nativePatch) {
	if p.patches == nil {
		p.patches = make(map[TrackSound]*nativePatch)
	}
	sound.Label = ""
	p.patches[sound] = patch
}

func (track *Track) readPlayback(t gpifTrack, channel MidiChannel) {
	p := nativePlayback{autoBrush: t.AutoBrush != nil, palmMute: t.PalmMute, autoAccentuation: t.AutoAccentuation, playingStyle: t.PlayingStyle, channel: channel, icon: t.Icon, perString: t.PerString != nil}
	for _, property := range t.Properties {
		if property.Name == "AutoBrush" && property.Enable != nil {
			p.autoBrush = true
		}
	}
	if t.Instrument != nil {
		p.instrument = t.Instrument.Ref
	}
	if t.RSE != nil {
		p.strip = t.RSE.ChannelStrip.Parameters
		if len(t.Sounds.Sounds) == 0 && t.RSE.Bank != "" && len(t.RSE.Chains) > 0 {
			p.gp6 = t.RSE
			if t.AudioEngineState == "" {
				track.UseRse = true
			}
		}
	}
	for i, sound := range t.Sounds.Sounds {
		if sound.RSE != nil {
			p.remember(track.Sounds[i], sound.RSE)
		}
	}
	track.playback = p
}

func (track *Track) applyPlayback(out *gpifTrack, channel MidiChannel, binary, gp6 bool) {
	if track.playback.autoBrush {
		out.AutoBrush = &struct{}{}
	}
	out.PalmMute = track.playback.palmMute
	out.AutoAccentuation = track.playback.autoAccentuation
	out.PlayingStyle = track.playback.playingStyle
	if binary && !track.PercussionTrack {
		out.PlayingStyle = map[int]string{33: "StringedFinger", 34: "StringedPick", 36: "BassSlap", 37: "BassSlap"}[out.Sounds.Sounds[0].Program]
	}
	out.Icon = track.playback.icon
	perString := track.playback.perString
	if binary || gp6 {
		if profile := playbackProfile(out.Sounds.Sounds[0].Program, track.PercussionTrack); profile != nil {
			out.Icon = profile.icon
			perString = profile.perString
		}
	}
	if gp6 && channel.Instrument == track.playback.channel.Instrument {
		// GP6 assigns instrument family and sound separately.
		switch track.playback.instrument {
		case "s-gtr6":
			out.Icon, perString = "1", true
		case "e-gtr6":
			out.Icon, perString = "4", true
		case "pccl":
			out.Icon, perString = "15", false
		}
	}
	if perString {
		out.PerString = &struct{}{}
	}
	if track.UseRse {
		out.AudioEngineState = "RSE"
	}
	for i := range out.Sounds.Sounds {
		s := &out.Sounds.Sounds[i]
		if binary {
			profile := playbackProfile(s.Program, track.PercussionTrack)
			if profile == nil {
				continue
			}
			if len(track.Sounds) == 0 {
				s.Name, s.Label, s.Path, s.Role = profile.name, profile.label(), profile.path, "User"
			}
			s.RSE = &nativePatch{Bank: profile.bank, Pickups: &nativePickups{profile.position, "1 1", "1 1"}, Effects: profile.effects}
			continue
		}
		if len(track.Sounds) > 0 {
			ref := track.Sounds[i]
			ref.Label = ""
			s.RSE = track.playback.patches[ref]
		}
	}
	parts := strings.Fields(out.RSE.ChannelStrip.Parameters)
	p := track.playback
	if binary {
		if profile := playbackProfile(out.Sounds.Sounds[0].Program, track.PercussionTrack); profile != nil {
			copy(parts, strings.Fields(profile.strip))
		}
		if channel.Balance == p.channel.Balance {
			parts[11] = strconv.FormatFloat(legacyControllerLevel(channel.Balance, "DSPParam_11"), 'g', -1, 64)
		}
		if channel.Volume == p.channel.Volume {
			parts[12] = strconv.FormatFloat(legacyControllerLevel(channel.Volume, "DSPParam_12"), 'g', -1, 64)
		}
	} else if source := strings.Fields(p.strip); len(source) == len(parts) {
		if channel.Balance != p.channel.Balance {
			source[11] = parts[11]
		}
		if channel.Volume != p.channel.Volume {
			source[12] = parts[12]
		}
		parts = source
	}
	out.RSE.ChannelStrip.Parameters = strings.Join(parts, " ")
}

// GPIF revisions through 12021 encode the tuning family as a number.
// Newer revisions use the instrument name directly.
func tuningInstrumentName(value, revision string) string {
	rev, err := strconv.Atoi(strings.TrimSpace(revision))
	if err != nil || rev <= 0 || rev > 12021 {
		return value
	}
	names := [...]string{"Undefined", "Guitar", "Bass", "Shamisen", "Banjo", "Mandolin", "Ukulele", "Violin", "Viola", "Cello", "Contrabass"}
	if id, parseErr := strconv.Atoi(strings.TrimSpace(value)); parseErr == nil && id >= 0 && id < len(names) {
		return names[id]
	}
	return value
}

func readTuningPresentation(t gpifTrack, index int) (instrument string, flat, hidden bool) {
	props := t.Properties
	if index < len(t.Staves.Staff) {
		staff := t.Staves.Staff[index].Properties
		props = slices.Concat(staff, props)
	}
	for _, prop := range props {
		if prop.Name == "Tuning" && prop.Pitches != "" {
			// Guitar Pro reads the nested Flat element, then mirrors it to TuningFlat.
			instrument, flat = prop.Instrument, prop.Flat != nil
			hidden = prop.LabelVisible != nil && !*prop.LabelVisible
			break
		}
	}
	if t.Instrument != nil && t.Instrument.Ref == "vln" {
		instrument = "Undefined"
	}
	return instrument, flat, hidden
}

// Binary tunings store only pitches. Guitar Pro matches the whole open-string
// sequence to a preset before choosing flat spellings. In particular, lowering
// just the last string can change that preference. Pitches are low to high.
func legacyTuningFlat(pitches string) bool {
	switch pitches {
	case "36 41 46 51 55 60", "38 43 48 53 57 62", "39 44 49 54 58 63", "37 44 49 54 58 63",
		"31 36 41 46 51 55 60", "33 38 43 48 53 57 62", "34 39 44 49 54 58 63",
		"23 28 33 38", "24 29 34 39", "23 30 35 40", "26 31 36 41", "24 31 36 41",
		"27 32 37 42", "25 32 37 42", "21 26 31 36 41", "22 27 32 37 42", "24 29 34 39 44":
		return true
	}
	return false
}
