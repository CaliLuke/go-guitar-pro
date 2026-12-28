// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"math"
	"strconv"
)

const gpifBeatBrushDurationID = "687935489"

type resolvedBeatStroke struct {
	kind          BeatStrokeKind
	direction     BeatStrokeDirection
	ticks         int64
	emitDuration  bool
	conflict      bool
	targetLimited bool
}

func (stroke BeatStroke) resolved() resolvedBeatStroke {
	result := resolvedBeatStroke{kind: stroke.Kind, direction: stroke.Direction}
	if result.kind == BeatStrokeKindNone && result.direction != BeatStrokeDirectionNone {
		result.kind = BeatStrokeKindArpeggio
	}
	legacyTicks, legacyOK := beatStrokeDurationTicks(stroke.Duration)
	if stroke.ExactDuration != nil {
		exactTicks, exactOK := gp8StrokeTicks(*stroke.ExactDuration)
		legacyEdited := stroke.hasImported && stroke.Duration != stroke.importedDuration
		if legacyEdited {
			result.ticks, result.emitDuration = legacyTicks, legacyOK
			result.conflict = !exactOK || exactTicks != legacyTicks
		} else {
			result.ticks, result.emitDuration = exactTicks, exactOK
			result.targetLimited = !exactOK
		}
		return result
	}
	result.ticks, result.emitDuration = legacyTicks, legacyOK
	if stroke.hasImported && !stroke.importedExact && stroke.Duration == stroke.importedDuration && stroke.importedDuration != 0 {
		result.emitDuration = false
	}
	return result
}

func beatStrokeDurationTicks(value NoteValue) (int64, bool) {
	switch value {
	case 1, 2, 4, 8, 16, 32, 64, 128:
		return DurationQuarterTime * 4 / int64(value), true
	default:
		return 0, false
	}
}

func beatStrokeNoteValue(ticks int64) (NoteValue, bool) {
	if ticks <= 0 || (DurationQuarterTime*4)%ticks != 0 {
		return 0, false
	}
	value := NoteValue(DurationQuarterTime * 4 / ticks)
	_, ok := beatStrokeDurationTicks(value)
	return value, ok
}

func gp8StrokeTicks(value ScoreTime) (int64, bool) {
	if value.Denominator() != 1 || value.Numerator() < 0 || value.Numerator() > math.MaxInt32 {
		return 0, false
	}
	return value.Numerator(), true
}

func gpifApplyBrushDuration(source *gpifBeat, stroke *BeatStroke) {
	if source == nil || source.XProperties == nil {
		return
	}
	for _, property := range source.XProperties.Properties {
		if property.ID != gpifBeatBrushDurationID {
			continue
		}
		value, ok := gpifXPropertyInt(property)
		if !ok || value < 0 || value > math.MaxInt32 {
			continue
		}
		exact, _ := NewScoreTime(value, 1)
		stroke.ExactDuration = &exact
		stroke.importedExact = true
		if duration, represented := beatStrokeNoteValue(value); represented {
			stroke.Duration = duration
		}
	}
}

func gpifAuditBrush(context *parseContext, beat *gpifBeat, path string) {
	if beat == nil {
		return
	}
	brushProperties := 0
	for _, property := range beat.Properties.Properties {
		if property.Name == "Brush" {
			brushProperties++
		}
	}
	if beat.Arpeggio != "" && brushProperties > 0 {
		context.add(diagnosticSource("GPIF.Beat.Brush.Kind.Conflict", "brush", ParseDiagnosticInvalidData), ParseDiagnostic{SourcePath: path + "/Properties", ObjectID: beat.ID, Location: ParseLocation{BeatID: beat.ID}, Reason: "beat contains both an Arpeggio element and a Brush property"})
	}
	if brushProperties > 1 {
		context.add(diagnosticSource("GPIF.Beat.Brush.Property.Duplicate", "brush", ParseDiagnosticInvalidData), ParseDiagnostic{SourcePath: path + "/Properties", ObjectID: beat.ID, Location: ParseLocation{BeatID: beat.ID}, Reason: "beat contains duplicate Brush properties"})
	}
	hasTiming := false
	if beat.XProperties != nil {
		for _, property := range beat.XProperties.Properties {
			hasTiming = hasTiming || property.ID == gpifBeatBrushDurationID
		}
	}
	if hasTiming && beat.Arpeggio == "" && brushProperties == 0 {
		context.add(diagnosticSource("GPIF.Beat.Brush.Duration.Orphan", "brush", ParseDiagnosticInvalidData), ParseDiagnostic{SourcePath: path + "/XProperties", ObjectID: beat.ID, Location: ParseLocation{BeatID: beat.ID}, Reason: "brush duration has no Brush or Arpeggio owner"})
	}
}

