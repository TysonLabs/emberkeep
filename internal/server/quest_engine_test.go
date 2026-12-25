package server

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The sample quest and one with every kind of step can be played from start
// to end alone, by what the game shows and nothing else. Each gives what its
// file says, once.
func TestAQuestAlone(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 2)
	ann := newRobot(t, s, "Ann")
	p := ann.p()
	essence := p.kit.Essence
	ann.finish("late_book", 400)
	if want := (proto.QuestReward{Quest: "late_book", XP: 60, Essence: 10, Type: progress.NoWeapon}); len(ann.rewards) != 1 || ann.rewards[0] != want {
		t.Fatalf("the rewards are %+v, want %+v", ann.rewards, want)
	}
	if j := p.journal; !slices.Equal(j.Memories, []string{"the_fine"}) || !slices.Equal(j.Opens, []string{"reading_lamp"}) || j.Following != "" {
		t.Errorf("the journal is %+v", j)
	}
	if e, _ := p.journal.Quest("late_book"); !slices.Equal(e.Choices, []string{"no_mountain"}) {
		t.Errorf("the answers kept are %v", e.Choices)
	}
	if p.kit.Essence != essence+10 || p.char.XP+p.char.Level == 1 {
		t.Errorf("%d essence, level %d and %d XP", p.kit.Essence, p.char.Level, p.char.XP)
	}
	ann.finish("grand_tour", 4000)
	if len(ann.rewards) != 2 || ann.noted(proto.NoteQuestDone) != 2 {
		t.Fatalf("the rewards are %+v", ann.rewards)
	}
	k, ok := p.kit.Keepsake("night_light")
	if got := ann.rewards[1]; !ok || got.Piece != k.ID || got.Type != progress.Bow {
		t.Errorf("the reward is %+v, and the keepsake %+v", got, k)
	}
	if !slices.Contains(p.journal.Met, "cook") {
		t.Error("the Cook did not take her seat")
	}
	if p.lent || p.char.Hand != progress.Bow {
		t.Errorf("the weapon in hand is %v, lent %v", p.char.Hand, p.lent)
	}
	// The scene told how it went: in, a fight, over.
	var phases []int
	for _, e := range ann.scenes {
		if e.Scene == "lesson_ground" {
			phases = append(phases, e.Phase)
		}
	}
	if !slices.Equal(phases, []int{0, 1, 2}) {
		t.Errorf("the scene's phases were %v", phases)
	}
	if len(s.questFights) != 0 || len(s.questScenesOn) != 0 || len(ann.props) != 0 || len(ann.things) != 0 {
		t.Errorf("left over: %d fights, %d scenes, props %v, things %v", len(s.questFights), len(s.questScenesOn), ann.props, ann.things)
	}
}

// A keeper may stop anywhere: the world is saved and read back in the middle
// of each step, and each thing done stays done.
func TestAQuestOverRestarts(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 2)
	ann := newRobot(t, s, "Ann")
	for _, id := range []string{"late_book", "grand_tour"} {
		ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: id})
		was, restarts, since := quest.Entry{Step: "none"}, 0, 0
		for turn := range 6000 {
			e, _ := s.at(ann.who).journal.Quest(id)
			if e.Done {
				break
			}
			// A little into each step, and as each part of it is done.
			since++
			if e.Step != was.Step {
				was, since = e, 0
			}
			if e.Count != was.Count || since == 1 {
				was = e
				s = again(t, s)
				ann.enter(s)
				restarts++
				if n, _ := s.at(ann.who).journal.Quest(id); n.Step != e.Step || n.Count != e.Count || !slices.Equal(n.Marks, e.Marks) {
					t.Fatalf("after a restart %+v is %+v", e, n)
				}
			}
			ann.play()
			s.Tick(0.1)
			ann.hear()
			if turn == 5999 {
				t.Fatalf("%s is stuck on %+v", id, e)
			}
		}
		q := s.quests.Quest(id)
		if restarts < len(q.Steps) {
			t.Errorf("%s: %d restarts for %d steps", id, restarts, len(q.Steps))
		}
	}
	if len(ann.rewards) != 2 {
		t.Errorf("the rewards are %+v", ann.rewards)
	}
}

