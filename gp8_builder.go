// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type gp8Builder struct {
	whammyStart        int8
	song               *Song
	style              *ScoreStyle
	options            GP8ExportOptions
	doc                gpifDocument
	rhythmIDs          map[Duration]string
	chordIDs           [][]map[*Chord]string
	articulationIDs    []map[int16]int
	percussionElements [][]gpifElement
	spellingStaff      *Staff
	spellingKey        KeySignature
	spellingMeasure    *Measure
	spellingBeat       *Beat
	hammerBeats        []gp8HammerBeat
	hammerLast         map[[3]int]int
	report             *ExportReport
}

func buildGP8DocumentWithReport(song *Song, options GP8ExportOptions, report *ExportReport) (gpifDocument, error) {
	builder := gp8Builder{
		song:               song,
		style:              gp8ScoreStyle(song),
		options:            options,
		rhythmIDs:          make(map[Duration]string),
		chordIDs:           make([][]map[*Chord]string, len(song.Tracks)),
		articulationIDs:    make([]map[int16]int, len(song.Tracks)),
		percussionElements: make([][]gpifElement, len(song.Tracks)),
		report:             report,
	}
	score := builder.buildScore()
	builder.doc = gpifDocument{
		GPVersion:  gp8DocumentVersion,
		ScoreViews: song.exportViews(),
		GPRevision: gpifRevision{
			Required:    gp8RevisionRequired,
			Recommended: gp8RevisionRecommended,
			Value:       gp8Revision,
		},
		Encoding: gpifEncoding{Description: "GP8"},
		Score:    score,
	}
	builder.doc.MasterTrack.Tracks = sequentialIDs(len(song.Tracks))
	if song.Anacrusis {
		builder.doc.MasterTrack.Anacrusis = &struct{}{}
	}
	builder.doc.MasterTrack.RSE = song.buildMasterLevels()
	builder.doc.MasterTrack.Automations = builder.buildTempoAutomations()
	builder.doc.MasterTrack.Automations.Automations = append(builder.doc.MasterTrack.Automations.Automations, buildGP8SyncPoints(song)...)
	buildGP8BackingTrack(song.BackingTrack, &builder.doc)

	for trackIndex := range song.Tracks {
		builder.prepareTrack(trackIndex)
		builder.doc.Tracks.Tracks = append(builder.doc.Tracks.Tracks, builder.buildTrack(trackIndex))
	}
	if err := builder.buildScoreGraph(); err != nil {
		return gpifDocument{}, err
	}
	builder.reportLyricConsumerLimits()
	builder.reportHammerConsumerLimits()
	return builder.doc, nil
}

func gp8EmbedsBackingTrack(backingTrack *BackingTrack) bool {
	return backingTrack != nil && backingTrack.Enabled && strings.EqualFold(backingTrack.Source, "Local")
}

func buildGP8BackingTrack(backingTrack *BackingTrack, document *gpifDocument) {
	if !gp8EmbedsBackingTrack(backingTrack) {
		return
	}
	document.BackingTrack = &gpifBackingTrack{
		Name:         backingTrack.Name,
		Enabled:      backingTrack.Enabled,
		Source:       "Local",
		AssetID:      backingTrack.AssetID,
		FramePadding: strconv.FormatInt(backingTrack.FramePadding, 10),
	}
	document.Assets = gpifAssets{Assets: []gpifAsset{{
		ID:               backingTrack.AssetID,
		OriginalFilePath: backingTrack.OriginalFilePath,
		OriginalFileSHA1: backingTrack.OriginalFileSHA1,
		EmbeddedFilePath: backingTrack.EmbeddedFilePath,
	}}}
}

// GPIF permits a joint credit alongside (or instead of) two individual
// credits. Keep their original scopes until either effective credit changes.
type gpifCredit struct{ words, music, joint string }

func (s *Song) writeCredits(score *gpifScore) {
	if c := s.originalCredit; c != nil && s.Words == cmp.Or(c.words, c.joint) && s.Author == cmp.Or(c.music, c.joint) {
		score.Words, score.Music, score.WordsAndMusic = c.words, c.music, c.joint
	} else if s.binaryImport() && s.Words == s.Author {
		score.WordsAndMusic = s.Author
	}
}

