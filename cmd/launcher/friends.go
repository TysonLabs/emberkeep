package main

import (
	"net"
	"slices"
	"strconv"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/host"
)

// Play with Family: the games to join, by name, hosting one, and the
// address a grown-up types (issues #92 and #540; see "Friends and hosting"
// in docs/ui.md).

// The sizes of Friends and hosting, in design units.
const (
	gameRowH  = 84
	gameRowGp = 12
	savedRowH = 34
	hostShare = 0.36 // of the content's width, for the host card
)

// friendFields are the kit fields of Friends. What is typed is kept in
// the fields of before, so joining, hosting and the settings read it
// where they always have.
type friendFields struct {
	addr, joinPass, hostPass kit.Field
	name                     kit.Field // what a grown-up calls the game at the address
	hostPassOpen             bool      // the password field of the host card is shown
	grown                    bool      // Grown-ups: type an address is open
	stopAsk                  bool      // STOP HOSTING asked: the question is shown
}

// syncIn and syncOut copy what is typed between the kit fields and the
// fields of before.
func (u *ui) syncIn() {
	ff := &u.ff
	ff.addr.Label, ff.addr.Max, ff.addr.Text = "Address", addrMax, u.addr.text
	ff.name.Label, ff.name.Max = "A name for it, such as Dad's game", nameMax
	ff.joinPass.Label, ff.joinPass.Max, ff.joinPass.Secret, ff.joinPass.Text = "Password, if it has one", passMax, true, u.joinPass.text
	ff.hostPass.Label, ff.hostPass.Max, ff.hostPass.Secret, ff.hostPass.Text = "Password", passMax, true, u.hostPass.text
}

func (u *ui) syncOut() {
	ff := &u.ff
	if !strings.EqualFold(strings.TrimSpace(u.addr.text), strings.TrimSpace(ff.addr.Text)) {
		if ff.joinPass.Text == u.joinPass.text {
			ff.joinPass.Text = ""
		}
		if ff.name.Text == u.nameOf(u.addr.text) {
			ff.name.Text = u.nameOf(ff.addr.Text)
		}
	}
	u.addr.text, u.joinPass.text, u.hostPass.text = u.ff.addr.Text, u.ff.joinPass.Text, u.ff.hostPass.Text
}

// canJoin says whether the typed address can be joined now.
func (u *ui) canJoin(s status) bool {
	_, err := client.Address(strings.TrimSpace(u.addr.text))
	return u.canPlay(s) && err == nil
}

// canPlay says whether a game can be started now.
func (u *ui) canPlay(s status) bool {
	_, named := u.player()
	return s.stage == ready && u.game == nil && !u.waiting && named
}

// familyGame is one card of a game to join: one found on the home network
// (find.go), or one joined or typed before.
type familyGame struct {
	name, line string
	addr       string // where it is joined; never shown on the card
	found      bool   // it is open on the home network now
	password   bool   // it asks for a password
}

// familyGames gives the games to join: those open now, then those of
// before, the newest first, as many as have room.
func (u *ui) familyGames(now time.Time) []familyGame {
	out := u.foundGames()
	open := len(out)
	for _, r := range u.recent {
		if len(out) >= recentKept {
			break
		}
		// Only by its address: anyone can answer with any name, and must not
		// take the place of a game that is saved.
		if slices.ContainsFunc(out[:open], func(g familyGame) bool { return sameGame(g.addr, r.Addr) }) {
			continue // it is there, as open now
		}
		g := familyGame{name: r.Name, line: "Not joined yet", addr: r.Addr}
		if g.name == "" || strings.EqualFold(g.name, g.addr) || anAddress.MatchString(g.name) {
			g.name = "A friend's game"
		}
		if r.At > 0 {
			g.line = "Last joined " + ago(r.At, now)
		}
		out = append(out, g)
	}
	return out
}

// openGrown opens the part where a grown-up types an address.
func (u *ui) openGrown() {
	u.say("", false)
	// The link's Tab index depends on the number of saved games. Do
	// not transfer it to a field or button in the address form.
	u.dropFocus()
	u.ff.name.Stop()
	u.ff.joinPass.Stop()
	u.ff.hostPass.Stop()
	u.ff.addr.Focus()
	u.ff.grown = true
	u.ff.name.Text = u.nameOf(u.addr.text)
}

// nameOf gives the name kept for an address, or "".
func (u *ui) nameOf(addr string) string {
	for _, r := range u.recent {
		if strings.EqualFold(r.Addr, strings.TrimSpace(addr)) {
			return r.Name
		}
	}
	return ""
}

