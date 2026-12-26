package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
)

// potionGame is a game whose player fights and has 2 of 4 charges.
func potionGame() (*game, *float64) {
	g, clock := partGame()
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 50, Most: 100}, proto.Potions{Charges: 2, Most: 4}})
	return g, clock
}

func TestAPressOfThePotionKeyAsksTheServer(t *testing.T) {
	g, _ := potionGame()
	var sent []proto.Request
	g.link = linkFunc(func(r proto.Request) { sent = append(sent, r) })
	g.drinkPotion()
	if len(sent) != 1 || sent[0] != (proto.Drink{}) {
		t.Errorf("sent %v", sent)
	}
	n := len(sent)
	g.mode = building
	g.drinkPotion()
	if len(sent) != n {
		t.Error("Q drinks in build mode, where it runs to the side")
	}
	g.mode, g.quests.tiptoe.on = fighting, true
	g.drinkPotion()
	if len(sent) != n {
		t.Error("Q drinks where nobody fights")
	}
}

// Q drinks in fighting mode, so there it does not run to the side as well.
func TestThePotionKeyDoesNotMoveTheFighter(t *testing.T) {
	g, _ := potionGame()
	down := map[int32]bool{potionKey: true, rl.KeyA: true}
	axis := func(more, less int32) (n float32) {
		if down[more] {
			n++
		}
		if down[less] {
			n--
		}
		return n
	}
	if c := g.pressed(axis); c.Strafe != 0 || c.Turn != -1 {
		t.Errorf("fighting: %+v, want A alone to steer", c)
	}
	g.mode = building
	if c := g.pressed(axis); c.Strafe != -1 {
		t.Errorf("building: %+v, want Q to run to the side", c)
	}
}

// A drink shows its slow part for as long as the server says, and what it has
// still to give.
func TestTheSlowPartOfADrinkShows(t *testing.T) {
	g, clock := potionGame()
	if g.shownVitals().soothed.on {
		t.Fatal("something heals before the drink")
	}
	g.hear([]proto.Event{
		proto.Status{Who: me, What: proto.StatusDrinks, Until: 103, At: 100},
		proto.Potions{Charges: 1, Most: 4, Next: 101, From: 100, Until: 103},
	})
	z := g.shownVitals().soothed
	if want := float32(100 * survival.Built().Potion.SlowHeal); !z.on || math.Abs(float64(z.coming-want)) > 0.01 {
		t.Errorf("just after the drink: %+v, want %v to come", z, want)
	}
	if d := g.drinksNow(g.now()); len(d) != 1 || d[0].Age != 0 {
		t.Errorf("the light of the drink: %+v", d)
	}
	*clock = 103
	if z := g.shownVitals().soothed; z.on || z.coming != 0 || len(g.drinksNow(g.now())) != 0 {
		t.Errorf("when it is over: %+v", z)
	}
}

// Another keeper's drink is seen by the state alone.
func TestAFriendsDrinkIsSeen(t *testing.T) {
	g, _ := potionGame()
	g.hear([]proto.Event{proto.Status{Who: me + 1, What: proto.StatusDrinks, Until: 103, At: 100}})
	d := g.drinksNow(g.now())
	if len(d) != 1 || d[0].Feet != g.others[me+1].shown {
		t.Errorf("drawn: %+v", d)
	}
}

func TestARefusedDrinkSaysWhy(t *testing.T) {
	g, _ := potionGame()
	for why, says := range map[int]bool{proto.DrinkEmpty: true, proto.DrinkFull: true, proto.DrinkSoon: false, proto.DrinkCannot: false} {
		g.said, g.potions.refused = "", 0
		g.hear([]proto.Event{proto.Potions{Charges: 0, Most: 4, Refused: why}})
		if _, shows := since(g.now(), g.potions.refused, refuseShows); !shows || (g.said != "") != says {
			t.Errorf("refused for %d: shows %v and says %q", why, shows, g.said)
		}
	}
}

// Only a small rise by Vitals is the rest: a refill, a respawn and a drink are
// not.
func TestTheRestShimmers(t *testing.T) {
	g, clock := potionGame()
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 54, Most: 100}})
	if !g.shownVitals().soothed.on {
		t.Error("a part of the rest does not show")
	}
	*clock += restShows + 0.01
	if g.shownVitals().soothed.on {
		t.Error("the rest still shows when it has stopped")
	}
	g.hear([]proto.Event{proto.Mended{Who: me, Heal: 35, Health: 89}, proto.Vitals{Who: me, Health: 89, Most: 100}})
	if g.shownVitals().soothed.on {
		t.Error("a heal shows as the rest")
	}
	g.vitals.health = 10
	g.hear([]proto.Event{proto.Vitals{Who: me, Health: 100, Most: 100}})
	if g.shownVitals().soothed.on {
		t.Error("being whole again shows as the rest")
	}
}

