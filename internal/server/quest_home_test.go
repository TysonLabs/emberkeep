package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/homecheck"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The quests of what a keeper builds (#472), as they are shipped.

// buildsServer has room for keepers who may take the three.
func buildsServer(t *testing.T, names ...string) (*Server, []*robot) {
	t.Helper()
	s := questServer(t, max(1, len(names)))
	s.quests, s.questStages = quest.Written(), nil
	var rs []*robot
	for _, n := range names {
		r := newRobot(t, s, n)
		p := r.p()
		p.char.Level = 10
		for _, id := range []string{"hide_and_seek", "polite_weeds", "nobody_said_stop"} {
			s.setJournal(p, p.journal.With(quest.Entry{ID: id, Done: true}))
		}
		r.hear()
		r.walk(s.hearthOf(p))
		rs = append(rs, r)
	}
	return s, rs
}

// until ticks until something is so, and fails when it never is.
func until(t *testing.T, s *Server, what string, seconds float64, is func() bool, rs ...*robot) {
	t.Helper()
	for range int(seconds * 10) {
		if is() {
			return
		}
		s.Tick(0.1)
		for _, r := range rs {
			r.hear()
			if r.talk != nil {
				k := *r.talk
				r.talk, r.heard = nil, append(r.heard, k.Talk)
				if tk, _ := s.questBook().Quest(k.Quest).Talk(k.Talk); len(tk.Choices) == 0 {
					r.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: k.Quest, Talk: k.Talk})
				}
			}
		}
	}
	e := rs[0].journal
	t.Fatalf("not in %.0f s: %s: %+v", seconds, what, e)
}

func (r *robot) stands(id, step string) func() bool {
	return func() bool { e, _ := r.journal.Quest(id); return e.Step == step }
}

// Each picture fills as its thing is there, whichever comes first, and is
// empty again as it is taken away. The Child comes over the hill as large as
// it is, is small at the door, and tries what there is.
func TestThePlayhouse(t *testing.T) {
	t.Parallel()
	s, rs := buildsServer(t, "Ann")
	ann := rs[0]
	p := ann.p()
	const id = "playhouse_please"
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
	for range 5 {
		s.Tick(0.1)
		ann.hear()
	}
	ann.play()
	until(t, s, "the letter is read", 30, ann.stands(id, "playhouse"), ann)
	marks := func(want ...string) func() bool {
		return func() bool { e, _ := ann.journal.Quest(id); return slices.Equal(e.Marks, want) && e.Count == len(want) }
	}
	// A lamp far off counts while there is no room, and so does a bed.
	h := s.hearthOf(p)
	lamp := cellOf(s.onFloor(proto.Land, [3]float64{h[0] - 14, h[1], h[2] - 30}, 12))
	s.world.Set(lamp[0], lamp[1], lamp[2], world.Torch)
	until(t, s, "the lamp", 30, marks("light"), ann)
	s.world.Set(lamp[0], lamp[1], lamp[2], world.Air)
	until(t, s, "no lamp", 30, marks(), ann)
	before := s.world.CountFittings([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ})
	room := s.sampleHouse(ann.who, false)
	built := s.world.CountFittings([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ})
	if built <= before {
		t.Fatal("the house has nothing in it")
	}
	until(t, s, "the house is found", 60, ann.stands(id, "visitor"), ann)
	e, _ := ann.journal.Quest(id)
	if flat(cellMid(e.At), cellMid(room)) > 8 {
		t.Errorf("the house is at %v, and the journal says %v", room, e.At)
	}

	// They walk to the door by the mark, and the scene begins.
	until(t, s, "a mark at the door", 10, func() bool { return ann.marker.Step == "visitor" && len(ann.marker.Marks) == 1 }, ann)
	door := ann.marker.Marks[0]
	if c := ann.cast["giant_child"]; c.Shown {
		t.Errorf("the Child is there before the scene: %+v", c)
	}
	ann.walk(door)
	var sizes []float64
	until(t, s, "the Child is at the door", 30, func() bool {
		if c := ann.cast["giant_child"]; c.Shown {
			sizes = append(sizes, c.Size)
			return dist(c.Pos, door) < 0.5 && c.Size == 0.3
		}
		return false
	}, ann)
	if !slices.IsSortedFunc(sizes, func(a, b float64) int { return int(math.Copysign(1, b-a)) }) || sizes[0] < 0.9 {
		t.Errorf("it was %v times as large", sizes)
	}
	until(t, s, "the scene is over", 30, ann.stands(id, "tour"), ann)

	tried := map[string]float64{}
	until(t, s, "the tour is over", 90, func() bool {
		if c := ann.cast["giant_child"]; c.Shown {
			ann.walk(c.Pos)
			tried[c.Clip] += 0.1
			if c.Size != 0.3 {
				t.Fatalf("on the tour it is %v times as large", c.Size)
			}
		}
		return ann.stands(id, "picture")()
	}, ann)
	if tried["reach"] < 2 || tried[castmodel.Sit] < 2 || tried["think"] < 2 {
		t.Errorf("it tried the lamp, the bed and the window for %v", tried)
	}
	ann.finish(id, 600)
	if got := s.world.CountFittings([3]int{}, [3]int{world.WorldSizeX, world.WorldSizeY, world.WorldSizeZ}); got != built {
		t.Errorf("the quest changed the house: %d things, and %d before", got, built)
	}
	if e, _ := p.journal.Quest(id); e.At == ([3]int{}) {
		t.Error("nobody knows where the house was")
	}
	for _, o := range s.quests.Quest(id).Rewards.Opens {
		if !slices.Contains(p.journal.Opens, o) {
			t.Errorf("no %s", o)
		}
	}
	// It drops in now and then, and is small.
	until(t, s, "a visit", visitEvery+10, func() bool {
		c := ann.cast["giant_child"]
		if !c.Shown {
			ann.walk(s.hearthOf(p))
		}
		return c.Shown && c.Clip == castmodel.Sit && c.Size == 0.3
	}, ann)
}

