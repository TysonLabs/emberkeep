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
	// NoShake is the Screen shake setting turned off: hits do not shake
	// the view, and the hit-stop stays (#205). It is kept as "off" so that
	// a file from before the setting, without it, gives the default, On.
	NoShake bool `json:"screen_shake_off"`
	// ThirdPerson is the Camera view: false is first person. V changes it
	// too, so the next game starts in the view the player last used and
	// the Settings pane always shows the view they are in (#131).
	ThirdPerson bool `json:"third_person"`
	// SeenSparringCard says the player has seen the Sparring teaching
	// card: "Ready to spar?" then starts wave 1 at once and offers "How to
	// play". It is kept on this computer, for every world and server.
	SeenSparringCard bool `json:"seen_sparring_card"`
	// Effects is the effects quality: "high", "low" or "off" (#204). It is
	// left out of the file until it is chosen; a file without it gives
	// the default, High.
	Effects string `json:"effects,omitempty"`
}

// quality gives the effects quality the settings pick: High for one that
// is missing or not known.
func (s settings) quality() impact.Quality {
	q, err := impact.ParseQuality(s.Effects)
	if err != nil {
		return impact.High
	}
	return q
}

const cameraViewDescription = "The view you play in. V switches it too, and the next game starts in the view you used last."

const screenShakeDescription = "Shakes the view a little when big hits land."

const effectsDescription = "How much dust, debris and sparks the hits throw up. Low or Off can help a slow computer."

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
	setScreenShake
	setCameraView
	setEffects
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
// Turning it on stops a shake or hit-stop under way. Screen shake keeps
// its own choice, and has it again when reduced motion goes off.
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

