package main

import (
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Steps in any order (quest.Step.AnyOrder, #470): all that are open show
// under the objective, and Tab serves the things and the talks of each.

// openSteps gives the steps a keeper may do now for an objective: its own
// first, then the others of its group.
func (g *game) openSteps(o objective) []*quest.Step {
	if o.quest == nil || o.soft {
		return []*quest.Step{o.step}
	}
	e, ok := g.quests.journal.Quest(o.quest.ID)
	if !ok || o.step == nil || e.Step != o.step.ID {
		return []*quest.Step{o.step} // one that is done, with its tick
	}
	var out []*quest.Step
	for _, i := range o.quest.Opened(e) {
		out = append(out, &o.quest.Steps[i])
	}
	return out
}

// about gives an objective with the open step that does something with a prop,
// or as it is.
func (g *game) about(o objective, prop string) objective {
	for _, st := range g.openSteps(o) {
		if act, _ := stepAct(st, prop); act != 0 || st != nil && aimed(st, prop) {
			o.step = st
			break
		}
	}
	return o
}

// justDid gives the step of a group that is done in now and was not in was,
// when the keeper is on the same step in both.
func justDid(q *quest.Quest, was, now quest.Entry) *quest.Step {
	for _, id := range now.Did {
		if i := q.Step(id); i >= 0 && !q.Past(was, i) {
			return &q.Steps[i]
		}
	}
	return nil
}
