package quest

import "fmt"

// What a quest file says about scenes, fights, order and rewards since 2.4
// (#462, #468): group C of docs/quests/needs-2.4.md owns this file.

// StageDoor is a box of a set piece's blocks that is air for a keeper once
// thing Spot of Prop is done in their journal. Game and server both work it
// out from the journal, so no message tells of it.
type StageDoor struct {
	From [3]int `json:"from"`
	To   [3]int `json:"to"`
	Prop string `json:"prop"`
	Spot int    `json:"spot"`
}

// StageLink puts a keeper who walks into a box of a set piece at To: a stair
// that goes down and comes out at the top.
type StageLink struct {
	In  [2][3]int  `json:"in"` // the lowest and the highest block of the box
	To  [3]float64 `json:"to"`
	Yaw float64    `json:"yaw,omitempty"`
}

// scenesLacks is what group C has still to build.
var scenesLacks = []lack{
	{"own", step(func(s *Step) bool { return s.Own })},
	{"any_order", step(func(s *Step) bool { return s.AnyOrder != "" })},
	{"tell_all", step(func(s *Step) bool { return s.TellAll })},
	{"defeat.also", step(func(s *Step) bool { return s.Defeat != nil && len(s.Defeat.Also) > 0 })},
	{"order.keeps", step(func(s *Step) bool { return s.Order != nil && s.Order.Keeps })},
	{"order.foes", step(func(s *Step) bool { return s.Order != nil && len(s.Order.Foes) > 0 })},
	{"scene.waves", step(func(s *Step) bool { return s.Scene != nil && s.Scene.Waves > 0 })},
	{"scene.hit", step(func(s *Step) bool { return s.Scene != nil && s.Scene.Hit != nil })},
	{"a foe's friends", step(func(s *Step) bool {
		for _, e := range s.foes() {
			if e.Friends > 0 {
				return true
			}
		}
		return false
	})},
}

// foes gives the creatures of a step.
func (s *Step) foes() []Foe {
	switch {
	case s.Defeat != nil:
		return s.Defeat.Foes
	case s.Scene != nil:
		return s.Scene.Foes
	case s.Order != nil:
		return s.Order.Foes
	}
	return nil
}

func (q *Quest) checkScenes(f *faults, at string, i int) {
	s := q.Steps[i]
	if s.AnyOrder != "" {
		f.id(at+".any_order", s.AnyOrder)
		if (i == 0 || q.Steps[i-1].AnyOrder != s.AnyOrder) && (i+1 == len(q.Steps) || q.Steps[i+1].AnyOrder != s.AnyOrder) {
			f.bad(at+".any_order", "%q is one step only, and the steps of a group follow each other", s.AnyOrder)
		}
	}
	if d := s.Defeat; d != nil {
		f.count(at+".defeat.also", len(d.Also), 0, 4)
	}
	if o := s.Order; o != nil && len(o.Foes) > 0 {
		foes(f, at+".order.foes", o.Foes)
	}
	if c := s.Scene; c != nil {
		f.count(at+".scene.waves", c.Waves, 0, 6)
		if (c.Waves > 0 || c.Hit != nil) && len(c.Foes) == 0 {
			f.bad(at+".scene", "waves and hit are for a scene with foes")
		}
		if c.Hit != nil {
			c.Hit.check(f, at+".scene.hit")
		}
	}
}

func (s *Stage) checkMore(f *faults) {
	box := func(at string, from, to [3]int) {
		for k := range 3 {
			f.count(fmt.Sprintf("%s: from[%d]", at, k+1), from[k], 0, s.Size[k]-1)
			f.count(fmt.Sprintf("%s: to[%d]", at, k+1), to[k], from[k], s.Size[k]-1)
		}
	}
	if s.Hour != nil && !(*s.Hour >= 0 && *s.Hour < 24) {
		f.bad("hour", "%v is not from 0 to 24", *s.Hour)
	}
	for i, d := range s.Doors {
		at := fmt.Sprintf("doors[%d]", i+1)
		box(at, d.From, d.To)
		f.id(at+".prop", d.Prop)
		f.count(at+".spot", d.Spot, 1, MaxMarks)
	}
	for i, l := range s.Links {
		at := fmt.Sprintf("links[%d]", i+1)
		box(at+".in", l.In[0], l.In[1])
		if !s.Holds(l.To) {
			f.bad(at+".to", "%v is outside the scene", l.To)
		}
	}
}
