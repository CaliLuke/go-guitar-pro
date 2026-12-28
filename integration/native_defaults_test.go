// SPDX-License-Identifier: MIT

package integration_test

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestGPIFStartOnlyRepeatCount(t *testing.T) {
	for _, tc := range []struct{ path, count string }{{"gp6/repeat-close-alternate-endings.gpx", "1"}, {"gp7/alternate-endings.gp", "4"}} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			h := &s.MeasureHeaders[0]
			if !h.RepeatStart || h.RepeatCount != 0 {
				t.Fatal("start incorrectly treated as repeat end")
			}
			raw := boundaryGPIF(t, boundaryExport(t, s))
			if !strings.Contains(raw, `<Repeat start="true" count="`+tc.count+`"`) {
				t.Error("lost opening count")
			}
			h.RepeatCount = 3
			if got := boundaryParse(t, boundaryExport(t, s)).MeasureHeaders[0]; got.RepeatCount != 3 || !got.RepeatStart {
				t.Error("edited repeat end not applied")
			}
		})
	}
}

func TestLegacyMixerOpeningAndDisplay(t *testing.T) {
	s := nativeFixture(t, "gp3/Effects.gp3")
	raw := boundaryGPIF(t, boundaryExport(t, s))
	for _, part := range []string{"M06_DynamicAnalogDynamic", "M03_StudioReverbRoomStudioA", "M08_GraphicEQ10Band", "I01_VolumeAndPan", "<Type>DSPParam_00</Type>", "<Type>DSPParam_01</Type>", "<Bitset>000000</Bitset>", `<Lyrics dispatched="true"`} {
		if !strings.Contains(raw, part) {
			t.Errorf("missing %q", part)
		}
	}
	got := boundaryParse(t, boundaryExport(t, s))
	if len(got.VolumeAutomations) != len(s.VolumeAutomations) || len(got.PanAutomations) != len(s.PanAutomations) {
		t.Error("hidden initial levels became mixer events")
	}
}

func TestNativeUndispatchedEmptyLines(t *testing.T) {
	s := nativeFixture(t, "gp8/partial-capo-control.gp")
	if !strings.Contains(boundaryGPIF(t, boundaryExport(t, s)), `<Lyrics dispatched="false"`) {
		t.Error("lost empty lyric dispatch flag")
	}
	s.Tracks[0].Lyrics[0].Text = "edit"
	if !strings.Contains(boundaryGPIF(t, boundaryExport(t, s)), `<Lyrics dispatched="true"`) {
		t.Error("edited lyrics still marked undispatched")
	}
}

func TestNativeBeamPaddingAndResets(t *testing.T) {
	for _, tc := range []struct {
		path, id string
		zeros    int
	}{
		{"gp5/time-signatures.gp5", "1124139267", 5},
		{"gp6/beaming-mode.gpx", "1124204545", 1},
		{"gp7/beaming-mode.gp", "1124204546", 2},
		{"gp7/beams-advanced.gp", "1124139295", 23},
		{"gp8/beaming-mode.gp", "1124204546", 2},
	} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			for range 2 {
				data := boundaryExport(t, s)
				raw := strings.Join(strings.Fields(boundaryGPIF(t, data)), "")
				if got := strings.Count(raw, `<XPropertyid="`+tc.id+`"><Int>0</Int>`); got != tc.zeros {
					t.Fatalf("property %s has %d resets, want %d", tc.id, got, tc.zeros)
				}
				s = boundaryParse(t, data)
			}
		})
	}
}

func TestLegacyReturnToOpeningSound(t *testing.T) {
	s := nativeFixture(t, "gp3/mix-table-events.gp3")
	for range 2 {
		tr := s.Tracks[0]
		if len(tr.Sounds) != 2 || len(tr.SoundAutomations) < 2 || tr.SoundAutomations[len(tr.SoundAutomations)-1].Sound != 0 {
			t.Fatalf("opening sound was duplicated or return lost: %v %v", tr.Sounds, tr.SoundAutomations)
		}
		s = boundaryParse(t, boundaryExport(t, s))
	}
}

func TestNativeCredits(t *testing.T) {
	for _, path := range []string{"gp3/score-info.gp3", "gp4/score-info.gp4", "gp5/score-info.gp5"} {
		t.Run(path, func(t *testing.T) {
			s := nativeFixture(t, path)
			got := boundaryParse(t, boundaryExport(t, s))
			if got.Transcriber != "Tab" {
				t.Errorf("legacy tab credit lost: %q", got.Transcriber)
			}
			s.Transcriber = "replacement"
			if got := boundaryParse(t, boundaryExport(t, s)); got.Transcriber != "replacement" {
				t.Error("explicit transcriber must win")
			}
		})
	}
	s := nativeFixture(t, "gp7/lyrics-null.gp")
	for range 2 {
		data := boundaryExport(t, s)
		if raw := boundaryGPIF(t, data); !strings.Contains(raw, "<WordsAndMusic><![CDATA[Septo]]>") || strings.Contains(raw, "<Music><![CDATA[Septo]]>") {
			t.Fatal("joint credit split on export")
		}
		s = boundaryParse(t, data)
	}
	s.Author = "replacement"
	if got := boundaryParse(t, boundaryExport(t, s)); got.Author != "replacement" || got.Words != "Septo" {
		t.Error("edited credit lost")
	}
}

