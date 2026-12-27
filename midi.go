// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

// DefaultPercussionChannel is the zero-based percussion channel for General MIDI.
const DefaultPercussionChannel uint8 = 9

// MidiChannel describes MIDI playback data for a track.
type MidiChannel struct {
	// Channel is the zero-based MIDI channel number.
	Channel uint8
	// EffectChannel is the zero-based MIDI channel used for effects.
	EffectChannel uint8
	// Instrument is the authored zero-based General MIDI program. A track that
	// selects this channel requires a value from 0 through 127; unused legacy
	// channel-table slots can retain an out-of-range sentinel.
	Instrument int32
	// Volume, Balance, Chorus, Reverb, Phaser, and Tremolo use the normalized
	// MIDI controller range 0 through 127.
	Volume  int8
	Balance int8
	Chorus  int8
	Reverb  int8
	Phaser  int8
	Tremolo int8
	// Bank is the combined MIDI bank-select value from 0 through 16383.
	Bank int32
}

func defaultMidiChannel() MidiChannel {
	return MidiChannel{
		Instrument: 25,
		Volume:     104,
		Balance:    64,
	}
}

func (mc *MidiChannel) isPercussionChannel() bool {
	return (mc.Channel % 16) == DefaultPercussionChannel
}

// readMidiChannels reads all 64 MIDI channels.
func (s *Song) readMidiChannels(c *cursor) error {
	for i := uint8(0); i < 64; i++ {
		ch, err := s.readMidiChannel(c, i)
		if err != nil {
			return err
		}
		s.Channels = append(s.Channels, ch)
	}
	return nil
}

func (s *Song) readMidiChannel(c *cursor, channel uint8) (MidiChannel, error) {
	instrument, err := c.readInt()
	if err != nil {
		return MidiChannel{}, err
	}
	mc := defaultMidiChannel()
	mc.Channel = channel
	mc.EffectChannel = channel + 1
	rawVolume, err := c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Volume = normalizeBinaryMixerValue(rawVolume)
	rawBalance, err := c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Balance = normalizeBinaryMixerValue(rawBalance)
	mc.Chorus, err = c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Reverb, err = c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Phaser, err = c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Tremolo, err = c.readSignedByte()
	if err != nil {
		return mc, err
	}
	mc.Instrument = instrument
	// Skip 2 bytes (backward compatibility with v3.0)
	if err := c.skip(2); err != nil {
		return mc, err
	}
	return mc, nil
}

// normalizeBinaryMixerValue converts the 0-16 mixer scale stored by GP3-5
// into the same 0-127 controller range exposed for GPIF files.
func normalizeBinaryMixerValue(value int8) int8 {
	if value <= 0 {
		return 0
	}
	if value >= 16 {
		return 127
	}
	return int8((int(value)*127 + 8) / 16)
}

// readChannel reads a MIDI channel reference from a track.
func (s *Song) readChannel(c *cursor, track *Track) error {
	index, err := c.readInt()
	if err != nil {
		return err
	}
	if index < 1 || index > 16 {
		return fmt.Errorf("invalid MIDI channel reference %d", index)
	}
	index--
	effectChannel, err := c.readInt()
	if err != nil {
		return err
	}
	if effectChannel < 1 || effectChannel > 16 {
		return fmt.Errorf("invalid effect channel reference %d", effectChannel)
	}
	effectChannel--
	// Four ports each have sixteen programs. Track references are one-based
	// within the selected port, while the public channel number includes it.
	base := 16 * (int(track.Port) - 1)
	idx := base + int(index)
	if track.Port < 1 || track.Port > 4 || idx >= len(s.Channels) {
		return fmt.Errorf("invalid MIDI port %d for channel %d", track.Port, index+1)
	}
	if c.channelDefaults == nil {
		c.channelDefaults = make(map[int]MidiChannel)
	}
	if original, ok := c.channelDefaults[idx]; ok {
		idx = len(s.Channels)
		s.Channels = append(s.Channels, original)
	} else {
		c.channelDefaults[idx] = s.Channels[idx]
	}
	track.ChannelIndex = idx
	if track.PercussionTrack || s.Channels[idx].isPercussionChannel() {
		track.PercussionTrack = true
		s.Channels[idx].Channel = uint8(base) + DefaultPercussionChannel
		s.Channels[idx].EffectChannel = s.Channels[idx].Channel
		s.Channels[idx].Instrument = 0
	} else {
		s.Channels[idx].EffectChannel = uint8(base + int(effectChannel))
	}
	return nil
}

// consolidateTrackChannels applies the same playable-channel guarantees as
// Guitar Pro importers: channel 10 is reserved for percussion and every
// melodic binding gets a free slot while one remains. Tracks referencing one source
// record own separate channels after import.
func (s *Song) consolidateTrackChannels() {
	used := make(map[uint8]bool)
	for index := range s.Tracks {
		track := &s.Tracks[index]
		if track.ChannelIndex < 0 || track.ChannelIndex >= len(s.Channels) {
			continue
		}
		channel := &s.Channels[track.ChannelIndex]
		if track.PercussionTrack {
			channel.Channel = channel.Channel/16*16 + DefaultPercussionChannel
			channel.EffectChannel = channel.Channel
			channel.Instrument = 0
			continue
		}

		channel.Channel = nextAvailableChannel(channel.Channel, used)
		used[channel.Channel] = true
		channel.EffectChannel = nextAvailableChannel(channel.EffectChannel, used)
		used[channel.EffectChannel] = true
	}
}

func nextAvailableChannel(channel uint8, used map[uint8]bool) uint8 {
	// Keep an authored binding when every melodic slot is occupied.
	for offset := range 256 {
		candidate := uint8((int(channel) + offset) % 256)
		if candidate%16 != DefaultPercussionChannel && !used[candidate] {
			return candidate
		}
	}
	if channel%16 == DefaultPercussionChannel {
		return channel + 1
	}
	return channel
}