// setScreenShake turns Screen shake on or off, and keeps the choice.
// Turning it off stops a shake under way at once, and keeps a hit-stop
// under way. With reduced motion on it cannot change: the pane shows it
// Off.
func (g *game) setScreenShake(on bool) {
	if g.settings.ReducedMotion || g.settings.NoShake == !on {
		return
	}
	g.settings.NoShake = !on
	if !on {
		g.impact.Calm()
	}
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// usable reports whether the setting on a row can be changed now: Screen
// shake cannot while reduced motion is on.
func (g *game) usable(row int) bool {
	return row != setScreenShake || !g.settings.ReducedMotion
}

// setCameraView picks the view games start in, and keeps the choice. The
// game being played switches to it too; an attack under way carries on.
func (g *game) setCameraView(third bool) {
	if g.third != third && !g.flying {
		g.toggleThird()
	}
	if g.settings.ThirdPerson == third {
		return
	}
	g.settings.ThirdPerson = third
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// pressV switches between first person and third person, and keeps the
// view as the Camera view setting.
func (g *game) pressV() { g.setCameraView(!g.third) }

// setEffects picks the effects quality, puts it in use at once and keeps
// the choice.
func (g *game) setEffects(q impact.Quality) {
	impact.SetQuality(q)
	if g.settings.quality() == q && g.settings.Effects != "" {
		return
	}
	g.settings.Effects = q.String()
	if err := saveSettings(g.keepAt, g.settings); err != nil {
		glog.Printf("could not keep the settings: %v", err)
	}
}

// choices gives the buttons of a row, left to right.
func choices(row int) []string {
	switch row {
	case setCameraView:
		return []string{"First person", "Third person"}
	case setEffects:
		return []string{"High", "Low", "Off"}
	}
	return []string{"Off", "On"}
}

// pick sets the setting on a row with two buttons: second is On, or
// Third person.
func (g *game) pick(row int, second bool) {
	i := 0
	if second {
		i = 1
	}
	g.pickChoice(row, i)
}

// pickChoice sets the setting on the row to its button i, from the left.
func (g *game) pickChoice(row, i int) {
	switch row {
	case setCameraView:
		g.setCameraView(i == 1)
	case setScreenShake:
		g.setScreenShake(i == 1)
	case setEffects:
		g.setEffects(impact.Quality(i)) // High, Low, Off, as the buttons
	default:
		g.setReducedMotion(i == 1)
	}
}

// picked gives the setting on a row with two buttons: true is On, or
// Third person. Screen shake shows Off while reduced motion is on.
func (g *game) picked(row int) bool { return g.chosen(row) == 1 }

// chosen gives the button of the row that is chosen, from the left.
func (g *game) chosen(row int) int {
	on := false
	switch row {
	case setCameraView:
		on = g.settings.ThirdPerson
	case setScreenShake:
		on = g.shakes()
	case setEffects:
		return int(g.settings.quality())
	default:
		on = g.settings.ReducedMotion
	}
	if on {
		return 1
	}
	return 0
}

// pressSettings moves the Settings pane by the keys: Up, Down and Tab move
// between settings, passing over one that cannot change now, Left and
// Right pick the button to the left or the right (Off or On), and Enter
// or Space picks the next, round to the first.
func (g *game) pressSettings(k menuKeys) {
	v := &g.menu.set
	step := func(by int) {
		for range settingRows {
			if v.row = (v.row + settingRows + by) % settingRows; g.usable(v.row) {
				return
			}
		}
	}
	switch {
	case k.up || k.back:
		step(-1)
	case k.down || k.next:
		step(1)
	case k.left:
		g.pickChoice(v.row, max(0, g.chosen(v.row)-1))
	case k.right:
		g.pickChoice(v.row, min(len(choices(v.row))-1, g.chosen(v.row)+1))
	case k.choose || k.space:
		g.pickChoice(v.row, (g.chosen(v.row)+1)%len(choices(v.row)))
	}
}

// The sizes of the Settings pane, in design units.
const (
	settingWide   = 640
	settingTall   = 72
	settingButton = 96
	viewButton    = 150 // "First person" and "Third person"
	// settingColumnGap is the space between the two columns of settings.
	settingColumnGap = 32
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
	// Two columns: the groups go down the first and, when the next would
	// not fit above the pane's foot, on at the top of the second.
	wide := min(float32(settingWide), (p.W-2*codexEdge-settingColumnGap)/2)
	foot := p.Y + p.H - codexEdge
	y := top
	// tall gives the height a row takes, its heading and words under it
	// with it.
	tall := func(heading, about string) float32 {
		h := float32(settingTall + 10 + 24)
		if heading != "" {
			h += 36
		}
		lines := ui.Wrap(about, wide-8, func(t string) float32 { return k.Measure(t, ui.Body, ui.Plain) })
		return h + float32(len(lines))*float32(ui.Body)*1.35
	}
	// A row with no heading goes under the one before, in its group.
	row := func(heading string, at int, name string, button float32, about string) {
		if heading != "" && y > top && y+tall(heading, about) > foot {
			left, y = left+wide+settingColumnGap, top
		}
		r := ui.Rect{X: left, Y: y, W: wide, H: settingTall}
		if heading != "" {
			k.Label(left, y, heading, ui.Heading, ui.Display, ui.Gold)
			r.Y += 36
		}
		can := g.usable(at)
		edge, edgeWidth := ui.Border, float32(ui.BorderWidth)
		if m.set.row == at {
			edge, edgeWidth = ui.Gold, ui.SelectWidth
		}
		k.Box(r, ui.PanelRaised, edge, edgeWidth)
		words := ui.Text
		if !can {
			words = ui.TextDim
		}
		k.Label(r.X+20, r.Y+(r.H-float32(ui.Item))/2-2, name, ui.Item, ui.Strong, words)
		names := choices(at)
		on := g.chosen(at)
		ring := m.keys && m.set.row == at && can
		n := float32(len(names))
		b := ui.Rect{X: r.X + r.W - 16 - n*button - (n-1)*8, Y: r.Y + (r.H-ui.ButtonHeight)/2, W: button, H: ui.ButtonHeight}
		for i, name := range names {
			if k.ChoiceIf(b, name, chosenKind(on == i), can, ring && on == i) {
				m.keys = false
				m.set.row = at
				g.pickChoice(at, i)
			}
			b.X += button + 8
		}
		y = r.Y + r.H + 10
		y += k.Lines(left+4, y, wide-8, about, ui.Body, ui.Plain, ui.TextDim) + 24
	}
	row("MOTION", setReducedMotion, "Reduced motion", settingButton, reducedMotionDescription)
	row("", setScreenShake, "Screen shake", settingButton, screenShakeDescription)
	row("CAMERA", setCameraView, "Camera view", viewButton, cameraViewDescription)
	row("GRAPHICS", setEffects, "Effects", settingButton, effectsDescription)
	k.Label(left+4, y, "More settings are coming.", ui.Body, ui.Plain, ui.TextDim)
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Menu"}, {arrows: []ui.Arrow{ui.ArrowUp, ui.ArrowDown}, words: "Move"}, {arrows: []ui.Arrow{ui.ArrowLeft, ui.ArrowRight}, words: "Change"}, {key: "Enter", words: "Change"}, {key: "Mouse", words: "Click"}})
}

// chosenKind gives the look of an Off or On button: gold for the one
// chosen.
func chosenKind(chosen bool) ui.Kind {
	if chosen {
		return ui.Primary
	}
	return ui.Quiet
}

// menuFade is how long the game menu takes to fade in, and to fade out,
// in seconds.
const menuFade = 0.120

// pass lets dt seconds go by for the menu's fade, in or out. other says
// another menu is open, the hearth's or a Sparring screen: a fade out
// ends at once, so the two are never drawn together.
func (m *gameMenu) pass(dt float64, other bool) {
	switch {
	case m.closing && (other || m.open):
		m.closing = false
	case m.open && dt > 0 && m.age < menuFade:
		m.age = min(menuFade, m.age+dt)
	case m.closing && dt > 0:
		if m.age = max(0, m.age-dt); m.age == 0 {
			m.closing = false
		}
	}
}

// drawn says whether the menu is drawn: open, or fading out.
func (m *gameMenu) drawn() bool { return m.open || m.closing }

// shown gives how far the menu has faded in: 0 is not at all, 1 is whole.
func (m *gameMenu) shown() float32 {
	if m.age >= menuFade {
		return 1
	}
	return float32(max(0, m.age/menuFade))
}

// menuLayer is the picture the game menu is drawn into while it fades,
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
