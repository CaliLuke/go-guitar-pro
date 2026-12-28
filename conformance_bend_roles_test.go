// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/binary"
	"encoding/xml"
	"math"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type curveGraceFact struct {
	Track, Staff, Bar, Voice, Beat, Note       int
	GraceType, String, Fret, Duration, Dynamic int
	Bend                                       []retainedBendControl
	Slide                                      int
	Hammer                                     bool
}
type retainedBendControl struct{ Offset, Value float64 }

func TestConformanceBendControlRoles(t *testing.T) {
	runConformanceBendControlRoles(newConformanceRun(t))
}
func runConformanceBendControlRoles(run *conformanceRun) {
	runConformanceBendTerminalHold(run)
	t := run.t
	legacy := parseTestFixture(t, "testdata/gp3/bends.gp3")
	delayedLegacy := legacyBendGesture(t, 0, 0)
	run.Normalized("BendEffect.Points", len(firstConformanceBend(t, delayedLegacy).Points), 3)
	delayedWire := conformanceOwnedBendWire(t, mustStringNumberExport(t, delayedLegacy), 0, 0, 0, 0, 0)
	run.Wire("gpifProperty.Float", delayedWire["BendOriginOffset"], "25")
	lowered := legacyBendGesture(t, 100, 50)
	loweredData := mustStringNumberExport(t, lowered)
	loweredWire := conformanceOwnedBendWire(t, loweredData, 0, 0, 0, 0, 0)
	run.Wire("gpifProperty.Float", loweredWire["BendMiddleValue"], "50.000000")
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(loweredWire), []string{"0", "25", "25", "100"})
	reopened, err := Parse(loweredData)
	if err != nil {
		t.Fatal(err)
	}
	run.Normalized("BendEffect.Points", simplifyNoteBendPoints(firstConformanceBend(t, reopened).Points), []BendPoint{{Value: 4}, {Position: 3, Value: 2}, {Position: 12, Value: 4}})
	legacyWire := conformanceOwnedBendWire(t, mustStringNumberExport(t, legacy), 0, 0, 0, 0, 0)
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(legacyWire), []string{"0", "25", "100", "25"})
	release := conformanceCurveSong(t)
	conformanceCurveSetCurve(release, "bend", &BendEffect{Points: []BendPoint{{Value: 7}, {Position: 12, Value: 6}}})
	releaseWire := readCurveWire(t, mustStringNumberExport(t, release)).bend
	run.Wire("gpifProperty.Float", releaseWire["BendMiddleValue"], "175.000000")
	delayed := conformanceCurveSong(t)
	conformanceCurveSetCurve(delayed, "bend", &BendEffect{Points: []BendPoint{{}, {Position: 3}, {Position: 6, Value: 2}, {Position: 9, Value: 2}, {Position: 11}, {Position: 12}}})
	data, report := assertConsumerLossPolicy(t, delayed, []string{"gp8.normalize.bend-curve"})
	run.Report("M12-BEND-CONTROL-ROLES", reportCodes(report), []string{"gp8.normalize.bend-curve"})
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(readCurveWire(t, data).bend), []string{"25", "50", "75", "91.66666666666667"})
	dip := conformanceCurveSong(t)
	conformanceCurveSetCurve(dip, "bend", &BendEffect{Points: []BendPoint{{Value: 4}, {Position: 3}, {Position: 9, Value: 4}, {Position: 12, Value: 4}}})
	data, report = assertConsumerLossPolicy(t, dip, []string{"gp8.normalize.bend-curve"})
	run.Report("M12-BEND-CONTROL-ROLES", reportCodes(report), []string{"gp8.normalize.bend-curve"})
	wire := readCurveWire(t, data).bend
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(wire), []string{"0", "25", "25", "75"})
	run.Wire("gpifProperty.Float", wire["BendMiddleValue"], "0.000000")
	for _, values := range [][4]int8{{0, 2, 2, 0}, {4, 4, 4, 4}, {0, 0, 0, 0}} {
		song := conformanceRoleSong(t, values)
		bend := firstConformanceBend(t, song)
		run.Normalized("BendEffect.Points", len(bend.Points), 4)
		run.Preserved("BendPoint.ExactOffset", conformanceRoleOffsets(bend.Points), []float64{0, 50, 50, 35})
		run.Preserved("BendPoint.Position", []uint8{bend.Points[0].Position, bend.Points[1].Position, bend.Points[2].Position, bend.Points[3].Position}, []uint8{0, 6, 6, 4})
		run.Preserved("BendPoint.Value", []int8{bend.Points[0].Value, bend.Points[1].Value, bend.Points[2].Value, bend.Points[3].Value}, values[:])
		data, report := assertConsumerLossPolicy(t, song, []string{})
		run.Report("M12-BEND-CONTROL-ROLES", reportCodes(report), []string{})
		run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(readCurveWire(t, data).bend), []string{"0", "50", "50", "35"})
		parsed, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		run.Field("BendPoint.ExactOffset", conformanceRoleOffsets(firstConformanceBend(t, parsed).Points), []float64{0, 50, 50, 35})
	}
	for _, path := range []string{"testdata/gp7/canon-audio-track.gp", "testdata/gp8/canon-audio-track.gp"} {
		original, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		sourceWire := conformanceNoteBendWire(t, original, "177")
		run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(sourceWire), []string{"0.000000", "50.000000", "50.000000", "35.000000"})
		if sourceWire["BendOriginValue"] != "100.000000" || sourceWire["BendMiddleValue"] != "100.000000" || sourceWire["BendDestinationValue"] != "100.000000" {
			t.Fatalf("note177 wire %#v", sourceWire)
		}
		song := conformanceCanonRoleSong(t, path)
		bend := song.Tracks[0].Measures[47].Voices[0].Beats[0].Notes[0].Effect.Bend
		run.Field("BendPoint.ExactOffset", conformanceRoleOffsets(bend.Points), []float64{0, 50, 50, 35})
		data, _, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		// Resolve the exported occurrence through its voice and beat; note IDs can change.
		parsed, err := Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		got := parsed.Tracks[0].Measures[47].Voices[0].Beats[0].Notes[0]
		if got.String != 1 || got.Value != 19 {
			t.Fatalf("note177 owner %#v", got)
		}
		run.Field("BendPoint.ExactOffset", conformanceRoleOffsets(got.Effect.Bend.Points), []float64{0, 50, 50, 35})
		run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(conformanceOwnedBendWire(t, data, 0, 47, 0, 0, 0)), []string{"0", "50", "50", "35"})
	}
	runLegacyRepeatedBends(run)
}

