// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/binary"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestParseCanonicalizesStandardBendCurves(t *testing.T) {
	tests := []struct {
		name    string
		fixture string
		bar     int
		beat    int
		want    []BendPoint
	}{
		{
			name:    "legacy three point bend",
			fixture: "testdata/gp3/bends.gp3",
			want:    []BendPoint{{Position: 0, Value: 0}, {Position: 12, Value: 4}},
		},
		{
			name:    "GPIF omitted destination offset",
			fixture: "testdata/gp6/bends.gpx",
			want:    []BendPoint{{Position: 0, Value: 0}, {Position: 12, Value: 4}},
		},
		{
			name:    "GPIF omitted middle offsets",
			fixture: "testdata/gp6/bends.gpx",
			bar:     1,
			want: []BendPoint{
				{Position: 0, Value: 0},
				{Position: 6, Value: 12},
				{Position: 6, Value: 12},
				{Position: 12, Value: 6},
			},
		},
		{
			name:    "GPIF four point simple bend",
			fixture: "testdata/gp7/bends.gp",
			want:    []BendPoint{{Position: 0, Value: 0}, {Position: 3, Value: 1}},
		},
		{
			name:    "GPIF four point bend release",
			fixture: "testdata/gp7/bends-advanced.gp",
			beat:    1,
			want: []BendPoint{
				{Position: 0, Value: 0},
				{Position: 2, Value: 4},
				{Position: 4, Value: 4},
				{Position: 6, Value: 0},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			song := parseTestFixture(t, test.fixture)
			bend := song.Tracks[0].Staves[0].Measures[test.bar].Voices[0].Beats[test.beat].Notes[0].Effect.Bend
			if bend == nil {
				t.Fatal("bend is nil")
			}
			legacyPoints := make([]BendPoint, len(bend.Points))
			for index, point := range bend.Points {
				legacyPoints[index] = BendPoint{Position: point.Position, Value: point.Value, Vibrato: point.Vibrato}
			}
			if !slices.Equal(legacyPoints, test.want) {
				t.Fatalf("bend points = %#v, want %#v", bend.Points, test.want)
			}
		})
	}
}

func TestAlphaTabBendCorpusConformance(t *testing.T) {
	requireAlphaTabConformance(t)
	fixtures := []string{
		"testdata/gp3/Effects.gp3",
		"testdata/gp3/bends.gp3",
		"testdata/gp4/Effects.gp4",
		"testdata/gp4/bends.gp4",
		"testdata/gp5/Effects.gp5",
		"testdata/gp5/bends.gp5",
		"testdata/gp6/bends.gpx",
		"testdata/gp6/effects.gpx",
		"testdata/gp7/bend-vibrato.gp",
		"testdata/gp7/bends-advanced.gp",
		"testdata/gp7/bends.gp",
		"testdata/gp7/effects.gp",
		"testdata/gp7/tied-bend-hammer.gp",
		"testdata/gp7/tremolo-vibrato.gp",
	}
	alphaScores, err := readCorpusOracleScores(fixtures)
	if err != nil {
		t.Fatal(err)
	}

	var bendDifferences []string
	for _, fixture := range fixtures {
		goFeatures := selectConformanceFeatures(normalizeGoScore(parseTestFixture(t, fixture)), []string{"note-and-beat-semantics"})
		alphaFeatures := selectConformanceFeatures(alphaScores[fixture], []string{"note-and-beat-semantics"})
		for _, difference := range semanticDifferences(goFeatures, alphaFeatures) {
			semanticPath := conformanceCorpusSemanticPath(difference.Path, goFeatures, alphaFeatures)
			if strings.Contains(semanticPath, "/effects/bend") {
				bendDifferences = append(bendDifferences, fmt.Sprintf("%s:%s Go=%v AlphaTab=%v", fixture, semanticPath, difference.Go, difference.AlphaTab))
			}
		}
	}
	if len(bendDifferences) > 0 {
		t.Fatalf("found %d bend differences:\n%s", len(bendDifferences), strings.Join(bendDifferences, "\n"))
	}
}

func TestBinaryBendBounds(t *testing.T) {
	for _, tc := range []struct {
		summary, count, point int32
		valid                 bool
	}{
		{32767, 1, 3175, true}, {-32768, 1, -3200, true},
		{32768, 1, 0, false}, {-32769, 1, 0, false}, {0, -1, 0, false},
		{0, 1, 3200, false}, {0, 1, -3225, false}, {0, 1, 65536, false},
	} {
		data := make([]byte, 18)
		binary.LittleEndian.PutUint32(data[1:], uint32(tc.summary))
		binary.LittleEndian.PutUint32(data[5:], uint32(tc.count))
		binary.LittleEndian.PutUint32(data[13:], uint32(tc.point))
		bend, err := new(Song).readBendEffect(newCursor(data))
		if (err == nil) != tc.valid || tc.valid && (bend == nil || int32(bend.Value) != tc.summary || len(bend.Points) != 1 || int32(bend.Points[0].Value)*25 != tc.point) {
			t.Errorf("binary bend %+v got %+v, %v", tc, bend, err)
		}
	}
}

func TestBinaryTremoloBarBounds(t *testing.T) {
	for _, tc := range []struct {
		raw   int32
		want  int8
		valid bool
	}{
		{3200, -128, true}, {-3175, 127, true}, {3225, 0, false}, {-3200, 0, false}, {65536, 0, false}, {-2147483648, 0, false},
	} {
		var data [4]byte
		binary.LittleEndian.PutUint32(data[:], uint32(tc.raw))
		b, err := new(Song).readTremoloBar(newCursor(data[:]))
		if (err == nil) != tc.valid || tc.valid && (len(b.Points) != 3 || b.Points[1].Value != tc.want || int32(b.Value) != tc.raw) {
			t.Errorf("dip %d: %+v, %v", tc.raw, b, err)
		}
	}
}
