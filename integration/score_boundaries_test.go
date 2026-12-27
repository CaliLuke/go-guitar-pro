// SPDX-License-Identifier: MIT

package integration_test

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func boundaryGPIF(t *testing.T, data []byte) string {
	t.Helper()
	return string(textContractGPIF(t, data))
}

func boundaryArchive(t *testing.T, xml string) []byte {
	t.Helper()
	return buildGP7Archive(t, xml, "Content/Assets/abc.bin", []byte{1})
}

func boundaryExport(t *testing.T, s *gp.Song) []byte {
	t.Helper()
	b, e := gp.Export(s, gp.ExportFormatGP8)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func boundaryParse(t *testing.T, b []byte) *gp.Song {
	t.Helper()
	s, e := gp.Parse(b)
	if e != nil {
		t.Fatal(e)
	}
	return s
}

func boundaryStrictExport(t *testing.T, s *gp.Song) []byte {
	t.Helper()
	b, r, e := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
	if e != nil || len(r.Entries) != 0 {
		t.Fatalf("unexpected loss on control: %v, %v", r, e)
	}
	return b
}

func TestMelodicRouting(t *testing.T) {
	s := playbackContractSong(t)
	s.Channels[0].Channel = 0
	s.Channels[0].EffectChannel = 1
	for len(s.Tracks) < 128 {
		s.Tracks = append(s.Tracks, playbackContractSong(t).Tracks[0])
	}
	for i := 1; i <= 2; i++ {
		s = boundaryParse(t, boundaryExport(t, s))
		if len(s.Tracks) != 128 {
			t.Fatalf("got %d tracks", len(s.Tracks))
		}
		for j, tr := range s.Tracks {
			if tr.PercussionTrack {
				t.Fatalf("cycle %d, track %d changed to percussion", i, j+1)
			}
		}
	}
}

func TestStrictExportLossAndPreflight(t *testing.T) {
	for _, tc := range []struct {
		name, code string
		edit       func(*gp.Song)
	}{
		{"xml_control", "gp8.reject.xml", func(s *gp.Song) { s.Name = "A\x00B" }},
		{"beat_control", "gp8.reject.xml", func(s *gp.Song) { s.Tracks[0].Measures[0].Voices[0].Beats[0].Text = "A\x00B" }},
		{"meter", "gp8.reject.score.measure.time-signature", func(s *gp.Song) {
			s.MeasureHeaders[0].TimeSignature.Denominator.Dotted = true
			s.Tracks[0].Measures[0].TimeSignature = s.MeasureHeaders[0].TimeSignature
		}},
		{"rest_with_note", "gp8.reject.score.beat.status", func(s *gp.Song) { s.Tracks[0].Measures[0].Voices[0].Beats[0].Status = gp.BeatStatusRest }},
		{"clef", "gp8.reject.score.measure.clef", func(s *gp.Song) { s.Tracks[0].Measures[0].Clef = 99 }},
		{"negative_fret", "gp8.reject.score.note.fret", func(s *gp.Song) { s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Value = -1 }},
		{"tempo_label", "gp8.normalize.tempo-label-authority", func(s *gp.Song) {
			s.TempoName = "old"
			s.TempoAutomations = []gp.TempoAutomation{{Tempo: 120, Text: "new"}}
		}},
		{"capo", "gp8.reject.score.note.sounding-midi", func(s *gp.Song) {
			s.Tracks[0].Strings[0].Value = 120
			s.Tracks[0].CapoFret = 5
		}},
		{"grace", "gp8.reject.score.grace.sounding-midi", func(s *gp.Song) {
			s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces = []gp.GraceEffect{{Fret: 65, Duration: 16, Velocity: gp.Forte}}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := playbackContractSong(t)
			tc.edit(s)
			options := gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}}
			preflight := gp.PreflightExport(s, gp.ExportFormatGP8, options)
			data, report, err := gp.ExportWithReport(s, gp.ExportFormatGP8, options)
			if err == nil || len(data) != 0 || !slices.Contains(textReportCodes(report), tc.code) || !slices.Equal(textReportCodes(preflight), textReportCodes(report)) {
				t.Fatalf("want %s, got preflight %v, export %v, err %v", tc.code, preflight, report, err)
			}
		})
	}
}

