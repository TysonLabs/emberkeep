package server

import (
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// testBook gives quests for the tests: the sample of docs/quests.md and one
// with every kind of step, with the game's own cast and set pieces.
func testBook(t *testing.T) *quest.Book {
	t.Helper()
	b := &quest.Book{Cast: quest.Built().Cast, Stages: quest.Built().Stages}
	for _, name := range []string{"../quest/testdata/quests/late_book.json", "testdata/quests/grand_tour.json", "testdata/quests/scene_tour.json"} {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		q, err := quest.Read(name, raw)
		if err != nil {
			t.Fatal(err)
		}
		b.Quests = append(b.Quests, q)
	}
	for _, err := range b.CheckStages("quests") {
		t.Fatal(err)
	}
	return b
}

func questServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s := oldServer(t, capacity)
	s.quests = testBook(t)
	return s
}

// oldQuestServer is questServer in a world from before the Home layout: the
// places of the made quests played there are the giant Keep's.
func oldQuestServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s := oldServer(t, capacity)
	s.quests = testBook(t)
	return s
}

// again saves a server and reads it back, as a restart does. Nobody is on it.
func again(t *testing.T, s *Server) *Server {
	t.Helper()
	path := filepath.Join(t.TempDir(), "world")
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	n, err := LoadFile(path, s.capacity)
	if err != nil {
		t.Fatal(err)
	}
	n.quests, n.questStages = s.quests, s.questStages
	return n
}

// robot plays quests as a keeper does who follows what the game shows: it
// knows only what the server told it, and the quests' files.
type robot struct {
	t    *testing.T
	s    *Server
	who  int
	name string

	journal quest.Journal
	in      int // the kind of world: proto.Land and the others
	talk    *proto.TalkOpened
	props   map[questThing]proto.QuestProp
	cast    map[string]proto.CastAt
	marker  proto.QuestMarker
	things  map[int]proto.Thing
	notes   []proto.QuestNote
	rewards []proto.QuestReward
	scenes  []proto.SceneState
	hand    questThing
	heard   []string // the talks until read
}

func newRobot(t *testing.T, s *Server, name string) *robot {
	t.Helper()
	r := &robot{t: t, name: name}
	r.enter(s)
	return r
}

// enter comes on to a server, for the first time or again.
func (r *robot) enter(s *Server) {
	r.t.Helper()
	who, err := s.Join(hello(r.name))
	if err != nil {
		r.t.Fatal(err)
	}
	if s.planReady != nil {
		<-s.planReady // a robot's minutes pass sooner than the set pieces' Keep is made
	}
	r.s, r.who = s, who
	r.world(proto.Land)
	r.hear()
}

func (r *robot) world(in int) {
	r.in, r.talk = in, nil
	r.props, r.cast, r.things, r.marker = map[questThing]proto.QuestProp{}, map[string]proto.CastAt{}, map[int]proto.Thing{}, proto.QuestMarker{}
}

func (r *robot) p() *player { return r.s.at(r.who) }

func (r *robot) hear() {
	for _, e := range r.s.Events(r.who) {
		switch e := e.(type) {
		case proto.Entered:
			talk := r.talk
			r.world(e.World)
			r.talk = talk
		case proto.Journal:
			r.journal = e.Journal
		case proto.TalkOpened:
			r.talk = &e
		case proto.QuestProp:
			t := questThing{e.Quest, e.Prop, e.Spot}
			if r.props[t] = e; e.State == proto.PropAway {
				delete(r.props, t)
			}
		case proto.CastAt:
			if r.cast[e.Who] = e; !e.Shown {
				delete(r.cast, e.Who)
			}
		case proto.QuestMarker:
			r.marker = e
		case proto.QuestNote:
			r.notes = append(r.notes, e)
		case proto.QuestReward:
			r.rewards = append(r.rewards, e)
		case proto.SceneState:
			r.scenes = append(r.scenes, e)
		case proto.Thing:
			if e.Kind != proto.Dummy {
				r.things[e.ID] = e
			}
		case proto.Vanished:
			delete(r.things, e.ID)
		}
	}
}

func (r *robot) ask(q proto.Request) { r.s.Handle(r.who, q); r.hear() }

// walk goes somewhere at once: the server takes a game's word for it.
func (r *robot) walk(to [3]float64) {
	p := r.p()
	if p.down {
		return
	}
	p.settling = false
	r.ask(proto.Moved{Pos: to})
	r.ask(proto.Moved{Pos: to})
}

