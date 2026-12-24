package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The three mixes with the Herb Satchel (#469): mixes_herb.go.

// fence puts a fence up in the middle, across the way of +X, and lets the
// vines of who climb it. An enemy that is asked for stands 4 behind it.
func (r *mixRun) fence(twist string) (who, with *player) {
	r.t.Helper()
	who, with = r.later("the_garden_fence")
	if twist != "" {
		r.pick(with, twist)
	}
	r.foe.pos = r.at(6, 0)
	r.put(with, -2.5, 0)
	r.put(who, -5, 0)
	r.lay(with, "hold_the_line", [3]float64{})
	r.hit(who, r.blow(who, "vine_hug", r.at(0, 0), 0, r.now))
	return who, with
}

// The Garden Fence: the fence stays, and whoever walks into it is held for 2 s
// besides being pushed: once each. It takes no more harm than a fence does.
func TestTheGardenFence(t *testing.T) {
	t.Parallel()
	for _, twist := range []string{"", "ring_fence"} {
		r := playMix(t)
		who, with := r.fence(twist)
		all := r.wantMix("the_garden_fence", who, with)
		if e := ofMix(all, "the_garden_fence"); len(e) != 1 || twist == "" && e[0].Width != 7 || twist != "" && (e[0].Radius < 3 || e[0].Length != 0) {
			t.Fatalf("%q: told of %+v", twist, e)
		}
		o := r.parts.solids[0]
		harm := combat.Of(progress.Spear).Pick(3).Harm
		for i := range 2 {
			was := hurtBy(r.foe)
			r.foe.pos = r.at(o.said.Pos[0]-proto.SparX+o.area.Length/2+r.foe.girth+0.1, o.said.Pos[2]-proto.SparZ)
			now := r.now
			r.pass(0.05)
			if got := hurtBy(r.foe) - was; got != harm {
				t.Errorf("%q, bump %d: it took %d, want the fence's %d", twist, i, got, harm)
			}
			if held := r.foe.pinUntil > now; i == 0 && !sameTime(r.foe.pinUntil, now+2) || i == 1 && held {
				t.Errorf("%q, bump %d: held until %v, now %v", twist, i, r.foe.pinUntil, now)
			}
			r.pass(2.2)
		}
	}
}

func (r *mixRun) pass(seconds float64) { pass(r.Server, seconds) }

// A fence that walks takes its flowers along, and holds who it meets.
func TestAWalkingFenceHasFlowersToo(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.fence("walking_fence")
	from := r.wantMix("the_garden_fence", who, with)
	id := ofMix(from, "the_garden_fence")[0].ID
	pass(r.Server, 3.5)
	if r.foe.pinUntil == 0 {
		t.Error("nobody was held")
	}
	far := 0.0
	for _, e := range of[proto.SpotMoved](r.Events(r.dan.number)) {
		if e.ID == id {
			far = e.Pos[0] - proto.SparX
		}
	}
	if far < 4 {
		t.Errorf("the flowers went to %.1f, want them along with the fence", far)
	}
}

// ended says whether a game was told that a Spot is over.
func ended(all []proto.Event, id int) bool {
	for _, e := range of[proto.SpotEnded](all) {
		if e.ID == id {
			return true
		}
	}
	return false
}

// The flowers go with the keeper of the vine, whose fence stays, and with
// the fence when its keeper falls or leaves.
func TestTheFlowersEnd(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name   string
		do     func(r *mixRun, who, with *player)
		stands int
	}{
		{"the vine's keeper falls", func(r *mixRun, who, _ *player) { r.knockDown(who, r.now) }, 1},
		{"the vine's keeper leaves", func(r *mixRun, who, _ *player) { r.Leave(who.number) }, 1},
		{"the fence's keeper falls", func(r *mixRun, _, with *player) { r.knockDown(with, r.now) }, 0},
		{"the fence's keeper leaves", func(r *mixRun, _, with *player) { r.Leave(with.number) }, 0},
	} {
		r := playMix(t)
		who, with := r.fence("")
		id := ofMix(r.Events(r.ann.number), "the_garden_fence")[0].ID
		c.do(r, who, with)
		pass(r.Server, 0.05)
		if !ended(r.Events(r.ann.number), id) || len(r.mixes.herb.fences) != 0 || len(r.parts.solids) != c.stands {
			t.Errorf("%s: %d flower, %d stand", c.name, len(r.mixes.herb.fences), len(r.parts.solids))
		}
		r.foe.pos = r.at(1, 0)
		pass(r.Server, 0.1)
		if r.foe.pinUntil > r.now {
			t.Errorf("%s: it still holds", c.name)
		}
	}
}

