package server

import (
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// stepsAt gives a server with the quest of the steps of 2.4 and robots of one
// party who are on a step of it, named by its id.
func stepsAt(t *testing.T, step string, names ...string) (*Server, []*robot) {
	t.Helper()
	const file = "testdata/quests/steps_day.json"
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	q, err := quest.Read(file, raw)
	if err != nil {
		t.Fatal(err)
	}
	s := oldServer(t, len(names)) // its places are the giant Keep's
	s.quests = &quest.Book{Quests: []*quest.Quest{q}, Cast: quest.Built().Cast, Stages: quest.Built().Stages}
	var out []*robot
	for _, name := range names {
		r := newRobot(t, s, name)
		s.Leave(r.who)
		if _, err := s.SkipToStep(r.who, s.quests, q.ID, q.Step(step)+1); err != nil {
			t.Fatal(err)
		}
		r.enter(s)
		out = append(out, r)
	}
	if len(out) > 1 {
		befriend(out...)
	}
	return s, out
}

// settle lets a while pass, tick by tick, and has everybody hear of it.
func settle(s *Server, seconds float64, rs ...*robot) {
	for range int(math.Round(seconds / 0.1)) {
		s.Tick(0.1)
		for _, r := range rs {
			r.hear()
		}
	}
}

func (r *robot) stepsEntry() quest.Entry {
	e, _ := r.journal.Quest("steps_day")
	return e
}

func (r *robot) see(prop string, spot int) (proto.QuestProp, bool) {
	p, ok := r.props[questThing{"steps_day", prop, spot}]
	return p, ok
}

func (r *robot) press(act int, prop string, spot int) {
	r.ask(proto.PropAct{Act: act, Quest: "steps_day", Prop: prop, Spot: spot, At: r.p().pos})
}

// look turns the keeper towards a place, or away from it.
func (r *robot) look(at [3]float64, away bool) {
	p := r.p()
	yaw := math.Atan2(at[2]-p.pos[2], at[0]-p.pos[0])
	if away {
		yaw += math.Pi
	}
	r.ask(proto.Moved{Pos: p.pos, Yaw: yaw, Aim: yaw})
}

func keepAt(s *Server, at [3]float64) [3]float64 {
	x, y, z := s.land.KeepOrigin()
	return [3]float64{float64(x) + at[0], float64(y) + at[1], float64(z) + at[2]}
}

func (r *robot) lastAgain() (proto.QuestNote, bool) {
	for _, n := range slices.Backward(r.notes) {
		if n.Note == proto.NoteQuestAgain {
			return n, true
		}
	}
	return proto.QuestNote{}, false
}

// The Keep's own key and lock are the quest's: it draws no second one, a
// keeper who has the key is past the step, and so is one whose bars are open.
func TestTheKeepsOwnKeyAndLock(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "key", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	if e := ann.stepsEntry(); e.Step != "key" || len(ann.marker.Marks) != 1 {
		t.Fatalf("on %+v with marks %v", e, ann.marker.Marks)
	}
	if _, drawn := ann.see("rest_key", 1); drawn {
		t.Error("there is a second key")
	}
	ann.walk(ann.marker.Marks[0])
	ann.ask(proto.UseSecret{ID: "librarians_key"})
	settle(s, 0.3, ann)
	if e := ann.stepsEntry(); e.Step != "lock" {
		t.Fatalf("with the key in hand: %+v", e)
	}
	s.setRoom("smiths_vault", true) // somebody opened it
	settle(s, 0.3, ann)
	if e := ann.stepsEntry(); e.Step != "fires" {
		t.Errorf("with the bars open: %+v", e)
	}
}

// The mark of a thing behind a shut door is on its lever, and then on it.
func TestTheMarkIsOnTheWayInFirst(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "fires", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	lever, fire := keepAt(s, [3]float64{160, 0, -107}), ann.props[questThing{"steps_day", "fire", 2}].Pos
	has := func(at [3]float64) bool {
		return slices.ContainsFunc(ann.marker.Marks, func(m [3]float64) bool { return dist(m, at) < 0.1 })
	}
	if !has(lever) || has(fire) || len(ann.marker.Marks) != 2 {
		t.Errorf("shut: marks %v, the lever %v, the fire %v", ann.marker.Marks, lever, fire)
	}
	s.setRoom("cold_furnace", true)
	settle(s, 0.3, ann)
	if has(lever) || !has(fire) {
		t.Errorf("open: marks %v", ann.marker.Marks)
	}
}

// One spark glows at a time. A press too soon is a clonk that takes nothing
// away, and after three the glow waits for the keeper.
func TestAPressInTime(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "sparks", "Ann")
	ann := rs[0]
	settle(s, 0.3, ann)
	first, ok := ann.see("spark", 1)
	if _, two := ann.see("spark", 2); !ok || two {
		t.Fatalf("the sparks are %+v", ann.props)
	}
	ann.walk(first.Pos)
	until := func(at float64) {
		for s.now < at-1e-9 {
			settle(s, 0.1, ann)
		}
	}
	at := first.Until
	until(at - 0.2)
	ann.press(proto.PropUse, "spark", 1)
	if e := ann.stepsEntry(); e.Count != 1 {
		t.Fatalf("a press as the ring closes: %+v", e)
	}
	ann.press(proto.PropUse, "spark", 2)
	settle(s, 0.2, ann)
	if e := ann.stepsEntry(); e.Count != 1 {
		t.Errorf("one ring counts twice: %+v", e)
	}
	next, _ := ann.see("spark", 2)
	if next.Until <= at {
		t.Fatalf("the next ring closes at %v, after %v", next.Until, at)
	}
	for range beatClonks {
		until(next.From + 0.1)
		ann.press(proto.PropUse, "spark", 2)
	}
	n, _ := ann.lastAgain()
	if e := ann.stepsEntry(); e.Count != 1 || n.Prop != "spark" || n.Spot != 2 || ann.noted(proto.NoteQuestAgain) != beatClonks {
		t.Errorf("three clonks: %+v, %+v", e, n)
	}
	settle(s, 0.1, ann)
	if p, _ := ann.see("spark", 2); p.Until != 0 {
		t.Errorf("the glow does not wait: %+v", p)
	}
	ann.press(proto.PropUse, "spark", 2)
	if e := ann.stepsEntry(); e.Count != 2 {
		t.Errorf("a press on the glow that waits: %+v", e)
	}
}

