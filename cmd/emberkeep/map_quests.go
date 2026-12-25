package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The quests' marks on the Map (#546): a gold ! at one who has a quest to
// give, a gold ? where a quest is told done, and a grey ? there while there
// is still something to do. All of it is worked out from what the game knows:
// its quest files, the keeper's journal and where the cast is. A quest whose
// place is not known has no mark.

// questMarks gives them, in the quest book's order.
func (g *game) questMarks() (out []mapMark) {
	if !g.quests.heard {
		return nil
	}
	for _, l := range g.questLines() {
		q := l.quest
		if q == nil {
			continue
		}
		switch g.standing(q).state {
		case questReady:
			who := q.OfferedBy(g.quests.journal)
			if at, ok := g.folkAt(who); ok {
				out = append(out, mapMark{kind: mapNew, x: at[0], z: at[2], id: q.ID, name: "New quest", line: q.Name + ", from " + g.castName(who)})
			}
		case questStarted:
			t, ok := g.turnIn(q)
			if !ok {
				continue
			}
			m := mapMark{kind: mapDone, x: t.at[0], z: t.at[2], id: q.ID, name: "Ready to finish", line: q.Name + ": talk to " + g.castName(t.who)}
			if !t.ready {
				m.kind, m.name, m.line = mapGoing, "Not done yet", q.Name+": "+g.castName(t.who)+" waits for you"
			}
			out = append(out, m)
		}
	}
	return out
}

// folkAt gives where one of the cast is on the land and awake.
func (g *game) folkAt(who string) (at [3]float64, ok bool) {
	i := slices.IndexFunc(g.folk, func(c castSpot) bool { return c.Key == who && !c.Asleep })
	if i < 0 {
		return at, false
	}
	return g.folk[i].At, true
}

// turnedIn is where a quest is told done.
type turnedIn struct {
	who   string
	at    [3]float64
	ready bool // the talk is the step the keeper is on
}

// turnIn gives where a quest the keeper is on is told done: its last step is
// a talk with one of the cast, on the land. ok is false for a quest that ends
// in another way (a scene, a walk), and where the place is not known: in a set
// piece, or beside something that was built.
func (g *game) turnIn(q *quest.Quest) (t turnedIn, ok bool) {
	e, on := g.quests.journal.Quest(q.ID)
	last := len(q.Steps) - 1
	if !on || e.Done || last < 0 || q.SceneOf(last) != "" {
		return t, false
	}
	s := &q.Steps[last]
	if t.who = talkStep(objective{step: s}); t.who == "" {
		return t, false
	}
	t.ready = slices.Contains(q.Opened(e), last)
	if t.ready && g.quests.journal.Following == q.ID {
		// The server has them where they are to be talked to.
		t.at, ok = g.folkAt(t.who)
		return t, ok
	}
	// Else where they will be: where that step puts them, or their own place.
	m, _ := g.questBook().Cast.Member(t.who)
	home := m.Place
	if i := slices.IndexFunc(s.People, func(p quest.Person) bool { return p.Who == t.who }); i >= 0 {
		if home = s.People[i].At; home == nil {
			return t, false
		}
	} else if home == nil {
		return t, false
	}
	switch {
	case home.In == quest.InKeep && home.At != nil:
		x, y, z := g.land.KeepOrigin()
		t.at = [3]float64{float64(x) + home.At[0], float64(y) + home.At[1], float64(z) + home.At[2]}
	case home.In == quest.InHearth && home.At == nil:
		t.at[0], t.at[2] = g.land.Grid().Centre(hexgrid.Place(me))
	default:
		return t, false
	}
	return t, g.at.realm == proto.Land
}
