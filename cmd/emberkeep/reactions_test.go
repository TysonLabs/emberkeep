package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// ring is a game with one creature in it, 100 of 100, on a clock the test
// moves. The server's clock and the game's are the same.
type ring struct {
	*game
	t     *testing.T
	clock float64
}

func ringWith(t *testing.T, kind int) *ring {
	creatureModelsForTest(t)
	r := &ring{game: fighter(), t: t, clock: 100}
	r.wall = func() float64 { return r.clock }
	r.sclock = serverClock{known: true}
	r.sees(proto.Thing{ID: 5, Kind: kind, Pos: [3]float64{96, 11, 90}, Health: 100, Most: 100})
	r.herd(r.clock, 1.0/60)
	return r
}

// at gives the creature as it is drawn at a time, or nil when it is gone.
func (r *ring) at(clock float64) *figure.Figure {
	r.t.Helper()
	dt := clock - r.clock
	r.clock = clock
	bodies, _ := r.herd(clock, dt)
	if len(bodies) == 0 {
		return nil
	}
	return bodies[0]
}

func (r *ring) blow(by, harm int) {
	r.game.hear([]proto.Event{proto.Hurt{ID: 5, By: by, Harm: harm, Health: r.things[5].health - harm}})
}

// off gives how far a body's bones are turned from another's, in radians,
// all together.
func off(a, b []float64) (sum float64) {
	for i := range a {
		sum += math.Abs(a[i] - b[i])
	}
	return sum
}

func turns(f *figure.Figure) (out []float64) {
	for _, bone := range f.Stance {
		for _, turn := range bone {
			out = append(out, turn.Angle)
		}
	}
	return out
}

// Whoever strikes it, a creature is white from the frame the blow is heard
// for 80 ms, also while this player's menu is open and its own time stands.
func TestABlowFlashesTheCreature(t *testing.T) {
	r := ringWith(t, proto.Sproutling)
	if f := r.at(100.1); f.Flash != 0 {
		t.Fatalf("unhurt it is drawn %v white", f.Flash)
	}
	r.blow(me+1, 10)
	if f := r.at(100.1); f.Flash != float32(impact.HitWhite(0)) || !(f.Flash > 0.5) {
		t.Errorf("in the frame of a friend's blow it is %v white", f.Flash)
	}
	if f := r.at(100.1 + impact.HitFlash - 0.01); f.Flash == 0 {
		t.Error("the flash ends before its time")
	}
	if f := r.at(100.1 + impact.HitFlash + 0.01); f.Flash != 0 {
		t.Error("the flash stays")
	}
	r.blow(me, 10)
	if f := r.at(r.clock + 0.01); f.Flash == 0 {
		t.Error("the player's own blow does not flash")
	}
}

func TestABlowMakesACreatureFlinch(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	was := turns(r.at(100.1))
	// Two blows in one batch, and only the second did harm.
	r.game.hear([]proto.Event{proto.Hurt{ID: 5, By: me, Harm: 0, Health: 100}, proto.Hurt{ID: 5, By: me + 1, Harm: 5, Health: 95}})
	if by := off(was, turns(r.at(100.14))); by < 0.3 {
		t.Errorf("40 ms after a blow it is %v off how it stood", by)
	}
	r.blow(me, 5) // so soon after, it is part of the same flinch
	if at := r.things[5].beast.flinchAt; at != 100.1 {
		t.Errorf("a quick second blow began the flinch again at %v", at)
	}
	if by := off(was, turns(r.at(100.1+creature.FlinchTime+0.01))); by > 0.1 {
		t.Errorf("after the flinch it is still %v off", by)
	}
	r.blow(me, 0)
	if r.at(100.5); r.things[5].beast.flinchAt == 100.36 {
		t.Error("a blow that did nothing makes it flinch")
	}
}

