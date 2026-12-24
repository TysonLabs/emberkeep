package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The mixes (#484), each played with the weapons the game has.

// mixRun is a Sparring fight of up to four keepers, each with one of the
// four weapons at its top level, in family order: Ann the Sword & Shield,
// Bob the Bow, Cat the Fire Staff and Dan the Ember Censer. Levels and gear
// add nothing, no creature walks or attacks, and foe stands in the middle,
// the others out of the way.
type mixRun struct {
	*Server
	t                  *testing.T
	ann, bob, cat, dan *player
	foe                *thing
}

func playMix(t *testing.T) *mixRun {
	t.Helper()
	s, who := sparGrounds(t, 4)
	tune := *s.tuning()
	tune.Power.WeaponHarm = 0
	s.progress = &tune
	r := &mixRun{Server: s, t: t}
	for i, p := range []**player{&r.ann, &r.bob, &r.cat, &r.dan} {
		*p = s.players[who[i]-1]
		f := progress.Type(i)
		(*p).char.Hand = f
		(*p).char.Weapons[f].Level = progress.MaxLevel
	}
	s.Handle(r.ann.number, proto.Spar{Act: proto.SparStart})
	for i := 0; s.spar.phase != proto.SparFight && i < 5; i++ {
		passTo(s, s.spar.until+0.01)
	}
	r.foe = s.spar.foes[0]
	for i, o := range s.spar.foes {
		o.health, o.most = 1000, 1000
		o.brain.speed, o.brain.ready = 1e-9, s.now+600
		o.pos = [3]float64{proto.SparX - 6 + 2*float64(i), o.pos[1], proto.SparZ + 11}
	}
	r.foe.pos = r.at(0, 0)
	r.put(r.ann, -2, 0)
	r.put(r.bob, -8, 0)
	r.put(r.cat, -7, -3)
	r.put(r.dan, -7, 3)
	r.hush()
	return r
}

// at gives the place so far from the middle of the ring.
func (r *mixRun) at(dx, dz float64) [3]float64 {
	return [3]float64{proto.SparX + dx, groundsFloor, proto.SparZ + dz}
}

func (r *mixRun) put(p *player, dx, dz float64) {
	for range 2 {
		r.Handle(p.number, proto.Moved{Pos: r.at(dx, dz), Yaw: 0})
	}
}

// hush forgets what everyone was told.
func (r *mixRun) hush() {
	for _, p := range r.players {
		r.Events(p.number)
	}
}

// blow gives a blow of a keeper's skill by its id, that lands at a moment.
func (r *mixRun) blow(p *player, id string, point [3]float64, yaw, lands float64) blow {
	r.t.Helper()
	w := r.held(p)
	for n := range len(w.Skills) + 1 {
		if k := w.Pick(n); k.ID == id {
			return blow{skill: k, n: n, reach: w.Reach(k), family: w.Kind, point: point, from: p.pos, yaw: yaw, lands: lands}
		}
	}
	r.t.Fatalf("%s has no %q", w.Name, id)
	return blow{}
}

// lay puts a spot down now.
func (r *mixRun) lay(p *player, id string, point [3]float64) *spot {
	r.t.Helper()
	r.hit(p, r.blow(p, id, point, 0, r.now))
	if len(r.spots) == 0 {
		return nil // a pillar stands (#469)
	}
	return r.spots[len(r.spots)-1]
}

// strikeWith uses a skill as a game does, the way +X, and lets time go to
// just after its hit.
func (r *mixRun) strikeWith(p *player, id string, point [3]float64) {
	r.t.Helper()
	b := r.blow(p, id, point, 0, 0)
	if b.n > 0 {
		p.char.Loadout[b.family] = [progress.BarSlots]uint8{uint8(b.skill.Level)}
	}
	r.Handle(p.number, proto.Strike{Skill: b.n, Point: point})
	if len(p.blows) == 0 {
		r.t.Fatalf("the strike of %s was refused", id)
	}
	pass(r.Server, b.skill.Act.HitTime()+0.001)
}

// told gives the mixes a player was told of, and all they were told.
func (r *mixRun) told(p *player) (ids []string, all []proto.Event) {
	all = r.Events(p.number)
	for _, e := range of[proto.Mixed](all) {
		ids = append(ids, e.Mix)
	}
	return ids, all
}

func (r *mixRun) wantMix(id string, who, with *player) []proto.Event {
	r.t.Helper()
	_, all := r.told(r.dan)
	got := of[proto.Mixed](all)
	if len(got) != 1 || got[0].Mix != id || got[0].Who != who.number || got[0].With != with.number {
		r.t.Fatalf("told of %+v, want one %s by %d with %d", got, id, who.number, with.number)
	}
	for _, p := range []*player{who, with} {
		if !p.known.Has(id) {
			r.t.Errorf("%s has not found %s", p.name, id)
		}
	}
	return all
}

func sameTime(a, b float64) bool { return math.Abs(a-b) < 0.06 }

// Golden Arrow: every arrow through the fire leaves a small burn, one at a
// time, and the fire burns on. An arrow that does not go through it has
// none.
func TestGoldenArrow(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	g := r.lay(r.cat, "burning_ground", r.at(-4, 0))
	r.hit(r.bob, r.blow(r.bob, "triple_shot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.5)
	all := r.wantMix("golden_arrow", r.bob, r.cat)
	gold := 0
	for _, e := range of[proto.Shot](all) {
		if e.Mix == "golden_arrow" {
			gold++
		}
	}
	if gold != 3 {
		t.Errorf("%d arrows were told of as gold, want 3", gold)
	}
	if !slices.Contains(r.spots, g) || g.mixed != (castKey{}) {
		t.Error("the fire was used up")
	}
	burns := 0
	for _, b := range r.burns {
		if b.t == r.foe {
			burns++
		}
	}
	if burns != 1 {
		t.Errorf("%d burns on it, want 1", burns)
	}
	was := hurtBy(r.foe)
	pass(r.Server, 2)
	if got := hurtBy(r.foe) - was; got > 6 || got < 4 {
		t.Errorf("the burn took %d more, want up to 6", got)
	}

	o := playMix(t)
	o.lay(o.cat, "burning_ground", o.at(-4, 6))
	o.hit(o.bob, o.blow(o.bob, "", [3]float64{}, 0, o.now))
	pass(o.Server, 1)
	if ids, _ := o.told(o.dan); len(ids) != 0 || hurtBy(o.foe) != 12 {
		t.Errorf("past the fire: mixes %v, and it took %d, want 12", ids, hurtBy(o.foe))
	}
}

// Smoke Ring: the bang uses the smoke up. Each enemy it passes, in the
// smoke or not, is given once what was left and is drowsy for 3 s.
func TestSmokeRing(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	out := r.spar.foes[1]
	out.pos = r.at(6, 0) // out of the smoke and of the bang
	r.lay(r.dan, "drowsy_smoke", r.at(0, 0))
	r.hit(r.ann, r.blow(r.ann, "shield_bang", [3]float64{}, 0, r.now))
	if len(r.spots) != 0 {
		t.Fatal("the smoke is still there")
	}
	if hurtBy(out) != 0 {
		t.Error("the ring was there at once")
	}
	pass(r.Server, 1)
	all := r.wantMix("smoke_ring", r.ann, r.dan)
	if in, o := hurtBy(r.foe), hurtBy(out); in != 5+20 || o != 20 {
		t.Errorf("in the smoke it took %d, want 25; outside %d, want 20", in, o)
	}
	drowsy := statesOf(all, proto.StatusDrowsy)
	if len(drowsy) != 2 {
		t.Errorf("drowsy: %+v, want both once", drowsy)
	}
	if got := r.slowAt(out); got != 0.5 {
		t.Errorf("it walks at %v, want 0.5", got)
	}
	pass(r.Server, 3)
	if out.asleep(r.now) || r.slowAt(out) != 1 || r.slowAt(r.foe) != 1 {
		t.Error("it is not itself again after 3 s")
	}
	if e := of[proto.SpotEnded](all); len(e) != 1 || e[0].Why != proto.SpotUsed {
		t.Errorf("the end of the smoke: %+v", e)
	}
}

// Fire Whirl and Puddle Jump: all in the wider circle get what was left,
// once, and the whirl tosses them.
func TestFireWhirlAndPuddleJump(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		id, skill string
		cast      bool // Cat by herself
		radius    float64
		own       int
	}{{"fire_whirl", "spin_slash", false, 4.5, 18}, {"puddle_jump", "fire_ring", true, 5, 8}} {
		r := playMix(t)
		who := r.ann
		if c.cast {
			who = r.cat
			r.put(r.cat, -2, 0)
		}
		edge, past := r.spar.foes[1], r.spar.foes[2]
		edge.pos, past.pos = r.at(c.radius+0.2, 0), r.at(c.radius+2, 0)
		r.lay(r.cat, "burning_ground", r.at(0, 0))
		pass(r.Server, 1.01) // two of its eight ticks
		if got := hurtBy(r.foe); got != 8 {
			t.Fatalf("%s: two ticks took %d", c.id, got)
		}
		r.hit(who, r.blow(who, c.skill, [3]float64{}, 0, r.now))
		in, e, p := hurtBy(r.foe), hurtBy(edge), hurtBy(past)
		if in != 32+c.own || e != 24 || p != 0 {
			t.Errorf("%s: took %d, %d and %d, want %d, 24 and 0", c.id, in, e, p, 32+c.own)
		}
		if tossed := edge.parts.airUntil > r.now; tossed != (c.id == "fire_whirl") {
			t.Errorf("%s: tossed %v", c.id, tossed)
		}
		r.wantMix(c.id, who, r.cat)
		pass(r.Server, 0.2)
		if len(r.spots) != 0 {
			t.Errorf("%s: the fire is still there", c.id)
		}
	}
}

// Rolling Fire: the line rolls 6 blocks past its end, and gives each on its
// way once what was left.
func TestRollingFire(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, -6, 0)
	r.put(r.ann, -5, 0)
	on, past, far := r.foe, r.spar.foes[1], r.spar.foes[2]
	past.pos, far.pos = r.at(8.5, 0), r.at(12, 0)
	r.lay(r.cat, "flame_line", [3]float64{}) // from -6 to 4
	r.hit(r.ann, r.blow(r.ann, "shield_slam", [3]float64{}, 0, r.now))
	if hurtBy(on) < 18 || hurtBy(past) != 0 {
		t.Errorf("at once: %d and %d, want 18 or more and 0", hurtBy(on), hurtBy(past))
	}
	pass(r.Server, 2)
	r.wantMix("rolling_fire", r.ann, r.cat)
	want := 18
	if combat.Lands(r.held(r.ann).Skills[0].Act, 6, r.ann.pos, 0, on.pos, on.girth) {
		want += 25
	}
	if hurtBy(on) != want || hurtBy(past) != 18 || hurtBy(far) != 0 {
		t.Errorf("in the end: %d, %d and %d, want %d, 18 and 0", hurtBy(on), hurtBy(past), hurtBy(far), want)
	}
}

// Pop Goes the Cloud: what was left and a quarter more, in the cloud, and
// the ball flies on to where it bursts.
func TestPopGoesTheCloud(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, -8, 0)
	r.foe.pos = r.at(-3, 3) // in the cloud, beside the ball's way
	r.lay(r.dan, "drowsy_smoke", r.at(-3, 0))
	r.hit(r.cat, r.blow(r.cat, "fireball", [3]float64{}, 0, r.now))
	pass(r.Server, 0.3)
	r.wantMix("pop_goes_the_cloud", r.cat, r.dan)
	if got := hurtBy(r.foe); got != 25 {
		t.Errorf("it took %d, want 25", got)
	}
	if len(r.shots) != 1 {
		t.Errorf("%d balls fly on, want 1", len(r.shots))
	}
}

