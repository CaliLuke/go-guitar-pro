// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Match the pinned GPIF reader's binary64 division, multiplication, and
// JavaScript ToInt32 conversion. Keep the exact authored rational on the wire.
func gp8ConsumerFermataOffset(offset ScoreTime) int64 {
	parts := strings.Split(gp8FermataOffset(offset), "/")
	numerator, _ := strconv.ParseFloat(parts[0], 64)
	denominator, _ := strconv.ParseFloat(parts[1], 64)
	ticks := float64(numerator/denominator) * float64(DurationQuarterTime)
	target := math.Mod(math.Trunc(ticks), 4294967296)
	if target >= 2147483648 {
		target -= 4294967296
	}
	return int64(target)
}

func (builder *gp8Builder) reportFermataConsumerLimits(header *MeasureHeader, location ScoreLocation) {
	seen := make(map[int64]int)
	for index, fermata := range header.Fermatas {
		target := gp8ConsumerFermataOffset(fermata.Offset)
		exactTarget, _ := NewScoreTime(target, 1)
		if fermata.Offset.Compare(exactTarget) != 0 {
			builder.addReport("gp8.normalize.fermata-consumer-offset", "fermata", ExportDispositionNormalized, location,
				fmt.Sprintf("pinned AlphaTab moves fermata[%d] offset %d/%d to tick %d; GPIF retains the exact offset", index, fermata.Offset.Numerator(), fermata.Offset.Denominator(), target))
		}
		if previous, exists := seen[target]; exists {
			builder.addReport("gp8.omit.fermata-consumer-collision", "fermata", ExportDispositionOmitted, location,
				fmt.Sprintf("pinned AlphaTab overwrites fermata[%d] with fermata[%d] at consumer tick %d; GPIF retains both records", previous, index, target))
		}
		seen[target] = index
	}
}

func (builder *gp8Builder) reportLegatoConsumerLimit(staff *Staff, location ScoreLocation, hasGrace bool) {
	beats := staff.Measures[location.Measure].Voices[location.Voice].Beats
	beat := &beats[location.Beat]
	var previous *Beat
	if location.Beat > 0 {
		previous = &beats[location.Beat-1]
	} else if location.Measure > 0 {
		voices := staff.Measures[location.Measure-1].Voices
		if location.Voice < len(voices) && len(voices[location.Voice].Beats) > 0 {
			previousBeats := voices[location.Voice].Beats
			previous = &previousBeats[len(previousBeats)-1]
		}
	}
	// Exported grace beats immediately precede their owner and have no Legato.
	derived := !hasGrace && previous != nil && previous.Legato != nil && previous.Legato.Origin
	authored := beat.Legato != nil && beat.Legato.Destination
	if authored != derived {
		builder.addReport("gp8.omit.legato-consumer-destination", "legato-slurs", ExportDispositionOmitted, location,
			fmt.Sprintf("pinned AlphaTab derives destination=%t from the preceding beat instead of authored destination=%t; GPIF retains the authored flags", derived, authored))
	}
}

func (builder *gp8Builder) reportChordConsumerLimit(chord *Chord, location ScoreLocation) {
	baseFret := gp8ChordBaseFret(chord)
	ringPositions := make(map[int64]int)
	for _, position := range gp8ChordPositions(chord, baseFret) {
		if position.Finger != "Ring" {
			continue
		}
		ringPositions[position.Fret]++
		if ringPositions[position.Fret] == 2 {
			builder.addReport("gp8.omit.chord-annular-consumer-barre", "chord-diagram", ExportDispositionOmitted, location,
				fmt.Sprintf("pinned AlphaTab ignores the Ring finger token and loses the annular barre at fret %d; GPIF retains the authored finger meaning", int64(baseFret)+position.Fret))
		}
	}
	if baseFret > 0 && slices.Contains(chord.Strings, 0) {
		builder.addReport("gp8.omit.chord-open-string-consumer", "chord-diagram", ExportDispositionOmitted, location, fmt.Sprintf("pinned AlphaTab adds the diagram base to open strings and reads fret %d", baseFret))
	}
}

func buildGP8ChannelStripAutomations(song *Song, trackIndex int, channel MidiChannel) gpifAutomations {
	track := &song.Tracks[trackIndex]
	gain, balance := track.volumeOpening, track.panOpening
	if song.binaryImport() {
		gain = legacyOpening(channel.Volume, track.playback.channel.Volume, "DSPParam_12")
		balance = legacyOpening(channel.Balance, track.playback.channel.Balance, "DSPParam_11")
	}
	volume := mixControllerEvents(song.VolumeAutomations, trackIndex, "DSPParam_12", channel.Volume, gain)
	pan := mixControllerEvents(song.PanAutomations, trackIndex, "DSPParam_11", channel.Balance, balance)
	return gpifAutomations{Automations: append(volume, pan...)}
}

// Guitar Pro needs a starting level before the first delayed change, even
// for a multi-point ramp. A single point without a start is ignored.
func mixControllerEvents[T VolumeAutomation | PanAutomation](events []T, track int, kind string, controller int8, opening mixOpening) []gpifAutomation {
	var result []gpifAutomation
	for _, item := range events {
		event := VolumeAutomation(item)
		if event.mixerIndex() != track {
			continue
		}
		point := gpifAutomation{Type: kind, Bar: event.Bar, Position: event.Position, Linear: event.Linear, Value: gpifAutomationValue{Text: strconv.FormatFloat(event.Value, 'g', -1, 64)}}
		if len(result) == 0 && opening.independent && event.Bar == 0 && event.Position == 0 && !event.Linear && event.Value == opening.value {
			point.Visible = "false"
		}
		result = append(result, point)
	}
	if !opening.present && (len(result) == 0 || result[0].Visible == "false") {
		return result
	}
	if len(result) > 1 && result[0].Bar == 0 && result[0].Position == 0 && !opening.present {
		return result
	}
	value := float64(controller) / 127
	if opening.present && opening.controller == controller {
		value = opening.value
	}
	start := gpifAutomation{Type: kind, Visible: "false", Value: gpifAutomationValue{Text: strconv.FormatFloat(value, 'g', -1, 64)}}
	return append([]gpifAutomation{start}, result...)
}
