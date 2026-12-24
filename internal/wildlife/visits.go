package wildlife

import "math"

// Some animals keep their own hours (Kind.Hours): the hedgehog and the fox
// are out at dusk and at dawn. Each cell of land has its visits: the groups
// that come out there, from the seed and the cell alone, so every computer
// has the same. A visit's part of the day grows and shrinks with its kind's
// share: a group that is out at a quiet hour is out at a busy one too.
//
// Nobody sees one appear or vanish. With a keeper near its place, a group
// comes in from where nobody sees it on its own feet, and one whose hours
// are over walks off and is gone when nobody sees it.

// unseenBlocks is how near a group may come or go behind the camera, and
// behindBlocks how far behind it must be, for a camera that turns or shakes.
// In front of it only the draw distance hides one.
const unseenBlocks, behindBlocks = 30, 10

// expect gives a cell's visits. Those whose hours it is are there already.
func (h *Herd) expect(land Terrain, c [2]int) []*visit {
	var out []*visit
	for i := range h.t.Kinds {
		k := &h.t.Kinds[i]
		if k.When != ByHours {
			continue
		}
		r := rnd{mix(h.seed, int64(c[0]), int64(c[1]), saltVisit+int64(i)<<16)}
		roll, chance := r.float(), h.chance(land, k, c)
		if roll >= chance {
			continue
		}
		v := &visit{kind: i, part: roll / chance, habitat: r.next(), pick: r.next(), way: rnd{r.next()}}
		if v.part < k.Share(h.hour, h.night) {
			if v.g = h.settle(land, i, c, v.habitat, v.pick); v.g == nil {
				continue
			}
		}
		out = append(out, v)
	}
	return out
}

// visit lets the groups that keep hours come and go, and moves on those
// that are out.
func (h *Herd) visit(land Terrain, centre [3]float64, k Keeper, running bool, dt float64) {
	for c, vs := range h.visits {
		for _, v := range vs {
			out := v.part < h.t.Kinds[v.kind].Share(h.hour, h.night)
			v.wait -= dt
			switch {
			case out && v.g == nil && v.wait <= 0:
				g := h.settle(land, v.kind, c, v.habitat, v.pick)
				if g != nil && h.comeFrom(land, g, centre, &v.way) {
					v.g = g
				} else {
					v.wait = 5
				}
			case out && v.leaving: // its hours are back: it stays where it is
				v.leaving = false
				for _, a := range v.g.animals {
					a.home = [2]float64{a.Pos[0], a.Pos[2]}
				}
			case !out && v.g != nil && h.unseen(v.g, centre):
				v.g, v.leaving, v.wait = nil, false, 0
			case !out && v.g != nil && (!v.leaving || v.wait <= 0):
				v.leaving, v.wait = true, 15
				h.walkOff(v.g, centre, &v.way)
			}
			if v.g != nil {
				v.g.update(land, k, running, dt)
			}
		}
	}
}

// unseen says whether nobody sees any of a group: each is past the draw
// distance, or some way off behind the camera.
func (h *Herd) unseen(g *group, centre [3]float64) bool {
	for _, a := range g.animals {
		dx, dy, dz := a.Pos[0]-centre[0], a.Pos[1]-centre[1], a.Pos[2]-centre[2]
		d := math.Hypot(dx, dz)
		behind := dx*h.Ahead[0]+dy*h.Ahead[1]+dz*h.Ahead[2] < -behindBlocks
		if d < h.t.DrawBlocks && (d < unseenBlocks || !behind) {
			return false
		}
	}
	return true
}

// walkOff sends a group away from the camera. A way that is blocked is
// tried only until the next.
func (h *Herd) walkOff(g *group, centre [3]float64, r *rnd) {
	turn := r.in(-1, 1)
	for _, a := range g.animals {
		t := math.Atan2(a.Pos[2]-centre[2], a.Pos[0]-centre[0]) + turn
		a.home = [2]float64{a.Pos[0] + h.t.DrawBlocks*math.Cos(t), a.Pos[2] + h.t.DrawBlocks*math.Sin(t)}
		a.target = [3]float64{a.home[0], 0, a.home[1]}
		if a.st == idle {
			a.st = going
		}
	}
}

// comeFrom moves a group whose place may be in view to where nobody sees
// it, on its way home. It says whether there is ground for it to come from.
func (h *Herd) comeFrom(land Terrain, g *group, centre [3]float64, r *rnd) bool {
	if h.unseen(g, centre) {
		return true
	}
	first := g.animals[0]
	way := math.Atan2(first.home[1]-centre[2], first.home[0]-centre[0])
	for i := range 2 * tries {
		// Near by behind the camera, or else past the draw distance.
		t, d := way+r.in(-1, 1), h.t.DrawBlocks+3
		if i%2 == 0 {
			t, d = r.in(0, 2*math.Pi), unseenBlocks+3
		}
		x, z := int(math.Floor(centre[0]+d*math.Cos(t))), int(math.Floor(centre[2]+d*math.Sin(t)))
		c := land.Column(x, z)
		if !c.OK || !land.allowed(x, z) || !natural(c.Surface) {
			continue
		}
		for _, a := range g.animals {
			a.Pos = [3]float64{float64(x) + 0.5, float64(c.Ground), float64(z) + 0.5}
			a.ground = a.Pos[1]
			a.st, a.target = going, [3]float64{a.home[0], 0, a.home[1]}
			a.Yaw = math.Atan2(a.home[1]-a.Pos[2], a.home[0]-a.Pos[0])
		}
		g.row(land)
		if h.unseen(g, centre) {
			return true
		}
	}
	return false
}
