package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The UI size setting (#168, item 3): "UI size" under GRAPHICS in
// Settings, docs/ui.md.

func TestTheUISizeSettingIsKeptAndMovesTheScale(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	g := fighter()
	g.keepAt = path
	if g.settings.uiSize() != uiAuto || g.chosen(setUISize) != int(uiAuto) || g.settings.uiOffset() != 0 {
		t.Fatalf("the default is %v, want Auto", g.settings.uiSize())
	}
	for _, c := range []struct {
		z      uiSize
		word   string
		offset float32
		scale  float32 // at 1920x1080
	}{
		{uiExtraLarge, "extra_large", 1, 1.75}, // the cap at 1920x1080, not 2.5
		{uiLarge, "large", 0.5, 1.75},          // 2 would leave less than 1024x600 of room
		{uiSmall, "small", -0.5, 1},
	} {
		g.pickChoice(setUISize, int(c.z))
		kept := loadSettings(path)
		if g.chosen(setUISize) != int(c.z) || kept.UISize != c.word || kept.uiOffset() != c.offset {
			t.Errorf("%s: chosen %d, kept %q (offset %v)", c.word, g.chosen(setUISize), kept.UISize, kept.uiOffset())
		}
		if got := ui.AutoScale(1920, 1080, g.settings.uiOffset()); got != c.scale {
			t.Errorf("%s at 1920x1080 draws at %v, want %v", c.word, got, c.scale)
		}
	}
	g.pickChoice(setUISize, int(uiAuto))
	b, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(b), "ui_size") {
		t.Errorf("Auto is left out of the file, which holds %q (%v)", b, err)
	}
}

