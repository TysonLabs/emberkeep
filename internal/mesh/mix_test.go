package mesh

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A block of two types shows each cube's own tile, on faces inside it too,
// and one with every cube hides what is behind it.
func TestAMixedBlockShowsEachTypesOwnTile(t *testing.T) {
	w := worldWith(t, map[[3]int]world.BlockID{{41, 10, 40}: world.Stone})
	c := new(world.Cubes)
	for i := range c {
		c[i] = world.Brick
		if i%world.Parts < world.Parts/2 {
			c[i] = world.Planks
		}
	}
	w.PutCubes(40, 10, 40, c)
	m := &Build(w, 1, 0, 1).Opaque
	shown := map[world.BlockID]bool{}
	for q := 0; q < m.VertexCount(); q += 6 {
		var u, v float32 // the middle of the face's texture
		for k := range 6 {
			u += m.UVs[(q+k)*2] / 6
			v += m.UVs[(q+k)*2+1] / 6
		}
		for _, b := range []world.BlockID{world.Planks, world.Brick} {
			u0, v0, u1, v1 := atlas.UV(b.Tile(world.FaceSide))
			if u > min(u0, u1) && u < max(u0, u1) && v > min(v0, v1) && v < max(v0, v1) {
				shown[b] = true
			}
		}
	}
	if !shown[world.Planks] || !shown[world.Brick] {
		t.Errorf("planks and brick are not both shown: %v", shown)
	}
	// The planks show 5 faces, the bricks 4 (the stone and the planks hide
	// the others), and the stone 5.
	if n := m.VertexCount() / 6; n != 5+4+5 {
		t.Errorf("%d faces, want 14", n)
	}
}

// BenchmarkMixedWall meshes a wall 32 blocks long and 9 high with every
// block mixed: "noise" is 4 types a cube at a time, the worst there is, and
// "stripes" is timber and plaster in rows, as people build. It reports the
// faces of one block (docs/fine-building.md).
func BenchmarkMixedWall(b *testing.B) {
	types := []world.BlockID{world.Planks, world.Brick, world.Stone, world.Plaster}
	for _, kind := range []struct {
		name string
		at   func(i int, seed *uint32) world.BlockID
	}{
		{"noise", func(_ int, seed *uint32) world.BlockID {
			*seed = *seed*1664525 + 1013904223
			return types[*seed>>30]
		}},
		{"stripes", func(i int, _ *uint32) world.BlockID { return types[i/(2*world.Parts*world.Parts)%2] }},
	} {
		b.Run(kind.name, func(b *testing.B) {
			w, seed := new(world.World), uint32(1)
			for i := range 32 * 9 {
				c := new(world.Cubes)
				for k := range c {
					c[k] = kind.at(k, &seed)
				}
				w.PutCubes(32+i%32, 32+i/32, 40, c)
			}
			var faces int
			for b.Loop() {
				faces = Build(w, 1, 1, 1).Opaque.VertexCount() / 6
			}
			b.ReportMetric(float64(faces)/(32*9), "faces/block")
		})
	}
}