// Special Delivery: only the arrow with a hurt friend ahead turns, it harms
// nobody on its way, and the ring stays. With no one hurt nothing mixes.
func TestSpecialDelivery(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, 4, 0) // behind foe, on the middle arrow's way
	r.cat.health = 10
	ring := r.lay(r.dan, "ring_of_embers", r.at(-5, 0))
	r.hit(r.bob, r.blow(r.bob, "triple_shot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.6)
	all := r.wantMix("special_delivery", r.bob, r.dan)
	if r.cat.health != 22 {
		t.Errorf("Cat's health is %d, want 22", r.cat.health)
	}
	if got := hurtBy(r.foe); got != 0 {
		t.Errorf("the arrow that mends took %d", got)
	}
	blue := 0
	for _, e := range of[proto.Shot](all) {
		if e.Mix == "special_delivery" {
			blue++
			if !e.Mends {
				t.Errorf("it does not say it mends: %+v", e)
			}
		}
	}
	if blue != 1 || !slices.Contains(r.spots, ring) {
		t.Errorf("%d arrows turned blue, want 1; the ring is there: %v", blue, slices.Contains(r.spots, ring))
	}
	// The ring has mixed: another cast flies through as it is.
	r.hit(r.bob, r.blow(r.bob, "triple_shot", [3]float64{}, 0, r.now))
	pass(r.Server, 0.6)
	if ids, _ := r.told(r.dan); len(ids) != 0 || r.cat.health != 22 || hurtBy(r.foe) == 0 {
		t.Errorf("a second cast: %v, health %d, harm %d", ids, r.cat.health, hurtBy(r.foe))
	}

	o := playMix(t)
	o.put(o.cat, 4, 0)
	o.lay(o.dan, "ring_of_embers", o.at(-5, 0))
	o.hit(o.bob, o.blow(o.bob, "triple_shot", [3]float64{}, 0, o.now))
	pass(o.Server, 0.6)
	if ids, _ := o.told(o.dan); len(ids) != 0 || hurtBy(o.foe) == 0 {
		t.Errorf("with everyone whole: %v, and the arrow took %d", ids, hurtBy(o.foe))
	}
}

// Flock of Arrows: what was left of the rain is given on its ground at once
// and goes down the big arrow's line, each once.
func TestFlockOfArrows(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.foe.pos = r.at(-3, 1.5) // in the rain, off the line
	line := []*thing{r.spar.foes[1], r.spar.foes[2]}
	line[0].pos, line[1].pos = r.at(-3, 0), r.at(6, 0)
	r.lay(r.bob, "rain_of_arrows", r.at(-3, 0))
	r.hit(r.bob, r.blow(r.bob, "piercing_arrow", [3]float64{}, 0, r.now))
	pass(r.Server, 0.8)
	r.wantMix("flock_of_arrows", r.bob, r.bob)
	if a, b, c := hurtBy(r.foe), hurtBy(line[0]), hurtBy(line[1]); a != 24 || b != 24+28 || c != 24+28 {
		t.Errorf("took %d, %d and %d, want 24, 52 and 52", a, b, c)
	}
}

// Warm Blanket: a ward given in the glow runs only from when its keeper
// leaves it, and one given beside it as ever.
func TestWarmBlanket(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.dan, 0, 5)
	r.put(r.cat, 1, 5)
	r.put(r.bob, 3.2, 5)
	glow := r.lay(r.dan, "warm_glow", [3]float64{})
	r.lay(r.dan, "ember_shield", r.at(1, 5))
	pass(r.Server, 0.55)
	r.wantMix("warm_blanket", r.dan, r.dan)
	given := glow.from + 0.5
	if !sameTime(r.dan.wardUntil, glow.until+6) || !sameTime(r.cat.wardUntil, glow.until+6) || !sameTime(r.bob.wardUntil, given+6) {
		t.Fatalf("until %v, %v and %v; the glow ends at %v", r.dan.wardUntil, r.cat.wardUntil, r.bob.wardUntil, glow.until)
	}
	pass(r.Server, 1)
	r.put(r.cat, 6, 5)
	pass(r.Server, 0.05)
	left := r.now
	if !sameTime(r.cat.wardUntil, left+6) {
		t.Errorf("Cat left at %v, and her ward ends at %v", left, r.cat.wardUntil)
	}
	w := of[proto.Warded](r.Events(r.cat.number))
	if len(w) == 0 || w[len(w)-1].Until != r.cat.wardUntil {
		t.Errorf("the games were told %+v", w)
	}
	pass(r.Server, 3)
	if !sameTime(r.dan.wardUntil, glow.until+6) || len(r.mixes.blankets) != 0 {
		t.Errorf("after the glow: until %v, %d kept", r.dan.wardUntil, len(r.mixes.blankets))
	}
}

