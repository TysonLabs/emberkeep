package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// events gives the events of a type a player was told.
func events[E proto.Event](s *Server, who int) (out []E) {
	for _, e := range s.Events(who) {
		if v, ok := e.(E); ok {
			out = append(out, v)
		}
	}
	return out
}

// armed gives a fight (fight_test.go) with Ann holding a family's weapon
// and the dummy moved to dist blocks in front of her, off to the side by
// side blocks.
func armed(t *testing.T, f progress.Type, dist, side float64) (s *Server, ann, bob *client, dummy *thing) {
	t.Helper()
	s, ann, bob, id := fight(t)
	s.at(ann.who).char.Hand = f
	dummy = thingOf(s, id)
	at := s.at(ann.who).pos
	dummy.pos = [3]float64{at[0] + dist, at[1], at[2] + side}
	return s, ann, bob, dummy
}

func TestAWeaponIsChangedOutsideAFight(t *testing.T) {
	t.Parallel()
	s, ann, bob, _ := fight(t)
	// A blow under way: refused.
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if got := s.at(ann.who).char.Hand; got != progress.SwordShield {
		t.Fatalf("a weapon was changed during a blow: %v", got)
	}
	// The blow landed: changed, with the weapon still out (fighting mode,
	// as in the training grounds).
	pass(s, combat.SwordAndShield.Skills[0].Act.HitTime()+0.05)
	s.Events(bob.who)
	s.Snapshot()
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if got := s.at(ann.who).char.Hand; got != progress.Bow || !s.Changed() {
		t.Fatalf("hand %v, saved %v", got, s.Changed())
	}
	if got := events[proto.Wielded](s, bob.who); len(got) != 1 || got[0] != (proto.Wielded{Who: ann.who, Family: progress.Bow}) {
		t.Errorf("Bob was told %+v", got)
	}
	if got := lastProgress(t, s, ann.who); got.Character.Hand != progress.Bow {
		t.Errorf("Ann was told hand %v", got.Character.Hand)
	}
	s.Snapshot()
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Types})
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if s.Changed() || len(events[proto.Wielded](s, bob.who)) != 0 {
		t.Error("a weapon that is not one, or the same again, changed something")
	}
	// One who meets Ann is told what she holds.
	s.Leave(bob.who)
	met := false
	for _, e := range joinEvents(t, s, "Bob") {
		if p, ok := e.(proto.Player); ok && p.Who == ann.who {
			met = true
			if p.Weapon != progress.Bow {
				t.Errorf("Bob was told Ann holds %v", p.Weapon)
			}
		}
	}
	if !met {
		t.Error("Bob was not told of Ann")
	}
}

func TestAnArrowFliesAndHits(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.Bow, 12, 0)
	bow := combat.Of(progress.Bow)
	// A full draw (#341): told of as it is let go, it leaves at the
	// release's moment, with the whole harm and the full draw's bonus at the whole speed.
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: int(bow.Basic.Draw.Full * 1000)})
	blows := events[proto.Blow](s, bob.who)
	if len(blows) != 1 || blows[0].Family != progress.Bow {
		t.Fatalf("Bob was told %+v", blows)
	}
	pass(s, combat.LooseIn(&bow.Basic)+0.01)
	shots := events[proto.Shot](s, bob.who)
	if len(shots) != 1 || shots[0].Speed != 30 || shots[0].Range != 24 || math.Abs(shots[0].Dir[0]-1) > 1e-9 {
		t.Fatalf("shots %+v", shots)
	}
	// 12 blocks at 30 a second: not there after 0.3 s, hit by 0.45 s.
	pass(s, 0.3)
	if dummy.health != dummy.most || len(events[proto.ShotEnded](s, ann.who)) != 0 {
		t.Fatal("the arrow arrived too soon")
	}
	pass(s, 0.15)
	got := events[proto.Hurt](s, bob.who)
	if full := int(math.Round(float64(bow.Basic.Harm) * bow.Basic.Draw.FullBonus)); len(got) != 1 || got[0].Harm != full {
		t.Fatalf("hurts %+v, want harm %d", got, full)
	}
	if len(s.shots) != 1 {
		t.Error("the power shot stopped at the first enemy")
	}
}

