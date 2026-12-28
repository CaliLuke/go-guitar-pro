// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
)

// NotePlayback holds the GPIF audio settings independent of written rhythm and dynamics.
// Direct edits control GP8 output. Zero clears the corresponding override.
type NotePlayback struct {
	// Offset moves the attack and release by signed ticks at 480 ticks per quarter.
	Offset int32
	// Velocity overrides the dynamic with an absolute MIDI velocity from 1 to 127.
	Velocity uint8
	// RelativeVelocity adjusts playback gain in whole decibels.
	RelativeVelocity int32
}

// Note represents a note.
type Note struct {
	// Playback applies only to this note.
	Playback NotePlayback
	// Ornament is the authored note ornament. Direct edits control GP8 output.
	Ornament NoteOrnament
	Effect   NoteEffect
	// DurationPercent scales playback independently of the beat. One is the full duration.
	// GP5 retains its raw ratio here. Guitar Pro plays the full duration on
	// import, so only a change to that ratio requests a GP8 override.
	DurationPercent float32
	sourceDuration  float64
	legacyDuration  float32
	// Value retains the source fret or MIDI value. For GPIF percussion,
	// PercussionArticulation identifies the track-local definition separately.
	Value int16
	// PercussionArticulation is the index into Track.PercussionArticulations.
	// It is meaningful only when HasPercussionArticulation is true.
	PercussionArticulation int
	// HasPercussionArticulation reports whether the track-local identity is present.
	HasPercussionArticulation bool
	Velocity                  int16
	String                    int8
	// ShowStringNumber requests an explicit string-number display on this note.
	// It is independent from String, pitch, and tuning; direct edits control GP8 output.
	ShowStringNumber bool
	SwapAccidentals  bool

	// AccidentalMode is the authored spelling preference. GPIF TransposedPitch
	// takes precedence over ConcertPitch, then the GP6 note Accidental.
	// Default requests automatic spelling.
	// GP8 keeps in-key naturals automatic and spells altered pitches explicitly.
	// Set Default after a pitch-context edit to request automatic respelling.
	// This field does not rewrite Value or reinterpret SwapAccidentals.
	// Imported spelling retains its source coordinates until the mode or numeric
	// pitch context changes; then validation uses the edited written pitch.
	AccidentalMode NoteAccidentalMode
	// TieOrigin marks this note as the start of a tie in formats that model
	// tie direction explicitly, such as GPIF.
	TieOrigin                  bool
	Kind                       NoteType
	numberedPosition           *nativeNumberedPosition
	accentBitTwo               bool
	accidentalSource           *noteAccidentalSource
	bendSource                 *noteBendSource
	inactiveHarmonic           *legacyHarmonicSource
	gp6Trill                   *TrillEffect
	percussionPitchPlaceholder bool
	legacyDrumLetRing          bool
	legacyBendVibrato          bool
	legacyTieFill              bool
	percussionStaffPosition    drumPosition
	unassignedPercussion       bool
}

// Preserve the original double for ratios such as 2/3 until the public
// value is edited.
func (note *Note) setPlaybackDuration(value float64) error {
	if math.IsNaN(value) || value < 0 || value > math.MaxFloat32 || (value != 0 && float32(value) == 0) {
		return fmt.Errorf("note duration percent %g is outside the non-negative float32 range", value)
	}
	note.DurationPercent = float32(value)
	note.sourceDuration = 0
	note.legacyDuration = 0
	if float64(note.DurationPercent) != value {
		note.sourceDuration = value
	}
	return nil
}

func (note *Note) gp8LetRing() bool {
	return note.Effect.LetRing && !note.legacyDrumLetRing
}

func (note *Note) hasLegacyDuration() bool {
	return note.legacyDuration != 0 && note.DurationPercent == note.legacyDuration
}

func (note *Note) playbackDuration() float64 {
	if note.hasLegacyDuration() {
		return 1
	}
	if note.sourceDuration != 0 && float32(note.sourceDuration) == note.DurationPercent {
		return note.sourceDuration
	}
	return float64(note.DurationPercent)
}

func defaultNote() Note {
	return Note{
		Velocity:        DefaultVelocity,
		Effect:          defaultNoteEffect(),
		DurationPercent: 1.0,
		Kind:            NoteTypeRest,
	}
}

