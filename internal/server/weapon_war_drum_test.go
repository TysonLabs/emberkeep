package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// drumSpots gives the ground of the drum's skills a player was told of
// since they last looked.
func drumSpots(s *Server, p *player) (out []proto.Spot) {
	for _, e := range s.Events(p.number) {
		if e, ok := e.(proto.Spot); ok && e.Family == progress.WarDrum {
			out = append(out, e)
		}
	}
	return out
}

// toBeat lets time go by to so long after the next big beat.
func toBeat(s *Server, after float64) {
	pass(s, 0.6)
	at := s.now - combat.DrumOff(s.now) + after
	for at <= s.now {
		at += combat.DrumRound
	}
	passTo(s, at)
}

// A Boom begun as the square meets the feet reaches further and hits
// harder; any other is a plain one, and everyone sees which it was.
func TestWarDrumBoomOnTheBeat(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		after    float64
		far      bool
		harm, xl int
	}{{0.05, false, 16, 1}, {-0.1, false, 16, 1}, {0.2, false, 16, 1}, {0.5, false, 9, 0}, {-0.4, false, 9, 0}, {1, false, 9, 0}, {0.05, true, 16, 1}, {1, true, 0, 0}} {
		r := playWeapon(t, progress.WarDrum)
		r.foe.pos = r.by(3, 0)
		if c.far {
			r.foe.pos = r.by(6+r.foe.girth, 0)
		}
		toBeat(r.Server, c.after)
		r.Events(r.bob.number)
		r.Handle(r.ann.number, proto.Strike{})
		pass(r.Server, r.held(r.ann).Basic.Act.HitTime()+0.01)
		big := 0
		for _, e := range drumSpots(r.Server, r.bob) {
			if e.Form == combat.Sector && e.Radius == 6.5 {
				big++
			}
		}
		if got := hurtBy(r.foe); got != c.harm || big != c.xl {
			t.Errorf("%+v: it took %d and %d big ones were shown", c, got, big)
		}
	}
}

// Each round everyone is told of the drummer's square once, on the one
// beat there is, and none of a drummer whose drum is put away.
func TestWarDrumTellsTheBeat(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	pass(r.Server, 0.1)
	r.Events(r.bob.number)
	pass(r.Server, 6)
	told := drumSpots(r.Server, r.bob)
	if len(told) != 3 {
		t.Fatalf("%d squares in three rounds", len(told))
	}
	for _, e := range told {
		if math.Mod(e.From, combat.DrumRound) > 1e-9 || e.Until-e.From != combat.DrumRound || e.Follow != r.ann.number || e.Radius != combat.DrumSquare || !e.Patch {
			t.Errorf("it is %+v", e)
		}
	}
	r.ann.fighting = false
	pass(r.Server, 4)
	if told := drumSpots(r.Server, r.bob); len(told) != 0 {
		t.Errorf("%d squares with the drum put away", len(told))
	}
}

// March! goes with the drummer: everyone in it runs faster and hits harder,
// and a moment after they leave it they do not.
func TestWarDrumMarch(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	r.stand(r.bob, -3, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 0.6)
	if a, b := r.ann.hasteOf(r.now), r.bob.hasteOf(r.now); a != 1.2 || b != 1.2 {
		t.Errorf("they run %v and %v", a, b)
	}
	slam := func() int {
		r.bob.char.Hand = progress.SwordShield
		r.foe.pos = [3]float64{r.bob.pos[0] + 1.5, r.foe.pos[1], r.bob.pos[2]}
		was := r.foe.health
		r.Handle(r.bob.number, proto.Strike{Skill: 1})
		pass(r.Server, combat.SwordAndShield.Skills[0].Act.HitTime()+0.01)
		return was - r.foe.health
	}
	in := slam()
	r.stand(r.bob, -14, 0)
	pass(r.Server, 0.8)
	out := slam()
	if want := int(math.Round(float64(out) * 1.15)); out == 0 || in != want {
		t.Errorf("in step Bob's slam does %d, alone %d", in, out)
	}
	if r.bob.hasteOf(r.now) != 1 {
		t.Error("he still runs faster")
	}
	r.stand(r.ann, -14, 0)
	pass(r.Server, 0.6)
	if r.bob.hasteOf(r.now) != 1.2 {
		t.Error("the march did not come along")
	}
}

// Back Off! pushes everything round the drummer away.
func TestWarDrumBackOff(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	r.foe.pos = r.by(2, 0)
	o := r.other(0, -2, 0)
	r.use(2, [3]float64{})
	if a, b := flat(r.foe.pos, r.ann.pos), flat(o.pos, r.ann.pos); math.Abs(a-6) > 0.1 || math.Abs(b-6) > 0.1 || hurtBy(r.foe) != 12 {
		t.Errorf("they are %.1f and %.1f off, with %d harm", a, b, hurtBy(r.foe))
	}
}

