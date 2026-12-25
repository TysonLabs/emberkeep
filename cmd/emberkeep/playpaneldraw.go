package main

import (
	"fmt"
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The playtest panel as drawn: its pages at the left, the page, and Apply and
// the rest at the foot. Every list is from the game's data.

// The panel's sizes, in design units.
const (
	panelTabs = 164 // the width of the pages' names
	panelFoot = 52  // the buttons under the page
	panelRow  = 32  // a choice's height
	panelGap  = 6   // between two choices
)

// drawPlaytest draws the panel.
func (s *scene) drawPlaytest(g *game) {
	p := &g.panel
	beside := p.draft.Name
	if p.changed() {
		beside += " · changed, press Apply to play it"
	}
	r, shut := s.rpgFrame("Playtest", beside, "F4 close   F5 start again   F7 level down   F8 level up", nil)
	for i := range panelPages {
		tab := ui.Rect{X: r.X, Y: r.Y + float32(i)*(40+panelGap), W: panelTabs, H: 40}
		if s.pick(tab, panelNames[i], p.page == i, true) {
			p.page = i
		}
	}
	page := ui.Rect{X: r.X + panelTabs + rpgGap, Y: r.Y, W: r.W - panelTabs - rpgGap, H: r.H - panelFoot}
	switch p.page {
	case panelKeeper:
		s.drawPanelKeeper(p, page)
	case panelSkills:
		s.drawPanelSkills(p, page)
	case panelGear:
		s.drawPanelGear(p, page)
	case panelBag:
		s.drawPanelBag(p, page)
	case panelPlace:
		s.drawPanelPlace(p, page)
	case panelFoes:
		s.drawPanelFoes(p, page)
	case panelQuest:
		s.drawPanelQuest(p, page)
	}
	s.drawPanelFoot(g, ui.Rect{X: r.X, Y: r.Y + r.H - panelFoot + 12, W: r.W, H: panelFoot - 12})
	if shut {
		g.closeRPG()
	}
}

// drawPanelFoot draws the buttons at the foot, and what came of the last.
func (s *scene) drawPanelFoot(g *game, r ui.Rect) {
	k, p := s.hud, &g.panel
	apply := ui.Rect{X: r.X + r.W - 120, Y: r.Y, W: 120, H: r.H}
	again := ui.Rect{X: apply.X - 132, Y: r.Y, W: 124, H: r.H}
	undo := ui.Rect{X: again.X - 104, Y: r.Y, W: 96, H: r.H}
	save := ui.Rect{X: undo.X - 104, Y: r.Y, W: 88, H: r.H}
	name := ui.Rect{X: save.X - 178, Y: r.Y, W: 170, H: r.H}
	entered := k.Field(name, &p.name)
	if p.name.Text == "" && !p.name.Typing() {
		k.Label(name.X+12, name.Y+(name.H-float32(ui.Small))/2-1, "Name of a new scene", ui.Small, ui.Plain, ui.TextDim)
	}
	if s.pick(save, "Save as", false, true) || entered {
		p.saveScene(sceneDir())
	}
	if s.pick(undo, "Undo all", false, true) {
		p.draft = p.first.Clone()
		p.tell(false, "As it was at the start. Press Apply to play it.")
	}
	if s.pick(again, "Start again", false, true) {
		g.closeRPG()
		g.sceneAgain()
		return
	}
	if k.ChoiceIf(apply, "Apply", ui.Primary, true, false) {
		g.applyPanel()
		return
	}
	if p.said != "" {
		ink := ui.Good
		if p.bad {
			ink = ui.Danger
		}
		k.Lines(r.X, r.Y+2, name.X-r.X-12, p.said, ui.Small, ui.Plain, ink)
	}
}

// pick draws a choice: gold while it is chosen. It gives whether it was used.
func (s *scene) pick(r ui.Rect, label string, on, can bool) bool {
	k := s.hud
	used, over := k.Pressed(r, can)
	body, edge, ink, wide := ui.PanelRaised, ui.Border, ui.Text, float32(ui.BorderWidth)
	switch {
	case !can:
		ink = ui.TextDim
	case on:
		body, edge, wide = ui.PanelActive, ui.Gold, ui.SelectWidth
	case over:
		edge = ui.Gold
	}
	k.Box(r, body, edge, wide)
	size := ui.Body
	if k.Measure(label, size, ui.Strong) > r.W-12 {
		size = ui.Small
	}
	k.LabelIn(r, fitIn(k, label, size, ui.Strong, r.W-10), size, ui.Strong, ink)
	if over && k.Measure(label, size, ui.Strong) > r.W-10 {
		k.Tooltip(r, label, "")
	}
	return used
}

// picks draws choices beside each other in equal boxes, across in a row, and
// gives the one used, or -1. can nil is all of them.
func (s *scene) picks(r ui.Rect, across int, labels []string, on func(int) bool, can func(int) bool) int {
	r.H = panelRow
	return s.picksLow(r, across, labels, on, can)
}

// picksLow is picks with boxes as tall as r.
func (s *scene) picksLow(r ui.Rect, across int, labels []string, on func(int) bool, can func(int) bool) int {
	used := -1
	w := (r.W - float32(across-1)*panelGap) / float32(across)
	for i, l := range labels {
		b := ui.Rect{X: r.X + float32(i%across)*(w+panelGap), Y: r.Y + float32(i/across)*(r.H+panelGap), W: w, H: r.H}
		if s.pick(b, l, on(i), can == nil || can(i)) {
			used = i
		}
	}
	return used
}

// picksTall gives the height of n choices, across in a row.
func picksTall(n, across int) float32 {
	return float32((n+across-1)/across)*(panelRow+panelGap) - panelGap
}

// step draws "-", a number and "+", and gives what they ask for: -1, 0 or 1.
func (s *scene) step(r ui.Rect, words string, down, up bool) (by int) {
	return s.stepWith("-", "+", r, words, down, up)
}

// stepWith is step with other signs on its two buttons.
func (s *scene) stepWith(less, more string, r ui.Rect, words string, down, up bool) (by int) {
	side := min(r.H, 36)
	if s.pick(ui.Rect{X: r.X, Y: r.Y, W: side, H: r.H}, less, false, down) {
		by = -1
	}
	if s.pick(ui.Rect{X: r.X + r.W - side, Y: r.Y, W: side, H: r.H}, more, false, up) {
		by = 1
	}
	mid := ui.Rect{X: r.X + side, Y: r.Y, W: r.W - 2*side, H: r.H}
	s.hud.LabelIn(mid, fitIn(s.hud, words, ui.Body, ui.Strong, mid.W-4), ui.Body, ui.Strong, ui.Text)
	return by
}

// word draws a row's name at the left of it.
func (s *scene) word(r ui.Rect, words string, wide float32) ui.Rect {
	s.hud.Label(r.X, r.Y+(r.H-float32(ui.Body))/2-1, fitIn(s.hud, words, ui.Body, ui.Plain, wide-8), ui.Body, ui.Plain, ui.TextDim)
	return ui.Rect{X: r.X + wide, Y: r.Y, W: r.W - wide, H: r.H}
}

// numbers gives "1" to "n".
func numbers(n int) (out []string) {
	for i := range n {
		out = append(out, fmt.Sprint(i+1))
	}
	return out
}

// drawPanelKeeper draws the level, the weapons and the two helps.
func (s *scene) drawPanelKeeper(p *playPanel, r ui.Rect) {
	d := &p.draft
	top := s.section(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: rpgSecHead + 2*panelRow + panelGap + rpgSecPad}, "Keeper level", "", "")
	if i := s.picks(top, progress.MaxLevel, numbers(progress.MaxLevel), func(i int) bool { return d.Level == i+1 }, nil); i >= 0 {
		p.setLevel(i + 1)
	}
	top.Y += panelRow + panelGap
	switch s.picks(top, 3, []string{"No harm to the keeper", "No wait between skills", "Every weapon at this level"}, func(i int) bool {
		return i == 0 && d.NoHarm || i == 1 && d.NoCooldown
	}, nil) {
	case 0:
		d.NoHarm = !d.NoHarm
	case 1:
		d.NoCooldown = !d.NoCooldown
	case 2:
		for i := range d.Weapons {
			d.Weapons[i].Level = 0
		}
		closePicks(d)
	}
	box := ui.Rect{X: r.X, Y: r.Y + rpgSecHead + 2*panelRow + panelGap + rpgSecPad + 10}
	box.W, box.H = r.W, r.Y+r.H-box.Y
	in := s.section(box, "Weapons", "press a name to take it in hand", "")
	ids := builtWeapons()
	rows := (len(ids) + 1) / 2
	pitch := min(panelRow+panelGap, (in.H+rpgSecPad-6)/float32(rows))
	col := (in.W - rpgGap) / 2
	for i, id := range ids {
		row := ui.Rect{X: in.X + float32(i/rows)*(col+rpgGap), Y: in.Y + float32(i%rows)*pitch, W: col, H: pitch - 4}
		w := weaponOf(d, id)
		name := ui.Rect{X: row.X, Y: row.Y, W: row.W - 172, H: row.H}
		if s.pick(name, weaponCalled(id), len(d.Weapons) > 0 && d.Weapons[0].ID == id, true) {
			p.hold(id)
			return
		}
		at := ui.Rect{X: name.X + name.W + 6, Y: row.Y, W: 104, H: row.H}
		has := ui.Rect{X: at.X + at.W + 6, Y: row.Y, W: 56, H: row.H}
		if w == nil {
			if s.pick(has, "Add", false, true) {
				p.own(id)
				return
			}
			continue
		}
		level := d.WeaponLevel(*w)
		if by := s.step(at, fmt.Sprint(level), level > 1, level < progress.MaxLevel); by != 0 {
			p.setWeaponLevel(id, level+by)
		}
		if s.pick(has, "Drop", false, true) {
			p.drop(id)
			return
		}
	}
}

