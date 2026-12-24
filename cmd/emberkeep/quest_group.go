package main

import (
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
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

// alsoTall is how much room the line of another open step takes.
const (
	alsoTall = 34
	alsoIcon = 26
)

// alsoRoom gives how much more room the objective takes for the other steps
// that are open.
func (g *game) alsoRoom(o objective) float32 {
	return float32(len(g.openSteps(o))-1)*alsoTall + g.buildRoom(o)
}

// drawAlso draws the other steps that are open, under the objective in r.
func (s *scene) drawAlso(g *game, o objective, r ui.Rect) {
	k := s.hud
	y := r.Y + r.H
	for _, st := range g.openSteps(o)[1:] {
		b := ui.Rect{X: r.X, Y: y + 4, W: alsoIcon + 28 + k.Measure(st.Objective, ui.Body, ui.Strong), H: alsoTall - 4}
		k.Box(b, ui.Panel, ui.Gold, ui.BorderWidth)
		s.drawQuestArt(g, st.Icon, st.Kind, b.X+6, b.Y+2, alsoIcon, 1)
		k.Label(b.X+alsoIcon+14, b.Y+6, st.Objective, ui.Body, ui.Strong, ui.Text)
		y += alsoTall
	}
}
