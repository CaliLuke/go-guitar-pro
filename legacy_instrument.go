// SPDX-License-Identifier: MIT

package goguitarpro

// GP3–5 have no explicit abbreviation. Guitar Pro assigns one from
// the original program. Later changes to either field are independent.
func legacyInstrumentName(program int32, drums bool) *string {
	if drums {
		name := "drm."
		return &name
	}
	if program < 0 || int(program) >= len(legacyInstrumentNames) {
		return nil
	}
	name := legacyInstrumentNames[program]
	return &name
}

func legacyBassClef(program int32) bool {
	switch program {
	case 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 47, 57, 58, 60, 68, 70, 127:
		return true
	}
	return false
}

var legacyInstrumentNames = [...]string{
	"pno.", "pno.", "el.pno.", "pno.", "el.pno.", "el.pno.", "hpsi.", "clav.",
	"cel.", "gl.", "m.box.", "vib.", "mar.", "xyl.", "tub.bell.", "dulc.",
	"org.", "org.", "org.", "org.", "org.", "acc.", "harm.", "acc.",
	"n.guit.", "s.guit.", "jz.guit.", "el.guit.", "el.guit.", "od.guit.", "dist.guit.", "dist.guit.",
	"ac.bs.", "el.bs.", "el.bs.", "fl.bs.", "el.bs.", "el.bs.", "synth.bs.", "synth.bs.",
	"vln.", "vla.", "vlc.", "cb.", "vln.", "vln.", "hp.", "timp.",
	"vln.", "vln.", "vln.", "vln.", "chr.", "chr.", "syn.chr.", "orch.hit.",
	"tpt.", "tbn.", "tba.", "tpt.", "fhn.", "tpt.", "br.synth.", "br.synth.",
	"sax.", "sax.", "sax.", "sax.", "ob.", "eh.", "bn.", "clar.",
	"picc.", "fl.", "rec.", "fl.", "rec.", "fl.", "whis.", "fl.",
	"led.synth.", "led.synth.", "led.synth.", "led.synth.", "led.synth.", "led.synth.", "led.synth.", "led.synth.",
	"pad.synth.", "pad.synth.", "pad.synth.", "pad.synth.", "pad.synth.", "pad.synth.", "pad.synth.", "pad.synth.",
	"fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.",
	"sit.", "ban.", "sham.", "koto.", "kal.", "bag.", "vln.", "shan.",
	"t.bell.", "agogo.", "s.drm.", "wbl.", "taiko.", "mel.tom.", "dr.synth.", "rev.cymb.",
	"fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.", "fx.synth.",
}
