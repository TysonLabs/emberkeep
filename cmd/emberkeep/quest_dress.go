package main

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// A quest's set piece looks as the place it is a copy of (#468): the houses,
// the paving and the grass of a corner of the Hearthyard are dressed there by
// the recipes of the yard, the lesson ground by those of the training
// grounds, and the Keep's own light falls on them. The set piece's file says
// what it is a copy of, and the server which set piece it is
// (proto.SceneState, before its blocks).

// copyOf is the part of a world that a set piece was made from.
type copyOf struct {
	realm int // proto.Land or proto.Grounds
	// from is where its lowest corner was there, in blocks.
	from [3]int
	// plan is the land whose Keep it is a copy of. In the Home layout, where
	// none stands, that is the Old land of the same seed (#549).
	plan worldgen.Land
}

// copyOfStage gives what a set piece is a copy of, or nil for one that is a
// copy of nothing.
func copyOfStage(st *quest.Stage, l worldgen.Land) *copyOf {
	if st == nil || st.Copy == nil {
		return nil
	}
	c := &copyOf{realm: proto.Grounds, from: st.Copy.From}
	if st.Copy.Of == quest.InGrounds {
		return c
	}
	c.plan = l.KeepPlan()
	x, y, z := c.plan.KeepOrigin()
	c.realm, c.from = proto.Land, [3]int{x + c.from[0], y + c.from[1], z + c.from[2]}
	return c
}

// sceneCopy gives what the set piece the keeper is in is a copy of; nil
// anywhere else.
func (g *game) sceneCopy() *copyOf {
	if g.at.realm != proto.Scene {
		return nil
	}
	return copyOfStage(g.questBook().Stage(g.at.scene), g.land)
}

// sceneHour gives the time of day of the set piece the keeper is in, or -1.
func (g *game) sceneHour() float64 {
	if st := g.questBook().Stage(g.at.scene); st != nil && st.Hour != nil {
		return *st.Hour
	}
	return -1
}

// set gives the recipes of the copy.
func (c *copyOf) set(l worldgen.Land) *detail.Set {
	return detail.NewSetCopy(detailRealm(c.realm), keepSiteOf(l.KeepPlan()), c.from)
}

// site gives where the Keep stands in the copy's own blocks, or nil.
func (c *copyOf) site(l worldgen.Land) *detail.Site {
	if c == nil || c.realm != proto.Land {
		return nil
	}
	s := keepSiteOf(l.KeepPlan())
	if s != nil {
		s.X, s.Y, s.Z = s.X-c.from[0], s.Y-c.from[1], s.Z-c.from[2]
	}
	return s
}

// light gives the Keep's own light as it falls on the copy.
func (c *copyOf) light(l worldgen.Land) keepLight {
	if c == nil || c.realm != proto.Land {
		return keepLight{}
	}
	k := keepLightOf(l.KeepPlan())
	k.x, k.z, k.floor = k.x-float32(c.from[0]), k.z-float32(c.from[2]), k.floor-float32(c.from[1])
	return k
}

// keepSiteOf gives where the Keep stands on land l, or nil where there is
// none.
func keepSiteOf(l worldgen.Land) *detail.Site {
	if _, _, _, _, ok := l.KeepFar(); !ok {
		return nil
	}
	x, y, z := l.KeepOrigin()
	return &detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z, Layout: uint8(l.Layout)}
}

// onLand gives the land, and its column, that a column of the world the
// keeper is in is, or is a copy of. ok is false where there is none.
func (g *game) onLand(x, z int) (l worldgen.Land, lx, lz int, ok bool) {
	if g.at.realm == proto.Land {
		return g.land, x, z, true
	}
	if c := g.at.copy; c != nil && c.realm == proto.Land {
		return c.plan, x + c.from[0], z + c.from[2], true
	}
	return l, 0, 0, false
}

// grows says whether grass, flowers and trees' own things stand in a column:
// on the land that is out of the mist, and on a copy of it.
func (g *game) grows(x, z int) bool {
	l, x, z, ok := g.onLand(x, z)
	return ok && l.Mist(float64(x)+0.5, float64(z)+0.5) == 0
}

// onHearth says whether a column is on a hearth's stones.
func (g *game) onHearth(x, z int) bool {
	l, x, z, ok := g.onLand(x, z)
	return ok && l.OnHearth(x, z)
}