func (r *robot) noted(note int) (n int) {
	for _, e := range r.notes {
		if e.Note == note {
			n++
		}
	}
	return n
}

func (r *robot) step() (*quest.Quest, *quest.Step, quest.Entry) {
	e, _ := r.journal.Quest(r.journal.Following)
	q := r.s.questBook().Quest(e.ID)
	if q == nil || e.Done {
		return nil, nil, e
	}
	return q, &q.Steps[q.Step(e.Step)], e
}

// beat calms every creature the robot was told of and may hurt.
func (r *robot) beat() {
	for id := range r.things {
		for _, t := range slices.Clone(r.s.things) {
			if t.id == id && r.s.mayHurt(r.p(), t, r.s.now) {
				t.health = 0
				r.s.defeat(t, r.s.now)
			}
		}
	}
	r.hear()
}

// play does the next thing of the quest it follows.
func (r *robot) play() {
	if r.talk != nil {
		k := *r.talk
		r.talk = nil
		t, _ := r.s.questBook().Quest(k.Quest).Talk(k.Talk)
		if len(t.Choices) > 0 {
			r.ask(proto.TalkAct{Act: proto.TalkAnswer, Quest: k.Quest, Talk: k.Talk, Choice: t.Choices[0].ID})
		} else {
			r.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: k.Quest, Talk: k.Talk})
		}
		return
	}
	q, st, e := r.step()
	if q == nil {
		return
	}
	if r.in == proto.Workshop || r.in == proto.Grounds || r.in == proto.Dungeon {
		r.ask(proto.Travel{To: proto.Land})
		return
	}
	if len(r.things) > 0 {
		r.beat()
	}
	if o := q.Opened(e); len(o) > 1 {
		// Any will do: the last first, as a file never thinks of.
		st, e = &q.Steps[o[len(o)-1]], q.Part(e, o[len(o)-1])
	}
	to := func() bool {
		if len(r.marker.Marks) == 0 || r.marker.Step != e.Step {
			return false
		}
		for _, at := range r.marker.Marks {
			r.walk(at)
			if st.AnyOrder == "" {
				break
			}
			r.s.Tick(0.1)
			r.hear()
		}
		return true
	}
	if scene := q.SceneOf(q.Step(st.ID)); scene != "" && r.in != proto.Scene {
		// Up to the way in; away first, for one who just walked out of it.
		if len(r.marker.Marks) > 0 {
			at := r.marker.Marks[0]
			if r.p().q.left != "" {
				at[0] += 40
			}
			r.walk(at)
		}
		return
	}
	act := func(a int, prop string, pick func(proto.QuestProp) bool) bool {
		for _, k := range sortedThings(r.props) {
			if x := r.props[k]; x.Quest == q.ID && x.Prop == prop && x.State == proto.PropHere && (pick == nil || pick(x)) {
				r.walk(x.Pos)
				r.ask(proto.PropAct{Act: a, Quest: q.ID, Prop: prop, Spot: x.Spot, At: x.Pos})
				return true
			}
		}
		return false
	}
	carried := func() bool {
		for _, x := range r.props {
			if x.Quest == q.ID && x.State == proto.PropCarried && x.Who == r.who {
				return true
			}
		}
		return false
	}
	switch {
	case st.Talk != nil || st.Choose != nil:
		who := stepWho(st)
		c, ok := r.cast[who]
		if !ok || !c.Awake {
			return
		}
		r.walk(c.Pos)
		r.ask(proto.TalkAct{Act: proto.TalkStart, Who: who})
	case st.Go != nil, st.Defeat != nil, st.Protect != nil:
		to()
	case st.Find != nil:
		act(proto.PropTake, st.Find.Prop, nil)
	case st.Carry != nil:
		if carried() {
			to()
			return
		}
		act(proto.PropTake, st.Carry.Prop, nil)
	case st.Use != nil && st.Use.Hit != nil:
		// It stands two blocks off and shoots.
		for _, k := range sortedThings(r.props) {
			x := r.props[k]
			if x.Prop != st.Use.Prop || x.State != proto.PropHere {
				continue
			}
			r.walk([3]float64{x.Pos[0] - 2, x.Pos[1], x.Pos[2]})
			if len(r.p().blows) == 0 {
				r.ask(proto.Stance{Fighting: true})
				r.ask(proto.Strike{Skill: 0, Yaw: 0, Draw: 5000})
			}
			return
		}
	case st.Use != nil:
		act(proto.PropUse, st.Use.Prop, nil)
	case st.Order != nil:
		next := st.Order.Spots[len(e.Marks)]
		act(proto.PropUse, st.Order.Prop, func(x proto.QuestProp) bool { return x.Spot == next })
	case st.Match != nil:
		if carried() {
			to()
			return
		}
		for _, m := range st.Match.Pairs {
			if act(proto.PropTake, m.Prop, nil) {
				return
			}
		}
	case st.Follow != nil:
		if c, ok := r.cast[st.Follow.Who]; ok {
			r.walk(c.Pos)
		} else if b, ok := r.props[questThing{q.ID, st.Follow.Prop, 1}]; ok {
			r.walk(b.Pos)
		}
	case st.Chase != nil:
		if to() {
			r.ask(proto.PropAct{Act: proto.PropTake, Quest: q.ID, Prop: st.Chase.Who + st.Chase.Prop, Spot: 1, At: r.p().pos})
		}
	case st.WearOrHold != nil:
		f, _ := progress.TypeByID(st.WearOrHold.Weapon)
		r.ask(proto.SetWeapon{Family: f})
	case st.Build != nil:
		r.build()
	}
}