func TestAnOrbLiesBlinksAndGoes(t *testing.T) {
	g, clock := potionGame()
	at := g.player.Pos
	at[0] += 5
	g.hear([]proto.Event{
		proto.Orb{ID: 7, Pos: at, From: 100, Until: 130}, proto.Orb{ID: 8, Pos: at, From: 100, Until: 130},
		proto.Orb{ID: 9, Pos: [3]float64{math.NaN(), 0, 0}, From: 100, Until: 130},
	})
	*clock = 110
	orbs := g.orbsNow(g.now())
	if len(orbs) != 2 || orbs[0].Share != 1 || !orbs[0].Pool {
		t.Fatalf("they lie as %+v", orbs)
	}
	lo := 1.0
	for *clock = 125.01; *clock < 130; *clock += 0.05 {
		lo = min(lo, g.orbsNow(g.now())[0].Share)
	}
	if lo > 0.5 || lo < 0.3 {
		t.Errorf("in its last 5 seconds it is as dim as %v", lo)
	}
	*clock = 126
	g.hear([]proto.Event{proto.OrbGone{ID: 7, Why: proto.OrbCharge, At: 126}, proto.OrbGone{ID: 99, Why: proto.OrbOver}})
	*clock += 0.8 * orbFlies
	for _, o := range g.orbsNow(g.now()) {
		if !o.Pool && dist(o.At, g.player.Pos) > 3 {
			t.Errorf("the one taken is at %v, far from its keeper", o.At)
		}
	}
	*clock += orbFlies
	if n := len(g.orbsNow(g.now())); n != 1 {
		t.Errorf("%d orbs are left of 2", n)
	}
	*clock = 131 // and nobody told its end
	if n := len(g.orbsNow(g.now())); n != 0 {
		t.Errorf("%d orbs are left when their time is over", n)
	}
}

// The pips of the most charges stay in the tile's width, and the notches of a
// boss's bar are where the server drops the orbs.
func TestThePipsAndTheNotches(t *testing.T) {
	tile := potionTile(1024, 600)
	for most := 1; most <= survival.MaxCharges; most++ {
		pips := potionPips(tile, most)
		if len(pips) != most || pips[0].X < tile.X-0.01 || pips[most-1].X+pips[most-1].W > tile.X+tile.W+0.01 || pips[0].W < 4 {
			t.Errorf("%d pips: %+v in %+v", most, pips, tile)
		}
	}
	bar := tile
	bar.X, bar.W = 0, 400
	at, past := notchMarks(bar, 0.5)
	if len(at) != 3 || at[0] != 300 || at[1] != 200 || at[2] != 100 || !past[0] || !past[1] || past[2] {
		t.Errorf("the notches at half health: %v, %v", at, past)
	}
	if notched(proto.ObsidianGargoyle) || !notched(proto.NatureElemental) {
		t.Error("the wrong bosses have notches")
	}
}

func TestPotionNotchStaysSpentAfterMending(t *testing.T) {
	g := gardener(t)
	boss := proto.Boss{ID: 7, Kind: proto.NatureElemental, Phase: proto.PhaseBlossom, Health: 390}
	g.hear([]proto.Event{boss, proto.Hurt{ID: 7, By: me, Harm: 20, Health: 370}})
	boss.Health = 390
	g.hear([]proto.Event{boss, boss})
	b, thing := g.bossNow()
	if thing.health != 390 || b.notchShare(thing) > 0.25 {
		t.Errorf("after mending to %d the last notch is lit again", thing.health)
	}
}

func TestDrinkPreviewIncludesOverlappingHeals(t *testing.T) {
	g, clock := potionGame()
	g.hear([]proto.Event{proto.Potions{Charges: 1, Most: 4, From: 100, Until: 103, Next: 101}})
	*clock = 101
	second := proto.Potions{Most: 4, From: 101, Until: 104, Next: 102}
	g.hear([]proto.Event{second, second})
	if got := g.shownVitals().soothed.coming; got != 25 {
		t.Errorf("healing left = %v, want 10 + 15", got)
	}
	g.hear([]proto.Event{proto.Potions{Most: 4, Next: 102}})
	if g.shownVitals().soothed.on {
		t.Error("cancelled drinks still show")
	}
}

func TestPotionDemoShowsHUDWithoutFightFlag(t *testing.T) {
	old := *potionDemoFlag
	t.Cleanup(func() { *potionDemoFlag = old })
	*potionDemoFlag = demoEmpty
	g, _ := potionGame()
	g.mode = building
	g.potionDemo(g.now(), true)
	if !drawsGameUI("empty.png", false, g) || g.mode != fighting {
		t.Error("empty potion screenshot omits the potion slot")
	}
}

func TestPotionRefillAfterTravelKeepsExpiredCooldown(t *testing.T) {
	g, clock := potionGame()
	g.at.realm = proto.Dungeon
	g.hear([]proto.Event{
		proto.Status{Who: me, What: proto.StatusDrinks, At: 1000, Until: 1003},
		proto.Potions{Charges: 1, Most: 4, Next: 1001, From: 1000, Until: 1003},
	})
	*clock += 4
	g.hear([]proto.Event{
		proto.Potions{Charges: 1, Most: 4, Next: 1001},
		proto.Entered{World: proto.Land},
		proto.Potions{Charges: 4, Most: 4, Next: 1001},
	})
	if g.potions.readyAt > g.now() {
		t.Errorf("refill moved the expired cooldown to %v at %v", g.potions.readyAt, g.now())
	}
}