func (s *Song) readNotes(c *cursor, trackIndex int, beat *Beat, voice *Voice, noteEffect NoteEffect) error {
	flags, err := c.readByte()
	if err != nil {
		return err
	}
	for i := 0; i < len(s.Tracks[trackIndex].Strings); i++ {
		str := s.Tracks[trackIndex].Strings[i]
		if (flags & (1 << (7 - str.Number))) > 0 {
			// GP3–5 encode drum slots from the highest bit down. Convert the
			// local copy before resolving ties so every drum format exposes
			// the same one-based slot as GPIF. Binary tracks have at most 7.
			if s.Tracks[trackIndex].PercussionTrack {
				str.Number = int8(len(s.Tracks[trackIndex].Strings) - i)
			}
			noteFlags, readErr := c.readByte()
			if readErr != nil {
				return readErr
			}
			note := defaultNote()
			note.Effect = noteEffect
			note.Effect.Harmonic = cloneSemanticPointer(noteEffect.Harmonic)
			if versionLessThan(s.Version.Number, [3]byte{5, 0, 0}) {
				if err := s.readNote(c, &note, str, trackIndex, noteFlags); err != nil {
					return err
				}
			} else {
				if err := s.readNoteV5(c, &note, str, trackIndex, noteFlags); err != nil {
					return err
				}
			}
			// A GP3–5 string slot may carry effects without a type or fret.
			// Keep its grace at the same time without adding a spurious note.
			if noteFlags&0x20 == 0 {
				for _, grace := range note.Effect.Graces {
					graceBeat := defaultBeat()
					graceBeat.isGrace, graceBeat.graceOnBeat = true, grace.IsOnBeat
					graceBeat.Duration.Value = uint16(grace.Duration)
					graceBeat.Dynamics = grace.playbackVelocity()
					graceBeat.Notes = []Note{grace.pitchedNote(note.String)}
					voice.Beats = append(voice.Beats, graceBeat)
				}
				continue
			}
			if note.Effect.Harmonic != nil && note.Effect.Harmonic.FretFloat == nil {
				fret := int(note.Value)
				// GP3 artificial harmonics have only a beat flag.
				if note.Effect.Harmonic.Kind == HarmonicTypeArtificial {
					fret = 12
				}
				setLegacyHarmonicFret(note.Effect.Harmonic, fret)
			}
			note.legacyDrumLetRing = s.Version.Number[0] >= 4 && s.Tracks[trackIndex].PercussionTrack && note.Effect.LetRing
			if beat.Status != BeatStatusEmpty && note.Kind != NoteTypeRest {
				if c.frets == nil {
					c.frets = make(map[[3]int]tiePitch)
				}
				c.frets[[3]int{trackIndex, c.voice, int(note.String)}] = tiePitch{note.Value, len(s.Tracks[trackIndex].Measures)}
			}
			beat.Notes = append(beat.Notes, note)
		}
	}
	beat.Dynamics = legacyBeatDynamic(beat.Notes, s.Version.Number[0])
	return nil
}

// Guitar Pro stores velocities after articulation in binary files. GPIF
// applies the articulation during playback, so undo that adjustment once.
func legacyBeatDynamic(notes []Note, major byte) int16 {
	if len(notes) == 0 {
		return Forte - VelocityIncrement
	}
	// A plain attack supplies the marking when a chord mixes attacks.
	for i := range notes {
		n := &notes[i]
		if !n.Effect.GhostNote && !n.Effect.AccentuatedNote && !n.Effect.HeavyAccentuatedNote {
			return n.Velocity
		}
	}
	n := &notes[0]
	delta := int16(0)
	switch {
	case n.Effect.GhostNote:
		delta = VelocityIncrement
		if major < 5 {
			delta *= 2
		}
	case n.Effect.HeavyAccentuatedNote:
		delta = -2 * VelocityIncrement
	case n.Effect.AccentuatedNote:
		delta = -VelocityIncrement
		if major < 5 {
			delta *= 2
		}
	}
	value := n.Velocity + delta
	if value < MinVelocity || value > 127 {
		return n.Velocity
	}
	return value
}

