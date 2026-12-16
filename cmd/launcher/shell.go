package main

import (
	_ "embed"
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/version"
)

// The shell of the launcher: the backdrop, the sidebar with the spots,
// the player, the version, and the key hints. The screens of today are
// drawn in its content area until each gets its new look (issue #92; see
// "The launcher" in docs/ui.md).

//go:embed art/backdrop.png
var backdropPNG []byte // original dusk art made for Emberkeep; CC0 / MIT

// spot is one of the sidebar's places.
type spot int

const (
	spotHome spot = iota
	spotWorlds
	spotFriends
	spotSettings
	spots
)

var (
	spotNames = [spots]string{"Home", "Worlds", "Friends", "Settings"}
	spotIcons = [spots]kit.Icon{kit.IconHome, kit.IconBlock, kit.IconFriends, kit.IconGear}
)

// spotOf gives the spot a screen belongs to.
func spotOf(at screen) spot {
	switch at {
	case atWorlds, atWorldName, atBackups:
		return spotWorlds
	case atJoin, atHost, atHosting:
		return spotFriends
	case atFiles:
		return spotSettings
	}
	return spotHome
}

// goTo opens a spot, as its BACK would: a question that was asked is
// put away, and a running server is shown where friends are.
func (u *ui) goTo(p spot) {
	u.say("", false)
	u.removing, u.restoring, u.ff.stopAsk = false, "", false
	switch p {
	case spotHome:
		u.show(atHome)
	case spotWorlds:
		u.show(atWorlds)
	case spotFriends:
		if u.srv != nil {
			u.show(atHosting)
		} else {
			u.show(atJoin)
		}
	case spotSettings:
		u.show(atFiles)
	}
}

// escape does what Esc does: it puts a question away, or goes Home, or
// on Home ends the launcher. It does not end it while the game or a
// server runs: closing the window does that, and saves the world.
func (u *ui) escape() {
	switch {
	case u.at == atWorldName:
		u.say("", false)
		u.show(atWorlds)
	case u.at == atName && u.firstRun:
		u.quit = true // nothing runs before there is a name
	case u.ff.stopAsk:
		u.ff.stopAsk = false
	case u.removing:
		u.removing = false
	case u.restoring != "":
		u.restoring = ""
	case u.at != atHome:
		u.goTo(spotHome)
	case u.game == nil && u.srv == nil:
		u.quit = true
	}
}

// The sizes of the shell, in design units, from the design.
const (
	sideWide  = 240  // the sidebar with labels
	sideRail  = 72   // the sidebar as a rail of icons
	railBelow = 1100 // a window narrower than this has the rail
	itemTop   = 120
	itemH     = 52
	itemGap   = 8
	pageLeft  = 40 // from the sidebar to the content
	pageTop   = 24
)

// sideWidth gives the sidebar's width for a window this wide.
func sideWidth(w float32) float32 {
	if w < railBelow {
		return sideRail
	}
	return sideWide
}

var (
	sidePanel = color.RGBA{0x1C, 0x18, 0x14, 0xEB} // 92%
	sideHover = color.RGBA{0x23, 0x1E, 0x19, 0xFF}
)

// versionLine gives the version status: its words, the colour of its dot,
// and whether a press tries again.
func versionLine(s status, nothingRuns bool) (words string, dot color.RGBA, retry bool) {
	switch {
	case s.stage == checking || s.stage == restarting:
		return "Looking for updates…", kit.TextDim, false
	case s.stage == downloading:
		if s.of > 0 {
			return fmt.Sprintf("Getting version %s · %d%%", s.version, s.done*100/s.of), kit.Gold, false
		}
		return "Getting version " + s.version, kit.Gold, false
	case s.stage == failed:
		return "Update failed · Try again", kit.Danger, nothingRuns
	case s.rejected != "":
		return "Update failed · Try again", kit.Danger, nothingRuns
	case s.behind != "":
		return s.behind + " · Playing " + s.version, kit.TextDim, false
	}
	return "Version " + s.version + " · Up to date", kit.Good, false
}

