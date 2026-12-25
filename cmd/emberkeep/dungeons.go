package main

import (
	"fmt"
	"image/color"
	"maps"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Dungeon runs (#324): the Guide's Dungeons page, the banners of a run,
// the clear screen and the leave question, and the props of a dungeon
// drawn in the world. The server runs the run and says where it is
// (DungeonState, DungeonNote, DungeonHaul, Prop); the game only shows it.
// See "Dungeons" in docs/ui.md.

// delving is the dungeon run the player is in.
type delving struct {
	run          int
	id           string
	phase        int
	room, rooms  int
	banners      []dungeonBanner // showing, then waiting their turn
	haul         proto.DungeonHaul
	hauled       bool
	clearAt      float64    // when the clear screen opened, in this game's seconds
	body         sparring   // going down and getting up, as in Sparring
	lockedBefore bool       // the door's words have shown in this run
	boss         *bossShown // the boss or mini-boss whose bar shows (#325), or nil
	// #326: the second winds left of a keeper alone, of windsMost; the
	// friend who went home, while "Keep going?" asks; how far each
	// downed keeper is helped up; and whether the keeper's own down ends
	// by a second wind.
	winds, windsMost int
	home             *homeNote
	revives          map[int]reviveShown
	wind             bool
}

// The banners of a run.
type dungeonBannerKind int

const (
	dungeonStartBanner dungeonBannerKind = iota + 1 // the dungeon's name and line
	dungeonLocked                                   // "Beat the enemies to open the door!", then only the lock
	dungeonOpen                                     // "Door open!"
	dungeonChest                                    // "A chest!"
	dungeonChallenge                                // "Challenge done! <name>"
	dungeonWonBanner                                // "Dungeon clear!"
	dungeonSay                                      // the end boss's words (#325)
	wardEnter                                       // a ward of the Keep: its name and levels (#443)
	wardHome                                        // "You woke by the hearth" after a fall in a ward
	homeKeepRose                                    // the Home Keep's new stage: its name (#549)
)

// The pictures of a dungeonSay banner.
const (
	artNone = iota
	artBoss
	artThorn
	artBlossom
	artWeak
	artEmber
	artWind // a hearth ember: "Second wind!" (#326)
	artBack // a loop: "Back to the last room you cleared!"
)

// dungeonBanner is a banner and when it shows, in this game's seconds.
type dungeonBanner struct {
	kind      dungeonBannerKind
	first     bool   // a locked door's words show
	challenge string // the challenge done
	say       string // a dungeonSay's words, and its picture
	short     string // its words where the whole do not fit, if any (#340)
	line      string // a ward's second line: its levels (#443)
	art       int
	at        float64
}

// bannerSpan is how long a banner shows, from its slide in to its fade.
const bannerSpan = bannerIn + bannerHold + bannerOut

// maxBanners is the most banners a run keeps waiting. A five-room run can
// say its start, a lock in each room and another after each of its two
// chests, four open doors, its challenge and its win: sixteen banners.
const maxBanners = 16

// dungeonTier gives the dungeons the game shows: the built-in ones, as
// the server plays them.
func dungeonTier() *dungeon.Tier { return dungeon.Built() }

// dungeonHears takes a dungeon event. It reports whether it was one.
func (g *game) dungeonHears(e proto.Event) bool {
	switch e := e.(type) {
	case proto.DungeonState:
		g.dungeonState(e)
	case proto.DungeonNote:
		g.dungeonNote(e)
	case proto.DungeonHaul:
		if g.dungeon != nil {
			g.dungeon.haul, g.dungeon.hauled = e, true
		}
	case proto.Deeds:
		g.deeds = e.Deeds
	case proto.Boss:
		g.bossHears(e)
	case proto.Prop:
		if e.Kind < int(dungeon.Pane) || e.Kind >= int(dungeon.PropKinds) || !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) ||
			g.at.realm != proto.Dungeon {
			return true
		}
		if g.props == nil {
			g.props = map[int]proto.Prop{}
		}
		g.props[e.ID] = e
	default:
		return false
	}
	return true
}

// dungeonState takes where the run is.
func (g *game) dungeonState(e proto.DungeonState) {
	if e.Phase < proto.DungeonOff || e.Phase > proto.DungeonFell || !finite(e.From, e.Until) || e.Winds < 0 || e.Winds > e.WindsMost || e.WindsMost > 9 ||
		e.Rooms < 0 || e.Rooms > dungeon.MaxRooms || e.Room < 0 || e.Room >= max(1, e.Rooms) {
		return
	}
	if e.Phase == proto.DungeonOff || e.Run <= 0 {
		g.dungeon = nil
		return
	}
	d := g.dungeon
	if d == nil || d.run != e.Run {
		d = &delving{run: e.Run, id: e.Dungeon}
		g.dungeon = d
		g.friends = nil // each friend's health comes with the run
	}
	d.winds, d.windsMost = e.Winds, e.WindsMost
	g.sclock.hear(g.now(), e.From)
	from := g.sclock.local(e.From)
	was := d.phase
	d.phase, d.room, d.rooms = e.Phase, e.Room, e.Rooms
	switch {
	case was == proto.DungeonFell && e.Phase != proto.DungeonFell:
		// Try again sends Up for every keeper before the room's new state.
		// Those Ups place the keepers, but are not friend revives: do not
		// carry their getting-up marks or "Up you get!" into the retry.
		d.body = sparring{}
		d.revives = nil
		d.wind = false
	case e.Phase == proto.DungeonStart && was != proto.DungeonStart:
		d.show(dungeonBanner{kind: dungeonStartBanner, at: from})
	case e.Phase == proto.DungeonWon && was != proto.DungeonWon:
		d.show(dungeonBanner{kind: dungeonWonBanner, at: from})
	case e.Phase == proto.DungeonClear && was != proto.DungeonClear,
		e.Phase == proto.DungeonFell && was != proto.DungeonFell:
		d.clearAt = g.now()
		d.home = nil
		g.fight.PutAway()
		if g.at.menu {
			g.closeMenu()
		}
		// Character, Inventory and Talents can be open during the run.
		// Dungeon Clear and the fallen-party screen take over when they
		// arrive from the server.
		if g.rpg.open != rpgNone {
			g.closeRPG()
		}
	}
}

// dungeonNote takes a note of the run: a banner.
func (g *game) dungeonNote(e proto.DungeonNote) {
	if g.partyNoteHears(e) {
		return // the party page's (#326)
	}
	d := g.dungeon
	if d == nil || !finite(e.At) {
		return
	}
	g.sclock.hear(g.now(), e.At)
	at := g.sclock.local(e.At)
	switch e.Note {
	case proto.NoteLocked:
		d.show(dungeonBanner{kind: dungeonLocked, first: e.First, at: at})
	case proto.NoteOpen:
		d.show(dungeonBanner{kind: dungeonOpen, at: at})
	case proto.NoteChest:
		d.show(dungeonBanner{kind: dungeonChest, at: at})
	case proto.NoteChallenge:
		if challengeName(e.Challenge) != "" {
			d.show(dungeonBanner{kind: dungeonChallenge, challenge: e.Challenge, at: at})
		}
	case proto.NoteHome:
		name := e.Name
		if name == "" {
			name = "A friend"
		}
		d.home = &homeNote{name: name}
		// "Keep going?" takes over the run when a friend goes home.
		if g.rpg.open != rpgNone {
			g.closeRPG()
		}
	case proto.NoteWind:
		d.show(dungeonBanner{kind: dungeonSay, say: "Second wind!", art: artWind, at: at})
	case proto.NoteBack:
		d.show(dungeonBanner{kind: dungeonSay, say: "Back to the last room you cleared!", art: artBack, at: at})
	default:
		if say, art, ok := bossWords(e.Note); ok {
			d.show(dungeonBanner{kind: dungeonSay, say: say, short: bossShort(e.Note), art: art, at: at})
		}
	}
}

// bossWords gives the words and the picture of the end boss's banners
// (#325).
func bossWords(note int) (say string, art int, ok bool) {
	switch note {
	case proto.NoteBoss:
		return "Nature Elemental", artBoss, true
	case proto.NoteThorns:
		return "Thorns!", artThorn, true
	case proto.NoteBlossom:
		return "Blossom!", artBlossom, true
	case proto.NoteWeak:
		return "Hit the Nature Elemental while it glows for ×2 damage!", artWeak, true
	case proto.NoteMend:
		return "It's healing!", artBlossom, true
	case proto.NoteCalmed:
		return "Nature Elemental calmed!", artNone, true
	case proto.NoteEmber:
		return "You got the Spring Ember!", artEmber, true
	}
	return "", 0, false
}

// bossShort gives the short words of an end boss's banner, for a window
// too narrow for the whole (#340), or "" for none.
func bossShort(note int) string {
	if note == proto.NoteWeak {
		return "Hit it while it glows!"
	}
	return ""
}

// show puts a banner after those already showing or waiting. A locked
// door's lock does not wait: it shows only while it is news.
func (d *delving) show(b dungeonBanner) {
	if n := len(d.banners); n > 0 {
		last := d.banners[n-1]
		if b.kind == dungeonLocked && last.kind == dungeonLocked {
			return
		}
		b.at = max(b.at, last.at+bannerSpan)
	}
	if len(d.banners) < maxBanners {
		d.banners = append(d.banners, b)
	}
}

// pass drops the banners that have shown.
func (d *delving) pass(now float64) {
	keep := d.banners[:0]
	for _, b := range d.banners {
		if now < b.at+bannerSpan {
			keep = append(keep, b)
		}
	}
	d.banners = keep
}

// challengeName gives the name of a challenge of the built-in tiers, or
// "".
func challengeName(id string) string {
	for _, t := range gameTiers {
		for i := range t.Challenges {
			if t.Challenges[i].ID == id {
				return t.Challenges[i].Name
			}
		}
	}
	return ""
}

// clearing says the clear screen is open.
func (g *game) clearing() bool { return g.dungeon != nil && g.dungeon.phase == proto.DungeonClear }

// --- What the player does ---

// dungeonWhy says why a dungeon cannot be started now, or "".
func (g *game) dungeonWhy() string {
	switch {
	case g.at.realm == proto.Dungeon:
		return "Not inside a dungeon!"
	case g.spar != nil:
		return "Not while fighting!"
	}
	return ""
}

// goDungeon asks the server to start a run of a dungeon. Home is where the
// player leaves the land: tell the server where they stand now.
func (g *game) goDungeon(id string) {
	if g.busy() || g.dungeonWhy() != "" {
		return
	}
	g.tellHere()
	g.tell(proto.DungeonAct{Act: proto.DungeonGo, ID: id})
	g.at.asked, g.at.going = 1e-9, proto.Dungeon
	g.closeMenu()
}

// dungeonAgain asks for a new run of the same dungeon, from the clear
// screen, or to try the room again when the party fell (#326): that is no
// journey, the keeper stays in the run's world.
func (g *game) dungeonAgain() {
	if g.busy() {
		return
	}
	if g.falling() {
		g.tell(proto.DungeonAct{Act: proto.DungeonAgain})
		return
	}
	if !g.clearing() {
		return
	}
	g.tell(proto.DungeonAct{Act: proto.DungeonAgain})
	g.at.asked, g.at.going = 1e-9, proto.Dungeon
	g.settle()
}

// leaveDungeon asks to go home from the dungeon, to where the player left
// the land.
func (g *game) leaveDungeon() {
	if g.busy() || g.at.realm != proto.Dungeon {
		return
	}
	g.tell(proto.DungeonAct{Act: proto.DungeonLeave})
	g.at.asked, g.at.going = 1e-9, proto.Land
	g.closeMenu()
}

// tellHere tells the server where the player stands now.
func (g *game) tellHere() {
	aim := g.aimYaw()
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.turned, Aim: aim})
	g.reported, g.reportedYaw, g.reportedAim = g.player.Pos, g.turned, aim
}

