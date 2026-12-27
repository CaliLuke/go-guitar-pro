// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

// GP6 identifies a kit piece and playing technique separately. These are
// builtin input identities, not output MIDI numbers or track-local indexes.
// Guitar Pro 8 converts GP6 kicks to input 36 (staff line 7).
// AlphaTab 1.9.0 instead imports this element as input 35.
var gp6PercussionInputs = [17][3]int16{
	{36, 36, 36}, {38, 91, 37}, {99, 36, 36}, {56, 36, 36}, {102, 36, 36},
	{43, 36, 36}, {45, 36, 36}, {47, 36, 36}, {48, 36, 36}, {50, 36, 36},
	{42, 92, 46}, {44, 36, 36}, {57, 36, 36}, {49, 36, 36}, {55, 36, 36},
	{51, 93, 53}, {52, 36, 36},
}

func gpifDrumInput(properties []gpifProperty) (int, bool, error) {
	var element, variation *int
	for _, p := range properties {
		switch p.Name {
		case "Element":
			if element != nil || p.Element == nil {
				return 0, false, fmt.Errorf("missing or repeated percussion element")
			}
			element = p.Element
		case "Variation":
			if variation != nil || p.Variation == nil {
				return 0, false, fmt.Errorf("missing or repeated percussion variation")
			}
			variation = p.Variation
		}
	}
	if element == nil && variation == nil {
		return 0, false, nil
	}
	if element == nil || variation == nil {
		return 0, false, fmt.Errorf("percussion element and variation must occur together")
	}
	if *element < 0 || *element >= len(gp6PercussionInputs) || *variation < 0 || *variation >= len(gp6PercussionInputs[0]) {
		return 0, false, fmt.Errorf("unknown percussion element %d variation %d", *element, *variation)
	}
	return int(gp6PercussionInputs[*element][*variation]), true, nil
}