// One-Keeper Band: a charge within 2 s of the bang is half as wide again;
// a later one, or a friend's, is not.
func TestOneKeeperBand(t *testing.T) {
	t.Parallel()
	for wait, want := range map[float64]int{0.5: 22, 1.9: 22, 2.1: 0} {
		r := playMix(t)
		b := r.blow(r.ann, "shield_charge", [3]float64{}, 0, 0)
		r.foe.pos = r.at(6, b.skill.Act.Wide/2+r.foe.girth+0.3) // just beside the charge, and out of the bang
		r.hit(r.ann, r.blow(r.ann, "shield_bang", [3]float64{}, 0, r.now))
		if hurtBy(r.foe) != 0 {
			t.Fatal("the bang reached it")
		}
		pass(r.Server, wait)
		r.strikeWith(r.ann, "shield_charge", [3]float64{})
		if got := hurtBy(r.foe); got != want {
			t.Errorf("a charge %v s after the bang took %d, want %d", wait, got, want)
		}
		if want > 0 {
			r.wantMix("one_keeper_band", r.ann, r.ann)
		}
	}
}

// Starting the charge before the bang lands is not doing one after the
// other. A client may queue both blows, but the server must not mix them.
func TestOneKeeperBandStartsAfterTheBang(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	bang := r.blow(r.ann, "shield_bang", [3]float64{}, 0, 0)
	charge := r.blow(r.ann, "shield_charge", [3]float64{}, 0, 0)
	r.ann.char.Loadout[progress.SwordShield] = [progress.BarSlots]uint8{uint8(bang.skill.Level), uint8(charge.skill.Level)}
	r.Handle(r.ann.number, proto.Strike{Skill: bang.n})
	r.Handle(r.ann.number, proto.Strike{Skill: charge.n})
	pass(r.Server, charge.skill.Act.HitTime()+0.01)
	if ids, _ := r.told(r.dan); slices.Contains(ids, "one_keeper_band") {
		t.Errorf("a charge started before the bang landed mixed: %v", ids)
	}
}

