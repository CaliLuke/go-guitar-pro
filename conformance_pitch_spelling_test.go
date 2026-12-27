// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/xml"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type accidentalCase struct {
	mode              NoteAccidentalMode
	enum, step, token string
	midi              int16
	octave, consumer  int
}

func accidentalCases() []accidentalCase {
	return []accidentalCase{
		{NoteAccidentalDefault, "NoteAccidentalDefault", "C", "#", 61, 5, 3},
		{NoteAccidentalNatural, "NoteAccidentalNatural", "C", "", 60, 5, 2},
		{NoteAccidentalSharp, "NoteAccidentalSharp", "C", "#", 61, 5, 3},
		{NoteAccidentalDoubleSharp, "NoteAccidentalDoubleSharp", "C", "x", 62, 5, 4},
		{NoteAccidentalFlat, "NoteAccidentalFlat", "D", "b", 61, 5, 5},
		{NoteAccidentalDoubleFlat, "NoteAccidentalDoubleFlat", "D", "bb", 60, 5, 6},
		{NoteAccidentalSharp, "NoteAccidentalSharp", "B", "#", 60, 4, 3},
		{NoteAccidentalFlat, "NoteAccidentalFlat", "C", "b", 71, 6, 5},
	}
}
func accidentalSong(t *testing.T, mode NoteAccidentalMode, midi int16) *Song {
	t.Helper()
	song := conformanceCurveSong(t)
	note := &song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	song.Tracks[0].Staves[0].Strings[0].Value = 60
	note.String = 1
	note.Value = midi - 60
	note.AccidentalMode = mode
	return song
}
func TestConformancePitchSpelling(t *testing.T) { runConformancePitchSpelling(newConformanceRun(t)) }
func runConformancePitchSpelling(run *conformanceRun) {
	assertPitchSpellingBounds(run)
	assertGP6DirectSpellings(run)
	t := run.t
	graceSong := accidentalSong(t, NoteAccidentalFlat, 61)
	graceSong.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces = []GraceEffect{{Duration: 32, Velocity: Forte, AccidentalMode: NoteAccidentalNatural}}
	reopened, err := Parse(mustStringNumberExport(t, graceSong))
	if err != nil {
		t.Fatal(err)
	}
	run.Preserved("GraceEffect.AccidentalMode", reopened.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces[0].AccidentalMode, NoteAccidentalNatural)
	for _, test := range accidentalCases() {
		song := accidentalSong(t, test.mode, test.midi)
		note := song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
		run.Field("Note.AccidentalMode", note.AccidentalMode, test.mode)
		data, report := assertConsumerLossPolicy(t, song, []string{})
		run.Report("M09-PITCH-SPELLING", reportCodes(report), []string{})
		var doc struct {
			Notes struct {
				Notes []struct {
					Properties struct {
						Properties []struct {
							Name  string `xml:"name,attr"`
							Pitch *struct {
								Step       string
								Accidental *string
								Octave     int
							}
						} `xml:"Property"`
					}
				} `xml:"Note"`
			}
		}
		if err := xml.Unmarshal(readCurveGPIF(t, data), &doc); err != nil {
			t.Fatal(err)
		}
		found := false
		for _, p := range doc.Notes.Notes[0].Properties.Properties {
			if p.Name != "TransposedPitch" {
				continue
			}
			found = true
			if p.Pitch == nil || p.Pitch.Accidental == nil {
				t.Fatal("missing explicit accidental")
			}
			run.Wire("gpifProperty.Pitch", p.Pitch.Step, test.step)
			run.Wire("gpifPitch.Step", p.Pitch.Step, test.step)
			run.Wire("gpifPitch.Accidental", *p.Pitch.Accidental, test.token)
			run.Wire("gpifPitch.Octave", p.Pitch.Octave, test.octave)
		}
		if !found {
			t.Fatalf("mode %v wire presence %v", test.mode, found)
		}
		parsed, err := ParseWithOptions(data, ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if len(parsed.Diagnostics) != 0 {
			t.Fatalf("authored output parse diagnostics %#v", parsed.Diagnostics)
		}
		got := parsed.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
		wantMode := test.mode
		if wantMode == NoteAccidentalDefault {
			wantMode = NoteAccidentalSharp
		}
		run.Normalized("Note.AccidentalMode", got.AccidentalMode, wantMode)
		run.Enum("NoteAccidentalMode."+test.enum, got.AccidentalMode, wantMode)
		run.Field("Note.Value", got.Value, test.midi-60)
	}
	for _, reverse := range []bool{false, true} {
		result, err := ParseWithOptions(pitchSpellingSource(t, reverse), ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		run.Dispatch("gpifAuthoredAccidental:p.Name", result.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode, NoteAccidentalFlat)
		run.Dispatch("gpifAuditNoteSpelling:property.Name", result.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode, NoteAccidentalFlat)
		codes := make([]string, len(result.Diagnostics))
		for i, d := range result.Diagnostics {
			codes[i] = d.Code
		}
		run.Dispatch("gpifAuditNoteProperty:property.Name", codes, []string{"GPIF.Note.Pitch.Authority"})
	}
	song := accidentalSong(t, NoteAccidentalFlat, 61)
	song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].SwapAccidentals = true
	_, report := assertConsumerLossPolicy(t, song, []string{"gp8.omit.swap-accidentals"})
	run.Omitted("Note.SwapAccidentals", song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].SwapAccidentals, true)
	run.Report("M09-PITCH-SWAP-COMPATIBILITY", reportCodes(report), []string{"gp8.omit.swap-accidentals"})
}

