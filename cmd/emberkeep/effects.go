package main

import (
	"embed"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What a heavy hit throws up, for the eye only: pieces of the ground, puffs
// of dust and a flash over the shape. Each game makes its own from the
// hits it sees; nothing is sent. See issue #87 and "Combat impact" in
// docs/ui.md.

//go:embed effects/dust_0.png effects/dust_1.png effects/dust_2.png effects/dust_3.png
var dustFiles embed.FS

const (
	debrisLife  = 0.70 // seconds a piece lasts
	debrisWhole = 0.45 // seconds it is whole, before it shrinks and fades
	debrisFall  = 20.0 // blocks a second a second
	debrisSpin  = 3 * math.Pi
	maxPieces   = 64 // pieces at once; the oldest go first
	maxPuffs    = 32 // puffs at once, so 96 counting the pieces
	puffLife    = 0.50
	puffRise    = 0.3
	flashShare  = 0.35 // how opaque the flash over the shape is at its start
	pieceEdge   = 0.55 // how bright a piece's edge is beside its face
)

// How much a hit throws up: pieces of the ground, puffs, and how long the
// flash over the shape lasts (0 for none).
var hitThrow = [...]struct {
	pieces, puffs int
	flash         float64
}{
	lightHit:  {0, 1, 0},
	heavyHit:  {0, 2, 0},
	groundHit: {10, 4, 0.15},
}

// piece is one small cube of the ground, thrown up.
type piece struct {
	pos, vel [3]float64
	floor    float64 // the height of the ground it falls back to
	axis     [3]float32
	turn     float64 // degrees
	spin     float64 // degrees a second
	size     float64 // blocks
	colour   rl.Color
	age      float64
	bounced  bool
}

// puff is a puff of dust.
type puff struct {
	pos [3]float64
	age float64
}

// flash is the pale flash over a shape on the ground.
type flash struct {
	shape     *groundShape
	age, last float64
}

// effects is everything thrown up that is still in the air.
type effects struct {
	pieces  []piece
	puffs   []puff
	flashes []flash
	cracks  []crack
	seed    uint32
}

// next gives a number from 0 to 1, different each time.
func (e *effects) next() float64 {
	e.seed = e.seed*1664525 + 1013904223
	return float64(e.seed>>8) / float64(1<<24)
}

// between gives a number from lo to hi.
func (e *effects) between(lo, hi float64) float64 { return lo + (hi-lo)*e.next() }

// burst throws up pieces from the squares of a shape, outward from the
// one who struck at from. colour gives the colour of the ground under a
// square.
func (e *effects) burst(squares [][3]float32, side float32, from [3]float64, n int, colour func(q [3]float32) rl.Color) {
	if len(squares) == 0 {
		return
	}
	for i := 0; i < n; i++ {
		q := squares[int(e.next()*float64(len(squares)))%len(squares)]
		at := [3]float64{float64(q[0]) + e.between(0, float64(side)), float64(q[1]), float64(q[2]) + e.between(0, float64(side))}
		dx, dz := at[0]-from[0], at[2]-from[2]
		if l := math.Hypot(dx, dz); l > 1e-6 {
			dx, dz = dx/l, dz/l
		} else {
			a := e.between(0, 2*math.Pi)
			dx, dz = math.Cos(a), math.Sin(a)
		}
		// Spread the way out a little, so the pieces fan.
		a := e.between(-0.6, 0.6)
		dx, dz = dx*math.Cos(a)-dz*math.Sin(a), dx*math.Sin(a)+dz*math.Cos(a)
		out, up := e.between(2, 4), e.between(2, 3)
		size := [3]float64{1.0 / 8, 1.5 / 8, 2.0 / 8}[int(e.next()*3)%3]
		p := piece{
			pos:    [3]float64{at[0], at[1] + size/2, at[2]},
			vel:    [3]float64{dx * out, up, dz * out},
			floor:  at[1] + size/2,
			axis:   [3]float32{float32(e.between(-1, 1)), 1, float32(e.between(-1, 1))},
			spin:   e.between(-1, 1) * debrisSpin * 180 / math.Pi,
			size:   size,
			colour: colour(q),
		}
		if len(e.pieces) == maxPieces {
			e.pieces = e.pieces[1:]
		}
		e.pieces = append(e.pieces, p)
	}
}

// dust puts n puffs of dust about a place.
func (e *effects) dust(at [3]float64, n int) {
	for i := 0; i < n; i++ {
		p := puff{pos: [3]float64{at[0] + e.between(-0.6, 0.6), at[1], at[2] + e.between(-0.6, 0.6)}}
		if len(e.puffs) == maxPuffs {
			e.puffs = e.puffs[1:]
		}
		e.puffs = append(e.puffs, p)
	}
}

// flashOver flashes a shape for a time.
func (e *effects) flashOver(s *groundShape, last float64) {
	if s == nil || len(s.squares) == 0 || last <= 0 {
		return
	}
	e.flashes = append(e.flashes, flash{shape: s, last: last})
}

// pass moves everything on by dt seconds, and lets go of what is over.
func (e *effects) pass(dt float64) {
	if !(dt > 0) {
		return
	}
	keep := e.pieces[:0]
	for _, p := range e.pieces {
		p.age += dt
		if p.age >= debrisLife {
			continue
		}
		p.vel[1] -= debrisFall * dt
		for a := range p.pos {
			p.pos[a] += p.vel[a] * dt
		}
		p.turn += p.spin * dt
		if p.pos[1] < p.floor {
			p.pos[1] = p.floor
			if p.bounced {
				p.vel = [3]float64{}
			} else {
				// One bounce, at 30% of the speed.
				p.bounced = true
				p.vel = [3]float64{p.vel[0] * 0.3, -p.vel[1] * 0.3, p.vel[2] * 0.3}
			}
		}
		keep = append(keep, p)
	}
	e.pieces = keep
	puffs := e.puffs[:0]
	for _, p := range e.puffs {
		if p.age += dt; p.age < puffLife {
			puffs = append(puffs, p)
		}
	}
	e.puffs = puffs
	flashes := e.flashes[:0]
	for _, f := range e.flashes {
		if f.age += dt; f.age < f.last {
			flashes = append(flashes, f)
		}
	}
	e.flashes = flashes
	e.passCracks(dt)
}

// pieceLook gives how large a piece of a size is at an age, and how
// opaque: whole, then shrinking and fading to nothing at the end.
func pieceLook(size, age float64) (now, share float64) {
	if age <= debrisWhole {
		return size, 1
	}
	left := math.Max(0, 1-(age-debrisWhole)/(debrisLife-debrisWhole))
	return size * left, left
}

// puffLook gives the frame of a puff at an age, from 0 to 3, its size in
// blocks and how high it has risen.
func puffLook(age float64) (frame int, size, rise float64) {
	share := math.Min(1, math.Max(0, age/puffLife))
	frame = min(3, int(share*4))
	return frame, 0.6 + 0.6*share, puffRise * share
}

// dustFrames are the pictures of a puff of dust. The window must be open.
type dustFrames [4]rl.Texture2D

func loadDust() (d dustFrames, err error) {
	for i := range d {
		b, err := dustFiles.ReadFile(fmt.Sprintf("effects/dust_%d.png", i))
		if err != nil {
			return d, err
		}
		img := rl.LoadImageFromMemory(".png", b, int32(len(b)))
		d[i] = rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
	}
	return d, nil
}

func (d *dustFrames) unload() {
	for _, t := range d {
		if t.ID != 0 {
			rl.UnloadTexture(t)
		}
	}
}

// draw draws what is thrown up. It must be called inside the 3D view,
// before the shapes on the ground, so that they stay on top.
func (e *effects) draw(lens rl.Camera3D, dust *dustFrames, cracks *crackFrames) {
	e.drawCracks(cracks)
	for _, f := range e.flashes {
		c := withShare(edgePale, flashShare*(1-f.age/f.last))
		for _, q := range f.shape.squares {
			flat(q[0], q[2], q[0]+f.shape.side, q[2]+f.shape.side, q[1]+coverLift/2, c)
		}
	}
	for _, p := range e.pieces {
		size, share := pieceLook(p.size, p.age)
		if size <= 0 {
			continue
		}
		rl.PushMatrix()
		rl.Translatef(float32(p.pos[0]), float32(p.pos[1]), float32(p.pos[2]))
		rl.Rotatef(float32(p.turn), p.axis[0], p.axis[1], p.axis[2])
		s := float32(size)
		rl.DrawCube(rl.NewVector3(0, 0, 0), s, s, s, withShare(p.colour, share))
		// A darker edge, so that a piece shows against the ground it came from.
		rl.DrawCubeWires(rl.NewVector3(0, 0, 0), s, s, s, withShare(shaded(p.colour, pieceEdge), share))
		rl.PopMatrix()
	}
	if dust == nil {
		return
	}
	for _, p := range e.puffs {
		frame, size, rise := puffLook(p.age)
		if dust[frame].ID == 0 {
			continue
		}
		at := rl.NewVector3(float32(p.pos[0]), float32(p.pos[1]+rise+size/2), float32(p.pos[2]))
		rl.DrawBillboard(lens, dust[frame], at, float32(size), rl.White)
	}
}

// throw throws up what a hit of a kind throws, over the shape it covers.
func (g *game) throw(k hitKind, shape *groundShape) {
	h := hitThrow[k]
	if shape == nil || len(shape.squares) == 0 {
		return
	}
	g.thrown.burst(shape.squares, shape.side, g.eye, h.pieces, func(q [3]float32) rl.Color {
		x := int(math.Floor(float64(q[0] + shape.side/2)))
		z := int(math.Floor(float64(q[2] + shape.side/2)))
		return atlas.Average(g.valley.At(x, int(q[1])-1, z).Tile(world.FaceTop))
	})
	var mid [3]float64
	for _, q := range shape.squares {
		mid[0] += float64(q[0] + shape.side/2)
		mid[1] += float64(q[1])
		mid[2] += float64(q[2] + shape.side/2)
	}
	n := float64(len(shape.squares))
	g.thrown.dust([3]float64{mid[0] / n, mid[1] / n, mid[2] / n}, h.puffs)
	g.thrown.flashOver(shape, h.flash)
	if k == groundHit {
		g.thrown.crackUnder(shape.squares, shape.side)
	}
}

// shaded gives a colour darkened to a share of its brightness.
func shaded(c rl.Color, share float64) rl.Color {
	f := func(v uint8) uint8 { return uint8(math.Round(float64(v) * share)) }
	return rl.NewColor(f(c.R), f(c.G), f(c.B), c.A)
}
