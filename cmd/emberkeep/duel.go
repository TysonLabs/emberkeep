package main

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/server"
)

// Friendly duels (#635): what the server says of the duel in the ring, the
// challenge, its keys and its drawing. The server decides everything. See
// "Friendly duels" in docs/ui.md.

// duelSand is how far from the middle of the ring a keeper stands on the
// sand, where they may be asked: a step inside what the server allows.
const duelSand = 12.0

// duelSeen is what the game knows of the duel in the training grounds.
type duelSeen struct {
	said   proto.Duel
	on     bool // there is one: a challenge for this player, a round, or the wait for a rematch
	yes    bool // this player said yes to the challenge, or to a rematch
	equal  bool // the Equal Gear box of the Guide's page
	health map[int][2]int
	marks  []duelMark
	scores []proto.DuelScore
	ticked int // the last number of the countdown that was heard
}

// duelMark is the harm of a blow in a duel, over who took it.
type duelMark struct {
	who, harm int
	at        float64 // this game's seconds
}

// side gives the side a player is on, or -1.
func (d *duelSeen) side(who int) int {
	for i, team := range d.said.Teams {
		if who != 0 && slices.Contains(team[:], who) {
			return i
		}
	}
	return -1
}

func (d *duelSeen) round() bool {
	return d.on && (d.said.Phase == proto.DuelCounting || d.said.Phase == proto.DuelFighting)
}

func (d *duelSeen) out(who int) bool {
	h, ok := d.health[who]
	return ok && h[0] <= 0
}

// dueling says whether this player is in a round.
func (g *game) dueling() bool { return g.duel.round() && g.duel.side(me) >= 0 }

// duelBars says whether this player may not strike now, as the server's
// Server.duelBars does.
func (g *game) duelBars() bool {
	d := &g.duel
	return g.at.realm == proto.Grounds && d.round() &&
		(d.said.Phase != proto.DuelFighting || d.side(me) < 0 || d.out(me))
}

// rival says whether another keeper is on the other side of this player's
// round.
func (g *game) rival(who int) bool {
	return g.dueling() && g.duel.side(who) >= 0 && g.duel.side(who) != g.duel.side(me)
}

// faint says whether the effects a keeper makes are drawn faint: a friend's
// are, but not a rival's, whose are a danger to see.
func (g *game) faint(who int) bool { return friend(who) && !g.rival(who) }

// duelHears takes what the server says that a duel is made of. Each event is
// for the others too.
func (g *game) duelHears(e proto.Event) {
	d := &g.duel
	switch e := e.(type) {
	case proto.Duel:
		if e.Phase < 0 || e.Phase > proto.DuelAsked || !finite(e.From, e.Until) {
			return
		}
		// clearRing drops placed effects without individual end events.
		if e.Phase == proto.DuelCounting || e.Phase == proto.DuelOver && d.round() && e.Run == d.said.Run {
			g.spots, g.blowSpots = nil, nil
			d.marks = nil
			g.dropBlow()
			g.stepping.Stop()
		}
		if e.Phase == proto.DuelOver && e.Until <= 0 {
			if d.on && e.Run == d.said.Run {
				d.said, d.on, d.yes = proto.Duel{}, false, false
			}
			return
		}
		if !d.on || d.said.Phase != e.Phase || d.said.Run != e.Run {
			d.yes = e.Phase == proto.DuelAsked && e.Teams[0][0] == me
			d.ticked = 0
		}
		d.said, d.on = e, true
		if g.dueling() && g.inMenu() && e.Phase == proto.DuelCounting {
			// It takes over the ring, as a Sparring run does.
			g.sparClose()
			if g.at.menu {
				g.closeMenu()
			}
			if g.rpg.open != rpgNone {
				g.closeRPG()
			}
		}
	case proto.DuelScores:
		d.scores = e.Scores[:min(len(e.Scores), proto.MaxDuelScores)]
	case proto.Vitals:
		d.takes(e.Who, e.Health, e.Most)
	case proto.Mended:
		if d.round() && e.Heal > 0 {
			d.takes(e.Who, e.Health, d.health[e.Who][1])
		}
	case proto.PlayerHurt:
		h := d.health[e.Who]
		d.takes(e.Who, e.Health, h[1])
		if d.round() && d.side(e.Who) >= 0 && d.out(e.Who) {
			if e.Who == me {
				g.dropBlow()
				g.stepping.Stop()
			}
			g.spots = slices.DeleteFunc(g.spots, func(s proto.Spot) bool { return s.Who == e.Who })
			g.blowSpots = slices.DeleteFunc(g.blowSpots, func(s blowSpot) bool { return s.who == e.Who })
		}
		if d.round() && e.Keeper != 0 && e.Who != me && e.Harm > 0 && finite(e.At) && len(d.marks) < 32 {
			d.marks = append(d.marks, duelMark{who: e.Who, harm: e.Harm, at: g.sclock.local(e.At)})
		}
	}
}

