package wildlife

import "math"

// Some animals keep their own hours (Kind.Hours): the hedgehog and the fox
// are out at dusk and at dawn. Each cell of land has its visits: the groups
// that come out there, from the seed and the cell alone, so every computer
// has the same. A visit's part of the day grows and shrinks with its kind's
// share: a group that is out at a quiet hour is out at a busy one too.
//
// Nobody sees one appear or vanish. With a keeper near its place, a group
// comes in from further off on its own feet, and one whose hours are over
// stays until the keeper is gone.

// unseenBlocks is how far from the camera a group may come or go.
const unseenBlocks = 30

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
		v := &visit{kind: i, part: roll / chance, habitat: r.next(), pick: r.next()}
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
			switch v.wait -= dt; {
			case out && v.g == nil && v.wait <= 0:
				g := h.settle(land, v.kind, c, v.habitat, v.pick)
				if g != nil && g.comeFrom(land, centre) {
					v.g = g
				} else {
					v.wait = 5
				}
			case !out && v.g != nil && v.g.unseen(centre):
				v.g = nil
			}
			if v.g != nil {
				v.g.update(land, k, running, dt)
			}
		}
	}
}

// unseen says whether all of a group is too far off to be seen to go.
func (g *group) unseen(centre [3]float64) bool {
	for _, a := range g.animals {
		if math.Hypot(a.Pos[0]-centre[0], a.Pos[2]-centre[2]) < unseenBlocks {
			return false
		}
	}
	return true
}

// comeFrom moves a group whose place is near the camera further off, on its
// way home. It says whether there is ground for it to come from.
func (g *group) comeFrom(land Terrain, centre [3]float64) bool {
	if g.unseen(centre) {
		return true
	}
	first := g.animals[0]
	way := math.Atan2(first.Pos[2]-centre[2], first.Pos[0]-centre[0])
	for range tries {
		t := way + first.rng.in(-1, 1)
		x, z := int(math.Floor(centre[0]+(unseenBlocks+3)*math.Cos(t))), int(math.Floor(centre[2]+(unseenBlocks+3)*math.Sin(t)))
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
		return true
	}
	return false
}
