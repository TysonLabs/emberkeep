package main

import (
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// What this game shows of the perks of worn gear (#604, "Perks" in
// docs/loot_and_gear.md): the light of Lantern Light, which charmLamps shines,
// and the sparks of Warm Spark. The server does the rest.

// lanternLight says whether a keeper has the perk Lantern Light now.
func (g *game) lanternLight(who int) bool {
	if who != me {
		return g.charms.lantern[who]
	}
	return g.kit().HasPerk(loot.LanternLight, g.inHand())
}

// underRock says how dark it is where a keeper stands for the rock over them,
// from 0 to 1: 1 deep in a cavern.
func (g *game) underRock(at [3]float64) float32 {
	if g.valley == nil {
		return 0
	}
	return mesh.Darkness(g.valley, at[0], at[1]+physics.EyeHeight, at[2])
}

// warmSpark is a spark of the perk Warm Spark on its way.
type warmSpark struct {
	from, to  [3]float64
	on        int // the creature it flies to
	at, lands float64
}

const (
	sparkCubes = 4 // a spark and its tail
	sparkGap   = 0.13
	sparkArch  = 0.5  // how high it goes over the straight line
	sparkSide  = 0.24 // the first cube's side, in blocks
)

// sparkFlies takes a spark the server tells of.
func (g *game) sparkFlies(e proto.PerkSpark) {
	from, to := g.things[e.From], g.things[e.To]
	if from == nil || to == nil || !finite(e.At, e.Lands) || e.Lands <= e.At {
		return
	}
	g.charms.sparks = append(g.charms.sparks, warmSpark{bodyMiddle(from), bodyMiddle(to), e.To, e.At, e.Lands})
}

// bodyMiddle gives the middle of a thing's body as it is drawn.
func bodyMiddle(t *seen) [3]float64 {
	if t.beast != nil {
		return up(t.beast.shown, max(t.beast.top, 1)/2)
	}
	return up(t.pos, 1)
}

// passSparks gives where the cubes of each spark are now, and forgets those
// that have landed.
func (g *game) passSparks() (out [][3]float64) {
	c, now := &g.charms, g.sclock.server(g.now())
	c.sparks = slices.DeleteFunc(c.sparks, func(s warmSpark) bool { return now >= s.lands })
	for i := range c.sparks {
		s := &c.sparks[i]
		if t := g.things[s.on]; t != nil {
			s.to = bodyMiddle(t)
		}
		for n := range sparkCubes {
			u := min(max((now-s.at)/(s.lands-s.at)-sparkGap*float64(n), 0), 1)
			var at [3]float64
			for a := range at {
				at[a] = s.from[a] + (s.to[a]-s.from[a])*u
			}
			at[1] += sparkArch * 4 * u * (1 - u)
			out = append(out, at)
		}
	}
	return out
}

var sparkGold = rl.NewColor(0xF5, 0xC4, 0x51, 255) // loot's gold (docs/loot_and_gear.md)

// sparkInks are a spark's colours, first to last: cream and gold, and never the
// orange of danger.
var sparkInks = [sparkCubes]rl.Color{partCream, sparkGold, sparkGold, sparkGold}

func drawSparks(at [][3]float64) {
	for i, p := range at {
		n := i % sparkCubes
		side := float32(sparkSide) * (1 - 0.2*float32(n))
		rl.DrawCube(rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])), side, side, side, sparkInks[n])
	}
}

// demoSpark puts two creatures before the player with a spark half way between
// them, for a picture: "-menu perk-warm_spark".
func demoSpark(g *game) {
	fx, _, fz := g.cam.Forward()
	d := math.Hypot(float64(fx), float64(fz))
	ax, az := float64(fx)/d, float64(fz)/d
	now := g.sclock.server(g.now())
	const first = 90001
	for i, side := range [2]float64{-1.8, 1.8} {
		x, z := g.player.Pos[0]+ax*8-az*side, g.player.Pos[2]+az*8+ax*side
		g.hear([]proto.Event{proto.Thing{ID: first + i, Kind: proto.BarfBlob, Pos: [3]float64{x, g.markHeight(x, z), z}, Yaw: math.Atan2(-az, -ax), Health: 24, Most: 32, Since: now - 10, Level: 5}})
	}
	now = g.sclock.server(g.now()) // a Thing may set the clock
	g.hear([]proto.Event{proto.PerkSpark{Who: me, From: first, To: first + 1, At: now - 0.6, Lands: now + 0.4}})
}

// ofPerk says whether harm is a perk's and no blow of the keeper's: its number
// shows, but it neither shakes the picture nor sounds like the weapon.
func ofPerk(cause int) bool { return cause == proto.CauseSpark || cause == proto.CauseThorns }
