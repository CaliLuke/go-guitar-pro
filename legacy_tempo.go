// SPDX-License-Identifier: MIT

package goguitarpro

import "slices"

func legacyVoiceTicks(beats []Beat) float64 {
	var total ScoreTime
	for _, b := range beats {
		if !b.isGrace {
			d, err := b.Duration.ExactScoreTime()
			if err != nil {
				return 0
			}
			total, err = total.Add(d)
			if err != nil {
				return 0
			}
		}
	}
	return float64(total.Numerator()) / float64(total.Denominator())
}

// A binary transition counts undotted quarter notes, ending at the
// next beat boundary. GPIF stores the actual (dotted and tuplet-adjusted)
// time of that boundary and the linear flag on the starting tempo.
func (s *Song) legacyTempoEnd(event legacyMixEvent) (int, float64, bool) {
	l := event.location
	measures := s.Tracks[l.Track].Staves[l.Staff].Measures
	remaining, _ := NewScoreTime(int64(event.change.Tempo.Duration)*DurationQuarterTime, 1)
	for m := l.Measure; m < len(measures) && m < len(s.MeasureHeaders); m++ {
		if l.Voice >= len(measures[m].Voices) {
			break
		}
		beats := measures[m].Voices[l.Voice].Beats
		length := max(float64(s.MeasureHeaders[m].length()), legacyVoiceTicks(beats))
		for i, b := range beats {
			if b.isGrace || m == l.Measure && i < l.Beat {
				continue
			}
			d := b.Duration
			d.Dotted, d.DoubleDotted = false, false
			size, err := d.ExactScoreTime()
			if err != nil {
				return 0, 0, false
			}
			remaining, err = remaining.Subtract(size)
			if err != nil {
				return 0, 0, false
			}
			if remaining.Numerator() <= 0 {
				pos := legacyVoiceTicks(beats[:i+1]) / length
				if pos < 1 {
					return m, pos, true
				}
				return m + 1, 0, m+1 < len(s.MeasureHeaders)
			}
		}
	}
	return 0, 0, false
}

func (s *Song) expandLegacyTempoRamps() {
	for _, e := range legacyMixEvents(s) {
		if e.change.Tempo == nil || e.change.Tempo.Duration == 0 {
			continue
		}
		bar, pos, ok := s.legacyTempoEnd(e)
		if !ok {
			continue
		}
		index := -1
		previous := float64(s.Tempo)
		lastBar, lastPosition := -1, 0.0
		for i, a := range s.TempoAutomations {
			cmp := compareMixPosition(0, a.Bar, a.Position, 0, e.location.Measure, e.position)
			switch {
			case cmp < 0:
				if compareMixPosition(0, a.Bar, a.Position, 0, lastBar, lastPosition) > 0 {
					previous, lastBar, lastPosition = a.Tempo, a.Bar, a.Position
				}
			case cmp == 0 && a.Tempo == float64(e.change.Tempo.Value) && index < 0:
				index = i
			case compareMixPosition(0, a.Bar, a.Position, 0, bar, pos) <= 0:
				ok = false
			}
		}
		if index < 0 || !ok || previous <= 0 {
			continue
		}
		end := s.TempoAutomations[index]
		end.Bar, end.Position = bar, pos
		start := &s.TempoAutomations[index]
		start.Tempo, start.Linear = previous, true
		end.Text = ""
		s.TempoAutomations = slices.Insert(s.TempoAutomations, index+1, end)
		if s.importedTempoRamps == nil {
			s.importedTempoRamps = make(map[ScoreLocation]bool)
		}
		s.importedTempoRamps[e.location] = true
	}
}
