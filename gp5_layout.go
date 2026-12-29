// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"math"
	"strconv"
	"strings"
)

// GP5 supplies no system counts. Estimate the natural width before justification
// and break before the first bar that won't fit. Units are relative to the
// usable line on the default page, after the clef and margins.
// The optical allowances are empirical. Each desktop system constrains
// the sum of its widths to fit and the sum with the next bar to overflow.
// See docs/guitar-pro-fidelity.md for the measurement controls.
const (
	gp5LineWidth           = 3200
	gp5OpeningMeterWidth   = 84
	gp5MeterChangeWidth    = 94
	gp5KeyAccidentalWidth  = 30
	gp5BarNumberDigitWidth = 9
	gp5DoubleBarWidth      = 89
	gp5TempoMarkWidth      = 69
)

func gp5AutomaticLayout(track *Track, song *Song) *SystemLayout {
	notation := track.resolvedStaffNotation(0)
	if !notation.Standard || notation.Slash || notation.Numbered {
		return nil
	}
	// Marks aligned with the barline can share the margin. Mid-bar marks
	// compete with the rhythmic columns.
	marks := make(map[int]int)
	for _, change := range song.TempoAutomations {
		if change.Position > 0 && !change.Hidden {
			marks[change.Bar]++
		}
	}
	staff := &track.Staves[0]
	layout := &SystemLayout{DefaultBarsPerSystem: 3}
	used, count := float64(gp5OpeningMeterWidth), 0
	for i := range track.Measures {
		m, h := &track.Measures[i], &song.MeasureHeaders[i]
		if m.DisplayScale != nil || h.DisplayScale != nil || m.LineBreak != LineBreakNone || h.FreeTime {
			return nil
		}
		width := gp5BarWidth(staff, notation.Tablature, m, h)
		if width == 0 {
			return nil
		}
		width += gp5TempoMarkWidth * float64(marks[i])
		if h.DoubleBar {
			width += gp5DoubleBarWidth
		}
		key := transposeKeySignature(h.KeySignature, staff.DisplayTranspositionPitch)
		keyWidth := gp5KeyAccidentalWidth * math.Abs(float64(key.Key))
		signature := keyWidth
		if i > 0 {
			prev := &song.MeasureHeaders[i-1]
			if legacyMeterChanged(prev.TimeSignature, h.TimeSignature) {
				width += gp5MeterChangeWidth
			}
			if prev.KeySignature == h.KeySignature {
				signature = 0
			}
		}
		if count > 0 && used+signature+width > gp5LineWidth {
			layout.BarsPerSystem = append(layout.BarsPerSystem, count)
			// The first digit of the system's bar number fits in the margin.
			used, count = gp5BarNumberDigitWidth*float64(len(strconv.Itoa(i+1))-1), 0
			// Repeat the key at a system start, including when this bar also changes key.
			signature = keyWidth
		}
		used += signature + width
		count++
	}
	layout.BarsPerSystem = append(layout.BarsPerSystem, count)
	return layout
}

// The column estimator handles lyrics, text, grace groups and more complex
// voices. Keep the entire part in one coordinate system in those cases.
func gp5BarWidth(staff *Staff, tab bool, m *Measure, h *MeasureHeader) float64 {
	if len(m.Voices) == 0 || len(m.Voices) > 2 {
		return 0
	}
	beats := m.Voices[0].Beats
	width := 74.0 // barline and side bearings
	if len(m.Voices) > 1 {
		other := m.Voices[1].Beats
		if len(other) > 1 {
			return 0
		}
		if len(other) == 1 {
			width += 138 // secondary voice
		}
	}
	for i := range beats {
		b := &beats[i]
		if b.isGrace || b.Text != "" || len(b.Lyrics) > 0 {
			return 0
		}
		for j := range b.Notes {
			if len(b.Notes[j].Effect.Graces) != 0 {
				return 0
			}
		}
	}
	lengths, fast, rhythmWidth := gp5Rhythm(beats, h)
	if len(lengths) == 0 {
		return 0
	}
	width += rhythmWidth
	accidentals := make(map[int]int64)
	for i := range lengths {
		var g gp5Glyphs
		rest := i >= len(beats) || len(beats[i].Notes) == 0
		if !rest {
			g = gp5BeatGlyphs(staff, m, &beats[i], h.KeySignature, accidentals)
		}
		// Wide fret labels can share inner bearings. At the edges their
		// overhang must clear the barline on each side.
		if tab && g.wideFret {
			if i == 0 {
				width += 4
			}
			if i == len(lengths)-1 {
				width += 4
			}
		}
		if len(lengths) == 1 {
			width += 25 // centered whole-bar glyph
			if rest || tab && g.wideFret {
				width += 9
			}
		}
		width += g.width(i, len(lengths), fast)
	}
	return width
}

