package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Mighty Slam (#322): the server's slam hits harder with the perk picked,
// and not before the weapon reaches the perk's level.
func TestAPickedPerkChangesTheBlow(t *testing.T) {
	t.Parallel()
	slam := combat.SwordAndShield.Skills[0]
	for _, c := range []struct {
		level int
		want  int
	}{{2, atLevel(slam.Harm, 2)}, {3, atLevel(int(math.Round(float64(slam.Harm)*1.15)), 3)}} {
		s, ann, _, dummy := armed(t, progress.SwordShield, 2, 0)
		w := &s.at(ann.who).char.Weapons[progress.SwordShield]
		w.Level, w.Perks[0] = c.level, 1 // Mighty Slam
		s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
		pass(s, slam.Act.HitTime()+0.05)
		if got := dummy.most - dummy.health; got != c.want {
			t.Errorf("weapon level %d: the slam took %d, want %d", c.level, got, c.want)
		}
	}
}

// fullDraw is a full draw of the Bow's arrow, in ms (#341): its whole
// harm at its whole speed.
var fullDraw = int(combat.Of(progress.Bow).Basic.Draw.Full * 1000)

// Far Shot adds its harm only on the far half of the arrow's range.
func TestFarShotHitsHarderFarAway(t *testing.T) {
	t.Parallel()
	bow := combat.Of(progress.Bow)
	for _, c := range []struct {
		dist float64
		far  bool
	}{{4, false}, {bow.Basic.Shot.Range * 0.8, true}} {
		s, ann, _, dummy := armed(t, progress.Bow, c.dist, 0)
		w := &s.at(ann.who).char.Weapons[progress.Bow]
		w.Level, w.Perks[1] = 5, 1 // Far Shot
		s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: fullDraw})
		pass(s, bow.Basic.Act.HitTime()+bow.Basic.Shot.Range/bow.Basic.Shot.Speed+0.1)
		want := fullDrawn(atLevel(bow.Basic.Harm, 5)) // Far Shot is added where the arrow lands
		if c.far {
			want = int(math.Round(float64(want) * 1.15))
		}
		if got := dummy.most - dummy.health; got != want {
			t.Errorf("a dummy %.0f blocks away took %d, want %d", c.dist, got, want)
		}
	}
}

// Far Shot uses where the arrow actually meets the target, not the end of
// the quarter-block simulation step containing that meeting.
func TestFarShotUsesTheDistanceAtCollision(t *testing.T) {
	t.Parallel()
	bow := combat.Of(progress.Bow)
	threshold := bow.Basic.Shot.Range * combat.FarShare
	s, ann, _, dummy := armed(t, progress.Bow, threshold, 0)
	p := s.at(ann.who)
	dummy.pos[0] = p.pos[0] + threshold + dummy.girth + bow.Basic.Shot.Width/2 - 0.01
	w := &p.char.Weapons[progress.Bow]
	w.Level, w.Perks[1] = 5, 1 // Far Shot
	s.Handle(ann.who, proto.Strike{Skill: 0, Yaw: 0, Draw: fullDraw})
	pass(s, bow.Basic.Act.HitTime()+bow.Basic.Shot.Range/bow.Basic.Shot.Speed+0.1)
	if got, want := dummy.most-dummy.health, fullDrawn(atLevel(bow.Basic.Harm, 5)); got != want {
		t.Fatalf("an arrow that hit before halfway took %d, want %d", got, want)
	}
}

// atLevel gives a harm at a weapon level, for a level 1 keeper (#367).
func atLevel(harm, level int) int {
	return int(math.Round(float64(harm) * (1 + progress.Built().Power.WeaponHarm*float64(level-1))))
}

// fullDrawn gives an arrow's harm after a full draw's bonus (#366).
func fullDrawn(harm int) int {
	return int(math.Round(float64(harm) * combat.Of(progress.Bow).Basic.Draw.FullBonus))
}

