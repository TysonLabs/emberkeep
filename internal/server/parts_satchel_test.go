package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Herb Satchel's parts (#468), each played as the weapon's skills and
// Twists write it.

const sipPart = `"clip":"cast","self":true,"sip":{"heal":4,"every_seconds":0.5,"seconds":5`

// Quick Sip mends its keeper as they walk about, and stops with them.
func TestASipMendsAsYouWalk(t *testing.T) {
	t.Parallel()
	r := playPart(t, sipPart+`}`)
	r.ann.health, r.bob.health = 20, 20
	r.use(1, [3]float64{})
	pass(r.Server, 1.01)
	r.stand(r.ann, -5, 3)
	pass(r.Server, 5)
	if r.ann.health != 60 || r.bob.health != 20 {
		t.Errorf("Ann has %d (want 60), Bob %d (want 20)", r.ann.health, r.bob.health)
	}

	r = playPart(t, sipPart+`}`)
	r.ann.health = 20
	r.use(1, [3]float64{})
	pass(r.Server, 1.01)
	r.ann.down = true
	pass(r.Server, 5)
	if r.ann.health != 28 {
		t.Errorf("fallen, Ann has %d, want the 28 from before", r.ann.health)
	}
}

// Quick Sip does not gain Two Straws merely because a friend stands in
// exactly the same place as its user.
func TestAQuickSipWithoutTwoStrawsMendsOnlyItsUser(t *testing.T) {
	t.Parallel()
	r := playPart(t, sipPart+`}`)
	r.stand(r.bob, 0, 0)
	r.ann.health, r.bob.health = 20, 20
	r.use(1, [3]float64{})
	pass(r.Server, 1.01)
	if r.ann.health <= 20 || r.bob.health != 20 {
		t.Errorf("Ann has %d (want more than 20), Bob %d (want 20)", r.ann.health, r.bob.health)
	}
}

// Two Straws gives the same to the most hurt friend within 8 blocks.
func TestTwoStrawsMendAFriendToo(t *testing.T) {
	t.Parallel()
	r := playPart(t, sipPart+`,"share_blocks":8}`)
	r.ann.health, r.bob.health = 20, 30
	r.use(1, [3]float64{})
	pass(r.Server, 1.01)
	r.stand(r.bob, -12, 0) // too far for the rest
	pass(r.Server, 5)
	if r.ann.health != 60 || r.bob.health != 38 {
		t.Errorf("Ann has %d (want 60), Bob %d (want 38)", r.ann.health, r.bob.health)
	}
}

// Hiccups push the enemies near back, three times, and harm none.
func TestHiccupsPushEnemiesBack(t *testing.T) {
	t.Parallel()
	r := playPart(t, sipPart+`,"hiccups":{"count":3,"every_seconds":1,"radius_blocks":2.5,"knock_blocks":1}}`)
	r.foe.pos = r.by(1.5, 0)
	r.use(1, [3]float64{})
	pass(r.Server, 0.9)
	if d := flat(r.foe.pos, r.ann.pos); d > 1.6 {
		t.Fatalf("it is %.2f off before the first hiccup", d)
	}
	for i := range 3 {
		r.foe.pos = r.by(1.5, 0)
		pass(r.Server, 1)
		if d := flat(r.foe.pos, r.ann.pos); math.Abs(d-2.5) > 0.05 {
			t.Errorf("after hiccup %d it is %.2f off, want 2.5", i+1, d)
		}
	}
	r.foe.pos = r.by(1.5, 0)
	pass(r.Server, 2)
	if d := flat(r.foe.pos, r.ann.pos); d > 1.6 || hurtBy(r.foe) != 0 {
		t.Errorf("a fourth hiccup, or harm: %.2f off, hurt %d", d, hurtBy(r.foe))
	}
}

const vinePart = `"clip":"cast","spot":{"range_blocks":12,"radius_blocks":2.5,"heal":0,"seconds":2.5,"every_seconds":2.5,"first_harm":4,"pin_s":2.5`