// A quick tap of the attack button looses a light arrow (#341): it
// still shoots, slower and with less harm; a draw held past full is a
// full draw, with its bonus (#366).
func TestATappedArrowIsLightAndAFullDrawIsCapped(t *testing.T) {
	t.Parallel()
	bow := combat.Of(progress.Bow)
	d := bow.Basic.Draw
	for _, c := range []struct {
		name  string
		draw  int
		speed float64
		harm  int
	}{
		{"tap", 0, 30 * d.TapSpeed, int(math.Round(float64(bow.Basic.Harm) * d.TapPower))},
		{"held long", 60000, 30, int(math.Round(float64(bow.Basic.Harm) * d.FullBonus))},
		{"a strange game", -900, 30 * d.TapSpeed, int(math.Round(float64(bow.Basic.Harm) * d.TapPower))},
	} {
		s, ann, bob, _ := armed(t, progress.Bow, 6, 0)
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: c.draw})
		pass(s, combat.LooseIn(&bow.Basic)+0.01)
		shots := events[proto.Shot](s, bob.who)
		if len(shots) != 1 || math.Abs(shots[0].Speed-c.speed) > 1e-9 {
			t.Fatalf("%s: shots %+v, want speed %v", c.name, shots, c.speed)
		}
		pass(s, 0.6)
		if got := events[proto.Hurt](s, bob.who); len(got) != 1 || got[0].Harm != c.harm {
			t.Errorf("%s: hurts %+v, want harm %d", c.name, got, c.harm)
		}
	}
}

func TestAnArrowLeansTowardTheNearestEnemy(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		side float64
		hits bool
	}{{1.2, true}, {-1.2, true}, {2.6, false}, {6, false}} { // atan(1.2/12) is 5.7°; atan(2.6/12) is 12°
		s, ann, _, dummy := armed(t, progress.Bow, 12, c.side)
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
		pass(s, 1.5)
		if hit := dummy.health != dummy.most || len(events[proto.Hurt](s, ann.who)) > 0; hit != c.hits {
			t.Errorf("a dummy %v blocks to the side: hit %v", c.side, hit)
		}
	}
}

func TestAnArrowStopsOnASolidBlockAndAtItsRange(t *testing.T) {
	t.Parallel()
	s, ann, _, dummy := armed(t, progress.Bow, 12, 0)
	at := s.at(ann.who).pos
	x, z := int(math.Floor(at[0]+6)), int(math.Floor(at[2]))
	for y := int(at[1]); y < int(at[1])+4; y++ {
		s.world.Set(x, y, z, world.Brick)
	}
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, 1.5)
	ended := events[proto.ShotEnded](s, ann.who)
	if dummy.health != dummy.most || len(ended) != 1 || ended[0].Pos[0] < float64(x)-0.01 || ended[0].Pos[0] > float64(x)+0.3 {
		t.Fatalf("through a wall: dummy %d, ended %+v at x %d", dummy.health, ended, x)
	}
	// Out of range: nothing is hit, and the shot ends at 24 blocks.
	s, ann, _, dummy = armed(t, progress.Bow, 30, 0)
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, 2)
	ended = events[proto.ShotEnded](s, ann.who)
	from := s.at(ann.who).pos
	if dummy.health != dummy.most || len(ended) != 1 || math.Abs(ended[0].Pos[0]-from[0]-24) > 1e-6 {
		t.Fatalf("past its range: dummy %d, ended %+v", dummy.health, ended)
	}
}

func TestAnArrowCannotStepPastTheCornerOfASolidBlock(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	s.world = new(world.World)
	s.world.Set(1, 1, 1, world.Brick)

	// The centre line crosses the brick just inside its +Z corner, for
	// much less than shotStep. Neither quarter-block endpoint is inside
	// the brick, but the segment between them is.
	dx, dz := 0.9, 1.89
	d := math.Hypot(dx, dz)
	from := [3]float64{0.1, 1.5, 0.1}
	bow := combat.Of(progress.Bow)
	f := &shot{
		in: proto.Land, by: &player{in: proto.Land}, skill: &bow.Basic, from: from, pos: from,
		dir: [3]float64{dx / d, 0, dz / d},
	}
	s.now = bow.Basic.Shot.Range / bow.Basic.Shot.Speed
	if !s.flyShot(f) {
		t.Fatal("the arrow did not stop")
	}
	if f.pos[0] > 1.01 || f.pos[2] > 2.01 {
		t.Fatalf("the arrow stepped through the brick and ended at %v", f.pos)
	}
}

