// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
)

const maxGPIFXMLSize = 16 << 20
const maxBackingTrackSize = 256 << 20

func parseGP7ZipWithContext(data []byte, context *parseContext) (*Song, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("opening ZIP: %w", err)
	}

	score, err := readGP7Member(r, "score.gpif", maxGPIFXMLSize)
	if err != nil {
		return nil, err
	}
	if score == nil {
		return nil, fmt.Errorf("no score.gpif found in ZIP archive")
	}
	song, err := parseGPIFWithContext(score, context)
	if err != nil {
		return nil, err
	}
	stylesheet, err := readGP7Member(r, "BinaryStylesheet", maxBinaryStylesheetSize)
	if err != nil {
		return nil, err
	}
	if stylesheet != nil {
		if err = applyBinaryStylesheet(song, stylesheet); err != nil {
			return nil, err
		}
		for _, member := range r.File {
			if member.Name == gp8RendererMember {
				expected := legacyRendererData(song.Style.records)
				if expected == nil || member.UncompressedSize64 != uint64(len(expected)) {
					break
				}
				content, readErr := readGP7Payload(member, len(expected))
				if readErr != nil {
					return nil, readErr
				}
				song.Style.legacyRenderer = bytes.Equal(content, expected)
				break
			}
		}
	}
	part, err := readGP7Member(r, "PartConfiguration", maxPartConfigurationSize)
	if err != nil {
		return nil, err
	}
	layout, err := readGP7Member(r, "LayoutConfiguration", maxPartConfigurationSize)
	if err != nil {
		return nil, err
	}
	if err = applyPartConfiguration(song, part, layout); err != nil {
		return nil, err
	}
	if song.BackingTrack == nil {
		return song, nil
	}
	if !song.BackingTrack.Enabled || !strings.EqualFold(song.BackingTrack.Source, "Local") {
		return song, nil
	}
	embeddedReferenceSource := diagnosticSource("GPIF.BackingTrack.EmbeddedFile.Reference", "score-core", ParseDiagnosticInvalidData)
	if song.BackingTrack.EmbeddedFilePath == "" {
		context.add(embeddedReferenceSource, ParseDiagnostic{
			SourcePath: "/GPIF/Assets/Asset[@id=" + strconv.Quote(song.BackingTrack.AssetID) + "]/EmbeddedFilePath",
			ObjectID:   song.BackingTrack.AssetID,
			Reason:     "enabled local backing track has no embedded file path",
		})
		return song, nil
	}

	foundBackingTrack := false
	for _, f := range r.File {
		if f.Name != song.BackingTrack.EmbeddedFilePath {
			continue
		}
		foundBackingTrack = true
		song.BackingTrack.AudioData, err = readGP7Payload(f, maxBackingTrackSize)
		if err != nil {
			return nil, err
		}
		if len(song.BackingTrack.AudioData) == 0 {
			context.add(diagnosticSource("GPIF.BackingTrack.EmbeddedFile.Empty", "score-core", ParseDiagnosticInvalidData), ParseDiagnostic{
				SourcePath: "/GPIF/Assets/Asset[@id=" + strconv.Quote(song.BackingTrack.AssetID) + "]/EmbeddedFilePath",
				ObjectID:   song.BackingTrack.AssetID,
				Reason:     fmt.Sprintf("embedded backing track %q contains no audio bytes", f.Name),
			})
		}
		break
	}
	if !foundBackingTrack {
		context.add(embeddedReferenceSource, ParseDiagnostic{
			SourcePath: "/GPIF/Assets/Asset[@id=" + strconv.Quote(song.BackingTrack.AssetID) + "]/EmbeddedFilePath",
			ObjectID:   song.BackingTrack.AssetID,
			Reason:     fmt.Sprintf("embedded backing track %q is absent from the archive", song.BackingTrack.EmbeddedFilePath),
		})
	}
	return song, nil
}

// readGP7Member reads one bounded score or configuration member.
func readGP7Member(archive *zip.Reader, name string, limit int) ([]byte, error) {
	for _, file := range archive.File {
		if filepath.Base(file.Name) != name {
			continue
		}
		return readGP7Payload(file, limit)
	}
	return nil, nil
}

// readGP7Payload enforces the same allocation and integrity boundary for every
// ZIP payload the parser consumes, including optional metadata and audio.
func readGP7Payload(file *zip.File, limit int) ([]byte, error) {
	if file.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("%s size %d exceeds %d-byte limit", file.Name, file.UncompressedSize64, limit)
	}
	stream, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("opening %s: %w", file.Name, err)
	}
	data, readErr := io.ReadAll(io.LimitReader(stream, int64(limit)+1))
	closeErr := stream.Close()
	if readErr != nil {
		return nil, fmt.Errorf("reading %s: %w", file.Name, readErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("closing %s: %w", file.Name, closeErr)
	}
	if len(data) > limit {
		return nil, fmt.Errorf("%s exceeds %d-byte limit", file.Name, limit)
	}
	return data, nil
}