func conformanceRoleSong(t *testing.T, values [4]int8) *Song {
	t.Helper()
	song := conformanceCurveSong(t)
	points := make([]BendPoint, 4)
	for i, offset := range []float64{0, 50, 50, 35} {
		points[i] = BendPoint{Position: uint8(math.Round(offset * 12 / 100)), ExactOffset: &offset, Value: values[i]}
	}
	conformanceCurveSetCurve(song, "bend", &BendEffect{Points: points})
	if diagnostics := ValidateSong(song); len(diagnostics) != 0 {
		t.Fatalf("invalid role score %#v", diagnostics)
	}
	return song
}
func conformanceRoleOffsets(points []BendPoint) []float64 {
	result := make([]float64, len(points))
	for i, p := range points {
		result[i] = resolvedBendOffset(p)
	}
	return result
}
func conformanceWireRoleOffsets(props map[string]string) []string {
	return []string{props["BendOriginOffset"], props["BendMiddleOffset1"], props["BendMiddleOffset2"], props["BendDestinationOffset"]}
}
func conformanceCanonRoleSong(t *testing.T, path string) *Song {
	t.Helper()
	song, err := ParseFile(path)
	if err != nil {
		t.Fatal(err)
	}
	events := song.Tracks[2].SoundAutomations
	if len(events) != 3 || events[1] != (SoundAutomation{Bar: 179, Position: 1.0 / 3, Sound: 1}) {
		t.Fatalf("source quarter-note sound position must import as a bar ratio: %#v", events)
	}
	return song
}
func conformanceNoteBendWire(t *testing.T, data []byte, id string) map[string]string {
	t.Helper()
	var doc struct {
		Notes []struct {
			ID         string `xml:"id,attr"`
			Properties []struct {
				Name  string `xml:"name,attr"`
				Float string `xml:"Float"`
			} `xml:"Properties>Property"`
		} `xml:"Notes>Note"`
	}
	if err := xml.Unmarshal(readCurveGPIF(t, data), &doc); err != nil {
		t.Fatal(err)
	}
	for _, note := range doc.Notes {
		if note.ID == id {
			result := map[string]string{}
			for _, p := range note.Properties {
				result[p.Name] = p.Float
			}
			return result
		}
	}
	t.Fatalf("missing wire note %s", id)
	return nil
}
func conformanceOwnedBendWire(t *testing.T, data []byte, track, bar, voice, beat, note int) map[string]string {
	t.Helper()
	var doc struct {
		MasterBars []struct {
			Bars string `xml:"Bars"`
		} `xml:"MasterBars>MasterBar"`
		Bars []struct {
			ID     string `xml:"id,attr"`
			Voices string `xml:"Voices"`
		} `xml:"Bars>Bar"`
		Voices []struct {
			ID    string `xml:"id,attr"`
			Beats string `xml:"Beats"`
		} `xml:"Voices>Voice"`
		Beats []struct {
			ID    string `xml:"id,attr"`
			Notes string `xml:"Notes"`
		} `xml:"Beats>Beat"`
	}
	if err := xml.Unmarshal(readCurveGPIF(t, data), &doc); err != nil {
		t.Fatal(err)
	}
	barID := strings.Fields(doc.MasterBars[bar].Bars)[track]
	for _, b := range doc.Bars {
		if b.ID != barID {
			continue
		}
		voiceID := strings.Fields(b.Voices)[voice]
		for _, v := range doc.Voices {
			if v.ID != voiceID {
				continue
			}
			beatID := strings.Fields(v.Beats)[beat]
			for _, be := range doc.Beats {
				if be.ID == beatID {
					return conformanceNoteBendWire(t, data, strings.Fields(be.Notes)[note])
				}
			}
		}
	}
	t.Fatal("missing owned bend wire")
	return nil
}
func runLegacyRepeatedBends(run *conformanceRun) {
	t := run.t
	early := parseTestFixture(t, "testdata/gp4/bends.gp4")
	peak := conformanceOwnedBendWire(t, mustStringNumberExport(t, early), 0, 1, 0, 0, 0)
	run.Wire("gpifProperty.Float", peak["BendMiddleValue"], "300.000000")
	run.Wire("gpifProperty.Float", peak["BendDestinationOffset"], "75")
	song := parseTestFixture(t, "testdata/gp5/canon.gp5")
	data, report, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{})
	if err != nil {
		t.Fatal(err)
	}
	var allowed []string
	for _, code := range reportCodes(report) {
		if code != "gp8.normalize.bend-curve" {
			allowed = append(allowed, code)
		}
	}
	strict, _, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{LossPolicy: ExportLossPolicy{RequirePreservation: true, AllowedCodes: allowed}})
	if err == nil || len(strict) != 0 {
		t.Fatal("strict export accepted unapproved bend simplification")
	}
	wire := conformanceOwnedBendWire(t, data, 0, 90, 0, 0, 0)
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(wire), []string{"0", "5", "100", "5"})
	run.Wire("gpifProperty.Float", wire["BendMiddleValue"], "100.000000")
	wire = conformanceOwnedBendWire(t, data, 5, 189, 0, 0, 0)
	run.Wire("gpifProperty.Float", wire["BendDestinationValue"], "175.000000")
	wire = conformanceOwnedBendWire(t, data, 5, 190, 0, 0, 0)
	run.Wire("gpifProperty.Float", wire["BendOriginValue"], "175.000000")
	run.Wire("gpifProperty.Float", wire["BendMiddleValue"], "162.500000")
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(wire), []string{"0", "50", "50", "100"})
	reopened, err := ParseWithOptions(data, ParseOptions{})
	if err != nil {
		t.Fatal(err)
	}
	quantized := slices.ContainsFunc(reopened.Diagnostics, func(d ParseDiagnostic) bool { return d.Code == "GPIF.Note.Property.BendNumber.Quantized" })
	run.Dispatch("gpifAuditDiagnostics:property.Name", quantized, false)
	second := conformanceOwnedBendWire(t, mustStringNumberExport(t, reopened.Song), 5, 190, 0, 0, 0)
	run.Dispatch("gpifLinearMidpoint:p.Name", second["BendMiddleValue"], "162.500000")
	held := conformanceOwnedBendWire(t, data, 0, 196, 0, 0, 0)
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(held), []string{"0", "50", "100", "50"})
	run.Wire("gpifProperty.Float", wire["BendDestinationValue"], "150.000000")
	run.Report("M12-BEND-CONTROL-ROLES", hasExportCode(report, "gp8.omit.bend-curve"), false)
}