// A thing close by and to the side is outside the aim assist, but its edge
// is on the arrow's line: the arrow meets it wherever the edge falls
// between two of the flight's steps.
func TestAnArrowCannotStepPastTheEdgeOfAThing(t *testing.T) {
	t.Parallel()
	bow := combat.Of(progress.Bow)
	for i := 0; i < 8; i++ {
		dist := 2 + float64(i)*shotStep/8
		s, ann, _, dummy := armed(t, progress.Bow, dist, 0)
		side := dummy.girth + bow.Basic.Shot.Width/2 - 0.002
		dummy.pos[2] += side
		if math.Atan2(side, dist) <= bow.Basic.Shot.Assist {
			t.Fatalf("the dummy at %.3f is inside the aim assist", dist)
		}
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
		pass(s, bow.Basic.Act.HitTime()+bow.Basic.Shot.Range/bow.Basic.Shot.Speed+0.1)
		if dummy.health == dummy.most {
			t.Errorf("the arrow stepped past the edge of a dummy %.3f blocks ahead", dist)
		}
	}
}

func TestBurningGroundHarmsWhatIsInsideAndIsHeldToItsRange(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.FireStaff, 8, 0)
	ground := combat.Of(progress.FireStaff).Skills[0]
	at := s.at(ann.who).pos
	// Asked 40 blocks away: put at 14, the skill's range, the same way.
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: [3]float64{at[0] + 40, at[1], at[2]}})
	if b := events[proto.Blow](s, bob.who); len(b) != 1 || math.Abs(b[0].Point[0]-at[0]-ground.Spot.Range) > 1e-9 {
		t.Fatalf("the spot was put at %+v", b)
	}
	pass(s, 6)
	if dummy.health != dummy.most {
		t.Fatal("a spot 14 blocks away hurt a dummy 8 blocks away")
	}
	s.Events(bob.who)
	// On the dummy: each tick hurts it.
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: dummy.pos})
	pass(s, ground.Act.HitTime()+0.01)
	spots := events[proto.Spot](s, bob.who)
	if len(spots) != 1 || spots[0].Heal || spots[0].Radius != ground.Spot.Radius {
		t.Fatalf("spots %+v", spots)
	}
	pass(s, ground.Spot.Seconds+0.1)
	if got := events[proto.Hurt](s, bob.who); len(got) != ground.Spot.Ticks() {
		t.Errorf("%d hurts, want %d", len(got), ground.Spot.Ticks())
	}
	if len(s.spots) != 0 {
		t.Error("a spot stays after its last tick")
	}
}

func TestTheRingOfEmbersHealsFriendsOnly(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.EmberCenser, 1, 0)
	ring := combat.Of(progress.EmberCenser).Skills[0]
	pb := s.at(bob.who)
	pb.pos = s.at(ann.who).pos
	pb.health = pb.vitals().Most - 6 // two ticks' worth less one
	s.at(ann.who).health = 10
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: s.at(ann.who).pos})
	pass(s, ring.Act.HitTime()+ring.Spot.Seconds+0.1)
	if dummy.health != dummy.most {
		t.Error("the ring hurt the dummy")
	}
	var bobs, anns []proto.Mended
	for _, m := range events[proto.Mended](s, bob.who) {
		switch m.Who {
		case bob.who:
			bobs = append(bobs, m)
		case ann.who:
			anns = append(anns, m)
		}
	}
	if len(bobs) != 2 || bobs[1].Heal != 2 || bobs[1].Health != pb.vitals().Most || pb.health != pb.vitals().Most {
		t.Errorf("Bob mended %+v to %d", bobs, pb.health)
	}
	if len(anns) != ring.Spot.Ticks() || s.at(ann.who).health != 10+ring.Spot.Heal*ring.Spot.Ticks() {
		t.Errorf("Ann, its user, mended %+v to %d", anns, s.at(ann.who).health)
	}
}

