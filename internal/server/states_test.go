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

// Fire Ring pushes what it hit away from the keeper (S3): knock_blocks
// from the file.
func TestFireRingPushes(t *testing.T) {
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
	snare, n := skillOf(t, progress.Bow, "snare_arrow")
	if snare.Shot == nil || snare.Shot.Pin != 2.5 || snare.Harm != 10 {
		t.Fatalf("snare arrow: %+v", snare)
	}
	s, ann, _, foe := pairInRun(t, progress.Bow)
	if s.slowAt(foe) != 1 {
		t.Fatalf("before the arrow the creature walks at %v", s.slowAt(foe))
	}
	s.Handle(ann.number, proto.Strike{Skill: n, Yaw: 0})
	pass(s, snare.Act.HitTime()+0.2)
	if got := s.slowAt(foe); got != 0 {
		t.Fatalf("a pinned creature walks at %v, want 0", got)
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

// The weapon level scales heals (#371 S3; the decision on #367): a level
// 10 Ring of Embers heals 1.54 times a tick, and the keeper level adds
// nothing.
func TestHealsGrowWithTheWeaponLevel(t *testing.T) {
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
