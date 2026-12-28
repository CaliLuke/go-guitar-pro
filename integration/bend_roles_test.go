// SPDX-License-Identifier: MIT
package integration_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	gp "github.com/CaliLuke/go-guitar-pro"
)

func TestGP8BendControlRoles(t *testing.T) {
	for _, offsets := range [][]float64{{0, 35, 65, 100}, {0, 50, 50, 35}, {0, 50, 65.5, 35.5}} {
		song := dynamicPolicySong(t, 47, false)
		beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
		beat.Notes[1].Velocity = 47
		points := make([]gp.BendPoint, 4)
		for i, offset := range offsets {
			points[i] = gp.BendPoint{Position: uint8(math.Round(offset * 12 / 100)), ExactOffset: &offset}
			if i == 1 || i == 2 {
				points[i].Value = 2
			}
		}
		beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: points}
		if ds := gp.ValidateSong(song); len(ds) != 0 {
			t.Fatalf("offsets %v diagnostics %#v", offsets, ds)
		}
		before := append([]gp.BendPoint(nil), points...)
		opts := gp.ExportOptions{LossPolicy: gp.ExportLossPolicy{RequirePreservation: true}}
		preflight := gp.PreflightExport(song, gp.ExportFormatGP8, opts)
		data, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, opts)
		if err != nil || len(report.Entries) != 0 || !reflect.DeepEqual(report, preflight) {
			t.Fatalf("export %v %#v", err, report)
		}
		parsed, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend.Points
		if len(got) != 4 {
			t.Fatalf("controls %#v", got)
		}
		for i, p := range got {
			offset := float64(p.Position) * 100 / 12
			if p.ExactOffset != nil {
				offset = *p.ExactOffset
			}
			if offset != offsets[i] || p.Value != points[i].Value {
				t.Fatalf("role %d got %#v want %v", i, p, points[i])
			}
		}
		if !reflect.DeepEqual(points, before) {
			t.Fatal("export mutated controls")
		}
	}
}
func TestGP8BendRoleFixture(t *testing.T) {
	for _, path := range []string{"../testdata/gp7/canon-audio-track.gp", "../testdata/gp8/canon-audio-track.gp"} {
		song, err := gp.ParseFile(path)
		if err != nil {
			t.Fatal(err)
		}
		data, _, exportErr := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
		if exportErr != nil {
			t.Fatal(exportErr)
		}
		wantEvent := gp.SoundAutomation{Bar: 179, Position: 1.0 / 3, Sound: 1}
		if len(song.Tracks[2].SoundAutomations) != 3 || song.Tracks[2].SoundAutomations[1] != wantEvent {
			t.Fatalf("unexpected source sound events %#v", song.Tracks[2].SoundAutomations)
		}
		parsed, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(parsed.Tracks[2].SoundAutomations, song.Tracks[2].SoundAutomations) {
			t.Fatal("valid sound events were lost during bend export")
		}
	}
}

func TestGP8ControlRolesRejectArbitraryWhammyOrder(t *testing.T) {
	song := dynamicPolicySong(t, 47, false)
	song.Tracks[0].Measures[0].Voices[0].Beats[1].Effect.TremoloBar = &gp.BendEffect{Points: []gp.BendPoint{{}, {Position: 9, Value: 1}, {Position: 6, Value: 2}, {Position: 4}}}
	data, _, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
	if err == nil || len(data) != 0 || !strings.Contains(err.Error(), "precedes offset") {
		t.Fatalf("whammy order rejection changed: %v", err)
	}
}

func TestGP8BendRoleBoundaries(t *testing.T) {
	for _, points := range [][]gp.BendPoint{
		{{}, {Position: 9, Value: 2}, {Position: 3}},
		{{}, {Position: 9, Value: 1}, {Position: 9, Value: 2}, {Position: 3}},
		{{}, {Position: 9, Value: 2}, {Position: 9, Value: 2}, {Position: 3}, {Position: 12}},
		{{Position: 6}, {Position: 3, Value: 2}, {Position: 9, Value: 2}, {Position: 4}},
	} {
		song := dynamicPolicySong(t, 47, false)
		beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
		beat.Notes[1].Velocity = 47
		beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: points}
		data, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
		if err == nil || len(data) != 0 {
			t.Fatalf("unordered arbitrary curve accepted %#v %#v", points, report)
		}
	}
	for _, offset := range []float64{-0.01, 100.01, math.NaN(), math.Inf(1)} {
		song := dynamicPolicySong(t, 47, false)
		song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend = &gp.BendEffect{Points: []gp.BendPoint{{}, {Position: 6, Value: 2}, {Position: 6, Value: 2}, {ExactOffset: &offset}}}
		data, _, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
		if err == nil || len(data) != 0 {
			t.Fatalf("invalid exact offset %v accepted", offset)
		}
	}
}

