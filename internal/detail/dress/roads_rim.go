package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// roadsRose is the Ember Rose, laid in the paving where the lane from the
// south, the Rim Road and the Causeway meet: a flame that points north, at
// the Keep. A letter is 2 x 2 small cubes; the first row is the north one.
// d dark stone, k pale stone, r red, g gold; o and e glow.
var roadsRose = [24]string{
	"........dddddddd........",
	"......dddkkkkkkddd......",
	".....ddkkkkokkkkkdd.....",
	"...ddkkokkkkrkkkokkdd...",
	"...dkkkkkkkkrrkkkkkkd...",
	"..dkkkkkkkkrrrkkkkkkkd..",
	".ddkkkkkkkkrrrkkkkkkkdd.",
	".dkokkkkkkrrrrkkkkkkokd.",
	"ddkkkkkrkkrrgrrkkkkkkkdd",
	"dkkkkkkrkrrggrrkrkkkkkkd",
	"dkkkkkkrrrrgggrrrkkkkkkd",
	"dkkkkkkrrrggggrrrkkkkkkd",
	"dkokkkkrrggggggrrkkkkokd",
	"dkkkkkrrrggeeggrrkkkkkkd",
	"dkkkkkrrgggeegggrrkkkkkd",
	"ddkkkkrrggeeeeggrrkkkkdd",
	".dkokkrrggeeeeggrrkkokd.",
	".ddkkkkrrgeeeegrrkkkkdd.",
	"..dkkkkrrggeeggrrkkkkd..",
	"...dkkkkrrggggrrkkkkd...",
	"...ddkkokkrrrrkkokkdd...",
	".....ddkkkkokkkkkdd.....",
	"......dddkkkkkkddd......",
	"........dddddddd........",
}

// The Rose's north-west column, in the plan.
const roadsRoseX, roadsRoseZ = -3, 319

// The hopscotch's west column, and its two rows.
const roadsHopX, roadsHopZ = 14, 320

// roadsHop is the hopscotch's places: where each is, in small cubes east
// and south of its first corner, and its number.
var roadsHop = []struct{ x, z, n int }{
	{0, 4, 1}, {8, 4, 2}, {16, 0, 3}, {16, 8, 4}, {24, 4, 5}, {32, 0, 6}, {32, 8, 7}, {40, 4, 8},
}

// roadsDigits are the numbers 1 to 8, three small cubes by five.
var roadsDigits = [9]string{
	1: ".#.##..#..#.###",
	2: "##...#.#.#..###",
	3: "##...#.#...###.",
	4: "#.##.####..#..#",
	5: "####..##...###.",
	6: ".###..####.####",
	7: "###..#.#..#..#.",
	8: "####.#####.####",
}

// roadsSun is the wobbly sun somebody drew beside the last place.
var roadsSun = [9]string{
	"....#....",
	".#..#..#.",
	"..#...#..",
	"...###...",
	"##.###.#.",
	"...###..#",
	"..#...#..",
	".#..#..#.",
	"....#....",
}

// roadsChalked reports whether the small cube at (x, z) of the
// hopscotch's ground is chalk. A child hops east, so the numbers stand
// with their heads to the east.
func roadsChalked(x, z int) bool {
	if x >= 51 && x < 60 && z >= 4 && z < 13 {
		return roadsSun[z-4][x-51] == '#'
	}
	for _, p := range roadsHop {
		u, v := x-p.x, z-p.z
		if u < 0 || u > 8 || v < 0 || v > 8 {
			continue
		}
		if u == 0 || u == 8 || v == 0 || v == 8 {
			return true
		}
		col, row := v-3, 6-u // the number's right is south, its head east
		if col >= 0 && col < 3 && row >= 0 && row < 5 && roadsDigits[p.n][row*3+col] == '#' {
			return true
		}
	}
	return false
}

// roadsWalkEast reports whether the Rim Road's walk at a column is mostly
// east and west: within 42 degrees of due south and due north. No lane and
// no ring stone is near where it changes.
func roadsWalkEast(px, pz int) bool {
	return 1000*iabs(2*px+1) < 900*iabs(2*pz+1)
}

func roadsRadius(px, pz float64) float64 { return math.Hypot(px, pz) }

