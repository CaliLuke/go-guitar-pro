// SPDX-License-Identifier: MIT

package integration_test

import (
	"encoding/binary"
	"encoding/xml"
	"fmt"
	"os"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8NativePitchRecords(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp3/mix-table-events.gp3")
	if err != nil {
		t.Fatal(err)
	}
	data, err := gp.Export(song, gp.ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Notes []struct {
			Properties []struct {
				Name  string `xml:"name,attr"`
				Pitch *struct {
					Step, Accidental string
					Octave           int
				}
			} `xml:"Properties>Property"`
		} `xml:"Notes>Note"`
	}
	if err := xml.Unmarshal(textContractGPIF(t, data), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Notes) != 12 {
		t.Fatalf("note count = %d, want 12", len(doc.Notes))
	}
	for i, note := range doc.Notes {
		found := map[string]bool{}
		for _, p := range note.Properties {
			if p.Name != "ConcertPitch" && p.Name != "TransposedPitch" {
				continue
			}
			// Guitar Pro's original-native.gp writes the guitar one octave
			// above concert pitch while keeping the sounding MIDI at 61.
			octave := 5
			if p.Name == "TransposedPitch" {
				octave = 6
			}
			if p.Pitch == nil || p.Pitch.Step != "C" || p.Pitch.Accidental != "#" || p.Pitch.Octave != octave {
				t.Fatalf("note %d %s does not spell C sharp in octave %d: %#v", i, p.Name, octave, p.Pitch)
			}
			found[p.Name] = true
		}
		if len(found) != 2 {
			t.Fatalf("note %d lacks native-required pitch records: %v", i, found)
		}
	}
}

func TestGP8NativeSoundPositionUnits(t *testing.T) {
	native, err := gp.ParseFile("../conformance/capabilities/evidence/guitar-pro-native/original-native.gp")
	if err != nil {
		t.Fatal(err)
	}
	if got := native.Tracks[0].SoundAutomations[1].Position; got != .25 {
		t.Errorf("native quarter-note offset imports as bar ratio %v, want .25", got)
	}
	song, err := gp.ParseFile("../testdata/gp3/mix-table-events.gp3")
	if err != nil {
		t.Fatal(err)
	}
	data, err := gp.Export(song, gp.ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Events []struct {
			Type     string
			Position float64
		} `xml:"Tracks>Track>Automations>Automation"`
	}
	if err := xml.Unmarshal(textContractGPIF(t, data), &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Events) != 3 || doc.Events[0].Type != "Sound" || doc.Events[0].Position != 0 || doc.Events[1].Type != "Sound" || doc.Events[1].Position != 1 {
		t.Fatalf("sound position must be one quarter note (native tick 481): %#v", doc.Events)
	}
}

func TestGuitarProNativeSoundNames(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp3/mix-table-events.gp3")
	if err != nil {
		t.Fatal(err)
	}
	song.Tracks[0].Sounds[1].Label = "Flute <&> Ω"
	data, err := gp.Export(song, gp.ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	raw := string(textContractGPIF(t, data))
	for _, text := range []string{"<Name><![CDATA[Flute]]></Name>", "<Label><![CDATA[Flute <&> Ω]]></Label>", "<Name><![CDATA[Track 1]]></Name>"} {
		if !strings.Contains(raw, text) {
			t.Fatalf("Guitar Pro requires text as CDATA: missing %s", text)
		}
	}
	parsed, err := gp.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Tracks[0].Sounds[1].Name != song.Tracks[0].Sounds[1].Name || parsed.Tracks[0].Sounds[1].Label != song.Tracks[0].Sounds[1].Label {
		t.Fatal("sound identity changed")
	}
}

func TestLegacyVolumeNativeScale(t *testing.T) {
	source, err := os.ReadFile("../testdata/gp3/mix-table-events.gp3")
	if err != nil {
		t.Fatal(err)
	}
	// Exhaustive native GP3 conversions, with only the volume byte changed.
	want := []float64{0, .05, .10, .14, .20, .25, .31, .37, .43, .48, .50, .53, .56, .58, .61, .64, .66}
	if source[980] != 12 {
		t.Fatal("fixture mix record moved")
	}
	for value, gain := range want {
		t.Run(fmt.Sprint(value), func(t *testing.T) {
			input := append([]byte(nil), source...)
			input[980] = byte(value)
			song, err := gp.Parse(input)
			if err != nil {
				t.Fatal(err)
			}
			if len(song.VolumeAutomations) != 1 || song.VolumeAutomations[0].Value != gain || song.VolumeAutomations[0].Linear {
				t.Fatal(song.VolumeAutomations)
			}
			data, err := gp.Export(song, gp.ExportFormatGP8)
			if err != nil {
				t.Fatal(err)
			}
			out, err := gp.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			if len(out.VolumeAutomations) != 1 || out.VolumeAutomations[0] != song.VolumeAutomations[0] {
				t.Fatal(out.VolumeAutomations)
			}
		})
	}
}

func TestGP8AutomaticPitchKeyAndBounds(t *testing.T) {
	for _, test := range []struct {
		name                         string
		key, compatibilityKey        int8
		display                      int32
		midi                         int16
		concertStep, concertToken    string
		writtenStep, writtenToken    string
		concertOctave, writtenOctave int
	}{
		{"edited flat master key", -2, 0, 0, 70, "B", "b", "B", "b", 5, 5},
		{"edited sharp master key", 2, -2, 0, 70, "A", "#", "A", "#", 5, 5},
		{"conflicting compatibility key", 0, -2, 0, 70, "A", "#", "A", "#", 5, 5},
		{"transposed written key", 0, 0, -3, 60, "C", "", "E", "b", 5, 5},
		{"separate concert and written keys", -2, -2, -2, 70, "B", "b", "C", "", 5, 6},
	} {
		t.Run(test.name, func(t *testing.T) {
			song := accidentalPublicSong(t)
			song.MeasureHeaders[0].KeySignature.Key = test.key
			staff := &song.Tracks[0].Staves[0]
			staff.DisplayTranspositionPitch = test.display
			staff.Measures[0].KeySignature.Key = test.compatibilityKey
			for bi := range staff.Measures[0].Voices[0].Beats {
				for ni := range staff.Measures[0].Voices[0].Beats[bi].Notes {
					n := &staff.Measures[0].Voices[0].Beats[bi].Notes[ni]
					n.String = 1
					n.Value = test.midi - 60
					n.AccidentalMode = gp.NoteAccidentalDefault
				}
			}
			data, err := gp.Export(song, gp.ExportFormatGP8)
			if err != nil {
				t.Fatal(err)
			}
			var doc struct {
				Notes []struct {
					Properties []struct {
						Name  string `xml:"name,attr"`
						Pitch *struct {
							Step, Accidental string
							Octave           int
						}
					} `xml:"Properties>Property"`
				} `xml:"Notes>Note"`
			}
			if err := xml.Unmarshal(textContractGPIF(t, data), &doc); err != nil {
				t.Fatal(err)
			}
			for _, n := range doc.Notes {
				for _, p := range n.Properties {
					if p.Pitch == nil {
						continue
					}
					step, token, octave := test.concertStep, test.concertToken, test.concertOctave
					if p.Name == "TransposedPitch" {
						step, token, octave = test.writtenStep, test.writtenToken, test.writtenOctave
					}
					if p.Pitch.Step != step || p.Pitch.Accidental != token || p.Pitch.Octave != octave {
						t.Fatalf("%s: got %#v, want %s%s%d", p.Name, p.Pitch, step, token, octave)
					}
				}
			}
		})
	}
	song := accidentalPublicSong(t)
	// Keep the sounding pitch valid while forcing the written octave beyond
	// GPIF's pitch-record range.
	song.Tracks[0].Staves[0].DisplayTranspositionPitch = -1000
	data, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
	if err == nil || len(data) != 0 || !strings.Contains(err.Error(), "native pitch records cannot represent") {
		t.Fatalf("unrepresentable pitch accepted: %v %#v", err, report)
	}
	found := false
	for _, entry := range report.Entries {
		found = found || (entry.Code == "gp8.reject.conversion" && entry.Disposition == gp.ExportDispositionRejected)
	}
	if !found {
		t.Fatal("pitch failure lacks preflight rejection", report)
	}
}

func TestGP8TransposedKeyTonic(t *testing.T) {
	for key := int8(-7); key <= 7; key++ {
		for display := int32(-12); display <= 12; display++ {
			song := accidentalPublicSong(t)
			song.MeasureHeaders[0].KeySignature.Key = key
			song.Tracks[0].Staves[0].DisplayTranspositionPitch = display
			for bi := range song.Tracks[0].Staves[0].Measures[0].Voices[0].Beats {
				for ni := range song.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[bi].Notes {
					song.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[bi].Notes[ni].AccidentalMode = gp.NoteAccidentalDefault
				}
			}
			data, err := gp.Export(song, gp.ExportFormatGP8)
			if err != nil {
				t.Fatal(err)
			}
			parsed, err := gp.Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			actual := int(parsed.Tracks[0].Staves[0].Measures[0].KeySignature.Key)
			wantTonic := ((7*int(key)-int(display))%12 + 12) % 12
			gotTonic := ((7*actual)%12 + 12) % 12
			if gotTonic != wantTonic {
				t.Fatalf("concert key %d display %d: written key %d has tonic %d, want %d", key, display, actual, gotTonic, wantTonic)
			}
		}
	}
}

func TestAutomaticNaturalKeepsSpellingChoice(t *testing.T) {
	for _, mode := range []gp.NoteAccidentalMode{gp.NoteAccidentalDefault, gp.NoteAccidentalNatural} {
		song := accidentalPublicSong(t)
		song.MeasureHeaders[0].KeySignature.Key = 0
		staff := &song.Tracks[0].Staves[0]
		staff.DisplayTranspositionPitch = -12
		note := &staff.Measures[0].Voices[0].Beats[1].Notes[0]
		note.String, note.Value, note.AccidentalMode = 1, 0, mode
		data, err := gp.Export(song, gp.ExportFormatGP8)
		if err != nil {
			t.Fatal(err)
		}
		reopened, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := reopened.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[1].Notes[0]
		if got.AccidentalMode != mode || got.String != 1 || got.Value != 0 {
			t.Fatalf("mode %v became %v on string %d fret %d", mode, got.AccidentalMode, got.String, got.Value)
		}
	}
}

func TestGraceAccidentalIsIndependent(t *testing.T) {
	s := accidentalPublicSong(t)
	parent := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	parent.String, parent.Value, parent.AccidentalMode = 1, 1, gp.NoteAccidentalFlat
	parent.Effect.Graces = []gp.GraceEffect{{Duration: 32, Velocity: gp.Forte, AccidentalMode: gp.NoteAccidentalNatural}}
	data := boundaryExport(t, s)
	reopened := boundaryParse(t, data)
	owner := &reopened.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	if owner.AccidentalMode != gp.NoteAccidentalFlat || len(owner.Effect.Graces) != 1 || owner.Effect.Graces[0].AccidentalMode != gp.NoteAccidentalNatural {
		t.Fatal("grace spelling lost or moved to main note")
	}
	owner.Effect.Graces[0].AccidentalMode = gp.NoteAccidentalFlat
	if data, err := gp.Export(reopened, gp.ExportFormatGP8); err == nil || len(data) > 0 {
		t.Fatal("accepted incompatible authored grace spelling")
	}
}

func TestPercussionPlaceholderPitch(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp7/drum-tabs.gp")
	if err != nil {
		t.Fatal(err)
	}
	raw := strings.Join(strings.Fields(boundaryGPIF(t, boundaryExport(t, song))), " ")
	raw = strings.ReplaceAll(raw, "> <", "><")
	for _, name := range []string{"ConcertPitch", "TransposedPitch"} {
		want := `<Property name="` + name + `"><Pitch><Step>C</Step><Accidental></Accidental><Octave>-1</Octave></Pitch></Property>`
		if got := strings.Count(raw, want); got != 94 {
			t.Fatalf("%s placeholders = %d, want 94", name, got)
		}
	}
}

func TestGP6AbsolutePitchAndGP8Spelling(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp6/full-song.gpx")
	if err != nil {
		t.Fatal(err)
	}
	var values []int16
	for _, bar := range song.Tracks[0].Measures {
		for _, voice := range bar.Voices {
			for _, beat := range voice.Beats {
				for _, n := range beat.Notes {
					if n.String == 0 && n.Value > 0 {
						values = append(values, n.Value)
					}
				}
			}
		}
	}
	if len(values) == 0 {
		t.Error("GP6 octave and tone produced no nonzero absolute pitches")
	}
	s := accidentalPublicSong(t)
	note := &s.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	note.String, note.Value, note.AccidentalMode = 0, 61, gp.NoteAccidentalFlat
	out := boundaryExport(t, s)
	after := boundaryParse(t, out).Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0]
	if after.Value != 61 || after.String != 0 || after.AccidentalMode != gp.NoteAccidentalFlat {
		t.Fatalf("absolute spelling changed: %d %d %d", after.Value, after.String, after.AccidentalMode)
	}
}

func TestNumberedPitchBelowTuning(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp7/numbered.gp")
	if err != nil {
		t.Fatal(err)
	}
	check := func(s *gp.Song, value int16, mode gp.NoteAccidentalMode) {
		t.Helper()
		n := s.Tracks[0].Measures[0].Voices[0].Beats[14].Notes[0]
		if n.String != 0 || n.Value != value || n.AccidentalMode != mode {
			t.Fatalf("string %d value %d mode %v", n.String, n.Value, n.AccidentalMode)
		}
	}
	check(song, 37, gp.NoteAccidentalFlat)
	check(boundaryParse(t, boundaryExport(t, song)), 37, gp.NoteAccidentalFlat)
	n := &song.Tracks[0].Measures[0].Voices[0].Beats[14].Notes[0]
	n.Value, n.AccidentalMode = 38, gp.NoteAccidentalNatural
	check(boundaryParse(t, boundaryExport(t, song)), 38, gp.NoteAccidentalNatural)
}

func TestAutomaticWrittenNatural(t *testing.T) {
	for _, tc := range []struct {
		key  int8
		fret int16
		want gp.NoteAccidentalMode
	}{
		{-2, 10, gp.NoteAccidentalDefault}, // Concert B-flat becomes written C in C major.
		{0, 3, gp.NoteAccidentalNatural},   // Written F cancels the F-sharp in D major.
	} {
		song := accidentalPublicSong(t)
		song.MeasureHeaders[0].KeySignature.Key = tc.key
		staff := &song.Tracks[0].Staves[0]
		staff.DisplayTranspositionPitch = -2
		note := &staff.Measures[0].Voices[0].Beats[1].Notes[0]
		note.String, note.Value, note.AccidentalMode = 1, tc.fret, gp.NoteAccidentalDefault
		parsed := boundaryParse(t, boundaryExport(t, song))
		got := parsed.Tracks[0].Staves[0].Measures[0].Voices[0].Beats[1].Notes[0]
		if got.Value != tc.fret || got.AccidentalMode != tc.want {
			t.Errorf("key %d: fret %d, mode %d, want %d", tc.key, got.Value, got.AccidentalMode, tc.want)
		}
	}
}

func TestNativePlaybackAndTuning(t *testing.T) {
	for _, tc := range []struct{ path, level, eq string }{
		{"gp3/bends.gp3", "0.58", "0.121212 "},
		{"gp4/bends.gp4", "0.58", "0.121212 "},
		{"gp5/bends.gp5", "0.58", "0.121212 "},
		{"gp6/beaming-mode.gpx", "0.795", "0.777778 "},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s, err := gp.ParseFile("../testdata/" + tc.path)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				data := boundaryExport(t, s)
				raw := string(textContractGPIF(t, data))
				for _, part := range []string{"<AudioEngineState>RSE</AudioEngineState>", "<Instrument>Guitar</Instrument>", "<SoundbankPatch>D-Steel</SoundbankPatch>", "<Parameters>" + tc.eq, " 0.5 " + tc.level + " 0.5 0.5 0.5</Parameters>"} {
					if !strings.Contains(raw, part) {
						t.Errorf("missing %s", part)
					}
				}
				s = boundaryParse(t, data)
			}
			s.Tracks[0].UseRse = false
			s.Channels[s.Tracks[0].ChannelIndex].Volume = 100
			raw := string(textContractGPIF(t, boundaryExport(t, s)))
			if !strings.Contains(raw, "<AudioEngineState>MIDI</AudioEngineState>") || !strings.Contains(raw, " 0.787402 ") {
				t.Fatal("lost playback edit")
			}
		})
	}
}