// levelsWords gives the words of a level band.
func levelsWords(l [2]int) string { return fmt.Sprintf("Best for levels %d–%d", l[0], l[1]) }

// --- The Guide's Dungeons page ---

const (
	dungeonCardPad = 12
	dungeonGoWide  = 104
)

// drawDungeonsPage draws the Dungeons page from y: the tier's title, a
// card for each dungeon with its Go, and the end dungeon's card, locked
// until each dungeon has been cleared once.
func (s *scene) drawDungeonsPage(g *game, x, y, wide, bottom float32) {
	k := s.hud
	if g.guide.party != "" {
		s.drawPartyPage(g, x, y, wide, bottom, g.guide.party) // #326
		return
	}
	t := dungeonTier()
	k.Label(x, y, t.Title, ui.Heading, ui.Strong, ui.Gold)
	y += float32(ui.Heading) + 8
	why := g.dungeonWhy()
	if why != "" {
		k.Label(x, y, why, ui.Small, ui.Strong, ui.TextDim)
		y += float32(ui.Small) + 10
	}
	textW := wide - 2*dungeonCardPad - dungeonGoWide - dungeonCardPad
	measure := func(t string) float32 { return k.Measure(t, ui.Small, ui.Plain) }
	for _, d := range t.Dungeons {
		lines := ui.Wrap(d.Line, textW, measure)
		h := float32(dungeonCardPad*2+ui.Body+6+ui.Small+4) + float32(len(lines))*(float32(ui.Small)+4)
		r := ui.Rect{X: x, Y: y, W: wide, H: h}
		k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
		nx := r.X + dungeonCardPad
		k.Label(nx, r.Y+dungeonCardPad, d.Name, ui.Body, ui.Strong, ui.Gold)
		if g.deeds.HasCleared(d.ID) {
			// Cleared once: a gold star after the name.
			cx := nx + k.Measure(d.Name, ui.Body, ui.Strong) + 14
			drawStar(k.Scale(), cx, r.Y+dungeonCardPad+float32(ui.Body)/2, 8, ui.Gold)
		}
		ly := r.Y + dungeonCardPad + float32(ui.Body) + 6
		for _, line := range lines {
			k.Label(nx, ly, line, ui.Small, ui.Plain, ui.Text)
			ly += float32(ui.Small) + 4
		}
		k.Label(nx, ly, levelsWords(d.Levels), ui.Small, ui.Strong, ui.TextDim)
		// The dungeons are equals: none is the main button (#542).
		play := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconPlay, ink) }
		goAt := ui.Rect{X: r.X + r.W - dungeonCardPad - dungeonGoWide, Y: r.Y + (h-ui.ButtonHeight)/2, W: dungeonGoWide, H: ui.ButtonHeight}
		if k.ButtonArt(goAt, "Go", ui.Heading, ui.Quiet, why == "" && !g.busy(), 20, play) {
			g.guide.party, g.partyNote = d.ID, partyNote{} // "Your Party" first (#326)
		}
		y += h + 8
	}
	// The end dungeon (#325): locked until each dungeon is cleared once,
	// then a card with its Go.
	end := t.End
	open := t.EndOpen(g.deeds)
	h := float32(dungeonCardPad*2 + ui.Body + 6 + ui.Small)
	r := ui.Rect{X: x, Y: y, W: wide, H: h}
	nx := r.X + dungeonCardPad
	if !open {
		k.Box(r, ui.Well, ui.Border, ui.BorderWidth)
		k.Icon(nx, r.Y+(h-24)/2, 24, ui.IconLock, ui.TextDim)
		nx += 24 + 10
		k.Label(nx, r.Y+dungeonCardPad, end.Name, ui.Body, ui.Strong, ui.TextDim)
		k.Label(nx, r.Y+dungeonCardPad+float32(ui.Body)+6, end.Locked, ui.Small, ui.Strong, ui.Text)
		return
	}
	lines := ui.Wrap(end.Line, textW, measure)
	h = float32(dungeonCardPad*2+ui.Body+6+ui.Small+4) + float32(len(lines))*(float32(ui.Small)+4)
	r.H = h
	k.Box(r, ui.PanelRaised, ui.Gold, ui.BorderWidth)
	k.Label(nx, r.Y+dungeonCardPad, end.Name, ui.Body, ui.Strong, ui.Gold)
	if g.deeds.HasCleared(end.ID) {
		cx := nx + k.Measure(end.Name, ui.Body, ui.Strong) + 14
		drawStar(k.Scale(), cx, r.Y+dungeonCardPad+float32(ui.Body)/2, 8, ui.Gold)
	}
	ly := r.Y + dungeonCardPad + float32(ui.Body) + 6
	for _, line := range lines {
		k.Label(nx, ly, line, ui.Small, ui.Plain, ui.Text)
		ly += float32(ui.Small) + 4
	}
	k.Label(nx, ly, levelsWords(end.Levels), ui.Small, ui.Strong, ui.TextDim)
	play := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconPlay, ink) }
	goAt := ui.Rect{X: r.X + r.W - dungeonCardPad - dungeonGoWide, Y: r.Y + (h-ui.ButtonHeight)/2, W: dungeonGoWide, H: ui.ButtonHeight}
	if k.ButtonArt(goAt, "Go", ui.Heading, ui.Quiet, g.endWhy() == "" && !g.busy(), 20, play) {
		g.guide.party, g.partyNote = end.ID, partyNote{}
	}
}

