package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The states of #371 part S3 (docs/skills.md, "New primitives"): a raised
// shield, a taunt, a push from data, a pin, a slow and a ward.

// pairInRun starts a Sparring run with two keepers, Ann holding a
// family's weapon at level 10, Ann 2 blocks before the first creature
// facing it and Bob 4 blocks behind her. The creatures never wind up.
func pairInRun(t *testing.T, f progress.Family) (s *Server, ann, bob *player, foe *thing) {
	t.Helper()
	s, who := sparGrounds(t, 2)
	ann, bob = s.players[who[0]-1], s.players[who[1]-1]
	ann.char.Hand = f
	ann.char.Weapons[f].Level = progress.MaxLevel
	s.Handle(ann.number, proto.Spar{Act: proto.SparStart})
	for i := 0; s.spar.phase != proto.SparFight && i < 5; i++ {
		passTo(s, s.spar.until+0.01)
	}
	foe = s.spar.foes[0]
	foe.health = 1000
	foe.pos = [3]float64{proto.SparX + 1.5, foe.pos[1], proto.SparZ + 1.5} // room to be pushed on the sand
	for _, o := range s.spar.foes {
		o.brain.ready = s.now + 60 // no wind-up during the test
	}
	s.Handle(ann.number, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Handle(bob.number, proto.Moved{Pos: [3]float64{foe.pos[0] - 6, foe.pos[1], foe.pos[2]}, Yaw: 0})
	s.Events(ann.number)
	s.Events(bob.number)
	return s, ann, bob, foe
}

// Raise Shield: for its seconds a hit from the front takes its share, one
// from behind all of it; a dodge roll lowers it at once, and everyone is
// told.
func TestRaiseShieldGuardsTheFront(t *testing.T) {
	t.Parallel()
	raise, n := skillOf(t, progress.SwordShield, "raise_shield")
	if g := raise.Guard; g == nil || g.Seconds != 2.5 || g.Share != 0.3 || math.Abs(g.Arc-120*math.Pi/180) > 1e-9 || raise.Harm != 0 || !raise.Self {
		t.Fatalf("raise shield: %+v, guard %+v", raise, g)
	}
	s, ann, bob, foe := pairInRun(t, progress.SwordShield)
	hit := func(from [3]float64) int {
		foe.pos = from
		ann.health = ann.most()
		s.harm(ann, foe, 20, s.now)
		return ann.most() - ann.health
	}
	front := [3]float64{ann.pos[0] + 2, ann.pos[1], ann.pos[2] + 1}
	behind := [3]float64{ann.pos[0] - 2, ann.pos[1], ann.pos[2]}
	whole := s.armoured(ann, 20)
	if got := hit(front); got != whole {
		t.Fatalf("before the shield is up a hit took %d, want %d", got, whole)
	}
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0})
	pass(s, raise.Act.HitTime()+0.01)
	up := events[proto.Guarded](s, bob.number)
	if len(up) != 1 || up[0].Who != ann.number || math.Abs(up[0].Until-up[0].From-raise.Guard.Seconds) > 1e-9 {
		t.Fatalf("Bob was told %+v", up)
	}
	if got, want := hit(front), int(math.Round(float64(whole)*0.3)); got != want {
		t.Errorf("a hit from the front took %d, want %d", got, want)
	}
	if got := hit(behind); got != whole {
		t.Errorf("a hit from behind took %d, want %d", got, whole)
	}
	s.Handle(ann.number, proto.Roll{})
	if got := hit(front); got != whole {
		t.Errorf("after a roll a hit from the front took %d, want %d", got, whole)
	}
	if down := events[proto.Guarded](s, bob.number); len(down) != 1 || down[0].Until != s.now {
		t.Errorf("after the roll Bob was told %+v", down)
	}
	// Raised again, it lasts its seconds and no longer.
	ann.char.Weapons[progress.SwordShield].Level = progress.MaxLevel
	pass(s, raise.Wait)
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0})
	pass(s, raise.Act.HitTime()+raise.Guard.Seconds+0.01)
	if got := hit(front); got != whole {
		t.Errorf("after its seconds a hit from the front took %d, want %d", got, whole)
	}
}