func TestNativeTempoAndBeatLabels(t *testing.T) {
	for _, v := range []string{"3", "4", "5"} {
		t.Run("gp"+v, func(t *testing.T) {
			s, err := gp.ParseFile("../testdata/gp" + v + "/bends.gp" + v)
			if err != nil {
				t.Fatal(err)
			}
			s.Tracks[0].Measures[0].Voices[0].Beats[0].Text = "bend <&> release"
			raw := string(textContractGPIF(t, boundaryExport(t, s)))
			if strings.Contains(raw, "<Text><![CDATA[Moderate]]></Text>") != (v == "5") || !strings.Contains(raw, "<FreeText><![CDATA[bend <&> release]]></FreeText>") {
				t.Fatal("incorrect native tempo or beat text")
			}
		})
	}
}

func TestGP6PatchChanges(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp6/full-song.gpx")
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		for _, tc := range []struct {
			track, bar int
			name       string
		}{{5, 37, "Vibraphone"}, {5, 45, "Acoustic Grand Piano"}, {7, 29, "String Ensemble 1"}, {7, 85, "String Ensemble 2"}, {9, 67, "French Horn"}} {
			tr := s.Tracks[tc.track]
			found := false
			for _, a := range tr.SoundAutomations {
				if a.Bar == tc.bar && a.Position == 0 && tr.Sounds[a.Sound].Name == tc.name {
					found = true
				}
			}
			if !found {
				t.Errorf("track %d missing %q in bar %d", tc.track, tc.name, tc.bar)
			}
		}
		s = boundaryParse(t, boundaryExport(t, s))
	}
}

