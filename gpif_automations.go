// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

func gpifAuditMasterAutomations(automations []gpifAutomation, context *parseContext) {
	for index, automation := range automations {
		switch automation.Type {
		case "Tempo":
			if strings.TrimSpace(automation.Value.Text) == "" {
				context.add(gpifTempoAutomationInvalidSource, ParseDiagnostic{
					SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Value", index),
					Feature:    "tempo",
					Reason:     "tempo automation value is missing",
				})
			}
		case "SyncPoint":
			gpifAuditSyncPointAutomation(automation, index, context)
		default:
			context.add(diagnosticSource("GPIF.MasterTrack.Automation.Type.Unknown", "score-core", ParseDiagnosticUnknownSyntax), ParseDiagnostic{
				SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Type", index),
				ObjectID:   automation.Type,
				Reason:     fmt.Sprintf("master-track automation type %q is not recognized", automation.Type),
			})
		}
	}
}

func gpifAuditSyncPointAutomation(automation gpifAutomation, index int, context *parseContext) {
	path := fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]", index)
	invalid := func(reason string) {
		context.add(diagnosticSource("GPIF.MasterTrack.Automation.SyncPoint.Value.Invalid", "score-core", ParseDiagnosticInvalidData), ParseDiagnostic{
			SourcePath: path + "/Value",
			Reason:     reason,
		})
	}
	frameOffsetText := strings.TrimSpace(automation.Value.FrameOffset)
	if frameOffsetText == "" {
		frameOffsetText = strings.TrimSpace(automation.Value.Text)
	}
	frameOffset, err := strconv.ParseInt(frameOffsetText, 10, 64)
	if err != nil || frameOffset < 0 {
		invalid(fmt.Sprintf("sync-point frame offset %q must be a non-negative integer", frameOffsetText))
		return
	}
	if _, err := NewBarPositionFromFloat64(automation.Position); err != nil {
		invalid(fmt.Sprintf("sync-point position %v must be finite and within 0..1", automation.Position))
		return
	}
	bar := automation.Bar
	if text := strings.TrimSpace(automation.Value.BarIndex); text != "" {
		parsed, parseErr := strconv.Atoi(text)
		if parseErr != nil {
			invalid(fmt.Sprintf("sync-point bar index %q must be a non-negative integer", automation.Value.BarIndex))
			return
		}
		bar = parsed
	}
	if bar < 0 {
		invalid(fmt.Sprintf("sync-point bar index %d must be non-negative", bar))
		return
	}
	if text := strings.TrimSpace(automation.Value.BarOccurrence); text != "" {
		value, parseErr := strconv.Atoi(text)
		if parseErr != nil || value < 0 {
			invalid(fmt.Sprintf("sync-point bar occurrence %q must be a non-negative integer", automation.Value.BarOccurrence))
			return
		}
	}
	for _, value := range []struct{ name, text string }{
		{name: "modified tempo", text: automation.Value.ModifiedTempo},
		{name: "original tempo", text: automation.Value.OriginalTempo},
	} {
		name, text := value.name, value.text
		if strings.TrimSpace(text) == "" {
			continue
		}
		value, parseErr := strconv.ParseFloat(strings.TrimSpace(text), 64)
		if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			invalid(fmt.Sprintf("sync-point %s %q must be finite", name, text))
			return
		}
	}
}

func barQuarterNotes(signature TimeSignature) float64 {
	return float64(signature.Numerator) * 4 / float64(signature.Denominator.Value)
}

