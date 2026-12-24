package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// questBody is a thing of a quest that is drawn by itself (#467): it moves,
// turns or is too large for a piece. name is of data/pieces or models/props.
type questBody struct {
	name  string
	at    [3]float64 // where the middle of its foot is
	turn  float64    // about the upright, in radians
	roll  float64    // about the way to its front, round its own middle
	over  bool       // turned over
	times float64    // how many times as large as it is made
	ghost bool       // only light: the shape to fit
}

// questBodies draws them: a mesh for each name, made when it is first seen
// and kept, in the light of the place each is at.
type questBodies struct {
	made   map[string]questMesh
	lights map[[3]int]rl.Color
	lit    float64 // when lights was begun, by the quests' age
}

type questMesh struct {
	mesh rl.Mesh
	high float32 // of its middle over its foot, in blocks
}

// lightsKept is how long the light of a place is kept, in seconds: the hour
// and the blocks change.
const lightsKept = 1.5

// thingLight is the least lamp light a thing of a quest is seen in, from 0 to
// 1: what a child looks for is never black in a dark room.
const thingLight = 0.35

func (b *questBodies) unload() {
	for _, m := range b.made {
		if m.mesh.VertexCount > 0 {
			gpumesh.Free(&m.mesh)
		}
	}
	*b = questBodies{}
}

// shapeArrays lays a thing of models/props out as addPiece does a piece.
func shapeArrays(s *questprop.Shape) (pos []float32, col []uint8) {
	fine := float32(s.PerBlock)
	ax, az := (float32(s.Anchor[0])+0.5)/fine, (float32(s.Anchor[2])+0.5)/fine
	for i := range s.Faces {
		f := &s.Faces[i]
		rgba := [4]uint8{f.RGB[0], f.RGB[1], f.RGB[2], propAlpha(1)}
		if !f.Glow {
			for a, v := range f.RGB {
				rgba[a] = shadeByte(v, forestShade[f.Side])
			}
			rgba[3] = propAlpha(0)
		}
		corners := f.Corners()
		for _, i := range [6]int{0, 1, 2, 0, 2, 3} {
			c := corners[i]
			pos = append(pos, c[0]*detail.Voxels/fine-ax, c[1]*detail.Voxels/fine, c[2]*detail.Voxels/fine-az)
			col = append(col, rgba[:]...)
		}
	}
	return pos, col
}

// meshOf gives a name's mesh; an empty one for a name that is not there
// (TestTheModelsAreWhole).
func (b *questBodies) meshOf(lib *detail.Library, name string) questMesh {
	if m, ok := b.made[name]; ok {
		return m
	}
	var pos []float32
	var col []uint8
	out := questMesh{}
	if p := lib.Piece(name); p != nil {
		pos, col = addPiece(nil, nil, p, [3]float32{}, 0, [3]uint8{255, 255, 255}, propAlpha(0), 1, false)
		out.high = float32(p.Size[1]) * propVoxel / 2
	} else if s, err := questprop.ReadShape(name); err == nil {
		pos, col = shapeArrays(s)
		out.high = float32(s.Size[1]) / float32(s.PerBlock) / 2
	}
	if len(pos) > 0 {
		// By itself, and then into b: see setPieces.draw.
		m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Colors: &col[0]}
		gpumesh.Upload(&m)
		out.mesh = m
	}
	if b.made == nil {
		b.made = map[string]questMesh{}
	}
	b.made[name] = out
	return out
}

// tint gives the light of a place, in the hour's.
func (b *questBodies) tint(w *world.World, at [3]float64, hour rl.Color) rl.Color {
	x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1]+0.01)), int(math.Floor(at[2]))
	c, ok := b.lights[[3]int{x, y, z}]
	if !ok {
		light := topLight(w, x, y-1, z)
		lamp := float32(0)
		if propLamps {
			lamps := mesh.LampsNear(w, floorDiv(x, world.ChunkSize), floorDiv(y, world.ChunkSize), floorDiv(z, world.ChunkSize))
			lamp = max(lamps.At(x, y, z), thingLight)
		}
		c = rl.NewColor(light[0], light[1], light[2], uint8(255*min(max(lamp, 0), 1)))
		b.lights[[3]int{x, y, z}] = c
	}
	_, _, warm, _ := mesh.LightCode()
	mix := func(hour, light uint8, warm float32) uint8 {
		return uint8(min(255, float32(hour)*float32(light)/255+warm*float32(c.A)))
	}
	return rl.NewColor(mix(hour.R, c.R, warm[0]), mix(hour.G, c.G, warm[1]), mix(hour.B, c.B, warm[2]), 255)
}

func (b *questBodies) draw(set *setPieces, bodies []questBody, age float64) {
	if set == nil || len(bodies) == 0 {
		return
	}
	if b.lights == nil || age-b.lit > lightsKept || age < b.lit {
		b.lights, b.lit = map[[3]int]rl.Color{}, age
	}
	diffuse := propMaterial.GetMap(rl.MapDiffuse)
	hour := diffuse.Color
	pass := func(ghost bool) {
		for _, t := range bodies {
			if t.ghost != ghost {
				continue
			}
			m := b.meshOf(set.lib, t.name)
			if m.mesh.VertexCount == 0 {
				continue
			}
			diffuse.Color = rl.NewColor(120, 104, 60, 255)
			if !ghost {
				diffuse.Color = b.tint(set.w, t.at, hour)
			}
			rl.DrawMesh(m.mesh, propMaterial, t.matrix(m.high))
		}
	}
	pass(false)
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	pass(true)
	rl.EndBlendMode()
	rl.EnableDepthMask()
	diffuse.Color = hour
}

// matrix stands a body in the world. high is how far its middle is over its
// foot.
func (t questBody) matrix(high float32) rl.Matrix {
	k := float32(t.times)
	m := rl.MatrixScale(k, k, k)
	if t.roll != 0 || t.over || t.ghost {
		m = rl.MatrixMultiply(m, rl.MatrixTranslate(0, -high*k, 0))
		if t.over {
			m = rl.MatrixMultiply(m, rl.MatrixRotateY(math.Pi))
		}
		m = rl.MatrixMultiply(m, rl.MatrixRotateZ(float32(t.roll)))
		m = rl.MatrixMultiply(m, rl.MatrixTranslate(0, high, 0))
	}
	m = rl.MatrixMultiply(m, rl.MatrixRotateY(float32(t.turn)))
	return rl.MatrixMultiply(m, rl.MatrixTranslate(float32(t.at[0]), float32(t.at[1]), float32(t.at[2])))
}
