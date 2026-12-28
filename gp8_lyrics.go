// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"slices"
	"strings"
)

// The explicit track list wins; score lyrics are a fallback for its selected track.
func gp8ResolvedTrackLyrics(song *Song, trackIndex int) []TrackLyricLine {
	lines := song.Tracks[trackIndex].Lyrics
	if len(lines) != 0 || song.Lyrics.TrackIndex != trackIndex {
		return lines
	}
	return gp8LegacyLyricLines(song.Lyrics)
}

func gp8LegacyLyricLines(lyrics Lyrics) []TrackLyricLine {
	lines := make([]TrackLyricLine, len(lyrics.Lines))
	for i, line := range lyrics.Lines {
		lines[i] = TrackLyricLine{Text: line.Text, Offset: line.StartMeasureIndex}
	}
	return lines
}

func gp8ScoreLyricsLoss(song *Song) string {
	if len(song.Lyrics.Lines) == 0 {
		return ""
	}
	index := song.Lyrics.TrackIndex
	if index < 0 || index >= len(song.Tracks) {
		return "GP8 cannot assign score lyrics without a valid selected track"
	}
	explicit := song.Tracks[index].Lyrics
	if len(explicit) > 0 && !slices.Equal(explicit, gp8LegacyLyricLines(song.Lyrics)) {
		return "explicit track lyrics take precedence over conflicting score lyrics"
	}
	return ""
}

func (builder *gp8Builder) reportLyricConsumerLimits() {
	beatLyrics := slices.ContainsFunc(builder.doc.Beats.Beats, func(beat gpifBeat) bool { return beat.Lyrics != nil })
	for trackIndex, track := range builder.doc.Tracks.Tracks {
		if track.Lyrics == nil || len(track.Lyrics.Lines) == 0 {
			continue
		}
		location := ScoreLocation{Track: trackIndex}
		if beatLyrics {
			builder.addReport("gp8.omit.track-lyrics-consumer-dispatch", "score-core", ExportDispositionOmitted, location, "pinned AlphaTab skips all track lyric dispatch when any beat lyric element is present; GPIF retains the independent track and beat lyrics")
		}

	}
}

// Binary files assign a line to a track, while native GP8 also needs
// the individual syllables at their beats. Never replace edited beat text.
func legacyBeatLyrics(s *Song) map[*Beat]*gpifBeatLyrics {
	ti := s.Lyrics.TrackIndex
	if !s.binaryImport() || ti < 0 || ti >= len(s.Tracks) || len(s.Lyrics.Lines) == 0 {
		return nil
	}
	tr := &s.Tracks[ti]
	if len(tr.Lyrics) != 0 || len(tr.Staves) == 0 {
		return nil
	}
	measures := tr.Staves[0].Measures
	out := map[*Beat]*gpifBeatLyrics{}
	for i, line := range s.Lyrics.Lines {
		if line.StartMeasureIndex < 0 || line.StartMeasureIndex >= len(measures) || line.Text == "" {
			continue
		}
		words := legacySyllables(line.Text)
		for _, m := range measures[line.StartMeasureIndex:] {
			if len(words) == 0 {
				break
			}
			if len(m.Voices) == 0 {
				continue
			}
			beats := m.Voices[0].Beats
			for j := range beats {
				b := &beats[j]
				if len(words) == 0 {
					break
				}
				if b.Status != BeatStatusNormal || b.isGrace || len(b.Notes) == 0 {
					continue
				}
				if b.Lyrics != nil {
					return nil
				}
				if out[b] == nil {
					out[b] = &gpifBeatLyrics{Lines: make([]string, len(s.Lyrics.Lines))}
				}
				out[b].Lines[i] = words[0]
				words = words[1:]
			}
		}
	}
	return out
}

func legacySyllables(text string) []string {
	var words []string
	var word strings.Builder
	comment, dash := false, false
	emit := func() {
		if word.Len() != 0 {
			words = append(words, word.String())
			word.Reset()
		}
	}
	for _, r := range text {
		if comment {
			comment = r != ']'
			continue
		}
		if dash && r != '-' {
			emit()
		}
		dash = r == '-'
		switch r {
		case '[':
			comment = true
		case ' ', '\t', '\r', '\n':
			emit()
		case '+':
			word.WriteByte(' ')
		default:
			word.WriteRune(r)
		}
	}
	emit()
	return words
}
