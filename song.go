// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

// GPIFBackingTrackSampleRate is the fixed frame rate Guitar Pro uses for audio synchronization.
const GPIFBackingTrackSampleRate = 44100

// Song is the root data structure for a parsed Guitar Pro file.
type Song struct {
	sourceRevision   int32
	renderer         *nativeRenderer
	scoreView        *nativeScoreView
	rendererDefaults map[string]string
	nativeMaster     *nativeMaster
	originalCredit   *gpifCredit
	gp6Layout        *SystemLayout
	// SystemLayout preserves authored system counts. Nil leaves this scope unspecified.
	SystemLayout *SystemLayout

	// Style owns score-wide stylesheet settings independently from per-bar notation.
	Style                       *ScoreStyle
	importedMixTableAutomations bool
	binarySource                bool
	importedTempoRamps          map[ScoreLocation]bool
	importedLevelRamps          map[ScoreLocation]levelRampFlags

	Clipboard                    *Clipboard
	currentTrack                 *int
	activePart                   *uint32
	layoutHeader                 *[6]byte
	zoomPolicy, zoom, multiVoice string
	// Native rich text keeps absent and explicitly empty blocks distinct.
	firstPageHeader, firstPageFooter, pageHeader, pageFooter *gpifCDATA
	Name                                                     string
	Artist                                                   string
	Writer                                                   string
	Album                                                    string
	Words                                                    string
	Author                                                   string
	Date                                                     string
	Copyright                                                string
	TempoName                                                string
	Transcriber                                              string
	Subtitle                                                 string
	Comments                                                 string
	Instructions                                             string
	Version                                                  Version
	Notice                                                   []string
	Channels                                                 []MidiChannel
	MeasureHeaders                                           []MeasureHeader
	// Anacrusis reports whether the first measure is a pickup measure.
	Anacrusis bool
	Tracks    []Track
	// BackingTrack contains the GPIF audio track and its embedded bytes when present.
	BackingTrack *BackingTrack
	// SyncPoints contains each score-to-backing-track anchor in a GPIF file.
	SyncPoints []SyncPoint
	// TempoAutomations owns tempo events, including promoted GP3-5 mix-table
	// changes. Edits and clearing after import take precedence over raw records.
	TempoAutomations []TempoAutomation
	// VolumeAutomations owns gain events, including promoted GP3-5 mix-table
	// values converted to native Guitar Pro channel-strip gain. Edits and clearing
	// control export after import.
	VolumeAutomations []VolumeAutomation
	// PanAutomations owns track and master pan events independently from initial channel balance.
	PanAutomations       []PanAutomation
	Lyrics               Lyrics
	MasterEffect         RseMasterEffect
	PageSetup            PageSetup
	pageCompatibility    PageSetup
	pageCompatibilitySet bool
	// InitialTempo preserves the authored opening BPM, including fractions. Tempo
	// remains the rounded legacy compatibility projection.
	InitialTempo          SourceValue[BPM]
	importedOpeningTempo  BPM
	importedHiddenOpening bool
	Tempo                 int16
	Key                   KeySignature
	// HideTempo controls synthesized opening tempo visibility. An explicit opening
	// TempoAutomation.Hidden takes precedence; export reports disagreement. GPIF
	// import initializes this compatibility value from the first opening event.
	// GP5.1 exposes its raw flag. To hide the opening of a GP5.1 import,
	// supply an explicit opening automation with Hidden set.
	HideTempo   bool
	TripletFeel TripletFeel
}

// BackingTrack describes the external audio attached to a GPIF score. Its
// fields are the export authority after parsing. GP8 export embeds enabled
// Local assets whose audio data is nonempty and whose frame padding fits the
// target's signed 32-bit frame range.
type BackingTrack struct {
	Name             string
	Source           string
	AssetID          string
	OriginalFilePath string
	OriginalFileSHA1 string
	EmbeddedFilePath string
	AudioData        []byte
	// FramePadding is the signed 44.1 kHz frame offset stored by Guitar Pro.
	FramePadding int64
	Enabled      bool
}

// SyncPoint describes one GPIF score-to-backing-track anchor.
type SyncPoint struct {
	// Bar is the zero-based master-bar index.
	Bar int
	// Position is the compatibility projection of BarPosition as a bar fraction.
	Position float64
	// BarPosition is the exact authored position and takes precedence during export.
	BarPosition BarPosition
	// BarOccurrence identifies a particular playback occurrence when repeats are present.
	BarOccurrence int
	// FrameOffset preserves the raw 44.1 kHz source frame; AudioFrame controls export.
	FrameOffset int64
	// AudioFrame is the checked non-negative frame and takes precedence during export.
	AudioFrame AudioFrame
	// MediaTimeMS is the absolute backing-track position after subtracting FramePadding.
	MediaTimeMS float64
	// ModifiedTempo and OriginalTempo are Guitar Pro's persisted derived tempo metadata.
	ModifiedTempo float64
	OriginalTempo float64
	Linear        bool
	Visible       bool
}

