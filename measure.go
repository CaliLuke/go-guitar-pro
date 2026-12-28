// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
)

const maxVoices = 2

// Measure represents a measure within a track.
type Measure struct {
	sourceClef        string
	nativeLayoutFloat string
	// DisplayScale is the authored positive layout scale. Nil uses the target default of one.
	DisplayScale *float64
	Voices       []Voice
	// Number is the one-based ordinal of the measure in its staff.
	Number int
	// Start matches the owning MeasureHeader display-time start in ticks.
	Start int64
	// ExactStart preserves fractional score ticks before Start is quantized.
	ExactStart ScoreTime
	// TrackIndex is the zero-based index of the owning track.
	TrackIndex int
	// StaffIndex is the zero-based staff index within the owning track.
	StaffIndex int
	// HeaderIndex is the zero-based index of the owning measure header.
	HeaderIndex   int
	TimeSignature TimeSignature
	KeySignature  KeySignature
	HasDoubleBar  bool
	Clef          MeasureClef
	// ClefOctave preserves the octave shift attached to this measure's clef.
	// It is independent from octave shifts authored on individual beats.
	ClefOctave Octave
	// SimileMark preserves a one- or two-measure repeat symbol on this measure.
	SimileMark SimileMark
	// SustainPedals preserves the ordered sustain-pedal markers on this measure.
	// GPIF track automations attach these markers to the first staff.
	SustainPedals []SustainPedalMarker
	LineBreak     LineBreak
}

func defaultMeasure() Measure {
	return Measure{
		Number:        1,
		Start:         DurationQuarterTime,
		TimeSignature: defaultTimeSignature(),
	}
}

func (s *Song) readMeasures(c *cursor) error {
	start := DurationQuarterTime
	for h := 0; h < len(s.MeasureHeaders); h++ {
		s.MeasureHeaders[h].Start = start
		for t := 0; t < len(s.Tracks); t++ {
			s.currentTrack = &t
			m := defaultMeasure()
			m.Number = h + 1
			m.TrackIndex = t
			m.HeaderIndex = h
			m.Start = start

			posBefore := c.pos
			if versionLessThan(s.Version.Number, [3]byte{5, 0, 0}) {
				if err := s.readMeasure(c, &m, t); err != nil {
					return fmt.Errorf("measure %d track %d (pos before=%d after=%d): %w", h+1, t+1, posBefore, c.pos, err)
				}
			} else {
				if err := s.readMeasureV5(c, &m, t); err != nil {
					return fmt.Errorf("measure %d track %d (pos before=%d after=%d): %w", h+1, t+1, posBefore, c.pos, err)
				}
			}
			s.Tracks[t].Measures = append(s.Tracks[t].Measures, m)
		}
		start += s.MeasureHeaders[h].length()
	}
	s.currentTrack = nil
	return nil
}

func (s *Song) finalizeTiming() error {
	// Index once so finalization stays linear even for out-of-order measures.
	byHeader := make([][]measureRef, len(s.MeasureHeaders))
	for trackIndex := range s.Tracks {
		track := &s.Tracks[trackIndex]
		track.reconcileFirstStaffCompatibility()
		for si, staff := range track.Staves {
			for mi := range staff.Measures {
				h := staff.Measures[mi].HeaderIndex
				if h < 0 || h >= len(byHeader) {
					return fmt.Errorf("track %d staff %d measure %d invalid header %d", trackIndex, si, mi, h)
				}
				byHeader[h] = append(byHeader[h], measureRef{trackIndex, si, mi})
			}
		}
	}
	start, _ := NewScoreTime(DurationQuarterTime, 1)
	for headerIndex := range s.MeasureHeaders {
		s.MeasureHeaders[headerIndex].ExactStart = start
		s.MeasureHeaders[headerIndex].Start = start.FloorTicks()
		contentLength := ScoreTime{}
		for _, ref := range byHeader[headerIndex] {
			measure := &s.Tracks[ref.track].Staves[ref.staff].Measures[ref.index]
			staffLength, err := finalizeMeasureTiming(measure, ref, start)
			if err != nil {
				return fmt.Errorf("track %d staff %d measure timing: %w", ref.track, ref.staff, err)
			}
			contentLength = maxScoreTime(contentLength, staffLength)
		}
		measureLength, err := s.MeasureHeaders[headerIndex].ExactLength()
		if err != nil {
			return fmt.Errorf("measure header %d length: %w", headerIndex, err)
		}
		if headerIndex == 0 && s.Anacrusis {
			measureLength = contentLength
		}
		next, err := start.Add(measureLength)
		if err != nil {
			return fmt.Errorf("measure header %d end: %w", headerIndex, err)
		}
		start = next
	}
	return nil
}

type measureRef struct{ track, staff, index int }