// keepGame puts the typed address in the list of games, with the name
// typed for it, so that a child joins it with one press.
func (u *ui) keepGame() {
	if _, err := client.Address(strings.TrimSpace(u.addr.text)); err != nil {
		return
	}
	was := u.recent
	u.recent = nameGames(keepRecent(u.recent, u.addr.text, u.ff.name.Text))
	if err := u.save(); err != nil {
		u.recent = was
		u.say("The game could not be saved: "+err.Error(), true)
		return
	}
	u.ff.grown = false
	u.leaveCard() // SAVE's number is now another part's, such as HOST A GAME
	u.say("Saved! Press JOIN to play.", false)
}

// drawFriends draws Play with Family: the games to join at the left, and
// hosting at the right.
func (u *ui) drawFriends(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	u.syncIn()
	defer u.syncOut()
	u.pageHead(x, w, "Play with Family", "Join a game at home, or start your own.")
	const gap = 20
	hw := (w - gap) * hostShare
	h := k.H() - bodyTop - pageFoot
	left := kit.Rect{X: x, Y: bodyTop, W: w - hw - gap, H: h}
	right := kit.Rect{X: x + w - hw, Y: bodyTop, W: hw, H: h}
	if u.ff.grown {
		u.drawGrown(left, s, enter)
	} else {
		u.drawGames(left, s, enter)
	}
	if u.at == atJoin || u.at == atHost {
		u.drawHost(right, s)
	}
}

func gameRows(height float32, count int) (row, step, join float32) {
	step = gameRowH + gameRowGp
	row = gameRowH
	if float32(count)*step > height-40 {
		step = (height - 40) / float32(count)
		row = step - 8
	}
	return row, step, min(row-6, 54)
}

// drawGames draws the games to join, each with one large JOIN.
func (u *ui) drawGames(r kit.Rect, s status, enter bool) {
	k := u.kit
	games := u.familyGames(time.Now())
	can := u.canPlay(s)
	foot := r.Y + r.H - 26
	if len(games) == 0 {
		box := kit.Rect{X: r.X, Y: r.Y, W: r.W, H: min(r.H-44, 240)}
		k.Card(box)
		title, first, second := "Looking for games at home…", "When somebody in your home hosts,", "their game shows up here."
		if !u.looking() {
			title, first, second = "No games yet", "Ask a grown-up to add one,", "or host your own game!"
		}
		k.Icon(box.X+(box.W-56)/2, box.Y+34, 56, kit.IconFriends, slate.Gold)
		k.LabelIn(kit.Rect{X: box.X, Y: box.Y + 108, W: box.W, H: 28}, title, kit.Dialog, kit.Strong, slate.Text)
		k.LabelIn(kit.Rect{X: box.X, Y: box.Y + 146, W: box.W, H: 22}, first, kit.Body, kit.Plain, slate.Dim)
		k.LabelIn(kit.Rect{X: box.X, Y: box.Y + 170, W: box.W, H: 22}, second, kit.Body, kit.Plain, slate.Dim)
	}
	rowH, step, joinH := gameRows(r.H, len(games))
	still := u.cardsStill(time.Now())
	if k.Keys() {
		u.noEnter = false
	}
	for i, g := range games {
		row := kit.Rect{X: r.X, Y: r.Y + float32(i)*step, W: r.W, H: rowH}
		k.Card(row)
		side := min(row.H-6, 52)
		mark := kit.Rect{X: row.X + 16, Y: row.Y + (row.H-side)/2, W: side, H: side}
		k.Box(mark, slate.Active, slate.Edge, kit.BorderWidth)
		k.Icon(mark.X+(side-28)/2, mark.Y+(side-28)/2, 28, kit.IconFriends, slate.Gold)
		join := kit.Rect{X: row.X + row.W - 16 - 124, Y: row.Y + (row.H-joinH)/2, W: 124, H: joinH}
		tx := mark.X + mark.W + 16
		tw := join.X - 12 - tx
		if row.H < 52 {
			nw := tw
			if g.found { // what it says, beside the name
				nw = tw * 0.42
				k.Label(tx+nw+12, row.Y+(row.H-float32(kit.Small))/2, u.clip(g.line, tw-nw-12, kit.Small, kit.Plain), kit.Small, kit.Plain, kit.Good)
			}
			k.Label(tx, row.Y+(row.H-float32(kit.Heading))/2, u.clip(g.name, nw, kit.Heading, kit.Strong), kit.Heading, kit.Strong, slate.Text)
		} else {
			k.Label(tx, row.Y+row.H/2-24, u.clip(g.name, tw, kit.Item, kit.Strong), kit.Item, kit.Strong, slate.Text)
			ink := slate.Dim
			if g.found {
				ink = kit.Good
			}
			k.Label(tx, row.Y+row.H/2+6, u.clip(g.line, tw, kit.Body, kit.Plain), kit.Body, kit.Plain, ink)
		}
		kind := kit.Quiet
		if i == 0 {
			kind = kit.Primary
		}
		if used := u.bigButton(join, "JOIN", kind, can) || (i == 0 && enter && can && !k.Keys() && !u.noEnter && !u.ff.hostPass.Typing()); used && still {
			u.joinCard(g)
			return
		}
	}
	if u.link(r.X, foot, "Grown-ups: type an address ›") {
		u.openGrown()
	}
}

