package main

import (
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sounds of the menus and of building. The menus do not call the
// director: it sees what is open and what changed, so a key, a click and a
// pad all sound the same.

// menusSeen is how the menus were in the last frame.
type menusSeen struct {
	known  bool
	open   bool
	page   menuPage
	row    [2]int
	asking bool
	heard  ui.Heard
	set    settings
	slot   int
	refuse refusal
	slid   float64
	bubble string
	pin    int      // how often the waypoint was put or cleared
	denied int      // and refused
	leads  []string // where the answers of the talk on the screen go
	lines  int      // how many lines had a sound of their own (quest_people.go)
}

// menuPage is what page is open, in all the menus together.
type menuPage struct {
	pane, set int
	guide     guideEntry
	board     bool
	party     string
	rpg       rpgPane
	loot      lootTab
	library   libTab
	spar      sparModal
	quest     talkSeen
}

func menusNow(g *game, sc *scene) menusSeen {
	n := menusSeen{
		known: true, open: g.inMenu(), asking: g.menu.asking, slot: g.slot, refuse: g.refused, set: g.settings,
		row: [2]int{g.menu.row, g.menu.set.row},
		page: menuPage{
			pane: g.menu.pane, set: g.menu.set.page, guide: g.guide.entry, board: g.guide.board, party: g.guide.party,
			rpg: g.rpg.open, loot: g.lootPane.tab, library: g.library.tab, spar: g.sparUI.modal, quest: talkNow(g),
		},
	}
	n.bubble, n.leads, n.lines = bubbleNow(g), leadsTo(g), g.quests.people.sounds
	n.pin, n.denied = g.waypoint.put, g.waypoint.refused
	if sc != nil && sc.hud != nil {
		n.heard = sc.hud.Heard()
	}
	return n
}

// slideEvery is how often a slider that is dragged ticks, in seconds.
const slideEvery = 0.05

// menuSounds plays the one sound that tells best what changed in the menus
// in this frame.
func (d *director) menuSounds(g *game, sc *scene) {
	was, now := d.menus, menusNow(g, sc)
	now.slid = was.slid
	defer func() { d.menus = now }()
	if !was.known {
		return
	}
	menu := func(n string) { d.here("menus." + n) }
	if now.lines != was.lines {
		d.here(g.quests.people.sound)
	}
	sound := now.set.Sound != was.set.Sound
	rest, before := now.set, was.set
	rest.Sound, before.Sound = soundSettings{}, soundSettings{}
	if now.bubble != was.bubble && now.bubble != "" {
		d.out.Cue(audio.Cue{Event: "menus.tab", Pos: d.ears, Gain: 0.6})
	}
	switch q := now.page.quest; {
	case q.reward > 0 && q.reward != was.page.quest.reward:
		d.rewardShown(g)
	case q.talk != was.page.quest.talk && slices.Contains(was.leads, q.talk):
		menu("confirm")
	case now.open != was.open && d.goesOn(g):
		// The answer was heard, and the next talk is the same one going on.
	case now.open && !was.open:
		menu("open")
	case !now.open && was.open:
		menu("close")
	case sound && now.set.Sound.Off == was.set.Sound.Off && now.set.Sound.PlayAway == was.set.Sound.PlayAway:
		if g.now()-was.slid > slideEvery || g.now() < was.slid {
			now.slid = g.now()
			menu("slider")
		}
	case sound, rest != before && now.open:
		menu("toggle")
	case now.asking && !was.asking:
		menu("press")
	case !now.asking && was.asking && now.open:
		menu("press")
	case now.page != was.page && now.open:
		menu("tab")
	case now.denied > was.denied:
		menu("refuse")
	case now.pin > was.pin:
		menu("toggle")
	case now.heard.Refused > was.heard.Refused:
		menu("refuse")
	case now.heard.Used > was.heard.Used:
		menu("press")
	case now.open && (now.row != was.row || now.heard.Moved > was.heard.Moved), now.slot != was.slot && !g.busy():
		menu("move")
	case now.refuse.slot != 0 && now.refuse.age < was.refuse.age || now.refuse.slot != 0 && now.refuse.slot != was.refuse.slot:
		menu("refuse") // the skill still waits
	}
	if n := earnedNow(&g.stats); n != d.achieved {
		if n > d.achieved {
			d.here("progress.achievement")
		}
		d.achieved = n
	}
}

func earnedNow(s *stats) int {
	n := 0
	for i := range achievements {
		if done, _ := achievements[i].earned(s); done {
			n++
		}
	}
	return n
}

// aimedBlock is the block last aimed at. By the time the server is asked to
// break it, the game's own copy has lost it already.
type aimedBlock struct {
	cell  [3]int
	block world.BlockID
	ok    bool
}

// changedCell is a block the server changed, and what was there.
type changedCell struct {
	at  [3]int
	was world.BlockID
}

// handSeen is how the copy or the small thing in hand was turned.
type handSeen struct {
	known       bool
	turn, small int
	flip, turnd bool
	corners     int
}

const (
	// builtQuiet is how long after an edit of many blocks the blocks it
	// changes are its own, and not a friend's, in seconds.
	builtQuiet = 1.5
	// mostCells is how many of a friend's blocks are heard in one frame.
	mostCells = 2
)

// told takes what the player asks of the server, once the game has done it
// in its own copy of the world.
func (d *director) told(g *game, r proto.Request) {
	if d == nil || g.busy() {
		return
	}
	at := d.ears
	event := ""
	many := false
	switch r := r.(type) {
	case proto.Place:
		at, event = blockMiddle(r.Cell), "place_"+groundOf(r.Block)
	case proto.PlacePiece:
		at, event = blockMiddle(r.Cell), "chip_"+dry(groundOf(r.Block))
	case proto.Break:
		at, event = blockMiddle(r.Cell), "break_"+d.brokenAt(g, r.Cell)
	case proto.BreakPiece:
		at, event = blockMiddle(r.Cell), "chip_"+dry(d.brokenAt(g, r.Cell))
	case proto.Chip:
		at, event = blockMiddle(g.target.hit), "chip_"+dry(d.brokenAt(g, g.target.hit))
	case proto.PlaceFitting:
		at, event = blockMiddle(r.Cell), "place_small"
	case proto.TakeFitting:
		at, event = blockMiddle(r.Cell), "take_small"
	case proto.Paint:
		at, event = blockMiddle(r.Cell), "paint"
	case proto.Stamp:
		at, event, many = blockMiddle(r.At), "stamp", true
	case proto.FillBox, proto.ReplaceBox, proto.ClearRoom, proto.MirrorRoom, proto.LoadBlueprint:
		event, many = "box", true
	case proto.Undo:
		event, many = "undo", true
	case proto.Redo:
		event, many = "redo", true
	case proto.SetBar, proto.SaveBlueprint, proto.PaintBlock, proto.CopyBox:
		if !d.first {
			d.here("menus.confirm")
		}
		return
	case proto.TalkAct:
		if r.Act == proto.TalkAnswer {
			d.answered(g)
		}
		return
	case proto.QuestAct:
		if r.Act == proto.QuestTake || r.Act == proto.QuestJoin {
			d.answered(g)
		}
		return
	case proto.OpenChest, proto.UseSecret:
		return // the answer is heard
	}
	if event == "" || d.built == event {
		return // one edit is asked for as many cubes
	}
	d.built = event
	if many {
		d.quietUntil = g.now() + builtQuiet
	}
	d.cue("building."+event, at)
}

// dry gives a ground that a small cube can be of: there is no small cube of
// water.
func dry(ground string) string {
	if ground == "water" {
		return "stone"
	}
	return ground
}

// brokenAt gives what a cell that was just broken, or lost a piece, was.
func (d *director) brokenAt(g *game, c [3]int) string {
	if b := g.valley.At(c[0], c[1], c[2]); b != world.Air {
		return groundOf(b)
	}
	if d.aimed.ok && max(abs(d.aimed.cell[0]-c[0]), abs(d.aimed.cell[1]-c[1]), abs(d.aimed.cell[2]-c[2])) < 8 {
		return groundOf(d.aimed.block)
	}
	return "stone"
}

// buildSounds hears what friends build, and how the thing in hand is turned.
func (d *director) buildSounds(g *game) {
	d.built = ""
	heard := 0
	for _, c := range d.cells {
		now := g.valley.At(c.at[0], c.at[1], c.at[2])
		if now == c.was || g.now() < d.quietUntil || heard >= mostCells || (now.Liquid() || c.was.Liquid()) && now != world.Water {
			continue // water runs by itself
		}
		heard++
		if now == world.Air {
			d.cue("building.break_"+groundOf(c.was), blockMiddle(c.at))
		} else {
			d.cue("building.place_"+groundOf(now), blockMiddle(c.at))
		}
	}
	d.cells = d.cells[:0]
	if t := g.target; t.ok {
		if b := g.valley.At(t.hit[0], t.hit[1], t.hit[2]); b != world.Air {
			d.aimed = aimedBlock{t.hit, b, true}
		}
	}
	now := handSeen{known: true, turn: g.turn, small: g.small.turn, flip: g.mirror, turnd: g.small.mirror, corners: g.sel.set}
	if was := d.hand; was.known && was != now {
		switch {
		case now.corners > was.corners:
			d.here("menus.move")
		case now.turn != was.turn || now.small != was.small || now.flip != was.flip || now.turnd != was.turnd:
			d.here("building.turn")
		}
	}
	d.hand = now
	if g.mode == building && !g.inMenu() && g.clicks != [2]bool{} && g.target.far && !g.target.ok {
		d.here("building.refused")
	}
}
