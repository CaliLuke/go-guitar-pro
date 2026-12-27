// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"encoding/binary"
	"math"
	"strings"
)

func styleFloat(key string, value float32) binaryStyleRecord {
	r := scoreDisplayInteger(key, math.Float32bits(value))
	r.kind = 2
	return r
}

func styleText(key, value string) binaryStyleRecord {
	return binaryStyleRecord{key, 3, append(binary.BigEndian.AppendUint16(nil, uint16(len(value))), value...)}
}

// The defaults used to open a binary score differ from those used to
// open a sparse GP8 stylesheet. Never replace an explicit display request.
func legacyStyleDefaults(song *Song, records []binaryStyleRecord) []binaryStyleRecord {
	seen := make(map[string]bool, len(records))
	for i, r := range records {
		seen[r.key] = true
		if song.pageCompatibilitySet && r.kind == 3 && len(r.value) >= 2 {
			text := string(r.value[2:])
			switch {
			case r.key == "Header/WordsAndMusic" && text == "Words & Music by %WORDSMUSIC%" && text == song.pageCompatibility.WordAndMusic:
				records[i] = styleText(r.key, "Words & Music by %MUSIC%")
			case r.key == "Footer/Copyright" && text == "Copyright %COPYRIGHT%" && strings.HasPrefix(song.pageCompatibility.Copyright, text+"\n"):
				records[i] = styleText(r.key, "%COPYRIGHT%")
			case r.key == "Footer/Copyright2" && text == "All Rights Reserved - International Copyright Secured\r\n" && strings.HasSuffix(song.pageCompatibility.Copyright, "\n"+text):
				records[i] = styleText(r.key, strings.TrimSuffix(text, "\r\n"))
			}
		}
	}
	for _, r := range []binaryStyleRecord{
		// Legacy velocity values play back but are not printed as dynamic marks.
		{"StandardNotation/hideDynamics", 0, []byte{1}},
		{"System/horizontalTrackNameOnFirstSystem", 0, []byte{0}},
		{"Header/drawTabber", 0, []byte{0}},
		{"TablatureNotation/circleAroundHalfAndWhole", 0, []byte{1}},
		{"Odd/drawOddCopyright2", 0, []byte{1}},
		{"Global/Font/Tempo/bold", 0, []byte{1}},
		{"Global/Font/HorizontalTrackName/bold", 0, []byte{1}},
		{"Global/Font/Artist/bold", 0, []byte{1}},
		{"Global/Font/Barre/bold", 0, []byte{1}},
		{"Global/Font/Chord/bold", 0, []byte{1}},
		styleFloat("Global/Font/Tempo/size", 10),
		{"Global/Font/SoundAutomation/italic", 0, []byte{0}},
		scoreDisplayInteger("TablatureNotation/leftFingeringPositionTAB", 1),
		scoreDisplayInteger("TablatureNotation/tabRhythmPlacementVoice2", 1),
		styleFloat("System/inScoreChordSize", 9.7),
		styleFloat("Global/Font/FreeText/size", 7),
		styleFloat("Global/Font/Timer/size", 10),
		styleFloat("Global/Font/SoundAutomation/size", 6),
		styleText("Global/Font/SoundAutomation/name", "@musicalFontText()"),
		styleText("Odd/OddCopyright", "%COPYRIGHT%"),
		styleText("Even/EvenCopyright", "%COPYRIGHT%"),
	} {
		if !seen[r.key] {
			records = append(records, r)
		}
	}
	return records
}

// GP6 stores print sizes at a different scale. Only the text roles
// converted by Guitar Pro use the 0.62 scale and round up to whole points.
func gp6PrintFont(key string) bool {
	name, ok := strings.CutPrefix(key, "Global/Font/")
	if !ok {
		return false
	}
	name, ok = strings.CutSuffix(name, "/size")
	if !ok {
		return false
	}
	switch name {
	case "Album", "Artist", "BarIndex", "Barre", "Capo", "Chord", "Copyright", "Copyright2",
		"EvenCopyright", "EvenCopyright2", "EvenFooter", "EvenHeader", "FreeText", "Fret",
		"HorizontalTrackName", "Lyric", "Music", "OddCopyright", "OddCopyright2", "OddFooter",
		"OddHeader", "PageNumber", "Section", "SmallFret", "Subtitle", "Tabber", "Tempo", "Timer",
		"Title", "Tuning", "VerticalTrackName", "Words", "WordsAndMusic":
		return true
	}
	return false
}

func upgradeGP6Style(style *ScoreStyle) {
	var pixels uint32
	seen := make(map[string]bool, len(style.records))
	for _, r := range style.records {
		seen[r.key] = true
		if r.key == "Global/spaceSizePixel" && r.kind == 1 {
			pixels = binary.BigEndian.Uint32(r.value)
		}
	}
	if pixels == 0 {
		return
	}
	var extra []binaryStyleRecord
	for i, r := range style.records {
		switch {
		case r.key == "Global/spaceSizeMM" && r.kind == 2:
			style.records[i] = styleFloat(r.key, float32(pixels)*25.4/96)
		case r.kind == 0 && r.value[0] <= 1 && (r.key == "StandardNotation/drawBends" || r.key == "TablatureNotation/minimalInformationForHarmonic"):
			style.records[i].value = []byte{r.value[0] ^ 1}
		case r.kind == 2 && (gp6PrintFont(r.key) || r.key == "System/inScoreChordSize" || r.key == "Global/ChordSizeMillimeter"):
			v := float64(math.Float32frombits(binary.BigEndian.Uint32(r.value))) * 0.62
			if gp6PrintFont(r.key) {
				v = math.Ceil(v)
			}
			style.records[i] = styleFloat(r.key, float32(v))
			if r.key == "Global/Font/EvenCopyright/size" || r.key == "Global/Font/OddCopyright/size" {
				extra = append(extra, styleFloat(strings.Replace(r.key, "Copyright/", "Copyright2/", 1), float32(v)))
			}
		}
	}
	if style.FirstSystemHorizontalNames != nil {
		horizontal := false
		style.FirstSystemHorizontalNames = &horizontal
	}
	extra = append(extra, styleFloat("Global/spaceSizeMM", float32(pixels)*25.4/96))
	for _, r := range extra {
		if !seen[r.key] {
			style.records = append(style.records, r)
			seen[r.key] = true
		}
	}
}