func TestGPIFPitchSpellingAuthority(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		source := pitchSpellingSource(t, reverse)
		result, err := ParseWithOptions(source, ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		note := result.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
		if note.AccidentalMode != NoteAccidentalFlat || note.Value != 1 {
			t.Fatalf("property authority %#v", note)
		}
		if len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GPIF.Note.Pitch.Authority" {
			t.Fatalf("authority diagnostics %#v", result.Diagnostics)
		}
		// Editing the imported typed value and clearing it each control export.
		for _, mode := range []NoteAccidentalMode{NoteAccidentalSharp, NoteAccidentalDefault} {
			song := accidentalSong(t, mode, 61)
			song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0] = note
			song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode = mode
			data, _ := assertConsumerLossPolicy(t, song, []string{})
			parsed, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			want := mode
			if want == NoteAccidentalDefault {
				want = NoteAccidentalSharp
			}
			if got := parsed.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode; got != want {
				t.Fatalf("edited mode %v want %v", got, want)
			}
		}
	}
}
func pitchSpellingSource(t *testing.T, reverse bool) []byte {
	t.Helper()
	base, err := Export(accidentalSong(t, NoteAccidentalDefault, 61), ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	concert := `<Property name="ConcertPitch"><Pitch><Step>C</Step><Accidental>#</Accidental><Octave>5</Octave></Pitch></Property>`
	transposed := `<Property name="TransposedPitch"><Pitch><Step>D</Step><Accidental>b</Accidental><Octave>5</Octave></Pitch></Property>`
	if reverse {
		concert, transposed = transposed, concert
	}
	return rewriteConformanceGPIF(t, base, func(gpif string) string { return replaceFirstNotePitch(t, gpif, concert+transposed) })
}

type accidentalFact struct{ Track, Staff, Bar, Voice, Beat, Note, Mode, MIDI, Display, Fret, String, Articulation, PercussionMIDI int }

func assertGP6DirectSpellings(run *conformanceRun) {
	t := run.t
	raw, err := os.ReadFile("testdata/gp6/chords.gpx")
	if err != nil {
		t.Fatal(err)
	}
	files, err := gpxReadFiles(raw)
	if err != nil {
		t.Fatal(err)
	}
	var doc gpifDocument
	if err = xml.Unmarshal(files["score.gpif"], &doc); err != nil {
		t.Fatal(err)
	}
	var tokens []string
	for _, n := range doc.Notes.Notes {
		if n.Accidental != nil {
			tokens = append(tokens, *n.Accidental)
		}
	}
	run.Wire("gpifNote.Accidental", tokens, []string{"Flat", "Flat", "Sharp", "Sharp"})
	song, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	run.Field("Note.AccidentalMode", song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[1].AccidentalMode, NoteAccidentalFlat)
	malformed := strings.Replace(string(files["score.gpif"]), "<Accidental>Flat", "<Accidental>Other", 1)
	result, err := ParseWithOptions(conformanceGPIFArchive(t, malformed), ParseOptions{})
	if err != nil || conformanceSourceAuditDiagnosticByCode(result.Diagnostics, "GPIF.Note.Pitch.Invalid") == nil {
		t.Fatalf("unrecognized accidental: %v", err)
	}
}

func TestAlphaTabPitchSpelling(t *testing.T) {
	requireAlphaTabConformance(t)
	legacy := parseTestFixture(t, "testdata/gp6/chords.gpx")
	var direct []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, legacy)), &direct)
	if !slices.ContainsFunc(direct, func(n accidentalFact) bool {
		return n.Bar == 0 && n.Beat == 1 && n.Note == 1 && n.Mode == 5 && n.MIDI == 51
	}) {
		t.Fatal("missing GP6 flat in export")
	}
	for _, test := range accidentalCases() {
		data, _ := assertConsumerLossPolicy(t, accidentalSong(t, test.mode, test.midi), []string{})
		var facts []accidentalFact
		readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &facts)
		if len(facts) != 1 || facts[0].Mode != test.consumer || facts[0].MIDI != int(test.midi) || facts[0].Display != int(test.midi) {
			t.Fatalf("raw %s facts %#v", test.enum, facts)
		}
	}
	for _, reverse := range []bool{false, true} {
		var facts []accidentalFact
		readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, pitchSpellingSource(t, reverse)), &facts)
		if len(facts) != 1 || facts[0].Mode != 5 || facts[0].MIDI != 61 {
			t.Fatalf("source priority %#v", facts)
		}
	}
	source, err := os.ReadFile("testdata/gp5/No Wah.gp5")
	if err != nil {
		t.Fatal(err)
	}
	song, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	data, err := Export(song, ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	var before, after []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", "testdata/gp5/No Wah.gp5", &before)
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &after)
	if len(before) == 0 || len(after) == 0 || before[0].Mode != 0 || after[0].Mode != before[0].Mode || before[0].MIDI != after[0].MIDI {
		t.Fatalf("No Wah default spelling source %#v output %#v", before, after)
	}
}

