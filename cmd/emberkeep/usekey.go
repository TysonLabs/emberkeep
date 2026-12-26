package main

import "github.com/TysonLabs/emberkeep/internal/codex"

// F, the action key, and Z, the debug tool that was on F (#507). Tab is only
// the Game Guide (toggleGuide).

// guideWord is the prompt's word where there is nothing to use: only it has
// the Tab key.
const guideWord = "Guide"

// promptKey gives the key of a prompt: F for whatever can be used, and Tab for
// the Guide alone (#507).
func promptKey(word string) string {
	if word == guideWord {
		return "Tab"
	}
	return "F"
}

// pressUse is F, the action key (#507): it does what the prompt says
// (promptWord), in the prompt's order, and nothing where there is nothing to
// use. In a menu it only closes the page that it opened itself.
func (g *game) pressUse() {
	if g.menu.open || g.questModal() || g.typing() {
		return // the keys are the menu's, the talk's or the name's
	}
	if g.inMenu() {
		if g.at.menu && g.guide.used {
			g.closeMenu()
		}
		return
	}
	if g.useDuel() {
		return // #635
	}
	if _, use := g.weaponUses(); use != nil {
		use() // a friend's hand (#469)
		return
	}
	if g.useQuest() || g.useRack() || g.takeLoot() || g.useStand() || g.useWaystone() || g.useBanner() || g.useSecret() || g.pressKeep() || g.askStraw() {
		// A quest's thing (#464), the Starter Weapon Rack (#609), loot on the ground or an armour stand (#604), a
		// waystone (#633), a Heroic Challenge banner (#635), a secret, a chest
		// of the Keep (#451) or a straw keeper (#484).
		return
	}
	g.openPlace()
}

// openPlace opens what a place has in the Guide's frame: Sparring in the
// ring, the Hearth station by the hearth (#337), a dungeon arch's page (#429),
// or the bounties at the Keep's quest board (#451). Elsewhere it does nothing.
func (g *game) openPlace() {
	hearth, board := g.atHearth(), g.atBoard()
	arch, inArch := g.inArch()
	if !hearth && !board && !inArch && !g.inRing() {
		return
	}
	g.toggleGuide() // at Sparring in the ring
	if !g.at.menu {
		return // a Sparring run
	}
	g.guide.used, g.guide.board = true, board
	switch {
	case hearth:
		g.meet(codex.EnterPlace, "hearth")
		g.openHearth() // Back goes to the Guide's Your land page
	case inArch:
		g.openArch(arch)
	}
}

// closeKeys names the keys that close the Guide's frame now.
func (g *game) closeKeys() string {
	if g.guide.used {
		return "F, Tab or Esc"
	}
	return "Tab or Esc"
}

// pressFly is Z, a debug tool and no way for players to get about (#507): it
// starts flying only while the debug text (F3) shows, and lands at any time.
// With Ctrl it is undo (undoKeys).
func (g *game) pressFly(ctrl, debug bool) {
	if ctrl || g.busy() || g.menu.open || g.questModal() || g.typing() || !g.flying && (!debug || g.inMenu()) {
		return
	}
	g.toggleFlying()
}
