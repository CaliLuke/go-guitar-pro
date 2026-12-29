// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// SystemLayout contains authored system counts for one score or track scope.
// A non-nil track layout takes precedence over the score layout. Export copies
// the score layout into an unspecified track with a normalization report.
// It never modifies either authored scope.
type SystemLayout struct {
	// DefaultBarsPerSystem supplies counts after BarsPerSystem is exhausted.
	// Zero leaves the source field absent; the pinned consumer then defaults to three.
	DefaultBarsPerSystem int
	// BarsPerSystem contains counts per explicitly laid-out system. A terminal
	// negative GP6 remainder is allowed only when it adjusts prior counts to the
	// score length; all reachable system counts must be positive.
	// Nil omits the source array unless both fields are empty. Export then emits
	// an empty array with a normalization report to retain the explicit scope.
	BarsPerSystem []int
}

const gpifMasterScaleID = "1124073984"
const gpifBarScaleID = "1124139520"
const gpifBarLayoutFloatID = "1124139521"

// Guitar Pro retains this independent single-precision bar property on
// GP7 import. It must not override the editable display scale.
func readBarLayoutFloat(props *gpifXProperties) (string, error) {
	if props == nil {
		return "", nil
	}
	var raw string
	for _, p := range props.Properties {
		if p.ID != gpifBarLayoutFloatID {
			continue
		}
		if p.Float == nil || raw != "" {
			return "", fmt.Errorf("missing or duplicate layout float")
		}
		raw = strings.TrimSpace(*p.Float)
		v, err := strconv.ParseFloat(raw, 32)
		if err != nil || math.IsInf(v, 0) || math.IsNaN(v) {
			return "", fmt.Errorf("invalid layout float %q", raw)
		}
	}
	return raw, nil
}

func gp8BarLayout(m *Measure) *gpifXProperties {
	var props *gpifXProperties
	if raw := m.nativeLayoutFloat; raw != "" {
		props = &gpifXProperties{Properties: []gpifXProperty{{ID: gpifBarLayoutFloatID, Float: &raw}}}
	}
	return gp8DisplayScale(props, gpifBarScaleID, m.DisplayScale)
}

func readGPIFSystemLayout(defaultValue, array *string, measureCount int) (*SystemLayout, error) {
	if defaultValue == nil && array == nil {
		return nil, nil
	}
	layout := &SystemLayout{}
	parse := func(raw string) (int, error) {
		v, e := strconv.ParseInt(strings.TrimSpace(raw), 10, 32)
		if e != nil {
			return 0, fmt.Errorf("count %q must fit a signed 32-bit integer (maximum %d)", raw, math.MaxInt32)
		}
		return int(v), nil
	}
	if defaultValue != nil {
		v, e := parse(*defaultValue)
		if e != nil {
			return nil, e
		}
		if v < 1 {
			return nil, fmt.Errorf("default count %d must be positive", v)
		}
		layout.DefaultBarsPerSystem = v
	}
	if array != nil {
		layout.BarsPerSystem = make([]int, 0)
		for _, token := range strings.Fields(*array) {
			v, e := parse(token)
			if e != nil {
				return nil, e
			}
			layout.BarsPerSystem = append(layout.BarsPerSystem, v)
		}
	}
	if !validSystemCounts(layout.BarsPerSystem, measureCount) {
		return nil, fmt.Errorf("invalid system counts %v for %d measures", layout.BarsPerSystem, measureCount)
	}
	return layout, nil
}

// Keep the imported spelling independent of in-place caller edits. An
// omitted array or default does not describe a GP6 automatic layout.
func snapshotGP6Layout(layout *SystemLayout) *SystemLayout {
	if layout == nil || layout.DefaultBarsPerSystem == 0 || layout.BarsPerSystem == nil {
		return nil
	}
	return &SystemLayout{DefaultBarsPerSystem: layout.DefaultBarsPerSystem, BarsPerSystem: slices.Clone(layout.BarsPerSystem)}
}