func TestGP8BendTerminalHoldDoesNotInventControlRoles(t *testing.T) {
	for _, test := range []struct{ points, want []gp.BendPoint }{
		{[]gp.BendPoint{{}, {Position: 3, Value: 1}, {Position: 12, Value: 1}}, []gp.BendPoint{{}, {Position: 3, Value: 1}}},
		{[]gp.BendPoint{{}, {Position: 3, Value: 1}}, []gp.BendPoint{{}, {Position: 3, Value: 1}}},
		{[]gp.BendPoint{{}, {Position: 3, Value: 1}, {Position: 12, Value: 1}, {Position: 3, Value: 1}}, []gp.BendPoint{{}, {Position: 3, Value: 1}, {Position: 12, Value: 1}, {Position: 3, Value: 1}}},
	} {
		song := dynamicPolicySong(t, 47, false)
		beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
		beat.Notes[1].Velocity = 47
		beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: test.points}
		before := append([]gp.BendPoint(nil), test.points...)
		data, _, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		parsed, err := gp.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend.Points
		if !reflect.DeepEqual(got, test.want) {
			t.Fatalf("authored%#v reparsed%#v want%#v", test.points, got, test.want)
		}
		if !reflect.DeepEqual(test.points, before) {
			t.Fatal("export mutated authored curve")
		}
	}
}

func TestBendReleaseBeforeTerminalHold(t *testing.T) {
	song := dynamicPolicySong(t, 47, false)
	points := []gp.BendPoint{{}, {Position: 3, Value: 2}, {Position: 6, Value: 2}, {Position: 9}, {Position: 12}}
	beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
	beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: points}
	parsed := boundaryParse(t, boundaryExport(t, song))
	curve := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend
	if curve == nil || !reflect.DeepEqual(curve.Points, points[:4]) {
		t.Fatalf("bend and release lost before terminal hold: %+v", curve)
	}
}

func TestDelayedBendTiming(t *testing.T) {
	for _, tc := range []struct {
		name   string
		points []gp.BendPoint
		end    int
	}{
		{"rise", []gp.BendPoint{{}, {Position: 3}, {Position: 9, Value: 2}, {Position: 12, Value: 2}}, 3},
		{"release", []gp.BendPoint{{Value: 4}, {Position: 3, Value: 4}, {Position: 9}, {Position: 12}}, 3},
		{"rise and release", []gp.BendPoint{{}, {Position: 2}, {Position: 4, Value: 2}, {Position: 6, Value: 2}, {Position: 9}, {Position: 12}}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			song := dynamicPolicySong(t, 47, false)
			before := append([]gp.BendPoint(nil), tc.points...)
			beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
			beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: tc.points}
			parsed := boundaryParse(t, boundaryExport(t, song))
			got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend
			if got == nil || !reflect.DeepEqual(got.Points, before[1:tc.end]) || !reflect.DeepEqual(before, tc.points) {
				t.Fatalf("lost delayed ramp: %+v", got)
			}
		})
	}
}

