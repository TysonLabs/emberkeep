package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// smallDrop is the most whole blocks of a drop that is no slip.
const smallDrop = 3

// onTrail gives a server on which a keeper of the written quests is on a step,
// with what comes before it done.
func onTrail(t *testing.T, capacity int, id, step string) (*Server, *robot) {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: capacity, Quests: quest.Written()})
	if err != nil {
		t.Fatal(err)
	}
	ann := newRobot(t, s, "Ann")
	skipTo(t, ann, id, step)
	ann.reads()
	return s, ann
}

func skipTo(t *testing.T, r *robot, id, step string) {
	t.Helper()
	r.s.Leave(r.who)
	q := quest.Written().Quest(id)
	if _, err := r.s.SkipToStep(r.who, quest.Written(), id, q.Step(step)+1); err != nil {
		t.Fatal(err)
	}
	r.enter(r.s)
}

// reads puts away what opens on the way in.
func (r *robot) reads() {
	for range 8 {
		r.s.Tick(0.1)
		r.hear()
		if r.talk != nil {
			r.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: r.talk.Quest, Talk: r.talk.Talk})
			r.talk = nil
		}
	}
}

// upTo walks into the set piece of the step.
func (r *robot) upTo() {
	r.t.Helper()
	for i := 0; i < 40 && r.in != proto.Scene; i++ {
		if len(r.marker.Marks) > 0 {
			r.walk(r.marker.Marks[0])
		}
		r.s.Tick(0.1)
		r.hear()
	}
	if r.in != proto.Scene {
		r.t.Fatalf("%s is not in the set piece: marker %+v", r.name, r.marker)
	}
	for range 3 {
		r.p().settling = false
		r.s.Tick(0.1)
		r.hear()
	}
}