// Room Service: each hurt friend gets one cup of 12, the most hurt first and
// the one who runs too; who is whole gets none. The pot and the storm go on,
// and the lids hurt nobody.
func TestRoomService(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("room_service")
	r.foe.pos = r.at(4, 0) // on Ann's way: a lid goes by, and the storm does not reach
	r.put(who, -1, 0)
	r.put(with, -1, -3)
	r.put(r.ann, 8, 0)
	r.put(r.cat, -9, 0)
	r.ann.health, r.cat.health = 20, 10
	with.health = with.most() // Bob made the tea, and is well
	r.lay(with, "tea_time", r.at(0, -4))
	r.hit(who, r.blow(who, "kitchen_storm", [3]float64{}, 0, r.now))
	all := r.wantMix("room_service", who, with)
	n := 0
	for _, e := range of[proto.Shot](all) {
		if e.Mix == "room_service" && e.Mends {
			n++
		}
	}
	if n != 2 || len(r.spots) != 2 {
		t.Fatalf("%d lids and %d spots, want 2 and 2", n, len(r.spots))
	}
	was := r.foe.health
	for i := range 8 {
		r.put(r.cat, -9, 0.7*float64(i)) // she runs from her tea
		pass(r.Server, 0.1)
	}
	if r.ann.health != 32 || r.cat.health != 22 {
		t.Errorf("Ann has %d and Cat %d, want 32 and 22", r.ann.health, r.cat.health)
	}
	if r.foe.health != was {
		t.Errorf("a lid took %d", was-r.foe.health)
	}
}

// Room Service's reach is the whole flight to a friend, not only how far
// apart they are across the ground: somebody on another floor gets no lid.
func TestRoomServiceDoesNotReachAnotherFloor(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("room_service")
	r.put(who, 0, 0)
	r.put(with, 0, -2)
	r.put(r.ann, 1, 0)
	r.ann.pos[1] += 13
	r.ann.health = 20
	r.lay(with, "tea_time", r.at(0, 0))
	r.hit(who, r.blow(who, "kitchen_storm", [3]float64{}, 0, r.now))
	if ids, _ := r.told(r.dan); len(ids) != 0 || len(r.parts.flights) != 0 {
		t.Errorf("mixed %v and sent %d lids to another floor", ids, len(r.parts.flights))
	}
}

// With everybody well the pot keeps its mix, and the lids of who falls or
// leaves come down.
func TestRoomServiceWaitsAndEnds(t *testing.T) {
	t.Parallel()
	for _, falls := range []bool{true, false} {
		r := playMix(t)
		who, with := r.later("room_service")
		r.put(who, 0, 0)
		r.put(r.ann, 9, 0)
		r.lay(with, "tea_time", r.at(0, 0))
		r.hit(who, r.blow(who, "kitchen_storm", [3]float64{}, 0, r.now))
		if ids, _ := r.told(r.dan); len(ids) != 0 {
			t.Fatalf("nobody is hurt: %v", ids)
		}
		r.ann.health = 20
		pass(r.Server, 0.1)
		r.hit(who, r.blow(who, "kitchen_storm", [3]float64{}, 0, r.now))
		r.wantMix("room_service", who, with)
		if falls {
			r.knockDown(who, r.now)
		} else {
			r.Leave(who.number)
		}
		pass(r.Server, 1.5)
		if r.ann.health != 20 {
			t.Errorf("falls %v: Ann has %d of a lid that came down", falls, r.ann.health)
		}
	}
}

