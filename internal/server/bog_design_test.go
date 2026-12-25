package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Design's answers on the Bubbling Bog's attacks (#567), each as a keeper
// meets it.

// bogHit plays on from an attack's wind-up to just after its hit, and says
// whether it hurt the keeper.
func bogHit(s *Server, who int, w proto.WindUp) (hurt bool) {
	for end := w.Start + w.WindUp + 0.1; s.now < end; {
		s.Tick(0.05)
		for _, e := range fightHeard(s, who) {
			if h, ok := e.(proto.PlayerHurt); ok && math.Abs(h.At-(w.Start+w.WindUp)) < 1e-9 {
				hurt = true
			}
		}
	}
	return hurt
}

// bogStart is bogFoe with its attack started at once on a keeper d blocks
// away, or its special.
func bogStart(t *testing.T, kind int, a *creature.Attack, d float64) (*Server, int, *thing, proto.WindUp) {
	t.Helper()
	s, who, foe := bogFoe(t, kind, d)
	fightHeard(s, who)
	foe.brain.target = s.players[who-1]
	s.windUp(foe, a, s.players[who-1])
	for _, e := range fightHeard(s, who) {
		if w, ok := e.(proto.WindUp); ok && w.ID == foe.id {
			return s, who, foe, w
		}
	}
	t.Fatalf("%s was not told", a.Name)
	return nil, 0, nil, proto.WindUp{}
}

// The Bog Slam's circle is round the bear: it hits a keeper behind it, and
// everyone it may start on, and no one past its edge.
func TestTheBogSlamIsRoundTheBear(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		aimed, stands float64 // where the keeper was at the start, and is at the hit
		hit           bool
	}{{3.5, 3.5, true}, {2.9, 2.9, true}, {2.9, -3.4, true}, {2.9, 3.6, false}, {3.5, 5, false}} {
		s, who, foe, w := bogStart(t, proto.SwampBear, creature.BogSlam, c.aimed)
		if w.At != foe.pos {
			t.Errorf("the circle is at %v, the bear at %v", w.At, foe.pos)
		}
		s.players[who-1].pos[0] = foe.pos[0] + c.stands
		if got := bogHit(s, who, w); got != c.hit {
			t.Errorf("a keeper %v from the bear: hit %v, want %v", c.stands, got, c.hit)
		}
	}
}

// The mage casts its Hex as its first special on a keeper who stands still
// 8 blocks off, right after its first bolt, and hits.
func TestTheMageCastsItsHexFromWhereItStands(t *testing.T) {
	t.Parallel()
	s, who, foe := bogFoe(t, proto.BogGoblinMage, 8)
	began := s.now
	for s.now < began+8 {
		s.Tick(0.05)
		for _, e := range fightHeard(s, who) {
			w, ok := e.(proto.WindUp)
			if !ok || w.ID != foe.id || w.Attack != creature.BogHex.ID {
				continue
			}
			if at := s.players[who-1].pos; flat(w.At, at) > 1e-9 {
				t.Errorf("the circle is at %v, the keeper at %v", w.At, at)
			}
			if d := flat(foe.pos, w.At); d < 4.5-0.01 || d > 6 {
				t.Errorf("it casts from %v blocks", d)
			}
			if !bogHit(s, who, w) {
				t.Error("the Hex missed a keeper who stood still")
			}
			t.Logf("the Hex came after %.1f s", w.Start-began)
			return
		}
	}
	t.Fatal("no Hex in 8 seconds")
}

// The Heavy Claw Swipe covers 2.5 blocks. It hits a keeper who stands still
// at any distance it starts from, and no one farther out than its claws.
func TestTheClawSwipeHitsAsFarAsTheClaws(t *testing.T) {
	t.Parallel()
	a := creature.ClawSwipe
	if a.Length != 2.5 {
		t.Errorf("the strip is %v long", a.Length)
	}
	for d := 1.6; d <= a.Range; d += 0.15 {
		s, who, _, w := bogStart(t, proto.SwampBear, a, d)
		if !bogHit(s, who, w) {
			t.Errorf("a keeper who stands %v away is missed", d)
		}
	}
	s, who, foe, w := bogStart(t, proto.SwampBear, a, 2.8)
	s.players[who-1].pos[0] = foe.pos[0] + 3.2
	if bogHit(s, who, w) {
		t.Error("a keeper past the claws is hit by empty air")
	}
	// It walks up and does the same, with its stand, its start and its
	// strip as they are.
	s, who, foe = bogFoe(t, proto.SwampBear, 8)
	if w := untilWindUp(t, s, who, foe.id); w.Attack != a.ID || !bogHit(s, who, w) {
		t.Errorf("it walked up, and attack %d missed", w.Attack)
	}
	foe.brain.ready, foe.brain.specialAt = s.now+3, s.now+100
	pass(s, 2.5)
	if w := untilWindUp(t, s, who, foe.id); !bogHit(s, who, w) {
		t.Errorf("its next, from its stand %v away, missed", flat(foe.pos, s.players[who-1].pos))
	}
}

