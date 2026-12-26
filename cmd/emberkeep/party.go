package main

import (
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Parties, downed and revive (#326): the Guide's "Your Party" page, where
// a party forms and starts a dungeon; the friends' names and health on
// the HUD; the hearth embers of a keeper alone; "Hang on!" while down;
// the sky-blue ring over a friend who is down, filling as they are helped
// up; "[Name] went home." with "Keep going?"; and "Try again?" when the
// party fell. The server decides all of it (party.go, downed.go there);
// the game shows it. See "Parties" in docs/ui.md. The words are
// HearthKeeper's (#326).

// reviveSky is the sky blue of player healing, for the revive ring.
var reviveSky = color.RGBA{0x58, 0xC4, 0xFF, 0xFF}

// partyNote is the party page's last word from the server: two keepers
// of one family (NoteFamily), or a run already started (NoteStarted).
type partyNote struct {
	note int
	who  [2]int
}

// friendHealth is a friend's health in the run, for the HUD.
type friendHealth struct {
	health, most int
	down         bool
}

// reviveShown is how far a downed keeper is helped up: share at at (this
// game's seconds), rising by rate a second.
type reviveShown struct {
	share, rate, at float64
}

// now gives the share at a moment, at most 1.
func (r reviveShown) now(t float64) float64 {
	return max(0, min(1, r.share+r.rate*max(0, t-r.at)))
}

// partyHears takes a party event, and keeps the friends' health from the
// run's events, which Sparring's code takes after. It reports whether the
// event is done with.
func (g *game) partyHears(e proto.Event) bool {
	switch e := e.(type) {
	case proto.Party:
		g.party = e
		if g.partyNote.note == proto.NoteFamily {
			a, aok := g.keeperOf(g.partyNote.who[0])
			b, bok := g.keeperOf(g.partyNote.who[1])
			if !aok || !bok || gear.LineOf(a.Weapon) != gear.LineOf(b.Weapon) {
				// A changed weapon or membership resolves this refusal. Do
				// not leave its warning and gold card edges on the new party.
				g.partyNote = partyNote{}
			}
		}
		return true
	case proto.Revive:
		if (g.dungeon == nil && g.ward == nil) || !finite(e.Share, e.Rate, e.At) || e.Share < 0 || e.Rate < 0 {
			return true
		}
		g.sclock.hear(g.now(), e.At)
		rv := reviveShown{share: min(1, e.Share), rate: e.Rate, at: g.sclock.local(e.At)}
		if d := g.dungeon; d != nil {
			if d.revives == nil {
				d.revives = map[int]reviveShown{}
			}
			d.revives[e.Who] = rv
		} else {
			if g.ward.revives == nil {
				g.ward.revives = map[int]reviveShown{}
			}
			g.ward.revives[e.Who] = rv // a ward of the Keep (#443)
		}
		return true
	case proto.Vitals:
		g.friendSays(e.Who, e.Health, e.Most, false)
	case proto.PlayerHurt:
		g.friendSays(e.Who, e.Health, 0, e.Health == 0)
	case proto.Downed:
		g.friendSays(e.Who, 0, 0, true)
		if w := g.ward; w != nil {
			delete(w.revives, e.Who)
		}
		if d := g.dungeon; d != nil && finite(e.At, e.UpAt) {
			delete(d.revives, e.Who)
			if e.Who == me {
				d.wind = e.UpAt > 0
			}
		}
	case proto.Up:
		g.friendSays(e.Who, e.Health, 0, false)
		if w := g.ward; w != nil {
			delete(w.revives, e.Who)
		}
		if d := g.dungeon; d != nil {
			delete(d.revives, e.Who)
		}
	}
	return false
}

// friendSays keeps what a run says of a friend's health. most 0 keeps the
// most known.
func (g *game) friendSays(who, health, most int, down bool) {
	if who == me {
		return
	}
	if g.friends == nil {
		g.friends = map[int]friendHealth{}
	}
	f := g.friends[who]
	if most > 0 {
		f.most = most
	}
	if f.most <= 0 {
		f.most = playerMost
	}
	f.health, f.down = max(0, min(health, f.most)), down
	g.friends[who] = f
}

// partyNoteHears takes a party note that comes outside a run too: it shows
// on the party page. It reports whether it was one.
func (g *game) partyNoteHears(e proto.DungeonNote) bool {
	switch e.Note {
	case proto.NoteFamily, proto.NoteStarted:
		g.partyNote = partyNote{note: e.Note, who: e.Who}
		return true
	}
	return false
}

// inParty says whether the keeper is in a party with friends.
func (g *game) inParty() bool { return len(g.party.Members) > 1 }

// keeperOf gives a keeper of the party message by number.
func (g *game) keeperOf(who int) (proto.PartyKeeper, bool) {
	for _, list := range [][]proto.PartyKeeper{g.party.Members, g.party.Keepers, g.party.Invites} {
		for _, k := range list {
			if k.Who == who {
				return k, true
			}
		}
	}
	return proto.PartyKeeper{}, false
}

// --- What the keeper does ---

// inviteFriends invites every keeper here who is not in the party or
// invited yet: "Invite friends".
func (g *game) inviteFriends() {
	for _, k := range g.party.Keepers {
		if !k.Invited && !g.isMember(k.Who) {
			g.tell(proto.PartyAct{Act: proto.PartyInvite, Who: k.Who})
		}
	}
}

// isMember says whether a keeper is in the keeper's party.
func (g *game) isMember(who int) bool {
	for _, k := range g.party.Members {
		if k.Who == who {
			return true
		}
	}
	return false
}

// mayInvite says whether "Invite friends" has anyone to invite.
func (g *game) mayInvite() bool {
	if len(g.party.Members) >= maxParty {
		return false
	}
	for _, k := range g.party.Keepers {
		if !k.Invited && !g.isMember(k.Who) {
			return true
		}
	}
	return false
}

// waiting says whether friends were invited and have not joined yet.
func (g *game) waiting() bool {
	for _, k := range g.party.Keepers {
		if k.Invited {
			return true
		}
	}
	return false
}

// maxParty is the most keepers in a party (dungeon.MaxParty).
const maxParty = 4

// keepGoing closes the "Keep going?" question: the run goes on.
func (g *game) keepGoing() {
	if d := g.dungeon; d != nil {
		d.home = nil
	}
}

// --- The Guide's party page ---

const (
	partyCardTall = 56
	partyGap      = 10
)

// drawPartyPage draws "Your Party" for a dungeon: its members, each with
// their weapon and its family, the friends who invited the keeper, then
// Invite friends and Start!. A party with two of one family cannot start:
// the server says so, and the page shows the two weapons.
func (s *scene) drawPartyPage(g *game, x, y, wide, bottom float32, id string) {
	k := s.hud
	d := dungeonOf(id)
	if d == nil {
		g.guide.party = ""
		return
	}
	k.Label(x, y, "Your Party", ui.Heading, ui.Strong, ui.Gold)
	name := d.Name
	k.Label(x+wide-k.Measure(name, ui.Body, ui.Strong), y+4, name, ui.Body, ui.Strong, ui.TextDim)
	y += float32(ui.Heading) + 10
	n := max(1, len(g.party.Members))
	// "More friends, more enemies!", with a keeper for each in the party.
	for i := range n {
		drawKeeperGlyph(k.Scale(), x+float32(i)*18, y, 16, ui.Cream)
	}
	k.Label(x+float32(n)*18+8, y, "More friends, more enemies!", ui.Small, ui.Strong, ui.Text)
	y += float32(ui.Small) + 12
	// The members, two by two; the free places wait for friends.
	cw := (wide - partyGap) / 2
	members := g.party.Members
	if len(members) == 0 {
		members = []proto.PartyKeeper{{Who: me, Name: "You", Weapon: g.inHand()}}
	}
	for i := range maxParty {
		r := ui.Rect{X: x + float32(i%2)*(cw+partyGap), Y: y + float32(i/2)*(partyCardTall+8), W: cw, H: partyCardTall}
		if i < len(members) {
			s.drawMemberCard(r, members[i], g.partyNote.note == proto.NoteFamily && (members[i].Who == g.partyNote.who[0] || members[i].Who == g.partyNote.who[1]))
			continue
		}
		k.Box(r, ui.Well, ui.Border, ui.BorderWidth)
		if i == len(members) && g.waiting() {
			k.LabelIn(r, "Waiting for friends...", ui.Small, ui.Strong, ui.TextDim)
		}
	}
	y += 2*(partyCardTall+8) + 4
	// A friend's party that invited the keeper: Join.
	if len(g.party.Invites) > 0 {
		inv := g.party.Invites[0]
		r := ui.Rect{X: x, Y: y, W: wide, H: partyCardTall}
		s.drawMemberCard(ui.Rect{X: r.X, Y: r.Y, W: cw, H: r.H}, inv, false)
		join := ui.Rect{X: x + cw + partyGap, Y: y + (partyCardTall-ui.ButtonHeight)/2, W: 140, H: ui.ButtonHeight}
		if k.Button(join, "Join", ui.Primary, !g.busy()) {
			g.tell(proto.PartyAct{Act: proto.PartyJoin, Who: inv.Who})
			g.partyNote = partyNote{}
		}
		y += partyCardTall + 8
	}
	// What the server said, the two weapons first.
	switch g.partyNote.note {
	case proto.NoteFamily:
		a, _ := g.keeperOf(g.partyNote.who[0])
		b, _ := g.keeperOf(g.partyNote.who[1])
		drawWeaponIcon(k, x, y, 20, a.Weapon, ui.Gold)
		drawWeaponIcon(k, x+24, y, 20, b.Weapon, ui.Gold)
		k.Label(x+54, y+2, familyRefusal(a.Weapon), ui.Small, ui.Strong, ui.Cream)
		y += 28
	case proto.NoteStarted:
		k.Label(x, y+2, "This adventure already started!", ui.Small, ui.Strong, ui.Cream)
		y += 28
	}
	words := "Weapons stay the same inside a dungeon."
	if isEnd(id) && n == 1 {
		words = "Brave solo keepers can try this too!"
	}
	by := bottom - ui.ButtonHeight
	start := ui.Rect{X: x + wide - 150, Y: by, W: 150, H: ui.ButtonHeight}
	learns := s.drawPartyLesson(g, x, y, wide-120, start) // #467
	if !learns {
		k.Label(x, y+2, words, ui.Small, ui.Plain, ui.TextDim)
	}
	if g.inParty() {
		const leave = "Leave party"
		lw := k.Measure(leave, ui.Small, ui.Strong) + 16
		if k.TextButton(ui.Rect{X: x + wide - lw, Y: y - 4, W: lw, H: 28}, leave, ui.Small, !g.busy()) {
			g.tell(proto.PartyAct{Act: proto.PartyLeave})
			g.partyNote = partyNote{}
		}
	}
	// The buttons, at the foot of the page.
	back := ui.Rect{X: x, Y: by, W: 120, H: ui.ButtonHeight}
	invite := ui.Rect{X: x + 132, Y: by, W: 190, H: ui.ButtonHeight}
	if k.Button(back, "Back", ui.Quiet, true) {
		g.guide.party, g.partyNote = "", partyNote{}
	}
	friends := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconFriends, ink) }
	if k.ButtonArt(invite, "Invite friends", ui.Body, ui.Quiet, g.mayInvite() && !g.busy(), 20, friends) {
		g.inviteFriends()
	}
	if learns {
		return // its button is where Start is
	}
	why := g.dungeonWhy()
	if isEnd(id) {
		why = g.endWhy()
	}
	play := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconPlay, ink) }
	if k.ButtonArt(start, "Start!", ui.Heading, startKind(len(g.party.Invites) > 0), why == "" && !g.busy(), 20, play) {
		g.partyNote = partyNote{}
		g.goDungeon(id)
	}
}