func TestSoundReferenceWithCarriageReturn(t *testing.T) {
	s := playbackContractSong(t)
	s.Tracks[0].Sounds = []gp.TrackSound{{Name: "Foo\rBar", Program: 27}}
	s.Tracks[0].SoundAutomations = []gp.SoundAutomation{{Sound: 0}}
	track := boundaryParse(t, boundaryStrictExport(t, s)).Tracks[0]
	if len(track.SoundAutomations) != 1 || track.SoundAutomations[0].Sound != 0 || track.Sounds[0].Name != "Foo\rBar" {
		t.Fatal("lost sound reference")
	}
}

func TestStrictImport(t *testing.T) {
	base := boundaryGPIF(t, boundaryStrictExport(t, playbackContractSong(t)))
	for _, tc := range []struct{ name, old, new string }{
		{"tuning", "<Pitches>64", "<Pitches>64 xxx"},
		{"midi_port", "<Port>0", "<Port>16777216"},
		{"program", "<Program>27", "<Program>4294967323"},
		{"fractional_string", "<String>0", "<String>0.5"},
		{"empty_score", base, "<GPIF/>"},
		{"second_root", base, base + "<GPIF/>"},
		{"trailing_text", base, base + "garbage"},
		{"color", "<Color>", "<Color>256 "},
		{"missing_rhythm", `<Rhythm ref="0"></Rhythm>`, ""},
		{"extra_bar", "<Bars>0</Bars>", "<Bars>0 0</Bars>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			xml := strings.Replace(base, tc.old, tc.new, 1)
			if xml == base {
				t.Fatal("control changed")
			}
			if _, e := gp.ParseWithOptions(boundaryArchive(t, xml), gp.ParseOptions{Strict: true}); e == nil {
				t.Error("strict import accepted invalid input")
			}
		})
	}
}

func TestBinaryTuning(t *testing.T) {
	for _, tc := range []struct {
		file   string
		offset int
	}{{"testdata/gp3/notes.gp3", 909}, {"testdata/gp4/notes.gp4", 956}} {
		t.Run(tc.file, func(t *testing.T) {
			b, e := os.ReadFile(filepath.Join("..", tc.file))
			if e != nil {
				t.Fatal(e)
			}
			if binary.LittleEndian.Uint32(b[tc.offset:]) != 64 {
				t.Fatal("control changed")
			}
			binary.LittleEndian.PutUint32(b[tc.offset:], 320)
			if res, e := gp.ParseWithOptions(b, gp.ParseOptions{Strict: true}); e == nil {
				t.Errorf("tuning 320 accepted as %d", res.Song.Tracks[0].Strings[0].Value)
			}
		})
	}
}

func TestLegacyTiePitch(t *testing.T) {
	s, e := gp.ParseFile(filepath.Join("..", "testdata/gp5/beat-text-lyrics.gp5"))
	if e != nil {
		t.Fatal(e)
	}
	m := map[[3]int]int16{}
	total, bad := 0, 0
	for ti, tr := range s.Tracks {
		if tr.PercussionTrack {
			continue
		}
		for _, bar := range tr.Measures {
			for vi, v := range bar.Voices {
				for _, b := range v.Beats {
					for _, n := range b.Notes {
						k := [3]int{ti, vi, int(n.String)}
						if n.Kind == gp.NoteTypeTie {
							total++
							if p, ok := m[k]; !ok || n.Value != p {
								bad++
							}
						} else {
							m[k] = n.Value
						}
					}
				}
			}
		}
	}
	if total != 5 || bad != 0 {
		t.Errorf("%d of %d ties differ from the preceding same-voice and same-string origin", bad, total)
	}
}

func TestGraceRhythm(t *testing.T) {
	s := playbackContractSong(t)
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces = []gp.GraceEffect{{Fret: 1, Duration: 16, Velocity: gp.Forte}}
	base := boundaryGPIF(t, boundaryExport(t, s))
	base = strings.ReplaceAll(base, "<Accidental></Accidental>", "")
	for _, tc := range []struct {
		name  string
		count int
		dot   bool
	}{{"dotted", 1, true}, {"sequence", 257, false}} {
		t.Run(tc.name, func(t *testing.T) {
			src := strings.Replace(base, "<Beats>0 1</Beats>", "<Beats>"+strings.Repeat("0 ", tc.count)+"1</Beats>", 1)
			if tc.dot {
				src = strings.Replace(src, "<NoteValue>16th</NoteValue>", `<NoteValue>16th</NoteValue><AugmentationDot count="1"/>`, 1)
			}
			if src == base {
				t.Fatal("control changed")
			}
			result, e := gp.ParseWithOptions(boundaryArchive(t, src), gp.ParseOptions{Strict: true})
			if e != nil {
				t.Fatalf("grace source should be preserved: %v", e)
			}
			text := boundaryGPIF(t, boundaryExport(t, result.Song))
			if got := strings.Count(text, "<GraceNotes>"); got != tc.count {
				t.Errorf("got %d grace beats, want %d", got, tc.count)
			}
			if tc.dot && !strings.Contains(text, "<AugmentationDot") {
				t.Error("lost grace augmentation dot")
			}
		})
	}
}

