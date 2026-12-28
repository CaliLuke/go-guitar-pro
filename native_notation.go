// SPDX-License-Identifier: MIT

package goguitarpro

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

func nativeTrillSpeed(properties *gpifXProperties) uint16 {
	if properties != nil {
		for _, p := range properties.Properties {
			if p.ID == nativeTrillPeriodID {
				ticks, _ := gpifXPropertyInt(p)
				switch ticks {
				case 30:
					return 64
				case 60:
					return 32
				case 120:
					return 16
				}
			}
		}
	}
	return 16
}

func nativeTrillTicks(d Duration) int64 {
	plain := defaultDuration()
	plain.Value = d.Value
	if d != plain {
		return 0
	}
	switch d.Value {
	case 16, 32, 64:
		return 2 * DurationQuarterTime / int64(d.Value)
	}
	return 0
}

// A numbered staff may have an absolute note below the open string.
// Retain its derived position only while the note and tuning still agree.
type nativeNumberedPosition struct {
	fret int
	str  int8
	midi int16
}
