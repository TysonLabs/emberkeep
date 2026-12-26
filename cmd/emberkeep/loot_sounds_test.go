package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// cuesOf gives the cues of an event, in the order they were given.
func cuesOf(h *heardList, event string) []audio.Cue {
	var out []audio.Cue
	for _, c := range h.cues {
		if c.Event == event {
			out = append(out, c)
		}
	}
	return out
}

// dropAt is one piece of the server's that lies at the player's feet.
func dropAt(g *game, id int, at float64, r loot.Rarity) proto.LootDropped {
	to := g.player.Pos
	to[0]++
	return proto.LootDropped{From: to, Drops: []proto.LootDrop{{ID: id, Item: loot.Item{Slot: loot.Helm, Rarity: r}, To: to, At: at}}}
}

// The pop, a tick for each piece that lands, then the chime (#607).
func TestAFountainPopsThenLandsThenChimes(t *testing.T) {
	g := fighter()
	h, frame := listening(t, g)
	drops := demoFountainOf(5, g.now())
	g.dropLoot(drops)
	from := g.now()
	frame(1.0 / 60)
	if n := len(cuesOf(h, "loot.land")); n != 0 {
		t.Errorf("%d landings are given to the mixer while the pieces fly", n)
	}
	for range 180 {
		g.lootNow(g.now())
		frame(1.0 / 60)
	}
	pops, lands, chimes := cuesOf(h, "loot.fountain_pop"), cuesOf(h, "loot.land"), cuesOf(h, "loot.legendary")
	if len(pops) != 1 || len(lands) != len(drops) || len(chimes) != 1 {
		t.Fatalf("%d pops, %d landings, %d chimes", len(pops), len(lands), len(chimes))
	}
	if math.Abs(pops[0].Delay) > 0.05 {
		t.Errorf("the pop is %.2f s after the drop", pops[0].Delay)
	}
	best := slices.IndexFunc(drops, func(d lootdrop.Drop) bool { return d.Item.Rarity == loot.Legendary })
	if after := chimes[0].Delay - (drops[best].Touches() - from); after < 0.15 || after > 0.25 {
		t.Errorf("the chime is %.2f s after its piece lands", after)
	}

	g.lootNow(g.now())
	h.take()
	g.settings.ReducedMotion = true
	g.dropLoot(demoFountainOf(5, g.now()))
	for range 180 {
		frame(1.0 / 60)
		g.lootNow(g.now())
	}
	pops, lands, chimes = cuesOf(h, "loot.fountain_pop"), cuesOf(h, "loot.land"), cuesOf(h, "loot.legendary")
	if len(pops) != 1 || len(lands) != 0 || len(chimes) != 1 || chimes[0].Delay > 0.6 {
		t.Errorf("with Reduced motion: %d pops, %d landings, chimes %+v", len(pops), len(lands), chimes)
	}
}

// The server stamps a drop on its own clock, which began at another moment
// than this game's.
func TestServerLootIsHeardOnThisGamesClock(t *testing.T) {
	g := fighter()
	setNow(g, 1000)
	h, frame := listening(t, g)
	g.sclock = serverClock{}
	g.hear([]proto.Event{dropAt(g, 7, 40, loot.Legendary)})
	frame(1.0 / 60)
	if len(cuesOf(h, "loot.fountain_pop")) != 1 || len(cuesOf(h, "loot.legendary")) != 1 {
		t.Errorf("a drop at the server's 40 s, heard at once: %v", h.take())
	}
	if ls := g.lootNow(1000.1); len(ls) != 1 || ls[0].pose.Lies {
		t.Errorf("it does not fly: %+v", ls)
	}
}