// Friends of a party who are near each other move on together, and each gets
// their own reward. One who comes later is at once where the others are.
func TestAQuestInAParty(t *testing.T) {
	t.Parallel()
	s := oldQuestServer(t, 3)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	befriend(ann, bob)
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: "grand_tour"})
	for ann.journalStep() != "t_carry" {
		ann.play()
		s.Tick(0.1)
		ann.hear()
	}
	bob.ask(proto.QuestAct{Act: proto.QuestJoin, Quest: "grand_tour", Who: ann.who})
	ann.hear()
	if bob.journalStep() != "t_carry" || ann.noted(proto.NoteQuestJoined) != 1 || bob.noted(proto.NoteQuestJoined) != 1 {
		t.Fatalf("Bob is on %q", bob.journalStep())
	}
	// Ann carries one, Bob sees it in her hands and may not take it; when it
	// is there it counts for him too.
	bob.walk(ann.p().pos)
	hearth := ann.p().pos
	pass(s, 0.2)
	ann.hear()
	bob.hear()
	log := questThing{"grand_tour", "log", 1}
	ann.talk, bob.talk = nil, nil
	ann.play()
	pass(s, 0.2)
	ann.hear()
	bob.hear()
	if x := bob.props[log]; x.State != proto.PropCarried || x.Who != ann.who {
		t.Errorf("Bob sees the log as %+v", x)
	}
	bob.walk(ann.p().pos)
	bob.ask(proto.PropAct{Act: proto.PropTake, Quest: "grand_tour", Prop: "log", Spot: 1, At: bob.p().pos})
	if bob.p().q.hand != nil {
		t.Error("Bob took it out of her hands")
	}
	ann.play()
	pass(s, 0.2)
	bob.hear()
	if e, _ := bob.journal.Quest("grand_tour"); e.Count != 1 || bob.props[log].State != proto.PropDone {
		t.Errorf("Bob's entry is %+v and he sees %+v (Ann at %v, once at %v)", e, bob.props[log], ann.p().pos, hearth)
	}
	// Then both go on, and it is no longer than for one.
	for range 5000 {
		if ann.journal.Done("grand_tour") && bob.journal.Done("grand_tour") {
			break
		}
		for _, r := range []*robot{ann, bob} {
			r.play()
			s.Tick(0.05)
			ann.hear()
			bob.hear()
		}
	}
	if len(ann.rewards) != 1 || len(bob.rewards) != 1 {
		t.Fatalf("Ann is on %q and Bob on %q: rewards %v, %v", ann.journalStep(), bob.journalStep(), ann.rewards, bob.rewards)
	}
}

func (r *robot) journalStep() string {
	e, _ := r.journal.Quest("grand_tour")
	return e.Step
}

// onStep puts a keeper on a step of a quest, as if they had come that far.
func (r *robot) onStep(id, step string) {
	r.t.Helper()
	p, q := r.p(), r.s.quests.Quest(id)
	if q.Step(step) < 0 {
		r.t.Fatalf("no step %s", step)
	}
	p.q.talks = nil
	j := p.journal.With(quest.Entry{ID: id, Step: step})
	j.Following = id
	r.s.setJournal(p, j)
	r.talk = nil
	pass(r.s, 0.2)
	r.hear()
}