func TestPitchSpellingContextPolicies(t *testing.T) {
	runConformancePitchSpellingContexts(newConformanceRun(t))
}
func runConformancePitchSpellingContexts(run *conformanceRun) {
	assertNumberedPitch(run)
	t := run.t
	drums := parseTestFixture(t, "testdata/gp7/drum-tabs.gp")
	first := drums.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	run.Dispatch("gpifPercussionPlaceholder:property.Name", first.percussionPitchPlaceholder, true)
	run.Dispatch("gpifPercussionPlaceholder:property.Name", gpifPercussionPlaceholder([]gpifProperty{
		{Name: "TransposedPitch", Pitch: &gpifPitch{Step: "C", Octave: -1, Accidental: ptrTo("")}},
	}), false)
	for _, kind := range []string{"natural harmonic", "matched harmonic", "fractional harmonic", "sounding transposition", "absolute note", "percussion"} {
		s, want, _ := accidentalContextSong(t, kind)
		note := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
		data, report := assertConsumerLossPolicy(t, s, want)
		run.Report("M09-PITCH-CONTEXT", reportCodes(report), want)
		run.Wire("gpifProperty.Pitch", strings.Contains(string(readCurveGPIF(t, data)), "TransposedPitch"), kind != "percussion")
		expectedMode := NoteAccidentalNatural
		if kind == "matched harmonic" || kind == "fractional harmonic" {
			expectedMode = NoteAccidentalFlat
		}
		run.Field("Note.AccidentalMode", note.AccidentalMode, expectedMode)
		if len(report.Entries) > 0 && report.Entries[len(report.Entries)-1].Location != (ScoreLocation{}) {
			t.Fatalf("context loss location %#v", report)
		}
	}
}
func accidentalContextSong(t *testing.T, kind string) (*Song, []string, int) {
	t.Helper()
	s := accidentalSong(t, NoteAccidentalNatural, 60)
	note := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	want := []string{"gp8.omit.note-accidental-context"}
	consumerMIDI := 60
	switch kind {
	case "matched harmonic", "fractional harmonic":
		s.Tracks[0].Staves[0].Strings[0].Value = 56
		note.Value, note.AccidentalMode = 5, NoteAccidentalFlat
		note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeNatural, Fret: ptrTo(int8(5))}
		if kind == "fractional harmonic" {
			s.Tracks[0].Staves[0].Strings[0].Value = 59
			note.Value = 2
			note.Effect.Harmonic.FretFloat = ptrTo(2.4)
			note.Effect.Harmonic.Fret = ptrTo(int8(2))
		}
		want, consumerMIDI = []string{}, 61
	case "natural harmonic":
		fret := 12.0
		note.Effect.Harmonic = &HarmonicEffect{Kind: HarmonicTypeNatural, FretFloat: &fret}
	case "sounding transposition":
		s.Tracks[0].Staves[0].TranspositionPitch = 1
		want = []string{"gp8.omit.staff-sounding-transposition", "gp8.omit.note-accidental-context"}
	case "absolute note":
		note.String = 0
		note.Value = 60
		want = []string{}
		consumerMIDI = 60
	case "percussion":
		s.Tracks[0].PercussionTrack = true
		s.Tracks[0].Staves[0].PercussionTrack = true
		note.String = 0
		note.Value = 38
		consumerMIDI = 38
	default:
		t.Fatalf("unknown context %s", kind)
	}
	return s, want, consumerMIDI
}
func TestAlphaTabPitchSpellingContexts(t *testing.T) {
	requireAlphaTabConformance(t)
	for _, kind := range []string{"natural harmonic", "matched harmonic", "fractional harmonic", "sounding transposition", "absolute note", "percussion"} {
		song, codes, midi := accidentalContextSong(t, kind)
		data, _ := assertConsumerLossPolicy(t, song, codes)
		var facts []accidentalFact
		readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &facts)
		wantMode := 2
		if kind == "matched harmonic" || kind == "fractional harmonic" {
			wantMode = 5
		}
		if kind == "percussion" {
			wantMode = 0
		}
		if len(facts) != 1 || facts[0].Mode != wantMode || facts[0].MIDI != midi || (kind == "percussion" && (facts[0].Articulation != 0 || facts[0].PercussionMIDI != 38)) {
			t.Fatalf("context %s raw consumer %#v", kind, facts)
		}
	}
}