// On the drum a press off the beat goes boom too.
func TestADrumTakesAnyBeat(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "drum", "Ann")
	ann := rs[0]
	settle(s, 0.2, ann)
	p, _ := ann.see("beat", 1)
	ann.walk(p.Pos)
	for s.now < p.From+0.1 || s.now > p.Until-0.7 {
		settle(s, 0.1, ann)
		p, _ = ann.see("beat", 1)
	}
	ann.press(proto.PropUse, "beat", 1)
	if e := ann.stepsEntry(); e.Count != 1 || ann.noted(proto.NoteQuestAgain) != 0 {
		t.Errorf("off the beat: %+v", e)
	}
}

// Holding a key works, pressing it again and again works, and letting go
// loses nothing.
func TestAKeyHeldOrPressedAgain(t *testing.T) {
	t.Parallel()
	for name, gap := range map[string]float64{"held": 0.2, "again and again": 0.6} {
		s, rs := stepsAt(t, "pull", "Ann")
		ann := rs[0]
		settle(s, 0.3, ann)
		p, _ := ann.see("sock", 1)
		ann.walk(p.Pos)
		n := 0
		for ; ann.stepsEntry().Step == "pull" && n < 30; n++ {
			ann.press(proto.PropUse, "sock", 1)
			settle(s, gap, ann)
			if n == 2 {
				settle(s, 3, ann) // a rest
			}
		}
		if ann.stepsEntry().Step == "pull" || n < 5 {
			t.Errorf("%s: %d presses, and on %+v", name, n, ann.stepsEntry())
		}
	}
}