// drawPanelSkills draws the picks and the bar of the weapon in hand.
func (s *scene) drawPanelSkills(p *playPanel, r ui.Rect) {
	k, d := s.hud, &p.draft
	ids := builtWeapons()
	names := make([]string, len(ids))
	for i, id := range ids {
		names[i] = weaponCalled(id)
	}
	const across = 6
	if i := s.picks(r, across, names, func(i int) bool { return len(d.Weapons) > 0 && d.Weapons[0].ID == ids[i] }, nil); i >= 0 {
		p.hold(ids[i])
		return
	}
	y := r.Y + picksTall(len(ids), across) + 10
	r = ui.Rect{X: r.X, Y: y, W: r.W, H: r.Y + r.H - y}
	if len(d.Weapons) == 0 {
		k.Label(r.X, r.Y+8, "Bare hands. Press a weapon to take it in hand.", ui.Body, ui.Plain, ui.TextDim)
		return
	}
	id := d.Weapons[0].ID
	f, _ := progress.TypeByID(id)
	of, level := combat.Of(f), d.WeaponLevel(d.Weapons[0])
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W*0.62 - rpgGap/2, H: r.H}
	in := s.section(left, "Twists", "press one again to take it out", "")
	pitch := min(panelRow+panelGap, (in.H+rpgSecPad-6)/(progress.Perks+1))
	for at := range progress.Perks + 1 {
		row := s.word(ui.Rect{X: in.X, Y: in.Y + float32(at)*pitch, W: in.W, H: pitch - 4}, fmt.Sprintf("Level %d", pickLevel(at)), 72)
		all := of.Choices(at)
		wide := (row.W - float32(len(all)-1)*panelGap) / float32(max(1, len(all)))
		for i, c := range all {
			b := ui.Rect{X: row.X + float32(i)*(wide+panelGap), Y: row.Y, W: wide, H: row.H}
			can := level >= pickLevel(at) && of.Offers(combat.Pick{At: at, Choice: i + 1})
			if s.pick(b, c.Name, panelPick(d.Weapons[0], at) == i+1, can) {
				p.pick(id, at, i+1)
				return
			}
			k.Tooltip(b, c.Name, c.Line)
		}
	}
	right := ui.Rect{X: left.X + left.W + rpgGap, Y: r.Y, W: r.W - left.W - rpgGap, H: r.H}
	in = s.section(right, "Weapon level", "", "")
	if by := s.step(ui.Rect{X: in.X, Y: in.Y, W: in.W, H: panelRow}, fmt.Sprintf("Level %d", level), level > 1, level < progress.MaxLevel); by != 0 {
		p.setWeaponLevel(id, level+by)
		return
	}
	k.Label(in.X, in.Y+panelRow+9, "The bar, keys 1 to 4", ui.Body, ui.Strong, ui.Gold)
	bar, _ := d.Weapons[0].Slots()
	shown := of.Bar(level, bar)
	pitch = min(panelRow+panelGap, (in.H+rpgSecPad-6-panelRow-34)/progress.BarSlots)
	for i := range progress.BarSlots {
		words := "Empty"
		if n := shown[i]; n > 0 {
			words = of.Skills[n-1].Name
		}
		if bar[i] == 0 {
			words += " (auto)"
		}
		row := ui.Rect{X: in.X, Y: in.Y + panelRow + 34 + float32(i)*pitch, W: in.W, H: pitch - 4}
		if by := s.stepWith("‹", "›", row, words, true, true); by != 0 {
			p.turnBar(id, i, by)
			return
		}
	}
}