func TestPitchSpellingDisplayContext(t *testing.T) {
	// C# sounding pitch becomes written Eb after the explicit display offset.
	s := accidentalSong(t, NoteAccidentalFlat, 61)
	staff := &s.Tracks[0].Staves[0]
	staff.DisplayTranspositionPitch = -2
	for i := range staff.Measures {
		staff.Measures[i].KeySignature = transposeKeySignature(s.MeasureHeaders[i].KeySignature, -2)
	}
	data, report, err := ExportWithReport(s, ExportFormatGP8, ExportOptions{})
	if err != nil || len(data) == 0 {
		t.Fatalf("display spelling %#v", report)
	}
	doc := conformanceWireDocument(t, data)
	for _, p := range doc.Notes.Notes[0].Properties.Properties {
		if p.Name == "TransposedPitch" && (p.Pitch.Step != "E" || *p.Pitch.Accidental != "b") {
			t.Fatalf("written spelling %#v", p.Pitch)
		}
	}
	requireAlphaTabConformance(t)
	var facts []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &facts)
	if len(facts) != 1 || facts[0].Mode != 5 || facts[0].MIDI != 61 || facts[0].Display != 63 {
		t.Fatalf("display raw consumer %#v", facts)
	}
}

func TestGPIFPitchSpellingInvalidSource(t *testing.T) {
	base := pitchSpellingSource(t, false)
	for _, mutation := range [][2]string{{"<Step>C</Step>", "<Step>D</Step>"}, {"<Step>D</Step>", "<Step>H</Step>"}, {"<Accidental>b</Accidental>", "<Accidental>?</Accidental>"}, {"<Octave>5</Octave>", "<Octave>12</Octave>"}} {
		data := rewriteConformanceGPIF(t, base, func(gpif string) string { return strings.Replace(gpif, mutation[0], mutation[1], 1) })
		result, err := ParseWithOptions(data, ParseOptions{Strict: true, StrictKinds: []ParseDiagnosticKind{ParseDiagnosticInvalidData}})
		if err == nil || !slices.ContainsFunc(result.Diagnostics, func(d ParseDiagnostic) bool { return d.Code == "GPIF.Note.Pitch.Invalid" }) {
			t.Fatalf("invalid spelling %v diagnostics %#v error %v", mutation, result.Diagnostics, err)
		}
	}
}

