package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
)

// Health Potions, Health Orbs and the rest (#670) as this game shows them. The
// server decides all of it (internal/server/potions.go and orbs.go): a press
// only asks. See "Health Potions" in docs/ui.md.

// potionKey drinks a Health Potion in fighting mode. In build mode R sets the
// brush, or turns what is in hand.
const potionKey = rl.KeyR

// potionSeen is what this game knows of the player's potions and orbs. Times
// are on this game's clock.
type potionSeen struct {
	told      proto.Potions
	known     bool
	readyAt   float64   // when the next drink is allowed
	from, end float64   // of the slow heal; end 0 for none
	earlier   []float64 // starts of overlapping slow heals, on the server clock
	refused   float64   // when a press was last refused; 0 for never
	filled    float64   // when charges last came
	rested    float64   // when the rest last healed
	orbs      map[int]orbSeen
}

// orbSeen is a health orb of the player's.
type orbSeen struct {
	at          [3]float64
	from, until float64
	gone        float64 // when it went; 0 while it lies
	taken       bool    // it goes to its keeper, and does not only fade
}

const (
	orbSize   = 0.3  // half the height of an orb, in blocks
	orbUp     = 0.75 // how high its middle floats
	orbBob    = 0.08 // how far it goes up and down
	orbGrows  = 0.35 // seconds until it is whole
	orbBlinks = 5.0  // seconds before its end that it blinks
	orbFlies  = 0.25 // seconds to its keeper, or to fade
	orbFar    = 60.0 // past this it is not drawn, in blocks

	restShows   = 0.8  // seconds the light on the health bar lasts after a part of the rest
	refuseShows = 0.25 // seconds a refused press shows
	fillShows   = 0.6  // seconds the pips are bright when charges come
)

const noPotions = "No potions left! Touch a lit waystone to fill them."

// drinkPotion is a press of the potion key.
func (g *game) drinkPotion() {
	if g.mode != fighting || g.quests.tiptoe.on || g.busy() {
		return
	}
	g.tell(proto.Drink{})
}

// learnPotions takes how the player's potions are.
func (g *game) learnPotions(e proto.Potions) {
	if !finite(e.Next, e.From, e.Until) || e.Most < 0 || e.Most > survival.MaxCharges || e.Charges < 0 || e.Charges > e.Most {
		return
	}
	p, now := &g.potions, g.now()
	if e.Refused != proto.DrinkOK {
		p.refused = now
		switch e.Refused {
		case proto.DrinkEmpty:
			g.say(noPotions)
		case proto.DrinkFull:
			g.say("Your health is full.")
		}
	}
	if p.known && e.Charges > p.told.Charges {
		p.filled = now
	}
	if p.known && e.Most > p.told.Most {
		g.say("You can carry one more Health Potion!")
	}
	if e.Until <= e.From {
		p.earlier = nil
	} else if e.From > p.told.From && e.From < p.told.Until {
		p.earlier = append(p.earlier, p.told.From)
		span := e.Until - e.From
		for len(p.earlier) > 0 && p.earlier[0]+span <= e.From {
			p.earlier = p.earlier[1:]
		}
	} else if e.From != p.told.From {
		p.earlier = nil
	}
	// Entered resets the clock offset. A refill can repeat the old
	// deadlines before the new world has sent a clock stamp.
	if e.Next != p.told.Next {
		p.readyAt = g.sclock.local(e.Next)
	}
	if e.Until <= e.From {
		p.from, p.end = 0, 0
	} else if e.From != p.told.From || e.Until != p.told.Until {
		p.from, p.end = g.sclock.local(e.From), g.sclock.local(e.Until)
	}
	p.told, p.known = e, true
}

// learnOrb puts an orb of the player's on the ground.
func (g *game) learnOrb(e proto.Orb) {
	if !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.From, e.Until) {
		return
	}
	if g.potions.orbs == nil {
		g.potions.orbs = map[int]orbSeen{}
	}
	g.potions.orbs[e.ID] = orbSeen{at: e.Pos, from: g.sclock.local(e.From), until: g.sclock.local(e.Until)}
}

