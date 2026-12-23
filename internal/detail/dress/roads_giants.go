package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the giants built: the Causeway, the climb and the sky bridges. The
// Keep is the same either side of its mirror line, and so is this: every
// pattern is counted from the line.

// roadsMirror gives how far a small cube is from the plan's mirror line:
// the same for a cube and its mirror image.
func roadsMirror(px, x int) int {
	if v := px*detail.Cubes + x; v >= 0 {
		return v
	} else {
		return -1 - v
	}
}

// roadsSlab gives a giants' slab its colour.
func roadsSlab(a, b, course int, m detail.Material) detail.Material {
	if detail.Hash(a, course, b, roadsSaltSlab)&7 != 0 {
		return m
	}
	switch m {
	case roadsGiantPale:
		return roadsGiant
	}
	return roadsGiantDark
}

// roadsCarvedAt gives the lane whose sign is on a parapet of the Causeway
// at plan z, on the east side or the west one, or 0. From the foot up they
// go round the ring as the lanes do, nine to a side.
func roadsCarvedAt(pz int, east bool) int {
	if pz > 314 || pz < 266 || (314-pz)%6 != 0 {
		return 0
	}
	k := (314 - pz) / 6
	switch {
	case !east:
		return 2 + k
	case k == 0:
		return 1
	}
	return 19 - k
}

// roadsDressCauseway dresses the Causeway's deck and the insides of its
// parapets, with the signs of the eighteen lands.
func roadsDressCauseway(c *detail.Context, out *detail.Block, px, pz int) {
	g := &out.Grid
	if c.Block == world.Flagstone {
		// A step of the deck is a course of slabs, four blocks wide, whose
		// joints move over by half a slab from step to step.
		odd := fmod(c.Y, 2) == 1
		g.Fill(roadsGiantDark)
		half := 16
		if odd {
			half = 0
		}
		for x := 0; x < detail.Cubes; x++ {
			m := roadsMirror(px, x)
			slab := fdiv(m+half, 32)
			tone := roadsGiant
			switch {
			case slab == 0:
				tone = roadsGiantPale
			case px == -5 || px == 4:
				tone = roadsGiantDark
			}
			tone = roadsSlab(slab, 0, c.Y, tone)
			seam := fmod(m+half, 32) == 0 && m != 0 || m == 0 && odd
			g.Box([3]int{x, 6, 0}, [3]int{x + 1, 7, 8}, roadsGiantSeam)
			if seam {
				g.Box([3]int{x, 7, 0}, [3]int{x + 1, 8, 8}, detail.Empty)
			} else {
				g.Box([3]int{x, 7, 0}, [3]int{x + 1, 8, 8}, tone)
			}
			if front := c.Open(0, 0, 1); front && !seam && detail.Hash(slab, c.Y, 0, roadsSaltCrack)%5 == 0 {
				g.Set(x, 7, 1+fmod(m/5+slab, 4), roadsGiantSeam)
			}
		}
		for _, side := range walls {
			if open(c, side) {
				roadsNosing(g, side, px >= -2 && px < 2)
			}
		}
		// An ember let into the middle seam, every second step: a dotted
		// line to the gate by night.
		if odd && (px == -1 || px == 0) && c.Open(0, 0, 1) {
			x := 0
			if px == -1 {
				x = detail.Cubes - 2
			}
			g.Box([3]int{x, 7, 3}, [3]int{x + 2, 8, 6}, roadsEmber)
		}
		return
	}
	in, east := 0, px > 0
	if east {
		in = 1
	}
	dx := detail.Sides[in].Normal[0]
	g.Fill(roadsWall)
	top := c.At(0, 1, 0) != world.KeepStone
	foot := !c.Open(dx, -1, 0)
	sign := roadsCarvedAt(pz, east)
	if top && c.At(0, 1, 0) == world.Lantern {
		// The lantern stands on a stone of its own.
		g.Fill(roadsKerb)
		for b := 1; b < 7; b++ {
			x, y, z := face(in, 3, b, 0)
			g.Set(x, y, z, detail.Iron)
			x, y, z = face(in, 4, b, 0)
			g.Set(x, y, z, detail.Iron)
		}
		return
	}
	upright := (317-pz)%6 == 0
	for a := 0; a < detail.Cubes; a++ {
		for b := 0; b < detail.Cubes; b++ {
			x, y, z := face(in, a, b, 0)
			switch {
			case foot && b < 3:
				g.Set(x, y, z, roadsGiantDark)
			case top && b == 4:
				g.Set(x, y, z, detail.Empty) // the shadow under the coping
			case top && b >= 3:
			case upright:
				g.Set(x, y, z, roadsWallLight)
			case sign > 0 && !top && !foot:
				g.Set(x, y, z, roadsPlate)
			default:
				g.Set(x, y, z, detail.Empty)
			}
		}
	}
	if top {
		roadsCoping(g, 2, pz)
		if pz == 317 {
			out.Place("road_newel", 8, detail.Voxels, 8, 0, false)
		}
		return
	}
	if sign > 0 && !foot {
		t := 8
		if in == 0 {
			t = 7 // turned that way its anchor is a voxel off the middle
		}
		stand(out, in, roadsSign(sign, false), t, 8, 0, 0)
	}
}

