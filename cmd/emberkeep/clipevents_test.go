package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// marksFor gives a kind's attack clip bone marks for one test.
func marksFor(t *testing.T, k *creature.Kind, marks ...creature.BoneMark) {
	t.Helper()
	was := k.AttackClip.Marks
	k.AttackClip.Marks = marks
	t.Cleanup(func() { k.AttackClip.Marks = was })
}

// lunger is a game with a hound that starts its lunge at 2 s, by the
// server's clock and the game's, and what moves the game on to a time.
func lunger(t *testing.T, events script) (*game, func(at float64) *figure.Figure) {
	t.Helper()
	creatureModelsForTest(t)
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	s := append(script{
		{1, []proto.Event{proto.Thing{ID: 8, Kind: proto.Cinderhound, Pos: feet, Yaw: 1, Health: 50, Most: 50}}},
		{2, []proto.Event{lungeAt(2, 1.1)}},
	}, events...)
	return g, func(at float64) *figure.Figure {
		bodies, _ := s.play(g, &clock, at)
		if len(bodies) == 0 {
			return nil
		}
		return bodies[0]
	}
}

func lungeAt(start, facing float64) proto.Event {
	a := creature.EmberLunge
	return proto.WindUp{ID: 8, Attack: a.ID, Form: proto.Strip, At: [3]float64{90, 11, 90}, Facing: facing, Length: a.Length, Width: a.Width, Start: start, WindUp: a.WindUp}
}

const justAfter = 1e-6

func closeTo(a, b [3]float64, within float64) bool {
	return math.Hypot(math.Hypot(a[0]-b[0], a[1]-b[1]), a[2]-b[2]) <= within
}

// glints counts the glints started: each has one sparkle.
func glints(g *game) (n int, last [3]float64) {
	for _, m := range g.thrown.Motes() {
		if m.Kind == "sparkle" {
			n, last = n+1, m.Pos
		}
	}
	return n, last
}

func TestABoneMarkStartsOnceAtItsTimeAndPlace(t *testing.T) {
	marksFor(t, creature.Cinderhound, creature.BoneMark{At: 0, Cue: "glint", Bone: "head"},
		creature.BoneMark{At: 0.7, Cue: "glint", Bone: "jaw"}, creature.BoneMark{At: 2.6, Cue: "glint", Bone: "jaw"})
	g, to := lunger(t, nil)
	to(1.99)
	if n, _ := glints(g); n != 0 {
		t.Fatal("a mark started before the attack")
	}
	for i, at := range []float64{2, 2.05, 2.3, 2.69} {
		to(at)
		if n, _ := glints(g); n != 1 {
			t.Fatalf("frame %d: %d marks started, want the one at 0 ms", i, n)
		}
	}
	who := to(2.7 + justAfter)
	n, at := glints(g)
	jaw, _ := who.Where("jaw")
	head, _ := who.Where("head")
	if n != 2 || !closeTo(at, jaw, 1e-3) || closeTo(at, head, 0.05) {
		t.Errorf("%d marks, the last at %v; the jaw is at %v", n, at, jaw)
	}
	if closeTo(jaw, [3]float64{90, 11, 90}, 0.3) {
		t.Error("the jaw is where the hound's feet are: the test shows nothing")
	}
	for _, at := range []float64{2.7 + justAfter, 2.71, 3, 3.5, 4, 4.5} {
		to(at)
	}
	// The clip's last moment comes in the frame that ends the attack.
	if n, _ := glints(g); n != 2 {
		t.Fatalf("%d marks before the end", n)
	}
	to(4.61)
	if n, _ := glints(g); n != 3 {
		t.Errorf("%d marks after the end, want the last too", n)
	}
	to(4.62)
	if n, _ := glints(g); n != 3 {
		t.Errorf("a mark started twice")
	}
}

// A frame that comes a little late starts the mark where the bone was at
// its time, and one that comes far too late leaves it out.
func TestALateFrameStartsItsMarksOnce(t *testing.T) {
	marksFor(t, creature.Cinderhound, creature.BoneMark{At: 0.7, Cue: "glint", Bone: "jaw"})
	g, to := lunger(t, nil)
	to(2.6)
	// A turn depends on frame time. Give herd the full elapsed time
	// instead of script.play's fixed 1/60 second.
	bodies, _ := g.herd(2.7+justAfter, 0.1+justAfter)
	jaw, _ := bodies[0].Where("jaw")
	g, to = lunger(t, nil)
	to(2.6)
	bodies, _ = g.herd(2.78, 0.18)
	now, _ := bodies[0].Where("jaw")
	if n, at := glints(g); n != 1 || !closeTo(at, jaw, 0.02) || closeTo(now, jaw, 0.1) {
		t.Errorf("80 ms late: %d marks at %v, want one at %v (the jaw is at %v now)", n, at, jaw, now)
	}
	g, to = lunger(t, nil)
	to(2.6)
	to(2.7 + marksLate + 0.01) // the window was held, or the player came late
	to(3)
	if n, _ := glints(g); n != 0 {
		t.Errorf("far too late, %d marks started", n)
	}
}

