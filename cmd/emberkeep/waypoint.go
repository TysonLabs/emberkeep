package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The keeper's own waypoint (#633): one sky-blue pin they put on the Map.
// While there is one, the trail and the pin over the world lead to it, in sky
// blue, and not to the quest. It goes by itself when they come to it. It is
// this player's alone: it is not saved, and no one else is told. See
// "Waypoint" in docs/ui.md.

const (
	waypointNear = 5.0 // so near to it, in blocks, it is reached
	waypointHigh = 6.0 // and no further over or under it: another floor is not there
	// waypointAside is how far beside a trunk or a wall the place to stand is
	// looked for.
	waypointAside = 3

	// waypointWay stands for a quest's name on the trail to the waypoint.
	waypointWay = "\x00waypoint"
)

// waypoint is the pin. The counts only go up: the director hears by them.
type waypoint struct {
	on   bool
	at   [3]float64
	name string // of the place it is on, "" for open ground

	put, refused, reached int
}

// waypointLeads says whether the trail goes to the waypoint. It is a place of
// the land: in a dungeon or a workshop it waits.
func (g *game) waypointLeads() bool { return g.waypoint.on && g.at.realm == proto.Land }

// putWaypoint puts the pin on a place of the land, in place of the one before.
// y is about how high the place is, 0 for the ground there. It is refused
// where nobody can stand, and where the keeper stands already.
func (g *game) putWaypoint(name string, x, y, z float64) bool {
	w := &g.waypoint
	if g.at.realm != proto.Land || g.valley == nil || !g.land.Open(x, z) {
		w.refused++
		return false
	}
	at := g.waypointFloor(x, y, z)
	if g.isBy(at) {
		w.refused++
		return false
	}
	w.on, w.at, w.name = true, at, name
	w.put++
	return true
}

func (g *game) clearWaypoint() {
	g.waypoint.on = false
	g.waypoint.put++
}

// waypointFloor gives where to stand at a place: on what is built there or on
// the water, and beside a trunk or a wall. Where no blocks are it is the
// height the land has there.
func (g *game) waypointFloor(x, y, z float64) [3]float64 {
	ground := float64(g.land.Ground(int(math.Floor(x)), int(math.Floor(z))))
	if y != 0 {
		if at, ok := g.standNear(x, y, z); ok {
			return at // else it is in the air: a friend who flies
		}
	}
	if at, ok := g.standNear(x, ground, z); ok {
		return at
	}
	// Under something large and solid: on top of it.
	p := pathSpot{int(math.Floor(x)), int(ground), int(math.Floor(z))}
	for top := min(g.valley.Ceiling(p[0], p[2]), world.WorldSizeY-3); p[1] <= top; p[1]++ {
		if free, stands := pathOpen(g.valley, p); free && stands {
			return p.middle()
		}
	}
	// A pit can be deeper than pathFloor looks below the original land.
	for p[1] = int(ground); p[1] > 0; p[1]-- {
		free, stands := pathOpen(g.valley, p)
		if !free {
			break
		}
		if stands {
			return p.middle()
		}
	}
	return [3]float64{x, ground, z}
}

// standNear gives the place to stand nearest to a point, a few blocks aside
// at most.
func (g *game) standNear(x, y, z float64) (at [3]float64, ok bool) {
	for r := range waypointAside + 1 {
		for dx := -r; dx <= r; dx++ {
			for dz := -r; dz <= r; dz++ {
				if max(abs(dx), abs(dz)) != r || !g.land.Open(x+float64(dx), z+float64(dz)) {
					continue
				}
				p := pathFloor(g.valley, [3]float64{x + float64(dx), y, z + float64(dz)})
				if free, stands := pathOpen(g.valley, p); !free || !stands {
					continue
				}
				up := p
				for g.valley.At(up[0], up[1], up[2]).Liquid() {
					up[1]++
				}
				if free, _ := pathOpen(g.valley, up); free {
					p = up // on the water, not on its bed
				}
				return p.middle(), true
			}
		}
	}
	return at, false
}

// isBy says whether the keeper is at a place.
func (g *game) isBy(at [3]float64) bool {
	p := g.player.Pos
	return math.Hypot(at[0]-p[0], at[2]-p[2]) <= waypointNear && math.Abs(at[1]-p[1]) <= waypointHigh
}

// passWaypoint ends the waypoint when the keeper comes to it.
func (g *game) passWaypoint() {
	if g.waypointLeads() && !g.busy() && g.isBy(g.waypoint.at) {
		g.waypoint.on = false
		g.waypoint.reached++
	}
}

// --- On the Map ---

// spotKey is the key of the open spot chosen on the Map.
var spotKey = mapMark{kind: mapSpot}.key()

// waypointMarks gives the pin, and the open spot whose card shows.
func (g *game) waypointMarks() (out []mapMark) {
	if w := &g.waypoint; w.on {
		line := "The blue trail leads here."
		if w.name != "" {
			line = w.name + ". " + line
		}
		out = append(out, mapMark{kind: mapWaypoint, x: w.at[0], y: w.at[1], z: w.at[2], line: line})
	}
	if m := &g.rpg.world; m.chosen == spotKey {
		out = append(out, mapMark{kind: mapSpot, x: m.spot[0], z: m.spot[1], line: "Set a waypoint, and a blue trail leads you here."})
	}
	return out
}

// mapClick is a click on the Map: on a mark or on open land its card shows,
// and on what is chosen already, or in the mist, none does. (px, py) is on the
// screen and (x, z) in the land.
func (g *game) mapClick(seen []mapSeen, px, py float32, x, z float64) {
	m := &g.rpg.world
	was := m.chosen
	m.chosen = ""
	if i := markAt(seen, px, py); i >= 0 {
		if !seen[i].has(was) {
			m.chosen = seen[i].marks[0].key()
		}
	} else if g.land.Open(x, z) {
		m.chosen, m.spot = spotKey, [2]float64{x, z}
	}
}

// mapRightClick puts the waypoint where the pointer is, or takes it away when
// it is there.
func (g *game) mapRightClick(seen []mapSeen, px, py float32, x, z float64) {
	if i := markAt(seen, px, py); i >= 0 && seen[i].marks[0].kind != mapYou {
		g.useWaypoint(seen[i].marks[0])
		return
	}
	g.useWaypoint(mapMark{kind: mapSpot, x: x, z: z})
}

// waypointWords is what the button of a mark's card says, "" for no button.
func waypointWords(kind mapKind) string {
	switch kind {
	case mapYou:
		return ""
	case mapWaypoint:
		return "Clear Waypoint"
	}
	return "Set Waypoint"
}

// useWaypoint puts the waypoint on a mark, or takes it away when the mark is
// the waypoint. The card goes with it.
func (g *game) useWaypoint(mark mapMark) {
	m := &g.rpg.world
	if mark.kind == mapWaypoint {
		g.clearWaypoint()
		m.chosen = ""
		return
	}
	name := ""
	if mark.kind != mapSpot {
		name = mark.title()
	}
	if g.putWaypoint(name, mark.x, mark.y, mark.z) {
		m.chosen = ""
	}
}
