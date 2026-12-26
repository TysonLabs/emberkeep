package quest

import (
	"fmt"
	"slices"
	"unicode/utf8"
)

// What a quest file says about scenes, fights, order and rewards since 2.4
// (#462, #468): group C of docs/quests/needs-2.4.md owns this file.

// StageDoor is a box of a set piece's blocks that is air for a keeper once
// thing Spot of Prop is done in their journal, or in place of a thing the first
// Turn turns of the creatures are calm (Scene.Waves). The server works it out
// from the journal and tells them the blocks, so no message is about a door.
type StageDoor struct {
	From [3]int `json:"from"`
	To   [3]int `json:"to"`
	Prop string `json:"prop,omitempty"`
	Spot int    `json:"spot,omitempty"`
	Turn int    `json:"turn,omitempty"`
}

// StageLink puts a keeper who walks into a box of a set piece at To: a stair
// that goes down and comes out at the top.
type StageLink struct {
	In  [2][3]int  `json:"in"` // the lowest and the highest block of the box
	To  [3]float64 `json:"to"`
	Yaw float64    `json:"yaw,omitempty"`
}

// StageStart is where keepers come in from a step of their quest on.
type StageStart struct {
	Step string     `json:"step"`
	At   [3]float64 `json:"at"`
	Yaw  float64    `json:"yaw,omitempty"`
}

// StageTold is what the whole server sees and hears as a step that takes
// place in the set piece, and has tell_all, is done (Step.TellAll).
type StageTold struct {
	// Line is what every keeper reads.
	Line string `json:"line"`
	// Cue is a sound event of the game, heard from At, and Lasts the sound
	// that place has from then on, which nobody heard before.
	Cue   string `json:"cue,omitempty"`
	Lasts string `json:"lasts,omitempty"`
	// At is where a ring of gold light goes out from, as a place in the Keep.
	At *[3]float64 `json:"at,omitempty"`
}

// maxTold is the most characters of a StageTold's Line.
const maxTold = 80

// scenesLacks is what group C has still to build: nothing.
var scenesLacks []lack

// Turns gives the creatures of a set piece in the turns they come up in
// (Scene.Waves), one for each creature. As many kinds as turns are a turn
// each; else they are shared out in their order, the first turns having one
// more. How many more come for a friend is on the last of its kind.
func (c *Scene) Turns() [][]Foe {
	var each []Foe
	var groups [][]Foe
	for _, f := range c.Foes {
		one := OneByOne(f)
		each, groups = append(each, one...), append(groups, one)
	}
	switch {
	case len(each) == 0:
		return nil
	case c.Waves <= 1:
		return [][]Foe{each}
	case len(groups) == c.Waves:
		return groups
	}
	var out [][]Foe
	for left := min(c.Waves, len(each)); left > 0; left-- {
		n := (len(each) + left - 1) / left
		out, each = append(out, each[:n:n]), each[n:]
	}
	return out
}

// TurnDone gives how many of a scene's creatures its first turns have.
func (c *Scene) TurnDone(turns int) (n int) {
	all := c.Turns()
	for _, w := range all[:min(turns, len(all))] {
		n += len(w)
	}
	return n
}

// OneByOne gives a foe as one for each creature. The last has how many more
// come for a friend.
func OneByOne(f Foe) []Foe {
	out := make([]Foe, 0, f.Count)
	for i := range f.Count {
		one := f
		one.Count, one.Friends = 1, 0
		if i == f.Count-1 {
			one.Friends = f.Friends
		}
		out = append(out, one)
	}
	return out
}

// Is says whether a blow of a weapon's skill, drawn so far, is the one that is
// asked for.
func (h *Hit) Is(weapon string, skill int, drawn float64) bool {
	return (h.Weapon == "" || h.Weapon == weapon) && (h.Skill == nil || *h.Skill == skill) && drawn >= h.Draw-1e-9
}

// HealthTimes gives how many times the health of its kind a foe has: under 1
// for one that lets go at a touch.
func (f Foe) HealthTimes() float64 {
	if f.Tough == 0 {
		return 1
	}
	return f.Tough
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
		if !slices.Contains(anyKinds, s.Kind) {
			f.bad(at+".any_order", "a %s step cannot be half done while another is: one of %v can", s.Kind, anyKinds)
		}
	}
	if s.Own && len(s.foes()) > 0 {
		f.bad(at+".own", "a fight is everybody's")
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
	if t := s.Told; t != nil {
		if n := utf8.RuneCountInString(t.Line); n < 1 || n > maxTold {
			f.bad("told.line", "%d characters are not from 1 to %d", n, maxTold)
		}
	}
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
		if d.Turn != 0 {
			f.count(at+".turn", d.Turn, 1, 6)
			if d.Prop != "" || d.Spot != 0 {
				f.bad(at, "a door opens by a thing or by a turn, not by both")
			}
			continue
		}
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

// AsksSkill gives the place of the skill that a step asks for with a weapon,
// or 0 for none: that skill is on the fighting bar for as long (#606).
func (s *Step) AsksSkill(weapon string) int {
	var h *Hit
	switch {
	case s == nil:
	case s.Use != nil:
		h = s.Use.Hit
	case s.Scene != nil:
		h = s.Scene.Hit
	}
	if h == nil || h.Skill == nil || h.Weapon != "" && h.Weapon != weapon {
		return 0
	}
	return *h.Skill
}

// AskedSkill finds the skill required by an open step in the keeper's
// journal. Changing which quest is tracked leaves the other steps open.
func (j Journal) AskedSkill(b *Book, weapon string) int {
	for _, e := range j.Quests {
		if e.Done {
			continue
		}
		if q := b.Quest(e.ID); q != nil {
			for _, i := range q.Opened(e) {
				if n := q.Steps[i].AsksSkill(weapon); n != 0 {
					return n
				}
			}
		}
	}
	return 0
}
