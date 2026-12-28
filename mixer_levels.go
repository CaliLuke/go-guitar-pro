// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// Master and track zero have separate timelines.
func (v VolumeAutomation) mixerIndex() int {
	if v.Master {
		return -1
	}
	return v.Track
}

type levelRampFlags struct{ volume, pan bool }

// Only synthesized endpoints may move to make room for a simultaneous change.
type levelEndpoints struct {
	volume, pan map[VolumeAutomation]bool
}

// GP3–5 transitions start at the mixer's midpoint. The linear flag belongs
// to the start of the segment. Guitar Pro clips the endpoint to the score.
func (s *Song) addLegacyLevel(event legacyMixEvent, value VolumeAutomation, kind string, duration uint8, ends levelEndpoints) {
	appendPoint := func(p VolumeAutomation) {
		if kind == "volume" {
			s.VolumeAutomations = append(s.VolumeAutomations, p)
		} else {
			s.PanAutomations = append(s.PanAutomations, PanAutomation(p))
		}
	}
	if duration > 0 {
		if s.importedLevelRamps == nil {
			s.importedLevelRamps = make(map[ScoreLocation]levelRampFlags)
		}
		flags := s.importedLevelRamps[event.location]
		if kind == "volume" {
			flags.volume = true
		} else {
			flags.pan = true
		}
		s.importedLevelRamps[event.location] = flags
		if bar, pos, ok := s.legacyLevelEnd(event, duration); ok {
			start := value
			start.Linear = true
			start.Value = .5
			appendPoint(start)
			value.Bar, value.Position = bar, pos
			if kind == "volume" {
				ends.volume[value] = true
			} else {
				ends.pan[value] = true
			}
		}
	}
	appendPoint(value)
}

// If another edit coincides with a ramp endpoint, Guitar Pro places the
// endpoint one ten-thousandth of a bar earlier to keep both points.
func separateLevelPoints[T VolumeAutomation | PanAutomation](events []T, ends map[VolumeAutomation]bool) []T {
	if len(ends) == 0 {
		return events
	}
	result := events[:0]
	for _, item := range events {
		v := VolumeAutomation(item)
		n := len(result)
		if n > 0 {
			prev := VolumeAutomation(result[n-1])
			if ends[prev] && prev.mixerIndex() == v.mixerIndex() && prev.Bar == v.Bar && prev.Position == v.Position {
				const gap = .0001
				space := v.Position >= gap
				if n > 1 {
					before := VolumeAutomation(result[n-2])
					if before.mixerIndex() == v.mixerIndex() && before.Bar == v.Bar && before.Position >= v.Position-gap {
						space = false
					}
				}
				if !space {
					result = result[:n-1]
				} else {
					prev.Position -= gap
					result[n-1] = T(prev)
				}
			}
		}
		result = append(result, item)
	}
	return result
}

const (
	masterGain  = "DSPParam_00"
	masterPan   = "DSPParam_01"
	masterFader = 3
)

func (effect nativeEffect) isMasterFader() bool {
	return effect.ID == "" || effect.ID == "I01_VolumeAndPan"
}

func masterDefaults(effect nativeEffect) (float64, float64) {
	values := [2]float64{.76, .5}
	for i, field := range strings.Fields(effect.Parameters) {
		if i >= len(values) {
			break
		}
		if v, err := strconv.ParseFloat(field, 64); err == nil && v >= 0 && v <= 1 {
			values[i] = v
		}
	}
	return values[0], values[1]
}

// Only the fourth master effect owns the mixer's volume and balance. Other
// effects may use the same parameter numbers for unrelated settings.
func (s *Song) readMasterLevels() error {
	if s.nativeMaster == nil || len(s.nativeMaster.Effects) <= masterFader {
		return nil
	}
	effect := &s.nativeMaster.Effects[masterFader]
	if !effect.isMasterFader() || effect.Automations == nil {
		return nil
	}
	var keep []gpifAutomation
	for _, a := range effect.Automations.Automations {
		if a.Type != masterGain && a.Type != masterPan {
			keep = append(keep, a)
			continue
		}
		point, ok := gpifMixPoint(a, 0)
		if !ok {
			return fmt.Errorf("master mixer %s: invalid value %q at bar %d position %g", a.Type, a.Value.Text, a.Bar, a.Position)
		}
		point.Master = true
		if a.Bar == 0 && a.Position == 0 && !a.Linear && a.Visible == "false" {
			keep = append(keep, a)
			continue
		}
		if a.Type == masterGain {
			s.VolumeAutomations = append(s.VolumeAutomations, point)
		} else {
			s.PanAutomations = append(s.PanAutomations, PanAutomation(point))
		}
	}
	effect.Automations = &gpifAutomations{Automations: keep}
	return nil
}

