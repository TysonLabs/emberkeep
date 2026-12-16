package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/cmd/internal/winkeep"
)

// The Settings pane of the game menu, the settings the game keeps between
// games, and the fade the menu opens with. The design is issue #88; see
// "Settings" in docs/ui.md.

// settings are the player's choices, kept between games.
type settings struct {
	// ReducedMotion reduces the first-person arms' motion and turns off the
	// screen shake, the hit-stop, the menu fade and the dodge sweep.
	ReducedMotion bool `json:"reduced_motion"`
}

const reducedMotionDescription = "Reduces first-person arm motion and turns off screen shake, hit pauses, menu fades and dodge sweeps."

// settingsFile is the file the settings are kept in, beside the window's.
const settingsFile = "settings.json"

// settingsPath gives the file the settings are kept in, or "" if there is
// no folder for it.
func settingsPath() string {
	p := winkeep.GamePath()
	if p == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(p), settingsFile)
}

// loadSettings reads the kept settings. A missing or broken file gives the
// defaults.
func loadSettings(path string) settings {
	var s settings
	if path == "" {
		return s
	}
	b, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(b, &s) != nil {
		return settings{}
	}
	return s
}

// saveSettings keeps the settings. The file is replaced in one step. An
// empty path keeps nothing: a picture or a measurement does not save.
func saveSettings(path string, s settings) error {
	if path == "" {
		return nil
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// The rows of the Settings pane, top to bottom.
const (
	setReducedMotion = iota
	settingRows
)

// settingsView is the state of the Settings pane.
type settingsView struct {
	row int // the setting the keys are on
}

// openSettings shows the Settings pane, on its first row.
func (g *game) openSettings() {
	g.menu.pane = paneSettings
	g.menu.set = settingsView{}
}

// setReducedMotion turns reduced motion on or off, and keeps the choice.
// Turning it on stops a shake or hit-stop under way.
func (g *game) setReducedMotion(on bool) {
	if g.settings.ReducedMotion == on {
		return
	}
	g.settings.ReducedMotion = on
	if on {
		g.impact = impact.Felt{}
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// pressSettings moves the Settings pane by the keys: Up, Down and Tab move
// between settings, Left and Right pick Off or On, and Enter or Space
// changes the setting.
func (g *game) pressSettings(k menuKeys) {
	v := &g.menu.set
	switch {
	case k.up || k.back:
		v.row = (v.row + settingRows - 1) % settingRows
	case k.down || k.next:
		v.row = (v.row + 1) % settingRows
	case k.left:
		g.setReducedMotion(false)
	case k.right:
		g.setReducedMotion(true)
	case k.choose || k.space:
		g.setReducedMotion(!g.settings.ReducedMotion)
	}
}

// The sizes of the Settings pane, in design units.
const (
	settingWide   = 640
	settingTall   = 72
	settingButton = 96
)

// drawSettings draws the Settings pane.
func (s *scene) drawSettings(g *game) {
	k := s.hud
	m := &g.menu
	p, back := s.paneFrame("SETTINGS", "")
	if back {
		m.pane, m.row = paneHub, rowSettings
		return
	}
	left, top := p.X+codexEdge, p.Y+codexHead+20
	wide := min(float32(settingWide), p.W-2*codexEdge)
	k.Label(left, top, "MOTION", ui.Heading, ui.Display, ui.Gold)
	r := ui.Rect{X: left, Y: top + 36, W: wide, H: settingTall}
	edge, edgeWidth := ui.Border, float32(ui.BorderWidth)
	if m.set.row == setReducedMotion {
		edge, edgeWidth = ui.Gold, ui.SelectWidth
	}
	k.Box(r, ui.PanelRaised, edge, edgeWidth)
	k.Label(r.X+20, r.Y+(r.H-float32(ui.Item))/2-2, "Reduced motion", ui.Item, ui.Strong, ui.Text)
	on := g.settings.ReducedMotion
	ring := m.keys && m.set.row == setReducedMotion
	b := ui.Rect{X: r.X + r.W - 16 - 2*settingButton - 8, Y: r.Y + (r.H-ui.ButtonHeight)/2, W: settingButton, H: ui.ButtonHeight}
	if k.Choice(b, "Off", chosenKind(!on), ring && !on) {
		m.keys = false
		g.setReducedMotion(false)
	}
	b.X += settingButton + 8
	if k.Choice(b, "On", chosenKind(on), ring && on) {
		m.keys = false
		g.setReducedMotion(true)
	}
	y := r.Y + r.H + 10
	y += k.Lines(left+4, y, wide-8, reducedMotionDescription, ui.Body, ui.Plain, ui.TextDim)
	k.Label(left+4, y+24, "More settings are coming.", ui.Body, ui.Plain, ui.TextDim)
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Menu"}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Change"}, {key: "Enter", words: "Change"}, {key: "Mouse", words: "Click"}})
}

// chosenKind gives the look of an Off or On button: gold for the one
// chosen.
func chosenKind(chosen bool) ui.Kind {
	if chosen {
		return ui.Primary
	}
	return ui.Quiet
}

// menuFade is how long the game menu takes to fade in, in seconds.
const menuFade = 0.120

// pass lets dt seconds go by for the menu's fade.
func (m *gameMenu) pass(dt float64) {
	if m.open && dt > 0 && m.age < menuFade {
		m.age = min(menuFade, m.age+dt)
	}
}

// shown gives how far the menu has faded in: 0 is not at all, 1 is whole.
func (m *gameMenu) shown() float32 {
	if m.age >= menuFade {
		return 1
	}
	return float32(max(0, m.age/menuFade))
}

// menuLayer is the picture the game menu is drawn into while it fades in,
// and drawn from onto the screen at the fade's opacity.
type menuLayer struct {
	tex  rl.RenderTexture2D
	w, h int32
}

// faded draws what draw draws at an opacity from 0 to 1. Whole, it draws
// straight onto the screen. Otherwise it draws into the layer and lays the
// layer over the screen. The layer keeps its colours premultiplied, so
// soft edges and the dark cover blend as they do on the screen.
func (l *menuLayer) faded(share float32, draw func()) {
	if share >= 1 {
		draw()
		return
	}
	if share <= 0 {
		return
	}
	w, h := int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight())
	if w <= 0 || h <= 0 {
		return
	}
	if l.w != w || l.h != h || !rl.IsRenderTextureValid(l.tex) {
		l.unload()
		l.tex, l.w, l.h = rl.LoadRenderTexture(w, h), w, h
	}
	rl.DrawRenderBatchActive()
	rl.BeginTextureMode(l.tex)
	rl.ClearBackground(rl.Blank)
	rl.SetBlendFactorsSeparate(rl.SrcAlpha, rl.OneMinusSrcAlpha, rl.One, rl.OneMinusSrcAlpha, rl.FuncAdd, rl.FuncAdd)
	rl.BeginBlendMode(rl.BlendCustomSeparate)
	draw()
	rl.EndBlendMode()
	rl.EndTextureMode()
	a := uint8(share*255 + 0.5)
	rl.BeginBlendMode(rl.BlendAlphaPremultiply)
	// A picture drawn into a texture is upside down.
	rl.DrawTexturePro(l.tex.Texture, rl.NewRectangle(0, 0, float32(w), -float32(h)), rl.NewRectangle(0, 0, float32(w), float32(h)), rl.Vector2{}, 0, rl.Color{R: a, G: a, B: a, A: a})
	rl.EndBlendMode()
}

// unload gives back the layer's picture.
func (l *menuLayer) unload() {
	if l.w > 0 {
		rl.UnloadRenderTexture(l.tex)
	}
	l.tex, l.w, l.h = rl.RenderTexture2D{}, 0, 0
}