// --- Over the world ---

// drawDungeonOver draws what a run shows over the world: the marks over
// friends who are down, the banner showing and "Up you get!".
func (s *scene) drawDungeonOver(g *game, cam *flycam.Camera) {
	d := g.dungeon
	if d == nil {
		return
	}
	now, still := g.now(), g.settings.ReducedMotion
	d.pass(now)
	if cam != nil {
		s.drawFallen(g, cam)
		s.drawReviveMarks(g, cam) // #326
	}
	s.drawBossBar(g)
	for _, b := range d.banners {
		if now >= b.at {
			s.drawDungeonBanner(g, b, now, still)
			break
		}
	}
	// Down in a dungeon (#326): "Hang on!" while down; "Up you get!" when
	// a friend helped them up ("Second wind!" is a banner).
	if d.body.wasDowned {
		alpha := upLook(now, d.body.downAt, d.body.upAt)
		switch {
		case d.body.downed:
			s.drawHangOn(g, alpha)
		case !d.wind:
			s.drawUpYouGet(alpha)
		}
	}
}

// drawDungeonBanner draws a banner of a run at the top of the screen.
func (s *scene) drawDungeonBanner(g *game, b dungeonBanner, now float64, still bool) {
	alpha, above := bannerLook(now-b.at, still)
	if alpha <= 0 {
		return
	}
	k := s.hud
	var (
		title, line string
		ink         = ui.Cream
		icon        func(x, y float32, c color.RGBA)
	)
	iconOf := func(i ui.Icon) func(x, y float32, c color.RGBA) {
		return func(x, y float32, c color.RGBA) { k.Icon(x, y, 40, i, c) }
	}
	switch b.kind {
	case dungeonStartBanner:
		if d := dungeonOf(g.dungeon.id); d != nil {
			title, line, ink = d.Name, d.Line, ui.Gold
		}
	case dungeonLocked:
		icon = iconOf(ui.IconLock)
		if b.first {
			title = "Beat the enemies to open the door!"
		}
	case dungeonOpen:
		title, icon = "Door open!", iconOf(ui.IconDoor)
	case dungeonChest:
		title = "A chest!"
		icon = func(x, y float32, c color.RGBA) { drawChestIcon(k.Scale(), x, y, 40, c) }
	case dungeonChallenge:
		title, icon, ink = "Challenge done! "+challengeName(b.challenge), iconOf(ui.IconFlag), ui.Gold
	case dungeonWonBanner:
		title, ink = "Dungeon clear!", ui.Gold
		icon = func(x, y float32, c color.RGBA) { drawStar(k.Scale(), x+20, y+20, 18, c) }
	case wardEnter, homeKeepRose:
		title, line, ink = b.say, b.line, ui.Gold
	case wardHome:
		title = "You woke by the hearth"
		icon = func(x, y float32, c color.RGBA) { drawHearthEmber(k.Scale(), x, y, 40, float32(c.A)/255) }
	case dungeonSay:
		title, ink = b.say, ui.Cream
		sc := k.Scale()
		switch b.art {
		case artBoss:
			ink = ui.Gold
			icon = func(x, y float32, c color.RGBA) { drawRootIcon(sc, x+4, y+4, 32, fadedBy(rootInk, float32(c.A)/255)) }
		case artThorn:
			icon = func(x, y float32, c color.RGBA) { drawThornIcon(sc, x+4, y+4, 32, fadedBy(thornInk, float32(c.A)/255)) }
		case artBlossom:
			icon = func(x, y float32, c color.RGBA) {
				drawBlossomIcon(sc, x, y, 40, fadedBy(blossomInk, float32(c.A)/255), fadedBy(ui.Cream, float32(c.A)/255))
			}
		case artWeak:
			ink = ui.Gold
			icon = func(x, y float32, c color.RGBA) {
				rl.DrawCircleV(rl.NewVector2((x+20)*sc, (y+20)*sc), 16*sc, c)
				rl.DrawCircleV(rl.NewVector2((x+20)*sc, (y+20)*sc), 8*sc, fadedBy(ui.Cream, float32(c.A)/255))
			}
		case artEmber:
			ink = ui.Gold
			icon = func(x, y float32, c color.RGBA) { drawSpringEmber(sc, x, y, 40, float64(c.A)/255) }
		case artWind:
			ink = ui.Gold
			icon = func(x, y float32, c color.RGBA) { drawHearthEmber(sc, x, y, 40, float32(c.A)/255) }
		case artBack:
			icon = func(x, y float32, c color.RGBA) { drawLoop(sc, ui.Rect{X: x + 4, Y: y + 4, W: 32, H: 32}, c) }
		default:
			ink = ui.Gold
			icon = func(x, y float32, c color.RGBA) { drawStar(sc, x+20, y+20, 18, c) }
		}
	}
	if b.short != "" && bannerWidth(1, k.Measure(title, ui.Title, ui.Strong), 0) > k.W()-80 {
		title = b.short // the whole words do not fit
	}
	size := bannerTitle
	if line != "" || k.Measure(title, size, ui.Strong) > k.W()-200 {
		size = ui.Title
	}
	tw := k.Measure(title, size, ui.Strong)
	lw := k.Measure(line, ui.Body, ui.Strong)
	icons := 0
	if icon != nil {
		icons = 1
	}
	w := max(bannerWidth(icons, tw, 0), lw+48)
	if title == "" {
		w = 2*12 + 40 // the lock alone
	}
	h := float32(bannerTall)
	if line != "" {
		h += float32(ui.Body) + 8
	}
	r := ui.Rect{X: (k.W() - w) / 2, Y: bannerTop - above + g.bannerDrop(), W: w, H: h}
	if _, y := frame0(k.W(), k.H()); y < 0 {
		r.Y += y // a short window: keep the banner near the top
	}
	k.Box(r, fadedBy(ui.Panel, alpha), fadedBy(ui.Border, alpha), ui.BorderWidth)
	x := r.X + 24
	if title == "" {
		x = r.X + 12
	}
	if icon != nil {
		icon(x, r.Y+(bannerTall-40)/2, fadedBy(ui.Gold, alpha))
		x += 40 + 16
	}
	if title == "" {
		return
	}
	if line != "" {
		x = r.X + (r.W-tw)/2
	}
	k.Label(x, r.Y+(bannerTall-float32(size))/2, title, size, ui.Strong, fadedBy(ink, alpha))
	if line != "" {
		k.Label(r.X+(r.W-lw)/2, r.Y+bannerTall-8, line, ui.Body, ui.Strong, fadedBy(ui.Text, alpha))
	}
}

