// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"math"
	"slices"
	"strconv"
	"testing"
)

func TestConformanceNoteRepresentation(t *testing.T) {
	runConformanceNoteRepresentation(newConformanceRun(t))
}

func runConformanceNoteRepresentation(run *conformanceRun) {
	t := run.t
	song := semanticValidPitchedGP8Song(t)
	song.Tracks[0].Settings.Notation = true
	song.MeasureHeaders = slices.Clone(song.MeasureHeaders[:1])
	song.Tracks[0].Measures = slices.Clone(song.Tracks[0].Measures[:1])
	quarter := defaultDuration()
	notes := []Note{
		{Value: 0, String: 1, Kind: NoteTypeNormal, TieOrigin: true, Velocity: Forte, DurationPercent: 1},
		{Value: 0, String: 1, Kind: NoteTypeTie, TieOrigin: true, Velocity: Forte, DurationPercent: 1},
		{Value: 0, String: 1, Kind: NoteTypeTie, Velocity: Forte, DurationPercent: 1, Effect: NoteEffect{DeadNote: true}},
		{Value: 0, String: 0, Kind: NoteTypeNormal, Velocity: Forte, DurationPercent: 1},
		{Value: 127, String: 0, Kind: NoteTypeNormal, Velocity: Forte, DurationPercent: 1, SwapAccidentals: true},
		{Value: 5, String: 6, Kind: NoteTypeDead, Velocity: Forte, DurationPercent: 0.5},
	}
	beats := make([]Beat, len(notes))
	for index := range notes {
		beats[index] = Beat{Duration: quarter, Status: BeatStatusNormal, Notes: []Note{notes[index]}}
	}
	song.Tracks[0].Measures[0].Voices = []Voice{{Beats: beats}}
	song.Tracks[0].Staves[0].Measures = song.Tracks[0].Measures
	if err := FinalizeSong(song); err != nil {
		t.Fatal(err)
	}
	run.Preserved("Beat.Notes", len(song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes), 1)
	for index := range notes {
		note := song.Tracks[0].Measures[0].Voices[0].Beats[index].Notes[0]
		run.ClaimPrimary(claimSite("absolute-pitch", "import", "M09-NOTE-REPRESENTATION", "open and fretted end strings"), claimSite("absolute-pitch", "model", "M09-NOTE-REPRESENTATION", "open and fretted end strings")).Preserved("Note.Value", note.Value, notes[index].Value)
		run.Preserved("Note.String", note.String, notes[index].String)
		run.Preserved("Note.Kind", note.Kind, notes[index].Kind)
		run.ClaimPrimary(claimSite("ties", "import", "M09-NOTE-REPRESENTATION", "tie origin and destination"), claimSite("ties", "model", "M09-NOTE-REPRESENTATION", "tie origin and destination")).Preserved("Note.TieOrigin", note.TieOrigin, notes[index].TieOrigin)
		run.Omitted("Note.SwapAccidentals", note.SwapAccidentals, notes[index].SwapAccidentals)
		run.ClaimPrimary(claimSite("sound-duration", "import", "M09-NOTE-REPRESENTATION", "half duration percentage")).Preserved("Note.DurationPercent", note.DurationPercent, notes[index].DurationPercent)
		run.Preserved("Note.HasPercussionArticulation", note.HasPercussionArticulation, false)
		run.Preserved("Note.PercussionArticulation", note.PercussionArticulation, 0)
		run.Preserved("Note.Velocity", note.Velocity, Forte)
	}
	report := PreflightExport(song, ExportFormatGP8, ExportOptions{})
	run.ClaimReport(claimSite("absolute-pitch", "export", "M09-NOTE-REPRESENTATION", "open and fretted end strings"), claimSite("ties", "export", "M09-NOTE-REPRESENTATION", "tie origin and destination")).Report("M09-NOTE-REPRESENTATION", reportCodes(report), []string{"gp8.omit.swap-accidentals", "gp8.omit.note-duration-percent"})
	for _, code := range []string{"gp8.omit.swap-accidentals", "gp8.omit.note-duration-percent"} {
		if !hasExportCode(report, code) {
			t.Errorf("report = %#v, want %s", report.Entries, code)
		}
	}
	strictData, _, strictErr := ExportWithReport(song, ExportFormatGP8, ExportOptions{LossPolicy: ExportLossPolicy{RequirePreservation: true}})
	var lossErr *ExportLossError
	if len(strictData) != 0 || !errors.As(strictErr, &lossErr) {
		t.Fatalf("strict export = %d bytes, %v", len(strictData), strictErr)
	}
	data, _, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{LossPolicy: ExportLossPolicy{RequirePreservation: true, AllowedCodes: []string{"gp8.omit.swap-accidentals", "gp8.omit.note-duration-percent"}}})
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	gotBeats := roundTrip.Tracks[0].Measures[0].Voices[0].Beats
	for index := range notes {
		got := gotBeats[index].Notes[0]
		run.ClaimPrimary(claimSite("absolute-pitch", "export", "M09-NOTE-REPRESENTATION", "open and fretted end strings")).Field("Note.Value", got.Value, notes[index].Value)
		run.Field("Note.String", got.String, notes[index].String)
		run.Field("Note.Kind", got.Kind, notes[index].Kind)
		run.ClaimPrimary(claimSite("ties", "export", "M09-NOTE-REPRESENTATION", "tie origin and destination")).Field("Note.TieOrigin", got.TieOrigin, notes[index].TieOrigin)
		switch notes[index].Kind {
		case NoteTypeNormal:
			run.Enum("NoteType.NoteTypeNormal", got.Kind, NoteTypeNormal)
		case NoteTypeTie:
			run.Enum("NoteType.NoteTypeTie", got.Kind, NoteTypeTie)
		case NoteTypeDead:
			run.Enum("NoteType.NoteTypeDead", got.Kind, NoteTypeDead)
		}
	}
	run.Field("Note.SwapAccidentals", gotBeats[4].Notes[0].SwapAccidentals, false)
	run.ClaimPrimary(claimSite("sound-duration", "model", "M09-NOTE-REPRESENTATION", "half duration percentage")).Field("Note.DurationPercent", gotBeats[5].Notes[0].DurationPercent, float32(0.5))

	values := extractGPIFLeafText(t, data)
	wireNotes := extractNotes(t, data)
	run.Wire("gpifNotes.Notes", len(wireNotes.ids), 6)
	run.Wire("gpifNote.ID", wireNotes.ids, []string{"0", "1", "2", "3", "4", "5"})
	run.Wire("gpifNote.Properties", len(wireNotes.propertyNames) > 0, true)
	run.Wire("gpifProperties.Properties", len(wireNotes.propertyNames), 34)
	run.Wire("gpifProperty.Name", slices.Contains(wireNotes.propertyNames, "Muted"), true)
	run.Wire("gpifProperty.Fret", values["GPIF/Notes/Note/Properties/Property/Fret"], "00001275")
	run.ClaimSerialization(claimSite("absolute-pitch", "export", "M09-NOTE-REPRESENTATION", "open and fretted end strings")).Wire("gpifProperty.Number", values["GPIF/Notes/Note/Properties/Property/Number"], "646464001271045")
	run.Wire("gpifProperty.Step", values["GPIF/Notes/Note/Properties/Property/Step"], "07")
	run.Dispatch("gpifNoteToNote:p.Name", values["GPIF/Notes/Note/Properties/Property/Step"], "07")
	run.Wire("gpifProperty.String", values["GPIF/Notes/Note/Properties/Property/String"], "5550")
	run.Wire("gpifBeat.Notes", values["GPIF/Beats/Beat/Notes"], "012345")
	run.ClaimSerialization(claimSite("ties", "export", "M09-NOTE-REPRESENTATION", "tie origin and destination")).Wire("gpifNote.Tie", len(wireNotes.ties), 3)
	run.Wire("gpifTie.Origin", []bool{wireNotes.ties[0][0], wireNotes.ties[1][0], wireNotes.ties[2][0]}, []bool{true, true, false})
	run.Wire("gpifTie.Destination", []bool{wireNotes.ties[0][1], wireNotes.ties[1][1], wireNotes.ties[2][1]}, []bool{false, true, true})
}