// A thing that is only to be looked at does nothing, very well, and a wrong
// place says so. Neither puts the hints off.
func TestAWrongGuessGetsASmallAnswer(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "statue", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	dull, ok := ann.see("dull_cat", 1)
	if !ok {
		t.Fatal("the other cat is not there")
	}
	ann.walk(dull.Pos)
	idle := ann.p().q.idle
	ann.press(proto.PropTake, "dull_cat", 1)
	if n, ok := ann.lastAgain(); !ok || n.Prop != "dull_cat" || n.Spot != 1 || ann.stepsEntry().Step != "statue" || ann.p().q.idle != idle {
		t.Errorf("the note %+v, %+v, idle %v", n, ann.stepsEntry(), ann.p().q.idle)
	}

	s, rs = stepsAt(t, "shelve", "Ann")
	ann = rs[0]
	settle(s, 0.5, ann)
	book, _ := ann.see("round_book", 1)
	ann.walk(book.Pos)
	ann.press(proto.PropTake, "round_book", 1)
	ann.walk(keepAt(s, [3]float64{-120, 0, 76}))
	settle(s, 0.3, ann)
	ann.press(proto.PropPut, "round_book", 1)
	settle(s, 0.2, ann)
	if n, _ := ann.lastAgain(); n.Prop != "round_book" || ann.talk == nil || ann.talk.Talk != "wrong" || ann.stepsEntry().Count != 0 {
		t.Errorf("the note %+v, the talk %+v, %+v", n, ann.talk, ann.stepsEntry())
	}
	if p, _ := ann.see("round_book", 1); p.State != proto.PropHere || p.Pos != book.Pos {
		t.Errorf("the book is %+v and not at its own place", p)
	}
}

// Each runaway has its own way, and each is caught.
func TestEachRunawayFliesItsOwnWay(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "books", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	shy, ok := ann.see("book", 3)
	if !ok || len(ann.marker.Marks) != 5 {
		t.Fatalf("the books are %+v, marks %v", ann.props, ann.marker.Marks)
	}
	ann.walk([3]float64{shy.Pos[0] + 4, shy.Pos[1], shy.Pos[2]})
	ann.look(shy.Pos, false)
	settle(s, 1.5, ann)
	up, _ := ann.see("book", 3)
	ann.press(proto.PropTake, "book", 3)
	if up.Pos[1] < shy.Pos[1]+5 || ann.stepsEntry().Count != 0 {
		t.Errorf("looked at it is at %v, from %v; %+v", up.Pos, shy.Pos, ann.stepsEntry())
	}
	ann.look(shy.Pos, true)
	settle(s, 1.5, ann)
	ann.press(proto.PropTake, "book", 3)
	if ann.stepsEntry().Count != 1 {
		t.Errorf("with the back to it: %+v", ann.stepsEntry())
	}
	far, _ := ann.see("book", 1)
	ann.walk([3]float64{far.Pos[0] + 5, far.Pos[1], far.Pos[2]})
	settle(s, 0.5, ann)
	if p, _ := ann.see("book", 1); dist(p.Pos, far.Pos) < 2 {
		t.Errorf("the ship book is still at %v", p.Pos)
	}
	// After the answer the nearest waits, and they come one after another.
	ann.p().q.helped = true
	for range 100 {
		if ann.stepsEntry().Step != "books" {
			break
		}
		settle(s, 0.1, ann)
		if ann.stepsEntry().Step != "books" {
			break
		}
		if len(ann.marker.Marks) != 1 {
			t.Fatalf("marks %v after the answer", ann.marker.Marks)
		}
		ann.walk(ann.marker.Marks[0])
	}
	if ann.stepsEntry().Step != "puffs" {
		t.Errorf("they are not all caught: %+v", ann.stepsEntry())
	}
}

func TestAThingThatSneezesIsCaughtWhileItIsDizzy(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "puffs", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	p, _ := ann.see("puff", 1)
	ann.walk([3]float64{p.Pos[0] + 3, p.Pos[1], p.Pos[2]})
	health := ann.p().health
	settle(s, 0.3, ann)
	ah, _ := ann.see("puff", 1)
	ann.press(proto.PropTake, "puff", 1)
	if ah.Until <= s.now || ah.Flip || ann.stepsEntry().Step != "puffs" {
		t.Fatalf("ah, ah: %+v, %+v", ah, ann.stepsEntry())
	}
	settle(s, sneezeWarn, ann)
	d, _ := ann.see("puff", 1)
	if !d.Flip || dist(d.Pos, p.Pos) < 5 || d.Until <= s.now || d.Until > s.now+quest.DizzyFor || ann.p().health != health {
		t.Fatalf("choo: %+v from %v", d, p.Pos)
	}
	ann.walk(d.Pos)
	ann.press(proto.PropTake, "puff", 1)
	if ann.stepsEntry().Step != "creep" {
		t.Errorf("it was not caught: %+v", ann.stepsEntry())
	}
}

