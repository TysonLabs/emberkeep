package questcheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// stage gives the world a place is in: the land, the grounds, a dungeon or
// the quest's scene. A keeper walks between places of one world only.
func stage(p quest.Place) string {
	switch p.In {
	case quest.InGrounds, quest.InScene:
		return p.In
	case quest.InDungeon:
		return p.In + " " + p.ID
	}
	return "the land"
}

// cast checks that each of the cast has a body, and where they are when no
// quest moves them.
func (c *checker) cast() {
	c.q = &quest.Quest{ID: strings.TrimSuffix(quest.CastFile, ".json")}
	for i, m := range c.book.Cast.Members {
		if b := c.known.Bodies; b != nil && b.Figure(m.Model) == nil {
			c.bad(fmt.Sprintf("cast[%d].model", i+1), "there is no figure %q (data/castmodel/figures)", m.Model)
		}
		if m.Place != nil {
			c.look(fmt.Sprintf("cast[%d].place", i+1), *m.Place, false)
		}
	}
}

// look checks one place, and gives where it comes to. scene says whether
// the quest has a set piece.
func (c *checker) look(at string, p quest.Place, scene bool) quest.Place {
	if p.Near != "" {
		to, ok := c.book.Cast.Settle(p)
		if !ok {
			c.bad(at, "%q has no place in cast.json, so nobody can find them", p.Near)
		}
		return to
	}
	if p.In == quest.InDungeon {
		c.in(at+".id", "dungeon", p.ID, c.known.Dungeons)
	}
	if p.In == quest.InScene && !scene {
		c.bad(at, "it is in the quest's scene, and no step of the quest is in one (scene, or in)")
	}
	if c.known.Ground != nil {
		if wrong, advice := c.known.Ground.Look(p); wrong != "" {
			if advice {
				c.advise(at, "%s", wrong)
			} else {
				c.bad(at, "%s", wrong)
			}
		}
	}
	return p
}

// places checks where everything of a quest is.
func (c *checker) places() {
	q := c.q
	scene := false
	for _, s := range q.Steps {
		scene = scene || s.Scene != nil || s.In != ""
	}
	look := func(at string, p quest.Place) quest.Place { return c.look(at, p, scene) }
	who := func(at, id string, step int) {
		if step >= 0 && q.SceneOf(step) != "" {
			return // a set piece shows whoever its step is about
		}
		if step >= 0 && slices.ContainsFunc(q.Steps[step].People, func(p quest.Person) bool { return p.Who == id && p.At != nil }) {
			return // the step says where
		}
		if _, ok := c.book.Cast.Settle(quest.Place{Near: id}); !ok {
			c.bad(at, "%q has no place in cast.json, so nobody can find them", id)
		}
	}
	who("giver", q.OfferedBy(quest.Journal{}), -1)
	_, used := wanted(q)
	for i, p := range q.Props {
		for j, s := range p.Spots {
			at := fmt.Sprintf("props[%d].spots[%d]", i+1, j+1)
			// The Keep's own things are where they are, on a stand or in a
			// wall, and nobody walks to what is only to be seen.
			if p.Keep == "" && used[p.ID] {
				look(at+".place", s.Place)
			}
			if s.Behind != nil {
				look(at+".behind", *s.Behind)
			}
			for n, o := range p.Spots[:j] {
				if same(o.Place, s.Place) {
					c.bad(at, "it is in the same place as spot %d", n+1)
				}
			}
		}
	}
	for i, s := range q.Steps {
		at := fmt.Sprintf("steps[%d]", i+1)
		if s.Marker != nil {
			look(at+".marker", *s.Marker)
		}
		if s.Home != nil && s.Home.Marker != nil {
			look(at+".home.marker", *s.Home.Marker)
		}
		for j, p := range s.People {
			if p.At != nil {
				look(fmt.Sprintf("%s.people[%d].at", at, j+1), *p.At)
			}
		}
		path := func(at string, ps []quest.Place) {
			for j, p := range ps {
				to := look(fmt.Sprintf("%s.path[%d]", at, j+1), p)
				if j > 0 {
					if from, _ := c.book.Cast.Settle(ps[j-1]); stage(from) != stage(to) {
						c.bad(fmt.Sprintf("%s.path[%d]", at, j+1), "the path goes from %s to %s, and nobody walks between them", stage(from), stage(to))
					}
				}
			}
		}
		switch {
		case s.Talk != nil:
			who(at+".talk.who", s.Talk.Who, i)
		case s.Choose != nil:
			who(at+".choose.who", s.Choose.Who, i)
		case s.Go != nil:
			look(at+".go.to", s.Go.To)
			for j, p := range s.Go.Any {
				look(fmt.Sprintf("%s.go.any[%d]", at, j+1), p)
			}
			for j, p := range s.Go.Through {
				look(fmt.Sprintf("%s.go.through[%d]", at, j+1), p)
			}
		case s.Carry != nil:
			look(at+".carry.to", s.Carry.To)
		case s.Match != nil:
			for j, p := range s.Match.Pairs {
				look(fmt.Sprintf("%s.match.pairs[%d].to", at, j+1), p.To)
			}
		case s.Defeat != nil:
			look(at+".defeat.at", s.Defeat.At)
			for j, p := range s.Defeat.Also {
				look(fmt.Sprintf("%s.defeat.also[%d]", at, j+1), p)
			}
		case s.Protect != nil:
			look(at+".protect.at", s.Protect.At)
		case s.Follow != nil:
			path(at+".follow", s.Follow.Path)
		case s.Chase != nil:
			path(at+".chase", s.Chase.Path)
		case s.Scene != nil && s.Scene.At != nil:
			look(at+".scene.at", *s.Scene.At)
		}
	}
}

func same(a, b quest.Place) bool {
	if a.In != b.In || a.ID != b.ID || a.Near != b.Near || (a.At == nil) != (b.At == nil) {
		return false
	}
	return a.At == nil || *a.At == *b.At
}