func TestMarksOfACancelledAndOfASecondAttack(t *testing.T) {
	marksFor(t, creature.Cinderhound, creature.BoneMark{At: 0.7, Cue: "glint", Bone: "jaw"})
	g, to := lunger(t, script{{2.5, []proto.Event{proto.Cancelled{ID: 8, At: 2.5}}}})
	for at := 2.0; at < 5; at += 1.0 / 60 {
		to(at)
	}
	if n, _ := glints(g); n != 0 {
		t.Errorf("cancelled in its wind-up, %d marks started", n)
	}
	g, to = lunger(t, script{{2.65, []proto.Event{proto.Vanished{ID: 8, At: 2.65, Fade: true}}}})
	for at := 2.0; at < 5; at += 1.0 / 60 {
		to(at)
	}
	if n, _ := glints(g); n != 0 {
		t.Errorf("defeated, %d marks started", n)
	}
	g, to = lunger(t, script{{5, []proto.Event{lungeAt(5, 0)}}})
	for at := 2.0; at < 8; at += 1.0 / 60 {
		to(at)
	}
	if n, _ := glints(g); n != 2 {
		t.Errorf("two attacks started %d marks, want one each", n)
	}
}

// The Old Rootmother's slam plays her sweep's clip stretched: its marks
// come at the stretched times, where the bone is drawn then.
func TestAStretchedClipsMarksStretch(t *testing.T) {
	creatureModelsForTest(t)
	k := creature.Named("old_rootmother")
	c, a := k.AttackClip, creature.RootSlam
	bone := k.Rig.Bones[len(k.Rig.Bones)-1].Name
	at := c.WindUp + 0.3
	marksFor(t, k, creature.BoneMark{At: c.WindUp / 2, Cue: "glint", Bone: bone}, creature.BoneMark{At: at, Cue: "glint", Bone: bone})
	g := fighter()
	var clock float64
	g.wall = func() float64 { return clock }
	feet := [3]float64{90, 11, 90}
	const windUp = 2.0 // longer than its own
	s := script{
		{1, []proto.Event{proto.Thing{ID: 8, Kind: proto.OldRootmother, Pos: feet, Yaw: 1, Health: 50, Most: 50}}},
		{2, []proto.Event{proto.WindUp{ID: 8, Attack: a.ID, Form: proto.Circle, At: [3]float64{94, 11, 90}, Radius: 2, Start: 2, WindUp: windUp}}},
	}
	s.play(g, &clock, 2.95)
	if n, _ := glints(g); n != 0 {
		t.Fatal("the first mark came before its stretched time")
	}
	bodies, _ := s.play(g, &clock, 3+justAfter)
	want, _ := bodies[0].Where(bone)
	if n, got := glints(g); n != 1 || !closeTo(got, want, 1e-3) {
		t.Errorf("half way through the wind-up: %d marks at %v, want one at %v", n, got, want)
	}
	due := 2 + windUp + 0.3*(a.RecoverEnd-a.WindUp)/(c.Length()-c.WindUp)
	s.play(g, &clock, due-0.01)
	if n, _ := glints(g); n != 1 {
		t.Error("the second mark came early")
	}
	bodies, _ = s.play(g, &clock, due+justAfter)
	want, _ = bodies[0].Where(bone)
	if n, got := glints(g); n != 2 || !closeTo(got, want, 1e-3) {
		t.Errorf("after the hit: %d marks at %v, want two, the last at %v", n, got, want)
	}
}

func TestLateMarkUsesTurnAtMarkTime(t *testing.T) {
	marksFor(t, creature.Cinderhound, creature.BoneMark{At: 0.01, Cue: "glint", Bone: "jaw"})
	run := func(dt float64) (*figure.Figure, [3]float64) {
		g, to := lunger(t, nil)
		to(2)
		bodies, _ := g.herd(2+dt, dt)
		n, at := glints(g)
		if n != 1 {
			t.Fatalf("got %d glints", n)
		}
		return bodies[0], at
	}
	onTime, _ := run(0.01 + justAfter)
	want, _ := onTime.Where("jaw")
	_, got := run(0.1)
	if !closeTo(got, want, 1e-4) {
		t.Errorf("late mark at %v, want jaw at %v", got, want)
	}
}

func TestMarkExactlyAtRecoveryEnd(t *testing.T) {
	marksFor(t, creature.Cinderhound, creature.BoneMark{At: 2.6, Cue: "glint", Bone: "jaw"})
	g, to := lunger(t, nil)
	to(2)
	to(4.6)
	if n, _ := glints(g); n != 1 {
		t.Errorf("at 4.6 got %d glints", n)
	}
}
