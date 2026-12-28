// SPDX-License-Identifier: MIT

package goguitarpro

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"
)

// CDATA keeps authored text intact in the pinned consumer when possible.
type gpifCDATA string

func invalidXMLText(text string) bool {
	return !utf8.ValidString(text) || strings.ContainsFunc(text, func(r rune) bool {
		return r < 0x20 && r != '\t' && r != '\n' && r != '\r' || r == 0xfffe || r == 0xffff
	})
}

// encoding/xml silently replaces illegal input with U+FFFD outside CDATA.
// Only inspect the wire values when that rune occurs, since an authored U+FFFD is valid.
func invalidGPIFText(value reflect.Value) bool {
	switch value.Kind() {
	case reflect.Pointer:
		return !value.IsNil() && invalidGPIFText(value.Elem())
	case reflect.String:
		return invalidXMLText(value.String())
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if invalidGPIFText(value.Field(i)) {
				return true
			}
		}
	case reflect.Slice:
		for i := 0; i < value.Len(); i++ {
			if invalidGPIFText(value.Index(i)) {
				return true
			}
		}
	}
	return false
}

func (text gpifCDATA) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	if invalidXMLText(string(text)) {
		return fmt.Errorf("%s contains invalid XML text", start.Name.Local)
	}
	if gpifTextNeedsEscaping(string(text)) {
		// AlphaTab strips literal XML whitespace before decoding references.
		// Protect boundary spaces as well as tabs and line endings.
		var escaped bytes.Buffer
		if err := xml.EscapeText(&escaped, []byte(text)); err != nil {
			return err
		}
		value := strings.NewReplacer("&#x9;", "&#9;", "&#xA;", "&#10;", "&#xD;", "&#13;").Replace(escaped.String())
		if strings.HasPrefix(value, " ") {
			value = "&#32;" + value[1:]
		}
		if strings.HasSuffix(value, " ") {
			value = value[:len(value)-1] + "&#32;"
		}
		return encoder.EncodeElement(struct {
			Text string `xml:",innerxml"`
		}{Text: value}, start)
	}
	return encoder.EncodeElement(struct {
		Text string `xml:",cdata"`
	}{Text: string(text)}, start)
}

// Guitar Pro can indent a section's entire CDATA node on its own line.
// encoding/xml combines that indentation with the authored character data.
func (section *gpifSection) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	type field struct {
		Raw   string `xml:",innerxml"`
		Value string `xml:",chardata"`
	}
	var fields struct{ Letter, Text field }
	if err := decoder.DecodeElement(&fields, &start); err != nil {
		return err
	}
	decode := func(f field) string {
		const spaces = " \t\r\n"
		raw := strings.Trim(f.Raw, spaces)
		text, ok := strings.CutPrefix(raw, "<![CDATA[")
		if !ok {
			return f.Value
		}
		text, ok = strings.CutSuffix(text, "]]>")
		if !ok || strings.Contains(text, "]]>") {
			return f.Value
		}
		// Retain inline spaces and mixed content. Only line breaks outside
		// a single CDATA node establish pretty-printed indentation.
		prefix, suffix, _ := strings.Cut(f.Raw, raw)
		if !strings.ContainsAny(prefix+suffix, "\r\n") {
			return f.Value
		}
		return strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\r", "\n")
	}
	section.Letter, section.Text = decode(fields.Letter), decode(fields.Text)
	return nil
}

func (section gpifSection) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	return encoder.EncodeElement(struct {
		Letter gpifCDATA `xml:"Letter"`
		Text   gpifCDATA `xml:"Text"`
	}{Letter: gpifCDATA(section.Letter), Text: gpifCDATA(section.Text)}, start)
}

func (track gpifTrack) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainTrack gpifTrack
	var shortName *gpifCDATA
	if track.ShortName != nil {
		text := gpifCDATA(*track.ShortName)
		shortName = &text
	}
	return encoder.EncodeElement(struct {
		*plainTrack
		Name      gpifCDATA  `xml:"Name"`
		ShortName *gpifCDATA `xml:"ShortName,omitempty"`
	}{plainTrack: (*plainTrack)(&track), Name: gpifCDATA(track.Name), ShortName: shortName}, start)
}

// Guitar Pro drops numeric chord references on reopen unless they are CDATA.
func (beat gpifBeat) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainBeat gpifBeat
	return encoder.EncodeElement(struct {
		*plainBeat
		Chord    gpifCDATA `xml:"Chord,omitempty"`
		FreeText gpifCDATA `xml:"FreeText,omitempty"`
	}{plainBeat: (*plainBeat)(&beat), Chord: gpifCDATA(beat.Chord), FreeText: gpifCDATA(beat.FreeText)}, start)
}

