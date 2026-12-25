package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"math"
	"time"

	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
)

// What the props are drawn with, and how they are sized and shaded. They
// carry the land's light in their colours, so they use the plain material.
var (
	propMaterial rl.Material
	identity     = rl.MatrixIdentity()
	models       []figure.Model // the characters to switch between
	starters     []*figure.Item // the Bow's, Fire Staff's and Ember Censer's stand-ins (#321)
	// Where characters made in a voxel editor are read from, and whether
	// the player named the folder.
	modelsDir      = "models"
	modelsDirAsked bool
)

// propVoxel is the side of one voxel of a prop, in blocks.
const propVoxel = 1.0 / 16

func rgb(r, g, b uint8) rl.Color { return rl.NewColor(r, g, b, 255) }

func shadeByte(v uint8, k float32) uint8 {
	return uint8(math.Max(0, math.Min(255, float64(float32(v)*k))))
}

// Props are the small things that grow and lie on the ground: tufts of
// grass, flowers, bushes and stones. They are sculpted from the same small
// voxels as the character. They are only drawn: nothing collides with them,
// and they are not items.

// slab is one box of a prop, in voxels. x and z are measured from the
// middle of the prop and y from the ground. Both corners are included.
type slab struct {
	x0, y0, z0, x1, y1, z1 int
	c                      rl.Color
}

// prop is one thing to scatter.
type prop []slab

var (
	blade  = rgb(86, 168, 62)
	blade2 = rgb(66, 146, 52)
	blade3 = rgb(112, 188, 74)
	stem   = rgb(58, 128, 48)
	rock   = rgb(132, 134, 140)
	rock2  = rgb(108, 110, 118)
	moss   = rgb(84, 140, 70)
	leaf   = rgb(44, 118, 48)
	leaf2  = rgb(60, 138, 56)
)

// tufts of grass: a few blades of different heights.
var tufts = []prop{
	{{-3, 0, -1, -3, 4, -1, blade}, {0, 0, 0, 0, 7, 0, blade2}, {2, 0, -3, 2, 5, -3, blade3}, {-1, 0, 3, -1, 3, 3, blade}, {3, 0, 2, 3, 6, 2, blade2}},
	{{-2, 0, 2, -2, 6, 2, blade3}, {1, 0, -2, 1, 4, -2, blade}, {3, 0, 1, 3, 3, 1, blade2}, {-4, 0, -3, -4, 5, -3, blade2}},
	{{0, 0, -4, 0, 3, -4, blade}, {-3, 0, 0, -3, 8, 0, blade2}, {2, 0, 3, 2, 5, 3, blade3}, {4, 0, -1, 4, 4, -1, blade}, {-1, 0, 4, -1, 2, 4, blade3}, {1, 0, 0, 1, 5, 0, blade}},
}

// flower gives a flower on a stem, with petals of one colour.
func flower(petal rl.Color, tall int) prop {
	heart := rgb(250, 214, 80)
	return prop{
		{0, 0, 0, 0, tall, 0, stem},
		{1, 2, 0, 2, 2, 0, blade}, // a leaf
		{-1, tall + 1, 0, 1, tall + 1, 0, petal},
		{0, tall + 1, -1, 0, tall + 1, 1, petal},
		{0, tall + 1, 0, 0, tall + 2, 0, heart},
		{-3, 0, 2, -3, 3, 2, blade2},
		{2, 0, -3, 2, 4, -3, blade3},
	}
}

var flowers = []prop{
	flower(rgb(226, 70, 62), 6),
	flower(rgb(244, 236, 240), 5),
	flower(rgb(120, 130, 232), 7),
	flower(rgb(246, 176, 60), 5),
}

var stones = []prop{
	{{-4, 0, -3, 3, 2, 2, rock}, {-3, 3, -2, 2, 3, 1, rock}, {-2, 4, -1, 0, 4, 0, rock2}, {-5, 0, -1, -5, 1, 1, rock2}, {1, 4, -2, 2, 4, -1, moss}},
	{{-2, 0, -2, 2, 1, 2, rock2}, {-1, 2, -1, 1, 2, 1, rock}, {3, 0, -1, 4, 0, 0, rock}},
	{{-6, 0, -4, 5, 3, 4, rock}, {-5, 4, -3, 3, 5, 3, rock}, {-3, 6, -2, 1, 7, 1, rock2}, {-7, 0, -2, -7, 2, 1, rock2}, {6, 0, -1, 6, 1, 2, rock2}, {-4, 6, -3, -2, 6, -3, moss}, {2, 6, 0, 3, 6, 2, moss}},
}