// dressRim dresses a block of the Rim Road, its decks, or the threshold.
func (w *roadsWay) dressRim(c *detail.Context, g *detail.Grid, px, pz int, out *detail.Block) {
	switch {
	case roadsThreshold(px, pz):
		roadsDressThreshold(c, g, px)
		return
	case c.Block == world.Planks:
		roadsDressDeck(c, g, out, roadsWalkEast(px, pz), func(dx, dz int) bool { return roadsOnRim(px+dx, pz+dz) || w.isLane(c, px, pz, dx, dz) })
		return
	}
	east := roadsWalkEast(px, pz)
	g.Fill(roadsSett)
	hop := px >= roadsHopX && px < roadsHopX+8 && (pz == roadsHopZ || pz == roadsHopZ+1)
	rose := px >= roadsRoseX && px < roadsRoseX+6 && pz >= roadsRoseZ && pz < roadsRoseZ+6
	mend := iabs(px-w.mender[0]) <= 1 && roadsRadius(float64(px)+0.5, float64(pz)+0.5) > 321.5 && iabs(pz-w.mender[1]) <= 4 && px > 0
	// A course is one block of the walk: seven small cubes of stone and one
	// of joint. Its setts lie across the walk.
	course, over := px, pz*detail.Cubes
	if !east {
		course, over = pz, px*detail.Cubes
	}
	h := detail.Hash(course, 0, roadsBit(east), roadsSaltCourse)
	long, shift := 10+int(h%4), int(h>>8%14)
	for v := 0; v < detail.Cubes; v++ { // across the walk
		at := over + v + shift
		id := fdiv(at, long)
		mid := (float64(id*long-shift) + float64(long)/2) / detail.Cubes
		tone, kind := w.settTone(course, id, mid, east), 0
		if mend {
			kind = int(detail.Hash(course, id, 7, roadsSaltMender) % 5)
			if kind == 2 {
				tone = roadsKerb // a new one, laid today
			}
		}
		for u := 0; u < detail.Cubes; u++ {
			x, z := u, v
			if !east {
				x, z = v, u
			}
			m := tone
			switch {
			case u == 0 && !hop && !rose:
				m = detail.Empty
				g.Set(x, 6, z, roadsBed)
			case u == 0 || fmod(at, long) == 0:
				m = roadsBed
			case mend && kind < 2:
				m = detail.Empty // lifted, and its bed raked
				g.Set(x, 6, z, roadsBed)
			}
			g.Set(x, 7, z, m)
		}
	}
	if hop {
		for x := 0; x < detail.Cubes; x++ {
			for z := 0; z < detail.Cubes; z++ {
				if roadsChalked((px-roadsHopX)*detail.Cubes+x, (pz-roadsHopZ)*detail.Cubes+z) {
					g.Set(x, 7, z, roadsChalk)
				}
			}
		}
	}
	if rose {
		for x := 0; x < detail.Cubes; x++ {
			for z := 0; z < detail.Cubes; z++ {
				m := detail.Empty
				switch roadsRose[((pz-roadsRoseZ)*detail.Cubes+z)/2][((px-roadsRoseX)*detail.Cubes+x)/2] {
				case 'd':
					m = roadsGiantDark
				case 'k':
					m = roadsKerb
				case 'r':
					m = roadsFlameRed
				case 'g':
					m = roadsFlameGold
				case 'o':
					m = roadsEmber
				case 'e':
					m = roadsEmberCore
				default:
					continue
				}
				g.Set(x, 7, z, m)
			}
		}
	}
	r := roadsRadius(float64(px)+0.5, float64(pz)+0.5)
	track := math.Abs(r-321) < 0.6 || math.Abs(r-323) < 0.6
	lake := pz < 0 && iabs(px) < -pz*577/1000
	for _, side := range walls {
		n := &detail.Sides[side].Normal
		dx, dz := n[0], n[2]
		switch {
		case roadsOnRim(px+dx, pz+dz):
			if c.Open(dx, 0, dz) {
				roadsStep(c, g, side, track)
			}
		case roadsThreshold(px+dx, pz+dz):
			if c.Open(dx, 0, dz) {
				roadsStep(c, g, side, false)
			}
		case w.isLane(c, px, pz, dx, dz):
			// The setts end raggedly in the lane's earth.
			for a := 0; a < detail.Cubes; a++ {
				run := int(c.Hash(roadsSaltRagged+uint32(a/2)*16+uint32(side)) % 4)
				for d := 0; d < run; d++ {
					x, _, z := face(side, a, 0, d)
					g.Set(x, 7, z, roadsEarth)
				}
			}
		default:
			roadsKerbSide(c, g, side, lake)
		}
	}
	// The kerb runs round the corners of the ring's stair.
	for _, d := range [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		if roadsOnRim(px+d[0], pz) && roadsOnRim(px, pz+d[1]) && !roadsOnRim(px+d[0], pz+d[1]) && !w.isLane(c, px, pz, d[0], d[1]) && !rose {
			x, z := 3+3*d[0], 3+3*d[1]
			g.Box([3]int{x, 7, z}, [3]int{x + 2, 8, z + 2}, roadsKerb)
		}
	}
}