func TestAlphaTabLegacyRepeatedBends(t *testing.T) {
	requireAlphaTabConformance(t)
	for _, path := range []string{"testdata/gp3/bends.gp3", "testdata/gp4/bends.gp4", "testdata/gp5/bends.gp5"} {
		var peaks []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, mustStringNumberExport(t, parseTestFixture(t, path))), &peaks)
		if len(peaks) == 0 || !slices.Equal(peaks[0].Bend, []retainedBendControl{{0, 0}, {15, 4}}) {
			t.Errorf("%s lost native arrival", path)
		}
		idx := slices.IndexFunc(peaks, func(f curveGraceFact) bool { return f.Bar == 1 && f.Beat == 0 && f.Note == 0 })
		if idx < 0 || !slices.Equal(peaks[idx].Bend, []retainedBendControl{{0, 0}, {5, 12}, {5, 12}, {45, 6}}) {
			t.Errorf("%s lost overshoot", path)
		}
	}
	song := parseTestFixture(t, "testdata/gp5/canon.gp5")
	var output []curveGraceFact
	readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, mustStringNumberExport(t, song)), &output)
	for _, tc := range []struct {
		track, bar int
		want       []retainedBendControl
	}{
		{0, 90, []retainedBendControl{{0, 0}, {3, 4}}},
		{0, 117, []retainedBendControl{{0, 0}, {17, 4}, {49, 4}, {8, 0}}},
		{3, 117, []retainedBendControl{{0, 0}, {10, 2}}},
		{0, 183, []retainedBendControl{{0, 0}, {30, 4}, {30, 4}, {60, 0}}},
		{0, 196, []retainedBendControl{{0, 0}, {30, 4}}},
		{5, 189, []retainedBendControl{{0, 0}, {60, 7}}},
		{5, 190, []retainedBendControl{{0, 7}, {60, 6}}},
	} {
		index := slices.IndexFunc(output, func(f curveGraceFact) bool {
			return f.Track == tc.track && f.Bar == tc.bar && f.Voice == 0 && f.Beat == 0 && f.Note == 0
		})
		if index < 0 || !slices.Equal(output[index].Bend, tc.want) {
			t.Errorf("track %d bar %d missing native bend controls %v", tc.track, tc.bar, tc.want)
		}
	}
}