// The Bounce-Splat lands in the middle of its circle at the hit, nearer or
// farther than its clip draws, and starts on no one past its longest leap.
func TestTheBounceSplatLandsOnItsCircle(t *testing.T) {
	t.Parallel()
	for _, d := range []float64{1, 2, 2.6, 3} {
		s, who, foe, w := bogStart(t, proto.BarfBlob, creature.BounceSplat, d)
		if !bogHit(s, who, w) {
			t.Errorf("a keeper %v away is missed", d)
		}
		if off := flat(foe.pos, w.At); off > 0.01 {
			t.Errorf("from %v away it lands %v from the middle of its circle", d, off)
		}
	}
	b := &brain{}
	if a := b.pick(manners[proto.BarfBlob], 3.01); a != nil {
		t.Errorf("it starts %s on a target past its longest leap", a.Name)
	}
}

// houndSnout is how far the Barf Hound's snout is ahead of its middle at
// most in its Triple-Bite, in blocks: measured on the model over the clip.
const houndSnout = 3.16

// The Triple-Bite stops with the snout 0.8 to 1 block in front of its
// target, from any distance it starts from, and hits. A game told the
// WindUp has the creature in the same place.
func TestTheTripleBiteStopsInFrontOfItsTarget(t *testing.T) {
	t.Parallel()
	a := creature.TripleBite
	for _, d := range []float64{manners[proto.BarfHound].stand, 4.3, 4.7, 5} {
		s, who, foe, w := bogStart(t, proto.BarfHound, a, d)
		from, near := foe.pos, math.Inf(1)
		hurt := false
		for s.now < w.Start+a.RecoverEnd {
			s.Tick(0.05)
			for _, e := range fightHeard(s, who) {
				_, h := e.(proto.PlayerHurt)
				hurt = hurt || h
			}
			near = min(near, flat(foe.pos, s.players[who-1].pos)-houndSnout)
		}
		if got, want := flat(foe.pos, from), a.Forward(a.RecoverEnd, w.Radius); math.Abs(got-want) > 0.01 {
			t.Errorf("from %v away the server has it end %v along, a game %v", d, got, want)
		}
		if near < 0.8 || near > 1 {
			t.Errorf("from %v away its snout ends %v from its target", d, near)
		}
		if !hurt {
			t.Errorf("from %v away it missed a keeper who stood still", d)
		}
	}
	// One nearer than that is bitten where the hound stands.
	s, who, foe, w := bogStart(t, proto.BarfHound, a, 3.2)
	from := foe.pos
	if !bogHit(s, who, w) || flat(foe.pos, from) > 0.01 {
		t.Errorf("a near keeper: the hound moved %v", flat(foe.pos, from))
	}
}

// The Slime-Lob hits as the slime lands, and never before it leaves the
// jaws.
func TestTheSlimeLobHitsAsTheSlimeLands(t *testing.T) {
	t.Parallel()
	a, k := creature.SlimeLob, creature.Named("barf_hound")
	lobs := 0
	for _, m := range k.SpecialClip.Marks {
		if m.VFX != "barf_lob" {
			continue
		}
		lobs++
		// It falls 2.4 to 2.8 blocks at 13 blocks/s2 (abilities.json).
		if fly := a.WindUp - m.At; fly < 0.5 || fly > 0.66 {
			t.Errorf("the slime leaves %s %.2f s before the hit", m.Bone, fly)
		}
	}
	if lobs != 3 {
		t.Errorf("%d jaws lob", lobs)
	}
	for _, d := range []float64{manners[proto.BarfHound].stand, 6} {
		s, who, _, w := bogStart(t, proto.BarfHound, a, d)
		if !bogHit(s, who, w) {
			t.Errorf("a keeper who stands %v away is missed", d)
		}
	}
}
