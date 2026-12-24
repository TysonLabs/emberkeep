package main

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The way from a keeper's own land into the Keep, or out of it, goes by the
// Keep's front door (#467): the Keep stands on a crag, and a search that
// knows no door looks along the foot of the cliff first, and gives up there.
// So it goes by places everybody passes: round the crag for those who live
// behind it, to the foot of the road up, and to the door.

// The Keep's curtain wall, in blocks from its middle: a long hexagon, wide
// at the middle (data/keep/keep.json, "curtain").
const (
	keepLong  = 200.0
	keepWide  = 231.0
	keepSlant = 0.58 // how much narrower it is a block to the north or south
	keepUnder = 16.0 // so far under its ground still counts as in it

	// The well in the east ward and the cavern under it are in the Keep too:
	// from the middle to there in the east and in the south, and so deep.
	wellFrom, wellTo, wellSouth, wellDeep = 90.0, 235.0, 110.0, 160.0
	// So far from the middle goes the great hall of the cavern, with the Root.
	hallWide = 205.0
)

// The places the way goes by, in blocks from the Keep's middle: just inside
// the front gate, and the foot of the road up to it, in the south. keepSide
// is how far to the east or west those pass who come from the north.
var (
	keepDoor = [3]float64{0.5, 0, 186.5}
	keepFoot = [3]float64{0.5, -96, 282.5}
	wellFoot = [3]float64{150.5, -148, 60.5} // where the well's stair ends
)

const (
	keepSide = 340.0
	keepCrag = 265.0 // the crag's half-width
	keepRoad = 95.0  // no place on the road is further under the Keep

	// The round towers at the four corners stand outside the hexagon: the
	// middle of each, and how far it reaches. The Cook and the Stargazer live
	// in one.
	towerX, towerZ, towerWide = 118.0, 200.0, 26.0
	// The Causeway, between the guardians, is at the foot of the road: so
	// far to a side, from here to there in the south, and so deep.
	causeSide, causeFrom, causeTo, causeDeep = 40.0, 260.0, 330.0, 112.0
)

// inWell says whether a place is in the Keep's well or the cavern under it.
func inWell(dx, dy, dz float64) bool {
	return dx >= wellFrom && dx <= wellTo && dz >= 0 && dz <= wellSouth && dy < 0 && dy >= -wellDeep
}

// inHall says whether a place is in the great hall under the Keep, away from
// the well: the way there goes down the well first, and then round the lake.
func inHall(l worldgen.Land, at [3]float64) bool {
	x, y, z := l.KeepOrigin()
	dx, dy, dz := at[0]-float64(x), at[1]-float64(y), at[2]-float64(z)
	return math.Hypot(dx, dz) <= hallWide && dy < -keepUnder && dy >= -wellDeep && !inWell(dx, dy, dz)
}

// inKeep says whether a place is inside the Keep's wall, in a corner tower,
// down its well or in the hall under it.
func inKeep(l worldgen.Land, at [3]float64) bool {
	x, y, z := l.KeepOrigin()
	if inWell(at[0]-float64(x), at[1]-float64(y), at[2]-float64(z)) || inHall(l, at) {
		return true
	}
	dx, dz := math.Abs(at[0]-float64(x)), math.Abs(at[2]-float64(z))
	return at[1] >= float64(y)-keepUnder &&
		(dz <= keepLong+4 && dx <= keepWide-keepSlant*dz || math.Hypot(dx-towerX, dz-towerZ) <= towerWide)
}

// onCauseway says whether a place is on the Causeway, where the statues are:
// it is not in the Keep, and who comes from behind the crag goes round it.
func onCauseway(l worldgen.Land, at [3]float64) bool {
	x, y, z := l.KeepOrigin()
	dz := at[2] - float64(z)
	return math.Abs(at[0]-float64(x)) <= causeSide && dz >= causeFrom && dz <= causeTo && at[1] >= float64(y)-causeDeep && !inKeep(l, at)
}

// keepWay gives the places by which a keeper at a place outside the Keep comes
// to its door, the door last.
func keepWay(l worldgen.Land, from [3]float64) [][3]float64 {
	ox, oy, oz := l.KeepOrigin()
	x, y, z := float64(ox), float64(oy), float64(oz)
	at := func(p [3]float64) [3]float64 { return [3]float64{x + p[0], y + p[1], z + p[2]} }
	dx, dy, dz := from[0]-x, from[1]-y, from[2]-z
	if math.Hypot(dx, dz) <= keepCrag && dy >= -keepRoad {
		return [][3]float64{at(keepDoor)} // on the road already
	}
	var out [][3]float64
	if dz < 0 {
		side := [3]float64{x + math.Copysign(keepSide, dx), 0, z + 0.5}
		side[1] = float64(l.Ground(int(math.Floor(side[0])), int(math.Floor(side[2]))) + 1)
		out = append(out, side)
	}
	return append(out, at(keepFoot), at(keepDoor))
}

// questWay begins the search for the way from one place on the land to
// another, by the Keep's door when one of them is in the Keep and the other
// is not.
func questWay(w *world.World, l worldgen.Land, from, to [3]float64) *questPath {
	_, _, _, _, keep := l.KeepFar()
	in, goal := inKeep(l, from), inKeep(l, to)
	var by [][3]float64
	if road, back := onCauseway(l, to), onCauseway(l, from); keep && !in && !goal && road != back {
		// Round the crag, and not up to the door.
		if road {
			by = keepWay(l, from)
		} else {
			by = keepWay(l, to)
		}
		by = by[:max(0, len(by)-2)]
	}
	switch {
	case !keep || in == goal:
	case goal:
		by = keepWay(l, from)
	default:
		by = keepWay(l, to)
		slices.Reverse(by)
	}
	if down, up := inHall(l, to), inHall(l, from); keep && down != up {
		x, y, z := l.KeepOrigin()
		foot := [3]float64{float64(x) + wellFoot[0], float64(y) + wellFoot[1], float64(z) + wellFoot[2]}
		if down {
			by = append(by, foot)
		} else {
			by = slices.Insert(by, 0, foot)
		}
	}
	if len(by) == 0 {
		return startPath(w, from, to)
	}
	q := startPath(w, from, by[0])
	for _, p := range append(by[1:], to) {
		q.next = append(q.next, pathFloor(w, p))
	}
	return q
}

// onFrom goes on with a search that has come to a place on the way, to the
// next.
func (q *questPath) onFrom() {
	head, next, most, goal := q.way, q.next, q.most, q.goal
	*q = *newPath(head[len(head)-1], next[0])
	q.head, q.next, q.most, q.goal = head, next[1:], most, goal
}

// questClose is how far from the goal a way that is not whole may end and
// still be shown: a nook behind a wall that is still shut. Any further, and
// it leads nowhere: then there is no trail, only the gold pin.
const questClose = 14.0

// leads says whether the way is one to follow.
func (q *questPath) leads(goal [3]float64) bool {
	if q == nil || !q.done || len(q.way) == 0 {
		return false
	}
	end := q.way[len(q.way)-1].middle()
	return q.whole || math.Hypot(math.Hypot(end[0]-goal[0], end[2]-goal[2]), end[1]-goal[1]) <= questClose
}