// What creeps after a keeper stops while they look, comes when they do not,
// and is brought by walking.
func TestAThingThatCreepsAfter(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "creep", "Ann")
	ann := rs[0]
	settle(s, 0.5, ann)
	p, _ := ann.see("duckling", 1)
	go10 := func(x float64) {
		at := ann.p().pos
		for k := 1.0; k <= 10; k++ {
			ann.ask(proto.Moved{Pos: [3]float64{at[0] + x*k/10, at[1], at[2]}, Yaw: 0, Aim: 0})
			settle(s, 0.1, ann)
		}
	}
	ann.walk([3]float64{p.Pos[0] + 3, p.Pos[1], p.Pos[2]})
	go10(7)
	ann.look(p.Pos, false)
	settle(s, 0.3, ann)
	was, _ := ann.see("duckling", 1)
	settle(s, 1, ann)
	if is, _ := ann.see("duckling", 1); dist(is.Pos, ann.p().pos) < dist(was.Pos, ann.p().pos)-0.01 {
		t.Errorf("looked at, it went from %v to %v", was.Pos, is.Pos)
	}
	ann.look(p.Pos, true)
	settle(s, 2, ann)
	if is, _ := ann.see("duckling", 1); dist(is.Pos, ann.p().pos) > creepGap+0.5 {
		t.Errorf("it is at %v, and she at %v", is.Pos, ann.p().pos)
	}
	to := ann.marker.Marks[0]
	if dist(to, keepAt(s, [3]float64{-100, 0, 70})) > 0.1 {
		t.Errorf("the mark is at %v", to)
	}
	for range 200 {
		if ann.stepsEntry().Step != "creep" {
			return
		}
		at := ann.p().pos
		d := dist(at, to)
		k := min(1, 0.9/max(d, 1e-9))
		yaw := math.Atan2(to[2]-at[2], to[0]-at[0])
		ann.ask(proto.Moved{Pos: [3]float64{at[0] + (to[0]-at[0])*k, to[1], at[2] + (to[2]-at[2])*k}, Yaw: yaw, Aim: yaw})
		settle(s, 0.1, ann)
	}
	t.Errorf("it was not brought: %+v", ann.stepsEntry())
}

// A brick goes in once it is turned right, and stays in hand until then. The
// Show hint turns it.
func TestABrickIsTurnedUntilItFits(t *testing.T) {
	t.Parallel()
	for _, helped := range []bool{false, true} {
		s, rs := stepsAt(t, "turn", "Ann")
		ann := rs[0]
		settle(s, 0.5, ann)
		p, _ := ann.see("brick", 1)
		ann.walk(p.Pos)
		ann.press(proto.PropTake, "brick", 1)
		ann.walk(keepAt(s, [3]float64{-110, 0, 84}))
		settle(s, 0.3, ann)
		ann.press(proto.PropPut, "brick", 1)
		if e, h := ann.stepsEntry(), ann.p().q.hand; e.Step != "turn" || h == nil {
			t.Fatalf("not turned: %+v, in hand %v", e, h)
		}
		if ann.p().q.helped = helped; !helped {
			ann.ask(proto.PropAct{Act: proto.PropTurn, Quest: "steps_day", Prop: "brick", Spot: 1, Turn: math.Pi / 2})
			settle(s, 0.2, ann)
			if p, _ := ann.see("brick", 1); ann.stepsEntry().Step != "turn" || math.Abs(p.Yaw-math.Pi/2) > 1e-9 {
				t.Fatalf("a quarter, and not over: %+v, %+v", ann.stepsEntry(), p)
			}
			ann.ask(proto.PropAct{Act: proto.PropTurn, Quest: "steps_day", Prop: "brick", Spot: 1, Turn: math.Pi / 2, Flip: true})
		}
		settle(s, 0.2, ann)
		if ann.stepsEntry().Step != "wear" {
			t.Errorf("helped %v: turned right, it does not go in: %+v", helped, ann.stepsEntry())
		}
	}
}