// startKind gives the look of Start!: the way on, but quiet beside the Join
// of a friend's party, so that one button is the main one (#542).
func startKind(invited bool) ui.Kind {
	if invited {
		return ui.Quiet
	}
	return ui.Primary
}

// familyRefusal gives the words of a start refused for two weapons of one
// family.
func familyRefusal(f progress.Type) string {
	word := "melee"
	if l := gear.LineOf(f); l >= 0 && l < gear.Cloth {
		word = map[gear.Line]string{gear.Melee: "melee", gear.Ranged: "ranged", gear.Magic: "magic", gear.Support: "support"}[l]
	}
	return fmt.Sprintf("Two of you picked %s weapons! Pick different kinds.", word)
}

// drawMemberCard draws a keeper's card: their picture, name, weapon and
// family. same marks a keeper whose family another shares.
func (s *scene) drawMemberCard(r ui.Rect, m proto.PartyKeeper, same bool) {
	k := s.hud
	edge := ui.Border
	if same {
		edge = ui.Gold
	}
	k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
	face := ui.Rect{X: r.X + 8, Y: r.Y + 8, W: r.H - 16, H: r.H - 16}
	k.Box(face, ui.Well, ui.Border, ui.BorderWidth)
	drawKeeperGlyph(k.Scale(), face.X+(face.W-24)/2, face.Y+(face.H-24)/2, 24, ui.Cream)
	nx := face.X + face.W + 10
	name := m.Name
	if m.Who == me {
		name += " (you)"
	}
	k.Label(nx, r.Y+8, name, ui.Body, ui.Strong, ui.Cream)
	if m.Weapon.Built() {
		drawWeaponIcon(k, nx, r.Y+r.H-26, 18, m.Weapon, ui.Gold)
	}
	words := weaponName(m.Weapon)
	if l := gear.LineOf(m.Weapon); l >= 0 && l < gear.Cloth {
		words += " · " + lineWords[l]
	}
	k.Label(nx+24, r.Y+r.H-25, words, ui.Small, ui.Strong, ui.TextDim)
}

