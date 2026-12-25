package main

import (
	"errors"
	"flag"
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The -stand-demo flag (#604): dressed armour stands before the keeper, put up
// by this program alone, to look at and to measure.
var standDemoFlag = flag.String("stand-demo", "", "show armour stands with gear on before the start, in this game's own copy only (#604): "+
	"row (one in the gear of each tier), hall (20 of them, for -bench) or screen (the screen that dresses one, for -screenshot)")

var standAsked string

func parseStandDemo(s, join string) error {
	standAsked = ""
	switch {
	case s == "":
		return nil
	case s != "row" && s != "hall" && s != "screen":
		return fmt.Errorf("-stand-demo %q: it is row, hall or screen", s)
	case join != "":
		return errors.New("-stand-demo is for a game of your own: not with -join")
	}
	standAsked = s
	return nil
}

// demoStands is how many stands the hall has, and demoAcross how many in a row.
const demoStands, demoAcross = 20, 7

// standDemo puts the flag's stands up once the land is drawn.
func (s *scene) standDemo(g *game, ready bool) {
	if standAsked == "" || !ready || s.meshing() || g.busy() {
		return
	}
	if standAsked == "screen" && g.stands.demo {
		g.gear.last.Kit = g.stands.kit // whatever the server says of the real one
	}
	if g.stands.demo {
		return
	}
	g.stands.demo = true
	s.detail.callOff() // its jobs read the world, which is written to here
	fx, _, fz := g.cam.Forward()
	long := math.Max(1e-6, math.Hypot(float64(fx), float64(fz)))
	ax, az := float64(fx)/long, float64(fz)/long
	n := int(loot.Tiers) - 1
	if standAsked == "hall" {
		n = demoStands
	}
	chunks := map[[3]int]bool{}
	var last gear.Place
	for i := range n {
		col, row := i%demoAcross, i/demoAcross
		ahead, right := 7+3*float64(row), 2.2*(float64(col)-float64(min(n, demoAcross)-1)/2)
		x, z := g.player.Pos[0]+ax*ahead-az*right, g.player.Pos[2]+az*ahead+ax*right
		y := floorUnder(g.valley, x, g.player.Pos[1]+3, z)
		at := gear.Place{Home: [3]int{int(math.Floor(x)), int(math.Floor(y)), int(math.Floor(z))},
			Fitting: world.Fitting{ID: fitting.ArmourStand, At: [3]uint8{7, 0, 7}, Turn: towards(-ax, -az)}}
		if !g.valley.AddFitting(at.Home[0], at.Home[1], at.Home[2], at.Fitting) {
			continue
		}
		last = at
		chunks[[3]int{at.Home[0] / world.ChunkSize, at.Home[1] / world.ChunkSize, at.Home[2] / world.ChunkSize}] = true
		g.learnStand(demoStand(at, i))
	}
	var list [][3]int
	for c := range chunks {
		list = append(list, c)
	}
	s.remesh(g.valley, list)
	if standAsked == "screen" {
		g.stands.kit = demoStandKit(last)
		g.gear.last.Kit = g.stands.kit
		g.openStand(last)
	}
}

// towards gives the turn of a fitting that looks along (x, z), most nearly.
func towards(x, z float64) uint8 {
	switch {
	case math.Abs(z) >= math.Abs(x) && z >= 0:
		return 0
	case math.Abs(z) >= math.Abs(x):
		return 2
	case x < 0:
		return 1
	}
	return 3
}

// demoStand gives the i-th stand's gear: a tier's whole set, with a weapon of
// each type in turn.
func demoStand(at gear.Place, i int) proto.Stand {
	e := proto.Stand{Who: me, At: at, Weapon: progress.Type(i % int(progress.Types))}
	tier := loot.Tier(i%(int(loot.Tiers)-1) + 1)
	for s := range e.Gear {
		e.Gear[s].Tier = tier
	}
	if !e.Weapon.Built() {
		e.Weapon = progress.SwordShield
	}
	if loot.Built().Weapons[e.Weapon].TwoHanded {
		e.Gear[loot.OffHand] = gear.Shown{}
	}
	return e
}

// demoStandKit is the sample keeper's gear with some on a stand and some more
// to put there.
func demoStandKit(at gear.Place) gear.Kit {
	k := sampleKit()
	add := func(slot loot.Slot, tier loot.Tier, r loot.Rarity, w progress.Type) uint32 {
		it, _ := loot.Built().Piece(slot, tier, r, w)
		p := gear.PieceOf(it)
		p.ID = k.Next
		k.Next++
		k.Pieces = append(k.Pieces, p)
		return p.ID
	}
	for _, slot := range []loot.Slot{loot.Chest, loot.Legs, loot.Boots, loot.Cape} {
		k, _ = k.Show(at, add(slot, loot.AmberGilt, loot.Rare, progress.NoWeapon))
	}
	k, _ = k.Show(at, add(loot.MainHand, loot.AmberGilt, loot.Epic, progress.SwordShield))
	for _, r := range []loot.Rarity{loot.Common, loot.Rare, loot.Legendary} {
		add(loot.Helm, loot.Tier(int(r)%5+1), r, progress.NoWeapon)
	}
	return k
}
