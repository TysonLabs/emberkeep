package figure

import (
	"io"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	hitglow "github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Fine-voxel characters: every body part and piece of gear is a small model
// sculpted from cubes much smaller than a world block. The parts hang on the
// same joints as the box characters, so the animation is shared.

// vox is the size of one character voxel in blocks: 1/16 block is about 3 cm.
const vox = 1.0 / 16

// grid is one part being sculpted. x is forwards, y is up, z is to the
// character's right. A cell with no alpha is empty. An alpha of 254 marks a
// cell that glows: it is drawn at full brightness.
type grid struct {
	nx, ny, nz int
	px, py, pz float32 // the joint the part turns about, in voxels
	cells      []rl.Color
	size       float32 // the side of one voxel, in blocks; 0 means vox
	exact      bool    // draw each colour as it is, with no change of tone
	// A part cut from another (split) draws only the rows from rowLo up
	// to but not including rowHi. It shares the cells of the whole.
	cut          bool
	rowLo, rowHi int
	// A part cut across its length too (splitX) draws only the columns
	// from colLo up to but not including colHi: a toe from its foot.
	colCut       bool
	colLo, colHi int
	// beside is a part that meets this one at a joint, such as the
	// forearm a hand sits on (#193). Its filled cells darken this part's
	// creases as if the two were one part, so the seam is shaded as it
	// was when the hand was cut from the forearm. besideOff takes a cell
	// of this part to the same place in beside. It changes no face: only
	// a corner's light.
	beside    *grid
	besideOff [3]int
	// spots are where the part has a halo (halo.go).
	spots []spot
}

// cols gives the columns of cells, along x, the part draws: from lo up to
// but not including hi.
func (g *grid) cols() (lo, hi int) {
	if g.colCut {
		return g.colLo, g.colHi
	}
	return 0, g.nx
}

// splitX cuts the part at a distance ahead of its joint, in voxels, on the
// boundary between two columns nearest it, as split cuts it across: back
// is the columns behind the line, front the rest.
func (g *grid) splitX(at float32) (back, front *grid) {
	lo, hi := g.cols()
	line := max(lo, min(hi, int(math.Round(float64(g.px+at)))))
	b, f := *g, *g
	b.colCut, b.colLo, b.colHi = true, lo, line
	f.colCut, f.colLo, f.colHi = true, line, hi
	return &b, &f
}

// fromX is from for a joint ahead of the part's own, in voxels.
func (g *grid) fromX(at float32) *grid {
	f := *g
	f.px += at
	return &f
}

// drawn says a cell is one the part draws: in its rows and its columns.
func (g *grid) drawn(x, y int) bool {
	lo, hi := g.rows()
	cl, ch := g.cols()
	return y >= lo && y < hi && x >= cl && x < ch
}

// rows gives the rows of cells the part draws: from lo up to but not
// including hi.
func (g *grid) rows() (lo, hi int) {
	if g.cut {
		return g.rowLo, g.rowHi
	}
	return 0, g.ny
}

// split cuts the part across at a height, in voxels above its joint
// (below it when the height is less than 0), on the boundary between two
// rows nearest it: below is the rows under the line, above the rest. Both
// share the part's cells and turn about its joint (see from), so every
// voxel is where it was, in the same shade: a face is made, and darkened
// in its creases, from the whole part, and the faces on the cut line are
// added to close each piece.
func (g *grid) split(at float32) (below, above *grid) {
	lo, hi := g.rows()
	line := max(lo, min(hi, int(math.Round(float64(g.py+at)))))
	b, a := *g, *g
	b.cut, b.rowLo, b.rowHi = true, lo, line
	a.cut, a.rowLo, a.rowHi = true, line, hi
	return &b, &a
}

// from gives the part turning about a joint at a height above its own,
// in voxels: a piece cut off at a joint of its own, drawn where it was
// while that joint is not turned.
func (g *grid) from(at float32) *grid {
	f := *g
	f.py += at
	return &f
}

// voxel returns the side of one of the part's voxels, in blocks.
func (g *grid) voxel() float32 {
	if g.size == 0 {
		return vox
	}
	return g.size
}

func newGrid(nx, ny, nz int, px, py, pz float32) *grid {
	return &grid{nx: nx, ny: ny, nz: nz, px: px, py: py, pz: pz, cells: make([]rl.Color, nx*ny*nz)}
}

func (g *grid) in(x, y, z int) bool {
	return x >= 0 && x < g.nx && y >= 0 && y < g.ny && z >= 0 && z < g.nz
}

func (g *grid) set(x, y, z int, c rl.Color) {
	if g.in(x, y, z) {
		g.cells[(y*g.nz+z)*g.nx+x] = c
	}
}

func (g *grid) filled(x, y, z int) bool {
	return g.in(x, y, z) && g.cells[(y*g.nz+z)*g.nx+x].A != 0
}

// solid says a cell is filled in the part or, across a joint, in the part
// beside it. Creases are darkened by solid cells.
func (g *grid) solid(x, y, z int) bool {
	if g.filled(x, y, z) {
		return true
	}
	b, o := g.beside, g.besideOff
	return b != nil && b.filled(x+o[0], y+o[1], z+o[2])
}

// box fills a block of cells, both corners included.
func (g *grid) box(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	for y := y0; y <= y1; y++ {
		for z := z0; z <= z1; z++ {
			for x := x0; x <= x1; x++ {
				g.set(x, y, z, c)
			}
		}
	}
}

// shell fills only the outside layer of a block of cells.
func (g *grid) shell(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	for y := y0; y <= y1; y++ {
		for z := z0; z <= z1; z++ {
			for x := x0; x <= x1; x++ {
				if x == x0 || x == x1 || y == y0 || y == y1 || z == z0 || z == z1 {
					g.set(x, y, z, c)
				}
			}
		}
	}
}

// mirror returns the part as it is on the other side of the body.
func (g *grid) mirror() *grid {
	m := newGrid(g.nx, g.ny, g.nz, g.px, g.py, float32(g.nz)-g.pz)
	m.size, m.exact = g.size, g.exact
	m.cut, m.rowLo, m.rowHi = g.cut, g.rowLo, g.rowHi
	m.colCut, m.colLo, m.colHi = g.colCut, g.colLo, g.colHi
	m.spots = mirrorSpots(g.spots)
	for y := 0; y < g.ny; y++ {
		for z := 0; z < g.nz; z++ {
			for x := 0; x < g.nx; x++ {
				m.cells[(y*g.nz+(g.nz-1-z))*g.nx+x] = g.cells[(y*g.nz+z)*g.nx+x]
			}
		}
	}
	return m
}

// The six faces of a cube: which way each looks, its four corners, and how
// bright it is. The light is fixed from above and in front.
var cubeFaces = [6]struct {
	dir     [3]int
	corners [4][3]float32
}{
	{[3]int{1, 0, 0}, [4][3]float32{{1, 0, 0}, {1, 1, 0}, {1, 1, 1}, {1, 0, 1}}},
	{[3]int{-1, 0, 0}, [4][3]float32{{0, 0, 0}, {0, 0, 1}, {0, 1, 1}, {0, 1, 0}}},
	{[3]int{0, 1, 0}, [4][3]float32{{0, 1, 0}, {0, 1, 1}, {1, 1, 1}, {1, 1, 0}}},
	{[3]int{0, -1, 0}, [4][3]float32{{0, 0, 0}, {1, 0, 0}, {1, 0, 1}, {0, 0, 1}}},
	{[3]int{0, 0, 1}, [4][3]float32{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}},
	{[3]int{0, 0, -1}, [4][3]float32{{0, 0, 0}, {0, 1, 0}, {1, 1, 0}, {1, 0, 0}}},
}

// scatter gives a number from 0 to 1 for a cell. It is the same each time.
func scatter(x, y, z int) float32 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return float32(n&0xffff) / 65535
}

