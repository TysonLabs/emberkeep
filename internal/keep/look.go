package keep

import "github.com/TysonLabs/emberkeep/internal/world"

// The Keep's look (part K3, docs/keep.md): which of the Keep's own blocks
// each part is laid in. The plan gives the shapes; the look is worked out
// from where a block is, the same on every machine and the same either
// side of the Keep's mirror (x to -1-x).
//
// Only the faces of the stone get the shades and the ivy: inside, a wall
// is one block all through, so a chunk of the Keep stays cheap to send.

// Sizes of the look, in blocks.
const (
	buttressLeast = 8  // the closest buttresses may stand, middle to middle
	buttressWide  = 4  // a buttress's width along the wall
	buttressDeep  = 6  // how far it stands out from the wall's face
	turretLeast   = 8  // the smallest tower radius that carries turrets
	slitEvery     = 14 // a tower's window slits: one row every this high
	slitTall      = 5  // and this tall
	slitFrom      = 10 // the lowest row's bottom over the tower's base
	cragIn        = 14 // the most the Crag's cliff goes in from its radius
	cragOut       = 14 // and out, in a spur over the Chasm
	cragLip       = 6  // its top this deep goes in at most lipIn
	lipIn         = 8
	cragLayer     = 12   // its rock's layers are this high
	screeWide     = 18   // the scree at its foot reaches this far out
	screeHigh     = 14   // and rises this high against the cliff
	waterDeep     = 3    // the pools at the waterfalls' feet, this deep
	poolWide      = 9    // and this wide, from the fall
	fallBelow     = 8    // a waterfall's stream runs this far under the lip
	fallBack      = 4    // and comes out of the rock this far in from the radius
	plinth        = 4    // a face's foot, this high, is darker stone with moss
	quarterTurn   = 512  // turn's units: due east or west
	halfTurn      = 1024 // due north
	climbTurn     = 125  // the south arc where the roads climb: a smooth cliff
	climbBlend    = 40   // and the turn over which it roughens again
	finial        = 3    // the iron spike on a cone's tip
	ivyCell       = 5    // ivy grows in patches this wide
	lanternEvery  = 12   // a ramp's parapet has a lantern every this many blocks
	lanternOdds   = 24   // one block of a ledge's parapet in this many has one
)

// mx numbers column x so that it and its mirror -1-x get the same number.
func mx(x int) int {
	if x < 0 {
		return -1 - x
	}
	return x
}

// fdiv is a divided by b (b > 0), rounded down.
func fdiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// hash mixes three whole numbers and a salt into 32 bits.
func hash(a, b, c, salt int) uint32 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA77 ^ uint32(c)*0xC2B2AE3D ^ uint32(salt)*0x27D4EB2F
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}

// ivyAt is how high the ivy climbs a face from the ground at column x, z:
// in patches, thickest low down, none on most of the stone.
func ivyAt(x, z int) int {
	u, v := mx(x), z
	h := hash(fdiv(u, ivyCell), 0, fdiv(v, ivyCell), 2)
	if h%3 != 0 {
		return 0
	}
	reach := 4 + int(h>>8)%12 + int(h>>16)%8
	reach += int(hash(u, 0, v, 3)%7) - 3
	return max(reach, 0)
}

// face lays a face column of the Keep's stone from y0 up to y1: the
// stone's shades over darker courses at its foot with moss in them, and
// ivy from y0 up to ivy (relative to y0) and thinning out over it.
func face(out emit, x, z, y0, y1, ivy int) {
	start, last := y0, world.BlockID(0)
	for y := y0; y < y1; y++ {
		b := world.KeepStone
		switch up := y - y0; {
		case up < ivy:
			b = world.Ivy
		case ivy > 0 && up < ivy+6 && hash(mx(x), y, z, 4)%uint32(up-ivy+2) == 0:
			b = world.Ivy
		case up < plinth:
			b = world.KeepStoneDark // the darker courses at the foot
		}
		if y > y0 && b != last {
			out(x, z, start, y, last)
			start = y
		}
		last = b
	}
	if y1 > y0 {
		out(x, z, start, y1, last)
	}
}

