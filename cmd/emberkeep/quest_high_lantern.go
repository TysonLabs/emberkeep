package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The high lantern (#473, quest 22): for a keeper who has it, two lanterns
// stand in the Keep, at the foot of the great stair and up on the wall-walk
// over the middle gate, and a touch goes from one to the other. Nobody else's
// game has them, and there is nothing to walk into.

// lanternReach is how near one a keeper must be, in blocks. The server lets
// them be a little farther off (lanternNear).
const lanternReach = 3.0

// lanternAt gives where one of the two is, and whether the keeper has them
// and is in their world.
func (g *game) lanternAt(i int) ([3]float64, bool) {
	if !g.opened(quest.HighLantern) || g.at.realm != proto.Land || g.valley == nil || !g.land.HasKeep() {
		return [3]float64{}, false
	}
	at := quest.HighLanterns[i].At
	return g.keepSpot(&at)
}

// lanternHere offers the way by a lantern the keeper stands at.
func (g *game) lanternHere() (questHere, bool) {
	for i := range quest.HighLanterns {
		at, ok := g.lanternAt(i)
		p := g.player.Pos
		if !ok || math.Hypot(at[0]-p[0], at[2]-p[2]) > lanternReach || math.Abs(at[1]-p[1]) > questHigh {
			continue
		}
		word := "Up to the wall"
		if quest.HighLanterns[1-i].At[1] < quest.HighLanterns[i].At[1] {
			word = "Down to the stair"
		}
		return questHere{word: word, ask: []proto.Request{proto.UseLasting{ID: quest.HighLantern}}}, true
	}
	return questHere{}, false
}

// addLanterns puts the two in what is shown.
func (g *game) addLanterns(out *questShown) {
	for i := range quest.HighLanterns {
		at, ok := g.lanternAt(i)
		if ok && math.Hypot(at[0]-float64(g.cam.X), at[2]-float64(g.cam.Z)) < questThingSeen {
			out.pieces = append(out.pieces, setPiece{name: "quest_lantern_high", at: at})
			out.lasting.lamps = append(out.lasting.lamps, [3]float64{at[0], at[1] + 2.2, at[2]})
		}
	}
}