func (d *duelSeen) takes(who, health, most int) {
	if d.health == nil {
		d.health = map[int][2]int{}
	}
	d.health[who] = [2]int{health, most}
}

func (g *game) onSand() bool {
	return math.Hypot(g.player.Pos[0]-proto.SparX, g.player.Pos[2]-proto.SparZ) <= duelSand
}

// duelMates are the others who stand on the sand, whom a player there can
// ask, by number.
func (g *game) duelMates() (out []int) {
	if g.at.realm != proto.Grounds || g.spar != nil || !g.onSand() {
		return nil
	}
	for who, o := range g.others {
		if math.Hypot(o.pos[0]-proto.SparX, o.pos[2]-proto.SparZ) <= duelSand {
			out = append(out, who)
		}
	}
	slices.Sort(out)
	return out
}

// duelAsk asks a keeper to a duel. The server judges the sand from where it
// last heard that the player stands: tell it now, as sparStart does.
func (g *game) duelAsk(who, size int) {
	aim := g.aimYaw()
	g.tell(proto.Moved{Pos: g.player.Pos, Yaw: g.turned, Aim: aim})
	g.reported, g.reportedYaw, g.reportedAim = g.player.Pos, g.turned, aim
	g.tell(proto.DuelAct{Act: proto.DuelAsk, Who: who, Size: size, EqualGear: g.duel.equal})
	g.closeMenu()
}

// duelWord is what F does for a duel now: Accept or Rematch, or "". The server
// takes a yes only from the sand.
func (g *game) duelWord() string {
	d := &g.duel
	if !d.on || d.yes || d.side(me) < 0 || !g.onSand() {
		return ""
	}
	switch d.said.Phase {
	case proto.DuelAsked:
		return "Accept"
	case proto.DuelOver:
		return "Rematch"
	}
	return ""
}

// useDuel is F: it says yes.
func (g *game) useDuel() bool {
	word := g.duelWord()
	if word == "" {
		return false
	}
	// The server checks the last reported position before accepting a yes.
	g.report(reportEvery)
	switch word {
	case "Accept":
		g.tell(proto.DuelAct{Act: proto.DuelAccept, Who: g.duel.said.Teams[0][0]})
	case "Rematch":
		g.tell(proto.DuelAct{Act: proto.DuelRematch})
	}
	g.duel.yes = true
	return true
}

// duelNo is N: no to a challenge, or to a rematch. In a round it does
// nothing, so that no slip ends it: the game menu's "Leave duel" does.
func (g *game) duelNo() {
	d := &g.duel
	if !d.on || d.side(me) < 0 || d.round() {
		return
	}
	if d.said.Phase == proto.DuelAsked {
		g.tell(proto.DuelAct{Act: proto.DuelDecline, Who: d.said.Teams[0][0]})
		return
	}
	g.tell(proto.DuelAct{Act: proto.DuelLeave})
}

// duelCount gives the number of the countdown at a time, 3 to 1, or 0.
func (g *game) duelCount() int {
	d := &g.duel
	if !d.on || d.said.Phase != proto.DuelCounting {
		return 0
	}
	return max(1, min(3, int(math.Ceil(g.sclock.local(d.said.Until)-g.now()))))
}

// duelPass sounds the countdown, a horn for each number, and lets the harm
// over the keepers go.
func (g *game) duelPass() {
	d := &g.duel
	if n := g.duelCount(); n != 0 && n != d.ticked {
		d.ticked = n
		if g.snd != nil {
			g.snd.here("progress.wave_next")
		}
	}
	d.marks = slices.DeleteFunc(d.marks, func(m duelMark) bool { _, _, a := markLook(g.now() - m.at); return a <= 0 })
}

// --- Words ---

func (g *game) keeperName(who int) string {
	if who == me {
		return "You"
	}
	if o := g.others[who]; o != nil && o.name != "" {
		return o.name
	}
	return "Keeper"
}