// VolumeAutomation describes one track or master gain point in a GPIF file.
// Points must be chronological within each track. Equal positions keep their order.
type VolumeAutomation struct {
	// Master targets the score-wide mixer. Track must be zero when Master is true.
	Master bool
	// Track is the zero-based track index.
	Track int
	// Bar is the zero-based bar index.
	Bar int
	// Position is the point position as a fraction of the bar length.
	Position float64
	// Value is the normalized channel-strip volume from silent (0) to full (1).
	Value float64
	// Linear means interpolation to the next point is linear.
	Linear bool
}

// TempoAutomation describes one tempo change in a GPIF file.
type TempoAutomation struct {
	// Bar is the zero-based bar index.
	Bar int
	// Position is the change position as a fraction of the bar length.
	Position float64
	// Tempo is the number of beats per minute after the change.
	Tempo float64
	// Linear means the tempo changes linearly from the preceding point.
	Linear bool
	// Text is the authored label for this event. Song.TempoName remains the
	// compatibility authority for the opening event; clear it to edit that
	// event through Text.
	Text string
	// Hidden reports whether the authored tempo mark is suppressed in the score.
	// The zero value keeps the historically visible programmatic default.
	Hidden bool
}

func (s *Song) readBinary(c *cursor) error {
	var err error
	s.Version, err = c.readVersionString()
	if err != nil {
		return fmt.Errorf("reading version: %w", err)
	}
	major := s.Version.Number[0]
	if major < 3 || major > 5 {
		return fmt.Errorf("unsupported binary GP version: %s", s.Version.Data)
	}

	if clipboardErr := s.readClipboard(c); clipboardErr != nil {
		return fmt.Errorf("reading clipboard: %w", clipboardErr)
	}
	if infoErr := s.readInfo(c); infoErr != nil {
		return fmt.Errorf("reading info: %w", infoErr)
	}

	// GP3/4: triplet feel stored as bool
	if major < 5 {
		tf, tripletErr := c.readBool()
		if tripletErr != nil {
			return fmt.Errorf("reading triplet feel: %w", tripletErr)
		}
		if tf {
			s.TripletFeel = TripletFeelEighth
		}
	}

	// GP4+: lyrics
	if major >= 4 {
		s.Lyrics, err = s.readLyrics(c)
		if err != nil {
			return fmt.Errorf("reading lyrics: %w", err)
		}
	}

	// GP5.1+: RSE master effect
	if major >= 5 {
		s.MasterEffect, err = s.readRseMasterEffect(c)
		if err != nil {
			return fmt.Errorf("reading RSE master effect: %w", err)
		}
	}

	// GP5+: page setup
	if major >= 5 {
		if pageSetupErr := s.readPageSetup(c); pageSetupErr != nil {
			return fmt.Errorf("reading page setup: %w", pageSetupErr)
		}
		s.TempoName, err = c.readIntByteSizeString()
		if err != nil {
			return fmt.Errorf("reading tempo name: %w", err)
		}
	}

	// Tempo
	tempo, err := c.readInt()
	if err != nil {
		return fmt.Errorf("reading tempo: %w", err)
	}
	if tempo < 0 || tempo > 32767 {
		return fmt.Errorf("opening tempo %d outside 0..32767", tempo)
	}
	s.Tempo = int16(tempo)
	s.InitialTempo = KnownSourceValue(BPM(tempo))
	s.importedOpeningTempo = BPM(tempo)

	// GP5.1+: hide tempo
	if versionGreaterThan(s.Version.Number, [3]byte{5, 0, 0}) {
		s.HideTempo, err = c.readBool()
		s.importedHiddenOpening = s.HideTempo
		if err != nil {
			return fmt.Errorf("reading hide tempo: %w", err)
		}
	}

	// Key signature (stored as int32 for all versions)
	keyInt, err := c.readInt()
	if err != nil {
		return fmt.Errorf("reading key: %w", err)
	}
	if keyInt < -128 || keyInt > 127 {
		return fmt.Errorf("key %d outside int8 range", keyInt)
	}
	s.Key.Key = int8(keyInt)

	// GP4+: octave byte
	if major >= 4 {
		if _, octaveErr := c.readByte(); octaveErr != nil {
			return fmt.Errorf("reading octave: %w", octaveErr)
		}
	}

	// MIDI channels
	if channelErr := s.readMidiChannels(c); channelErr != nil {
		return fmt.Errorf("reading MIDI channels: %w", channelErr)
	}

	// GP5: directions and reverb
	var signs, fromSigns map[DirectionSign]int16
	if major >= 5 {
		signs, fromSigns, err = s.readDirections(c)
		if err != nil {
			return fmt.Errorf("reading directions: %w", err)
		}
		reverb, reverbErr := c.readInt()
		if reverbErr != nil {
			return fmt.Errorf("reading reverb: %w", reverbErr)
		}
		s.MasterEffect.Reverb = float32(reverb)
	}

	minHeaderBytes := 1
	if major >= 5 {
		minHeaderBytes = 4
	}
	measureCount, err := c.readCount(minHeaderBytes, "measure count")
	if err != nil {
		return err
	}
	trackCount, err := c.readCount(98, "track count")
	if err != nil {
		return err
	}

	// Measure headers
	if major >= 5 {
		if err := s.readMeasureHeadersV5(c, measureCount, signs, fromSigns); err != nil {
			return fmt.Errorf("reading measure headers: %w", err)
		}
	} else {
		if err := s.readMeasureHeaders(c, measureCount); err != nil {
			return fmt.Errorf("reading measure headers: %w", err)
		}
	}

	// Tracks
	if major >= 5 {
		if err := s.readTracksV5(c, trackCount); err != nil {
			return fmt.Errorf("reading tracks: %w", err)
		}
	} else {
		if err := s.readTracks(c, trackCount); err != nil {
			return fmt.Errorf("reading tracks: %w", err)
		}
	}
	s.binarySource = true
	s.consolidateTrackChannels()

	// Measures (beats/notes)
	if err := s.readMeasures(c); err != nil {
		return fmt.Errorf("reading measures: %w", err)
	}
	for trackIndex := range s.Tracks {
		s.Tracks[trackIndex].populateSingleStaff()
		s.Tracks[trackIndex].markCapoFretCompatibility()
		track := &s.Tracks[trackIndex]
		// Native GP8 imports binary scores with its sound engine enabled,
		// including scores predating the GP5 engine switch.
		track.UseRse = true
		track.playback.channel = s.Channels[track.ChannelIndex]
		program := track.playback.channel.Instrument
		track.ShortName = legacyInstrumentName(program, track.PercussionTrack)
		resolveLegacyTies(track, s.MeasureHeaders)
		if !track.PercussionTrack {
			resolveLegacyTiedBends(track)
			if legacyBassClef(program) {
				for i := range track.Measures {
					track.Measures[i].Clef = MeasureClefBass
				}
			}
			track.Staves[0].DisplayTranspositionPitch = legacyDisplayTransposition(program)
		}
		settings := StaffNotationSettings{Standard: track.Settings.Notation, Tablature: track.Settings.Tablature && (major >= 5 || !track.PercussionTrack)}
		track.Staves[0].NotationSettings = &settings
		track.markNotationCompatibility()
	}
	if err := s.finalizeTiming(); err != nil {
		return fmt.Errorf("finalizing timing: %w", err)
	}
	return nil
}

