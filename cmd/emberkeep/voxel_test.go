package main

import (
	"math"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// span returns the lowest and highest filled rows of a part, in voxels
// above its joint.
func span(g *grid) (lo, hi float64) {
	lo, hi = math.Inf(1), math.Inf(-1)
	for y := 0; y < g.ny; y++ {
		for x := 0; x < g.nx; x++ {
			for z := 0; z < g.nz; z++ {
				if g.filled(x, y, z) {
					lo = math.Min(lo, float64(y)-float64(g.py))
					hi = math.Max(hi, float64(y+1)-float64(g.py))
				}
			}
		}
	}
	return lo, hi
}

// The animation moves the joints of pose.Standard. Every gear set must be
// sculpted to those lengths, or feet sink into the ground and limbs come
// apart at the joints.
func TestEveryGearSetIsSculptedToTheStandardBody(t *testing.T) {
	b := pose.Standard
	v := func(blocks float64) float64 { return blocks / vox }
	for i := range gearSets {
		s := &gearSets[i]
		if lo, _ := span(s.shinGrid()); lo != -v(b.Shin+b.Foot) {
			t.Errorf("%s: the boot's sole is %v voxels below the knee, want %v", s.name, -lo, v(b.Shin+b.Foot))
		}
		if lo, hi := span(s.thighGrid()); lo > -v(b.Thigh) || hi < 0 {
			t.Errorf("%s: the thigh runs from %v to %v, and must reach from the hip to the knee %v below", s.name, lo, hi, v(b.Thigh))
		}
		if lo, hi := span(s.upperArmGrid()); lo > -v(b.UpperArm) || hi < 0 {
			t.Errorf("%s: the upper arm runs from %v to %v, and must reach the elbow %v below", s.name, lo, hi, v(b.UpperArm))
		}
		if lo, _ := span(s.forearmGrid()); lo != -v(b.Forearm) {
			t.Errorf("%s: the hand ends %v voxels below the elbow, want %v", s.name, -lo, v(b.Forearm))
		}
		if lo, hi := span(s.torsoGrid()); lo != 0 || hi < v(b.Torso+b.Neck) {
			t.Errorf("%s: the torso and neck run from %v to %v, want 0 to at least %v", s.name, lo, hi, v(b.Torso+b.Neck))
		}
		// The skull is the head of the body; a hat, a crest or horns may
		// stand above it.
		if lo, hi := span(s.head()); lo != 0 || hi < v(b.Head) {
			t.Errorf("%s: the head runs from %v to %v, want 0 to at least %v", s.name, lo, hi, v(b.Head))
		}
	}
	if h := b.Height() / vox; math.Abs(h-47) > 1e-9 {
		t.Errorf("the body is %v voxels tall, want 47", h)
	}
}

// A cell alone has nothing round it: every corner of its six faces keeps
// all its light, and each face points its own way.
func TestFacesOfOneCell(t *testing.T) {
	g := newGrid(3, 3, 3, 0, 0, 0)
	c := smooth(rgb(200, 100, 50))
	g.set(1, 1, 1, c)
	pos, nrm, col := g.faces()
	if len(pos) != 6*6*3 || len(nrm) != len(pos) || len(col) != 6*6*4 {
		t.Fatalf("one cell gave %d positions, %d normals, %d colours", len(pos)/3, len(nrm)/3, len(col)/4)
	}
	k := tone(1, 1, 1, true, 1)
	want := [4]uint8{shadeByte(200, k), shadeByte(100, k), shadeByte(50, k), 255}
	for i := 0; i < len(col); i += 4 {
		if got := [4]uint8(col[i : i+4]); got != want {
			t.Fatalf("corner %d is %v, want %v: no crease should darken it", i/4, got, want)
		}
	}
	seen := map[[3]float32]int{}
	for i := 0; i < len(nrm); i += 3 {
		seen[[3]float32(nrm[i:i+3])]++
	}
	if len(seen) != 6 {
		t.Errorf("the faces point %d ways, want 6", len(seen))
	}
	for n, count := range seen {
		if count != 6 || n[0]*n[0]+n[1]*n[1]+n[2]*n[2] != 1 {
			t.Errorf("normal %v on %d corners, want a unit normal on 6", n, count)
		}
	}
}

// Corners crowded by other cells are darker: that is what draws the
// creases between a belt and a tunic, or under a hat's brim.
func TestCreasesAreDarker(t *testing.T) {
	g := newGrid(4, 4, 4, 0, 0, 0)
	g.box(0, 0, 0, 3, 0, 3, smooth(rgb(100, 100, 100))) // a floor
	up := [3]int{0, 1, 0}
	if l := g.crease(1, 0, 1, up, [3]float32{1, 1, 1}); l != creaseLight[3] {
		t.Errorf("open floor: light %v, want all of it", l)
	}
	g.set(2, 1, 1, rgb(1, 1, 1)) // a block standing on the floor, to +x
	if l := g.crease(1, 0, 1, up, [3]float32{1, 1, 1}); l != creaseLight[2] {
		t.Errorf("beside one block: light %v, want %v", l, creaseLight[2])
	}
	if l := g.crease(1, 0, 1, up, [3]float32{0, 1, 0}); l != creaseLight[3] {
		t.Errorf("the far corner of the same face: light %v, want all of it", l)
	}
	g.set(2, 1, 2, rgb(1, 1, 1)) // and one diagonally
	if l := g.crease(1, 0, 1, up, [3]float32{1, 1, 1}); l != creaseLight[1] {
		t.Errorf("beside two blocks: light %v, want %v", l, creaseLight[1])
	}
	g.set(1, 1, 2, rgb(1, 1, 1)) // a full inside corner
	if l := g.crease(1, 0, 1, up, [3]float32{1, 1, 1}); l != creaseLight[0] {
		t.Errorf("in a corner: light %v, want the darkest %v", l, creaseLight[0])
	}
	// Two sides alone close the corner, whatever is diagonal.
	g.set(2, 1, 2, rl.Color{})
	if l := g.crease(1, 0, 1, up, [3]float32{1, 1, 1}); l != creaseLight[0] {
		t.Errorf("between two sides: light %v, want the darkest %v", l, creaseLight[0])
	}
	for i := 1; i < len(creaseLight); i++ {
		if creaseLight[i] <= creaseLight[i-1] {
			t.Errorf("creaseLight %v does not rise", creaseLight)
		}
	}
}

// A glowing cell keeps its own colour and is marked for the shader.
func TestGlowingCellsAreNotShaded(t *testing.T) {
	g := newGrid(2, 2, 2, 0, 0, 0)
	g.box(0, 0, 0, 1, 0, 1, rgb(50, 50, 50))
	g.set(0, 1, 0, glow(255, 150, 40))
	_, _, col := g.faces()
	lit := 0
	for i := 0; i < len(col); i += 4 {
		if col[i+3] == 0 {
			lit++
			if col[i] != 255 || col[i+1] != 150 || col[i+2] != 40 {
				t.Fatalf("a glowing corner is %v", col[i:i+3])
			}
		} else if col[i+3] != 255 {
			t.Fatalf("alpha %d is neither glowing nor lit", col[i+3])
		}
	}
	if lit != 5*6 {
		t.Errorf("%d glowing corners, want the 5 open faces of one cell", lit)
	}
}

// Tone makes a surface look painted: three shades in patches for cloth and
// leather, and next to nothing for skin.
func TestTone(t *testing.T) {
	var dark, light, mid int
	lo, hi := float32(2), float32(0)
	const n = 24
	for x := 0; x < n; x++ {
		for y := 0; y < n; y++ {
			for z := 0; z < n; z++ {
				k := tone(x, y, z, false, 1)
				lo, hi = min(lo, k), max(hi, k)
				switch {
				case k < 0.92:
					dark++
				case k > 1.05:
					light++
				default:
					mid++
				}
				if s := tone(x, y, z, true, 1); s < 0.97 || s > 1.03 {
					t.Fatalf("smooth tone %v at %d,%d,%d", s, x, y, z)
				}
				if tone(x, y, z, false, 1) != k {
					t.Fatal("tone is not the same each time")
				}
			}
		}
	}
	total := float64(n * n * n)
	if lo < 0.8 || hi > 1.15 {
		t.Errorf("tone runs from %v to %v, want within 0.8 to 1.15", lo, hi)
	}
	if d, l, m := float64(dark)/total, float64(light)/total, float64(mid)/total; d < 0.1 || d > 0.4 || l < 0.05 || l > 0.3 || m < 0.4 {
		t.Errorf("shares: dark %.2f, light %.2f, plain %.2f; want mostly plain with some of each", d, l, m)
	}
}

// Props carry baked world light and must keep the default shader when the
// separate character material gets its moving-light shader.
func TestPropsDoNotUseTheCharacterShader(t *testing.T) {
	base := rl.Material{Shader: rl.Shader{ID: 17}}
	shader := rl.Shader{ID: 23}
	props, figure := voxelMaterials(base, base, shader)
	if props.Shader.ID != base.Shader.ID {
		t.Errorf("prop shader %d, want default shader %d", props.Shader.ID, base.Shader.ID)
	}
	if figure.Shader.ID != shader.ID {
		t.Errorf("figure shader %d, want character shader %d", figure.Shader.ID, shader.ID)
	}
}

func count(g *grid) (n int) {
	for _, c := range g.cells {
		if c.A != 0 {
			n++
		}
	}
	return n
}

// Cutting a part finer keeps its shape and its joint: every voxel becomes
// eight of half the size.
func TestFinerKeepsTheShape(t *testing.T) {
	g := newGrid(3, 4, 5, 1.5, 2, 0.5)
	g.box(0, 0, 0, 1, 2, 3, rgb(10, 20, 30))
	g.set(2, 3, 4, glow(1, 2, 3))
	f := g.finer()
	if f.nx != 6 || f.ny != 8 || f.nz != 10 || f.px != 3 || f.py != 4 || f.pz != 1 || f.voxel() != vox/2 {
		t.Fatalf("finer grid %dx%dx%d, joint %v,%v,%v, voxel %v", f.nx, f.ny, f.nz, f.px, f.py, f.pz, f.voxel())
	}
	if count(f) != 8*count(g) {
		t.Errorf("%d fine voxels from %d", count(f), count(g))
	}
	for _, at := range [][3]int{{4, 6, 8}, {5, 7, 9}} {
		if c := f.cells[(at[1]*f.nz+at[2])*f.nx+at[0]]; c != glow(1, 2, 3) {
			t.Errorf("fine cell %v is %v, want the glowing voxel it was cut from", at, c)
		}
	}
	// The same place in blocks: the far corner of the box, from the joint.
	gp, _, _ := g.faces()
	fp, _, _ := f.faces()
	far := func(pos []float32) (m float32) {
		for i := 0; i < len(pos); i += 3 {
			m = max(m, pos[i])
		}
		return
	}
	if far(gp) != far(fp) {
		t.Errorf("the part reaches %v blocks, and %v when cut finer", far(gp), far(fp))
	}
}

// Softening takes the edges off what is thick and leaves what is thin.
func TestSoftenRoundsThickPartsOnly(t *testing.T) {
	g := newGrid(12, 12, 12, 0, 0, 0)
	g.box(2, 2, 2, 9, 9, 9, rgb(9, 9, 9)) // a block 8 each way
	g.soften()
	if g.filled(2, 2, 2) || g.filled(9, 9, 9) || g.filled(2, 5, 2) {
		t.Error("a corner or an edge of a thick block was left sharp")
	}
	if !g.filled(2, 5, 5) || !g.filled(3, 5, 3) || !g.filled(5, 5, 5) {
		t.Error("softening cut into a face or the inside of the block")
	}
	if want := 8*8*8 - (12*6 + 8); count(g) != want {
		t.Errorf("%d voxels left of 512, want %d: the 12 edges of 6 and the 8 corners gone", count(g), want)
	}

	plate := newGrid(12, 4, 12, 0, 0, 0)
	plate.box(1, 1, 1, 10, 2, 10, rgb(9, 9, 9)) // a brim: wide, and 2 thick
	before := count(plate)
	plate.soften()
	if count(plate) != before {
		t.Errorf("a thin plate lost %d voxels, want none: it has nothing to spare", before-count(plate))
	}

	stud := newGrid(12, 12, 12, 0, 0, 0)
	stud.box(2, 2, 2, 9, 9, 9, rgb(9, 9, 9))
	stud.box(10, 5, 5, 11, 6, 6, rgb(200, 200, 200)) // a buckle 2 each way, proud of a face
	stud.soften()
	for _, at := range [][3]int{{10, 5, 5}, {11, 6, 6}, {11, 5, 6}} {
		if !stud.filled(at[0], at[1], at[2]) {
			t.Errorf("the buckle lost its voxel at %v", at)
		}
	}
}

// The built-in characters are made of fine voxels, face and all, and both
// sides of a face are the same.
func TestBuiltInCharactersAreFine(t *testing.T) {
	for i := range gearSets {
		s := &gearSets[i]
		c := s.sculpt()
		for _, part := range partNames {
			g := *c.part(part)
			if g == nil {
				continue
			}
			if g.voxel() != fineVoxel {
				t.Errorf("%s %s: voxels of %v blocks, want %v", s.name, part, g.voxel(), fineVoxel)
			}
		}
		if s.tier == 2 {
			continue
		}
		head := c.head
		for y := 0; y < 14; y++ {
			for out := 0; out <= 7; out++ {
				for x := 25; x <= 27; x++ {
					l, r := head.cells[(y*head.nz+17-out)*head.nx+x], head.cells[(y*head.nz+18+out)*head.nx+x]
					if l != r {
						t.Fatalf("%s: the face is not the same on both sides at x %d, y %d, %d from the middle: %v and %v", s.name, x, y, out, l, r)
					}
				}
			}
		}
		iris := 0
		for _, c := range head.cells {
			if c == smooth(rgb(86, 110, 128)) {
				iris++
			}
		}
		if iris != 2 {
			t.Errorf("%s: %d iris voxels, want one in each eye", s.name, iris)
		}
	}
}