// drawKeeperGlyph draws a small keeper, side across, in design units: a
// head and shoulders.
func drawKeeperGlyph(scale, x, y, side float32, c color.RGBA) {
	cx := (x + side/2) * scale
	rl.DrawCircleV(rl.NewVector2(cx, (y+side*0.3)*scale), side*0.22*scale, c)
	rl.DrawRectangleRounded(rl.NewRectangle((x+side*0.18)*scale, (y+side*0.56)*scale, side*0.64*scale, side*0.42*scale), 0.6, 6, c)
}

// --- The HUD ---

const (
	friendRowTall = 44
	friendBarWide = 150
	friendWide    = 220
)

// drawPartyHUD draws the friends in the party at the top left, each with
// their weapon, name and health, and a friend's invitation; and, for a
// keeper alone in a dungeon, the hearth embers left, over their own
// health when it shows.
func (s *scene) drawPartyHUD(g *game, embers bool) {
	k := s.hud
	x, y := float32(hudMargin), float32(hudMargin)
	y += s.drawPartyBanner(g, x, y) // quest_banner.go
	for _, m := range g.party.Members {
		if m.Who == me {
			continue
		}
		f, ok := g.friends[m.Who]
		if !ok || g.dungeon == nil {
			f = friendHealth{health: playerMost, most: playerMost}
		}
		ink := ui.Cream
		if f.down {
			ink = ui.TextDim
		}
		k.Box(ui.Rect{X: x, Y: y, W: friendWide, H: friendRowTall - 6}, ui.Panel, ui.Border, ui.BorderWidth)
		if m.Weapon.Built() {
			drawWeaponIcon(k, x+8, y+6, 20, m.Weapon, ui.Gold)
		}
		k.Label(x+36, y+5, m.Name, ui.Body, ui.Strong, ink)
		bar := ui.Rect{X: x + 36, Y: y + 5 + float32(ui.Body) + 4, W: friendBarWide, H: 8}
		k.Box(bar, ui.Well, ui.Ground, 1)
		if f.most > 0 && f.health > 0 {
			k.Box(ui.Rect{X: bar.X, Y: bar.Y, W: bar.W * float32(f.health) / float32(f.most), H: bar.H}, ui.Good, ui.Good, 0)
		}
		if d := g.dungeon; f.down && d != nil {
			share := 0.0
			if rv, ok := d.revives[m.Who]; ok {
				share = rv.now(g.now())
			}
			drawReviveRing(k.Scale(), x+friendWide-18, y+(friendRowTall-6)/2, 10, share, reviveSky)
		}
		y += friendRowTall
	}
	if len(g.party.Invites) > 0 && g.dungeon == nil {
		inv := g.party.Invites[0]
		k.Box(ui.Rect{X: x, Y: y, W: friendWide, H: friendRowTall - 6}, ui.Panel, ui.Gold, ui.BorderWidth)
		k.Icon(x+8, y+8, 20, ui.IconFriends, ui.Gold)
		k.Label(x+36, y+(friendRowTall-6-float32(ui.Body))/2, inv.Name+" · Join", ui.Body, ui.Strong, ui.Gold)
	}
	if d := g.dungeon; embers && d != nil && d.windsMost > 0 {
		// The hearth embers left: an ember and its count, over the health.
		ex, ey := float32(hudMargin), g.vitalsAt(k.W(), k.H()).embers
		drawHearthEmber(k.Scale(), ex, ey, 30, 1)
		k.Outline(ex+34, ey+(30-float32(ui.Heading))/2, fmt.Sprintf("×%d", d.winds), ui.Heading, ui.Strong, ui.Cream, 2)
	}
}

