package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// dressLane dresses a block of a lane: trodden earth with two cart ruts, a
// log for each step of the hill, and boards where it crosses water.
func (r *roads) dressLane(c *detail.Context, g *detail.Grid, px, pz int, out *detail.Block) {
	line, _, at := roadsNearest(r.lines, float64(px)+0.5, float64(pz)+0.5)
	road := func(dx, dz int) bool {
		if roadsOnRim(px+dx, pz+dz) {
			return true
		}
		_, d, _ := roadsNearest(r.lines, float64(px+dx)+0.5, float64(pz+dz)+0.5)
		return d <= roadsHalf
	}
	if c.Block == world.Planks {
		roadsDressDeck(c, g, out, math.Abs(line.ux) > math.Abs(line.uz), road)
		return
	}
	g.Fill(roadsEarth)
	// The floor of a hole somebody dug in the lane is only earth.
	covered := 0
	for _, side := range walls {
		n := &detail.Sides[side].Normal
		if !c.Open(n[0], 1, n[2]) {
			covered++
		}
	}
	if covered >= 3 {
		return
	}
	p := line.patch
	sill := line.n > 0 && at > line.border+1 && at < line.border+4
	for x := 0; x < detail.Cubes; x += p {
		for z := 0; z < detail.Cubes; z += p {
			wx, wz := px*detail.Cubes+x, pz*detail.Cubes+z
			fx, fz := (float64(wx)+float64(p)/2)/detail.Cubes, (float64(wz)+float64(p)/2)/detail.Cubes
			l, d, s := roadsNearest(r.lines, fx, fz)
			m := roadsEarth
			switch {
			case sill && l == line && s >= line.border+2 && s < line.border+3:
				m = roadsKerb // the doorstep of a keeper's land
				if detail.Hash(fdiv(wx, 8), fdiv(wz, 8), 0, roadsSaltPatch)&3 == 0 {
					m = roadsSettLight
				}
			case d < 0.5:
				if p == 2 && detail.Hash(fdiv(wx, 2), fdiv(wz, 2), 1, roadsSaltPatch)%7 == 0 {
					m = roadsStraw
				}
			case d >= 1.1 && d < 1.6:
				if math.Hypot(fx, fz) > roadsRimFade && s > roadsHearth && (l.n > 0 || s < l.length-roadsHearth) {
					m = roadsEarthDark
					if p == 4 {
						break // a slanting rut is painted: its stair of edges would cost eight quads a side
					}
					g.Box([3]int{x, 6, z}, [3]int{x + p, 7, z + p}, roadsEarthDark)
					m = detail.Empty
				}
			case d >= 2.6:
				if p == 4 && d < 2.8 {
					break // a slanting edge is a stair: keep it to the road's own
				}
				m = roadsEarthPale
				if p == 2 && detail.Hash(fdiv(wx, 2), fdiv(wz, 2), 2, roadsSaltPatch)%7 == 0 {
					g.Box([3]int{x, 7, z}, [3]int{x + p, 8, z + p}, m)
					g.Box([3]int{x, 7, z}, [3]int{x + 2, 8, z + 2}, roadsPebble)
					continue
				}
			}
			g.Box([3]int{x, 7, z}, [3]int{x + p, 8, z + p}, m)
		}
	}
	for _, side := range walls {
		if !open(c, side) {
			continue
		}
		n := &detail.Sides[side].Normal
		if road(n[0], n[2]) {
			roadsLog(c, g, side, p == 2, road)
			continue
		}
		stone := c.Hash(roadsSaltKind+uint32(side))%3 == 0
		for a := 0; a < detail.Cubes; a++ {
			for b := 0; b < detail.Cubes-1; b++ {
				m := roadsEarthDark
				if stone && b >= 2 && b < 4 && a >= 2 && a < 5 {
					m = roadsPebble
				}
				x, y, z := face(side, a, b, 0)
				g.Set(x, y, z, m)
			}
		}
	}
}

// roadsLog makes a step of the lane a log step: a log held by a peg at
// each end, over dark earth. The ruts run on over it.
func roadsLog(c *detail.Context, g *detail.Grid, side int, stones bool, road func(dx, dz int) bool) {
	log := detail.TimberEast
	if along(side) == 2 {
		log = detail.TimberSouth
	}
	stone := stones && c.Hash(roadsSaltKind+8+uint32(side))&1 == 0
	for a := 0; a < detail.Cubes; a++ {
		for b := 0; b < detail.Cubes; b++ {
			for d := 0; d < 2; d++ {
				x, y, z := face(side, a, b, d)
				switch {
				case b == 7 && g.At(x, y, z) == detail.Empty:
					// a rut
				case b == 7 && d == 0 && stones:
					g.Set(x, y, z, roadsBoardGrey) // its bark is rubbed off
				case b >= 5:
					g.Set(x, y, z, log)
				case d == 0 && stone && a >= 3 && a < 6 && b >= 1 && b < 3:
					g.Set(x, y, z, roadsPebble)
				case d == 0:
					g.Set(x, y, z, roadsEarthDark)
				}
			}
		}
	}
	for _, end := range [2]int{-1, 1} {
		var d [3]int
		d[along(side)] = end
		if road(d[0], d[2]) {
			continue
		}
		a := 0
		if end > 0 {
			a = detail.Cubes - 1
		}
		for b := 0; b < detail.Cubes; b++ {
			x, y, z := face(side, a, b, 0)
			g.Set(x, y, z, detail.TimberDark)
		}
	}
}