// orbGone takes an orb away: to its keeper, or it fades.
func (g *game) orbGone(e proto.OrbGone) {
	if o, ok := g.potions.orbs[e.ID]; ok && o.gone == 0 {
		o.gone, o.taken = g.now(), e.Why != proto.OrbOver
		g.potions.orbs[e.ID] = o
	}
}

// restHeals notes a part of the rest: only that comes as Vitals with a little
// more health than before.
func (p *potionSeen) restHeals(before int, e proto.Vitals, now float64) {
	part := survival.Built().Rest.Share * float64(e.Most)
	if gain := e.Health - before; before > 0 && gain > 0 && float64(gain) <= math.Ceil(part) {
		p.rested = now
	}
}

// since says whether a moment came less than span seconds ago, and how long
// ago. 0 is no moment.
func since(now, at, span float64) (age float64, ok bool) {
	age = now - at
	return age, at > 0 && age >= 0 && age < span
}

// orbNow gives how an orb looks, and whether it is over. home is its keeper's
// middle.
func (o orbSeen) now(now float64, home [3]float64, still bool) (l impact.OrbLook, over bool) {
	if o.gone == 0 && now >= o.until+orbFlies {
		return l, true // its end was told, and is lost
	}
	l = impact.OrbLook{At: o.at, Ground: o.at[1], Size: orbSize, Share: 1, Pool: true}
	l.At[1] += orbUp
	if grown := (now - o.from) / orbGrows; grown < 1 {
		l.Size *= max(0, grown)
	}
	if !still {
		l.At[1] += orbBob * math.Sin(2.4*(now-o.from))
	}
	if left := o.until - now; left < orbBlinks {
		// Once a second and gentle: it never goes out.
		dim := (1 - math.Cos(2*math.Pi*max(0, left))) / 2
		l.Share = 1 - 0.6*dim
	}
	if o.gone > 0 {
		k := (now - o.gone) / orbFlies
		if k >= 1 {
			return l, true
		}
		k = max(0, k)
		l.Pool = false
		if o.taken && !still {
			for i := range l.At {
				l.At[i] += (home[i] - l.At[i]) * k * k
			}
			l.Size *= 1 - 0.5*k
		} else {
			l.Share *= 1 - k
		}
	}
	return l, false
}

// orbsNow gives the orbs to draw, and forgets those over.
func (g *game) orbsNow(now float64) (out []impact.OrbLook) {
	home := g.player.Pos
	home[1] += 1
	for id, o := range g.potions.orbs {
		l, over := o.now(now, home, g.settings.ReducedMotion)
		switch {
		case over:
			delete(g.potions.orbs, id)
		case math.Hypot(o.at[0]-home[0], o.at[2]-home[2]) <= orbFar:
			out = append(out, l)
		}
	}
	return out
}

// drinksNow gives the light of the keepers who drink: the player and those the
// player sees.
func (g *game) drinksNow(now float64) (out []impact.DrinkLook) {
	at := g.sclock.server(now)
	lasts := survival.Built().Potion.Slow
	for who := range g.parts.keepers {
		_, left, on := g.keeperIs(who, proto.StatusDrinks, at)
		feet, ok := g.snd.of(g, who)
		if on && ok {
			out = append(out, impact.DrinkLook{Feet: feet, Age: max(0, lasts-left), Lasts: lasts})
		}
	}
	return out
}

// soothed is what the health bar shows of healing that goes on.
type soothed struct {
	on     bool    // the slow heal or the rest
	coming float32 // the health the slow heal has still to give
}

func (g *game) soothedNow(now float64) (s soothed) {
	p := &g.potions
	if p.end > now && now >= p.from {
		s.on = true
		// The server pays each drink in steps, including earlier drinks.
		n := &survival.Built().Potion
		total := math.Round(n.SlowHeal * float64(g.vitals.most))
		span := p.end - p.from
		left := func(age float64) float32 {
			if age >= span {
				return 0
			}
			paid := math.Floor(age/n.SlowEvery+1e-9) * n.SlowEvery
			return float32(total - math.Round(total*(paid/span)))
		}
		s.coming = left(now - p.from)
		for _, from := range p.earlier {
			s.coming += left(now - p.from + (p.told.From - from))
		}
	}
	if _, rests := since(now, p.rested, restShows); rests {
		s.on = true
	}
	return s
}