// Make room for four pairs of saved games in a short window.
func addressRows(height float32) (offset, gap, step float32) {
	if height < 482 {
		return 28, 4, 34
	}
	return 0, 18, savedRowH + 6
}

// drawGrown draws where a grown-up types the address of a game, and names
// it for the children.
func (u *ui) drawGrown(r kit.Rect, s status, enter bool) {
	k := u.kit
	ff := &u.ff
	k.Card(r)
	x, w := r.X+22, r.W-44
	u.caps(x, r.Y+20, "GROWN-UPS: TYPE AN ADDRESS")
	offset, gap, step := addressRows(r.H)
	if offset == 0 {
		k.Label(x, r.Y+42, "It is on the screen of the computer that hosts.", kit.Body, kit.Plain, slate.Dim)
	}
	entered := k.Field(kit.Rect{X: x, Y: r.Y + 92 - offset, W: w, H: kit.FieldHeight}, &ff.addr)
	half := (w - 14) / 2
	entered = k.Field(kit.Rect{X: x, Y: r.Y + 168 - offset, W: half, H: kit.FieldHeight}, &ff.name) || entered
	entered = k.Field(kit.Rect{X: x + half + 14, Y: r.Y + 168 - offset, W: half, H: kit.FieldHeight}, &ff.joinPass) || entered
	u.syncOut()
	_, err := client.Address(strings.TrimSpace(u.addr.text))
	third := (w - 28) / 3
	y := r.Y + 232 - offset
	can := u.canJoin(s)
	if k.Button(kit.Rect{X: x, Y: y, W: third, H: kit.ButtonHeight}, "JOIN", kit.Primary, can) || (can && ff.joinEntered(entered, enter, k.Keys())) {
		u.join()
		return
	}
	if k.Button(kit.Rect{X: x + third + 14, Y: y, W: third, H: kit.ButtonHeight}, "SAVE", kit.Quiet, err == nil) {
		u.keepGame()
		return
	}
	if k.Button(kit.Rect{X: x + 2*(third+14), Y: y, W: third, H: kit.ButtonHeight}, "BACK", kit.Quiet, true) {
		u.closeGrown()
		return
	}
	// The games kept already: a press puts one in the fields, to give it a
	// name or a new password.
	y += kit.ButtonHeight + gap
	if len(u.recent) == 0 {
		k.Lines(x, y, w, "SAVE keeps the game, so a child can join it with one press. A password is never kept.", kit.Small, kit.Plain, slate.Dim)
		return
	}
	u.caps(x, y, "SAVED GAMES")
	y += 24
	for i, g := range u.recent {
		row := kit.Rect{X: x + float32(i%2)*(half+14), Y: y + float32(i/2)*step, W: half, H: step - 6}
		used, over, ringed := k.Part(row, true)
		body := slate.Raised
		if over {
			body = slate.Hover
		}
		k.Box(row, body, slate.Edge, kit.BorderWidth)
		name := g.Name
		if name == "" {
			name = "No name yet"
		}
		addr := u.clip(g.Addr, half*0.6, kit.Small, kit.Plain)
		aw := k.Measure(addr, kit.Small, kit.Plain)
		k.Label(row.X+12, row.Y+(row.H-float32(kit.Body))/2, u.clip(name, half-36-aw, kit.Body, kit.Strong), kit.Body, kit.Strong, slate.Text)
		k.Label(row.X+half-12-aw, row.Y+(row.H-float32(kit.Small))/2, addr, kit.Small, kit.Plain, slate.Dim)
		if ringed {
			k.Ring(row)
		}
		if used {
			u.selectRecent(g.Addr)
			ff.name.Text = g.Name
		}
	}
}

