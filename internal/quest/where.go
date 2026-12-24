package quest

import "slices"

// Before gives the quests a keeper has surely done when they take q: those
// it needs, and those they need, in an order they can be done in.
func (b *Book) Before(q *Quest) []*Quest {
	var out []*Quest
	var add func(id string)
	add = func(id string) {
		o := b.Quest(id)
		if o == nil || slices.Contains(out, o) {
			return
		}
		for _, id := range o.Needs.Quests {
			add(id)
		}
		out = append(out, o)
	}
	for _, id := range q.Needs.Quests {
		add(id)
	}
	return out
}

// Settle gives the place a place comes to: near someone is where they are
// when no quest moves them, and any other place is itself. ok is false when
// they have no place.
func (c *Cast) Settle(p Place) (at Place, ok bool) {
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

// StartsAt gives the place where step n of the quest, from 0, begins: its
// marker, or what its kind goes to first. ok is false for a step that has no
// place of its own, as to hold a weapon.
func (q *Quest) StartsAt(n int) (p Place, ok bool) {
	s := q.Steps[n]
	prop := func(id string, spot int) (Place, bool) {
		p, _ := q.Prop(id)
		if spot < 1 || spot > len(p.Spots) {
			return Place{}, false
		}
		return p.Spots[spot-1].Place, true
	}
	with := ""
	if s.Talk != nil {
		with = s.Talk.Who
	} else if s.Choose != nil {
		with = s.Choose.Who
	}
	for _, o := range s.People {
		if s.Marker == nil && with != "" && o.Who == with && o.At != nil {
			return *o.At, true // they are elsewhere while it lasts
		}
	}
	switch {
	case s.Marker != nil:
		return *s.Marker, true
	case s.Talk != nil:
		return Place{Near: s.Talk.Who}, true
	case s.Choose != nil:
		return Place{Near: s.Choose.Who}, true
	case s.Go != nil:
		return s.Go.To, true
	case s.Find != nil:
		return prop(s.Find.Prop, 1)
	case s.Carry != nil:
		return prop(s.Carry.Prop, 1)
	case s.Use != nil:
		return prop(s.Use.Prop, 1)
	case s.Order != nil:
		return prop(s.Order.Prop, s.Order.Spots[0])
	case s.Match != nil:
		return prop(s.Match.Pairs[0].Prop, 1)
	case s.Defeat != nil:
		return s.Defeat.At, true
	case s.Protect != nil:
		return s.Protect.At, true
	case s.Follow != nil:
		return s.Follow.Path[0], true
	case s.Chase != nil:
		return s.Chase.Path[0], true
	case s.Scene != nil && s.Scene.At != nil:
		return *s.Scene.At, true
	case s.Build != nil:
		return Place{In: InOwnLand}, true
	}
	return Place{}, false
}