func gpifAuditTrackAutomations(track gpifTrack, measureCount int, context *parseContext) {
	lastSustainPosition := make(map[int]float64)
	hasSustainPosition := make(map[int]bool)
	for index, automation := range track.Automations.Automations {
		path := fmt.Sprintf("/GPIF/Tracks/Track[@id=%q]/Automations/Automation[%d]", track.ID, index)
		switch automation.Type {
		case "Sound":
			resolved := false
			for _, sound := range track.Sounds.Sounds {
				if automation.Value.Text == sound.Path+";"+sound.Name+";"+sound.Role {
					resolved = true
					break
				}
			}
			if !resolved {
				context.add(diagnosticSource("GPIF.Track.Automation.Sound.Reference", "score-core", ParseDiagnosticInvalidData), ParseDiagnostic{
					SourcePath: path + "/Value", ObjectID: track.ID,
					Reason: fmt.Sprintf("sound automation reference %q does not resolve in its track", automation.Value.Text),
				})
			}
		case "SustainPedal":
			pedalType, valueOK := gpifSustainPedalType(automation.Value.Text)
			if !valueOK {
				context.add(diagnosticSource("GPIF.Track.Automation.SustainPedal.Value.Invalid", "sustain-pedal", ParseDiagnosticInvalidData), ParseDiagnostic{
					SourcePath: path + "/Value", ObjectID: track.ID,
					Reason: fmt.Sprintf("sustain-pedal value %q must contain a finite value and reference 1 (down) or 3 (release)", automation.Value.Text),
				})
				continue
			}
			_ = pedalType
			if automation.Bar < 0 || automation.Bar >= measureCount {
				context.add(diagnosticSource("GPIF.Track.Automation.SustainPedal.Bar.Invalid", "sustain-pedal", ParseDiagnosticInvalidData), ParseDiagnostic{
					SourcePath: path + "/Bar", ObjectID: track.ID,
					Reason: fmt.Sprintf("sustain-pedal bar %d must be within 0..%d", automation.Bar, measureCount-1),
				})
				continue
			}
			if math.IsNaN(automation.Position) || math.IsInf(automation.Position, 0) || automation.Position < 0 || automation.Position > 1 {
				context.add(diagnosticSource("GPIF.Track.Automation.SustainPedal.Position.Invalid", "sustain-pedal", ParseDiagnosticInvalidData), ParseDiagnostic{
					SourcePath: path + "/Position", ObjectID: track.ID,
					Reason: fmt.Sprintf("sustain-pedal position %v must be finite and within 0..1", automation.Position),
				})
				continue
			}
			if hasSustainPosition[automation.Bar] && automation.Position <= lastSustainPosition[automation.Bar] {
				context.add(diagnosticSource("GPIF.Track.Automation.SustainPedal.Order.Invalid", "sustain-pedal", ParseDiagnosticInvalidData), ParseDiagnostic{
					SourcePath: path + "/Position", ObjectID: track.ID,
					Reason: fmt.Sprintf("sustain-pedal position %v must be after %v in bar %d", automation.Position, lastSustainPosition[automation.Bar], automation.Bar),
				})
				continue
			}
			lastSustainPosition[automation.Bar] = automation.Position
			hasSustainPosition[automation.Bar] = true
		default:
			context.add(diagnosticSource("GPIF.Track.Automation.Type.Unknown", "score-core", ParseDiagnosticUnknownSyntax), ParseDiagnostic{
				SourcePath: path + "/Type", ObjectID: track.ID,
				Reason: fmt.Sprintf("track automation type %q is not recognized", automation.Type),
			})
		}
	}
}

func gpifSustainPedalType(value string) (SustainPedalType, bool) {
	parts := strings.Fields(value)
	if len(parts) == 0 || len(parts) > 2 {
		return 0, false
	}
	number, err := strconv.ParseFloat(parts[0], 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
		return 0, false
	}
	reference := 1
	if len(parts) == 2 {
		reference, err = strconv.Atoi(parts[1])
		if err != nil {
			return 0, false
		}
	}
	switch reference {
	case 1:
		return SustainPedalTypeDown, true
	case 3:
		return SustainPedalTypeRelease, true
	default:
		return 0, false
	}
}

