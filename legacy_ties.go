// SPDX-License-Identifier: MIT

package goguitarpro

// GP3–5 mark only the destination. Guitar Pro sustains the preceding
// note on that voice and string through intervening beats and bar tails.
type legacyNoteLocation struct {
	measure, beat, note int
}

func resolveLegacyTies(track *Track, headers []MeasureHeader) {
	var preceding [maxVoices][]Note
	var previous [maxVoices]map[int8]legacyNoteLocation
	for v := range previous {
		previous[v] = make(map[int8]legacyNoteLocation)
	}
	for m := range track.Measures {
		for v, voice := range track.Measures[m].Voices {
			for b, beat := range voice.Beats {
				prior := preceding[v]
				preceding[v] = beat.Notes
				if beat.isGrace || beat.Status == BeatStatusEmpty {
					continue
				}
				for j, n := range beat.Notes {
					if n.Kind == NoteTypeRest {
						continue
					}
					if !track.PercussionTrack && legacyHammerDestination(prior, &n) {
						beat.Notes[j].Effect.HammerDestination = true
					}
					if src, ok := previous[v][n.String]; ok && n.Kind == NoteTypeTie {
						sustainLegacyNote(track, headers, v, src, legacyNoteLocation{m, b, j})
					}
					previous[v][n.String] = legacyNoteLocation{m, b, j}
				}
			}
		}
	}
}

// The binary origin connects only to a different fret on the same
// string in the immediately following beat, including an attached grace.
func legacyHammerDestination(prior []Note, n *Note) bool {
	if len(n.Effect.Graces) > 0 {
		g := n.Effect.Graces[len(n.Effect.Graces)-1]
		return g.Transition == GraceEffectTransitionHammer && int16(g.Fret) != n.Value
	}
	for _, p := range prior {
		if p.String == n.String && p.Effect.Hammer && p.Value != n.Value {
			return true
		}
	}
	return false
}

func inheritLegacySustain(dst, src *NoteEffect) {
	dst.PalmMute = dst.PalmMute || src.PalmMute
	dst.LetRing = dst.LetRing || src.LetRing
	if !dst.Vibrato && src.Vibrato && src.Bend == nil && dst.Bend == nil {
		dst.Vibrato, dst.VibratoStrength = true, src.VibratoStrength
	}
}

func sustainLegacyNote(track *Track, headers []MeasureHeader, v int, src, dest legacyNoteLocation) {
	origin := &track.Measures[src.measure].Voices[v].Beats[src.beat].Notes[src.note]
	target := &track.Measures[dest.measure].Voices[v].Beats[dest.beat].Notes[dest.note]
	// A tied percussion hit shares its source slot and pitch but never
	// creates additional attacks on intervening beats.
	if track.PercussionTrack {
		if origin.Value == target.Value {
			origin.TieOrigin = true
		}
		return
	}
	origin.TieOrigin = true
	// A GP5 tie into a hammer-on or pull-off keeps the preceding
	// bend's note-level vibrato on both sides of the tie.
	if origin.legacyBendVibrato && target.Effect.Hammer && target.Effect.Bend == nil {
		origin.Effect.Vibrato, origin.Effect.VibratoStrength = true, NoteVibratoSlight
		target.Effect.Vibrato, target.Effect.VibratoStrength = true, NoteVibratoSlight
	}
	inheritLegacySustain(&target.Effect, &origin.Effect)
	if target.Effect.Harmonic == nil {
		target.Effect.Harmonic = cloneLegacyHarmonic(origin.Effect.Harmonic)
		target.inactiveHarmonic = cloneSemanticPointer(origin.inactiveHarmonic)
	}
	held := defaultNote()
	held.legacyTieFill = true
	held.Kind, held.TieOrigin, held.String, held.Value = NoteTypeTie, true, origin.String, origin.Value
	held.Velocity = origin.Velocity
	inheritLegacySustain(&held.Effect, &origin.Effect)
	start := src.beat + 1
	for m := src.measure; m <= dest.measure; m++ {
		voice := &track.Measures[m].Voices[v]
		end := dest.beat
		if m != dest.measure {
			fillLegacyTieTail(voice, &headers[m])
			end = len(voice.Beats)
		}
		for i := start; i < end; i++ {
			b := &voice.Beats[i]
			if b.isGrace {
				continue
			}
			held.Effect.Harmonic = cloneLegacyHarmonic(origin.Effect.Harmonic)
			held.inactiveHarmonic = cloneSemanticPointer(origin.inactiveHarmonic)
			b.Notes = append(b.Notes, held)
			b.Status = BeatStatusNormal
		}
		start = 0
	}
}

func cloneLegacyHarmonic(h *HarmonicEffect) *HarmonicEffect {
	if h == nil {
		return nil
	}
	return &HarmonicEffect{Kind: h.Kind, Pitch: cloneSemanticPointer(h.Pitch), Octave: cloneSemanticPointer(h.Octave), Fret: cloneSemanticPointer(h.Fret), FretFloat: cloneSemanticPointer(h.FretFloat)}
}

// A binary empty bar can contain just a quarter placeholder. Retain its
// duration and supply the remaining time only for a tie crossing the bar.
func fillLegacyTieTail(voice *Voice, header *MeasureHeader) {
	remaining, err := header.ExactLength()
	if err != nil {
		return
	}
	for i := range voice.Beats {
		b := &voice.Beats[i]
		if b.isGrace {
			continue
		}
		length, e := b.Duration.ExactScoreTime()
		if e != nil {
			return
		}
		remaining, err = remaining.Subtract(length)
		if err != nil || remaining.Compare(ScoreTime{}) <= 0 {
			return
		}
	}
	// Never round a tuplet remainder to the nearest ordinary duration.
	var tail []Beat
	for value := uint16(1); value <= uint16(DurationHundredTwentyEighth); value *= 2 {
		for _, dotted := range []bool{true, false} {
			b := defaultBeat()
			if len(voice.Beats) > 0 {
				b.Dynamics = voice.Beats[len(voice.Beats)-1].Dynamics
			}
			b.Duration.Value, b.Duration.Dotted = value, dotted
			length, e := b.Duration.ExactScoreTime()
			if e != nil {
				return
			}
			for remaining.Compare(length) >= 0 {
				remaining, err = remaining.Subtract(length)
				if err != nil {
					return
				}
				tail = append(tail, b)
			}
		}
	}
	if remaining.Compare(ScoreTime{}) == 0 {
		voice.Beats = append(voice.Beats, tail...)
	}
}