// drawChestIcon draws a chest, d across, in design units: a box with a
// lid and a gold clasp.
func drawChestIcon(scale, x, y, d float32, c color.RGBA) {
	r := func(fx, fy, fw, fh float32, ink color.RGBA) {
		rl.DrawRectangleRec(rl.NewRectangle((x+fx*d)*scale, (y+fy*d)*scale, fw*d*scale, fh*d*scale), ink)
	}
	wood := color.RGBA{0x8A, 0x5A, 0x32, c.A}
	r(0.08, 0.3, 0.84, 0.62, wood)
	r(0.08, 0.2, 0.84, 0.16, color.RGBA{0xA8, 0x70, 0x40, c.A})
	r(0.08, 0.42, 0.84, 0.06, c)
	r(0.42, 0.36, 0.16, 0.2, c)
}

// --- The clear screen ---

// toastXP is a clear screen row of XP: a star.
const toastXP toastKind = 100

const (
	clearWide = 600
	clearRow  = 34
	clearLine = 20 // a line of the pointer to where the loot went (#338)
)

// clearPointer is the clear screen's pointer to where the loot went, a
// line each (#338).
var clearPointer = [...]string{
	"Gear and materials go to your Inventory [I].",
	"Character [P] shows the gear you wear.",
	"Craft at the Hearth.",
}