func gpifReadSustainPedals(sourceTracks []gpifTrack, trackIDs []string, song *Song) {
	for trackIndex, trackID := range trackIDs {
		if trackIndex >= len(song.Tracks) {
			break
		}
		sourceIndex := slices.IndexFunc(sourceTracks, func(track gpifTrack) bool { return track.ID == trackID })
		if sourceIndex < 0 {
			continue
		}
		track := &song.Tracks[trackIndex]
		if len(track.Staves) == 0 {
			continue
		}
		measures := track.Staves[0].Measures
		authored := make([][]SustainPedalMarker, len(measures))
		lastPosition := make(map[int]float64)
		hasPosition := make(map[int]bool)
		for _, automation := range sourceTracks[sourceIndex].Automations.Automations {
			if automation.Type != "SustainPedal" || automation.Bar < 0 || automation.Bar >= len(measures) ||
				math.IsNaN(automation.Position) || math.IsInf(automation.Position, 0) || automation.Position < 0 || automation.Position > 1 {
				continue
			}
			pedalType, ok := gpifSustainPedalType(automation.Value.Text)
			if !ok || hasPosition[automation.Bar] && automation.Position <= lastPosition[automation.Bar] {
				continue
			}
			authored[automation.Bar] = append(authored[automation.Bar], SustainPedalMarker{Type: pedalType, Position: automation.Position})
			lastPosition[automation.Bar] = automation.Position
			hasPosition[automation.Bar] = true
		}

		pedalDown := false
		for measureIndex := range measures {
			markers := authored[measureIndex]
			if len(markers) == 0 && pedalDown {
				measures[measureIndex].SustainPedals = []SustainPedalMarker{{Type: SustainPedalTypeHold}}
				continue
			}
			measures[measureIndex].SustainPedals = append([]SustainPedalMarker(nil), markers...)
			for _, marker := range markers {
				pedalDown = marker.Type == SustainPedalTypeDown
			}
		}
		track.Staves[0].Measures = measures
		track.Measures = track.Staves[0].Measures
	}
}

func gpifAuditChannelStripAutomations(automations []gpifAutomation, trackID string, context *parseContext) {
	for index, automation := range automations {
		path := fmt.Sprintf("/GPIF/Tracks/Track[@id=%q]/RSE/ChannelStrip/Automations/Automation[%d]", trackID, index)
		switch automation.Type {
		case "DSPParam_12":
			gpifAuditMixPoint(automation, path, trackID, context, "volume",
				diagnosticSource("GPIF.ChannelStrip.Automation.Volume.Value.Invalid", "score-core", ParseDiagnosticInvalidData),
				diagnosticSource("GPIF.ChannelStrip.Automation.Volume.Range.Invalid", "score-core", ParseDiagnosticInvalidData))
		case "DSPParam_11":
			gpifAuditMixPoint(automation, path, trackID, context, "pan",
				diagnosticSource("GPIF.ChannelStrip.Automation.Pan.Value.Invalid", "score-core", ParseDiagnosticInvalidData),
				diagnosticSource("GPIF.ChannelStrip.Automation.Pan.Range.Invalid", "score-core", ParseDiagnosticInvalidData))
		case "DSPParam_00", "DSPParam_01":
			context.add(diagnosticSource("GPIF.ChannelStrip.Automation.Unsupported", "score-core", ParseDiagnosticUnsupportedFeature), ParseDiagnostic{
				SourcePath: path + "/Type", ObjectID: trackID,
				Reason: fmt.Sprintf("channel-strip automation type %q has no Song destination", automation.Type),
			})
		default:
			context.add(diagnosticSource("GPIF.ChannelStrip.Automation.Type.Unknown", "score-core", ParseDiagnosticUnknownSyntax), ParseDiagnostic{
				SourcePath: path + "/Type", ObjectID: trackID,
				Reason: fmt.Sprintf("channel-strip automation type %q is not recognized", automation.Type),
			})
		}
	}
}

func gpifMIDIChannel(port, channel int) uint8 {
	value := port*16 + channel
	if value < 0 {
		return 0
	}
	if value > math.MaxUint8 {
		return math.MaxUint8
	}
	return uint8(value)
}

func gpifApplyChannelStrip(parameters string, channel *MidiChannel) error {
	values := strings.Fields(parameters)
	for i, destination := range []*int8{&channel.Balance, &channel.Volume} {
		index := 11 + i
		if index >= len(values) {
			break
		}
		level, err := strconv.ParseFloat(values[index], 64)
		if err != nil || !(level >= 0 && level <= 1) {
			return fmt.Errorf("channel strip parameter %d must be a finite value in 0..1, got %q", index, values[index])
		}
		*destination = int8(math.Round(level * 127))
	}
	return nil
}

func gpifReadVolumeAutomations(
	automations []gpifAutomation,
	trackIndex int,
	song *Song,
) {
	for _, automation := range automations {
		if automation.Type != "DSPParam_12" {
			continue
		}
		if point, ok := gpifMixPoint(automation, trackIndex); ok {
			song.VolumeAutomations = append(song.VolumeAutomations, point)
		}
	}
}