// tone gives a voxel its shade of its colour, so that a surface of one
// colour looks painted, not flat: most voxels keep the colour, some are a
// darker shade and a few a lighter one, in small patches. Smooth voxels,
// such as skin, vary only a little.
//
// patch is how many voxels across a patch of one shade is, as a power of
// two: finer voxels have more to a patch, so a patch stays about 6 cm.
func tone(x, y, z int, smooth bool, patch uint) float32 {
	fine := scatter(x, y, z)
	k := 0.97 + 0.06*fine
	if smooth {
		return k
	}
	if patch > 1 {
		// Finer voxels vary less one by one, or the surface looks noisy.
		fine = 0.5*fine + 0.5*scatter(x>>1, y>>1, z>>1)
		k = 0.98 + 0.04*fine
	}
	switch r := 0.6*scatter(x>>patch, y>>patch, z>>patch) + 0.4*fine; {
	case r < toneDarkShare:
		return k * toneDark
	case r > 1-toneLightShare:
		return k * toneLight
	}
	return k
}

const (
	toneDark, toneLight           = 0.84, 1.1
	toneDarkShare, toneLightShare = 0.3, 0.2
)

// creaseLight is how much light a corner of a face keeps when 3, 2, 1 or 0
// of the three cells round it are filled: the more that crowd it, the
// darker it is. That darkens the creases between the pieces of a part.
var creaseLight = [4]float32{0.55, 0.72, 0.87, 1}

// Alpha values that mark a cell. Any other alpha but 0 is an ordinary cell.
const (
	alphaGlow   = 254 // drawn at full brightness
	alphaSmooth = 253 // varies little in tone
)

// smooth marks a colour as one that varies little from voxel to voxel.
func smooth(c rl.Color) rl.Color { c.A = alphaSmooth; return c }

// faces turns the part into triangles: one square for every face of a
// filled cell that has no filled neighbour among the rows it draws. Each corner has a position, the
// way its face points, and a colour. The colour is the cell's, in its tone,
// darkened in creases. Its alpha is 0 for a cell that glows and 255 for one
// that is lit.
func (g *grid) faces() (pos, nrm []float32, col []uint8) {
	vox := g.voxel()
	patch := uint(1)
	if vox < fineVoxel*1.5 {
		patch = 2
	}
	lo, hi := g.rows()
	cl, ch := g.cols()
	for y := lo; y < hi; y++ {
		for z := 0; z < g.nz; z++ {
			for x := cl; x < ch; x++ {
				c := g.cells[(y*g.nz+z)*g.nx+x]
				if c.A == 0 {
					continue
				}
				k := float32(1)
				if !g.exact {
					k = tone(x, y, z, c.A == alphaSmooth, patch)
				}
				for _, f := range cubeFaces {
					if nx, ny := x+f.dir[0], y+f.dir[1]; g.drawn(nx, ny) && g.filled(nx, ny, z+f.dir[2]) {
						continue
					}
					q := f.corners
					// Make the corners run anticlockwise seen from outside.
					ax, ay, az := q[1][0]-q[0][0], q[1][1]-q[0][1], q[1][2]-q[0][2]
					bx, by, bz := q[2][0]-q[0][0], q[2][1]-q[0][1], q[2][2]-q[0][2]
					nx, ny, nz := ay*bz-az*by, az*bx-ax*bz, ax*by-ay*bx
					if nx*float32(f.dir[0])+ny*float32(f.dir[1])+nz*float32(f.dir[2]) < 0 {
						q[1], q[3] = q[3], q[1]
					}
					for _, i := range [6]int{0, 1, 2, 0, 2, 3} {
						pos = append(pos,
							(float32(x)+q[i][0]-g.px)*vox, (float32(y)+q[i][1]-g.py)*vox, (float32(z)+q[i][2]-g.pz)*vox)
						nrm = append(nrm, float32(f.dir[0]), float32(f.dir[1]), float32(f.dir[2]))
						if c.A == alphaGlow {
							col = append(col, c.R, c.G, c.B, 0)
							continue
						}
						l := k * g.crease(x, y, z, f.dir, q[i])
						col = append(col, shadeByte(c.R, l), shadeByte(c.G, l), shadeByte(c.B, l), 255)
					}
				}
			}
		}
	}
	return pos, nrm, col
}

// crease returns how much light reaches one corner of a face of the cell
// at (x, y, z). The face points along dir, and the corner is given as 0 or
// 1 on each axis.
func (g *grid) crease(x, y, z int, dir [3]int, corner [3]float32) float32 {
	at := [3]int{x + dir[0], y + dir[1], z + dir[2]} // the cell in front of the face
	var side [2][3]int
	n := 0
	for a := 0; a < 3; a++ {
		if dir[a] == 0 {
			side[n][a] = int(corner[a])*2 - 1
			n++
		}
	}
	full := func(d [3]int) int {
		if g.solid(at[0]+d[0], at[1]+d[1], at[2]+d[2]) {
			return 1
		}
		return 0
	}
	both := [3]int{side[0][0] + side[1][0], side[0][1] + side[1][1], side[0][2] + side[1][2]}
	a, b := full(side[0]), full(side[1])
	if a+b == 2 {
		return creaseLight[0]
	}
	return creaseLight[3-a-b-full(both)]
}

// mesh puts the part on the graphics card. The window must be open.
func (g *grid) mesh() rl.Mesh {
	pos, nrm, col := g.faces()
	if len(pos) == 0 {
		return rl.Mesh{}
	}
	m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Normals: &nrm[0], Colors: &col[0]}
	gpumesh.Upload(&m)
	return m
}

func shadeByte(v uint8, k float32) uint8 {
	return uint8(math.Max(0, math.Min(255, float64(float32(v)*k))))
}

func glow(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, alphaGlow) }

// dimmed is a glowing colour at a share of its light. The light of the hour
// does not touch a cell that glows, so that nothing shades it: a large pale
// part of one glow is a flat patch with no drawing in it. Give its sides,
// hollows and lower half a dimmer one.
func dimmed(c rl.Color, k float32) rl.Color {
	return rl.NewColor(shadeByte(c.R, k), shadeByte(c.G, k), shadeByte(c.B, k), c.A)
}

// gear is one set of things to wear and carry: its colours and how heavy it is.
type gear struct {
	// bare leaves the nose guard off a face with no hat (bareHead).
	bare       bool
	name, note string
	tier       int // 0 cloth, 1 iron, 2 ember-forged
	// What its weapon is called, and its shield if it has one.
	weapon, shield string

	skin, hair               rl.Color
	cloth, clothDark, trim   rl.Color
	legs                     rl.Color // trousers, or mail on the legs
	leather, metal, metalLow rl.Color
	lit                      rl.Color // what glows, on the top tier
}

var gearSets = []gear{
	{
		name: "Wayfarer", note: "starter gear: a leather hat, a red tunic and a plain sword",
		weapon: "Plain sword",
		skin:   rgb(222, 168, 130), hair: rgb(70, 42, 28),
		cloth: rgb(142, 50, 38), clothDark: rgb(104, 38, 30), trim: rgb(134, 124, 108),
		leather: rgb(100, 64, 40), legs: rgb(128, 78, 48), metal: rgb(150, 154, 162), metalLow: rgb(100, 104, 114),
	},
	{
		name: "Ironbound", note: "mid-game gear: plate over mail, sword and shield",
		weapon: "Arming sword", shield: "Keep shield",
		tier: 1,
		skin: rgb(222, 168, 130), hair: rgb(70, 42, 28),
		cloth: rgb(52, 84, 128), clothDark: rgb(38, 60, 96), trim: rgb(214, 176, 84),
		leather: rgb(70, 48, 34), legs: rgb(104, 110, 124), metal: rgb(168, 174, 184), metalLow: rgb(104, 110, 124),
	},
	{
		name: "Emberforged", note: "end-game gear: dark plate lit from within, greatsword",
		weapon: "Ember greatsword",
		tier:   2,
		skin:   rgb(222, 168, 130), hair: rgb(70, 42, 28),
		cloth: rgb(44, 30, 34), clothDark: rgb(30, 22, 26), trim: rgb(196, 96, 40),
		leather: rgb(40, 30, 28), legs: rgb(40, 38, 46), metal: rgb(66, 62, 70), metalLow: rgb(40, 38, 46),
		lit: glow(255, 150, 40),
	},
}

