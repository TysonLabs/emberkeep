package main

import (
	"strings"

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