// The way over the roofs is walked: from lamp to lamp by floors and steps of
// one block, with no jump, no bounce and no slide, up as well as down. And
// wherever a keeper gets to who steps off it, by a drop too small to be a
// slip, they walk on from there, or they can step off again until it is one:
// nobody is ever stuck.
func TestTheDragonsWayIsWalked(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	b := quest.Written()
	s.quests = b
	q, st := b.Quest("careful_scratches"), b.Stage("dragons_way")
	p := newRobot(t, s, "Ann").p()
	roofs := q.Step("roofs")
	c := &questScene{in: sceneBase + 1, quest: q.ID, id: st.ID, stage: st, w: s.stageWorld(st)}
	p.q.scene = c
	s.questScenesOn = append(s.questScenesOn, c)
	type cell [3]int
	at := func(v [3]float64) cell {
		v = s.onFloor(c.in, v, 4)
		return cell{int(math.Floor(v[0])), int(math.Floor(v[1])), int(math.Floor(v[2]))}
	}
	free := func(x, y, z int) bool {
		for up := range 4 {
			if c.w.At(x, y+up, z).Solid() {
				return false
			}
		}
		return true
	}
	stands := func(x, y, z int) bool { return free(x, y, z) && c.w.At(x, y-1, z).Solid() }
	// next gives the floors one step from a floor, at most down blocks
	// lower; slip says that a keeper can fall farther there.
	next := func(f cell, down int) (out []cell, slip bool) {
		for _, d := range [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			x, z := f[0]+d[0], f[2]+d[1]
			if x < 0 || z < 0 || x >= st.Size[0] || z >= st.Size[2] {
				continue
			}
			if stands(x, f[1]+1, z) && !c.w.At(f[0], f[1]+4, f[2]).Solid() {
				out = append(out, cell{x, f[1] + 1, z})
				continue
			}
			for y := f[1]; free(x, y, z); y-- {
				if f[1]-y > down {
					slip = slip || float64(f[1]-y) > slipFar
					if slip || float64(f[1]-y) > slipFar {
						break
					}
				}
				if c.w.At(x, y-1, z).Solid() {
					if f[1]-y <= down {
						out = append(out, cell{x, y, z})
					}
					break
				}
			}
		}
		return out, slip
	}
	walk := func(from []cell, down int, stop func(cell) bool) map[cell]bool {
		seen, todo := map[cell]bool{}, slices.Clone(from)
		for len(todo) > 0 {
			f := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			if seen[f] {
				continue
			}
			seen[f] = true
			if stop != nil && stop(f) {
				continue
			}
			n, _ := next(f, down)
			todo = append(todo, n...)
		}
		return seen
	}
	_, way, _ := slipWay(questView{q: q, i: roofs, s: &q.Steps[roofs], e: quest.Entry{ID: q.ID, Step: "roofs"}})
	if len(way) != 7 {
		t.Fatalf("the way has %d lamps", len(way))
	}
	from := at(st.Start.At)
	for n := range way {
		to := at(*way[n].At)
		if !stands(to[0], to[1], to[2]) {
			t.Fatalf("lamp %d is at %v, which is no floor", n+1, to)
		}
		if !walk([]cell{from}, 1, nil)[to] {
			t.Errorf("nobody walks from %v to lamp %d at %v", from, n+1, to)
		}
		// Whoever strays from here can always go on, or slip.
		strayed := walk([]cell{from}, smallDrop, nil)
		can := map[cell]bool{to: true}
		for f := range strayed {
			if _, slip := next(f, smallDrop); slip {
				can[f] = true
			}
		}
		for more := true; more; {
			more = false
			for f := range strayed {
				if can[f] {
					continue
				}
				out, _ := next(f, smallDrop)
				if slices.ContainsFunc(out, func(o cell) bool { return can[o] }) {
					can[f], more = true, true
				}
			}
		}
		for f := range strayed {
			if !can[f] {
				t.Errorf("a keeper on the way to lamp %d is stuck at %v", n+1, f)
				break
			}
		}
		from = to
	}
	// The turret is behind the last lamp, and its door is shut until then.
	lantern := at([3]float64{83.5, 42, 149.5})
	if walk([]cell{from}, 1, nil)[lantern] {
		t.Error("the lantern is reached through a shut door")
	}
	p.journal = p.journal.With(quest.Entry{ID: q.ID, Step: "high_lantern"})
	withDoors(c, s.doorsOpen(p, c), func() {
		if !walk([]cell{from}, 1, nil)[lantern] {
			t.Error("the lantern is not reached through the open door")
		}
	})
}