type conformanceNoteWireNotes struct {
	ids           []string
	propertyNames []string
	ties          [][2]bool
}

func extractNotes(t *testing.T, data []byte) conformanceNoteWireNotes {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var source io.ReadCloser
	for _, file := range archive.File {
		if file.Name == "Content/score.gpif" {
			source, err = file.Open()
			if err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if source == nil {
		t.Fatal("GP8 archive has no score.gpif")
	}
	defer source.Close()
	decoder := xml.NewDecoder(source)
	var result conformanceNoteWireNotes
	inNotes := false
	for {
		token, decodeErr := decoder.Token()
		if errors.Is(decodeErr, io.EOF) {
			return result
		}
		if decodeErr != nil {
			t.Fatal(decodeErr)
		}
		switch value := token.(type) {
		case xml.StartElement:
			switch value.Name.Local {
			case "Notes":
				inNotes = true
			case "Note":
				if inNotes {
					for _, attribute := range value.Attr {
						if attribute.Name.Local == "id" {
							result.ids = append(result.ids, attribute.Value)
						}
					}
				}
			case "Property":
				if inNotes {
					for _, attribute := range value.Attr {
						if attribute.Name.Local == "name" {
							result.propertyNames = append(result.propertyNames, attribute.Value)
						}
					}
				}
			case "Tie":
				if inNotes {
					tie := [2]bool{}
					for _, attribute := range value.Attr {
						parsed, _ := strconv.ParseBool(attribute.Value)
						switch attribute.Name.Local {
						case "origin":
							tie[0] = parsed
						case "destination":
							tie[1] = parsed
						}
					}
					result.ties = append(result.ties, tie)
				}
			}
		case xml.EndElement:
			if value.Name.Local == "Notes" {
				inNotes = false
			}
		}
	}
}

func TestConformanceNoteValidation(t *testing.T) {
	runConformanceNoteValidation(newConformanceRun(t))
}

func runConformanceNoteValidation(run *conformanceRun) {
	t := run.t
	for _, test := range []struct {
		name   string
		mutate func(*Note)
		want   string
	}{
		{name: "negative duration percent", mutate: func(note *Note) { note.DurationPercent = -0.1 }, want: "duration percent"},
		{name: "NaN duration percent", mutate: func(note *Note) { note.DurationPercent = float32(math.NaN()) }, want: "duration percent"},
		{name: "infinite duration percent", mutate: func(note *Note) { note.DurationPercent = float32(math.Inf(1)) }, want: "duration percent"},
		{name: "negative string", mutate: func(note *Note) { note.String = -1 }, want: "string"},
		{name: "string overflow", mutate: func(note *Note) { note.String = 7 }, want: "string"},
		{name: "rest note", mutate: func(note *Note) { note.Kind = NoteTypeRest }, want: "note kind"},
		{name: "unknown note kind", mutate: func(note *Note) { note.Kind = NoteType(9) }, want: "note kind"},
	} {
		t.Run(test.name, func(t *testing.T) {
			song := semanticValidPitchedGP8Song(t)
			song.Tracks[0].Settings.Notation = true
			note := &song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
			test.mutate(note)
			report := PreflightExport(song, ExportFormatGP8, ExportOptions{})
			rejected := slices.ContainsFunc(report.Entries, func(entry ExportReportEntry) bool { return entry.Disposition == ExportDispositionRejected })
			if !rejected {
				t.Fatalf("report = %#v, want rejected %s", report.Entries, test.want)
			}
			if test.name == "rest note" {
				run.Enum("NoteType.NoteTypeRest", rejected, true)
			}
		})
	}

	unbound := semanticValidPitchedGP8Song(t)
	unbound.Tracks[0].Settings.Notation = true
	note := &unbound.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	note.Kind = NoteTypeTie
	note.TieOrigin = false
	if diagnostics := ValidateSong(unbound); !slices.ContainsFunc(diagnostics, func(diagnostic ScoreDiagnostic) bool { return diagnostic.Code == "score.note.tie-destination" }) {
		t.Fatalf("unbound tie diagnostics = %#v, want tie destination diagnostic", diagnostics)
	}
	if _, _, err := ExportWithReport(unbound, ExportFormatGP8, ExportOptions{}); err != nil {
		t.Fatalf("encoding an excerpt tie: %v", err)
	}
}

const legacyTieFixture = "testdata/gp5/beat-text-lyrics.gp5"

func TestConformanceLegacyTiePitch(t *testing.T) {
	runConformanceLegacyTiePitch(newConformanceRun(t))
}

func runConformanceLegacyTiePitch(run *conformanceRun) {
	long := parseTestFixture(run.t, "testdata/gp5/canon.gp5")
	for m := 211; m <= 220; m++ {
		for _, beat := range long.Tracks[2].Measures[m].Voices[0].Beats {
			held := beat.Notes[0]
			run.Field("Note.Kind", held.Kind, NoteTypeTie)
			run.Field("Note.TieOrigin", held.TieOrigin, true)
			run.Field("Note.Value", held.Value, int16(10))
		}
	}
	song := parseTestFixture(run.t, legacyTieFixture)
	data, err := Export(song, ExportFormatGP8)
	if err != nil {
		run.t.Fatal(err)
	}
	roundTrip, err := Parse(data)
	if err != nil {
		run.t.Fatal(err)
	}
	for _, score := range []*Song{song, roundTrip} {
		beats := score.Tracks[0].Measures[7].Voices[0].Beats
		origin := beats[1].Notes[0]
		for _, beat := range beats[2:4] {
			dest := beat.Notes[0]
			run.Field("Note.Kind", dest.Kind, NoteTypeTie)
			run.Field("Note.String", dest.String, origin.String)
			run.Field("Note.Value", dest.Value, origin.Value)
		}
	}
}

func TestAlphaTabLegacyTiePitch(t *testing.T) {
	requireAlphaTabConformance(t)
	long := parseTestFixture(t, "testdata/gp5/canon.gp5")
	var held []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, long)), &held)
	countHeld := 0
	for _, n := range held {
		if n.Track == 2 && n.Bar >= 211 && n.Bar <= 220 && n.Fret == 10 && n.MIDI == 69 {
			countHeld++
		}
	}
	if countHeld != 20 {
		t.Fatalf("long tie retained %d of 20 beats", countHeld)
	}
	song := parseTestFixture(t, legacyTieFixture)
	data, err := Export(song, ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{legacyTieFixture, writeConformanceFixture(t, data)} {
		var facts []accidentalFact
		readAlphaTabOracleFacts(t, "--accidental-facts", path, &facts)
		count := 0
		for _, fact := range facts {
			if fact.Track != 0 || fact.Staff != 0 || fact.Voice != 0 || fact.Bar != 7 || fact.Beat < 1 || fact.Beat > 3 || fact.Note != 0 {
				continue
			}
			note := song.Tracks[0].Measures[7].Voices[0].Beats[fact.Beat].Notes[0]
			if fact.Fret != int(note.Value) {
				t.Errorf("tie chain fret differs at beat %d in %s", fact.Beat, path)
			}
			count++
		}
		if count != 3 {
			t.Fatalf("expected origin and two destinations in %s, got %d", path, count)
		}
	}
}

