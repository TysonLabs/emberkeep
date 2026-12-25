package main

import (
	"fmt"
	"math"
	"strings"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Wildlife (#387): the harmless animals of the land, placed and moved by
// internal/wildlife on this computer alone, and drawn here as small voxel
// figures from data/wildlife/wildlife.json. They are only drawn: nothing
// collides with them, and nothing aims at them.

// The -wildlife choices.
const (
	wildOn    = "on"    // the animals of the time of day (#400)
	wildOff   = "off"   // no animals, to compare frame times on the bench
	wildNight = "night" // the night's animals at any hour, for pictures
	// wildGallery is one of each animal in a row in front of the camera,
	// standing still, to check their figures in a picture.
	// wildGallery + ":" + an animal's id is that animal in each of its
	// poses.
	wildGallery = "gallery"
	// wildDucks is a Duck Family on a way across the view, in front of the
	// camera, to check them in a picture (ducks.go).
	wildDucks = "ducks"
)

// wildMode is the -wildlife flag.
var wildMode = wildOn

// checkWildMode says whether a -wildlife value is known.
func checkWildMode(s string) error {
	switch s {
	case wildOn, wildOff, wildNight, wildGallery, wildDucks:
		return nil
	}
	if id, ok := strings.CutPrefix(s, wildGallery+":"); ok {
		for _, k := range wildlife.Built().Kinds {
			if k.ID == id {
				return nil
			}
		}
	}
	return fmt.Errorf("-wildlife must be on, off, night, ducks, gallery or gallery:ANIMAL (fox, hedgehog), not %q", s)
}

// wildVoxel is the side of one voxel of an animal, in blocks.
const wildVoxel = 1.0 / 16

// wildFaces are the six faces of a box, each with its brightness and four
// corners, as slabFaces are for props: animals are seen from below too.
var wildFaces = [6]struct {
	shade   float32
	corners [4][3]int
}{
	{1.00, [4][3]int{{0, 1, 0}, {0, 1, 1}, {1, 1, 1}, {1, 1, 0}}}, // top
	{0.84, [4][3]int{{1, 0, 0}, {1, 1, 0}, {1, 1, 1}, {1, 0, 1}}}, // +x
	{0.70, [4][3]int{{0, 0, 1}, {0, 1, 1}, {0, 1, 0}, {0, 0, 0}}}, // -x
	{0.78, [4][3]int{{1, 0, 1}, {1, 1, 1}, {0, 1, 1}, {0, 0, 1}}}, // +z
	{0.90, [4][3]int{{0, 0, 0}, {0, 1, 0}, {1, 1, 0}, {1, 0, 0}}}, // -z
	{0.60, [4][3]int{{0, 0, 0}, {1, 0, 0}, {1, 0, 1}, {0, 0, 1}}}, // bottom
}

// partVertices sculpts one part of a figure: its triangles' corners, in
// blocks from the part's joint, and their colours. tint is the colour of
// the slabs coloured "tint".
func partVertices(p wildlife.Part, scale float64, tint rl.Color) (pos []float32, col []uint8) {
	size := float32(wildVoxel * scale)
	for i, s := range p.Slabs {
		// Each slab is a hair larger than the one before it: an eye that
		// lies in the side of a head is seen, and does not flicker.
		out := float32(i) * 0.005
		c := tint
		if r, g, b, ok := wildlife.RGB(s.Colour); ok {
			c = rgb(r, g, b)
		}
		lo := [3]float32{float32(s.Box[0]), float32(s.Box[1]), float32(s.Box[2])}
		hi := [3]float32{float32(s.Box[3] + 1), float32(s.Box[4] + 1), float32(s.Box[5] + 1)}
		for _, f := range wildFaces {
			for _, k := range [6]int{0, 1, 2, 0, 2, 3} {
				for a := 0; a < 3; a++ {
					v := lo[a] - out
					if f.corners[k][a] == 1 {
						v = hi[a] + out
					}
					// The middle of the figure is the middle of voxel 0.
					pos = append(pos, (v-0.5-float32(p.Joint[a]))*size)
				}
				col = append(col, shadeByte(c.R, f.shade), shadeByte(c.G, f.shade), shadeByte(c.B, f.shade), 255)
			}
		}
	}
	return pos, col
}

// partTurn gives how a part of an animal is held now, about its joint: how
// large, and how it is turned. Most parts turn one way only, so the others
// cost nothing.
func partTurn(h wildlife.Hold) rl.Matrix {
	m := rl.MatrixScale(float32(h.Scale), float32(h.Scale*h.Tall), float32(h.Scale))
	if h.X != 0 {
		m = rl.MatrixMultiply(m, rl.MatrixRotateX(float32(h.X)))
	}
	if h.Z != 0 {
		m = rl.MatrixMultiply(m, rl.MatrixRotateZ(float32(h.Z)))
	}
	if h.Y != 0 {
		m = rl.MatrixMultiply(m, rl.MatrixRotateY(float32(h.Y)))
	}
	if h.Tilt != 0 {
		m = rl.MatrixMultiply(m, rl.MatrixRotateZ(float32(h.Tilt)))
	}
	return m
}

// animalAt places an animal's figure: its size, its pitch, then its heading,
// then where it is. A figure looks along +x; a heading turns it towards +z.
func animalAt(a *wildlife.Animal) rl.Matrix {
	m := rl.MatrixRotateZ(float32(a.Pitch))
	down := 0.0
	if a.Kind != nil {
		down = a.Sunk() * wildVoxel * a.Kind.Scale * a.Grown()
	}
	if s := float32(a.Grown()); s != 1 {
		m = rl.MatrixMultiply(rl.MatrixScale(s, s, s), m)
	}
	m = rl.MatrixMultiply(m, rl.MatrixRotateY(float32(-a.Yaw)))
	return rl.MatrixMultiply(m, rl.MatrixTranslate(float32(a.Pos[0]), float32(a.Pos[1]-down), float32(a.Pos[2])))
}

// partAt places part n of an animal: turned about its joint, then with the
// animal. The tip of a tail goes with the tail it is on. ok is false for a
// part that is not seen now.
func partAt(n int, a *wildlife.Animal, body rl.Matrix) (m rl.Matrix, ok bool) {
	size := wildVoxel * a.Kind.Scale
	p := &a.Kind.Figure[n]
	h := a.Hold(p)
	if h.Scale <= 0 {
		return m, false
	}
	about := p.Joint
	if p.Role == wildlife.RoleTailTip {
		for i := range a.Kind.Figure {
			if t := &a.Kind.Figure[i]; t.Role == wildlife.RoleTail {
				body, _ = partAt(i, a, body)
				for j := range about {
					about[j] -= t.Joint[j]
				}
				break
			}
		}
	}
	m = rl.MatrixMultiply(partTurn(h), rl.MatrixTranslate(
		float32(about[0]*size), float32(about[1]*size), float32(about[2]*size)))
	return rl.MatrixMultiply(m, body), true
}

// wild is the herd and the meshes it is drawn with.
type wild struct {
	herd     *wildlife.Herd
	meshes   [][][]rl.Mesh // by kind, tint and part
	material rl.Material
	seen     []*wildlife.Animal
	drawn    int // animals drawn in the last frame
	on       bool
	valley   *world.World // the world the animals are in, for their light
	night    bool         // -wildlife night: the night's animals at any hour
	dim      [3]float32   // the hour's share of the day's light (daylight.go)
	gallery  bool         // -wildlife gallery: lineup is drawn, and no herd
	only     string       // -wildlife gallery:ID: that animal's poses
	lineup   []*wildlife.Animal
	hearths  [][2]float64  // the players' hearths, for hearthsOf
	hearthOf worldgen.Land // the land they are of
}

// newWild makes the herd for a world seed and puts every figure on the
// graphics card. The window must be open.
func newWild(seed uint32, mode string) *wild {
	t := wildlife.Built()
	base, only, _ := strings.Cut(mode, ":")
	w := &wild{herd: wildlife.New(t, seed), on: mode != wildOff, gallery: base == wildGallery, only: only, night: mode == wildNight, dim: [3]float32{1, 1, 1}, material: rl.LoadMaterialDefault()}
	w.meshes = make([][][]rl.Mesh, len(t.Kinds))
	for i, k := range t.Kinds {
		w.meshes[i] = make([][]rl.Mesh, len(k.Tints))
		for j, c := range k.Tints {
			r, g, b, _ := wildlife.RGB(c)
			w.meshes[i][j] = make([]rl.Mesh, len(k.Figure))
			for n, p := range k.Figure {
				pos, col := partVertices(p, k.Scale, rgb(r, g, b))
				m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
				gpumesh.Upload(&m)
				w.meshes[i][j][n] = m
			}
		}
	}
	return w
}

// nightHour is the hour of -wildlife night.
const nightHour = 22

// playersHearths gives the middles of the players' hearths: every placed
// hexagon's but the Heart's.
func (w *wild) playersHearths(land worldgen.Land) [][2]float64 {
	if w.hearths == nil || w.hearthOf != land {
		w.hearthOf = land
		w.hearths = land.Placed()[hexgrid.HeartHexes:][:land.Players]
	}
	return w.hearths
}

// update moves the animals on. They live only on the land, once it is
// drawn: in another world they leave, and come back from the seed.
func (w *wild) update(g *game, cam [3]float64, ready bool, dt float64) {
	if w == nil {
		return
	}
	if !w.on || !ready || g.at.realm != proto.Land {
		w.herd.Clear()
		w.lineup = nil
		w.valley = nil
		return
	}
	w.valley = g.valley
	if w.night {
		w.herd.SetTime(nightHour, true)
	} else {
		w.herd.SetTime(g.hour(), g.night())
	}
	land := g.land
	terrain := wildlife.Terrain{W: g.valley, Hearths: w.playersHearths(land), Allowed: func(x, z int) bool {
		return land.Mist(float64(x)+0.5, float64(z)+0.5) == 0
	}}
	p := g.player
	k := wildlife.Keeper{Pos: p.Pos, Speed: math.Hypot(p.Vel[0], p.Vel[2])}
	if g.flying {
		// The free camera frightens nothing: it is not a keeper.
		k = wildlife.Keeper{Pos: [3]float64{math.Inf(1), 0, math.Inf(1)}}
	}
	if w.gallery {
		w.herd.Clear()
		// A row across the view, 9 blocks ahead of the camera and a little
		// to the left: the hand hides the right.
		fx, _, fz := g.cam.Forward()
		yaw := math.Atan2(float64(fz), float64(fx))
		cx, cz := cam[0]+9*float64(fx), cam[2]+9*float64(fz)
		across := yaw + math.Pi/2
		step, n := 1.3, len(wildlife.Built().Kinds)
		if w.only != "" {
			step, n = 1.9, wildlife.Poses
		}
		half := step*float64(n-1)/2 + 2
		x, z := cx-half*math.Cos(across), cz-half*math.Sin(across)
		w.lineup = wildlife.Lineup(wildlife.Built(), w.only, x, float64(g.land.Ground(int(cx), int(cz))), z, across, step)
		return
	}
	now := float64(time.Now().UnixNano()) / 1e9
	w.herd.Hear(g.charmsHeard()) // The Lullaby (#466)
	ax, ay, az := g.cam.Forward()
	w.herd.Ahead = [3]float64{float64(ax), float64(ay), float64(az)}
	w.herd.Update(terrain, cam, k, now, math.Min(dt, 0.1))
}

// draw draws the nearest animals in view. It must be called inside the 3D
// view.
func (w *wild) draw(eye, ahead [3]float64, aspect float64) {
	if w == nil {
		return
	}
	w.drawn = 0
	if !w.on || w.valley == nil {
		return
	}
	w.seen = w.herd.Visible(eye, w.seen)
	if w.gallery {
		w.seen = w.lineup
	}
	if len(w.seen) == 0 {
		return
	}
	rl.DrawRenderBatchActive()
	map0 := w.material.GetMap(rl.MapDiffuse)
	for _, a := range w.seen {
		if !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, [3]float64{a.Pos[0], a.Pos[1] + 0.5, a.Pos[2]}, 2) {
			continue
		}
		w.drawn++
		// The animal takes the light of the ground it is over, as the props
		// do: darker in shade.
		tint := rl.White
		if a.Kind.Glows {
			v := uint8(150 + 105*a.Shine)
			tint = rl.NewColor(v, v, v, 255)
		} else {
			x, y, z := int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[1]))-1, int(math.Floor(a.Pos[2]))
			l := topLight(w.valley, x, y, z)
			tint = colour([3]float32{float32(l[0]) / 255 * w.dim[0], float32(l[1]) / 255 * w.dim[1], float32(l[2]) / 255 * w.dim[2]})
		}
		map0.Color = tint
		body := animalAt(a)
		parts := w.meshes[a.KindIndex][a.Tint]
		for n := range parts {
			if m, ok := partAt(n, a, body); ok {
				rl.DrawMesh(parts[n], w.material, m)
			}
		}
	}
	map0.Color = rl.White
}

// unload frees the meshes.
func (w *wild) unload() {
	if w == nil {
		return
	}
	for _, k := range w.meshes {
		for _, t := range k {
			for n := range t {
				gpumesh.Free(&t[n])
			}
		}
	}
	w.meshes = nil
}