// slitWay reports whether a column of a round tower, at doubled dx, dz from
// its middle, is on one of the eight ways its window slits face.
func slitWay(dx, dz int) bool {
	ax, az := abs(dx), abs(dz)
	return ax <= 1 || az <= 1 || abs(ax-az) <= 2
}

// slitRows lays the window slits of a column from y 0 to top: b in each
// row of slits.
func slitRows(out emit, x, z, top int, b world.BlockID) {
	for y := slitFrom; y+slitTall <= top-8; y += slitEvery {
		out(x, z, y, y+slitTall, b)
	}
}

// turn is the way round the Crag of the doubled point dx, dz: 0 due south
// to halfTurn due north, through quarterTurn due east or west, the same
// either side of the mirror. It is even round the circle to within about
// a quarter.
func turn(dx, dz int) int {
	ax, az := abs(dx), abs(dz)
	t := quarterTurn - quarterTurn/2*az/max(ax, 1) // nearer the x axis
	if az >= ax {
		t = quarterTurn / 2 * ax / max(az, 1)
	}
	if dz < 0 {
		return halfTurn - t
	}
	return t
}

// smooth is value noise, 0 to 1023, on a grid of cells cw by ch: the
// corners' values are eased between, so it changes gently.
func smooth(u, v, cw, ch, salt int) int {
	cu, cv := fdiv(u, cw), fdiv(v, ch)
	eu, ev := ease(u-cu*cw, cw), ease(v-cv*ch, ch)
	c := func(a, b int) int { return int(hash(a, b, 0, salt) % 1024) }
	top := c(cu, cv)*(1000-eu) + c(cu+1, cv)*eu
	bot := c(cu, cv+1)*(1000-eu) + c(cu+1, cv+1)*eu
	return (top*(1000-ev) + bot*ev) / 1000000
}

// ease is f of n eased in and out, in thousandths: 3t² - 2t³.
func ease(f, n int) int { return f * f * (3*n - 2*f) * 1000 / (n * n * n) }

// cliffAt is how far the Crag's cliff stands from its radius at turn a and
// height y (under 0): out (more) or in (less), from gentle bulges, rock
// spurs that run up the cliff, overhangs where the noise changes with
// height, and narrow cracks. On the south, where the roads climb, the
// cliff is smooth. At its lip it goes in only a little.
func cliffAt(a, y int) int {
	off := (smooth(a, y, 72, 30, 21) - 512) * 14 / 512
	if spur := smooth(a, 0, 34, 1, 23); spur > 600 {
		off += (spur - 600) * cragOut / 300
	}
	if hash(fdiv(a, 5), 0, 0, 24)%13 == 0 && smooth(a, y, 5, 36, 25) > 480 {
		off -= 9
	}
	if y >= -cragLip {
		off = max(off, -lipIn)
	}
	if a < climbTurn+climbBlend {
		off = off * min(max(a-climbTurn, 0), climbBlend) / climbBlend
	}
	return min(max(off, -cragIn), cragOut)
}

