package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The shapes the later weapons share (#469, docs/weapons.md), each played
// from a weapon's file as in parts_test.go: foe is 2 blocks before Ann.

// press strikes with a skill as its second press.
func (r *partRun) press(n int) {
	r.Handle(r.ann.number, proto.Strike{Skill: n, Press: 1})
	if len(r.ann.blows) > 0 {
		pass(r.Server, r.skills[n-1].Again.Skill.Act.HitTime()+0.001)
	}
}

// A fan is as long and as wide as the data says, whatever its clip.
func TestAFanHitsItsGround(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"clip":"cast","fan":{"reach_blocks":5,"arc_deg":120}`)
	side, behind := r.other(0, 2, 3), r.other(1, -3, 0)
	r.use(1, [3]float64{})
	if a, b, c := hurtBy(r.foe), hurtBy(side), hurtBy(behind); a != 10 || b != 10 || c != 0 {
		t.Errorf("they took %d, %d and %d, want 10, 10 and 0", a, b, c)
	}
	behind.pos = r.by(8, 0)
	r.use(1, [3]float64{})
	if got := hurtBy(behind); got != 0 {
		t.Errorf("one 8 blocks off took %d", got)
	}
}

// A held skill hits at its hit and again and again where its keeper is, no
// longer than its most, and ends as the button is let go.
func TestAHeldSkill(t *testing.T) {
	t.Parallel()
	const spin = `"harm":6,"self":true,"around":{"radius_blocks":3},"held":{"most_s":2,"every_s":0.5,"walk_share":0.6,"shots":{"does":"stop"}}`
	r := playPart(t, spin)
	r.use(1, [3]float64{})
	pass(r.Server, 0.6)
	if got := hurtBy(r.foe); got != 12 || len(r.parts.parries) != 1 {
		t.Fatalf("after two turns it took %d (want 12), with %d parries (want 1)", got, len(r.parts.parries))
	}
	r.stand(r.ann, -8, 0)
	pass(r.Server, 0.5)
	if got := hurtBy(r.foe); got != 12 {
		t.Errorf("its keeper walked away and it took %d, want 12 still", got)
	}
	r.stand(r.ann, 8, 0)
	pass(r.Server, 5)
	if got := hurtBy(r.foe); got != 24 {
		t.Errorf("held for ever it took %d, want 4 turns of 6", got)
	}
	r.use(1, [3]float64{})
	r.Handle(r.ann.number, proto.Hold{Skill: 1})
	pass(r.Server, 2)
	if got := hurtBy(r.foe); got != 30 || len(r.ann.blows) != 0 || len(r.parts.parries) != 0 {
		t.Errorf("let go it took %d (want 30), %d blows and %d parries are left", got, len(r.ann.blows), len(r.parts.parries))
	}
	// Let go before the hit it hits once, and a dodge roll ends it.
	r.Handle(r.ann.number, proto.Strike{Skill: 1})
	r.Handle(r.ann.number, proto.Hold{Skill: 1})
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != 36 {
		t.Errorf("a tap took it to %d, want 36", got)
	}
	r.use(1, [3]float64{})
	r.Handle(r.ann.number, proto.Roll{})
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != 42 || len(r.parts.parries) != 0 {
		t.Errorf("a roll left it at %d (want 42) with %d parries", got, len(r.parts.parries))
	}
}

// Louder, Louder!: the circle is bigger at each turn, for what it hits and
// for what is shown.
func TestAHeldSkillThatGrows(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":6,"self":true,"around":{"radius_blocks":2},"held":{"most_s":2,"every_s":0.5,"walk_share":0.5,"grow_blocks":2,"grow_to_blocks":5}`)
	far := r.other(0, 0, 5)
	r.use(1, [3]float64{})
	pass(r.Server, 3)
	if a, b := hurtBy(r.foe), hurtBy(far); a != 30 || b != 18 {
		t.Errorf("they took %d and %d, want 30 and 18: the last three turns reach 5 blocks", a, b)
	}
	var sizes []float64
	for _, e := range events[proto.Spot](r.Server, r.bob.number) {
		sizes = append(sizes, e.Radius)
	}
	if !slices.Equal(sizes, []float64{2, 4, 5, 5, 5}) {
		t.Errorf("Bob saw circles of %v", sizes)
	}
}

