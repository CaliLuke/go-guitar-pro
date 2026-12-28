// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// Guitar Pro indexes the full score and then its parts by view ID. IDs
// need not start at zero. The engraving layer belongs to its track.
type nativeScoreViews struct {
	Views []nativeScoreView `xml:"ScoreView"`
}

type nativeScoreView struct {
	ID   int32 `xml:"id,attr"`
	data []byte
}

type nativeRenderer struct {
	score    []byte
	baseline []byte
}

const viewStylePrefix = "Content/Stylesheets/scoreview"

func (v nativeScoreView) member() string {
	return viewStylePrefix + strconv.FormatInt(int64(v.ID), 10) + ".gpss"
}

func (s *Song) readScoreViews(src *nativeScoreViews) error {
	if src == nil {
		return nil
	}
	ids := make(map[int32]bool)
	for i := range src.Views {
		view := &src.Views[i]
		if view.ID < 0 || ids[view.ID] {
			return fmt.Errorf("reading score view %d: invalid or duplicate ID %d", i, view.ID)
		}
		ids[view.ID] = true
		if i == 0 {
			s.scoreView = view
		} else if i <= len(s.Tracks) {
			s.Tracks[i-1].partView = view
		}
	}
	return nil
}

func (s *Song) exportViews() *nativeScoreViews {
	if s.scoreView == nil {
		return nil
	}
	result := &nativeScoreViews{Views: []nativeScoreView{*s.scoreView}}
	used := map[int32]bool{s.scoreView.ID: true}
	for i := range s.Tracks {
		view := s.Tracks[i].partView
		// Guitar Pro rebuilds incomplete lists. Also let it assign IDs
		// when a caller adds or duplicates a track.
		if view == nil || used[view.ID] {
			return nil
		}
		used[view.ID] = true
		result.Views = append(result.Views, *view)
	}
	return result
}

func isRendererMember(name string) bool {
	return name == gp8RendererMember || strings.HasPrefix(name, viewStylePrefix) && strings.HasSuffix(name, ".gpss")
}

// Only read referenced engraving layers. Bound their combined size, since
// even a tiny part list can point to many highly compressed members.
func (s *Song) readRenderers(archive *zip.Reader) error {
	var r nativeRenderer
	layers := map[string]*[]byte{gp8RendererMember: &r.score}
	if views := s.exportViews(); views != nil {
		layers[s.scoreView.member()] = &s.scoreView.data
		for i := range s.Tracks {
			v := s.Tracks[i].partView
			layers[v.member()] = &v.data
		}
	}
	remaining := maxBinaryStylesheetSize
	for _, f := range archive.File {
		target := layers[f.Name]
		if target == nil {
			continue
		}
		if *target != nil {
			return fmt.Errorf("reading renderer: duplicate %s", f.Name)
		}
		payload, err := readGP7Payload(f, remaining)
		if err != nil {
			return err
		}
		*target = payload
		remaining -= len(payload)
	}
	if remaining == maxBinaryStylesheetSize {
		return nil
	}
	if s.Style != nil && len(s.Style.records) <= 64 && len(r.score) > 0 {
		s.recognizeLegacyRenderer(r.score)
		if s.Style.legacyRenderer {
			return nil
		}
	}
	if s.sourceRevision > 0 && s.sourceRevision < 13007 {
		r.score = upgradeRenderer(r.score)
	}
	r.baseline = buildGP8BinaryStylesheet(s)
	s.renderer = &r
	return nil
}

// Native engraving may override BinaryStylesheet. An edited public style
// takes precedence over the imported renderer, even after a second export.
func (s *Song) appendRenderers(entries []gp8ArchiveEntry, style []byte) []gp8ArchiveEntry {
	if s.binaryImport() || s.Style != nil && s.Style.legacyRenderer {
		if data := legacyRendererData(gp8StyleRecords(s), s.rendererDefaults); data != nil {
			entries = append(entries, gp8ArchiveEntry{name: gp8RendererMember, data: data})
		}
		return entries
	}
	if s.renderer == nil || !bytes.Equal(style, s.renderer.baseline) {
		return entries
	}
	if len(s.renderer.score) > 0 {
		entries = append(entries, gp8ArchiveEntry{name: gp8RendererMember, data: s.renderer.score})
	}
	if views := s.exportViews(); views != nil {
		for _, v := range views.Views {
			if len(v.data) > 0 {
				entries = append(entries, gp8ArchiveEntry{name: v.member(), data: v.data})
			}
		}
	}
	return entries
}

// GP 8.1.5 upgrades the pre-13007 default when reading an older
// document. Writing a 13007 GPIF without the upgrade changes the
// interpretation. Limit this to the observed size-only message.
func upgradeRenderer(data []byte) []byte {
	_, pos, end, wire, ok := rendererField(data, 43)
	if !ok || wire != 2 {
		return data
	}
	size := data[pos:end]
	_, _, last, kind, found := rendererField(size, 3)
	if !found || kind != 2 || last != len(size) || size[0] != 0x1a {
		return data
	}
	return replaceRendererField(data, append([]byte{8, 3}, size...), 43)
}