// There is a hat to wear for each friend.
func TestAWornThingIsThereForEachFriend(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "wear", "Ann", "Ben")
	settle(s, 0.5, rs...)
	for _, r := range rs {
		p, _ := r.see("hat", 1)
		r.walk(p.Pos)
		r.press(proto.PropTake, "hat", 1)
	}
	settle(s, 0.3, rs...)
	for _, r := range rs {
		if p, _ := r.see("hat", 1); p.State != proto.PropCarried || p.Who != r.who {
			t.Errorf("%s has %+v", r.name, p)
		}
	}
}

// The ray goes from mirror to mirror and then to the stars. A friend turns
// for both, and the Show hint leaves only the last mirror to turn.
func TestMirrorsPassTheRayOn(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "mirrors", "Ann", "Ben")
	ann, ben := rs[0], rs[1]
	settle(s, 0.5, rs...)
	round := func(r *robot, n, asks int) {
		for range asks {
			m, _ := r.see("glass", n)
			if m.State == proto.PropDone || r.stepsEntry().Step != "mirrors" {
				return
			}
			r.walk(m.Pos)
			r.ask(proto.PropAct{Act: proto.PropTurn, Quest: "steps_day", Prop: "glass", Spot: n, Turn: m.Yaw + 0.4})
			settle(s, 0.1, rs...)
		}
	}
	round(ann, 3, 20)
	if ann.stepsEntry().Count != 0 {
		t.Errorf("the last mirror alone lights %d", ann.stepsEntry().Count)
	}
	round(ben, 1, 20)
	if m, _ := ann.see("glass", 1); m.State != proto.PropDone {
		t.Errorf("Ben found the next mirror, and for Ann it is %+v", m)
	}
	ann.p().q.helped = true
	settle(s, 0.3, rs...)
	if m, _ := ann.see("glass", 2); m.State != proto.PropDone {
		t.Errorf("after the answer the second mirror is %+v", m)
	}
	round(ann, 3, 40)
	if ann.stepsEntry().Step != "books" || ben.stepsEntry().Step != "books" {
		t.Errorf("Ann is on %+v and Ben on %+v", ann.stepsEntry(), ben.stepsEntry())
	}
}

// A friend who comes in late, or again, finds the mirrors as they stand, and a
// press of theirs never undoes one that passes the ray on for somebody.
func TestALateFriendUndoesNoMirror(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "mirrors", "Ann", "Ben")
	ann, ben := rs[0], rs[1]
	settle(s, 0.5, rs...)
	turn := func(r *robot, n int) {
		m, _ := r.see("glass", n)
		r.walk(m.Pos)
		r.ask(proto.PropAct{Act: proto.PropTurn, Quest: "steps_day", Prop: "glass", Spot: n, Turn: m.Yaw + 0.4})
		settle(s, 0.1, rs...)
	}
	done := func(r *robot, n int) bool { m, _ := r.see("glass", n); return m.State == proto.PropDone }
	for i := 0; i < 20 && !done(ann, 1); i++ {
		turn(ann, 1)
	}
	if !done(ann, 1) {
		t.Fatal("the first mirror never passes the ray on")
	}
	ben.p().q.more = questMore{} // he went out, and is back
	settle(s, 0.3, rs...)
	if !done(ben, 1) {
		t.Error("the mirrors start anew for one who comes back")
	}
	// Even with mirrors of his own he turns none of hers away.
	ben.p().q.more.aims[1] -= 0.8
	settle(s, 0.2, rs...)
	turn(ben, 1)
	if !done(ann, 1) {
		t.Error("his press put her mirror out")
	}
}