// Two keepers on different steps stand in the same place and see and touch
// only their own things. So do two on the same step who are not friends.
func TestTwoKeepersOnDifferentSteps(t *testing.T) {
	t.Parallel()
	s := questServer(t, 3)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	// The book of the sample is in the Keep, the same place for both.
	ann.onStep("late_book", "bring")
	bob.onStep("late_book", "hear")
	book := questThing{"late_book", "book", 1}
	if _, ok := ann.props[book]; !ok || len(bob.props) != 0 {
		t.Fatalf("Ann sees %v and Bob %v", ann.props, bob.props)
	}
	at := ann.props[book].Pos
	ann.walk(at)
	bob.walk(at)
	take := proto.PropAct{Act: proto.PropTake, Quest: "late_book", Prop: "book", Spot: 1, At: at}
	bob.ask(take)
	if bob.p().q.hand != nil || bob.noted(proto.NoteQuestRefused) != 1 {
		t.Error("Bob took a thing of a step he is not on")
	}
	bob.onStep("late_book", "bring")
	ann.ask(take)
	pass(s, 0.2)
	ann.hear()
	bob.hear()
	if ann.props[book].State != proto.PropCarried || bob.props[book].State != proto.PropHere || bob.props[book].Pos != at {
		t.Errorf("Ann sees %+v and Bob %+v", ann.props[book], bob.props[book])
	}
	bob.ask(take)
	if ann.p().q.hand == nil || bob.p().q.hand == nil {
		t.Error("one took the other's book")
	}
	// Leaving with it in hand puts it back.
	s.Leave(ann.who)
	ann.enter(s)
	pass(s, 0.2)
	ann.hear()
	if x := ann.props[book]; x.State != proto.PropHere || x.Pos != at {
		t.Errorf("the book is %+v after Ann left with it", x)
	}
	// And so does going to another world, also for no time at all.
	ann.walk(at)
	ann.ask(take)
	ann.ask(proto.Travel{To: proto.Grounds})
	ann.ask(proto.Travel{To: proto.Land})
	pass(s, 0.2)
	ann.hear()
	if x := ann.props[book]; x.State != proto.PropHere || x.Pos != at {
		t.Errorf("the book is %+v after Ann travelled with it", x)
	}
	// Put down anywhere, it waits there.
	ann.walk(at)
	ann.ask(take)
	spot := [3]float64{at[0] + 10, at[1], at[2]}
	ann.walk(spot)
	ann.ask(proto.PropAct{Act: proto.PropPut, Quest: "late_book", Prop: "book", Spot: 1, At: spot})
	pass(s, 0.2)
	ann.hear()
	if x := ann.props[book]; x.State != proto.PropHere || dist(x.Pos, spot) > 0.1 {
		t.Errorf("the book put down is %+v", x)
	}
}

// The creatures of a step are there for the keepers in its fight, and for
// nobody else: another keeper there sees none, is hurt by none and hurts none.
func TestAQuestsCreaturesAreItsOwn(t *testing.T) {
	t.Parallel()
	s := questServer(t, 3)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	ann.onStep("grand_tour", "t_defeat")
	at := ann.marker.Marks[0]
	bob.walk([3]float64{at[0] + 1, at[1], at[2]})
	ann.walk(at)
	pass(s, 1)
	ann.hear()
	bob.hear()
	if len(ann.things) != 3 || len(bob.things) != 0 {
		t.Fatalf("Ann sees %d creatures and Bob %d", len(ann.things), len(bob.things))
	}
	for _, f := range s.questFights[0].foes {
		if s.mayHurt(bob.p(), f, s.now) || !s.mayHurt(ann.p(), f, s.now) {
			t.Error("Bob may hurt one of Ann's creatures, or Ann may not")
		}
	}
	// They come after Ann and hurt her in the end, and she gets up by herself.
	bob.p().health = bob.p().most()
	for range 1200 {
		if ann.p().down {
			break
		}
		pass(s, 0.1)
	}
	if !ann.p().down || bob.p().health != bob.p().most() {
		t.Fatalf("Ann is down %v and Bob has %d of %d", ann.p().down, bob.p().health, bob.p().most())
	}
	pass(s, 3.5)
	if ann.p().down {
		t.Error("nobody helped Ann up")
	}
	ann.hear()
	// One is calmed, and stays so when she goes home and comes again.
	f := s.questFights[0].foes[0]
	f.health = 0
	s.defeat(f, s.now)
	away := [3]float64{at[0] + 45, at[1], at[2]}
	ann.walk(away)
	pass(s, 0.5)
	ann.hear()
	if len(ann.things) != 0 || len(s.questFights) != 0 || ann.p().health != ann.p().most() {
		t.Errorf("Ann went off: %d creatures, %d fights, health %d", len(ann.things), len(s.questFights), ann.p().health)
	}
	ann.walk(at)
	pass(s, 2)
	ann.hear()
	if len(ann.things) != 2 {
		t.Errorf("%d creatures are left, want 2", len(ann.things))
	}
	ann.beat()
	if e, _ := ann.journal.Quest("grand_tour"); e.Step != "t_protect" {
		t.Errorf("Ann is on %+v", e)
	}
}