func (builder *gp8Builder) nativeSystemLayout(layout, source *SystemLayout, location ScoreLocation) *SystemLayout {
	if source == nil || layout == nil || layout.BarsPerSystem == nil || layout.DefaultBarsPerSystem != source.DefaultBarsPerSystem || !slices.Equal(layout.BarsPerSystem, source.BarsPerSystem) {
		return layout
	}
	counts := source.gp6Systems(len(builder.song.MeasureHeaders))
	if slices.Equal(counts, layout.BarsPerSystem) {
		return layout
	}
	builder.addReport("gp8.normalize.gp6-systems", "score-core", ExportDispositionNormalized, location, "Guitar Pro expands the GP6 system list to cover the score and trims the final system to the remaining bars")
	return &SystemLayout{DefaultBarsPerSystem: layout.DefaultBarsPerSystem, BarsPerSystem: counts}
}

// GP6's last row is still open when there are unassigned bars. Guitar
// Pro fills it to at least the default before starting another system.
// Stop at the last bar, before any signed terminal correction.
func (layout *SystemLayout) gp6Systems(bars int) []int {
	var counts []int
	for i := 0; bars > 0; i++ {
		n := layout.DefaultBarsPerSystem
		if i < len(layout.BarsPerSystem) {
			n = layout.BarsPerSystem[i]
			if i == len(layout.BarsPerSystem)-1 {
				n = max(n, layout.DefaultBarsPerSystem)
			}
		}
		n = min(n, bars)
		if n <= 0 {
			return layout.BarsPerSystem // Validation reports invalid counts.
		}
		counts = append(counts, n)
		bars -= n
	}
	return counts
}

func gp8SystemLayout(layout *SystemLayout) (defaultValue, array *string) {
	if layout == nil {
		return nil, nil
	}
	if layout.DefaultBarsPerSystem != 0 {
		value := strconv.Itoa(layout.DefaultBarsPerSystem)
		defaultValue = &value
	}
	if layout.BarsPerSystem != nil || layout.DefaultBarsPerSystem == 0 {
		values := make([]string, len(layout.BarsPerSystem))
		for i, v := range layout.BarsPerSystem {
			values[i] = strconv.Itoa(v)
		}
		value := strings.Join(values, " ")
		array = &value
	}
	return
}

func readGPIFDisplayScale(properties *gpifXProperties, id string, allowFloat bool) (*float64, error) {
	if properties == nil {
		return nil, nil
	}
	var result *float64
	for _, property := range properties.Properties {
		if property.ID != id {
			continue
		}
		if result != nil {
			return nil, fmt.Errorf("duplicate scale property %s", id)
		}
		raw := property.Double
		if raw == nil && allowFloat {
			raw = property.Float
		}
		if raw == nil {
			return nil, fmt.Errorf("scale property %s has no numeric payload", id)
		}
		value, e := strconv.ParseFloat(strings.TrimSpace(*raw), 64)
		if e != nil || !validDisplayScale(value) {
			return nil, fmt.Errorf("scale %q must be finite and positive", *raw)
		}
		result = &value
	}
	return result, nil
}

func gp8DisplayScale(properties *gpifXProperties, id string, value *float64) *gpifXProperties {
	if value == nil {
		return properties
	}
	if properties == nil {
		properties = &gpifXProperties{}
	}
	text := strconv.FormatFloat(*value, 'g', -1, 64)
	properties.Properties = append(properties.Properties, gpifXProperty{ID: id, Double: &text})
	return properties
}
func validDisplayScale(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}
func validateDisplayScale(value *float64, code string, location ScoreLocation, diagnostics *[]ScoreDiagnostic) {
	if value != nil && !validDisplayScale(*value) {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: code, Kind: ScoreDiagnosticValue, Location: location, Reason: "display scale must be finite and positive"})
	}
}
func validateSystemLayout(layout *SystemLayout, code string, location ScoreLocation, measureCount int, diagnostics *[]ScoreDiagnostic) {
	if layout == nil {
		return
	}
	invalid := layout.DefaultBarsPerSystem < 0 || layout.DefaultBarsPerSystem > math.MaxInt32
	invalid = invalid || !validSystemCounts(layout.BarsPerSystem, measureCount)
	if invalid {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: code, Kind: ScoreDiagnosticValue, Location: location, Reason: "system counts must be positive signed 32-bit values or a valid terminal GP6 remainder; default zero means absent"})
	}
}

