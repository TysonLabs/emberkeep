package server

import (
	"math"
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
func armed(t *testing.T, f progress.Family, dist, side float64) (s *Server, ann, bob *client, dummy *thing) {
	t.Helper()
	s, ann, bob, id := fight(t)
	s.at(ann.who).char.Hand = f
	dummy = thingOf(s, id)
	at := s.at(ann.who).pos
	dummy.pos = [3]float64{at[0] + dist, at[1], at[2] + side}
	return s, ann, bob, dummy
}

func TestAWeaponIsChangedOutsideAFight(t *testing.T) {
	s, ann, bob, _ := fight(t)
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Bow})
	if got := s.at(ann.who).char.Hand; got != progress.SwordShield {
		t.Fatalf("a weapon was changed in a fight: %v", got)
	}
	s.Handle(ann.who, proto.Stance{Fighting: false})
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
	s.Handle(ann.who, proto.SetWeapon{Family: progress.Families})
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
	s, ann, bob, dummy := armed(t, progress.Bow, 12, 0)
	bow := combat.Of(progress.Bow)
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
	blows := events[proto.Blow](s, bob.who)
	if len(blows) != 1 || blows[0].Family != progress.Bow {
		t.Fatalf("Bob was told %+v", blows)
	}
	pass(s, bow.Basic.Act.HitTime()+0.01)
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
	if len(got) != 1 || got[0].Harm != bow.Basic.Harm {
		t.Fatalf("hurts %+v", got)
	}
	if len(s.shots) != 0 {
		t.Error("the arrow flies on after a hit")
	}
}

func TestAnArrowLeansTowardTheNearestEnemy(t *testing.T) {
	for _, c := range []struct {
		side float64
		hits bool
	}{{1.5, true}, {-1.5, true}, {6, false}} { // atan(1.5/12) is 7°; atan(6/12) is 27°
		s, ann, _, dummy := armed(t, progress.Bow, 12, c.side)
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0})
		pass(s, 1.5)
		if hit := dummy.health != dummy.most || len(events[proto.Hurt](s, ann.who)) > 0; hit != c.hits {
			t.Errorf("a dummy %v blocks to the side: hit %v", c.side, hit)
		}
	}
}

func TestAnArrowStopsOnASolidBlockAndAtItsRange(t *testing.T) {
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

func TestBurningGroundHarmsWhatIsInsideAndIsHeldToItsRange(t *testing.T) {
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

func TestLeavingTakesAwayOnesShotsAndSpots(t *testing.T) {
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