// Bouncy Ball and Hop, Hop, Hop: circles one after another along a line,
// or on whoever is nearest, each on an enemy it has not been to.
func TestSkips(t *testing.T) {
	t.Parallel()
	const ball = `"harm":10,"skips":{"count":3,"apart_blocks":3,"every_s":0.3,"radius_blocks":1.5`
	r := playPart(t, ball+`}`)
	r.stand(r.ann, -1, 0) // foe is 3 off, under the first
	last, off := r.other(0, 9, 0), r.other(1, 6, 5)
	r.use(1, [3]float64{})
	if a, b := hurtBy(r.foe), hurtBy(last); a != 10 || b != 0 {
		t.Fatalf("the first took %d and %d, want 10 and 0", a, b)
	}
	pass(r.Server, 1)
	if a, b, c := hurtBy(r.foe), hurtBy(last), hurtBy(off); a != 10 || b != 10 || c != 0 {
		t.Errorf("they took %d, %d and %d, want 10, 10 and 0", a, b, c)
	}
	r = playPart(t, ball+`,"seeks":true}`)
	near, next := r.other(0, 4, 4), r.other(1, 4, 9)
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if a, b, c := hurtBy(r.foe), hurtBy(near), hurtBy(next); a != 10 || b != 10 || c != 10 {
		t.Errorf("seeking they took %d, %d and %d, want 10 each", a, b, c)
	}
}

// What stands still neither walks nor attacks, and loses its wind-up; a
// blow, a shot, a circle, a wave and a spot all do it.
func TestAHitStopsACreature(t *testing.T) {
	t.Parallel()
	for name, fields := range map[string]string{
		"blow":   `"harm":10,"stop_s":2`,
		"shot":   `"stop_s":2,` + oneShot + `}`,
		"circle": `"harm":10,"stop_s":2,"self":true,"around":{"radius_blocks":4}`,
		"wave":   `"harm":10,"stop_s":2,"self":true,"wave":{"to_blocks":5,"blocks_s":20,"thick_blocks":1}`,
		"spot":   `"harm":10,"stop_s":2,` + castSpot + `}`,
		"skips":  `"harm":10,"stop_s":2,"skips":{"count":2,"apart_blocks":2,"every_s":0.3,"radius_blocks":1.5}`,
	} {
		r := playPart(t, fields)
		r.windUp(r.foe, creature.MudLob, r.ann)
		slow := *r.foe.brain.attack // a copy: the attack itself is every test's
		slow.WindUp = 9             // long enough for each to come first
		r.foe.brain.attack = &slow
		r.use(1, r.foe.pos)
		pass(r.Server, 0.55)
		if hurtBy(r.foe) == 0 || r.now >= r.foe.parts.stopUntil || r.foe.brain.attack != nil || r.pace(r.foe) != 0 {
			t.Errorf("%s: took %d, stands until %.2f at %.2f, attack %v, pace %v", name, hurtBy(r.foe), r.foe.parts.stopUntil, r.now, r.foe.brain.attack, r.pace(r.foe))
		}
		var told bool
		for _, e := range events[proto.Status](r.Server, r.bob.number) {
			told = told || e.What == proto.StatusHeld && e.Thing == r.foe.id
		}
		if !told {
			t.Errorf("%s: Bob was not told", name)
		}
		pass(r.Server, 3)
		if name != "spot" && r.pace(r.foe) == 0 {
			t.Errorf("%s: it stands for ever", name)
		}
	}
	r := playPart(t, `"harm":10,"stop_s":2`)
	r.foe.brain.rooted = true
	r.use(1, [3]float64{})
	if got := r.slowAt(r.foe); got != combat.PinBoss {
		t.Errorf("a rooted one walks at %v, want %v", got, combat.PinBoss)
	}
}

