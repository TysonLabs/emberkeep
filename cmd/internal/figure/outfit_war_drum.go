package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// WarDrumName is the War Drum's name.
const WarDrumName = "War Drum"

// WarDrum makes the War Drum: the Captain's own (docs/storyboards/
// war-drum.md). The drum is square, because a round one kept rolling away.
// It rides on the belly from two straps, and the right hand has the
// beater. The order to stop is on its front, still sealed.
func WarDrum(n Grown, upload bool) *Outfit {
	n = clampGrown(n)
	o := newOutfit(WarDrumName, "war-drum", "Drum beater", beaterSculpture(n), upload)
	o.wear("Drum straps", wornBack, rig.Shift(0, 0, 0), drumStrapSculpture(), upload)
	// Tipped a little to the drummer, and to whoever is looking.
	at := rig.Shift(0.92, 0.1, 0).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -14 * math.Pi / 180}))
	drum := o.wear(WarDrumName, wornBack, at, warDrumSculpture(n), upload)
	drum.View = inView(1.15, -1.08, 0, 0, 6, 0.9)
	return o
}

// DrumStuds gives the middles of the four studs on the drum's front rim, in
// the drum's own frame, in blocks: they light one by one with the beat.
func DrumStuds() [4][3]float64 {
	var out [4][3]float64
	for i := range out {
		out[i] = [3]float64{(drumHalf + 2.5) * fineVoxel, float64(drumHigh) * fineVoxel, float64(drumStud(i)) * fineVoxel}
	}
	return out
}

const (
	drumHalf = 17 // voxels from the drum's middle to a side
	drumHigh = 11 // and to its skin
	drumCut  = 8  // how much of each corner is cut off
)

func drumStud(i int) int { return -9 + 6*i }

// inDrum says a column is inside a square with its corners cut, r voxels
// from its middle to a side.
func inDrum(x, z, r int) bool {
	ax, az := max(x, -x), max(z, -z)
	return ax <= r && az <= r && ax+az <= 2*r-drumCut
}