// Shield Bang hurts round the body and makes the creatures it hit come
// after the keeper for its taunt_s, though another keeper is nearer.
func TestShieldBangTaunts(t *testing.T) {
	t.Parallel()
	bang, n := skillOf(t, progress.SwordShield, "shield_bang")
	if bang.Taunt != 4 || bang.Around != 6 || bang.Harm != 5 {
		t.Fatalf("shield bang: %+v", bang)
	}
	s, ann, bob, foe := pairInRun(t, progress.SwordShield)
	// Bob stands nearer the creature, on its other side.
	s.Handle(bob.number, proto.Moved{Pos: [3]float64{foe.pos[0] + 1, foe.pos[1], foe.pos[2]}, Yaw: math.Pi})
	foe.brain.target, foe.brain.looked = bob, s.now
	before := foe.health
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0})
	pass(s, bang.Act.HitTime()+0.01)
	if foe.health >= before {
		t.Fatal("the bang did no harm")
	}
	for range 3 {
		foe.brain.looked = -100 // look again at once
		s.look(foe)
		if foe.brain.target != ann {
			t.Fatalf("%.2f s after the bang the creature is after Bob (%v), want Ann", s.now, foe.brain.target == bob)
		}
		pass(s, 1)
	}
	pass(s, bang.Taunt)
	s.Handle(ann.number, proto.Moved{Pos: [3]float64{foe.pos[0] - 8, foe.pos[1], foe.pos[2]}, Yaw: 0})
	foe.brain.looked = -100
	s.look(foe)
	if foe.brain.target != bob {
		t.Errorf("after the taunt the creature is after Ann (%v), want the nearer Bob", foe.brain.target == ann)
	}
}

// Going down ends a Shield Bang's taunt, rather than merely hiding it
// while the keeper is down. In a solo dungeon a second wind is shorter
// than the taunt, so a stale taunt would otherwise resume on getting up.
func TestShieldBangTauntEndsWhenTheKeeperGoesDown(t *testing.T) {
	t.Parallel()
	s, ann, _, foe := pairInRun(t, progress.SwordShield)
	s.taunt(ann, foe, s.now+4)
	if s.taunted(foe) != ann {
		t.Fatal("the creature was not taunted")
	}
	s.harm(ann, foe, ann.health, s.now)
	if foe.brain.taunt != nil || foe.brain.tauntUntil != 0 {
		t.Fatalf("the downed keeper's taunt remains until %.2f", foe.brain.tauntUntil)
	}
}

// Fire Ring pushes what it hit away from the keeper (S3): knock_blocks
// from the file.
func TestFireRingPushes(t *testing.T) {
	t.Parallel()
	ring, n := skillOf(t, progress.FireStaff, "fire_ring")
	if ring.Knock != 2 {
		t.Fatalf("fire ring knocks %v blocks", ring.Knock)
	}
	s, ann, _, foe := pairInRun(t, progress.FireStaff)
	foe.pinUntil = s.now + 60 // it does not walk back during the test
	before := flat(foe.pos, ann.pos)
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: math.Pi})
	pass(s, ring.Act.HitTime()+0.01)
	if got := flat(foe.pos, ann.pos) - before; math.Abs(got-ring.Knock) > 1e-6 {
		t.Errorf("the creature went %.2f blocks further away, want about %v", got, ring.Knock)
	}
}

