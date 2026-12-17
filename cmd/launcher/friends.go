package main

import (
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/client"
)

// Friends and hosting, in the new look (issue #92 phase 3; see "Friends
// and hosting" in docs/ui.md). The join and host screens of before are
// both the Friends screen now.

// The sizes of Friends and hosting, in design units, from the design.
const (
	friendsTop   = 132
	friendsCardH = 220
	friendRowH   = 64
	friendRowGap = 12
	hostShare    = 0.44 // of the content's width, for the host card
)

// friendFields are the kit fields of Friends. What is typed is kept in
// the fields of before, so joining, hosting and the settings read it
// where they always have.
type friendFields struct {
	addr, joinPass, hostPass   kit.Field
	joinPassOpen, hostPassOpen bool // the password fields are shown
	stopAsk                    bool // STOP HOSTING asked: the question is shown
}

// syncIn and syncOut copy what is typed between the kit fields and the
// fields of before.
func (u *ui) syncIn() {
	ff := &u.ff
	ff.addr.Label, ff.addr.Max, ff.addr.Text = "Friend's address", addrMax, u.addr.text
	ff.joinPass.Label, ff.joinPass.Max, ff.joinPass.Secret, ff.joinPass.Text = "Password", passMax, true, u.joinPass.text
	ff.hostPass.Label, ff.hostPass.Max, ff.hostPass.Secret, ff.hostPass.Text = "A password for your game (may be empty)", passMax, true, u.hostPass.text
}

func (u *ui) syncOut() {
	u.addr.text, u.joinPass.text, u.hostPass.text = u.ff.addr.Text, u.ff.joinPass.Text, u.ff.hostPass.Text
}

// pageHead draws a page's title and the line under it: the line, or what
// last happened.
func (u *ui) pageHead(x, w float32, title, line string) {
	k := u.kit
	k.Label(x, 40, title, kit.Title, kit.Display, kit.Text)
	ink := kit.TextDim
	if u.msg != "" {
		line = u.msg
		if u.msgBad {
			ink = kit.Danger
		}
	}
	k.Lines(x, 84, w, line, kit.Body, kit.Plain, ink)
}

// more draws a quiet link such as "Password, if your friend set one ›",
// and reports whether it was pressed.
func (u *ui) more(x, y float32, text string) bool {
	k := u.kit
	r := kit.Rect{X: x, Y: y - 4, W: k.Measure(text, kit.Small, kit.Plain) + 8, H: 24}
	used, over := k.Pressed(r, true)
	ink := kit.TextDim
	if over {
		ink = kit.Gold
	}
	k.Label(x, y, text, kit.Small, kit.Plain, ink)
	return used
}

// canJoin says whether the typed address can be joined now.
func (u *ui) canJoin(s status) bool {
	_, named := u.player()
	_, err := client.Address(u.addr.text)
	return s.stage == ready && u.game == nil && !u.waiting && named && err == nil
}

// hostControls lays out the password field and button without letting their
// pointer targets overlap. A release in an overlap would focus the field and
// press the button in the same frame.
func hostControls(card kit.Rect) (password, button kit.Rect) {
	password = kit.Rect{X: card.X + 24, Y: card.Y + 106, W: card.W - 48, H: kit.FieldHeight}
	button = kit.Rect{X: card.X + 24, Y: card.Y + card.H - 18 - kit.ButtonHeight, W: card.W - 48, H: kit.ButtonHeight}
	return password, button
}