// drawHearthEmber draws a hearth ember, side across, in design units: a
// small gold flame with a cream heart, at an opacity.
func drawHearthEmber(scale, x, y, side float32, alpha float32) {
	gold := fadedBy(ui.Gold, alpha)
	cream := fadedBy(ui.Cream, alpha)
	v := func(fx, fy float32) rl.Vector2 { return rl.NewVector2((x+fx*side)*scale, (y+fy*side)*scale) }
	rl.DrawCircleV(v(0.5, 0.66), side*0.3*scale, gold)
	rl.DrawTriangle(v(0.5, 0.02), v(0.22, 0.56), v(0.78, 0.56), gold)
	rl.DrawCircleV(v(0.5, 0.7), side*0.13*scale, cream)
}

// drawReviveRing draws the revive ring round a point, r across in design
// units, in a sky blue: a faint full ring and the share of it filled.
func drawReviveRing(scale, cx, cy, r float32, share float64, sky color.RGBA) {
	c := rl.NewVector2(cx*scale, cy*scale)
	rl.DrawRing(c, (r-3)*scale, r*scale, 0, 360, 36, fadedBy(sky, 0.3))
	if share > 0 {
		rl.DrawRing(c, (r-3)*scale, r*scale, -90, -90+float32(360*share), 36, sky)
	}
}

