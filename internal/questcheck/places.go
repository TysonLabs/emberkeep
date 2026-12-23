package questcheck

import (
	"fmt"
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

// Settle gives the place a place comes to: near someone is where they are,
// by the cast file. ok is false when they have no place.
func Settle(c *quest.Cast, p quest.Place) (at quest.Place, ok bool) {
	within := p.Within
	for range len(c.Members) + 1 {
		if p.Near == "" {
			if within > 0 {
				p.Within = within
			}
			return p, true
		}
		m, is := c.Member(p.Near)
		if !is || m.Place == nil {
			return p, false
		}
		p = *m.Place
	}
	return p, false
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
		to, ok := Settle(c.book.Cast, p)
		if !ok {
			c.bad(at, "%q has no place in cast.json, so nobody can find them", p.Near)
		}
		return to
	}
	if p.In == quest.InDungeon {
		c.in(at+".id", "dungeon", p.ID, c.known.Dungeons)
	}
	if p.In == quest.InScene && !scene {
		c.bad(at, "it is in the quest's scene, and the quest has no scene step")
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
		scene = scene || s.Scene != nil
	}
	look := func(at string, p quest.Place) quest.Place { return c.look(at, p, scene) }
	who := func(at, id string) {
		if _, ok := Settle(c.book.Cast, quest.Place{Near: id}); !ok {
			c.bad(at, "%q has no place in cast.json, so nobody can find them", id)
		}
	}
	who("giver", q.Giver)
	for i, p := range q.Props {
		for j, s := range p.Spots {
			at := fmt.Sprintf("props[%d].spots[%d]", i+1, j+1)
			look(at+".place", s.Place)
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
		path := func(at string, ps []quest.Place) {
			for j, p := range ps {
				to := look(fmt.Sprintf("%s.path[%d]", at, j+1), p)
				if j > 0 {
					if from, _ := Settle(c.book.Cast, ps[j-1]); stage(from) != stage(to) {
						c.bad(fmt.Sprintf("%s.path[%d]", at, j+1), "the path goes from %s to %s, and nobody walks between them", stage(from), stage(to))
					}
				}
			}
		}
		switch {
		case s.Talk != nil:
			who(at+".talk.who", s.Talk.Who)
		case s.Choose != nil:
			who(at+".choose.who", s.Choose.Who)
		case s.Go != nil:
			look(at+".go.to", s.Go.To)
		case s.Carry != nil:
			look(at+".carry.to", s.Carry.To)
		case s.Match != nil:
			for j, p := range s.Match.Pairs {
				look(fmt.Sprintf("%s.match.pairs[%d].to", at, j+1), p.To)
			}
		case s.Defeat != nil:
			look(at+".defeat.at", s.Defeat.At)
		case s.Protect != nil:
			look(at+".protect.at", s.Protect.At)
		case s.Follow != nil:
			path(at+".follow", s.Follow.Path)
		case s.Chase != nil:
			path(at+".chase", s.Chase.Path)
		}
	}
}

func same(a, b quest.Place) bool {
	if a.In != b.In || a.ID != b.ID || a.Near != b.Near || (a.At == nil) != (b.At == nil) {
		return false
	}
	return a.At == nil || *a.At == *b.At
}