// clearGo is a button of the clear screen's second row: where to look at
// the loot (#338).
type clearGo int

const (
	goInventory clearGo = iota // "Open Inventory": gear or materials came
	goCharacter                // "Open Character": gear came
	goHearth                   // "Visit Hearth": always
)

// clearGoes gives the second row's buttons for what the run gave.
func clearGoes(h proto.DungeonHaul) []clearGo {
	var out []clearGo
	if !h.Found.Empty() {
		out = append(out, goInventory)
	}
	if len(h.Found.Pieces) > 0 {
		out = append(out, goCharacter)
	}
	return append(out, goHearth)
}

// clearGoWords are the second row's buttons' words.
var clearGoWords = [...]string{goInventory: "Open Inventory", goCharacter: "Open Character", goHearth: "Visit Hearth"}

// useClearGo does what a second-row button says. Inventory and Character
// open over the clear screen, Inventory on the loot, and Esc goes back to it; the
// Hearth is at home, so Visit Hearth leaves and opens it there.
func (g *game) useClearGo(b clearGo) {
	switch b {
	case goInventory:
		g.openRPG(rpgInventory)
		g.rpg.gear = lootView(g.dungeon.haul.Found)
		g.rpg.waitDraw = true
	case goCharacter:
		g.openRPG(rpgCharacter)
		g.rpg.waitDraw = true
	case goHearth:
		g.leaveDungeon()
		g.hearthNext = true
	}
}

// lootView is the Inventory's view of what was found: the gear of the
// first piece's slot ("Show all" lists the rest), else all of it, with
// the materials beside.
func lootView(f gear.Found) gearView {
	if len(f.Pieces) == 0 {
		return gearView{}
	}
	return gearView{only: true, slot: f.Pieces[0].Slot}
}

// visitHearth opens the Hearth asked for by Visit Hearth once the keeper is
// home and the land is drawn. Anything else ends the wait.
func (g *game) visitHearth(loaded bool) {
	if !g.hearthNext || g.busy() || !loaded {
		return
	}
	g.hearthNext = false
	if g.at.realm == proto.Land {
		g.openHearthMenu()
	}
}

// clearRows gives the clear screen's rows: XP, Ember Essence, each
// material, then each piece of gear, in the copy's order.
func clearRows(t *gear.Tuning, h proto.DungeonHaul) (out []toast) {
	out = append(out, toast{kind: toastXP, words: fmt.Sprintf("+%d XP", h.XP)})
	out = append(out, toast{kind: toastEssence, words: fmt.Sprintf("+%d Ember Essence", h.Found.Essence)})
	for _, m := range t.Materials {
		if n := h.Found.Materials[m.ID]; n > 0 {
			out = append(out, toast{kind: toastMaterial, words: fmt.Sprintf("+%d %s", n, m.Name)})
		}
	}
	for _, p := range h.Found.Pieces {
		out = append(out, toast{kind: toastPiece, words: "", piece: p})
	}
	if h.Found.Fragments > 0 {
		out = append(out, toast{kind: toastFragment, words: fragments(h.Found.Fragments)})
	}
	if h.Found.Embers > 0 { // the end boss's (#325)
		out = append(out, toast{kind: toastEmber, words: fmt.Sprintf("+%d Spring Ember", h.Found.Embers)})
	}
	return out
}

