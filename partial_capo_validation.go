// SPDX-License-Identifier: MIT

package goguitarpro

import "fmt"

func validatePartialCapo(staff *Staff, location ScoreLocation, diagnostics *[]ScoreDiagnostic) {
	partial := staff.PartialCapo
	if partial == nil {
		return
	}
	if partial.Offset < 0 {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: "score.staff.partial-capo.offset", Kind: ScoreDiagnosticValue, Location: location, Reason: fmt.Sprintf("partial capo offset %d is negative", partial.Offset)})
	}
	if len(partial.Strings) != len(staff.Strings) {
		*diagnostics = append(*diagnostics, ScoreDiagnostic{Code: "score.staff.partial-capo.strings", Kind: ScoreDiagnosticStructural, Location: location, Reason: fmt.Sprintf("partial capo has %d flags for %d strings", len(partial.Strings), len(staff.Strings))})
	}
}