// Legacy GP6 stores a negative terminal remainder after an oversized final system.
// It is retained only when the preceding counts plus that remainder equal the
// actual measure count; no later system can be reached in that representation.
func validSystemCounts(values []int, measureCount int) bool {
	var total int64
	for i, value := range values {
		if value < math.MinInt32 || value > math.MaxInt32 {
			return false
		}
		if value <= 0 {
			return value < 0 && i == len(values)-1 && total > int64(measureCount) && total+int64(value) == int64(measureCount)
		}
		if total > math.MaxInt64-int64(value) {
			return false
		}
		total += int64(value)
	}
	return true
}

func (builder *gp8Builder) reportEmptySystemLayout(layout *SystemLayout, location ScoreLocation) {
	if layout != nil && layout.DefaultBarsPerSystem == 0 && layout.BarsPerSystem == nil {
		builder.addReport("gp8.normalize.empty-layout-array", "score-core", ExportDispositionNormalized, location, "an explicit empty layout requires an empty GPIF array to retain its scope; reimport exposes an empty array instead of nil")
	}
}

// Binary scores are laid out by the desktop importer. GP8 instead
// wraps an unspecified layout after three bars. Only estimate systems
// for sparse single-staff parts without authored spacing.
func legacySparseLayout(track *Track, headers []MeasureHeader, major byte) *SystemLayout {
	bars := len(track.Measures)
	if bars <= 3 || bars != len(headers) || len(track.Staves) != 1 || track.PercussionTrack {
		return nil
	}
	rests, chart, melody := true, true, true
	slots := 0
	for i, m := range track.Measures {
		if m.DisplayScale != nil || headers[i].DisplayScale != nil || m.LineBreak != LineBreakNone {
			return nil
		}
		if len(m.Voices) == 0 || len(m.Voices[0].Beats) == 0 {
			chart = false
		}
		for vi, voice := range m.Voices {
			if vi > 0 && len(voice.Beats) > 0 || len(voice.Beats) > 5 {
				return nil
			}
			slots += len(voice.Beats)
			for _, beat := range voice.Beats {
				if len(beat.Lyrics) > 0 || len(beat.Text) > 16 {
					return nil
				}
				chart = chart && len(voice.Beats) <= 2 && beat.Effect.Chord != nil && beat.Text == ""
				melody = melody && len(beat.Notes) <= 1 && beat.Effect.Chord == nil
				rests = rests && len(voice.Beats) == 1 && len(beat.Notes) == 0 && beat.Effect.Chord == nil && beat.Text == ""
			}
		}
	}
	var perLine int
	switch {
	case chart && bars <= 8 && major <= 4:
		perLine = 8
	case rests:
		perLine = legacyRestWidth(headers)
	case melody && bars <= 6 && slots <= 24:
		perLine = 6
	default:
		return nil
	}
	layout := &SystemLayout{DefaultBarsPerSystem: 3}
	for left := bars; left > 0; left -= perLine {
		layout.BarsPerSystem = append(layout.BarsPerSystem, min(left, perLine))
	}
	return layout
}

// Empty 4/4 bars fit eight to a row. Dense repeat barlines and key
// changes take more space, especially with multiple accidentals.
func legacyRestWidth(headers []MeasureHeader) int {
	keys, repeats := 0, 0
	multiple := false
	for i, h := range headers {
		if h.TimeSignature.Numerator != 4 || h.TimeSignature.Denominator.Value != 4 {
			return 6
		}
		if i > 0 && h.KeySignature != headers[i-1].KeySignature {
			keys++
			multiple = multiple || h.KeySignature.Key < -1 || h.KeySignature.Key > 1
		}
		if h.RepeatStart || h.RepeatCount > 0 {
			repeats++
		}
	}
	if keys > len(headers)/2 && multiple {
		return 6
	}
	if keys > len(headers)/2 || repeats > len(headers)/2 {
		return 7
	}
	return 8
}