// --- Down, and getting up ---

// drawHangOn draws the keeper's own words while they are down in a
// dungeon: "Hang on!" with a hearth ember when a second wind is coming,
// "Hang on! A friend can help you up!" with a kneeling keeper and their
// revive ring when a friend can help. On the open land the ring first runs
// out until their bubble opens, and with no friend near the words say so
// (#609). There is no scrim.
func (s *scene) drawHangOn(g *game, alpha float32) {
	d := g.dungeon
	if alpha <= 0 || d == nil && g.ward == nil {
		return
	}
	wind := d != nil && d.wind // a ward has no second winds (#443)
	k := s.hud
	words := "Hang on! A friend can help you up!"
	if wind {
		words = "Hang on!"
	} else if g.inBubble() && !g.friendNear() {
		words = bubbleAlone
	}
	tw := k.Measure(words, ui.Title, ui.Strong)
	w := tw + 2*upPad + 56
	_, y := frame0(k.W(), k.H())
	r := ui.Rect{X: (k.W() - w) / 2, Y: y + upTop, W: w, H: upTall}
	k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Gold, alpha), ui.SelectWidth)
	ix, iy := r.X+upPad, r.Y+(upTall-40)/2
	if wind {
		drawHearthEmber(k.Scale(), ix, iy, 40, alpha)
	} else {
		drawKneeling(k.Scale(), ix+4, iy+4, 32, fadedBy(ui.Cream, alpha))
		rv, helped := g.revivesShown()[me]
		switch {
		case helped && g.inBubble():
			drawReviveRing(k.Scale(), ix+20, iy+20, 24, rv.now(g.now()), bubbleSky)
		case helped:
			drawReviveRing(k.Scale(), ix+20, iy+20, 24, rv.now(g.now()), reviveSky)
		case g.inBubble():
			// It runs out as the bubble's time does (#609).
			body := &g.ward.body
			drawReviveRing(k.Scale(), ix+20, iy+20, 24, bubbleLeft(g.now(), body.downAt, body.opens), bubbleSky)
		}
	}
	k.Label(ix+56, r.Y+(upTall-float32(ui.Title))/2, words, ui.Title, ui.Strong, fadedBy(ui.Cream, alpha))
}