// Vine Hug holds the enemies on its ground as it lands, and nobody who
// comes later.
func TestVinesHoldEnemies(t *testing.T) {
	t.Parallel()
	r := playPart(t, vinePart+`}`)
	late := r.other(0, 0, 9)
	r.Events(r.bob.number)
	r.use(1, r.by(2, 0))
	if hurtBy(r.foe) != 4 || r.slowAt(r.foe) != 0 {
		t.Fatalf("hurt %d (want 4), walks at %v (want 0)", hurtBy(r.foe), r.slowAt(r.foe))
	}
	if got := of[proto.Pinned](r.Events(r.bob.number)); len(got) != 1 || got[0].Thing != r.foe.id {
		t.Errorf("Bob was told %+v", got)
	}
	late.pos = r.by(2, 1)
	pass(r.Server, 1)
	if r.slowAt(late) != 1 {
		t.Error("one who came later is held")
	}
	pass(r.Server, 2)
	if r.slowAt(r.foe) != 1 {
		t.Error("it is still held after 3 s")
	}
}

// Group Hug drags the enemies near to its middle first, so it hugs those
// its circle does not reach too.
func TestAGroupHugGathers(t *testing.T) {
	t.Parallel()
	r := playPart(t, vinePart+`,"gather_blocks":3.5}`)
	mid := r.by(5, 0)
	r.foe.pos = r.by(5+3.4, 0)
	far := r.other(0, 5, 6)
	was := far.pos
	r.use(1, mid)
	if d := flat(r.foe.pos, mid); d > r.foe.girth+0.5 || r.slowAt(r.foe) != 0 || hurtBy(r.foe) != 4 {
		t.Errorf("%.2f from the middle, walks at %v, hurt %d", d, r.slowAt(r.foe), hurtBy(r.foe))
	}
	if flat(far.pos, was) > 0.01 || r.slowAt(far) == 0 {
		t.Error("one 6 blocks off was hugged")
	}
}

const cloudPart = `"harm":3,"clip":"cast","spot":{"range_blocks":12,"radius_blocks":3,"heal":0,"seconds":2,"every_seconds":0.5,"clings":{"seconds":3,"reach_blocks":1.5}}`

// It Clings: a smell goes on for 3 s after its enemy leaves the cloud, and
// passes to one other enemy, once.
func TestASmellClings(t *testing.T) {
	t.Parallel()
	r := playPart(t, cloudPart)
	r.use(1, r.by(2, 0))
	pass(r.Server, 1.1) // 2 of its ticks
	if hurtBy(r.foe) != 6 || len(r.parts.smells) != 0 {
		t.Fatalf("in the cloud it took %d, and %d smells cling", hurtBy(r.foe), len(r.parts.smells))
	}
	second, third := r.other(0, 12, 0), r.other(1, 12, 2.5)
	r.Events(r.bob.number)
	r.foe.pos = r.by(9, 0)
	pass(r.Server, 0.1)
	if got := of[proto.Spot](r.Events(r.bob.number)); len(got) != 1 || !got[0].Patch || flat(got[0].At, r.foe.pos) > 0.01 {
		t.Errorf("Bob was told %+v", got)
	}
	r.foe.pos = r.by(10.5, 0) // up to the second, away from the third
	pass(r.Server, 6)
	if a, b, c := hurtBy(r.foe), hurtBy(second), hurtBy(third); a != 6+18 || b != 18 || c != 0 {
		t.Errorf("hurt %d, %d, %d; want 24, 18, 0", a, b, c)
	}
	if len(r.parts.smells) != 0 {
		t.Error("a smell is left over")
	}
}

// One who stays in the cloud till its end takes the smell along too.
func TestASmellClingsAtTheEnd(t *testing.T) {
	t.Parallel()
	r := playPart(t, cloudPart)
	r.use(1, r.by(2, 0))
	pass(r.Server, 6)
	if got := hurtBy(r.foe); got != 12+18 {
		t.Errorf("hurt %d, want 30", got)
	}
}

const potPart = `"clip":"cast","spot":{"range_blocks":10,"radius_blocks":3,"heal":1,"seconds":1,"every_seconds":1,"cups":{"count":4,"heal":20,"seconds":15}}`