func TestAlphaTabBendControlRoles(t *testing.T) {
	for _, values := range [][4]int8{{0, 2, 2, 0}, {4, 4, 4, 4}, {0, 0, 0, 0}} {
		data, _, err := ExportWithReport(conformanceRoleSong(t, values), ExportFormatGP8, ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		var facts []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, data), &facts)
		want := []retainedBendControl{{0, float64(values[0])}, {30, float64(values[1])}, {30, float64(values[2])}, {21, float64(values[3])}}
		if values[0] == values[1] {
			want = []retainedBendControl{want[0], want[3]}
		}
		if len(facts) != 1 || !reflect.DeepEqual(facts[0].Bend, want) {
			t.Fatalf("consumer controls %#v want %#v", facts, want)
		}
	}
	for _, path := range []string{"testdata/gp7/canon-audio-track.gp", "testdata/gp8/canon-audio-track.gp"} {
		var source, output []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", path, &source)
		data, _, err := ExportWithReport(conformanceCanonRoleSong(t, path), ExportFormatGP8, ExportOptions{})
		if err != nil {
			t.Fatal(err)
		}
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, data), &output)
		match := func(f curveGraceFact) bool {
			return f.Track == 0 && f.Bar == 47 && f.Voice == 0 && f.Beat == 0 && f.String == 6 && f.Fret == 19
		}
		si, oi := slices.IndexFunc(source, match), slices.IndexFunc(output, match)
		if si < 0 || oi < 0 {
			t.Fatal("missing canon note177 consumer occurrence")
		}
		want := []retainedBendControl{{0, 4}, {21, 4}}
		if !reflect.DeepEqual(source[si].Bend, want) || !reflect.DeepEqual(output[oi].Bend, want) {
			t.Fatalf("canon retained controls source %#v output %#v", source[si], output[oi])
		}
	}
}

