package impact

import (
	"embed"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// What a heavy hit throws up, for the eye only: pieces of the ground, puffs
// of dust, a flash over the shape and cracks under it.

//go:embed effects/dust_0.png effects/dust_1.png effects/dust_2.png effects/dust_3.png
//go:embed effects/crack_1.png effects/crack_2.png effects/crack_3.png
var pictures embed.FS

// Set from the effect settings (settings.go).
var (
	debrisLife  float64 // seconds a piece lasts
	debrisWhole float64 // seconds it is whole, before it shrinks and fades
	debrisFall  float64 // blocks a second a second
	debrisSpin  float64 // radians a second, the fastest
	maxPieces   int     // pieces at once; the oldest go first
	maxPuffs    int     // puffs at once
	PuffLife    float64 // seconds
	puffRise    float64 // blocks
	flashShare  float64 // how opaque the flash over the shape is at its start
	flashColour rl.Color
	pieceEdge   float64 // how bright a piece's edge is beside its face
	flashLift   float32 // how far above the ground the flash lies, from vfx.json
)

// Throws gives how much a hit throws up: pieces of the ground, puffs, and
// how long the flash over the shape lasts (0 for none).
var Throws [Kinds]Throw

// Throw is what one kind of hit throws up.
type Throw struct {
	Pieces, Puffs int
	Flash         float64 // seconds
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
	shape     *Shape
	age, last float64
}

// Effects is everything thrown up that is still in the air. The zero
// value has nothing.
type Effects struct {
	pieces  []piece
	puffs   []puff
	flashes []flash
	cracks  []crack
	seed    uint32
}

// Clone gives a copy that shares nothing with e, so a tool can keep a
// moment and go on from it later. The shapes the flashes are over are
// shared: nothing changes a shape once it is thrown.
func (e *Effects) Clone() Effects {
	return Effects{
		pieces:  append([]piece(nil), e.pieces...),
		puffs:   append([]puff(nil), e.puffs...),
		flashes: append([]flash(nil), e.flashes...),
		cracks:  append([]crack(nil), e.cracks...),
		seed:    e.seed,
	}
}

// Counts gives how many pieces, puffs, flashes and cracks there are.
func (e *Effects) Counts() (pieces, puffs, flashes, cracks int) {
	return len(e.pieces), len(e.puffs), len(e.flashes), len(e.cracks)
}

// PieceColours gives the colour of each piece in the air.
func (e *Effects) PieceColours() []rl.Color {
	out := make([]rl.Color, len(e.pieces))
	for i, p := range e.pieces {
		out[i] = p.colour
	}
	return out
}

// PiecePlaces gives where each piece in the air is.
func (e *Effects) PiecePlaces() [][3]float64 {
	out := make([][3]float64, len(e.pieces))
	for i, p := range e.pieces {
		out[i] = p.pos
	}
	return out
}

// Flash gives how old the flash at a place is, and how long it lasts.
func (e *Effects) Flash(i int) (age, last float64) {
	return e.flashes[i].age, e.flashes[i].last
}

// Seed starts the numbers that scatter what is thrown up: two Effects
// seeded the same throw the same pieces the same way. The zero value is
// seeded 0. The playground's -seed sets it, so debris repeats.
func (e *Effects) Seed(seed uint32) { e.seed = seed }

// next gives a number from 0 to 1, different each time.
func (e *Effects) next() float64 {
	e.seed = e.seed*1664525 + 1013904223
	return float64(e.seed>>8) / float64(1<<24)
}

// between gives a number from lo to hi.
func (e *Effects) between(lo, hi float64) float64 { return lo + (hi-lo)*e.next() }

// Burst throws up pieces from the squares of a shape, outward from the
// one who struck at from. colour gives the colour of the ground under a
// square.
func (e *Effects) Burst(squares [][3]float32, side float32, from [3]float64, n int, colour func(q [3]float32) rl.Color) {
	if len(squares) == 0 {
		return
	}
	perHit, most, _ := caps()
	for i := 0; i < min(n, perHit); i++ {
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
		d := tuned.Debris
		a := e.between(-d.SpreadRadians, d.SpreadRadians)
		dx, dz = dx*math.Cos(a)-dz*math.Sin(a), dx*math.Sin(a)+dz*math.Cos(a)
		out, up := e.between(d.OutBlocksS[0], d.OutBlocksS[1]), e.between(d.UpBlocksS[0], d.UpBlocksS[1])
		size := d.SizesBlocks[int(e.next()*float64(len(d.SizesBlocks)))%len(d.SizesBlocks)]
		p := piece{
			pos:    [3]float64{at[0], at[1] + size/2, at[2]},
			vel:    [3]float64{dx * out, up, dz * out},
			floor:  at[1] + size/2,
			axis:   [3]float32{float32(e.between(-1, 1)), 1, float32(e.between(-1, 1))},
			spin:   e.between(-1, 1) * debrisSpin * 180 / math.Pi,
			size:   size,
			colour: colour(q),
		}
		e.pieces = keepRoom(e.pieces, most)
		if most > 0 {
			e.pieces = append(e.pieces, p)
		}
	}
}

// Dust puts n puffs of dust about a place.
func (e *Effects) Dust(at [3]float64, n int) {
	_, _, most := caps()
	for i := 0; i < n; i++ {
		r := tuned.Dust.SpreadBlocks
		p := puff{pos: [3]float64{at[0] + e.between(-r, r), at[1], at[2] + e.between(-r, r)}}
		e.puffs = keepRoom(e.puffs, most)
		if most > 0 {
			e.puffs = append(e.puffs, p)
		}
	}
}

// keepRoom lets go of the oldest until there is room for one more within
// most, or none are left. Below High the cap may be lower than what is in
// the air, when the quality changed while it was.
func keepRoom[T any](s []T, most int) []T {
	if n := len(s) - max(0, most-1); n > 0 {
		return s[min(n, len(s)):]
	}
	return s
}

// FlashOver flashes a shape for a time.
func (e *Effects) FlashOver(s *Shape, last float64) {
	if s == nil || len(s.Squares) == 0 || last <= 0 {
		return
	}
	e.flashes = append(e.flashes, flash{shape: s, last: last})
}

// Throw throws up what a hit of a kind throws, over the shape it covers:
// pieces outward from the one who struck at from, dust over the shape's
// middle, its flash, and for a hit on the ground the cracks under it.
// colour gives the colour of the ground under a square.
func (e *Effects) Throw(k Kind, shape *Shape, from [3]float64, colour func(q [3]float32) rl.Color) {
	h := Throws[k]
	if shape == nil || len(shape.Squares) == 0 {
		return
	}
	e.Burst(shape.Squares, shape.Side, from, h.Pieces, colour)
	var mid [3]float64
	for _, q := range shape.Squares {
		mid[0] += float64(q[0] + shape.Side/2)
		mid[1] += float64(q[1])
		mid[2] += float64(q[2] + shape.Side/2)
	}
	n := float64(len(shape.Squares))
	e.Dust([3]float64{mid[0] / n, mid[1] / n, mid[2] / n}, h.Puffs)
	e.FlashOver(shape, h.Flash)
	if k == Ground {
		e.CrackUnder(shape.Squares, shape.Side)
	}
}

// Pass moves everything on by dt seconds, and lets go of what is over.
func (e *Effects) Pass(dt float64) {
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
				// One bounce, keeping a share of the speed.
				k := tuned.Debris.BounceShare
				p.bounced = true
				p.vel = [3]float64{p.vel[0] * k, -p.vel[1] * k, p.vel[2] * k}
			}
		}
		keep = append(keep, p)
	}
	e.pieces = keep
	puffs := e.puffs[:0]
	for _, p := range e.puffs {
		if p.age += dt; p.age < PuffLife {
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
	share := math.Min(1, math.Max(0, age/PuffLife))
	frame = min(3, int(share*4))
	lo, hi := tuned.Dust.SizeBlocks[0], tuned.Dust.SizeBlocks[1]
	return frame, lo + (hi-lo)*share, puffRise * share
}

// Frames are the pictures of a puff of dust and of the three stages of a
// crack. Loading them needs the window open.
type Frames struct {
	dust   [4]rl.Texture2D
	cracks [3]rl.Texture2D
}

// LoadFrames puts the pictures on the graphics card.
func LoadFrames() (f Frames, err error) {
	load := func(name string) (rl.Texture2D, error) {
		b, err := pictures.ReadFile(name)
		if err != nil {
			return rl.Texture2D{}, err
		}
		img := rl.LoadImageFromMemory(".png", b, int32(len(b)))
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		return t, nil
	}
	for i := range f.dust {
		if f.dust[i], err = load(fmt.Sprintf("effects/dust_%d.png", i)); err != nil {
			f.Unload()
			return Frames{}, err
		}
	}
	for i := range f.cracks {
		if f.cracks[i], err = load(fmt.Sprintf("effects/crack_%d.png", i+1)); err != nil {
			f.Unload()
			return Frames{}, err
		}
	}
	return f, nil
}

// Unload takes the pictures off the graphics card.
func (f *Frames) Unload() {
	for _, t := range append(f.dust[:], f.cracks[:]...) {
		if t.ID != 0 {
			rl.UnloadTexture(t)
		}
	}
	*f = Frames{}
}

// Draw draws what is thrown up. It must be called inside the 3D view,
// before the shapes on the ground, so that they stay on top. With no
// frames, the cracks and the dust are left out.
func (e *Effects) Draw(lens rl.Camera3D, f *Frames) {
	if f != nil {
		e.drawCracks(&f.cracks)
	}
	for _, fl := range e.flashes {
		c := WithShare(flashColour, flashShare*(1-fl.age/fl.last))
		for _, q := range fl.shape.Squares {
			Flat(q[0], q[2], q[0]+fl.shape.Side, q[2]+fl.shape.Side, q[1]+flashLift, c)
		}
	}
	for _, p := range e.pieces {
		size, share := pieceLook(p.size, p.age)
		if size <= 0 {
			continue
		}
		// Each face lit by the sun as the land is, so a piece reads as a
		// solid block even against the ground it came from, which is the
		// same colour (#131: flat faces showed only the edges there).
		for _, f := range pieceFaces(p.pos, size, p.turn, p.axis) {
			c := WithShare(shaded(p.colour, f.light), share)
			rl.DrawTriangle3D(f.at[0], f.at[1], f.at[2], c)
			rl.DrawTriangle3D(f.at[0], f.at[2], f.at[3], c)
		}
		rl.PushMatrix()
		rl.Translatef(float32(p.pos[0]), float32(p.pos[1]), float32(p.pos[2]))
		rl.Rotatef(float32(p.turn), p.axis[0], p.axis[1], p.axis[2])
		s := float32(size)
		// A darker edge, so that a piece shows against the ground it came from.
		rl.DrawCubeWires(rl.NewVector3(0, 0, 0), s, s, s, WithShare(shaded(p.colour, pieceEdge), share))
		rl.PopMatrix()
	}
	if f == nil {
		return
	}
	for _, p := range e.puffs {
		frame, size, rise := puffLook(p.age)
		if f.dust[frame].ID == 0 {
			continue
		}
		at := rl.NewVector3(float32(p.pos[0]), float32(p.pos[1]+rise+size/2), float32(p.pos[2]))
		rl.DrawBillboard(lens, f.dust[frame], at, float32(size), rl.White)
	}
}

// shaded gives a colour darkened to a share of its brightness.
func shaded(c rl.Color, share float64) rl.Color {
	f := func(v uint8) uint8 { return uint8(math.Round(float64(v) * share)) }
	return rl.NewColor(f(c.R), f(c.G), f(c.B), c.A)
}