// A shot pushes the way it flies.
func TestAShotPushes(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"knock_blocks":2,`+oneShot+`}`)
	was := r.foe.pos
	r.use(1, [3]float64{})
	pass(r.Server, 0.5)
	if got := r.foe.pos[0] - was[0]; math.Abs(got-2) > 0.05 {
		t.Errorf("it was pushed %.2f, want 2", got)
	}
}

// A mark goes off by itself in its time, on everyone round its creature.
func TestAMarkGoesOff(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"mark":{"seconds":2,"harm":12,"radius_blocks":3}`)
	near, far := r.other(0, 2, 2), r.other(1, 2, 8)
	near.pos = r.by(2, 2.5) // out of the slam
	r.use(1, [3]float64{})
	pass(r.Server, 1.9)
	was, side := hurtBy(r.foe), hurtBy(near)
	if was != 10 {
		t.Fatalf("before the mark goes off it took %d, want 10", was)
	}
	pass(r.Server, 0.2)
	if a, b, c := hurtBy(r.foe), hurtBy(near), hurtBy(far); a != 22 || b != side+12 || c != 0 {
		t.Errorf("they took %d, %d and %d, want 22, %d and 0", a, b, c, side+12)
	}
	if len(r.parts.tags) != 0 {
		t.Error("the mark is left")
	}
}

// Calling Card and Final Notice: a friend's hit sets a mark off, its own
// keeper's does not, and a skill that sets off lets every mark go.
func TestWhatSetsAMarkOff(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"mark":{"seconds":9,"harm":12,"friend_hit":true}`, `"harm":1,"self":true,"around":{"radius_blocks":1.5},"sets_off":true`)
	r.use(1, [3]float64{})
	r.hurt(r.ann, r.foe, 1, r.now)
	pass(r.Server, 0.1)
	if got := hurtBy(r.foe); got != 11 {
		t.Fatalf("Ann's own hit set it off: it took %d, want 11", got)
	}
	r.hurt(r.bob, r.foe, 1, r.now)
	pass(r.Server, 0.1)
	if got := hurtBy(r.foe); got != 24 {
		t.Fatalf("after Bob's hit it took %d, want 24", got)
	}
	r.use(1, [3]float64{})
	r.stand(r.ann, -8, 0) // the stamp reaches nobody
	r.use(2, [3]float64{})
	pass(r.Server, 0.1)
	if got := hurtBy(r.foe); got != 46 {
		t.Errorf("set off it took %d, want 46", got)
	}
}

// A second press does its own skill, once and only in its time.
func TestASecondPressOnTheServer(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"self":true,"around":{"radius_blocks":3},"again":{"within_s":2,"change":{"harm":7,"toss_blocks":2}}`)
	r.press(1)
	if got := hurtBy(r.foe); got != 0 {
		t.Fatalf("a second press with no first took %d", got)
	}
	r.use(1, [3]float64{})
	r.press(1)
	if got := hurtBy(r.foe); got != 17 || !(r.foe.parts.airUntil > r.now) {
		t.Fatalf("it took %d (want 17), in the air until %v", got, r.foe.parts.airUntil)
	}
	r.press(1)
	if got := hurtBy(r.foe); got != 17 {
		t.Errorf("a third press took it to %d", got)
	}
	r.use(1, [3]float64{})
	pass(r.Server, 2.5)
	r.press(1)
	if got := hurtBy(r.foe); got != 27 {
		t.Errorf("a late press took it to %d, want 27", got)
	}
}

