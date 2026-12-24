package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// lesson5 puts a keeper in the last lesson, on one of its steps.
func lesson5(t *testing.T, step string) (*Server, *player) {
	t.Helper()
	s := newServer(t, 1)
	return s, inLesson(t, s, newRobot(t, s, "Ada"), step)
}

func inLesson(t *testing.T, s *Server, r *robot, step string, friends ...*robot) *player {
	t.Helper()
	q := s.questBook().Quest("better_together")
	s.Leave(r.who)
	if _, err := s.SkipToStep(r.who, s.questBook(), q.ID, q.Step(step)+1); err != nil {
		t.Fatal(err)
	}
	r.enter(s)
	if len(friends) > 0 {
		befriend(append(friends, r)...)
	}
	p := r.p()
	v, ok := s.current(p)
	if !ok {
		t.Fatal("no step to look at")
	}
	s.enterScene(p, v, v.q.SceneOf(v.i))
	pass(s, 0.3)
	return p
}

func onStep(t *testing.T, s *Server, p *player, want string) {
	t.Helper()
	if v, ok := s.current(p); !ok || v.s.ID != want {
		t.Fatalf("on step %+v (%v), not %s", v.s, ok, want)
	}
}

// Each job of the last lesson lights a pane, and nothing else does.
func TestAJobLightsAPane(t *testing.T) {
	t.Parallel()
	for step, want := range map[string]float64{"meet": 0, "guard": 0, "archer": 0.25, "fire": 0.5, "mend": 0.75, "lantern": 1, "stair": 0} {
		q := quest.Built().Quest("better_together")
		if got := lessonFull(q, q.Step(step)); got != want {
			t.Errorf("%s: %v, not %v", step, got, want)
		}
	}
	s, p := lesson5(t, "fire")
	if l := s.sceneLantern(p.q.scene); l == nil || l.full != 0.5 {
		t.Fatalf("the lantern is %+v", l)
	}
	s.Handle(p.number, proto.HoldKey{On: true})
	pass(s, 2)
	if l := s.sceneLantern(p.q.scene); l.call != nil || l.giant != nil {
		t.Error("half a lantern called him")
	}
}

// The last lesson's lantern is held as in a fight, and the Old Keeper
// himself comes: he waits to be spoken to, listens, and goes home.
func TestTheLessonCallsTheOldKeeper(t *testing.T) {
	t.Parallel()
	s, p := lesson5(t, "lantern")
	for len(p.q.talks) > 0 {
		s.Handle(p.number, proto.TalkAct{Act: proto.TalkEnd, Quest: "better_together", Talk: p.q.talks[0].talk})
	}
	// The key that uses a thing does nothing here.
	s.Handle(p.number, proto.PropAct{Act: proto.PropUse, Quest: "better_together", Prop: "lantern", Spot: 1, At: p.pos})
	onStep(t, s, p, "lantern")
	s.Handle(p.number, proto.HoldKey{On: true})
	pass(s, keyHold-0.2)
	onStep(t, s, p, "lantern")
	pass(s, 0.4)
	onStep(t, s, p, "large")
	c := p.q.scene
	g := s.giantHere(c)
	if g == nil || g.kind != giantVisits || g.said.Alone || g.said.Parts != [4]int{1, 1, 1, 1} {
		t.Fatalf("he is %+v", g)
	}
	if _, ok := s.giantTalks(c); ok {
		t.Error("he is spoken to before he is there")
	}
	pass(s, giantComing+0.2)
	at, ok := s.castAt(p, oldKeeper)
	if !ok || at.in != p.in || math.Abs(flat(at.pos, c.stage.Start.At)-giantSpeaks) > 0.01 || flat(at.pos, g.said.Pos) < 20 {
		t.Fatalf("he is spoken to at %+v (%v), and stands at %v", at, ok, g.said.Pos)
	}
	// He has all the time in the world.
	pass(s, 40)
	if g.said.Phase != proto.OldKeeperStands {
		t.Fatalf("phase %d after a while", g.said.Phase)
	}
	for len(p.q.talks) > 0 {
		s.Handle(p.number, proto.TalkAct{Act: proto.TalkEnd, Quest: "better_together", Talk: p.q.talks[0].talk})
	}
	p.pos = at.pos
	s.Handle(p.number, proto.TalkAct{Act: proto.TalkStart, Who: oldKeeper, Quest: "better_together"})
	s.Handle(p.number, proto.TalkAct{Act: proto.TalkAnswer, Who: oldKeeper, Quest: "better_together", Talk: "hello", Choice: "wave"})
	onStep(t, s, p, "stair")
	pass(s, 1)
	if g.said.Phase != proto.OldKeeperStands {
		t.Fatal("he left in the middle of his own words")
	}
	s.Handle(p.number, proto.TalkAct{Act: proto.TalkAnswer, Who: oldKeeper, Quest: "better_together", Talk: "table", Choice: "who"})
	pass(s, 0.3)
	if g.said.Phase != proto.OldKeeperLeaves {
		t.Fatalf("phase %d after his words", g.said.Phase)
	}
	s.Handle(p.number, proto.TalkAct{Act: proto.TalkEnd, Quest: "better_together", Talk: "who"})
	pass(s, 1)
	if p.q.scene != c {
		t.Fatal("home before he had said goodbye")
	}
	pass(s, giantBye)
	if p.q.scene != nil || p.in != proto.Land {
		t.Error("still in the set piece")
	}
	pass(s, 1)
	for _, l := range s.lanterns {
		if l.scene != nil {
			t.Error("the lesson's lantern is kept")
		}
	}
}

// Who comes back in the middle finds him there again.
func TestTheOldKeeperIsThereForWhoComesBack(t *testing.T) {
	t.Parallel()
	s, p := lesson5(t, "large")
	pass(s, giantComing+0.5)
	if _, ok := s.giantTalks(p.q.scene); !ok {
		t.Error("nobody to talk to")
	}
}

// A friend who comes to the lantern while he is here has called him too.
func TestAFriendWhoComesLateHasCalledHimToo(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	a, b := newRobot(t, s, "Ada"), newRobot(t, s, "Bo")
	p := inLesson(t, s, a, "large")
	pass(s, giantComing+0.5)
	o := inLesson(t, s, b, "lantern", a)
	if o.q.scene != p.q.scene {
		t.Fatal("they are not in one set piece")
	}
	pass(s, 0.5)
	onStep(t, s, o, "large")
}

// His goodbye is still part of the visit. A friend who arrives during it
// has already shared the call and does not have to call him a second time.
func TestAFriendWhoComesDuringTheGoodbyeHasCalledHimToo(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	a, b := newRobot(t, s, "Ada"), newRobot(t, s, "Bo")
	p := inLesson(t, s, a, "large")
	pass(s, giantComing+0.2)
	g := s.giantHere(p.q.scene)
	if g == nil {
		t.Fatal("the Old Keeper did not arrive")
	}
	s.giantPhase(g, proto.OldKeeperLeaves, s.now, giantBye)
	o := inLesson(t, s, b, "lantern", a)
	pass(s, 0.1)
	onStep(t, s, o, "large")
}