func gpifMixPoint(a gpifAutomation, track int) (VolumeAutomation, bool) {
	value, err := strconv.ParseFloat(strings.TrimSpace(a.Value.Text), 64)
	return VolumeAutomation{Track: track, Bar: a.Bar, Position: a.Position, Value: value, Linear: a.Linear}, err == nil && mixPointInRange(a.Position, value)
}

func gpifAuditMixPoint(a gpifAutomation, path, trackID string, context *parseContext, kind string, invalidValue, invalidRange parseDiagnosticSource) {
	value, err := strconv.ParseFloat(strings.TrimSpace(a.Value.Text), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		context.add(invalidValue, ParseDiagnostic{SourcePath: path + "/Value", ObjectID: trackID, Reason: fmt.Sprintf("%s automation value %q must be finite", kind, a.Value.Text)})
	} else if !mixPointInRange(a.Position, value) {
		context.add(invalidRange, ParseDiagnostic{SourcePath: path, ObjectID: trackID, Reason: fmt.Sprintf("%s automation position %v and value %v must be within 0..1", kind, a.Position, value)})
	}
}

func gpifReadBackingTrack(doc gpifDocument, song *Song) {
	if doc.BackingTrack == nil {
		return
	}
	framePadding, _ := strconv.ParseInt(strings.TrimSpace(doc.BackingTrack.FramePadding), 10, 64)
	backingTrack := &BackingTrack{
		Name:         doc.BackingTrack.Name,
		Source:       doc.BackingTrack.Source,
		AssetID:      doc.BackingTrack.AssetID,
		FramePadding: framePadding,
		Enabled:      doc.BackingTrack.Enabled,
	}
	for _, asset := range doc.Assets.Assets {
		if asset.ID != backingTrack.AssetID {
			continue
		}
		backingTrack.OriginalFilePath = asset.OriginalFilePath
		backingTrack.OriginalFileSHA1 = asset.OriginalFileSHA1
		backingTrack.EmbeddedFilePath = asset.EmbeddedFilePath
		break
	}
	song.BackingTrack = backingTrack
}

func gpifReadSyncPoints(automations []gpifAutomation, song *Song) {
	framePadding := int64(0)
	if song.BackingTrack != nil {
		framePadding = song.BackingTrack.FramePadding
	}
	for _, automation := range automations {
		if automation.Type != "SyncPoint" {
			continue
		}
		frameOffsetText := strings.TrimSpace(automation.Value.FrameOffset)
		if frameOffsetText == "" {
			frameOffsetText = strings.TrimSpace(automation.Value.Text)
		}
		frameOffset, err := strconv.ParseInt(frameOffsetText, 10, 64)
		if err != nil {
			continue
		}
		audioFrame, err := NewAudioFrame(frameOffset)
		if err != nil {
			continue
		}
		barPosition, err := NewBarPositionFromFloat64(automation.Position)
		if err != nil {
			continue
		}
		bar := automation.Bar
		if value := strings.TrimSpace(automation.Value.BarIndex); value != "" {
			if parsed, parseErr := strconv.Atoi(value); parseErr == nil {
				bar = parsed
			}
		}
		barOccurrence, _ := strconv.Atoi(strings.TrimSpace(automation.Value.BarOccurrence))
		modifiedTempo, _ := strconv.ParseFloat(strings.TrimSpace(automation.Value.ModifiedTempo), 64)
		originalTempo, _ := strconv.ParseFloat(strings.TrimSpace(automation.Value.OriginalTempo), 64)
		song.SyncPoints = append(song.SyncPoints, SyncPoint{
			Bar:           bar,
			Position:      automation.Position,
			BarPosition:   barPosition,
			BarOccurrence: barOccurrence,
			FrameOffset:   frameOffset,
			AudioFrame:    audioFrame,
			MediaTimeMS:   (float64(frameOffset) - float64(framePadding)) / GPIFBackingTrackSampleRate * 1000,
			ModifiedTempo: modifiedTempo,
			OriginalTempo: originalTempo,
			Linear:        automation.Linear,
			Visible:       automation.Visible == "" || strings.EqualFold(automation.Visible, "true"),
		})
	}
}