// voxBody is the body every gear set is sculpted for: the player's standard
// body, 47 voxels tall and about six heads high.
var voxBody = pose.Standard

// voxParts is a sculpted character on the graphics card: a part for each
// bone that has one.
type voxParts struct {
	bones []rl.Mesh // by the place of the bone in the rig
	// order is the order the parts are drawn in: the bones that have one.
	order []int
	// over are the pieces worn over the bones' own parts (wear.go).
	over []layerMesh
}

// bone is the colour of horn and spikes.
var bone = smooth(rgb(230, 222, 200))

func (s *gear) head() *grid {
	// The skull is 8 voxels each way, from a to b on x and z, with room
	// round it for a hat brim, a helm and horns. Its front is +x.
	g := newGrid(18, 16, 18, 9, 0, 9)
	const a, b = 5, 12
	shade, skin := smooth(rgb(196, 142, 108)), smooth(s.skin)
	g.box(a, 0, a, b, 7, b, skin)
	g.box(a+3, 3, a-1, a+4, 4, a-1, shade) // ears
	g.box(a+3, 3, b+1, a+4, 4, b+1, shade)
	hair := func() {
		g.box(a, 7, a, b, 7, b, s.hair)   // the top
		g.box(a, 1, a, a+1, 7, b, s.hair) // the back, down to the neck
		g.box(a, 5, a, a+5, 7, a, s.hair) // the sides
		g.box(a, 5, b, a+5, 7, b, s.hair)
		g.box(a+5, 2, a, a+5, 5, a, s.hair) // sideburns
		g.box(a+5, 2, b, a+5, 5, b, s.hair)
	}
	// The face is sculpted, not painted: the brows and the nose stand out
	// from it, so the eyes sit in sockets.
	face := func(stubble bool) {
		white, dark := smooth(rgb(246, 246, 240)), smooth(rgb(38, 28, 24))
		g.set(b, 4, a+1, white)
		g.set(b, 4, a+2, dark)
		g.set(b, 4, a+5, dark)
		g.set(b, 4, a+6, white)
		g.box(b+1, 5, a+1, b+1, 5, a+2, s.hair) // the brow ridge
		g.box(b+1, 5, a+5, b+1, 5, a+6, s.hair)
		g.box(b+1, 3, a+3, b+1, 4, a+4, shade)        // the nose
		g.box(b, 1, a+2, b, 1, a+5, rgb(150, 92, 78)) // the mouth
		g.box(b, 3, a, b, 3, a, shade)                // the cheekbones
		g.box(b, 3, b, b, 3, b, shade)
		if stubble {
			jaw := rgb(150, 108, 84)
			g.box(b, 0, a, b, 0, b, jaw)
			g.box(b, 1, a, b, 1, a+1, jaw)
			g.box(b, 1, b-1, b, 1, b, jaw)
			g.box(a+5, 0, a, b, 1, a, jaw)
			g.box(a+5, 0, b, b, 1, b, jaw)
		}
	}
	switch s.tier {
	case 0:
		hair()
		face(true)
		// A wide-brimmed leather hat. The brim is round and the crown is
		// pinched at the top.
		hat, band := rgb(120, 78, 46), rgb(72, 46, 30)
		for x := 0; x < g.nx; x++ {
			for z := 0; z < g.nz; z++ {
				if math.Hypot(float64(x)-8.5, float64(z)-8.5) <= 8.3 {
					g.set(x, 7, z, hat)
				}
			}
		}
		g.box(a-1, 8, a-1, b+1, 10, b+1, hat)
		g.box(a, 11, a, b, 11, b, hat)
		g.box(a+1, 11, a+3, b-1, 11, a+4, band) // the crease along the top
		g.box(a-1, 8, a-1, b+1, 8, b+1, band)   // the band
		g.box(b+2, 8, a+3, b+2, 8, a+4, s.trim) // its buckle
		g.box(b+1, 8, a+3, b+1, 8, a+4, s.trim)
	case 1:
		hair()
		// An open-faced iron helm with a brow band, a nose guard, cheek
		// plates and a crest.
		g.box(a-1, 2, a-1, b+1, 8, b+1, s.metal)
		g.box(a, 0, a, b, 7, b, skin)
		g.box(b+1, 0, a, b+1, 5, b, rl.Color{}) // the face is open
		g.box(a, 0, a, b, 1, b, skin)
		g.box(a, 1, a, a+1, 1, b, s.hair)
		face(true)
		g.box(a-1, 6, a-1, b+1, 6, b+1, s.trim)     // the brow band
		g.box(b+1, 3, a+3, b+2, 6, a+4, s.metal)    // the nose guard
		g.box(b-1, 1, a-1, b+1, 4, a-1, s.metalLow) // cheek plates
		g.box(b-1, 1, b+1, b+1, 4, b+1, s.metalLow)
		g.box(a, 9, a+3, b, 9, a+4, s.trim)        // a low crest
		g.box(a+1, 10, a+3, b-2, 10, a+4, s.cloth) // with a plume along it
		g.box(a+2, 11, a+3, b-4, 11, a+4, s.cloth)
		for _, z := range [2]int{a - 1, b + 1} { // rivets
			g.set(a+2, 7, z, s.metalLow)
			g.set(b-2, 7, z, s.metalLow)
		}
	case 2:
		// A closed dark helm: only a lit slit for the eyes, and two horns.
		g.box(a-1, 0, a-1, b+1, 8, b+1, s.metal)
		g.box(b+1, 4, a, b+1, 4, b, s.lit)          // the eye slit
		g.box(b+2, 0, a+3, b+2, 3, a+4, s.metalLow) // a ridge down the face
		g.set(b+1, 1, a+1, s.metalLow)              // breathing slots
		g.set(b+1, 1, b-1, s.metalLow)
		g.box(a-1, 9, a+2, b+1, 9, a+5, s.metalLow) // a ridge over the top
		g.box(a+1, 10, a+3, b-1, 10, a+4, s.lit)
		g.box(a-1, 6, a-1, b+1, 6, b+1, s.trim)  // a band of copper
		for _, z := range [2]int{a - 3, b + 2} { // horns: out, then up and forward
			g.box(8, 5, z, 9, 6, z+1, s.metalLow)
			g.box(9, 7, z, 10, 9, z+1, s.metalLow)
			g.box(10, 10, z, 11, 12, z+1, bone)
			g.box(12, 13, z, 12, 14, z+1, bone)
		}
	}
	return g
}

