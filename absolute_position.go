// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"cmp"
	"slices"
)

func (pos *nativeNumberedPosition) matches(tuning []GuitarString) bool {
	return pos != nil && pos.str > 0 && int(pos.str) <= len(tuning) && int(tuning[pos.str-1].Value)+pos.fret == int(pos.midi)
}

// GP6 standard-only parts without a tuning use absolute notes. GP8 still
// needs independent string positions to distinguish simultaneous ties.
// Reserve tied strings first. Place the highest remaining pitch on the
// highest available open string it reaches. Notes below the tuning use
// negative frets, just as in numbered notation.
func assignAbsolutePositions(notes []Note, tuning []GuitarString, held []nativeNumberedPosition) []nativeNumberedPosition {
	if len(notes) == 0 || len(notes) > len(tuning) || len(tuning) > 127 {
		return nil
	}
	order := make([]int, len(notes))
	for i := range notes {
		if notes[i].String != 0 || notes[i].numberedPosition != nil {
			return nil
		}
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(notes[j].Value, notes[i].Value) })
	used := make([]bool, len(tuning))
	for i := range notes {
		n := &notes[i]
		if n.Kind != NoteTypeTie {
			continue
		}
		for _, pos := range held {
			if pos.midi == n.Value && pos.matches(tuning) && !used[pos.str-1] {
				used[pos.str-1] = true
				n.numberedPosition = &pos
				break
			}
		}
	}
	var next []nativeNumberedPosition
	for _, i := range order {
		n := &notes[i]
		if n.numberedPosition == nil {
			index := 0
			for j, stringPitch := range tuning {
				if !used[j] {
					index = j
					if int16(stringPitch.Value) <= n.Value {
						break
					}
				}
			}
			used[index] = true
			n.numberedPosition = &nativeNumberedPosition{str: int8(index + 1), midi: n.Value, fret: int(n.Value) - int(tuning[index].Value)}
		}
		if n.TieOrigin {
			next = append(next, *n.numberedPosition)
		}
	}
	return next
}

// Only a complete absolute tuple in a standard-only GP8 part can
// supersede a nonnegative string and fret. Authored tab stays fretted.
func (n *Note) resolveHiddenPosition(standardOnly bool, tuning []GuitarString) {
	if n.String == 0 || n.numberedPosition == nil {
		return
	}
	if standardOnly && n.numberedPosition.matches(tuning) {
		n.String, n.Value = 0, n.numberedPosition.midi
	} else {
		n.numberedPosition = nil
	}
}