// Snare Arrow stops the creature it hits from walking for its pin_s; a
// rooted creature or a boss walks at PinBoss.
func TestSnareArrowPins(t *testing.T) {
	t.Parallel()
	snare, n := skillOf(t, progress.Bow, "snare_arrow")
	if snare.Shot == nil || snare.Shot.Pin != 2.5 || snare.Harm != 10 {
		t.Fatalf("snare arrow: %+v", snare)
	}
	s, ann, bob, foe := pairInRun(t, progress.Bow)
	ann.char.Loadout[progress.Bow] = [progress.BarSlots]uint8{8} // the Bow's fifth skill since S4: put on the bar
	if s.slowAt(foe) != 1 {
		t.Fatalf("before the arrow the creature walks at %v", s.slowAt(foe))
	}
	s.Events(bob.number)
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0})
	pass(s, snare.Act.HitTime()+0.2)
	if got := s.slowAt(foe); got != 0 {
		t.Fatalf("a pinned creature walks at %v, want 0", got)
	}
	// Every keeper there is told of the hold, for its vines (#371 S5).
	pins := events[proto.Pinned](s, bob.number)
	if len(pins) != 1 || pins[0].Thing != foe.id || pins[0].Until != foe.pinUntil {
		t.Errorf("Bob was told %+v, want one Pinned of thing %d until %v", pins, foe.id, foe.pinUntil)
	}
	// A keeper who comes in while it holds is told of it too.
	var late []proto.Pinned
	ann.out = nil
	s.meet(ann)
	for _, e := range ann.out {
		if p, ok := e.(proto.Pinned); ok {
			late = append(late, p)
		}
	}
	if len(late) != 1 || late[0].Thing != foe.id {
		t.Errorf("a keeper meeting the world was told %+v, want the hold", late)
	}
	foe.brain.rooted = true
	if got := s.slowAt(foe); got != combat.PinBoss {
		t.Errorf("a pinned rooted creature walks at %v, want %v", got, combat.PinBoss)
	}
	foe.brain.rooted = false
	pass(s, snare.Shot.Pin)
	if got := s.slowAt(foe); got != 1 {
		t.Errorf("after the pin the creature walks at %v, want 1", got)
	}
}

// Drowsy Smoke slows the creatures inside it while it lasts, and harms
// them every tick; one outside walks on.
func TestDrowsySmokeSlows(t *testing.T) {
	t.Parallel()
	smoke, n := skillOf(t, progress.EmberCenser, "drowsy_smoke")
	if smoke.Spot == nil || smoke.Spot.Slow != 0.5 || smoke.Spot.Friendly() {
		t.Fatalf("drowsy smoke: %+v", smoke)
	}
	s, ann, _, foe := pairInRun(t, progress.EmberCenser)
	before := foe.health
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0, Point: foe.pos})
	pass(s, smoke.Act.HitTime()+0.01)
	if got := s.slowAt(foe); got != smoke.Spot.Slow {
		t.Errorf("inside the smoke the creature walks at %v, want %v", got, smoke.Spot.Slow)
	}
	out := *foe
	out.pos[2] += smoke.Spot.Radius + 3
	if got := s.slowAt(&out); got != 1 {
		t.Errorf("outside the smoke a creature walks at %v", got)
	}
	pass(s, smoke.Spot.Seconds+0.1)
	if got := s.slowAt(foe); got != 1 {
		t.Errorf("after the smoke the creature walks at %v", got)
	}
	lv := levelledFor(s, ann.number, progress.EmberCenser, smoke)
	if want := s.against(ann, foe, lv.Harm) * smoke.Spot.Ticks(); before-foe.health != want {
		t.Errorf("the smoke took %d, want %d", before-foe.health, want)
	}
}

