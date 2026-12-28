// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
)

// The chord symbol and its fingering diagram are separate GPIF records.
// Retain the authored spelling and degrees until the user renames the chord.
type nativeChordDefinition struct {
	Key     *nativeChordPitch   `xml:"KeyNote,omitempty"`
	Bass    *nativeChordPitch   `xml:"BassNote,omitempty"`
	Degrees []nativeChordDegree `xml:"Degree"`
}
type nativeChordPitch struct {
	Step       string `xml:"step,attr"`
	Accidental string `xml:"accidental,attr"`
}
type nativeChordDegree struct {
	Interval   string `xml:"interval,attr"`
	Alteration string `xml:"alteration,attr"`
	Omitted    string `xml:"omitted,attr,omitempty"`
}

func (c *Chord) nativeDefinition() *nativeChordDefinition {
	if c.definition != nil && c.sourceName == c.Name {
		return c.definition
	}
	return &nativeChordDefinition{}
}

// Guitar Pro records half a trill cycle in 960 PPQ ticks.
const nativeTrillPeriodID = "688062467"

func nativeTrillDuration(properties *gpifXProperties) (Duration, error) {
	ticks := int64(120)
	if properties != nil {
		found := false
		for _, p := range properties.Properties {
			if p.ID != nativeTrillPeriodID {
				continue
			}
			if found {
				return Duration{}, fmt.Errorf("duplicate trill period")
			}
			value, ok := gpifXPropertyInt(p)
			if !ok || value <= 0 || value > math.MaxInt32 {
				return Duration{}, fmt.Errorf("invalid trill period %q", gpifXPropertyText(p))
			}
			ticks, found = value, true
		}
	}
	// GPIF stores time, not a written subdivision. Prefer plain or dotted
	// values, then the simplest exact tuplet that fits the public model.
	var best Duration
	cost := math.MaxInt
	for _, base := range []Duration{{}, {Dotted: true}, {DoubleDotted: true}} {
		for base.Value = 1; base.Value <= 128; base.Value *= 2 {
			cycle, err := base.ExactScoreTime()
			if err != nil {
				return Duration{}, err
			}
			enters, times := cycle.Numerator(), 2*ticks*cycle.Denominator()
			divisor := greatestCommonDivisor(enters, times)
			enters, times = enters/divisor, times/divisor
			if enters > math.MaxUint8 || times > math.MaxUint8 || int(enters+times) >= cost {
				continue
			}
			best = base
			best.TupletEnters, best.TupletTimes = uint8(enters), uint8(times)
			cost = int(enters + times)
			if cost == 2 {
				return best, nil
			}
		}
	}
	if best.Value == 0 {
		return Duration{}, fmt.Errorf("trill period %d cannot be represented as a duration", ticks)
	}
	return best, nil
}

// Guitar Pro retains the half-cycle on GP6 import but leaves the trill
// inactive. Editing either part of the effect requests an active GP8 trill.
func (n *Note) inactiveGP6Trill() bool {
	return n.gp6Trill != nil && n.Effect.Trill != nil && *n.gp6Trill == *n.Effect.Trill
}

func nativeTrillTicks(d Duration) int64 {
	cycle, err := d.ExactScoreTime()
	if err != nil || cycle.Denominator() != 1 || cycle.Numerator()%2 != 0 {
		return 0
	}
	return cycle.Numerator() / 2
}

// A numbered staff may have an absolute note below the open string.
// Retain its derived position only while the note and tuning still agree.
type nativeNumberedPosition struct {
	fret int
	str  int8
	midi int16
}