func TestAlphaTabGP6AbsolutePitch(t *testing.T) {
	requireAlphaTabConformance(t)
	const path = "testdata/gp6/full-song.gpx"
	song := parseTestFixture(t, path)
	type pitch struct{ Track, Staff, Bar, Voice, Beat, Note, MIDI int }
	read := func(path string) []pitch {
		var all []pitch
		readAlphaTabOracleFacts(t, "--accidental-facts", path, &all)
		return slices.DeleteFunc(all, func(p pitch) bool {
			return !slices.Contains([]int{0, 1, 2, 5, 8, 9}, p.Track)
		})
	}
	before := read(path)
	after := read(writeConformanceFixture(t, mustStringNumberExport(t, song)))
	if len(before) != 1487 || len(before) != len(after) {
		t.Fatalf("GP6 absolute notes: source %d output %d", len(before), len(after))
	}
	for i, p := range before {
		if p != after[i] {
			t.Fatalf("GP6 pitch %d changed from %+v to %+v", i, p, after[i])
		}
	}
	t.Logf("matched %d absolute pitches", len(before))
	flat := accidentalSong(t, NoteAccidentalFlat, 61)
	n := &flat.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	n.String, n.Value = 0, 61
	var facts []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, flat)), &facts)
	if len(facts) != 1 || facts[0].MIDI != 61 || facts[0].Mode != 5 {
		t.Fatalf("absolute spelling: %+v", facts)
	}
}