// Who slips is back at the last lamp they lit, at once, with nothing lost, and
// hears so. Nobody else goes anywhere. Also after the last lamp, and by one
// whose game was closed on the way.
func TestASlipCostsNothing(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 2, Quests: quest.Written()})
	if err != nil {
		t.Fatal(err)
	}
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	skipTo(t, ann, "careful_scratches", "roofs")
	skipTo(t, bob, "careful_scratches", "roofs")
	befriend(ann, bob)
	ann.upTo()
	bob.upTo()
	if ann.p().in != bob.p().in {
		t.Fatalf("they are not in the same set piece: party %d, %v and %v", len(partyOf(ann.p())), ann.p().in, bob.p().in)
	}
	q := quest.Written().Quest("careful_scratches")
	way := append(slices.Clone(q.Steps[q.Step("roofs")].Go.Through), q.Steps[q.Step("roofs")].Go.To)
	fall := func(r *robot, far float64) {
		s.Tick(0.1)
		p := r.p()
		p.settling = false
		at := p.pos
		at[1] -= far
		r.talk = nil
		r.ask(proto.Moved{Pos: at})
		s.Tick(0.1)
		r.hear()
		p.settling = false
	}
	start := ann.p().pos
	fall(ann, 6)
	if ann.p().pos != start {
		t.Errorf("before the first lamp she is back at %v, not at the start %v", ann.p().pos, start)
	}
	for n := range 3 {
		ann.walk(*way[n].At)
		s.Tick(0.1)
		ann.hear()
	}
	bob.hear()
	if e, _ := ann.journal.Quest(q.ID); e.Count != 3 {
		t.Fatalf("%d lamps are lit", e.Count)
	}
	lit := 0
	for k, e := range bob.props {
		if k.prop == "roof_lamp" && e.State == proto.PropDone {
			lit++
		}
	}
	if lit != 0 && lit != 3 {
		t.Errorf("Bob sees %d lamps lit", lit)
	}
	by := bob.p().pos
	ann.p().pos[0]++ // a step on
	fall(ann, 3)
	if flat(ann.p().pos, *way[2].At) < 0.5 {
		t.Error("a hop down of three blocks is no slip")
	}
	ann.walk(*way[2].At)
	fall(ann, 9)
	if ann.p().pos != s.onFloor(ann.p().in, *way[2].At, 4) {
		t.Errorf("she is back at %v, not at lamp 3 at %v", ann.p().pos, *way[2].At)
	}
	if ann.talk == nil || ann.talk.Talk != "roof_slip" || !ann.talk.Small {
		t.Errorf("she heard %+v", ann.talk)
	}
	if e, _ := ann.journal.Quest(q.ID); e.Count != 3 || ann.p().down || bob.p().pos != by {
		t.Errorf("a slip cost something: %+v, Bob is at %v", e, bob.p().pos)
	}
	// Her game is closed: she comes in at the last lamp.
	s.Leave(ann.who)
	s.Tick(0.1)
	ann.enter(s)
	ann.talk = nil
	ann.upTo()
	if at := ann.p().pos; flat(at, *way[2].At) > 1 {
		t.Errorf("she came in again at %v", at)
	}
	for n := 3; n < len(way); n++ {
		ann.walk(*way[n].At)
		s.Tick(0.1)
		ann.hear()
	}
	if e, _ := ann.journal.Quest(q.ID); e.Step != "small_door" {
		t.Fatalf("after the last lamp she is on %+v", e)
	}
	fall(ann, 9)
	if at := ann.p().pos; flat(at, *way[6].At) > 1 {
		t.Errorf("a slip by the door puts her at %v", at)
	}
	for k, e := range ann.props {
		if k.prop == "roof_lamp" && e.State != proto.PropDone {
			t.Errorf("lamp %d went out", k.spot)
		}
	}
}

// The ball of wool leads its keeper down the well, waits for them, grows by
// the way, and is there at the end of it. It is not for taking.
func TestTheBallOfWoolLeadsTheWay(t *testing.T) {
	t.Parallel()
	s, ann := onTrail(t, 1, "who_took_blankets", "wind_up")
	ball := questThing{"who_took_blankets", "wool_ball", 1}
	s.Tick(0.1)
	ann.hear()
	b, ok := ann.props[ball]
	if !ok {
		t.Fatalf("there is no ball: %v", ann.props)
	}
	if b.Look != 0 {
		t.Errorf("it begins as large as %d", b.Look)
	}
	was := b.Pos
	ann.walk([3]float64{was[0] + 60, was[1], was[2]})
	pass(s, 3)
	ann.hear()
	if ann.props[ball].Pos != was {
		t.Error("it did not wait")
	}
	looks := []int{b.Look}
	q := s.questBook().Quest(ball.quest)
	for range 1500 {
		if e, _ := ann.journal.Quest(q.ID); e.Step != "wind_up" {
			break
		}
		b, ok = ann.props[ball]
		if !ok {
			t.Fatal("it is gone in the middle of the way")
		}
		if b.Look != looks[len(looks)-1] {
			looks = append(looks, b.Look)
		}
		ann.walk(b.Pos)
		if ann.s.doProp(ann.p(), proto.PropAct{Act: proto.PropTake, Quest: q.ID, Prop: ball.prop, Spot: 1, At: b.Pos}) {
			t.Fatal("it was taken")
		}
		s.Tick(0.1)
		ann.hear()
	}
	if !slices.Equal(looks, []int{0, 1, 2}) {
		t.Errorf("it grew by %v", looks)
	}
	if e, _ := ann.journal.Quest(q.ID); e.Step != "tangles" {
		t.Fatalf("the way ends on %+v", e)
	}
	if b := ann.props[ball]; b.Look != 2 {
		t.Errorf("after the way it is %+v", b)
	}
}

