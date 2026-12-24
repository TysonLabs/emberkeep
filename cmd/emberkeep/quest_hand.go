package main

import (
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// What a keeper carries for a quest (#467): in first person nothing over the
// head is seen, so it shows beside the objective, with its name, and pops up
// as it is taken.

// questHandPop is how long it takes to pop up, in seconds.
const questHandPop = 0.35

// carried gives the thing in the keeper's own hands.
func (g *game) carried() (proto.QuestProp, quest.Prop, bool) {
	o, ok := g.objective()
	if !ok {
		return proto.QuestProp{}, quest.Prop{}, false
	}
	for at, p := range g.quests.props {
		if at.quest != o.quest.ID || p.State != proto.PropCarried || p.Who != me {
			continue
		}
		if pr, ok := o.quest.Prop(at.prop); ok {
			return p, pr, true
		}
	}
	return proto.QuestProp{}, quest.Prop{}, false
}

// carriedWords gives the name of what is carried as a title: "Sun flower".
func carriedWords(name string) string {
	for _, a := range []string{"the ", "a ", "an "} {
		name = strings.TrimPrefix(name, a)
	}
	if name == "" {
		return name
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// drawCarried draws what is carried right of the objective's line, r.
func (s *scene) drawCarried(g *game, r ui.Rect) {
	p, pr, ok := g.carried()
	if !ok {
		g.quests.heldAt = 0
		return
	}
	if g.quests.heldAt == 0 {
		g.quests.heldAt = g.quests.age
	}
	k := s.hud
	name, title := carriedWords(pr.Name), "In your hands"
	wide := max(k.Measure(name, ui.Body, ui.Strong), k.Measure(title, ui.Small, ui.Plain))
	b := ui.Rect{X: r.X + r.W + ui.Grid, Y: r.Y, W: 6 + questLineIcon + 10 + wide + 14, H: questLineTall}
	k.Box(b, ui.Panel, ui.Gold, 1)
	grown := float32(1)
	if t := (g.quests.age - g.quests.heldAt) / questHandPop; t < 1 && !g.settings.ReducedMotion {
		grown = float32(1 + 0.35*(1-max(0, t)))
	}
	side := questLineIcon * grown
	drawQuestPicture(k, g.thingArt(p), b.X+6+(questLineIcon-side)/2, b.Y+(b.H-side)/2, side, 1, 1)
	x := b.X + 6 + questLineIcon + 10
	k.Label(x, b.Y+10, title, ui.Small, ui.Plain, ui.TextDim)
	k.Label(x, b.Y+28, name, ui.Body, ui.Strong, ui.Text)
}
