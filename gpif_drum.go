// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"slices"
)

// A source slot with neither an articulation nor a numeric input must
// remain empty. Any explicit user assignment takes precedence.
func (n *Note) isUnassignedDrum() bool {
	return n.unassignedPercussion && !n.HasPercussionArticulation && n.Value == 0
}

// A negative reference is only valid for the native -1 sentinel with
// an actual numeric drum input. Do not treat malformed identities as MIDI 0.
func gpifUnmappedDrumInput(note *gpifNote) bool {
	if note.InstrumentArticulation == nil || *note.InstrumentArticulation != -1 {
		return false
	}
	var value, fret *int
	for _, p := range note.Properties.Properties {
		switch p.Name {
		case "Fret":
			if fret != nil || p.Fret == nil {
				return false
			}
			fret = p.Fret
		case "Midi":
			if value != nil || p.Number == nil {
				return false
			}
			value = p.Number
		}
	}
	return fret != nil && value != nil && *fret == *value && *value >= 0 && *value <= 127 && unmappedDrumInput(int16(*value))
}

// Some GPIF drum kits store a half-line coordinate in String. The origin
// varies by kit, so retain the source coordinate and move it by the change
// in the articulation's staff line. A public string assignment overrides it.
type drumPosition struct {
	coordinate float64
	line       int
	present    bool
}

func (p drumPosition) atLine(line int) float64 {
	return p.coordinate + (float64(p.line)-float64(line))/2
}

func gpifDrumPositionCandidate(n *gpifNote, p gpifProperty) bool {
	return p.Name == "String" && p.String != nil && (*p.String < 0 || math.Trunc(*p.String) != *p.String) &&
		n.InstrumentArticulation != nil && *n.InstrumentArticulation >= 0 && gpifPercussionPlaceholder(n.Properties.Properties)
}

func gpifNoteForStaff(n *gpifNote, staff *Staff, track *Track) (Note, error) {
	for i, p := range n.Properties.Properties {
		if !gpifDrumPositionCandidate(n, p) {
			continue
		}
		index := *n.InstrumentArticulation
		value := *p.String
		if !staff.PercussionTrack || index >= len(track.PercussionArticulations) {
			if value == -1 {
				continue
			}
			return Note{}, fmt.Errorf("invalid drum staff position %v for articulation %d", value, index)
		}
		if math.IsInf(value, 0) || math.Trunc(value*2) != value*2 || math.IsInf(value*2, 0) {
			return Note{}, fmt.Errorf("invalid half-line drum position %v", value)
		}
		// Do not modify a definition that can be referenced on other staves.
		source := *n
		source.Properties.Properties = slices.Delete(slices.Clone(n.Properties.Properties), i, i+1)
		note, err := gpifNoteToNote(&source, len(staff.Strings), true)
		note.percussionStaffPosition = drumPosition{coordinate: value, line: track.PercussionArticulations[index].StaffLine, present: true}
		return note, err
	}
	return gpifNoteToNote(n, len(staff.Strings), staff.PercussionTrack)
}
