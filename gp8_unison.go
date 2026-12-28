// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"reflect"
	"slices"
)

// GP5 resolves two staggered unison attacks tied into the same beat
// against the earlier ringing fretted note. Keep the independent string
// attacks in the public model. Only project plain, unedited sustains.
func (builder *gp8Builder) gp5RingingUnisons(source *Voice, tuning []GuitarString, loc ScoreLocation) *Voice {
	voice := source
	for end := 3; end < len(voice.Beats); end++ {
		beats := voice.Beats
		dest := beats[end].Notes
		if len(dest) < 2 || dest[0].Kind != NoteTypeTie || dest[1].Kind != NoteTypeTie {
			continue
		}
		start := ringingUnisonStart(beats, end, tuning)
		if start < 0 {
			continue
		}
		if voice == source {
			copyVoice := *source
			copyVoice.Beats = slices.Clone(source.Beats)
			voice = &copyVoice
			beats = voice.Beats
		}
		held := beats[start].Notes[0]
		held.TieOrigin = true
		beats[start].Notes = []Note{held}
		held.Kind = NoteTypeTie
		for i := start + 1; i < end-2; i++ {
			beats[i].Notes = append(slices.Clone(beats[i].Notes), held)
		}
		beats[end-2].Notes, beats[end-1].Notes = []Note{held}, []Note{held}
		beats[end].Notes = slices.Clone(dest)
		first := &beats[end].Notes[0]
		first.String, first.Value, first.Effect.LetRing = held.String, held.Value, true
		loc.Beat = end
		builder.addReport("gp8.normalize.gp5-ringing-unison", "ties", ExportDispositionNormalized, loc, "Guitar Pro sustains the earlier ringing pitch through the two unison attacks and retains both tie destinations on its string")
	}
	return voice
}

func ringingUnisonStart(beats []Beat, end int, tuning []GuitarString) int {
	a, b, dest := beats[end-2].Notes, beats[end-1].Notes, beats[end].Notes
	if len(a) != 1 || len(b) != 2 || !b[1].legacyTieFill || a[0].String >= b[0].String ||
		a[0].String < 1 || int(b[0].String) > len(tuning) || a[0].Value != 0 || b[0].Value <= 0 ||
		int(tuning[a[0].String-1].Value) != int(tuning[b[0].String-1].Value)+int(b[0].Value) {
		return -1
	}
	plain := defaultNote()
	plain.Kind = NoteTypeNormal
	plain.String, plain.Value, plain.Velocity, plain.TieOrigin = a[0].String, a[0].Value, a[0].Velocity, true
	fretted := plain
	fretted.String, fretted.Value = b[0].String, b[0].Value
	if !reflect.DeepEqual(plain, a[0]) || !reflect.DeepEqual(fretted, b[0]) {
		return -1
	}
	plain.Kind, plain.legacyTieFill = NoteTypeTie, true
	if !reflect.DeepEqual(plain, b[1]) {
		return -1
	}
	plain.TieOrigin, plain.legacyTieFill, plain.Velocity = false, false, dest[0].Velocity
	target := plain
	target.String, target.Value = fretted.String, fretted.Value
	if !reflect.DeepEqual(plain, dest[0]) || !reflect.DeepEqual(target, dest[1]) {
		return -1
	}
	fretted.TieOrigin, fretted.Effect.LetRing = false, true
	for i := end - 3; i >= 0; i-- {
		beat := beats[i]
		if beat.isGrace || beat.Status != BeatStatusNormal {
			return -1
		}
		if len(beat.Notes) == 1 && reflect.DeepEqual(beat.Notes[0], fretted) {
			return i
		}
		for _, n := range beat.Notes {
			if n.String == fretted.String || n.String == plain.String {
				return -1
			}
		}
	}
	return -1
}
