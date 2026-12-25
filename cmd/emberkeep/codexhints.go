package main

import (
	"strings"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/hints"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Codex as the server keeps it (#483): what this keeper has found, what
// they have seen of the mixes and the Echoes not found yet, and who in this
// world found each first. The drawing is in codexhintsdraw.go.

// codexKept is what the server said of the Codex.
type codexKept struct {
	known  codex.Known
	firsts codex.Firsts
}

// codexHears takes the Codex's events. Others may read them too.
func (g *game) codexHears(e proto.Event) {
	c := &g.kept
	switch e := e.(type) {
	case proto.Codex:
		c.known = e.Known
		if g.found == nil {
			g.found = codex.Found{}
			codexBook.Begin(g.found)
		}
		for _, id := range e.Known.Found {
			g.found[id] = true
		}
		// What this game met before the server spoke is told now.
		for id := range g.found {
			if !e.Known.Has(id) {
				g.tellMet(codexBook.Entry(id))
			}
		}
	case proto.Firsts:
		c.firsts = e.Firsts
	case proto.CodexNote:
		switch e.What {
		case proto.CodexFound:
			k, fresh := c.known.Find(e.Entry)
			c.known = k
			if g.found == nil {
				g.found = codex.Found{}
			}
			g.found[e.Entry] = true
			if p := codexBook.Entry(e.Entry); fresh && p != nil && p.Hinted() {
				g.nameHint(p, e.First)
			}
		case proto.CodexHalf:
			c.known, _ = c.known.Glimpse(e.Entry)
		case proto.CodexTry:
			c.known, _ = c.known.Tried(e.Entry, e.Leaves)
		}
	}
}

// tellMet tells the server of an entry this game found itself.
func (g *game) tellMet(e *codex.Entry) {
	if e != nil && !e.Hinted() && e.Unlock.Type != codex.Start {
		g.tell(proto.CodexMet{Entry: e.ID})
	}
}

// nameHint names a mix or an Echo on the screen, the one time it is new. A
// mix's line (#484) stands under the words of its toast, and for an Echo its
// key.
func (g *game) nameHint(e *codex.Entry, first bool) {
	what, words, line := "New mix! ", "It is in your Codex now", ""
	if m := combat.BuiltMixes().Of(e.ID); m != nil {
		line = m.Line
	}
	if e.Echo != nil {
		what, line = "New Echo! ", "Press Y to do it."
		if first {
			words = "The first in this world! " + words
		}
	}
	g.gear.big, g.gear.bigAge = what+e.Name, 0
	g.gear.toasts = append(g.gear.toasts, toast{kind: toastSecret, words: words, hint: line})
}

// echoNow does an Echo from its page: the menu closes and the server is
// asked, as from the wheel (doEcho), or the game says why not. It does
// nothing for one that is not learned.
func (g *game) echoNow(id string) {
	if !g.found[id] {
		return
	}
	g.closeGameMenu()
	if !g.doEcho(id) {
		g.say(g.echoWhy())
	}
}

// first gives who found an entry first in this world, or "".
func (c *codexKept) first(id string) string {
	for _, f := range c.firsts {
		if f.ID == id {
			return f.Who
		}
	}
	return ""
}

// tries gives the most leaves lit in one run for an Echo not learned.
func (c *codexKept) tries(id string) int {
	for _, t := range c.known.Tries {
		if t.ID == id {
			return t.Leaves
		}
	}
	return 0
}

// bestTry says a keeper's best try at an Echo, kindly.
func bestTry(leaves int) string {
	switch leaves {
	case 1:
		return "Your best so far: one leaf. Two more, then win!"
	case 2:
		return "Your best so far: two leaves. One more, then win!"
	}
	return "All three leaves! Now win like that, and it is yours."
}

// mixWay says how to look for a mix, without giving it away.
func mixWay(m *codex.Mix) string {
	if m.First.Weapon == m.Second.Weapon {
		return "Put the second one through the first. You can do this one all by yourself."
	}
	return "Put the second one through the first. A friend can help!"
}

const echoWay = "Dodge its move three times, then win. Each dodge lights a leaf. They stay lit for the whole run."

// halfWord names a half of a mix that is seen, or gives ???.
func halfWord(h codex.Half, seen bool) string {
	k := hints.Skill(h)
	switch {
	case !seen || k == nil:
		return "???"
	case len(h.Skills) > 1:
		return "Any " + strings.ToLower(k.Name) // any arrow of the Bow
	}
	return k.Name
}

// hintPictures are the -menu names of the pages of this file.
var hintPictures = map[string]string{
	"mixes": "", "echoes": "", "mixlocked": "golden_arrow", "mixhalf": "smoke_ring", "mixfound": "golden_arrow", "mixplain": "puddle_jump",
	"echolocked": "sprout_hop", "echotry": "sprout_hop", "echofound": "sprout_hop",
}

// showHints opens the Codex at a mix or an Echo for a picture (-menu), with
// some found and some half known. It says whether what is one of them.
func showHints(g *game, what string) bool {
	if what == "newmix" {
		g.nameHint(codexBook.Entry("golden_arrow"), false)
		g.gear.bigAge = 1 // faded in
		return true
	}
	id, ok := hintPictures[what]
	if !ok {
		return false
	}
	var k codex.Known
	for _, s := range []string{"ember_censer_drowsy_smoke", "bow_basic"} {
		k, _ = k.Glimpse(s)
	}
	if what != "mixlocked" && what != "echolocked" && what != "echotry" {
		for _, e := range []string{"golden_arrow", "rolling_fire", "puddle_jump", "sprout_hop", "petal_twirl"} {
			k, _ = k.Find(e)
		}
	}
	if what == "mixlocked" {
		k.Half = nil
	}
	if what != "echolocked" {
		k, _ = k.Tried("sprout_hop", 2)
		k, _ = k.Tried("mud_pie", 1)
	}
	g.codexHears(proto.Codex{Known: k})
	g.codexHears(proto.Firsts{Firsts: codex.Firsts{{ID: "golden_arrow", Who: "Wren, with Poppy"}, {ID: "puddle_jump", Who: "Poppy"}, {ID: "sprout_hop", Who: "Poppy"}}})
	g.toggleGuide()
	g.guide.entry = guideCodex
	g.openFromGuide(paneCodex)
	v := &g.menu.codex
	if id != "" {
		v.open(codexBook.Entry(id))
		return true
	}
	for i, c := range v.shown().Categories {
		if c.ID == what {
			v.cat = i
		}
	}
	return true
}