// In its wind-up a creature is not disturbed, and the flinch does not come
// after it. Once it has hit, it may flinch again.
func TestNoFlinchInAWindUp(t *testing.T) {
	for _, blowFirst := range []bool{false, true} {
		calm, hit := ringWith(t, proto.CrystalTrollBoss), ringWith(t, proto.CrystalTrollBoss)
		a := hit.things[5].beast.kind.Attack
		up := proto.WindUp{ID: 5, Attack: a.ID, Form: a.Form, At: hit.things[5].pos, Radius: 3, Length: 4, Width: 2, Arc: 1, Start: 100.05, WindUp: a.WindUp}
		blow := proto.Hurt{ID: 5, By: me, Harm: 5, Health: 95}
		calm.clock, hit.clock = 100.05, 100.05
		calm.game.hear([]proto.Event{up})
		if blowFirst {
			hit.game.hear([]proto.Event{blow, up})
		} else {
			hit.game.hear([]proto.Event{up, blow})
		}
		if hit.things[5].beast.wind == nil {
			t.Fatal("the attack was not taken")
		}
		for at := 100.06; at < 100.05+a.WindUp; at += 1.0 / 60 {
			c, h := calm.at(at), hit.at(at)
			if by := off(turns(c), turns(h)); by != 0 || c.Squash != h.Squash || c.Lift != h.Lift {
				t.Fatalf("%.2f s into its wind-up the blow moves it by %v", at-100.05, by)
			}
			if at < 100.05+a.WindUp-0.1 && at > 100.2 {
				hit.blow(me, 1)
			}
		}
		after := 100.05 + a.WindUp + 0.02
		if by := off(turns(calm.at(after)), turns(hit.at(after))); by != 0 {
			t.Errorf("a blow in the wind-up shows after it: %v", by)
		}
		hit.blow(me, 1)
		if by := off(turns(calm.at(after+0.05)), turns(hit.at(after+0.05))); by == 0 {
			t.Error("after its hit it does not flinch")
		}
	}
}

func TestACreatureWithAClipFallsBeforeItShrinks(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	long := creature.Named("goblin_scavenger").DeathClip().Length()
	stood := turns(r.at(100.1))
	r.game.hear([]proto.Event{proto.Hurt{ID: 5, By: me, Harm: 100, Health: 0}, proto.Vanished{ID: 5, At: 100.1, Fade: true}})
	puffs := len(r.thrown.Pieces())
	f := r.at(100.1 + long/2)
	if f == nil || f.Scale != 1 || off(stood, turns(f)) < 0.5 {
		t.Fatalf("half way through its fall it is %+v", f)
	}
	if len(r.thrown.Pieces()) != puffs {
		t.Error("the puffs rise before it shrinks")
	}
	f = r.at(100.1 + long + 0.05)
	lies := turns(f)
	if !(f.Scale > 0.5 && f.Scale < 1) {
		t.Errorf("50 ms after its fall its size is %v", f.Scale)
	}
	var end creature.Animator
	end.Kind = f.Model.Kind
	end.DieAt(long)
	s, _ := end.Stance(nil)
	if by := off(lies, turns(&figure.Figure{Stance: s})); by > 1e-9 {
		t.Errorf("as it shrinks it is %v off the last key", by)
	}
	if len(r.thrown.Pieces()) == puffs {
		t.Error("no puffs rise as it shrinks")
	}
	if over := r.overhead(); over[5] != nil {
		t.Error("its health still shows as it lies there")
	}
	if f := r.at(100.1 + long + 0.21); f != nil || r.things[5] != nil {
		t.Error("it does not go")
	}
}

// One with no clip shrinks at once, as with reduced motion.
func TestWithNoFallItShrinksAtOnce(t *testing.T) {
	for _, c := range []struct {
		kind  int
		still bool
	}{{proto.Sproutling, false}, {proto.GoblinScavenger, true}} {
		r := ringWith(t, c.kind)
		r.settings.ReducedMotion = c.still
		was := turns(r.at(100.1))
		r.blow(me, 10)
		if f := r.at(100.13); f.Flash == 0 || off(was, turns(f)) > 0.05 {
			t.Errorf("kind %d: a blow draws it %v white and %v off", c.kind, f.Flash, off(was, turns(f)))
		}
		r.game.hear([]proto.Event{proto.Vanished{ID: 5, At: 100.13, Fade: true}})
		if f := r.at(100.23); f == nil || !(f.Scale < 1) {
			t.Errorf("kind %d does not shrink at once", c.kind)
		}
		if r.at(100.34) != nil {
			t.Errorf("kind %d does not go", c.kind)
		}
	}
}