// drawPanelGear draws the slots at the left, and the piece in one at the
// right: its tier, its rarity, what it is for, and its perk or its gild.
func (s *scene) drawPanelGear(p *playPanel, r ui.Rect) {
	k, t, cat := s.hud, gear.Built(), loot.Built()
	const wide = 268
	pitch := min(46, r.H/float32(loot.Slots))
	for sl := loot.Slot(0); sl < loot.Slots; sl++ {
		words, ink := "Starting piece", ui.TextDim
		if at := p.worn(sl); at >= 0 {
			q := p.draft.Gear[at]
			words, ink = pieceCalled(q), ui.Text
			if made, err := q.Made(); err == nil && made.Keepsake == "" {
				ink = qualityInk(made.Rarity)
			}
		} else if !gear.Spring(sl) {
			words = "Nothing"
		}
		b := ui.Rect{X: r.X, Y: r.Y + float32(sl)*pitch, W: wide, H: pitch - 4}
		used, over := k.Pressed(b, true)
		body, edge, line := ui.PanelRaised, ui.Border, float32(ui.BorderWidth)
		if p.slot == sl {
			body, edge, line = ui.PanelActive, ui.Gold, ui.SelectWidth
		} else if over {
			edge = ui.Gold
		}
		k.Box(b, body, edge, line)
		k.Label(b.X+10, b.Y+1, cat.SlotList[sl].Name, ui.Small, ui.Strong, ui.TextDim)
		k.Label(b.X+10, b.Y+b.H-21, fitIn(k, words, ui.Body, ui.Strong, wide-20), ui.Body, ui.Strong, ink)
		if used {
			p.slot = sl
		}
	}
	in := s.section(ui.Rect{X: r.X + wide + rpgGap, Y: r.Y, W: r.W - wide - rpgGap, H: r.H}, cat.SlotList[p.slot].Name, "", "")
	at := p.worn(p.slot)
	now := p.base(p.slot)
	plain := at >= 0 && p.draft.Gear[at].Keepsake == "" // now is what is worn, or its unique's tier
	unique := plain && p.draft.Gear[at].Unique != ""
	// A weapon has the most rows, and between them 4 of the wider gaps.
	const most, apart = 2 + 1 + 4 + 1 + 1, 4
	tall := min(panelRow, (in.H-4*apart+panelGap)/most-panelGap)
	y := in.Y
	row := func(rows int) ui.Rect {
		b := ui.Rect{X: in.X, Y: y, W: in.W, H: tall}
		y += float32(rows)*(tall+panelGap) + apart
		return b
	}

	// The tier: none is a Spring piece, and before it the starting one.
	first := "Starting"
	if !gear.Spring(p.slot) {
		first = "Nothing"
	}
	labels, tiers := []string{first, "Spring"}, []string{"-", ""}
	for _, one := range cat.TierList {
		labels, tiers = append(labels, one.Name), append(tiers, one.ID)
	}
	if i := s.picksLow(row(2), 4, labels, func(i int) bool {
		return i == 0 && at < 0 || i > 0 && plain && now.Tier == tiers[i]
	}, func(i int) bool { return i != 1 || gear.Spring(p.slot) }); i == 0 {
		p.takeOff(p.slot)
		return
	} else if i > 0 {
		p.wearPiece(p.ofTier(p.slot, now, tiers[i]))
		return
	}

	// The rarity. The legendary piece of a slot and a tier is its unique.
	labels = labels[:0]
	for one := loot.Common; one < loot.Rarities; one++ {
		labels = append(labels, one.Name())
	}
	legend := uniqueFor(p.slot, now.Tier)
	if i := s.picksLow(row(1), len(labels), labels, func(i int) bool {
		if r := loot.Rarity(i); r != loot.Legendary {
			return plain && !unique && now.Rarity == r.ID()
		}
		return unique
	}, func(i int) bool {
		r := loot.Rarity(i)
		return r == loot.Legendary && legend != "" || r != loot.Legendary && (now.Tier != "" || gear.SpringRarity(r))
	}); i >= 0 {
		if now.Rarity = loot.Rarity(i).ID(); loot.Rarity(i) == loot.Legendary {
			now = playtest.Piece{Unique: legend}
		}
		p.wearPiece(now)
		return
	}

	// What it is for: a weapon's type, or a Spring piece's line.
	switch {
	case p.slot == loot.MainHand:
		ids := builtWeapons()
		labels = labels[:0]
		for _, id := range ids {
			labels = append(labels, weaponCalled(id))
		}
		const across = 4
		if i := s.picksLow(row((len(ids)+across-1)/across), across, labels, func(i int) bool { return plain && now.Weapon == ids[i] }, nil); i >= 0 {
			now.Weapon = ids[i]
			p.wearPiece(now)
			return
		}
	case now.Tier == "":
		labels = labels[:0]
		for _, l := range t.LineList {
			labels = append(labels, l.Word)
		}
		if i := s.picksLow(row(1), len(labels), labels, func(i int) bool { return plain && now.Line == gear.Line(i).ID() }, nil); i >= 0 {
			now.Line = gear.Line(i).ID()
			p.wearPiece(now)
			return
		}
	}

	// A Spring piece's level, or the perk of a tier's.
	if now.Tier == "" {
		b := s.word(row(1), "Gilded", 72)
		labels = labels[:0]
		for i := range gear.MaxGild + 1 {
			labels = append(labels, fmt.Sprintf("+%d", i))
		}
		best := plain && now.Rarity == loot.Epic.ID()
		if i := s.picksLow(b, len(labels), labels, func(i int) bool { return best && now.Gild == i }, func(int) bool { return best }); i >= 0 {
			now.Gild = i
			p.wearPiece(now)
			return
		}
	} else {
		b := s.word(row(1), "Perk", 72)
		labels, perks := []string{"None"}, []string{""}
		for _, id := range playtest.PerksOf(p.slot) {
			one, _ := cat.Perk(id)
			labels, perks = append(labels, one.Name), append(perks, id)
		}
		rarity, _ := loot.RarityByID(now.Rarity)
		can := plain && !unique && rarity.HasPerk()
		if i := s.picksLow(b, len(labels), labels, func(i int) bool { return can && now.Perk == perks[i] }, func(int) bool { return can }); i >= 0 {
			now.Perk = perks[i]
			p.wearPiece(now)
			return
		}
	}

	// The keepsakes of the slot.
	var keep []gear.Keepsake
	labels = nil
	for _, one := range gear.Keepsakes() {
		if one.Slot == p.slot {
			keep, labels = append(keep, one), append(labels, one.Name)
		}
	}
	if len(keep) > 0 {
		k.Label(in.X, y-4, "Keepsakes", ui.Small, ui.Strong, ui.TextDim)
		y += 14
		if i := s.picksLow(row(1), 4, labels, func(i int) bool { return at >= 0 && p.draft.Gear[at].Keepsake == keep[i].ID }, nil); i >= 0 {
			p.wearPiece(playtest.Piece{Keepsake: keep[i].ID})
			return
		}
	}
	foot := ui.Rect{X: in.X, Y: in.Y + in.H - tall, W: in.W, H: tall}
	switch s.picksLow(foot, 2, []string{"Put one like it in the pack", fmt.Sprintf("Empty the pack (%d)", p.packed())}, func(int) bool { return false }, func(i int) bool {
		return i == 0 && plain || i == 1 && p.packed() > 0
	}) {
	case 0:
		p.packOne(p.slot)
	case 1:
		p.emptyPack()
	}
}

