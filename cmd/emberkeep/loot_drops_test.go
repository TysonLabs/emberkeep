package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTheLootDemoFlag(t *testing.T) {
	defer parseLootDemo("", "")
	for _, c := range []struct {
		flag, join string
		ok         bool
		seconds    float64
	}{
		{"", "", true, 0.7}, {"fountain", "", true, 0.7}, {"fountain,1.5", "", true, 1.5}, {"beams", "", true, 0.7}, {"card", "", true, 0.7},
		{"cards", "", false, 0}, {"beams,2", "", false, 0}, {"fountain,NaN", "", false, 0}, {"fountain,", "", false, 0}, {"card", "a.example", false, 0},
	} {
		err := parseLootDemo(c.flag, c.join)
		if (err == nil) != c.ok || c.ok && lootAsked.seconds != c.seconds {
			t.Errorf("-loot-demo %q: %v, %+v", c.flag, err, lootAsked)
		}
		if !c.ok && lootAsked.what != "" {
			t.Errorf("-loot-demo %q is refused, and shows %q", c.flag, lootAsked.what)
		}
	}
}

func TestTheLootCardSaysWhatChanges(t *testing.T) {
	sword := &loot.Item{Slot: loot.MainHand, Rarity: loot.Rare, Tier: loot.AmberGilt, Numbers: loot.Numbers{Attack: 22, Health: 10}, Weapon: progress.SwordShield}
	shield := &loot.Item{Slot: loot.OffHand, Rarity: loot.Uncommon, Tier: loot.CragCrystal, Numbers: loot.Numbers{Defense: 9}, Weapon: progress.NoWeapon}
	great := demoGreat()
	great.Numbers = loot.Numbers{Attack: 34, Health: 10}
	l := lootSeen{worn: loot.Worn{loot.MainHand: sword, loot.OffHand: shield}}
	c := l.cardOf(great)
	want := [3]lootRow{{"Attack", 34, 12}, {"Defense", 0, -9}, {"Health", 10, 0}}
	if c.rows != want {
		t.Errorf("the rows are %v, not %v", c.rows, want)
	}
	if c.name != "Heartfire Greatsword" || c.perk != "Warm Spark" || c.does == "" {
		t.Errorf("its name and perk: %+v", c)
	}
	for _, p := range []*loot.Item{sword, shield} {
		if n := loot.Built().Name(*p); !strings.Contains(c.instead, n) {
			t.Errorf("%q does not say that the %s comes off", c.instead, n)
		}
	}
	great.Rarity = loot.Uncommon
	if c := l.cardOf(great); c.perk != "" {
		t.Error("an Uncommon piece has a perk")
	}
	l = lootSeen{worn: loot.Worn{loot.MainHand: &great}}
	if c := l.cardOf(*shield); c.rows[0].by != -34 || c.rows[1].by != 9 {
		t.Errorf("a shield in place of a two-handed weapon: %v", c.rows)
	}
	if c := (&lootSeen{}).cardOf(loot.Item{Slot: loot.Ring, Numbers: loot.Numbers{Health: 3}}); c.rows[2].by != 3 || strings.Contains(c.instead, "Swaps") {
		t.Errorf("against an empty slot: %+v", c)
	}
}

func TestEveryPieceOfLootHasAShape(t *testing.T) {
	for s := range loot.Slots {
		if len(lootBoxes[s]) == 0 {
			t.Errorf("a %s has no shape", s.ID())
		}
		for _, b := range lootBoxes[s] { // two of them, side by side, fit in lootdrop.Gap
			if r := math.Hypot(math.Abs(float64(b.x))+float64(b.w)/2, math.Abs(float64(b.z))+float64(b.d)/2); r > lootdrop.Gap/2 {
				t.Errorf("a %s reaches %.2f blocks out: over its neighbour", s.ID(), r)
			}
		}
	}
}

// The card stays clear of the middle of the screen, where the fight and its
// marks are, and of the health bar, on the smallest screens too.
func TestTheLootCardFitsAndLeavesTheFightFree(t *testing.T) {
	const tall = 290 // with a perk of two lines
	for _, win := range [][2]int{{1024, 600}, {1280, 720}, {1920, 1080}, {3840, 2160}} {
		for name, off := range uiSizeOffsets {
			sc := ui.AutoScale(win[0], win[1], off)
			w, h := float32(win[0])/sc, float32(win[1])/sc
			v := planVitals(fighting, w, h, true, true, false)
			r := lootCardAt(h, v.top, tall)
			if r.X < 0 || r.Y < 0 || r.Y+r.H > v.top || r.X+r.W > w*0.3 {
				t.Errorf("%v at UI size %v: the card is at %+v, with the health's part from %.0f, on %.0f by %.0f", win, name, r, v.top, w, h)
			}
		}
	}
}

func TestThereIsNoLootCardOverADangerMark(t *testing.T) {
	g := fighter()
	if !g.showsLootCard(0) {
		t.Fatal("no card with nothing in its way")
	}
	if g.showsLootCard(1) {
		t.Error("a card while a danger mark shows")
	}
	g.menu.open = true
	if g.showsLootCard(0) {
		t.Error("a card over a menu")
	}
}