// drawFriends draws Friends: host a game, join a friend, and the friends
// joined before.
func (u *ui) drawFriends(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	u.syncIn()
	defer u.syncOut()
	ff := &u.ff
	u.pageHead(x, w, "Play with friends", "Host a game on this computer, or join a friend who is hosting.")
	free := s.stage == ready && u.game == nil && !u.waiting
	_, named := u.player()

	// Host a game.
	hw := (w - 24) * hostShare
	hostCard := kit.Rect{X: x, Y: friendsTop, W: hw, H: friendsCardH}
	k.Box(hostCard, kit.Panel, kit.Border, kit.BorderWidth)
	k.Icon(hostCard.X+24, hostCard.Y+24, 30, kit.IconHome, kit.Gold)
	k.Label(hostCard.X+66, hostCard.Y+24, "Host a game", kit.Dialog, kit.Display, kit.Text)
	say := "Your friends join the chosen world, " + u.named(u.world) + ". Keep this computer on while they play."
	if s.stage == ready && s.server == "" {
		say = "This version has no server program for this kind of computer."
	}
	hostCan := s.stage == ready && s.server != "" && u.srv == nil && free && named
	hostPassword, hostButton := hostControls(hostCard)
	hostEntered := false
	if ff.hostPassOpen || u.hostPass.text != "" {
		ff.hostPassOpen = true
		k.Lines(hostCard.X+24, hostCard.Y+68, hw-48, "Friends type this password to join.", kit.Small, kit.Plain, kit.TextDim)
		hostEntered = k.Field(hostPassword, &ff.hostPass)
	} else {
		k.Lines(hostCard.X+24, hostCard.Y+68, hw-48, say, kit.Body, kit.Plain, kit.TextDim)
		if s.server != "" && u.more(hostCard.X+24, hostCard.Y+124, "A password, if you want one ›") {
			ff.hostPassOpen = true
			ff.hostPass.Focus()
		}
	}
	if u.srv != nil {
		if k.Button(hostButton, "SHOW YOUR GAME", kit.Quiet, true) {
			u.say("", false)
			u.at = atHosting
		}
	} else if k.Button(hostButton, "HOST A GAME", kit.Quiet, hostCan) || (hostEntered && hostCan) {
		u.syncOut()
		u.host(u.hostPass.text)
		return
	}

	// Join a friend.
	jx := x + hw + 24
	jw := w - hw - 24
	joinCard := kit.Rect{X: jx, Y: friendsTop, W: jw, H: friendsCardH}
	k.Box(joinCard, kit.Panel, kit.Border, kit.BorderWidth)
	k.Icon(jx+24, joinCard.Y+24, 30, kit.IconFriends, kit.Gold)
	k.Label(jx+66, joinCard.Y+24, "Join a friend", kit.Dialog, kit.Display, kit.Text)
	k.Label(jx+24, joinCard.Y+68, "Type the address shown on your friend's screen.", kit.Body, kit.Plain, kit.TextDim)
	joinButton := kit.Rect{X: jx + jw - 24 - 160, Y: joinCard.Y + 112, W: 160, H: kit.ButtonHeight}
	addrField := kit.Rect{X: jx + 24, Y: joinCard.Y + 112, W: jw - 48 - 160 - 12, H: kit.FieldHeight}
	entered := k.Field(addrField, &ff.addr)
	u.addr.text = ff.addr.Text
	if ff.joinPassOpen || u.joinPass.text != "" {
		ff.joinPassOpen = true
		pw := kit.Rect{X: jx + 24, Y: joinCard.Y + 182, W: addrField.W, H: 32}
		entered = k.Field(pw, &ff.joinPass) || entered
	} else if u.more(jx+24, joinCard.Y+180, "Password, if your friend set one ›") {
		ff.joinPassOpen = true
		ff.joinPass.Focus()
	}
	u.joinPass.text = ff.joinPass.Text
	can := u.canJoin(s)
	if k.Button(joinButton, "JOIN", kit.Primary, can) || (entered && can) {
		u.syncOut()
		u.join()
		return
	}

	// The friends joined before: the newest takes Enter when no address
	// can be joined.
	if len(u.recent) == 0 {
		if enter && can && !k.Keys() {
			u.syncOut()
			u.join()
		}
		return
	}
	ry := float32(friendsTop + friendsCardH + 28)
	k.Label(x, ry, "FRIENDS YOU JOINED BEFORE", kit.Small, kit.Strong, kit.Gold)
	ry += 24
	now := time.Now()
	for i, r := range u.recent {
		row := kit.Rect{X: x, Y: ry + float32(i)*(friendRowH+friendRowGap), W: w, H: friendRowH}
		if row.Y+row.H > k.H()-64 {
			break
		}
		edge, width := kit.Border, float32(kit.BorderWidth)
		if i == 0 {
			edge, width = kit.Gold, kit.SelectWidth
		}
		k.Box(row, kit.Panel, edge, width)
		k.Icon(row.X+16, row.Y+16, 32, kit.IconFriends, kit.Gold)
		addr := r.Addr
		for k.Measure(addr, kit.Heading, kit.Strong) > w/2-80 && len(addr) > 1 {
			addr = addr[:len(addr)-1]
		}
		k.Label(row.X+64, row.Y+(friendRowH-float32(kit.Heading))/2, addr, kit.Heading, kit.Strong, kit.Text)
		when := "Last joined " + ago(r.At, now)
		k.Label(row.X+w-16-132-24-k.Measure(when, kit.Body, kit.Plain), row.Y+(friendRowH-float32(kit.Body))/2, when, kit.Body, kit.Plain, kit.TextDim)
		kind := kit.Quiet
		if i == 0 {
			kind = kit.Primary
		}
		rowCan := free && named
		b := kit.Rect{X: row.X + w - 16 - 132, Y: row.Y + 8, W: 132, H: kit.ButtonHeight}
		if k.Button(b, "JOIN", kind, rowCan) || (i == 0 && enter && !k.Keys() && !can && rowCan) {
			u.joinRecent(r.Addr)
			return
		}
	}
	if enter && can && !k.Keys() {
		u.syncOut()
		u.join()
		return
	}
	k.Label(x, k.H()-36, "Servers are listed by address, newest first. A password is never saved.", kit.Small, kit.Plain, kit.TextDim)
}

