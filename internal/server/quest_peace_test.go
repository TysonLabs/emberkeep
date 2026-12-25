package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// quests' steps that have creatures, of the game's own files.
func fightSteps(t *testing.T) (out [][2]string) {
	t.Helper()
	for _, q := range quest.Written().Quests {
		for i := range q.Steps {
			if len(foesOf(&q.Steps[i])) > 0 {
				out = append(out, [2]string{q.ID, q.Steps[i].ID})
			}
		}
	}
	if len(out) < 10 {
		t.Fatalf("only %d steps have creatures: %v", len(out), out)
	}
	return out
}

// fightOnStep puts keepers at the place of a fight just as its step begins,
// by doing the one before it, as in play.
func fightOnStep(t *testing.T, id, step string, names ...string) (*Server, []*robot) {
	t.Helper()
	s := oldQuestServer(t, len(names))
	s.quests, s.questStages = quest.Written(), nil
	q := s.quests.Quest(id)
	i := q.Step(step)
	var all []*robot
	for _, name := range names {
		r := newRobot(t, s, name)
		s.Leave(r.who)
		if _, err := s.SkipToStep(r.who, s.quests, id, max(i, 1)); err != nil {
			t.Fatal(err)
		}
		all = append(all, r)
	}
	for _, r := range all {
		r.enter(s)
	}
	if len(all) > 1 {
		befriend(all...)
	}
	for _, r := range all {
		p := r.p()
		if v, ok := s.current(p); ok && v.q.SceneOf(i) != "" {
			s.enterScene(p, questView{q: q, i: i, s: &q.Steps[i], e: v.e, of: p}, v.q.SceneOf(i))
		}
	}
	for _, r := range all {
		p := r.p()
		v, ok := s.current(p)
		if !ok {
			t.Fatal("no step to look at")
		}
		p.q.talks = nil
		if v.i < i {
			s.stepDone(p, v, v.e, 0)
		}
		if v, ok = s.current(p); !ok || v.s.ID != step {
			t.Fatalf("on step %+v, not %s", v.s, step)
		}
		at, ok := s.fightPlace(p, v)
		if !ok {
			t.Fatal("the fight is nowhere")
		}
		p.settling = false
		p.pos = s.onFloor(p.in, at.at, 12)
		p.prev = p.pos
		r.hear()
		if len(p.q.talks) == 0 { // F by Pip opens one as well
			s.say(p, q, q.Talks[0].ID, "")
		}
		r.hear()
	}
	return s, all
}

// read ends every talk of a keeper.
func (r *robot) read() {
	r.t.Helper()
	for i := 0; len(r.p().q.talks) > 0; i++ {
		if i > 20 {
			r.t.Fatal("the talks have no end")
		}
		k := r.p().q.talks[0]
		act := proto.TalkAct{Act: proto.TalkEnd, Quest: k.quest, Talk: k.talk}
		if talk, _ := r.s.questBook().Quest(k.quest).Talk(k.talk); len(talk.Offered(r.p().journal)) > 0 {
			act.Act, act.Choice = proto.TalkAnswer, talk.Offered(r.p().journal)[0].ID
		}
		r.ask(act)
	}
	r.talk = nil
}

// watched is what creatures did while somebody looked on.
type watched struct{ came, moved, wound, hurt int }

func (r *robot) watch(seconds float64) (w watched) {
	ofQuest := func(id int) bool { // and not a ward's, which stand in their yard
		return slices.ContainsFunc(r.s.things, func(t *thing) bool { return t.id == id && t.run != nil && t.run.quest != nil })
	}
	for range int(math.Round(seconds * 10)) {
		r.s.Tick(0.1)
		for _, e := range r.s.Events(r.who) {
			switch e := e.(type) {
			case proto.Thing:
				if ofQuest(e.ID) {
					w.came++
				}
			case proto.ThingMoved:
				w.moved++
			case proto.WindUp:
				w.wound++
			case proto.PlayerHurt:
				if e.Who == r.who {
					w.hurt++
				}
			}
		}
	}
	return w
}