// Hints come by themselves: the nudge after 90 seconds without progress, the
// answer after 3 minutes; and something done starts them again.
func TestHintsByThemselves(t *testing.T) {
	t.Parallel()
	s := questServer(t, 2)
	ann := newRobot(t, s, "Ann")
	ann.onStep("grand_tour", "t_order")
	count := func(nudges, shows int) {
		t.Helper()
		ann.hear()
		if n, m := ann.noted(proto.NoteQuestNudge), ann.noted(proto.NoteQuestShow); n != nudges || m != shows {
			t.Fatalf("%d nudges and %d answers, want %d and %d", n, m, nudges, shows)
		}
	}
	use := func(spot int) {
		x := ann.props[questThing{"grand_tour", "lamp", spot}]
		ann.walk(x.Pos)
		ann.ask(proto.PropAct{Act: proto.PropUse, Quest: "grand_tour", Prop: "lamp", Spot: spot, At: x.Pos})
	}
	pass(s, 88)
	count(0, 0)
	use(2)
	pass(s, 88)
	count(0, 0)
	pass(s, 4)
	count(1, 0)
	// A wrong one starts the row again.
	use(4)
	if e, _ := ann.journal.Quest("grand_tour"); e.Count != 0 || ann.noted(proto.NoteQuestAgain) != 1 {
		t.Errorf("after a wrong lamp: %+v", e)
	}
	use(2)
	pass(s, 88)
	count(1, 0)
	pass(s, 90)
	count(2, 0)
	pass(s, 4)
	count(2, 1)
	if len(ann.marker.Marks) != 1 || ann.marker.Marks[0] != ann.props[questThing{"grand_tour", "lamp", 1}].Pos {
		t.Errorf("the answer marks %v", ann.marker.Marks)
	}
	// With the answer shown a wrong one does no harm.
	use(4)
	if e, _ := ann.journal.Quest("grand_tour"); e.Count != 1 {
		t.Errorf("a wrong lamp after the answer: %+v", e)
	}
}