func (s *gear) torsoGrid() *grid {
	// Front to back the body runs from 2 to 7. It is 10 wide at the waist
	// and 12 at the chest and shoulders, about z = 9. The neck stands
	// on top of it.
	g := newGrid(10, 18, 18, 5, 0, 9)
	g.box(2, 0, 4, 7, 4, 13, s.cloth)
	g.box(2, 5, 4, 7, 7, 13, s.cloth)
	g.box(2, 8, 3, 7, 14, 14, s.cloth)
	g.box(3, 15, 7, 6, 16, 10, smooth(s.skin)) // the neck
	g.box(1, 1, 3, 8, 2, 14, s.leather)        // a belt
	g.box(9, 1, 8, 9, 2, 9, s.trim)            // its buckle
	g.box(8, 0, 12, 8, 2, 13, s.leather)       // a pouch
	switch s.tier {
	case 0:
		g.box(7, 13, 8, 7, 14, 9, smooth(s.skin)) // an open collar
		g.box(7, 4, 7, 7, 14, 7, s.clothDark)     // the edges of the tunic's front
		g.box(7, 4, 10, 7, 14, 10, s.clothDark)
		for y := 4; y <= 12; y += 2 {
			g.box(7, y, 8, 7, y, 9, s.leather) // lacing
			g.set(7, y+1, 7, s.trim)           // studs
			g.set(7, y+1, 10, s.trim)
		}
		for _, z := range [2]int{3, 13} { // leather over the shoulders
			g.box(1, 13, z, 8, 14, z+1, s.leather)
			g.box(1, 12, z, 8, 12, z+1, s.trim)
		}
		g.box(1, 6, 5, 1, 12, 12, s.leather) // a pack on the back
		g.box(1, 13, 5, 1, 14, 12, s.legs)   // with a bedroll
	case 1:
		g.box(2, 3, 4, 7, 4, 13, s.metalLow) // mail showing at the waist
		g.box(8, 5, 4, 8, 14, 13, s.metal)   // the breastplate
		g.box(1, 5, 4, 1, 14, 13, s.metal)   // the back plate
		g.box(3, 8, 2, 6, 13, 2, s.metal)    // side plates
		g.box(3, 8, 15, 6, 13, 15, s.metal)
		g.box(8, 5, 4, 8, 5, 13, s.trim) // edged in brass
		g.box(8, 14, 4, 8, 14, 13, s.trim)
		g.box(9, 6, 8, 9, 13, 9, s.metalLow) // a ridge down the middle
		for _, z := range [2]int{5, 12} {    // rivets
			g.set(8, 13, z, s.metalLow)
			g.set(8, 6, z, s.metalLow)
		}
		g.box(8, 9, 5, 8, 11, 6, s.cloth)   // the keep's colours on the chest
		g.box(2, 15, 6, 7, 15, 11, s.metal) // a gorget at the neck
	case 2:
		g.box(8, 3, 4, 8, 14, 13, s.metal) // dark plate, front and back
		g.box(1, 3, 4, 1, 14, 13, s.metal)
		g.box(2, 8, 2, 7, 14, 2, s.metal)
		g.box(2, 8, 15, 7, 14, 15, s.metal)
		g.box(8, 3, 4, 8, 3, 13, s.trim)
		g.box(8, 14, 4, 8, 14, 13, s.trim)
		g.box(8, 9, 8, 8, 10, 9, s.lit) // the ember at the heart
		// Cracks of light running out from it.
		for _, c := range [][2]int{{11, 7}, {12, 6}, {11, 10}, {12, 11}, {8, 7}, {7, 6}, {8, 10}, {7, 11}, {6, 12}, {13, 12}, {10, 5}, {9, 12}} {
			g.set(8, c[0], c[1], s.lit)
		}
		for _, c := range [][2]int{{12, 5}, {11, 6}, {10, 7}, {8, 10}, {7, 11}, {11, 12}} {
			g.set(1, c[0], c[1], s.lit)
		}
		g.box(2, 15, 5, 7, 16, 12, s.metalLow) // a high collar
		g.box(3, 15, 6, 7, 16, 11, rl.Color{})
		g.box(3, 15, 7, 6, 16, 10, s.metal) // the neck, in mail
	}
	return g
}

// hipsGrid sculpts the pelvis and the skirt of the tunic, which is wider
// than the waist above it.
func (s *gear) hipsGrid() *grid {
	g := newGrid(10, 5, 18, 5, 4, 9)
	g.box(2, 0, 3, 7, 4, 14, s.clothDark)
	switch s.tier {
	case 0:
		g.box(2, 0, 3, 7, 0, 14, s.trim) // a hem
		g.box(7, 0, 8, 7, 3, 9, s.cloth) // where the front of the tunic parts
	default:
		g.box(8, 0, 4, 8, 4, 13, s.metal) // a plate skirt
		g.box(1, 0, 4, 1, 4, 13, s.metal)
		g.box(8, 0, 4, 8, 0, 13, s.trim)
		if s.tier == 2 {
			g.box(2, 0, 3, 7, 0, 14, s.lit) // a hem that smoulders
		}
	}
	return g
}

// thighGrid sculpts the right thigh. The outer side is +z.
func (s *gear) thighGrid() *grid {
	g := newGrid(9, 13, 9, 4.5, 12, 4.5)
	g.box(2, 0, 2, 6, 12, 6, s.legs)
	if s.tier >= 1 {
		g.box(7, 3, 2, 7, 10, 6, s.metal) // a plate on the front
		g.box(3, 4, 7, 5, 10, 7, s.metal) // and on the outside
		g.box(7, 3, 2, 7, 3, 6, s.trim)
	}
	if s.tier == 2 {
		g.box(7, 5, 4, 7, 9, 4, s.lit)
	}
	return g
}

func (s *gear) shinGrid() *grid {
	g := newGrid(11, 12, 9, 4.5, 12, 4.5)
	g.box(2, 7, 2, 6, 11, 6, s.legs)
	g.box(2, 0, 2, 6, 7, 6, s.leather)       // the boot
	g.box(2, 0, 2, 8, 2, 6, s.leather)       // its toe
	g.box(2, 0, 2, 8, 0, 6, rgb(36, 28, 24)) // the sole
	g.box(1, 7, 1, 7, 8, 7, rgb(72, 46, 30)) // the turned-down top
	g.box(2, 8, 2, 6, 8, 6, s.legs)
	if s.tier == 0 {
		g.box(1, 4, 1, 7, 4, 7, rgb(72, 46, 30)) // a strap
		g.set(7, 4, 4, s.trim)                   // and its buckle
	}
	if s.tier >= 1 {
		g.box(7, 3, 2, 7, 10, 6, s.metal)  // a greave
		g.box(7, 10, 2, 8, 11, 6, s.metal) // a knee cap
		g.box(9, 0, 2, 9, 2, 6, s.metal)   // a toe cap
		g.box(7, 3, 2, 7, 3, 6, s.trim)
	}
	if s.tier == 2 {
		g.box(7, 4, 4, 7, 9, 4, s.lit)
		g.box(9, 10, 4, 9, 11, 4, bone) // a spike at the knee
	}
	return g
}

// upperArmGrid sculpts the right upper arm. The outer side is +z.
func (s *gear) upperArmGrid() *grid {
	g := newGrid(8, 13, 9, 4, 9, 4)
	g.box(2, 0, 2, 5, 10, 5, s.cloth)
	switch s.tier {
	case 0:
		g.box(1, 8, 2, 6, 10, 6, s.leather)  // a leather cap on the shoulder
		g.box(2, 0, 2, 5, 0, 5, s.clothDark) // the cuff of the upper sleeve
	case 1:
		g.box(1, 7, 1, 6, 11, 7, s.metal) // a pauldron
		g.box(1, 7, 1, 6, 7, 7, s.trim)
		g.box(2, 4, 6, 5, 5, 6, s.metal) // a second plate under it
		g.set(3, 11, 7, s.metalLow)
	case 2:
		g.box(0, 6, 1, 7, 11, 8, s.metal) // a great pauldron
		g.box(0, 6, 1, 7, 6, 8, s.lit)
		g.box(3, 12, 6, 4, 12, 8, bone) // a spike
		g.box(2, 3, 6, 5, 4, 6, s.metal)
	}
	return g
}