// drawPanelBag draws the counts of what is not a piece.
func (s *scene) drawPanelBag(p *playPanel, r ui.Rect) {
	d, materials := &p.draft, playtest.Materials()
	in := s.section(r, "In the bag", "", "")
	y, pitch := in.Y, min(panelRow+10, in.H/float32(3+len(materials)))
	count := func(name string, n int) int {
		row := s.word(ui.Rect{X: in.X, Y: y, W: min(in.W, 700), H: pitch - min(10, pitch/7)}, name, 190)
		y += pitch
		by := []int{-100, -10, -1, 0, 1, 10, 100}
		const w = 52
		x := row.X
		for _, b := range by {
			if b == 0 {
				s.hud.LabelIn(ui.Rect{X: x, Y: row.Y, W: 76, H: row.H}, fmt.Sprint(n), ui.Body, ui.Strong, ui.Text)
				x += 76 + panelGap
				continue
			}
			if s.pick(ui.Rect{X: x, Y: row.Y, W: w, H: row.H}, fmt.Sprintf("%+d", b), false, b > 0 && n < playtest.MostOf || b < 0 && n > 0) {
				n = min(max(n+b, 0), playtest.MostOf)
			}
			x += w + panelGap
		}
		return n
	}
	d.Essence = count("Ember essence", d.Essence)
	d.Fragments = count("Fragments", d.Fragments)
	d.Embers = count("Tier embers", d.Embers)
	for _, id := range materials {
		was := d.Materials[id]
		if n := count(gear.Built().MaterialName(id), was); n != was {
			if d.Materials == nil {
				d.Materials = map[string]int{}
			}
			if d.Materials[id] = n; n == 0 {
				delete(d.Materials, id)
			}
		}
	}
}

