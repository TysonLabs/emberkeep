package main

import (
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The sounds of what keepers do together (docs/audio.md, "Mixes, the lantern
// and Echoes"): a mix (#484), the party's lantern and the Old Keeper (#485),
// the Echoes (#486) and a find for the Codex (#483). A keeper who comes in
// the middle hears nothing of what was before: every moment has the server's
// time, and what is told on the way in is not news.

const (
	// friendsMix is how loud a mix is that this keeper had no part in, and
	// friendsEcho an Echo of somebody else.
	friendsMix  = 0.6
	friendsEcho = 0.75
	// lanternNews is how long after a keeper came the first word about the
	// lantern only says how full it was, in seconds.
	lanternNews = 1.0
	// giantBeat is how long after the first beat of his heart the second is,
	// as the server has it (thumpNext).
	giantBeat = 0.6
)

// togetherHeard is what the director keeps of these.
type togetherHeard struct {
	came  float64 // when the player came into this world, on the game's clock
	at    float64 // the last frame, on the same clock
	light struct {
		at          [3]float64
		from, until float64 // his mending light, on the server's clock
	}
	found, pages int  // the entries of the Codex that were found, and those that are no hint
	knows        bool // they were counted
}

// togetherHears takes what the server says of these, before the game does.
func (d *director) togetherHears(g *game, e proto.Event) {
	t := &d.together
	switch e := e.(type) {
	case proto.Codex:
		t.knows = false // what was found before is no news
	case proto.Spot:
		if e.Skill == giantSkill && e.Heal && finite3(e.At) && finite(e.From, e.Until) {
			t.light.at, t.light.from, t.light.until = e.At, e.From, e.Until
		}
	}
	if d.first {
		return
	}
	switch e := e.(type) {
	case proto.Mixed:
		gain := 1.0
		if e.Who != me && e.With != me {
			gain = friendsMix
		}
		if n := "mixes." + e.Mix; finite3(e.Pos) && d.out.Has(n) {
			d.out.Cue(audio.Cue{Event: n, Pos: up(e.Pos, 1), Gain: gain, Delay: g.sclock.local(e.At) - g.now()})
		}
	case proto.Lantern:
		d.lanternRises(g, e)
	case proto.KeyHeld:
		at, ok := d.of(g, e.Who)
		switch {
		case !e.On || g.giant.joined[e.Who] || !ok:
		case len(g.giant.joined) == 0:
			d.stamped(g, "old_keeper.call", up(at, 2.5), e.At)
		default:
			d.stamped(g, "old_keeper.friend_joins", up(at, 2.5), e.At)
		}
	case proto.OldKeeper:
		d.giantDoes(g, e)
	case proto.Laid:
		// Alone his shield is the bang itself.
		if s := g.giant.said; e.Skill == giantSkill && e.What == proto.LaidWall && (s == nil || !s.Alone) {
			d.stamped(g, "old_keeper.shield", up(e.Pos, 2), e.From)
		}
	case proto.CodexNote:
		d.codexNotes(g, e)
	}
}

// lanternRises hears each pane that lights, one step higher than the one
// before, and the whole of it full.
func (d *director) lanternRises(g *game, e proto.Lantern) {
	if !finite(e.Full) || g.giant.since == 0 && g.now()-d.together.came < lanternNews {
		return
	}
	panes := func(full float64) int { return int(math.Floor(max(0, min(1, full))*lanternPanes + 1e-6)) }
	was, now := panes(g.giant.full), panes(e.Full)
	if now <= was {
		return
	}
	d.stamped(g, fmt.Sprintf("old_keeper.pane_%d", now), d.ears, e.At)
	if now == lanternPanes {
		d.stamped(g, "old_keeper.lantern_full", d.ears, e.At+0.3)
	}
}

// lanternPanes is how many panes the lantern has.
const lanternPanes = 4

// giantDoes hears the Old Keeper come, do his one thing and go home. The
// server says a phase again when a friend's part flies in.
func (d *director) giantDoes(g *game, e proto.OldKeeper) {
	was := g.giant.said
	if !finite3(e.Pos) || !finite3(e.Aim) || !finite(e.From, e.Until) || was != nil && was.Phase == e.Phase && was.From == e.From {
		return
	}
	at := up(e.Pos, 4)
	switch e.Phase {
	case proto.OldKeeperComes:
		if e.Alone {
			d.stamped(g, "old_keeper.part_comes", at, e.From)
		} else {
			d.stamped(g, "old_keeper.arrives", at, e.From)
		}
	case proto.OldKeeperMove:
		if !e.Alone || e.Parts[progress.Ranged] > 0 {
			d.stamped(g, "old_keeper.aims", at, e.From)
		}
		if !e.Alone || e.Parts[progress.Support] > 0 {
			d.stamped(g, "old_keeper.light", at, e.From)
		}
	case proto.OldKeeperStays:
		switch {
		case !e.Alone:
			d.stamped(g, "old_keeper.great_arrow", up(e.Aim, 1), e.From)
		case e.Parts[progress.Melee] > 0:
			d.stamped(g, "old_keeper.bang", up(e.Pos, 2), e.From)
		case e.Parts[progress.Ranged] > 0:
			d.stamped(g, "old_keeper.twang", at, e.From)
		case e.Parts[progress.Magic] > 0:
			d.stamped(g, "old_keeper.thump", at, e.From)
			d.stamped(g, "old_keeper.thump", at, e.From+giantBeat)
		}
	case proto.OldKeeperLeaves:
		if e.Alone {
			d.stamped(g, "old_keeper.part_goes", at, e.From)
		} else {
			d.stamped(g, "old_keeper.leaves", at, e.From)
		}
	}
}

// codexNotes hears a leaf lit, an Echo learned and a mix that is new.
func (d *director) codexNotes(g *game, e proto.CodexNote) {
	switch e.What {
	case proto.CodexLeaf:
		if e.Leaves > 0 {
			d.stamped(g, fmt.Sprintf("echoes.leaf_%d", min(e.Leaves, 3)), d.ears, e.At)
		}
	case proto.CodexFound:
		p := codexBook.Entry(e.Entry)
		switch {
		case p == nil || !p.Hinted() || g.kept.known.Has(e.Entry):
		case p.Echo != nil:
			d.here("echoes.learned")
		default: // after the mix's own sound
			d.out.Cue(audio.Cue{Event: "codex.found", Pos: d.ears, Delay: 0.9})
		}
	}
}

// togetherSounds hears each frame the funny moment of each Echo, his mending
// light while it shines, and a new page of the Codex.
func (d *director) togetherSounds(g *game, now float64) {
	t := &d.together
	local := g.now()
	if d.first {
		t.came, t.at = local, local
	}
	for who, b := range g.echoes.bodies {
		pop := b.at + b.do.Pop()
		if n := "echoes." + b.do.ID; t.at < pop && pop <= local && b.goes(pop) && d.out.Has(n) {
			if at, ok := d.of(g, who); ok {
				gain := friendsEcho
				if who == me {
					gain = 1
				}
				d.out.Cue(audio.Cue{Event: n, Pos: up(at, 1.5), Gain: gain})
			}
		}
	}
	if l := &t.light; now >= l.from && now < l.until {
		d.out.Loop("old keeper's light", "old_keeper.light_loop", up(l.at, 2), 1)
	}
	t.at = local
	if t.knows && len(g.found) == t.found {
		return
	}
	pages := 0
	for id := range g.found {
		if p := codexBook.Entry(id); p != nil && !p.Hinted() { // those have their own
			pages++
		}
	}
	if t.knows && pages > t.pages {
		d.here("codex.page")
	}
	t.found, t.pages, t.knows = len(g.found), pages, true
}
