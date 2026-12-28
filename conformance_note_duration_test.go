// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/binary"
	"encoding/xml"
	"math"
	"reflect"
	"testing"
)

type noteDurationTrillFact struct {
	Track, Staff, Bar, Voice, Beat, Note                   int
	Duration, Dots, Numerator, Denominator, Start, Length  int
	Fret, String                                           int
	Percent                                                float64
	TieOrigin, TieDestination, LetRing, PalmMute, Staccato bool
	TrillFret, TrillDuration                               int
}

func TestConformanceNoteDurationPercentLoss(t *testing.T) {
	runConformanceNoteDurationPercentLoss(newConformanceRun(t))
}
func runConformanceNoteDurationPercentLoss(run *conformanceRun) {
	t := run.t
	legacy := parseTestFixture(t, "testdata/gp5/other-effects.gp5")
	n := &legacy.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	run.Preserved("Note.DurationPercent", n.DurationPercent, float32(.75))
	converted, err := Parse(mustStringNumberExport(t, legacy))
	if err != nil {
		t.Fatal(err)
	}
	run.Field("Note.DurationPercent", converted.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].DurationPercent, float32(1))
	for _, value := range []float32{.5, .75, 1} {
		song := conformanceDurationPercentSong(t, value)
		source := song.Tracks[0].Measures[0].Voices[0].Beats
		run.Preserved("Note.DurationPercent", source[1].Notes[0].DurationPercent, value)
		codes := []string{}
		if value != 1 {
			codes = append(codes, "gp8.omit.note-duration-percent")
		}
		data, report := assertConsumerLossPolicy(t, song, codes)
		run.Report("M09-DURATION-PERCENT-LOSS", reportCodes(report), codes)
		if value != 1 && (report.Entries[0].Disposition != ExportDispositionOmitted || report.Entries[0].Location != (ScoreLocation{Beat: 1})) {
			t.Fatalf("loss owner %#v", report)
		}
		parsed, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		beats := parsed.Tracks[0].Measures[0].Voices[0].Beats
		for i := 1; i <= 2; i++ {
			note := beats[i].Notes[0]
			run.Field("Note.DurationPercent", note.DurationPercent, float32(1))
			run.Preserved("Beat.Duration", beats[i].Duration, source[i].Duration)
			run.Derived("Beat.ExactStart", beats[i].ExactStart, source[i].ExactStart)
			run.Preserved("Note.Kind", note.Kind, source[i].Notes[0].Kind)
			run.Preserved("Note.TieOrigin", note.TieOrigin, source[i].Notes[0].TieOrigin)
			run.Preserved("NoteEffect.LetRing", note.Effect.LetRing, true)
		}
		assertNoteTargetRhythmWire(run, data)
		source[1].Notes[0].Effect.LetRing = false
		codes = []string{}
		data, report = assertConsumerLossPolicy(t, song, codes)
		run.Report("M09-DURATION-PERCENT-LOSS", reportCodes(report), codes)
		doc := conformanceWireDocument(t, data)
		var want *float64
		if value != 1 {
			want = ptrTo(float64(value))
		}
		run.Wire("gpifNote.Duration", doc.Notes.Notes[0].Duration, want)
		got, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		run.Preserved("Note.DurationPercent", got.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].DurationPercent, value)
	}
}
func conformanceNoteTargetSong(t *testing.T) *Song {
	t.Helper()
	song := semanticExportProbeSong(t)
	beat := song.Tracks[0].Measures[0].Voices[0].Beats[0]
	beat.Duration = Duration{Value: 8, Dotted: true, TupletEnters: 3, TupletTimes: 2}
	beat.Notes[0].Effect.LetRing = true
	song.Tracks[0].Measures[0].Voices[0].Beats = []Beat{{Duration: defaultDuration(), Status: BeatStatusRest, Dynamics: Forte}, beat}
	return song
}
func conformanceDurationPercentSong(t *testing.T, value float32) *Song {
	t.Helper()
	song := conformanceNoteTargetSong(t)
	voice := &song.Tracks[0].Measures[0].Voices[0]
	voice.Beats[1].Notes[0].DurationPercent = value
	voice.Beats[1].Notes[0].TieOrigin = true
	voice.Beats = append(voice.Beats, Beat{Duration: defaultDuration(), Status: BeatStatusNormal, Dynamics: Forte, Notes: []Note{{Value: 3, String: 1, Kind: NoteTypeTie, Velocity: Forte, DurationPercent: 1, Effect: NoteEffect{LetRing: true}}}})
	finalizeNoteTargetSong(t, song)
	return song
}
func finalizeNoteTargetSong(t *testing.T, song *Song) {
	t.Helper()
	if err := FinalizeSong(song); err != nil {
		t.Fatal(err)
	}
	if ds := ValidateSong(song); len(ds) != 0 {
		t.Fatalf("invalid target-limit input %#v", ds)
	}
}
func assertNoteTargetRhythmWire(run *conformanceRun, data []byte) {
	t := run.t
	var doc struct {
		Beats []struct {
			Rhythm struct {
				Ref string `xml:"ref,attr"`
			}
		} `xml:"Beats>Beat"`
		Rhythms []struct {
			ID        string `xml:"id,attr"`
			NoteValue string
			Dot       *struct {
				Count int `xml:"count,attr"`
			} `xml:"AugmentationDot"`
			Tuplet *struct {
				Num int `xml:"num,attr"`
				Den int `xml:"den,attr"`
			} `xml:"PrimaryTuplet"`
		} `xml:"Rhythms>Rhythm"`
	}
	if err := xml.Unmarshal(conformanceBarreGPIF(t, data), &doc); err != nil {
		t.Fatal(err)
	}
	ref := doc.Beats[1].Rhythm.Ref
	for _, rhythm := range doc.Rhythms {
		if rhythm.ID != ref {
			continue
		}
		run.Wire("gpifRhythm.NoteValue", rhythm.NoteValue, "Eighth")
		if rhythm.Dot == nil || rhythm.Tuplet == nil {
			t.Fatal("lost dotted tuplet rhythm")
		}
		run.Wire("gpifAugDot.Count", rhythm.Dot.Count, 1)
		run.Wire("gpifTuplet.Num", rhythm.Tuplet.Num, 3)
		run.Wire("gpifTuplet.Den", rhythm.Tuplet.Den, 2)
		return
	}
	t.Fatal("missing target rhythm")
}
func TestAlphaTabNoteDurationPercentLoss(t *testing.T) {
	for _, value := range []float32{.5, .75, 1} {
		song := conformanceDurationPercentSong(t, value)
		data, _, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		var facts []noteDurationTrillFact
		readAlphaTabOracleFacts(t, "--note-duration-trill", writeConformanceFixture(t, data), &facts)
		want := []noteDurationTrillFact{
			{Beat: 1, Duration: 8, Dots: 1, Numerator: 3, Denominator: 2, Start: 960, Length: 480, Fret: 3, String: 6, Percent: 1, TieOrigin: true, LetRing: true, TrillFret: -1, TrillDuration: 32},
			{Beat: 2, Duration: 4, Numerator: -1, Denominator: -1, Start: 1440, Length: 960, Fret: 3, String: 6, Percent: 1, TieDestination: true, LetRing: true, TrillFret: -1, TrillDuration: 32},
		}
		if !reflect.DeepEqual(facts, want) {
			t.Fatalf("fraction %v raw GPIF consumer %#v want %#v", value, facts, want)
		}
		song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.LetRing = false
		want[0].LetRing = false
		var custom []noteDurationTrillFact
		readAlphaTabOracleFacts(t, "--note-duration-trill", writeConformanceFixture(t, mustStringNumberExport(t, song)), &custom)
		if !reflect.DeepEqual(custom, want) {
			t.Fatalf("duration %g consumer values %+v, want %+v", value, custom, want)
		}

	}
}