func TestPitchSpellingGraceIsolation(t *testing.T) {
	s := accidentalSong(t, NoteAccidentalFlat, 61)
	n := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	n.Effect.Graces = []GraceEffect{{Fret: 0, Duration: 32, Velocity: Forte}}
	data, _ := assertConsumerLossPolicy(t, s, []string{})
	requireAlphaTabConformance(t)
	var facts []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &facts)
	if len(facts) != 2 || facts[0].Mode != 0 || facts[0].MIDI != 60 || facts[1].Mode != 5 || facts[1].MIDI != 61 {
		t.Fatalf("owner spelling leaked to grace %#v", facts)
	}
}

func TestAlphaTabGPIFGraceSpelling(t *testing.T) {
	requireAlphaTabConformance(t)
	const path = "testdata/gp7/grace.gp"
	parsed := parseTestFixture(t, path)
	var source, after []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", path, &source)
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, parsed)), &after)
	if len(source) == 0 || !reflect.DeepEqual(source, after) {
		t.Fatalf("grace source spelling changed: %+v to %+v", source, after)
	}
}

func assertNumberedPitch(run *conformanceRun) {
	t := run.t
	result, err := ParseFileWithOptions("testdata/gp7/numbered.gp", ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if slices.ContainsFunc(result.Diagnostics, func(d ParseDiagnostic) bool {
		return (d.Code == "GPIF.Note.Pitch.Context" || d.Code == "GPIF.Note.Pitch.Invalid") && d.Location.NoteID == "14"
	}) {
		t.Fatal("numbered pitch was treated as an unsupported fret")
	}
	n := result.Song.Tracks[0].Measures[0].Voices[0].Beats[14].Notes[0]
	run.Preserved("Note.Value", n.Value, int16(37))
	run.Preserved("Note.String", n.String, int8(0))
	if n.AccidentalMode != NoteAccidentalFlat {
		t.Fatal("lost authored flat")
	}
}

func TestNegativeFretWithoutPitch(t *testing.T) {
	for _, props := range [][]gpifProperty{
		{{Name: "Fret", Fret: ptrTo(-4)}},
		{{Name: "Fret", Fret: ptrTo(-4)}, {Name: "Midi", Number: ptrTo(36)}, {Name: "Fret", Fret: ptrTo(4)}},
	} {
		if _, err := gpifNoteToNote(&gpifNote{Properties: gpifProperties{Properties: props}}, 6, false); err == nil {
			t.Fatal("accepted ambiguous negative fret")
		}
	}
}

func TestGPIFAbsentAccidentalAuthority(t *testing.T) {
	for _, explicit := range []bool{false, true} {
		base, _ := assertConsumerLossPolicy(t, accidentalSong(t, NoteAccidentalDefault, 60), []string{})
		accidental := ""
		want, rawMode := NoteAccidentalDefault, 0
		if explicit {
			accidental = "<Accidental></Accidental>"
			want, rawMode = NoteAccidentalNatural, 2
		}
		source := rewriteConformanceGPIF(t, base, func(gpif string) string {
			return replaceFirstNotePitch(t, gpif, `<Property name="ConcertPitch"><Pitch><Step>D</Step><Accidental>bb</Accidental><Octave>5</Octave></Pitch></Property><Property name="TransposedPitch"><Pitch><Step>C</Step>`+accidental+`<Octave>5</Octave></Pitch></Property>`)
		})
		result, err := ParseWithOptions(source, ParseOptions{})
		if err != nil || result.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode != want || len(result.Diagnostics) != 1 || result.Diagnostics[0].Code != "GPIF.Note.Pitch.Authority" {
			t.Fatalf("absent/empty precedence result %#v error %v", result, err)
		}
		if os.Getenv("ALPHATAB_CONFORMANCE") == "1" {
			var facts []accidentalFact
			readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, source), &facts)
			if len(facts) != 1 || facts[0].Mode != rawMode || facts[0].MIDI != 60 {
				t.Fatalf("absent/empty raw facts %#v", facts)
			}
		}
	}
}

