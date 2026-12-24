package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Signs of life and light (#459, docs/life.md): smoke, flames, fireflies,
// washing, blinds, hens and cats. This is the pure half: what there is,
// where, and the vertex arrays of it. cmd/emberkeep/life.go draws it.
//
// It is NOT a recipe. A dressed cell's mesh cannot move, so nothing here
// goes into one: no block is claimed and nothing is registered. Each chunk
// of blocks has one patch (Life.Patch), a mesh the client's own shader
// moves by the time and the hour. All of it comes from the blocks, the
// Keep's plan and a hash, so it is the same on every machine, and a patch
// made again after an edit no longer has what stood on the changed block.
//
//   - life_fire.go: flames, flues, halos, moths and fireflies.
//   - life_smoke.go: the chimneys and their hours.
//   - life_wash.go: the washing lines.
//   - life_window.go: blinds and the shadows that pass.
//   - life_yard.go: the hen yard's things, bees, prints.
//   - life_animals.go: where the hens and the cats are at a moment.

// The kinds of motion a vertex may have: what the client's vertex shader
// does with it (lifeVertexShader). The kind is the first number of
// LifeBuf.UV and the phase the second; LifeBuf.UV2 is the amount and the
// glow.
const (
	LifeStill    = 0  // stands
	LifeClothX   = 1  // cloth on an east-west line: amount is how far down it is
	LifeClothZ   = 2  // cloth on a north-south line
	LifeSmoke    = 3  // a puff: it rises, grows, leans east and shrinks away
	LifeFire     = 4  // a flame: amount is its size
	LifeShadeX   = 5  // a shadow passing an east-west window: amount is half the glass
	LifeShadeZ   = 6  // the same in a north-south window
	LifeBlind    = 7  // a blind: phase and amount are the hours/24 it goes down and up
	LifeBee      = 8  // circles by day
	LifeFirefly  = 9  // wanders and breathes by night
	LifeMoth     = 10 // circles a light by night
	LifeBlindHem = 11 // the hem of a blind, carried by it
)

// lifeVoxel is the side of a voxel in blocks.
const lifeVoxel = 1.0 / detail.Voxels

// LifeFall is how long, in hours, a blind takes to fall.
const LifeFall = 0.15

// lifeShades are how bright the sides of a box are, by detail.Sides: as
// the animals and the ground cover have them.
var lifeShades = [6]float32{0.84, 0.70, 1.00, 0.60, 0.78, 0.90}

// LifeBuf is vertex arrays, two triangles a quad and no index array.
type LifeBuf struct {
	Pos []float32 // what the box scales about, in the world; or its corner
	Nor []float32 // the corner from there; 0 for a box that never scales
	UV  []float32 // kind, phase
	UV2 []float32 // amount, glow (1 and over: lit by itself)
	Col []uint8   // colour x shade x daylight; alpha: the lamps' light
}

// Quads is how many quads the arrays hold.
func (b *LifeBuf) Quads() int { return len(b.Pos) / 18 }

// lifeInk is what a box is drawn with.
type lifeInk struct {
	rgb              [3]uint8
	top              [3]uint8 // the daylight on it
	lamp             uint8
	kind             int
	phase, amount    float32
	glow             float32     // 1 lit by itself, 2 a spark; a shadow: 2 + the hour/24 it is gone by
	about            *[3]float32 // the middle it scales about; nil: it stands
	west, east, less bool        // sides left out: covered, or not seen
}

func (b *LifeBuf) quad(side int, c [4][3]float32, k *lifeInk) {
	shade := lifeShades[side]
	top := k.top
	if k.glow > 0 {
		shade, top = 1, [3]uint8{255, 255, 255}
	}
	var rgb [3]uint8
	for i := range rgb {
		rgb[i] = uint8(float32(k.rgb[i])*shade*float32(top[i])/255 + 0.5)
	}
	for _, i := range [6]int{0, 1, 2, 0, 2, 3} {
		if k.about != nil {
			b.Pos = append(b.Pos, k.about[0], k.about[1], k.about[2])
			b.Nor = append(b.Nor, c[i][0]-k.about[0], c[i][1]-k.about[1], c[i][2]-k.about[2])
		} else {
			b.Pos = append(b.Pos, c[i][0], c[i][1], c[i][2])
			b.Nor = append(b.Nor, 0, 0, 0)
		}
		b.UV = append(b.UV, float32(k.kind), k.phase)
		b.UV2 = append(b.UV2, k.amount, k.glow)
		b.Col = append(b.Col, rgb[0], rgb[1], rgb[2], k.lamp)
	}
}

// box adds a box from lo to hi.
func (b *LifeBuf) box(lo, hi [3]float32, k *lifeInk) {
	for side := range detail.Sides {
		if side == 0 && k.east || side == 1 && k.west || side == 3 && k.less {
			continue
		}
		b.quad(side, lifeFace(side, lo, hi), k)
	}
}

// lifeFace gives the corners of one side of a box, counter-clockwise from
// outside.
func lifeFace(side int, lo, hi [3]float32) (out [4][3]float32) {
	s := &detail.Sides[side]
	for i, c := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		p := lo
		if s.Normal[s.Axis] > 0 {
			p[s.Axis] = hi[s.Axis]
		}
		if (c[0] == 1) == (s.Right[s.RightAxis] > 0) {
			p[s.RightAxis] = hi[s.RightAxis]
		}
		if (c[1] == 1) == (s.Up[s.UpAxis] > 0) {
			p[s.UpAxis] = hi[s.UpAxis]
		}
		out[i] = p
	}
	return out
}

