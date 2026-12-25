package homehex

import (
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

type span = func(x, z, y0, y1 int, b world.BlockID)

// build lays the Home Hex at one stage. A stage only adds to the one before
// it, or mends it: what players know stays where it is.
type build struct {
	stage  int
	ground *Ground
	out    span
}

// at gives spans from the ground of one column, for a thing that stands
// there as a whole.
func (b *build) at(x, z int) span {
	h := b.ground.At(x, z)
	return func(x, z, y0, y1 int, id world.BlockID) { b.out(x, z, h+y0, h+y1, id) }
}

// put lays a span from the column's own ground.
func (b *build) put(x, z, y0, y1 int, id world.BlockID) {
	if y1 > y0 {
		h := b.ground.At(x, z)
		b.out(x, z, h+y0, h+y1, id)
	}
}

// roll gives a number from 0 to n-1 that is always the same for a place.
func roll(x, z, salt, n int) int {
	h := uint32(x)*0x9E3779B1 ^ uint32(z)*0x85EBCA77 ^ uint32(salt)*0x27D4EB2F
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return int(h % uint32(n))
}

// worn is a wall's stone: old and mossy, less so once it is mended.
func worn(x, y, z int, mended bool) world.BlockID {
	switch n := roll(x, z*131+y, 5, 12); {
	case !mended && n < 3, n == 0:
		return world.MossStone
	case !mended && n < 5:
		return world.CrackedStone
	case n == 11:
		return world.KeepStoneDark
	}
	return world.KeepStone
}

// wall lays a wall's column up to top.
func (b *build) wall(x, z, top int, mended bool) {
	for y := range top {
		b.put(x, z, y, y+1, worn(x, y, z, mended))
	}
}

// broken is how high a ruined wall still stands, in pieces two blocks wide.
func broken(x, z, lo, hi int) int {
	return lo + roll(fdiv(x, 2), fdiv(z, 2), 9, hi-lo+1)
}

// archPath says whether a column is within wide blocks of the middle of the
// path that leads to an arch, on the grass between its face and the way or
// the round it comes from.
func archPath(x, z, wide int) bool {
	if r, _, _, _ := polar(x, z); z < archFace || z >= 0 || r <= 2*hearthR {
		return false
	}
	for _, a := range Arches() {
		if x < a.At[0]-wide || x >= a.At[0]+wide {
			continue
		}
		// The path ends at the first way between the arch and the hearth.
		for i := archFace; i < z; i++ {
			if _, _, _, off := polar(a.At[0], i); off <= 2*wayHalf {
				return false
			}
		}
		return true
	}
	return false
}

// paving lays the ground: the ways out, the round by the hearth, the paths to
// the arches, and from stage 2 the Workshop Plaza.
func (b *build) paving() {
	reach := b.ground.half * 3 / 5
	for x := -reach; x < reach; x++ {
		for z := -reach; z < reach; z++ {
			r, _, _, off := polar(x, z)
			dc := 2*(z-court) + 1
			plaza := isqrt((2*x+1)*(2*x+1) + dc*dc)
			hearth, way := r <= 2*hearthR, off <= 2*wayHalf || archPath(x, z, 2)
			yard := plaza <= 2*courtR
			id := world.Flagstone
			switch {
			case !hearth && !way && !yard:
				continue
			case hearth && r > 2*hearthR-2 && !way, yard && plaza > 2*courtR-2 && !way && !hearth && b.stage >= 2:
				id = world.KeepStoneDark
			case hearth && r > 11 && r <= 13:
				id = world.KeepStonePale
			case yard && !way && b.stage >= 2 && roll(x, z, 3, 7) == 0:
				id = world.KeepStonePale
			}
			// The ruin's paving has gaps, but for the round by the fire.
			switch n := roll(x, z, 1, 10); {
			case yard && !way && !hearth && b.stage < 2:
				if n < 7 {
					continue
				}
				id = world.CrackedStone
			case b.stage == 0 && r > 12 && n < 3:
				continue
			case b.stage == 0 && r > 12 && n < 5:
				id = world.MossStone
			}
			b.put(x, z, -1, 0, id)
		}
	}
}

// beside gives the column at a distance along a way and off to its right.
func beside(way, along, off int) (x, z int) {
	u := ways[way]
	return fdiv(along*u[0]-off*u[1], 1024), fdiv(along*u[1]+off*u[0], 1024)
}

// garden plants the land outside the walls, and lights the ways.
func (b *build) garden() {
	for i := range ways {
		// A hedge on one side of a way and a fence on the other, with gaps
		// wide enough for everybody.
		for s := 50; s <= 70; s++ {
			if (s-50)%10 >= 7 || b.stage == 0 && roll(s/2, i, 4, 2) == 0 {
				continue
			}
			x, z := beside(i, s, 7)
			b.put(x, z, 0, 1, world.Leaves)
			x, z = beside(i, s, -7)
			if (s-50)%10%3 == 0 {
				b.put(x, z, 0, 2, world.Timber)
			} else {
				b.put(x, z, 0, 1, world.Planks)
			}
		}
		// The ruin has few lamps, but one pair at each way's end, so that the
		// ways out are seen at night. First Warmth lights the rest.
		for _, s := range []int{20, 42, 52, 62, 72} {
			for _, off := range []int{5, -6} {
				if b.stage == 0 && s != 72 && (off < 0 || s != 20 && s != 52) {
					continue
				}
				x, z := beside(i, s, off)
				keep.Prop{Kind: "lamp", At: [2]int{x, z}, Facing: "south"}.Lay(b.at(x, z))
			}
		}
	}
	for i, t := range []struct{ x, z, height, crown int }{
		{60, 0, 16, 5}, {52, -10, 11, 4}, {53, 11, 12, 4}, {20, -52, 12, 4}, {33, -47, 14, 5}, {19, 55, 13, 4}, {34, 47, 11, 4},
	} {
		for _, x := range []int{t.x, -1 - t.x} {
			tree := keep.Tree{Name: string(rune('a' + i)), At: [2]int{x, t.z}, Height: t.height, Crown: t.crown}
			tree.Lay(b.at(x, t.z))
		}
	}
	for _, p := range []keep.Prop{
		{Kind: "bush", At: [2]int{47, 5}}, {Kind: "bush", At: [2]int{-48, -5}},
		{Kind: "bush", At: [2]int{24, 45}}, {Kind: "bush", At: [2]int{-25, 44}},
		{Kind: "bush", At: [2]int{-26, -42}}, {Kind: "bush", At: [2]int{27, -41}},
	} {
		p.Facing = "south"
		p.Lay(b.at(p.At[0], p.At[1]))
	}
}

// walls raises the curtain round the yard, its towers, the gates over the
// ways and the thick north wall with the dungeons' arches.
func (b *build) walls() {
	mended, arched := b.stage >= 1, b.stage >= 3
	curtain := func(x, z, along int) {
		_, _, _, off := polar(x, z)
		if off < wayClear {
			// The gate's stone arch, high over everybody's head.
			if arched {
				b.put(x, z, 7+min(1, (wayClear-off)/4), 10, world.KeepStonePale)
			}
			return
		}
		pier := off < wayClear+4
		top := broken(x, z, 1, 5)
		switch {
		case pier && arched:
			top = 10
		case pier:
			top = 5 + broken(x, z, 0, 3)
		case mended:
			top = 6
			if fdiv(along, 2)%2 == 0 {
				top = 7
			}
		}
		b.wall(x, z, top, mended)
		if !mended && roll(x, z, 6, 4) == 0 {
			b.put(x, z, max(0, top-2), top, world.Ivy)
		}
	}
	for z := archFace; z <= southWall; z++ {
		if abs(2*z+1) <= 2*hallHalf {
			continue // the halls' fronts
		}
		for _, x := range []int{wallEnd, wallEnd + 1} {
			curtain(x, z, z)
			curtain(-1-x, z, z)
		}
	}
	for x := -wallEnd - 1; x <= wallEnd; x++ {
		curtain(x, southWall, x)
		curtain(x, southWall+1, x)
	}
	// The arches' wall. It is whole enough at every stage to hold them.
	for x := -wallEnd - 1; x <= wallEnd; x++ {
		for z := wallBack; z < archFace; z++ {
			_, _, _, off := polar(x, z)
			if off < wayClear {
				if arched && z > wallBack && z < archFace-1 {
					b.put(x, z, 8, 11, world.KeepStonePale)
				}
				continue
			}
			top := 13 + broken(x, z, 0, 3)
			if arched {
				top = 15
				if (z == wallBack || z == archFace-1) && fdiv(x, 2)%2 == 0 {
					top = 16
				}
			}
			b.wall(x, z, top, mended)
			if z == archFace-1 && roll(fdiv(x, 3), 0, 7, 3) == 0 {
				b.put(x, z, 12-roll(x, 1, 7, 5), top-1, world.Ivy)
			}
		}
	}
	for _, a := range Arches() {
		a.Lay(b.at(0, 0))
	}
	for _, t := range []struct{ x, z, ruin, whole int }{
		{31, -31, 14, 20}, {30, 28, 5, 15},
	} {
		for _, m := range []bool{false, true} {
			b.tower(t.x, t.z, t.ruin, t.whole, m)
		}
	}
}

// tower lays a round tower, or its mirror to the west: broken off, whole from
// stage 3 and with a roof and a banner at stage 4.
func (b *build) tower(cx, cz, ruin, whole int, west bool) {
	const radius = 4
	side := func(x int) int {
		if west {
			return -1 - x
		}
		return x
	}
	for x := cx - radius; x <= cx+radius; x++ {
		for z := cz - radius; z <= cz+radius; z++ {
			dx, dz := x-cx, z-cz
			r2 := dx*dx + dz*dz
			if r2 > radius*radius+2 {
				continue
			}
			top := ruin + broken(side(x), z, 0, 4)
			if b.stage >= 3 {
				top = whole
				if r2 > (radius-1)*(radius-1)+2 && (dx+dz)%2 == 0 {
					top++
				}
			}
			b.wall(side(x), z, top, b.stage >= 1)
			if b.stage >= 4 {
				if up := radius + 1 - isqrt(r2); up > 0 {
					b.put(side(x), z, whole, whole+2*up, world.Slate)
				}
			}
		}
	}
	if b.stage >= 4 {
		// The banner hangs on the side of the yard.
		facing, at := "west", [2]int{cx - radius - 1, cz}
		if west {
			facing, at = "east", [2]int{side(at[0]), cz}
		}
		keep.Hanging{At: at, Facing: facing, Width: 3, Top: whole - 1, Length: 8}.Lay(b.at(0, 0))
	}
}

// hall lays one of the two halls beside the yard: the Trophy & Keepsake Hall
// to the west (side -1), the Feast Hall to the east. Until it is built it is
// the stumps of its walls, with its doorway open.
func (b *build) hall(side int, built bool) {
	put := func(x, z, y0, y1 int, id world.BlockID) {
		if side < 0 {
			x = -1 - x
		}
		b.put(x, z, y0, y1, id)
	}
	for x := hallIn; x <= hallOut; x++ {
		for z := -hallHalf; z < hallHalf; z++ {
			mx := x
			if side < 0 {
				mx = -1 - x
			}
			face := x == hallIn || x == hallOut
			end := z == -hallHalf || z == hallHalf-1
			door := x == hallIn && z >= -3 && z < 3
			rise := min(x-hallIn, hallOut-x) // the roof, from its eaves
			switch {
			case !built && (face || end) && !door:
				b.wall(mx, z, broken(mx, z, 1, 4), b.stage >= 1)
			case !built:
				if roll(mx, z, 8, 3) > 0 {
					put(x, z, -1, 0, world.CrackedStone)
				}
				continue
			case door:
				put(x, z, -1, 0, world.Flagstone)
				put(x, z, 6, hallTall, world.KeepStonePale)
			case face || end:
				b.wall(mx, z, hallTall, true)
				if face && abs(2*z+1) < 2*hallHalf-4 && (z+hallHalf)%6 >= 4 || end && rise%5 >= 3 {
					put(x, z, 3, 6, world.LitWindow)
				}
			default:
				put(x, z, -1, 0, world.Planks)
				if (z+hallHalf)%7 == 3 {
					put(x, z, hallTall-1, hallTall, world.Timber) // a beam
					if rise == 4 {
						put(x, z, hallTall-2, hallTall-1, world.Lantern)
					}
				}
			}
			if !built {
				continue
			}
			if end {
				put(x, z, hallTall, hallTall+rise, world.KeepStone) // the gable
			}
			put(x, z, hallTall+rise, hallTall+rise+1, world.Slate)
		}
	}
	if !built {
		return
	}
	if side < 0 {
		for _, p := range HallPedestals() {
			b.pedestal(p)
		}
		return
	}
	// Two long tables with benches, and a fire at the far wall.
	for _, x := range []int{33, 39} {
		for z := -8; z < 8; z++ {
			if z >= -3 && z < 3 {
				continue // the way in goes between them
			}
			for _, dx := range []int{0, 1} {
				put(x+dx, z, 1, 2, world.Planks)
				if z%4 == 0 {
					put(x+dx, z, 0, 1, world.Timber)
				}
			}
			put(x-1, z, 0, 1, world.Timber)
			put(x+2, z, 0, 1, world.Timber)
		}
	}
	for z := -3; z < 3; z++ {
		put(hallOut-1, z, 0, hallTall+1, world.KeepStone)
		if z > -3 && z < 2 {
			put(hallOut-1, z, 0, 1, world.Embers)
			put(hallOut-1, z, 1, 4, world.Air)
		}
	}
}

// pedestal lays a low stone for a thing on show.
func (b *build) pedestal(p Spot) {
	b.put(p.X, p.Z, 0, 1, world.KeepStoneDark)
	b.put(p.X, p.Z, 1, PedestalTall, world.KeepStonePale)
}

// yard lays what stands inside the walls and on the Workshop Plaza.
func (b *build) yard() {
	flat := b.at(0, 0)
	prop := func(kind string, x, z int, facing string) {
		keep.Prop{Kind: kind, At: [2]int{x, z}, Facing: facing}.Lay(flat)
	}
	// The quest board: a weathered camp post, then the Keep's own.
	if b.stage == 0 {
		x, z := Board.At[0], Board.At[1]
		for a := -4; a <= 4; a++ {
			switch {
			case abs(a) == 4:
				flat(x+a, z, 0, 5, world.Log)
			case abs(a) == 3:
				flat(x+a, z, 2, 4, world.Planks)
			default:
				flat(x+a, z, 2, 5, world.Planks)
				if roll(a, 0, 12, 2) == 0 {
					flat(x+a, z, 3, 4, world.Plaster) // a notice
				}
			}
		}
		flat(x-4, z, 5, 6, world.Lantern)
	} else {
		Board.Lay(flat)
	}
	// Pip's spot.
	for x := Pip.X - 2; x <= Pip.X+2; x++ {
		for z := Pip.Z - 1; z <= Pip.Z+1; z++ {
			flat(x, z, -1, 0, world.Flagstone)
		}
	}
	prop("bench", Pip.X+2, Pip.Z+4, "north")
	// Things that are always there.
	prop("bed", -20, -1, "east")
	prop("bed", 20, -1, "west")
	prop("barrels", 25, 24, "south")
	prop("crates", -25, 23, "south")
	if b.stage == 0 {
		// Fallen stones and weeds, clear of every way and door.
		for x := -26; x < 26; x++ {
			for z := -22; z < 26; z++ {
				r, _, _, off := polar(x, z)
				if r < 30 || off < wayClear+2 || abs(x) > 23 && abs(z) < 6 || archPath(x, z, 4) {
					continue
				}
				switch roll(x, z, 13, 60) {
				case 0:
					flat(x, z, 0, 1, world.CrackedStone)
				case 1:
					flat(x, z, 0, 1, world.MossStone)
				case 2, 3:
					flat(x, z, 0, 1, world.Leaves)
				}
			}
		}
	}
	if b.stage >= 1 {
		prop("bench", 16, -1, "west")
		prop("bench", -17, -1, "east")
	}
	if b.stage >= 2 {
		prop("stall", -14, court, "east")
		prop("stall", 13, court, "west")
		for _, p := range PlazaPedestals() {
			b.pedestal(p)
		}
	}
	if b.stage >= 4 {
		for _, x := range []int{13, -14} {
			prop("brazier", x, 0, "south")
		}
		for _, x := range []int{17, -18} {
			prop("brazier", x, archFace+6, "south")
		}
		b.lookout(flat)
	}
}

// lookout lays the lookout beside the way north: steps up to a small
// platform, from where Dragon's Mountain is straight ahead.
func (b *build) lookout(flat span) {
	const x0, x1, foot, tall = 8, 13, -38, 5
	for x := x0; x <= x1; x++ {
		for z := -46; z <= foot; z++ {
			h := min(tall, foot-z+1)
			if x == x0 || x == x1 || z == -46 {
				flat(x, z, 0, h+1, world.KeepStone) // the parapet
				continue
			}
			flat(x, z, 0, h, world.KeepStonePale)
		}
	}
	for _, x := range []int{x0, x1} {
		flat(x, -46, tall+1, tall+2, world.Lantern)
	}
}