// drawDungeonClear draws "Dungeon clear!" over a scrim: what the run gave,
// then Again and Leave.
func (s *scene) drawDungeonClear(g *game) {
	k := s.hud
	d := g.dungeon
	k.Fill(ui.Scrim)
	t := gear.Built()
	rows := clearRows(t, d.haul)
	goes := clearGoes(d.haul)
	fits := max(3, int((k.H()-260-float32(len(clearPointer))*clearLine-12-ui.ButtonHeight-12)/clearRow))
	more := 0
	if len(rows) > fits {
		more = len(rows) - (fits - 1)
		rows = rows[:fits-1]
	}
	shown := len(rows)
	if more > 0 {
		shown++
	}
	h := float32(40+40+24) + float32(shown)*clearRow + 12 + float32(len(clearPointer))*clearLine + 24 + ui.ButtonHeight + 12 + ui.ButtonHeight + 32
	r := ui.Rect{X: (k.W() - clearWide) / 2, Y: (k.H() - h) / 2, W: clearWide, H: h}
	k.Panel(r)
	s.title(r.X+r.W/2, r.Y+40, "Dungeon clear!")
	if dd := dungeonOf(d.id); dd != nil {
		k.Label(r.X+(r.W-k.Measure(dd.Name, ui.Body, ui.Strong))/2, r.Y+68, dd.Name, ui.Body, ui.Strong, ui.TextDim)
	}
	y := r.Y + 104
	x := r.X + 72
	for _, row := range rows {
		s.drawClearIcon(row.kind, x, y+(clearRow-24)/2-4, 24)
		if row.kind == toastPiece {
			s.drawNamed(x+36, y+(clearRow-float32(ui.Heading))/2-4, "", t, row.piece, ui.Heading, ui.Strong)
		} else {
			k.Label(x+36, y+(clearRow-float32(ui.Heading))/2-4, row.words, ui.Heading, ui.Strong, ui.Text)
		}
		y += clearRow
	}
	if more > 0 {
		k.Label(x+36, y+(clearRow-float32(ui.Body))/2-4, fmt.Sprintf("+%d more", more), ui.Body, ui.Strong, ui.TextDim)
		y += clearRow
	}
	// Where the loot went (#338).
	y += 12
	for _, line := range clearPointer {
		k.Label(r.X+(r.W-k.Measure(line, ui.Small, ui.Strong))/2, y, line, ui.Small, ui.Strong, ui.Cream)
		y += clearLine
	}
	// A menu opened from here is over the screen: its buttons wait.
	can := !g.busy() && g.rpg.open == rpgNone
	by := r.Y + r.H - 32 - ui.ButtonHeight - 12 - ui.ButtonHeight
	bw := float32(200)
	again := ui.Rect{X: r.X + r.W/2 - bw - 12, Y: by, W: bw, H: ui.ButtonHeight}
	leave := ui.Rect{X: r.X + r.W/2 + 12, Y: by, W: bw, H: ui.ButtonHeight}
	loop := func(box ui.Rect, ink color.RGBA) { drawLoop(k.Scale(), box, ink) }
	home := func(box ui.Rect, ink color.RGBA) { k.Icon(box.X, box.Y, box.W, ui.IconHome, ink) }
	if k.ButtonArt(again, "Again", ui.Heading, ui.Primary, can, 22, loop) {
		g.dungeonAgain()
	}
	if k.ButtonArt(leave, "Leave", ui.Heading, ui.Quiet, can, 22, home) {
		g.leaveDungeon()
	}
	gw := (r.W - 48 - 2*12) / 3 // room for all three
	gx := r.X + (r.W-float32(len(goes))*gw-float32(len(goes)-1)*12)/2
	for i, b := range goes {
		box := ui.Rect{X: gx + float32(i)*(gw+12), Y: by + ui.ButtonHeight + 12, W: gw, H: ui.ButtonHeight}
		if k.ButtonArt(box, clearGoWords[b], ui.Body, ui.Quiet, can, 0, nil) {
			g.useClearGo(b)
		}
	}
	// Notes from the last foe can outlive the short DungeonWon phase. Keep
	// drawing them over the clear screen, in their queued order (#325: the
	// Nature Elemental's calmed and Spring Ember banners).
	s.drawDungeonOver(g, nil)
}

// drawClearIcon draws a row's icon on the clear screen: XP's star, or the
// loot's own.
func (s *scene) drawClearIcon(kind toastKind, x, y, side float32) {
	if kind == toastXP {
		drawStar(s.hud.Scale(), x+side/2, y+side/2, side/2, ui.Gold)
		return
	}
	s.drawLootIcon(kind, x, y, side, 1)
}

// drawLoop draws a loop arrow in a box: a ring open at the top right,
// with its head.
func drawLoop(scale float32, box ui.Rect, c color.RGBA) {
	cx, cy := (box.X+box.W/2)*scale, (box.Y+box.H/2)*scale
	outer := box.W / 2 * scale
	rl.DrawRing(rl.NewVector2(cx, cy), outer*0.62, outer, 20, 320, 24, c)
	tip := rl.NewVector2(cx+outer*0.2, cy-outer*1.05)
	a := rl.NewVector2(cx+outer*0.2, cy-outer*0.25)
	b := rl.NewVector2(cx+outer*0.85, cy-outer*0.65)
	rl.DrawTriangle(tip, a, b, c)
	rl.DrawTriangle(tip, b, a, c)
}

// --- Props in the world ---