func TestGP5NativeBeamGroups(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp5/beaming-mode.gp5")
	if err != nil {
		t.Fatal(err)
	}
	s.MeasureHeaders[0].TimeSignature.Beams = [4]uint8{3, 3, 2, 0}
	s.MeasureHeaders[1].BeamingRules = &gp.BeamingRules{Duration: 16, Groups: []int{4, 4, 8}}
	out := boundaryParse(t, boundaryExport(t, s))
	for i, want := range []string{"8 [3 3 2]", "16 [4 4 8]"} {
		rule := out.MeasureHeaders[i].BeamingRules
		if rule == nil || fmt.Sprint(int(rule.Duration), " ", rule.Groups) != want {
			t.Fatalf("bar %d grouping = %+v", i, rule)
		}
	}
}

func TestGP5NativeOpeningTempo(t *testing.T) {
	src, err := os.ReadFile("../testdata/gp5/Repeat.gp5")
	if err != nil {
		t.Fatal(err)
	}
	// The tempo follows the page setup and tempo label in this GP5 fixture.
	const offset = 415
	if binary.LittleEndian.Uint32(src[offset:]) != 400 {
		t.Fatal("expected the original 400 BPM field")
	}
	for _, tc := range []struct{ raw, want uint32 }{{360, 360}, {361, 120}, {400, 120}} {
		binary.LittleEndian.PutUint32(src[offset:], tc.raw)
		s := boundaryParse(t, src)
		if s.InitialTempo.Value != gp.BPM(tc.raw) {
			t.Fatal("lost authored BPM")
		}
		report := gp.PreflightExport(s, gp.ExportFormatGP8, gp.ExportOptions{})
		reported := false
		for _, e := range report.Entries {
			if e.Code == "gp8.normalize.gp5-opening-tempo" {
				reported = true
			}
		}
		out := boundaryParse(t, boundaryExport(t, s))
		if out.InitialTempo.Value != gp.BPM(tc.want) || reported != (tc.raw != tc.want) || s.InitialTempo.Value != gp.BPM(tc.raw) {
			t.Errorf("raw %d reopened at %v, normalization reported %v", tc.raw, out.InitialTempo, reported)
		}
		s.Tempo = 401
		s.InitialTempo = gp.KnownSourceValue(gp.BPM(401))
		if edited := boundaryParse(t, boundaryExport(t, s)); edited.InitialTempo.Value != 401 {
			t.Fatal("replaced an explicit tempo edit")
		}
	}
}