func (s *gear) forearmGrid() *grid {
	g := newGrid(8, 9, 8, 4, 8, 4)
	g.box(2, 3, 2, 5, 8, 5, s.cloth)
	hand := smooth(s.skin)
	if s.tier > 0 {
		hand = s.leather // gloves
	}
	g.box(2, 0, 2, 5, 2, 5, hand)
	switch s.tier {
	case 0:
		g.box(1, 3, 1, 6, 6, 6, s.leather) // a leather bracer
		g.box(1, 6, 1, 6, 6, 6, s.trim)
	default:
		g.box(1, 3, 1, 6, 7, 6, s.metal) // a plate bracer
		g.box(1, 3, 1, 6, 3, 6, s.trim)
		if s.tier == 2 {
			g.box(6, 4, 3, 6, 6, 4, s.lit)
			g.box(3, 0, 6, 4, 2, 6, bone) // knuckle spikes
		}
	}
	return g
}

// weaponGrid sculpts what is carried in the right hand, with its grip at the
// joint and its length along y.
func (s *gear) weaponGrid() (*grid, float64) {
	switch s.tier {
	case 0: // a plain straight sword
		g := newGrid(7, 24, 3, 3.5, 2, 1.5)
		g.box(3, 0, 1, 3, 3, 1, s.leather)
		g.box(2, 0, 0, 4, 0, 2, s.metalLow) // the pommel
		g.box(1, 4, 0, 5, 4, 2, s.metalLow) // the guard
		g.box(2, 5, 1, 4, 19, 1, s.metal)
		g.box(3, 5, 1, 3, 20, 1, rgb(196, 200, 208)) // the flat catches the light
		g.set(3, 21, 1, s.metal)
		return g, 0.5
	case 1: // an arming sword
		g := newGrid(7, 26, 3, 3.5, 2, 1.5)
		g.box(3, 0, 1, 3, 3, 1, s.leather)
		g.box(2, 0, 0, 4, 0, 2, s.trim) // the pommel
		g.box(0, 4, 1, 6, 4, 1, s.trim) // the guard
		g.box(2, 5, 1, 4, 22, 1, s.metal)
		g.box(3, 5, 1, 3, 23, 1, rgb(226, 230, 238)) // the fuller catches the light
		g.box(3, 24, 1, 3, 24, 1, s.metal)
		return g, 0.5
	default: // a greatsword with a core of fire
		g := newGrid(11, 40, 3, 5.5, 3, 1.5)
		g.box(5, 0, 1, 5, 6, 1, s.leather)
		g.box(4, 0, 0, 6, 1, 2, s.trim)
		g.box(0, 7, 1, 10, 8, 1, s.metalLow) // a wide guard
		g.box(0, 9, 1, 0, 10, 1, s.metalLow) // with hooked ends
		g.box(10, 9, 1, 10, 10, 1, s.metalLow)
		g.box(5, 7, 0, 5, 8, 2, s.lit)
		g.box(3, 9, 1, 7, 34, 1, s.metal)
		g.box(5, 10, 1, 5, 33, 1, s.lit) // the fire in the blade
		g.box(5, 14, 0, 5, 16, 2, s.lit)
		g.box(5, 24, 0, 5, 26, 2, s.lit)
		g.box(4, 35, 1, 6, 36, 1, s.metal)
		g.box(5, 37, 1, 5, 38, 1, s.metal)
		for y := 12; y <= 32; y += 5 { // notches where the heat has eaten it
			g.set(3, y, 1, rl.Color{})
			g.set(7, y+2, 1, rl.Color{})
		}
		return g, 0.6
	}
}

// shieldGrid sculpts a round shield for the left arm, flat in the x-y plane.
func (s *gear) shieldGrid() *grid {
	if s.tier != 1 {
		return nil
	}
	g := newGrid(14, 14, 3, 7, 7, 1.5)
	for y := 0; y < 14; y++ {
		for x := 0; x < 14; x++ {
			d := math.Hypot(float64(x)-6.5, float64(y)-6.5)
			switch {
			case d > 7.2:
			case d > 5.8:
				g.set(x, y, 1, s.metal)
			default:
				c := s.cloth
				if (x >= 6 && x <= 7) || (y >= 6 && y <= 7) {
					c = s.trim // a cross in the keep's colours
				}
				g.set(x, y, 1, c)
			}
		}
	}
	g.box(5, 5, 0, 8, 8, 0, s.metal) // the boss
	g.box(6, 6, 0, 7, 7, 0, s.metalLow)
	return g
}

// build sculpts the whole character and uploads it. The window must be open.
// fineVoxel is the side of the voxels the built-in characters are made of:
// half of vox, about 1.5 cm. That is the size of one pixel of a block's
// texture, so the character and the land have the same grain.
const fineVoxel = vox / 2

// finer returns the part with every voxel cut into eight of half the size.
// It is the same shape; it only makes room for detail.
func (g *grid) finer() *grid {
	f := newGrid(g.nx*2, g.ny*2, g.nz*2, g.px*2, g.py*2, g.pz*2)
	f.size, f.exact = g.voxel()/2, g.exact
	for y := 0; y < f.ny; y++ {
		for z := 0; z < f.nz; z++ {
			for x := 0; x < f.nx; x++ {
				f.cells[(y*f.nz+z)*f.nx+x] = g.cells[((y/2)*g.nz+z/2)*g.nx+x/2]
			}
		}
	}
	return f
}

// soften takes the sharp edge off the part: a voxel on an outside edge or
// corner is removed, when the part is thick enough there to spare it. A
// limb that was square becomes eight-sided. Thin things, such as a buckle
// or the brim of a hat, are left as they are.
func (g *grid) soften() *grid {
	const thick = 4 // voxels the part must be deep along an axis to lose one
	var cut []int
	for y := 0; y < g.ny; y++ {
		for z := 0; z < g.nz; z++ {
			for x := 0; x < g.nx; x++ {
				if !g.filled(x, y, z) {
					continue
				}
				open := 0
				spare := true
				for _, d := range [3][3]int{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}} {
					fore, back := g.filled(x+d[0], y+d[1], z+d[2]), g.filled(x-d[0], y-d[1], z-d[2])
					if fore && back {
						continue
					}
					open++
					if !fore && !back {
						spare = false // one voxel thick here
						break
					}
					in := -1 // the way into the part along this axis
					if fore {
						in = 1
					}
					for k := 1; k < thick; k++ {
						if !g.filled(x+in*k*d[0], y+in*k*d[1], z+in*k*d[2]) {
							spare = false
						}
					}

				}
				if spare && open >= 2 {
					cut = append(cut, (y*g.nz+z)*g.nx+x)
				}
			}
		}
	}
	for _, i := range cut {
		g.cells[i] = rl.Color{}
	}
	return g
}

// paint recolours a cell if it is filled, and leaves an empty one empty.
func (g *grid) paint(x, y, z int, c rl.Color) {
	if g.filled(x, y, z) {
		g.set(x, y, z, c)
	}
}