func warDrumSculpture(n Grown) *sculpture {
	skin, patch, worn := rgb(158, 74, 50), rgb(180, 98, 70), rgb(208, 150, 112)
	shell, shellLow := rgb(112, 58, 36), rgb(92, 46, 30)
	cord := rgb(224, 180, 74)
	paper, fold := rgb(248, 238, 214), rgb(200, 184, 146)
	seal, stitch := rgb(172, 44, 36), rgb(243, 230, 200)
	const r, h = drumHalf, drumHigh
	s := newSculpture()

	for x := -r - 2; x <= r+2; x++ {
		for z := -r - 2; z <= r+2; z++ {
			if inDrum(x, z, r) && !inDrum(x, z, r-2) {
				// The shell, with a gold cord in a zigzag round it.
				along := x
				if max(x, -x) >= max(z, -z) {
					along = z
				}
				step := (along + 48) % 16
				zig := math.Abs(float64(step-8))*2*h/8 - h
				for y := -h; y <= h; y++ {
					c := shell
					if (along+48)%4 == 0 {
						c = shellLow // the joins of the staves
					}
					if math.Abs(float64(y)-zig) < 2.4 {
						c = cord
					}
					s.set(x, y, z, c)
				}
			}
			if inDrum(x, z, r) {
				// The skin: a worn place in the middle and one sewn patch.
				c := skin
				onPatch := x > -13 && x < -4 && z > 3 && z < 12
				switch {
				case onPatch && (x == -12 || x == -5 || z == 4 || z == 11) && (x+z)%2 != 0:
					c = stitch
				case onPatch:
					c = patch
				case x*x+z*z < 42:
					c = worn
				}
				s.set(x, h+1, z, c)
				s.set(x, -h-1, z, skin)
			}
			if inDrum(x, z, r+1) && !inDrum(x, z, r-1) {
				for _, y := range []int{-h - 1, -h, -h + 1, h - 1, h, h + 1, h + 2} {
					c := brass
					if n > GrownPlain && y == h+1 {
						c = outfitGold
					}
					s.set(x, y, z, c)
				}
			}
		}
	}
	// Four studs on the front rim: the beat lights them one by one.
	for i := range 4 {
		z := drumStud(i)
		s.box(r+2, h-1, z-1, r+3, h+2, z+2, rgb(58, 36, 24))
	}

	// The order to stop: an envelope under the cords, never opened.
	s.box(r+1, -7, -7, r+2, 5, 8, paper)
	for i := range 8 {
		y := 4 - nearest(float64(i)*0.8)
		s.set(r+2, y, -7+i, fold)
		s.set(r+2, y, 7-i, fold)
	}
	s.ball(r+2, -2, 0, 1, 2.6, 2.6, seal)

	// A tally of the days drummed so far, on each side: four and a stroke.
	for _, side := range []int{1, -1} {
		z := side * (r + 1)
		for i := range 4 {
			s.box(-7+i*4, -4, z, -6+i*4, 5, z+1, stitch)
		}
		for i := range 15 {
			s.set(-9+i, nearest(-3+float64(i)*0.5), z+side, stitch)
		}
	}

	if n > GrownPlain {
		// A tassel at each corner.
		for _, x := range []int{11, -13} {
			for _, z := range []int{11, -13} {
				s.box(x, -h-8, z, x+2, -h, z+2, cord)
				s.box(x-1, -h-12, z-1, x+3, -h-7, z+3, outfitCream)
			}
		}
	}
	if n == GrownGrand {
		// Two flags, and a band of light round the middle.
		for _, z := range []int{r - 2, -r + 1} {
			s.box(r-3, h, z, r-1, h+28, z+2, brass)
			for i := range 14 {
				c := outfitGold
				if i%4 > 1 {
					c = glow(255, 244, 220)
				}
				s.box(r-4-i, h+14+(i+1)/2, z, r-3-i, h+28-(i+1)/2, z+1, c)
			}
		}
		for x := -r - 2; x <= r+2; x++ {
			for z := -r - 2; z <= r+2; z++ {
				if inDrum(x, z, r+1) && !inDrum(x, z, r) {
					s.box(x, -h+2, z, x+1, -h+4, z+1, outfitGold)
				}
			}
		}
	}
	return s
}

// drumStrapSculpture is the drum's harness: a strap over each shoulder,
// measured from the hips. It fits every keeper's gear.
func drumStrapSculpture() *sculpture {
	strap := rgb(150, 100, 58)
	s := newSculpture()
	for _, z := range []int{-10, 7} {
		s.strap(func(int) int { return z }, strap)
		s.box(11, 17, z, 12, 20, z+3, brass) // a buckle
	}
	return s
}

// strap is a strap three voxels wide, up the front, over a shoulder and
// down the back. at gives where it is across the body at each height. It
// stands clear of the thickest belt and bends in over the chest.
func (s *sculpture) strap(at func(y int) int, c rl.Color) {
	const top = 30 // the top of the chest
	in := func(y int) int { return max(0, (y-24)/3) }
	for y := 2; y <= top; y++ {
		z := at(y)
		s.box(10-in(y), y, z, 11-in(y), y+1, z+3, c)
		s.box(-9, y, z, -8, y+1, z+3, c)
	}
	s.box(-9, top, at(top), 11-in(top), top+1, at(top)+3, c)
}

// beaterSculpture is the drum's beater: a stick with a ball of felt.
func beaterSculpture(n Grown) *sculpture {
	felt, band := rgb(243, 230, 200), rgb(143, 70, 49)
	s := newSculpture()
	s.box(-1, -7, -1, 1, 20, 1, rgb(150, 98, 54))
	s.box(-2, -9, -2, 2, -6, 2, brass)
	s.box(-2, 16, -2, 2, 18, 2, brass)
	r := float64(6 + n)
	mid := int(18 + r)
	s.ballOf(-0.5, float64(mid), -0.5, r, r, r, func(_, y, _ int) rl.Color {
		if y == mid || y == mid-1 {
			return band
		}
		return felt
	})
	if n == GrownGrand {
		s.box(-2, mid+int(r), -2, 1, mid+int(r)+3, 1, outfitGold)
	}
	return s
}
