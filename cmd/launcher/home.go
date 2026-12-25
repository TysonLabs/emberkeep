package main

import (
	"io/fs"
	"path/filepath"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Home and the name card, in the new look (issue #92 phase 2; see "Home"
// in docs/ui.md).

// The sizes of Home, in design units, from the design.
const (
	contentMax    = 1100 // content is centred past this width
	rightWide     = 408  // the right column
	rightNarrow   = 360  // the right column when the content is narrower than narrowBelow
	narrowBelow   = 940
	columnGap     = 24
	compactBelow  = 680 // a window lower than this has the compact Home
	cardTop       = 176
	cardTopTight  = 128
	playH         = 72
	recentW       = 264
	recentH       = 56
	recentOnHome  = 2
	nameCardW     = 480
	nameCardH     = 300
	pictureBottom = 216 // a continue card's picture ends this far above its bottom
)

// content gives the content area: its left and its width.
func (u *ui) content() (x, w float32) {
	k := u.kit
	x = sideWidth(k.W()) + pageLeft
	w = k.W() - x - 24
	if w > contentMax {
		x += (w - contentMax) / 2
		w = contentMax
	}
	return x, w
}

// homeCard gives the height of the continue card: it grows with the
// window from 300 to 480 (from 240 when compact).
func homeCard(h float32, compact bool) float32 {
	top, low := float32(cardTop), float32(300)
	if compact {
		top, low = cardTopTight, 240
	}
	return min(max(h-top-160, low), 480)
}

// The heights of the friends card: with HOST and JOIN one above the other,
// or side by side.
const (
	friendsTall  = 164
	friendsShort = 100
)

// homeRight gives the heights of Home's right column, beside a continue
// card ch tall: the friends card, and the WHAT'S NEW card above it (0 when
// it is not shown). WHAT'S NEW takes what the friends card leaves; the
// friends card is the short one when the compact Home asks for it, or when
// WHAT'S NEW would not fit beside the tall one. WHAT'S NEW is hidden when
// it does not fit even then.
func homeRight(ch float32, compact, news bool) (friends, whatsNew float32) {
	friends = friendsTall
	if compact {
		friends = friendsShort
	}
	if !news || ch-newsCardGap-friendsShort < newsCardNeed {
		return friends, 0
	}
	if ch-newsCardGap-friends < newsCardNeed {
		friends = friendsShort
	}
	return friends, ch - newsCardGap - friends
}

// playLabel gives PLAY's words, and whether it can be pressed.
func (u *ui) playLabel(s status) (string, bool) {
	_, named := u.player()
	switch {
	case u.game != nil:
		return "PLAYING…", false
	case u.waiting:
		return "OPENING YOUR WORLD…", false
	case s.stage == downloading || s.stage == restarting:
		return "GETTING THE UPDATE…", false
	case s.stage == checking:
		return "LOOKING FOR UPDATES…", false
	case (s.stage == ready || s.stage == failed) && s.newer != "" && !u.busy():
		return "UPDATE", named
	}
	return "PLAY", s.stage == ready && named
}

// lastPlayed gives when a world's saves were last written, or the zero
// time if it has none.
func lastPlayed(dir, id string) time.Time {
	var last time.Time
	root := worldDir(worldHome(dir, id))
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.ModTime().After(last) {
			last = info.ModTime()
		}
		return nil
	})
	return last
}

// playedWords says when a world was last played, in a few words.
func playedWords(at, now time.Time) string {
	if at.IsZero() {
		return "Not played yet"
	}
	day := ago(at.Unix(), now)
	if day == "today" || day == "yesterday" {
		return "Last played " + day + ", " + at.In(now.Location()).Format("3:04 PM")
	}
	return "Last played " + day
}