// drawKneeling draws a kneeling keeper, side across, in design units.
func drawKneeling(scale, x, y, side float32, c color.RGBA) {
	rect := func(fx, fy, fw, fh float32) {
		rl.DrawRectangleRec(rl.NewRectangle((x+fx*side)*scale, (y+fy*side)*scale, fw*side*scale, fh*side*scale), c)
	}
	rl.DrawCircleV(rl.NewVector2((x+side*0.42)*scale, (y+side*0.16)*scale), side*0.14*scale, c)
	rect(0.3, 0.32, 0.26, 0.36)  // the body, bent
	rect(0.3, 0.64, 0.48, 0.12)  // the thigh, forwards
	rect(0.66, 0.64, 0.12, 0.34) // the shin, down
	rect(0.14, 0.86, 0.3, 0.12)  // the other knee on the ground
}

// drawReviveMarks draws over each friend who is down in a dungeon the
// sky-blue revive ring round their heart, filling as they are helped up,
// and "Help up!" under their name.
func (s *scene) drawReviveMarks(g *game, cam *flycam.Camera) {
	run := g.fightRun()
	if g.dungeon == nil && g.ward == nil || run == nil {
		return
	}
	revives := g.revivesShown()
	k := s.hud
	lens := sparLens(cam)
	for who, f := range run.fallen {
		o := g.others[who]
		if o == nil || f.rising {
			continue
		}
		top := [3]float64{o.shown[0], o.shown[1] + physics.Height + 0.5, o.shown[2]}
		if !fallenMark(cam, top) {
			continue
		}
		p := rl.GetWorldToScreen(rl.NewVector3(float32(top[0]), float32(top[1]), float32(top[2])), lens)
		x, y := p.X/k.Scale(), p.Y/k.Scale()
		const heart, gap, name = 32, 8, ui.Size(18)
		cy := y - heart/2 - gap - float32(name)
		share := 0.0
		if rv, ok := revives[who]; ok {
			share = rv.now(g.now())
		}
		sky := reviveSky
		if g.inBubble() {
			sky = bubbleSky // #609
		}
		drawReviveRing(k.Scale(), x, cy, heart/2+10, share, sky)
		const help = "Help up!"
		k.Outline(x-k.Measure(help, ui.Small, ui.Strong)/2, y+6, help, ui.Small, ui.Strong, sky, 2)
	}
}

