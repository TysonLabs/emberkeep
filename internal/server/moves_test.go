package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The moves, bursts and revives of #371 part S4 (docs/skills.md, "New
// primitives").

// Shield Charge hits every enemy in the strip along its path, as long as
// the dash and as wide as the slam, from where the keeper started, and
// pushes them; past its length nothing.
func TestShieldChargeHitsItsPath(t *testing.T) {
	t.Parallel()
	charge, n := skillOf(t, progress.SwordShield, "shield_charge")
	if m := charge.Move; m == nil || m.Blocks != 8 || m.Seconds != 0.4 || m.Back || charge.Self || charge.Knock != 2 || charge.Harm != 22 {
		t.Fatalf("shield charge: %+v, move %+v", charge, charge.Move)
	}
	s, ann, _, near, far := armedAt(t, progress.SwordShield, charge.Level)
	at := s.at(ann.who).pos
	near.pos = [3]float64{at[0] + 7, at[1], at[2] + 1} // past the slam's 6, in the charge's 8
	far.pos = [3]float64{at[0] + 11, at[1], at[2]}
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	// The game moves the body; the server judges the strip from the start.
	s.Handle(ann.who, proto.Moved{Pos: [3]float64{at[0] + 6, at[1], at[2]}, Yaw: 0})
	pass(s, charge.Act.HitTime()+0.01)
	if want := levelledFor(s, ann.who, progress.SwordShield, charge).Harm; taken(near) != want || taken(far) != 0 {
		t.Errorf("in the path took %d (want %d), past it %d", taken(near), want, taken(far))
	}
}

// Leap Back hits nothing: it is the game's move alone.
func TestLeapBackHitsNothing(t *testing.T) {
	t.Parallel()
	leap, n := skillOf(t, progress.Bow, "leap_back")
	if m := leap.Move; m == nil || !m.Back || m.Blocks != 6 || m.Seconds != 0.35 || !leap.Self || leap.Harm != 0 {
		t.Fatalf("leap back: %+v, move %+v", leap, leap.Move)
	}
	s, ann, bob, front, _ := armedAt(t, progress.Bow, leap.Level)
	at := s.at(ann.who).pos
	front.pos = [3]float64{at[0] + 1, at[1], at[2]}
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, leap.Act.HitTime()+0.05)
	if taken(front) != 0 {
		t.Errorf("a leap back took %d from the dummy before it", taken(front))
	}
	if blows := events[proto.Blow](s, bob.who); len(blows) != 1 || blows[0].Skill != n {
		t.Errorf("Bob was told %+v", blows)
	}
}

// Fireball bursts on the first enemy it meets: every enemy within its
// circle there takes its harm, and the games are shown the circle. One
// outside it takes nothing; the ball itself hits nothing more.
func TestFireballBurstsOnItsFirstEnemy(t *testing.T) {
	t.Parallel()
	ball, n := skillOf(t, progress.FireStaff, "fireball")
	if sh := ball.Shot; sh == nil || sh.Burst == nil || sh.Burst.Radius != 3 || sh.Width != 1.5 || sh.Range != 20 || ball.Harm != 20 {
		t.Fatalf("fireball: %+v", ball.Shot)
	}
	s, ann, bob, first, beside := armedAt(t, progress.FireStaff, ball.Level)
	at := s.at(ann.who).pos
	first.pos = [3]float64{at[0] + 8, at[1], at[2]}
	beside.pos = [3]float64{at[0] + 9, at[1], at[2] + 2.5} // off the ball's line, in its burst
	out := thingOf(s, s.Spawn(proto.Dummy, [3]float64{at[0] + 14, at[1], at[2]}, 0))
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, ball.Act.HitTime()+20/ball.Shot.Speed+0.2)
	want := levelledFor(s, ann.who, progress.FireStaff, ball).Harm
	if taken(first) != want || taken(beside) != want || taken(out) != 0 {
		t.Errorf("first took %d, beside %d, beyond %d; want %d, %d, 0", taken(first), taken(beside), taken(out), want, want)
	}
	spots := events[proto.Spot](s, bob.who)
	if len(spots) != 1 || !spots[0].Patch || spots[0].Radius != ball.Shot.Burst.Radius || math.Abs(spots[0].At[0]-(first.pos[0]-first.girth-ball.Shot.Width/2)) > 0.3 {
		t.Errorf("Bob was told %+v", spots)
	}
}

// A fireball that meets nothing bursts at its range's end.
func TestFireballBurstsAtItsRange(t *testing.T) {
	t.Parallel()
	ball, n := skillOf(t, progress.FireStaff, "fireball")
	s, ann, _, end, _ := armedAt(t, progress.FireStaff, ball.Level)
	at := s.at(ann.who).pos
	end.pos = [3]float64{at[0] + ball.Shot.Range + 1, at[1], at[2] + 1.5} // beyond the range, off the line: only the burst reaches it
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, ball.Act.HitTime()+ball.Shot.Range/ball.Shot.Speed+0.2)
	if want := levelledFor(s, ann.who, progress.FireStaff, ball).Harm; taken(end) != want {
		t.Errorf("by the range's end it took %d, want %d", taken(end), want)
	}
}

// Rekindle gets a downed friend in a dungeon up at once where they knelt,
// then heals them and everyone inside.
func TestRekindleRevivesAndHeals(t *testing.T) {
	t.Parallel()
	kindle, n := skillOf(t, progress.EmberCenser, "rekindle")
	if sp := kindle.Spot; sp == nil || !sp.Revive || sp.Heal != 35 || !kindle.Cast || sp.Ticks() != 1 {
		t.Fatalf("rekindle: %+v", kindle.Spot)
	}
	s, who := partyOfN(t, 2, Config{})
	ann, bo := s.at(who[0]), s.at(who[1])
	ann.char.Hand = progress.EmberCenser
	ann.char.Weapons[progress.EmberCenser].Level = progress.MaxLevel
	ann.char.Loadout[progress.EmberCenser] = [4]uint8{uint8(kindle.Level)} // a level-8 skill is put on the bar
	r := goDungeon(t, s, who[0], "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	e := r.delve.lay.Rooms[0].Entry
	knelt := [3]float64{e[0] + 3, e[1], e[2] + 4}
	walk(s, who[1], knelt)
	walk(s, who[0], [3]float64{e[0] - 3, e[1], e[2]}) // too far to help by standing by
	down(s, r, bo)
	if !bo.down {
		t.Fatal("Bo is not down")
	}
	s.Handle(who[0], proto.Stance{Fighting: true})
	s.Events(who[1])
	s.Handle(who[0], proto.Strike{Skill: n, Yaw: 0, Point: knelt})
	pass(s, kindle.Act.HitTime()+kindle.Spot.Every+0.01)
	heal := levelledFor(s, who[0], progress.EmberCenser, kindle).Spot.Heal
	if want := min(s.revive().Health+heal, bo.most()); bo.down || bo.pos != knelt || bo.health != want {
		t.Fatalf("Bo down %v at %v with %d health, want up at %v with %d", bo.down, bo.pos, bo.health, knelt, want)
	}
	if ups := events[proto.Up](s, who[1]); len(ups) != 1 || ups[0].Who != bo.number {
		t.Errorf("Bo was told %+v", ups)
	}
}