func roadsBit(b bool) int {
	if b {
		return 1
	}
	return 0
}

// settTone is the colour of one stone of the Rim Road, by where its middle
// lies: people walk in two tracks, and have worn them pale.
func (w *roadsWay) settTone(course, id int, mid float64, east bool) detail.Material {
	r := math.Hypot(float64(course)+0.5, mid)
	h := detail.Hash(course, id, roadsBit(east), roadsSaltTone)
	if h>>16&15 == 0 {
		return roadsSettWarm
	}
	pale, dark := uint32(1), uint32(3)
	if math.Abs(r-321) < 0.75 || math.Abs(r-323) < 0.75 {
		pale, dark = 5, 0
	}
	switch k := h & 7; {
	case k < pale:
		return roadsSettLight
	case k < pale+dark:
		return roadsSettDark
	}
	return roadsSett
}

// isLane reports whether the column (dx, dz) from a block of the ring at
// (px, pz) is a lane that somebody has: the geometry says where, and its
// earth or its boards that it is there.
func (w *roadsWay) isLane(c *detail.Context, px, pz, dx, dz int) bool {
	x, z := px+dx, pz+dz
	if roadsRim2(x, z) <= 650*650 {
		return false
	}
	near := false
	for i := range w.lines {
		if l := &w.lines[i]; l.n > 0 {
			if _, d, _ := l.from(float64(x)+0.5, float64(z)+0.5); d <= roadsHalf {
				near = true
				break
			}
		}
	}
	if !near {
		return false
	}
	for dy := -1; dy <= 1; dy++ {
		if b := c.At(dx, dy, dz); (b == world.Dirt || b == world.Planks) && (dy == 1 || c.Open(dx, dy+1, dz)) {
			return true
		}
	}
	return false
}

// roadsStep dresses the side of a block that is a step down along the
// walk: a pale nosing that is seen from above as well, over two courses of
// dark stone. worn takes its edge off, where feet have.
func roadsStep(c *detail.Context, g *detail.Grid, side int, worn bool) {
	joint := 2 + int(c.Hash(roadsSaltKerb+1+uint32(side))%4)
	for a := 0; a < detail.Cubes; a++ {
		for b := 0; b < detail.Cubes; b++ {
			m := roadsSettDark
			switch {
			case b >= 6:
				m = roadsKerb
			case a == joint || b == 3:
				m = roadsBed
			}
			for d := 0; d < 2; d++ {
				if b >= 6 || d == 0 {
					x, y, z := face(side, a, b, d)
					g.Set(x, y, z, m)
				}
			}
		}
		if worn {
			x, y, z := face(side, a, 7, 0)
			g.Set(x, y, z, detail.Empty)
		}
	}
}

// roadsKerbSide lays the kerb along the side of a block where the road
// ends, and under it, where the ground is lower, the road's bed.
func roadsKerbSide(c *detail.Context, g *detail.Grid, side int, lake bool) {
	ax := along(side)
	at := [3]int{c.X, c.Y, c.Z}[ax] * detail.Cubes
	n := &detail.Sides[side].Normal
	line := [3]int{c.X, 0, c.Z}[2-ax]
	stone := roadsKerb
	h := detail.Hash(fdiv(at, 16), line, ax, roadsSaltKerb) % 6
	if h == 0 || lake && h == 1 {
		stone = roadsMoss
	}
	low := c.Open(n[0], 0, n[2])
	for a := 0; a < detail.Cubes; a++ {
		m := stone
		if fmod(at+a, 16) == 0 && !low {
			m = roadsBed
		}
		for d := 0; d < 2; d++ {
			x, _, z := face(side, a, 0, d)
			g.Set(x, 7, z, m)
		}
		if low {
			for b := 0; b < 7; b++ {
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, roadsSettDark)
			}
		}
	}
}

// roadsDressThreshold lays the row the land leaves as grass, between the
// Rim Road and the Causeway, as one long step of the giants'.
func roadsDressThreshold(c *detail.Context, g *detail.Grid, px int) {
	g.Fill(roadsGiantDark)
	g.Box([3]int{0, 7, 0}, [3]int{8, 8, 8}, roadsGiantPale)
	for _, side := range walls {
		if open(c, side) {
			roadsNosing(g, side, false)
		}
	}
	switch px {
	case -2, 2:
		g.Box([3]int{0, 7, 0}, [3]int{1, 8, 8}, roadsGiantSeam)
	}
}