// lifeTurn turns a point about the y axis by quarter turns, as
// detail.Placement does: 0 faces south, 1 west, 2 north, 3 east.
func lifeTurn(x, z float32, turn int) (float32, float32) {
	for range turn & 3 {
		x, z = -z, x
	}
	return x, z
}

// lifeTurnSide gives the side a side becomes when it is turned.
func lifeTurnSide(side, turn int) int {
	next := [6]int{4, 5, 2, 3, 1, 0} // east to south, west to north, south to west, north to east
	for range turn & 3 {
		side = next[side]
	}
	return side
}

// LifePiece adds the faces of a piece with its anchor's voxel standing on
// at (the middle of its foot), turned. It is for things that stand, and,
// at the zero place in full light, for a figure's parts.
func (b *LifeBuf) LifePiece(p *detail.Piece, at [3]float32, turn int, top [3]uint8, lamp uint8) {
	if p == nil {
		return
	}
	for _, q := range p.Quads(false) {
		whole := detail.Quad{At: q.At, Side: q.Side, W: q.W, H: q.H}
		c := whole.Corners()
		for i := range c {
			x, z := lifeTurn(c[i][0]-(float32(p.Anchor[0])+0.5)*lifeVoxel, c[i][2]-(float32(p.Anchor[2])+0.5)*lifeVoxel, turn)
			c[i] = [3]float32{at[0] + x, at[1] + c[i][1] - float32(p.Anchor[1])*lifeVoxel, at[2] + z}
		}
		m := q.Mat.Def()
		k := lifeInk{rgb: m.RGB, top: top, lamp: lamp}
		if m.Glow {
			k.glow = 1
		}
		b.quad(lifeTurnSide(int(q.Side), turn), c, &k)
	}
}

// LifeLight gives the light over the block (x, y, z): the day's on its top
// face and the lamps' in the air over it.
type LifeLight func(x, y, z int) (top [3]uint8, lamp uint8)

// LifeGlow is a light with a soft halo at night.
type LifeGlow struct {
	At   [3]float32
	Size float32 // how wide the halo is, in blocks
}

// LifePuffs is one place smoke rises from.
type LifePuffs struct {
	At    [3]float32
	Scale float32
	Puff  float32 // how strong, 0 to 1
	Tint  [3]float32
	Phase float32 // seconds this one is ahead, so that no two are alike
}

// LifePatch is what one chunk of blocks holds.
type LifePatch struct {
	LifeBuf
	Smokes []LifePuffs
	Glows  []LifeGlow
}

