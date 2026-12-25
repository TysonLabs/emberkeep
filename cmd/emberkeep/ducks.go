package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Duck Families of the Mossy Meadowlands (#570), drawn with their own
// creature model. internal/wildlife says where on their streams they are at
// this moment of the land's day, the same in every game; here they are put on
// the ground or in the water. They are only drawn: they are in none of the
// game's things, so nothing collides with them and nothing aims at them.

const (
	ducksReach   = 90.0 // blocks from the player a family is drawn within
	ducksSunk    = 0.5  // how deep they sit in the water: the ducklings float on it
	ducksGrid    = 0.25 // blocks between two points of their way that their place is worked out at
	ducksBridge  = 12   // blocks under what is built over a stream its water is looked for
	ducksUp      = 1.5  // blocks above or below the water a bank they walk may be
	ducksTurnOff = 2.0  // blocks they take to go over to the water, and back
	ducksAhead   = 1.0  // blocks before a barred bank they are over: the mother's own length
	ducksTurn    = 1.5  // half the length their heading is taken over
	ducksBehind  = 3.0  // and past it, for the last duckling
)

// duckStreams gives the streams of a game's land that have a Duck Family:
// those of the Mossy Meadowlands. It is asked each frame, and the ways are
// worked out again only when the first point of the streams or their number
// changes.
var duckStreams = func(g *game) []wildlife.DuckStream { return meadowStreams(g.land) }

// meadowStreams gives the streams of the land's meadow: none without one.
func meadowStreams(l worldgen.Land) (out []wildlife.DuckStream) {
	if p := l.Meadow(); p != nil {
		for _, s := range p.Streams {
			out = append(out, wildlife.DuckStream{Points: s.Points, Width: s.Width})
		}
	}
	return out
}

// ducks is what the game keeps to draw the families.
type ducks struct {
	of         []wildlife.DuckStream
	families   []*wildlife.DuckFamily
	walk, idle *creature.Loop
}

// sameStreams says whether two lists are of the same streams.
func sameStreams(a, b []wildlife.DuckStream) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if len(a[i].Points) != len(b[i].Points) || a[i].Width != b[i].Width ||
			len(a[i].Points) > 0 && a[i].Points[0] != b[i].Points[0] {
			return false
		}
	}
	return true
}

// update gives the figures of the families near the player now.
func (d *ducks) update(g *game, ready bool) (out []*figure.Figure) {
	k := creature.Named("duck_family")
	m := modelOf(k)
	if !ready || wildMode == wildOff || m == nil || g.at.realm != proto.Land {
		return nil
	}
	streams := duckStreams(g)
	if wildMode == wildDucks {
		streams = d.of
		if streams == nil {
			streams = ducksInView(g)
		}
	}
	if d.families == nil || !sameStreams(streams, d.of) {
		d.of, d.families = streams, []*wildlife.DuckFamily{}
		for _, s := range streams {
			if way := wildlife.NewDucks(s); way != nil {
				d.families = append(d.families, way)
			}
		}
	}
	if len(d.families) == 0 {
		return nil
	}
	if d.walk == nil {
		d.walk = creature.NewLoop(k, creature.Motions["stand"], k.Clips["walk"], 0)
		d.idle = creature.NewLoop(k, creature.Motions["stand"], k.Clips["idle"], 0)
	}
	now := g.now()
	phase := 0.0
	if g.day.Known() {
		phase = g.day.Phase(now)
	}
	day := g.daySeconds()
	poseAt := phase * day // the land's time, not this game's: every game shows the same step
	land := wildlife.Terrain{W: g.valley}
	for _, f := range d.families {
		at := f.On(phase, day)
		if wildMode == wildDucks {
			if *lifeAt >= 0 {
				now = *lifeAt
			}
			at, poseAt = f.At(now), now
		}
		if math.Hypot(at.At[0]-g.player.Pos[0], at.At[1]-g.player.Pos[2]) > ducksReach {
			continue
		}
		pos, ok := duckStand(land, f, at.Along)
		if !ok {
			continue
		}
		s, lift, squash := duckPose(d.walk.At(poseAt), d.idle.At(poseAt), at.Walk)
		out = append(out, &figure.Figure{
			Model: m, X: float32(pos[0]), Y: float32(pos[1]), Z: float32(pos[2]), Yaw: float32(duckYaw(land, f, at)),
			Stance: s, Lift: lift, Scale: 1, Squash: float32(squash), Sun: 1,
		})
	}
	return out
}

// ducksHeight gives how high a family is at a place, and whether that is in
// water: on the water, under a bridge too, or else on the ground. There has
// to be room for them over the water.
func ducksHeight(land wildlife.Terrain, p [2]float64) (y float64, wet, ok bool) {
	x, z := int(math.Floor(p[0])), int(math.Floor(p[1]))
	c := land.Column(x, z)
	for y := c.Ground; y > c.Ground-ducksBridge && y > 0; y-- {
		if land.W.At(x, y-1, z).Liquid() && land.W.At(x, y, z) == world.Air && land.W.At(x, y+1, z) == world.Air {
			return float64(y) - ducksSunk, true, true
		}
	}
	return float64(c.Ground), false, c.OK
}

