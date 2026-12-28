// SPDX-License-Identifier: MIT

package goguitarpro

import "math"

// Binary bend positions span the sustained note. GPIF starts a new curve
// on every beat, including tie destinations. A new explicit bend starts
// its own span even when it is on the same string.
type tiedBendBeat struct {
	note  *Note
	ticks float64
}

func resolveLegacyTiedBends(track *Track) {
	var spans [maxVoices]map[int8][]tiedBendBeat
	for i := range spans {
		spans[i] = make(map[int8][]tiedBendBeat)
	}
	for _, m := range track.Measures {
		for vi, voice := range m.Voices {
			for _, b := range voice.Beats {
				if b.isGrace || b.Status == BeatStatusEmpty {
					continue
				}
				for i := range b.Notes {
					n := &b.Notes[i]
					n.rememberLegacyBend()
					span := spans[vi][n.String]
					if len(span) > 0 && (n.Kind != NoteTypeTie || n.Effect.Bend != nil) {
						splitLegacyBend(span)
						delete(spans[vi], n.String)
						span = nil
					}
					if len(span) == 0 && (n.Effect.Bend == nil || !n.TieOrigin) {
						continue
					}
					duration, err := b.Duration.ExactScoreTime()
					if err != nil {
						return
					} // Timing finalization reports the invalid duration.
					span = append(span, tiedBendBeat{n, float64(duration.Numerator()) / float64(duration.Denominator())})
					if n.TieOrigin {
						spans[vi][n.String] = span
					} else {
						splitLegacyBend(span)
						delete(spans[vi], n.String)
					}
				}
			}
		}
	}
}

func splitLegacyBend(span []tiedBendBeat) {
	if len(span) < 2 {
		return
	}
	source := span[0].note.Effect.Bend
	// Prebends and their releases are local to the marked beat, even
	// when the same stopped note continues into another beat.
	if source.Kind == BendTypePrebend || source.Kind == BendTypePrebendRelease {
		return
	}
	// GP5 note vibrato on a bend-and-release finishes the gesture on
	// the marked beat. The tie carries an unbent hold, not a second
	// attack or more vibrato.
	if span[0].note.legacyBendVibrato && source.Kind == BendTypeBendRelease && len(source.Points) >= 3 &&
		source.Points[0].Value == 0 && source.Points[len(source.Points)-1].Value == 0 {
		span[0].note.Effect.Vibrato = true
		span[0].note.Effect.VibratoStrength = NoteVibratoSlight
		for _, b := range span[1:] {
			b.note.Effect.Bend = &BendEffect{Points: []BendPoint{{}, {Position: uint8(BendEffectMaxPosition)}}}
			b.note.rememberLegacyBend()
		}
		return
	}
	points := source.PlaybackPoints()
	if len(points) < 2 || resolvedBendOffset(points[0]) != 0 || resolvedBendOffset(points[len(points)-1]) != 100 {
		return
	}
	for i := 1; i < len(points); i++ {
		if resolvedBendOffset(points[i]) <= resolvedBendOffset(points[i-1]) {
			return
		}
	}
	total := 0.0
	for _, b := range span {
		total += b.ticks
	}
	elapsed, start := 0.0, 0.0
	index := 1
	boundary := points[0]
	for i, b := range span {
		elapsed += b.ticks
		end := 100 * elapsed / total
		if i == len(span)-1 {
			end = 100
		}
		local := []BendPoint{{Value: boundary.Value, Vibrato: boundary.Vibrato}}
		for index < len(points) && resolvedBendOffset(points[index]) < end-1e-9 {
			p := points[index]
			offset := 100 * (resolvedBendOffset(p) - start) / (end - start)
			local = append(local, importedBendPoint(offset, p.Value, p.Vibrato))
			index++
		}
		// At a tie boundary use the nearest recorded sample. Keep every
		// interior sample at its original time in the combined duration.
		nearest := index - 1
		if index < len(points) && math.Abs(resolvedBendOffset(points[index])-end) < end-resolvedBendOffset(points[nearest]) {
			nearest = index
		}
		boundary = points[nearest]
		local = append(local, BendPoint{Position: uint8(BendEffectMaxPosition), Value: boundary.Value, Vibrato: boundary.Vibrato})
		if index < len(points) && math.Abs(resolvedBendOffset(points[index])-end) < 1e-9 {
			index++
		}
		segment := &BendEffect{Points: local}
		if i == 0 {
			segment.Kind, segment.Value = source.Kind, source.Value
		}
		b.note.Effect.Bend = segment
		b.note.rememberLegacyBend()
		start = end
	}
}

// Keep an independent snapshot only for gestures with a native projection.
// Edited points or tie roles take precedence over the imported gesture.
type noteBendSource struct {
	native *gpifBendProperties
	points []BendPoint
	tied   bool
}

func (n *Note) rememberLegacyBend() {
	b := n.Effect.Bend
	if b == nil || len(b.Points) < 2 {
		return
	}
	p := b.Points
	tied := n.TieOrigin || n.Kind == NoteTypeTie
	plateau := len(p) >= 4 && p[0].Value == 0 && p[1].Value == 0
	release := p[0].Value > 0 && (len(p) == 2 || b.Kind == BendTypePrebendRelease && len(p) >= 4)
	if !tied && !plateau && !release {
		return
	}
	n.bendSource = &noteBendSource{points: b.PlaybackPoints(), tied: tied}
}

// GP8 uses a full beat for each tied segment. Releases on a single
// beat use the first arrival at the final height as the destination.
// The middle control stays at 50 even when the destination precedes it.
func (n *Note) sourceBendControls() ([]BendPoint, bool) {
	source := n.bendSource
	if source == nil || source.tied != (n.TieOrigin || n.Kind == NoteTypeTie) || !sameBendPoints(source.points, n.Effect.Bend.PlaybackPoints()) {
		return nil, false
	}
	if c := source.native; c != nil {
		second := c.middleOffset2
		if !c.hasMiddleOffset2 {
			second = c.middleOffset1
		}
		return []BendPoint{importedBendPoint(c.originOffset, c.originValue, false), importedBendPoint(c.middleOffset1, c.middleValue, false), importedBendPoint(second, c.middleValue, false), importedBendPoint(c.destinationOffset, c.destinationValue, false)}, false
	}
	p := source.points
	first, last := p[0], p[len(p)-1]
	if resolvedBendOffset(first) != 0 || resolvedBendOffset(last) != 100 {
		return nil, false
	}
	if !source.tied && first.Value == 0 {
		return legacyBendControls(p), false
	}
	if !source.tied {
		for _, point := range p[1:] {
			if point.Value == last.Value {
				last = point
				break
			}
		}
	}
	middle := bendPointWithOffset(50, int8((int16(first.Value)+int16(last.Value))/2))
	midpoint := true
	if source.tied && first.Value == last.Value {
		for _, point := range p {
			if point.Value > middle.Value {
				middle.Value = point.Value
				midpoint = false
			}
		}
	}
	return []BendPoint{first, middle, middle, last}, midpoint
}
