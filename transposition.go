// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

// Guitar Pro chooses enharmonic key spellings from this table when a display
// transposition is active. Columns run from seven flats through seven sharps.
// The C/11 entry corrects the reference table: C shifted up one semitone is
// D-flat, not F-sharp. Every entry must retain the transposed tonic.
var transposedKeySignatures = [12][15]int8{
	{-7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7},
	{-2, -1, 0, 1, 2, 3, 4, 5, 6, 7, -4, -3, -2, -1, 0},
	{3, 4, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5},
	{-4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, -4, -3, -2},
	{1, 2, 3, 4, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3},
	{-6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, -4},
	{-1, 0, 1, 2, 3, 4, -7, 6, 7, -4, -3, -2, -1, 0, 1},
	{4, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6},
	{-3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, -4, -3, -2, -1},
	{2, 3, 4, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2, 3, 4},
	{-5, -4, -3, -2, -1, 0, 1, 2, 3, 4, 5, 6, 7, -4, -3},
	{0, 1, 2, 3, 4, -7, -6, -5, -4, -3, -2, -1, 0, 1, 2},
}

// GP3–5 store the MIDI program but no written transposition. These are
// Guitar Pro 8's import defaults for the 128 zero-based programs. Resolve
// them once at import so a later instrument change cannot retune a score.
func legacyDisplayTransposition(program int32) int32 {
	switch program {
	case 8, 12, 13, 47, 108, 112, 113, 115, 116, 117, 118, 119, 127:
		return 12
	case 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 43, 120:
		return -12
	case 56, 59, 64:
		return -2
	case 58, 65:
		return -9
	case 60, 69:
		return -7
	case 61, 62, 63:
		return -3
	case 66:
		return -14
	case 67:
		return -21
	case 121, 122, 123, 124, 125, 126:
		return -5
	default:
		return 0
	}
}

// In GP6 written-key mode the first transposed guitar or bass tuning
// sets the score key. A dropped lowest string retains the upper shift.
func gp6TuningShift(song *Song) int {
	for i := range song.Tracks {
		t := &song.Tracks[i]
		if t.PercussionTrack {
			continue
		}
		for _, staff := range t.Staves {
			var standard []int
			switch len(staff.Strings) {
			case 6:
				standard = []int{64, 59, 55, 50, 45, 40}
			case 4:
				standard = []int{43, 38, 33, 28}
			default:
				continue
			}
			shift := int(staff.Strings[0].Value) - standard[0]
			for j, s := range staff.Strings {
				offset := int(s.Value) - standard[j]
				if offset != shift && (j != len(standard)-1 || offset != shift-2) {
					shift = 0
					break
				}
			}
			if shift%12 != 0 {
				return shift
			}
		}
	}
	return 0
}

// Count in fifths, choosing the flat spelling in a neutral or flat key.
func gp6ConcertKey(key int8, shift int) int8 {
	if shift == 0 || key < -7 || key > 7 {
		return key
	}
	count := (int(key) + 7*(shift%12)) % 12
	low := -7
	if key > 0 {
		low = -4
	}
	if count < low {
		count += 12
	}
	if count >= low+12 {
		count -= 12
	}
	return int8(count)
}

func transposeKeySignature(key KeySignature, pitch int32) KeySignature {
	if key.Key < -7 || key.Key > 7 {
		return key
	}
	semitone := pitch % 12
	if semitone < 0 {
		semitone += 12
	}
	key.Key = transposedKeySignatures[semitone][int(key.Key)+7]
	return key
}

func soundingNoteMIDI(staff *Staff, note *Note) int64 {
	midi := int64(note.Value)
	if note.String > 0 && int(note.String) <= len(staff.Strings) {
		midi += int64(staff.Strings[int(note.String)-1].Value) + int64(staff.CapoFret) + partialCapoOffset(staff, note)
	}
	return midi - int64(staff.TranspositionPitch)
}

func gp8Transpose(pitch int32) gpifTranspose {
	value := int64(pitch)
	octave := value / 12
	if value < 0 && value%12 != 0 {
		octave--
	}
	return gpifTranspose{Chromatic: value - octave*12, Octave: octave}
}

func gpifNominalKeyPitch(name string) (int32, bool) {
	if name == "Neutral" {
		return 0, true
	}
	names := [...]string{"C", "Db", "D", "Eb", "E", "F", "Gb", "G", "Ab", "A", "Bb", "B"}
	for index, candidate := range names {
		if name == candidate {
			return int32(index), true
		}
	}
	return 0, false
}

func gpifAuditTrackTransposition(context *parseContext, track gpifTrack, path string) {
	if context == nil || track.PartSounding == nil {
		return
	}
	location := ParseLocation{TrackID: track.ID}
	displayPitch := track.PartSounding.TranspositionPitch
	if track.Transpose != nil {
		transpose, err := checkedGPIFTransposition(track.Transpose.Chromatic, track.Transpose.Octave)
		if err == nil && int64(transpose) != displayPitch {
			context.add(diagnosticSource("GPIF.Track.Transposition.ConflictingValues", "transposition", ParseDiagnosticLossyProjection), ParseDiagnostic{
				SourcePath: path + "/PartSounding/TranspositionPitch", ObjectID: track.ID, Location: location,
				Reason: fmt.Sprintf("PartSounding pitch %d conflicts with authoritative Transpose pitch %d", displayPitch, transpose),
			})
		}
	}
	if track.PartSounding.NominalKey == "" {
		return
	}
	nominalPitch, ok := gpifNominalKeyPitch(track.PartSounding.NominalKey)
	if !ok {
		context.add(diagnosticSource("GPIF.Track.PartSounding.NominalKey.InvalidValue", "transposition", ParseDiagnosticUnsupportedFeature), ParseDiagnostic{
			SourcePath: path + "/PartSounding/NominalKey", ObjectID: track.ID, Location: location,
			Reason: fmt.Sprintf("nominal key %q is not recognized", track.PartSounding.NominalKey),
		})
		return
	}
	if track.Transpose == nil {
		return
	}
	transpose, err := checkedGPIFTransposition(track.Transpose.Chromatic, track.Transpose.Octave)
	if err != nil {
		return
	}
	semitone := int64(transpose % 12)
	if semitone < 0 {
		semitone += 12
	}
	if int64(nominalPitch) != semitone {
		context.add(diagnosticSource("GPIF.Track.PartSounding.NominalKey.Conflict", "transposition", ParseDiagnosticLossyProjection), ParseDiagnostic{
			SourcePath: path + "/PartSounding/NominalKey", ObjectID: track.ID, Location: location,
			Reason: fmt.Sprintf("PartSounding nominal key %q conflicts with authoritative Transpose pitch %d", track.PartSounding.NominalKey, transpose),
		})
	}
}