func TestAFireBoltBurnsACreature(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 1)
	ann := who[0]
	s.at(ann).char.Hand = progress.FireStaff
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	bolt := combat.Of(progress.FireStaff).Basic
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 6, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Events(ann)
	s.Handle(ann, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, bolt.Act.HitTime()+0.4)
	burn := bolt.Shot.Burn
	pass(s, burn.Every*float64(burn.Ticks)+0.1)
	harm := 0
	for _, h := range events[proto.Hurt](s, ann) {
		if h.ID == foe.id {
			harm += h.Harm
		}
	}
	if want := min(foe.most, bolt.Harm+burn.Harm*burn.Ticks); harm != want {
		t.Errorf("the bolt and its burn took %d, want %d", harm, want)
	}
}

func TestAFireBoltStopsBurningWhenItsPlayerLeavesTheRun(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann := who[0]
	s.at(ann).char.Hand = progress.FireStaff
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	foe := s.spar.foes[0]
	bolt := combat.Of(progress.FireStaff).Basic
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 6, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Handle(ann, proto.Strike{Skill: 0, Yaw: 0})
	pass(s, bolt.Act.HitTime()+0.4)
	if len(s.burns) != 1 {
		t.Fatalf("the bolt left %d burns, want 1", len(s.burns))
	}
	health := foe.health
	s.Handle(ann, proto.Spar{Act: proto.SparLeave})
	if !s.has(foe) {
		t.Fatal("the other player's run and its creature ended")
	}
	pass(s, bolt.Shot.Burn.Every*float64(bolt.Shot.Burn.Ticks)+0.1)
	if foe.health != health {
		t.Errorf("the departed player's burn took health from %d to %d", health, foe.health)
	}
	if len(s.burns) != 0 {
		t.Errorf("the departed player left %d burns", len(s.burns))
	}
}

func TestLeavingTakesAwayOnesShotsAndSpots(t *testing.T) {
	t.Parallel()
	s, ann, _, _ := armed(t, progress.FireStaff, 20, 0)
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: s.at(ann.who).pos})
	pass(s, 0.5)
	if len(s.shots) == 0 && len(s.spots) == 0 {
		t.Fatal("nothing was thrown or placed")
	}
	s.Leave(ann.who)
	if len(s.shots)+len(s.spots)+len(s.burns) != 0 {
		t.Errorf("left behind %d shots, %d spots, %d burns", len(s.shots), len(s.spots), len(s.burns))
	}
}

// Burning Ground's flames start at the end of its cast bar (#342), the
// staff clip's hit, not before; a dodge roll during the cast cancels it,
// and no flames start.
func TestBurningGroundStartsAtTheEndOfItsCast(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.FireStaff, 8, 0)
	ground := combat.Of(progress.FireStaff).Skills[0]
	if hit := ground.Act.HitTime(); hit < 0.6 || hit > 0.8 {
		t.Fatalf("the cast lasts %v s, want 0.6 to 0.8", hit)
	}
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: dummy.pos})
	pass(s, ground.Act.HitTime()-0.1)
	if spots := events[proto.Spot](s, bob.who); len(spots) != 0 {
		t.Fatalf("flames started %v s before the cast ended", 0.1)
	}
	pass(s, 0.15)
	if spots := events[proto.Spot](s, bob.who); len(spots) != 1 {
		t.Fatalf("no flames at the end of the cast: %+v", spots)
	}

	s, ann, bob, dummy = armed(t, progress.FireStaff, 8, 0)
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: dummy.pos})
	pass(s, 0.3)
	s.Handle(ann.who, proto.Roll{})
	pass(s, ground.Spot.Seconds+1)
	if spots := events[proto.Spot](s, bob.who); len(spots) != 0 {
		t.Errorf("a dodged cast still started flames: %+v", spots)
	}
	if dummy.health != dummy.most {
		t.Error("a dodged cast hurt the dummy")
	}
}