// drawHosting draws the game this launcher hosts: the address friends
// join at, the password, PLAY and STOP HOSTING.
func (u *ui) drawHosting(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	listening, addrs := false, []string(nil)
	if u.info != nil {
		listening, addrs = u.info.state()
	}
	world := u.named(u.world)
	if !listening {
		u.pageHead(x, w, "Starting your game…", "A new world takes a few seconds to make.")
	} else {
		u.pageHead(x, w, "Your game is open", "Friends on your network can join "+world+".")
	}
	card := kit.Rect{X: x, Y: friendsTop, W: w, H: 388}
	k.Box(card, kit.Panel, kit.Border, kit.BorderWidth)
	cx := card.X + 24
	y := card.Y + 24
	dot, state := kit.TextDim, "Your server is starting"
	if listening {
		dot, state = kit.Good, "Your server is running"
	}
	sc := k.Scale()
	rl.DrawCircleV(rl.NewVector2((cx+6)*sc, (y+9)*sc), 6*sc, rl.Color(dot))
	k.Label(cx+22, y, state, kit.Body, kit.Strong, dot)
	y += 44
	k.Label(cx, y, "FRIENDS JOIN AT", kit.Small, kit.Strong, kit.Gold)
	y += 24
	if len(addrs) == 0 {
		addrs = []string{local()}
	}
	box := kit.Rect{X: cx, Y: y, W: min(496, card.W-48-160-16), H: 72}
	k.Box(box, kit.Well, kit.Border, kit.BorderWidth)
	k.Label(box.X+24, box.Y+(72-34)/2-2, addrs[0], kit.Size(34), kit.Display, kit.Gold)
	if k.Button(kit.Rect{X: box.X + box.W + 16, Y: y, W: 160, H: 72}, "COPY", kit.Quiet, listening) {
		rl.SetClipboardText(addrs[0])
		u.say("The address is copied. Send it to your friends.", false)
	}
	y += 84
	help := "Tell them this address. They type it under Friends, Join a friend."
	if len(addrs) > 1 {
		help += " On another network of this computer: "
		for i, a := range addrs[1:] {
			if i > 0 {
				help += ", "
			}
			help += a
		}
		help += "."
	}
	y += k.Lines(cx, y, card.W-48, help, kit.Body, kit.Plain, kit.TextDim) + 16
	k.Rule(cx, y, card.W-48)
	y += 20
	k.Label(cx, y, "PASSWORD", kit.Small, kit.Strong, kit.Gold)
	pass := "None. Anyone who can reach this computer can join."
	if u.hostPass.text != "" {
		pass = "Set. Friends type it under Friends, Join a friend, Password."
	}
	k.Label(cx, y+24, pass, kit.Body, kit.Plain, kit.TextDim)
	// A running server cannot change its password (design answer C on #92).
	k.Label(cx, y+50, "To change the password, stop hosting first.", kit.Small, kit.Plain, kit.TextDim)
	y = card.Y + card.H - 24 - 56
	if u.ff.stopAsk {
		// STAY is the default (design answer D on #92): it comes first, and
		// Enter stays.
		k.Label(cx, y-34, "Stop hosting? Anyone playing is sent back, and the world is saved.", kit.Body, kit.Strong, kit.Text)
		if k.Button(kit.Rect{X: cx, Y: y, W: 160, H: 56}, "STAY", kit.Primary, true) || (enter && !k.Keys()) {
			u.ff.stopAsk = false
			return
		}
		if k.Button(kit.Rect{X: cx + 176, Y: y, W: 220, H: 56}, "YES, STOP HOSTING", kit.Destructive, true) {
			u.ff.stopAsk = false
			u.saving()
			u.stopServer()
			u.show(atHost)
		}
		return
	}
	_, named := u.player()
	can := listening && s.stage == ready && u.game == nil && !u.waiting && named
	if k.BigButton(kit.Rect{X: cx, Y: y, W: 256, H: 56}, "PLAY", kit.IconPlay, can) || (enter && can && !k.Keys()) {
		u.play(local(), u.hostPass.text)
	}
	if k.Button(kit.Rect{X: cx + 272, Y: y, W: 224, H: 56}, "STOP HOSTING", kit.Destructive, u.srv != nil && u.game == nil) {
		u.ff.stopAsk = true
	}
	k.Label(x, card.Y+card.H+20, "Closing this window saves the world and stops hosting.", kit.Small, kit.Plain, kit.TextDim)
}