// Giving up the first blow gives up the second press it would have allowed.
func TestWeaponSecondPressIsCancelledWithItsFirst(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"self":true,"around":{"radius_blocks":3},"again":{"within_s":2,"change":{"harm":7}}`)
	r.Handle(r.ann.number, proto.Strike{Skill: 1})
	r.Handle(r.ann.number, proto.Roll{})
	r.press(1)
	if got := hurtBy(r.foe); got != 0 {
		t.Errorf("a second press after its first was cancelled took %d", got)
	}
}

// A dodge after the first press has landed keeps the second.
func TestWeaponSecondPressOutlivesADodge(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"self":true,"around":{"radius_blocks":3},"again":{"within_s":2,"change":{"harm":7}}`)
	r.use(1, [3]float64{})
	r.Handle(r.ann.number, proto.Roll{})
	was := hurtBy(r.foe)
	r.press(1)
	if hurtBy(r.foe) <= was {
		t.Error("the second press did nothing after a dodge")
	}
}

// There and Back: the strip of the way home runs from where the keeper is
// to where the first press began.
func TestAMoveHome(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":20,"move":{"blocks":14,"seconds":0.3,"width_blocks":1.5},"again":{"within_s":3,"change":{"harm":9,"move":{"to":"home"}}}`)
	beyond := r.other(0, 9, 0)
	r.use(1, [3]float64{})
	if a, b := hurtBy(r.foe), hurtBy(beyond); a != 20 || b != 20 {
		t.Fatalf("the lunge took %d and %d, want 20 and 20", a, b)
	}
	r.stand(r.ann, 6, 0) // a wall stopped Ann short: between the two
	r.press(1)
	if a, b := hurtBy(r.foe), hurtBy(beyond); a != 29 || b != 20 {
		t.Errorf("the way home took them to %d and %d, want 29 and 20", a, b)
	}
}

// A leap to the reticule goes there, its circle hits where it lands, and a
// blink harms nobody.
func TestALeapAndABlink(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":24,"around":{"radius_blocks":3},"move":{"blocks":12,"seconds":0.6,"up_blocks":4,"to":"aim"}`, `"move":{"blocks":8,"seconds":0.2,"trap":{"harm":12,"radius_blocks":1,"seconds":8}}`)
	there := r.other(0, 10, 0)
	r.Handle(r.ann.number, proto.Strike{Skill: 1, Point: r.by(40, 0)})
	if m := r.ann.blows[0].skill.Move; m.Blocks != 12 {
		t.Errorf("it leaps %v, want its 12", m.Blocks)
	}
	at := r.ann.pos
	r.stand(r.ann, 9, 0)
	pass(r.Server, 2)
	if a, b := hurtBy(r.foe), hurtBy(there); a != 0 || b != 24 {
		t.Errorf("they took %d and %d, want 0 and 24", a, b)
	}
	r.ann.pos = at
	r.stand(r.ann, 0, 0)
	r.use(2, [3]float64{})
	if got := hurtBy(r.foe); got != 0 || len(r.parts.traps) != 1 {
		t.Fatalf("a blink took %d and left %d parcels, want 0 and 1", got, len(r.parts.traps))
	}
	r.foe.pos = r.by(0.5, 0)
	pass(r.Server, 0.1)
	if got := hurtBy(r.foe); got != 12 || len(r.parts.traps) != 0 {
		t.Errorf("the parcel took %d, want 12, and %d are left", got, len(r.parts.traps))
	}
}

// Jack-in-the-Box: a shot that waits where it stops, and bursts.
func TestAShotThatWaits(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`,"trap":{"harm":18,"blast_blocks":2.5,"knock_blocks":1,"radius_blocks":1,"seconds":10}}`)
	r.foe.pos = r.by(0, 9)
	other := r.other(0, 0, -9)
	r.use(1, [3]float64{})
	pass(r.Server, 1)
	if len(r.parts.traps) != 1 {
		t.Fatalf("%d crates wait, want 1", len(r.parts.traps))
	}
	r.foe.pos, other.pos = r.by(9.5, 0), r.by(8.5, 1.5)
	pass(r.Server, 0.1)
	if a, b := hurtBy(r.foe), hurtBy(other); a != 18 || b != 18 {
		t.Errorf("they took %d and %d, want 18 each", a, b)
	}
}