// Wide Rain: the Spot the others are told of is the larger one.
func TestWideRainIsTold(t *testing.T) {
	t.Parallel()
	s, ann, bob, dummy := armed(t, progress.Bow, 6, 0)
	w := &s.at(ann.who).char.Weapons[progress.Bow]
	w.Level, w.Perks[0] = 3, 2 // Wide Rain
	rain := combat.Of(progress.Bow).Skills[0]
	s.Events(bob.who)
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0, Point: dummy.pos})
	pass(s, rain.Act.HitTime()+0.01)
	spots := events[proto.Spot](s, bob.who)
	if len(spots) != 1 || math.Abs(spots[0].Radius-rain.Spot.Radius*1.15) > 1e-9 {
		t.Errorf("spots %+v, want radius %v", spots, rain.Spot.Radius*1.15)
	}
}

// masterInRun starts a Sparring run with one keeper holding a family's
// weapon at level 10 with its mastery, in the fight, beside the first
// creature.
func masterInRun(t *testing.T, f progress.Family, mastered bool) (s *Server, ann int, foe *thing) {
	t.Helper()
	s, who := sparGrounds(t, 1)
	ann = who[0]
	p := s.players[ann-1]
	p.char.Hand = f
	p.char.Weapons[f].Level = progress.MaxLevel
	if mastered {
		p.char.Weapons[f].Mastery = 1
	}
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	for i := 0; s.spar.phase != proto.SparFight && i < 5; i++ {
		passTo(s, s.spar.until+0.01) // the banner, then the spawn cue
	}
	foe = s.spar.foes[0]
	foe.health = 1000 // the slam must not beat it
	s.Handle(ann, proto.Moved{Pos: [3]float64{foe.pos[0] - 2, foe.pos[1], foe.pos[2]}, Yaw: 0})
	return s, ann, foe
}

// Mighty Shield Slam pushes a creature it hits away; without the mastery
// the slam does not.
func TestMightyShieldSlamPushesBack(t *testing.T) {
	t.Parallel()
	slam := combat.SwordAndShield.Skills[0]
	for _, mastered := range []bool{false, true} {
		s, ann, foe := masterInRun(t, progress.SwordShield, mastered)
		p := s.players[ann-1]
		foe.brain.ready = s.now + 60 // no wind-up during the test
		s.Handle(ann, proto.Strike{Skill: 1, Yaw: 0})
		before := flat(foe.pos, p.pos)
		pass(s, slam.Act.HitTime()+0.01)
		got := flat(foe.pos, p.pos) - before
		if mastered && got < combat.MasteryKnock/2 || !mastered && got > 0.5 {
			t.Errorf("mastered %v: the creature went %.2f blocks further away", mastered, got)
		}
	}
}

// Sticky Rain slows creatures under it and in the patch it leaves, until
// the patch ends; the world is told of the patch.
func TestStickyRainSlowsCreatures(t *testing.T) {
	t.Parallel()
	rain := combat.Of(progress.Bow).Skills[0]
	s, ann, foe := masterInRun(t, progress.Bow, true)
	freeze(s)
	s.Handle(ann, proto.Strike{Skill: 1, Yaw: 0, Point: foe.pos})
	pass(s, rain.Act.HitTime()+0.1)
	if got := s.slowAt(foe); got != combat.StickySlow {
		t.Fatalf("under the rain it walks at %v", got)
	}
	sparHeard(s, ann)
	pass(s, rain.Spot.Seconds+1)
	if got := s.slowAt(foe); got != combat.StickySlow {
		t.Errorf("in the patch it walks at %v", got)
	}
	var patches int
	for _, e := range s.Events(ann) {
		if sp, ok := e.(proto.Spot); ok && !sp.Heal && sp.Until-sp.From > combat.MasterySticky-1e-6 {
			patches++
			if !sp.Patch {
				t.Error("the patch is not told as one: a game would rain arrows on it (#341)")
			}
		} else if ok && sp.Patch {
			t.Error("the rain itself is told as a patch")
		}
	}
	if patches != 1 {
		t.Errorf("told of %d patches", patches)
	}
	pass(s, combat.MasterySticky)
	if got := s.slowAt(foe); got != 1 {
		t.Errorf("after the patch it walks at %v", got)
	}
}
