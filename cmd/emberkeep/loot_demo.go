package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The -loot-demo flag (#604): loot on the ground before the keeper, made by
// this program alone, to look at, to listen to and to measure.
var lootDemoFlag = flag.String("loot-demo", "", "show loot on the ground before the start, in this game's own copy only (#604): "+
	"fountain (pieces pop up, fly and land; in play again every few seconds, with their chimes), beams (one piece of each rarity) or card (a piece beside you, with its card). "+
	"With -screenshot, fountain,SECONDS takes the picture that long after the pop (default 0.7). With -bench, fountain and beams have 20 pieces")

const (
	demoFountain = "fountain"
	demoBeams    = "beams"
	demoCard     = "card"
)

// lootAsked is the flag: what to show, and for a picture how long after the
// pop.
var lootAsked struct {
	what    string
	seconds float64
}

func parseLootDemo(s, join string) error {
	lootAsked.what, lootAsked.seconds = "", 0.7
	if s == "" {
		return nil
	}
	what, after, timed := strings.Cut(s, ",")
	if what != demoFountain && what != demoBeams && what != demoCard || timed && what != demoFountain {
		return fmt.Errorf("-loot-demo %q: it is fountain, fountain,SECONDS, beams or card", s)
	}
	if timed {
		v, err := strconv.ParseFloat(after, 64)
		if err != nil || !(v >= 0 && v <= 60) {
			return fmt.Errorf("-loot-demo %q: %q is not a number from 0 to 60", s, after)
		}
		lootAsked.seconds = v
	}
	if join != "" {
		return errors.New("-loot-demo is for a game of your own: not with -join")
	}
	lootAsked.what = what
	return nil
}

// lootDemo is the flag's loot as it goes.
type lootDemo struct {
	made   bool
	thrown float64 // when the fountain was last thrown
	times  uint32
}

// demoAgain is how long after a fountain the next one comes, in seconds.
const demoAgain = 6.0

// demoLies is how long ago the pieces of the demos that only lie popped up.
const demoLies = 30.0

// lootDemo puts the flag's loot on the ground once the land is drawn. In a
// picture time stands still: the pieces are always as long after their pop.
func (g *game) lootDemo(now float64, ready, picture, bench bool) {
	if lootAsked.what == "" || !ready || g.busy() {
		return
	}
	d := &g.loot.demo
	after := demoLies
	if lootAsked.what == demoFountain {
		after = 0
		if picture {
			after = lootAsked.seconds
		}
	}
	again := !picture && lootAsked.what == demoFountain && now >= d.thrown+demoAgain
	if d.made && !again {
		if picture { // hold them at their moment
			for i := range g.loot.drops {
				g.loot.drops[i].At += now - d.thrown
			}
			d.thrown = now
		}
		return
	}
	d.made, d.thrown = true, now
	d.times++
	g.loot.drops = nil
	g.dropLoot(g.demoDrops(now-after, d.times, bench))
}

// demoDrops makes the flag's pieces, which popped up at a time.
func (g *game) demoDrops(at float64, seed uint32, bench bool) []lootdrop.Drop {
	fx, _, fz := g.cam.Forward()
	long := math.Max(1e-6, math.Hypot(float64(fx), float64(fz)))
	ax, az := float64(fx)/long, float64(fz)/long
	feet := g.player.Pos
	ground := func(x, z float64) float64 { return floorUnder(g.valley, x, feet[1]+3, z) }
	// spot gives the ground so far ahead of the keeper and to the right.
	spot := func(ahead, right float64) [3]float64 {
		x, z := feet[0]+ax*ahead-az*right, feet[2]+az*ahead+ax*right
		return [3]float64{x, ground(x, z), z}
	}
	lying := func(it loot.Item, to [3]float64, n int) lootdrop.Drop {
		return lootdrop.Drop{Item: it, From: to, To: to, At: at, Seed: seed + uint32(n)*7919}
	}
	switch lootAsked.what {
	case demoFountain:
		from := spot(8, 3.5) // beside the keeper, who else hides it in third person
		from[1] += 0.5
		n := 9
		if bench {
			n = demoMany
		}
		return lootdrop.Fountain(demoItems(n), from, at, seed, ground)
	case demoBeams:
		rows := 1
		if bench {
			rows = demoMany / int(loot.Rarities)
		}
		var out []lootdrop.Drop
		for i, it := range demoItems(rows * int(loot.Rarities)) {
			col, row := i%int(loot.Rarities), i/int(loot.Rarities)
			it, _ = loot.Built().Piece(it.Slot, it.Tier, loot.Rarity(col), it.Weapon)
			out = append(out, lying(it, spot(8+2.5*float64(row), 2.2*float64(col-2)+1.1), i))
		}
		return out
	}
	boots, _ := loot.Built().Piece(loot.Boots, loot.MeadowCopper, loot.Uncommon, progress.NoWeapon)
	ring, _ := loot.Built().Piece(loot.Ring, loot.MeadowCopper, loot.Rare, progress.NoWeapon)
	sword, shield := demoWorn()
	g.loot.worn = loot.Worn{loot.MainHand: sword, loot.OffHand: shield}
	return []lootdrop.Drop{
		lying(demoGreat(), spot(4, 1.3), 0),
		lying(boots, spot(5, 3.4), 1),
		lying(ring, spot(5.2, -2.2), 2),
	}
}

// demoMany is how many pieces a bench has in view.
const demoMany = 20

// demoItems gives n pieces of all slots: many plain ones, and the best one
// a Legendary.
func demoItems(n int) []loot.Item {
	rarities := []loot.Rarity{loot.Common, loot.Uncommon, loot.Legendary, loot.Common, loot.Rare, loot.Uncommon, loot.Epic, loot.Common, loot.Rare, loot.Uncommon}
	out := make([]loot.Item, n)
	for i := range out {
		out[i], _ = loot.Built().Piece(loot.Slot((i*3)%int(loot.Slots)), loot.MeadowCopper, rarities[i%len(rarities)], progress.SwordShield)
	}
	return out
}

// demoGreat is the piece of the card: a boss's weapon for both hands, so that
// one number goes up and one down.
func demoGreat() loot.Item {
	it, _ := loot.Built().Unique("heartfire_greatsword")
	return it
}

// demoWorn is what the keeper of the card wears.
func demoWorn() (sword, shield *loot.Item) {
	a, _ := loot.Built().Piece(loot.MainHand, loot.AmberGilt, loot.Rare, progress.SwordShield)
	b, _ := loot.Built().Piece(loot.OffHand, loot.CragCrystal, loot.Uncommon, progress.NoWeapon)
	return &a, &b
}