func (s *Song) buildMasterLevels() *nativeMaster {
	if !s.binaryImport() && !slices.ContainsFunc(s.VolumeAutomations, func(v VolumeAutomation) bool { return v.Master }) && !slices.ContainsFunc(s.PanAutomations, func(v PanAutomation) bool { return v.Master }) {
		return s.nativeMaster
	}
	master := &nativeMaster{}
	if s.nativeMaster != nil {
		master.Effects = slices.Clone(s.nativeMaster.Effects)
	} else if s.binaryImport() {
		// The desktop importer creates an inactive mastering chain. Empty
		// effects would instead inherit the user's current studio presets.
		master.Effects = []nativeEffect{
			{ID: "M06_DynamicAnalogDynamic", MasterBypass: &struct{}{}, Parameters: "0 0 0.8 0 0.4 0.6 0.5 0.5"},
			{ID: "M03_StudioReverbRoomStudioA", MasterBypass: &struct{}{}, Parameters: "0 0 0 0 0"},
			{ID: "M08_GraphicEQ10Band", MasterBypass: &struct{}{}, Parameters: "0 0 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5 0.5"},
			{ID: "I01_VolumeAndPan"},
		}
	}
	for len(master.Effects) <= masterFader {
		master.Effects = append(master.Effects, nativeEffect{})
	}
	effect := &master.Effects[masterFader]
	if effect.Parameters == "" {
		effect.Parameters = "0.76 0.5"
	}
	gain, pan := masterDefaults(*effect)
	var events []gpifAutomation
	if effect.Automations != nil {
		for _, a := range effect.Automations.Automations {
			switch a.Type {
			case masterGain, masterPan:
				// A hidden initial point may differ from the static DSP value.
				if point, ok := gpifMixPoint(a, 0); ok {
					if a.Type == masterGain {
						gain = point.Value
					} else {
						pan = point.Value
					}
				}
			default:
				events = append(events, a)
			}
		}
	}
	events = append(events, masterLevelEvents(s.VolumeAutomations, masterGain, gain)...)
	events = append(events, masterLevelEvents(s.PanAutomations, masterPan, pan)...)
	effect.Automations = &gpifAutomations{Automations: events}
	return master
}

func masterLevelEvents[T VolumeAutomation | PanAutomation](points []T, kind string, opening float64) []gpifAutomation {
	events := mixControllerEvents(points, -1, kind, 0, mixOpening{present: true, value: opening})
	if len(events) > 1 && events[1].Bar == 0 && events[1].Position == 0 {
		events = events[1:]
	}
	return events
}

// Guitar Pro counts the beats following a mixer change, including the
// destination beat. The endpoint is the start of that beat. A transition
// which runs past the score ends at the last available beat boundary.
func (s *Song) legacyLevelEnd(event legacyMixEvent, duration uint8) (int, float64, bool) {
	loc := event.location
	measures := s.Tracks[loc.Track].Staves[loc.Staff].Measures
	remaining, _ := NewScoreTime(int64(duration)*DurationQuarterTime, 1)
	bar, pos := loc.Measure, event.position
	for m := loc.Measure; m < len(measures) && m < len(s.MeasureHeaders); m++ {
		if loc.Voice >= len(measures[m].Voices) {
			break
		}
		beats := measures[m].Voices[loc.Voice].Beats
		length := max(float64(s.MeasureHeaders[m].length()), legacyVoiceTicks(beats))
		var offset ScoreTime
		for i, b := range beats {
			if b.isGrace {
				continue
			}
			d, err := b.Duration.ExactScoreTime()
			if err != nil {
				return 0, 0, false
			}
			if m > loc.Measure || i > loc.Beat {
				bar, pos = m, float64(offset.Numerator())/float64(offset.Denominator())/length
				if remaining.Compare(d) <= 0 {
					return bar, pos, true
				}
				remaining, err = remaining.Subtract(d)
				if err != nil {
					return 0, 0, false
				}
			}
			offset, err = offset.Add(d)
			if err != nil {
				return 0, 0, false
			}
		}
		if at := float64(offset.Numerator()) / float64(offset.Denominator()) / length; at > 0 && at < 1 {
			bar, pos = m, at
		}
	}
	return bar, pos, bar > loc.Measure || pos > event.position
}