func TestTimeOfOpeningEvent(t *testing.T) {
	xml := boundaryGPIF(t, boundaryExport(t, playbackContractSong(t)))
	xml = strings.Replace(xml, "<Value>120 2", "<Value>90 2", 1)
	xml = strings.Replace(xml, "<Position>0", "<Position>0.5", 1)
	s := boundaryParse(t, boundaryArchive(t, xml))
	if s.Tempo != 120 || s.InitialTempo.Value == 90 || len(s.TempoAutomations) != 1 || s.TempoAutomations[0].Position != 0.5 {
		t.Error("the only tempo event occurs halfway through bar 1 but supplies the opening tempo")
	}
}

func TestReaderWriterSizeAgreement(t *testing.T) {
	s := playbackContractSong(t)
	s.Name = strings.Repeat("a", 1<<24)
	b, report, e := gp.ExportWithReport(s, gp.ExportFormatGP8, gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}})
	if e == nil || len(b) != 0 || !slices.Contains(textReportCodes(report), "gp8.reject.size") {
		t.Fatalf("expected score size rejection, got %v %v", report, e)
	}
}

func TestBackingTrackSource(t *testing.T) {
	s := playbackContractSong(t)
	s.BackingTrack = &gp.BackingTrack{Source: "Local", Enabled: true, AssetID: "abc", EmbeddedFilePath: "Content/Assets/abc.bin", AudioData: []byte{1}}
	b := boundaryExport(t, s)
	xml := strings.Replace(boundaryGPIF(t, b), "<Source>Local", "<Source>local", 1)
	read := boundaryParse(t, boundaryArchive(t, xml))
	roundTrip := boundaryParse(t, boundaryExport(t, read))
	if roundTrip.BackingTrack == nil || !slices.Equal(roundTrip.BackingTrack.AudioData, []byte{1}) {
		t.Fatal("lost local backing asset")
	}
	for _, name := range []string{"../abc", "Content/../abc", "/abc", "C:/abc", "a\\b", "Content/score.gpif", "Content/Assets/BinaryStylesheet"} {
		s.BackingTrack.EmbeddedFilePath = name
		if data, err := gp.Export(s, gp.ExportFormatGP8); err == nil || len(data) != 0 {
			t.Errorf("accepted invalid member %q", name)
		}
	}
}

func TestGPIFExpansionLimits(t *testing.T) {
	for _, tc := range []struct{ name, source, reason string }{
		{"depth", "<GPIF>" + strings.Repeat("<x>", 128) + strings.Repeat("</x>", 128) + "</GPIF>", "nesting"},
		{"staves", "<GPIF><MasterTrack><Tracks>" + strings.Repeat("0 ", 4097) + "</Tracks></MasterTrack></GPIF>", "staff occurrences"},
		{"reused", `<GPIF><MasterBars><MasterBar><Bars>0</Bars></MasterBar></MasterBars><Bars><Bar id="0"><Voices>` + strings.Repeat("0 ", 1024) + `</Voices></Bar></Bars><Voices><Voice id="0"><Beats>` + strings.Repeat("0 ", 1024) + `</Beats></Voice></Voices></GPIF>`, "expanded score"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := gp.Parse(boundaryArchive(t, tc.source)); err == nil || !strings.Contains(err.Error(), tc.reason) {
				t.Fatalf("expected %s, got %v", tc.reason, err)
			}
		})
	}
}

func TestGPXMemberSectors(t *testing.T) {
	const sector = 4096
	data := make([]byte, 4+3*sector)
	copy(data, "BCFS")
	entry := data[4+sector:]
	binary.LittleEndian.PutUint32(entry, 2)
	copy(entry[4:], "score.gpif")
	xml := []byte("<GPIF><GPVersion>6</GPVersion></GPIF>")
	copy(entry[sector:], xml)
	binary.LittleEndian.PutUint32(entry[0x8c:], uint32(len(xml)))
	binary.LittleEndian.PutUint32(entry[0x94:], 2)
	boundaryParse(t, data)
	for _, tc := range []struct {
		name          string
		pointer, size uint32
	}{
		{"self", 1, 1}, {"outside", 3, 1}, {"missing", 0, 1}, {"truncated", 2, sector + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			binary.LittleEndian.PutUint32(entry[0x94:], tc.pointer)
			binary.LittleEndian.PutUint32(entry[0x8c:], tc.size)
			if _, err := gp.Parse(data); err == nil || !strings.Contains(err.Error(), "GPX member") {
				t.Fatalf("expected member error, got %v", err)
			}
		})
	}
}

