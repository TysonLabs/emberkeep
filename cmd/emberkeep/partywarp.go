package main

import (
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Warp to a teammate (#609, docs/ui.md "Warp to a friend"): from the card of
// a friend's mark on the Map, or by one key when the whole party is far away,
// as for one who joins late. The server says whether one may, and where one
// lands (warpfriend.go there); the swirl and the wait are fast travel's.

// partyWarpKey warps to the party. It is a placeholder until Design chooses
// one, as the other two numbers are.
const partyWarpKey = rl.KeyBackspace

const (
	partyWarpFar  = 120.0 // blocks to the nearest friend, for the prompt
	partyWarpShow = 20.0  // seconds the prompt stays; the key works after it too

	partyWarpWords = "Warp to Party"
	partyWarpCap   = "Backspace"
)

// partyWarp is the prompt of one who is far from the whole party.
type partyWarp struct {
	far   bool
	since float64 // when that began
}

// warpFriendly says whether the keeper may ask to warp to a friend: one of
// the party who is in this world.
func (g *game) warpFriendly(who int) bool {
	return who != me && g.at.realm == proto.Land && g.isMember(who) && g.others[who] != nil
}

// warpToFriend asks the server to take the keeper to a friend, and closes
// the Map.
func (g *game) warpToFriend(who int) {
	if !g.warpFriendly(who) || g.warping() {
		return
	}
	g.waystones.asked = g.now()
	g.tell(proto.Warp{Who: who})
	g.closeRPG()
}

// warpMark asks for the journey of a mark's card on the Map.
func (g *game) warpMark(mark mapMark) {
	if mark.kind != mapFriend {
		g.fastTravel(mark)
	} else if who, err := strconv.Atoi(mark.id); err == nil {
		g.warpToFriend(who)
	}
}

// partyWarpTo gives the friend Warp to Party goes to when the whole party is
// far away: the first who is up, or else the first.
func (g *game) partyWarpTo() (who int, ok bool) {
	if g.downed() || g.busy() || g.flying {
		return 0, false
	}
	p := g.player.Pos
	for _, m := range g.party.Members {
		if !g.warpFriendly(m.Who) {
			continue
		}
		if at := g.others[m.Who].pos; math.Hypot(at[0]-p[0], at[2]-p[2]) < partyWarpFar {
			return 0, false
		}
		if !ok || g.friends[who].down && !g.friends[m.Who].down {
			who, ok = m.Who, true
		}
	}
	return who, ok
}

// passPartyWarp notes when the whole party is far away, once a frame.
func (g *game) passPartyWarp() {
	_, far := g.partyWarpTo()
	if far && !g.warp.far {
		g.warp.since = g.now()
	}
	g.warp.far = far
}

// pressPartyWarp is the key. It does nothing when a friend is near.
func (g *game) pressPartyWarp() {
	if who, ok := g.partyWarpTo(); ok {
		g.warpToFriend(who)
	}
}

// partyWarpShown says whether the prompt shows.
func (g *game) partyWarpShown() bool {
	return g.warp.far && g.now()-g.warp.since < partyWarpShow && !g.warping()
}

const partyWarpTall = 40 // the prompt's box and the room under it

// drawPartyWarp draws the prompt under the party's bars, at y.
func (s *scene) drawPartyWarp(y float32) {
	k := s.hud
	r := ui.Rect{X: hudMargin, Y: y, W: k.KeyCapWidth(partyWarpCap) + 8 + k.Measure(partyWarpWords, ui.Body, ui.Strong) + 24, H: partyWarpTall - 4}
	k.Box(r, ui.Panel, ui.Gold, ui.BorderWidth)
	cap := k.KeyCap(r.X+12, r.Y+(r.H-24)/2, partyWarpCap)
	k.Label(r.X+12+cap+8, r.Y+(r.H-float32(ui.Body))/2, partyWarpWords, ui.Body, ui.Strong, ui.Text)
}