func TestBinaryNoteDurationBounds(t *testing.T) {
	for _, tc := range []struct {
		raw   float64
		valid bool
	}{
		{0, true}, {2.0 / 3, true}, {2, true}, {math.MaxFloat32, true}, {math.SmallestNonzeroFloat32, true},
		{-1, false}, {math.Inf(1), false}, {math.NaN(), false}, {math.MaxFloat64, false}, {math.SmallestNonzeroFloat64, false},
	} {
		var data [9]byte
		binary.LittleEndian.PutUint64(data[:], math.Float64bits(tc.raw))
		var note Note
		err := new(Song).readNoteV5(newCursor(data[:]), &note, GuitarString{}, 0, 1)
		if (err == nil) != tc.valid || tc.valid && note.DurationPercent != float32(tc.raw) {
			t.Errorf("duration %g: %g, %v", tc.raw, note.DurationPercent, err)
		}
	}
}

func TestPlaybackDurationPrecision(t *testing.T) {
	song := conformanceNoteTargetSong(t)
	note := &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	note.Effect.LetRing = false
	const ratio = 2.0 / 3
	var data [9]byte
	binary.LittleEndian.PutUint64(data[:], math.Float64bits(ratio))
	if err := song.readNoteV5(newCursor(data[:]), note, GuitarString{Number: 6}, 0, 1); err != nil {
		t.Fatal(err)
	}
	for _, want := range []float64{ratio, ratio, .75} {
		if want == .75 {
			note.DurationPercent = .75
		}
		out := mustStringNumberExport(t, song)
		doc := conformanceWireDocument(t, out)
		if got := doc.Notes.Notes[0].Duration; got == nil || *got != want {
			t.Fatalf("wire duration %v, want %.17g", got, want)
		}
		var err error
		song, err = Parse(out)
		if err != nil {
			t.Fatal(err)
		}
		note = &song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	}
}

func TestAlphaTabLegacyDurationPlayback(t *testing.T) {
	requireAlphaTabConformance(t)
	s := parseTestFixture(t, "testdata/gp5/other-effects.gp5")
	for _, want := range []float64{1, .625} {
		if want != 1 {
			s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].DurationPercent = float32(want)
		}
		var facts []playbackFact
		readAlphaTabOracleFacts(t, "--playback", writeConformanceFixture(t, mustStringNumberExport(t, s)), &facts)
		if len(facts) != 4 || facts[0].Duration != want || facts[1].Duration != 1 {
			t.Fatalf("expected first duration %g and full second duration: %+v", want, facts)
		}
	}
}