// An enemy that stays where it is takes the same from a spot that is used
// up as from one that runs its time, whatever Tick and moment it is used
// up at.
func TestAMixRobsNobody(t *testing.T) {
	t.Parallel()
	for _, wait := range []float64{0, 0.3, 0.5, 1.7, 3.49, 3.74, 3.99} {
		r := playMix(t)
		g := r.lay(r.cat, "burning_ground", r.at(0, 0))
		b := r.blow(r.ann, "spin_slash", [3]float64{}, 0, g.from+wait)
		r.ann.blows = append(r.ann.blows, b)
		pass(r.Server, 5)
		if got := hurtBy(r.foe); got != 32+18 {
			t.Errorf("used up after %v s, it took %d, want 50", wait, got)
		}
		r.wantMix("fire_whirl", r.ann, r.cat)
	}
}

// A long Tick in which the fire ends: a blow that hit before its end mixes,
// one that hit after it does not, and the harm is the same.
func TestASpotThatEndsInTheTick(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		lands float64
		mixes bool
	}{{-0.2, true}, {0, true}, {0.2, false}} {
		r := playMix(t)
		g := r.lay(r.cat, "burning_ground", r.at(0, 0))
		passTo(r.Server, g.until-0.4)
		r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, g.until+c.lands))
		r.Tick(0.9)
		ids, _ := r.told(r.dan)
		if (len(ids) == 1) != c.mixes || hurtBy(r.foe) != 50 {
			t.Errorf("a blow %v s from its end: mixes %v, harm %d, want 50", c.lands, ids, hurtBy(r.foe))
		}
	}
	// An arrow that comes to the fire after its end stays an arrow.
	r := playMix(t)
	g := r.lay(r.cat, "burning_ground", r.at(-1, 0))
	passTo(r.Server, g.until-0.1)
	r.hit(r.bob, r.blow(r.bob, "", [3]float64{}, 0, r.now)) // 4.5 blocks to the fire: 0.15 s
	r.Tick(1)
	if ids, _ := r.told(r.dan); len(ids) != 0 {
		t.Errorf("an arrow after the end: %v", ids)
	}
}

