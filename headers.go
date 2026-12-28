// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

const maxRepeatCount uint8 = 128

// Version holds file version information.
type Version struct {
	Data      string
	Number    [3]byte
	Clipboard bool
}

// Clipboard holds clipboard data for clipboard-format files.
type Clipboard struct {
	StartMeasure int32
	StopMeasure  int32
	StartTrack   int32
	StopTrack    int32
	StartBeat    int32
	StopBeat     int32
	SubBarCopy   bool
}

// BeamingRules contains the authored custom grouping for one master bar.
// Duration is the note-value denominator used to slice the bar. Groups owns an
// independent ordered copy of the positive slice counts. A nil rule means the
// source did not author a custom grouping; it is not derived from the meter.
type BeamingRules struct {
	Duration NoteValue
	Groups   []int
}

// MeasureHeader contains metadata for measures over multiple tracks.
type MeasureHeader struct {
	openingRepeatCount uint8
	transposeAs        string
	// DisplayScale is the authored positive layout scale. Nil uses the target default of one.
	DisplayScale *float64
	Marker       *Marker
	// FreeTime reports whether this master bar has the authored GPIF free-time
	// marker. The numeric time signature remains authoritative for timing.
	FreeTime bool
	// Fermatas contains the authored holds on this master bar. Each value owns
	// its exact measure-relative offset, symbol type, and length. Beat-level
	// association is derived by consumers and is not a second mutable copy.
	Fermatas []Fermata
	// Directions contains the complete set of navigation targets and jumps on
	// this measure. GP8 export writes the values in canonical DirectionSign
	// order and removes duplicates without changing this slice.
	Directions []DirectionSign
	// BeamingRules is the custom grouping authored on this exact master bar.
	// It does not inherit from adjacent bars and does not modify TimeSignature.
	BeamingRules *BeamingRules
	beamingSlots int // Includes trailing zero slots in the source GPIF.
	// Direction is the legacy single-marker compatibility view. Import selects
	// the final marker in canonical order. For a parsed score, changing this
	// pointer replaces Directions during export, including clearing the set when
	// it becomes nil. If both views change, Direction wins.
	// For a programmatic score, a non-nil Directions slice is authoritative;
	// otherwise Direction supplies the optional singleton value.
	Direction *DirectionSign

	directionCompatibility    *DirectionSign
	directionsCompatibility   []DirectionSign
	directionCompatibilitySet bool
	// Start is the absolute display-time start in ticks. Parsed scores use a
	// one-quarter-note origin, so the first measure starts at 960.
	Start int64
	// ExactStart preserves fractional score ticks before Start is quantized.
	ExactStart    ScoreTime
	Tempo         int32
	TimeSignature TimeSignature
	// Number is the one-based ordinal of this measure header in the score.
	Number       uint16
	KeySignature KeySignature
	// RepeatStart reports whether a repeat section starts at this measure.
	RepeatStart bool
	// RepeatCount is the total number of passes shown at this repeat end.
	// Zero means that this measure is not a repeat end. Supported positive
	// counts are 1 through 128.
	RepeatCount uint8
	// RepeatAlternative is a bit set of the first through eighth alternate
	// endings, with the first ending stored in the least-significant bit.
	RepeatAlternative uint8
	TripletFeel       TripletFeel
	DoubleBar         bool
}

func defaultMeasureHeader() MeasureHeader {
	return MeasureHeader{
		Number:        1,
		Start:         DurationQuarterTime,
		TimeSignature: defaultTimeSignature(),
	}
}

func (mh *MeasureHeader) length() int64 {
	return int64(mh.TimeSignature.Numerator) * int64(mh.TimeSignature.Denominator.time())
}

// ExactLength returns the measure's notated length without tick truncation.
func (mh *MeasureHeader) ExactLength() (ScoreTime, error) {
	if mh.TimeSignature.Numerator < 0 {
		return ScoreTime{}, fmt.Errorf("time-signature numerator %d must be non-negative", mh.TimeSignature.Numerator)
	}
	duration, err := mh.TimeSignature.Denominator.ExactScoreTime()
	if err != nil {
		return ScoreTime{}, fmt.Errorf("time-signature denominator: %w", err)
	}
	return duration.Multiply(int64(mh.TimeSignature.Numerator))
}

// Marker identifies an authored section at a measure boundary.
type Marker struct {
	// Title is the legacy section caption. Import selects Text, then Letter.
	// Editing a parsed Title overrides Text at export and preserves Letter.
	Title string
	// Letter is the independently authored section identifier.
	Letter string
	// Text is the independently authored section description.
	Text                    string
	Color                   int32
	titleCompatibility      string
	textCompatibility       string
	sectionCompatibilitySet bool
}