func (s *Song) binaryImport() bool {
	return s.binarySource && s.Version.Number[0] >= 3 && s.Version.Number[0] <= 5
}

func (s *Song) readInfo(c *cursor) error {
	var err error
	s.Name, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Subtitle, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Artist, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Album, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Words, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	if s.Version.Number[0] >= 5 {
		s.Author, err = c.readIntByteSizeString()
		if err != nil {
			return err
		}
	} else {
		s.Author = s.Words
	}
	s.Copyright, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Writer, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	s.Instructions, err = c.readIntByteSizeString()
	if err != nil {
		return err
	}
	noticeCount, err := c.readCount(5, "notice line count")
	if err != nil {
		return err
	}
	for i := 0; i < noticeCount; i++ {
		n, err := c.readIntByteSizeString()
		if err != nil {
			return err
		}
		s.Notice = append(s.Notice, n)
	}
	return nil
}

// Version comparison helpers.
func versionGreaterThan(a, b [3]byte) bool {
	if a[0] != b[0] {
		return a[0] > b[0]
	}
	if a[1] != b[1] {
		return a[1] > b[1]
	}
	return a[2] > b[2]
}

func versionGTE(a, b [3]byte) bool {
	return a == b || versionGreaterThan(a, b)
}

func versionLessThan(a, b [3]byte) bool {
	return !versionGTE(a, b)
}