var bushes = []prop{
	{{-4, 1, -4, 4, 5, 4, leaf}, {-5, 2, -3, 5, 4, 3, leaf}, {-3, 2, -5, 3, 4, 5, leaf2}, {-3, 6, -3, 3, 7, 3, leaf2}, {-1, 8, -1, 1, 8, 1, leaf}, {0, 0, 0, 0, 0, 0, stem}},
	{{-3, 1, -3, 3, 4, 3, leaf2}, {-4, 2, -2, 4, 3, 2, leaf}, {-2, 5, -2, 2, 5, 2, leaf}, {-1, 6, -1, 0, 6, 0, leaf2}},
}

// The five faces of a box that can be seen from above the ground, each with
// its brightness and four corners. A corner picks the low (0) or high (1) end
// of the box on each axis. Corners run anticlockwise seen from outside.
var slabFaces = [5]struct {
	shade   float32
	corners [4][3]int
}{
	{1.00, [4][3]int{{0, 1, 0}, {0, 1, 1}, {1, 1, 1}, {1, 1, 0}}}, // top
	{0.84, [4][3]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 1}, {1, 0, 1}}}, // +x
	{0.70, [4][3]int{{0, 0, 1}, {0, 1, 1}, {0, 1, 0}, {0, 0, 0}}}, // -x
	{0.78, [4][3]int{{1, 0, 1}, {1, 1, 1}, {0, 1, 1}, {0, 0, 1}}}, // +z
	{0.90, [4][3]int{{0, 0, 0}, {0, 1, 0}, {1, 1, 0}, {1, 0, 0}}}, // -z
}

// propSpan is the side of one patch of props, in blocks. Each patch is one
// mesh.
const propSpan = world.ChunkSize

// propReach is how many patches away from the camera's own patch props are
// drawn: about 110 blocks.
const propReach = 3

// props holds the patches near the camera.
type props struct {
	// hearth says whether a column is on a hearth's floor. No prop stands
	// there: its stones are a seat (docs/player-builds.md). It is not part
	// of grows, which others ask too, about fires. Nil means nowhere.
	hearth  func(x, z int) bool
	tended  func(x, z int) bool // the mown grass round a hearth (tended.go); nil for nowhere
	w       *world.World
	patches map[[2]int]propPatch // by patch coordinates; an empty patch has no vertices
	forest  *forest              // the floor of the woods (props_forest.go); nil for none
	// grows says whether anything stands in a column. Nil means everywhere.
	// Nothing stands on fogged land: ground cover is not drawn through fog.
	grows func(x, z int) bool
	// cover is the fine ground cover of #459 beside the props (cover.go):
	// nil or empty with Detail off.
	cover *cover
	// work is the frame's shared budget (framework.go), and waiting says
	// the last draw left patches for the next.
	work    *frameWork
	waiting bool
}

// budget has the props, the forest's floor and the ground cover share the
// frame's budget.
func (p *props) budget(w *frameWork) {
	p.work = w
	if p.cover != nil {
		p.cover.work = w
	}
	if p.forest != nil {
		p.forest.work = w
	}
}

// settled reports whether all of it is there: a picture waits for it.
func (p *props) settled() bool {
	return !p.waiting && p.cover.settled() && (p.forest == nil || !p.forest.waiting)
}

func newProps(w *world.World) *props {
	return &props{w: w, patches: make(map[[2]int]propPatch)}
}

// propPatch is the mesh of one patch, and the heights its props stand
// between, so that a patch out of view is not drawn.
type propPatch struct {
	rl.Mesh
	lo, hi float32
}

// sphere gives the middle of a patch and how far from it its props reach.
func (m propPatch) sphere(px, pz int) (middle [3]float64, radius float64) {
	half := float64(propSpan) / 2
	tall := float64(m.hi-m.lo) / 2
	middle = [3]float64{float64(px*propSpan) + half, float64(m.lo) + tall, float64(pz*propSpan) + half}
	return middle, math.Sqrt(2*half*half+tall*tall) + 1
}

// chance turns a column and a salt into a number from 0 up to 1, the same
// every time.
func chance(x, z int, salt uint32) float32 {
	x, z = x-world.LandShift, z-world.LandShift // see world.LandShift
	return landChance(x, z, salt)
}

// landChance is chance at coordinates measured from the old world origin.
// Keeping the unshifted hash separate matters when coordinates are scaled:
// the world shift must come off before the scaling.
func landChance(x, z int, salt uint32) float32 {
	h := uint32(x)*0x9E3779B1 ^ uint32(z)*0x85EBCA77 ^ salt*0xC2B2AE3D
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return float32(h&0xFFFFFF) / 0x1000000
}

func propVoxelChance(x, z, voxel int) float32 {
	x, z = x-world.LandShift, z-world.LandShift
	return landChance(x*7+voxel, z*13+voxel, 6)
}

