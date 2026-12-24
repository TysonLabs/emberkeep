package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Each Odd Job that is ready is pointed at, from Pip while its giver sleeps
// or has no place (the ghost lives in a set piece), and from the giver once
// the keeper has met them. Tab by them gives that quest.
func TestAReadyOddJobIsPointedAt(t *testing.T) {
	for _, id := range []string{"house_went_boo", "soup_of_the_century", "one_boot", "last_brick", "moved_the_moon", "statue_blinked"} {
		q := quest.Built().Quest(id)
		var j quest.Journal
		for _, o := range quest.Built().Quests {
			if o.ID != id {
				j = j.With(quest.Entry{ID: o.ID, Done: true})
			}
		}
		givers := []string{"pip"}
		if c, ok := quest.Built().Cast.Member(q.Giver); ok && c.Place != nil {
			givers = append(givers, q.Giver)
		}
		for _, who := range givers {
			g, _ := newcomer()
			g.progress.Character = progress.New()
			g.progress.Character.Level = max(1, q.Needs.Level)
			if who != "pip" {
				j.Met = []string{who}
				g.castAt(proto.CastAt{Who: who, Shown: true, Awake: true, Pos: [3]float64{4, 8, 6}})
			}
			g.questHears(proto.Journal{Journal: j})
			g.quests.doneLeft = 0
			p, ok := g.pointed()
			if !ok || p.quest.ID != id || p.who != who {
				t.Errorf("%s is ready and %s is not pointed at: %v, %+v", id, who, ok, p)
				continue
			}
			if o, ok := g.lineNow(); !ok || o.step.Icon == "" {
				t.Errorf("%s has no line with a picture", id)
			}
			if give := g.gives(who); give == nil || give.ID != id {
				t.Errorf("%s gives %+v, not %s", who, give, id)
			}
		}
	}
}