// crag is the mountain the Keep stands on, with its top at y 0, grass on
// it, and the land over that height cleared away. Its cliff stands out
// and in with the way round and the height (cliffAt); the tops of its
// ledges are grassed; its rock is in two shades in waving layers, with
// seams of ember ore that glow at night. Its lip is ragged with rocks and
// a few trees. At its foot scree lies on the Chasm's floor, and three
// waterfalls pour from clefts near its top into pools.
func (p *Plan) crag(out emit) {
	r := p.Crag.Radius
	bottom := min(-p.Crag.Height, -1)
	// With no Chasm the Crag stands in the land: its cliff only goes in.
	outer, most := r, 0
	if p.Chasm != nil {
		bottom = min(bottom, p.Chasm.Floor)
		outer, most = min(r+cragOut+screeWide, p.Chasm.Outer-1), cragOut
	}
	inner := max(r-cragIn, 0)
	tall := -bottom
	// pool reports whether column x, z is in the pool at a waterfall's
	// foot (see waterfalls): the fall's column is lip out, due north, east
	// or west.
	lip := r + cragOut + 2
	near := func(x, z, wide int) bool {
		if p.Chasm == nil {
			return false
		}
		dx, dz := 2*x+1, 2*z+1
		for _, c := range [][2]int{{0, -2*lip - 1}, {2*lip + 1, 0}, {-2*lip - 1, 0}} {
			if within(dx-c[0], dz-c[1], 2*wide) {
				return true
			}
		}
		return false
	}
	pool := func(x, z int) bool { return near(x, z, poolWide) }
	// The pool's rim: rock round it as deep as the water, so the pool
	// holds its water.
	rim := func(x, z int) bool { return near(x, z, poolWide+2) && !pool(x, z) }
	// The cliff's radius for each way round and height, worked out once.
	rad := make([]int, (halfTurn+1)*tall)
	for a := 0; a <= halfTurn; a++ {
		for y := bottom; y < 0; y++ {
			rad[a*tall+y-bottom] = r + min(cliffAt(a, y), most)
		}
	}
	type tree struct{ x, z, h int }
	var trees []tree
	for x := -outer; x < outer; x++ {
		for z := -outer; z < outer; z++ {
			dx, dz := 2*x+1, 2*z+1
			if !within(dx, dz, 2*outer) {
				continue
			}
			inside := within(dx, dz, 2*r)
			if inner > 0 && within(dx, dz, 2*inner) {
				out(x, z, deep, -1, world.CragRock)
				out(x, z, -1, 0, world.Grass)
				out(x, z, 0, sky, world.Air)
				continue
			}
			a := turn(dx, dz)
			at := func(y int) int { return rad[a*tall+y-bottom] }
			if inside {
				out(x, z, deep, bottom, world.CragRock)
			}
			// The scree: a slope of rubble against the cliff's foot.
			dist := int(isqrt(int64(dx*dx+dz*dz))) / 2
			scree := 0
			if w := dist - at(bottom); w >= 0 && w < screeWide {
				scree = screeHigh*(screeWide-w)/screeWide + int(hash(fdiv(mx(x), 3), 0, fdiv(z, 3), 26)%4) - 1
			}
			wave := smooth(a, 0, 48, 1, 27) * 10 / 1024
			start, last := bottom, world.BlockID(255)
			put := func(y int, b world.BlockID) {
				if y > bottom && b != last {
					out(x, z, start, y, last)
					start = y
				}
				last = b
			}
			// ledge says whether y is the top of a ledge in this column.
			ledge := func(y int) bool {
				return y+1 < 0 && y > bottom+screeHigh && within(dx, dz, 2*at(y)) && within(dx, dz, 2*at(y-1)) && !within(dx, dz, 2*at(y+1))
			}
			for y := bottom; y < 0; y++ {
				b := world.Air
				switch rd := at(y); {
				case within(dx, dz, 2*rd):
					b = world.CragRock
					layer := fdiv(y+wave, cragLayer)
					switch {
					case y == -1 && (dist > r-lipIn && smooth(a, 0, 10, 1, 30) > 480 || !within(dx, dz, 2*at(-2))):
						b = world.CragRock // bare rock along the lip, and over an overhang
					case y == -1:
						b = world.Grass
					case ledge(y):
						b = world.Grass // the top of a ledge
					case within(dx, dz, 2*(rd-2)):
					case y+2 < 0 && !ledge(y+1) && hash(layer, fdiv(a, 40), 0, 28)%6 == 0 && fdiv(y+wave, 1)-layer*cragLayer < 2:
						// A seam, never right under grass: the Crag's grass
						// stands on the Crag's rock (wildlife leaves it be).
						b = world.EmberOre
					}
				case y < bottom+waterDeep && pool(x, z):
					b = world.Water // the pool is clear of scree
				case y < bottom+waterDeep && rim(x, z):
					b = world.CragRock
				case y < bottom+scree && !pool(x, z):
					b = world.CragRock
					if hash(fdiv(mx(x), 4), 0, fdiv(z, 4), 29)%3 == 0 {
						b = world.CragRockDark
					}
				}
				put(y, b)
			}
			put(0, 254)
			if inside || within(dx, dz, 2*at(-1)) {
				out(x, z, 0, sky, world.Air)
			}
			// The lip: rocks stand on it, and now and then a tree.
			if within(dx, dz, 2*at(-1)) && a >= climbTurn+climbBlend {
				if dist > r-6 {
					if o := smooth(a, 0, 10, 1, 30); o > 560 {
						out(x, z, -1, (o-560)/30, world.CragRock)
					}
				}
				if dist > r-lipIn-6 && dist < r-lipIn && hash(mx(x), 0, z, 31)%150 == 0 {
					trees = append(trees, tree{x, z, 9 + int(hash(mx(x), 1, z, 31)%5)})
				}
			}
		}
	}
	for _, t := range trees {
		for ox := -4; ox <= 4; ox++ {
			for oz := -4; oz <= 4; oz++ {
				// A ball of leaves round the trunk's top, even either side
				// of the mirror: the trunk is column x, so its mirror is
				// -1-x and the offsets mirror with it.
				d2 := (2*ox)*(2*ox) + (2*oz)*(2*oz)
				if d2 > 64 {
					continue
				}
				h := 4 - d2/20
				out(t.x+ox, t.z+oz, t.h-h, t.h+h, world.Leaves)
			}
		}
	}
	// The trunks after all the leaves, so where two trees meet the result
	// does not hang on which was found first.
	for _, t := range trees {
		out(t.x, t.z, 0, t.h, world.Log)
	}
	p.waterfalls(out, bottom)
}

