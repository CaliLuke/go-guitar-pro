// SPDX-License-Identifier: MIT

package goguitarpro

// GP8 fills incomplete primary voices when it opens a binary file.
// Complete an unfinished quintuplet before spelling ordinary rests.
// Only emit an exact fill, without altering the caller's beats.
func legacyRestDurations(header *MeasureHeader, beats []Beat) []Duration {
	left, err := header.ExactLength()
	if err != nil {
		return nil
	}
	for _, b := range beats {
		if b.isGrace {
			continue
		}
		d, e := b.Duration.ExactScoreTime()
		if e != nil {
			return nil
		}
		left, err = left.Subtract(d)
		if err != nil {
			return nil
		}
	}
	if left.Numerator() <= 0 || left.Denominator() != 1 {
		return nil
	}
	ticks := left.Numerator()
	const whole = 4 * DurationQuarterTime
	// Bound the expansion even on malformed time signatures.
	if ticks > whole*4 {
		return nil
	}
	var result []Duration
	const grid = whole / 128
	if ticks%grid != 0 {
		hasQuintuplet := false
		for _, b := range beats {
			hasQuintuplet = hasQuintuplet || b.Duration.TupletEnters == 5
		}
		if !hasQuintuplet {
			return nil
		}
		for _, den := range []uint16{8, 16, 32, 64, 128} {
			d := Duration{Value: den, TupletEnters: 5, TupletTimes: 2}
			size := int64(d.time())
			if ticks%(whole/4) >= size && ticks%grid != 0 {
				result = append(result, d)
				ticks -= size
			}
		}
	}
	for den := uint16(1); den <= 128 && ticks > 0; den *= 2 {
		size := whole / int64(den)
		for ticks >= size {
			d := defaultDuration()
			d.Value = den
			ticks -= size
			if ticks == size/2 && size%2 == 0 {
				d.Dotted = true
				ticks = 0
			}
			result = append(result, d)
		}
	}
	if ticks != 0 {
		return nil
	}
	return result
}

func (track *Track) legacyVoiceRests(header *MeasureHeader, measure *Measure, voice int) []Duration {
	beats := measure.Voices[voice].Beats
	if voice == 0 && len(beats) > 0 {
		return legacyRestDurations(header, beats)
	}
	if voice == 1 && len(beats) == 0 {
		if d, ok := track.legacySecondaryRests[measure.HeaderIndex]; ok && int64(d.time()) == header.length() {
			return []Duration{d}
		}
	}
	return nil
}
