package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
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
	shade   float32
}{
	{[3]int{1, 0, 0}, [4][3]float32{{1, 0, 0}, {1, 1, 0}, {1, 1, 1}, {1, 0, 1}}, 0.9},
	{[3]int{-1, 0, 0}, [4][3]float32{{0, 0, 0}, {0, 0, 1}, {0, 1, 1}, {0, 1, 0}}, 0.66},
	{[3]int{0, 1, 0}, [4][3]float32{{0, 1, 0}, {0, 1, 1}, {1, 1, 1}, {1, 1, 0}}, 1},
	{[3]int{0, -1, 0}, [4][3]float32{{0, 0, 0}, {1, 0, 0}, {1, 0, 1}, {0, 0, 1}}, 0.5},
	{[3]int{0, 0, 1}, [4][3]float32{{0, 0, 1}, {1, 0, 1}, {1, 1, 1}, {0, 1, 1}}, 0.78},
	{[3]int{0, 0, -1}, [4][3]float32{{0, 0, 0}, {0, 1, 0}, {1, 1, 0}, {1, 0, 0}}, 0.78},
}

func speckle(x, y, z int) float32 {
	n := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2246822519
	n = (n ^ (n >> 13)) * 1274126177
	n ^= n >> 16
	return 0.95 + 0.1*float32(n&0xffff)/65535
}

// mesh turns the part into triangles: one square for every face of a filled
// cell that has no filled neighbour. The window must be open.
func (g *grid) mesh() rl.Mesh {
	var pos []float32
	var col []uint8
	for y := 0; y < g.ny; y++ {
		for z := 0; z < g.nz; z++ {
			for x := 0; x < g.nx; x++ {
				c := g.cells[(y*g.nz+z)*g.nx+x]
				if c.A == 0 {
					continue
				}
				for _, f := range cubeFaces {
					if g.filled(x+f.dir[0], y+f.dir[1], z+f.dir[2]) {
						continue
					}
					k := f.shade * speckle(x, y, z)
					if c.A == 254 {
						k = 1 // it glows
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
						col = append(col, shadeByte(c.R, k), shadeByte(c.G, k), shadeByte(c.B, k), 255)
					}
				}
			}
		}
	}
	if len(pos) == 0 {
		return rl.Mesh{}
	}
	m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
	rl.UploadMesh(&m, false)
	m.Vertices, m.Colors = nil, nil
	return m
}

func shadeByte(v uint8, k float32) uint8 {
	return uint8(math.Max(0, math.Min(255, float64(float32(v)*k))))
}

func glow(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 254) }

// gear is one set of things to wear and carry: its colours and how heavy it is.
type gear struct {
	name, note string
	tier       int // 0 cloth, 1 iron, 2 ember-forged

	skin, hair               rl.Color
	cloth, clothDark, trim   rl.Color
	leather, metal, metalLow rl.Color
	lit                      rl.Color // what glows, on the top tier
}

var gearSets = []gear{
	{
		name: "Hearth-cloth", note: "voxel, starter gear: wool tunic and a hatchet",
		skin: rgb(226, 172, 132), hair: rgb(124, 66, 34),
		cloth: rgb(176, 78, 44), clothDark: rgb(130, 56, 34), trim: rgb(222, 184, 96),
		leather: rgb(84, 56, 36), metal: rgb(150, 154, 162), metalLow: rgb(100, 104, 114),
	},
	{
		name: "Ironbound", note: "voxel, mid-game gear: plate over mail, sword and shield",
		tier: 1,
		skin: rgb(226, 172, 132), hair: rgb(124, 66, 34),
		cloth: rgb(52, 84, 128), clothDark: rgb(38, 60, 96), trim: rgb(214, 176, 84),
		leather: rgb(70, 48, 34), metal: rgb(168, 174, 184), metalLow: rgb(104, 110, 124),
	},
	{
		name: "Emberforged", note: "voxel, end-game gear: dark plate lit from within, greatsword",
		tier: 2,
		skin: rgb(226, 172, 132), hair: rgb(124, 66, 34),
		cloth: rgb(44, 30, 34), clothDark: rgb(30, 22, 26), trim: rgb(196, 96, 40),
		leather: rgb(40, 30, 28), metal: rgb(66, 62, 70), metalLow: rgb(40, 38, 46),
		lit: glow(255, 150, 40),
	},
}

// voxBody is the body every gear set is sculpted for: short and sturdy,
// 47 voxels tall, which is about 1.47 m.
var voxBody = pose.Body{
	Thigh: 9 * vox, Shin: 8 * vox, Foot: 3 * vox,
	Torso: 15 * vox, Neck: 0, Head: 12 * vox,
	UpperArm: 8 * vox, Forearm: 7 * vox,
}