// draw draws it on the health bar: the health to come in pale sky blue, and a
// soft light that goes along the bar. still is reduced motion: the light stands.
func (z soothed) draw(k *ui.Kit, bar ui.Rect, share, most float32, now float64, still bool) {
	if !z.on {
		return
	}
	px := func(x, w float32, c color.RGBA) {
		sc := k.Scale()
		rl.DrawRectangleRec(rl.NewRectangle(x*sc, (bar.Y+2)*sc, w*sc, (bar.H-4)*sc), c)
	}
	const in = 3 // from the round ends
	from, wide := bar.X+in, bar.W-2*in
	full := wide * min(1, max(0, share))
	if to := min(wide, full+wide*z.coming/most); to > full {
		px(from+full, to-full, fadedBy(impact.HealSky, 0.45))
	}
	if full <= 0 {
		return
	}
	if still {
		px(from, full, fadedBy(impact.HealSky, 0.35))
		return
	}
	const band, steps = 60, 12
	at := from - band + (full+band)*float32(math.Mod(now/1.4, 1))
	for i := range steps {
		a, b := at+float32(i)*band/steps, at+float32(i+1)*band/steps
		a, b = max(a, from), min(b, from+full)
		if b > a {
			px(a, b-a, fadedBy(impact.HealSky, 0.6*float32(math.Sin(math.Pi*(float64(i)+0.5)/steps))))
		}
	}
}

// The Potion slot: a tile beside the player's health, with a pip for each
// charge over it.
const (
	pipTall = 8
	pipGap  = 3
	pipRise = 13 // from the top of the pips to the top of the tile
)

// potionTile gives the tile on a screen of w by h design units: left of where
// the longest fighting bar begins, so that it never moves.
func potionTile(w, h float32) ui.Rect {
	first := ui.FightRow(6, w, h)[0]
	return ui.Rect{X: first.X - 2*ui.BarGap - ui.SlotSize, Y: first.Y, W: ui.SlotSize, H: ui.SlotSize}
}

// potionPips gives the pips of a tile.
func potionPips(tile ui.Rect, most int) []ui.Rect {
	if most <= 0 {
		return nil
	}
	n := float32(most)
	d := min(pipTall, (tile.W-pipGap*(n-1))/n)
	x := tile.X + (tile.W-d*n-pipGap*(n-1))/2
	out := make([]ui.Rect, most)
	for i := range out {
		out[i] = ui.Rect{X: x + float32(i)*(d+pipGap), Y: tile.Y - pipRise, W: d, H: d}
	}
	return out
}

// drawPotion draws the Potion slot.
func (s *scene) drawPotion(g *game) {
	p, k, now := &g.potions, s.hud, g.now()
	if !p.known {
		return
	}
	still := g.settings.ReducedMotion
	tile := potionTile(k.W(), k.H())
	box := tile
	age, refused := since(now, p.refused, refuseShows)
	if refused && !still {
		box.X += float32(3 * math.Sin(2*math.Pi*2*age/refuseShows) * (1 - age/refuseShows))
	}
	empty := p.told.Charges == 0
	a := ui.Action{Key: "R", Still: still, Pressed: rl.IsKeyDown(potionKey) && !g.inMenu() && !empty}
	if wait := survival.Built().Potion.Wait; p.readyAt > now && wait > 0 {
		a.Wait = float32(min(1, (p.readyAt-now)/wait))
	}
	a.Draw = func(r rl.Rectangle, tint color.RGBA) { flaskGlyph(r, empty, tint) }
	k.ActionSlot(box, a)
	switch {
	case refused:
		tileEdge(k, box, fadedBy(impact.HealCream, 1-float32(age/refuseShows)))
	case p.end > now:
		tileEdge(k, box, impact.HealSky)
	}
	pips := potionPips(tile, p.told.Most)
	if n := len(pips); n > 0 {
		in := pips[0]
		in.W = pips[n-1].X + pips[n-1].W - in.X
		k.Box(in.Inset(-3), fadedBy(ui.Ground, 0.8), ui.Ground, 0)
	}
	_, filled := since(now, p.filled, fillShows)
	for i, r := range pips {
		fill, edge := ui.Well, fadedBy(impact.HealSky, 0.55)
		if i < p.told.Charges {
			fill, edge = impact.HealSky, impact.HealCream
			if filled {
				fill = impact.HealCream
			}
		}
		k.Dot(r.X+r.W/2, r.Y+r.H/2, r.W, fill, edge, 1)
	}
	k.Tooltip(tile, "Health Potion", potionWords())
}