func TestBendPitchControls(t *testing.T) {
	for _, tc := range []struct {
		name         string
		points, want []gp.BendPoint
	}{
		{"vibrato on a plateau", []gp.BendPoint{{}, {Position: 2, Value: 4}, {Position: 4, Value: 4, Vibrato: true}, {Position: 6, Value: 4}, {Position: 9}, {Position: 12}}, []gp.BendPoint{{}, {Position: 2, Value: 4}, {Position: 6, Value: 4}, {Position: 9}}},
		{"prebend return", []gp.BendPoint{{Value: 4}, {Position: 1}, {Position: 5, Value: 4}, {Position: 12, Value: 4}}, []gp.BendPoint{{Value: 4}, {Position: 1}, {Position: 1}, {Position: 5, Value: 4}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			song := dynamicPolicySong(t, 47, false)
			before := append([]gp.BendPoint(nil), tc.points...)
			beat := &song.Tracks[0].Measures[0].Voices[0].Beats[1]
			beat.Notes[0].Effect.Bend = &gp.BendEffect{Points: tc.points}
			parsed := boundaryParse(t, boundaryExport(t, song))
			got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend
			if got == nil || !reflect.DeepEqual(got.Points, tc.want) || !reflect.DeepEqual(tc.points, before) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLegacyBendArrival(t *testing.T) {
	s, err := gp.ParseFile("../testdata/gp3/bends.gp3")
	if err != nil {
		t.Fatal(err)
	}
	source := s
	for i := 0; i < 2; i++ {
		bend := s.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Bend
		want := []gp.BendPoint{{}, {Position: 3, Value: 4}, {Position: 12, Value: 4}}
		if got := bend.PlaybackPoints(); !reflect.DeepEqual(got, want) {
			t.Fatalf("pass %d: arrival %+v", i, got)
		}
		raw := boundaryExport(t, s)
		xml := boundaryGPIF(t, raw)
		middle := strings.SplitN(xml, `name="BendMiddleOffset1"`, 2)
		if len(middle) != 2 || !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(middle[1], ">")), "<Float>25</Float>") {
			t.Fatalf("pass %d: bend no longer arrives at the first quarter", i)
		}
		for name, expect := range map[string]string{"BendMiddleOffset2": "100", "BendDestinationOffset": "25"} {
			field := strings.SplitN(xml, `name="`+name+`"`, 2)
			if len(field) != 2 || !strings.HasPrefix(strings.TrimSpace(strings.TrimPrefix(field[1], ">")), "<Float>"+expect+"</Float>") {
				t.Fatalf("pass %d: %s lost native hold", i, name)
			}
		}
		s = boundaryParse(t, raw)
	}

	bend := source.Tracks[0].Measures[0].Voices[0].Beats[0].Notes[0].Effect.Bend
	bend.Points[1].Position = 9
	if got := bend.PlaybackPoints(); len(got) != 2 || got[1].Position != 9 {
		t.Fatalf("stale hold after edit: %+v", got)
	}
}

func TestGP8LinearBendAtEveryPosition(t *testing.T) {
	song := dynamicPolicySong(t, 47, false)
	points := make([]gp.BendPoint, 13)
	for i := range points {
		points[i] = gp.BendPoint{Position: uint8(i), Value: int8(i)}
	}
	song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend = &gp.BendEffect{Points: points}
	parsed := boundaryParse(t, boundaryExport(t, song))
	got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend
	if got == nil || !reflect.DeepEqual(got.Points, []gp.BendPoint{points[0], points[12]}) {
		t.Fatalf("lost linear ramp: %+v", got)
	}
}

func TestGP8LinearBendBinaryOffsets(t *testing.T) {
	song := dynamicPolicySong(t, 47, false)
	points := make([]gp.BendPoint, 13)
	for i := range points {
		offset := float64(i) * 100 / 60
		points[i] = gp.BendPoint{Position: uint8(math.Round(float64(i) / 5)), ExactOffset: &offset, Value: int8(i)}
	}
	song.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend = &gp.BendEffect{Points: points}
	parsed := boundaryParse(t, boundaryExport(t, song))
	got := parsed.Tracks[0].Measures[0].Voices[0].Beats[1].Notes[0].Effect.Bend
	if got == nil || len(got.Points) != 2 || got.Points[1].ExactOffset == nil || *got.Points[1].ExactOffset != 20 || got.Points[1].Value != 12 {
		t.Fatalf("lost binary ramp: %+v", got)
	}
}

func TestLegacyRepeatedBendConversion(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/canon.gp5")
	if err != nil {
		t.Fatal(err)
	}
	data, report, err := gp.ExportWithReport(song, gp.ExportFormatGP8, gp.ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	parsed := boundaryParse(t, data)
	for _, tc := range []struct {
		track, bar int
		ticks      []float64
		heights    []int8
	}{
		{0, 90, []float64{0, 3, 60, 3}, []int8{0, 4, 4, 4}},
		{0, 117, []float64{0, 17, 49, 8}, []int8{0, 4, 4, 0}},
		{3, 117, []float64{0, 10, 60, 10}, []int8{0, 2, 2, 2}},
		{5, 189, []float64{0, 60}, []int8{0, 7}},
		{5, 190, []float64{0, 60}, []int8{7, 6}},
	} {
		location := gp.ScoreLocation{Track: tc.track, Measure: tc.bar}
		normalized := false
		for _, entry := range report.Entries {
			if entry.Location == location && entry.Code == "gp8.normalize.bend-curve" {
				normalized = true
			}
		}
		bend := parsed.Tracks[tc.track].Measures[tc.bar].Voices[0].Beats[0].Notes[0].Effect.Bend
		if !normalized || bend == nil || len(bend.Points) != len(tc.ticks) {
			t.Errorf("track %d bar %d missing reported bend projection: %+v", tc.track, tc.bar, bend)
			continue
		}
		for i, p := range bend.Points {
			tick := float64(p.Position) * 5
			if p.ExactOffset != nil {
				tick = *p.ExactOffset * 0.6
			}
			if math.Abs(tick-tc.ticks[i]) > 1e-8 || p.Value != tc.heights[i] {
				t.Errorf("track %d bar %d control %d: %v,%v", tc.track, tc.bar, i, tick, p.Value)
			}
		}
	}
}

func TestLegacyBendWithEarlyPeak(t *testing.T) {
	for _, path := range []string{"../testdata/gp3/bends.gp3", "../testdata/gp4/bends.gp4", "../testdata/gp5/bends.gp5"} {
		t.Run(path, func(t *testing.T) {
			song, err := gp.ParseFile(path)
			if err != nil {
				t.Fatal(err)
			}
			parsed := boundaryParse(t, boundaryExport(t, song))
			bend := parsed.Tracks[0].Measures[1].Voices[0].Beats[0].Notes[0].Effect.Bend
			want := []gp.BendPoint{{}, {Position: 1, Value: 12}, {Position: 1, Value: 12}, {Position: 9, Value: 6}}
			if bend == nil || !reflect.DeepEqual(bend.Points, want) {
				t.Errorf("lost early peak: %+v", bend)
			}
		})
	}
}

func TestLegacyTiedPrebend(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/motherload-percussion-grace.gp5")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
		beats := s.Tracks[2].Measures[151].Voices[0].Beats
		if beats[1].Notes[0].Effect.Bend == nil || beats[2].Notes[0].Effect.Bend != nil {
			t.Fatal("prebend release must end on the authored beat")
		}
	}
}

func TestLegacyTiedBendSpans(t *testing.T) {
	for _, tc := range []struct {
		file                                string
		track, bar, beat, nextBar, nextBeat int
		peak, end                           int8
	}{
		{"gp4/fade-to-black.gp4", 2, 78, 1, 78, 2, 4, 0},
		{"gp4/fade-to-black.gp4", 2, 79, 3, 80, 0, 4, 0},
		{"gp4/fade-to-black.gp4", 6, 162, 1, 162, 2, 4, 4},
		{"gp4/fade-to-black.gp4", 6, 169, 4, 169, 5, 0, 1},
		{"gp5/canon.gp5", 5, 189, 0, 190, 0, 7, 6},
	} {
		t.Run(tc.file, func(t *testing.T) {
			song, err := gp.ParseFile("../testdata/" + tc.file)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
				bars := s.Tracks[tc.track].Measures
				origin := bars[tc.bar].Voices[0].Beats[tc.beat].Notes[0].Effect.Bend.PlaybackPoints()
				dest := bars[tc.nextBar].Voices[0].Beats[tc.nextBeat].Notes[0].Effect.Bend.PlaybackPoints()
				if len(origin) < 2 || len(dest) < 2 || origin[len(origin)-1].Value != tc.peak || dest[0].Value != tc.peak || dest[len(dest)-1].Value != tc.end {
					t.Fatalf("bar %d beat %d: tied bend does not connect at %d and end at %d", tc.bar, tc.beat, tc.peak, tc.end)
				}
			}
		})
	}
}

func TestLegacyNativeBendTiming(t *testing.T) {
	song, err := gp.ParseFile("../testdata/gp5/canon.gp5")
	if err != nil {
		t.Fatal(err)
	}
	reopened := boundaryParse(t, boundaryExport(t, song))
	for _, tc := range []struct {
		bar       int
		positions []uint8
	}{
		{55, []uint8{0, 4, 6, 3}},
		{196, []uint8{0, 6, 12, 6}},
	} {
		points := reopened.Tracks[0].Measures[tc.bar].Voices[0].Beats[0].Notes[0].Effect.Bend.Points
		var got []uint8
		for _, p := range points {
			got = append(got, p.Position)
		}
		if !reflect.DeepEqual(got, tc.positions) {
			t.Errorf("bar %d controls %v, want %v", tc.bar, got, tc.positions)
		}
	}
	bend := song.Tracks[0].Measures[196].Voices[0].Beats[0].Notes[0].Effect.Bend
	bend.Points[1].Position = 3
	edited := boundaryParse(t, boundaryExport(t, song))
	points := edited.Tracks[0].Measures[196].Voices[0].Beats[0].Notes[0].Effect.Bend.Points
	if points[0].Position != 3 {
		t.Fatalf("edited delayed bend starts at %d", points[0].Position)
	}
}

func TestLegacyBendVibrato(t *testing.T) {
	for _, tc := range []struct {
		file             string
		track, bar, beat int
	}{
		{"gp4/fade-to-black.gp4", 6, 188, 0},
		{"gp5/canon.gp5", 0, 46, 0},
		{"gp5/canon.gp5", 5, 190, 0},
	} {
		s := nativeFixture(t, tc.file)
		effect := func(song *gp.Song) *gp.NoteEffect {
			return &song.Tracks[tc.track].Measures[tc.bar].Voices[0].Beats[tc.beat].Notes[0].Effect
		}
		for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
			e := effect(song)
			if e.Bend == nil || e.Vibrato || e.VibratoStrength != gp.NoteVibratoNone {
				t.Errorf("%s bar %d unexpected bend vibrato %v", tc.file, tc.bar+1, e.VibratoStrength)
			}
		}
		effect(s).VibratoStrength = gp.NoteVibratoWide
		if effect(boundaryParse(t, boundaryExport(t, s))).VibratoStrength != gp.NoteVibratoWide {
			t.Error("lost edited bend vibrato")
		}
	}
}