func TestNativePageText(t *testing.T) {
	for _, tc := range []struct {
		path  string
		empty bool
	}{{"gp8/partial-capo-asymmetric.gp", true}, {"gp7/notation-legend.gp", false}} {
		t.Run(tc.path, func(t *testing.T) {
			s := nativeFixture(t, tc.path)
			for range 2 {
				data := boundaryExport(t, s)
				var doc struct {
					Score struct{ FirstPageHeader, FirstPageFooter, PageHeader, PageFooter *string }
				}
				if err := xml.Unmarshal([]byte(boundaryGPIF(t, data)), &doc); err != nil {
					t.Fatal(err)
				}
				p := doc.Score
				if p.FirstPageHeader == nil || p.FirstPageFooter == nil || p.PageHeader == nil || p.PageFooter == nil {
					t.Fatal("missing page text nodes")
				}
				if *p.PageHeader != "" || *p.PageFooter != *p.FirstPageFooter {
					t.Error("incorrect running header or footer")
				}
				if tc.empty {
					if *p.FirstPageHeader != "" || *p.PageFooter != "" {
						t.Error("empty page text replaced")
					}
				} else if !strings.Contains(*p.FirstPageHeader, "%WORDS&MUSIC%") || !strings.Contains(*p.PageFooter, "Page %page%/%pages%") {
					t.Error("missing page placeholders")
				}
				s = boundaryParse(t, data)
			}
		})
	}
}

func TestNativeHiddenMixerDefaults(t *testing.T) {
	for _, path := range []string{"gp3/Effects.gp3", "gp6/accentuations.gpx", "gp7/accidentals.gp"} {
		t.Run(path, func(t *testing.T) {
			s := nativeFixture(t, path)
			for range 2 {
				if len(s.VolumeAutomations) != 0 || len(s.PanAutomations) != 0 {
					t.Fatal("static hidden levels became authored changes")
				}
				data := boundaryExport(t, s)
				raw := boundaryGPIF(t, data)
				for _, key := range []string{"DSPParam_11", "DSPParam_12"} {
					if strings.Count(raw, "<Type>"+key+"</Type>") != len(s.Tracks) {
						t.Errorf("expected one hidden %s per track", key)
					}
				}
				s = boundaryParse(t, data)
			}
		})
	}
}

func TestIndependentHiddenTrackGain(t *testing.T) {
	s := nativeFixture(t, "gp7/track-volume.gp")
	for range 2 {
		if len(s.VolumeAutomations) == 0 || s.VolumeAutomations[0].Value != .755 || s.Channels[s.Tracks[0].ChannelIndex].Volume != 127 {
			t.Fatal("independent gain and fader must remain separate")
		}
		data := boundaryExport(t, s)
		raw := boundaryGPIF(t, data)
		if strings.Count(raw, "<Type>DSPParam_12</Type>") != 2*len(s.Tracks)-1 {
			t.Fatal("extra baseline inserted before hidden gain")
		}
		s = boundaryParse(t, data)
	}
}

func TestLegacyPatchIdentityAndReselection(t *testing.T) {
	for _, path := range []string{"gp3/Effects.gp3", "gp4/Effects.gp4", "gp5/Effects.gp5", "gp6/effects.gpx"} {
		t.Run(path, func(t *testing.T) {
			s := nativeFixture(t, path)
			for range 2 {
				tr := s.Tracks[0]
				if len(tr.Sounds) != 1 || !strings.EqualFold(tr.Sounds[0].Name, "Acoustic Guitar (steel)") || tr.Sounds[0].Role != "User" {
					t.Fatalf("lost native patch identity: %v", tr.Sounds)
				}
				if len(tr.SoundAutomations) != 2 || tr.SoundAutomations[0].Bar != 0 || tr.SoundAutomations[1].Bar != 21 || tr.SoundAutomations[1].Hidden {
					t.Errorf("lost explicit reselection: %v", tr.SoundAutomations)
				}
				s = boundaryParse(t, boundaryExport(t, s))
			}
		})
	}
}

func TestGP6NativePickupAndPatchOrder(t *testing.T) {
	s := nativeFixture(t, "gp6/full-song.gpx")
	for range 2 {
		tr := s.Tracks[7]
		if len(tr.Sounds) != 2 || tr.Sounds[0].Name != "String Ensemble 1" || len(tr.SoundAutomations) != 3 || tr.SoundAutomations[0].Sound != 1 || tr.SoundAutomations[0].Hidden {
			t.Errorf("unexpected patch order or selection: %v %v", tr.Sounds, tr.SoundAutomations)
		}
		data := boundaryExport(t, s)
		raw := boundaryGPIF(t, data)
		for _, part := range []string{"<OverloudPosition>2</OverloudPosition>", "Orchestra/Wind/Other Winds"} {
			if !strings.Contains(raw, part) {
				t.Errorf("lost %q", part)
			}
		}
		s = boundaryParse(t, data)
	}
}
