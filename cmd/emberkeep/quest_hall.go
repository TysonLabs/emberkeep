package main

import (
	"fmt"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The Great Hall that fills up (#464): the giants a keeper has helped take
// their seats, and each one's brazier burns higher with the Memories the
// keeper found of them. It is so for each keeper on their own: the game
// draws it from their journal, over the blocks everyone shares. The quest
// book has the same hall as a page.

// hallSeat is a place in the hall: of the giant, the way they face, and of
// their brazier, in blocks from the Keep's middle (docs/keep.md).
type hallSeat struct {
	at    [2]float64
	yaw   float64 // in degrees: 0 to the east, 90 to the south
	fire  [2]float64
	stays bool // whoever sits here is drawn by the server's word alone
}

// hallSeats are the seats by the cast's number, from 1. The first is the
// Old Keeper's, beside the east fireplace (oldKeepersPlace): he is really
// there and comes and goes by the quests, so only his brazier is here.
// The rest sit on the floor where their own bodies have room between the
// tables and the pillars, and leave the way to the thrones free
// (TestTheHallHasRoomForAll).
var hallSeats = []hallSeat{
	{fire: [2]float64{30, -52}, stays: true},
	{at: [2]float64{-14, -44}, yaw: 45, fire: [2]float64{-5, -38}},
	{at: [2]float64{42, -22}, yaw: 180, fire: [2]float64{40, -16}},
	{at: [2]float64{-17, -24}, yaw: 0, fire: [2]float64{-11, -24}},
	{at: [2]float64{14, -48}, yaw: 180, fire: [2]float64{5, -41}},
	{at: [2]float64{-43, -23}, yaw: 45, fire: [2]float64{-37, -19}},
	{at: [2]float64{29, -22}, yaw: 180, fire: [2]float64{19, -17}},
	{at: [2]float64{14, -23}, yaw: 180, fire: [2]float64{7, -22}},
	{at: [2]float64{15, -36}, yaw: 180, fire: [2]float64{6, -34}},
	{at: [2]float64{-40, -51}, yaw: -45, fire: [2]float64{-43, -51}},
	{at: [2]float64{-29, -19}, yaw: -90, fire: [2]float64{-29, -26}},
}

// hallGuest is one of the cast with a seat, and how the keeper stands with
// them.
type hallGuest struct {
	who    quest.Member
	helped bool // a quest that seats them is done
	// found of of the Memories they tell are found (quest.Teller).
	found, of int
}

// hallGuests gives everyone with a seat, by seat.
func (g *game) hallGuests() []hallGuest {
	book := g.questBook()
	var out []hallGuest
	for _, m := range book.Cast.Members {
		if m.Seat == 0 {
			continue
		}
		h := hallGuest{who: m}
		for _, q := range book.Quests {
			if slices.Contains(q.Rewards.Seats, m.ID) && g.quests.journal.Done(q.ID) {
				h.helped = true
			}
			if q.Teller() != m.ID {
				continue
			}
			for _, mem := range q.Memories {
				h.of++
				if slices.Contains(g.quests.journal.Memories, mem.ID) {
					h.found++
				}
			}
		}
		out = append(out, h)
	}
	slices.SortFunc(out, func(a, b hallGuest) int { return a.who.Seat - b.who.Seat })
	return out
}

// lit is how high a guest's brazier burns, 0 to 1.
func (h hallGuest) lit() float64 {
	if h.of == 0 || h.found == 0 {
		return 0
	}
	return float64(h.found) / float64(h.of)
}

// hallSpot is a brazier of the hall in the world.
type hallSpot struct {
	fire [3]float64
	lit  float64
}

// hallFar is how far from the hall's middle it is filled, in blocks: the
// cast is drawn no further (castReach).
const hallFar = 200

// hallAt gives a place of the hall in the world, on its floor. ok is false
// away from it or in another world.
func (g *game) hallAt(p [2]float64) (at [3]float64, ok bool) {
	if g.at.realm != proto.Land || g.valley == nil || !g.land.HasKeep() {
		return at, false
	}
	x, y, z := g.land.KeepOrigin()
	mx, mz := float64(x), float64(z)-38
	if math.Hypot(float64(g.cam.X)-mx, float64(g.cam.Z)-mz) > hallFar {
		return at, false
	}
	return [3]float64{float64(x) + p[0] + 0.5, float64(y) + hallFloor, float64(z) + p[1] + 0.5}, true
}

// hallFloor is the top of the hall's floor over the Keep's origin.
const hallFloor = 64

// hallNow gives the hall's braziers, once the keeper has helped anyone.
func (g *game) hallNow() []hallSpot {
	if !slices.ContainsFunc(g.quests.journal.Quests, func(e quest.Entry) bool { return e.Done }) {
		return nil
	}
	var out []hallSpot
	for _, h := range g.hallGuests() {
		if h.who.Seat > len(hallSeats) || !h.helped && h.found == 0 {
			continue
		}
		if at, ok := g.hallAt(hallSeats[h.who.Seat-1].fire); ok {
			out = append(out, hallSpot{fire: at, lit: h.lit()})
		}
	}
	return out
}

// withHall gives those of the cast the server placed, and with them the
// giants in their seats in the hall. Whom the server has placed, anywhere,
// is only there.
func (g *game) withHall() []castSpot {
	folk := g.folk
	if len(g.quests.journal.Quests) == 0 {
		return folk
	}
	for _, h := range g.hallGuests() {
		if !h.helped || h.who.Seat > len(hallSeats) || hallSeats[h.who.Seat-1].stays {
			continue
		}
		if slices.ContainsFunc(g.folk, func(s castSpot) bool { return s.Key == h.who.ID }) {
			continue
		}
		seat := hallSeats[h.who.Seat-1]
		at, ok := g.hallAt(seat.at)
		if !ok {
			return folk
		}
		folk = append(folk[:len(folk):len(folk)], castSpot{Key: h.who.ID, Who: h.who.Model, At: at, Yaw: seat.yaw * math.Pi / 180, Rest: castmodel.Sit})
	}
	return folk
}

// drawHallFires draws the braziers: a stone foot, an iron bowl, and as much
// fire as there are Memories. One without any has a bed of cold coals.
func (s *scene) drawHallFires(w questShown) {
	for _, h := range w.hall {
		x, y, z := float32(h.fire[0]), float32(h.fire[1]), float32(h.fire[2])
		box := func(up, wide, tall float32, c rl.Color) {
			rl.DrawCube(rl.NewVector3(x, y+up+tall/2, z), wide, tall, wide, c)
		}
		stone, iron := rl.NewColor(0x8C, 0x7D, 0x68, 0xFF), rl.NewColor(0x4A, 0x40, 0x38, 0xFF)
		box(0, 1.5, 0.35, stone)
		box(0.35, 0.6, 1.3, stone)
		box(1.65, 1.5, 0.3, iron)
		box(1.95, 2.1, 0.35, iron)
		box(2.3, 1.7, 0.1, rl.NewColor(0x2A, 0x20, 0x1A, 0xFF))
		if h.lit == 0 {
			continue
		}
		tall := float32(0.8 + 1.8*h.lit)
		for i, t := range []struct {
			dx, dz, wide, share float32
			c                   rl.Color
		}{
			{0, 0, 0.95, 1, questInk['g']}, {0.45, 0.25, 0.5, 0.62, questInk['g']}, {-0.4, 0.35, 0.5, 0.7, questInk['g']}, {0.05, -0.5, 0.5, 0.55, questInk['g']},
			{0.1, 0.08, 0.6, 1.18, questInk['G']}, {0.05, 0.05, 0.3, 1.32, questInk['c']},
		} {
			f := float32(1)
			if !w.still {
				f = float32(1 + 0.12*math.Sin(w.t*(5.3+float64(i)*1.9)+h.fire[0]+float64(i)*2.2))
			}
			up := tall * t.share * f
			rl.DrawCube(rl.NewVector3(x+t.dx, y+2.4+up/2, z+t.dz), t.wide, up, t.wide, t.c)
		}
	}
}

// drawHallPage draws the hall as a page: every seat, who sits in it, and
// their brazier with the Memories found of them.
func (s *scene) drawHallPage(g *game, r ui.Rect) {
	k := s.hud
	guests := g.hallGuests()
	helped := 0
	for _, h := range guests {
		if h.helped {
			helped++
		}
	}
	k.Label(r.X, r.Y, fmt.Sprintf("Giants in the hall: %d / %d", helped, len(guests)), ui.Body, ui.Strong, ui.Gold)
	const gap = 8
	cols := 4
	rows := (len(guests) + cols - 1) / cols
	top := r.Y + 28
	wide := (r.W - float32(cols-1)*gap) / float32(cols)
	tall := (r.Y + r.H - top - float32(rows-1)*gap) / float32(max(1, rows))
	for i, h := range guests {
		c := ui.Rect{X: r.X + float32(i%cols)*(wide+gap), Y: top + float32(i/cols)*(tall+gap), W: wide, H: tall}
		face := min(tall-50, wide-96)
		edge := ui.Border
		if h.helped {
			edge = ui.Gold
		}
		k.Box(c, ui.PanelRaised, edge, ui.BorderWidth)
		fr := ui.Rect{X: c.X + 10, Y: c.Y + 10, W: face, H: face}
		name, ink := h.who.Name, ui.Text
		if h.helped {
			s.drawFace(g, h.who.ID, fr)
		} else {
			// An empty seat.
			k.Box(fr, ui.Well, ui.Border, ui.BorderWidth)
			drawQuestPicture(k, "chair", fr.X+face*0.15, fr.Y+face*0.15, face*0.7, 0.4, 1)
			name, ink = "An empty seat", ui.TextDim
			if g.hasMet(h.who.ID) {
				name = h.who.Name
			}
		}
		k.Label(c.X+10, c.Y+face+16, fitIn(k, name, ui.Body, ui.Strong, wide-20), ui.Body, ui.Strong, ink)
		fx := fr.X + face + 10
		fw := c.X + wide - 10 - fx
		drawPageFire(k, fx+fw/2, fr.Y+face-26, min(fw, 56, (face-26)/1.2), h.lit(), g) // a full flame is 1.2 sides tall
		if h.of > 0 {
			words := fmt.Sprintf("%d / %d", h.found, h.of)
			k.Label(fx+fw/2-k.Measure(words, ui.Small, ui.Strong)/2, fr.Y+face-16, words, ui.Small, ui.Strong, ui.Gold)
		}
	}
}

// hasMet says whether the keeper has met one of the cast.
func (g *game) hasMet(id string) bool { return slices.Contains(g.quests.journal.Met, id) }

// drawPageFire draws a small brazier with its foot at x, y, side across.
func drawPageFire(k *ui.Kit, x, y, side float32, lit float64, g *game) {
	box := func(dx, up, wide, tall float32, c rl.Color) {
		k.Box(ui.Rect{X: x + dx*side - wide*side/2, Y: y - up*side - tall*side, W: wide * side, H: tall * side}, c, c, 0)
	}
	iron := rl.NewColor(0x8C, 0x7D, 0x68, 0xFF)
	box(0, 0, 0.5, 0.08, iron)
	box(0, 0.08, 0.14, 0.22, iron)
	box(0, 0.3, 0.8, 0.14, iron)
	if lit == 0 {
		return
	}
	f := float32(1)
	if !g.settings.ReducedMotion {
		f = float32(1 + 0.06*math.Sin(g.quests.age*6+float64(x)))
	}
	tall := float32(0.22+0.5*lit) * f
	box(0, 0.44, 0.52, tall*0.7, questInk['g'])
	box(-0.17, 0.44, 0.16, tall*0.95, questInk['g'])
	box(0.05, 0.44, 0.3, tall, questInk['G'])
	box(0.05, 0.44, 0.14, tall*0.6, questInk['c'])
}