// fineHead adds what only fine voxels can show to a head that has been
// cut finer: a face with eyes that have an iris, lids, brows, a nose with
// a bridge and a tip, two lips and a chin; and for the hat a round brim
// that curls at the sides and a round, pinched crown.
//
// The skull runs from 10 to 25 on x and z and from 0 to 15 on y. Its front
// is the plane x = 25, and z = 17.5 is the middle of the face.
func (s *gear) fineHead(g *grid) {
	if s.tier == 2 {
		return // a closed helm: there is no face to see
	}
	const front, lo, hi = 25, 10, 25
	skin, shade := smooth(s.skin), smooth(rgb(196, 142, 108))
	deep := smooth(rgb(168, 116, 88))
	stubble := rgb(150, 108, 84)
	// Take the blocked-out face off: the features in front of the skull,
	// and what was painted on it.
	for y := 0; y <= 13; y++ {
		for z := lo; z <= hi; z++ {
			g.paint(front, y, z, skin)
			for x := front + 1; x <= front+2; x++ {
				if c := g.cells[(y*g.nz+z)*g.nx+x]; c == shade || c == s.hair {
					g.set(x, y, z, rl.Color{})
				}
			}
		}
	}
	// Both sides of the face are the same, so each feature is given for
	// the right side, by how far it is from the middle, and mirrored.
	both := func(x, y, out int, c rl.Color, proud bool) {
		for _, z := range [2]int{17 - out, 18 + out} {
			if proud {
				g.set(x, y, z, c)
			} else {
				g.paint(x, y, z, c)
			}
		}
	}
	// Eyes: a white, an iris with the pupil in its upper half, a white.
	white, iris, pupil := smooth(rgb(240, 240, 234)), smooth(rgb(86, 110, 128)), smooth(rgb(30, 24, 24))
	lash := smooth(rgb(96, 62, 48))
	for y := 8; y <= 9; y++ {
		both(front, y, 3, white, false)
		both(front, y, 5, white, false)
	}
	both(front, 9, 4, pupil, false)
	both(front, 8, 4, iris, false)
	for out := 3; out <= 5; out++ {
		both(front, 10, out, lash, false) // the upper lid
	}
	both(front, 7, 3, shade, false) // the hollow under the eye
	both(front, 7, 4, shade, false)
	both(front, 7, 5, shade, false)
	// Brows stand out over the eyes, lower at the nose for a set look.
	for out := 2; out <= 6; out++ {
		both(front+1, 11, out, s.hair, true)
	}
	both(front+1, 10, 2, s.hair, true)
	both(front+1, 12, 5, s.hair, true)
	both(front+1, 12, 6, s.hair, true)
	// The nose: a bridge from between the brows, a tip, and the wings.
	for y := 6; y <= 10; y++ {
		both(front+1, y, 0, skin, true)
	}
	both(front+2, 6, 0, skin, true)
	both(front+2, 7, 0, skin, true)
	both(front+1, 6, 1, shade, true)
	both(front+1, 5, 0, deep, true) // under the nose
	// The mouth: an upper lip, a fuller lower lip, and dark corners.
	lip, lower := rgb(150, 92, 78), rgb(176, 116, 100)
	for out := 0; out <= 2; out++ {
		both(front, 3, out, lip, false)
	}
	both(front, 3, 3, deep, false)
	both(front, 2, 0, lower, false)
	both(front, 2, 1, lower, false)
	// Cheekbones, and the line of the jaw.
	for y := 5; y <= 6; y++ {
		both(front, y, 6, shade, false)
		both(front, y, 7, shade, false)
	}
	// Stubble along the jaw and round the mouth, and a chin that stands out.
	for out := 0; out <= 7; out++ {
		both(front, 0, out, stubble, false)
		both(front, 1, out, stubble, false)
		if out >= 4 {
			both(front, 2, out, stubble, false)
			both(front, 3, out, stubble, false)
		}
		if out >= 6 {
			both(front, 4, out, stubble, false)
		}
	}
	for out := 0; out <= 2; out++ {
		both(front+1, 0, out, stubble, true)
		both(front+1, 1, out, stubble, true)
		both(front, 4, out, stubble, false) // a moustache's shadow
	}
	if s.tier == 1 {
		if !s.bare { // the helm's nose guard goes back on over the nose
			g.box(front+1, 6, 16, front+4, 13, 19, s.metal)
		}
		return
	}
	// The hat. The brim is a round disc that curls up at the sides.
	hat, band := rgb(120, 78, 46), rgb(72, 46, 30)
	const mid = 17.5
	for y := 14; y < g.ny; y++ { // the blocked-out hat comes off
		for z := 0; z < g.nz; z++ {
			for x := 0; x < g.nx; x++ {
				if c := g.cells[(y*g.nz+z)*g.nx+x]; c == hat || c == band || c == s.trim {
					g.set(x, y, z, rl.Color{})
				}
			}
		}
	}
	for z := 0; z < g.nz; z++ {
		for x := 0; x < g.nx; x++ {
			dx, dz := float64(x)-mid, float64(z)-mid
			r := math.Hypot(dx, dz)
			// The brim.
			if r <= 17.3 {
				up := 0
				if math.Abs(dz) > 12.5 {
					up = 1 // curled at the sides
				}
				if math.Abs(dz) > 15.5 {
					up = 2
				}
				g.set(x, 14+up, z, hat)
				if r <= 16.2 {
					g.set(x, 15+up, z, hat)
				}
			}
			// The crown: round, wider at the band than at the top.
			for y := 16; y <= 24; y++ {
				reach := 10.4 - 0.22*float64(y-16)
				if y >= 23 {
					reach -= 1.2 * float64(y-22)
				}
				if math.Pow(math.Abs(dx), 3)+math.Pow(math.Abs(dz), 3) <= math.Pow(reach, 3) {
					c := hat
					if y <= 17 {
						c = band
					}
					g.set(x, y, z, c)
				}
			}
		}
	}
	// The pinch along the top of the crown, front to back.
	for x := 11; x <= 24; x++ {
		for z := 17; z <= 18; z++ {
			g.set(x, 24, z, rl.Color{})
			g.paint(x, 23, z, band)
		}
	}
	// The band's buckle, at the front.
	g.box(28, 16, 17, 28, 17, 18, s.trim)
}

// sculpt is a character in one set of gear as grids of voxels, before it
// is put on the graphics card. The limbs are the right-hand ones; the left
// are their mirror images. shield may be nil.
//
// hand is the right hand, a part of its own on the hand bone (#193), so
// the hands slot can show its own piece. It may be nil, for a character
// made in a voxel editor before the hand was its own part: its forearm is
// then cut at the wrist, and the fist below the line is the hand.
type sculpt struct {
	hips, torso, head              *grid
	thigh, shin, upperArm, forearm *grid
	hand                           *grid
	weapon, shield                 *grid
	weaponTilt                     float64
	weaponName, shieldName         string
	// swap are the parts some bones carry in place of the sculpt's own, and
	// over what is worn over a bone besides (wear.go).
	swap map[int]*grid
	over []layer
}

func (s *gear) sculpt() *sculpt {
	// Each part is blocked out at 1/16 block, cut finer, and softened.
	fine := func(g *grid) *grid {
		if g == nil {
			return nil
		}
		return g.finer().soften()
	}
	head := fine(s.head())
	s.fineHead(head)
	c := &sculpt{
		hips: fine(s.hipsGrid()), torso: fine(s.torsoGrid()), head: head,
		thigh: fine(s.thighGrid()), shin: fine(s.shinGrid()), upperArm: fine(s.upperArmGrid()),
		shield: fine(s.shieldGrid()),
	}
	// The forearm and the hand are sculpted and softened together, as one
	// arm, so each keeps the shape it had, and then cut apart at the wrist.
	c.forearm, c.hand = cutHand(fine(s.forearmGrid()))
	w, tilt := s.weaponGrid()
	c.weapon, c.weaponTilt = fine(w), tilt
	c.weaponName, c.shieldName = s.weapon, s.shield
	return c
}