func TestLegacyLengthPrefixedLabels(t *testing.T) {
	for _, tc := range []struct {
		path, want string
		label      func(*gp.Song) string
	}{
		{"../testdata/gp3/mix-table-events.gp3", "C", func(s *gp.Song) string { return s.Tracks[0].Measures[3].Voices[0].Beats[0].Effect.Chord.Name }},
		{"../testdata/gp5/notes.gp5", "Moderate", func(s *gp.Song) string { return s.TempoName }},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s, err := gp.ParseFile(tc.path)
			if err != nil {
				t.Fatal(err)
			}
			for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
				if got := tc.label(song); got != tc.want {
					t.Errorf("got %q, want %q", got, tc.want)
				}
			}
		})
	}
}

func TestGP5OverflowingChordNameLength(t *testing.T) {
	source, err := os.ReadFile("../testdata/gp5/Unknown Chord Extension.gp5")
	if err != nil {
		t.Fatal(err)
	}
	pos := bytes.Index(source, []byte("\x03Cm9"))
	if pos < 0 {
		t.Fatal("missing control chord")
	}
	source[pos] = 32 // Exceeds the field width. Padding must not become name text.
	song := boundaryParse(t, source)
	for _, score := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
		ch := score.Tracks[0].Measures[0].Voices[0].Beats[0].Effect.Chord
		if ch == nil || ch.Name != "Cm9" || ch.FirstFret == nil || *ch.FirstFret != 1 {
			t.Fatalf("invalid chord after name overflow: %#v", ch)
		}
	}
}

func TestValidateSoundingPitchAndMixerOrder(t *testing.T) {
	song := playbackContractSong(t)
	song.Channels[0].Volume = -1
	song.Channels[0].Balance = -1
	song.Tracks[0].CapoFret = 61
	note := &song.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0]
	note.Effect.Graces = []gp.GraceEffect{{Fret: 4, Duration: 16, Velocity: gp.Forte}}
	want := []string{"score.channel.volume", "score.channel.balance", "score.note.sounding-midi", "score.grace.sounding-midi"}
	for range 10 {
		var codes []string
		for _, d := range gp.ValidateSong(song) {
			codes = append(codes, d.Code)
		}
		if !slices.Equal(codes, want) {
			t.Fatalf("got %v, want %v", codes, want)
		}
	}
}

func TestGraceBeatKeepsAuthoredPickStroke(t *testing.T) {
	s := playbackContractSong(t)
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces = []gp.GraceEffect{{Fret: 2, Duration: 16, Velocity: gp.Forte}}
	xml := boundaryGPIF(t, boundaryExport(t, s))
	const mark = `<Properties><Property name="PickStroke"><Direction>Down</Direction></Property></Properties>`
	xml = strings.Replace(xml, "</GraceNotes>", "</GraceNotes>"+mark, 1)
	song := boundaryParse(t, boundaryArchive(t, xml))
	for _, score := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
		beats := score.Tracks[0].Measures[0].Voices[0].Beats
		if len(beats) != 2 || beats[0].Effect.PickStroke != gp.BeatStrokeDirectionDown || beats[1].Effect.PickStroke != gp.BeatStrokeDirectionNone || beats[0].ExactStart.Compare(*beats[1].ExactStart) != 0 {
			t.Fatal("grace stroke was lost, moved to the main beat or changed timing")
		}
	}
}

func TestLegacyPlaybackBindings(t *testing.T) {
	for _, path := range []string{"../testdata/gp4/colors.gp4", "../testdata/gp5/colors.gp5"} {
		t.Run(path, func(t *testing.T) {
			song, err := gp.ParseFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
				for i, primary := range []uint8{0, 2, 4, 6} {
					track := s.Tracks[i]
					if got := s.Channels[track.ChannelIndex].Channel; got != primary {
						t.Fatalf("track %d primary=%d, want %d", i, got, primary)
					}
				}
			}
		})
	}
}

