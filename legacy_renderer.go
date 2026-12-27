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

// GP8 reads the renderer ahead of BinaryStylesheet. Apply the same text
// and visibility to both, and drop the preset for any other non-default
// style request so the user's changes remain authoritative.
func legacyRendererData(records []binaryStyleRecord) []byte {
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
				data = replaceRendererField(data, []byte{flag}, 6, group, slot, 1)
			} else {
				data = replaceRendererField(data, r.value[2:], 6, group, slot, 2, 2)
			}
			if data == nil {
				return nil
			}
			continue
		}
		d, ok := known[r.key]
		if !ok || d.kind != r.kind || !bytes.Equal(d.value, r.value) {
			return nil
		}
	}
	return data
}

// Replace one field in the embedded protobuf preset. Only traverse
// known messages, rebuilding their length prefixes from the inside out.
// Caller-supplied text is always an opaque leaf.
func replaceRendererField(data, value []byte, path ...int) []byte {
	if len(path) == 0 {
		return value
	}
	for pos := 0; pos < len(data); {
		tag, n := binary.Uvarint(data[pos:])
		if n <= 0 {
			return nil
		}
		pos += n
		start := pos
		var size uint64
		switch tag & 7 {
		case 0:
			_, count := binary.Uvarint(data[pos:])
			if count <= 0 {
				return nil
			}
			size = uint64(count)
		case 2:
			size, n = binary.Uvarint(data[pos:])
			if n <= 0 {
				return nil
			}
			pos += n
		case 5:
			size = 4
		case 1:
			size = 8
		default:
			return nil
		}
		if size > uint64(len(data)-pos) {
			return nil
		}
		end := pos + int(size)
		if tag>>3 == uint64(path[0]) {
			replacement := replaceRendererField(data[pos:end], value, path[1:]...)
			if replacement == nil {
				return nil
			}
			if bytes.Equal(replacement, data[pos:end]) {
				return data
			}
			result := bytes.Clone(data[:start])
			if tag&7 == 2 {
				result = binary.AppendUvarint(result, uint64(len(replacement)))
			}
			result = append(result, replacement...)
			return append(result, data[end:]...)
		}
		pos = end
	}
	return nil
}