// roadsNosing is the edge of a giants' step: a pale strip over dark stone.
func roadsNosing(g *detail.Grid, side int, worn bool) {
	for a := 0; a < detail.Cubes; a++ {
		for b := 0; b < detail.Cubes; b++ {
			for d := 0; d < 2; d++ {
				x, y, z := face(side, a, b, d)
				switch {
				case b == 7 && d == 0 && worn:
					g.Set(x, y, z, detail.Empty)
				case b >= 6:
					g.Set(x, y, z, roadsKerb)
				case d == 0:
					g.Set(x, y, z, roadsGiantDark)
				}
			}
		}
	}
}

// roadsDressDeck lays a block of deck over water: three boards to a block,
// across the walk, on beams. road reports whether the column (dx, dz) away
// is road as well.
func roadsDressDeck(c *detail.Context, g *detail.Grid, out *detail.Block, east bool, road func(dx, dz int) bool) {
	boards, line, beam := &roadsBoardSouth, c.X, detail.TimberEast
	if !east {
		boards, line, beam = &roadsBoardEast, c.Z, detail.TimberSouth
	}
	g.Fill(beam)
	for u := 0; u < detail.Cubes; u++ {
		board := 0
		switch {
		case u >= 5:
			board = 2
		case u >= 3:
			board = 1
		}
		h := detail.Hash(line, board, roadsBit(east), roadsSaltBoard)
		tone := 0
		switch k := h & 7; {
		case h>>8%12 == 0:
			tone = 3
		case k < 2:
			tone = 1
		case k == 2:
			tone = 2
		}
		for v := 0; v < detail.Cubes; v++ {
			x, z := u, v
			if !east {
				x, z = v, u
			}
			g.Set(x, 7, z, boards[tone])
			g.Set(x, 6, z, boards[tone])
		}
	}
	for _, side := range walls {
		n := &detail.Sides[side].Normal
		if road(n[0], n[2]) {
			continue
		}
		// Nails along the edge, one to a board; and a toe board on it.
		if (along(side) == 0) == east {
			for _, a := range [3]int{1, 3, 6} {
				x, y, z := face(side, a, 7, 2)
				g.Set(x, y, z, detail.Iron)
			}
		}
		if open(c, side) && c.Open(0, 1, 0) {
			// Its back is on the edge of the deck.
			f := turns[side]
			t := 0
			if !f.with {
				t = detail.Voxels - 1
			}
			var v [3]int
			v[along(side)], v[1] = t, detail.Voxels
			a := detail.Sides[side].Axis
			v[a] = 1
			if n[a] > 0 {
				v[a] = detail.Voxels - 2
			}
			out.Place("road_toe", v[0], v[1], v[2], f.turn, false)
		}
	}
}

// roadsRingColumn gives the column of the Rim Road's outer or inner edge at a
// bearing in degrees: from due south, towards the east.
func roadsRingColumn(bearing float64, outer bool) [2]int {
	b := bearing * math.Pi / 180
	from, by := 325.6, -0.2
	if !outer {
		from, by = 318.4, 0.2
	}
	for i := 0; i < 20; i++ {
		r := from + by*float64(i)
		px, pz := int(math.Floor(r*math.Sin(b))), int(math.Floor(r*math.Cos(b)))
		if roadsOnRim(px, pz) {
			return [2]int{px, pz}
		}
	}
	panic("dress: the Rim Road has a gap")
}

// roadsDegrees is how many degrees n blocks along the Rim Road are.
func roadsDegrees(n float64) float64 { return n / worldgen.RimRoad * 180 / math.Pi }

// roadsStones is how many ring stones there are. Stone i stands at bearing
// 7.5 + 15 i degrees.
const roadsStones = 24

// roadsLit is how many of a ring stone's twelve embers are lit: more, the
// nearer the Causeway is.
func roadsLit(i int) int { return 12 - min(i, roadsStones-1-i) }