// Four keepers in one Tick: two mixes of two spots both happen, each once.
func TestTwoMixesInOneTick(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.ann, 0, 0)
	r.lay(r.cat, "burning_ground", r.at(1, 0))
	r.lay(r.dan, "drowsy_smoke", r.at(-5, 0))
	r.hush()
	at := r.now + 0.01
	r.put(r.cat, -8, 0.5)
	r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, at))
	r.cat.blows = append(r.cat.blows, r.blow(r.cat, "fireball", [3]float64{}, 0, at))
	r.bob.blows = append(r.bob.blows, r.blow(r.bob, "piercing_arrow", [3]float64{}, 0, at))
	r.dan.blows = append(r.dan.blows, r.blow(r.dan, "warm_glow", [3]float64{}, 0, at))
	r.Tick(0.9)
	ids, _ := r.told(r.dan)
	slices.Sort(ids)
	if !slices.Equal(ids, []string{"fire_whirl", "pop_goes_the_cloud"}) {
		t.Errorf("mixes %v", ids)
	}
	if len(r.spots) != 1 || r.spots[0].skill.ID != "warm_glow" {
		t.Errorf("%d spots are left, want the glow", len(r.spots))
	}
}

// Two keepers, one fire, one Tick: it mixes with one of them, and the
// other's skill does what it always does.
func TestOneSpotMixesOnce(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, -1, 0)
	r.lay(r.cat, "burning_ground", r.at(0, 0))
	at := r.now + 0.01
	for range 3 { // a strange game that says it again and again
		r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, at))
	}
	r.cat.blows = append(r.cat.blows, r.blow(r.cat, "fire_ring", [3]float64{}, 0, at))
	r.Tick(0.05)
	if ids, _ := r.told(r.dan); len(ids) != 1 {
		t.Errorf("mixes %v, want one", ids)
	}
	if got := hurtBy(r.foe); got != 32+3*18+8 {
		t.Errorf("it took %d, want %d", got, 32+3*18+8)
	}
}