// A shot that pierces (#343; the Bow's Piercing Arrow since #606) hits each
// enemy in its path once, going on through them, as far as its range and
// no further; and it hits through Server.hurt, so the end boss's glow
// still doubles it (#340).
func TestAPiercingShotTravelsThroughWhatItHits(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.Bow)
	n := 1 + slices.IndexFunc(w.Skills, func(k combat.Skill) bool { return k.ID == "piercing_arrow" })
	wave := w.Pick(n)
	sh := wave.Shot
	if sh == nil || !sh.Pierce {
		t.Fatalf("piercing arrow is not a piercing shot: %+v", wave)
	}
	flight := wave.Act.HitTime() + sh.Range/sh.Speed + 0.1

	// Two dummies in a line, at 4 and 9 blocks: both are hit, once each.
	s, ann, bob, near := armed(t, progress.Bow, 4, 0)
	far := *near
	far.id = near.id + 1000
	far.pos[0] += 5
	s.things = append(s.things, &far)
	knows(s, ann.who, n)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, flight)
	hurt := map[int]int{}
	var ended []proto.ShotEnded
	for _, e := range s.Events(bob.who) {
		switch e := e.(type) {
		case proto.Hurt:
			hurt[e.ID]++
			if e.Harm != wave.Harm {
				t.Errorf("a dummy took %d, want %d", e.Harm, wave.Harm)
			}
		case proto.ShotEnded:
			ended = append(ended, e)
		}
	}
	if hurt[near.id] != 1 || hurt[far.id] != 1 {
		t.Errorf("hits %v, want each dummy once", hurt)
	}
	if len(ended) != 1 || ended[0].Pos[0]-s.at(ann.who).pos[0] < sh.Range-1e-6 {
		t.Errorf("the wave stopped at %+v, not at its range", ended)
	}

	// Past its range, with the dummy's girth and the wave's half width:
	// not hit.
	s, ann, bob, dummy := armed(t, progress.Bow, sh.Range+dummyGirth(t)+sh.Width/2+0.5, 0)
	knows(s, ann.who, n)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, flight)
	if got := events[proto.Hurt](s, bob.who); len(got) != 0 || dummy.health != dummy.most {
		t.Errorf("a dummy past the wave's range was hit: %+v", got)
	}
}

// A solid block wins when an enemy's widened collision circle begins
// exactly on the block's face. Another enemy overlapping that flight step
// must not make the piercing path count the one behind the wall too.
func TestAPiercingShotDoesNotHitThroughAWall(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.Bow)
	n := 1 + slices.IndexFunc(w.Skills, func(k combat.Skill) bool { return k.ID == "piercing_arrow" })
	wave := w.Pick(n)
	sh := wave.Shot
	s, ann, bob, near := armed(t, progress.Bow, 0.5, 0)
	p := s.at(ann.who)
	wallX := int(math.Ceil(p.pos[0] + 2))
	wallY := int(math.Floor(p.pos[1] + shotRise))
	wallZ := int(math.Floor(p.pos[2]))
	s.blocksOf(p.in).Set(wallX, wallY, wallZ, world.Brick)

	far := *near
	far.id = near.id + 1000
	far.pos[0] = float64(wallX) + far.girth + sh.Width/2
	s.things = append(s.things, &far)

	knows(s, ann.who, n)
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0})
	pass(s, wave.Act.HitTime()+sh.Range/sh.Speed+0.1)
	hurt := map[int]int{}
	for _, e := range events[proto.Hurt](s, bob.who) {
		hurt[e.ID]++
	}
	if hurt[near.id] != 1 || hurt[far.id] != 0 {
		t.Errorf("hits %v, want the near dummy once and the one behind the wall never", hurt)
	}
}

// knows puts a weapon skill of any level in a player's hand.
func knows(s *Server, who, n int) {
	c := &s.at(who).char
	c.Weapons[c.Hand].Level = progress.MaxLevel
	c.Loadout[c.Hand] = combat.Of(c.Hand).Loadout([progress.BarSlots]int{n})
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
}

// dummyGirth gives the training dummy's girth.
func dummyGirth(t *testing.T) float64 {
	t.Helper()
	_, _, _, d := armed(t, progress.EmberCenser, 4, 0)
	return d.girth
}

// A keeper changes weapons on their own land in build mode, away from the
// training grounds (#337: the Character menu works anywhere outside a
// fight and outside a dungeon).
func TestAWeaponIsChangedOnTheLandAwayFromTheGrounds(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	if p.in != proto.Land {
		t.Fatalf("Ann is in world %d, want the land", p.in)
	}
	for _, f := range []progress.Type{progress.Bow, progress.FireStaff, progress.EmberCenser, progress.SwordShield} {
		s.Handle(ann.who, proto.SetWeapon{Family: f})
		if got := p.char.Hand; got != f {
			t.Fatalf("on the land in build mode the hand is %v, want %v", got, f)
		}
	}
}