// markRim says what stands along the Rim Road.
func (w *roadsWay) markRim() {
	// put marks a column if nothing stands there yet: the first asks first.
	put := func(at [2]int, on world.BlockID, turn int, draw func(s *roadsSpot)) {
		if _, taken := w.marks[at]; !taken {
			w.marks[at] = roadsMark{on: on, turn: turn, draw: draw}
		}
	}
	facing := func(bearing float64, in bool) int {
		b := bearing * math.Pi / 180
		x, z := math.Sin(b), math.Cos(b)
		if in {
			x, z = -x, -z
		}
		return roadsFacing(x, z)
	}
	for i := 0; i < roadsStones; i++ {
		b := 7.5 + 15*float64(i)
		put(roadsRingColumn(b, true), world.Air, facing(b, true), func(s *roadsSpot) { roadsStoneMark(s, i) })
		// A small kindness beside it.
		beside := []roadsProp{roadsMushrooms, roadsFern, roadsMushrooms, {}, roadsFern, {}}[i%6]
		if i == 8 {
			beside = roadsBoots
		}
		if beside.piece != "" {
			b2 := b + roadsDegrees(2)
			put(roadsRingColumn(b2, true), world.Stone, facing(b2, true), func(s *roadsSpot) { s.stand(beside) })
		}
	}
	// The Long Deck: somebody was fishing here five minutes ago.
	const fish = 186
	bench := func(s *roadsSpot) {
		s.dz = -6
		s.stand(roadsBench)
	}
	put(roadsRingColumn(fish, true), world.Planks, facing(fish, false), bench)
	put(roadsRingColumn(fish+roadsDegrees(3), true), world.Planks, facing(fish, false), func(s *roadsSpot) { s.stand(roadsBucket) })
	put(roadsRingColumn(fish-roadsDegrees(3), true), world.Planks, facing(fish, false), func(s *roadsSpot) {
		// The rod lies over the toe board, its line over the water.
		s.put("road_rod", 0, 3, 2, 1, false)
	})
	// Rests over the Chasm, to look at the Keep from.
	for k, b := range []float64{26, 116, 206, 334} {
		put(roadsRingColumn(b, false), world.Stone, facing(b, true), func(s *roadsSpot) {
			s.dz = -6
			s.stand(roadsBench)
		})
		second, third := roadsTrough, roadsPlanter
		if k%2 == 1 {
			second, third = third, second
		}
		put(roadsRingColumn(b-roadsDegrees(3), false), world.Stone, facing(b, true), func(s *roadsSpot) { s.stand(second) })
		put(roadsRingColumn(b+roadsDegrees(3), false), world.Stone, facing(b, true), func(s *roadsSpot) { s.stand(third) })
	}
	// The road mender's corner.
	const mend = 18.4
	w.mender = roadsRingColumn(mend, true)
	for _, p := range []struct {
		by   float64
		prop roadsProp
	}{{-4, roadsBarrow}, {3, roadsSettpile}, {5, roadsBucket}} {
		put(roadsRingColumn(mend+roadsDegrees(p.by), true), world.Stone, facing(mend, true), func(s *roadsSpot) {
			if s.stand(p.prop) && p.prop == roadsSettpile {
				s.put("road_mallet", 1, 0, 9, 0, false)
			}
		})
	}
	// The piles of the decks: a column each 8 blocks of both edges, drawn
	// only where the road is boards.
	n := int(math.Floor(2 * math.Pi * worldgen.RimRoad / 8))
	for i := 0; i < n; i++ {
		b := 360 * float64(i) / float64(n)
		for _, outer := range []bool{true, false} {
			k := i
			if !outer {
				k += 3
			}
			put(roadsRingColumn(b, outer), world.Planks, facing(b, !outer), func(s *roadsSpot) { roadsPile(s, k, outer) })
		}
	}
}

// roadsPile stands a pile against the outside of a deck: every third with
// a coil of rope, every fourth of the outer edge with a lamp.
func roadsPile(s *roadsSpot, k int, outer bool) {
	n := [4][2]int{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}[s.turn&3]
	if !s.c.Open(n[0], 0, n[1]) || !s.c.Open(n[0], 1, n[1]) {
		return // the bank is there
	}
	const out = 12
	s.put("road_pile", 0, 0, out, 0, false)
	if fmod(k, 3) == 0 {
		s.put("road_pile_rope", 0, 6, out, 0, false)
	}
	if outer && fmod(k, 4) == 1 {
		s.put("road_lamp", -1, 14+11, out-1, 0, false)
	}
}

// roadsStoneMark stands ring stone i on the ring's outer edge: its lit
// embers, and the arrow to the shorter way round. The cat always sleeps on
// stone 3.
func roadsStoneMark(s *roadsSpot, i int) {
	s.dz = -3
	s.put("road_ringstone", 0, 0, 0, 0, false)
	for k := 0; k < roadsLit(i); k++ {
		s.put("road_emberdot", -3+k%3*3, 5+k/3*3, 4, 0, false)
	}
	s.put("road_arrow", 0, 18, 4, 0, i >= roadsStones/2)
	if i == 3 {
		s.put("cat_sleeping", 0, 30, -1, 0, false)
	}
}