func TestExportPedalAfterRelease(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp8/section-track-names.gp")
	if err != nil {
		t.Fatal(err)
	}
	measures := s.Tracks[0].Measures
	measures[0].SustainPedals = []gp.SustainPedalMarker{{Type: gp.SustainPedalTypeDown}}
	measures[1].SustainPedals = []gp.SustainPedalMarker{{Type: gp.SustainPedalTypeRelease, Position: 0.25}, {Type: gp.SustainPedalTypeDown, Position: 0.5}}
	got := boundaryParse(t, boundaryExport(t, s)).Tracks[0].Measures[1].SustainPedals
	if !slices.Equal(got, measures[1].SustainPedals) {
		t.Fatalf("pedal transitions changed: %v", got)
	}
}

func TestPercussionTablature(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp8/canon-audio-track.gp")
	if err != nil {
		t.Fatal(err)
	}
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		for _, idx := range []int{4, 8} {
			tr := song.Tracks[idx]
			settings := tr.Staves[0].NotationSettings
			if !tr.PercussionTrack || settings == nil || !settings.Tablature || !tr.Settings.Tablature {
				t.Fatalf("track %d percussion=%v flags=%+v", idx, tr.PercussionTrack, settings)
			}
		}
	}
}
func TestEmptyGP5SecondaryVoice(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp5/nightwish.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		for i, m := range song.Tracks[7].Measures {
			if len(m.Voices) > 1 && len(m.Voices[1].Beats) > 0 {
				t.Fatalf("unexpected secondary beat in measure %d", i)
			}
		}
	}
}

func TestLegacyChannelPorts(t *testing.T) {
	source, err := os.ReadFile("../testdata/gp4/colors.gp4")
	if err != nil {
		t.Fatal(err)
	}
	const offset = 1082
	if !bytes.Equal(source[offset:offset+16], []byte{1, 0, 0, 0, 3, 0, 0, 0, 4, 0, 0, 0, 24, 0, 0, 0}) {
		t.Fatal("legacy port fixture moved")
	}
	for _, tc := range []struct {
		port, channel, effect byte
		invalid               bool
	}{
		{2, 3, 4, false}, {4, 10, 10, false}, {5, 3, 4, true}, {0, 3, 4, true}, {1, 17, 4, true}, {1, 3, 17, true},
	} {
		data := bytes.Clone(source)
		data[offset], data[offset+4], data[offset+8] = tc.port, tc.channel, tc.effect
		if tc.invalid {
			if _, e := gp.Parse(data); e == nil {
				t.Errorf("accepted invalid routing %+v", tc)
			}
			continue
		}
		s := boundaryParse(t, data)
		for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
			tr := song.Tracks[1]
			ch := song.Channels[tr.ChannelIndex]
			base := 16 * (tc.port - 1)
			if ch.Channel != base+tc.channel-1 || ch.EffectChannel != base+tc.effect-1 {
				t.Errorf("routing %+v became %d/%d", tc, ch.Channel, ch.EffectChannel)
			}
		}
	}
	data := bytes.Clone(source)
	data[offset+4] = 1
	s := boundaryParse(t, data)
	a, b := s.Tracks[0].ChannelIndex, s.Tracks[1].ChannelIndex
	if a == b || s.Channels[a].EffectChannel != 1 || s.Channels[b].EffectChannel != 3 {
		t.Fatalf("shared table entry overwrote routing: %+v / %+v", s.Channels[a], s.Channels[b])
	}
}

func TestGP5TrackFlags(t *testing.T) {
	data, err := os.ReadFile("../testdata/gp5/colors.gp5")
	if err != nil {
		t.Fatal(err)
	}
	const flags = 1255
	if data[flags] != 8 {
		t.Fatal("track fixture moved")
	}
	for _, value := range []byte{8, 2, 4, 14} {
		data[flags] = value
		song := boundaryParse(t, data)
		tr := song.Tracks[0]
		if tr.Visible != (value&8 != 0) || tr.TwelveStringedGuitarTrack != (value&2 != 0) || tr.BanjoTrack != (value&4 != 0) {
			t.Errorf("flags %#x decoded as visible=%t 12-string=%t banjo=%t", value, tr.Visible, tr.TwelveStringedGuitarTrack, tr.BanjoTrack)
		}
		if boundaryParse(t, boundaryExport(t, song)).Tracks[0].Visible != (value&8 != 0) {
			t.Error("visibility changed on export")
		}
	}
}