// ground finds the natural block a prop can stand on in a column: the
// highest one with open air above it, if it has lost no pieces and no
// small thing of a player's stands on it. Leaves and trunks overhead are passed
// by; anything built overhead means there is no such place.
func ground(w *world.World, x, z int) (y int, b world.BlockID, ok bool) {
	above := world.Air
	for y := w.Ceiling(x, z) - 1; y >= 0; y-- {
		b := w.At(x, y, z)
		switch {
		case b == world.Grass || b == world.Sand || b == world.Stone:
			return y, b, above == world.Air && w.PartAt(x, y, z) == nil && len(w.Fittings(x, y+1, z)) == 0
		case b == world.Air || b == world.Leaves || b == world.Log || b.Liquid():
		default:
			return 0, world.Air, false
		}
		above = b
	}
	return 0, world.Air, false
}

// pick chooses what, if anything, stands on a block.
func pick(b world.BlockID, x, z int) prop {
	r, which := chance(x, z, 1), chance(x, z, 2)
	from := func(list []prop) prop { return list[int(which*float32(len(list)))%len(list)] }
	// Grass grows thicker in some places than in others.
	lush := 0.5 + mesh.Patchiness(float32(x), float32(z))
	switch b {
	case world.Grass:
		switch {
		case r < 0.11*lush:
			return from(tufts)
		case r < 0.11*lush+0.02:
			return from(flowers)
		case r < 0.11*lush+0.026:
			return from(bushes)
		case r < 0.11*lush+0.031:
			return from(stones)
		}
	case world.Sand:
		if r < 0.008 {
			return from(stones)
		}
	case world.Stone:
		if r < 0.02 {
			return from(stones)
		}
	}
	return nil
}

// at gives what stands in a column, nil for nothing, and the block it
// stands on.
func (p *props) at(x, z int) (y int, kind prop) {
	if p.grows != nil && !p.grows(x, z) || p.hearth != nil && p.hearth(x, z) {
		return 0, nil
	}
	y, b, ok := ground(p.w, x, z)
	if !ok {
		return 0, nil
	}
	kind = pick(b, x, z)
	if p.tended != nil && b == world.Grass && p.tended(x, z) && !neat(kind) {
		return 0, nil
	}
	return y, kind
}

// patch sculpts every prop in one patch into a single mesh.
func (p *props) patch(px, pz int) propPatch {
	var pos []float32
	var col []uint8
	// The light of glowing blocks, by chunk, worked out when first wanted.
	lamps := map[[3]int]mesh.Lamps{}
	lampAt := func(x, y, z int) uint8 {
		c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
		l, ok := lamps[c]
		if !ok {
			l = mesh.LampsNear(p.w, c[0], c[1], c[2])
			lamps[c] = l
		}
		return propAlpha(l.At(x, y, z))
	}
	for z := pz * propSpan; z < (pz+1)*propSpan; z++ {
		for x := px * propSpan; x < (px+1)*propSpan; x++ {
			y, kind := p.at(x, z)
			if kind == nil {
				continue
			}
			top, light := float32(y+1), topLight(p.w, x, y, z)
			// The alpha holds the light of torches and lanterns near, which
			// the prop shader adds at every hour (#400).
			lamp := lampAt(x, y+1, z)
			// Stand it a little off the middle of the block, sunk a touch
			// into the ground, and turned one of four ways.
			cx := float32(x) + 0.5 + (chance(x, z, 3)-0.5)*0.4
			cz := float32(z) + 0.5 + (chance(x, z, 4)-0.5)*0.4
			turn := int(chance(x, z, 5) * 4)
			for i, s := range kind {
				tone := 0.92 + 0.16*propVoxelChance(x, z, i)
				lo := [3]float32{float32(s.x0), float32(s.y0), float32(s.z0)}
				hi := [3]float32{float32(s.x1 + 1), float32(s.y1 + 1), float32(s.z1 + 1)}
				for _, f := range slabFaces {
					for _, k := range [6]int{0, 1, 2, 0, 2, 3} {
						var v [3]float32
						for a := 0; a < 3; a++ {
							v[a] = lo[a]
							if f.corners[k][a] == 1 {
								v[a] = hi[a]
							}
						}
						// Blades stand on the middle of their voxel.
						vx, vz := v[0]-0.5, v[2]-0.5
						for t := 0; t < turn; t++ {
							vx, vz = -vz, vx
						}
						pos = append(pos, cx+vx*propVoxel, top-propVoxel+v[1]*propVoxel, cz+vz*propVoxel)
						for ch, base := range [3]uint8{s.c.R, s.c.G, s.c.B} {
							col = append(col, shadeByte(base, f.shade*tone*float32(light[ch])/255))
						}
						col = append(col, lamp)
					}
				}
			}
		}
	}
	if len(pos) == 0 {
		return propPatch{}
	}
	out := propPatch{lo: pos[1], hi: pos[1]}
	for i := 1; i < len(pos); i += 3 {
		out.lo, out.hi = min(out.lo, pos[i]), max(out.hi, pos[i])
	}
	out.Mesh = rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
	gpumesh.Upload(&out.Mesh)
	return out
}