// roadsCoping lays a coping of pale stone on the top of a parapet, three
// small cubes thick. at is its block's place along the wall; it has a
// joint each two blocks, at the end of the block that is nearer to 0.
func roadsCoping(g *detail.Grid, ax, at int) {
	g.Box([3]int{0, 5, 0}, [3]int{8, 8, 8}, roadsKerb)
	lo, hi := [3]int{0, 5, 0}, [3]int{8, 8, 8}
	if at >= 0 {
		hi[ax] = 1
	} else {
		at, lo[ax] = -1-at, 7
	}
	if at%2 == 0 && at > 0 {
		g.Box(lo, hi, roadsGiantDark)
	}
}

// roadsDressClimb dresses a ledge of the climb: slabs four blocks wide in
// the steps' own courses, a mossy gutter under the cliff, and a coping on
// the parapet.
func roadsDressClimb(c *detail.Context, g *detail.Grid, px, pz int, flat bool) {
	if c.Block == world.KeepStone {
		roadsParapetTop(c, g, px)
		return
	}
	g.Fill(roadsGiantDark)
	z0 := pz * detail.Cubes
	shift := 0
	if fmod(c.Y, 2) == 1 {
		shift = 16
	}
	for z := 0; z < detail.Cubes; z++ {
		row := fdiv(z0+z+shift, 32)
		for x := 0; x < detail.Cubes; x++ {
			m := roadsMirror(px, x)
			col := 0
			if flat {
				col = fdiv(m+16*fmod(row, 2), 32)
			}
			tone := roadsGiant
			if detail.Hash(row, col, c.Y, roadsSaltSlab+77)&3 == 0 {
				tone = roadsGiantPale
			}
			tone = roadsSlab(row, col, c.Y, tone)
			if fmod(z0+z+shift, 32) == 0 || flat && fmod(m+16*fmod(row, 2), 32) == 0 {
				tone = roadsGiantSeam
			}
			g.Set(x, 7, z, tone)
		}
	}
	for _, side := range walls {
		n := &detail.Sides[side].Normal
		if open(c, side) {
			roadsNosing(g, side, false)
			continue
		}
		if b := c.At(n[0], 1, n[2]); b != world.CragRock && b != world.Stone {
			continue
		}
		// The gutter under the cliff.
		mossy := detail.Hash(roadsMirror(px, 0)/8, c.Y, pz, roadsSaltKind)&3 == 0
		for a := 0; a < detail.Cubes; a++ {
			for d := 0; d < 2; d++ {
				x, _, z := face(side, a, 0, d)
				g.Set(x, 7, z, detail.Empty)
				g.Set(x, 6, z, roadsGiantSeam)
				if mossy {
					g.Set(x, 6, z, roadsMoss)
				}
			}
		}
	}
}