func TestAlphaTabPitchSpellingSourceContexts(t *testing.T) {
	requireAlphaTabConformance(t)
	for _, name := range []string{"serenade", "ottavia", "colors"} {
		path := "testdata/gp7/" + name + ".gp"
		parsed, e := ParseFileWithOptions(path, ParseOptions{})
		if e != nil {
			t.Fatal(e)
		}
		if slices.ContainsFunc(parsed.Diagnostics, func(d ParseDiagnostic) bool { return d.Code == "GPIF.Note.Pitch.Invalid" }) {
			t.Fatalf("%s original source pitch rejected", name)
		}
		if slices.ContainsFunc(ValidateSong(parsed.Song), func(d ScoreDiagnostic) bool { return d.Code == "score.note.accidental-pitch" }) {
			t.Fatalf("%s original preference rejected", name)
		}
		var original []accidentalFact
		readAlphaTabOracleFacts(t, "--accidental-facts", path, &original)
		song := parsed.Song
		for generation := 0; generation < 2; generation++ {
			data, e := Export(song, ExportFormatGP8)
			if e != nil {
				t.Fatal(name, e)
			}
			var facts []accidentalFact
			readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, data), &facts)
			// These original fixtures exercise complete ordinary-note contexts, including
			// nominal-tuning spelling and bar/beat octave notation adjustments.
			if !reflect.DeepEqual(facts, original) {
				for i := 0; i < len(facts) && i < len(original); i++ {
					if facts[i] != original[i] {
						t.Fatalf("%s generation%d note%d got%#v want%#v", name, generation, i, facts[i], original[i])
					}
				}
				t.Fatalf("%s note counts %d want %d", name, len(facts), len(original))
			}
			song, e = Parse(data)
			if e != nil {
				t.Fatal(e)
			}
		}
	}
}
func TestPitchSpellingImportedContextEdits(t *testing.T) {
	source := parseTestFixture(t, "testdata/gp7/serenade.gp")
	note := source.Tracks[0].Measures[0].Voices[0].Beats[4].Notes[0]
	if note.Value != 1 || note.AccidentalMode != NoteAccidentalNatural {
		t.Fatal("wrong source sentinel", note)
	}
	for _, edit := range []string{"unchanged", "mode", "clear", "fret", "tuning", "capo", "display", "compensated"} {
		s := accidentalSong(t, NoteAccidentalDefault, 61)
		staff := &s.Tracks[0].Staves[0]
		staff.Strings = append([]GuitarString(nil), source.Tracks[0].Staves[0].Strings...)
		s.Tracks[0].Strings = staff.Strings
		staff.DisplayTranspositionPitch = -12
		s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0] = note
		n := &s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
		switch edit {
		case "mode":
			n.AccidentalMode = NoteAccidentalSharp
		case "clear":
			n.AccidentalMode = NoteAccidentalDefault
		case "fret":
			n.Value = 2
		case "tuning":
			staff.Strings[0].Value++
		case "capo":
			staff.CapoFret = 1
		case "display":
			staff.DisplayTranspositionPitch = -13
		case "compensated":
			n.Value++
			staff.Strings[0].Value--
		}
		d := ValidateSong(s)
		invalid := slices.ContainsFunc(d, func(d ScoreDiagnostic) bool { return d.Code == "score.note.accidental-pitch" })
		if invalid != (edit == "compensated") {
			t.Fatalf("edit%s unexpected diagnostics%#v", edit, d)
		}
		if invalid {
			continue
		}
		data, e := Export(s, ExportFormatGP8)
		if e != nil {
			t.Fatal(edit, e)
		}
		var wire struct {
			Notes []struct {
				Properties []struct {
					Name  string `xml:"name,attr"`
					Pitch *gpifPitch
				} `xml:"Properties>Property"`
			} `xml:"Notes>Note"`
		}
		if e = xml.Unmarshal(readCurveGPIF(t, data), &wire); e != nil {
			t.Fatal(e)
		}
		pitchCount := 0
		for _, p := range wire.Notes[0].Properties {
			if p.Name == "TransposedPitch" {
				pitchCount++
				expected := int64(76)
				switch edit {
				case "unchanged":
					expected = 77
				case "mode", "clear":
					expected = 75
				}
				actual, valid := gpifPitchMIDI(p.Pitch)
				if !valid || actual != expected {
					t.Fatalf("edit%s pitch%v want%d", edit, actual, expected)
				}
			}
		}
		expectedCount := 1
		if pitchCount != expectedCount {
			t.Fatalf("edit%s pitch count%d want%d", edit, pitchCount, expectedCount)
		}
	}
}

