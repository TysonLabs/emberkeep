package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Duck Families of the Mossy Meadowlands (#570), drawn with their own
// creature model. internal/wildlife says where on their streams they are at
// this moment of the land's day, the same in every game; here they are put on
// the ground or in the water. They are only drawn: they are in none of the
// game's things, so nothing collides with them and nothing aims at them.

const (
	ducksReach  = 90.0 // blocks from the player a family is drawn within
	ducksSunk   = 0.5  // how deep they sit in the water: the ducklings float on it
	ducksClimb  = 3.0  // blocks a second they go up and down a bank
	ducksBridge = 12   // blocks under what is built over a stream its water is looked for
	ducksAside  = 1.0  // shares of the way to the water a second, off a bank that is built on
)

// duckStreams gives the streams of a game's land that have a Duck Family.
// No land has any yet: the Mossy Meadowlands' plan (meadow.Plan.Streams)
// is to give them here. It is asked each frame, and the ways are worked out
// again only when the first point of the streams or their number changes.
var duckStreams = func(g *game) []wildlife.DuckStream { return nil }

// ducks is what the game keeps to draw the families.
type ducks struct {
	of         []wildlife.DuckStream
	families   []*duckFamily
	walk, idle *creature.Loop
}

// duckFamily is one of them as it is drawn.
type duckFamily struct {
	way   *wildlife.DuckFamily
	shown bool
	y     float64
	aside float64 // how far they are off their bank, towards the water: 0 to 1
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
func (d *ducks) update(g *game, ready bool, dt float64) (out []*figure.Figure) {
	k := creature.Named("duck_family")
	m := modelOf(k)
	if !ready || wildMode == wildOff || m == nil || g.at.realm != proto.Land || !(dt >= 0) {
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
		d.of, d.families = streams, []*duckFamily{}
		for _, s := range streams {
			if way := wildlife.NewDucks(s); way != nil {
				d.families = append(d.families, &duckFamily{way: way})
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
	land := wildlife.Terrain{W: g.valley}
	for _, f := range d.families {
		at := f.way.On(phase, g.daySeconds())
		if wildMode == wildDucks {
			if *lifeAt >= 0 {
				now = *lifeAt
			}
			at = f.way.At(now)
		}
		if math.Hypot(at.At[0]-g.player.Pos[0], at.At[1]-g.player.Pos[2]) > ducksReach {
			f.shown = false
			continue
		}
		pos, ok := f.stand(land, at, dt)
		if !ok {
			continue
		}
		s, lift, squash := duckPose(d.walk.At(now), d.idle.At(now), at.Walk)
		out = append(out, &figure.Figure{
			Model: m, X: float32(pos[0]), Y: float32(pos[1]), Z: float32(pos[2]), Yaw: float32(at.Yaw),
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

// stand gives the place a family is drawn at, and whether there is one: on
// the ground or in the water where it is. Where the bank is built on, or a
// step too high, they go beside it in the water. Where the stream is filled
// in or built over with no room for them, they are not seen for a while.
func (f *duckFamily) stand(land wildlife.Terrain, d wildlife.Ducks, dt float64) (pos [3]float64, ok bool) {
	water, wet, _ := ducksHeight(land, d.Water)
	bank, _, dry := ducksHeight(land, d.At)
	free := dry && wet && math.Abs(bank-water) <= 1.5
	to := 1.0
	if free {
		to = 0
	}
	if !f.shown {
		f.aside = to
	}
	f.aside += math.Max(-ducksAside*dt, math.Min(ducksAside*dt, to-f.aside))
	mix := [2]float64{d.At[0] + (d.Water[0]-d.At[0])*f.aside, d.At[1] + (d.Water[1]-d.At[1])*f.aside}
	y, _, ok := ducksHeight(land, mix)
	if !wet || !ok || math.Abs(y-water) > 1.5 {
		f.shown = false
		return pos, false
	}
	if !f.shown || math.Abs(y-f.y) > 2 {
		f.y = y
	}
	f.y += math.Max(-ducksClimb*dt, math.Min(ducksClimb*dt, y-f.y))
	f.shown = true
	return [3]float64{mix[0], f.y, mix[1]}, true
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