// Whatever a strange game asks changes nothing: not the journal, not what is
// in hand, not the world.
func TestHostileQuestRequests(t *testing.T) {
	t.Parallel()
	s := questServer(t, 3)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	ann.onStep("grand_tour", "t_carry")
	bob.onStep("late_book", "bring")
	log := ann.props[questThing{"grand_tour", "log", 1}]
	far := [3]float64{log.Pos[0] + 30, log.Pos[1], log.Pos[2]}
	nan, inf := math.NaN(), math.Inf(1)
	ann.walk(far)
	before, world := ann.p().journal, s.world.Clone()
	bad := "Not An Id\x00"
	prop := func(act int, q, p string, spot int, at [3]float64) proto.Request {
		return proto.PropAct{Act: act, Quest: q, Prop: p, Spot: spot, At: at}
	}
	for i, r := range []proto.Request{
		proto.QuestAct{Act: proto.QuestTake, Quest: "grand_tour"},
		proto.QuestAct{Act: proto.QuestTake, Quest: "no_such"},
		proto.QuestAct{Act: proto.QuestTake, Quest: bad},
		proto.QuestAct{Act: proto.QuestTake},
		proto.QuestAct{Act: 99, Quest: "late_book"},
		proto.QuestAct{Act: -1},
		proto.QuestAct{Act: proto.QuestFollow, Quest: "late_book"},
		proto.QuestAct{Act: proto.QuestFollow, Quest: bad},
		proto.QuestAct{Act: proto.QuestJoin, Quest: "late_book", Who: bob.who}, // no friend
		proto.QuestAct{Act: proto.QuestJoin, Quest: "late_book", Who: 77},
		proto.QuestAct{Act: proto.QuestJoin, Quest: "late_book", Who: -3},
		proto.QuestAct{Act: proto.QuestJoin, Quest: "grand_tour", Who: ann.who},
		proto.TalkAct{Act: proto.TalkStart, Who: "librarian"},
		proto.TalkAct{Act: proto.TalkStart, Who: "nobody"},
		proto.TalkAct{Act: proto.TalkStart, Who: bad},
		proto.TalkAct{Act: proto.TalkEnd, Quest: "grand_tour", Talk: "hello"},
		proto.TalkAct{Act: proto.TalkAnswer, Quest: "grand_tour", Talk: "which", Choice: "soup"},
		proto.TalkAct{Act: 42, Quest: bad, Talk: bad, Choice: bad},
		prop(proto.PropTake, "grand_tour", "log", 1, log.Pos), // too far off
		prop(proto.PropTake, "grand_tour", "log", 0, far),
		prop(proto.PropTake, "grand_tour", "log", -5, far),
		prop(proto.PropTake, "grand_tour", "log", 1<<40, far),
		prop(proto.PropPut, "grand_tour", "log", 1, far), // not in hand
		prop(proto.PropUse, "grand_tour", "lamp", 1, far),
		prop(proto.PropTake, "late_book", "book", 1, far),
		prop(proto.PropTake, "grand_tour", bad, 1, far),
		prop(proto.PropTake, bad, "log", 1, far),
		prop(proto.PropTake, "grand_tour", "log", 1, [3]float64{nan, inf, 0}),
		prop(7, "grand_tour", "log", 1, far),
	} {
		ann.ask(r)
		if p := ann.p(); !p.journal.Equal(before) || p.q.hand != nil || len(p.q.talks) != 0 || p.q.helps.quest != "" {
			t.Fatalf("request %d, %+v, changed %+v to %+v", i+1, r, before, p.journal)
		}
	}
	// What cannot be written on the wire is never said back.
	for _, n := range ann.notes {
		if n.Quest != "" && !quest.IDOK(n.Quest) {
			t.Errorf("the server said %+v", n)
		}
	}
	// A thing cannot be thrown to where it goes, nor out of the world.
	ann.walk(log.Pos)
	ann.ask(prop(proto.PropTake, "grand_tour", "log", 1, log.Pos))
	ann.walk(far)
	ann.ask(prop(proto.PropPut, "grand_tour", "log", 1, s.hearthOf(ann.p())))
	if ann.p().q.hand == nil || !ann.p().journal.Equal(before) {
		t.Error("Ann threw the log home")
	}
	ann.ask(prop(proto.PropPut, "grand_tour", "log", 1, [3]float64{nan, 0, 0}))
	if ann.p().q.hand == nil {
		t.Error("Ann put the log down nowhere")
	}
	if !s.world.Same(world) {
		t.Error("a quest changed a block of the world")
	}
}

// A reward is given once, whatever happens as the quest ends.
func TestARewardOnlyOnce(t *testing.T) {
	t.Parallel()
	s := questServer(t, 2)
	ann := newRobot(t, s, "Ann")
	ann.onStep("late_book", "bring")
	pass(s, 0.2)
	for !ann.p().journal.Done("late_book") {
		ann.play()
		s.Tick(0.1)
		if !ann.p().journal.Done("late_book") {
			ann.hear()
		}
	}
	// The connection drops before Ann hears of it.
	kit, char := ann.p().kit, ann.p().char
	s.Leave(ann.who)
	s = again(t, s)
	ann.enter(s)
	ann.ask(proto.QuestAct{Act: proto.QuestTake, Quest: "late_book"})
	ann.ask(proto.TalkAct{Act: proto.TalkAnswer, Quest: "late_book", Talk: "thanks", Choice: "which"})
	pass(s, 2)
	ann.hear()
	if p := ann.p(); !p.journal.Done("late_book") || p.kit.Essence != kit.Essence || p.char != char || len(ann.rewards) != 0 {
		t.Errorf("after the drop: %d essence, was %d; %+v; rewards %v", p.kit.Essence, kit.Essence, p.char, ann.rewards)
	}
	if kit.Essence < 10 {
		t.Error("the reward was lost")
	}
}