// potionWords is what the slot's tooltip says.
func potionWords() string {
	n := &survival.Built().Potion
	return fmt.Sprintf("Drink to heal %.0f%% of your health at once, and more over %.0f seconds. A lit waystone fills your potions.", 100*n.Heal, n.Slow)
}

// tileEdge draws an edge over a tile's own.
func tileEdge(k *ui.Kit, r ui.Rect, c color.RGBA) {
	sc := k.Scale()
	rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc), 0.18, 8, ui.SelectWidth*sc, c)
}

// flaskGlyph draws a potion: a round flask with a cream cork, full of sky
// blue, or empty.
func flaskGlyph(box rl.Rectangle, empty bool, tint color.RGBA) {
	ink := func(c color.RGBA) color.RGBA { return ui.Tinted(c, tint) }
	u := box.Width / 24
	at := func(x, y float32) rl.Vector2 { return rl.NewVector2(box.X+x*u, box.Y+y*u) }
	glass, in := ink(impact.HealCream), ink(impact.HealSky)
	if empty {
		glass, in = ink(color.RGBA{0x9A, 0x93, 0x88, 0xFF}), ink(ui.Well)
	}
	rl.DrawRectangleRec(rl.NewRectangle(box.X+9*u, box.Y+4*u, 6*u, 6*u), glass)
	rl.DrawCircleV(at(12, 14.5), 8*u, glass)
	rl.DrawRectangleRec(rl.NewRectangle(box.X+10.5*u, box.Y+5*u, 3*u, 5*u), ink(ui.Well))
	rl.DrawCircleV(at(12, 14.5), 6.5*u, ink(ui.Well))
	rl.DrawCircleSector(at(12, 14.5), 6.5*u, -10, 190, 24, in)
	cork := ink(impact.HealGold)
	if empty {
		cork = glass
	}
	rl.DrawRectangleRec(rl.NewRectangle(box.X+8.5*u, box.Y+1.5*u, 7*u, 3*u), cork)
	if !empty {
		rl.DrawCircleV(at(9.8, 16.5), 1.3*u, ink(impact.HealCream))
		rl.DrawCircleV(at(13.5, 18), 0.9*u, ink(impact.HealCream))
	}
}

// notchMarks gives where the notches of a boss's bar are, and whether its
// health went past each: there it dropped health orbs.
func notchMarks(bar ui.Rect, share float32) (at []float32, past []bool) {
	for _, n := range survival.Notches {
		at = append(at, bar.X+bar.W*float32(n))
		past = append(past, share <= float32(n))
	}
	return at, past
}

// drawNotches draws them: a sky-blue droplet with a cream core on a line
// across the bar, and dim once it is past.
func drawNotches(k *ui.Kit, bar ui.Rect, share float32) {
	sc := k.Scale()
	at, past := notchMarks(bar, share)
	for i, x := range at {
		c, core := impact.HealSky, impact.HealCream
		if past[i] {
			c, core = fadedBy(c, 0.45), fadedBy(core, 0.35)
		}
		line := func(w float32, c color.RGBA) {
			rl.DrawRectangleRec(rl.NewRectangle((x-w/2)*sc, bar.Y*sc, w*sc, bar.H*sc), c)
		}
		line(4, ui.Ground)
		line(2, c)
		k.Dot(x, bar.Y+bar.H+2, 10, c, ui.Ground, 1.5)
		k.Dot(x, bar.Y+bar.H+2, 4, core, core, 0)
	}
}

// notched says whether a boss of a dungeon has notches: the Gargoyle in the
// wall has none.
func notched(kind int) bool { return kind != proto.ObsidianGargoyle }