// The props' colours: glass is pale and see-through.
var (
	glassInk  = color.RGBA{0xCF, 0xEE, 0xF2, 0x55}
	frameInk  = color.RGBA{0x6E, 0x55, 0x3A, 0xFF}
	brokenInk = color.RGBA{0xCF, 0xEE, 0xF2, 0x99}
	capHalo   = color.RGBA{0x7C, 0xF0, 0xD8, 0x48}
	litHalo   = color.RGBA{0xFF, 0xD2, 0x7A, 0x50}
	woodInk   = color.RGBA{0x8A, 0x5A, 0x32, 0xFF}
	lidInk    = color.RGBA{0xA8, 0x70, 0x40, 0xFF}
	claspInk  = color.RGBA{0xD9, 0xA4, 0x41, 0xFF}
)

// flowerPieces are what grows where the server puts a flower, picked by
// the flower's place: a block of blooms, as in the meadows.
var flowerPieces = [...]string{"hearthyard_blooms_gold", "hearthyard_blooms_red", "hearthyard_blooms_violet", "hearthyard_blooms_white"}

// coldFrame reports whether a pane is a cold frame in a bed: those look
// along z, and the panes of the walls along x.
func coldFrame(p proto.Prop) bool {
	return dungeon.PropKind(p.Kind) == dungeon.Pane && math.Abs(math.Sin(p.Yaw)) > 0.7
}

// dungeonPieces gives the props that are pieces, in the order of their
// ids: the flowers, the glowcaps, the lanterns and the cold frames.
func dungeonPieces(props map[int]proto.Prop) []setPiece {
	var out []setPiece
	for _, id := range slices.Sorted(maps.Keys(props)) {
		p := props[id]
		t := setPiece{at: p.Pos, turn: int(math.Abs(p.Pos[0]*7+p.Pos[2]*5)) % 4}
		switch dungeon.PropKind(p.Kind) {
		case dungeon.Lantern:
			t.name, t.out = "trees_lantern", p.State == 0
		case dungeon.Glowcap:
			t.name = "halls_glowcap"
		case dungeon.Flower:
			// Beds of one colour, some blocks wide, and not one in each.
			bed := propHash(int(p.Pos[0])/4, int(p.Pos[2])/4)
			t.name, t.middle = flowerPieces[bed%uint32(len(flowerPieces))], true
		case dungeon.Pane:
			if !coldFrame(p) {
				continue
			}
			t.name, t.turn = "halls_cold_frame", 0
			if p.State != 0 {
				t.name = "halls_cold_frame_broken"
			}
		default:
			continue
		}
		out = append(out, t)
	}
	return out
}

// propHash mixes a place into 32 bits.
func propHash(x, z int) uint32 {
	h := uint32(x)*0x9e3779b1 ^ uint32(z)*0x85ebca6b
	h ^= h >> 15
	h *= 0x2c1b3c6d
	return h ^ h>>12
}