// Below half its health it wears its damaged look, and healed its own.
func TestTheDamagedLookFollowsTheHealth(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	b := r.things[5].beast
	if r.blow(me, 60); r.at(100.1).Look != "" {
		t.Error("a creature with no looks wears one")
	}
	b.kind.Looks = map[string]creature.Look{creature.DamagedLook: {}, creature.StaggeredLook: {}}
	t.Cleanup(func() { b.kind.Looks = nil })
	for _, c := range []struct {
		health    int
		staggered bool
		want      string
	}{{49, false, creature.DamagedLook}, {80, false, ""}, {30, false, creature.DamagedLook}, {30, true, creature.StaggeredLook}, {50, false, ""}} {
		until := 0.0
		if c.staggered {
			until = r.clock + 9
		}
		r.game.hear([]proto.Event{proto.Status{Thing: 5, What: proto.StatusStaggered, Until: until, At: r.clock}, proto.Thing{ID: 5, Kind: proto.GoblinScavenger, Pos: r.things[5].pos, Health: c.health, Most: 100}})
		if got := r.at(r.clock + 0.1).Look; got != c.want {
			t.Errorf("at %d of 100, staggered %v, it wears %q, want %q", c.health, c.staggered, got, c.want)
		}
	}
}

// sounds gives a creature's clip marks for a test.
func sounds(t *testing.T, c *creature.Clip, marks ...pose.SoundMark) {
	was := c.Sounds
	c.Sounds = marks
	t.Cleanup(func() { c.Sounds = was })
}

func times(heard []string, event string) (n int) {
	for _, h := range heard {
		if h == event {
			n++
		}
	}
	return n
}

// listens gives what is heard in one frame up to a time.
func (r *ring) listens() func(clock float64) []string {
	h := &heardList{t: r.t, loops: map[string]string{}}
	r.snd = newDirector(h)
	frame := func(clock float64) []string {
		dt := clock - r.clock
		r.at(clock)
		r.snd.hear(r.game, nil, r.volleyNow(nil), true, dt)
		return h.take()
	}
	frame(r.clock)
	return frame
}

func TestAnAttacksSoundMarks(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	k := r.things[5].beast.kind
	a, clip := k.Played(k.Attack)
	sounds(t, clip,
		pose.SoundMark{At: 0, Sound: "movement.roll"},
		pose.SoundMark{At: 0.1, Sound: "hits.pin"},
		pose.SoundMark{At: 0.15, Sound: "hits.pin"},
		pose.SoundMark{At: 0.2, Sound: "creatures.sproutling_windup"}, // what the game plays for it already
		pose.SoundMark{At: clip.Length(), Sound: "hits.shell"})
	frame := r.listens()
	wind := func(start float64) {
		r.game.hear([]proto.Event{proto.WindUp{ID: 5, Attack: a.ID, Form: a.Form, At: r.things[5].pos, Radius: 3, Length: 4, Width: 2, Arc: 1,
			Start: start, WindUp: 2 * a.WindUp}}) // twice as long as the clip's
	}
	r.clock = 101
	wind(101)
	got := frame(101)
	if times(got, "movement.roll") != 1 || times(got, "creatures.sproutling_windup") != 1 || times(got, "hits.pin") != 0 {
		t.Errorf("as it begins: %v", got)
	}
	if got := frame(101.19); times(got, "hits.pin") != 0 || times(got, "movement.roll") != 0 {
		t.Errorf("a stretched clip's mark comes too early, or twice: %v", got)
	}
	if got := frame(101.34); times(got, "hits.pin") != 2 {
		t.Errorf("a frame over two marks starts %d of them", times(got, "hits.pin"))
	}
	if got := frame(101.5); times(got, "hits.pin")+times(got, "creatures.sproutling_windup") != 0 {
		t.Errorf("heard twice: %v", got)
	}
	// The attack is over in the frame that reaches its last mark.
	end := 101 + a.RecoverEnd + a.WindUp
	frame(end - 0.05)
	if got := frame(end + 0.05); times(got, "hits.shell") != 1 {
		t.Errorf("the mark at its very end: %v", got)
	}
	// A cancelled one starts no more.
	wind(end + 1)
	frame(end + 1.1)
	r.game.hear([]proto.Event{proto.Cancelled{ID: 5, At: end + 1.1}})
	if got := frame(end + 1.4); slices.Contains(got, "hits.pin") {
		t.Errorf("a cancelled attack is still heard: %v", got)
	}
}

