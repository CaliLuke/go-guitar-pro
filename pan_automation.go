// SPDX-License-Identifier: MIT

package goguitarpro

// PanAutomation is an authored track or master pan event, separate from initial MIDI balance.
// The slice in Song is authoritative after import, including edits and clearing.
// Events must be chronological within each track; equal positions keep their order.
type PanAutomation struct {
	// Master targets the score-wide mixer. Track must be zero when Master is true.
	Master bool
	// Track is the zero-based owning track index.
	Track int
	// Bar is the zero-based master-bar index.
	Bar int
	// Position is the fraction of the bar in the inclusive range 0 through 1.
	Position float64
	// Value is normalized pan: 0 is left, 0.5 is center, and 1 is right.
	// GPIF DSPParam_11 uses these units; legacy mix-table balance is divided by 16.
	Value float64
	// Linear means interpolation to the next point is linear.
	Linear bool
}

func gpifReadPanAutomations(automations []gpifAutomation, track int, song *Song) {
	for _, a := range automations {
		if a.Type != "DSPParam_11" {
			continue
		}
		if point, ok := gpifMixPoint(a, track); ok {
			song.PanAutomations = append(song.PanAutomations, PanAutomation(point))
		}
	}
}