// parts gives the part each bone of a person carries, by the place of the
// bone in the rig: nil for a bone with none. The torso is cut at the
// chest's joint, the belly below and the chest above, and each forearm at
// the wrist, the fist below the line turning with the hand (rig v2,
// #201). The left of each pair is the right in a mirror.
func (c *sculpt) parts() []*grid {
	out := make([]*grid, pose.BoneCount)
	out[pose.BonePelvis], out[pose.BoneHead] = c.hips, c.head
	chest := float32(pose.ChestUp / float64(c.torso.voxel()))
	belly, upper := c.torso.split(chest)
	out[pose.BoneTorso], out[pose.BoneChest] = belly, upper.from(chest)
	hand := func(g, own *grid) (fist, arm *grid) {
		if own == nil {
			// No hand of its own: the fist is the forearm below the
			// wrist line (rig v2, #201).
			wrist := wristLine(g)
			fist, arm = g.split(wrist)
			return fist.from(wrist), arm
		}
		return joinAtWrist(own, g)
	}
	for _, pair := range []struct {
		g           *grid
		right, left int
	}{
		{c.thigh, pose.BoneThighR, pose.BoneThighL},
		{c.upperArm, pose.BoneUpperArmR, pose.BoneUpperArmL},
	} {
		out[pair.right], out[pair.left] = pair.g, pair.g.mirror()
	}
	out[pose.BoneShinR], out[pose.BoneFootR], out[pose.BoneToeR] = cutLeg(c.shin)
	out[pose.BoneShinL], out[pose.BoneFootL], out[pose.BoneToeL] = cutLeg(c.shin.mirror())
	var left *grid
	if c.hand != nil {
		left = c.hand.mirror()
	}
	out[pose.BoneHandR], out[pose.BoneForearmR] = hand(c.forearm, c.hand)
	out[pose.BoneHandL], out[pose.BoneForearmL] = hand(c.forearm.mirror(), left)
	for bone, g := range c.swap {
		out[bone] = g
	}
	return out
}

// cutLeg cuts a shin at the ankle, and its foot at the toe's line (#202).
func cutLeg(g *grid) (shin, foot, toe *grid) {
	ankle := float32(-voxBody.Shin / float64(g.voxel()))
	toeAt := float32(pose.ToeAhead / float64(g.voxel()))
	sole := float32(-voxBody.Foot / float64(g.voxel()))
	below, above := g.split(ankle)
	f := below.from(ankle)
	back, front := f.splitX(toeAt)
	return above, back, front.fromX(toeAt).from(sole)
}

// armAndHand gives the forearm and the right hand as parts of their own:
// for a character with no hand part, its forearm cut at the wrist line.
func (c *sculpt) armAndHand() (forearm, hand *grid) {
	if c.hand != nil {
		return c.forearm, c.hand
	}
	return cutHand(c.forearm)
}

// wristLine gives the wrist's height above a forearm's joint, in the
// forearm's voxels: Forearm-WristUp below the elbow. It is the hand's
// joint, and the line the forearm of a character with no hand part is
// cut at.
func wristLine(forearm *grid) float32 {
	return float32(-(voxBody.Forearm - pose.WristUp) / float64(forearm.voxel()))
}

// cutHand cuts a whole arm sculpted with its hand into a forearm and a
// hand of its own at the wrist line. The hand is the rows under the line,
// with its joint at the wrist. The forearm keeps its size, with the rows
// under the line empty, so every voxel keeps its place in the part and
// its shade (tone counts from the part's corner). Neither shares cells
// with the arm.
func cutHand(arm *grid) (forearm, hand *grid) {
	wrist := wristLine(arm)
	line := max(0, min(arm.ny, int(math.Round(float64(arm.py+wrist)))))
	hand = newGrid(arm.nx, line, arm.nz, arm.px, arm.py+wrist, arm.pz)
	hand.size, hand.exact = arm.size, arm.exact
	copy(hand.cells, arm.cells[:line*arm.nz*arm.nx])
	forearm = newGrid(arm.nx, arm.ny, arm.nz, arm.px, arm.py, arm.pz)
	forearm.size, forearm.exact = arm.size, arm.exact
	copy(forearm.cells[line*arm.nz*arm.nx:], arm.cells[line*arm.nz*arm.nx:])
	return forearm, hand
}

// joinAtWrist sets a hand on its forearm: each as a part of its own, the
// hand turning about its joint, at the wrist. When the two have voxels of
// one size that line up, each darkens its creases by the other's cells,
// so the wrist is shaded as one arm is. A hand from another set of gear
// (the hands slot) lines up when it is made at the same size.
func joinAtWrist(hand, forearm *grid) (h, f *grid) {
	hc, fc := *hand, *forearm
	hc.beside, fc.beside = nil, nil
	if hand.voxel() == forearm.voxel() {
		// A hand cell's place, from the hand's joint, is the same place
		// from the wrist on the forearm.
		at := [3]float32{forearm.px - hand.px, forearm.py + wristLine(forearm) - hand.py, forearm.pz - hand.pz}
		var off [3]int
		whole := true
		for k, a := range at {
			off[k] = int(math.Round(float64(a)))
			whole = whole && math.Abs(float64(a)-float64(off[k])) < 1e-4
		}
		if whole {
			hc.beside, hc.besideOff = forearm, off
			fc.beside, fc.besideOff = hand, [3]int{-off[0], -off[1], -off[2]}
		}
	}
	return &hc, &fc
}

// upload puts the sculpt on the graphics card. The window must be open.
func (c *sculpt) upload() *voxParts {
	p := &voxParts{bones: make([]rl.Mesh, pose.BoneCount), order: drawOrder[:]}
	for bone, g := range c.parts() {
		if g != nil {
			p.bones[bone] = g.mesh()
		}
	}
	for _, l := range c.over {
		p.over = append(p.over, layerMesh{l.bone, l.g.mesh()})
	}
	return p
}

var (
	voxMaterial  rl.Material
	partMaterial rl.Material // what parts are drawn with: voxMaterial, or the shadow's while it is cast
	voxSunShare  int32       // where the shader keeps how much sun reaches the character
	voxFade      int32       // and how far the character has faded out
	voxFlash     int32       // and how white a blow has made it
	voxSky       int32       // and the colours of the sky's light
	voxSun       int32       // and of the sun's
	identity     = rl.MatrixIdentity()
)