// Guitar Pro ignores ordinary XML character data for beat and automation labels.
func (a gpifAutomation) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainAutomation gpifAutomation
	return encoder.EncodeElement(struct {
		*plainAutomation
		Text gpifCDATA `xml:"Text,omitempty"`
	}{(*plainAutomation)(&a), gpifCDATA(a.Text)}, start)
}

// Guitar Pro ignores plain character data in a tuning label.
func (property gpifStaffProperty) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainProperty gpifStaffProperty
	return encoder.EncodeElement(struct {
		*plainProperty
		Label *gpifCDATA `xml:"Label,omitempty"`
	}{(*plainProperty)(&property), (*gpifCDATA)(property.Label)}, start)
}

func (sound gpifSound) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainSound gpifSound
	return encoder.EncodeElement(struct {
		*plainSound
		Name  gpifCDATA `xml:"Name"`
		Label gpifCDATA `xml:"Label,omitempty"`
	}{plainSound: (*plainSound)(&sound), Name: gpifCDATA(sound.Name), Label: gpifCDATA(sound.Label)}, start)
}

func gpifTextNeedsEscaping(text string) bool {
	return strings.Contains(text, "]]>") || strings.ContainsRune(text, '\r')
}

func (score gpifScore) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	return encoder.EncodeElement(struct {
		ZoomPolicy      string     `xml:"ScoreZoomPolicy,omitempty"`
		Zoom            string     `xml:"ScoreZoom,omitempty"`
		MultiVoice      string     `xml:"MultiVoice,omitempty"`
		SystemDefault   *string    `xml:"ScoreSystemsDefaultLayout,omitempty"`
		SystemLayout    *string    `xml:"ScoreSystemsLayout,omitempty"`
		Title           gpifCDATA  `xml:"Title"`
		SubTitle        gpifCDATA  `xml:"SubTitle"`
		Artist          gpifCDATA  `xml:"Artist"`
		Album           gpifCDATA  `xml:"Album"`
		Words           gpifCDATA  `xml:"Words"`
		Music           gpifCDATA  `xml:"Music"`
		WordsAndMusic   gpifCDATA  `xml:"WordsAndMusic"`
		Copyright       gpifCDATA  `xml:"Copyright"`
		Tabber          gpifCDATA  `xml:"Tabber"`
		Instructions    gpifCDATA  `xml:"Instructions"`
		Notices         gpifCDATA  `xml:"Notices"`
		FirstPageHeader *gpifCDATA `xml:"FirstPageHeader,omitempty"`
		FirstPageFooter *gpifCDATA `xml:"FirstPageFooter,omitempty"`
		PageHeader      *gpifCDATA `xml:"PageHeader,omitempty"`
		PageFooter      *gpifCDATA `xml:"PageFooter,omitempty"`
	}{
		score.ZoomPolicy, score.Zoom, score.MultiVoice,
		score.SystemDefault, score.SystemLayout,
		gpifCDATA(score.Title), gpifCDATA(score.SubTitle), gpifCDATA(score.Artist),
		gpifCDATA(score.Album), gpifCDATA(score.Words), gpifCDATA(score.Music),
		gpifCDATA(score.WordsAndMusic), gpifCDATA(score.Copyright), gpifCDATA(score.Tabber),
		gpifCDATA(score.Instructions), gpifCDATA(score.Notices),
		score.FirstPageHeader, score.FirstPageFooter, score.PageHeader, score.PageFooter,
	}, start)
}

func (line gpifLyricLine) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	return encoder.EncodeElement(struct {
		Text   gpifCDATA `xml:"Text"`
		Offset int       `xml:"Offset"`
	}{gpifCDATA(line.Text), line.Offset}, start)
}

// Native Guitar Pro drops plain character data inside beat lyric lines.
func (lyrics gpifBeatLyrics) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	lines := make([]gpifCDATA, len(lyrics.Lines))
	for i, line := range lyrics.Lines {
		lines[i] = gpifCDATA(line)
	}
	return encoder.EncodeElement(struct {
		Lines []gpifCDATA `xml:"Line"`
	}{lines}, start)
}

// The native master fader has an explicitly empty effect ID. Without the
// attribute Guitar Pro treats the slot as unused and drops its automation.
func (effect nativeEffect) MarshalXML(encoder *xml.Encoder, start xml.StartElement) error {
	type plainEffect nativeEffect
	if effect.ID == "" && effect.Automations != nil && effect.Parameters != "" {
		start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "id"}})
	}
	return encoder.EncodeElement(plainEffect(effect), start)
}