// drawPanelPlace draws where the tester starts, the hour and the party.
func (s *scene) drawPanelPlace(p *playPanel, r ui.Rect) {
	d := &p.draft
	places := playtest.Places()
	labels := []string{"Where the quest starts"}
	if d.Quest == "" {
		labels[0] = "As a new keeper"
	}
	for _, w := range places {
		labels = append(labels, w.Name)
	}
	const across = 3
	tall := rpgSecHead + rpgSecPad + picksTall(len(labels), across)
	in := s.section(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: tall}, "Place", "", "")
	if i := s.picks(in, across, labels, func(i int) bool {
		return i == 0 && d.Place == nil || i > 0 && samePlace(d.Place, places[i-1])
	}, nil); i == 0 {
		p.setPlace(nil)
	} else if i > 0 {
		p.setPlace(places[i-1].Place("", 0))
	}
	y := r.Y + tall + 10
	row := func(name string) ui.Rect {
		b := s.word(ui.Rect{X: r.X, Y: y, W: r.W, H: panelRow}, name, 110)
		y += panelRow + 8
		return b
	}
	if at := d.Place; at != nil && at.Zone != "" {
		i := slices.IndexFunc(places, func(w playtest.Somewhere) bool { return samePlace(at, w) })
		if i >= 0 {
			b := row("Which site")
			nth := ui.Rect{X: b.X + b.W - 150, Y: b.Y, W: 150, H: b.H}
			b.W -= 150 + rpgGap
			sites := places[i].Sites
			words := make([]string, len(sites))
			for i, one := range sites {
				words[i] = titled(one)
			}
			if i := s.picks(b, len(sites), words, func(i int) bool { return at.Site == sites[i] }, nil); i >= 0 {
				at.Site, at.Nth = sites[i], 0
			}
			n := max(1, at.Nth)
			if by := s.step(nth, fmt.Sprintf("Number %d", n), n > 1, true); by != 0 {
				at.Nth = n + by
			}
		}
	} else if at != nil && at.Dungeon != "" {
		b := row("Which room")
		b.W = min(b.W, 320)
		if i := s.picks(b, 2, []string{"The first", "The last"}, func(i int) bool { return at.LastRoom == (i == 1) }, nil); i >= 0 {
			at.LastRoom = i == 1
		}
	}
	b := row("Hour")
	if s.pick(ui.Rect{X: b.X, Y: b.Y, W: 130, H: b.H}, "A new world's", d.Hour == nil, true) {
		d.Hour = nil
	}
	hour := 12.0
	if d.Hour != nil {
		hour = *d.Hour
	}
	const steps = 47 // half hours, up to 23:30
	was := float32(hour / (steps / 2.0))
	if to := s.hud.Slider(ui.Rect{X: b.X + 146, Y: b.Y, W: b.W - 146 - 70, H: b.H}, was, 1.0/steps, true, false); to != was {
		h := math.Round(float64(to)*steps) / 2
		d.Hour = &h
	}
	if d.Hour != nil {
		s.hud.LabelIn(ui.Rect{X: b.X + b.W - 64, Y: b.Y, W: 64, H: b.H}, fmt.Sprintf("%d:%02d", int(hour), int(math.Mod(hour, 1)*60)), ui.Body, ui.Strong, ui.Text)
	}
	b = row("Party size")
	if i := s.picks(b, encounter.MaxParty+1, append([]string{"Who is there"}, numbers(encounter.MaxParty)...), func(i int) bool { return d.Party == i }, nil); i >= 0 {
		d.Party = i
	}
}