func (marker *Marker) sectionValues() (string, string) {
	if marker.sectionCompatibilitySet {
		if marker.Title != marker.titleCompatibility {
			return marker.Letter, marker.Title
		}
		return marker.Letter, marker.Text
	}
	if marker.Letter == "" && marker.Text == "" {
		return "", marker.Title
	}
	return marker.Letter, marker.Text
}

func (marker *Marker) sectionTitleConflict() bool {
	return marker.sectionCompatibilitySet && marker.Title != marker.titleCompatibility &&
		marker.Text != marker.textCompatibility && marker.Title != marker.Text
}

func (s *Song) readClipboard(c *cursor) error {
	if !s.Version.Clipboard {
		return nil
	}
	cb := Clipboard{}
	var err error
	cb.StartMeasure, err = c.readInt()
	if err != nil {
		return err
	}
	cb.StopMeasure, err = c.readInt()
	if err != nil {
		return err
	}
	cb.StartTrack, err = c.readInt()
	if err != nil {
		return err
	}
	cb.StopTrack, err = c.readInt()
	if err != nil {
		return err
	}
	if s.Version.Number[0] == 5 {
		cb.StartBeat, err = c.readInt()
		if err != nil {
			return err
		}
		cb.StopBeat, err = c.readInt()
		if err != nil {
			return err
		}
		sbc, err := c.readInt()
		if err != nil {
			return err
		}
		cb.SubBarCopy = sbc != 0
	}
	s.Clipboard = &cb
	return nil
}

func (s *Song) readMeasureHeaders(c *cursor, measureCount int) error {
	var previous *MeasureHeader
	for i := 1; i <= measureCount; i++ {
		mh, err := s.readMeasureHeader(c, i, previous)
		if err != nil {
			return err
		}
		s.MeasureHeaders = append(s.MeasureHeaders, mh)
		prev := s.MeasureHeaders[len(s.MeasureHeaders)-1]
		previous = &prev
	}
	return nil
}

func (s *Song) readMeasureHeadersV5(c *cursor, measureCount int, signs, fromSigns map[DirectionSign]int16) error {
	var previous *MeasureHeader
	for i := 1; i <= measureCount; i++ {
		mh, err := s.readMeasureHeaderV5(c, i, previous)
		if err != nil {
			return err
		}
		s.MeasureHeaders = append(s.MeasureHeaders, mh)
		prev := s.MeasureHeaders[len(s.MeasureHeaders)-1]
		previous = &prev
	}
	// Apply directions in the same stable order as the source table.
	for _, sign := range directionSignOrder {
		measure := signs[sign]
		if measure > 0 && int(measure)-1 < len(s.MeasureHeaders) {
			s.MeasureHeaders[measure-1].Directions = append(s.MeasureHeaders[measure-1].Directions, sign)
		}
	}
	for _, sign := range directionJumpOrder {
		measure := fromSigns[sign]
		if measure > 0 && int(measure)-1 < len(s.MeasureHeaders) {
			s.MeasureHeaders[measure-1].Directions = append(s.MeasureHeaders[measure-1].Directions, sign)
		}
	}
	for index := range s.MeasureHeaders {
		s.MeasureHeaders[index].markDirectionCompatibility()
	}
	return nil
}

// readMeasureHeaderWithFlags reads a measure header and returns the flags byte.
func (s *Song) readMeasureHeaderWithFlags(c *cursor, number int, previous *MeasureHeader) (MeasureHeader, byte, error) {
	flag, err := c.readByte()
	if err != nil {
		return MeasureHeader{}, 0, err
	}
	mh, err := s.readMeasureHeaderBody(c, flag, number, previous)
	return mh, flag, err
}

func (s *Song) readMeasureHeader(c *cursor, number int, previous *MeasureHeader) (MeasureHeader, error) {
	flag, err := c.readByte()
	if err != nil {
		return MeasureHeader{}, err
	}
	return s.readMeasureHeaderBody(c, flag, number, previous)
}