// drawDungeonProps draws a dungeon's props in the 3D scene.
func (s *scene) drawDungeonProps(lens rl.Camera3D, props map[int]proto.Prop) {
	s.dpieces.draw(dungeonPieces(props))
	v := func(x, y, z float64) rl.Vector3 { return rl.NewVector3(float32(x), float32(y), float32(z)) }
	for _, p := range props {
		if dungeon.PropKind(p.Kind) != dungeon.Chest {
			continue
		}
		x, y, z := p.Pos[0], p.Pos[1], p.Pos[2]
		rl.DrawCube(v(x, y+0.3, z), 0.9, 0.6, 0.6, woodInk)
		if p.State == 0 {
			rl.DrawCube(v(x, y+0.66, z), 0.94, 0.14, 0.64, lidInk)
		} else {
			rl.DrawCube(v(x, y+0.95, z+0.3), 0.94, 0.6, 0.1, lidInk) // the lid is up
		}
		rl.DrawCube(v(x, y+0.45, z-0.31), 0.16, 0.2, 0.04, claspInk)
	}
	// Glass after what is solid, so what is behind it shows through.
	for _, p := range props {
		if dungeon.PropKind(p.Kind) != dungeon.Pane || coldFrame(p) {
			continue
		}
		x, y, z := p.Pos[0], p.Pos[1], p.Pos[2]
		const wide, tall = 2.6, 3.0
		if p.State != 0 {
			// Broken: the frame, and a shard or two at its foot.
			rl.DrawCubeWires(v(x, y+tall/2, z), 0.08, tall, wide, frameInk)
			rl.DrawCube(v(x+0.2, y+0.04, z+0.1), 0.3, 0.04, 0.2, brokenInk)
			rl.DrawCube(v(x-0.3, y+0.04, z-0.2), 0.2, 0.04, 0.25, brokenInk)
			continue
		}
		rl.DrawCube(v(x, y+tall/2, z), 0.08, tall, wide, glassInk)
		rl.DrawCubeWires(v(x, y+tall/2, z), 0.08, tall, wide, frameInk)
	}
	// The soft light in the air round what glows.
	tex := s.glow()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	for _, p := range props {
		at := v(p.Pos[0], p.Pos[1]+0.45, p.Pos[2])
		switch {
		case dungeon.PropKind(p.Kind) == dungeon.Glowcap:
			rl.DrawBillboard(lens, tex, at, 1.7, capHalo)
		case dungeon.PropKind(p.Kind) == dungeon.Lantern && p.State != 0:
			rl.DrawBillboard(lens, tex, at, 1.7, litHalo)
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableDepthMask()
}

// --- Pictures ---

// dungeonScreen is the -dungeon-screen flag: the picture shows a screen of
// a run, as the server's events would bring it.
var dungeonScreen string

// dungeonScreenList are the screens -dungeon-screen shows.
var dungeonScreenList = []string{"start", "locked", "lock", "open", "chest", "challenge", "clear", "down", "fight",
	"boss", "sweep", "slam", "thorns", "weak", "mend", "petals", "calmed", "ember", "lob", "ring", "rootsweep",
	"party", "hangon", "windwait", "wind", "revive", "up", "fell", "home", "back"}

const dungeonScreenNames = "start, locked (the door's words), lock (the lock alone), open, chest, challenge, clear, down or fight (the first room's enemies out); " +
	"with -arena (#325): boss (the Nature Elemental's bar and banner), sweep, slam, thorns, weak, mend, petals, calmed, ember (the clear screen with the Spring Ember), " +
	"lob (the Drowned Gardener's splash), ring (the Bloomwarden's thorn ring) or rootsweep (the Old Rootmother's sweep); " +
	"(#326) party (friends' names and health), hangon (down, a friend helping), windwait (down alone, a second wind coming), " +
	"wind (\"Second wind!\" and the hearth embers), revive (a friend down, the revive ring filling), up (\"Up you get!\"), " +
	"fell (\"Try again?\"; the garden's with -dungeon elementals_garden), home (a friend went home: \"Keep going?\") or back (trying the room again)"

// showDungeon puts the game in a screen of the run it is in, as the
// server's events would, and holds the clock where the screen is settled.
func showDungeon(g *game, name string) {
	d := g.dungeon
	if d == nil || name == "fight" {
		return // fight: the picture waits for the enemies, on the game's own clock
	}
	if screenWaitsForFoes(name) {
		showGarden(g, name)
		return
	}
	const t0 = 100.0 // server seconds
	clock := t0
	g.wall = func() float64 { return clock }
	g.sclock = serverClock{}
	d.banners = nil
	note := func(n proto.DungeonNote) {
		n.At = t0
		g.hear([]proto.Event{n})
	}
	state := func(phase int) {
		g.hear([]proto.Event{proto.DungeonState{Run: d.run, Dungeon: d.id, Phase: phase, Room: 0, Rooms: max(1, d.rooms), From: t0}})
	}
	switch name {
	case "start":
		d.phase = proto.DungeonOff
		state(proto.DungeonStart)
	case "locked", "lock":
		note(proto.DungeonNote{Note: proto.NoteLocked, First: name == "locked"})
	case "open":
		note(proto.DungeonNote{Note: proto.NoteOpen})
	case "chest":
		note(proto.DungeonNote{Note: proto.NoteChest})
	case "challenge":
		if dd := dungeonTier().Find(d.id); dd != nil {
			note(proto.DungeonNote{Note: proto.NoteChallenge, Challenge: dd.Challenge})
		}
	case "clear":
		g.hear([]proto.Event{proto.DungeonHaul{XP: 295, Found: gear.Found{
			Essence: 14, Materials: map[string]int{"root_fibre": 3, "bright_sap": 1},
			Pieces: []gear.Piece{{ID: 30, Slot: gear.Head, Quality: gear.Uncommon, Line: gear.Melee, Armour: 4, Health: 2}},
		}}})
		state(proto.DungeonClear)
	case "down":
		g.hear([]proto.Event{proto.Downed{Who: me, At: t0, UpAt: t0 + 4}})
	case "party":
		demoParty(g, "")
		g.hear([]proto.Event{proto.PlayerHurt{Who: me + 1, Health: 62, Harm: 10, At: t0}, proto.Downed{Who: me + 2, At: t0},
			proto.Revive{Who: me + 2, Share: 0.3, Rate: 1.0 / 3, At: t0}})
	case "hangon":
		demoParty(g, "")
		g.hear([]proto.Event{proto.Downed{Who: me, At: t0}, proto.Revive{Who: me, Share: 0.35, Rate: 1.0 / 3, At: t0 + 1}})
	case "windwait", "wind":
		g.hear([]proto.Event{proto.DungeonState{Run: d.run, Dungeon: d.id, Phase: proto.DungeonFight, Rooms: max(1, d.rooms), From: t0 - 5, Winds: 1, WindsMost: 2}})
		if name == "windwait" {
			g.hear([]proto.Event{proto.Downed{Who: me, At: t0, UpAt: t0 + 2}})
		} else {
			note(proto.DungeonNote{Note: proto.NoteWind})
		}
	case "revive":
		demoParty(g, "")
		sin, cos := math.Sincos(g.turned)
		p := [3]float64{g.player.Pos[0] + cos*5, g.player.Pos[1], g.player.Pos[2] + sin*5}
		g.hear([]proto.Event{proto.Player{Who: me + 1, Name: "Bo", Pos: p, Yaw: g.turned + math.Pi}})
		g.hear([]proto.Event{proto.Downed{Who: me + 1, At: t0 - 1}, proto.Revive{Who: me + 1, Share: 0.4, Rate: 1.0 / 3, At: t0}})
	case "up":
		demoParty(g, "")
		g.hear([]proto.Event{proto.Downed{Who: me, At: t0 - 4}, proto.Up{Who: me, Pos: g.player.Pos, Yaw: g.turned, Health: 50, SafeUntil: t0 + 2}})
	case "fell":
		state(proto.DungeonFell)
	case "home":
		demoParty(g, "")
		note(proto.DungeonNote{Note: proto.NoteHome, Who: [2]int{me + 2, 0}, Name: "Cy"})
	case "back":
		note(proto.DungeonNote{Note: proto.NoteBack})
	case "ember":
		// The Elemental's Garden cleared (#325): the end boss's loot with
		// the Spring Ember.
		g.hear([]proto.Event{proto.DungeonHaul{XP: 640, Found: gear.Found{
			Essence: 38, Fragments: 1, Embers: 1, Materials: map[string]int{"bright_sap": 2},
		}}})
		state(proto.DungeonClear)
	}
	clock += 1 // the banner has slid in and holds
}