// voxParts is a sculpted character on the graphics card.
type voxParts struct {
	hips, torso, head rl.Mesh
	thigh, shin       [2]rl.Mesh // right, left
	upperArm, forearm [2]rl.Mesh
	weapon, shield    rl.Mesh
	weaponTilt        float64 // how far the weapon is raised from pointing straight ahead
}

func (s *gear) head() *grid {
	// The head is 12 voxels each way, with room round it for hair, a helmet
	// and horns. Its front is +x.
	g := newGrid(18, 20, 18, 9, 0, 9)
	const a, b = 3, 14 // the head runs from a to b on x and z
	g.box(a, 0, a, b, 11, b, s.skin)
	dark := rgb(40, 28, 24)
	face := func() {
		for _, z := range [2]int{5, 11} {
			g.box(b, 6, z, b, 7, z+1, rgb(250, 250, 245)) // the whites
		}
		g.box(b, 6, 6, b, 7, 6, dark)
		g.box(b, 6, 11, b, 7, 11, dark)
		g.box(b, 8, 5, b, 8, 6, s.hair) // brows
		g.box(b, 8, 11, b, 8, 12, s.hair)
		g.box(b+1, 4, 8, b+1, 5, 9, rgb(206, 150, 112)) // nose
		g.box(b, 2, 7, b, 2, 10, rgb(150, 90, 76))      // mouth
	}
	face()
	beard := func() {
		g.box(b, 0, 5, b, 1, 12, s.hair)
		g.box(b+1, 0, 6, b+1, 2, 11, s.hair)
		g.box(b, 2, 5, b, 3, 6, s.hair)
		g.box(b, 2, 11, b, 3, 12, s.hair)
		g.box(a+8, 0, a, b, 3, a, s.hair)
		g.box(a+8, 0, b, b, 3, b, s.hair)
		g.box(b+1, -1+1, 7, b+1, 0, 10, s.hair)
	}
	switch s.tier {
	case 0:
		beard()
		g.box(a-1, 10, a-1, b, 12, b+1, s.hair) // a thick mop of hair
		g.box(a-1, 3, a-1, a, 11, b+1, s.hair)  // down the back
		g.box(a, 6, a-1, a+6, 11, a-1, s.hair)  // over the ears
		g.box(a, 6, b+1, a+6, 11, b+1, s.hair)
		g.box(b, 10, a, b+1, 11, b, s.hair)           // a fringe
		g.box(a-1, 9, a-1, b+1, 9, b+1, s.trim)       // a woven headband
		g.box(b+1, 9, 8, b+1, 9, 9, rgb(200, 60, 40)) // with a red stone
	case 1:
		beard()
		// An open-faced iron helm with a brow band, cheek plates and a crest.
		g.shell(a-1, 8, a-1, b+1, 12, b+1, s.metal)
		g.box(a-1, 2, a-1, a, 8, b+1, s.metal) // the back
		g.box(a, 2, a-1, a+7, 8, a-1, s.metal) // the sides
		g.box(a, 2, b+1, a+7, 8, b+1, s.metal)
		g.box(a-1, 8, a-1, b+1, 8, b+1, s.trim)   // the brow band
		g.box(b+1, 4, 8, b+2, 9, 9, s.metal)      // the nose guard
		g.box(b-2, 2, a-1, b, 7, a-1, s.metalLow) // cheek plates
		g.box(b-2, 2, b+1, b, 7, b+1, s.metalLow)
		g.box(a, 13, 8, b, 13, 9, s.trim)      // a low crest
		g.box(a+2, 14, 8, b-3, 14, 9, s.cloth) // with a plume along it
		g.box(a+3, 15, 8, b-5, 15, 9, s.cloth)
		for _, z := range [2]int{a - 1, b + 1} { // rivets
			g.set(a+3, 10, z, s.metalLow)
			g.set(b-2, 10, z, s.metalLow)
		}
	case 2:
		// A closed dark helm: only a lit slit for the eyes, and two horns.
		g.shell(a-1, 0, a-1, b+1, 12, b+1, s.metal)
		g.box(b+1, 6, 4, b+1, 7, 13, s.lit)     // the eye slit
		g.box(b+1, 0, 8, b+2, 5, 9, s.metalLow) // a ridge down the face
		g.box(b+1, 2, 5, b+1, 2, 6, s.metalLow) // breathing slots
		g.box(b+1, 2, 11, b+1, 2, 12, s.metalLow)
		g.box(a-1, 13, 7, b+1, 13, 10, s.metalLow) // a ridge over the top
		g.box(a+1, 14, 8, b-1, 14, 9, s.lit)
		g.box(a-1, 8, a-1, b+1, 8, b+1, s.trim) // a band of copper
		for _, z := range [2]int{0, 16} {       // horns: out, then up and forward
			g.box(8, 9, z, 10, 11, z+1, s.metalLow)
			g.box(9, 12, z, 11, 14, z+1, s.metalLow)
			g.box(10, 15, z, 12, 17, z+1, rgb(200, 190, 170))
			g.box(12, 18, z, 13, 19, z+1, rgb(230, 222, 200))
		}
	}
	return g
}