// --- "Keep going?" and "Try again?" ---

// homeNote is a friend who went home: the question it asks.
type homeNote struct {
	name string
}

// falling says the party fell: "Try again?" is open.
func (g *game) falling() bool { return g.dungeon != nil && g.dungeon.phase == proto.DungeonFell }

// choosing says "Keep going?" is open.
func (g *game) choosing() bool {
	d := g.dungeon
	return d != nil && d.home != nil && (d.phase == proto.DungeonStart || d.phase == proto.DungeonFight || d.phase == proto.DungeonOpen)
}

// dungeonModal says a screen of a run that asks something is open: the
// clear screen, "Try again?" or "Keep going?".
func (g *game) dungeonModal() bool { return g.clearing() || g.falling() || g.choosing() }

// drawDungeonModal draws the run's screen that is open.
func (s *scene) drawDungeonModal(g *game) {
	switch {
	case g.clearing():
		s.drawDungeonClear(g)
	case g.falling():
		s.drawFell(g)
	case g.choosing():
		s.drawHome(g)
	}
}

// fellWords gives the words of "Try again?": the end dungeon's own.
func fellWords(id string) string {
	if isEnd(id) {
		return "The garden was too strong this time. Try again?"
	}
	return "So close! Try again?"
}

// drawFell draws "Try again?" over a scrim: the kind words, "Your loot is
// safe!", then Try again and Leave.
func (s *scene) drawFell(g *game) {
	k := s.hud
	d := g.dungeon
	k.Fill(ui.Scrim)
	const wide = 560
	words := fellWords(d.id)
	lines := ui.Wrap(words, wide-64, func(t string) float32 { return k.Measure(t, ui.Title, ui.Display) })
	h := float32(40) + float32(len(lines))*(float32(ui.Title)+8) + 24 + 40 + 32 + ui.ButtonHeight + 32
	r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - h) / 2, W: wide, H: h}
	k.Panel(r)
	y := r.Y + 40
	for _, line := range lines {
		k.Label(r.X+(r.W-k.Measure(line, ui.Title, ui.Display))/2, y, line, ui.Title, ui.Display, ui.Gold)
		y += float32(ui.Title) + 8
	}
	y += 24
	const safe = "Your loot is safe!"
	sw := k.Measure(safe, ui.Heading, ui.Strong)
	bx := r.X + (r.W-sw-44)/2
	drawBackpack(k.Scale(), bx, y, 32, ui.Gold)
	k.Label(bx+44, y+(32-float32(ui.Heading))/2, safe, ui.Heading, ui.Strong, ui.Text)
	by := r.Y + r.H - 32 - ui.ButtonHeight
	bw := float32(200)
	again := ui.Rect{X: r.X + r.W/2 - bw - 12, Y: by, W: bw, H: ui.ButtonHeight}
	leave := ui.Rect{X: r.X + r.W/2 + 12, Y: by, W: bw, H: ui.ButtonHeight}
	loop := func(box ui.Rect, ink color.RGBA) { drawLoop(k.Scale(), box, ink) }
	home := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconHome, ink) }
	if k.ButtonArt(again, "Try again", ui.Heading, ui.Primary, !g.busy(), 22, loop) {
		g.dungeonAgain()
	}
	if k.ButtonArt(leave, "Leave", ui.Heading, ui.Quiet, !g.busy(), 22, home) {
		g.leaveDungeon()
	}
}