func runConformanceBendTerminalHold(run *conformanceRun) {
	song := conformanceCurveSong(run.t)
	conformanceCurveSetCurve(song, "bend", &BendEffect{Points: []BendPoint{{}, {Position: 3, Value: 1}, {Position: 12, Value: 1}}})
	data, report := assertConsumerLossPolicy(run.t, song, []string{"gp8.normalize.bend-curve"})
	run.Report("M12-BEND-CONTROL-ROLES", reportCodes(report), []string{"gp8.normalize.bend-curve"})
	run.Wire("gpifProperty.Float", conformanceWireRoleOffsets(readCurveWire(run.t, data).bend), []string{"0", "25", "25", "25"})
	parsed, err := Parse(data)
	if err != nil {
		run.t.Fatal(err)
	}
	run.Normalized("BendEffect.Points", firstConformanceBend(run.t, parsed).Points, []BendPoint{{}, {Position: 3, Value: 1}})
}

func TestAlphaTabBendTerminalHold(t *testing.T) {
	requireAlphaTabConformance(t)
	song := conformanceCurveSong(t)
	conformanceCurveSetCurve(song, "bend", &BendEffect{Points: []BendPoint{{}, {Position: 3, Value: 1}, {Position: 12, Value: 1}}})
	output, err := Export(song, ExportFormatGP8)
	if err != nil {
		t.Fatal(err)
	}
	wire := readCurveWire(t, output).bend
	if got := conformanceWireRoleOffsets(wire); !slices.Equal(got, []string{"0", "25", "25", "25"}) || wire["BendMiddleValue"] != "25.000000" || wire["BendDestinationValue"] != "25.000000" {
		t.Fatal("invented nonmonotonic hold controls", wire)
	}
	// Compare the prior encoding independently. Its redundant late middle point
	// has the same final consumer gesture, but now correctly imports as four roles.
	prior := rewriteConformanceGPIF(t, output, func(source string) string {
		return regexp.MustCompile(`(<Property name="BendMiddleOffset2">\s*<Float>)25(</Float>)`).ReplaceAllString(source, "${1}100${2}")
	})
	for _, data := range [][]byte{output, prior} {
		var facts []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, data), &facts)
		if len(facts) != 1 || facts[0].Track != 0 || facts[0].Bar != 0 || facts[0].Beat != 0 || facts[0].Note != 0 || !reflect.DeepEqual(facts[0].Bend, []retainedBendControl{{0, 0}, {15, 1}}) {
			t.Fatalf("consumer endpoint hold=%#v", facts)
		}
	}
	// The old wire form remains a valid authored nonmonotonic tuple. The fix
	// changes only the writer's synthetic hold encoding, not import semantics.
	parsed, err := Parse(prior)
	if err != nil {
		t.Fatal(err)
	}
	if got := conformanceRoleOffsets(firstConformanceBend(t, parsed).Points); !slices.Equal(got, []float64{0, 25, 100, 25}) {
		t.Fatal("authored role tuple changed", got)
	}
}

