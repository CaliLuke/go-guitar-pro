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
		start = end
	}
}
