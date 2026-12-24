package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A step the whole server hears of (quest.Step.TellAll, proto.QuestTold,
// #470): its set piece says what everybody reads, hears and sees
// (quest.StageTold). As the Spire's bell has its song back, a ring of gold
// light goes out over the Keep, and from then on the bell is heard.

const (
	// ringTime is how long the ring of light goes out, in seconds, and
	// toldWide how far, in blocks.
	ringTime = 7.0
	toldWide = 420.0
)

// goldRing is a ring of light that goes out.
type goldRing struct {
	at   [3]float64
	from float64 // when it began, by the quests' age
}

// told gives what a step of a quest tells the whole server, or nil.
func (g *game) told(id, step string) *quest.StageTold {
	b := g.questBook()
	q := b.Quest(id)
	if q == nil {
		return nil
	}
	i := q.Step(step)
	if i < 0 || !q.Steps[i].TellAll {
		return nil
	}
	if st := b.Stage(q.SceneOf(i)); st != nil {
		return st.Told
	}
	return nil
}

// hearTold takes that a step everybody hears of was done. With no time it
// was done before: nothing shows, and what lasts of it is so.
func (g *game) hearTold(e proto.QuestTold) {
	t := g.told(e.Quest, e.Step)
	if t == nil {
		return
	}
	q := &g.quests
	if t.Lasts != "" {
		if q.lasts == nil {
			q.lasts = map[string]bool{}
		}
		q.lasts[t.Lasts] = true
	}
	if e.At == 0 {
		return
	}
	g.say(t.Line)
	if at, ok := g.keepSpot(t.At); ok {
		q.ring = goldRing{at, q.age}
	}
}

// keepSpot gives a place in the Keep in the land's blocks.
func (g *game) keepSpot(at *[3]float64) ([3]float64, bool) {
	if at == nil || g.at.realm != proto.Land {
		return [3]float64{}, false
	}
	if _, _, _, _, ok := g.land.KeepFar(); !ok {
		return [3]float64{}, false
	}
	x, y, z := g.land.KeepOrigin()
	return [3]float64{float64(x) + at[0], float64(y) + at[1], float64(z) + at[2]}, true
}

// stillMute says whether a sound of the land is not to be heard yet: a quest
// of the game gives it back to everybody, and nobody has done it.
func (g *game) stillMute(event string) bool {
	if g.quests.lasts[event] {
		return false
	}
	b := g.questBook()
	for _, q := range b.Quests {
		for i := range q.Steps {
			if !q.Steps[i].TellAll {
				continue
			}
			if st := b.Stage(q.SceneOf(i)); st != nil && st.Told != nil && st.Told.Lasts == event {
				return true
			}
		}
	}
	return false
}

// toldHeard hears a step everybody hears of: from its place, and one who is
// too far for that, or in another world, still hears it.
func (d *director) toldHeard(g *game, e proto.QuestTold) {
	t := g.told(e.Quest, e.Step)
	if t == nil || t.Cue == "" || e.At == 0 {
		return
	}
	pos := d.ears
	if at, ok := g.keepSpot(t.At); ok {
		pos = at
		if far := dist(at, d.ears); far > toldNear {
			for k := range pos {
				pos[k] = d.ears[k] + (at[k]-d.ears[k])*toldNear/far
			}
		}
	}
	d.stamped(g, t.Cue, pos, e.At)
}

// toldNear is the farthest off such a sound is heard from, in blocks.
const toldNear = 120.0

// ringNow gives the ring of light as it is now: its middle, how wide it is
// and how bright, from 0 to 1.
func (q *questTold) ringNow() (at [3]float64, wide, share float64) {
	t := (q.age - q.ring.from) / ringTime
	if q.ring.from == 0 || t < 0 || t >= 1 {
		return at, 0, 0
	}
	return q.ring.at, toldWide * (1 - (1-t)*(1-t)), 1 - t
}

// drawGoldRing draws the ring of light. It writes no depth: call it with the
// light of the quests.
func drawGoldRing(at [3]float64, wide, share float64) {
	const parts = 96
	ink := func(a float64) rl.Color { return rl.NewColor(0xFF, 0xC8, 0x64, uint8(255*a*share)) }
	p := func(i int, r, up float64) rl.Vector3 {
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / parts)
		return rl.NewVector3(float32(at[0]+cos*r), float32(at[1]+up), float32(at[2]+sin*r))
	}
	// A band that stands, brightest in its middle, seen from both sides.
	for i := range parts {
		for _, b := range [...]struct{ low, high, a float64 }{{-7, 7, 0.25}, {-3, 3, 0.35}, {-1, 1, 0.8}} {
			a, c, d, e := p(i, wide, b.low), p(i+1, wide, b.low), p(i+1, wide, b.high), p(i, wide, b.high)
			for _, t := range [...][3]rl.Vector3{{a, c, d}, {a, d, e}, {a, d, c}, {a, e, d}} {
				rl.DrawTriangle3D(t[0], t[1], t[2], ink(b.a))
			}
		}
	}
}