// sideName gives the names of a side: "Ann & Bea".
func (g *game) sideName(side int) string {
	var names []string
	for _, who := range g.duel.said.Teams[side] {
		if who != 0 {
			names = append(names, g.keeperName(who))
		}
	}
	return strings.Join(names, " & ")
}

// duelWords gives the card at the top of the screen: its title and the line
// under it.
func (g *game) duelWords() (title, line string) {
	d := &g.duel
	if !d.on {
		return "", ""
	}
	kind := "1 v 1"
	if d.said.Teams[0][1] != 0 {
		kind = "2 v 2"
	}
	if d.said.EqualGear {
		kind += ", equal gear"
	}
	mine := d.side(me)
	if mine >= 0 && !d.round() && !d.yes && !g.onSand() {
		kind += ". Step into the ring to say yes."
	}
	switch d.said.Phase {
	case proto.DuelAsked:
		if d.yes {
			return "Waiting for a yes", kind
		}
		return g.keeperName(d.said.Teams[0][0]) + " asks for a duel!", g.sideName(0) + " v " + g.sideName(1) + ", " + kind
	case proto.DuelCounting:
		return g.sideName(0) + " v " + g.sideName(1), kind
	case proto.DuelFighting:
		if mine >= 0 && d.out(me) {
			return "You are out!", "Step back and cheer."
		}
		left := max(0, int(math.Ceil(g.sclock.local(d.said.Until)-g.now())))
		return g.sideName(0) + " v " + g.sideName(1), fmt.Sprintf("%d:%02d", left/60, left%60)
	}
	line = fmt.Sprintf("%s  %d : %d  %s", g.sideName(0), d.said.Score[0], d.said.Score[1], g.sideName(1))
	if d.yes {
		return "Waiting for a rematch", line
	}
	if mine >= 0 && !g.onSand() {
		line += ". Step into the ring for a rematch."
	}
	return "Good duel!", line
}

// --- Drawing ---

const (
	duelTitle = ui.Size(28)
	duelPad   = 24
	// The board hangs over the sand's edge, behind the ring and to the left
	// for a keeper who has just come in.
	boardSide, boardBack = 14.0, 8.0
	boardHigh            = 5.0
	boardWide            = 320
	boardRow             = 26
	boardRows            = 6
	// The card is higher and smaller in a round: the names over the fighters
	// show under it.
	roundTop, roundHigh = 12, 76
)

// boardEdge is the board's hairline: gold, muted.
var boardEdge = color.RGBA{ui.Gold.R, ui.Gold.G, ui.Gold.B, 0x73}

// boardBody is the board's slate.
var boardBody = color.RGBA{0x14, 0x16, 0x1C, 0xF0}

// drawDuel draws the duel over the world: the board, who is hurt how much,
// the countdown and the card.
func (s *scene) drawDuel(g *game, cam *flycam.Camera) {
	if g.at.realm != proto.Grounds {
		return
	}
	d := &g.duel
	s.drawDuelBoard(g, cam)
	if !d.on {
		return
	}
	if d.round() {
		s.drawDuelists(g, cam)
	}
	k := s.hud
	if n := g.duelCount(); n > 0 {
		words, size := fmt.Sprint(n), ui.Size(120)
		k.Outline((k.W()-k.Measure(words, size, ui.Display))/2, k.H()*0.3, words, size, ui.Display, ui.Gold, 4)
	}
	title, line := g.duelWords()
	keys := g.duelWord() != "" || d.said.Phase == proto.DuelAsked && d.side(me) >= 0 || d.said.Phase == proto.DuelOver && d.side(me) >= 0
	w := max(k.Measure(title, duelTitle, ui.Strong), k.Measure(line, ui.Body, ui.Plain), 300) + 2*duelPad
	h := float32(88)
	if keys {
		h += 40
	}
	r := ui.Rect{X: (k.W() - w) / 2, Y: bannerTop, W: w, H: h}
	if d.round() {
		r.Y, r.H = roundTop, roundHigh
	}
	k.Box(r, ui.Panel, ui.Border, ui.BorderWidth)
	k.Label(r.X+(w-k.Measure(title, duelTitle, ui.Strong))/2, r.Y+14, title, duelTitle, ui.Strong, ui.Gold)
	k.Label(r.X+(w-k.Measure(line, ui.Body, ui.Plain))/2, r.Y+52, line, ui.Body, ui.Plain, ui.Text)
	if !keys {
		return
	}
	x, y := r.X+duelPad, r.Y+84
	if word := g.duelWord(); word != "" {
		x += k.KeyCap(x, y, "F") + 8
		k.Label(x, y+2, word, ui.Body, ui.Strong, ui.Text)
	}
	no := "No"
	if d.yes && d.said.Phase == proto.DuelAsked {
		no = "Stop asking"
	} else if d.said.Phase == proto.DuelOver {
		no = "Done"
	}
	x = r.X + w - duelPad - k.Measure(no, ui.Body, ui.Strong)
	k.Label(x, y+2, no, ui.Body, ui.Strong, ui.Text)
	k.KeyCap(x-8-k.KeyCapWidth("N"), y, "N")
}

