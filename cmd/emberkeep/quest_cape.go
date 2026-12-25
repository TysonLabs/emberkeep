package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The blanket cape (#473): a look over whatever a keeper wears, for good. The
// player's own is in their journal, and a friend's comes with what they are
// seen in (proto.Outfit). Each keeper of a server has another button.

// capesMade are the capes, by their button. Each is made when it is first
// seen, and kept: there are eight at most.
var capesMade [figure.CapeButtons]*figure.Cape

// wearsCape says whether a keeper has the cape on.
func (g *game) wearsCape(who int) bool {
	if who == me {
		return g.opened(quest.BlanketCape)
	}
	return slices.Contains(g.charms.worn[who], quest.BlanketCape)
}

// capeOf gives the blanket cape a keeper has on, or nil, and how far a cape of
// theirs flies at a speed in blocks a second.
func (g *game) capeOf(who int, speed float64) (*figure.Cape, float64) {
	if len(models) == 0 {
		return nil, 0
	}
	lift := figure.CapeLift(speed, g.quests.age+float64(who), g.settings.ReducedMotion)
	if !g.wearsCape(who) {
		return nil, lift // for the cape of their gear, which is their model's (#604)
	}
	n := ((who % figure.CapeButtons) + figure.CapeButtons) % figure.CapeButtons
	if capesMade[n] == nil {
		capesMade[n] = figure.BlanketCape(n, true)
	}
	return capesMade[n], lift
}