// drawHome draws Home: the greeting, the chosen world with PLAY, playing
// with friends, and the friends joined before.
func (u *ui) drawHome(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	compact := k.H() < compactBelow
	name, _ := u.player()
	k.Label(x, 40, "Welcome back, "+name, kit.Harm, kit.Display, kit.Text)
	top := float32(cardTop)
	if compact {
		top = cardTopTight
	}
	// The line under the greeting: what last happened, or what is wrong.
	line, ink := "Your world is waiting by the hearth.", kit.TextDim
	switch {
	case u.msg != "":
		line = u.msg
		if u.msgBad {
			ink = kit.Danger
		}
	case s.stage == failed || s.rejected != "" || s.behind != "":
		line = s.note
	}
	if u.msg == "" && s.newer != "" {
		line = u.outNow(s.newer)
	}
	if !compact || u.msg != "" || line != "Your world is waiting by the hearth." {
		k.Lines(x, 88, w, line, kit.Body, kit.Plain, ink)
	}

	rw := float32(rightWide)
	if w < narrowBelow {
		rw = rightNarrow
	}
	lw := w - rw - columnGap
	ch := homeCard(k.H(), compact)
	card := kit.Rect{X: x, Y: top, W: lw, H: ch}
	k.Box(card, kit.Panel, kit.Border, kit.BorderWidth)
	pic := kit.Rect{X: card.X + 1, Y: card.Y + 1, W: card.W - 2, H: ch - pictureBottom}
	u.picture(pic, u.world)
	y := pic.Y + pic.H + 20
	k.Label(card.X+24, y, "CONTINUE", kit.Small, kit.Strong, kit.Gold)
	tag := "YOUR WORLD"
	k.Tag(card.X+card.W-24-k.Measure(tag, kit.Small, kit.Strong)-4*kit.Grid, y-4, tag, kit.PanelActive, kit.Gold)
	k.Label(card.X+24, y+20, u.named(u.world), kit.Title, kit.Display, kit.Text)
	k.Label(card.X+24, y+62, playedWords(lastPlayed(u.dir, u.world), time.Now()), kit.Body, kit.Plain, kit.TextDim)
	play := kit.Rect{X: card.X + 24, Y: card.Y + ch - 24 - playH, W: card.W - 48, H: playH}
	label, can := u.playLabel(s)
	if k.BigButton(play, label, kit.IconPlay, can) || (enter && can && !k.Keys()) {
		u.alone()
	}
	if s.stage == downloading && s.of > 0 {
		k.Bar(kit.Rect{X: play.X, Y: play.Y + playH + 8, W: play.W, H: 6}, float32(s.done)/float32(s.of), kit.Gold)
	}

	// What's new, above playing with friends, as tall as the continue card
	// leaves; the friends card is the short one when it would not fit.
	rx := x + lw + columnGap
	fh, nh := homeRight(ch, compact, len(u.notes) > 0)
	fy := top
	if nh > 0 {
		u.newsCard(kit.Rect{X: rx, Y: top, W: rw, H: nh})
		fy += nh + newsCardGap
	}

	// Playing with friends.
	free := s.stage == ready && u.game == nil && !u.waiting
	_, named := u.player()
	friends := kit.Rect{X: rx, Y: fy, W: rw, H: fh}
	k.Box(friends, kit.Panel, kit.Border, kit.BorderWidth)
	k.Label(rx+24, fy+20, "PLAY WITH FRIENDS", kit.Small, kit.Strong, kit.Gold)
	host := kit.Rect{X: rx + 24, Y: fy + 48, W: rw - 48, H: kit.ButtonHeight}
	join := kit.Rect{X: rx + 24, Y: fy + 104, W: rw - 48, H: kit.ButtonHeight}
	if fh < friendsTall {
		half := (rw - 48 - 12) / 2
		host = kit.Rect{X: rx + 24, Y: fy + 40, W: half, H: kit.ButtonHeight}
		join = kit.Rect{X: rx + 24 + half + 12, Y: fy + 40, W: half, H: kit.ButtonHeight}
	}
	if k.Button(host, "HOST A GAME", kit.Quiet, free && named && s.server != "") {
		u.hostFromHome()
	}
	if k.Button(join, "JOIN A FRIEND", kit.Quiet, free && named) {
		u.say("", false)
		u.show(atJoin)
	}
	if s.stage == ready && s.server == "" {
		k.Lines(rx+24, friends.Y+fh+8, rw-48, "This version has no server program for this kind of computer.", kit.Small, kit.Plain, kit.TextDim)
	}

	// The friends joined before: one press joins.
	if len(u.recent) == 0 {
		return
	}
	ry := top + ch + 20
	k.Label(x, ry, "RECENT FRIENDS", kit.Small, kit.Strong, kit.Gold)
	now := time.Now()
	for i, r := range u.recent {
		box := kit.Rect{X: x + float32(i)*(recentW+16), Y: ry + 24, W: recentW, H: recentH}
		if i == recentOnHome || box.X+box.W > x+w {
			break
		}
		used, over := k.Pressed(box, free && named)
		edge := kit.Border
		if over {
			edge = kit.Gold
		}
		k.Box(box, kit.Panel, edge, kit.BorderWidth)
		k.Icon(box.X+12, box.Y+12, 32, kit.IconFriends, kit.Gold)
		addr := r.Addr
		for k.Measure(addr, kit.Body, kit.Strong) > recentW-72 && len(addr) > 1 {
			addr = addr[:len(addr)-1]
		}
		k.Label(box.X+56, box.Y+8, addr, kit.Body, kit.Strong, kit.Text)
		k.Label(box.X+56, box.Y+30, "Last joined "+ago(r.At, now), kit.Small, kit.Plain, kit.TextDim)
		if used {
			u.joinRecent(r.Addr)
		}
	}
}