// drawPanelFoes draws every kind of creature at the left, and those put out at
// the right.
func (s *scene) drawPanelFoes(p *playPanel, r ui.Rect) {
	k, d := s.hud, &p.draft
	if d.Place == nil || d.Place.Zone == "" {
		in := s.section(r, "Creatures", "", "")
		k.Lines(in.X, in.Y, in.W, "Creatures go to an encounter site. Choose a zone on the page Place & time first.", ui.Body, ui.Plain, ui.TextDim)
		if s.pick(ui.Rect{X: in.X, Y: in.Y + 56, W: 200, H: panelRow}, panelNames[panelPlace], false, true) {
			p.page = panelPlace
		}
		return
	}
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W*0.4 - rpgGap/2, H: r.H}
	in := s.section(left, "Put one there", "", "")
	kinds := playtest.Creatures()
	labels := make([]string, len(kinds))
	for i, c := range kinds {
		labels[i] = foeCalled(c.ID)
		if c.Boss {
			labels[i] += " (boss)"
		}
	}
	if i := s.panelList(in, labels, -1, &p.foes); i >= 0 {
		p.addFoe(kinds[i])
		return
	}
	right := ui.Rect{X: left.X + left.W + rpgGap, Y: r.Y, W: r.W - left.W - rpgGap, H: r.H}
	in = s.section(right, "At the site", "", "")
	own := len(d.Creatures) == 0 && !d.NoCreatures
	switch s.picks(in, 2, []string{"The site's own", "Clear them: nobody"}, func(i int) bool { return i == 0 && own || i == 1 && d.NoCreatures }, nil) {
	case 0:
		d.Creatures, d.NoCreatures = nil, false
	case 1:
		p.clearFoes()
	}
	in.Y, in.H = in.Y+panelRow+12, in.H-panelRow-12
	shown := max(1, int((in.H+panelGap)/(panelRow+panelGap)))
	rows := p.siteRows(kinds, shown, wheelTurns(k, in))
	drawScroll(k, ui.Rect{X: in.X + in.W - 6, Y: in.Y, W: 6, H: picksTall(shown, 1)}, p.siteFirst, shown, len(d.Creatures))
	for j, c := range rows {
		i := p.siteFirst + j
		row := ui.Rect{X: in.X, Y: in.Y + float32(j)*(panelRow+panelGap), W: in.W - 14, H: panelRow}
		name := s.word(row, foeCalled(c.ID), row.W-238)
		level := c.Level
		if by := s.step(ui.Rect{X: name.X, Y: row.Y, W: 122, H: row.H}, fmt.Sprintf("Lv %d", level), level > 1, level < progress.MaxLevel); by != 0 {
			d.Creatures[i].Level = level + by
		}
		if by := s.step(ui.Rect{X: name.X + 128, Y: row.Y, W: 110, H: row.H}, fmt.Sprintf("x%d", max(1, c.Count)), true, p.foesOut() < playtest.MostCreatures && c.Count < encounter.MaxCount); by != 0 {
			p.countFoe(i, by)
			return
		}
	}
}