func TestIndentedSectionCDATA(t *testing.T) {
	base := boundaryGPIF(t, boundaryStrictExport(t, textContractSong(t)))
	for _, tc := range []struct{ content, want string }{
		{"\n\t<![CDATA[  Keep & < >  ]]>\n", "  Keep & < >  "},
		{"\r\n<![CDATA[]]>\r\n", ""},
		{"  plain &amp; simple  ", "  plain & simple  "},
		{"prefix <![CDATA[  middle  ]]> suffix", "prefix   middle   suffix"},
	} {
		xml := strings.Replace(base, "<![CDATA[Verse]]>", tc.content, 1)
		s := boundaryParse(t, boundaryArchive(t, xml))
		for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
			if text := song.MeasureHeaders[0].Marker.Text; text != tc.want {
				t.Errorf("got %q, want %q", text, tc.want)
			}
		}
	}
}

func TestAttachedGraceStem(t *testing.T) {
	s := playbackContractSong(t)
	s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Graces = []gp.GraceEffect{{Fret: 2, Duration: 16, Velocity: gp.Forte}}
	xml := boundaryGPIF(t, boundaryExport(t, s))
	const stem = "<UserTransposedPitchStemOrientation>Downward</UserTransposedPitchStemOrientation>"
	xml = strings.Replace(xml, "</GraceNotes>", "</GraceNotes>"+stem, 1)
	data := boundaryExport(t, boundaryParse(t, boundaryArchive(t, xml)))
	if strings.Count(boundaryGPIF(t, data), stem) != 1 {
		t.Error("lost attached grace stem direction")
	}
}

func TestGraceKeepsItsOwnBend(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp7/bends-advanced.gp")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
		for _, bar := range []int{12, 13} {
			beats := s.Tracks[0].Measures[bar].Voices[0].Beats
			if len(beats) < 2 || beats[0].Notes[0].Effect.Bend == nil || beats[0].ExactStart.Compare(*beats[1].ExactStart) != 0 {
				t.Fatalf("bar %d lost grace bend or advanced the main beat", bar)
			}
		}
	}
}

func TestGPIFMixerRejectsInvalidLevels(t *testing.T) {
	s := playbackContractSong(t)
	original := boundaryGPIF(t, boundaryExport(t, s))
	for _, test := range []struct{ kind, position, value, code string }{
		{"11", "0", "NaN", "Pan.Value"},
		{"11", "0", "1.2", "Pan.Range"},
		{"11", "NaN", "0.4", "Pan.Range"},
		{"12", "NaN", "0.4", "Volume.Range"},
	} {
		event := "<Automations><Automation><Type>DSPParam_" + test.kind + "</Type><Bar>0</Bar><Position>" + test.position + "</Position><Value>" + test.value + "</Value></Automation></Automations>"
		body := strings.Replace(original, "</ChannelStrip>", event+"</ChannelStrip>", 1)
		result, err := gp.ParseWithOptions(boundaryArchive(t, body), gp.ParseOptions{})
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, diag := range result.Diagnostics {
			if diag.Code == "GPIF.ChannelStrip.Automation."+test.code+".Invalid" {
				found = true
			}
		}
		if !found || len(result.Song.VolumeAutomations) != 0 || len(result.Song.PanAutomations) != 0 {
			t.Errorf("bad %s at %s = %s, diagnostics %+v", test.kind, test.position, test.value, result.Diagnostics)
		}
	}
}

func TestGPIFChannelStripLevels(t *testing.T) {
	original := boundaryGPIF(t, boundaryExport(t, playbackContractSong(t)))
	start := strings.Index(original, "<ChannelStrip>")
	if start < 0 {
		t.Fatal("missing channel strip")
	}
	_, parameters, ok := strings.Cut(original[start:], "<Parameters>")
	_, suffix, closed := strings.Cut(parameters, "</Parameters>")
	if !ok || !closed {
		t.Fatal("missing channel strip parameters")
	}
	start = len(original) - len(parameters)
	end := len(original) - len(suffix) - len("</Parameters>")
	levels := func(values string) []byte {
		return boundaryArchive(t, original[:start]+"0 0 0 0 0 0 0 0 0 0 0 "+values+original[end:])
	}
	for _, v := range []string{"NaN 0.5", "0.5 +Inf", "-0.01 0.25", "0.25 1.01", "loud 0.5"} {
		if _, err := gp.Parse(levels(v)); err == nil {
			t.Errorf("invalid mixer parameters %q accepted", v)
		}
	}
	short := boundaryParse(t, levels("0.25"))
	if short.Channels[0].Balance != 32 {
		t.Errorf("lost balance before absent volume: %d", short.Channels[0].Balance)
	}
}