// roadsParapetTop is the top block of a parapet of the climb or a bridge:
// a coping, and a line of shadow under it on each side that can be seen.
func roadsParapetTop(c *detail.Context, g *detail.Grid, px int) {
	g.Fill(roadsWall)
	roadsCoping(g, 0, px)
	if c.At(0, 1, 0) == world.Lantern {
		g.Box([3]int{0, 5, 0}, [3]int{8, 8, 8}, roadsKerb)
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		// Not at a corner: two blocks of a slanting parapet meet there edge
		// to edge, and one would see through between them.
		var next [3]int
		next[along(side)] = 1
		for a := 0; a < detail.Cubes; a++ {
			if a == 0 && c.Open(-next[0], 0, -next[2]) || a == detail.Cubes-1 && c.Open(next[0], 0, next[2]) {
				continue
			}
			x, y, z := face(side, a, 4, 0)
			g.Set(x, y, z, detail.Empty)
		}
	}
}

// roadsDressSky dresses a sky bridge: small clean slabs, flush, and the
// parapet's coping. The wind keeps them bare.
func roadsDressSky(c *detail.Context, g *detail.Grid, px, pz int) {
	if c.Block == world.KeepStone {
		roadsParapetTop(c, g, px)
		return
	}
	g.Fill(roadsGiantDark)
	for z := 0; z < detail.Cubes; z++ {
		row := fdiv(pz*detail.Cubes+z, 16)
		for x := 0; x < detail.Cubes; x++ {
			m := roadsMirror(px, x) + 12*fmod(row, 2)
			col := fdiv(m, 24)
			tone := roadsGiant
			if detail.Hash(row, col, 0, roadsSaltSlab+5)%3 == 0 {
				tone = roadsGiantPale
			}
			if fmod(m, 24) == 0 || fmod(pz*detail.Cubes+z, 16) == 0 {
				tone = roadsGiantSeam
			}
			g.Set(x, 7, z, tone)
		}
	}
	for _, side := range walls {
		if open(c, side) {
			roadsNosing(g, side, false)
		}
	}
}

// roadsMarkSky ties ribbons along the insides of a sky bridge's parapets,
// one block in eight: everybody who dares to cross ties one.
func roadsMarkSky(r *roads, plan *keep.Plan) {
	m := &r.ramp
	if m.Parapet == 0 {
		return
	}
	vx, vz := float64(m.To[0]-m.From[0]), float64(m.To[2]-m.From[2])
	length := math.Hypot(vx, vz)
	vx, vz = vx/length, vz/length
	for s, k := 5.0, 0; s < length-4; s, k = s+8, k+1 {
		for _, side := range [2]float64{-1, 1} {
			// The edge block whose inner side looks at the deck.
			face := roadsFacing(vz*side, -vx*side)
			for d := float64(m.Width)/2 + 0.5; d > 0; d -= 0.25 {
				px, pz := int(math.Floor(float64(m.From[0])+vx*s-vz*side*d)), int(math.Floor(float64(m.From[2])+vz*s+vx*side*d))
				in, edge := roadsBridgeAt(m, px, pz)
				if !in || !edge || roadsInTower(plan, px, pz) {
					continue
				}
				n := [4][2]int{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}[face]
				if _, e := roadsBridgeAt(m, px+n[0], pz+n[1]); e {
					continue
				}
				piece := []string{"road_ribbons_a", "road_ribbons_b", "road_ribbons_c"}[k%3]
				r.marks[[2]int{px, pz}] = roadsMark{on: world.KeepStone, turn: face, draw: func(s *roadsSpot) { roadsHang(s, piece, -10) }}
				break
			}
		}
	}
}

// roadsInTower reports whether a column is of a tower, or right before
// its doorway.
func roadsInTower(plan *keep.Plan, px, pz int) bool {
	for _, t := range plan.Towers {
		if x, z := px-t.At[0], pz-t.At[1]; x*x+z*z <= (t.Radius+3)*(t.Radius+3) {
			return true
		}
	}
	return false
}