// Measure the printed durations, including rests added on binary import.
// Keeping the neighboring lengths avoids quantizing tuplets to MIDI ticks.
func gp5Rhythm(beats []Beat, h *MeasureHeader) (lengths []float64, fast bool, width float64) {
	rests := legacyRestDurations(h, beats)
	lengths = make([]float64, len(beats)+len(rests))
	mixed := false
	for i := range lengths {
		var d Duration
		if i < len(beats) {
			d = beats[i].Duration
		} else {
			d = rests[i-len(beats)]
		}
		exact, err := d.ExactScoreTime()
		if err != nil {
			return nil, false, 0
		}
		q := float64(exact.Numerator()) / float64(exact.Denominator()) / float64(DurationQuarterTime)
		lengths[i] = q
		fast = fast || q <= .25
		mixed = mixed || q != lengths[0]
		if d.TupletEnters > 1 {
			width += 9
		}
		if (d.Dotted || d.DoubleDotted) && q < 1 {
			width += 19
		}
	}
	if fast && mixed {
		width += 17 // changes in secondary beams
	}
	for i := range lengths {
		width += gp5RhythmWidth(lengths, i)
	}
	return lengths, fast, width
}

// The default rhythm power is 1/2. A quarter advances 106 units, an
// eighth 106/sqrt(2). Short notes need clearance for extra beams,
// changes of subdivision and flags outside a beamed group.
func gp5RhythmWidth(lengths []float64, i int) float64 {
	q := lengths[i]
	advance := math.Sqrt(q)
	width := 106 * advance
	if q <= .25 {
		width += 8
	}
	if q <= .125 {
		width += 2
	}
	if i > 0 {
		prev := lengths[i-1]
		width += 16 * math.Abs(advance-math.Sqrt(prev))
		if q != prev && min(q, prev) < .5 {
			width += 6
		}
	}
	if q < .5 && (i == 0 || lengths[i-1] >= 1) && (i+1 == len(lengths) || lengths[i+1] >= 1) {
		width += 19
	}
	return width
}

type gp5Glyphs struct {
	accidental, adjacent, wideFret, slide, pinch bool
}

func gp5BeatGlyphs(staff *Staff, m *Measure, b *Beat, key KeySignature, accidentals map[int]int64) gp5Glyphs {
	var g gp5Glyphs
	lines := make(map[int]bool)
	writtenKey := transposeKeySignature(key, staff.DisplayTranspositionPitch)
	for i := range b.Notes {
		note := &b.Notes[i]
		g.wideFret = g.wideFret || note.Value >= 10
		g.slide = g.slide || len(note.Effect.Slides) > 0
		g.pinch = g.pinch || note.Effect.Harmonic != nil && note.Effect.Harmonic.Kind == HarmonicTypePinch
		_, pitch, _, err := gp8NotePitches(staff, m, b, note, key)
		if err != nil {
			continue // Pitch validation owns the export error.
		}
		line := pitch.Octave*7 + strings.Index("CDEFGAB", pitch.Step)
		g.adjacent = g.adjacent || lines[line-1] || lines[line+1]
		lines[line] = true
		// Accidentals apply to the same written step and octave until the barline.
		previous, ok := accidentals[line]
		if !ok {
			previous = keyStepAlteration(pitch.Step, writtenKey)
		}
		mode, _ := accidentalMode(pitch.Accidental)
		current := accidentalSemitones(mode)
		if previous != current && note.Kind != NoteTypeTie {
			g.accidental = true
		}
		accidentals[line] = current
	}
	return g
}

// Chord members share each horizontal allowance. Adjacent staff positions
// displace one notehead, and a leading accidental shares the left bearing.
func (g gp5Glyphs) width(i, columns int, fast bool) float64 {
	width := 0.0
	if g.accidental && columns > 1 {
		if i == 0 {
			width += 3
			if fast {
				width += 10
			}
		} else {
			width += 22
			if fast {
				width += 31
			}
		}
	}
	if g.adjacent {
		width += 4
	}
	if g.slide {
		width += 22
	}
	if g.pinch {
		width += 71
	}
	return width
}