// The owner was attacked while Pip was still talking (#501). On every step
// with creatures nobody comes out while its first words are read, and then
// they do.
func TestCreaturesWaitForTheTalk(t *testing.T) {
	t.Parallel()
	for _, at := range fightSteps(t) {
		t.Run(at[0]+"/"+at[1], func(t *testing.T) {
			t.Parallel()
			s, all := fightOnStep(t, at[0], at[1], "Ann")
			ann := all[0]
			if w := ann.watch(40); w != (watched{}) {
				t.Fatalf("while they read: %+v", w)
			}
			ann.read()
			if w := ann.watch(1); w != (watched{}) {
				t.Errorf("with no breath after the talk: %+v", w)
			}
			if s.quests.Quest(at[0]).Steps[s.quests.Quest(at[0]).Step(at[1])].Order != nil {
				return // they come after a right one
			}
			if w := ann.watch(20); w.came == 0 {
				t.Error("nobody came after the talk")
			}
		})
	}
}

// A talk that opens in the middle of a fight stops it where it is, and what
// was winding up is taken back.
func TestATalkStopsTheFight(t *testing.T) {
	t.Parallel()
	for _, at := range [][2]string{{"small_fire", "swing"}, {"small_fire", "last"}, {"burn_the_soup", "newts"}, {"until_a_spoon", "warm_beds"}, {"hide_and_seek", "splat"}} {
		t.Run(at[0]+"/"+at[1], func(t *testing.T) {
			t.Parallel()
			s, all := fightOnStep(t, at[0], at[1], "Ann")
			ann := all[0]
			ann.read()
			p := ann.p()
			winding := func() bool {
				r := s.questFightOf(p)
				for _, f := range r.foes {
					if f.brain.winding() {
						return true
					}
				}
				return false
			}
			for i := 0; s.questFightOf(p) == nil || !winding(); i++ {
				if i > 600 {
					t.Fatal("nobody attacks")
				}
				s.Tick(0.05)
			}
			ann.hear()
			q := s.quests.Quest(at[0])
			s.say(p, q, q.Talks[0].ID, "")
			// One mud ball may be in the air: it lands, and hurts nobody.
			if w := ann.watch(3); w.hurt+w.came > 0 {
				t.Errorf("as the talk opened: %+v", w)
			}
			if w := ann.watch(30); w != (watched{}) {
				t.Errorf("while they read: %+v", w)
			}
			ann.read()
			if w := ann.watch(1.2); w != (watched{}) {
				t.Errorf("with no breath after the talk: %+v", w)
			}
			if w := ann.watch(25); w.wound == 0 || w.hurt == 0 {
				t.Errorf("the fight did not go on: %+v", w)
			}
		})
	}
}

// A talk nobody ever ends holds a fight up for some minutes, and not for ever;
// nor can it be opened again and again.
func TestATalkIsNoShieldForEver(t *testing.T) {
	t.Parallel()
	s, all := fightOnStep(t, "small_fire", "last", "Ann")
	ann := all[0]
	again := func(seconds float64) (w watched) {
		q := s.quests.Quest("small_fire")
		for range int(seconds) {
			if len(ann.p().q.talks) == 0 {
				s.say(ann.p(), q, q.Talks[0].ID, "")
			}
			n := ann.watch(1)
			w.came, w.wound, w.hurt = w.came+n.came, w.wound+n.wound, w.hurt+n.hurt
		}
		return w
	}
	if w := again(peaceAlone - 10); w != (watched{}) {
		t.Fatalf("while they read: %+v", w)
	}
	if w := again(60); w.came == 0 || w.hurt == 0 {
		t.Errorf("five minutes on nothing came: %+v", w)
	}
	// A quest creature takes nothing for good: they get up again.
	ann.read()
	ann.watch(15)
	if ann.p().down {
		t.Error("they stay down")
	}
}