// Each friend takes the Keep's key themselves: it is in one keeper's pocket,
// and whoever leaves with it leaves nobody before a lock without one.
func TestAFriendsKeyIsNotMine(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "key", "Ann", "Ben")
	ann, ben := rs[0], rs[1]
	settle(s, 0.5, rs...)
	rest := ann.marker.Marks[0]
	ann.walk(rest)
	ben.walk(rest)
	ann.ask(proto.UseSecret{ID: "librarians_key"})
	settle(s, 0.5, rs...)
	if ann.stepsEntry().Step != "lock" || ben.stepsEntry().Step != "key" {
		t.Fatalf("Ann is on %q and Ben, who has no key, on %q", ann.stepsEntry().Step, ben.stepsEntry().Step)
	}
	s.Leave(ann.who)
	ben.walk(rest)
	ben.ask(proto.UseSecret{ID: "librarians_key"})
	settle(s, 0.5, ben)
	if ben.stepsEntry().Step != "lock" || !ben.p().finds.Has("librarians_key") {
		t.Errorf("with his own key Ben is on %+v", ben.stepsEntry())
	}
}

// A keeper before a shut lock with no key, from a journal that is wrong
// already, is shown where the key lies, and then the lock.
func TestAShutLockWithNoKeyMarksTheKey(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "lock", "Ann")
	ann := rs[0]
	ann.p().finds.Keys = nil
	settle(s, 0.5, ann)
	lock := ann.marker.Marks
	var rest [3]float64
	for _, r := range s.secretsLaid().Rests {
		if r.Key == "librarians_key" {
			rest = [3]float64{float64(r.At[0]) + 0.5, float64(r.At[1]), float64(r.At[2]) + 0.5}
		}
	}
	if len(lock) != 1 || dist(lock[0], rest) > 0.1 {
		t.Fatalf("the mark is at %v, and the key at %v", lock, rest)
	}
	ann.walk(lock[0])
	ann.ask(proto.UseSecret{ID: "librarians_key"})
	settle(s, 0.3, ann)
	if m := ann.marker.Marks; len(m) != 1 || dist(m[0], rest) < 5 {
		t.Errorf("with the key the mark is at %v", m)
	}
}

// So it is in the two quests of the game that want a key of the Keep, also for
// a thing that lies in the locked room.
func TestTheKeyOfTheGamesOwnLocks(t *testing.T) {
	t.Parallel()
	for id, want := range map[string][2]string{"slightly_overdue": {"stacks", "gardeners_key"}, "until_a_spoon": {"big_iron", "librarians_key"}} {
		s, ann := atStep(t, id, want[0])
		ann.p().finds.Keys = nil
		settle(s, 0.5, ann)
		for _, r := range s.secretsLaid().Rests {
			rest := [3]float64{float64(r.At[0]) + 0.5, float64(r.At[1]), float64(r.At[2]) + 0.5}
			if m := ann.marker.Marks; r.Key == want[1] && (len(m) != 1 || dist(m[0], rest) > 0.1) {
				t.Errorf("%s: the mark is at %v, and the key at %v", id, m, rest)
			}
		}
	}
}

// The places on the way come one by one, and any of some places will do.
func TestPastSomePlacesAndToAnyOfSome(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "flags", "Ann")
	ann := rs[0]
	settle(s, 0.3, ann)
	end := keepAt(s, [3]float64{-104, 0, 70})
	ann.walk(end)
	settle(s, 0.3, ann)
	if e := ann.stepsEntry(); e.Step != "flags" || e.Count != 0 || len(ann.marker.Marks) != 1 {
		t.Fatalf("the end first: %+v, marks %v", e, ann.marker.Marks)
	}
	for range 3 {
		ann.walk(ann.marker.Marks[0])
		settle(s, 0.3, ann)
	}
	if e := ann.stepsEntry(); e.Step != "any" || len(ann.marker.Marks) != 2 {
		t.Fatalf("after the flags: %+v, marks %v", e, ann.marker.Marks)
	}
	ann.walk(ann.marker.Marks[1])
	settle(s, 0.3, ann)
	if e := ann.stepsEntry(); e.Step != "jump" {
		t.Errorf("at the second place: %+v", e)
	}
}