// drawBackpack draws a backpack, side across, in design units.
func drawBackpack(scale, x, y, side float32, c color.RGBA) {
	rr := func(fx, fy, fw, fh, round float32, ink color.RGBA) {
		rl.DrawRectangleRounded(rl.NewRectangle((x+fx*side)*scale, (y+fy*side)*scale, fw*side*scale, fh*side*scale), round, 6, ink)
	}
	rl.DrawRing(rl.NewVector2((x+side*0.5)*scale, (y+side*0.22)*scale), side*0.1*scale, side*0.17*scale, 180, 360, 12, c)
	rr(0.16, 0.2, 0.68, 0.78, 0.4, c)
	rr(0.28, 0.56, 0.44, 0.3, 0.3, fadedBy(ui.Panel, 0.9))
	rr(0.28, 0.56, 0.44, 0.08, 0.3, c)
}

// drawHome draws "[Name] went home." with "Keep going?": Keep going
// closes it, Leave goes home too.
func (s *scene) drawHome(g *game) {
	k := s.hud
	d := g.dungeon
	k.Fill(ui.Scrim)
	const wide = 480
	h := float32(40+40+36+32) + ui.ButtonHeight + 32
	r := ui.Rect{X: (k.W() - wide) / 2, Y: (k.H() - h) / 2, W: wide, H: h}
	k.Panel(r)
	went := d.home.name + " went home."
	k.Label(r.X+(r.W-k.Measure(went, ui.Heading, ui.Strong))/2, r.Y+40, went, ui.Heading, ui.Strong, ui.Text)
	s.title(r.X+r.W/2, r.Y+40+40+24, "Keep going?")
	by := r.Y + r.H - 32 - ui.ButtonHeight
	bw := float32(190)
	keep := ui.Rect{X: r.X + r.W/2 - bw - 12, Y: by, W: bw, H: ui.ButtonHeight}
	leave := ui.Rect{X: r.X + r.W/2 + 12, Y: by, W: bw, H: ui.ButtonHeight}
	play := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconPlay, ink) }
	home := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconHome, ink) }
	if k.ButtonArt(keep, "Keep going", ui.Heading, ui.Primary, true, 20, play) {
		g.keepGoing()
	}
	if k.ButtonArt(leave, "Leave", ui.Heading, ui.Quiet, !g.busy(), 22, home) {
		g.leaveDungeon()
	}
}

// demoParty gives the game a party for a picture: Ann (the keeper), Bo
// and Cy, and Di invited. family gives Cy a sword and shield, as the
// keeper's, refused at the start; invited puts the keeper alone, with
// Bo's party asking them to join.
func demoParty(g *game, what string) {
	if d := g.dungeon; d != nil {
		d.winds, d.windsMost = 0, 0 // a party has no second winds
	}
	ann := proto.PartyKeeper{Who: me, Name: "Ann", Weapon: progress.SwordShield}
	bo := proto.PartyKeeper{Who: me + 1, Name: "Bo", Weapon: progress.Bow}
	cy := proto.PartyKeeper{Who: me + 2, Name: "Cy", Weapon: progress.EmberCenser}
	di := proto.PartyKeeper{Who: me + 3, Name: "Di", Weapon: progress.FireStaff, Invited: true}
	g.party = proto.Party{Members: []proto.PartyKeeper{ann, bo, cy}, Keepers: []proto.PartyKeeper{bo, cy, di}}
	switch what {
	case "party-family":
		g.party.Members[2].Weapon = progress.SwordShield
		g.partyNote = partyNote{note: proto.NoteFamily, who: [2]int{me, me + 2}}
	case "party-lesson": // with no weapon yet (quest_first.go)
		g.party.Members[0].Weapon = progress.NoWeapon
		g.progress.Character = progress.Newcomer()
		g.wield(progress.NoWeapon)
		g.quests.heard = true
	case "party-invited":
		bo.Invited, di.Invited = false, false
		g.party = proto.Party{Members: []proto.PartyKeeper{ann}, Invites: []proto.PartyKeeper{bo}, Keepers: []proto.PartyKeeper{bo, cy, di}}
	}
}