// roadsHang places a flat piece against the inner side of a parapet, its
// anchor y voxels over the parapet's top, if that side is open all the way
// down to the block below.
func roadsHang(s *roadsSpot, piece string, y int) bool {
	n := [4][2]int{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}[s.turn&3]
	if !s.c.Open(n[0], 0, n[1]) || !s.c.Open(n[0], -1, n[1]) {
		return false
	}
	z := 8
	if s.turn&3 == 1 || s.turn&3 == 2 {
		z = 9 // the spot's middle is a voxel off the block's
	}
	s.put(piece, 0, y, z, 0, false)
	return true
}

// roadsMarkClimb says what is along a ledge of the climb: the eighteen
// signs again, cut in the parapet's stone, nine on each side of the way
// up; and at each turn a bench to rest on, with a plate that says how many
// turns are left.
func roadsMarkClimb(r *roads) {
	l := &r.ledge
	if l.Parapet == 0 {
		return
	}
	inner := func(px, pz int) bool { // a column of the parapet whose north side looks at the road
		if _, in := roadsFloorAt(l, 2*px+1, 2*pz+1); !in || roadsWithin(2*px+1, 2*pz+1, 2*(l.Outer-2)) {
			return false
		}
		_, in := roadsFloorAt(l, 2*px+1, 2*pz-1)
		return in && roadsWithin(2*px+1, 2*pz-1, 2*(l.Outer-2))
	}
	columnAt := func(px int) (int, bool) {
		for pz := l.Outer; pz > 0; pz-- {
			if inner(px, pz) {
				return pz, true
			}
		}
		return 0, false
	}
	x0, x1 := min(l.From[0], l.To[0]), max(l.From[0], l.To[0])
	left, rest := 0, 0
	switch l.Name {
	case "east turn 1", "west turn 1":
		left, rest = 2, 96
	case "upper turn":
		left, rest = 1, 6
	}
	if left > 0 {
		for _, e := range [2]int{-1, 1} {
			at := rest
			if e < 0 {
				at = -1 - rest
			}
			if at < x0-2 || at > x1+2 {
				continue
			}
			pz, ok := columnAt(at)
			if !ok {
				continue
			}
			r.marks[[2]int{at, pz}] = roadsMark{on: world.KeepStone, turn: 2, draw: func(s *roadsSpot) {
				if !roadsHang(s, "road_tally", -12) {
					return
				}
				for k := 0; k < left; k++ {
					s.put("road_emberdot", -4+4*k, -12, 10, 0, false)
				}
			}}
			r.marks[[2]int{at, pz - 1}] = roadsMark{on: world.Flagstone, turn: 2, draw: func(s *roadsSpot) {
				s.dz = -7
				s.stand(roadsBench)
			}}
			for k, p := range [2]roadsProp{roadsTrough, roadsBarrel} {
				bx := at + e*(3-6*k)
				if bz, ok := columnAt(bx); ok {
					r.marks[[2]int{bx, bz - 1}] = roadsMark{on: world.Flagstone, turn: 2, draw: func(s *roadsSpot) { s.stand(p) }}
				}
			}
		}
		return
	}
	// Climb 1 has the first five signs of its side, climb 2 the other four.
	first, count := 0, 0
	switch l.Name {
	case "east climb 1", "west climb 1":
		first, count = 0, 5
	case "east climb 2", "west climb 2":
		first, count = 5, 4
	}
	for k := 0; k < count; k++ {
		at := l.From[0] + (l.To[0]-l.From[0])*(2*k+1)/(2*count)
		n := roadsCarvedAt(314-6*(first+k), at >= 0)
		if pz, ok := columnAt(at); ok {
			r.marks[[2]int{at, pz}] = roadsMark{on: world.KeepStone, turn: 2, draw: func(s *roadsSpot) {
				s.dx = 1 // turned to the north its anchor is a voxel off the middle
				roadsHang(s, roadsSign(n, true), -24)
			}}
		}
	}
}