// tuckIn puts foe to sleep and tucks it in.
func (r *mixRun) tuckIn() (who, with *player, id int) {
	r.t.Helper()
	who, with = r.later("tucked_in")
	r.lay(with, "lullaby", r.at(0, 0))
	pass(r.Server, 2.2)
	if !r.foe.asleep(r.now) {
		r.t.Fatal("it does not sleep")
	}
	r.hit(who, r.blow(who, "vine_hug", r.at(0, 0), 0, r.now))
	e := ofMix(r.wantMix("tucked_in", who, with), "tucked_in")
	if len(e) != 1 || e[0].Chase != r.foe.id {
		r.t.Fatalf("told of %+v", e)
	}
	return who, with, e[0].ID
}

// Tucked In: the vine's own harm does not wake it, nor does the first hit, and
// then the blanket is gone. The second one does. A bump is a touch as well.
func TestTuckedIn(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	_, _, id := r.tuckIn()
	if got := hurtBy(r.foe); got != 4 || !r.foe.asleep(r.now) {
		t.Fatalf("the vine took %d, asleep %v", got, r.foe.asleep(r.now))
	}
	for i, sleeps := range []bool{true, false} {
		pass(r.Server, 0.2)
		r.hurt(r.ann, r.foe, 5, r.now)
		pass(r.Server, 0.05)
		if r.foe.asleep(r.now) != sleeps {
			t.Errorf("after hit %d it sleeps: %v", i+1, !sleeps)
		}
		if gone := ended(r.Events(r.dan.number), id); gone != sleeps {
			t.Errorf("after hit %d the blanket went: %v", i+1, gone)
		}
	}

	r = playMix(t)
	r.put(r.ann, -6, 0)
	r.tuckIn()
	for i, sleeps := range []bool{true, false} {
		r.put(r.ann, -0.8, 0)
		pass(r.Server, 0.1)
		if r.foe.asleep(r.now) != sleeps {
			t.Errorf("after bump %d it sleeps: %v", i+1, !sleeps)
		}
		r.put(r.ann, -4, 0)
		pass(r.Server, 0.1)
	}
}

// Hits from two friends may land with the same server timestamp. The vine's
// own hit is free, but only the first of those two is kept off by the blanket.
func TestTuckedInCountsHitsAtTheSameTime(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	r.tuckIn()
	r.hurt(r.ann, r.foe, 5, r.now)
	if !r.foe.asleep(r.now) {
		t.Fatal("the first friend's hit woke it")
	}
	r.hurt(r.cat, r.foe, 5, r.now)
	if r.foe.asleep(r.now) {
		t.Error("two friends' hits at the same time were both kept off")
	}
}

// One sleep is tucked in once. The blanket goes with who tucked it in, and
// the sleep is the bell's: it stays, and ends in its own time.
func TestTheBlanketEnds(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, _, _ := r.tuckIn()
	pass(r.Server, 0.2)
	r.hurt(r.ann, r.foe, 5, r.now)
	pass(r.Server, 0.1)
	r.hit(who, r.blow(who, "vine_hug", r.at(0, 0), 0, r.now))
	if ids, _ := r.told(r.dan); len(ids) != 0 || r.foe.asleep(r.now) {
		t.Errorf("tucked in again: %v, asleep %v", ids, r.foe.asleep(r.now))
	}

	for _, falls := range []bool{true, false} {
		r := playMix(t)
		who, _, id := r.tuckIn()
		if falls {
			r.knockDown(who, r.now)
		} else {
			r.Leave(who.number)
		}
		if !ended(r.Events(r.ann.number), id) || r.foe.parts.tuck != 0 || !r.foe.asleep(r.now) {
			t.Errorf("falls %v: %d touches left, asleep %v", falls, r.foe.parts.tuck, r.foe.asleep(r.now))
		}
	}

	r = playMix(t)
	_, _, id := r.tuckIn()
	until := r.foe.parts.sleepUntil
	pass(r.Server, until-r.now+0.1)
	if !ended(r.Events(r.dan.number), id) && len(r.mixes.herb.tucked) != 0 || r.foe.asleep(r.now) {
		t.Error("it sleeps on")
	}
}