// trim drops patches that are now far from a point. It also runs in the plain
// look, when props are not drawn, so changing looks does not keep distant GPU
// meshes alive.
func (p *props) trim(x, z float32) {
	p.cover.trim(x, z)
	const reach = propReach
	mx, mz := int(x)/propSpan, int(z)/propSpan
	for k, m := range p.patches {
		if abs(k[0]-mx) > reach+1 || abs(k[1]-mz) > reach+1 {
			gpumesh.Free(&m.Mesh)
			delete(p.patches, k)
		}
	}
	p.forest.trim(x, z)
}

// draw renders the patches near a point that seen says are in view,
// sculpting those not yet made, and gives how many faces it drew. It must
// be called inside the 3D view.
func (p *props) draw(x, z float32, seen func(middle [3]float64, radius float64) bool) (faces int) {
	const reach = propReach
	p.cover.tend(x, z)
	faces = p.cover.draw(seen)
	mx, mz := int(x)/propSpan, int(z)/propSpan
	arriving := len(p.patches) == 0
	p.waiting = false
	for pz := mz - reach; pz <= mz+reach; pz++ {
		for px := mx - reach; px <= mx+reach; px++ {
			if px < 0 || pz < 0 || px >= world.WorldSizeX/propSpan || pz >= world.WorldSizeZ/propSpan {
				continue
			}
			k := [2]int{px, pz}
			m, made := p.patches[k]
			if !made {
				// On arriving, and beside the eye, at once; the others
				// as the frame has room.
				if !arriving && max(abs(px-mx), abs(pz-mz)) > 1 && !p.work.may(workProps) {
					p.waiting = true
					continue
				}
				began := time.Now()
				m = p.patch(px, pz)
				p.patches[k] = m
				p.work.did1(workProps, began)
			}
			if m.VertexCount == 0 || !seen(m.sphere(px, pz)) {
				continue
			}
			rl.DrawMesh(m.Mesh, propMaterial, identity)
			faces += int(m.TriangleCount) / 2
		}
	}
	return faces + p.forest.draw(x, z, seen)
}

// forget drops the patches over the given chunks, so they are sculpted again
// from the world as it now is.
func (p *props) forget(chunks [][3]int) {
	p.cover.forget(chunks)
	for _, c := range chunks {
		k := [2]int{c[0], c[2]}
		if m, made := p.patches[k]; made {
			gpumesh.Free(&m.Mesh)
			delete(p.patches, k)
		}
	}
	p.forest.forget(chunks)
}

// unload frees every patch.
func (p *props) unload() {
	p.cover.unload()
	for k, m := range p.patches {
		gpumesh.Free(&m.Mesh)
		delete(p.patches, k)
	}
	p.forest.unload()
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// The prop shader (#400) draws ground cover in its baked light times the
// hour's tint (the material's colour), with the warm light of glowing
// blocks near added: the vertex alpha is its share of lampCol
// (mesh.LightCode). Ground cover is opaque.
const propVertexShader = `#version 330
in vec3 vertexPosition;
in vec4 vertexColor;
uniform mat4 mvp;
out vec4 fragColor;
void main() {
    fragColor = vertexColor;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}
`

const propFragmentShader = `#version 330
in vec4 fragColor;
uniform vec4 colDiffuse;
uniform vec3 lampCol;
out vec4 finalColor;
void main() {
    finalColor = vec4(min(fragColor.rgb * (colDiffuse.rgb + lampCol * fragColor.a), vec3(1.0)), 1.0);
}
`

// propLamps says whether ground cover is drawn with the prop shader, so
// its vertex alpha is lamp light. Without it, the default material would
// read the alpha as how opaque a prop is: it stays 255.
var propLamps bool

// propAlpha gives a prop vertex's alpha for a lamp share of 0 to 1.
func propAlpha(lamp float32) uint8 {
	if !propLamps {
		return 255
	}
	return uint8(min(max(lamp, 0), 1)*255 + 0.5)
}

// loadPropMaterial makes the material ground cover is drawn with.
func loadPropMaterial() rl.Material {
	m := rl.LoadMaterialDefault()
	shader := rl.LoadShaderFromMemory(propVertexShader, propFragmentShader)
	if shaderLoadFailed(shader.ID, rl.GetShaderIdDefault()) {
		// A failed load gives raylib's default shader, which is not ours to
		// unload.
		propLamps = false
		return m // the default material: no lamp light, props opaque as before
	}
	propLamps = true
	_, _, lamp, _ := mesh.LightCode()
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "lampCol"), lamp[:], rl.ShaderUniformVec3)
	m.Shader = shader
	return m
}