// One cast mixes with one spot, however many it reaches.
func TestOneCastMixesOnce(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.lay(r.dan, "drowsy_smoke", r.at(-1, 0))
	r.lay(r.dan, "drowsy_smoke", r.at(1, 0))
	r.hit(r.ann, r.blow(r.ann, "shield_bang", [3]float64{}, 0, r.now))
	if len(r.spots) != 1 {
		t.Fatalf("%d clouds are left, want 1", len(r.spots))
	}
	// Nor does a big arrow through two rains take both along.
	o := playMix(t)
	o.lay(o.bob, "rain_of_arrows", o.at(-5, 0))
	o.lay(o.bob, "rain_of_arrows", o.at(4, 0))
	o.hit(o.bob, o.blow(o.bob, "piercing_arrow", [3]float64{}, 0, o.now))
	pass(o.Server, 0.6)
	if ids, _ := o.told(o.dan); len(ids) != 1 || len(o.spots) != 1 {
		t.Errorf("a big arrow through two rains: %v, %d rains left", ids, len(o.spots))
	}
	// And a bang that made a ring does not start a band.
	r.strikeWith(r.ann, "shield_charge", [3]float64{})
	if ids, _ := r.told(r.dan); !slices.Equal(ids, []string{"smoke_ring"}) {
		t.Errorf("mixes %v", ids)
	}
}

// Who is gone takes their part with them, and nothing is left behind.
func TestAKeeperLeavesInTheMiddleOfAMix(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.lay(r.dan, "drowsy_smoke", r.at(0, 0))
	r.hit(r.ann, r.blow(r.ann, "shield_bang", [3]float64{}, 0, r.now))
	r.Leave(r.dan.number)
	pass(r.Server, 1)
	if len(r.parts.waves) != 0 {
		t.Error("Dan's ring rolls on without him")
	}
	r.lay(r.bob, "rain_of_arrows", r.at(-3, 0))
	r.hit(r.bob, r.blow(r.bob, "piercing_arrow", [3]float64{}, 0, r.now))
	pass(r.Server, 0.1)
	r.Leave(r.bob.number)
	r.lay(r.cat, "burning_ground", r.at(0, 0))
	r.ann.blows = append(r.ann.blows, r.blow(r.ann, "spin_slash", [3]float64{}, 0, r.now+0.02))
	r.Leave(r.cat.number)
	r.hush()
	pass(r.Server, 11)
	if ids, _ := r.told(r.ann); len(ids) != 0 {
		t.Errorf("a mix with one who has left: %v", ids)
	}
	if len(r.mixes.casts)+len(r.mixes.blankets) != 0 {
		t.Errorf("left over: %d casts, %d blankets", len(r.mixes.casts), len(r.mixes.blankets))
	}
}