func TestGP5EmptyBeamGroups(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp5/time-signatures.gp5")
	if err != nil {
		t.Fatal(err)
	}
	out := boundaryParse(t, boundaryExport(t, s))
	for _, i := range []int{4, 5} {
		group := out.MeasureHeaders[i].BeamingRules
		if group == nil || group.Duration != 8 || len(group.Groups) != 1 || group.Groups[0] != 5 {
			t.Fatalf("20/32 meter with no GP5 groups on bar %d: %+v", i, group)
		}
	}
}

func TestGP6AbsoluteStringPositions(t *testing.T) {
	s := nativeFixture(t, "gp6/full-song.gpx")
	data := boundaryExport(t, s)
	var doc struct {
		Notes []struct {
			Props []struct {
				Name                 string `xml:"name,attr"`
				Fret, String, Number int
			} `xml:"Properties>Property"`
		} `xml:"Notes>Note"`
	}
	if err := xml.Unmarshal([]byte(boundaryGPIF(t, data)), &doc); err != nil {
		t.Fatal(err)
	}
	count := 0
	tuning := [...]int{40, 45, 50, 55, 59, 64}
	for i, n := range doc.Notes {
		var absolute, hasString bool
		var str, fret, midi int
		for _, p := range n.Props {
			switch p.Name {
			case "String":
				str, hasString = p.String, true
			case "Fret":
				fret = p.Fret
			case "Midi":
				midi = p.Number
			case "Tone":
				absolute = true
			}
		}
		if !absolute {
			continue
		}
		if !hasString || str < 0 || str >= len(tuning) || tuning[str]+fret != midi {
			t.Fatalf("absolute note %d has string %d (present %t), fret %d for MIDI %d", i, str, hasString, fret, midi)
		}
		count++
	}
	if count != 1487 {
		t.Fatalf("got %d absolute pitches", count)
	}
	after := boundaryParse(t, data)
	for _, track := range []int{0, 1, 2, 5, 8, 9} {
		for m, bar := range s.Tracks[track].Measures {
			for v, voice := range bar.Voices {
				for b, beat := range voice.Beats {
					for i, n := range beat.Notes {
						got := after.Tracks[track].Measures[m].Voices[v].Beats[b].Notes[i]
						if got.String != 0 || got.Value != n.Value || got.TieOrigin != n.TieOrigin || got.Kind != n.Kind {
							t.Fatalf("track %d bar %d beat %d note %d changed pitch or tie", track, m, b, i)
						}
					}
				}
			}
		}
	}
	note := &after.Tracks[0].Measures[5].Voices[0].Beats[1].Notes[0]
	note.Value = 70
	note.AccidentalMode = gp.NoteAccidentalDefault
	got := boundaryParse(t, boundaryExport(t, after)).Tracks[0].Measures[5].Voices[0].Beats[1].Notes[0]
	if got.String != 0 || got.Value != 70 {
		t.Errorf("lost edited absolute pitch, got %d/%d", got.String, got.Value)
	}
}