// The high lantern takes its keeper from the foot of the great stair to the
// wall-walk and back, one who stands by it, and changes no block.
func TestTheHighLantern(t *testing.T) {
	t.Parallel()
	s := oldServer(t, 2)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	x, y, z := s.land.KeepOrigin()
	place := func(i int) [3]float64 {
		at := quest.HighLanterns[i].At
		return [3]float64{at[0] + float64(x), at[1] + float64(y), at[2] + float64(z)}
	}
	for i := range 2 {
		if at := place(i); s.onFloor(proto.Land, at, 3) != at {
			t.Errorf("lantern %d stands at %v, and the floor is at %v", i+1, at, s.onFloor(proto.Land, at, 3))
		}
	}
	use := func(r *robot) { r.ask(proto.UseLasting{ID: quest.HighLantern}) }
	ann.walk(place(0))
	use(ann)
	if flat(ann.p().pos, place(0)) > 1 {
		t.Fatal("one who has not earned it went")
	}
	for _, r := range []*robot{ann, bob} {
		r.p().journal.Opens = append(r.p().journal.Opens, quest.HighLantern)
	}
	bobAt := bob.p().pos
	use(ann)
	if at := ann.p().pos; !isNear(at, place(1), lanternNear) || !s.standsIn(proto.Land, int(math.Floor(at[0])), int(at[1]), int(math.Floor(at[2]))) {
		t.Fatalf("she is at %v, not by %v", at, place(1))
	}
	ann.p().settling = false
	use(ann)
	if !isNear(ann.p().pos, place(0), lanternNear) {
		t.Errorf("she is at %v, not back by %v", ann.p().pos, place(0))
	}
	use(bob)
	if bob.p().pos != bobAt {
		t.Error("it took one who was far away")
	}
}

// Everybody sees the blanket cape on a keeper who has it.
func TestTheBlanketCapeIsSeenByFriends(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	s.Tick(0.1)
	s.Events(bob.who)
	ann.p().journal.Opens = append(ann.p().journal.Opens, quest.BlanketCape)
	s.Tick(0.1)
	seen := false
	for _, e := range s.Events(bob.who) {
		if o, ok := e.(proto.Outfit); ok && o.Who == ann.who {
			seen = slices.Contains(o.Keepsakes, quest.BlanketCape)
		}
	}
	if !seen {
		t.Error("Bob does not see it")
	}
}

// Those who are asked in any order are each asked once: the last of the file
// first is as good.
func TestTalksInAnyOrder(t *testing.T) {
	t.Parallel()
	s, ann := onTrail(t, 1, "who_took_blankets", "alibi_gardener")
	ann.upTo()
	for _, who := range []string{"bell_ringer", "smith", "gardener"} {
		ann.walk(ann.cast[who].Pos)
		ann.ask(proto.TalkAct{Act: proto.TalkStart, Who: who})
		if ann.talk == nil {
			t.Fatalf("%s says nothing", who)
		}
		ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: ann.talk.Quest, Talk: ann.talk.Talk})
		ann.talk = nil
		s.Tick(0.1)
		ann.hear()
	}
	e, _ := ann.journal.Quest("who_took_blankets")
	q := s.questBook().Quest("who_took_blankets")
	for _, step := range []string{"alibi_bell_ringer", "alibi_smith", "alibi_gardener"} {
		if !q.Past(e, q.Step(step)) {
			t.Errorf("%s is still open: %+v", step, e)
		}
	}
	if len(q.Opened(e)) != 3 {
		t.Errorf("%d are left to ask", len(q.Opened(e)))
	}
}