func (s *gear) torsoGrid() *grid {
	// The body runs from 1 to 8 front to back and 1 to 14 side to side.
	g := newGrid(10, 17, 16, 5, 0, 8)
	g.box(1, 0, 1, 8, 14, 14, s.cloth)
	g.box(1, 0, 1, 8, 4, 14, s.clothDark) // the skirt of the tunic
	g.shell(0, 5, 0, 9, 6, 15, s.leather) // a belt
	g.box(9, 5, 7, 9, 6, 8, s.trim)       // its buckle
	g.box(9, 3, 11, 9, 5, 12, s.leather)  // a pouch
	switch s.tier {
	case 0:
		g.box(8, 13, 4, 8, 14, 11, s.trim)     // a collar
		g.box(1, 13, 1, 8, 14, 3, s.clothDark) // shoulder seams
		g.box(1, 13, 12, 8, 14, 14, s.clothDark)
		for y := 8; y <= 12; y += 2 { // lacing down the chest
			g.box(8, y, 7, 8, y, 8, s.leather)
		}
		g.box(1, 0, 1, 8, 0, 14, s.trim)     // a hem
		g.box(0, 7, 3, 0, 12, 12, s.leather) // a pack on the back
		g.box(0, 13, 2, 0, 14, 13, s.trim)   // with a bedroll
	case 1:
		g.box(1, 7, 1, 8, 8, 14, s.metalLow) // mail showing at the waist
		g.box(9, 8, 2, 9, 14, 13, s.metal)   // the breastplate
		g.box(0, 8, 2, 0, 14, 13, s.metal)   // the back plate
		g.box(2, 9, 0, 7, 13, 0, s.metal)    // side plates
		g.box(2, 9, 15, 7, 13, 15, s.metal)
		g.box(9, 8, 2, 9, 8, 13, s.trim) // edged in brass
		g.box(9, 14, 2, 9, 14, 13, s.trim)
		g.box(9, 9, 7, 9, 13, 8, s.metalLow) // a ridge down the middle
		for _, z := range [2]int{3, 12} {    // rivets
			g.set(9, 13, z, s.metalLow)
			g.set(9, 9, z, s.metalLow)
		}
		g.box(9, 10, 4, 9, 12, 5, s.cloth)  // the keep's colours on the chest
		g.box(1, 15, 3, 8, 15, 12, s.metal) // a gorget at the neck
		g.box(1, 0, 1, 8, 0, 14, s.trim)
	case 2:
		g.box(9, 7, 1, 9, 14, 14, s.metal) // dark plate, front and back
		g.box(0, 7, 1, 0, 14, 14, s.metal)
		g.box(1, 7, 0, 8, 14, 0, s.metal)
		g.box(1, 7, 15, 8, 14, 15, s.metal)
		g.box(9, 7, 1, 9, 7, 14, s.trim)
		g.box(9, 14, 1, 9, 14, 14, s.trim)
		g.box(9, 10, 7, 9, 11, 8, s.lit) // the ember at the heart
		// Cracks of light running out from it.
		for _, c := range [][2]int{{12, 6}, {13, 5}, {12, 9}, {13, 10}, {9, 6}, {8, 5}, {9, 9}, {8, 10}, {8, 11}, {13, 11}, {11, 4}, {10, 11}} {
			g.set(9, c[0], c[1], s.lit)
		}
		for _, c := range [][2]int{{12, 4}, {11, 5}, {10, 6}, {9, 9}, {8, 10}, {12, 11}} {
			g.set(0, c[0], c[1], s.lit)
		}
		g.box(1, 15, 2, 8, 16, 13, s.metalLow) // a high collar
		g.box(2, 15, 4, 7, 16, 11, rl.Color{})
		g.box(1, 0, 1, 8, 0, 14, s.lit) // a hem that smoulders
	}
	return g
}