// Everything at Once: a spot that is a fan from the body, the way it was
// aimed.
func TestAFanSpot(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","harm":5,"spot":{"fan":{"reach_blocks":8,"arc_deg":60},"heal":0,"seconds":1,"every_seconds":0.5}`)
	beside := r.other(0, 2, 4)
	r.use(1, [3]float64{})
	pass(r.Server, 1.5)
	if a, b := hurtBy(r.foe), hurtBy(beside); a != 10 || b != 0 {
		t.Errorf("they took %d and %d, want 10 and 0", a, b)
	}
	told := events[proto.Spot](r.Server, r.bob.number)
	if len(told) != 1 || told[0].Form != proto.Sector || told[0].Radius != 8 || math.Abs(told[0].Arc-math.Pi/3) > 1e-9 {
		t.Errorf("Bob was told %+v", told)
	}
}

// Whoops-a-Daisy: a spot tosses each enemy in it once.
func TestASpotTosses(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"toss_blocks":2,`+castSpot+`,"first_harm":8,"slow":0.5}`)
	r.use(1, r.foe.pos)
	if hurtBy(r.foe) != 8 || r.foe.parts.airHigh != 2 {
		t.Fatalf("it took %d (want 8) and flies %v high (want 2)", hurtBy(r.foe), r.foe.parts.airHigh)
	}
	pass(r.Server, 2)
	if r.foe.parts.airUntil != 0 {
		t.Error("it was tossed again")
	}
}

// Ring Fence: enemies are put outside and stay there, and it is told as
// straight walls that a body meets.
func TestARingFence(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","self":true,"raise":{"ring":true,"radius_blocks":2.5,"depth_blocks":1,"height_blocks":2,"seconds":3}`)
	r.foe.pos = r.by(2.5, 0)
	r.use(1, [3]float64{})
	if d := flat(r.foe.pos, r.ann.pos); d < 3 {
		t.Errorf("it stands %.2f from Ann, inside the fence", d)
	}
	if got := r.barred(r.foe, r.by(0, 0)); flat(got, r.ann.pos) < 3 {
		t.Errorf("it walks in to %.2f from Ann", flat(got, r.ann.pos))
	}
	walls := events[proto.Laid](r.Server, r.bob.number)
	if len(walls) < 6 || walls[0].What != proto.LaidWall {
		t.Errorf("Bob was told of %d walls", len(walls))
	}
	for i := range 90 { // no gap a body fits through
		sin, cos := math.Sincos(float64(i) * 2 * math.Pi / 90)
		if !slices.ContainsFunc(r.parts.solids, func(o *solid) bool { return o.area.Inside(r.by(cos*2.5, sin*2.5), 0.05) }) {
			t.Fatalf("there is a gap at %d°", i*4)
		}
	}
	pass(r.Server, 3.5)
	if len(r.parts.solids) != 0 {
		t.Error("it stands for ever")
	}
}

// Walking Fence: a wall goes forward its blocks, hits each enemy it meets
// once and takes them along.
func TestAWallThatWalks(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","harm":5,"raise":{"ahead_blocks":1,"width_blocks":5,"depth_blocks":1,"height_blocks":2,"seconds":4,"walks":{"blocks_s":2,"blocks":4}}`)
	r.stand(r.ann, -4, 0) // foe is 6 off
	r.foe.pos = r.by(3, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 3)
	if got := hurtBy(r.foe); got != 5 {
		t.Errorf("it took %d, want 5 once", got)
	}
	if got := r.foe.pos[0] - r.ann.pos[0]; got < 5.5 {
		t.Errorf("it stands %.2f ahead, want pushed to 5.5 and its girth", got)
	}
	walls := events[proto.Laid](r.Server, r.bob.number)
	if n := len(walls); n < 10 || walls[0].ID != walls[n-1].ID || math.Abs(walls[n-1].Pos[0]-walls[0].Pos[0]-4) > 0.01 {
		t.Errorf("Bob was told %d times, from %v to %v", n, walls[0].Pos, walls[n-1].Pos)
	}
}

