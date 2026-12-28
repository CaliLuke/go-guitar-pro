// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/xml"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

func parseGPIF(data []byte) (*Song, error) {
	return parseGPIFWithContext(data, nil)
}

func parseGPIFWithContext(data []byte, context *parseContext) (*Song, error) {
	if len(data) > maxGPIFXMLSize {
		return nil, fmt.Errorf("score.gpif exceeds %d-byte limit", maxGPIFXMLSize)
	}
	if err := gpifAuditXML(data, context); err != nil {
		return nil, fmt.Errorf("parsing GPIF XML: %w", err)
	}
	var doc gpifDocument
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parsing GPIF XML: %w", err)
	}
	if context != nil && context.format != "GP6" {
		switch {
		case strings.HasPrefix(doc.GPVersion, "7"):
			context.setFormat("GP7")
		case strings.HasPrefix(doc.GPVersion, "8"):
			context.setFormat("GP8")
		}
	}
	if err := checkGPIFStructure(&doc); err != nil {
		return nil, fmt.Errorf("reading GPIF: %w", err)
	}
	// Early GP7 uses MIDISettings for the same routing record.
	for i := range doc.Tracks.Tracks {
		tr := &doc.Tracks.Tracks[i]
		if tr.MIDISettings != nil && tr.MidiConnection == (gpifMidiConnection{}) {
			tr.MidiConnection = *tr.MIDISettings
		}
	}
	gpifAuditDiagnostics(doc, context)

	song := &Song{
		Tempo: 120,
	}
	version := doc.GPVersion
	if version == "" && context != nil && context.format == "GP6" {
		version = "6"
	}
	song.Version = gpifVersion(version)
	song.nativeMaster = doc.MasterTrack.RSE
	if err := song.readMasterLevels(); err != nil {
		return nil, err
	}
	song.Anacrusis = doc.MasterTrack.Anacrusis != nil

	var layoutErr error
	song.SystemLayout, layoutErr = readGPIFSystemLayout(doc.Score.SystemDefault, doc.Score.SystemLayout, len(doc.MasterBars.MasterBars))
	if layoutErr != nil {
		return nil, fmt.Errorf("score system layout: %w", layoutErr)
	}
	if song.Version.Number[0] == 6 {
		song.gp6Layout = snapshotGP6Layout(song.SystemLayout)
	}

	if doc.Score.Zoom != "" {
		zoom, err := strconv.ParseFloat(strings.TrimSpace(doc.Score.Zoom), 64)
		if err != nil || !validDisplayScale(zoom) {
			return nil, fmt.Errorf("invalid score zoom %q", doc.Score.Zoom)
		}
		song.zoom = doc.Score.Zoom
	}
	if revision, err := strconv.ParseInt(strings.TrimSpace(doc.GPRevision.Value), 10, 32); err == nil {
		song.sourceRevision = int32(revision)
	}
	song.zoomPolicy = doc.Score.ZoomPolicy
	song.firstPageHeader = doc.Score.FirstPageHeader
	song.firstPageFooter = doc.Score.FirstPageFooter
	song.pageHeader = doc.Score.PageHeader
	song.pageFooter = doc.Score.PageFooter
	// Some GP7 files include a literal trailing '>' in this flag.
	song.multiVoice = strings.TrimSuffix(strings.TrimSpace(doc.Score.MultiVoice), ">")
	if song.multiVoice != "" && song.multiVoice != "1" && song.multiVoice != "0" {
		return nil, fmt.Errorf("invalid score MultiVoice %q", doc.Score.MultiVoice)
	}

	// Score info
	song.Name = doc.Score.Title
	song.Subtitle = doc.Score.SubTitle
	song.Artist = doc.Score.Artist
	song.Album = doc.Score.Album
	song.Words = doc.Score.Words
	song.Author = doc.Score.Music
	if doc.Score.WordsAndMusic != "" {
		song.originalCredit = &gpifCredit{doc.Score.Words, doc.Score.Music, doc.Score.WordsAndMusic}
		if song.Words == "" {
			song.Words = doc.Score.WordsAndMusic
		}
		if song.Author == "" {
			song.Author = doc.Score.WordsAndMusic
		}
	}
	song.Copyright = doc.Score.Copyright
	song.Transcriber = doc.Score.Tabber
	song.Instructions = doc.Score.Instructions
	if doc.Score.Notices != "" {
		song.Notice = strings.Split(doc.Score.Notices, "\n")
	}

	gpifReadBackingTrack(doc, song)
	gpifAuditMasterAutomations(doc.MasterTrack.Automations.Automations, context)
	gpifReadSyncPoints(doc.MasterTrack.Automations.Automations, song)

	// Build rhythm lookup
	rhythmMap := make(map[string]*gpifRhythm)
	for i := range doc.Rhythms.Rhythms {
		r := &doc.Rhythms.Rhythms[i]
		rhythmMap[r.ID] = r
	}

	// Build note lookup
	noteMap := make(map[string]*gpifNote)
	for i := range doc.Notes.Notes {
		n := &doc.Notes.Notes[i]
		noteMap[n.ID] = n
	}

	// Build beat lookup
	beatMap := make(map[string]*gpifBeat)
	for i := range doc.Beats.Beats {
		b := &doc.Beats.Beats[i]
		beatMap[b.ID] = b
	}

	// Build voice lookup
	voiceMap := make(map[string]*gpifVoice)
	for i := range doc.Voices.Voices {
		v := &doc.Voices.Voices[i]
		voiceMap[v.ID] = v
	}

	// Build bar lookup
	barMap := make(map[string]*gpifBar)
	for i := range doc.Bars.Bars {
		b := &doc.Bars.Bars[i]
		barMap[b.ID] = b
	}

	// Parse tracks
	trackIDs := splitIDs(doc.MasterTrack.Tracks)
	trackChordMaps := make([]gpifChordScope, 0, len(trackIDs))
	trackKeyTranspositions := make([]int32, 0, len(trackIDs))
	for _, trackID := range trackIDs {
		track := defaultTrack()
		track.Number = int32(len(song.Tracks) + 1)
		chordMap := gpifChordScope{}
		keyTransposition := int32(0)
		for _, t := range doc.Tracks.Tracks {
			if t.ID == trackID {
				gpifAuditTrackAutomations(t, len(doc.MasterBars.MasterBars), context)
				track.SystemLayout, layoutErr = readGPIFSystemLayout(t.SystemDefault, t.SystemLayout, len(doc.MasterBars.MasterBars))
				if layoutErr != nil {
					return nil, fmt.Errorf("track %s system layout: %w", trackID, layoutErr)
				}
				if song.Version.Number[0] == 6 {
					track.gp6Layout = snapshotGP6Layout(track.SystemLayout)
				}
				track.Name = t.Name
				if t.ShortName != nil {
					name := *t.ShortName
					track.ShortName = &name
				}
				track.PercussionTrack = t.isPercussionTrack()
				if track.PercussionTrack {
					// A drum kit has no implicit six-string guitar tuning.
					// Explicit track and staff tunings are applied below.
					track.Strings = nil
					track.PercussionArticulations = gpifReadPercussionArticulations(t.InstrumentSet, t.NotationPatch)
					track.notationPatch = t.NotationPatch
				}
				if t.Lyrics != nil {
					for _, line := range t.Lyrics.Lines {
						track.Lyrics = append(track.Lyrics, TrackLyricLine(line))
					}
					if !t.Lyrics.Dispatched {
						track.undispatchedLyrics = slices.Clone(track.Lyrics)
					}
				}
				for _, sound := range t.Sounds.Sounds {
					track.Sounds = append(track.Sounds, TrackSound{
						Name: sound.Name, Label: sound.Label, Path: sound.Path,
						Role: sound.Role, Program: int32(sound.Program), Bank: gpifSoundBank(sound),
					})
				}
				for _, automation := range t.Automations.Automations {
					if automation.Type != "Sound" {
						continue
					}
					for soundIndex, sound := range track.Sounds {
						if automation.Value.Text == sound.Path+";"+sound.Name+";"+sound.Role {
							track.SoundAutomations = append(track.SoundAutomations, SoundAutomation{
								Bar: automation.Bar, Position: automation.Position, Sound: soundIndex,
								Linear: automation.Linear, Text: automation.Text, Hidden: !gpifAutomationVisible(automation.Visible),
							})
							break
						}
					}
				}
				staffCount := t.staffCount()
				capos, capoErr := gpifResolveStaffCapos(t, staffCount)
				if capoErr != nil {
					return nil, fmt.Errorf("track %s capo: %w", trackID, capoErr)
				}
				displayTransposition, effectiveKeyTransposition, transpositionErr := gpifTrackTranspositions(t)
				if transpositionErr != nil {
					return nil, fmt.Errorf("track %s transposition: %w", trackID, transpositionErr)
				}
				keyTransposition = effectiveKeyTransposition
				track.CapoFret = capos[0]
				track.markCapoFretCompatibility()
				lineCount := 5
				if t.InstrumentSet != nil && t.InstrumentSet.LineCount > 0 {
					lineCount = t.InstrumentSet.LineCount
				}
				if t.NotationPatch != nil && t.NotationPatch.LineCount > 0 {
					lineCount = t.NotationPatch.LineCount
				}
				trackStrings := append([]GuitarString(nil), track.Strings...)
				parsedTrackStrings, tuningErr := gpifReadStaffStrings(gpifStaff{Properties: t.Properties})
				if tuningErr != nil {
					return nil, fmt.Errorf("track %s tuning: %w", trackID, tuningErr)
				}
				if parsedTrackStrings != nil {
					trackStrings = parsedTrackStrings
				}
				trackTuningName, _ := gpifReadTuningName(gpifStaff{Properties: t.Properties})
				track.Staves = make([]Staff, staffCount)
				for staffIndex := range track.Staves {
					strings := append([]GuitarString(nil), trackStrings...)
					implicitTuning := parsedTrackStrings == nil
					tuningName := trackTuningName
					if staffIndex < len(t.Staves.Staff) {
						parsedStaffStrings, staffTuningErr := gpifReadStaffStrings(t.Staves.Staff[staffIndex])
						if staffTuningErr != nil {
							return nil, fmt.Errorf("track %s staff %d tuning: %w", trackID, staffIndex, staffTuningErr)
						}
						if parsedStaffStrings != nil {
							implicitTuning = false
							strings = parsedStaffStrings
						}
						if parsed, found := gpifReadTuningName(t.Staves.Staff[staffIndex]); found {
							tuningName = parsed
						}
					}
					partialCapo, partialErr := gpifReadPartialCapoWithContext(t.Properties, len(trackStrings), context, trackID, -1)
					if partialErr != nil {
						return nil, fmt.Errorf("track %s partial capo: %w", trackID, partialErr)
					}
					if staffIndex < len(t.Staves.Staff) {
						local, localErr := gpifReadPartialCapoWithContext(t.Staves.Staff[staffIndex].Properties, len(strings), context, trackID, staffIndex)
						if localErr != nil {
							return nil, fmt.Errorf("track %s staff %d partial capo: %w", trackID, staffIndex, localErr)
						}
						if local != nil {
							partialCapo = local
						}
					}
					if partialCapo != nil && len(partialCapo.Strings) != len(strings) {
						partialCapo, partialErr = gpifReadPartialCapoWithContext(t.Properties, len(strings), context, trackID, -1)
						if partialErr != nil {
							return nil, fmt.Errorf("track %s staff %d inherited partial capo: %w", trackID, staffIndex, partialErr)
						}
					}
					instrument, flat, hiddenLabel := readTuningPresentation(t, staffIndex)
					library, libraryErr := gpifDiagramLibrary(t, staffIndex)
					if libraryErr != nil {
						return nil, fmt.Errorf("track %s staff %d diagram library: %w", trackID, staffIndex, libraryErr)
					}
					track.Staves[staffIndex] = Staff{
						diagramLibrary:    library,
						gp6ImplicitTuning: implicitTuning && song.Version.Number[0] == 6,
						tuningInstrument:  tuningInstrumentName(instrument, doc.GPRevision.Value), tuningFlat: flat, tuningLabelHidden: hiddenLabel,
						PartialCapo:               partialCapo,
						Strings:                   strings,
						TuningName:                tuningName,
						PercussionTrack:           track.PercussionTrack,
						StandardNotationLineCount: lineCount,
						CapoFret:                  capos[staffIndex],
						DisplayTranspositionPitch: displayTransposition,
					}
				}
				track.Strings = track.Staves[0].Strings
				var chordErr error
				chordMap, chordErr = gpifReadChordMap(t)
				if chordErr != nil {
					return nil, fmt.Errorf("track %q chord collection: %w", t.ID, chordErr)
				}
				if t.Color != "" {
					parts := splitIDs(t.Color)
					if len(parts) < 3 {
						return nil, fmt.Errorf("track %q: incomplete RGB color %q", t.ID, t.Color)
					}
					track.Color = 0
					for _, component := range parts[:3] {
						value, err := strconv.ParseUint(component, 10, 8)
						if err != nil {
							return nil, fmt.Errorf("track %q: invalid RGB color %q", t.ID, t.Color)
						}
						track.Color = track.Color<<8 | int32(value)
					}
				}
				ch := defaultMidiChannel()
				if len(t.Sounds.Sounds) > 0 {
					ch.Instrument = int32(t.Sounds.Sounds[0].Program)
					ch.Bank = gpifSoundBank(t.Sounds.Sounds[0])
				}
				ch.Channel = gpifMIDIChannel(t.MidiConnection.Port, t.MidiConnection.PrimaryChannel)
				ch.EffectChannel = gpifMIDIChannel(t.MidiConnection.Port, t.MidiConnection.SecondaryChannel)
				if t.GeneralMidi != nil {
					ch.Channel = gpifMIDIChannel(t.GeneralMidi.Port, t.GeneralMidi.PrimaryChannel)
					ch.EffectChannel = gpifMIDIChannel(t.GeneralMidi.Port, t.GeneralMidi.SecondaryChannel)
					if len(t.Sounds.Sounds) == 0 && t.GeneralMidi.Program != nil {
						ch.Instrument = int32(*t.GeneralMidi.Program)
					}
				}
				if t.RSE != nil {
					if err := gpifApplyChannelStrip(t.RSE.ChannelStrip.Parameters, &ch); err != nil {
						return nil, fmt.Errorf("track %q: %w", t.ID, err)
					}
					gpifAuditChannelStripAutomations(t.RSE.ChannelStrip.Automations.Automations, t.ID, context)
					events := t.RSE.ChannelStrip.Automations.Automations
					events = readMixOpening(events, "DSPParam_11", ch.Balance, &track.panOpening)
					events = readMixOpening(events, "DSPParam_12", ch.Volume, &track.volumeOpening)
					gpifReadPanAutomations(events, len(song.Tracks), song)
					gpifReadVolumeAutomations(events, len(song.Tracks), song)
				}
				song.Channels = append(song.Channels, ch)
				track.ChannelIndex = len(song.Channels) - 1
				track.UseRse = t.AudioEngineState == "RSE"
				track.readPlayback(t, ch)
				track.Mute = t.PlaybackState == "Mute"
				track.Solo = t.PlaybackState == "Solo"
				break
			}
		}
		if len(track.Staves) == 0 {
			track.populateSingleStaff()
		}
		song.Tracks = append(song.Tracks, track)
		trackChordMaps = append(trackChordMaps, chordMap)
		trackKeyTranspositions = append(trackKeyTranspositions, keyTransposition)
	}
	song.consolidateTrackChannels()
	// Staff display flags determine how absolute grace notes attach to
	// their owners. Resolve them before interpreting any string positions.
	if context != nil {
		if err := applyPartConfiguration(song, context.part, context.layout); err != nil {
			return nil, err
		}
	}
	heldPositions := make(map[[3]int][]nativeNumberedPosition)

	// Parse master bars → measure headers + measures
	fallbackArticulations := make([]gpifPercussionFallbacks, len(song.Tracks))
	for trackIndex := range song.Tracks {
		fallbackArticulations[trackIndex].gp6 = context != nil && context.format == "GP6"
		fallbackArticulations[trackIndex].tableLength = len(song.Tracks[trackIndex].PercussionArticulations)
	}
	tuningShift := 0
	if context != nil && context.gp6WrittenKey {
		tuningShift = gp6TuningShift(song)
	}
	for mbIdx, mb := range doc.MasterBars.MasterBars {
		if mbIdx >= math.MaxUint16 {
			return nil, fmt.Errorf("master-bar index %d exceeds legacy uint16 boundary", mbIdx)
		}
		mh := defaultMeasureHeader()
		mh.Number = uint16(mbIdx + 1)

		// Time signature
		if mb.Time != "" {
			parts := strings.Split(mb.Time, "/")
			if len(parts) != 2 {
				return nil, fmt.Errorf("master bar %d has invalid time signature %q", mbIdx, mb.Time)
			}
			numerator, numeratorErr := strconv.ParseInt(parts[0], 10, 64)
			if numeratorErr != nil || numerator <= 0 || numerator > math.MaxInt8 {
				return nil, fmt.Errorf("master bar %d time-signature numerator %q is outside 1..%d", mbIdx, parts[0], math.MaxInt8)
			}
			denominator, denominatorErr := strconv.ParseInt(parts[1], 10, 64)
			if denominatorErr != nil || denominator <= 0 || denominator > math.MaxUint16 {
				return nil, fmt.Errorf("master bar %d time-signature denominator %q is outside 1..%d", mbIdx, parts[1], math.MaxUint16)
			}
			mh.TimeSignature.Numerator = int8(numerator)
			mh.TimeSignature.Denominator.Value = uint16(denominator)
		}

		// Key signature
		if mb.Key.AccidentalCount < math.MinInt8 || mb.Key.AccidentalCount > math.MaxInt8 {
			return nil, fmt.Errorf("master bar %d key accidental count %d is outside %d..%d", mbIdx, mb.Key.AccidentalCount, math.MinInt8, math.MaxInt8)
		}
		mh.transposeAs = mb.Key.TransposeAs
		mh.KeySignature.Key = gp6ConcertKey(int8(mb.Key.AccidentalCount), tuningShift)
		switch mb.Key.Mode {
		case "Minor", "minor":
			mh.KeySignature.IsMinor = true
		case "", "Major", "major":
			mh.KeySignature.IsMinor = false
		default:
			// The source audit reports unsupported spellings. Keep permissive
			// parsing compatible by projecting an unknown mode to major.
			mh.KeySignature.IsMinor = false
		}

		if mb.Repeat != nil {
			mh.RepeatStart = mb.Repeat.Start == "true"
			// GP6 and GP7 also put a count on an opening line. It has
			// no effect on playback unless the bar is a repeat end.
			if mh.RepeatStart && mb.Repeat.End != "true" && mb.Repeat.Count > 0 && mb.Repeat.Count <= int(maxRepeatCount) {
				mh.openingRepeatCount = uint8(mb.Repeat.Count)
			}
			if mb.Repeat.End == "true" && mb.Repeat.Count > 0 {
				if mb.Repeat.Count > int(maxRepeatCount) {
					return nil, fmt.Errorf("master bar %d repeat count %d is outside 1..%d", mbIdx, mb.Repeat.Count, maxRepeatCount)
				}
				mh.RepeatCount = uint8(mb.Repeat.Count)
			}
		}
		for _, ending := range splitIDs(mb.AlternateEndings) {
			number, err := strconv.Atoi(ending)
			if err != nil || number < 1 || number > 8 {
				return nil, fmt.Errorf("master bar %d alternate ending %q is outside 1..8", mbIdx, ending)
			}
			mh.RepeatAlternative |= 1 << (number - 1)
		}

		// Section marker
		if mb.Section != nil {
			title := mb.Section.Text
			if title == "" {
				title = mb.Section.Letter
			}
			mh.Marker = &Marker{
				Title: title, Letter: mb.Section.Letter, Text: mb.Section.Text,
				titleCompatibility: title, textCompatibility: mb.Section.Text,
				sectionCompatibilitySet: true,
			}
		}

		// Double bar
		mh.DoubleBar = mb.DoubleBar != nil
		mh.FreeTime = mb.FreeTime != nil
		mh.BeamingRules, mh.beamingSlots = gpifParseBeamingRules(mb.XProperties)
		mh.DisplayScale, layoutErr = readGPIFDisplayScale(mb.XProperties, gpifMasterScaleID, false)
		if layoutErr != nil {
			return nil, fmt.Errorf("master bar %d scale: %w", mbIdx, layoutErr)
		}

		if mb.Directions != nil {
			for _, target := range mb.Directions.Targets {
				if direction, ok := directionFromTargetToken(target); ok {
					mh.Directions = append(mh.Directions, direction)
				}
			}
			for _, jump := range mb.Directions.Jumps {
				if direction, ok := directionFromJumpToken(jump); ok {
					mh.Directions = append(mh.Directions, direction)
				}
			}
		}
		mh.markDirectionCompatibility()

		if mb.Fermatas != nil {
			for _, raw := range mb.Fermatas.Fermatas {
				fermata, ok := gpifParseFermata(raw)
				if !ok {
					continue
				}
				mh.Fermatas = append(mh.Fermatas, fermata)
			}
		}

		// Triplet feel
		switch mb.TripletFeel {
		case "Triplet8th":
			mh.TripletFeel = TripletFeelEighth
		case "Triplet16th":
			mh.TripletFeel = TripletFeelSixteenth
		case "Dotted8th":
			mh.TripletFeel = TripletFeelDottedEighth
		case "Dotted16th":
			mh.TripletFeel = TripletFeelDottedSixteenth
		case "Scottish8th":
			mh.TripletFeel = TripletFeelScottishEighth
		case "Scottish16th":
			mh.TripletFeel = TripletFeelScottishSixteenth
		}

		song.MeasureHeaders = append(song.MeasureHeaders, mh)

		// GPIF lists bars vertically by staff, advancing the track only after its final staff.
		barIDs := splitIDs(mb.Bars)
		barIndex := 0
		newMeasure := func(trackIndex, staffIndex int) Measure {
			measure := defaultMeasure()
			measure.Number = mbIdx + 1
			measure.TrackIndex = trackIndex
			measure.StaffIndex = staffIndex
			measure.HeaderIndex = mbIdx
			measure.TimeSignature = mh.TimeSignature
			measure.KeySignature = transposeKeySignature(mh.KeySignature, trackKeyTranspositions[trackIndex])
			measure.HasDoubleBar = mh.DoubleBar
			return measure
		}
		for trackIdx := 0; trackIdx < len(song.Tracks) && barIndex < len(barIDs); {
			track := &song.Tracks[trackIdx]
			for staffIdx := 0; staffIdx < len(track.Staves) && barIndex < len(barIDs); staffIdx++ {
				barID := barIDs[barIndex]
				barIndex++
				if barID == "-1" {
					for skippedStaffIdx := staffIdx; skippedStaffIdx < len(track.Staves); skippedStaffIdx++ {
						measure := newMeasure(trackIdx, skippedStaffIdx)
						track.Staves[skippedStaffIdx].Measures = append(track.Staves[skippedStaffIdx].Measures, measure)
					}
					break
				}
				staff := &track.Staves[staffIdx]
				absoluteStaff := staff.NotationSettings != nil && *staff.NotationSettings == (StaffNotationSettings{Standard: true}) && !staff.PercussionTrack && staff.CapoFret == 0 && (staff.PartialCapo == nil || staff.PartialCapo.Offset == 0)
				m := newMeasure(trackIdx, staffIdx)

				if bar, ok := barMap[barID]; ok {
					m.DisplayScale, layoutErr = readGPIFDisplayScale(bar.XProperties, gpifBarScaleID, true)
					if layoutErr != nil {
						return nil, fmt.Errorf("bar %s scale: %w", barID, layoutErr)
					}
					m.nativeLayoutFloat, layoutErr = readBarLayoutFloat(bar.XProperties)
					if layoutErr != nil {
						return nil, fmt.Errorf("bar %s layout: %w", barID, layoutErr)
					}
					m.Clef = gpifMeasureClef(bar.Clef)
					m.sourceClef = bar.Clef
					switch bar.Ottavia {
					case "8va":
						m.ClefOctave = OctaveOttava
					case "15ma":
						m.ClefOctave = OctaveQuindicesima
					case "8vb":
						m.ClefOctave = OctaveOttavaBassa
					case "15mb":
						m.ClefOctave = OctaveQuindicesimaBassa
					}
					m.SimileMark = gpifSimileMark(bar.SimileMark)
					voiceIDs := splitIDs(bar.Voices)
					pendingVoicePlaceholders := 0
					for _, voiceID := range voiceIDs {
						if voiceID == "-1" {
							pendingVoicePlaceholders++
							continue
						}
						for pendingVoicePlaceholders > 0 {
							m.Voices = append(m.Voices, Voice{})
							pendingVoicePlaceholders--
						}
						voice := Voice{}
						var pendingGrace []gpifPendingGrace
						if v, ok := voiceMap[voiceID]; ok {
							beatIDs := splitIDs(v.Beats)
							for _, beatID := range beatIDs {
								if beatID == "-1" {
									continue
								}
								beat := defaultBeat()
								isGrace := false
								graceOnBeat := false
								if b, ok := beatMap[beatID]; ok {
									if r, ok := rhythmMap[b.Rhythm.Ref]; ok {
										duration, durationErr := gpifRhythmToDuration(r)
										if durationErr != nil {
											return nil, fmt.Errorf("rhythm %q: %w", r.ID, durationErr)
										}
										beat.Duration = duration
									}

									beat.gp6Variation = b.Variation
									beat.Effect.setImportedFade(gpifBeatFade(b.Fadding))
									beat.Effect.Hairpin = gpifHairpin(b.Hairpin)
									gpifApplyBeatEffects(b, &beat)
									gpifApplyBeaming(b, &beat)
									if chord, ok := trackChordMaps[trackIdx].resolve(staffIdx, b.Chord); ok {
										beat.Effect.Chord = &chord
									}
									switch b.GraceNotes {
									case "OnBeat":
										isGrace = true
										graceOnBeat = true
									case "BeforeBeat":
										isGrace = true
									}

									velocity := gpifDynamicToVelocity(b.Dynamic)
									beat.Dynamics = velocity
									for _, noteID := range splitIDs(b.Notes) {
										if noteID == "-1" {
											continue
										}
										if n, ok := noteMap[noteID]; ok {
											if !staff.PercussionTrack && gpifUnmappedDrumInput(n) {
												gpifInvalidArticulation(context, n)
											}
											note, noteErr := gpifNoteForStaff(n, staff, track)
											if noteErr != nil {
												return nil, fmt.Errorf("note %q: %w", n.ID, noteErr)
											}
											note.resolveHiddenPosition(absoluteStaff && song.Version.Number[0] == 8, staff.Strings)
											gpifNormalizePercussionArticulation(track, &note, &fallbackArticulations[trackIdx], n.InstrumentArticulation == nil || *n.InstrumentArticulation < 0)
											if context != nil && context.format == "GP6" && note.Effect.Trill != nil {
												note.gp6Trill = cloneSemanticPointer(note.Effect.Trill)
											}
											gpifAuditNoteSpelling(context, n, &note, staff, &m, &beat)
											note.Velocity = velocity
											beat.Notes = append(beat.Notes, note)
										}
									}
									if absoluteStaff && staff.gp6ImplicitTuning {
										if isGrace {
											assignAbsolutePositions(beat.Notes, staff.Strings, nil)
										} else {
											key := [3]int{trackIdx, staffIdx, len(m.Voices)}
											heldPositions[key] = assignAbsolutePositions(beat.Notes, staff.Strings, heldPositions[key])
										}
									}
									beat.importGPIFTechniques()
									gpifApplyTremoloPicking(b.Tremolo, &beat)
									if len(beat.Notes) == 0 && !beat.DeadSlapped {
										beat.Status = BeatStatusRest
										beat.placeholderRest = b.PlaceHolder != nil
									}
								}
								if isGrace {
									pendingGrace = append(pendingGrace, gpifPendingGrace{beat: beat, onBeat: graceOnBeat})
									continue
								}
								voice.Beats = append(
									voice.Beats,
									gpifApplyPendingGrace(&beat, pendingGrace, staff.PercussionTrack)...,
								)
								pendingGrace = nil
								voice.Beats = append(voice.Beats, beat)
							}
							voice.Beats = append(
								voice.Beats,
								gpifApplyPendingGrace(nil, pendingGrace, staff.PercussionTrack)...,
							)
						}
						m.Voices = append(m.Voices, voice)
					}
				}

				staff.Measures = append(staff.Measures, m)
			}
			trackIdx++
			track.Measures = track.Staves[0].Measures
			track.Strings = track.Staves[0].Strings
		}
	}
	if err := song.readScoreViews(doc.ScoreViews); err != nil {
		return nil, err
	}
	gpifReadTempoAutomations(doc.MasterTrack.Automations.Automations, song, context)
	gpifReadSustainPedals(doc.Tracks.Tracks, trackIDs, song)

	if err := song.finalizeTiming(); err != nil {
		return nil, fmt.Errorf("finalizing GPIF timing: %w", err)
	}

	// Sound positions use quarter notes in GPIF; the public API uses bar ratios.
	for ti := range song.Tracks {
		for ai := range song.Tracks[ti].SoundAutomations {
			a := &song.Tracks[ti].SoundAutomations[ai]
			if a.Bar >= 0 && a.Bar < len(song.MeasureHeaders) {
				a.Position /= barQuarterNotes(song.MeasureHeaders[a.Bar].TimeSignature)
			}
		}
		if song.Version.Number[0] == 6 {
			song.Tracks[ti].resolveGP6Sounds(song.MeasureHeaders)
			song.Tracks[ti].resolveGP6RestDynamics()
		}
	}
	return song, nil
}