// backdrop draws the dusk art to cover the window, darker away from Home,
// with a dark fade at the bottom for the key hints.
func (u *ui) backdrop() {
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	if u.back.ID != 0 {
		tw, th := float32(u.back.Width), float32(u.back.Height)
		cover := max(sw/tw, sh/th)
		dst := rl.NewRectangle((sw-tw*cover)/2, (sh-th*cover)/2, tw*cover, th*cover)
		rl.DrawTexturePro(u.back, rl.NewRectangle(0, 0, tw, th), dst, rl.Vector2{}, 0, rl.White)
	}
	dark := uint8(115) // 45%
	if u.at == atHome {
		dark = 77 // 30%
	}
	rl.DrawRectangle(0, 0, int32(sw), int32(sh), rl.NewColor(0, 0, 0, dark))
	fade := int32(120 * u.kit.Scale())
	rl.DrawRectangleGradientV(0, int32(sh)-fade, int32(sw), fade, rl.NewColor(0, 0, 0, 0), rl.NewColor(0, 0, 0, 140))
}

// sidebar draws the spots, the player and the version.
func (u *ui) sidebar(s status, nothingRuns bool) {
	k := u.kit
	sc := k.Scale()
	w := sideWidth(k.W())
	rail := w == sideRail
	rl.DrawRectangleRec(rl.NewRectangle(0, 0, w*sc, k.H()*sc), rl.Color(sidePanel))
	rl.DrawRectangleRec(rl.NewRectangle(w*sc-sc, 0, sc, k.H()*sc), rl.Color(kit.Border))

	// The logo.
	if rail {
		k.Icon((w-28)/2, 32, 28, kit.IconFlame, kit.Gold)
	} else {
		k.Icon(24, 32, 28, kit.IconFlame, kit.Gold)
		k.Label(60, 30, "EMBERKEEP", kit.Title, kit.Display, kit.Gold)
		k.Label(28, 76, "LAUNCHER "+version.Version, kit.Small, kit.Strong, kit.TextDim)
	}

	at := spotOf(u.at)
	for p := spot(0); p < spots; p++ {
		r := kit.Rect{X: 16, Y: itemTop + float32(p)*(itemH+itemGap), W: w - 32, H: itemH}
		if rail {
			r = kit.Rect{X: 8, Y: r.Y, W: w - 16, H: itemH}
		}
		used, over := k.Pressed(r, true)
		body, ink := color.RGBA{}, kit.TextDim
		switch {
		case p == at:
			body, ink = kit.PanelActive, kit.Text
		case over:
			body = sideHover
		}
		if body.A > 0 {
			k.Box(r, body, body, 0)
		}
		icon := kit.TextDim
		if p == at {
			icon = kit.Gold
			k.Box(kit.Rect{X: r.X, Y: r.Y + 10, W: 3, H: r.H - 20}, kit.Gold, kit.Gold, 0)
		}
		if rail {
			k.Icon(r.X+(r.W-22)/2, r.Y+15, 22, spotIcons[p], icon)
			if over {
				k.ShowTooltip(r, spotNames[p], "")
			}
		} else {
			k.Icon(r.X+20, r.Y+15, 22, spotIcons[p], icon)
			k.Label(r.X+60, r.Y+14, spotNames[p], kit.Heading, kit.Strong, ink)
		}
		if used && p != at {
			u.goTo(p)
		}
	}

	// The player: a press opens the name card (it moves to Settings, Player
	// in phase 5).
	name, _ := u.player()
	if name == "" {
		name = "?"
	}
	chip := kit.Rect{X: 16, Y: k.H() - 136, W: w - 32, H: 68}
	if rail {
		chip = kit.Rect{X: 8, Y: k.H() - 112, W: w - 16, H: 56}
	}
	used, over := k.Pressed(chip, true)
	edge := kit.Border
	if over {
		edge = kit.Gold
	}
	k.Box(chip, kit.PanelRaised, edge, kit.BorderWidth)
	avatar := kit.Rect{X: chip.X + 12, Y: chip.Y + 14, W: 40, H: 40}
	if rail {
		avatar = kit.Rect{X: chip.X + (chip.W-40)/2, Y: chip.Y + 8, W: 40, H: 40}
	}
	k.Box(avatar, kit.Well, kit.Gold, kit.BorderWidth)
	initial := string([]rune(name)[:1])
	k.Label(avatar.X+(40-k.Measure(initial, kit.Heading, kit.Display))/2, avatar.Y+8, initial, kit.Heading, kit.Display, kit.Gold)
	if !rail {
		k.Label(avatar.X+56, chip.Y+14, "Playing as", kit.Small, kit.Plain, kit.TextDim)
		k.Label(avatar.X+56, chip.Y+32, name, kit.Heading, kit.Strong, kit.Text)
	} else if over {
		k.ShowTooltip(chip, "Playing as "+name, "")
	}
	if used && u.at != atName {
		u.openName()
	}

	// The version.
	words, dot, retry := versionLine(s, nothingRuns)
	line := kit.Rect{X: 16, Y: k.H() - 52, W: w - 32, H: 44}
	vused, vover := k.Pressed(line, true)
	vused = vused && retry
	cx := float32(28)
	if rail {
		cx = w / 2
	}
	rl.DrawCircleV(rl.NewVector2(cx*sc, (line.Y+15)*sc), 5*sc, rl.Color(dot))
	if rail {
		if vover {
			k.ShowTooltip(line, words, "")
		}
	} else {
		ink := kit.TextDim
		if vover {
			ink = kit.Text
		}
		k.Label(cx+12, line.Y+6, words, kit.Small, kit.Plain, ink)
		if s.stage == downloading && s.of > 0 {
			k.Bar(kit.Rect{X: cx + 12, Y: line.Y + 26, W: min(184, w-cx-28), H: 6}, float32(s.done)/float32(s.of), kit.Gold)
		}
	}
	if vused {
		if s.stage == failed {
			u.f.again()
		} else {
			u.tryAgain()
		}
	}
}