func TestConformancePitchSourceContext(t *testing.T) {
	runConformancePitchSourceContext(newConformanceRun(t))
}
func runConformancePitchSourceContext(run *conformanceRun) {
	t := run.t
	s := accidentalSong(t, NoteAccidentalDefault, 63)
	s.Tracks[0].Staves[0].DisplayTranspositionPitch = -12
	base, _ := assertConsumerLossPolicy(t, s, []string{})
	data := rewriteConformanceGPIF(t, base, func(raw string) string {
		return replaceFirstNotePitch(t, raw, `<Property name="ConcertPitch"><Pitch><Step>D</Step><Accidental>#</Accidental><Octave>5</Octave></Pitch></Property><Property name="TransposedPitch"><Pitch><Step>F</Step><Accidental></Accidental><Octave>6</Octave></Pitch></Property>`)
	})
	p, e := Parse(data)
	if e != nil {
		t.Fatal(e)
	}
	note := p.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0] = note
	if d := ValidateSong(s); len(d) != 0 {
		t.Fatal("original contextual preference rejected", d)
	}
	out, report := assertConsumerLossPolicy(t, s, []string{})
	run.Report("M09-PITCH-SOURCE-CONTEXT", reportCodes(report), []string{})
	run.Field("Note.AccidentalMode", note.AccidentalMode, NoteAccidentalNatural)
	doc := conformanceWireDocument(t, out)
	values := map[string]*gpifPitch{}
	for _, property := range doc.Notes.Notes[0].Properties.Properties {
		if property.Pitch != nil {
			values[property.Name] = property.Pitch
		}
	}
	run.Wire("gpifProperty.Pitch", len(values), 2)
	run.Wire("gpifPitch.Step", []string{values["ConcertPitch"].Step, values["TransposedPitch"].Step}, []string{"D", "F"})
	run.Wire("gpifPitch.Accidental", []string{*values["ConcertPitch"].Accidental, *values["TransposedPitch"].Accidental}, []string{"#", ""})
	run.Wire("gpifPitch.Octave", []int{values["ConcertPitch"].Octave, values["TransposedPitch"].Octave}, []int{5, 6})
}