// A keeper who has done a quest helps a friend on it: they see the friend's
// things, what they do counts for the friend, and they win nothing twice.
func TestAFriendHelps(t *testing.T) {
	t.Parallel()
	s := questServer(t, 3)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	befriend(ann, bob)
	p := bob.p()
	p.journal = p.journal.With(quest.Entry{ID: "grand_tour", Done: true})
	ann.onStep("grand_tour", "t_find")
	bob.ask(proto.QuestAct{Act: proto.QuestJoin, Quest: "grand_tour", Who: ann.who})
	pass(s, 0.2)
	bob.hear()
	if len(bob.marker.Marks) != 3 {
		t.Fatalf("Bob sees the marks %v", bob.marker)
	}
	x := bob.props[questThing{"grand_tour", "sock", 2}]
	bob.walk(x.Pos)
	ann.walk(x.Pos)
	bob.ask(proto.PropAct{Act: proto.PropTake, Quest: "grand_tour", Prop: "sock", Spot: 2, At: x.Pos})
	ann.hear()
	if e, _ := ann.journal.Quest("grand_tour"); e.Count != 1 {
		t.Errorf("Bob's sock counts %+v for Ann", e)
	}
	if n := ann.notes[len(ann.notes)-1]; n.Note != proto.NoteQuestCounted || n.Who != bob.who {
		t.Errorf("Ann was told %+v", n)
	}
	// In a fight too, without asking.
	ann.onStep("grand_tour", "t_defeat")
	at := ann.marker.Marks[0]
	ann.walk(at)
	bob.walk(at)
	pass(s, 1)
	bob.hear()
	if len(bob.things) != 3 {
		t.Fatalf("Bob sees %d creatures", len(bob.things))
	}
	bob.beat()
	ann.hear()
	if ann.journalStep() != "t_protect" || !p.journal.Done("grand_tour") || len(bob.rewards) != 0 {
		t.Errorf("Ann is on %q, Bob's rewards %v", ann.journalStep(), bob.rewards)
	}
}