// edge gives the last column of the lane s blocks along it, on its right
// (side 1) or its left (side -1) as one walks to the Keep.
func (l *roadsLine) edge(s float64, side float64) [2]int {
	x, z := l.at(s)
	for d := roadsHalf + 0.6; d > 0; d -= 0.2 {
		px, pz := int(math.Floor(x-l.uz*d*side)), int(math.Floor(z+l.ux*d*side))
		if _, dist, _ := l.from(float64(px)+0.5, float64(pz)+0.5); dist <= roadsHalf && roadsRim2(px, pz) > 650*650 {
			return [2]int{px, pz}
		}
	}
	panic("dress: a lane has no edge")
}

// markLanes says what stands along the lanes, all of it in the Heart: a
// signpost at the mouth, a bench where the Keep appears, and two stones
// where the lane comes in from the plot. On a keeper's own land stands
// nothing they could not pick up.
func (w *roadsWay) markLanes() {
	for i := range w.lines {
		l := &w.lines[i]
		if l.n == 0 {
			continue
		}
		n := l.n
		along := func(r float64) float64 { return l.length + worldgen.RimRoad - r }
		// On earth, or on the boards of a lane that comes in over water.
		put := func(at [2]int, turn int, draw func(s *roadsSpot)) {
			w.marks[at] = roadsMark{turn: turn, draw: draw}
		}
		// The way to the Causeway round the ring: to the smaller bearing.
		out := [2]float64{-l.ux, -l.uz}
		keep, side := [2]float64{-out[1], out[0]}, 1.0 // for a lane in the east
		if l.ax < -1 {
			keep, side = [2]float64{out[1], -out[0]}, -1
		}
		ring := [2]float64{-keep[0], -keep[1]}
		if n == 1 {
			keep, side = [2]float64{l.ux, l.uz}, 1
			ring = [2]float64{}
		}
		// The post stands on the side away from the Causeway: the arm to
		// the Keep, over people's heads, crosses the lane, and the low one
		// does not.
		put(l.edge(along(roadsPostAt), side), 0, func(s *roadsSpot) { roadsPost(s, n, keep, out, ring) })
		in := roadsFacing(l.ux, l.uz)
		for k := range [2]int{} {
			put(l.edge(l.border+2.5, float64(2*k-1)), in, func(s *roadsSpot) {
				// Clear of the bank beside the lane.
				for _, dx := range [4]int{0, 2 - 4*k, 4*k - 2, 0} {
					if s.dx = dx; s.clear(-9, 8, -3, 4) {
						break
					}
				}
				s.put("road_border", 0, 0, 0, 0, false)
				s.put(roadsSign(n, false), 0, 12, 4, 0, false)
				s.put(roadsSign(n, false), 0, 12, -5, 2, false)
			})
		}
		// The bench has its back to the lane's edge: turned to the Keep it
		// would fill half the lane.
		put(l.edge(along(roadsReveal), -1), roadsFacing(-l.uz, l.ux), func(s *roadsSpot) {
			s.dz = -7
			s.stand(roadsBench)
		})
		beside := []roadsProp{roadsBasket, roadsPinwheel, roadsSpyglass}[n%3]
		put(l.edge(along(roadsReveal+3), -1), in, func(s *roadsSpot) { s.stand(beside) })
	}
}

// roadsPost stands the signpost of lane n: the way to the Keep, the way
// out to the plot with its sign, and the other way round the ring.
func roadsPost(s *roadsSpot, n int, keep, out, ring [2]float64) {
	s.put("road_post", 0, 0, 0, 0, false)
	arm := func(way [2]float64, piece string, y int) int {
		t := roadsPointing(way[0], way[1])
		at := *s
		at.turn = t
		at.put(piece, 2, y, -1, 0, false)
		return t
	}
	t := arm(keep, "road_arm_keep", 48)
	lamp := *s
	lamp.turn = t
	lamp.put("road_lamp", 11, 43, -1, 0, false)
	t = arm(out, "road_arm", 35)
	sign := *s
	sign.turn = t
	sign.put(roadsSign(n, false), 19, 35, 1, 0, false)
	sign.put(roadsSign(n, false), 19, 35, -2, 2, false)
	if ring != [2]float64{} {
		arm(ring, "road_arm_ring", 22)
	}
	if n%3 == 0 {
		s.put("bird_house", 0, 56, -5, 0, false)
	}
}