// A found mix is found once: the keepers of both skills are told, and the
// world keeps who put the skill through.
func TestAMixIsFoundOnce(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	for range 2 {
		r.lay(r.cat, "burning_ground", r.at(0, 0))
		r.hit(r.ann, r.blow(r.ann, "spin_slash", [3]float64{}, 0, r.now))
		pass(r.Server, 0.1)
	}
	for _, c := range []struct {
		p     *player
		notes int
		first bool
	}{{r.ann, 1, true}, {r.cat, 1, true}, {r.bob, 0, false}} {
		all := r.Events(c.p.number)
		n := of[proto.CodexNote](all)
		if len(n) != c.notes || c.notes > 0 && (n[0].Entry != "fire_whirl" || n[0].First != c.first || n[0].What != proto.CodexFound) {
			t.Errorf("%s was told %+v", c.p.name, n)
		}
		if f := of[proto.Firsts](all); len(f) != 1 || len(f[0].Firsts) != 1 || f[0].Firsts[0].Who != "Ann, with Cat" {
			t.Errorf("%s was told the firsts %+v", c.p.name, f)
		}
	}
}

// A keeper alone, with their own keys: the four mixes of one weapon.
func TestAMixAlone(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, -1, 0)
	r.strikeWith(r.cat, "burning_ground", r.at(0, 0))
	r.strikeWith(r.cat, "fire_ring", [3]float64{})
	r.strikeWith(r.bob, "rain_of_arrows", r.at(0, 0))
	r.strikeWith(r.bob, "piercing_arrow", [3]float64{})
	pass(r.Server, 0.5)
	r.strikeWith(r.dan, "warm_glow", [3]float64{})
	r.strikeWith(r.dan, "ember_shield", r.dan.pos)
	pass(r.Server, 0.6)
	r.strikeWith(r.ann, "shield_bang", [3]float64{})
	r.strikeWith(r.ann, "shield_charge", [3]float64{})
	ids, _ := r.told(r.dan)
	if want := []string{"puddle_jump", "flock_of_arrows", "warm_blanket", "one_keeper_band"}; !slices.Equal(ids, want) {
		t.Errorf("mixes %v, want %v", ids, want)
	}
}

// With a Twist the skill is still the skill: Hoop is a spot that lands,
// and Popcorn's end is given with what was left.
func TestTwistsMix(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.put(r.cat, -1, 0)
	tw := &r.cat.char.Weapons[progress.FireStaff].Twists
	tw.Picks[0], tw.Picks[1] = 0, 0
	w := combat.Of(progress.FireStaff)
	for at := range tw.Picks {
		for c, t := range w.Choices(at) {
			if t.ID == "popcorn" || t.ID == "hoop" {
				tw.Picks[at] = uint8(c + 1)
			}
		}
	}
	r.lay(r.cat, "burning_ground", r.at(0, 0))
	if e := r.spots[0].skill.Spot.End; e == nil || e.Harm != 11 {
		t.Fatalf("Popcorn is not on: %+v", e)
	}
	r.hit(r.cat, r.blow(r.cat, "fire_ring", [3]float64{}, 0, r.now))
	if got := hurtBy(r.foe); got != 8*3+11 {
		t.Errorf("it took %d, want 35", got)
	}
	r.wantMix("puddle_jump", r.cat, r.cat)
	if len(r.spots) != 1 || r.spots[0].skill.ID != "fire_ring" {
		t.Errorf("spots left: %d, want the hoop", len(r.spots))
	}
}