func (ff *friendFields) joinEntered(entered, enter, keys bool) bool {
	return entered || (enter && !keys && !ff.hostPass.Typing())
}

// closeGrown goes back to the games.
func (u *ui) closeGrown() {
	u.ff.grown = false
	u.leaveCard()
	u.say("", false)
}

// drawHost draws the card that hosts a game.
func (u *ui) drawHost(r kit.Rect, s status) {
	k := u.kit
	ff := &u.ff
	k.Card(r)
	x, w := r.X+22, r.W-44
	u.caps(x, r.Y+20, "YOUR OWN GAME")
	k.Label(x, r.Y+44, "Host a game", kit.Dialog, kit.Strong, slate.Text)
	say := "Your family can visit " + u.named(u.world) + ". Keep this computer on while they play."
	if u.solo {
		say = "You are playing in " + u.named(u.world) + " on your own. Close the game first. Then you can host."
	} else if s.stage == ready && s.server == "" {
		say = "This version cannot host on this kind of computer."
	}
	y := r.Y + 82
	y += u.lines(x, y, w, say, kit.Body, kit.Plain, slate.Dim) + 14
	can := u.canPlay(s) && s.server != "" && u.srv == nil
	button := kit.Rect{X: x, Y: r.Y + r.H - 22 - 58, W: w, H: 58}
	// The world that is hosted, where the window is high enough.
	if room := button.Y - 14 - (y + 100); room >= 90 {
		k.Picture(kit.Rect{X: x, Y: button.Y - 14 - room, W: w, H: room}, u.worldTexture(u.world))
	}
	entered := false
	if ff.hostPassOpen || u.hostPass.text != "" {
		ff.hostPassOpen = true
		entered = k.Field(kit.Rect{X: x, Y: y + 18, W: w, H: kit.FieldHeight}, &ff.hostPass)
		k.Label(x, y+18+kit.FieldHeight+8, "Family types it to join.", kit.Small, kit.Plain, slate.Dim)
	} else if s.server != "" && u.link(x, y, "Add a password ›") {
		ff.hostPassOpen = true
		ff.hostPass.Focus()
	}
	// With no game to join, hosting is what this page is for.
	kind := kit.Quiet
	if len(u.recent) == 0 && len(u.found) == 0 && !ff.grown {
		kind = kit.Primary
	}
	if u.hosting() {
		if u.bigButton(button, "SHOW YOUR GAME", kind, true) {
			u.say("", false)
			u.at = atHosting
		}
	} else if u.bigButton(button, "HOST A GAME", kind, can) || (entered && can) {
		u.syncOut()
		u.host(u.hostPass.text)
	}
}

// shortAddress gives an address as it is easiest to type: with no port if
// it is the usual one, which a game adds by itself.
func shortAddress(addr string) string {
	h, port, err := net.SplitHostPort(addr)
	if err != nil || port != strconv.Itoa(host.DefaultPort) || net.ParseIP(h).To4() == nil {
		return addr
	}
	return h
}

// joinable gives the addresses another computer can use. One that means
// "this computer" is none: typed there, it is the other computer itself.
func joinable(addrs []string) []string {
	var out []string
	for _, a := range addrs {
		h, _, err := net.SplitHostPort(a)
		if err != nil {
			h = a
		}
		if ip := net.ParseIP(h); h == "" || strings.EqualFold(h, "localhost") || (ip != nil && (ip.IsLoopback() || ip.IsUnspecified())) {
			continue
		}
		out = append(out, a)
	}
	return out
}

// drawAddress draws where the family joins, with COPY. It has no address
// until the server says where it is.
func (u *ui) drawAddress(cx, y, cw float32, addrs []string) {
	k := u.kit
	shown := "…" // until the server says where it is
	if len(addrs) > 0 {
		shown = shortAddress(addrs[0])
	}
	box := kit.Rect{X: cx, Y: y, W: min(cw-154, 460), H: 66}
	k.Box(box, slate.Well, slate.Edge, kit.BorderWidth)
	size := kit.Size(38)
	for size > kit.Body && k.Measure(shown, size, kit.Strong) > box.W-40 {
		size--
	}
	k.LabelIn(box, shown, size, kit.Strong, slate.Gold)
	if k.Button(kit.Rect{X: box.X + box.W + 14, Y: y, W: 140, H: 66}, "COPY", kit.Quiet, len(addrs) > 0) {
		rl.SetClipboardText(shown)
		u.say("Copied. Send it to your family.", false)
	}
	y += 78
	pass := "There is no password."
	if u.hostPass.text != "" {
		pass = "They need the password too."
	}
	if len(addrs) > 1 {
		var more []string
		for _, a := range addrs[1:] {
			more = append(more, shortAddress(a))
		}
		pass += " If that address does not work, try " + strings.Join(more, " or ") + "."
	}
	k.Label(cx, y, u.clip(pass, cw, kit.PillText, kit.Plain), kit.PillText, kit.Plain, slate.Dim)
}