// A pickup goes to the first keeper who comes near and may have it.
func TestAPickup(t *testing.T) {
	t.Parallel()
	r := playPart(t, oneShot+`}`)
	var got []*player
	r.leavePickup(r.ann, &r.skills[0], r.ann.char.Hand, 1, r.by(3, 3), r.now, 5, func(p *player) bool { return p == r.bob }, func(p *player) { got = append(got, p) })
	r.stand(r.ann, 3, 3)
	pass(r.Server, 0.1)
	if len(got) != 0 {
		t.Fatal("Ann took Bob's")
	}
	r.stand(r.bob, 0, 0.5)
	pass(r.Server, 0.2)
	if len(got) != 1 || got[0] != r.bob || len(r.parts.pickups) != 0 {
		t.Errorf("taken by %v, %d left", got, len(r.parts.pickups))
	}
}

// ownTest is a weapon's own part, on the list as a weapon's file puts one.
type ownTest struct {
	Heal int `json:"heal"`
}

func (o ownTest) Check(string) error { return nil }
func (o ownTest) Scaled(_, heal func(int) int) combat.Part {
	o.Heal = heal(o.Heal)
	return o
}

type ownTestKeeps struct{ hits, touched, dropped int }

var (
	_ = combat.OwnPart("server_test", ownTest{})
	_ = doesOwn("server_test", ownHooks{
		Hit: func(s *Server, p *player, b blow) bool {
			own, _ := combat.Own[ownTest](b.skill)
			keeps[ownTestKeeps](s).hits += own.Heal
			return own.Heal == 0
		},
		Touch: func(s *Server, _ *player, _ *thing, _ *combat.Skill, _ float64) { keeps[ownTestKeeps](s).touched++ },
		Drop:  func(s *Server, _ *player) { keeps[ownTestKeeps](s).dropped++ },
	})
)

// A weapon's own part works from its own file: its hit, what it does to
// whom it hits, and its keeper leaving. Each server keeps its own.
func TestAWeaponsOwnPart(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":10,"own":{"server_test":{"heal":3}}`, `"harm":10,"own":{"server_test":{"heal":0}}`)
	r.use(1, [3]float64{})
	k := keeps[ownTestKeeps](r.Server)
	if k.hits < 3 || k.touched != 1 || hurtBy(r.foe) != 10 {
		t.Fatalf("%+v, and it took %d", *k, hurtBy(r.foe))
	}
	r.use(2, [3]float64{})
	if hurtBy(r.foe) != 10 {
		t.Error("a part that is all the blow does let the blow happen too")
	}
	k.dropped = 0 // pairInRun travelled to the grounds during setup
	r.dropOwn(r.ann)
	if k.dropped != 1 {
		t.Errorf("dropped %d times", k.dropped)
	}
	if other := playPart(t, oneShot+`}`); keeps[ownTestKeeps](other.Server).hits != 0 {
		t.Error("two servers share what a part keeps")
	}
}

// A circle with no harm is there for an own part alone, at each turn of a held
// skill too (Drum Roll).
func TestACircleForAnOwnPartAlone(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"harm":0,"self":true,"around":{"radius_blocks":5},"held":{"most_s":2,"every_s":0.5,"walk_share":0.6},"own":{"server_test":{"heal":3}}`)
	r.use(1, [3]float64{})
	pass(r.Server, 4)
	if k := keeps[ownTestKeeps](r.Server); k.hits < 5 || k.touched != 0 || hurtBy(r.foe) != 0 {
		t.Errorf("%+v, and it took %d", *k, hurtBy(r.foe))
	}
}

// Each own part of the data has its half on the server, and the other way
// round.
func TestEveryOwnPartIsDone(t *testing.T) {
	t.Parallel()
	if a, b := combat.OwnParts(), ownOrder(); !slices.Equal(a, b) {
		t.Errorf("combat has the parts %v, and the server does %v", a, b)
	}
}