func TestGPIFAbsolutePitchBounds(t *testing.T) {
	octave := func(i int) gpifProperty { return gpifProperty{Name: "Octave", Number: &i} }
	tone := func(i int) gpifProperty { return gpifProperty{Name: "Tone", Step: &i} }
	parse := func(properties ...gpifProperty) (Note, error) {
		return gpifNoteToNote(&gpifNote{Properties: gpifProperties{Properties: properties}}, 0, false)
	}
	if n, err := parse(octave(5)); err != nil || n.Value != 60 {
		t.Fatalf("zero tone: %d, %v", n.Value, err)
	}
	if n, err := parse(tone(7), octave(10)); err != nil || n.Value != 127 {
		t.Fatalf("high pitch: %d, %v", n.Value, err)
	}
	for _, properties := range [][]gpifProperty{
		{octave(-1)}, {octave(11)}, {octave(10), tone(8)}, {tone(5)}, {octave(4), tone(-1)}, {octave(4), tone(12)}, {octave(1), octave(2)}, {octave(1), tone(3), tone(4)},
		{octave(5), {Name: "Midi", Number: ptrTo(61)}},
		{octave(5), {Name: "Fret", Fret: ptrTo(60)}, {Name: "Midi", Number: ptrTo(61)}},
		{octave(5), {Name: "Midi", Number: ptrTo(61)}, {Name: "Fret", Fret: ptrTo(60)}},
	} {
		if _, err := parse(properties...); err == nil {
			t.Errorf("accepted inconsistent absolute pitch %+v", properties)
		}
	}
}