// Six flowers fill six pictures, the Gardener lies where nothing is built, and
// is talked to from the window.
func TestTheWindowBoxes(t *testing.T) {
	t.Parallel()
	s, rs := buildsServer(t, "Ann")
	ann := rs[0]
	const id = "window_box_wars"
	s.sampleHouse(ann.who, false)
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
	until(t, s, "the hat", 5, func() bool { return len(ann.marker.Marks) > 0 && ann.cast["gardener"].Shown }, ann)
	ann.walk(ann.marker.Marks[0])
	ann.ask(proto.TalkAct{Act: proto.TalkStart, Who: "gardener"})
	if ann.talk == nil {
		t.Fatal("the Gardener does not talk from the hat")
	}
	ann.finish2(t, id, "flowers")
	counts := map[int]bool{}
	x, y, z, _ := s.sampleSite(ann.who, 2.6, 13, 13)
	ann.walk([3]float64{float64(x) + 6, float64(y) + 1, float64(z) + 6})
	pot := func(n int) {
		s.sampleThing("home_pot_red", [3]int{x + 2 + n, y, z + 8}, [3]int{0, 1, 0})
	}
	for n := range 6 {
		pot(n - n/3*3 + n/3*6)
		until(t, s, "a pot counts", 20, func() bool {
			e, _ := ann.journal.Quest(id)
			counts[e.Count] = true
			return e.Count > n || e.Step != "flowers"
		}, ann)
	}
	until(t, s, "six flowers", 20, ann.stands(id, "judging"), ann)
	if !slices.Contains(ann.heard, "flower_one") || !slices.Contains(ann.heard, "flower_three") {
		t.Errorf("they said %v as the flowers came", ann.heard)
	}
	if len(counts) < 5 {
		t.Errorf("the pictures filled as %v", counts)
	}
	until(t, s, "the mark", 5, func() bool { return ann.marker.Step == "judging" && len(ann.marker.Marks) > 0 }, ann)
	ann.walk(ann.marker.Marks[0])
	until(t, s, "the scene", 20, func() bool { return ann.cast["gardener"].Clip == "sniff" }, ann)
	at := ann.cast["gardener"].Pos
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			x, z := int(at[0])+dx, int(at[2])+dz
			if g := s.land.Ground(x, z); s.world.At(x, g+2, z) == world.Plaster || s.world.At(x, g+2, z) == world.Planks {
				t.Fatalf("the Gardener lies on the house, at %v", at)
			}
		}
	}
	until(t, s, "the prize", 30, ann.stands(id, "prize"), ann)
	until(t, s, "its mark", 5, func() bool { return ann.marker.Step == "prize" && len(ann.marker.Marks) > 0 }, ann)
	ann.walk(ann.marker.Marks[0])
	ann.ask(proto.TalkAct{Act: proto.TalkStart, Who: "gardener"})
	if ann.talk == nil {
		t.Fatalf("nobody gives the prize at %v, the Gardener is at %v", ann.p().pos, ann.cast["gardener"])
	}
	ann.finish(id, 400)
}

// finish2 plays a quest as far as a step.
func (r *robot) finish2(t *testing.T, id, step string) {
	t.Helper()
	for range 400 {
		if e, _ := r.journal.Quest(id); e.Step == step && r.talk == nil {
			return
		}
		r.play()
		r.s.Tick(0.1)
		r.hear()
	}
	t.Fatalf("%s never comes to %s", id, step)
}