// A set piece holds the friends who are on it and nobody else, and can be
// left and come into again. One that is only to be seen may be left for good.
func TestASetPiece(t *testing.T) {
	t.Parallel()
	s := questServer(t, 4)
	ann, bob, cat := newRobot(t, s, "Ann"), newRobot(t, s, "Bob"), newRobot(t, s, "Cat")
	befriend(ann, bob)
	for _, r := range []*robot{ann, bob, cat} {
		r.onStep("grand_tour", "t_key")
	}
	home := ann.marker.Marks
	if len(home) != 1 {
		t.Fatalf("the way in is marked at %v", home)
	}
	enter := func(at [3]float64, rs ...*robot) {
		for _, r := range rs {
			r.walk(at)
			pass(s, 0.3)
		}
		for _, r := range []*robot{ann, bob, cat} {
			r.hear()
		}
	}
	enter(home[0], ann)
	if ann.in != proto.Scene || !inScene(ann.p().in) || inDungeon(ann.p().in) {
		t.Fatalf("Ann is in %d", ann.in)
	}
	// Bob comes in after her by the same way, Cat by her own.
	enter(home[0], bob)
	enter(home[0], cat)
	if cat.in != proto.Land {
		t.Error("Cat came in by a way that is not hers")
	}
	enter(cat.marker.Marks[0], cat)
	if bob.p().in != ann.p().in || cat.p().in == ann.p().in || cat.in != proto.Scene {
		t.Errorf("Ann is in %d, Bob in %d, Cat in %d", ann.p().in, bob.p().in, cat.p().in)
	}
	if len(ann.marker.Marks) != 1 || ann.props[questThing{"grand_tour", "key", 1}].Pos != ann.marker.Marks[0] {
		t.Errorf("Ann sees %v, marked %v", ann.props, ann.marker.Marks)
	}
	// Nothing can be built there, and the only way is home.
	w := s.blocksOf(ann.p().in).Clone()
	at := ann.p().pos
	ann.ask(proto.Chip{From: [3]float64{at[0], at[1] + 1.5, at[2]}, Dir: [3]float64{0, -1, 0}, Reach: 4, Radius: 0.5})
	ann.ask(proto.Travel{To: proto.Grounds})
	ann.ask(proto.Travel{To: proto.Workshop})
	if ann.in != proto.Scene || !s.blocksOf(ann.p().in).Same(w) {
		t.Error("Ann changed the scene, or left it by a door that is none")
	}
	// Who falls out of it is back at its start.
	ann.walk([3]float64{3, -30, 3})
	pass(s, 0.3)
	if ann.p().pos[1] < 0 {
		t.Errorf("Ann is falling at %v", ann.p().pos)
	}
	// She walks out: she is home, and in again only by coming up to it anew.
	ann.ask(proto.Travel{To: proto.Land})
	pass(s, 2)
	ann.hear()
	if ann.in != proto.Land || bob.p().q.scene == nil {
		t.Fatalf("Ann is in %d", ann.in)
	}
	ann.walk([3]float64{home[0][0] + 40, home[0][1], home[0][2]})
	pass(s, 0.3)
	ann.walk(home[0])
	pass(s, 0.3)
	ann.hear()
	if ann.p().in != bob.p().in {
		t.Errorf("Ann came back to %d, and Bob is in %d", ann.p().in, bob.p().in)
	}
	// Or by only waiting at the gold mark, for they may know no better.
	ann.ask(proto.Travel{To: proto.Land})
	ann.walk(home[0])
	pass(s, sceneAgain-1)
	if ann.p().q.scene != nil {
		t.Error("Ann was taken in again at once")
	}
	pass(s, 2)
	ann.hear()
	if ann.p().in != bob.p().in {
		t.Errorf("Ann waits at the way in, in %d", ann.p().in)
	}
	// Bob finds the key: Ann, who is there, has it as well, and both are taken
	// to what is next.
	bob.play()
	pass(s, 0.5)
	ann.hear()
	bob.hear()
	if ann.journalStep() != "t_film" || bob.journalStep() != "t_film" {
		t.Fatalf("Ann is on %q and Bob on %q", ann.journalStep(), bob.journalStep())
	}
	pass(s, 1)
	ann.hear()
	if ann.in != proto.Scene {
		ann.walk(ann.marker.Marks[0])
		pass(s, 0.3)
		ann.hear()
	}
	if c := ann.p().q.scene; c == nil || c.id != "hall_supper" {
		t.Fatalf("Ann is not in the hall: %v, marks %v", c, ann.marker)
	}
	last := ann.scenes[len(ann.scenes)-1]
	if math.Abs(last.Until-last.From-12) > 1e-6 {
		t.Errorf("the film is told as %+v", last)
	}
	ann.ask(proto.Travel{To: proto.Land})
	pass(s, 0.3)
	ann.hear()
	if e, _ := ann.journal.Quest("grand_tour"); e.Step == "t_film" {
		t.Error("Ann has to see it to its end")
	}
}

// No order of events leaves a quest stuck: friends do whatever comes to mind,
// what makes sense and what does not, come and go, and the server restarts;
// then each of them can still finish.
func TestNoOrderOfEventsSticks(t *testing.T) {
	t.Parallel()
	seeds := 6
	if testing.Short() {
		seeds = 2
	}
	for seed := range uint64(seeds) {
		t.Run(fmt.Sprint(seed), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 462))
			s := questServer(t, 3)
			rs := []*robot{newRobot(t, s, "Ann"), newRobot(t, s, "Bob"), newRobot(t, s, "Cat")}
			for range 2500 {
				o := rs[r.IntN(len(rs))]
				switch r.IntN(60) {
				case 0:
					s.Leave(o.who)
					o.enter(s)
				case 1:
					if r.IntN(12) == 0 {
						s = again(t, s)
						for _, x := range rs {
							x.enter(s)
						}
					}
				default:
					if r.IntN(3) == 0 {
						o.play()
					} else {
						o.ask(whatever(r, s, o, rs))
					}
				}
				if r.IntN(3) == 0 {
					s.Tick(r.Float64() * 0.4)
				}
				if r.IntN(200) == 0 {
					pass(s, r.Float64()*200)
				}
				for _, x := range rs {
					x.hear()
				}
			}
			for _, o := range rs {
				if j := o.p().journal; !s.quests.Mend(j).Equal(j) {
					t.Errorf("a journal that is not right: %+v", j)
				}
				o.ask(proto.PartyAct{Act: proto.PartyLeave})
			}
			for _, o := range rs {
				o.finish("late_book", 3000, rs...)
				o.finish("grand_tour", 8000, rs...)
				if n := o.p().kit.Essence; n != 15 {
					t.Errorf("%s has %d essence from two quests, want 15", o.name, n)
				}
			}
		})
	}
}