// Native GPIF stores independent timing and spread for each stroke type.
// In particular an arpeggio and a brush can have different tick counts
// on the same beat. AlphaTab only reads the brush duration.
const (
	nativeArpeggioDuration = "687931393"
	nativeArpeggioSpread   = "687931394"
	nativeBrushSpread      = "687935490"
)

type nativeStrokeTiming struct {
	arpeggio, brush             *int64
	arpeggioSpread, brushSpread string
	arpeggiated, brushed        bool
}

func nativeStrokeProperty(p gpifXProperty) bool {
	if p.ID == nativeArpeggioDuration {
		n, ok := gpifXPropertyInt(p)
		return ok && n >= 0 && n <= math.MaxInt32
	}
	if (p.ID == nativeArpeggioSpread || p.ID == nativeBrushSpread) && p.Float != nil {
		f, err := strconv.ParseFloat(*p.Float, 64)
		return err == nil && !math.IsNaN(f) && !math.IsInf(f, 0)
	}
	return false
}

func readNativeStrokeTiming(b *gpifBeat) *nativeStrokeTiming {
	if b.XProperties == nil {
		return nil
	}
	var t nativeStrokeTiming
	for _, p := range b.XProperties.Properties {
		if p.ID == gpifBeatBrushDurationID {
			if n, ok := gpifXPropertyInt(p); ok && n >= 0 && n <= math.MaxInt32 {
				t.brush = &n
			}
		} else if nativeStrokeProperty(p) {
			if p.ID == nativeArpeggioDuration {
				n, _ := gpifXPropertyInt(p)
				t.arpeggio = &n
			}
			if p.ID == nativeArpeggioSpread {
				t.arpeggioSpread = *p.Float
			}
			if p.ID == nativeBrushSpread {
				t.brushSpread = *p.Float
			}
		}
	}
	if t.arpeggio == nil && t.arpeggioSpread == "" && t.brushSpread == "" {
		return nil
	}
	t.arpeggiated = b.Arpeggio != ""
	for _, p := range b.Properties.Properties {
		t.brushed = t.brushed || p.Name == "Brush"
	}
	return &t
}

func (t *nativeStrokeTiming) write(b *gpifBeat, stroke resolvedBeatStroke) {
	arp := stroke.kind == BeatStrokeKindArpeggio && stroke.direction != BeatStrokeDirectionNone
	brush := stroke.kind == BeatStrokeKindBrush && stroke.direction != BeatStrokeDirectionNone
	if t != nil && (arp != t.arpeggiated || brush != t.brushed) {
		t = nil
	}
	add := func(p gpifXProperty) {
		if b.XProperties == nil {
			b.XProperties = &gpifXProperties{}
		}
		b.XProperties.Properties = append(b.XProperties.Properties, p)
	}
	if arp && stroke.emitDuration && (t == nil || t.brush == nil || *t.brush != stroke.ticks) {
		add(gp8IntXProperty(nativeArpeggioDuration, stroke.ticks))
	} else if t != nil && t.arpeggio != nil && (t.brush == nil || stroke.emitDuration || !arp) {
		add(gp8IntXProperty(nativeArpeggioDuration, *t.arpeggio))
	}
	if t == nil {
		return
	}
	if !arp && !brush && t.brush != nil {
		add(gp8IntXProperty(gpifBeatBrushDurationID, *t.brush))
	}
	if t.brushSpread != "" {
		add(gpifXProperty{ID: nativeBrushSpread, Float: &t.brushSpread})
	}
	if t.arpeggioSpread != "" {
		add(gpifXProperty{ID: nativeArpeggioSpread, Float: &t.arpeggioSpread})
	}
}