func (s *gear) hipsGrid() *grid {
	g := newGrid(10, 4, 16, 5, 2, 8)
	g.box(1, 0, 1, 8, 3, 14, s.clothDark)
	if s.tier >= 1 {
		g.box(9, 0, 3, 9, 3, 12, s.metal) // a plate skirt
		g.box(0, 0, 3, 0, 3, 12, s.metal)
		g.box(9, 0, 3, 9, 0, 12, s.trim)
	}
	return g
}

// thighGrid sculpts the right thigh. The outer side is +z.
func (s *gear) thighGrid() *grid {
	g := newGrid(8, 11, 8, 4, 10, 4)
	legs := rgb(92, 72, 52)
	if s.tier > 0 {
		legs = s.metalLow // mail
	}
	g.box(1, 0, 1, 6, 10, 6, legs)
	if s.tier >= 1 {
		g.box(7, 3, 1, 7, 9, 6, s.metal) // a plate on the front
		g.box(2, 4, 7, 6, 9, 7, s.metal) // and on the outside
		g.box(7, 3, 1, 7, 3, 6, s.trim)
	}
	if s.tier == 2 {
		g.box(7, 5, 3, 7, 8, 4, s.lit)
	}
	return g
}

func (s *gear) shinGrid() *grid {
	g := newGrid(10, 11, 8, 4, 11, 4)
	legs := rgb(92, 72, 52)
	if s.tier > 0 {
		legs = s.metalLow
	}
	g.box(1, 6, 1, 6, 10, 6, legs)
	g.box(1, 0, 1, 6, 6, 6, s.leather)       // the boot
	g.box(1, 0, 1, 8, 2, 6, s.leather)       // its toe
	g.box(0, 6, 0, 7, 6, 7, s.clothDark)     // the turned-down top
	g.box(1, 0, 1, 8, 0, 6, rgb(36, 28, 24)) // the sole
	if s.tier == 0 {
		g.box(7, 3, 3, 7, 5, 4, s.trim) // a buckle
	}
	if s.tier >= 1 {
		g.box(7, 3, 1, 7, 9, 6, s.metal)  // a greave
		g.box(7, 9, 1, 8, 10, 6, s.metal) // a knee cap
		g.box(8, 0, 1, 9, 2, 6, s.metal)  // a toe cap
		g.box(7, 3, 1, 7, 3, 6, s.trim)
	}
	if s.tier == 2 {
		g.box(7, 4, 3, 7, 8, 4, s.lit)
		g.box(9, 9, 3, 9, 10, 4, rgb(230, 222, 200)) // a spike at the knee
	}
	return g
}

// upperArmGrid sculpts the right upper arm. The outer side is +z.
func (s *gear) upperArmGrid() *grid {
	g := newGrid(9, 12, 10, 4.5, 8, 4.5)
	g.box(2, 0, 2, 6, 8, 6, s.cloth)
	g.box(2, 0, 2, 6, 0, 6, s.clothDark) // the cuff of the upper sleeve
	switch s.tier {
	case 0:
		g.box(2, 7, 2, 6, 8, 6, s.clothDark)
		g.box(2, 5, 7, 6, 5, 7, s.trim) // an arm band
	case 1:
		g.box(1, 6, 1, 7, 9, 8, s.metal) // a pauldron
		g.box(1, 6, 1, 7, 6, 8, s.trim)
		g.box(2, 4, 7, 6, 5, 8, s.metal) // a second plate under it
		g.set(4, 9, 8, s.metalLow)
	case 2:
		g.box(0, 5, 1, 8, 9, 9, s.metal) // a great pauldron
		g.box(0, 5, 1, 8, 5, 9, s.lit)
		g.box(3, 10, 6, 5, 10, 8, s.metalLow)
		g.box(4, 10, 8, 4, 11, 9, rgb(230, 222, 200)) // a spike
		g.box(2, 3, 7, 6, 4, 8, s.metal)
	}
	return g
}

func (s *gear) forearmGrid() *grid {
	g := newGrid(7, 8, 7, 3.5, 8, 3.5)
	g.box(1, 3, 1, 5, 7, 5, s.cloth)
	hand := s.skin
	if s.tier > 0 {
		hand = s.leather // gloves
	}
	g.box(1, 0, 1, 5, 2, 5, hand)
	g.box(1, 3, 1, 5, 3, 5, s.clothDark)
	if s.tier >= 1 {
		g.shell(0, 3, 0, 6, 6, 6, s.metal) // a bracer
		g.box(1, 4, 1, 5, 5, 5, s.cloth)
		g.shell(0, 3, 0, 6, 3, 6, s.trim)
	}
	if s.tier == 2 {
		g.box(6, 4, 2, 6, 5, 4, s.lit)
		g.box(3, 0, 6, 3, 2, 6, rgb(230, 222, 200)) // knuckle spikes
	}
	return g
}