// The Causeway's places are on its floor in every land. Jumps count there,
// a closed game keeps them, and seconds of standing still are never lost.
func TestJumpsAndStandingStillOnTheCauseway(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "jump", "Ann")
	ann := rs[0]
	settle(s, 0.3, ann)
	at := ann.marker.Marks[0]
	if !s.standsIn(proto.Land, int(math.Floor(at[0])), int(math.Round(at[1])), int(math.Floor(at[2]))) {
		t.Errorf("the mark %v is not on a floor", at)
	}
	hop := func() {
		ann.ask(proto.Motion{What: proto.MotionJump})
		settle(s, 0.5, ann)
	}
	ann.walk([3]float64{at[0], at[1], at[2] - 12})
	hop()
	if ann.stepsEntry().Count != 0 {
		t.Error("a jump somewhere else counts")
	}
	ann.walk(at)
	hop()
	hop()
	if e := ann.stepsEntry(); e.Count != 2 {
		t.Fatalf("two jumps: %+v", e)
	}
	s.Leave(ann.who)
	s = again(t, s)
	ann.enter(s)
	settle(s, 0.3, ann)
	ann.walk(at)
	for range 3 {
		hop()
	}
	if e := ann.stepsEntry(); e.Step != "still" {
		t.Fatalf("five jumps, with the game closed after two: %+v", e)
	}
	settle(s, 2.3, ann)
	was := ann.stepsEntry().Count
	for range 10 {
		ann.walk([3]float64{at[0] + 0.5, at[1], at[2]})
		settle(s, 0.1, ann)
		ann.walk(at)
		settle(s, 0.1, ann)
	}
	if e := ann.stepsEntry(); was != 2 || e.Count != was {
		t.Errorf("%d seconds still, then moving: %+v", was, e)
	}
	settle(s, 2.5, ann)
	if e := ann.stepsEntry(); !e.Done {
		t.Errorf("four seconds in all: %+v", e)
	}
}

// Jumping in place is movement, so it does not advance a step that asks a
// keeper to stand still.
func TestQuestStandingStillDoesNotCountJumping(t *testing.T) {
	t.Parallel()
	s, rs := stepsAt(t, "still", "Ann")
	ann := rs[0]
	settle(s, 0.3, ann)
	at := ann.marker.Marks[0]
	ann.walk(at)
	settle(s, 0.2, ann)
	was := ann.stepsEntry().Count
	for i := range 15 {
		jumping := at
		jumping[1] += 0.2 * float64(1+i%2)
		ann.walk(jumping)
		settle(s, 0.1, ann)
	}
	if e := ann.stepsEntry(); e.Count != was {
		t.Fatalf("jumping advanced stillness from %d to %d: %+v", was, e.Count, e)
	}
}

// What came along to the pot waits beside it: three presses of the key at the
// ladder, and nobody climbs back to the loft for the carrot.
func TestWhatCameAlongWaitsWhereItGoes(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1, Quests: quest.Written()})
	if err != nil {
		t.Fatal(err)
	}
	ann := newRobot(t, s, "Ann")
	q := quest.Written().Quest("soup_of_the_century")
	s.Leave(ann.who)
	if _, err := s.SkipToStep(ann.who, quest.Written(), q.ID, q.Step("in_they_go")+1); err != nil {
		t.Fatal(err)
	}
	ann.enter(s)
	pot, ok := s.land.KeepPlace(*q.Steps[q.Step("in_they_go")].Match.Pairs[0].To.At)
	if !ok {
		t.Fatal("the pot has no place in this land")
	}
	ann.walk(pot)
	for i, prop := range []string{"carrot", "onion", "pepper"} {
		settle(s, 0.3, ann)
		p := ann.props[questThing{q.ID, prop, 1}]
		if p.State != proto.PropHere || dist(p.Pos, pot) > 2 {
			t.Fatalf("%s is %+v, and the pot at %v", prop, p, pot)
		}
		ann.ask(proto.PropAct{Act: proto.PropTake, Quest: q.ID, Prop: prop, Spot: 1, At: p.Pos})
		settle(s, 0.2, ann)
		e, _ := ann.journal.Quest(q.ID)
		if want := i + 1; want < 3 && e.Count != want || want == 3 && e.Step == "in_they_go" {
			t.Errorf("after %s: %+v", prop, e)
		}
	}
}
