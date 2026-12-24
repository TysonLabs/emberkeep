package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Statistics page of the Game Guide (#337, formerly the Progress pane
// of the game menu, #90): facts about this game, and what the player has
// done this session. See "Statistics" in docs/ui.md.

// gameFacts gives the rows of "This game": what the game knows now.
func (g *game) gameFacts(w where) [][2]string {
	place := "Your land"
	switch g.at.realm {
	case proto.Grounds:
		place = "Training grounds"
	case proto.Workshop:
		place = "Your workshop"
	case proto.Scene:
		place = "On a quest"
	}
	weapon := "None"
	if held := g.fight.Weapon(); held != nil {
		weapon = held.Name
	}
	mode := "Build mode"
	if g.mode == fighting {
		mode = "Fighting mode"
	}
	online := "None"
	if n := len(g.others); n > 0 {
		online = fmt.Sprint(n)
	}
	world := "Kept on the server"
	if w == aloneNoSave {
		world = "This world won't be saved."
	}
	gear := ""
	if len(models) > 0 {
		m := &models[g.model]
		gear = fmt.Sprintf("%d of %d: %s", g.model+1, len(models), m.Name)
	}
	return [][2]string{
		{"Where you are", place},
		{"Weapon in hand", weapon},
		{"Mode", mode},
		{"Gear set shown", gear},
		{"Friends online", online},
		{"World", world},
	}
}

// statTiles gives the tiles of "Your stats". Every one is counted, so none
// shows the dash the design keeps for what is not counted yet.
func (s *stats) tiles() [][2]string {
	return [][2]string{
		{"Time played", playedFor(s.played)},
		{"Blocks placed", fmt.Sprint(s.placed)},
		{"Blocks broken", fmt.Sprint(s.broken)},
		{"Pieces chipped", fmt.Sprint(s.chipped)},
		{"Dummy hits", fmt.Sprint(s.hits)},
		{"Rolls", fmt.Sprint(s.rolls)},
		{"Visits to the training grounds", fmt.Sprint(s.visits)},
		{"Distance walked", blocksAway(s.walked)},
	}
}

// paneRect gives where a pane of the game menu goes on a screen of
// design units wide by tall.
func paneRect(wide, tall float32) ui.Rect {
	w := min(codexWide, wide-128)
	h := min(codexTall, tall-48)
	return ui.Rect{X: (wide - w) / 2, Y: (tall - h) / 2, W: w, H: h}
}

// paneFrame draws the frame of a pane: the panel, Back, the title, words at
// the right and the rule. It gives the panel and whether Back was used.
func (s *scene) paneFrame(title, right string) (p ui.Rect, back bool) {
	k := s.hud
	p = paneRect(k.W(), k.H())
	k.SolidFrame(p)
	back = k.Choice(ui.Rect{X: p.X + codexEdge, Y: p.Y + 22, W: 96, H: 36}, "‹ Back", ui.Quiet, false)
	k.Label(p.X+132, p.Y+22, title, ui.Title, ui.Display, ui.Gold)
	if right != "" {
		k.Label(p.X+p.W-codexEdge-k.Measure(right, ui.Body, ui.Plain), p.Y+32, right, ui.Body, ui.Plain, ui.TextDim)
	}
	k.Rule(p.X+codexEdge, p.Y+codexHead+8, p.W-2*codexEdge)
	return p, back
}

// statTall and statGap are a Statistics tile's height and the room
// between two.
const statTall, statGap = 34, 4

// drawStatistics draws the Statistics page of the Guide from x, y across
// wide: THIS GAME and YOUR STATS, each as tiles two by two.
func (s *scene) drawStatistics(g *game, w where, x, y, wide float32) {
	k := s.hud
	tileW := (wide - statGap) / 2
	tiles := func(at float32, rows [][2]string) float32 {
		for i, t := range rows {
			r := ui.Rect{X: x + float32(i%2)*(tileW+statGap), Y: at + float32(i/2)*(statTall+statGap), W: tileW, H: statTall}
			k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
			value := fitIn(k, t[1], ui.Body, ui.Strong, r.W-32-k.Measure(t[0], ui.Small, ui.Plain))
			k.Label(r.X+12, r.Y+(statTall-float32(ui.Small))/2, t[0], ui.Small, ui.Plain, ui.TextDim)
			k.Label(r.X+r.W-12-k.Measure(value, ui.Body, ui.Strong), r.Y+(statTall-float32(ui.Body))/2, value, ui.Body, ui.Strong, ui.Text)
		}
		return at + float32((len(rows)+1)/2)*(statTall+statGap)
	}
	k.Label(x, y, "THIS GAME", ui.Heading, ui.Display, ui.Gold)
	y = tiles(y+32, g.gameFacts(w)) + 12
	k.Label(x, y, "YOUR STATS", ui.Heading, ui.Display, ui.Gold)
	session := "This session"
	k.Label(x+wide-k.Measure(session, ui.Small, ui.Plain), y+6, session, ui.Small, ui.Plain, ui.TextDim)
	tiles(y+32, g.stats.tiles())
}

// fitIn gives text cut with "…" to fit wide in a size and face.
func fitIn(k *ui.Kit, text string, size ui.Size, face ui.Face, wide float32) string {
	if k.Measure(text, size, face) <= wide {
		return text
	}
	r := []rune(text)
	for len(r) > 0 && k.Measure(string(r)+"…", size, face) > wide {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}