func demoFountainOf(n int, at float64) []lootdrop.Drop {
	return lootdrop.Fountain(demoItems(n), [3]float64{0, 5, 0}, at, 1, func(x, z float64) float64 { return 4 })
}

func TestAFountainIsHeardAsItsBestPiece(t *testing.T) {
	g := fighter()
	h, frame := listening(t, g)
	g.dropLoot(demoFountainOf(20, g.now()))
	frame(1.0 / 60)
	full, all := 0, 0
	for _, c := range h.cues {
		h.known(c.Event)
		if _, chime := loot.RarityByID(strings.TrimPrefix(c.Event, "loot.")); !chime {
			continue
		}
		all++
		if c.Gain == 1 {
			full++
			if c.Event != "loot.legendary" || c.Delay <= 0 || c.Delay > 3 {
				t.Errorf("in full: %+v", c)
			}
		}
	}
	if full != 1 || all > 3 {
		t.Errorf("%d sounds, %d in full", all, full)
	}
	h.take()
	g.lootNow(g.now())
	frame(1.0 / 60)
	for _, e := range h.take() {
		if strings.HasPrefix(e, "loot.") {
			t.Errorf("%s is heard again", e)
		}
	}
}

func TestTheChimesOfLootAreALadder(t *testing.T) {
	was := 0.0
	for r := loot.Common; r < loot.Rarities; r++ {
		e := audio.Built().Events["loot."+r.ID()]
		if e == nil {
			t.Fatalf("no sound for %s", r.Name())
		}
		if e.Gain <= was {
			t.Errorf("%s is no louder than the rarity before it", r.Name())
		}
		was = e.Gain
	}
}

func TestLootShowsOnceItHasPoppedUp(t *testing.T) {
	g := fighter()
	setNow(g, 100)
	g.dropLoot(demoFountainOf(3, 101))
	if n := len(g.lootNow(100)); n != 0 {
		t.Errorf("%d pieces before the pop", n)
	}
	for _, l := range g.lootNow(110) {
		if !l.light.Lies || l.pose.At != l.light.At {
			t.Errorf("long after, a piece is at %v with its light at %v", l.pose.At, l.light.At)
		}
	}
	g.settings.ReducedMotion = true
	if ls := g.lootNow(101.2); len(ls) != 3 || !ls[0].light.Lies {
		t.Errorf("with Reduced motion the pieces fly: %d", len(ls))
	}
}

type lootListener struct{ *heardList }

func (h lootListener) Cue(c audio.Cue) audio.Handle {
	if strings.HasPrefix(c.Event, "loot.") {
		// Stage.Cue culls distant sounds using the last Frame's ears.
		if math.Hypot(c.Pos[0]-h.last.Ears[0], c.Pos[2]-h.last.Ears[2]) >= audio.Built().Events[c.Event].Distance.Far {
			return 0
		}
	}
	return h.heardList.Cue(c)
}

func TestFirstLootFountainIsAudible(t *testing.T) {
	defer parseLootDemo("", "")
	if err := parseLootDemo("fountain", ""); err != nil {
		t.Fatal(err)
	}
	g := fighter()
	setNow(g, 100)
	h := lootListener{&heardList{t: t, loops: map[string]string{}}}
	g.snd = newDirector(h)
	g.lootDemo(g.now(), true, false, false)
	g.snd.hear(g, nil, g.volleyNow(nil), true, 1.0/60)
	wants(t, h.take(), "loot.legendary")
}

func TestLootCardUsesTheDrawnFrame(t *testing.T) {
	g := fighter()
	d := lootdrop.Drop{From: g.player.Pos, To: g.player.Pos, At: 100}
	g.dropLoot([]lootdrop.Drop{d})
	g.lootNow(d.Lies() - 0.001)
	setNow(g, d.Lies()+0.001)
	if _, ok := g.lootLooked(&g.cam); ok {
		t.Error("a card for a piece still bouncing in this frame")
	}
	g.lootNow(g.now())
	if _, ok := g.lootLooked(&g.cam); !ok {
		t.Error("no card on landing")
	}
}

func TestLootDemoCardsMatchTheirRarity(t *testing.T) {
	defer parseLootDemo("", "")
	g := fighter()
	for _, mode := range []string{"beams", "card"} {
		if err := parseLootDemo(mode, ""); err != nil {
			t.Fatal(err)
		}
		for _, d := range g.demoDrops(0, 1, false) {
			it := d.Item
			if it.Unique != "" {
				continue
			}
			want, ok := loot.Built().Piece(it.Slot, it.Tier, it.Rarity, it.Weapon)
			if !ok || it.Numbers != want.Numbers {
				t.Errorf("%s %s %s: got %v, want %v", mode, it.Rarity.Name(), it.Slot.ID(), it.Numbers, want.Numbers)
			}
		}
	}
}
