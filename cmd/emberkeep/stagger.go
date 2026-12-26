package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How a strong creature shows that its poise broke (#639): a gold burst at
// its weak spot, a body that hangs in its stagger, and a light on the weak
// spot until it is over. In the last moment the body rises, the light
// blinks and a small star says so. The server says only from when until
// when. See "Creature cues" in docs/ui.md.

const (
	// slumpRate is how fast a body goes into its stagger and out, in shares
	// a second.
	slumpRate = 8.0
	// slumpEnds is how long before the end of a stagger its end shows, in
	// seconds.
	slumpEnds = 0.4
	// breakFresh is how long after a break its burst may still start.
	breakFresh = 0.25
)

// weakSpots are the bones a weak spot is on: the first one a body has.
var weakSpots = []string{"crystal_chest", "chest", "head"}

// reeling is what a creature shows of its stagger.
type reeling struct {
	brokeAt float64 // when its poise broke, in server seconds, while its burst is still to come; else 0
	starAt  float64 // when the star of its end is due, in server seconds; else 0
	left    float64 // how long the stagger still lasts, in seconds
	slump   float64 // how much of the stagger the body shows
}

// freshBreak says whether a stagger is told as it breaks: only then is the
// whole window ahead. A keeper who arrives is told at least a tick later.
func freshBreak(e proto.Status) bool {
	return math.Abs(e.Until-e.At-knockback.Built().Poise.Window) < 1e-3
}

// hears takes a stagger the server tells of. until is what was known before.
// The burst comes once for a break: not for one that ends early, and not
// for a keeper who arrives in the middle.
func (r *reeling) hears(e proto.Status, until float64) {
	if e.Until <= until {
		r.brokeAt, r.starAt = 0, 0
		return
	}
	r.brokeAt = 0
	if freshBreak(e) {
		r.brokeAt = e.At
	}
	r.starAt = e.Until - slumpEnds
}

// moves eases the body into the stagger and out of it, over dt seconds. A
// boss spent after its combo (rest seconds more) hangs the same way, without
// the light of a break (#635).
func (r *reeling) moves(left, rest, dt float64) {
	r.left = left
	want := math.Max(0, math.Min(1, math.Max(left, rest)/slumpEnds))
	r.slump += math.Max(-slumpRate*dt, math.Min(slumpRate*dt, want-r.slump))
}

// weakSpot gives where a body's weak spot is.
func weakSpot(f *figure.Figure) [3]float64 {
	for _, name := range weakSpots {
		if m, ok := f.Bone(name); ok {
			return m.Origin()
		}
	}
	return [3]float64{float64(f.X), float64(f.Y) + f.Model.Kind.Tall/2, float64(f.Z)}
}

// showBreak shows a staggered creature's burst, light and star, now in
// server seconds.
func (g *game) showBreak(id int, b *beast, f *figure.Figure, now float64) {
	r := &b.reel
	if b.fading || r.left <= 0 {
		return
	}
	at := weakSpot(f)
	high := b.kind.Tall * float64(f.Scale)
	burst := func(field, name string, due *float64) {
		if *due == 0 || now < *due {
			return
		}
		if now-*due < breakFresh {
			g.thrown.BurstFor(id, field, name, impact.HitSeed(int64(id), int64(math.Round(*due*1000))), at, [3]float64{0, 1, 0}, impact.ClearOf(high))
		}
		*due = 0
	}
	burst("vfx", "poise_break", &r.brokeAt)
	burst("cue", "glint", &r.starAt)
	much := 0.85
	if !g.settings.ReducedMotion {
		much += 0.15 * math.Sin(now*2*math.Pi*1.5)
		if r.left < slumpEnds { // two blinks
			much = 0.5 + 0.5*math.Cos(2*2*math.Pi*r.left/slumpEnds)
		}
	}
	much *= math.Min(1, r.left/(slumpEnds/2))
	ahead := impact.ClearOf(high)
	g.weak = append(g.weak,
		glow.Halo{At: at, Radius: 0.2 * high, Ahead: ahead, Colour: [3]uint8{friendGold.R, friendGold.G, friendGold.B}, Strength: 0.5 * much},
		glow.Halo{At: at, Radius: 0.075 * high, Ahead: ahead, Colour: [3]uint8{partCream.R, partCream.G, partCream.B}, Strength: 0.8 * much})
}