func TestAlphaTabBendReleaseBeforeHold(t *testing.T) {
	requireAlphaTabConformance(t)
	song := conformanceCurveSong(t)
	conformanceCurveSetCurve(song, "bend", &BendEffect{Points: []BendPoint{{}, {Position: 3, Value: 2}, {Position: 6, Value: 2}, {Position: 9}, {Position: 12}}})
	output, report, err := ExportWithReport(song, ExportFormatGP8, ExportOptions{})
	if err != nil || !hasExportCode(report, "gp8.normalize.bend-curve") || hasExportCode(report, "gp8.omit.bend-curve") {
		t.Fatalf("bend release export: %+v, %v", report, err)
	}
	var facts []curveGraceFact
	readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, output), &facts)
	want := []retainedBendControl{{0, 0}, {15, 2}, {30, 2}, {45, 0}}
	if len(facts) != 1 || !slices.Equal(facts[0].Bend, want) {
		t.Fatalf("release before hold: %+v", facts)
	}
}

func TestAlphaTabDelayedBend(t *testing.T) {
	requireAlphaTabConformance(t)
	grid := make([]BendPoint, 13)
	binaryGrid := make([]BendPoint, len(grid))
	for i := range grid {
		binaryGrid[i] = importedBendPoint(float64(i)*100/60, int8(i), false)
		grid[i] = BendPoint{Position: uint8(i), Value: int8(i)}
	}
	for _, tc := range []struct {
		points []BendPoint
		want   []retainedBendControl
	}{
		{grid, []retainedBendControl{{0, 0}, {60, 12}}},
		{binaryGrid, []retainedBendControl{{0, 0}, {12, 12}}},
		{[]BendPoint{{}, {Position: 3}, {Position: 9, Value: 2}, {Position: 12, Value: 2}}, []retainedBendControl{{15, 0}, {45, 2}}},
		{[]BendPoint{{Value: 4}, {Position: 3, Value: 4}, {Position: 9}, {Position: 12}}, []retainedBendControl{{15, 4}, {45, 0}}},
		{[]BendPoint{{}, {Position: 2}, {Position: 4, Value: 2}, {Position: 6, Value: 2}, {Position: 9}, {Position: 12}}, []retainedBendControl{{10, 0}, {20, 2}, {30, 2}, {45, 0}}},
		{[]BendPoint{{}, {Position: 2, Value: 4}, {Position: 4, Value: 4, Vibrato: true}, {Position: 6, Value: 4}, {Position: 9}, {Position: 12}}, []retainedBendControl{{0, 0}, {10, 4}, {30, 4}, {45, 0}}},
	} {
		song := conformanceCurveSong(t)
		conformanceCurveSetCurve(song, "bend", &BendEffect{Points: tc.points})
		var facts []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, mustStringNumberExport(t, song)), &facts)
		if len(facts) != 1 || !slices.Equal(facts[0].Bend, tc.want) {
			t.Errorf("delayed ramp: %+v", facts)
		}
	}
}