// hints draws the keys of the screen at the bottom right.
func (u *ui) hints() {
	k := u.kit
	pairs := [][2]string{{"Tab", "Move"}, {"Esc", "Home"}}
	switch u.at {
	case atHome, atName:
		pairs = u.homeHints()
	case atJoin, atHost:
		pairs = [][2]string{{"Enter", "Join"}, {"Tab", "Move"}, {"Esc", "Home"}}
	case atHosting:
		pairs = [][2]string{{"Enter", "Play"}, {"Esc", "Home"}}
	case atWorlds:
		pairs = [][2]string{{"Enter", "Play"}, {"arrows", "Choose"}, {"Esc", "Home"}}
	case atWorldName:
		pairs = [][2]string{{"Enter", "OK"}, {"Esc", "Worlds"}}
	}
	// "arrows" is the Left and Right arrow caps: the faces have no arrows.
	capWidth := func(key string) float32 {
		if key == "arrows" {
			return 2*k.KeyCapWidth("W") + 4
		}
		return k.KeyCapWidth(key)
	}
	wide := float32(0)
	for _, p := range pairs {
		wide += capWidth(p[0]) + 8 + k.Measure(p[1], kit.Small, kit.Plain) + 24
	}
	x, y := k.W()-24-wide+24, k.H()-38
	for _, p := range pairs {
		if p[0] == "arrows" {
			x += k.ArrowCap(x, y, kit.ArrowLeft) + 4
			x += k.ArrowCap(x, y, kit.ArrowRight) + 8
		} else {
			x += k.KeyCap(x, y, p[0]) + 8
		}
		k.Label(x, y+4, p[1], kit.Small, kit.Plain, kit.TextDim)
		x += k.Measure(p[1], kit.Small, kit.Plain) + 24
	}
}

// The screens of today are drawn on a canvas of this size, in the content
// area, until each gets its new look.
const canvasW, canvasH = winW, winH

// canvasAt gives where the canvas is, in design units.
func (u *ui) canvasAt() (x, y float32) {
	return sideWidth(u.kit.W()) + pageLeft, pageTop
}

// onCanvas draws the screens of today on the canvas: the camera and the
// pointer are moved and scaled to it, and put back after.
func (u *ui) onCanvas(draw func()) {
	sc := u.kit.Scale()
	x, y := u.canvasAt()
	u.kit.Box(kit.Rect{X: x, Y: y, W: canvasW, H: canvasH}, kit.Panel, kit.Border, kit.BorderWidth)
	rl.SetMouseOffset(-int(x*sc), -int(y*sc))
	rl.SetMouseScale(1/sc, 1/sc)
	rl.BeginMode2D(rl.Camera2D{Offset: rl.NewVector2(x*sc, y*sc), Zoom: sc})
	draw()
	rl.EndMode2D()
	rl.SetMouseOffset(0, 0)
	rl.SetMouseScale(1, 1)
}

// snapSize reads a window size such as 1024x600, for a picture.
func snapSize(s string) (w, h int, ok bool) {
	if _, err := fmt.Sscanf(s, "%dx%d", &w, &h); err != nil || w < kit.MinWidth || h < kit.MinHeight {
		return 0, 0, false
	}
	return w, h, true
}