// hostFromHome opens an existing hosted game, or starts one without a
// password. Friends is where a password is deliberately chosen first.
func (u *ui) hostFromHome() {
	u.say("", false)
	if u.srv != nil {
		u.show(atHosting)
		return
	}
	u.host("")
}

// picture draws a world's picture, drawn from its seed (see pictures.go).
// Until there is one, the middle band of the dusk backdrop stands in for
// it.
func (u *ui) picture(r kit.Rect, id string) {
	sc := u.kit.Scale()
	dst := rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc)
	if t := u.pics.texture(u.dir, id, worldHome(u.dir, id)); t.ID != 0 {
		// The middle of the picture, cut to the box's shape.
		tw, th := float32(t.Width), float32(t.Height)
		sw, sh := tw, tw*r.H/r.W
		if sh > th {
			sw, sh = th*r.W/r.H, th
		}
		rl.DrawTexturePro(t, rl.NewRectangle((tw-sw)/2, (th-sh)/2, sw, sh), dst, rl.Vector2{}, 0, rl.White)
		return
	}
	if u.back.ID == 0 {
		u.kit.Box(r, kit.Well, kit.Well, 0)
		return
	}
	tw, th := float32(u.back.Width), float32(u.back.Height)
	// The middle band of the art, as wide as the box allows.
	sh := tw * r.H / r.W
	src := rl.NewRectangle(0, (th-sh)*0.6, tw, sh)
	rl.DrawTexturePro(u.back, src, dst, rl.Vector2{}, 0, rl.White)
}

// joinRecent joins a server joined before, at once.
func (u *ui) joinRecent(addr string) {
	u.selectRecent(addr)
	u.join()
}

// openName opens the name card: on the first start, or to change the
// name.
func (u *ui) openName() {
	u.say("", false)
	u.removing, u.restoring = false, ""
	u.nameCard = kit.Field{Label: "Your name", Text: u.name.text, Max: nameMax}
	if u.firstRun {
		u.nameCard.Text = ""
	}
	u.nameCard.Focus()
	u.show(atName)
	u.nameOpened = true
}

// nameOK says whether a name can be taken.
func nameOK(text string) bool {
	_, ok := server.CleanName(text)
	return ok
}

// takeName keeps the name on the card, and goes Home.
func (u *ui) takeName() {
	name, ok := server.CleanName(u.nameCard.Text)
	if !ok {
		return
	}
	old := u.name.text
	u.name.text = name
	if !u.remember() {
		u.name.text = old
		u.say("Your name could not be saved. Try again.", true)
		return
	}
	u.firstRun = false
	u.show(atHome)
}