func (s *Song) readNote(c *cursor, note *Note, guitarString GuitarString, trackIndex int, flags byte) error {
	note.String = guitarString.Number
	note.Effect.GhostNote = (flags & 0x04) == 0x04
	// The heavy accent flag was introduced in GP5.
	note.Effect.AccentuatedNote = (flags & 0x40) == 0x40
	if note.Effect.AccentuatedNote {
		note.Effect.Accent = NoteAccentNormal
	}

	if (flags & 0x20) == 0x20 {
		kind, kindErr := c.readByte()
		if kindErr != nil {
			return kindErr
		}
		note.Kind = NoteType(kind)
	}
	if (flags & 0x01) == 0x01 {
		c.report(diagnosticSource("Binary.Note.TimeIndependentDuration", "note-and-beat-semantics", ParseDiagnosticUnsupportedFeature), "binary time-independent note duration has no Song destination")
		// time-independent duration
		if _, err := c.readSignedByte(); err != nil {
			return err
		}
		if _, err := c.readSignedByte(); err != nil {
			return err
		}
	}
	if (flags & 0x10) == 0x10 {
		v, velocityErr := c.readSignedByte()
		if velocityErr != nil {
			return velocityErr
		}
		note.Velocity = unpackVelocity(int16(v))
	}
	if (flags & 0x20) == 0x20 {
		fret, fretErr := c.readSignedByte()
		if fretErr != nil {
			return fretErr
		}
		note.Value = s.binaryFret(c, trackIndex, note, fret)
	}
	if (flags & 0x80) == 0x80 {
		lf, err := c.readSignedByte()
		if err != nil {
			return err
		}
		note.Effect.LeftHandFinger = Fingering(lf)
		note.Effect.HasLeftHandFinger = true
		rf, err := c.readSignedByte()
		if err != nil {
			return err
		}
		note.Effect.RightHandFinger = Fingering(rf)
		note.Effect.HasRightHandFinger = true
	}
	if (flags & 0x08) == 0x08 {
		if s.Version.Number == [3]byte{3, 0, 0} {
			if err := s.readNoteEffectsV3(c, note); err != nil {
				return err
			}
		} else if s.Version.Number[0] == 4 {
			if err := s.readNoteEffectsV4(c, note); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Song) readNoteV5(c *cursor, note *Note, guitarString GuitarString, trackIndex int, flags byte) error {
	note.String = guitarString.Number
	note.Effect.HeavyAccentuatedNote = (flags & 0x02) == 0x02
	note.Effect.GhostNote = (flags & 0x04) == 0x04
	note.Effect.AccentuatedNote = (flags & 0x40) == 0x40
	switch {
	case note.Effect.HeavyAccentuatedNote:
		note.Effect.Accent = NoteAccentHeavy
	case note.Effect.AccentuatedNote:
		note.Effect.Accent = NoteAccentNormal
	}

	if (flags & 0x20) == 0x20 {
		kind, kindErr := c.readByte()
		if kindErr != nil {
			return kindErr
		}
		note.Kind = NoteType(kind)
	}
	if (flags & 0x10) == 0x10 {
		v, velocityErr := c.readSignedByte()
		if velocityErr != nil {
			return velocityErr
		}
		note.Velocity = unpackVelocity(int16(v))
	}
	if (flags & 0x20) == 0x20 {
		fret, fretErr := c.readSignedByte()
		if fretErr != nil {
			return fretErr
		}
		note.Value = s.binaryFret(c, trackIndex, note, fret)
	}
	if (flags & 0x80) == 0x80 {
		lf, leftFingerErr := c.readSignedByte()
		if leftFingerErr != nil {
			return leftFingerErr
		}
		note.Effect.LeftHandFinger = Fingering(lf)
		note.Effect.HasLeftHandFinger = true
		rf, rightFingerErr := c.readSignedByte()
		if rightFingerErr != nil {
			return rightFingerErr
		}
		note.Effect.RightHandFinger = Fingering(rf)
		note.Effect.HasRightHandFinger = true
	}
	if (flags & 0x01) == 0x01 {
		dp, durationPercentErr := c.readDouble()
		if durationPercentErr != nil {
			return durationPercentErr
		}
		if err := note.setPlaybackDuration(dp); err != nil {
			return err
		}
		if dp != 1 && s.binaryImport() {
			note.legacyDuration = note.DurationPercent
		}
	}
	// Second set of flags
	flags2, err := c.readByte()
	if err != nil {
		return err
	}
	note.SwapAccidentals = (flags2 & 0x02) == 0x02

	if (flags & 0x08) == 0x08 {
		if effectErr := s.readNoteEffectsV4(c, note); effectErr != nil {
			return effectErr
		}
	}
	return nil
}

func (s *Song) readNoteEffectsV3(c *cursor, note *Note) error {
	flags, err := c.readByte()
	if err != nil {
		return err
	}
	note.Effect.Hammer = (flags & 0x02) == 0x02
	note.Effect.LetRing = (flags & 0x08) == 0x08
	if (flags & 0x01) == 0x01 {
		bend, err := s.readNoteBendEffect(c)
		if err != nil {
			return err
		}
		note.Effect.Bend = bend
	}
	if (flags & 0x10) == 0x10 {
		grace, err := s.readGraceEffect(c)
		if err != nil {
			return err
		}
		note.Effect.Graces = append(note.Effect.Graces, grace)
	}
	if (flags & 0x04) == 0x04 {
		note.Effect.Slides = append(note.Effect.Slides, SlideShiftSlideTo)
	}
	return nil
}

func (s *Song) readNoteEffectsV4(c *cursor, note *Note) error {
	flags1, err := c.readSignedByte()
	if err != nil {
		return err
	}
	flags2, err := c.readSignedByte()
	if err != nil {
		return err
	}
	note.Effect.Hammer = (flags1 & 0x02) == 0x02
	note.Effect.LetRing = (flags1 & 0x08) == 0x08
	note.Effect.Staccato = (flags2 & 0x01) == 0x01
	note.Effect.PalmMute = (flags2 & 0x02) == 0x02
	vibrato := flags2&0x40 != 0 || note.Effect.Vibrato
	if (flags1 & 0x01) == 0x01 {
		bend, err := s.readNoteBendEffect(c)
		if err != nil {
			return err
		}
		note.Effect.Bend = bend
		// A GP4/5 bend takes its vibrato from the first control point.
		if bend != nil && len(bend.Points) != 0 {
			note.legacyBendVibrato = s.Version.Number[0] == 5 && flags2&0x40 != 0
			vibrato = bend.Points[0].Vibrato
		}
	}
	note.Effect.Vibrato = vibrato
	note.Effect.VibratoStrength = NoteVibratoNone
	if vibrato {
		note.Effect.VibratoStrength = NoteVibratoSlight
	}
	if (flags1 & 0x10) == 0x10 {
		if versionGTE(s.Version.Number, [3]byte{5, 0, 0}) {
			grace, err := s.readGraceEffectV5(c)
			if err != nil {
				return err
			}
			note.Effect.Graces = append(note.Effect.Graces, grace)
		} else {
			grace, err := s.readGraceEffect(c)
			if err != nil {
				return err
			}
			note.Effect.Graces = append(note.Effect.Graces, grace)
		}
	}
	if (flags2 & 0x04) == 0x04 {
		tp, err := s.readTremoloPicking(c)
		if err != nil {
			return err
		}
		note.Effect.TremoloPicking = &tp
	}
	if (flags2 & 0x08) == 0x08 {
		if versionGTE(s.Version.Number, [3]byte{5, 0, 0}) {
			slides, err := s.readSlidesV5(c)
			if err != nil {
				return err
			}
			note.Effect.Slides = append(note.Effect.Slides, slides...)
		} else {
			st, err := c.readSignedByte()
			if err != nil {
				return err
			}
			note.Effect.Slides = append(note.Effect.Slides, SlideType(st))
		}
	}
	if (flags2 & 0x10) == 0x10 {
		if versionGTE(s.Version.Number, [3]byte{5, 0, 0}) {
			h, err := s.readHarmonicV5ForNote(c, note)
			if err != nil {
				return err
			}
			note.Effect.Harmonic = &h
		} else {
			h, err := s.readHarmonic(c, note)
			if err != nil {
				return err
			}
			note.Effect.Harmonic = &h
		}
		note.rememberLegacyHarmonic(s.Version.Number[0])
	}
	if (flags2 & 0x20) == 0x20 {
		trill, err := s.readTrill(c)
		if err != nil {
			return err
		}
		if note.String > 0 && s.currentTrack != nil && *s.currentTrack < len(s.Tracks) {
			stringIndex := int(note.String) - 1
			if stringIndex < len(s.Tracks[*s.currentTrack].Strings) {
				resolved := int(trill.Fret) + int(s.Tracks[*s.currentTrack].Strings[stringIndex].Value)
				if resolved < 0 || resolved > 127 {
					return fmt.Errorf("trill MIDI pitch %d is outside 0..127", resolved)
				}
				trill.Fret = int8(resolved)
			}
		}
		note.Effect.Trill = &trill
	}
	return nil
}

func (s *Song) readHarmonic(c *cursor, note *Note) (HarmonicEffect, error) {
	he := HarmonicEffect{}
	kind, err := c.readSignedByte()
	if err != nil {
		return he, err
	}
	switch kind {
	case 1:
		he.Kind = HarmonicTypeNatural
		setLegacyHarmonicFret(&he, int(note.Value))
	case 3:
		he.Kind = HarmonicTypeTapped
		setLegacyHarmonicFret(&he, 12)
	case 4:
		he.Kind = HarmonicTypePinch
		setLegacyHarmonicFret(&he, 12)
	case 5:
		he.Kind = HarmonicTypeSemi
		setLegacyHarmonicFret(&he, 12)
	case 15:
		he.Kind = HarmonicTypeArtificial
		setLegacyHarmonicFret(&he, 12)
		pitch := pitchClassFrom(int8((note.Value+7)%12), nil, nil)
		he.Pitch = &pitch
		oct := OctaveOttava
		he.Octave = &oct
	case 17:
		he.Kind = HarmonicTypeArtificial
		setLegacyHarmonicFret(&he, 12)
		if s.currentTrack != nil {
			rv := s.realNoteValue(note, *s.currentTrack)
			pitch := pitchClassFrom(int8(rv%12), nil, nil)
			he.Pitch = &pitch
		}
		oct := OctaveQuindicesima
		he.Octave = &oct
	case 22:
		he.Kind = HarmonicTypeArtificial
		setLegacyHarmonicFret(&he, 12)
		if s.currentTrack != nil {
			rv := s.realNoteValue(note, *s.currentTrack)
			pitch := pitchClassFrom(int8(rv%12), nil, nil)
			he.Pitch = &pitch
		}
		oct := OctaveOttava
		he.Octave = &oct
	default:
		c.report(diagnosticSource("Binary.Note.Harmonic.Kind.Unsupported", "harmonics", ParseDiagnosticUnsupportedFeature), "binary GP3/4 harmonic kind is not supported")
	}
	return he, nil
}

func (s *Song) realNoteValue(note *Note, trackIndex int) int {
	if note.String > 0 && trackIndex >= 0 && trackIndex < len(s.Tracks) {
		idx := int(note.String) - 1
		if idx < len(s.Tracks[trackIndex].Strings) {
			return int(note.Value) + int(s.Tracks[trackIndex].Strings[idx].Value)
		}
	}
	return int(note.Value)
}

const tieLookbackBars = 3

type tiePitch struct {
	value   int16
	measure int
}

// Resolve the fret before interpreting pitch-dependent effects. An
// excerpt without an origin keeps its recorded destination fret.
func (s *Song) binaryFret(c *cursor, trackIndex int, note *Note, fret int8) int16 {
	if note.Kind == NoteTypeTie {
		if prev, ok := c.frets[[3]int{trackIndex, c.voice, int(note.String)}]; ok && (!s.Tracks[trackIndex].PercussionTrack || len(s.Tracks[trackIndex].Measures)-prev.measure <= tieLookbackBars) {
			return prev.value
		}
	}
	// Muted notes can use -1 for an unspecified fret.
	if note.Kind == NoteTypeDead && fret == -1 {
		return 0
	}
	return int16(fret)
}
