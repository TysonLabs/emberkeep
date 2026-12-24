package main

import (
	"math"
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

const (
	capeHangs = 0.10 // how far the cloth is off the back of one who stands, in radians
	capeFlies = 0.055
	capeMost  = 0.95
)

// wearsCape says whether a keeper has the cape on.
func (g *game) wearsCape(who int) bool {
	if who == me {
		return g.opened(quest.BlanketCape)
	}
	return slices.Contains(g.charms.worn[who], quest.BlanketCape)
}

// capeOf gives the cape a keeper has on, or nil, and how far it flies at a
// speed in blocks a second.
func (g *game) capeOf(who int, speed float64) (*figure.Cape, float64) {
	if !g.wearsCape(who) || len(models) == 0 {
		return nil, 0
	}
	n := ((who % figure.CapeButtons) + figure.CapeButtons) % figure.CapeButtons
	if capesMade[n] == nil {
		capesMade[n] = figure.BlanketCape(n, true)
	}
	return capesMade[n], capeLift(speed, g.quests.age+float64(who), g.settings.ReducedMotion)
}

// capeLift gives how far the cloth is off the back.
func capeLift(speed, t float64, still bool) float64 {
	lift := capeHangs + capeFlies*max(0, speed)
	if !still {
		lift += 0.03*math.Sin(t*1.7) + min(speed, 12)*0.008*math.Sin(t*11)
	}
	return max(capeHangs/2, min(capeMost, lift))
}