func gpifTrackTranspositions(track gpifTrack) (display int32, effectiveKey int32, err error) {
	if track.Transpose != nil {
		pitch, transposeErr := checkedGPIFTransposition(track.Transpose.Chromatic, track.Transpose.Octave)
		return pitch, pitch, transposeErr
	}
	if track.PartSounding == nil {
		return 0, 0, nil
	}
	if track.PartSounding.TranspositionPitch < math.MinInt32 || track.PartSounding.TranspositionPitch > math.MaxInt32 {
		return 0, 0, fmt.Errorf("PartSounding pitch %d is outside %d..%d", track.PartSounding.TranspositionPitch, math.MinInt32, math.MaxInt32)
	}
	keyPitch, _ := gpifNominalKeyPitch(track.PartSounding.NominalKey)
	return int32(track.PartSounding.TranspositionPitch), keyPitch, nil
}

func checkedGPIFTransposition(chromatic, octave int64) (int32, error) {
	pitch := new(big.Int).Mul(big.NewInt(octave), big.NewInt(12))
	pitch.Add(pitch, big.NewInt(chromatic))
	if !pitch.IsInt64() || pitch.Int64() < math.MinInt32 || pitch.Int64() > math.MaxInt32 {
		return 0, fmt.Errorf("combined chromatic %d and octave %d offset is outside %d..%d", chromatic, octave, math.MinInt32, math.MaxInt32)
	}
	return int32(pitch.Int64()), nil
}

