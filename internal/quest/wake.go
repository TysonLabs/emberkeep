package quest

// Who is awake, by where a keeper is in a quest (Use.Wakes).

// wakes gives who a step wakes as it is done, or "".
func (s *Step) wakes() string {
	if s.Use != nil && s.Use.Wakes != "" {
		return s.Use.Wakes
	}
	for _, p := range s.People {
		if p.Wakes {
			return p.Who // not by their brazier: they were somewhere else
		}
	}
	return ""
}

// Awake gives a journal with those awake who are when a keeper comes on to
// step i of a quest: its giver, unless a step still to do wakes them, and
// everybody a step before it woke.
func (j Journal) Awake(q *Quest, i int) Journal {
	meet := func(who string) {
		if who != "" && len(j.Met) < MaxMet {
			j, _ = j.Meet(who)
		}
	}
	giver := q.Giver
	for k := range q.Steps {
		switch who := q.Steps[k].wakes(); {
		case k < i:
			meet(who)
		case who == giver:
			giver = ""
		}
	}
	meet(giver)
	return j
}

// ColdOf gives the thing that wakes one of the cast: a prop of a quest, or
// false when none does.
func (b *Book) ColdOf(who string) (*Quest, Prop, bool) {
	for _, q := range b.Quests {
		for i := range q.Steps {
			if who == "" || q.Steps[i].wakes() != who {
				continue
			}
			// The brazier may have been lit in vain, some steps before.
			for ; i >= 0; i-- {
				if u := q.Steps[i].Use; u != nil {
					p, ok := q.Prop(u.Prop)
					return q, p, ok
				}
			}
		}
	}
	return nil, Prop{}, false
}