// Ember Shield wards every friend inside it once, the user too, with the
// weapon level's more (S3). A hit takes from the ward first; what is left
// hurts. Everyone is told what is left of the ward.
func TestEmberShieldWards(t *testing.T) {
	t.Parallel()
	shield, n := skillOf(t, progress.EmberCenser, "ember_shield")
	if w := shield.Spot.Ward; w == nil || w.Absorb != 25 || w.Seconds != 6 || !shield.Spot.Friendly() || shield.Spot.Ticks() != 1 {
		t.Fatalf("ember shield: %+v", shield.Spot)
	}
	s, ann, bob, foe := pairInRun(t, progress.EmberCenser)
	s.Handle(bob.number, proto.Moved{Pos: [3]float64{ann.pos[0] - 1, ann.pos[1], ann.pos[2]}, Yaw: 0})
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0, Point: ann.pos})
	pass(s, shield.Act.HitTime()+shield.Spot.Every+0.01)
	absorb := levelledFor(s, ann.number, progress.EmberCenser, shield).Spot.Ward.Absorb
	if want := int(math.Round(25 * s.tuning().Heal(ann.char, progress.EmberCenser))); absorb != want || absorb <= 25 {
		t.Fatalf("at level 10 the ward takes %d, want %d", absorb, want)
	}
	if ann.ward != absorb || bob.ward != absorb {
		t.Fatalf("Ann's ward takes %d and Bob's %d, want %d", ann.ward, bob.ward, absorb)
	}
	told := events[proto.Warded](s, bob.number)
	if len(told) != 2 || told[0].Left != absorb || told[0].By != ann.number || told[1].Left != absorb {
		t.Errorf("Bob was told %+v", told)
	}
	most := bob.health
	s.harm(bob, foe, absorb-5, s.now)
	if bob.health != most || bob.ward != 5 {
		t.Errorf("a hit inside the ward: health %d (was %d), ward %d left", bob.health, most, bob.ward)
	}
	s.harm(bob, foe, 30, s.now)
	if want := most - (s.armoured(bob, 30) - 5); bob.ward != 0 || bob.health != want {
		t.Errorf("a hit past the ward: health %d, want %d; ward %d", bob.health, want, bob.ward)
	}
	var bobs []proto.Warded
	for _, e := range events[proto.Warded](s, ann.number) {
		if e.Who == bob.number {
			bobs = append(bobs, e)
		}
	}
	if len(bobs) != 3 || bobs[1].Left != 5 || bobs[2].Left != 0 || bobs[2].By != 0 {
		t.Errorf("Ann was told of Bob's ward %+v", bobs)
	}
	// Ann's own ward runs out with its seconds.
	pass(s, shield.Spot.Ward.Seconds)
	ann.health = 50
	s.harm(ann, foe, 10, s.now)
	if ann.health != 50-s.armoured(ann, 10) {
		t.Errorf("after its seconds the ward still took harm: health %d", ann.health)
	}
}

// A ward starts at the spot tick which gave it. Tick resolves spots before
// creature attacks, and both carry their scheduled moments, so a coarse
// tick must not let a later ward absorb an earlier hit.
func TestEmberShieldDoesNotAbsorbAnEarlierHit(t *testing.T) {
	t.Parallel()
	s, ann, bob, foe := pairInRun(t, progress.EmberCenser)
	w := &combat.Ward{Absorb: 25, Seconds: 6}
	given := s.now + 0.5
	s.giveWard(bob, ann, w, given)
	most := bob.health
	s.harm(bob, foe, 10, given-0.25)
	wantHarm := s.armoured(bob, 10)
	if bob.health != most-wantHarm || bob.ward != w.Absorb {
		t.Errorf("an earlier hit left health %d and ward %d; want %d and %d", bob.health, bob.ward, most-wantHarm, w.Absorb)
	}
}

// A keeper entering a world is told the timed combat states already on
// the keepers there; otherwise they never draw those states because the
// original Guarded and Warded events happened in another world.
func TestRaiseShieldAndWardAreToldToAnArrivingKeeper(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	s.Handle(ann.who, proto.Travel{To: proto.Grounds})
	pa := s.at(ann.who)
	raise, _ := skillOf(t, progress.SwordShield, "raise_shield")
	s.raise(pa, blow{skill: raise, lands: s.now})
	s.giveWard(pa, pa, &combat.Ward{Absorb: 25, Seconds: 6}, s.now)
	s.Events(ann.who)
	s.Events(bob.who)

	s.Handle(bob.who, proto.Travel{To: proto.Grounds})
	var guarded []proto.Guarded
	var warded []proto.Warded
	for _, e := range s.Events(bob.who) {
		switch e := e.(type) {
		case proto.Guarded:
			guarded = append(guarded, e)
		case proto.Warded:
			warded = append(warded, e)
		}
	}
	if len(guarded) != 1 || guarded[0].Who != ann.who || guarded[0].Until != pa.guardUntil {
		t.Errorf("the arriving keeper was told of the guard %+v", guarded)
	}
	if len(warded) != 1 || warded[0].Who != ann.who || warded[0].Left != pa.ward || warded[0].Until != pa.wardUntil {
		t.Errorf("the arriving keeper was told of the ward %+v", warded)
	}
}