// One sound for one piece picked up: the rarer, the higher.
func TestAPickupIsOneSoundByRarity(t *testing.T) {
	was := 0.0
	for r := loot.Common; r < loot.Rarities; r++ {
		g := fighter()
		h, _ := listening(t, g)
		g.hear([]proto.Event{dropAt(g, 7, g.now(), r)})
		h.take()
		found := proto.Found{Found: gear.Found{Pieces: []gear.Piece{{Slot: loot.Helm, Rarity: r}}}}
		g.snd.hears(g, proto.LootNote{Note: proto.LootTaken, ID: 7})
		g.snd.hears(g, found)
		if len(h.cues) != 1 || h.cues[0].Event != "loot.pickup" || h.cues[0].Speed <= was {
			t.Fatalf("%s: %+v, after a speed of %v", r.Name(), h.cues, was)
		}
		was = h.cues[0].Speed
		h.take()
		g.snd.hears(g, found) // a win's, later
		if len(h.cues) != 1 || h.cues[0].Event == "loot.pickup" {
			t.Errorf("%s found in a win: %+v", r.Name(), h.cues)
		}
		h.take()
		g.snd.hears(g, proto.LootNote{Note: proto.LootFull, ID: 7})
		if len(h.cues) != 0 {
			t.Errorf("with a full pack: %+v", h.cues)
		}
	}
}

// The tick of the card is once for a piece, and never in a fight.
func TestTheCardTicksOnceForAPiece(t *testing.T) {
	g := fighter()
	h, _ := listening(t, g)
	at := g.now()
	g.hear([]proto.Event{dropAt(g, 7, at, loot.Rare)})
	setNow(g, at+10)
	see := func(sc *scene) int {
		h.take()
		g.lootNow(g.now())
		g.snd.lootSounds(g, sc)
		return len(cuesOf(h, "loot.compare_show"))
	}
	danger := &scene{telegraphs: make([]telegraph.Telegraph, 1)}
	if n := see(danger); n != 0 {
		t.Errorf("%d ticks while a danger mark shows", n)
	}
	if n := see(&scene{}); n != 1 {
		t.Errorf("%d ticks as the card shows", n)
	}
	home := g.player.Pos
	g.player.Pos[0] += 40
	see(&scene{})
	g.player.Pos = home
	if n := see(&scene{}); n != 0 {
		t.Errorf("%d ticks as the card of the same piece shows again", n)
	}
}

// No sound of loot is as loud as its rarest chime, and the small ones stay
// under the chimes that matter.
func TestSmallLootSoundsAreQuiet(t *testing.T) {
	ev := audio.Built().Events
	for _, n := range []string{"loot.fountain_pop", "loot.land", "loot.pickup", "loot.compare_show", "loot.stand_place"} {
		if ev[n] == nil {
			t.Fatalf("no event %s", n)
		}
		if ev[n].Gain >= ev["loot.epic"].Gain {
			t.Errorf("%s is as loud as an Epic chime", n)
		}
	}
	if q := ev["loot.compare_show"].Gain; q > ev["menus.move"].Gain/2 {
		t.Errorf("the card's tick has gain %v", q)
	}
}

func TestAPieceOnTheStandHasASoundOfItsOwn(t *testing.T) {
	g := fighter()
	h, _ := listening(t, g)
	kit := demoStandKit(putStand(t, g, 1, 0))
	i := slices.IndexFunc(kit.Pieces, func(p gear.Piece) bool { return kit.OnStand(p.ID) })
	if i < 0 {
		t.Fatal("nothing on the stand")
	}
	h.take()
	g.snd.hears(g, proto.Gear{Act: proto.ActStand, Piece: kit.Pieces[i].ID, Kit: kit})
	wants(t, h.take(), "loot.stand_place")
}

// The director runs before the pieces are placed for a frame, so the tick of
// a card out of F's reach may come one frame after the card, and no later.
func TestTheCardOfAPieceFartherOffTicksToo(t *testing.T) {
	g := fighter()
	h, _ := listening(t, g)
	e := dropAt(g, 7, g.now(), loot.Rare)
	e.Drops[0].To[0] = g.player.Pos[0] + 5
	g.hear([]proto.Event{e})
	at := g.loot.drops[0].Lies()
	g.lootNow(at - 0.01)
	for i := range 2 {
		setNow(g, at+0.001+float64(i)/60)
		g.snd.lootSounds(g, &scene{})
		g.lootNow(g.now())
	}
	if n := len(cuesOf(h, "loot.compare_show")); n != 1 {
		t.Errorf("%d ticks", n)
	}
}