func (s *Song) readMeasureHeaderBody(c *cursor, flag byte, number int, previous *MeasureHeader) (MeasureHeader, error) {
	mh := defaultMeasureHeader()
	if number > 65535 {
		return mh, fmt.Errorf("measure number %d exceeds 65535", number)
	}
	mh.Number = uint16(number)
	mh.Start = 0
	mh.TripletFeel = s.TripletFeel

	// Numerator
	if (flag & 0x01) == 0x01 {
		num, err := c.readSignedByte()
		if err != nil {
			return mh, err
		}
		mh.TimeSignature.Numerator = num
	} else if number > 1 && previous != nil {
		mh.TimeSignature.Numerator = previous.TimeSignature.Numerator
	}
	// Denominator
	if (flag & 0x02) == 0x02 {
		den, err := c.readSignedByte()
		if err != nil {
			return mh, err
		}
		mh.TimeSignature.Denominator.Value = uint16(den)
	} else if number > 1 && previous != nil {
		mh.TimeSignature.Denominator = previous.TimeSignature.Denominator
	}

	mh.RepeatStart = (flag & 0x04) == 0x04
	if (flag & 0x08) == 0x08 {
		wireCount, err := c.readByte()
		if err != nil {
			return mh, err
		}
		repeatCount := int(wireCount)
		if s.Version.Number[0] < 5 {
			repeatCount++
		}
		if repeatCount > int(maxRepeatCount) {
			return mh, fmt.Errorf("measure %d repeat count %d exceeds supported maximum %d", number, repeatCount, maxRepeatCount)
		}
		mh.RepeatCount = uint8(repeatCount)
	}
	if (flag&0x10) == 0x10 && s.Version.Number[0] < 5 {
		ra, err := s.readRepeatAlternative(c)
		if err != nil {
			return mh, err
		}
		mh.RepeatAlternative = ra
	}
	if (flag & 0x20) == 0x20 {
		m, err := readMarker(c)
		if err != nil {
			return mh, err
		}
		mh.Marker = &m
	}
	if (flag & 0x40) == 0x40 {
		key, err := c.readSignedByte()
		if err != nil {
			return mh, err
		}
		minor, err := c.readSignedByte()
		if err != nil {
			return mh, err
		}
		mh.KeySignature.Key = key
		mh.KeySignature.IsMinor = minor != 0
	} else if mh.Number > 1 && previous != nil {
		mh.KeySignature = previous.KeySignature
	}
	mh.DoubleBar = (flag & 0x80) == 0x80
	return mh, nil
}

func (s *Song) readMeasureHeaderV5(c *cursor, number int, previous *MeasureHeader) (MeasureHeader, error) {
	if previous != nil {
		if err := c.skip(1); err != nil {
			return MeasureHeader{}, err
		}
	}
	mh, flags, err := s.readMeasureHeaderWithFlags(c, number, previous)
	if err != nil {
		return mh, err
	}
	if (flags & 0x03) != 0 {
		for i := 0; i < 4; i++ {
			b, beamErr := c.readByte()
			if beamErr != nil {
				return mh, beamErr
			}
			mh.TimeSignature.Beams[i] = b
		}
	} else if previous != nil {
		mh.TimeSignature.Beams = previous.TimeSignature.Beams
	}
	alternative, err := c.readByte()
	if err != nil {
		return mh, err
	}
	mh.RepeatAlternative = alternative
	tfByte, err := c.readByte()
	if err != nil {
		return mh, err
	}
	mh.TripletFeel = TripletFeel(int8(tfByte))
	return mh, nil
}

func readMarker(c *cursor) (Marker, error) {
	title, err := c.readIntByteSizeString()
	if err != nil {
		return Marker{}, err
	}
	color, err := c.readColor()
	if err != nil {
		return Marker{}, err
	}
	return Marker{Title: title, Color: color}, nil
}

func (s *Song) readRepeatAlternative(c *cursor) (uint8, error) {
	value, err := c.readByte()
	if err != nil {
		return 0, err
	}
	var existingAlternative uint16
	previousIndex := len(s.MeasureHeaders) - 1
	for i := previousIndex; i >= 0; i-- {
		if i != previousIndex && s.MeasureHeaders[i].RepeatCount > 0 && s.MeasureHeaders[i].RepeatAlternative == 0 {
			break
		}
		if s.MeasureHeaders[i].RepeatStart {
			break
		}
		existingAlternative |= uint16(s.MeasureHeaders[i].RepeatAlternative)
	}
	return uint8(((1 << value) - 1) &^ existingAlternative), nil
}

func (s *Song) readDirections(c *cursor) (map[DirectionSign]int16, map[DirectionSign]int16, error) {
	signs := make(map[DirectionSign]int16)
	fromSigns := make(map[DirectionSign]int16)

	for _, sign := range directionSignOrder {
		val, err := c.readShort()
		if err != nil {
			return nil, nil, err
		}
		signs[sign] = val
	}
	for _, sign := range directionJumpOrder {
		val, err := c.readShort()
		if err != nil {
			return nil, nil, err
		}
		fromSigns[sign] = val
	}
	return signs, fromSigns, nil
}