// GP8 fills a missing layout with three bars per system. Desktop imports
// of older files pack the opening part by rhythmic density. Use optical
// spacing for GP5 standard notation and retain the column estimate for
// annotations and other legacy formats.
func legacyPartLayout(track *Track, song *Song) *SystemLayout {
	headers, major := song.MeasureHeaders, song.Version.Number[0]
	if layout := legacySparseLayout(track, headers, major); layout != nil {
		return layout
	}
	if len(headers) <= 3 || len(track.Measures) != len(headers) || len(track.Staves) != 1 {
		return nil
	}
	if major == 5 && !track.PercussionTrack {
		if layout := gp5AutomaticLayout(track, song); layout != nil {
			return layout
		}
	}
	// Measured in beat columns. Allow four columns for bar padding
	// and one extra column of slack across a full six-bar line.
	const capacity = 6*(4+4) + 1
	layout := &SystemLayout{DefaultBarsPerSystem: 3}
	used, count := 0.0, 0
	for i := range track.Measures {
		m, h := &track.Measures[i], &headers[i]
		if m.DisplayScale != nil || h.DisplayScale != nil || m.LineBreak != LineBreakNone || h.FreeTime {
			return nil
		}
		width := legacyBarColumns(m, h, major)
		if width == 0 {
			return nil
		}
		if i > 0 && legacyMeterChanged(headers[i-1].TimeSignature, h.TimeSignature) {
			width += 2
		}
		if count == 9 || used+width > capacity && count > 0 {
			layout.BarsPerSystem = append(layout.BarsPerSystem, count)
			used, count = 0, 0
		}
		used += width
		count++
	}
	layout.BarsPerSystem = append(layout.BarsPerSystem, count)
	return layout
}

func legacyMeterChanged(a, b TimeSignature) bool {
	return a.Numerator != b.Numerator || a.Denominator.Value != b.Denominator.Value
}

// Estimate horizontal space in beat columns. Grace groups and implicit
// rests take their own slots. Short text above a dense run can share its
// width, unlike a chord or a label above an isolated note.
func legacyBarColumns(m *Measure, h *MeasureHeader, major byte) float64 {
	columns := 0.0
	for v := range m.Voices {
		beats := m.Voices[v].Beats
		if len(beats) > 32 || (v > 0 && len(beats) > 1) {
			return 0
		}
		if len(beats) == 0 {
			continue
		}
		n := float64(len(beats))
		if v == 0 {
			n += float64(len(legacyRestDurations(h, beats)))
		}
		for i := range beats {
			b := &beats[i]
			if len(b.Lyrics) > 0 {
				return 0
			}
			if (len(beats) <= 3 && (b.Effect.Chord != nil || b.Text != "")) || b.Effect.Stroke.Direction != BeatStrokeDirectionNone {
				n++
			}
			if len(b.Notes) > 0 {
				n += float64(len(graceSequences(b)))
			}
		}
		columns = max(columns, n+legacySpacingAdjustment(beats, h.TimeSignature, major))
	}
	if len(m.Voices) == 0 || columns == 0 {
		return 5
	}
	return 4 + columns
}

// Fractions represent spacing around barlines and packed subdivisions,
// not changes to the beat clock.
func legacySpacingAdjustment(beats []Beat, meter TimeSignature, major byte) float64 {
	width := 0.0
	switch {
	case major <= 4:
		if len(beats) >= 6 || (len(beats) == 1 && len(beats[0].Notes) == 0 && beats[0].Duration.Value == 1) {
			width -= .5
			for _, b := range beats {
				if len(b.Notes) > 1 {
					width += .25
				}
				if len(b.Notes) > 0 && b.Notes[0].Kind == NoteTypeTie {
					width += .25
				}
			}
		}
	case barQuarterNotes(meter) <= 2:
		width--
		for _, b := range beats {
			if b.Duration.Value >= 16 {
				width -= .125
			}
		}
	case meter.Denominator.Value == 8:
		width -= .25
	case len(beats) >= 8:
		width -= .5
	}
	return width
}