func gpifReadTempoAutomations(automations []gpifAutomation, song *Song, context *parseContext) {
	openingFound := false
	for index, auto := range automations {
		if auto.Type != "Tempo" {
			continue
		}
		parts := strings.Fields(auto.Value.Text)
		if len(parts) == 0 {
			continue
		}
		tempo, err := strconv.ParseFloat(parts[0], 64)
		bpm, bpmErr := NewBPM(tempo)
		if err != nil || bpmErr != nil {
			if song.InitialTempo.State == SourceValueMissing {
				song.InitialTempo = UnknownSourceValue[BPM](parts[0])
			}
			context.add(gpifTempoAutomationInvalidSource, ParseDiagnostic{
				SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Value", index),
				Feature:    "tempo",
				Reason:     fmt.Sprintf("tempo %q must be finite and positive", parts[0]),
			})
			continue
		}
		tempo = float64(bpm) * gpifTempoReferenceFactor(parts)
		bpm, bpmErr = NewBPM(tempo)
		if bpmErr != nil {
			context.add(diagnosticSource("GPIF.MasterTrack.Automation.Tempo.Reference.Invalid", "tempo-automations", ParseDiagnosticInvalidData), ParseDiagnostic{
				SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Value", index),
				Feature:    "tempo",
				Reason:     bpmErr.Error(),
			})
			continue
		}
		if auto.Bar < 0 || len(song.MeasureHeaders) > 0 && auto.Bar >= len(song.MeasureHeaders) {
			context.add(gpifTempoAutomationInvalidSource, ParseDiagnostic{
				SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Bar", index),
				Feature:    "tempo",
				Reason:     fmt.Sprintf("tempo automation references missing bar %d", auto.Bar),
			})
			continue
		}
		change := TempoAutomation{
			Bar: auto.Bar, Position: auto.Position, Tempo: tempo,
			Linear: auto.Linear, Text: auto.Text, Hidden: !gpifAutomationVisible(auto.Visible),
		}
		song.TempoAutomations = append(song.TempoAutomations, change)
		if !openingFound && change.Bar == 0 && change.Position == 0 {
			openingFound = true
			song.importedOpeningTempo = bpm
			song.InitialTempo = KnownSourceValue(bpm)
			legacyTempo, legacyErr := bpm.LegacyTempo()
			if legacyErr != nil {
				song.Tempo = 0
				context.add(diagnosticSource("GPIF.MasterTrack.Automation.Tempo.LegacyOverflow", "tempo-automations", ParseDiagnosticLossyProjection), ParseDiagnostic{
					SourcePath: fmt.Sprintf("/GPIF/MasterTrack/Automations/Automation[%d]/Value", index),
					Feature:    "tempo",
					Reason:     legacyErr.Error(),
				})
			} else {
				song.Tempo = legacyTempo
			}
			song.TempoName = auto.Text
			song.HideTempo = change.Hidden
		}
	}
}

func gpifAutomationVisible(value string) bool {
	return value == "" || strings.EqualFold(value, "true")
}

func gpifTempoReferenceFactor(parts []string) float64 {
	reference := 1
	if len(parts) > 1 {
		value := parts[1]
		end := 0
		if value != "" && (value[0] == '+' || value[0] == '-') {
			end++
		}
		digitStart := end
		for end < len(value) && value[end] >= '0' && value[end] <= '9' {
			end++
		}
		parsed, err := strconv.Atoi(value[:end])
		if end == digitStart {
			err = strconv.ErrSyntax
		}
		if err != nil || parsed < 1 || parsed > 5 {
			reference = 2
		} else {
			reference = parsed
		}
	}
	return [...]float64{0, 0.5, 1, 1.5, 2, 3}[reference]
}

// Guitar Pro writes static mix levels as hidden steps even on tracks without
// changes. A visible, linear or independent opening is an authored event.
func readMixOpening(events []gpifAutomation, kind string, controller int8, opening *mixOpening) []gpifAutomation {
	for i, event := range events {
		if event.Type != kind {
			continue
		}
		if event.Visible != "false" || event.Linear || event.Position != 0 || event.Bar != 0 {
			break
		}
		value, err := strconv.ParseFloat(strings.TrimSpace(event.Value.Text), 64)
		if err != nil || !(value >= 0 && value <= 1) {
			break
		}
		if math.Round(value*127) != float64(controller) && value != legacyControllerLevel(controller, kind) {
			// Keep an independent hidden point editable in the public timeline.
			*opening = mixOpening{value: value, independent: true}
			break
		}
		*opening = mixOpening{controller: controller, value: value, present: true}
		return slices.Delete(slices.Clone(events), i, i+1)
	}
	return events
}
