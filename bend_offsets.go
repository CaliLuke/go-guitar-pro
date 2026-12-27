// SPDX-License-Identifier: MIT

package goguitarpro

import "math"

func legacyBendOffset(position uint8) float64 {
	return float64(position) * 100 / float64(BendEffectMaxPosition)
}

func importedBendPoint(offset float64, value int8, vibrato bool) BendPoint {
	position := uint8(math.Round(offset * float64(BendEffectMaxPosition) / 100))
	point := BendPoint{Position: position, Value: value, Vibrato: vibrato}
	if offset == legacyBendOffset(position) {
		return point
	}
	point.ExactOffset = &offset
	point.importedPosition = position
	point.hasImportedExactOffset = true
	return point
}

func bendPointWithOffset(offset float64, value int8) BendPoint {
	position := uint8(math.Round(offset * float64(BendEffectMaxPosition) / 100))
	point := BendPoint{Position: position, Value: value}
	if offset != legacyBendOffset(position) {
		point.ExactOffset = &offset
	}
	return point
}

func cloneBendPoint(point BendPoint) BendPoint {
	if point.ExactOffset != nil {
		offset := *point.ExactOffset
		point.ExactOffset = &offset
	}
	return point
}

func resolvedBendOffset(point BendPoint) float64 {
	if point.ExactOffset == nil {
		return legacyBendOffset(point.Position)
	}
	if point.hasImportedExactOffset && point.Position != point.importedPosition {
		return legacyBendOffset(point.Position)
	}
	return *point.ExactOffset
}

func resolvedBendRawOffset(point BendPoint) float64 {
	raw := resolvedBendOffset(point) * float64(GPBendPosition) / 100
	return math.Round(raw*1_000_000_000) / 1_000_000_000
}

func bendPointOffsetAuthorityConflict(point BendPoint) bool {
	return point.ExactOffset != nil && point.hasImportedExactOffset && point.Position != point.importedPosition && *point.ExactOffset != legacyBendOffset(point.Position)
}

func sameBendPoint(left, right BendPoint) bool {
	return resolvedBendOffset(left) == resolvedBendOffset(right) && left.Value == right.Value && left.Vibrato == right.Vibrato
}

func sameBendPoints(left, right []BendPoint) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if !sameBendPoint(left[index], right[index]) {
			return false
		}
	}
	return true
}

// nonmonotonicBendControlRoles recognizes the bounded GPIF role tuple whose
// destination precedes a middle control. The two middle roles share one value.
func nonmonotonicBendControlRoles(points []BendPoint) bool {
	if len(points) != 4 || points[1].Value != points[2].Value {
		return false
	}
	origin, middle1 := resolvedBendOffset(points[0]), resolvedBendOffset(points[1])
	middle2, destination := resolvedBendOffset(points[2]), resolvedBendOffset(points[3])
	return origin <= middle1 && middle1 <= middle2 && origin <= destination && destination < middle2
}

// Standard gestures expose two compatibility endpoints. Preserve where the
// destination pitch was actually reached before a trailing hold.
type bendHold struct {
	start, arrival, end float64
	from, to            int8
}

func standardBendEndpoints(origin, middle, destination BendPoint) []BendPoint {
	start, arrival, end := resolvedBendOffset(origin), resolvedBendOffset(middle), resolvedBendOffset(destination)
	if origin.Value != destination.Value && middle.Value == destination.Value && start < arrival && arrival < end {
		destination.hold = &bendHold{start, arrival, end, origin.Value, destination.Value}
	}
	return []BendPoint{origin, destination}
}

func bendArrival(points []BendPoint) (BendPoint, bool) {
	if len(points) == 2 {
		h := points[1].hold
		if h != nil && points[0].Value == h.from && points[1].Value == h.to && resolvedBendOffset(points[0]) == h.start && resolvedBendOffset(points[1]) == h.end {
			return importedBendPoint(h.arrival, h.to, false), true
		}
	}
	return BendPoint{}, false
}

// PlaybackPoints returns an independent curve including an imported hold
// that starts before the end of a standard bend. Editing the pitch or time
// of either endpoint replaces that gesture with the edited points.
func (bend *BendEffect) PlaybackPoints() []BendPoint {
	if bend == nil || len(bend.Points) == 0 {
		return nil
	}
	// GPIF can repeat the arrival after the hold in control-role order.
	// Keep the wire roles in Points but expose a chronological playback curve.
	if p := bend.Points; nonmonotonicBendControlRoles(p) && sameBendPoint(p[1], p[3]) && p[0].Value != p[1].Value {
		return []BendPoint{cloneBendPoint(p[0]), cloneBendPoint(p[1]), cloneBendPoint(p[2])}
	}
	arrival, held := bendArrival(bend.Points)
	result := make([]BendPoint, 0, len(bend.Points)+1)
	for i, p := range bend.Points {
		if i == 1 && held {
			result = append(result, arrival)
		}
		p.hold = nil
		result = append(result, cloneBendPoint(p))
	}
	return result
}