func sortedThings(m map[questThing]proto.QuestProp) []questThing {
	var out []questThing
	for k := range m {
		out = append(out, k)
	}
	slices.SortFunc(out, func(a, b questThing) int {
		if a.prop != b.prop {
			return int(a.prop[0]) - int(b.prop[0])
		}
		return a.spot - b.spot
	})
	return out
}

// build puts up a hut of planks with a door and a light, and stands in it.
func (r *robot) build() {
	at := hutPlace(r.s, r.who)
	hutAt(r.s.world, at)
	r.walk([3]float64{float64(at[0]) + 1.5, float64(at[1]) + 1, float64(at[2]) + 1.5})
}

// hutPlace is well inside a keeper's land, over the grass and the trees.
func hutPlace(s *Server, who int) [3]int {
	x, z := s.land.Grid().Centre(s.land.Layout.Place(who))
	return [3]int{int(x) + 10, s.land.Ground(int(x), int(z)) + 20, int(z) + 10}
}

// hutSide is how wide and high the hut is, with its walls.
const hutSide = 6

func hutAt(w *world.World, at [3]int) {
	for x := range hutSide {
		for y := range hutSide {
			for z := range hutSide {
				b := world.Air
				if x == 0 || x == hutSide-1 || y == 0 || y == hutSide-1 || z == 0 || z == hutSide-1 {
					b = world.Planks
				}
				w.Set(at[0]+x, at[1]+y, at[2]+z, b)
			}
		}
	}
	// The way in is two blocks wide and four high, as a door is.
	door := [3]int{at[0] + 2, at[1] + 1, at[2]}
	for y := range 4 {
		w.Set(door[0], door[1]+y, door[2], world.Air)
		w.Set(door[0]+1, door[1]+y, door[2], world.Air)
	}
	w.ClearFittings(door[0], door[1], door[2])
	w.AddFitting(door[0], door[1], door[2], world.Fitting{ID: 1, At: [3]uint8{2, 0, 6}})
	w.Set(at[0]+4, at[1]+1, at[2]+4, world.EmberOre)
}

// finish plays a quest to its end, and fails when that takes too long.
func (r *robot) finish(id string, turns int, rest ...*robot) {
	r.t.Helper()
	if _, ok := r.journal.Quest(id); !ok {
		r.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
	}
	if r.journal.Following != id {
		r.ask(proto.QuestAct{Act: proto.QuestFollow, Quest: id})
	}
	last, since := "", 0
	for i := range turns {
		if r.journal.Done(id) && r.talk == nil {
			return
		}
		r.play()
		r.s.Tick(0.1)
		r.hear()
		for _, o := range rest {
			o.hear()
		}
		e, _ := r.journal.Quest(id)
		if e.Step != last {
			last, since = e.Step, i
		}
	}
	e, _ := r.journal.Quest(id)
	r.t.Fatalf("%s is stuck in %s on %+v since turn %d: at %v in %d, marker %+v, props %v, things %v, scene %v, talks %v",
		r.name, id, e, since, r.p().pos, r.in, r.marker, r.props, r.things, r.p().q.scene != nil, r.p().q.talks)
}

func dist(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }

// befriend puts robots in one party.
func befriend(rs ...*robot) {
	for _, o := range rs[1:] {
		rs[0].ask(proto.PartyAct{Act: proto.PartyInvite, Who: o.who})
		o.ask(proto.PartyAct{Act: proto.PartyJoin, Who: rs[0].who})
	}
}