func assertPitchSpellingBounds(run *conformanceRun) {
	for _, offset := range []int32{-72, 72} {
		song := accidentalSong(run.t, NoteAccidentalNatural, 60)
		song.Tracks[0].Staves[0].DisplayTranspositionPitch = offset
		data, _ := assertConsumerLossPolicy(run.t, song, []string{})
		doc := conformanceWireDocument(run.t, data)
		for _, property := range doc.Notes.Notes[0].Properties.Properties {
			if property.Name == "TransposedPitch" {
				run.Wire("gpifPitch.Octave", property.Pitch.Octave, int((60-offset)/12))
			}
		}
		parsed, err := ParseWithOptions(data, ParseOptions{Strict: true, StrictKinds: []ParseDiagnosticKind{ParseDiagnosticInvalidData}})
		if err != nil {
			run.t.Fatal(err)
		}
		run.Normalized("Note.AccidentalMode", parsed.Song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].AccidentalMode, NoteAccidentalNatural)
		if os.Getenv("ALPHATAB_CONFORMANCE") == "1" {
			var facts []accidentalFact
			readAlphaTabOracleFacts(run.t, "--accidental-facts", writeConformanceFixture(run.t, data), &facts)
			if len(facts) != 1 || facts[0].Mode != 2 || facts[0].MIDI != 60 || facts[0].Display != int(60-offset) {
				run.t.Fatalf("boundary raw facts: %#v", facts)
			}
		}
	}
}

// Replace the two required native pitch records instead of introducing duplicate
// properties when a source test authors a distinct spelling or coordinate.
func replaceFirstNotePitch(t *testing.T, raw, properties string) string {
	t.Helper()
	start := strings.Index(raw, "<Note id=")
	if start < 0 {
		t.Fatal("missing note")
	}
	end := strings.Index(raw[start:], "</Note>")
	if end < 0 {
		t.Fatal("missing note terminator")
	}
	end += start
	pattern := regexp.MustCompile(`(?s)<Property name="(?:ConcertPitch|TransposedPitch)">.*?</Property>`)
	raw = raw[:start] + pattern.ReplaceAllString(raw[start:end], "") + raw[end:]
	return insertFirstNoteProperty(t, raw, properties)
}

func TestAlphaTabPreservesPercussionPitchPlaceholders(t *testing.T) {
	requireAlphaTabConformance(t)
	const path = "testdata/gp7/drum-tabs.gp"
	var source, after []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", path, &source)
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, parseTestFixture(t, path))), &after)
	if len(source) != 94 || len(after) != len(source) {
		t.Fatalf("drum occurrence count changed: %d to %d", len(source), len(after))
	}
	for i, fact := range source {
		if fact.Mode != 2 || after[i].Mode != fact.Mode || after[i].PercussionMIDI != fact.PercussionMIDI {
			t.Fatalf("drum occurrence %d: %+v to %+v", i, fact, after[i])
		}
	}
}

func TestAlphaTabNumberedAbsolutePitch(t *testing.T) {
	requireAlphaTabConformance(t)
	const path = "testdata/gp7/numbered.gp"
	var before, after []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", path, &before)
	readAlphaTabOracleFacts(t, "--accidental-facts", writeConformanceFixture(t, mustStringNumberExport(t, parseTestFixture(t, path))), &after)
	if len(before) != len(after) {
		t.Fatalf("note count %d to %d", len(before), len(after))
	}
	count := 0
	for i, want := range before {
		got := after[i]
		if want.Fret < 0 {
			count++
		}
		if want.MIDI != got.MIDI || want.Mode != got.Mode || want.Display != got.Display || want.Bar != got.Bar || want.Beat != got.Beat || want.Track != got.Track || want.Voice != got.Voice || want.Note != got.Note || want.Staff != got.Staff {
			t.Errorf("occurrence %d: pitch/display/mode %d/%d/%d became %d/%d/%d", i, want.MIDI, want.Display, want.Mode, got.MIDI, got.Display, got.Mode)
		}
	}
	if count != 7 {
		t.Fatalf("expected seven negative fret positions, got %d", count)
	}
}