// No Spot or Shot of a mix both heals and harms, and what mends says so.
func TestNoMixHealsAndHarms(t *testing.T) {
	t.Parallel()
	for _, m := range combat.BuiltMixes() {
		friendly := m.Mend > 0 || m.WardWaits || m.Lids != nil
		harms := m.Burn != nil || m.UsesUp() || m.Wider > 0 || m.Longer > 0 || m.Kick != nil || m.Grow != nil || m.Parade > 0 || m.Round != nil || m.Toss > 0 || m.More > 0 || m.Drowsy != nil || m.Flower != nil || m.Tuck != nil // the last two only hold
		if friendly == harms {
			t.Errorf("%s: friendly %v, harms %v", m.ID, friendly, harms)
		}
	}
}

// The straw keepers do every first skill that lies on the ground, so one
// player finds every mix alone; they rest between, listen only to who
// stands by them, and stand aside in a run.
func TestStrawKeepers(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann := s.players[who[0]-1]
	for _, m := range combat.BuiltMixes() {
		for _, id := range m.First.Skills {
			f, _ := progress.TypeByID(m.First.Weapon)
			if _, n := skillOf(t, f, id); m.Within == 0 && !s.strawHas(f, n) {
				t.Errorf("no straw keeper does %s", id)
			}
		}
	}
	for _, o := range s.mixes.straws {
		was := len(s.spots) + len(s.parts.solids)
		ann.pos = groundsDummy // the straw keepers stand in reach of each other
		s.Handle(ann.number, proto.Touch{ID: o.said.ID})
		if len(s.spots)+len(s.parts.solids) != was {
			t.Fatal("it listened to one who is far away")
		}
		sin, cos := math.Sincos(o.said.Yaw)
		ann.pos = [3]float64{o.said.Pos[0] + 2*cos, o.said.Pos[1], o.said.Pos[2] + 2*sin}
		for range 5 {
			s.Handle(ann.number, proto.Touch{ID: o.said.ID})
		}
		if n := len(s.spots) + len(s.parts.solids) - was; n != 1 {
			t.Errorf("%s: %d spots or pillars more, want 1", o.skill.ID, n)
		}
	}
	// A splash alone, with a straw keeper's fire, and a delivery to one.
	ann.char.Hand = progress.FireStaff
	s.spots = nil
	pass(s, strawRest+0.01)
	r := &mixRun{Server: s, t: t}
	for _, o := range s.mixes.straws {
		if o.skill.ID == "burning_ground" {
			ann.pos = o.said.Pos
			s.Handle(ann.number, proto.Touch{ID: o.said.ID})
			ann.pos = s.spots[0].at
			s.hit(ann, r.blow(ann, "fire_ring", [3]float64{}, 0, s.now))
		}
	}
	ann.char.Hand = progress.Bow
	for _, o := range s.mixes.straws {
		if o.skill.ID == "ring_of_embers" {
			ann.pos = o.said.Pos
			s.Handle(ann.number, proto.Touch{ID: o.said.ID})
			ann.pos = s.spots[0].at
			ann.prev = ann.pos
			s.hit(ann, r.blow(ann, "triple_shot", [3]float64{}, o.said.Yaw+math.Pi, s.now))
		}
	}
	pass(s, 0.3)
	if ids, _ := r.told(ann); !slices.Equal(ids, []string{"puddle_jump", "special_delivery"}) {
		t.Errorf("mixes %v", ids)
	}
	pass(s, strawRest+0.01)
	s.spots = nil
	s.Handle(who[1], proto.Spar{Act: proto.SparStart})
	if s.spar == nil {
		t.Fatal("no run began")
	}
	ann.pos = s.mixes.straws[0].said.Pos
	s.Handle(ann.number, proto.Touch{ID: s.mixes.straws[0].said.ID})
	if len(s.spots) != 0 {
		t.Error("it did its skill in a run")
	}
	// Who comes in is told of them.
	s.Events(who[1])
	s.Handle(who[1], proto.Travel{To: proto.Land})
	toGrounds(s, who[1], ringSpot(1))
	if l := of[proto.Laid](s.Events(who[1])); len(l) != len(s.mixes.straws) || l[0].Who != 0 {
		t.Errorf("told of %d straw keepers", len(l))
	}
}