func (builder *gp8Builder) buildScore() gpifScore {
	song := builder.song
	if song.MasterEffect.Volume != 0 || song.MasterEffect.Reverb != 0 || song.MasterEffect.Equalizer.Gain != 0 || len(song.MasterEffect.Equalizer.Knobs) != 0 {
		builder.addReport("gp8.omit.master-rse", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 writer does not emit the legacy master RSE effect")
	}
	builder.reportPageSetup()
	builder.reportScoreDisplay()
	tabber := song.Transcriber
	if song.binaryImport() && tabber == "" {
		tabber = song.Writer
	}
	if song.Writer != "" && (!song.binaryImport() || song.Writer != tabber) {
		builder.addReport("gp8.omit.writer", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 has no separate destination for the legacy writer field")
	}
	if song.Comments != "" {
		builder.addReport("gp8.omit.comments", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 writer does not emit score comments")
	}
	if song.Date != "" {
		builder.addReport("gp8.omit.date", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 writer does not emit the score date")
	}
	if song.Version.Data != "" || song.Version.Number != [3]byte{} || song.Version.Clipboard {
		builder.addReport("gp8.normalize.source-version", "score-core", ExportDispositionNormalized, ScoreLocation{}, "GP8 output uses the writer version instead of source-format provenance")
	}
	if song.Clipboard != nil {
		builder.addReport("gp8.omit.clipboard-range", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 output is a score and does not emit a clipboard range")
	}
	for _, notice := range song.Notice {
		if strings.Contains(notice, "\n") {
			builder.addReport("gp8.normalize.notice-lines", "score-core", ExportDispositionNormalized, ScoreLocation{}, "GP8 stores notices as newline-separated text and cannot retain an embedded line as one slice item")
			break
		}
	}
	if len(song.Notice) == 1 && song.Notice[0] == "" {
		builder.addReport("gp8.omit.empty-notice", "score-core", ExportDispositionOmitted, ScoreLocation{}, "GP8 cannot distinguish one empty notice from no notices")
	}
	if song.Key != (KeySignature{}) {
		builder.addReport("gp8.normalize.song-key-authority", "score-core", ExportDispositionNormalized, ScoreLocation{}, "GP8 stores keys on master bars and does not emit the legacy song-level key")
	}
	if song.TripletFeel != TripletFeelNone {
		builder.addReport("gp8.normalize.song-triplet-feel-authority", "rhythm", ExportDispositionNormalized, ScoreLocation{}, "GP8 stores triplet feel on master bars and does not emit the legacy song-level value")
	}
	for _, tempo := range song.TempoAutomations {
		if tempo.Bar != 0 || tempo.Position != 0 {
			continue
		}
		if tempo.Hidden != song.HideTempo {
			builder.addReport("gp8.normalize.tempo-visibility-authority", "tempo-automations", ExportDispositionNormalized, ScoreLocation{}, "the first explicit opening tempo event controls visibility instead of the conflicting Song.HideTempo compatibility value")
		}
		break
	}
	builder.reportEmptySystemLayout(builder.song.SystemLayout, ScoreLocation{})
	defaultLayout, systemsLayout := gp8SystemLayout(builder.nativeSystemLayout(song.SystemLayout, song.gp6Layout, ScoreLocation{}))
	if song.binaryImport() && song.SystemLayout == nil {
		defaultLayout, systemsLayout = gp8SystemLayout(&SystemLayout{DefaultBarsPerSystem: 4, BarsPerSystem: []int{}})
	}
	score := gpifScore{
		SystemDefault: defaultLayout, SystemLayout: systemsLayout,
		ZoomPolicy: song.zoomPolicy, Zoom: song.zoom, MultiVoice: song.multiVoice,
		FirstPageHeader: song.firstPageHeader,
		FirstPageFooter: song.firstPageFooter,
		PageHeader:      song.pageHeader,
		PageFooter:      song.pageFooter,
		Title:           song.Name,
		SubTitle:        song.Subtitle,
		Artist:          song.Artist,
		Album:           song.Album,
		Words:           song.Words,
		Music:           song.Author,
		Copyright:       song.Copyright,
		Tabber:          tabber,
		Instructions:    song.Instructions,
		Notices:         strings.Join(song.Notice, "\n"),
	}
	song.writeCredits(&score)
	return score
}

func (builder *gp8Builder) buildTempoAutomations() gpifAutomations {
	song := builder.song
	tempos := slices.Clone(song.TempoAutomations)
	openingTempo, conflict, _ := gp8ResolvedFieldTempo(song)
	hasInitial := false
	for index, tempo := range tempos {
		if tempo.Bar == 0 && tempo.Position == 0 {
			hasInitial = true
			if conflict && openingTempo > 0 {
				tempos[index].Tempo = openingTempo
			}
			break
		}
	}
	if !hasInitial && openingTempo > 0 {
		// GP8 accepts BPM above 360 in GPIF, but its GP3–5 readers play such
		// an opening at 120. Preserve both caller edits and explicit events.
		if song.binaryImport() && song.importedOpeningTempo > 360 &&
			song.InitialTempo.State == SourceValueKnown && song.InitialTempo.Value == song.importedOpeningTempo &&
			BPM(song.Tempo) == song.importedOpeningTempo {
			openingTempo = 120
			major := song.Version.Number[0]
			builder.addReport(fmt.Sprintf("gp8.normalize.gp%d-opening-tempo", major), "tempo-automations", ExportDispositionNormalized, ScoreLocation{}, fmt.Sprintf("Guitar Pro uses 120 BPM for an unedited GP%d opening above 360 BPM", major))
		}
		hidden := song.HideTempo
		if hidden && song.importedHiddenOpening {
			hidden = false
			builder.addReport("gp8.normalize.gp5-opening-visibility", "tempo-automations", ExportDispositionNormalized, ScoreLocation{}, "Guitar Pro displays the GP5.1 opening tempo regardless of its header flag")
		}
		tempos = append([]TempoAutomation{{Tempo: openingTempo, Hidden: hidden}}, tempos...)
	}

	automations := gpifAutomations{Automations: make([]gpifAutomation, 0, len(tempos))}
	openingTextUsed := false
	for _, tempo := range tempos {
		if tempo.Tempo <= 0 {
			continue
		}
		text := tempo.Text
		if !openingTextUsed && tempo.Bar == 0 && tempo.Position == 0 && song.TempoName != "" {
			text = song.TempoName
			openingTextUsed = true
		}
		automations.Automations = append(automations.Automations, gpifAutomation{
			Type:     "Tempo",
			Linear:   tempo.Linear,
			Value:    gpifAutomationValue{Text: strconv.FormatFloat(tempo.Tempo, 'f', -1, 64) + " 2"},
			Visible:  strconv.FormatBool(!tempo.Hidden),
			Text:     text,
			Bar:      tempo.Bar,
			Position: tempo.Position,
		})
	}
	return automations
}

func gp8ResolvedFieldTempo(song *Song) (float64, bool, error) {
	if song.InitialTempo.State == SourceValueKnown {
		exact, exactErr := NewBPM(float64(song.InitialTempo.Value))
		if song.Tempo > 0 {
			if exactErr != nil {
				return gp8LegacyTempo(song.Tempo, true)
			}
			legacy, legacyErr := exact.LegacyTempo()
			if legacyErr == nil && legacy == song.Tempo {
				if song.importedOpeningTempo > 0 && song.importedOpeningTempo != exact {
					for _, event := range song.TempoAutomations {
						if event.Bar == 0 && event.Position == 0 {
							return float64(exact), event.Tempo == float64(song.importedOpeningTempo), nil
						}
					}
				}
				return float64(exact), false, nil
			}
			for _, automation := range song.TempoAutomations {
				if automation.Bar != 0 || automation.Position != 0 {
					continue
				}
				automationBPM, automationErr := NewBPM(automation.Tempo)
				if automationErr == nil {
					automationLegacy, projectionErr := automationBPM.LegacyTempo()
					if projectionErr == nil && automationLegacy == song.Tempo && automation.Tempo != float64(exact) {
						return float64(exact), true, nil
					}
				}
				break
			}
			return float64(song.Tempo), true, nil
		}
		if exactErr != nil {
			return 0, false, fmt.Errorf("song has invalid initial tempo: %w", exactErr)
		}
		return float64(exact), false, nil
	}
	if song.Tempo > 0 {
		return float64(song.Tempo), false, nil
	}
	return 0, false, nil
}

func gp8LegacyTempo(tempo int16, conflict bool) (float64, bool, error) {
	return float64(tempo), conflict, nil
}

func (builder *gp8Builder) prepareTrack(trackIndex int) {
	track := &builder.song.Tracks[trackIndex]
	articulationIDs := make(map[int16]int)
	if track.PercussionTrack {
		elements := gp8PercussionElements(track, builder.options, builder.song.binaryImport())
		builder.percussionElements[trackIndex] = elements
		articulationIDs = gp8DrumArticulationIDs(elements)
	}
	builder.articulationIDs[trackIndex] = articulationIDs
}

func (builder *gp8Builder) buildTrack(trackIndex int) gpifTrack {
	track := &builder.song.Tracks[trackIndex]
	location := ScoreLocation{Track: trackIndex}
	if track.FretCount != 0 && track.FretCount != 24 {
		builder.addReport("gp8.omit.track-fret-count", "staff-ownership", ExportDispositionOmitted, location, "GP8 writer does not emit the authored fret count")
	}
	if track.Port != 0 && track.Port != 1 {
		builder.addReport("gp8.omit.track-port", "staff-ownership", ExportDispositionOmitted, location, "GP8 writer derives the connection port from the selected MIDI channel")
	}
	if track.TwelveStringedGuitarTrack {
		builder.addReport("gp8.omit.track-twelve-stringed", "staff-ownership", ExportDispositionOmitted, location, "GP8 writer does not emit the legacy twelve-string track flag")
	}
	if track.BanjoTrack {
		builder.addReport("gp8.omit.track-banjo", "staff-ownership", ExportDispositionOmitted, location, "GP8 writer does not emit the legacy banjo track flag")
	}
	if track.Mute && track.Solo {
		builder.addReport("gp8.normalize.playback-state", "score-core", ExportDispositionNormalized, location, "GP8 stores mute and solo as one exclusive playback state, so mute takes precedence")
	}
	if track.Rse.Humanize != 0 || track.Rse.AutoAccentuation != AccentuationNone || track.Rse.Equalizer.Gain != 0 || len(track.Rse.Equalizer.Knobs) != 0 || track.Rse.Instrument != (RseInstrument{}) {
		builder.addReport("gp8.omit.track-rse", "score-core", ExportDispositionOmitted, location, "GP8 writer does not emit the legacy track RSE record")
	}
	tuningOmitted := track.IndicateTuning
	unsupportedSettings := track.Settings
	if builder.song.Version.Number[0] == 5 && builder.style != nil {
		style := builder.style
		tuningOmitted = style.DisplayTuning == nil || *style.DisplayTuning != track.IndicateTuning
		unsupportedSettings.DiagramList = style.ChordDiagramsOnTop == nil || *style.ChordDiagramsOnTop != track.Settings.DiagramList
		unsupportedSettings.DiagramInScore = style.ChordDiagramsInScore == nil || *style.ChordDiagramsInScore != track.Settings.DiagramInScore
	}
	if tuningOmitted {
		builder.addReport("gp8.omit.track-indicate-tuning", "score-core", ExportDispositionOmitted, location, "GP8 cannot preserve this separate tuning-display preference")
	}
	unsupportedSettings.Tablature = false
	unsupportedSettings.Notation = false
	if unsupportedSettings != (TrackSettings{}) {
		builder.addReport("gp8.omit.track-display-settings", "score-core", ExportDispositionOmitted, location, "GP8 writer emits notation and tablature selection but not the remaining track display settings")
	}
	builder.reportStaffNotation(trackIndex)
	channel := defaultMidiChannel()
	if track.ChannelIndex >= 0 && track.ChannelIndex < len(builder.song.Channels) {
		channel = builder.song.Channels[track.ChannelIndex]
	} else if track.PercussionTrack {
		channel.Channel = DefaultPercussionChannel
		channel.EffectChannel = DefaultPercussionChannel
	}
	if channel.Chorus != 0 || channel.Reverb != 0 || channel.Phaser != 0 || channel.Tremolo != 0 {
		builder.addReport("gp8.omit.midi-effects", "score-core", ExportDispositionOmitted, location, "GP8 writer emits channel, program, bank, volume, and balance but not the legacy effect controllers")
	}
	if track.ChannelIndex == -1 {
		builder.addReport("gp8.normalize.channel-binding", "score-core", ExportDispositionNormalized, location, "GP8 output binds an unbound track to a default channel")
	}
	if channel.Channel/16 != channel.EffectChannel/16 {
		builder.addReport("gp8.normalize.effect-channel-port", "score-core", ExportDispositionNormalized, location, "GP8 stores one port for both primary and effect channels")
	}
	if len(track.Sounds) == 0 && builder.song.binaryImport() && builder.song.Version.Number[0] == 5 &&
		channel.Bank != 0 && channel.Bank == track.playback.channel.Bank {
		builder.addReport("gp8.normalize.gp5-midi-bank", "midi-bank", ExportDispositionNormalized, location, "Guitar Pro initializes an imported GP5 track at bank zero")
		channel.Bank = 0
	}
	if len(track.Sounds) > 0 && (track.Sounds[0].Program != channel.Instrument || track.Sounds[0].Bank != channel.Bank) {
		builder.addReport("gp8.normalize.sound-authority", "midi-bank", ExportDispositionNormalized, location, "the first explicit track sound is authoritative over the channel program and bank mirror")
	}

	if track.ShortName != nil && *track.ShortName == "" && track.Name != "" {
		builder.addReport("gp8.omit.short-name-consumer-empty", "score-core", ExportDispositionOmitted, location, "the pinned consumer replaces an authored empty short name with a derived full-name abbreviation")
	}

	red := (uint32(track.Color) >> 16) & 0xff
	green := (uint32(track.Color) >> 8) & 0xff
	blue := uint32(track.Color) & 0xff
	primaryChannel := int(channel.Channel % 16)
	layout := builder.nativeSystemLayout(track.SystemLayout, track.gp6Layout, location)
	if layout == nil && builder.song.SystemLayout != nil {
		layout = builder.nativeSystemLayout(builder.song.SystemLayout, builder.song.gp6Layout, location)
		builder.addReport("gp8.normalize.track-layout-inheritance", "score-core", ExportDispositionNormalized, location, "an unspecified track layout uses the score layout; GPIF stores the inherited counts explicitly because the pinned consumer does not inherit them")
	}
	if layout == nil && builder.song.binaryImport() {
		// A desktop import lays out only the opening part. Store the other
		// parts' own defaults so reopening cannot give them the score default.
		if trackIndex == 0 {
			layout = legacyPartLayout(track, builder.song.MeasureHeaders, builder.song.Version.Number[0])
		}
		if layout == nil {
			layout = &SystemLayout{DefaultBarsPerSystem: 3, BarsPerSystem: []int{}}
		}
	}
	builder.reportEmptySystemLayout(layout, location)
	defaultLayout, systemsLayout := gp8SystemLayout(layout)
	result := gpifTrack{
		SystemDefault: defaultLayout, SystemLayout: systemsLayout,
		ID:        strconv.Itoa(trackIndex),
		Name:      track.Name,
		ShortName: track.ShortName,
		Color:     fmt.Sprintf("%d %d %d", red, green, blue),
		Sounds: gpifSounds{Sounds: []gpifSound{{
			Name:    track.Name,
			Program: int(channel.Instrument),
			LSB:     int(channel.Bank & 0x7f),
			MSB:     int(channel.Bank >> 7),
			Channel: &primaryChannel,
		}}},
		RSE: &gpifTrackRSE{ChannelStrip: gpifChannelStrip{
			Parameters:  gp8ChannelStripParameters(channel),
			Automations: buildGP8ChannelStripAutomations(builder.song, trackIndex, channel),
		}},
		MidiConnection: gpifMidiConnection{
			Port:             int(channel.Channel) / 16,
			PrimaryChannel:   int(channel.Channel) % 16,
			SecondaryChannel: int(channel.EffectChannel) % 16,
		},
		PlaybackState:    "Default",
		AudioEngineState: "MIDI",
	}
	if len(track.Sounds) > 0 {
		result.Sounds.Sounds = make([]gpifSound, 0, len(track.Sounds))
		for _, sound := range track.Sounds {
			result.Sounds.Sounds = append(result.Sounds.Sounds, gpifSound{
				Name: sound.Name, Label: sound.Label, Path: sound.Path, Role: sound.Role,
				Program: int(sound.Program), LSB: int(sound.Bank & 0x7f), MSB: int(sound.Bank >> 7), Channel: &primaryChannel,
			})
		}
	}
	track.applyPlayback(&result, channel, builder.song.binaryImport(), builder.song.Version.Number[0] == 6)
	for _, automation := range track.SoundAutomations {
		sound := track.Sounds[automation.Sound]
		result.Automations.Automations = append(result.Automations.Automations, gpifAutomation{
			Type: "Sound", Value: gpifAutomationValue{Text: sound.Path + ";" + sound.Name + ";" + sound.Role, cdata: true},
			Linear: automation.Linear, Text: automation.Text, Visible: strconv.FormatBool(!automation.Hidden),
			Bar: automation.Bar, Position: automation.Position * barQuarterNotes(builder.song.MeasureHeaders[automation.Bar].TimeSignature),
		})
	}
	staves := gp8ExportStaves(track)
	if len(staves) > 0 {
		transpose := gp8Transpose(staves[0].DisplayTranspositionPitch)
		result.Transpose = &transpose
		for staffIndex := range staves {
			staffLocation := ScoreLocation{Track: trackIndex, Staff: staffIndex}
			if staves[staffIndex].TranspositionPitch != 0 {
				builder.addReport("gp8.omit.staff-sounding-transposition", "transposition", ExportDispositionOmitted, staffLocation, "GP8 GPIF has no staff sounding-transposition destination")
			}
			if staffIndex > 0 && staves[staffIndex].DisplayTranspositionPitch != staves[0].DisplayTranspositionPitch {
				builder.addReport("gp8.omit.staff-display-transposition", "transposition", ExportDispositionOmitted, staffLocation, "GP8 stores one display transposition for every staff in a track")
			}
			if track.PercussionTrack && staves[staffIndex].DisplayTranspositionPitch != 0 {
				builder.addReport("gp8.omit.percussion-display-transposition", "transposition", ExportDispositionOmitted, staffLocation, "GP8 consumers reset display transposition on percussion staves")
			}
		}
	}
	if len(staves) > 0 {
		for barIndex := range staves[0].Measures {
			for _, marker := range staves[0].Measures[barIndex].SustainPedals {
				if marker.Type == SustainPedalTypeHold {
					continue
				}
				reference := 1
				if marker.Type == SustainPedalTypeRelease {
					reference = 3
				}
				result.Automations.Automations = append(result.Automations.Automations, gpifAutomation{
					Type: "SustainPedal", Value: gpifAutomationValue{Text: fmt.Sprintf("0 %d", reference)},
					Visible: "true", Bar: barIndex, Position: marker.Position,
				})
			}
		}
	}
	lines := gp8ResolvedTrackLyrics(builder.song, trackIndex)
	if len(lines) == 0 && builder.song.binaryImport() {
		// Desktop binary imports mark even unused lyric lanes as dispatched.
		result.Lyrics = &gpifLyrics{Dispatched: true}
	}
	if len(lines) > 0 {
		result.Lyrics = &gpifLyrics{Dispatched: !slices.Equal(track.undispatchedLyrics, lines), Lines: make([]gpifLyricLine, 0, len(lines))}
		for _, line := range lines {
			result.Lyrics.Lines = append(result.Lyrics.Lines, gpifLyricLine(line))
		}
	}
	switch {
	case track.Mute:
		result.PlaybackState = "Mute"
	case track.Solo:
		result.PlaybackState = "Solo"
	}

	staves = gp8ExportStaves(track)
	percussionLineCount := 5
	if track.PercussionTrack && len(staves) > 0 && staves[0].StandardNotationLineCount > 0 {
		percussionLineCount = staves[0].StandardNotationLineCount
	}
	for staffIndex := range staves {
		if !track.PercussionTrack && staves[staffIndex].StandardNotationLineCount != 0 && staves[staffIndex].StandardNotationLineCount != 5 {
			builder.addReport("gp8.omit.staff-line-count", "staff-ownership", ExportDispositionOmitted, ScoreLocation{Track: trackIndex, Staff: staffIndex}, "GP8 writer emits custom staff line counts only for percussion tracks")
		}
		if track.PercussionTrack {
			lineCount := staves[staffIndex].StandardNotationLineCount
			if lineCount <= 0 {
				lineCount = 5
			}
			if lineCount != percussionLineCount {
				builder.addReport("gp8.normalize.percussion-line-count", "staff-ownership", ExportDispositionNormalized, ScoreLocation{Track: trackIndex, Staff: staffIndex}, "GP8 stores one notation line count for every percussion staff in a track")
			}
		}
		for stringIndex, guitarString := range staves[staffIndex].Strings {
			if guitarString.Number != int8(stringIndex+1) {
				builder.addReport("gp8.normalize.string-number", "staff-ownership", ExportDispositionNormalized, ScoreLocation{Track: trackIndex, Staff: staffIndex}, "GP8 derives string numbers from tuning order")
				break
			}
		}
	}
	result.Staves.Staff = make([]gpifStaff, len(staves))
	builder.chordIDs[trackIndex] = make([]map[*Chord]string, len(staves))
	for staffIndex := range staves {
		staff := &staves[staffIndex]
		buildGP8PartialCapo(&result.Staves.Staff[staffIndex], staff, builder.song.binaryImport() || staff.gp6ImplicitTuning)
		capo := int(staff.CapoFret)
		result.Staves.Staff[staffIndex].Properties = append(
			result.Staves.Staff[staffIndex].Properties,
			gpifStaffProperty{Name: "CapoFret", Fret: &capo},
		)
		if len(staff.Strings) != 0 {
			instrument := staff.tuningInstrument
			if instrument == "" && (builder.song.binaryImport() || builder.song.Version.Number[0] == 6) {
				if p := playbackProfile(result.Sounds.Sounds[0].Program, track.PercussionTrack); p != nil {
					instrument = p.tuning
				}
			}
			pitches := make([]string, 0, len(staff.Strings))
			for index := len(staff.Strings) - 1; index >= 0; index-- {
				pitches = append(pitches, strconv.Itoa(int(staff.Strings[index].Value)))
			}
			target := &result.Staves.Staff[staffIndex]
			tuning := gpifStaffProperty{Name: "Tuning", Instrument: instrument, Pitches: strings.Join(pitches, " "), Label: &staff.TuningName}
			if staff.tuningLabelHidden {
				tuning.LabelVisible = new(bool)
			}
			flat := staff.tuningFlat || (builder.song.binaryImport() && (track.PercussionTrack || legacyTuningFlat(tuning.Pitches)))
			if flat {
				tuning.Flat = &struct{}{}
			}
			target.Properties = append(target.Properties, tuning)
			if flat {
				target.Properties = append(target.Properties, gpifStaffProperty{Name: "TuningFlat", Enable: &struct{}{}})
			}
		}
		builder.chordIDs[trackIndex][staffIndex] = builder.buildStaffChords(track, staff, &result.Staves.Staff[staffIndex])
	}

	if track.PercussionTrack {
		result.NotationPatch = gp8NotationPatch(track.notationPatch, percussionLineCount, builder.percussionElements[trackIndex])
		result.InstrumentSet = &gpifInstrumentSet{
			Name:      "Drums",
			Type:      "drumKit",
			LineCount: percussionLineCount,
			Elements:  gpifElements{Elements: builder.percussionElements[trackIndex]},
		}
	} else {
		program := channel.Instrument
		if builder.song.Version.Number[0] == 6 && track.playback.instrument == "s-gtr6" && program == track.playback.channel.Instrument {
			program = 25
		}
		name, instrumentType := gp8PitchedInstrumentSet(program)
		result.InstrumentSet = &gpifInstrumentSet{
			Name:      name,
			Type:      instrumentType,
			LineCount: 5,
			Elements: gpifElements{Elements: []gpifElement{{
				Name: "Pitched",
				Type: "pitched",
				Articulations: gpifArticulations{Articulations: []gpifArticulation{{
					StaffLine:          0,
					Noteheads:          "noteheadBlack noteheadHalf noteheadWhole",
					TechniquePlacement: "outside",
				}}},
			}}},
		}
	}
	return result
}

func gp8PitchedInstrumentSet(program int32) (string, string) {
	name := "Acoustic Piano"
	switch program {
	case 2, 4, 5:
		name = "Electric Piano"
	case 6, 7:
		name = "Harpsichord"
	case 8, 113, 119:
		name = "Celesta"
	case 9, 10, 11, 14, 114:
		name = "Vibraphone"
	case 12, 13, 108, 112, 115, 116, 117, 118:
		name = "Xylophone"
	case 15, 104, 105, 107:
		name = "Banjo"
	case 16, 17, 18, 19, 20, 21, 23:
		name = "Electric Organ"
	case 22, 74, 76, 78, 121, 122, 123, 124, 125, 126:
		name = "Recorder"
	case 24:
		name = "Nylon Guitar"
	case 25, 120:
		name = "Steel Guitar"
	case 26, 27, 28, 29, 30, 31:
		name = "Electric Guitar"
	case 32, 35:
		name = "Acoustic Bass"
	case 33, 34, 36, 37:
		name = "Electric Bass"
	case 38, 39:
		name = "Synth Bass"
	case 40, 44, 45, 48, 49, 50, 51, 110:
		name = "Violin"
	case 41:
		name = "Viola"
	case 42:
		name = "Cello"
	case 43:
		name = "Contrabass"
	case 46:
		name = "Harp"
	case 47, 127:
		name = "Timpani"
	case 52, 53, 54:
		name = "Voice"
	case 55, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99:
		name = "Pad Synthesizer"
	case 56, 59, 61, 62, 63, 103:
		name = "Trumpet"
	case 57:
		name = "Trombone"
	case 58:
		name = "Tuba"
	case 60:
		name = "French Horn"
	case 64, 65, 66, 67:
		name = "Saxophone"
	case 68:
		name = "Oboe"
	case 69:
		name = "English Horn"
	case 70, 109:
		name = "Bassoon"
	case 71:
		name = "Clarinet"
	case 72:
		name = "Piccolo"
	case 73, 75, 77, 79, 111:
		name = "Flute"
	case 80, 81, 82, 83, 84, 85, 86, 87, 100, 101, 102:
		name = "Lead Synthesizer"
	case 106:
		name = "Ukulele"
	}
	parts := strings.Fields(name)
	parts[0] = strings.ToLower(parts[0][:1]) + parts[0][1:]
	return name, strings.Join(parts, "")
}

func gp8ChannelStripParameters(channel MidiChannel) string {
	values := []string{"0.5", "0.5", "0.5", "0.5", "0.5", "0.5", "0.5", "0.5", "0.5", "0", "0.5", "0.5", "0.5", "0.5", "0.5", "0.5"}
	values[11] = strconv.FormatFloat(float64(channel.Balance)/127, 'f', 6, 64)
	values[12] = strconv.FormatFloat(float64(channel.Volume)/127, 'f', 6, 64)
	return strings.Join(values, " ")
}

// Native Guitar Pro resolves each beat's chord ID in the owning staff.
// Assign IDs in encounter order so shared chords appear once per staff.
func (builder *gp8Builder) buildStaffChords(track *Track, staff *Staff, target *gpifStaff) map[*Chord]string {
	ids := make(map[*Chord]string)
	var items, names []gpifItem
	if staff.diagramLibrary != nil {
		target.Properties = append(target.Properties, gpifStaffProperty{Name: "DiagramWorkingSet", Items: staff.diagramLibrary})
	}
	for mi := range staff.Measures {
		for _, voice := range staff.Measures[mi].Voices {
			for bi := range voice.Beats {
				chord := voice.Beats[bi].Effect.Chord
				if chord == nil {
					continue
				}
				if _, exists := ids[chord]; exists {
					continue
				}
				id := strconv.Itoa(len(ids))
				ids[chord] = id
				chord = chord.gp5FingeringProjection()
				width := len(chord.Strings)
				if width == 0 {
					width = len(staff.Strings)
				}
				// GP5 can suppress the chord list for individual tracks. When
				// inline diagrams are off, the GPIF diagram flag controls only
				// that list. Keep explicit score and chord edits authoritative.
				if builder.song.Version.Number[0] == 5 && builder.style.ChordDiagramsOnTop == nil &&
					builder.style.ChordDiagramsInScore != nil && !*builder.style.ChordDiagramsInScore &&
					!track.Settings.DiagramList && chord.ShowDiagram == nil {
					local := *chord
					hidden := false
					local.ShowDiagram = &hidden
					chord = &local
				}
				item := gp8ChordItem(id, chord, width)
				if item.Diagram == nil {
					names = append(names, item)
				} else {
					items = append(items, item)
				}
			}
		}
	}
	// A DiagramCollection entry without a Diagram makes Guitar Pro reject the score.
	if len(names) > 0 {
		target.Properties = append(target.Properties, gpifStaffProperty{Name: "ChordCollection", Items: &gpifItems{Items: names}})
	}
	if len(items) > 0 {
		target.Properties = append(target.Properties, gpifStaffProperty{Name: "DiagramCollection", Items: &gpifItems{Items: items}})
	}
	return ids
}

// Fret zero is always an open string. Only positive frets are relative
// to the diagram base, so the first stopped fret must be above the base.
func gp8ChordBaseFret(chord *Chord) int {
	if chord.FirstFret == nil || *chord.FirstFret == 0 {
		return 0
	}
	base := int(*chord.FirstFret) - 1
	for _, f := range chord.Strings {
		if f > 0 {
			base = min(base, int(f)-1)
		}
	}
	return base
}

func gp8DiagramFret(fret int8, base int) int {
	if fret == 0 {
		return 0
	}
	return int(fret) - base
}

func gp8ChordItem(id string, chord *Chord, stringCount int) gpifItem {
	// A name-only GPIF item has no diagram. Creating one would add muted
	// strings and a first fret that the author never selected.
	if len(chord.Strings) == 0 && chord.Length == 0 && chord.FirstFret == nil && len(chord.Barres) == 0 && chord.Fingerings == nil &&
		chord.ShowName != nil && *chord.ShowName && chord.ShowDiagram != nil && !*chord.ShowDiagram && chord.ShowFingering != nil && !*chord.ShowFingering {
		return gpifItem{ID: id, Name: chord.Name, Chord: chord.nativeDefinition()}
	}
	baseFret := gp8ChordBaseFret(chord)
	diagram := &gpifDiagram{StringCount: stringCount, FretCount: 5, BaseFret: baseFret}
	for _, property := range []struct {
		name  string
		value *bool
	}{{"ShowName", chord.ShowName}, {"ShowDiagram", chord.ShowDiagram}, {"ShowFingering", chord.ShowFingering}} {
		if property.value != nil {
			diagram.Properties = append(diagram.Properties, gpifDiagramProperty{Name: property.name, Type: "bool", Value: strconv.FormatBool(*property.value)})
		}
	}

	for index, fret := range chord.Strings {
		if fret >= 0 {
			diagram.FretCount = max(diagram.FretCount, int(fret)-baseFret)
			diagram.Frets = append(diagram.Frets, gpifDiagramFret{
				String: stringCount - index - 1,
				Fret:   gp8DiagramFret(fret, baseFret),
			})
		}
	}
	positions := gp8ChordPositions(chord, baseFret)
	if len(positions) != 0 || chord.Fingerings != nil {
		diagram.Fingering = &gpifDiagramFingering{Positions: positions}
	}
	return gpifItem{ID: id, Name: chord.Name, Diagram: diagram, Chord: chord.nativeDefinition()}
}

// Consumers infer barre order from the first position of each finger/fret
// group. Reorder the barre contacts and leave the other positions in place.
func orderBarrePositions(chord *Chord, positions []gpifDiagramPosition) {
	rank := func(p gpifDiagramPosition) int {
		stringNumber := len(chord.Strings) - *p.String
		for i, b := range chord.Barres {
			if int(b.Start) <= stringNumber && stringNumber <= int(b.End) && b.Fret == chord.Strings[stringNumber-1] {
				return i
			}
		}
		return len(chord.Barres)
	}
	var slots []int
	var contacts []gpifDiagramPosition
	for i, p := range positions {
		if rank(p) < len(chord.Barres) {
			slots = append(slots, i)
			contacts = append(contacts, p)
		}
	}
	slices.SortStableFunc(contacts, func(a, b gpifDiagramPosition) int { return cmp.Compare(rank(a), rank(b)) })
	for i, slot := range slots {
		positions[slot] = contacts[i]
	}
}

func gp8ChordPositions(chord *Chord, baseFret int) []gpifDiagramPosition {
	if chord.usesGP3FretDots() {
		return nil
	}
	if chord.Fingerings != nil {
		if validateGP8FingerPositions(chord) != nil || validateGP8FingerRanges(chord, false) != nil {
			return nil
		}
		positions := make([]gpifDiagramPosition, 0, len(chord.Fingerings))
		for index, finger := range chord.Fingerings {
			if finger == FingeringUnknown {
				continue
			}
			wireString := len(chord.Strings) - index - 1
			wireFret := int64(gp8DiagramFret(chord.Strings[index], baseFret))
			if finger == FingeringOpen && chord.Strings[index] < 0 {
				wireFret = math.MaxUint32
			}
			positions = append(positions, gpifDiagramPosition{
				Fret:   wireFret,
				Finger: gp8ChordFingerToken(finger),
				String: &wireString,
			})
		}
		if len(chord.Barres) > 1 {
			orderBarrePositions(chord, positions)
		}
		return positions
	}
	if validateGP8ChordDiagram(chord) != nil {
		if validateChordDiagramStructure(chord) != nil {
			return nil
		}
		// GP3 can specify a wider barre than the strings fretted by it.
		// Only use positions that actually sound at the requested fret.
		// Preflight still reports the original range and strict mode rejects it.
		projected := *chord
		projected.Barres = slices.Clone(chord.Barres)
		for i := range projected.Barres {
			b := &projected.Barres[i]
			for b.Start < b.End && chord.Strings[b.Start-1] != b.Fret {
				b.Start++
			}
			for b.Start < b.End && chord.Strings[b.End-1] != b.Fret {
				b.End--
			}
		}
		if validateGP8ChordDiagram(&projected) != nil {
			return nil
		}
		chord = &projected
	}
	fingers := [...]Fingering{FingeringIndex, FingeringMiddle, FingeringAnnular, FingeringLittle, FingeringThumb}
	positions := make([]gpifDiagramPosition, 0, len(chord.Barres)*2)
	for barreIndex, barre := range chord.Barres {
		finger := fingers[barreIndex]
		for _, publicPosition := range []int8{barre.Start, barre.End} {
			index := int(publicPosition) - 1
			wireString := len(chord.Strings) - index - 1
			positions = append(positions, gpifDiagramPosition{
				Fret:   int64(barre.Fret) - int64(baseFret),
				Finger: gp8ChordFingerToken(finger),
				String: &wireString,
			})
		}
	}
	return positions
}

func gp8ChordFingerToken(finger Fingering) string {
	switch finger {
	case FingeringOpen:
		return "None"
	case FingeringThumb:
		return "Thumb"
	case FingeringIndex:
		return "Index"
	case FingeringMiddle:
		return "Middle"
	case FingeringAnnular:
		return "Ring"
	case FingeringLittle:
		return "Pinky"
	default:
		return ""
	}
}

func (builder *gp8Builder) buildScoreGraph() error {
	legacyLyrics := legacyBeatLyrics(builder.song)
	lastWhammy := map[[3]int]int8{}
	for measureIndex := range builder.song.MeasureHeaders {
		header := &builder.song.MeasureHeaders[measureIndex]
		builder.spellingKey = header.KeySignature
		headerLocation := ScoreLocation{Measure: measureIndex}
		builder.reportFermataConsumerLimits(header, headerLocation)
		if header.DoubleBar && measureIndex == len(builder.song.MeasureHeaders)-1 {
			builder.addReport("gp8.omit.double-bar-consumer-terminal", "score-core", ExportDispositionOmitted, headerLocation, "GPIF retains the authored final DoubleBar flag, but pinned AlphaTab clears it and resolves the terminal line to LightHeavy")
		}
		if header.Marker != nil && header.Marker.sectionTitleConflict() {
			builder.addReport("gp8.normalize.section-title", "score-core", ExportDispositionNormalized, headerLocation, "the edited legacy marker title overrides the conflicting section text and preserves its letter")
		}
		if header.Marker != nil && header.Marker.Color != 0 {
			builder.addReport("gp8.omit.marker-color", "score-core", ExportDispositionOmitted, headerLocation, "GP8 writer emits section text but not marker color")
		}
		if header.Tempo != 0 {
			builder.addReport("gp8.omit.measure-tempo", "tempo-automations", ExportDispositionOmitted, headerLocation, "GP8 writer does not emit the legacy measure-header tempo field")
		}
		var binaryRules *BeamingRules
		if builder.song.binaryImport() && builder.song.Version.Number[0] == 5 && header.BeamingRules == nil {
			binaryRules = gp5BeamGroups(header.TimeSignature)
		}
		if binaryRules == nil && header.TimeSignature.Beams != defaultTimeSignature().Beams {
			builder.addReport("gp8.omit.time-signature-beams", "rhythm", ExportDispositionOmitted, headerLocation, "GP8 writer preserves custom BeamingRules but not the binary TimeSignature.Beams compatibility array")
		}
		barIDs := make([]string, 0, len(builder.song.Tracks))
		for trackIndex := range builder.song.Tracks {
			track := &builder.song.Tracks[trackIndex]
			staves := gp8ExportStaves(track)
			for staffIndex := range staves {
				staff := &staves[staffIndex]
				location := ScoreLocation{Track: trackIndex, Staff: staffIndex, Measure: measureIndex}
				barID := strconv.Itoa(len(builder.doc.Bars.Bars))
				barIDs = append(barIDs, barID)
				measure := &staff.Measures[measureIndex]
				if measure.LineBreak != LineBreakNone {
					builder.addReport("gp8.omit.measure-line-break", "score-core", ExportDispositionOmitted, location, "GP8 writer does not emit measure line-break preferences")
				}
				if measure.HasDoubleBar != header.DoubleBar {
					builder.addReport("gp8.normalize.measure-double-bar-authority", "score-core", ExportDispositionNormalized, location, "GP8 writer uses the master-bar double-bar value instead of the compatibility measure value")
				}
				effectiveKey := transposeKeySignature(header.KeySignature, staff.DisplayTranspositionPitch)
				if measure.KeySignature != (KeySignature{}) && measure.KeySignature != effectiveKey {
					builder.addReport("gp8.normalize.measure-key-authority", "score-core", ExportDispositionNormalized, location, "GP8 writer uses the master-bar key instead of the compatibility measure value")
				}
				if measure.TimeSignature != (TimeSignature{}) && measure.TimeSignature != header.TimeSignature {
					builder.addReport("gp8.normalize.measure-time-authority", "rhythm", ExportDispositionNormalized, location, "GP8 writer uses the master-bar time signature instead of the compatibility measure value")
				}
				voiceIDs := make([]string, 0, 4)
				for voiceIndex := range measure.Voices {
					voice := &measure.Voices[voiceIndex]
					if builder.song.binaryImport() && builder.song.Version.Number[0] == 5 && !track.PercussionTrack {
						voiceLocation := location
						voiceLocation.Voice = voiceIndex
						voice = builder.gp5RingingUnisons(voice, staff.Strings, voiceLocation)
					}
					var rests []Duration
					if builder.song.binaryImport() && (measureIndex != 0 || !builder.song.Anacrusis) {
						rests = track.legacyVoiceRests(header, measure, voiceIndex)
					}
					if voice.Direction != VoiceDirectionNone {
						voiceLocation := location
						voiceLocation.Voice = voiceIndex
						builder.addReport("gp8.omit.voice-direction", "score-core", ExportDispositionOmitted, voiceLocation, "GP8 writer does not emit the voice beam direction")
					}
					if len(voice.Beats) == 0 && len(rests) == 0 {
						voiceIDs = append(voiceIDs, "-1")
						continue
					}
					voiceID := strconv.Itoa(len(builder.doc.Voices.Voices))
					voiceIDs = append(voiceIDs, voiceID)
					beatIDs := make([]string, 0, len(voice.Beats))
					for beatIndex := range voice.Beats {
						location := ScoreLocation{Track: trackIndex, Staff: staffIndex, Measure: measureIndex, Voice: voiceIndex, Beat: beatIndex}
						builder.spellingStaff, builder.spellingMeasure, builder.spellingBeat = staff, measure, &voice.Beats[beatIndex]
						builder.recordHammerBeats(staff, location, &voice.Beats[beatIndex])
						if builder.song.binaryImport() {
							key := [3]int{trackIndex, staffIndex, voiceIndex}
							builder.whammyStart = lastWhammy[key]
							delete(lastWhammy, key)
							if w := voice.Beats[beatIndex].Effect.TremoloBar; w != nil && len(w.Points) != 0 {
								lastWhammy[key] = w.Points[len(w.Points)-1].Value
							}
						}
						builder.reportBeatConversion(&voice.Beats[beatIndex], location)
						graceIDs, err := builder.addGraceBeats(trackIndex, staff.Strings, &voice.Beats[beatIndex])
						if err != nil {
							return fmt.Errorf("track %d staff %d measure %d voice %d beat %d grace notes: %w", trackIndex, staffIndex, measureIndex, voiceIndex, beatIndex, err)
						}
						builder.reportLegatoConsumerLimit(staff, location, len(graceIDs) > 0)
						beatIDs = append(beatIDs, graceIDs...)
						beatID, err := builder.addBeat(trackIndex, staffIndex, staff.Strings, &voice.Beats[beatIndex])
						if err != nil {
							return fmt.Errorf("track %d staff %d measure %d voice %d beat %d: %w", trackIndex, staffIndex, measureIndex, voiceIndex, beatIndex, err)
						}
						if lyrics := legacyLyrics[&measure.Voices[voiceIndex].Beats[beatIndex]]; lyrics != nil {
							beats := builder.doc.Beats.Beats
							beats[len(beats)-1].Lyrics = lyrics
						}
						beatIDs = append(beatIDs, beatID)
					}
					restDynamic := Forte - VelocityIncrement
					if len(rests) > 0 && len(voice.Beats) > 0 {
						last := &voice.Beats[len(voice.Beats)-1]
						if last.Status != BeatStatusEmpty && last.Dynamics > 0 {
							restDynamic = last.Dynamics
						}
					}
					for _, rest := range rests {
						id, err := builder.addBeat(trackIndex, staffIndex, staff.Strings, &Beat{Status: BeatStatusRest, Duration: rest, Dynamics: restDynamic})
						if err != nil {
							return fmt.Errorf("completing legacy bar %d: %w", measureIndex, err)
						}
						beatIDs = append(beatIDs, id)
					}
					builder.doc.Voices.Voices = append(builder.doc.Voices.Voices, gpifVoice{ID: voiceID, Beats: strings.Join(beatIDs, " ")})
				}
				for len(voiceIDs) < 4 {
					voiceIDs = append(voiceIDs, "-1")
				}
				builder.doc.Bars.Bars = append(builder.doc.Bars.Bars, gpifBar{
					XProperties: gp8BarLayout(measure),
					ID:          barID, Voices: strings.Join(voiceIDs, " "), Clef: gp8BarClef(builder.song, trackIndex, measure), Ottavia: gp8Octave(measure.ClefOctave), SimileMark: gp8SimileMark(measure.SimileMark),
				})
			}
		}
		master := gp8MasterBar(header, strings.Join(barIDs, " "))
		if binaryRules != nil {
			master.XProperties = gp8DisplayScale(gp8BeamingRules(binaryRules, len(header.TimeSignature.Beams)), gpifMasterScaleID, header.DisplayScale)
		}
		if builder.song.binaryImport() {
			master.Key.TransposeAs = "Sharps"
			if master.Key.AccidentalCount < 0 {
				master.Key.TransposeAs = "Flats"
			}
		}
		builder.doc.MasterBars.MasterBars = append(builder.doc.MasterBars.MasterBars, master)
	}
	return nil
}

func (builder *gp8Builder) addReport(code, feature string, disposition ExportDisposition, location ScoreLocation, reason string) {
	if builder.report == nil {
		return
	}
	builder.report.Entries = append(builder.report.Entries, ExportReportEntry{
		Code: code, Feature: feature, Disposition: disposition, Location: location, Reason: reason,
	})
}

func (builder *gp8Builder) reportBeatConversion(beat *Beat, location ScoreLocation) {
	if tremolo, conflict := beat.resolvedTremoloPicking(); tremolo != nil {
		if conflict {
			reason := "the final legacy note-local tremolo-picking effect takes precedence over earlier conflicting notes"
			if beat.Effect.TremoloPicking != nil {
				reason = "the beat-wide tremolo-picking effect takes precedence over conflicting legacy note-local effects"
			}
			builder.addReport("gp8.normalize.tremolo-picking-authority", "tremolo-picking", ExportDispositionNormalized, location, reason)
		}
		if _, supported := gp8TremoloPickingValue(tremolo); !supported {
			builder.addReport("gp8.omit.tremolo-picking-rate", "tremolo-picking", ExportDispositionOmitted, location, "GP8 supports only plain eighth-, sixteenth-, and thirty-second-note tremolo-picking subdivisions")
		}
		if tremolo.Style != TremoloPickingStyleDefault {
			builder.addReport("gp8.omit.tremolo-picking-style", "tremolo-picking", ExportDispositionOmitted, location, "GP8 does not represent the authored tremolo-picking notation style")
		}
	}
	if beat.Duration.Dotted && beat.Duration.DoubleDotted {
		builder.addReport("gp8.normalize.duration-dot-flags", "rhythm", ExportDispositionNormalized, location, "GP8 emits the double-dot value when both legacy dot flags are set")
	}
	if beat.Duration.TupletEnters == 0 && beat.Duration.TupletTimes == 0 {
		builder.addReport("gp8.normalize.tuplet-default", "rhythm", ExportDispositionNormalized, location, "GP8 emits a missing tuplet as the canonical 1:1 legacy ratio")
	}
	builder.reportLegacyBeatDisplay(beat.Display, location)
	if beat.Status == BeatStatusEmpty {
		builder.addReport("gp8.normalize.empty-beat", "note-and-beat-semantics", ExportDispositionNormalized, location, "GP8 writer emits an explicit empty beat as a rest")
	}
	dynamic := gp8ConvertBeatDynamic(beat)
	if dynamic.authoredNormalized {
		builder.addReport("gp8.normalize.beat-dynamic", "note-and-beat-semantics", ExportDispositionNormalized, location, "GPIF stores the authored beat dynamic as one of eight canonical markings")
	}
	if dynamic.noteVelocitiesNormalized {
		builder.addReport("gp8.normalize.note-velocity", "note-and-beat-semantics", ExportDispositionNormalized, location, "GPIF stores one quantized dynamic for all notes in a beat")
	}
	builder.reportWah(beat, location)
	builder.reportMixTable(beat.Effect.MixTableChange, location)
	if chord := beat.Effect.Chord; chord != nil {
		if projected := chord.gp5FingeringProjection(); projected != chord {
			chord = projected
			builder.addReport("gp8.normalize.gp5-auto-fingering", "chord-diagram", ExportDispositionNormalized, location, "Guitar Pro supplies fingering positions for this GP5 shape with inactive finger bytes")
		}
		builder.reportChordConsumerLimit(chord, location)
		if chord.usesGP3FretDots() {
			builder.addReport("gp8.omit.gp3-chord-barres", "chord-diagram", ExportDispositionOmitted, location, "Guitar Pro displays GP3 diagrams as fret dots without finger assignments. Set Chord.ShowFingering to true to project barre positions")
		} else if err := validateGP8ChordDiagram(chord); err != nil {
			builder.addReport("gp8.omit.chord-diagram-conflict", "note-and-beat-semantics", ExportDispositionOmitted, location, err.Error())
		}
		if len(chord.Omissions) != 0 {
			builder.addReport("gp8.omit.chord-omissions", "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer does not emit legacy chord interval-omission flags")
		}
		if chord.Root != nil || chord.Bass != nil || chord.Kind != nil || chord.Extension != nil || chord.Fifth != nil || chord.Ninth != nil || chord.Eleventh != nil || chord.Tonality != nil || chord.Add != nil || chord.Sharp != nil || chord.NewFormat != nil || chord.Show != nil {
			builder.addReport("gp8.omit.chord-legacy-details", "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer emits the diagram but not the authored legacy chord spelling, quality, alteration, format, or display fields")
		}
		if chord.FirstFret != nil && int(*chord.FirstFret) != gp8ChordBaseFret(chord)+1 {
			builder.addReport("gp8.normalize.chord-first-fret", "note-and-beat-semantics", ExportDispositionNormalized, location, fmt.Sprintf("GPIF uses first fret %d to include every stopped string", gp8ChordBaseFret(chord)+1))
		}
		if chord.Length != 0 && len(chord.Strings) != 0 && int(chord.Length) != len(chord.Strings) {
			builder.addReport("gp8.normalize.chord-length", "note-and-beat-semantics", ExportDispositionNormalized, location, "GPIF derives chord diagram length from the number of string states")
		}
	}
	if _, conflict, unspecified := beat.Effect.resolvedRasgueado(); conflict {
		builder.addReport("gp8.normalize.rasgueado-authority", "rasgueado", ExportDispositionNormalized, location, "the named rasgueado pattern takes precedence after incompatible edits to both named and legacy views")
	} else if unspecified {
		builder.addReport("gp8.normalize.rasgueado-unspecified", "rasgueado", ExportDispositionNormalized, location, "the unspecified legacy rasgueado boolean uses the pinned binary consumer default Ii finger pattern")
	}
	builder.reportBeatTechniques(beat, location)
	if _, conflict := beat.Effect.resolvedVibrato(); conflict {
		builder.addReport("gp8.normalize.beat-vibrato-authority", "beat-vibrato", ExportDispositionNormalized, location, "the typed beat vibrato takes precedence after incompatible edits to both typed and legacy views")
	}
	if _, conflict := beat.Effect.resolvedFade(); conflict {
		builder.addReport("gp8.normalize.fade-authority", "fade-other", ExportDispositionNormalized, location, "the typed beat fade takes precedence after incompatible edits to both typed and legacy views")
	}
	stroke := beat.Effect.Stroke.resolved()
	if stroke.conflict {
		builder.addReport("gp8.normalize.stroke-duration-authority", "brush", ExportDispositionNormalized, location, "the edited compatibility duration takes precedence over conflicting exact brush timing")
	}
	if stroke.targetLimited {
		builder.addReport("gp8.omit.stroke-exact-duration", "brush", ExportDispositionOmitted, location, "GP8 stores brush timing as an integer within 0..2147483647 ticks")
	}
	if whammy := beat.Effect.TremoloBar; whammy != nil {
		for _, point := range whammy.Points {
			if bendPointOffsetAuthorityConflict(point) {
				builder.addReport("gp8.normalize.whammy-offset-authority", "note-and-beat-semantics", ExportDispositionNormalized, location, "an edited imported Position takes precedence over its conflicting ExactOffset")
				break
			}
		}
		conversion := builder.convertWhammy(beat)
		if conversion.inactiveGP3 {
			builder.addReport("gp8.omit.gp3-tremolo-bar", "note-and-beat-semantics", ExportDispositionOmitted, location, "Guitar Pro ignores an unchanged GP3 tremolo-bar depth")
		}
		builder.reportCurveConversion(whammy, conversion.omitted, conversion.normalized, location, curveReportSpec{
			omittedCode: "gp8.omit.whammy-curve", normalizedCode: "gp8.normalize.whammy-curve",
			summaryCode: "gp8.omit.whammy-summary", vibratoCode: "gp8.omit.whammy-point-vibrato", name: "whammy",
		})
	}
	for noteIndex := range beat.Notes {
		noteLocation := location
		noteLocation.Note = noteIndex
		builder.reportNoteConversion(&beat.Notes[noteIndex], noteLocation)
	}
}

func (builder *gp8Builder) reportUnassignedNotehead(note *Note, location ScoreLocation) {
	if !unmappedDrumInput(note.Value) || note.isUnassignedDrum() || builder.options.PercussionNoteheads[note.Value] == GP8PercussionNoteheadDefault {
		return
	}
	if _, ok := gp8PercussionArticulationIndex(&builder.song.Tracks[location.Track], note); !ok {
		builder.addReport("gp8.omit.unassigned-notehead", "percussion-articulations", ExportDispositionOmitted, location,
			fmt.Sprintf("percussion input %d has no articulation on which to set a notehead", note.Value))
	}
}

func (builder *gp8Builder) reportNoteConversion(note *Note, location ScoreLocation) {
	if len(builder.options.PercussionNoteheads) != 0 && builder.song.Tracks[location.Track].PercussionTrack {
		builder.reportUnassignedNotehead(note, location)
		for i := range note.Effect.Graces {
			grace := gp8PercussionGraceNote(note, &note.Effect.Graces[i])
			builder.reportUnassignedNotehead(&grace, location)
		}
	}
	if note.AccidentalMode != NoteAccidentalDefault && builder.spellingStaff != nil {
		if reason := accidentalContextLimit(builder.spellingStaff, note); reason != "" {
			builder.addReport("gp8.omit.note-accidental-context", "note-and-beat-semantics", ExportDispositionOmitted, location, reason)
		}
	}
	if note.SwapAccidentals {
		builder.addReport("gp8.omit.swap-accidentals", "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer does not emit the legacy accidental-swap preference")
	}
	if note.Effect.LetRing && note.legacyDrumLetRing {
		builder.addReport("gp8.omit.legacy-drum-let-ring", "percussion", ExportDispositionOmitted, location, "Guitar Pro ignores the GP4/5 let-ring flag on drum hits")
	}
	if note.hasLegacyDuration() {
		builder.addReport("gp8.normalize.legacy-note-duration", "note-and-beat-semantics", ExportDispositionNormalized, location, "Guitar Pro ignores the original GP5 duration ratio on import and plays the full note")
	}
	if duration := note.playbackDuration(); duration == 0 || (duration != 1 && note.gp8LetRing()) {
		reason := "GP8 let ring takes precedence over custom playback duration"
		if duration == 0 {
			reason = "GP8 note playback duration requires a positive ratio"
		}
		builder.addReport("gp8.omit.note-duration-percent", "note-and-beat-semantics", ExportDispositionOmitted, location, reason)
	}
	if _, conflict := gp8ResolveNoteAccent(note.Effect); conflict {
		builder.addReport("gp8.normalize.note-accent-authority", "note-and-beat-semantics", ExportDispositionNormalized, location, "the typed note accent takes precedence over conflicting legacy accent booleans")
	}
	if note.Effect.HasLeftHandFinger && note.Effect.LeftHandFinger == FingeringOpen {
		builder.addReport("gp8.omit.left-hand-fingering", "note-and-beat-semantics", ExportDispositionOmitted, location, "GPIF has no note-fingering spelling for an authored open/no-finger value")
	}
	if note.Effect.HasRightHandFinger && note.Effect.RightHandFinger == FingeringOpen {
		builder.addReport("gp8.omit.right-hand-fingering", "note-and-beat-semantics", ExportDispositionOmitted, location, "GPIF has no note-fingering spelling for an authored open/no-finger value")
	}
	if bend := note.Effect.Bend; bend != nil {
		conversion := builder.convertBend(note)
		builder.reportCurveConversion(bend, conversion.omitted, conversion.normalized, location, curveReportSpec{
			omittedCode: "gp8.omit.bend-curve", normalizedCode: "gp8.normalize.bend-curve",
			summaryCode: "gp8.omit.bend-summary", vibratoCode: "gp8.omit.bend-point-vibrato", name: "bend",
		})
		for _, point := range bend.Points {
			if bendPointOffsetAuthorityConflict(point) {
				builder.addReport("gp8.normalize.bend-offset-authority", "note-and-beat-semantics", ExportDispositionNormalized, location, "an edited imported Position takes precedence over its conflicting ExactOffset")
				break
			}
		}
	}
	if note.inactiveGP6Trill() {
		builder.addReport("gp8.omit.gp6-trill-target", "note-and-beat-semantics", ExportDispositionOmitted, location, "Guitar Pro retains the GP6 trill period without activating the trill target")
	}
	if trill := note.Effect.Trill; trill != nil && nativeTrillTicks(trill.Duration) <= 0 {
		builder.addReport("gp8.normalize.trill-duration", "note-and-beat-semantics", ExportDispositionNormalized, location, "GP8 export uses a sixteenth note for this unsupported trill duration")
	}
	if note.hasInactiveHarmonic() {
		builder.addReport("gp8.omit.legacy-harmonic", "harmonics", ExportDispositionOmitted, location, "Guitar Pro imports this legacy harmonic as an ordinary stopped note")
	} else if harmonic := note.Effect.Harmonic; harmonic != nil {
		if harmonic.Pitch != nil || harmonic.Octave != nil {
			builder.addReport("gp8.omit.harmonic-pitch", "harmonics", ExportDispositionOmitted, location, "GP8 writer emits harmonic kind and fret but not pitch or octave fields")
		}
		if harmonic.Fret != nil && harmonic.FretFloat != nil && int8(*harmonic.FretFloat) != *harmonic.Fret {
			builder.addReport("gp8.normalize.harmonic-fret-authority", "harmonics", ExportDispositionNormalized, location, "the exact harmonic fret takes precedence over its conflicting legacy integer view")
		}
	}
	graceDurationChanged := false
	graceFretChanged := false
	graceRawFretOmitted := false
	graceVelocityChanged := false
	graceBendOmitted := false
	for _, grace := range note.Effect.Graces {
		if grace.AccidentalMode != NoteAccidentalDefault && builder.spellingStaff != nil {
			pitched := grace.pitchedNote(note.String)
			if reason := accidentalContextLimit(builder.spellingStaff, &pitched); reason != "" {
				builder.addReport("gp8.omit.note-accidental-context", "note-and-beat-semantics", ExportDispositionOmitted, location, "grace: "+reason)
			}
		}
		if grace.gp8Duration() != uint16(grace.Duration) {
			graceDurationChanged = true
		}
		if grace.ExactFret != nil && int64(*grace.ExactFret) != int64(grace.Fret) {
			graceFretChanged = true
		}
		if grace.RawFret != nil {
			graceRawFretOmitted = true
		}
		velocity := grace.Velocity
		if velocity == 0 {
			velocity = DefaultVelocity
		}
		if grace.Velocity == 0 || gpifDynamicToVelocity(gp8VelocityToDynamic(velocity)) != velocity {
			graceVelocityChanged = true
		}
		if grace.Transition == GraceEffectTransitionBend {
			graceBendOmitted = true
		}
	}
	if graceDurationChanged {
		builder.addReport("gp8.normalize.grace-duration", "grace-relationships", ExportDispositionNormalized, location, "GP8 uses a thirty-second note for an original GP3–5 grace or an unsupported duration")
	}
	if graceFretChanged {
		builder.addReport("gp8.normalize.grace-fret-authority", "grace-relationships", ExportDispositionNormalized, location, "ExactFret is authoritative when it conflicts with the legacy grace Fret")
	}
	if graceRawFretOmitted {
		builder.addReport("gp8.omit.grace-raw-fret", "grace-relationships", ExportDispositionOmitted, location, "GP8 does not preserve the source-format raw grace fret byte")
	}
	if graceVelocityChanged {
		builder.addReport("gp8.normalize.grace-velocity", "grace-relationships", ExportDispositionNormalized, location, "GPIF stores grace velocity as one canonical dynamic")
	}
	if graceBendOmitted {
		builder.addReport("gp8.omit.grace-bend-transition", "grace-relationships", ExportDispositionOmitted, location, "GP8 writer does not emit a bend transition from a grace note")
	}
}

type curveReportSpec struct {
	omittedCode    string
	normalizedCode string
	summaryCode    string
	vibratoCode    string
	name           string
}

func (builder *gp8Builder) reportCurveConversion(effect *BendEffect, omitted, normalized bool, location ScoreLocation, spec curveReportSpec) {
	if omitted {
		builder.addReport(spec.omittedCode, "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer supports "+spec.name+" curves with two through four non-collinear points")
	}
	if normalized {
		reason := "GPIF uses shared middle values and implicit holds for the " + spec.name + " curve"
		if len(effect.Points) > 4 {
			reason = "GP8 reduces the authored " + spec.name + " to a single gesture and may lose intermediate changes"
		}
		builder.addReport(spec.normalizedCode, "note-and-beat-semantics", ExportDispositionNormalized, location, reason)
	}
	if effect.Kind != BendTypeNone || effect.Value != 0 {
		builder.addReport(spec.summaryCode, "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer derives the "+spec.name+" from points and omits the summary fields")
	}
	for _, point := range effect.Points {
		if point.Vibrato {
			builder.addReport(spec.vibratoCode, "note-and-beat-semantics", ExportDispositionOmitted, location, "GP8 writer does not emit "+spec.name+"-point vibrato")
			break
		}
	}
}
