package main

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dragon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The dragon in a set piece (#473): the set piece's file says where it lies
// and how it is from step to step (quest.StageDragon), and here it breathes,
// has its bad dream, opens its arms and pats. The game is each keeper's own:
// friends on the same step see the same. Nothing here is a foe, and nothing a
// keeper does wakes it.

// dragonTold is what the game knows of the dragon where the keeper is.
type dragonTold struct {
	scene string
	quest string
	step  int
	now   quest.DragonMove
	once  string  // the movement that goes first, as a step was done
	since float64 // when that began, by the quests' age
	begun float64 // when the keeper came to it
	dim   float64 // how much of the fire's light there is
	taps  int     // of the keeper on the egg, that wait for an answer
	tapAt float64 // when the last was
	egg   []eggMove
}

// eggMove is a movement of the egg at a time.
type eggMove struct {
	at   float64
	move string
}

const (
	eggWaits  = 1.7  // how long the egg listens before it taps back
	eggEvery  = 0.55 // between its taps
	eggMost   = 5
	dreamDim  = 0.42 // the fire's light in the bad dream
	breathFor = 7.5  // eight breaths a minute, as it sleeps
)

// dragonStage gives the set piece the keeper is in if a dragon is in it.
func (g *game) dragonStage() *quest.Stage {
	if g.at.realm != proto.Scene || g.busy() {
		return nil
	}
	if st := g.questBook().Stage(g.at.scene); st != nil && st.Dragon != nil {
		return st
	}
	return nil
}

// dragonOf gives the quest that plays in a set piece, and the keeper's step.
func (g *game) dragonOf(st *quest.Stage) (*quest.Quest, int) {
	for _, q := range g.questBook().Quests {
		for i := range q.Steps {
			if q.SceneOf(i) != st.ID {
				continue
			}
			if e, ok := g.quests.journal.Quest(q.ID); ok && !e.Done {
				return q, q.Step(e.Step)
			}
			break
		}
	}
	return nil, -1
}

// passDragon moves what the game knows of the dragon on by dt seconds.
func (g *game) passDragon(dt float64) {
	d, age := &g.quests.dragon, g.quests.age
	st := g.dragonStage()
	if st == nil {
		*d = dragonTold{}
		return
	}
	q, step := g.dragonOf(st)
	if q == nil || step < 0 {
		return
	}
	if d.scene != st.ID || d.quest != q.ID {
		*d = dragonTold{scene: st.ID, quest: q.ID, step: step, begun: age, dim: 1}
		d.now = st.Dragon.For(q, step)
	}
	if step != d.step {
		d.once, d.since = d.now.Done, age
		d.step, d.now = step, st.Dragon.For(q, step)
	}
	if d.once != "" && age-d.since >= dragon.Seconds(d.once) {
		d.once = ""
	}
	want := 1.0
	if d.move() == dragon.Stir {
		want = dreamDim
	}
	d.dim += (want - d.dim) * (1 - math.Exp(-1.6*dt))
	if d.taps > 0 && age-d.tapAt >= eggWaits {
		for i := range min(d.taps, eggMost) {
			d.egg = append(d.egg, eggMove{age + float64(i)*eggEvery, dragon.EggTap})
		}
		d.taps = 0
	}
	if len(d.egg) > 12 {
		d.egg = d.egg[len(d.egg)-12:]
	}
}

// move gives how the dragon is now.
func (d *dragonTold) move() string {
	if d.once != "" {
		return d.once
	}
	return d.now.Move
}

// tapEgg is a tap of the keeper on the egg.
func (g *game) tapEgg() {
	d := &g.quests.dragon
	d.taps, d.tapAt = d.taps+1, g.quests.age
	if at, ok := g.eggAt(); ok {
		g.quests.cues.sounds = append(g.quests.cues.sounds, soundAt{"quests.egg_tap", at})
	}
}

// eggAt gives where the egg is.
func (g *game) eggAt() (at [3]float64, ok bool) {
	st := g.dragonStage()
	if st == nil {
		return at, false
	}
	for _, p := range g.quests.props {
		if p.Prop == st.Dragon.Egg {
			return up(p.Pos, 2.5), true
		}
	}
	return at, false
}

// eggOffer lets a keeper tap on the egg as often as they like, once the step
// that asked for it is done: it taps back as often.
func (g *game) eggOffer(offer func(at [3]float64, reach float64, h questHere)) {
	st := g.dragonStage()
	if st == nil {
		return
	}
	q, step := g.dragonOf(st)
	if q == nil {
		return
	}
	for _, p := range g.quests.props {
		if p.Prop != st.Dragon.Egg || p.Quest != q.ID {
			continue
		}
		for i := range q.Steps {
			if u := q.Steps[i].Use; u != nil && u.Prop == p.Prop && step > i {
				offer(p.Pos, g.thingReach(p), questHere{word: "Tap on the egg", do: g.tapEgg})
			}
		}
	}
}

// ofDragon says whether a prop is one the dragon's own picture shows.
func (g *game) ofDragon(prop string) bool {
	st := g.dragonStage()
	return st != nil && prop != "" && (prop == st.Dragon.Egg || prop == st.Dragon.Corner)
}

// dragonShown is the dragon for this frame.
type dragonShown struct {
	stage string
	at    [3]float64
	yaw   float64
	move  string
	egg   []eggMove
	loose bool
	dim   float32
	t     float64
	still bool
	fine  bool // the finer voxels: not with Detail off
}

// dragonNow gives the dragon to draw, or nil. It is made as soon as the
// keeper's next step is by it: its voxels take a second or two.
func (g *game) dragonNow() *dragonShown {
	book, d := g.questBook(), &g.quests.dragon
	fine := g.settings.detailQuality() != detail.Off
	st := g.dragonStage()
	if st == nil {
		o, ok := g.objective()
		if !ok {
			return nil
		}
		i := o.quest.Step(o.step.ID)
		for _, k := range [2]int{i, i + 1} {
			if k < len(o.quest.Steps) && st == nil {
				if s := book.Stage(o.quest.SceneOf(k)); s != nil && s.Dragon != nil {
					st = s
				}
			}
		}
		if st == nil {
			return nil
		}
		return &dragonShown{stage: st.ID, at: st.Dragon.At, yaw: st.Dragon.Yaw * math.Pi / 180, fine: fine}
	}
	out := &dragonShown{stage: st.ID, at: st.Dragon.At, yaw: st.Dragon.Yaw * math.Pi / 180, move: d.move(), egg: d.egg, dim: float32(d.dim), t: g.quests.age, still: g.settings.ReducedMotion, fine: fine}
	if out.move == "" {
		out.move, out.dim = dragon.Sleep, 1
	}
	for _, p := range g.quests.props {
		if p.Prop == st.Dragon.Corner && p.State == proto.PropHere {
			out.loose = true
		}
	}
	return out
}

// dragonScene is the dragon as the view keeps it.
type dragonScene struct {
	view  *dragonView
	stage string
	move  string
	last  float64 // the time of the last frame
	egged float64 // of the last movement of the egg that began
}

func (s *dragonScene) unload() {
	s.view.unload()
	*s = dragonScene{}
}

// tend makes, moves and lets go of the dragon.
func (s *dragonScene) tend(w *dragonShown) {
	if w == nil || w.stage != s.stage {
		s.unload()
	}
	if w == nil {
		return
	}
	if s.view == nil {
		s.view, s.stage, s.last = newDragonView(w.at, w.yaw, w.fine), w.stage, w.t
	}
	if w.move == "" {
		return // not there yet
	}
	if w.move != s.move {
		s.view.dragon.Play(w.move)
		s.move = w.move
	}
	for _, e := range w.egg {
		if e.at > s.egged && e.at <= w.t {
			s.view.egg.Play(e.move)
			s.egged = e.at
		}
	}
	s.view.egg.Loose = w.loose
	s.view.Fire = w.dim
	k := 0.62 + 0.38*w.dim
	s.view.Light = [3]float32{0.66 * k, 0.60 * k, 0.55 * k}
	s.view.update(min(max(w.t-s.last, 0), 0.1))
	s.last = w.t
}

// report is a line of a -bench where the dragon is.
func (s *dragonScene) report() string {
	if s.view == nil {
		return ""
	}
	return fmt.Sprintf("the dragon was drawn whole in %d frames, those before the measuring too\n", s.view.drawn)
}

// drawDragon draws the dragon, its egg and the Heartfire in its arms. Call it
// in the 3D view, with the solid things.
func (s *scene) drawDragon(w questShown, eye, ahead [3]float64, aspect float64, f fog) {
	d := &s.quest.dragon
	d.tend(w.dragon)
	if w.dragon == nil || w.dragon.move == "" {
		return
	}
	d.view.draw(eye, ahead, aspect, f)
}

// heartfire gives the fire in the dragon's arms: its foot, and the body it is
// drawn as.
func (d *dragonShown) heartfire() questBody {
	at := d.place(dragon.FireAt)
	b := questBody{name: "quest_heartfire", at: at, times: 1.75}
	if !d.still {
		b.times *= 1 + 0.02*math.Sin(d.t*2.3) + 0.012*math.Sin(d.t*5.1)
		b.turn = 0.05 * math.Sin(d.t*0.7)
	}
	return b
}

// place gives a place of the dragon's own (docs/dragon.md) in the set piece.
func (d *dragonShown) place(p [3]float64) [3]float64 {
	s, c := math.Sincos(d.yaw)
	return [3]float64{d.at[0] + s*p[0] + c*p[2], d.at[1] + p[1], d.at[2] - c*p[0] + s*p[2]}
}

// dragonLight is the warm light that stands over the fire, for the glow pass.
func (d *dragonShown) dragonLight() (at [3]float64, size float32, share float64) {
	return up(d.place(dragon.FireAt), 4), 16, 0.34 * float64(d.dim)
}

// hearDragon is its breath, and what the egg does.
func (d *director) hearDragon(g *game) {
	t := &g.quests.dragon
	h := &d.dragonHeard
	st := g.dragonStage()
	if st == nil || t.scene == "" {
		*h = dragonHeard{}
		return
	}
	age, m := g.quests.age, t.move()
	at := [3]float64{st.Dragon.At[0], st.Dragon.At[1] + 5, st.Dragon.At[2]}
	if (m == dragon.Sleep || m == dragon.SleepOpen) && age >= h.breath {
		d.cue("quests.dragon_breath", at)
		h.breath = age + breathFor
	}
	egg, ok := g.eggAt()
	for _, e := range t.egg {
		if ok && e.at > h.egg && e.at <= age {
			if e.move == dragon.EggTap {
				d.cue("quests.egg_tap", egg)
			} else {
				d.cue("quests.egg_wobble", egg)
			}
			h.egg = e.at
		}
	}
	if ok && dist(egg, d.ears) < 18 && (m == dragon.SleepOpen || m == dragon.Pat) {
		d.out.Loop("quest egg", "quests.egg_warm", egg, 1)
	}
}

type dragonHeard struct{ breath, egg float64 }