// overWorld gives where a place of the world shows on the screen, and false
// when it is behind the camera or far.
func (s *scene) overWorld(cam *flycam.Camera, p [3]float64) (x, y float32, ok bool) {
	if !fallenMark(cam, p) {
		return 0, 0, false
	}
	v := rl.GetWorldToScreen(rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])), sparLens(cam))
	return v.X / s.hud.Scale(), v.Y / s.hud.Scale(), true
}

// drawDuelists draws the name and the health over each of the round but the
// player, a rival's in the red of harm, and the harm of each blow.
func (s *scene) drawDuelists(g *game, cam *flycam.Camera) {
	k, d := s.hud, &g.duel
	for _, team := range d.said.Teams {
		for _, who := range team {
			o := g.others[who]
			if o == nil || who == me {
				continue
			}
			x, y, ok := s.overWorld(cam, [3]float64{o.shown[0], o.shown[1] + physics.Height + 0.45, o.shown[2]})
			if !ok {
				continue
			}
			ink := ui.Cream
			if g.rival(who) {
				ink = ui.Danger
			}
			name := g.keeperName(who)
			h := d.health[who]
			if d.out(who) {
				name += " is out"
			} else if h[1] > 0 {
				bar := ui.Rect{X: x - 45, Y: y - 8, W: 90, H: 8}
				k.Bar(bar, float32(h[0])/float32(h[1]), ink)
			}
			k.Outline(x-k.Measure(name, ui.Body, ui.Strong)/2, y-34, name, ui.Body, ui.Strong, ink, 2)
			for _, m := range d.marks {
				if m.who != who {
					continue
				}
				grow, rise, alpha := markLook(g.now() - m.at)
				size, words := ui.Size(float32(harmTaken)*grow), fmt.Sprint(m.harm)
				k.Outlined(x-k.Measure(words, size, ui.Strong)/2, y-64-rise, words, size, ui.Strong, fadedBy(ui.White, alpha))
			}
		}
	}
}

// drawDuelBoard draws the board beside the ring: the wins and the win
// streaks of this session. Those in a round do not see it: it would lie over
// their rivals.
func (s *scene) drawDuelBoard(g *game, cam *flycam.Camera) {
	rows := g.duel.scores
	if len(rows) == 0 || g.inMenu() || g.dueling() {
		return
	}
	rows = rows[:min(len(rows), boardRows)]
	x, y, ok := s.overWorld(cam, [3]float64{proto.SparX + boardSide, server.GroundsStart[1] + boardHigh, proto.SparZ + boardBack})
	if !ok {
		return
	}
	k := s.hud
	h := float32(64 + boardRow*len(rows))
	r := ui.Rect{X: x - boardWide/2, Y: y - h/2, W: boardWide, H: h}
	k.Box(r, boardBody, boardEdge, 1)
	left, wins, streak := r.X+16, r.X+boardWide-110, r.X+boardWide-16
	right := func(at, y float32, words string, face ui.Face, ink color.RGBA) {
		k.Label(at-k.Measure(words, ui.Small, face), y, words, ui.Small, face, ink)
	}
	k.Label(left, r.Y+12, "Duels", ui.Body, ui.Strong, ui.Gold)
	right(wins, r.Y+14, "Wins", ui.Plain, ui.TextDim)
	right(streak, r.Y+14, "In a row", ui.Plain, ui.TextDim)
	for i, row := range rows {
		at := r.Y + 48 + float32(i*boardRow)
		k.Label(left, at, g.keeperName(row.Who), ui.Small, ui.Strong, ui.Text)
		right(wins, at, fmt.Sprint(row.Wins), ui.Strong, ui.Text)
		right(streak, at, fmt.Sprint(row.Streak), ui.Strong, ui.Text)
	}
}

