package server

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// atTheWeed puts friends in the Gardener's garden, before the Very Rude Weed.
func atTheWeed(t *testing.T, names ...string) (*Server, []*robot) {
	t.Helper()
	s := newServer(t, len(names))
	book := s.questBook()
	q := book.Quest("polite_weeds")
	var rs []*robot
	for _, n := range names {
		r := newRobot(t, s, n)
		s.Leave(r.who)
		if _, err := s.SkipToStep(r.who, book, q.ID, q.Step("rude")+1); err != nil {
			t.Fatal(err)
		}
		r.enter(s)
		rs = append(rs, r)
	}
	for _, r := range rs[1:] {
		befriend(rs[0], r)
	}
	for range 20 {
		for _, r := range rs {
			if r.in != proto.Scene && len(r.marker.Marks) > 0 {
				r.walk(r.marker.Marks[0])
			}
		}
		pass(s, 0.3)
		for _, r := range rs {
			r.hear()
			if r.talk != nil {
				r.play()
			}
		}
	}
	for _, r := range rs {
		if r.in != proto.Scene || s.questFightOf(r.p()) == nil || len(s.questFightOf(r.p()).foes) != 1 {
			t.Fatalf("%s is in %d, with no weed", r.name, r.in)
		}
	}
	return s, rs
}

// tea puts a teapot down at a place, as if the keeper had thrown it there.
func tea(s *Server, p *player, at [3]float64) *spot {
	w := combat.Of(progress.HerbSatchel)
	sk := w.Pick(1)
	return &spot{in: p.in, by: p, skill: sk, n: 1, family: progress.HerbSatchel, at: at, from: s.now, until: s.now + 5}
}

// A thirsty flower in a healing circle is glad, once, and each takes a share
// of the weed's bad mood; the last one ends the fight.
func TestAFightIsWonByBeingKind(t *testing.T) {
	t.Parallel()
	s, rs := atTheWeed(t, "Ann", "Bob")
	ann, bob := rs[0], rs[1]
	weed := s.questFightOf(ann.p()).foes[0]
	if weed.most < 200 {
		t.Errorf("the weed has %d health", weed.most)
	}
	for _, r := range rs {
		if r.p().char.Hand != progress.HerbSatchel {
			t.Errorf("%s holds %v", r.name, r.p().char.Hand)
		}
	}
	flowers := func(r *robot) (at map[int]proto.QuestProp) {
		at = map[int]proto.QuestProp{}
		for k, p := range r.props {
			if k.prop == "thirsty" {
				at[k.spot] = p
			}
		}
		return at
	}
	if n := len(flowers(ann)); n != 4 {
		t.Fatalf("Ann sees %d thirsty flowers", n)
	}
	m := s.questFightOf(ann.p()).mendsOf()
	// A circle beside it all does nothing, nor does one that heals nobody.
	s.mendThings(tea(s, ann.p(), ann.p().pos), s.now)
	cloud := tea(s, ann.p(), flowers(ann)[1].Pos)
	cloud.skill = combat.Of(progress.HerbSatchel).Pick(3)
	s.mendThings(cloud, s.now)
	if weed.health != weed.most {
		t.Fatalf("the weed has %d of %d", weed.health, weed.most)
	}
	s.mendThings(tea(s, ann.p(), flowers(ann)[1].Pos), s.now)
	s.mendThings(tea(s, bob.p(), flowers(ann)[1].Pos), s.now) // the same one again
	if lost := float64(weed.most-weed.health) / float64(weed.most); lost < m.Share || lost > m.Share+0.01 {
		t.Errorf("one flower took %.2f of its mood, want %.2f", lost, m.Share)
	}
	pass(s, 0.3)
	for _, r := range rs {
		r.hear()
		if n := len(r.marker.Marks); n != 3 {
			t.Errorf("%s has %d marks, want the three flowers left", r.name, n)
		}
		if f := flowers(r); f[1].State != proto.PropDone || f[2].State != proto.PropHere {
			t.Errorf("%s sees the flowers as %+v", r.name, f)
		}
		if r.talk != nil {
			t.Errorf("%s was told %+v before half of it was gone", r.name, r.talk)
		}
	}
	s.mendThings(tea(s, bob.p(), flowers(ann)[2].Pos), s.now)
	pass(s, 0.3)
	for _, r := range rs {
		r.hear()
		if r.talk == nil || r.talk.Talk != "my_face" || !r.talk.Small {
			t.Errorf("at half %s hears %+v", r.name, r.talk)
		}
		r.talk = nil
	}
	s.mendThings(tea(s, ann.p(), flowers(ann)[3].Pos), s.now)
	pass(s, 0.3)
	for _, r := range rs {
		if r.hear(); r.stepIn("polite_weeds") != "rude" {
			t.Errorf("%s is done after three of the four flowers", r.name)
		}
	}
	s.mendThings(tea(s, bob.p(), flowers(ann)[4].Pos), s.now)
	pass(s, 1)
	for _, r := range rs {
		r.hear()
		if e, _ := r.journal.Quest("polite_weeds"); e.Step != "nicely" {
			t.Errorf("%s is on %q", r.name, e.Step)
		}
	}
}

// The weed is not standing about beside itself while it is cross, and is
// there to talk to after.
func TestWhoIsCrossIsNotAlsoThere(t *testing.T) {
	t.Parallel()
	s, rs := atTheWeed(t, "Ann")
	ann := rs[0]
	if ann.cast["rude_weed"].Shown || !ann.cast["gardener"].Shown {
		t.Errorf("in the fight Ann sees %+v", ann.cast)
	}
	ann.beat()
	pass(s, 1)
	ann.hear()
	if c := ann.cast["rude_weed"]; !c.Shown || !c.Awake {
		t.Errorf("after it Ann sees the weed as %+v", c)
	}
}