// hurries counts the beats a keeper's game was told to take off its waits.
func hurries(told []proto.Spot, p *player) (n int) {
	for _, e := range told {
		if e.Follow == p.number && e.Radius == combat.DrumMark && e.Skill == 3 {
			n++
		}
	}
	return n
}

// While the drum rolls, every beat of it is told to each keeper in the
// circle. It ends as the button is let go, and two drums do not add up.
func TestWarDrumRoll(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	r.stand(r.bob, -4, 0)
	r.use(3, [3]float64{})
	pass(r.Server, 6)
	told := drumSpots(r.Server, r.bob)
	if a, b := hurries(told, r.ann), hurries(told, r.bob); a != 9 || b != 9 || hurtBy(r.foe) != 0 {
		t.Errorf("%d and %d beats in a whole roll, want 9, and %d harm", a, b, hurtBy(r.foe))
	}
	r.stand(r.bob, -8, 0)
	r.use(3, [3]float64{})
	pass(r.Server, 1.1)
	r.Handle(r.ann.number, proto.Hold{Skill: 3})
	pass(r.Server, 4)
	told = drumSpots(r.Server, r.bob)
	if a, b := hurries(told, r.ann), hurries(told, r.bob); a != 3 || b != 0 {
		t.Errorf("%d beats till it was let go, want 3; %d for one who is not in it", a, b)
	}
	r.bob.char.Hand = progress.WarDrum
	r.bob.char.Weapons[progress.WarDrum].Level = progress.MaxLevel
	r.stand(r.bob, -2, 0)
	r.use(3, [3]float64{})
	r.Handle(r.bob.number, proto.Strike{Skill: 3})
	pass(r.Server, 8)
	if got := hurries(drumSpots(r.Server, r.bob), r.ann); got < 9 || got > 10 {
		t.Errorf("two drums gave %d beats", got)
	}
}

// Stomp throws everyone round the drummer up, and they forget what they
// were doing.
func TestWarDrumStomp(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	r.foe.pos = r.by(3, 0)
	r.windUp(r.foe, creature.SeedlingHop, r.ann)
	r.use(4, [3]float64{})
	if hurtBy(r.foe) != 16 || r.foe.brain.winding() || r.now >= r.foe.parts.airUntil || r.foe.parts.stopUntil <= r.now {
		t.Errorf("%d harm, winding up %v, in the air till %.2f, still till %.2f at %.2f", hurtBy(r.foe), r.foe.brain.winding(), r.foe.parts.airUntil, r.foe.parts.stopUntil, r.now)
	}
}

// Grand Parade goes down the strip in its time, and those in its way go to
// the side they are on. The Whole Parade is longer and wider, and a friend
// in its way marches for five seconds.
func TestWarDrumParades(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum)
	r.foe.pos = r.by(4, 0.8)
	far := r.other(0, 12, -0.8)
	r.use(5, [3]float64{})
	pass(r.Server, 0.6)
	if hurtBy(r.foe) != 40 || hurtBy(far) != 0 || r.foe.pos[2] < r.ann.pos[2]+2.5 {
		t.Errorf("halfway: %d and %d harm, at %.1f across", hurtBy(r.foe), hurtBy(far), r.foe.pos[2]-r.ann.pos[2])
	}
	pass(r.Server, 0.9)
	if hurtBy(far) != 40 || far.pos[2] > r.ann.pos[2]-2.5 {
		t.Errorf("at its end: %d harm, at %.1f across", hurtBy(far), far.pos[2]-r.ann.pos[2])
	}
	r = playWeapon(t, progress.WarDrum, 0, 0, 0, 0, 1)
	r.stand(r.bob, 6, 2)
	r.foe.pos = r.by(16, 2)
	r.use(5, [3]float64{})
	pass(r.Server, 4)
	if hurtBy(r.foe) == 0 || r.bob.hasteOf(r.now) != 1.2 || r.drums().steps[r.bob].harder != 1.15 {
		t.Errorf("%d harm; Bob runs %v and steps %+v", hurtBy(r.foe), r.bob.hasteOf(r.now), r.drums().steps[r.bob])
	}
	pass(r.Server, 1.2)
	if _, on := r.drums().steps[r.bob]; on || r.bob.hasteOf(r.now) != 1 {
		t.Error("Bob marches after five seconds")
	}
}