// duckBarred says whether a family cannot be so far round its way: the bank
// is built on or too high, or something is between them and the water.
func duckBarred(land wildlife.Terrain, way *wildlife.DuckFamily, along float64) bool {
	at, water := way.Place(along)
	level, _, _ := ducksHeight(land, water)
	n := math.Ceil(math.Hypot(at[0]-water[0], at[1]-water[1]) / 0.5)
	for i := 1.0; i <= n; i++ {
		k := i / n
		p := [2]float64{water[0] + (at[0]-water[0])*k, water[1] + (at[1]-water[1])*k}
		if y, _, ok := ducksHeight(land, p); !ok || math.Abs(y-level) > ducksUp {
			return true
		}
	}
	return false
}

// duckStand gives the place a family is drawn at, so far round its way, and
// whether there is one: on the ground or in the water where it is. Where the
// bank is barred they go beside it in the water, and turn off in good time.
// Where the stream is filled in or built over with no room for them, they
// are not seen. It is worked out at even points of the way and drawn between
// them: it does not jump, and as it keeps nothing from the frame before,
// every game draws the same.
func duckStand(land wildlife.Terrain, way *wildlife.DuckFamily, along float64) (pos [3]float64, ok bool) {
	n := math.Ceil(way.Long() / ducksGrid)
	step := way.Long() / n
	first := math.Floor(along / step)
	near := int(math.Ceil((ducksTurnOff + ducksBehind) / step))
	barred := make([]bool, 2*near+2) // from near points before first to near after the next
	for i := range barred {
		barred[i] = duckBarred(land, way, (first+float64(i-near))*step)
	}
	var ends [2][3]float64
	for e := range ends {
		aside := 0.0
		for i, b := range barred {
			if b {
				ahead := float64(i-near-e) * step
				far := math.Max(ahead-ducksAhead, -ahead-ducksBehind)
				aside = math.Max(aside, math.Min(1, 1-far/ducksTurnOff))
			}
		}
		at, water := way.Place((first + float64(e)) * step)
		if _, wet, _ := ducksHeight(land, water); !wet {
			return pos, false
		}
		x, z := at[0]+(water[0]-at[0])*aside, at[1]+(water[1]-at[1])*aside
		y, _, _ := ducksHeight(land, [2]float64{x, z})
		ends[e] = [3]float64{x, y, z}
	}
	k := along/step - first
	for i := range pos {
		pos[i] = ends[0][i] + (ends[1][i]-ends[0][i])*k
	}
	return pos, true
}

// duckYaw gives the way a family looks: along the way it is drawn on, round
// a barred bank too.
func duckYaw(land wildlife.Terrain, way *wildlife.DuckFamily, d wildlife.Ducks) float64 {
	a, was := duckStand(land, way, d.Along-ducksTurn)
	b, will := duckStand(land, way, d.Along+ducksTurn)
	if !was || !will {
		return d.Yaw
	}
	return math.Atan2(b[2]-a[2], b[0]-a[0])
}

// duckPose gives the pose part of the way from a rest to a walk.
func duckPose(walk, idle *creature.Animator, share float64) (s rig.Stance, lift, squash float64) {
	if share >= 1 {
		s, lift = walk.Stance(nil)
		return s, lift, walk.Squash()
	}
	s, lift = idle.Stance(nil)
	if share <= 0 {
		return s, lift, idle.Squash()
	}
	w, wl := walk.Stance(nil)
	share = share * share * (3 - 2*share)
	for b := range s {
		for i := range s[b] {
			if s[b][i].Axis == w[b][i].Axis {
				s[b][i].Angle += (w[b][i].Angle - s[b][i].Angle) * share
			}
		}
	}
	return s, lift + (wl-lift)*share, idle.Squash() + (walk.Squash()-idle.Squash())*share
}

// ducksInView is the way of -wildlife ducks: 16 blocks across the view,
// 9 ahead of the camera, which has to look at water. -life-at picks the seconds of the round it shows.
func ducksInView(g *game) []wildlife.DuckStream {
	fx, _, fz := g.cam.Forward()
	n := math.Hypot(float64(fx), float64(fz))
	if n < 1e-6 {
		return []wildlife.DuckStream{}
	}
	ax, az := float64(fx)/n, float64(fz)/n
	s := wildlife.DuckStream{Width: 3}
	for i := -8.0; i <= 8; i += 2 {
		s.Points = append(s.Points, [2]float64{float64(g.cam.X) + ax*9 - az*i, float64(g.cam.Z) + az*9 + ax*i})
	}
	return []wildlife.DuckStream{s}
}