// weaponGrid sculpts what is carried in the right hand, with its grip at the
// joint and its length along y.
func (s *gear) weaponGrid() (*grid, float64) {
	wood := rgb(112, 76, 44)
	switch s.tier {
	case 0: // a woodcutter's hatchet
		g := newGrid(7, 16, 3, 1.5, 2, 1.5)
		g.box(1, 0, 1, 1, 14, 1, wood)
		g.box(1, 0, 1, 1, 1, 1, s.leather)
		g.box(2, 10, 1, 4, 14, 1, s.metal)
		g.box(5, 9, 1, 5, 15, 1, rgb(214, 218, 226)) // the edge
		g.box(0, 11, 1, 0, 13, 1, s.metalLow)
		return g, 0.6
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
func (s *gear) build() *voxParts {
	p := &voxParts{hips: s.hipsGrid().mesh(), torso: s.torsoGrid().mesh(), head: s.head().mesh()}
	for i, g := range []*grid{s.thighGrid(), s.shinGrid(), s.upperArmGrid(), s.forearmGrid()} {
		pair := [2]rl.Mesh{g.mesh(), g.mirror().mesh()}
		switch i {
		case 0:
			p.thigh = pair
		case 1:
			p.shin = pair
		case 2:
			p.upperArm = pair
		case 3:
			p.forearm = pair
		}
	}
	w, tilt := s.weaponGrid()
	p.weapon, p.weaponTilt = w.mesh(), tilt
	if sh := s.shieldGrid(); sh != nil {
		p.shield = sh.mesh()
	}
	return p
}

var (
	voxMaterial rl.Material
	identity    = rl.MatrixIdentity()
)

// part draws one sculpted part at the current joint.
func part(m rl.Mesh) {
	if m.VertexCount > 0 {
		rl.DrawMesh(m, voxMaterial, identity)
	}
}

// draw renders a sculpted character in a pose with the hips at the origin,
// facing +X. It hangs the parts on the same joints as the box characters.
func (v *voxParts) draw(b *pose.Body, p *pose.Pose) {
	// Anything queued by the flat-shape drawing must go first: meshes are
	// drawn at once.
	rl.DrawRenderBatchActive()
	thigh, torso := float32(b.Thigh), float32(b.Torso)
	for i, side := range [2]float32{1, -1} {
		rl.PushMatrix()
		rl.Translatef(0, 0, side*3.5*vox)
		tilt(-float64(side) * p.HipOut[i])
		pitch(p.Hip[i])
		part(v.thigh[i])
		rl.Translatef(0, -thigh, 0)
		pitch(-p.Knee[i])
		part(v.shin[i])
		rl.PopMatrix()
	}
	part(v.hips)

	pitch(-p.Lean)
	tilt(p.Roll)
	swivel(p.Twist)
	rl.PushMatrix()
	rl.Translatef(0, 1*vox, 0)
	part(v.torso)
	rl.PopMatrix()
	for i, side := range [2]float32{1, -1} {
		rl.PushMatrix()
		rl.Translatef(0, torso-1*vox, side*10*vox)
		tilt(-float64(side) * p.ArmOut[i])
		pitch(p.Arm[i])
		part(v.upperArm[i])
		rl.Translatef(0, -float32(b.UpperArm), 0)
		pitch(p.Elbow[i])
		part(v.forearm[i])
		rl.Translatef(0, -float32(b.Forearm)+1.5*vox, 0)
		if i == pose.Right {
			pitch(-math.Pi/2 + v.weaponTilt) // the weapon points ahead and up
			part(v.weapon)
		} else if v.shield.VertexCount > 0 {
			rl.Translatef(0, 3*vox, side*4.5*vox)
			part(v.shield)
		}
		rl.PopMatrix()
	}
	rl.Translatef(0, torso+1*vox, 0)
	swivel(p.HeadYaw)
	pitch(p.HeadPitch)
	part(v.head)
}

// loadVoxelModels sculpts every gear set and adds each to the character
// designs. The window must be open.
func loadVoxelModels() {
	voxMaterial = rl.LoadMaterialDefault()
	for i := range gearSets {
		s := &gearSets[i]
		models = append(models, model{name: s.name, note: s.note, body: voxBody, vox: s.build()})
	}
}
