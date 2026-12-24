package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// The cues of the quests (#473, internal/questprop/cues.go): who sings when,
// with the picture of the line over their head for who cannot hear it, and
// rings of warm light. They come with the keeper's own steps.

// soundAt is a sound the director is to play. A nil place is the keeper's.
type soundAt struct {
	event string
	at    [3]float64
}

// cueOn is a cue that has begun.
type cueOn struct {
	questprop.Cue
	quest string
	from  float64 // when it comes, by the quests' age
	did   bool    // its sound and look are done
}

// questCues is what the game keeps of them.
type questCues struct {
	quest, step string
	world       int // the world the step was seen in
	on          []cueOn
	done        map[questThing]bool // the props that were done a moment ago
	sounds      []soundAt
}

const (
	cueRing  = 2.6  // how long a ring takes to widen, in seconds
	cueApart = 0.9  // between two of them
	cueNear  = 7.0  // how far off at most a picture over a head hangs, in blocks
	cueLate  = 0.25 // a sound this late is not heard: the game stood still
)

// here says whether the step the keeper is on is seen where they are.
func (g *game) stepIsHere(o objective) bool {
	in := o.quest.SceneOf(o.quest.Step(o.step.ID))
	if in != "" {
		return g.at.realm == proto.Scene && g.at.scene == in
	}
	return g.at.realm != proto.Scene
}

// beginCues begins those of a step that begin so.
func (g *game) beginCues(q *quest.Quest, step, on string, spot int) {
	c := &g.quests.cues
	for _, u := range questprop.BuiltCues()[q.ID] {
		if u.Step == step && u.On == on && (u.Spot == 0 || u.Spot == spot) && u.Mood == "" {
			c.on = append(c.on, cueOn{Cue: u, quest: q.ID, from: g.quests.age + u.After})
		}
	}
}

// passCues begins and ends them.
func (g *game) passCues() {
	q := &g.quests
	c := &q.cues
	if g.busy() {
		return
	}
	o, ok := g.objective()
	id, step := "", ""
	if ok {
		id, step = o.quest.ID, o.step.ID
	}
	talks := ok && talkStep(o) != ""
	// Of talks in any order it is the one that is open.
	if talks && g.talkOpen() && q.talk.of.Quest == id {
		for _, s := range g.openSteps(o) {
			if s.Talk != nil && s.Talk.Talk == q.talk.of.Talk {
				step = s.ID
			}
		}
	}
	if id != c.quest || step != c.step || c.world != g.entered {
		if (id != c.quest || step != c.step) && c.quest != "" {
			if was := g.questBook().Quest(c.quest); was != nil {
				if e, taken := q.journal.Quest(was.ID); taken && (e.Done || e.Step != c.step) {
					g.beginCues(was, c.step, questprop.CueDone, 0)
				}
			}
		}
		if ok && !g.stepIsHere(o) || talks && !(g.talkOpen() && q.talk.of.Quest == id) {
			if id != c.quest || step != c.step {
				c.quest, c.step, c.world = id, step, -1
			}
		} else {
			c.quest, c.step, c.world = id, step, g.entered
			if ok {
				g.beginCues(o.quest, step, "", 0)
			}
		}
	}
	// The things of the step that are done now, and were not.
	for at, p := range q.props {
		is := p.State == proto.PropDone
		was, known := c.done[at]
		if is && known && !was {
			if of := g.questBook().Quest(at.quest); of != nil {
				g.beginCues(of, g.stepOfThing(of, at.prop, id, step), at.prop, at.spot)
			}
		}
		if c.done == nil {
			c.done = map[questThing]bool{}
		}
		c.done[at] = is
	}
	left := c.on[:0]
	for _, u := range c.on {
		if q.age >= u.from && !u.did {
			u.did = true
			at, placed := g.cueAt(u.Cue)
			if !placed && (u.Who != "" || u.At != nil) {
				continue // it is in another world
			}
			if u.Sound != "" && q.age-u.from < cueLate {
				if !placed {
					at = g.player.Pos
					at[1] += 3
				}
				c.sounds = append(c.sounds, soundAt{u.Sound, at})
			}
			if u.Look && placed && len(q.people.look) == 0 {
				q.people.look, q.people.lookAge, q.people.lookEach, q.people.lookFrom = [][3]float64{at}, 0, lookEach, g.player.Pos
			}
		}
		if q.age < u.from+max(u.Seconds, cueRing+cueApart*float64(len(u.Rings))) {
			left = append(left, u)
		}
	}
	c.on = left
}