// waterfalls lays three waterfalls: one due north, and one each due east
// and west. Each is a stream 4 wide in a cleft cut into the Crag's lip,
// on a shelf of rock that runs out past the cliff's furthest spur, and
// falls from its end to the water on the Chasm's floor.
func (p *Plan) waterfalls(out emit, bottom int) {
	r := p.Crag.Radius
	lip := r + cragOut + 2 // the column the water falls down
	if p.Chasm == nil || lip >= p.Chasm.Outer {
		return
	}
	from := r - fallBack // where the stream comes out of the rock
	shelf := -fallBelow
	type box struct{ x0, x1, z0, z1 int } // columns x0 to x1, z0 to z1, not included
	for _, f := range []struct{ stream, fall, brim box }{
		{box{-2, 2, -lip, -from}, box{-2, 2, -lip - 1, -lip}, box{-3, 3, -lip - 2, -lip - 1}}, // north, x -2 to 1
		{box{from, lip, -2, 2}, box{lip, lip + 1, -2, 2}, box{lip + 1, lip + 2, -3, 3}},       // east, z -2 to 1
		{box{-lip, -from, -2, 2}, box{-lip - 1, -lip, -2, 2}, box{-lip - 2, -lip - 1, -3, 3}}, // west, the east's mirror
	} {
		// The stream's bed and its banks, a block wider each side, where it
		// runs out past the cliff's face: the water stays in its bed.
		for x := f.stream.x0 - 1; x < f.stream.x1+1; x++ {
			for z := f.stream.z0 - 1; z < f.stream.z1+1; z++ {
				out(x, z, shelf-2, shelf+1, world.CragRock)
			}
		}
		for x := f.stream.x0; x < f.stream.x1; x++ {
			for z := f.stream.z0; z < f.stream.z1; z++ {
				out(x, z, shelf-2, shelf, world.CragRock)
				out(x, z, shelf, shelf+1, world.Water)
				out(x, z, shelf+1, 0, world.Air)
			}
		}
		// The fall: water at the stream's level over the edge, falling
		// water under it (water falls only with water over it), and a brim
		// of rock round the edge so the stream's end holds.
		for x := f.brim.x0; x < f.brim.x1; x++ {
			for z := f.brim.z0; z < f.brim.z1; z++ {
				out(x, z, shelf-1, shelf+1, world.CragRock)
			}
		}
		for x := f.fall.x0; x < f.fall.x1; x++ {
			for z := f.fall.z0; z < f.fall.z1; z++ {
				out(x, z, bottom+waterDeep, shelf, world.Falling)
				out(x, z, shelf, shelf+1, world.Water)
			}
		}
	}
}