// SparLeave keeps the keeper in the same world, so clearing their server
// states must also tell the other games to stop drawing them.
func TestRaiseShieldAndWardEndWhenLeavingTheRun(t *testing.T) {
	t.Parallel()
	raise, _ := skillOf(t, progress.SwordShield, "raise_shield")
	s, ann, bob, _ := pairInRun(t, progress.SwordShield)
	s.raise(ann, blow{skill: raise, lands: s.now})
	s.giveWard(ann, ann, &combat.Ward{Absorb: 25, Seconds: 6}, s.now)
	s.Events(ann.number)
	s.Events(bob.number)

	s.Handle(ann.number, proto.Spar{Act: proto.SparLeave})
	var guarded []proto.Guarded
	var warded []proto.Warded
	for _, e := range s.Events(bob.number) {
		switch e := e.(type) {
		case proto.Guarded:
			guarded = append(guarded, e)
		case proto.Warded:
			warded = append(warded, e)
		}
	}
	if len(guarded) != 1 || guarded[0].Who != ann.number || guarded[0].Until != s.now {
		t.Errorf("after Ann left Bob was told of the guard %+v", guarded)
	}
	if len(warded) != 1 || warded[0].Who != ann.number || warded[0].Left != 0 || warded[0].Until != s.now {
		t.Errorf("after Ann left Bob was told of the ward %+v", warded)
	}
}

// Starting a run resets everyone in the grounds. Active states from
// practice must be ended visibly rather than only cleared on the server.
func TestRaiseShieldAndWardEndWhenTheRunStarts(t *testing.T) {
	t.Parallel()
	raise, _ := skillOf(t, progress.SwordShield, "raise_shield")
	s, who := sparGrounds(t, 2)
	ann, bob := s.players[who[0]-1], s.players[who[1]-1]
	s.raise(ann, blow{skill: raise, lands: s.now})
	s.giveWard(ann, ann, &combat.Ward{Absorb: 25, Seconds: 6}, s.now)
	s.Events(ann.number)
	s.Events(bob.number)

	s.Handle(ann.number, proto.Spar{Act: proto.SparStart})
	var guarded []proto.Guarded
	var warded []proto.Warded
	for _, e := range s.Events(bob.number) {
		switch e := e.(type) {
		case proto.Guarded:
			guarded = append(guarded, e)
		case proto.Warded:
			warded = append(warded, e)
		}
	}
	if len(guarded) != 1 || guarded[0].Who != ann.number || guarded[0].Until != s.now {
		t.Errorf("when the run started Bob was told of the guard %+v", guarded)
	}
	if len(warded) != 1 || warded[0].Who != ann.number || warded[0].Left != 0 || warded[0].Until != s.now {
		t.Errorf("when the run started Bob was told of the ward %+v", warded)
	}
}

// The weapon level scales heals (#371 S3; the decision on #367): a level
// 10 Ring of Embers heals 1.54 times a tick, and the keeper level adds
// nothing.
func TestHealsGrowWithTheWeaponLevel(t *testing.T) {
	t.Parallel()
	ring, n := skillOf(t, progress.EmberCenser, "ring_of_embers")
	s, ann, bob, _, _ := armedAt(t, progress.EmberCenser, progress.MaxLevel)
	pa, pb := s.at(ann.who), s.at(bob.who)
	pa.char.Level = progress.MaxLevel
	pb.pos = pa.pos
	pb.health = 10
	s.Handle(ann.who, proto.Strike{Skill: n, Yaw: 0, Point: pa.pos})
	pass(s, ring.Act.HitTime()+ring.Spot.Every+0.01)
	if got, want := pb.health-10, int(math.Round(float64(ring.Spot.Heal)*1.54)); got != want || want <= ring.Spot.Heal {
		t.Errorf("a tick healed %d, want %d", got, want)
	}
}