// The character is lit as the land is: the sky lights every face a little,
// more from above, and the sun adds a warm light to the faces turned to it,
// unless the land shades the character. The colours come in already toned
// and darkened in the creases. An alpha of 0 marks a voxel that glows. A
// hit's flash of light adds to the light, as it does on the land.
const voxVertexShader = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matNormal;
uniform mat4 matModel;
out vec4 fragColor;
out vec3 fragNormal;
out vec3 fragWorld;
void main() {
    fragWorld = (matModel * vec4(vertexPosition, 1.0)).xyz;
    fragColor = vertexColor;
    fragNormal = normalize(vec3(matNormal * vec4(vertexNormal, 0.0)));
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}`

const voxFragmentShader = `#version 330
in vec4 fragColor;
in vec3 fragNormal;
uniform vec3 sunDir;
uniform vec3 skyLight;
uniform vec3 sunLight;
uniform float sunShare;
uniform float fade;
uniform float flash;
in vec3 fragWorld;
// SHADOW
// GLOW
out vec4 finalColor;
// A creature fading out leaves out more of its pixels as it goes, in a
// fixed pattern on the screen: nothing see-through to sort.
const float dither[16] = float[16](0.0, 8.0, 2.0, 10.0, 12.0, 4.0, 14.0, 6.0, 3.0, 11.0, 1.0, 9.0, 15.0, 7.0, 13.0, 5.0);
void main() {
    if (fade > 0.0) {
        int x = int(mod(gl_FragCoord.x, 4.0)), y = int(mod(gl_FragCoord.y, 4.0));
        if ((dither[y * 4 + x] + 0.5) / 16.0 < fade) {
            discard;
        }
    }
    if (fragColor.a < 0.5) {
        finalColor = vec4(mix(fragColor.rgb, vec3(1.0), flash), 1.0);
        return;
    }
    vec3 n = normalize(fragNormal);
    float toSun = max(dot(n, sunDir), 0.0);
    if (shadowTint.a > 0.0 && toSun > 0.0) {
        // The character shades itself. The point looked up is moved off
        // its face a little, so that a face does not shade itself.
        toSun *= 1.0 - figureShade(fragWorld + n * 0.04);
    }
    vec3 light = skyLight * (0.86 + 0.14 * n.y) + sunLight * toSun * sunShare;
    light = glowLit(fragWorld, light); // a hit's flash (cmd/internal/glow)
    // White as a blow lands, as impact.Flashed makes the dummy.
    finalColor = vec4(mix(fragColor.rgb * light, vec3(1.0), flash), 1.0);
}`

// lightFigure tells the shader how much of the sun reaches the character,
// from 0 in shadow to 1 in the open.
func lightFigure(sun float32) {
	rl.SetShaderValue(voxMaterial.Shader, voxSunShare, []float32{sun}, rl.ShaderUniformFloat)
}

// Daylight lights every character for the hour (#400): sky and sun are
// the hour's shares of the full day's light from the sky and from the sun
// (or the moon), for each colour; {1, 1, 1} each is the full day. Before
// the characters are loaded it does nothing.
func Daylight(sky, sun [3]float32) {
	if !ready {
		return
	}
	_, skyDay, sunDay := mesh.Sun()
	var a, b [3]float32
	for c := range 3 {
		a[c], b[c] = skyDay[c]*sky[c], sunDay[c]*sun[c]
	}
	rl.SetShaderValue(voxMaterial.Shader, voxSky, a[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(voxMaterial.Shader, voxSun, b[:], rl.ShaderUniformVec3)
}

// fadeFigure tells the shader how far the character has faded out, from 0
// whole to 1 gone.
func fadeFigure(fade float32) {
	rl.SetShaderValue(voxMaterial.Shader, voxFade, []float32{fade}, rl.ShaderUniformFloat)
}

// flashFigure tells the shader how far to draw the character towards
// white, from 0 to 1.
func flashFigure(flash float32) {
	rl.SetShaderValue(voxMaterial.Shader, voxFlash, []float32{flash}, rl.ShaderUniformFloat)
}

// drawOrder is the order a person's parts are drawn in. Where two parts share a
// face, such as the top of a thigh inside the hips, the one drawn first
// shows: the legs go before the hips, so the hem of a tunic does not hide
// them.
var drawOrder = [...]int{
	pose.BoneThighR, pose.BoneShinR, pose.BoneThighL, pose.BoneShinL, pose.BonePelvis, pose.BoneTorso, pose.BoneChest,
	pose.BoneUpperArmR, pose.BoneForearmR, pose.BoneHandR, pose.BoneUpperArmL, pose.BoneForearmL, pose.BoneHandL, pose.BoneHead,
	pose.BoneFootR, pose.BoneToeR, pose.BoneFootL, pose.BoneToeL,
}

// meshDraws counts the parts drawn so far, each a call to the graphics card.
var meshDraws int

// MeshDraws gives that count: for the measuring flight.
func MeshDraws() int { return meshDraws }

// part draws one sculpted part where a bone is.
func part(m rl.Mesh, at rig.Mat) {
	if m.VertexCount > 0 {
		meshDraws++
		rl.DrawMesh(m, partMaterial, matrix(at))
	}
}

// matrix gives a placing to the graphics library.
func matrix(m rig.Mat) rl.Matrix {
	return rl.Matrix{
		M0: float32(m[0]), M4: float32(m[1]), M8: float32(m[2]), M12: float32(m[9]),
		M1: float32(m[3]), M5: float32(m[4]), M9: float32(m[5]), M13: float32(m[10]),
		M2: float32(m[6]), M6: float32(m[7]), M10: float32(m[8]), M14: float32(m[11]),
		M15: 1,
	}
}

// draw renders a sculpted character whose bones have been placed, with
// what it holds in each slot.
func (v *voxParts) draw(placed []rig.Mat, holds [slotCount]*Item) {
	v.drawSome(placed, holds, nil)
}

// drawSome draws the parts of the bones keep says to, or every part when
// keep is nil, and what the hands hold when their arm is drawn.
func (v *voxParts) drawSome(placed []rig.Mat, holds [slotCount]*Item, keep func(bone int) bool) {
	// Anything queued by the flat-shape drawing must go first: meshes are
	// drawn at once.
	rl.DrawRenderBatchActive()
	for _, bone := range v.order {
		if keep != nil && !keep(bone) {
			continue
		}
		part(v.bones[bone], placed[bone])
		for i := range v.over {
			if v.over[i].bone == bone {
				part(v.over[i].mesh, placed[bone])
			}
		}
		// What a hand holds is drawn after the fist that holds it.
		for slot, arm := range [slotCount]int{MainHand: pose.BoneHandR, OffHand: pose.BoneHandL} {
			if it := holds[slot]; it != nil && bone == arm {
				it.draw(placed[Slot(slot).bone()].Then(it.at))
			}
		}
	}
}

// ready says the shader, the material and the shadow's picture are made.
// They are made once, however many times the characters are loaded.
var ready bool

// setUp makes what every character is drawn with.
func setUp() {
	// The character has a material of its own: it carries the shadow's
	// picture.
	shader := rl.LoadShaderFromMemory(voxVertexShader, hitglow.With(WithShadow(voxFragmentShader)))
	voxMaterial = rl.LoadMaterialDefault()
	voxMaterial.Shader = shader
	loadShadow()
	if figShadow.ok {
		figShadow.users = append(figShadow.users[:0], newShadowUser(&voxMaterial))
	}
	partMaterial = voxMaterial
	sun, sky, direct := mesh.Sun()
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "sunDir"), sun[:], rl.ShaderUniformVec3)
	voxSky, voxSun = rl.GetShaderLocation(shader, "skyLight"), rl.GetShaderLocation(shader, "sunLight")
	rl.SetShaderValue(shader, voxSky, sky[:], rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, voxSun, direct[:], rl.ShaderUniformVec3)
	voxSunShare = rl.GetShaderLocation(shader, "sunShare")
	voxFade = rl.GetShaderLocation(shader, "fade")
	voxFlash = rl.GetShaderLocation(shader, "flash")
	hitglow.Use(shader)
	lightFigure(1)
	fadeFigure(0)
	flashFigure(0)
}

// Load puts the built-in characters on the graphics card, and after them
// the characters made in a voxel editor that are in the folder dir. The
// window must be open. asked says the player named the folder, so that it
// is reported if it is not there. Problems with a character's files are
// written to report, and that character is left out.
//
// Load can be called again to read the folder again. Unload the characters
// it gave before, or their parts stay on the graphics card.
func Load(dir string, asked bool, report io.Writer) []Model {
	if !ready {
		setUp()
		ready = true
	}
	var models []Model
	for i := range gearSets {
		s := &gearSets[i]
		models = append(models, newModel(s.name, s.note, s.sculpt(), true))
	}
	for _, m := range loadModelFiles(dir, asked, report) {
		models = append(models, newModel(m.name, m.note, m.sculpt, true))
	}
	return models
}

// Unload takes characters off the graphics card. They must not be drawn
// again.
func Unload(models []Model) {
	for i := range models {
		if v := models[i].vox; v != nil {
			v.unload()
			models[i].vox = nil
			models[i].unloadLooks()
		}
		models[i].Weapon.unload()
		models[i].Shield.unload()
		models[i].Cape.Unload()
	}
}

func (v *voxParts) unload() {
	var all []*rl.Mesh
	for i := range v.bones {
		all = append(all, &v.bones[i])
	}
	for i := range v.over {
		all = append(all, &v.over[i].mesh)
	}
	for _, m := range all {
		gpumesh.Free(m)
	}
}