// nameAction carries out a name-card button. The card can be opened by
// Enter on the player chip while that same Enter is still live. Its first
// draw only clears that opening press; a later Enter may save the name.
func (u *ui) nameAction(cancel, save bool) {
	if u.nameOpened {
		u.nameOpened = false
		return
	}
	if cancel {
		u.show(atHome)
		return
	}
	if save {
		u.takeName()
	}
}

// drawName draws the name card: "Welcome, adventurer!" on the first
// start, in the middle of the window; "Your name" when it is changed.
func (u *ui) drawName(enter bool) {
	k := u.kit
	opened := u.nameOpened
	x, w := u.content()
	if u.firstRun {
		x, w = 0, k.W()
		title := "EMBERKEEP"
		tw := k.Measure(title, kit.Harm, kit.Display) + 40
		k.Icon((w-tw)/2, 100, 30, kit.IconFlame, kit.Gold)
		k.Label((w-tw)/2+40, 98, title, kit.Harm, kit.Display, kit.Gold)
	}
	card := kit.Rect{X: x + (w-nameCardW)/2, Y: max(170, (k.H()-nameCardH)/2), W: nameCardW, H: nameCardH}
	k.Box(card, kit.Panel, kit.Border, kit.BorderWidth)
	title, ask, button := "Welcome, adventurer!", "What should we call you?", "START"
	if !u.firstRun {
		title, ask, button = "Your name", "Your friends see it over your head.", "SAVE"
	}
	k.Label(card.X+32, card.Y+28, title, kit.Title, kit.Display, kit.Gold)
	k.Label(card.X+32, card.Y+72, ask, kit.Body, kit.Plain, kit.TextDim)
	field := kit.Rect{X: card.X + 32, Y: card.Y + 124, W: card.W - 64, H: kit.FieldHeight}
	entered := k.Field(field, &u.nameCard)
	ok := nameOK(u.nameCard.Text)
	help, ink := "1 to 24 letters, digits, spaces, - or _", kit.TextDim
	if u.msgBad && u.msg != "" {
		help, ink = u.msg, kit.Danger
	} else if !ok && u.nameCard.Text != "" {
		ink = kit.Danger
	}
	k.Label(field.X, field.Y+field.H+8, help, kit.Small, kit.Plain, ink)
	bw := card.W - 64
	cancel := false
	if !u.firstRun {
		bw = (card.W - 64 - 12) / 2
		cancel = k.Button(kit.Rect{X: card.X + 32 + bw + 12, Y: card.Y + card.H - 32 - kit.ButtonHeight, W: bw, H: kit.ButtonHeight}, "CANCEL", kit.Quiet, true)
	}
	start := kit.Rect{X: card.X + 32, Y: card.Y + card.H - 32 - kit.ButtonHeight, W: bw, H: kit.ButtonHeight}
	save := k.Button(start, button, kit.Primary, ok) || (ok && (entered || (enter && !k.Keys())))
	u.nameAction(cancel, save)
	if opened {
		// A pointer release on the player chip also reaches Field during this
		// first draw. Keep the field ready to type in as openName intended.
		u.nameCard.Focus()
	}
}

// startUp opens the first screen: the name card if no name was ever kept.
func (u *ui) startUp() {
	if u.firstRun {
		u.openName()
		// startUp runs before input is read, so there is no opening key press
		// to discard on the first frame.
		u.nameOpened = false
	}
}

// homeHints gives the key hints of the new screens.
func (u *ui) homeHints() [][2]string {
	switch {
	case u.at == atName && u.firstRun:
		return [][2]string{{"Enter", "Start"}, {"Esc", "Quit"}}
	case u.at == atName:
		return [][2]string{{"Enter", "Save"}, {"Esc", "Home"}}
	}
	enter := "Play"
	if label, _ := u.playLabel(u.f.status()); label == "UPDATE" {
		enter = "Update"
	}
	return [][2]string{{"Enter", enter}, {"Tab", "Move"}, {"Esc", "Quit"}}
}