// whatever is a request that may make sense or not.
func whatever(r *rand.Rand, s *Server, o *robot, rs []*robot) proto.Request {
	some := func(l []string) string { return l[r.IntN(len(l))] }
	quests := []string{"late_book", "grand_tour", "grand_tour", "none", ""}
	q := s.quests.Quest(some(quests[:3]))
	pr := q.Props[r.IntN(len(q.Props))]
	tk := q.Talks[r.IntN(len(q.Talks))]
	p := o.p()
	at := p.pos
	switch r.IntN(12) {
	case 0:
		return proto.QuestAct{Act: 1 + r.IntN(4), Quest: some(quests), Who: r.IntN(5)}
	case 1:
		return proto.TalkAct{Act: 1 + r.IntN(3), Who: some([]string{"pip", "librarian", "cook", "old_keeper"}), Quest: q.ID, Talk: tk.ID, Choice: some([]string{"soup", "nap", "which", "no_mountain", ""})}
	case 2, 3, 4:
		return proto.PropAct{Act: 1 + r.IntN(3), Quest: q.ID, Prop: some([]string{pr.ID, pr.ID, "pip"}), Spot: r.IntN(len(pr.Spots) + 2), At: at}
	case 5, 6:
		// To one of the things, or some way off.
		for t, x := range o.props {
			if t.quest == q.ID {
				at = x.Pos
				break
			}
		}
		return proto.Moved{Pos: [3]float64{at[0] + r.Float64()*4 - 2, at[1], at[2] + r.Float64()*4 - 2}}
	case 7:
		if len(o.marker.Marks) > 0 {
			at = o.marker.Marks[0]
		}
		return proto.Moved{Pos: at}
	case 8:
		if r.IntN(4) > 0 {
			return proto.Roll{}
		}
		return proto.Travel{To: r.IntN(6)}
	case 9:
		return proto.PartyAct{Act: 1 + r.IntN(3), Who: rs[r.IntN(len(rs))].who}
	case 10:
		if r.IntN(2) == 0 {
			return proto.SetWeapon{Family: progress.Type(r.IntN(6) - 1)}
		}
		return proto.Strike{Skill: r.IntN(5), Yaw: r.Float64() * 6, Draw: r.IntN(2000)}
	}
	return proto.Stance{Fighting: r.IntN(3) > 0}
}

// One who goes along on the step they are on already keeps what they did of it.
func TestGoingAlongLosesNothing(t *testing.T) {
	t.Parallel()
	s := questServer(t, 2)
	ann, bob := newRobot(t, s, "Ann"), newRobot(t, s, "Bob")
	befriend(ann, bob)
	ann.onStep("grand_tour", "t_find")
	bob.onStep("grand_tour", "t_find")
	e, _ := bob.p().journal.Quest("grand_tour")
	e.Count, e.Marks = 1, []string{"sock_2"}
	bob.p().journal = bob.p().journal.With(e)
	bob.ask(proto.QuestAct{Act: proto.QuestJoin, Quest: "grand_tour", Who: ann.who})
	if got, _ := bob.p().journal.Quest("grand_tour"); got.Count != 1 || bob.noted(proto.NoteQuestJoined) != 1 {
		t.Errorf("Bob is on %+v, and joined %d times", got, bob.noted(proto.NoteQuestJoined))
	}
}
