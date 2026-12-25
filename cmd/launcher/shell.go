package main

import (
	"fmt"
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

// The shell of the launcher: the campfire art, the sidebar with the spots
// and the player, and the key hints (issues #92 and #540; see "The
// launcher" in docs/ui.md).

// slate is the launcher's look: every colour of a screen is one of its.
var slate = &kit.Slate

// spot is one of the sidebar's places.
type spot int

const (
	spotHome spot = iota
	spotWorlds
	spotFriends
	spotNews
	spotSettings
	spots
)

var (
	spotNames = [spots]string{"Home", "Worlds", "Friends", "What's New", "Settings"}
	spotIcons = [spots]kit.Icon{kit.IconHome, kit.IconBlock, kit.IconFriends, kit.IconBell, kit.IconGear}
)

// spotOf gives the spot a screen belongs to.
func spotOf(at screen) spot {
	switch at {
	case atWorlds, atWorldName, atBackups:
		return spotWorlds
	case atJoin, atHost, atHosting:
		return spotFriends
	case atNews:
		return spotNews
	case atFiles:
		return spotSettings
	}
	return spotHome
}

// goTo opens a spot, as its BACK would: a question that was asked is
// put away, and a running server is shown where friends are.
func (u *ui) goTo(p spot) {
	u.dismissQuestions()
	switch p {
	case spotHome:
		u.show(atHome)
	case spotWorlds:
		u.show(atWorlds)
	case spotFriends:
		if u.hosting() {
			u.show(atHosting)
		} else {
			u.show(atJoin)
		}
	case spotNews:
		u.openNews()
	case spotSettings:
		u.openSettings(tabPlayer) // what a child changes comes first
	}
}

// hosting says whether this launcher runs a server for others to join. The
// server of a game played alone is not one: only this computer reaches it.
func (u *ui) hosting() bool { return u.srv != nil && !u.solo }

func (u *ui) dismissQuestions() {
	u.say("", false)
	u.removing, u.restoring, u.ff.stopAsk = false, "", false
	u.ff.grown, u.drawer = false, false
	u.closeMove()
}

// escape does what Esc does: it puts a question away, or goes Home, or
// on Home ends the launcher. It does not end it while the game or a
// server runs: closing the window does that, and saves the world.
func (u *ui) escape() {
	switch {
	case u.at == atWorldName:
		u.leaveWorldName()
	case u.at == atName && u.firstRun:
		u.quit = true // nothing runs before there is a name
	case u.ff.stopAsk:
		u.ff.stopAsk = false
	case u.ff.grown && (u.at == atJoin || u.at == atHost):
		u.closeGrown()
	case u.removing:
		u.removing = false
	case u.drawer && u.at == atWorlds:
		u.closeDrawer()
	case u.restoring != "":
		u.restoring = ""
	case u.moving:
		u.closeMove()
		u.say("", false)
	case u.at != atHome:
		u.goTo(spotHome)
	case u.game == nil && u.srv == nil:
		u.quit = true
	}
}

// The sizes of the shell, in design units, from the approved mock-up.
const (
	sideWide    = 272  // the sidebar
	sideNarrow  = 224  // the sidebar of a small window
	narrowBelow = 1100 // a window narrower than this has the small sidebar
	lowBelow    = 680  // a window lower than this has closer rows
	itemH       = 54
	pageTop     = 36  // from the top of the window to a page's title
	bodyTop     = 128 // and to what is under it
	pageFoot    = 52  // room under a page, for the key hints
	contentMax  = 1100
)

// sideWidth gives the sidebar's width for a window this wide.
func sideWidth(w float32) float32 {
	if w < narrowBelow {
		return sideNarrow
	}
	return sideWide
}

// content gives the content area: its left and its width.
func (u *ui) content() (x, w float32) { return contentOf(u.kit.W()) }

func contentOf(window float32) (x, w float32) {
	side, margin := sideWidth(window), float32(44)
	if side == sideNarrow {
		margin = 28
	}
	x, w = side+margin, window-side-2*margin
	if w > contentMax {
		x += (w - contentMax) / 2
		w = contentMax
	}
	return x, w
}

// versionLine gives the version status: its words, their colour, and
// whether the button over the player tries again, or updates.
func versionLine(s status, nothingRuns bool) (words string, ink color.RGBA, retry bool) {
	switch {
	case s.stage == checking || s.stage == restarting:
		return "Checking…", slate.Dim, false
	case s.stage == downloading:
		if s.of > 0 {
			return fmt.Sprintf("Getting v%s · %d%%", s.version, s.done*100/s.of), slate.Gold, false
		}
		return "Getting v" + s.version, slate.Gold, false
	case s.newer != "":
		return "v" + s.newer + " is out", slate.Gold, nothingRuns
	case s.stage == failed || s.rejected != "" || s.behind == updateFailed:
		return updateFailed, kit.Danger, nothingRuns
	case s.behind != "":
		return "v" + s.version + " · " + s.behind, slate.Dim, false
	}
	return "v" + s.version + " · Ready", slate.Dim, false
}

// backdrop draws the campfire art to cover the window beside the sidebar.
// It is clear on Home and on the first start, and dim behind the pages.
func (u *ui) backdrop() {
	sc := u.kit.Scale()
	sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
	left := sideWidth(u.kit.W()) * sc
	first := u.firstRun && u.at == atName
	if first {
		left = nameCardW * sc
	}
	if t := u.art["hero"]; t.ID != 0 {
		src := kit.Cover(float32(t.Width), float32(t.Height), sw-left, sh)
		src.Y = 0 // the people are in the upper half: what is cut is the foot
		rl.DrawTexturePro(t, rl.NewRectangle(src.X, src.Y, src.W, src.H), rl.NewRectangle(left, 0, sw-left, sh), rl.Vector2{}, 0, rl.White)
	}
	if u.at != atHome && !first {
		dim := slate.Ground
		dim.A = 0xB8 // 72%
		rl.DrawRectangle(0, 0, int32(sw), int32(sh), dim)
	}
}

// sidebar draws the name of the game, the spots and the player.
func (u *ui) sidebar(s status, nothingRuns bool) {
	k := u.kit
	sc := k.Scale()
	w := sideWidth(k.W())
	body := slate.Ground
	body.A = 0xFA
	rl.DrawRectangleRec(rl.NewRectangle(0, 0, w*sc, k.H()*sc), body)
	rl.DrawRectangleRec(rl.NewRectangle(w*sc-1, 0, 1, k.H()*sc), slate.Edge)

	// The name of the game: the one word in the title face.
	size := kit.Title
	for k.Measure("EMBERKEEP", size, kit.Display) > w-56 {
		size--
	}
	k.Label((w-k.Measure("EMBERKEEP", size, kit.Display))/2, 40, "EMBERKEEP", size, kit.Display, slate.Gold)

	gap, top := float32(12), float32(112)
	if k.H() < lowBelow {
		gap, top = 6, 96
	}
	at := spotOf(u.at)
	for p := spot(0); p < spots; p++ {
		r := kit.Rect{X: 18, Y: top + float32(p)*(itemH+gap), W: w - 36, H: itemH}
		used, over, ringed := k.Part(r, true)
		ink, icon := slate.Dim, slate.Dim
		switch {
		case p == at:
			k.Box(r, slate.Active, slate.Edge, kit.BorderWidth)
			ink, icon = slate.Text, slate.Gold
		case over:
			k.Box(r, slate.Hover, slate.Hover, 0)
			ink = slate.Text
		}
		k.Icon(r.X+18, r.Y+(r.H-26)/2, 26, spotIcons[p], icon)
		k.Label(r.X+62, r.Y+(r.H-float32(kit.Heading))/2, spotNames[p], kit.Heading, kit.Plain, ink)
		if p == spotNews && u.newsUnseen() {
			rl.DrawCircleV(rl.NewVector2((r.X+r.W-22)*sc, (r.Y+r.H/2)*sc), 4*sc, slate.Gold)
		}
		if ringed {
			k.Ring(r)
		}
		if used && p != at {
			u.goTo(p)
		}
	}
	u.playerChip(s, nothingRuns, w)
}

// splitLong puts a space in each word wider than a line, where the line is
// full: a name of 24 wide letters then stays inside its card.
func splitLong(text string, width float32, measure func(string) float32) string {
	words := strings.Split(text, " ")
	for i, word := range words {
		if measure(word) <= width {
			continue
		}
		var out, line []rune
		for _, r := range word {
			if len(line) > 0 && measure(string(line)+string(r)) > width {
				out, line = append(append(out, line...), ' '), nil
			}
			line = append(line, r)
		}
		words[i] = string(append(out, line...))
	}
	return strings.Join(words, " ")
}

// lines draws wrapped text that has a name somebody typed in it.
func (u *ui) lines(x, y, w float32, text string, size kit.Size, face kit.Face, ink color.RGBA) float32 {
	text = splitLong(text, w, func(s string) float32 { return u.kit.Measure(s, size, face) })
	return u.kit.Lines(x, y, w, text, size, face, ink)
}

// keyHints gives the keys of the screen and what each does now, which is
// what an open question or the screen Esc goes back to makes of it. Home
// has none: its buttons say it all.
func (u *ui) keyHints() [][2]string {
	switch u.at {
	case atHome:
		return nil
	case atName:
		if u.firstRun {
			return [][2]string{{"Enter", "Start"}, {"Esc", "Quit"}}
		}
		return [][2]string{{"Enter", "Save"}, {"Esc", "Home"}}
	case atJoin, atHost:
		pairs := [][2]string{{"Enter", "Join"}, {"Tab", "Move"}, {"Esc", "Home"}}
		if u.ff.grown {
			pairs[2][1] = "Back"
		}
		if u.solo || (!u.ff.grown && len(u.recent) == 0 && len(u.found) == 0) {
			pairs = pairs[1:]
		}
		return pairs
	case atHosting:
		if u.ff.stopAsk {
			return [][2]string{{"Enter", "Stay"}, {"Tab", "Move"}, {"Esc", "Stay"}}
		}
		return [][2]string{{"Enter", "Play"}, {"Tab", "Move"}, {"Esc", "Home"}}
	case atWorlds:
		if u.drawer {
			return nil // the drawer covers them
		}
		enter := "Play"
		if label, _ := u.playLabel(u.f.status()); label == updateLabel {
			enter = "Update"
		}
		return [][2]string{{"Enter", enter}, {"arrows", "Choose"}, {"Esc", "Home"}}
	case atWorldName:
		if u.firstFromHome {
			return [][2]string{{"Enter", "OK"}, {"Esc", "Home"}}
		}
		return [][2]string{{"Enter", "OK"}, {"Esc", "Worlds"}}
	case atBackups:
		if u.restoring != "" {
			return [][2]string{{"Enter", "No"}, {"Tab", "Move"}, {"Esc", "No"}}
		}
	case atFiles:
		if u.moving {
			return [][2]string{{"Tab", "Move"}, {"Esc", "Back"}}
		}
	}
	return [][2]string{{"Tab", "Move"}, {"Esc", "Home"}}
}

// hints draws them at the bottom right.
func (u *ui) hints() {
	k := u.kit
	pairs := u.keyHints()
	if len(pairs) == 0 {
		return
	}
	// "arrows" is the Left and Right arrow caps: the faces have no arrows.
	capWidth := func(key string) float32 {
		if key == "arrows" {
			return 2*k.KeyCapWidth("W") + 4
		}
		return k.KeyCapWidth(key)
	}
	wide := float32(-24)
	for _, p := range pairs {
		wide += capWidth(p[0]) + 8 + k.Measure(p[1], kit.Small, kit.Plain) + 24
	}
	_, cw := u.content()
	cx, _ := u.content()
	x, y := cx+cw-wide, k.H()-38
	for _, p := range pairs {
		if p[0] == "arrows" {
			x += k.ArrowCap(x, y, kit.ArrowLeft) + 4
			x += k.ArrowCap(x, y, kit.ArrowRight) + 8
		} else {
			x += k.KeyCap(x, y, p[0]) + 8
		}
		k.Label(x, y+4, p[1], kit.Small, kit.Plain, slate.Dim)
		x += k.Measure(p[1], kit.Small, kit.Plain) + 24
	}
}

// The parts the screens share.

// pageHead draws a page's title and the line under it: the line, or what
// last happened.
func (u *ui) pageHead(x, w float32, title, line string) {
	k := u.kit
	k.Label(x, pageTop, title, kit.Harm, kit.Strong, slate.Text)
	ink := slate.Dim
	if u.msg != "" {
		line, ink = u.msg, slate.Text
		if u.msgBad {
			ink = kit.Danger
		}
	}
	u.lines(x, pageTop+46, w, line, kit.Body, kit.Plain, ink)
}

// caps draws a small gold heading in wide capitals.
func (u *ui) caps(x, y float32, text string) {
	u.kit.LabelSpaced(x, y, text, kit.Small, kit.Strong, 1.5, slate.Gold)
}

// bigButton draws a screen's large button, its words as large as fit.
func (u *ui) bigButton(r kit.Rect, label string, kind kit.Kind, can bool) bool {
	k := u.kit
	size := kit.Dialog
	for size > kit.Body && k.Measure(label, size, kit.Strong) > r.W-32 {
		size -= 2
	}
	return k.ButtonArt(r, label, size, kind, can, 0, nil)
}

// link draws a quiet link, and reports whether it was used.
func (u *ui) link(x, y float32, text string) bool {
	k := u.kit
	r := kit.Rect{X: x - 6, Y: y - 6, W: k.Measure(text, kit.Body, kit.Plain) + 12, H: 30}
	used, over, ringed := k.Part(r, true)
	ink := slate.Dim
	if over {
		ink = slate.Gold
	}
	k.Label(x, y, text, kit.Body, kit.Plain, ink)
	if ringed {
		k.Ring(r)
	}
	return used
}

// tabs draws a page's tabs, and gives the one that is open now.
func (u *ui) tabs(x, y float32, names []string, open int) int {
	k := u.kit
	for i, name := range names {
		r := kit.Rect{X: x, Y: y, W: k.Measure(name, kit.Heading, kit.Strong) + 40, H: kit.MinTarget}
		used, over, ringed := k.Part(r, true)
		body, edge, ink := slate.Panel, slate.Edge, slate.Dim
		switch {
		case i == open:
			body, edge, ink = slate.Active, slate.Gold, slate.Text
		case over:
			body, ink = slate.Hover, slate.Text
		}
		k.Box(r, body, edge, kit.BorderWidth)
		k.LabelIn(r, name, kit.Heading, kit.Strong, ink)
		if ringed {
			k.Ring(r)
		}
		if used {
			open = i
		}
		x += r.W + 10
	}
	return open
}

// tabsWidth gives how wide a page's tabs are together.
func (u *ui) tabsWidth(names []string) float32 {
	w := float32(-10)
	for _, name := range names {
		w += u.kit.Measure(name, kit.Heading, kit.Strong) + 40 + 10
	}
	return w
}

// snapSize reads a window size such as 1024x600, for a picture.
func snapSize(s string) (w, h int, ok bool) {
	if _, err := fmt.Sscanf(s, "%dx%d", &w, &h); err != nil || w < kit.MinWidth || h < kit.MinHeight {
		return 0, 0, false
	}
	return w, h, true
}

// playerChip draws the player at the foot of the sidebar: the picture, the
// name, and the version under it. A press opens the name card. An update
// that failed has Try again over the chip, and a version that is out Update.
func (u *ui) playerChip(s status, nothingRuns bool, w float32) {
	k := u.kit
	words, ink, retry := versionLine(s, nothingRuns)
	k.Rule(24, k.H()-112, w-48)
	r := kit.Rect{X: 14, Y: k.H() - 98, W: w - 28, H: 80}
	used, over, ringed := k.Part(r, true)
	if over {
		k.Box(r, slate.Hover, slate.Hover, 0)
	}
	const face = 56
	name, _ := u.player()
	u.avatarIn(kit.Rect{X: r.X + 10, Y: r.Y + (r.H-face)/2, W: face, H: face}, u.avatar, name)
	x := r.X + 10 + face + 12
	room := r.X + r.W - 6 - x
	k.Label(x, r.Y+18, u.clip(name, room, kit.Heading, kit.Strong), kit.Heading, kit.Strong, slate.Text)
	size := kit.PillText
	if k.Measure(words, size, kit.Plain) > room {
		size = kit.Small
	}
	k.Label(x, r.Y+45, u.clip(words, room, size, kit.Plain), size, kit.Plain, ink)
	if s.stage == downloading && s.of > 0 {
		k.Bar(kit.Rect{X: x, Y: r.Y + 66, W: room, H: 5}, float32(s.done)/float32(s.of), slate.Gold)
	}
	if ringed {
		k.Ring(r)
	}
	if used && u.at != atName {
		u.openName()
	}
	label := "Try again"
	if s.newer != "" {
		label = "Update"
	}
	if retry && k.Button(kit.Rect{X: 18, Y: k.H() - 112 - 12 - 44, W: w - 36, H: 44}, label, kit.Quiet, true) {
		u.tryUpdate(s)
	}
}

// tryUpdate gets the version that is out, or looks for the newest version
// again after an update failed.
func (u *ui) tryUpdate(s status) {
	switch {
	case s.newer != "":
		u.update()
	case s.rejected != "":
		u.tryAgain()
	default:
		u.say("", false) // a look under way is not answered any more
		u.f.again()
	}
}