func TestGP5BendVibratoIntoHammer(t *testing.T) {
	s := nativeFixture(t, "gp5/motherload-percussion-grace.gp5")
	for _, song := range []*gp.Song{s, boundaryParse(t, boundaryExport(t, s))} {
		for _, track := range []int{2, 3} {
			for _, pos := range []struct {
				bar, beat int
				want      bool
			}{{147, 8, false}, {147, 9, true}, {148, 0, true}, {151, 0, false}} {
				e := song.Tracks[track].Measures[pos.bar].Voices[0].Beats[pos.beat].Notes[0].Effect
				if e.Vibrato != pos.want || (e.VibratoStrength == gp.NoteVibratoSlight) != pos.want {
					t.Errorf("track %d bar %d beat %d vibrato %v, want %t", track, pos.bar, pos.beat, e.VibratoStrength, pos.want)
				}
			}
		}
	}
}

func TestGP5TiedVibratoRelease(t *testing.T) {
	song := nativeFixture(t, "gp5/canon.gp5")
	for _, s := range []*gp.Song{song, boundaryParse(t, boundaryExport(t, song))} {
		beats := s.Tracks[0].Measures[183].Voices[0].Beats
		from, to := beats[0].Notes[0].Effect, beats[1].Notes[0].Effect
		if from.VibratoStrength != gp.NoteVibratoSlight || to.Vibrato || from.Bend == nil || to.Bend == nil {
			t.Errorf("release vibrato %v -> %v", from.VibratoStrength, to.VibratoStrength)
			continue
		}
		if p := from.Bend.Points; p[len(p)-1].Value != 0 || p[1].Value != 4 {
			t.Errorf("release did not finish on its own beat: %v", p)
		}
		for _, p := range to.Bend.Points {
			if p.Value != 0 {
				t.Errorf("tied hold changed pitch: %v", p)
			}
		}
	}
}
