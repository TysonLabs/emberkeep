package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Progress pane of the game menu: facts about this game, and what the
// player has done this session. The design is issue #90; see "Progress"
// in docs/ui.md.

// openProgress shows the Progress pane.
func (g *game) openProgress() { g.menu.pane = paneProgress }

// gameFacts gives the rows of "This game": what the game knows now.
func (g *game) gameFacts(w where) [][2]string {
	place := "Your land"
	switch g.at.realm {
	case proto.Grounds:
		place = "Training grounds"
	case proto.Workshop:
		place = "Your workshop"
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

// drawProgress draws the Progress pane.
func (s *scene) drawProgress(g *game, name string, w where) {
	k := s.hud
	if name == "" {
		name = "Player"
	}
	who := name + " · Playing alone"
	if w == friends {
		who = name + " · On a friend's server"
	}
	p, back := s.paneFrame("PROGRESS", who)
	if back {
		g.menu.pane, g.menu.row = paneHub, rowProgress
		return
	}
	top := p.Y + codexHead + 20
	left := p.X + codexEdge
	const factsW = 440
	k.Label(left, top, "THIS GAME", ui.Heading, ui.Display, ui.Gold)
	y := top + 36
	for _, f := range g.gameFacts(w) {
		r := ui.Rect{X: left, Y: y, W: factsW, H: 40}
		k.Box(r, ui.PanelRaised, ui.PanelRaised, 0)
		k.Label(r.X+16, r.Y+11, f[0], ui.Body, ui.Plain, ui.TextDim)
		k.Label(r.X+r.W-16-k.Measure(f[1], ui.Body, ui.Strong), r.Y+11, f[1], ui.Body, ui.Strong, ui.Text)
		y += 48
	}
	s.drawKeeperLevels(g, left, y+8, factsW)
	x := left + factsW + 24
	wide := p.X + p.W - codexEdge - x
	k.Label(x, top, "YOUR STATS", ui.Heading, ui.Display, ui.Gold)
	session := "This session"
	k.Label(x+wide-k.Measure(session, ui.Small, ui.Plain), top+6, session, ui.Small, ui.Plain, ui.TextDim)
	tileW := (wide - 16) / 2
	y = top + 36
	for i, t := range g.stats.tiles() {
		r := ui.Rect{X: x + float32(i%2)*(tileW+16), Y: y + float32(i/2)*96, W: tileW, H: 84}
		k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
		k.Label(r.X+16, r.Y+14, t[0], ui.Small, ui.Plain, ui.TextDim)
		k.Label(r.X+16, r.Y+36, t[1], ui.Title, ui.Strong, ui.Text) // Cinzel turns "s" and "blocks" into small capitals
	}
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Menu"}, {key: "Mouse", words: "Click"}})
}