// Life is the signs of life of one world.
type Life struct {
	site   *detail.Site
	lib    *detail.Library
	things map[[3]int][]lifeThing // by the chunk they stand in
	stacks []lifeStack
}

// lifeThing is one thing of the plan: at is the block it belongs to, and
// draw adds it if the blocks round it are as they should be.
type lifeThing struct {
	name string
	at   [3]int
	draw func(*lifeMaker)
}

// LifeNew gives the life of a world. site is nil where there is no Keep:
// then only fire, flues and fireflies are left, which come from the blocks.
func LifeNew(site *detail.Site, lib *detail.Library) *Life {
	l := &Life{site: site, lib: lib, things: map[[3]int][]lifeThing{}}
	if site == nil || site.Plan == nil || site.Plan.Yard == nil {
		l.site = nil
		return l
	}
	l.stacks = lifeStacks(site)
	for _, list := range [][]lifeThing{lifeWashing(site), lifeWindows(site), lifeYard(site)} {
		for _, t := range list {
			c := [3]int{fdiv(t.at[0], world.ChunkSize), fdiv(t.at[1], world.ChunkSize), fdiv(t.at[2], world.ChunkSize)}
			l.things[c] = append(l.things[c], t)
		}
	}
	return l
}

// lifeMaker is a patch being made.
type lifeMaker struct {
	out     *LifePatch
	w       *world.World
	lib     *detail.Library
	light   LifeLight
	quality detail.Quality
}

// rich says the small moving things are drawn: bees, moths, shadows.
func (m *lifeMaker) rich() bool { return m.quality >= detail.Medium }

// whole reports whether the block is b, with nothing chipped off it.
func (m *lifeMaker) whole(x, y, z int, b world.BlockID) bool {
	return m.w.At(x, y, z) == b && m.w.PartAt(x, y, z) == nil
}

// stands reports whether something may stand at the block (x, y, z): whole
// ground under it, and air there and for tall blocks up.
func (m *lifeMaker) stands(x, y, z, tall int) bool {
	if !m.w.Covers(x, y-1, z) {
		return false
	}
	for i := range tall {
		if m.w.At(x, y+i, z) != world.Air {
			return false
		}
	}
	return true
}

// piece stands a piece on the ground, lit by the light there.
func (m *lifeMaker) piece(name string, x, y, z float32, turn int) {
	top, lamp := m.light(int(math.Floor(float64(x))), int(math.Floor(float64(y+0.01)))-1, int(math.Floor(float64(z))))
	m.out.LifePiece(m.lib.Piece(name), [3]float32{x, y, z}, turn, top, lamp)
}

// Patch makes one chunk's patch from the world as it is. grows says where
// the land is out of the mist (nil: everywhere). Nothing may write to the
// world meanwhile. The same world gives the same arrays.
func (l *Life) Patch(w *world.World, chunk [3]int, q detail.Quality, light LifeLight, grows func(x, z int) bool) *LifePatch {
	m := &lifeMaker{out: &LifePatch{}, w: w, lib: l.lib, light: light, quality: q}
	if q <= detail.Off {
		return m.out
	}
	m.fires(chunk)
	m.fireflies(chunk, grows)
	for _, t := range l.things[chunk] {
		t.draw(m)
	}
	return m.out
}

// LifeReach is how far away, in blocks, patches and figures are drawn, and
// how far smoke is and from how many chimneys.
func LifeReach(q detail.Quality) (patch, figure, smoke, chimneys int) {
	switch q {
	case detail.Ultra:
		return 128, 96, 480, 20
	case detail.High:
		return 96, 64, 400, 16
	case detail.Medium:
		return 64, 48, 320, 12
	case detail.Low:
		return 32, 32, 200, 8
	}
	return 0, 0, 0, 0
}

// LifeShare is how much of Policy.MaxQuads life may hold, in hundredths:
// half of the share of "life and light, players' builds" (docs/detail.md).
const LifeShare = 4

// lifeHash gives a number from 0 up to 1 for a place and a salt.
func lifeHash(x, y, z int, salt uint32) float32 {
	return float32(detail.Hash(x, y, z, salt)&0xFFFFFF) / 0x1000000
}