// stepOfThing gives the step of a quest a thing was done in: the one the
// keeper is on, or the one before when that was its last.
func (g *game) stepOfThing(q *quest.Quest, prop, id, step string) string {
	n := len(q.Steps)
	if q.ID == id {
		n = q.Step(step)
	}
	for i := min(n, len(q.Steps)-1); i >= 0 && i >= n-1; i-- {
		if questWants(&q.Steps[i], prop) {
			return q.Steps[i].ID
		}
	}
	return step
}

// cueAt gives where a cue is: over a head, or at its place.
func (g *game) cueAt(u questprop.Cue) (at [3]float64, ok bool) {
	switch {
	case u.Who != "":
		return g.bubbleAt(u.Who)
	case u.At != nil:
		return g.placeOf(*u.At)
	}
	return at, false
}

// cueMood gives the music's mood of the quest the keeper follows, or "".
func (g *game) cueMood() string {
	o, ok := g.objective()
	if !ok {
		return ""
	}
	n := o.quest.Step(o.step.ID)
	for _, u := range questprop.BuiltCues()[o.quest.ID] {
		if u.Mood != "" && g.stepIsHere(o) && n >= o.quest.Step(u.Step) && (u.Until == "" || n < o.quest.Step(u.Until)) {
			return u.Mood
		}
	}
	return ""
}

// cueRingShown is a ring of a cue as it is now.
type cueRingShown struct {
	at          [3]float64
	wide, share float64
}

// addCues puts the pictures and the rings in what is shown.
func (g *game) addCues(out *questShown) {
	q := &g.quests
	for _, u := range q.cues.on {
		at, ok := g.cueAt(u.Cue)
		t := q.age - u.from
		if !ok || t < 0 {
			continue
		}
		if u.Piece != "" && t < u.Seconds {
			times := max(u.Times, 1)
			p := up(at, 1.2+0.4*times)
			if u.Who != "" {
				// The giants sit close and lean over one another: it hangs
				// before them all, on the line to who sings.
				p = up(at, 1)
				if eye := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}; dist(eye, p) > cueNear {
					k := cueNear / dist(eye, p)
					times *= k * 1.7
					for a := range p {
						p[a] = eye[a] + (p[a]-eye[a])*k
					}
				}
			}
			if !out.still {
				times *= min(1, t/0.3, (u.Seconds-t)/0.3)
				p[1] += 0.12 * math.Sin(q.age*2.2)
			}
			turn := math.Atan2(float64(g.cam.X)-p[0], float64(g.cam.Z)-p[2])
			if u.At != nil && u.Who == "" {
				turn = 0 // it is where it belongs
				if u.Seconds > 10 {
					turn = math.Atan2(float64(g.cam.X)-p[0], float64(g.cam.Z)-p[2])
				} else {
					p = at
				}
			}
			out.bodies = append(out.bodies, questBody{name: u.Piece, at: p, turn: turn, times: max(times, 0.01)})
			out.lit = append(out.lit, p)
		}
		for i, wide := range u.Rings {
			r := (t - cueApart*float64(i)) / cueRing
			if r <= 0 || r >= 1 {
				continue
			}
			out.rings = append(out.rings, cueRingShown{at, wide * (1 - (1-r)*(1-r)), 0.8 * (1 - r)})
		}
	}
}

// drawCueRing draws a thin ring that lies flat: the light of a hum.
func drawCueRing(r cueRingShown) {
	const parts = 48
	p := func(i int, w float64) rl.Vector3 {
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / parts)
		return rl.NewVector3(float32(r.at[0]+cos*w), float32(r.at[1]+0.1), float32(r.at[2]+sin*w))
	}
	for _, b := range [...]struct{ in, out, a float64 }{{0.72, 1, 0.25}, {0.88, 1, 0.55}} {
		c := rl.NewColor(0xFF, 0xD2, 0x7C, uint8(255*b.a*max(0, min(1, r.share))))
		for i := range parts {
			a, d, e, f := p(i, r.wide*b.in), p(i, r.wide*b.out), p(i+1, r.wide*b.out), p(i+1, r.wide*b.in)
			for _, t := range [...][3]rl.Vector3{{a, d, e}, {a, e, f}, {a, e, d}, {a, f, e}} {
				rl.DrawTriangle3D(t[0], t[1], t[2], c)
			}
		}
	}
}

// hearCues plays what the cues ask for.
func (d *director) hearCues(g *game) {
	for _, s := range g.quests.cues.sounds {
		d.cue(s.event, s.at)
	}
	g.quests.cues.sounds = g.quests.cues.sounds[:0]
	d.hearDragon(g)
}
