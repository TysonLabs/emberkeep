package main

import (
	"image/color"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The sealed arenas of bosses (#670): the game holds its own body inside the
// edge the server told it of, as the server does, and draws the edge as a low
// wall of mist. See "Sealed arenas" in docs/ui.md.

// shutArena is an arena the server said is shut. shown and gone are when it
// came and went on this game's clock, and open says that it went.
type shutArena struct {
	proto.Arena
	edge        physics.Edge
	shown, gone float64
	open        bool
	foot        []float32 // how high the ground is along its wall, worked out once
}

const (
	arenaMost  = 32  // no more arenas are shut at once
	arenaFade  = 0.5 // seconds in which its wall comes and goes
	arenaSides = 72  // pieces of a circle's wall
	arenaBands = 5   // and of its height, each fainter than the one below
)

// arenaHears takes what the server says of a boss's arena.
func (g *game) arenaHears(e proto.Arena) {
	if !finite(e.At[0], e.At[1], e.At[2], e.Radius, e.Half[0], e.Half[1], e.From, e.Until) || e.Radius < 0 || e.Radius > 200 || e.Half[0] < 0 || e.Half[1] < 0 {
		return
	}
	was := g.arenas[e.Boss]
	if e.Until != 0 {
		if was != nil && !was.open {
			was.open, was.gone = true, g.now()
		}
		return
	}
	if was == nil && len(g.arenas) >= arenaMost {
		return
	}
	a := &shutArena{Arena: e, edge: physics.Edge{At: [2]float64{e.At[0], e.At[2]}, Half: e.Half, Radius: e.Radius}, shown: g.now()}
	if was != nil && !was.open && was.edge == a.edge {
		a.shown, a.foot = was.shown, was.foot
	}
	if g.arenas == nil {
		g.arenas = map[int]*shutArena{}
	}
	g.arenas[e.Boss] = a
}

// enclosure gives the edge that holds this keeper, if one does.
func (g *game) enclosure() (physics.Edge, bool) {
	for _, a := range g.arenas {
		if !a.open && slices.Contains(a.Inside, me) {
			return a.edge, true
		}
	}
	return physics.Edge{}, false
}

// arenaWall is a piece of wall to draw: along pts from the ground, high blocks
// tall, in a colour whose alpha is that at its foot.
type arenaWall struct {
	pts  [][3]float32
	high float32
	ink  color.RGBA
}

// arenaWalls gives the walls to draw now, and lets go of those that are gone.
func (g *game) arenaWalls() []arenaWall {
	var out []arenaWall
	now, high := g.now(), float32(arenas.Built().Wall)
	for id, a := range g.arenas {
		show := 1.0
		if !g.settings.ReducedMotion {
			show = min(1, (now-a.shown)/arenaFade)
		}
		if a.open {
			if show = min(show, 1-(now-a.gone)/arenaFade); show <= 0 {
				delete(g.arenas, id)
				continue
			}
		}
		out = append(out, arenaWall{pts: a.line(g), high: high, ink: g.arenaInk(id, show)})
	}
	return out
}

// arenaInk is cool white with half of the boss's own muted colour in it.
func (g *game) arenaInk(boss int, show float64) color.RGBA {
	ink := [3]uint8{0xE6, 0xF0, 0xF5}
	if t := g.things[boss]; t != nil {
		if c, ok := arenas.Built().Looks[creatureFolders[t.kind]]; ok {
			for i := range ink {
				ink[i] = uint8((int(ink[i]) + int(c[i])) / 2)
			}
		}
	}
	return color.RGBA{ink[0], ink[1], ink[2], uint8(200 * max(0, show))}
}

// line gives where an arena's wall stands: all round a circle, and in a
// dungeon, whose rooms have walls, across the way in.
func (a *shutArena) line(g *game) [][3]float32 {
	if a.Radius == 0 {
		z := float32(a.At[2] - a.Half[1])
		mid, half := float32(dungeon.MidX), float32(dungeon.DoorWide)/2
		y := float32(a.At[1])
		return [][3]float32{{mid - half, y, z}, {mid, y, z}, {mid + half, y, z}}
	}
	if a.foot == nil {
		for i := range arenaSides {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / arenaSides)
			x, z := a.At[0]+a.Radius*cos, a.At[2]+a.Radius*sin
			a.foot = append(a.foot, float32(g.land.Ground(int(math.Floor(x)), int(math.Floor(z)))))
		}
	}
	pts := make([][3]float32, arenaSides+1)
	for i := range pts {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / arenaSides)
		pts[i] = [3]float32{float32(a.At[0] + a.Radius*cos), a.foot[i%arenaSides], float32(a.At[2] + a.Radius*sin)}
	}
	return pts
}

// drawArenaWalls draws the walls in the 3D scene: see-through mist that is
// thickest at the ground, so that the fight shows over and through it.
func drawArenaWalls(walls []arenaWall) {
	if len(walls) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	rl.DisableBackfaceCulling()
	rl.DisableDepthMask()
	rl.Begin(rl.Triangles)
	for _, w := range walls {
		for i := range len(w.pts) - 1 {
			a, b := w.pts[i], w.pts[i+1]
			for k := range arenaBands {
				lo, hi := float32(k)/arenaBands, float32(k+1)/arenaBands
				at := func(p [3]float32, h float32) {
					left := (1 - h) * (1 - 0.4*h)
					rl.Color4ub(w.ink.R, w.ink.G, w.ink.B, uint8(float32(w.ink.A)*left))
					rl.Vertex3f(p[0], p[1]-0.3+h*(w.high+0.3), p[2]) // its foot is in the ground, which is not level
				}
				at(a, lo)
				at(b, lo)
				at(b, hi)
				at(a, lo)
				at(b, hi)
				at(a, hi)
			}
		}
	}
	rl.End()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
	rl.EnableBackfaceCulling()
}