func gpifSoundBank(sound gpifSound) int32 {
	if sound.MSB < 0 || sound.MSB > 127 || sound.LSB < 0 || sound.LSB > 127 {
		return 0
	}
	return int32(sound.MSB*128 + sound.LSB)
}

func gpifParseFermata(raw gpifFermata) (Fermata, bool) {
	fermataType, typeOK := gpifFermataType(raw.Type)
	offset, offsetOK := gpifFermataOffset(raw.Offset)
	length, lengthErr := strconv.ParseFloat(raw.Length, 64)
	if !typeOK || !offsetOK || lengthErr != nil || math.IsNaN(length) || math.IsInf(length, 0) || length < 0 {
		return Fermata{}, false
	}
	return Fermata{Offset: offset, Type: fermataType, Length: length}, true
}

func gpifFermataType(value string) (FermataType, bool) {
	switch value {
	case "Short":
		return FermataTypeShort, true
	case "Medium":
		return FermataTypeMedium, true
	case "Long":
		return FermataTypeLong, true
	default:
		return 0, false
	}
}

func gpifFermataOffset(value string) (ScoreTime, bool) {
	if strings.Count(value, "/") != 1 || strings.TrimSpace(value) != value {
		return ScoreTime{}, false
	}
	ratio, ok := new(big.Rat).SetString(value)
	if !ok || ratio.Sign() < 0 || ratio.Denom().Sign() <= 0 {
		return ScoreTime{}, false
	}
	ratio.Mul(ratio, big.NewRat(DurationQuarterTime, 1))
	if !ratio.Num().IsInt64() || !ratio.Denom().IsInt64() {
		return ScoreTime{}, false
	}
	offset, err := NewScoreTime(ratio.Num().Int64(), ratio.Denom().Int64())
	return offset, err == nil
}
