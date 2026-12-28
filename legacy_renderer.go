// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"bytes"
	_ "embed"
	"encoding/binary"
)

const gp8RendererMember = "Content/Stylesheets/score.gpss"

// Guitar Pro 8.1.5's binary-import engraving settings. These are the
// score-independent preferences saved after laying out a GP5 rest-only score.
// The app uses different spacing and label alignment for a sparse GP8.
//
//go:embed styles/legacy.gpss
var legacyRenderer string

// Keep unedited GP5 page fields at the native engraving defaults. Other
// unsupported style edits take precedence over the entire preset.
func legacyRendererData(records []binaryStyleRecord, defaultsByKey map[string]string) []byte {
	defaults := legacyStyleDefaults(&Song{}, nil)
	defaults = append(defaults, binaryStyleRecord{"Global/DisplayTuning", 0, []byte{1}}, binaryStyleRecord{"Global/DrawChords", 0, []byte{1}}, binaryStyleRecord{"System/drawChordInScore", 0, []byte{0}})
	known := make(map[string]binaryStyleRecord, len(defaults))
	for _, d := range defaults {
		known[d.key] = d
	}
	// At most one template and one visibility record per header or
	// footer. Decline ambiguous input before rebuilding any messages.
	if len(records) > len(defaults)+2*len(headerFooterNames) {
		return nil
	}
	seen := make(map[string]bool, len(records))
	data := []byte(legacyRenderer)
	for _, r := range records {
		if seen[r.key] {
			return nil
		}
		seen[r.key] = true
		if index, visible, ok := headerFooterOwnedKey(r.key); ok {
			if value, ok := defaultsByKey[r.key]; ok && value == string(r.value) {
				continue
			}
			data = applyRendererHeader(data, r, index, visible)
			if data == nil {
				return nil
			}
			continue
		}
		d, ok := known[r.key]
		if !ok || d.kind != r.kind {
			return nil
		}
		if !bytes.Equal(d.value, r.value) {
			if r.kind != 0 || len(r.value) != 1 || r.value[0] > 1 {
				return nil
			}
			data = toggleLegacyRenderer(data, r.key)
			if data == nil {
				return nil
			}
		}
	}
	return data
}

// These are the alternate values in GP8 saves with just one binary
// display preference changed. The on/off encodings vary by field.
func toggleLegacyRenderer(data []byte, key string) []byte {
	switch key {
	case "StandardNotation/hideDynamics":
		// The preset omits the visibility enum. Add "show" (23.1 = 3)
		// alongside the existing dynamics size (23.3.1 = 200).
		return replaceRendererField(data, []byte{0x08, 3, 0x1a, 3, 0x08, 0xc8, 1}, 23)
	case "Global/DisplayTuning":
		return replaceRendererField(data, []byte{3}, 6, 8, 2)
	case "Global/DrawChords":
		return replaceRendererField(data, []byte{2}, 6, 10, 1)
	case "System/drawChordInScore":
		return replaceRendererField(data, []byte{1}, 6, 11, 1)
	case "System/horizontalTrackNameOnFirstSystem":
		return replaceRendererField(data, []byte{2}, 6, 12, 1, 2)
	}
	return nil
}

func applyRendererHeader(data []byte, r binaryStyleRecord, index int, visible bool) []byte {
	// Field 6 owns the page text. Header slots start at 1. Footer
	// slots start at 2, following the page number switch.
	group, slot := 1, index+1
	if index >= 8 {
		group, slot = 2, index-6
	}
	if visible {
		flag := byte(1)
		if r.value[0] == 0 {
			flag = 2
		}
		return replaceRendererField(data, []byte{flag}, 6, group, slot, 1)
	}
	return replaceRendererField(data, r.value[2:], 6, group, slot, 2, 2)
}

// Recognize only a preset that can be reconstructed exactly. Retain the
// keys that still use native defaults instead of copying opaque input.
func (song *Song) recognizeLegacyRenderer(content []byte) {
	records := song.Style.records
	expected := legacyRendererData(records, nil)
	if expected == nil {
		return
	}
	if bytes.Equal(content, expected) {
		song.Style.legacyRenderer = true
		return
	}
	defaults := make(map[string]string)
	for _, r := range records {
		index, visible, ok := headerFooterOwnedKey(r.key)
		if ok && !bytes.Equal(content, applyRendererHeader(content, r, index, visible)) {
			defaults[r.key] = string(r.value)
		}
	}
	if bytes.Equal(content, legacyRendererData(records, defaults)) {
		song.Style.legacyRenderer = true
		song.rendererDefaults = defaults
	}
}

// Replace one field in the embedded protobuf preset. Only traverse
// known messages, rebuilding their length prefixes from the inside out.
// Caller-supplied text is always an opaque leaf.
func replaceRendererField(data, value []byte, path ...int) []byte {
	if len(path) == 0 {
		return value
	}
	start, pos, end, wire, ok := rendererField(data, path[0])
	if !ok {
		return nil
	}
	replacement := replaceRendererField(data[pos:end], value, path[1:]...)
	if replacement == nil {
		return nil
	}
	if bytes.Equal(replacement, data[pos:end]) {
		return data
	}
	result := bytes.Clone(data[:start])
	if wire == 2 {
		result = binary.AppendUvarint(result, uint64(len(replacement)))
	}
	result = append(result, replacement...)
	return append(result, data[end:]...)
}

// Return the length prefix (if any), payload range, and wire type.
func rendererField(data []byte, id int) (int, int, int, uint64, bool) {
	for pos := 0; pos < len(data); {
		tag, n := binary.Uvarint(data[pos:])
		if n <= 0 {
			return 0, 0, 0, 0, false
		}
		pos += n
		start := pos
		var size uint64
		switch tag & 7 {
		case 0:
			_, count := binary.Uvarint(data[pos:])
			if count <= 0 {
				return 0, 0, 0, 0, false
			}
			size = uint64(count)
		case 2:
			size, n = binary.Uvarint(data[pos:])
			if n <= 0 {
				return 0, 0, 0, 0, false
			}
			pos += n
		case 5:
			size = 4
		case 1:
			size = 8
		default:
			return 0, 0, 0, 0, false
		}
		if size > uint64(len(data)-pos) {
			return 0, 0, 0, 0, false
		}
		end := pos + int(size)
		if tag>>3 == uint64(id) {
			return start, pos, end, tag & 7, true
		}
		pos = end
	}
	return 0, 0, 0, 0, false
}