// drawHosting draws the game this launcher hosts: how the family joins,
// PLAY and STOP HOSTING.
func (u *ui) drawHosting(s status, enter bool) {
	k := u.kit
	x, w := u.content()
	listening, addrs := false, []string(nil)
	if u.info != nil {
		listening, addrs = u.info.state()
	}
	addrs = joinable(addrs)
	apart := listening && len(addrs) == 0 // no other computer can reach this one
	world := u.named(u.world)
	name, _ := u.player()
	if !listening {
		u.pageHead(x, w, "Starting your game…", "A new world takes a few seconds to make.")
	} else if apart {
		u.pageHead(x, w, "Your game is open!", "Only this computer can play in it now.")
	} else {
		u.pageHead(x, w, "Your game is open!", "Your family can join now.")
	}
	card := kit.Rect{X: x, Y: bodyTop, W: w, H: min(k.H()-bodyTop-pageFoot, 460)}
	k.Card(card)
	cx, cw := card.X+26, card.W-52
	y := card.Y + 24
	dot, state := slate.Dim, "Getting ready…"
	if listening {
		dot, state = kit.Good, "Open"
	}
	sc := k.Scale()
	k.Label(cx, y, u.clip(name+"'s game • "+world, cw-140, kit.Dialog, kit.Strong), kit.Dialog, kit.Strong, slate.Text)
	sw := k.Measure(state, kit.Body, kit.Strong)
	rl.DrawCircleV(rl.NewVector2((cx+cw-sw-14)*sc, (y+13)*sc), 5*sc, dot)
	k.Label(cx+cw-sw, y+5, state, kit.Body, kit.Strong, dot)
	y += 46
	k.Rule(cx, y, cw)
	y += 18
	head, steps := "HOW TO JOIN", []string{
		"On the other computer, press Friends.",
		"Press JOIN beside \"" + gameOf(name) + "\".",
		"Not there? A grown-up presses \"Grown-ups: type an address\" and types:",
	}
	if !u.findable() {
		steps[1], steps[2] = "Ask a grown-up to press \"Grown-ups: type an address\".", "Type this, then press JOIN:"
	}
	if apart {
		head, steps = "YOUR FAMILY CANNOT JOIN YET", []string{
			"Ask a grown-up to connect this computer to your home Wi-Fi.",
			"Press STOP HOSTING.",
			"Then host your game again.",
		}
	}
	u.caps(cx, y, head)
	y += 24
	for i, step := range steps {
		k.Label(cx, y, strconv.Itoa(i+1), kit.Body, kit.Strong, slate.Gold)
		k.Label(cx+22, y, u.clip(step, cw-22, kit.Body, kit.Plain), kit.Body, kit.Plain, slate.Text)
		y += 24
	}
	if !apart {
		u.drawAddress(cx, y+8, cw, addrs)
	}

	y = card.Y + card.H - 24 - 56
	if u.ff.stopAsk {
		// STAY is the default (design answer D on #92): it comes first, and
		// Enter stays.
		k.Label(cx, y-28, "Stop hosting? Everyone goes home, and the world is saved.", kit.Body, kit.Strong, slate.Text)
		if u.bigButton(kit.Rect{X: cx, Y: y, W: 200, H: 56}, "STAY", kit.Primary, true) || (enter && !k.Keys()) {
			u.ff.stopAsk = false
			u.dropFocus()
			return
		}
		if k.Button(kit.Rect{X: cx + 214, Y: y, W: 220, H: 56}, "YES, STOP HOSTING", kit.Destructive, true) {
			u.ff.stopAsk = false
			u.saving()
			u.stopServer()
			u.show(atHost)
		}
		return
	}
	can := listening && u.canPlay(s)
	if u.bigButton(kit.Rect{X: cx, Y: y, W: 240, H: 56}, "PLAY", kit.Primary, can) || (enter && can && !k.Keys()) {
		u.play(local(), u.hostPass.text)
	}
	if k.Button(kit.Rect{X: cx + 254, Y: y, W: 200, H: 56}, "STOP HOSTING", kit.Quiet, u.srv != nil && u.game == nil) {
		u.ff.stopAsk = true
		u.dropFocus()
	}
}