// Lay a Trail: where the drummer walked, a friend far behind runs and hits
// as in the march. Big Boots: a boot stamps on the nearest enemy on every
// big beat.
func TestWarDrumMarchTwists(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum, 1)
	r.stand(r.bob, 0, 0)
	r.use(1, [3]float64{})
	for range 14 {
		r.stand(r.ann, 1, 0)
		pass(r.Server, 0.1)
	}
	pass(r.Server, 0.7)
	if r.bob.hasteOf(r.now) != 1.2 || r.drums().steps[r.bob].harder != 1.15 {
		t.Errorf("Bob, %.0f behind, runs %v", flat(r.ann.pos, r.bob.pos), r.bob.hasteOf(r.now))
	}
	pass(r.Server, 11)
	if n := len(r.drums().prints); n != 0 || r.bob.hasteOf(r.now) != 1 {
		t.Errorf("%d prints are left", n)
	}
	r = playWeapon(t, progress.WarDrum, 2)
	r.foe.pos = r.by(4, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 9)
	k, _ := combat.Own[combat.Boots](&r.skills[0])
	if got := hurtBy(r.foe); got < 3*k.Harm || got > 4*k.Harm {
		t.Errorf("the boots took %d", got)
	}
}

// I Said Back Off! says it again a second later; Make Way! opens a path
// ahead and leaves what is behind.
func TestWarDrumBackOffTwists(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum, 0, 1)
	r.foe.pos = r.by(2, 0)
	r.use(2, [3]float64{})
	r.foe.pos = r.by(2, 0) // straight back
	pass(r.Server, 1.05)
	if got := hurtBy(r.foe); got != 2*r.skills[1].Harm || flat(r.foe.pos, r.ann.pos) < 5 {
		t.Errorf("twice took %d, and it is %.1f off", got, flat(r.foe.pos, r.ann.pos))
	}
	r = playWeapon(t, progress.WarDrum, 0, 2)
	r.foe.pos = r.by(7, 0.5)
	back := r.other(0, -2, 0)
	r.use(2, [3]float64{})
	pass(r.Server, 0.7)
	if hurtBy(r.foe) == 0 || hurtBy(back) != 0 || r.foe.pos[2] < r.ann.pos[2]+2 {
		t.Errorf("ahead %d harm, %.1f to the side; behind %d", hurtBy(r.foe), r.foe.pos[2]-r.ann.pos[2], hurtBy(back))
	}
}

// Louder, Louder! grows to far friends; Everybody Drum beats on for three
// seconds round each keeper who was in it.
func TestWarDrumRollTwists(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum, 0, 0, 1)
	r.stand(r.bob, -7, 0)
	r.use(3, [3]float64{})
	pass(r.Server, 6)
	if got := hurries(drumSpots(r.Server, r.bob), r.bob); got < 2 || got > 5 {
		t.Errorf("one 7 blocks off had %d beats", got)
	}
	r = playWeapon(t, progress.WarDrum, 0, 0, 2)
	r.stand(r.bob, -4, 0)
	r.use(3, [3]float64{})
	r.Handle(r.ann.number, proto.Hold{Skill: 3})
	r.Events(r.bob.number)
	r.stand(r.bob, -9, 0)
	pass(r.Server, 5)
	told := drumSpots(r.Server, r.bob)
	if a, b := hurries(told, r.ann), hurries(told, r.bob); a < 5 || b < 5 || a > 7 || b > 7 {
		t.Errorf("after it %d and %d beats", a, b)
	}
}

// Hopscotch is three stomps in a row; Bouncy Ground tosses whoever stays.
func TestWarDrumStompTwists(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum, 0, 0, 0, 1)
	r.foe.pos = r.by(3, 0)
	far := r.other(0, 9, 0)
	r.use(4, [3]float64{})
	pass(r.Server, 0.7)
	if hurtBy(r.foe) == 0 || hurtBy(far) != r.skills[3].Harm {
		t.Errorf("the first took %d, the third %d", hurtBy(r.foe), hurtBy(far))
	}
	r = playWeapon(t, progress.WarDrum, 0, 0, 0, 2)
	r.foe.pos = r.by(3, 0)
	r.use(4, [3]float64{})
	first := hurtBy(r.foe)
	r.foe.pos = r.by(3, 0)
	pass(r.Server, 5)
	o, _ := combat.Own[combat.SoftGround](&r.skills[3])
	if got := hurtBy(r.foe) - first; got != 3*o.Harm {
		t.Errorf("the ground took %d in its four seconds, want %d", got, 3*o.Harm)
	}
}

// Who goes down or leaves takes the beat along.
func TestWarDrumEndsWithItsDrummer(t *testing.T) {
	t.Parallel()
	r := playWeapon(t, progress.WarDrum, 1, 0, 2, 2)
	r.use(1, [3]float64{})
	r.use(4, [3]float64{})
	pass(r.Server, 0.5)
	r.Leave(r.ann.number)
	pass(r.Server, 1)
	if d := r.drums(); len(d.rounds)+len(d.prints)+len(d.soft)+len(d.small) != 0 {
		t.Errorf("%+v is left", d)
	}
}