func TestAnUnknownUISizeIsAuto(t *testing.T) {
	path := filepath.Join(t.TempDir(), settingsFile)
	for _, body := range []string{`{}`, `{"ui_size":"huge"}`, `{"ui_size":""}`, `{"ui_size":"Large"}`} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if s := loadSettings(path); s.uiSize() != uiAuto || s.uiOffset() != 0 {
			t.Errorf("%s gives %v", body, s.uiSize())
		}
	}
	if err := os.WriteFile(path, []byte(`{"ui_size":"large","effects":"low"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := loadSettings(path); s.uiSize() != uiLarge || s.Effects != "low" {
		t.Errorf("a kept Large reads as %v", s.uiSize())
	}
}

func TestTheKeysChangeTheUISize(t *testing.T) {
	g := fighter()
	g.escape()
	g.choose(rowSettings)
	g.press(menuKeys{up: true}) // from the first row to the page buttons
	g.press(menuKeys{up: true}) // and round to the last row
	if g.menu.set.row != setUISize {
		t.Fatalf("Up twice from the first row is on row %d, want UI size", g.menu.set.row)
	}
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true})
	g.press(menuKeys{right: true}) // stays on the last
	if g.settings.uiSize() != uiExtraLarge {
		t.Fatalf("Right three times gives %v, want Extra large", g.settings.uiSize())
	}
	g.press(menuKeys{choose: true}) // round to the first
	if g.settings.uiSize() != uiSmall {
		t.Fatalf("Enter on Extra large gives %v, want Small", g.settings.uiSize())
	}
	g.press(menuKeys{left: true}) // stays on the first
	if g.settings.uiSize() != uiSmall {
		t.Errorf("Left on Small gives %v", g.settings.uiSize())
	}
}

func TestTheUISizeWordsMatchTheGuide(t *testing.T) {
	doc, err := os.ReadFile("../../docs/ui.md")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(doc), uiSizeDescription) {
		t.Error("the UI guide does not pin the Settings pane's UI size description")
	}
	for _, w := range uiSizeWords {
		if !strings.Contains(string(doc), "`"+w+"`") {
			t.Errorf("the UI guide does not name %q", w)
		}
	}
}

func TestParseWindow(t *testing.T) {
	for in, want := range map[string][2]int32{"1280x720": {1280, 720}, "1024x600": {1024, 600}, "3840x2160": {3840, 2160}, "5120x1440": {5120, 1440}, "5120x2880": {5120, 2880}} {
		if w, h, ok := parseWindow(in); !ok || w != want[0] || h != want[1] {
			t.Errorf("%s gives %dx%d %v", in, w, h, ok)
		}
	}
	for _, in := range []string{"", "1280", "1000x600", "1024x599", "5121x1440", "5120x2881", "1280x720x1", "1280X720", " 1280x720", "1280x720 ", "+1280x720", "01280x720"} {
		if _, _, ok := parseWindow(in); ok {
			t.Errorf("%q is taken", in)
		}
	}
}

// wideText is a stand-in for the kit's Measure without a window: a little
// wider than the game's faces, so a layout that fits here fits there.
func wideText(s string, size ui.Size, face ui.Face) float32 {
	per := float32(0.38) // Barlow Semi Condensed is about 0.35 of its size a letter
	if face == ui.Strong {
		per = 0.39
	}
	return float32(len([]rune(s))) * float32(size) * per
}

// The Settings pane fits whatever the window and the UI size: every row,
// its buttons and its words are inside the pane, and nothing overlaps.
func TestTheSettingsPaneFitsEveryWindow(t *testing.T) {
	for _, page := range settingPages {
		t.Run(page.name, func(t *testing.T) { paneFitsEveryWindow(t, page.rows) })
	}
}

func paneFitsEveryWindow(t *testing.T, rows []settingRow) {
	for _, win := range [][2]int{{1024, 600}, {1280, 720}, {1366, 768}, {1600, 900}, {1920, 1080}, {2560, 1440}, {3440, 1440}, {1024, 768}, {1280, 1024}} {
		for z := range uiSizes {
			sc := ui.AutoScale(win[0], win[1], uiSizeOffsets[z])
			p := paneRect(float32(win[0])/sc, float32(win[1])/sc)
			l := layOutSettings(wideText, p, roomySettings, rows)
			if !l.fits {
				l = layOutSettings(wideText, p, compactSettings, rows)
			}
			if !l.fits {
				t.Errorf("%dx%d %s (scale %v): the Settings pane does not fit", win[0], win[1], uiSizeWords[z], sc)
				continue
			}
			inside := func(r ui.Rect) bool {
				return r.X >= p.X+codexEdge && r.Y >= p.Y+codexHead && r.X+r.W <= p.X+p.W-codexEdge+0.01 && r.Y+r.H <= p.Y+p.H-codexEdge
			}
			for i, pr := range l.rows {
				if !inside(pr.box) {
					t.Errorf("%dx%d %s: %s is outside the pane: %+v", win[0], win[1], uiSizeWords[z], pr.name, pr.box)
				}
				for _, o := range l.rows[i+1:] {
					a, b := pr.box, o.box
					if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
						t.Errorf("%dx%d %s: %s and %s overlap", win[0], win[1], uiSizeWords[z], pr.name, o.name)
					}
				}
				if slides(pr.at) {
					b := slideBox(pr.box)
					if b.X < pr.box.X+20+wideText(pr.name, ui.Item, ui.Strong)+8 || b.W < 200 || b.Y < pr.box.Y || b.Y+b.H > pr.box.Y+pr.box.H ||
						b.X+b.W+8 > pr.box.X+pr.box.W-16-wideText("100%", ui.Heading, ui.Strong) {
						t.Errorf("%dx%d %s: the slider of %s has no room: %+v in %+v", win[0], win[1], uiSizeWords[z], pr.name, b, pr.box)
					}
					continue
				}
				n := float32(len(choices(pr.at)))
				used := n*pr.shape.button + (n-1)*8
				nameEnd := pr.box.X + 20 + wideText(pr.name, ui.Item, ui.Strong)
				if pr.shape.under {
					if 16+used+16 > pr.box.W+0.01 {
						t.Errorf("%dx%d %s: the buttons of %s are wider than the row", win[0], win[1], uiSizeWords[z], pr.name)
					}
				} else if nameEnd+8 > pr.box.X+pr.box.W-16-used {
					t.Errorf("%dx%d %s: the buttons of %s cover its name", win[0], win[1], uiSizeWords[z], pr.name)
				}
				for _, c := range choices(pr.at) {
					if wideText(c, ui.Heading, ui.Strong) > pr.shape.button {
						t.Errorf("%dx%d %s: %q does not fit its button (%v)", win[0], win[1], uiSizeWords[z], c, pr.shape.button)
					}
				}
			}
		}
	}
}

// At the design's own size the pane keeps the design's spacing, and the
// buttons stay beside the names where they were.
func TestTheSettingsPaneKeepsItsLookAt1280By720(t *testing.T) {
	if !layOutSettings(wideText, paneRect(1280, 720), roomySettings, soundList).fits {
		t.Error("the Sound page does not fit in the roomy look at 1280x720")
	}
	l := layOutSettings(wideText, paneRect(1280, 720), roomySettings, settingList)
	if !l.fits {
		t.Fatal("the roomy look does not fit at 1280x720")
	}
	for _, pr := range l.rows {
		// Detail (#459) and UI size have four buttons: theirs may be narrower.
		four := pr.at == setUISize || pr.at == setDetail
		if !four && (pr.shape.under || pr.shape.button < settingButton) {
			t.Errorf("%s changed its look: %+v", pr.name, pr.shape)
		}
	}
}