// panelList draws a list with one choice in a row, that the wheel moves, and
// gives the one used, or -1.
func (s *scene) panelList(r ui.Rect, labels []string, on int, first *int) int {
	k, used := s.hud, -1
	shown := max(1, int((r.H+panelGap)/(panelRow+panelGap)))
	*first = min(max(*first+wheelTurns(k, r), 0), max(0, len(labels)-shown))
	for i := *first; i < len(labels) && i < *first+shown; i++ {
		b := ui.Rect{X: r.X, Y: r.Y + float32(i-*first)*(panelRow+panelGap), W: r.W - 14, H: panelRow}
		if s.pick(b, labels[i], i == on, true) {
			used = i
		}
	}
	drawScroll(k, ui.Rect{X: r.X + r.W - 6, Y: r.Y, W: 6, H: float32(shown)*(panelRow+panelGap) - panelGap}, *first, shown, len(labels))
	return used
}

// drawPanelQuest draws the quests, the steps of the one chosen, and the Home
// Keep's stage.
func (s *scene) drawPanelQuest(p *playPanel, r ui.Rect) {
	d := &p.draft
	foot := float32(rpgSecHead + panelRow + rpgSecPad)
	left := ui.Rect{X: r.X, Y: r.Y, W: r.W*0.42 - rpgGap/2, H: r.H - foot - 10}
	quests := quest.Written().Quests
	labels, on := []string{"No quest"}, 0
	for i, q := range quests {
		labels = append(labels, q.Name)
		if q.ID == d.Quest {
			on = i + 1
		}
	}
	if i := s.panelList(s.section(left, "Quest", "", ""), labels, on, &p.quest); i == 0 {
		p.setQuest("")
		return
	} else if i > 0 {
		p.setQuest(quests[i-1].ID)
		return
	}
	right := ui.Rect{X: left.X + left.W + rpgGap, Y: r.Y, W: r.W - left.W - rpgGap, H: left.H}
	in := s.section(right, "Step", "", "")
	if s.pick(ui.Rect{X: in.X, Y: in.Y, W: in.W, H: panelRow}, "Every other quest is done too", d.AllQuests, true) {
		d.AllQuests = !d.AllQuests
	}
	in.Y, in.H = in.Y+panelRow+10, in.H-panelRow-10
	if on > 0 {
		q := quests[on-1]
		steps := make([]string, len(q.Steps))
		for i, one := range q.Steps {
			steps[i] = fmt.Sprintf("%d. %s", i+1, one.Objective)
		}
		if i := s.panelList(in, steps, p.stepNow(q), &p.step); i >= 0 {
			d.Step = q.Steps[i].ID
		}
	}
	in = s.section(ui.Rect{X: r.X, Y: r.Y + r.H - foot, W: r.W, H: foot}, "Home Keep", "how far it is built", "")
	stages := homekeep.Built().Stages
	labels = nil
	for _, one := range stages {
		labels = append(labels, one.Name)
	}
	if i := s.picks(in, len(labels), labels, func(i int) bool { return d.HomeStage == stages[i].Stage }, nil); i >= 0 {
		d.HomeStage = stages[i].Stage
	}
}