func TestAFlinchAndAFallAreHeard(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	k := r.things[5].beast.kind
	hurt, death := k.HurtClip(), k.DeathClip()
	sounds(t, hurt, pose.SoundMark{At: 0, Sound: "creatures.sproutling_hurt"}, pose.SoundMark{At: hurt.Length() / 2, Sound: "hits.pin"})
	sounds(t, death, pose.SoundMark{At: 0, Sound: "creatures.sproutling_defeat"}, pose.SoundMark{At: death.Length(), Sound: "movement.roll"})
	frame := r.listens()
	r.clock = 101
	r.blow(me, 5)
	if got := frame(101.01); times(got, "creatures.sproutling_hurt") != 1 || times(got, "hits.pin") != 0 {
		t.Errorf("as it is hurt: %v", got)
	}
	// The clip is played in a quarter of a second, so its middle is at 125 ms.
	if got := frame(101.13); times(got, "hits.pin") != 1 {
		t.Errorf("in the middle of its flinch: %v", got)
	}
	r.blow(me, 5) // a new flinch, lost to the defeat
	r.game.hear([]proto.Event{proto.Vanished{ID: 5, At: 101.13, Fade: true}})
	if got := frame(101.3); times(got, "creatures.sproutling_defeat") != 1 || times(got, "hits.pin") != 0 {
		t.Errorf("as it is defeated: %v", got)
	}
	// One long frame from before its last mark until it is gone.
	frame(101.13 + death.Length() - 0.01)
	if got := frame(101.13 + death.Length() + 0.21); r.things[5] != nil || times(got, "movement.roll") != 1 {
		t.Errorf("at the end of its fall: %v", got)
	}
}

func TestBlowHeardBeforeWindUpEndsCannotFlinchInRecovery(t *testing.T) {
	r := ringWith(t, proto.CrystalTrollBoss)
	b := r.things[5].beast
	a := b.kind.Attack
	r.game.hear([]proto.Event{proto.WindUp{ID: 5, Attack: a.ID, Form: a.Form, At: b.shown, Radius: 3, Length: 4, Width: 2, Arc: 1, Start: 100, WindUp: a.WindUp}})
	r.at(100 + a.WindUp - 0.01)
	if !b.inWindUp(r.clock) {
		t.Fatal("expected wind-up")
	}
	r.blow(me+1, 5)
	if f := r.at(100 + a.WindUp + 0.01); b.flinchAt != 0 || f.Flash == 0 {
		t.Fatal("a blow just before the hit should only flash")
	}
}

func TestReducedMotionStopsFlinchAndFallInProgress(t *testing.T) {
	r := ringWith(t, proto.GoblinScavenger)
	r.blow(me+1, 5)
	r.at(100.02)
	r.settings.ReducedMotion = true
	if f := r.at(100.04); r.things[5].beast.flinchAt != 0 || f.Flash == 0 {
		t.Error("turning on reduced motion should leave only the flash")
	}
	r.settings.ReducedMotion = false
	r.game.hear([]proto.Event{proto.Vanished{ID: 5, At: 100.04, Fade: true}})
	r.at(100.5)
	r.settings.ReducedMotion = true
	if r.at(100.52) != nil {
		t.Error("the fall continued with reduced motion")
	}
}

func TestBlowFlashesQuestCast(t *testing.T) {
	r := ringWith(t, proto.BloomSpitter)
	r.game.at.realm = proto.Scene
	r.quests.journal = quest.Journal{}.With(quest.Entry{ID: "polite_weeds", Step: "rude"})
	r.game.hear([]proto.Event{proto.Hurt{ID: 5, By: me, Health: 75, Cause: proto.CauseSpot}})
	r.at(100.01)
	if len(r.crossFolk) != 1 {
		t.Fatal("expected the Very Rude Weed")
	}
	hit := r.crossFolk[0]
	r.at(100.1)
	if hit.Flash != float32(impact.HitWhite(0)) || r.crossFolk[0].Flash != 0 {
		t.Error("the quest foe never flashed")
	}
}
