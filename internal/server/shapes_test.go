package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The skills of #371 part S2 (docs/skills.md, "New primitives"): a skill
// is found by its id, with the keeper's weapon at its level.

// skillOf gives a family's skill by its id, and its place.
func skillOf(t *testing.T, f progress.Type, id string) (*combat.Skill, int) {
	t.Helper()
	w := combat.Of(f)
	for i := range w.Skills {
		if w.Skills[i].ID == id {
			return &w.Skills[i], i + 1
		}
	}
	t.Fatalf("%s has no skill %q", f.ID(), id)
	return nil, 0
}

// armedAt is armed, with the weapon at a level and a second dummy.
func armedAt(t *testing.T, f progress.Type, level int) (s *Server, ann, bob *client, a, b *thing) {
	t.Helper()
	s, ann, bob, a = armed(t, f, 3, 0)
	s.at(ann.who).char.Weapons[f].Level = level
	w := combat.Of(f)
	for i := range w.Skills {
		if w.Skills[i].Level == level && !w.OnBar(i+1, level, [progress.BarSlots]uint8{}) {
			// Not among the bar's first four (#371 S4, #606): put on it.
			s.at(ann.who).char.Loadout[f] = [progress.BarSlots]uint8{uint8(level)}
		}
	}
	at := s.at(ann.who).pos
	b = thingOf(s, s.Spawn(proto.Dummy, [3]float64{at[0] - 3, at[1], at[2]}, 0))
	return s, ann, bob, a, b
}

func taken(d *thing) int { return d.most - d.health }

// levelledFor gives the skill with the harm the keeper's levels give it
// (#367): the harm the server deals with it.
func levelledFor(s *Server, who int, f progress.Type, sk *combat.Skill) *combat.Skill {
	return s.levelled(s.at(who), sk, f)
}

// Spin Slash hits all round the body, in front and behind, once at its
// hit, and nothing past its circle.
func TestSpinSlashHitsAllRound(t *testing.T) {
	t.Parallel()
	spin, n := skillOf(t, progress.SwordShield, "spin_slash")
	s, ann, _, front, back := armedAt(t, progress.SwordShield, spin.Level)
	at := s.at(ann.who).pos
	far := thingOf(s, s.Spawn(proto.Dummy, [3]float64{at[0], at[1], at[2] + spin.Around + 2}, 0))
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, spin.Act.HitTime()+0.05)
	spin = levelledFor(s, ann.who, progress.SwordShield, spin)
	if taken(front) != spin.Harm || taken(back) != spin.Harm || taken(far) != 0 {
		t.Errorf("front took %d, back %d, far %d; want %d, %d, 0", taken(front), taken(back), taken(far), spin.Harm, spin.Harm)
	}
}

// Fire Ring hits round the body, then burns a creature it hit.
func TestFireRingBurnsWhatItHits(t *testing.T) {
	t.Parallel()
	ring, n := skillOf(t, progress.FireStaff, "fire_ring")
	s, ann, foe := masterInRun(t, progress.FireStaff, progress.Twists{})
	foe.brain.ready = s.now + 60 // no wind-up during the test
	freeze(s)
	before := foe.health
	s.Handle(ann, proto.Strike{Skill: n, Yaw: math.Pi}) // facing away: a circle hits all round
	pass(s, ring.Act.HitTime()+0.01)
	lv := levelledFor(s, ann, progress.FireStaff, ring)
	hit := s.against(s.at(ann), foe, lv.Harm)
	if got := before - foe.health; got != hit {
		t.Fatalf("the ring took %d, want %d", got, hit)
	}
	pass(s, ring.Burn.Every*float64(ring.Burn.Ticks)+0.05)
	want := hit + s.against(s.at(ann), foe, lv.Burn.Harm)*ring.Burn.Ticks
	if lv.Burn.Harm <= ring.Burn.Harm {
		t.Errorf("a master's ring burns no harder: %d", lv.Burn.Harm)
	}
	if got := before - foe.health; got != want {
		t.Errorf("with its burn it took %d, want %d", got, want)
	}
}