func TestGPIFHalfStepMidpoint(t *testing.T) {
	song := conformanceCurveSong(t)
	conformanceCurveSetCurve(song, "bend", &BendEffect{Points: []BendPoint{{}, {Position: 12, Value: 1}}})
	data := rewriteConformanceGPIF(t, mustStringNumberExport(t, song), func(raw string) string {
		return regexp.MustCompile(`(<Property name="BendMiddleValue">\s*<Float>)0.000000(</Float>)`).ReplaceAllString(raw, "${1}12.5${2}")
	})
	if readCurveWire(t, data).bend["BendMiddleValue"] != "12.5" {
		t.Fatal("missing half-step control")
	}
	restored, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	if points := firstConformanceBend(t, restored).PlaybackPoints(); len(points) != 2 || points[1].Position != 12 {
		t.Errorf("fractional midpoint invented hold: %+v", points)
	}
}

// The first GP3 note contains three 9-byte points at ticks 0, 15 and 60.
// Change only the first two heights, leaving the destination at 100.
func legacyBendGesture(t *testing.T, start, middle uint32) *Song {
	t.Helper()
	source, err := os.ReadFile("testdata/gp3/bends.gp3")
	if err != nil {
		t.Fatal(err)
	}
	if len(source) < 1009 || binary.LittleEndian.Uint32(source[978:]) != 3 || binary.LittleEndian.Uint32(source[991:]) != 15 || binary.LittleEndian.Uint32(source[1004:]) != 100 {
		t.Fatal("GP3 bend fixture changed")
	}
	binary.LittleEndian.PutUint32(source[986:], start)
	binary.LittleEndian.PutUint32(source[995:], middle)
	s, err := Parse(source)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAlphaTabLegacyBendStart(t *testing.T) {
	requireAlphaTabConformance(t)
	for _, test := range []struct {
		start, middle uint32
		want          []retainedBendControl
	}{
		{0, 0, []retainedBendControl{{15, 0}, {60, 4}}},
		// AlphaTab classifies equal endpoints as a prebend and removes the
		// lowered controls. The matrix checks the independent XML and reimport.
		{100, 50, []retainedBendControl{{0, 4}, {60, 4}}},
	} {
		song := legacyBendGesture(t, test.start, test.middle)
		var facts []curveGraceFact
		readAlphaTabOracleFacts(t, "--curve-grace", writeConformanceFixture(t, mustStringNumberExport(t, song)), &facts)
		if len(facts) == 0 {
			t.Fatal("missing GP3 bend after export")
		}
		if !slices.Equal(facts[0].Bend, test.want) {
			t.Errorf("GP3 start %d middle %d got %+v", test.start, test.middle, facts[0].Bend)
		}
	}
}

func TestAlphaTabGP5BendVibratoIntoHammer(t *testing.T) {
	requireAlphaTabConformance(t)
	s := parseTestFixture(t, "testdata/gp5/motherload-percussion-grace.gp5")
	path := writeConformanceFixture(t, mustStringNumberExport(t, s))
	var notes []accidentalFact
	readAlphaTabOracleFacts(t, "--accidental-facts", path, &notes)
	if !slices.ContainsFunc(notes, func(n accidentalFact) bool {
		return n.Track == 0 && n.Bar == 113 && n.Voice == 0 && n.Beat == 3 && n.Note == 1 && n.Fret == 5 && n.MIDI == 62 && n.String == 5
	}) {
		t.Error("missing ringing unison before the two tie destinations")
	}
	score := readAlphaTabScore(t, path)
	want := map[string]bool{
		"/tracks/2/staves/0/bars/147/voices/0/beats/9/notes/0/effects/vibrato": true,
		"/tracks/2/staves/0/bars/148/voices/0/beats/0/notes/0/effects/vibrato": true,
	}
	for _, raw := range collectConformanceFacts(score, map[string]bool{"vibrato": true}, nil) {
		fact := raw.(map[string]any)
		if fact["value"] == "slight" {
			delete(want, fact["path"].(string))
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing slight vibrato at %v", want)
	}
}