// drawDuelPage draws the part of the Guide's Sparring page that asks for a
// duel: the others on the sand, and Equal Gear.
func (s *scene) drawDuelPage(g *game, x, y, wide float32) {
	k := s.hud
	k.Label(x, y, "Friendly duel", ui.Heading, ui.Strong, ui.Gold)
	y += 40
	mates := g.duelMates()
	switch {
	case g.duel.on:
		k.Label(x, y, "There is a duel in the ring. Wait for its end.", ui.Small, ui.Plain, ui.TextDim)
		return
	case len(mates) == 0:
		k.Label(x, y, "Stand on the sand with a friend, and ask them for a duel here.", ui.Small, ui.Plain, ui.TextDim)
		return
	}
	box := "Equal gear: off"
	if g.duel.equal {
		box = "Equal gear: on"
	}
	if k.Button(ui.Rect{X: x, Y: y, W: 220, H: ui.ButtonHeight}, box, ui.Quiet, true) {
		g.duel.equal = !g.duel.equal
	}
	k.Label(x+236, y+ui.ButtonHeight/2-float32(ui.Small)/2, "On: both sides fight as if at level 1 with nothing worn.", ui.Small, ui.Plain, ui.TextDim)
	y += ui.ButtonHeight + barGap
	for _, who := range mates {
		k.Label(x, y+ui.ButtonHeight/2-float32(ui.Body)/2, g.keeperName(who), ui.Body, ui.Strong, ui.Text)
		if k.Button(ui.Rect{X: x + 220, Y: y, W: 120, H: ui.ButtonHeight}, "1 v 1", ui.Primary, true) {
			g.duelAsk(who, 1)
			return
		}
		if k.Button(ui.Rect{X: x + 352, Y: y, W: 120, H: ui.ButtonHeight}, "2 v 2", ui.Primary, len(mates) >= 3) {
			g.duelAsk(who, 2)
			return
		}
		y += ui.ButtonHeight + barGap
	}
}

// showDuel puts the game in a moment of a duel as the server's events would,
// for a picture.
func showDuel(g *game, name string, say func(...proto.Event), t0 float64) {
	sin, cos := math.Sincos(g.turned)
	at := func(ahead, aside float64) [3]float64 {
		return [3]float64{g.player.Pos[0] + cos*ahead - sin*aside, g.player.Pos[1], g.player.Pos[2] + sin*ahead + cos*aside}
	}
	for i, n := range []string{"Bramble", "Clover", "Dewdrop"} {
		say(proto.Player{Who: me + 1 + i, Name: n, Pos: at(6, float64(i*3-2)), Yaw: g.turned + math.Pi}, proto.Vitals{Who: me + 1 + i, Health: 100, Most: 100})
	}
	say(proto.Vitals{Who: me, Health: 100, Most: 100},
		proto.DuelScores{Scores: []proto.DuelScore{{Who: me + 1, Wins: 3, Streak: 2}, {Who: me, Wins: 2}, {Who: me + 2, Wins: 1, Streak: 1}}})
	duel := proto.Duel{Run: 9, Teams: [2][2]int{{me + 1}, {me}}, From: t0, Until: t0 + 15}
	switch name {
	case "duel-asked":
		duel.Phase, duel.EqualGear = proto.DuelAsked, true
	case "duel-count":
		duel.Phase, duel.Until = proto.DuelCounting, t0+3
	case "duel-fight", "duel-out":
		duel.Teams = [2][2]int{{me, me + 3}, {me + 1, me + 2}}
		duel.Phase, duel.Until = proto.DuelFighting, t0+72
	case "duel-over":
		duel.Phase, duel.Score = proto.DuelOver, [2]int{1, 2}
	}
	say(duel)
	switch name {
	case "duel-page":
		say(proto.Duel{Run: 9, Phase: proto.DuelOver})
		g.toggleGuide()
		g.guide.entry = guideSparring
	case "duel-fight":
		say(proto.PlayerHurt{Who: me + 1, Harm: 14, Health: 62, At: t0, Keeper: me})
	case "duel-out":
		say(proto.PlayerHurt{Who: me, Harm: 14, Health: 0, At: t0, Keeper: me + 1})
	}
}