func finalizeMeasureTiming(measure *Measure, ref measureRef, start ScoreTime) (ScoreTime, error) {
	contentLength := ScoreTime{}
	trackIndex, staffIndex, measureIndex := ref.track, ref.staff, ref.index
	if measureIndex > math.MaxInt16 {
		return ScoreTime{}, fmt.Errorf("measure index %d exceeds voice ownership boundary", measureIndex)
	}
	measure.TrackIndex = trackIndex
	measure.StaffIndex = staffIndex
	measure.ExactStart = start
	measure.Start = start.FloorTicks()
	for voiceIndex := range measure.Voices {
		measure.Voices[voiceIndex].MeasureIndex = int16(measureIndex)
		voiceStart := start
		for beatIndex := range measure.Voices[voiceIndex].Beats {
			beat := &measure.Voices[voiceIndex].Beats[beatIndex]
			beatStart := voiceStart.FloorTicks()
			beat.Start = &beatStart
			exactBeatStart := voiceStart
			beat.ExactStart = &exactBeatStart
			if !beat.isGrace {
				duration, err := beat.Duration.ExactScoreTime()
				if err != nil {
					return ScoreTime{}, fmt.Errorf("measure %d voice %d beat %d duration: %w", measureIndex, voiceIndex, beatIndex, err)
				}
				next, err := voiceStart.Add(duration)
				if err != nil {
					return ScoreTime{}, fmt.Errorf("measure %d voice %d beat %d end: %w", measureIndex, voiceIndex, beatIndex, err)
				}
				voiceStart = next
			}
		}
		voiceLength, err := voiceStart.Subtract(start)
		if err != nil {
			return ScoreTime{}, fmt.Errorf("measure %d voice %d length: %w", measureIndex, voiceIndex, err)
		}
		contentLength = maxScoreTime(contentLength, voiceLength)
	}
	return contentLength, nil
}

func maxScoreTime(left, right ScoreTime) ScoreTime {
	if left.Compare(right) >= 0 {
		return left
	}
	return right
}

func (s *Song) readMeasure(c *cursor, measure *Measure, trackIndex int) error {
	voice := Voice{}
	start := measure.Start
	if err := s.readVoice(c, &voice, &start, trackIndex, measure.HeaderIndex); err != nil {
		return err
	}
	measure.Voices = append(measure.Voices, voice)
	return nil
}

func (s *Song) readMeasureV5(c *cursor, measure *Measure, trackIndex int) error {
	for v := 0; v < maxVoices; v++ {
		start := measure.Start
		c.voice = v
		voice := Voice{}
		if err := s.readVoice(c, &voice, &start, trackIndex, measure.HeaderIndex); err != nil {
			return err
		}
		measure.Voices = append(measure.Voices, voice)
	}
	if c.remaining() > 0 {
		lb, err := c.readByte()
		if err != nil {
			return err
		}
		measure.LineBreak = LineBreak(lb)
	}
	return nil
}

func gp5BareVoice(raw []byte) bool {
	// Only status, dot and tuplet flags are allowed. The three bytes after
	// the duration contain the string mask and the two GP5 display bytes.
	if len(raw) < 6 || raw[0]&^0x21 != 0x40 || raw[1] != 0 {
		return false
	}
	mask := 3
	if raw[0]&0x20 != 0 {
		mask += 4
	}
	return len(raw) >= mask+3 && raw[mask] == 0 && raw[mask+1]&^0x40 == 0 && raw[mask+2] == 0
}

func (s *Song) readVoice(c *cursor, voice *Voice, start *int64, trackIndex, header int) error {
	beatCount, err := c.readCount(2, "beat count")
	if err != nil {
		return err
	}

	// An unused GP5 second voice carries an arbitrary rhythm and sometimes
	// a stale 15ma flag. Decode the rhythm normally so malformed input and
	// decorated beats still get all the usual checks.
	if c.voice > 0 && beatCount == 1 && gp5BareVoice(c.data[c.pos:]) {
		flags := c.data[c.pos]
		if skipErr := c.skip(2); skipErr != nil {
			return skipErr
		}
		d, rhythmErr := readDuration(c, flags)
		if rhythmErr != nil {
			return fmt.Errorf("read GP5 placeholder rhythm: %w", rhythmErr)
		}
		if header >= 0 && header < len(s.MeasureHeaders) && int64(d.time()) == s.MeasureHeaders[header].length() {
			track := &s.Tracks[trackIndex]
			if track.legacySecondaryRests == nil {
				track.legacySecondaryRests = make(map[int]Duration)
			}
			track.legacySecondaryRests[header] = d
		}
		return c.skip(3)
	}
	for i := 0; i < beatCount; i++ {
		position := c.pos
		var duration int64
		if versionLessThan(s.Version.Number, [3]byte{5, 0, 0}) {
			duration, err = s.readBeat(c, voice, *start, trackIndex)
		} else {
			duration, err = s.readBeatV5(c, voice, start, trackIndex)
		}
		if err != nil {
			return fmt.Errorf("beat %d/%d (position=%d endpos=%d): %w", i+1, beatCount, position, c.pos, err)
		}
		*start += duration
	}
	return nil
}