// One for the Road: a friend takes one cup along and drinks it the first
// time they are down to half their health.
func TestACupIsForTheRoad(t *testing.T) {
	t.Parallel()
	r := playPart(t, potPart)
	r.use(1, r.by(0, 6))
	cups := of[proto.Laid](r.Events(r.bob.number))
	if len(cups) != 4 || cups[0].What != proto.LaidPickup || math.Abs(cups[0].Until-cups[0].From-15) > 1e-9 {
		t.Fatalf("Bob was told of %+v", cups)
	}
	// The training grounds' straw keepers (#484) are told as he arrives too.
	got := slices.DeleteFunc(of[proto.Laid](r.arrives()), func(l proto.Laid) bool { return l.What == proto.LaidStandIn })
	if len(got) != 4 {
		t.Errorf("arriving, he is told of %d", len(got))
	}
	at := cups[0].Pos
	r.stand(r.bob, at[0]-r.ann.pos[0], at[2]-r.ann.pos[2])
	pass(r.Server, 0.1)
	r.stand(r.bob, cups[1].Pos[0]-r.ann.pos[0], cups[1].Pos[2]-r.ann.pos[2])
	pass(r.Server, 0.1)
	if got := of[proto.LaidGone](r.Events(r.bob.number)); len(got) != 1 || got[0].ID != cups[0].ID || got[0].By != r.bob.number {
		t.Errorf("he was told of %+v: one each", got)
	}
	most := r.bob.vitals().Most
	r.stand(r.bob, -9, 0)
	r.bob.health = most/2 + 1
	pass(r.Server, 0.2)
	if r.bob.health != most/2+1 {
		t.Error("he drank it already")
	}
	r.bob.health = most/2 - 5
	pass(r.Server, 0.2)
	if r.bob.health != most/2+15 {
		t.Errorf("he has %d, want %d", r.bob.health, most/2+15)
	}
	r.bob.health = 10
	pass(r.Server, 0.2)
	if r.bob.health != 10 {
		t.Error("he drank it twice")
	}
	pass(r.Server, 15)
	if len(r.parts.cups) != 0 {
		t.Error("cups are left over")
	}
}

// The Whole Garden helps each fallen friend up once, though it lasts.
func TestALongSpotHelpsUpOnce(t *testing.T) {
	t.Parallel()
	g, p := &spot{}, &player{}
	if !g.helps(p) || g.helps(p) || !g.helps(&player{}) {
		t.Error("not once each")
	}
}

// After You keeps enemies out, as every raised wall does, and tells the
// games its Twist, so that theirs let friends through.
func TestAHedgeKeepsEnemiesOut(t *testing.T) {
	t.Parallel()
	r := playPart(t, `"clip":"cast","harm":4,"raise":{"range_blocks":12,"width_blocks":6,"depth_blocks":1,"height_blocks":2.5,"seconds":5,"friends_pass":true}`)
	r.foe.pos = r.by(6, 0)
	r.use(1, r.by(3, 0))
	r.foe.brain.speed = 6
	pass(r.Server, 1)
	if x := r.foe.pos[0] - r.ann.pos[0]; x < 3.5 {
		t.Errorf("it is at %.2f: through the hedge", x)
	}
}

// What a keeper's satchel left goes with them.
func TestSatchelPartsGoWithTheirKeeper(t *testing.T) {
	t.Parallel()
	r := playPart(t, potPart, cloudPart)
	r.use(1, r.by(0, 3))
	pass(r.Server, 1)
	r.use(2, r.by(2, 0))
	pass(r.Server, 3)
	if len(r.parts.cups) == 0 || len(r.parts.smells) == 0 {
		t.Fatalf("%d cups, %d smells", len(r.parts.cups), len(r.parts.smells))
	}
	r.Events(r.bob.number)
	r.dropOwn(r.ann)
	if len(r.parts.cups) != 0 || len(r.parts.smells) != 0 || len(r.parts.inCloud) != 0 {
		t.Errorf("%d cups, %d smells left", len(r.parts.cups), len(r.parts.smells))
	}
	if got := of[proto.LaidGone](r.Events(r.bob.number)); len(got) == 0 {
		t.Error("Bob was not told the cups are gone")
	}
}