// Triple Shot flies three arrows in a fan: a dummy on each outer line is
// hit, and the others are told of three shots.
func TestTripleShotFliesAFan(t *testing.T) {
	t.Parallel()
	tri, n := skillOf(t, progress.Bow, "triple_shot")
	s, ann, bob, front, _ := armedAt(t, progress.Bow, tri.Level)
	at := s.at(ann.who).pos
	const d = 10.0
	front.pos = [3]float64{at[0] + 30, at[1], at[2] + 30} // out of the way
	var sides []*thing
	for _, k := range []float64{-1, 1} {
		yaw := k * tri.Shot.Spread
		sides = append(sides, thingOf(s, s.Spawn(proto.Dummy, [3]float64{at[0] + d*math.Cos(yaw), at[1], at[2] + d*math.Sin(yaw)}, 0)))
	}
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, tri.Act.HitTime()+d/tri.Shot.Speed+0.2)
	tri = levelledFor(s, ann.who, progress.Bow, tri)
	for i, side := range sides {
		if taken(side) != tri.Harm {
			t.Errorf("the dummy on side %d took %d, want %d", i, taken(side), tri.Harm)
		}
	}
	shots := events[proto.Shot](s, bob.who)
	if got := len(shots); got != 3 {
		t.Errorf("Bob was told of %d shots, want 3", got)
	}
	for _, sh := range shots {
		if sh.Skill != n {
			t.Errorf("a shot of Triple Shot says skill %d, want %d (#371 S5: its look)", sh.Skill, n)
		}
	}
}

// Flame Line burns the ground in a strip from the body the way the blow
// faces: a dummy on it takes every tick, one beside it none. The others
// are told of the strip.
func TestFlameLineBurnsAStrip(t *testing.T) {
	t.Parallel()
	line, n := skillOf(t, progress.FireStaff, "flame_line")
	s, ann, bob, on, beside := armedAt(t, progress.FireStaff, line.Level)
	at := s.at(ann.who).pos
	on.pos = [3]float64{at[0] + line.Spot.Strip.Length - 1, at[1], at[2]}
	beside.pos = [3]float64{at[0] + 4, at[1], at[2] + line.Spot.Strip.Width + 2}
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, line.Act.HitTime()+line.Spot.Seconds+0.1)
	if want := levelledFor(s, ann.who, progress.FireStaff, line).Harm * line.Spot.Ticks(); taken(on) != want || taken(beside) != 0 {
		t.Errorf("on the line took %d (want %d), beside %d", taken(on), want, taken(beside))
	}
	spots := events[proto.Spot](s, bob.who)
	if len(spots) != 1 || spots[0].Length != line.Spot.Strip.Length || spots[0].Width != line.Spot.Strip.Width || spots[0].Radius != 0 || spots[0].At != at {
		t.Errorf("Bob was told %+v", spots)
	}
}

// Meteor lands with its first harm, then burns its circle.
func TestMeteorLandsThenBurns(t *testing.T) {
	t.Parallel()
	m, n := skillOf(t, progress.FireStaff, "meteor")
	s, ann, _, dummy, _ := armedAt(t, progress.FireStaff, m.Level)
	dummy.pos[0] += 8
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0, Point: dummy.pos})
	pass(s, m.Act.HitTime()+0.01)
	if lv := levelledFor(s, ann.who, progress.FireStaff, m); lv.Spot.FirstHarm <= m.Spot.FirstHarm {
		t.Errorf("at level %d the first harm is %d, not more than %d", m.Level, lv.Spot.FirstHarm, m.Spot.FirstHarm)
	} else {
		m = lv
	}
	if taken(dummy) != m.Spot.FirstHarm {
		t.Fatalf("as it landed the dummy took %d, want %d", taken(dummy), m.Spot.FirstHarm)
	}
	pass(s, m.Spot.Seconds+0.1)
	if want := m.Spot.FirstHarm + m.Harm*m.Spot.Ticks(); taken(dummy) != want {
		t.Errorf("the dummy took %d, want %d", taken(dummy), want)
	}
}

// Warm Glow heals the user and a friend beside them, at the user's feet
// where it landed, wherever the game said the point was.
func TestWarmGlowHealsAtTheFeet(t *testing.T) {
	t.Parallel()
	glow, n := skillOf(t, progress.EmberCenser, "warm_glow")
	s, ann, bob, _, _ := armedAt(t, progress.EmberCenser, glow.Level)
	pa, pb := s.at(ann.who), s.at(bob.who)
	pb.pos = [3]float64{pa.pos[0] + 1, pa.pos[1], pa.pos[2]}
	pa.health, pb.health = 10, 10
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0, Point: [3]float64{pa.pos[0] + 20, pa.pos[1], pa.pos[2]}})
	pass(s, glow.Act.HitTime()+glow.Spot.Seconds+0.1)
	want := 10 + glow.Spot.Heal*glow.Spot.Ticks()
	if pa.health != want || pb.health != want {
		t.Errorf("Ann has %d and Bob %d, want %d", pa.health, pb.health, want)
	}
}