// In a party one keeper's talk stops nothing for the others: they are gone
// for, and the one who reads is let be, for a while.
func TestOnesTalkDoesNotStopTheOthers(t *testing.T) {
	t.Parallel()
	s, all := fightOnStep(t, "small_fire", "swing", "Ann", "Bob")
	ann, bob := all[0], all[1]
	bob.read()
	hurt := map[int]int{}
	pass := func(seconds float64) {
		clear(hurt)
		for range int(seconds * 10) {
			s.Tick(0.1)
			for _, e := range s.Events(bob.who) {
				if e, ok := e.(proto.PlayerHurt); ok {
					hurt[e.Who]++
				}
			}
		}
	}
	pass(peaceParty - 5)
	if hurt[bob.who] == 0 || hurt[ann.who] != 0 {
		t.Fatalf("while Ann reads, Bob was hit %d times and Ann %d", hurt[bob.who], hurt[ann.who])
	}
	pass(30)
	if hurt[ann.who] == 0 {
		t.Error("a talk is a shield for ever")
	}
	// It comes back slowly.
	ann.read()
	r := s.questFightOf(ann.p())
	was := r.peace.each[ann.p()]
	pass(20)
	if got := r.peace.each[ann.p()]; got > was-3 || got < was-6 {
		t.Errorf("after 20 s without a talk %v s of %v are used", got, was)
	}
}

// The pages of a reward are read in peace as well, until the game says that
// they are over.
func TestThePagesOfARewardAreReadInPeace(t *testing.T) {
	t.Parallel()
	s, all := fightOnStep(t, "small_fire", "swing", "Ann")
	ann := all[0]
	ann.read()
	s.prizeShown(ann.p(), "late_book")
	if w := ann.watch(prizeFor - 5); w != (watched{}) {
		t.Fatalf("while they look at it: %+v", w)
	}
	ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: "small_fire"}) // of another quest
	if ann.p().q.prize == "" {
		t.Fatal("the end of another quest closed it")
	}
	ann.ask(proto.TalkAct{Act: proto.TalkEnd, Quest: "late_book"})
	if w := ann.watch(1); w != (watched{}) {
		t.Errorf("with no breath after it: %+v", w)
	}
	if w := ann.watch(20); w.came == 0 || w.hurt == 0 {
		t.Errorf("nobody came after it: %+v", w)
	}
}

// In a ward of the Keep a keeper who reads is not gone for and not hurt, for
// a while. In a dungeon and in Sparring a talk is no shield at all.
func TestAWardLetsOneWhoReadsBe(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 1)
	ann := join(t, s, "Ann")
	kw := wardNamed(t, s, "Garden Ward")
	stepTo(s, ann, wardSpot(t, s, kw, true, 3, 40, 15))
	p := s.at(ann.who)
	p.q.talks, p.q.talkAt = []questTalk{{"late_book", "hello", "pip"}}, s.now
	hurts := func(seconds float64) (n int) {
		for range int(seconds * 10) {
			s.Tick(0.1)
			for _, e := range s.Events(ann.who) {
				if _, ok := e.(proto.PlayerHurt); ok {
					n++
				}
			}
		}
		return n
	}
	if n := hurts(40); n != 0 || kw.run == nil {
		t.Fatalf("hurt %d times while they read (awake: %v)", n, kw.run != nil)
	}
	for _, f := range kw.run.foes {
		if f.brain.target == p {
			t.Error("a creature is after them")
		}
	}
	if s.inPeace(&run{players: []*player{p}}, p) || s.inPeace(&run{players: []*player{p}, delve: &delve{}}, p) {
		t.Error("a talk is a shield in Sparring or in a dungeon")
	}
	p.q.talks = nil
	if hurts(30) == 0 {
		t.Error("the ward has forgotten them")
	}
}