// The Captain sits down slowly, with boots on the ground, and is there on
// some evening after. A chair that is taken away is said once to be gone.
func TestTheLargeChair(t *testing.T) {
	t.Parallel()
	s, rs := buildsServer(t, "Ann")
	ann := rs[0]
	p := ann.p()
	const id = "large_chair"
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
	until(t, s, "the Captain", 5, func() bool { return ann.cast["captain"].Shown }, ann)
	if c := ann.cast["captain"]; c.Size != 1.6 {
		t.Errorf("the Captain is %v times as large", c.Size)
	}
	ann.finish2(t, id, "chair")
	seat := s.sampleChair(ann.who)
	until(t, s, "the chair is found", 60, ann.stands(id, "sits"), ann)
	until(t, s, "its mark", 5, func() bool { return ann.marker.Step == "sits" && len(ann.marker.Marks) > 0 }, ann)
	if m := ann.marker.Marks[0]; dist(m, cellMid(seat)) > 5 {
		t.Errorf("the mark is at %v, and the seat at %v", m, seat)
	}
	foot := p.q.home.found.Seat.Foot
	ann.walk(cellMid(foot))
	stood, sat := false, 0.0
	until(t, s, "the Captain sat down", 40, func() bool {
		c := ann.cast["captain"]
		stood = stood || c.Clip == castmodel.Stand
		if c.Clip == castmodel.Ease {
			sat += 0.1
		}
		return ann.stands(id, "beside")()
	}, ann)
	if !stood || sat < 6 {
		t.Errorf("stood: %v, and sat down for %.1f s", stood, sat)
	}
	pass(s, 0.3)
	ann.hear()
	c := ann.cast["captain"]
	if high := float64(seat[1]) - c.Pos[1]; math.Abs(high-kneeHigh*c.Size) > 0.01 || c.Pos[1] < float64(foot[1])-0.01 {
		t.Errorf("the Captain sits at %v, on a seat at %v over ground at %v", c, seat, foot)
	}
	ann.finish(id, 800)

	// On an evening, and not at noon.
	s.day = 0.25
	pass(s, 3)
	ann.walk(cellMid(foot))
	pass(s, 5)
	ann.hear()
	if c := ann.cast["captain"]; c.Shown && c.Clip == castmodel.Ease {
		t.Error("the Captain sits there at noon")
	}
	s.day = daytime.Built().Phase(20)
	until(t, s, "the Captain drops in", 20, func() bool { return ann.cast["captain"].Clip == castmodel.Ease }, ann)
}

// What a quest gives to build with is for who has done it.
func TestGiftsAreForWhoDidTheQuest(t *testing.T) {
	t.Parallel()
	s, rs := buildsServer(t, "Ann")
	ann := rs[0]
	p := ann.p()
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(c.All(), func(k fitting.Spec) bool { return k.Earned == "toy_marble" })
	if i < 0 {
		t.Fatal("no marble")
	}
	x, y, z, _ := s.sampleSite(ann.who, 0, 4, 4)
	s.world.Set(x, y, z, world.Planks)
	s.world.Set(x, y+1, z, world.Air)
	ann.walk([3]float64{float64(x) + 2.5, float64(y) + 1, float64(z) + 0.5})
	home, f, ok := c.All()[i].Seat(s.world, [3]int{x*world.Voxels + 8, (y + 1) * world.Voxels, z*world.Voxels + 8}, [3]int{0, 1, 0}, 0, false)
	if !ok {
		t.Fatal("it does not stand there")
	}
	put := func() int {
		ann.ask(proto.PlaceFitting{Cell: home, Fitting: f})
		s.Tick(0.1)
		return len(s.world.Fittings(home[0], home[1], home[2]))
	}
	if put() != 0 {
		t.Error("one who did not do the quest puts a marble down")
	}
	p.journal.Opens = append(p.journal.Opens, "toy_marble")
	if put() != 1 {
		t.Error("one who did the quest cannot put a marble down")
	}
}

// The land as it is made has no room, no flowers by a window and no chair for
// a giant: its hills, caves, roads and bridges are nobody's work.
func TestTheBareLandIsNoBuild(t *testing.T) {
	t.Parallel()
	for _, seed := range []uint32{1, 2, 3, 42, 1337} { // the first is the one of a new game
		s, err := New(Config{Seed: seed, Capacity: 4, Armed: true})
		if err != nil {
			t.Fatal(err)
		}
		for who := 1; who <= 4; who++ {
			k := homecheck.New(s.landOf(who))
			h := s.hearthOf(&player{number: who})
			for !k.All() {
				k.Work(cellOf(h), 1<<20)
			}
			if f := k.Found(); f.Room != nil || f.Seat != nil || f.Flowers > 0 {
				t.Errorf("seed %d, the land of %d: room %+v, seat %+v, %d flowers", seed, who, f.Room, f.Seat, f.Flowers)
			}
		}
	}
}