// Nobody a boss's size sleeps, so nobody tucks one in.
func TestABossIsNotTuckedIn(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("tucked_in")
	r.foe.brain.rooted = true
	r.lay(with, "lullaby", r.at(0, 0))
	pass(r.Server, 2)
	r.hit(who, r.blow(who, "vine_hug", r.at(0, 0), 0, r.now))
	if ids, _ := r.told(r.dan); len(ids) != 0 {
		t.Errorf("mixes %v", ids)
	}
}

// Alone in the training grounds, each of the three can be found with a straw
// keeper: the fence goes up before it, the dummy nods, and the lids serve the
// straw friends.
func TestTheHerbMixesWithAStrawKeeper(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"the_garden_fence", "room_service", "tucked_in"} {
		s, who := sparGrounds(t, 1)
		p := s.players[who[0]-1]
		m := combat.BuiltMixes().Of(id)
		f, _ := progress.TypeByID(m.Second.Weapon)
		p.char.Unlock(f)
		p.char.Hand = f
		p.char.Weapons[f].Level = progress.MaxLevel
		r := &mixRun{Server: s, t: t}
		asked := false
		for _, o := range s.mixes.straws {
			if !m.First.Is(o.said.Type, o.skill) {
				continue
			}
			asked = true
			p.pos = o.said.Pos
			s.Events(p.number)
			s.Handle(p.number, proto.Touch{ID: o.said.ID})
			at := groundsDummy
			if id != "tucked_in" {
				for i, v := range [3]float64{groundsDummy[0] - o.said.Pos[0], 0, groundsDummy[2] - o.said.Pos[2]} {
					at[i] = o.said.Pos[i] + v/strawFar*strawAhead
				}
			}
			pass(s, 0.6) // the bell has rung
			b := r.blow(p, m.Second.Skills[0], at, 0, s.now)
			s.hit(p, b)
		}
		if ids, _ := r.told(p); !asked || len(ids) != 1 || ids[0] != id {
			t.Errorf("%s: asked %v, mixes %v", id, asked, ids)
		}
	}
}

// One who is tucked in while only drowsy has the same one touch: the vine's
// hit before it sleeps leaves nothing over.
func TestTuckedInWhileDrowsy(t *testing.T) {
	t.Parallel()
	r := playMix(t)
	who, with := r.later("tucked_in")
	r.lay(with, "lullaby", r.at(0, 0))
	for range 60 {
		if r.foe.parts.sleepFrom > r.now {
			break
		}
		pass(r.Server, 0.05)
	}
	if r.foe.parts.sleepFrom <= r.now {
		t.Fatal("it is not drowsy")
	}
	r.hit(who, r.blow(who, "vine_hug", r.at(0, 0), 0, r.now))
	if r.foe.parts.tuck == 0 {
		t.Fatal("it is not tucked in")
	}
	pass(r.Server, 2.2)
	if !r.foe.asleep(r.now) {
		t.Fatal("it does not sleep")
	}
	for i, sleeps := range []bool{true, false} {
		r.hurt(r.ann, r.foe, 5, r.now)
		if r.foe.asleep(r.now) != sleeps {
			t.Errorf("after hit %d it sleeps: %v", i+1, !sleeps)
		}
		pass(r.Server, 0.2)
	}
}
