package main

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Weapons (U) with the types that quests unlock (#466): every type there
// will be, a row for each family. One the keeper has is gold with its level;
// one they have not is its shape alone, and choosing it tells the quest that
// gives it. A keeper with bare hands is offered their first at the top:
// "Show me!" takes Pip's lesson, and "I know all this!" gives the four basic
// weapons at once. See "Weapons" in docs/ui.md.

// weaponsView is the state of the Weapons menu.
type weaponsView struct {
	pick   progress.Type // the type at the right
	picked bool          // the keeper chose it; else it is the one in hand
}

// weaponName gives the name of the weapon type in a keeper's hands.
func weaponName(f progress.Type) string {
	if !f.Built() {
		return "No weapon yet"
	}
	return combat.Of(f).Name
}

// handWords gives a held weapon with its level: "Bow · Lv 6".
func handWords(c progress.Character, f progress.Type) string {
	if !f.Built() {
		return weaponName(f)
	}
	return fmt.Sprintf("%s · Lv %d", weaponName(f), c.Weapons[f].Level)
}

// typesOf gives the weapon types of a family, built and planned, in the
// order of the list.
func typesOf(m progress.Family) []progress.Type {
	var out []progress.Type
	for f := progress.Type(0); f < progress.AllTypes; f++ {
		if g, ok := f.Family(); ok && g == m {
			out = append(out, f)
		}
	}
	return out
}

// lockedWords says how a weapon type the keeper has not is found.
func lockedWords(b *quest.Book, f progress.Type) string {
	if q := b.Opens(f); q != nil {
		return "Quest: " + q.Name
	}
	return "Its quest is still to come!"
}

// madeType gives the weapon type the hearth makes for a line: the one in
// hand when it is of that line, else the first the keeper has, else none.
func madeType(c progress.Character, l gear.Line) progress.Type {
	if c.Has(c.Hand) && gear.LineOf(c.Hand) == l {
		return c.Hand
	}
	for _, f := range progress.AllBuilt() {
		if c.Has(f) && gear.LineOf(f) == l {
			return f
		}
	}
	return progress.NoWeapon
}

// lockedMakeWords are said by the hearth for a weapon not found yet.
const lockedMakeWords = "Find this weapon first!"

// lockedMake says whether the hearth would make a weapon of a type the
// keeper has not found.
func lockedMake(c progress.Character, slot loot.Slot, l gear.Line) bool {
	return slot == loot.MainHand && madeType(c, l) == progress.NoWeapon
}

// firstWeaponQuest gives the quest that gives the first weapon, or nil while
// there is none.
func firstWeaponQuest() *quest.Quest { return quest.Built().FirstWeapon() }

// takeLesson asks for the quest that gives the first weapon.
func (g *game) takeLesson(q *quest.Quest) {
	g.tell(proto.QuestAct{Act: proto.QuestTake, Quest: q.ID})
	g.closeRPG()
}

// offerHears takes the server's answer to a dungeon or Sparring start with
// bare hands: a refusal of the first weapon's quest. The keeper's own opens
// Weapons with the offer; a friend's is said. It reports whether it was one.
func (g *game) offerHears(e proto.QuestNote) bool {
	id := ""
	if q := firstWeaponQuest(); q != nil {
		id = q.ID
	}
	if e.Note != proto.NoteQuestRefused || e.Quest != id || g.at.realm == proto.Dungeon {
		return false
	}
	if e.Who != 0 && e.Who != me {
		k, ok := g.keeperOf(e.Who)
		if !ok || k.Weapon.Built() {
			return false
		}
		g.at.asked = 0 // the start was refused: nothing is on its way
		g.say(k.Name + " needs a weapon first! Pip has one.")
		return true
	}
	if g.inHand().Built() {
		return false
	}
	g.at.asked = 0
	g.openRPG(rpgWeapons)
	return true
}

// offerTall is the height of the offer to bare hands.
const offerTall = 56

// skillRow is one row of a weapon's skills: the basic attack, or what is on
// a key of the fighting bar.
type skillRow struct {
	key   string
	n     int           // the skill's place in the weapon, 0 for the basic attack
	sk    *combat.Skill // nil for a key no skill will fill
	level int           // the weapon level that brings it, 0 for one that is there
	badge string        // the Twist and the mastery picked for it, "" for none
	line  string        // what it does, as its Twist has it
}

// skillRows gives a weapon's rows for a keeper: the basic attack (LMB) and
// keys 1 to 4, as its own level and loadout put them. A key that is empty
// has the skill that will come to it, with its level.
func skillRows(t *progress.Tuning, c progress.Character, f progress.Type) []skillRow {
	w := combat.Of(f)
	if w == nil {
		return nil
	}
	on := c.TwistsOn(t, f)
	twisted := w.Twisted(on)
	level, kept := max(1, c.Weapons[f].Level), c.Loadout[f]
	now, later := w.Bar(level, kept), w.Bar(progress.MaxLevel, kept)
	out := []skillRow{{key: "LMB", sk: &w.Basic, line: w.Basic.Note}}
	for i := range now {
		r := skillRow{key: fmt.Sprint(i + 1), n: now[i]}
		if r.n == 0 {
			r.n = later[i]
			if r.n != 0 {
				r.level = w.Pick(r.n).Level
			}
		} else {
			r.badge = twistNames(w, on, r.n)
		}
		if r.n != 0 {
			r.sk = w.Pick(r.n)
			if r.line = r.sk.Note; r.level == 0 {
				r.line = skillLine(twisted, r.n)
			}
		}
		out = append(out, r)
	}
	return out
}

// masteryView is the Mastery row: how far the weapon is to its mastery's
// level, and what is said of it. Mastery has no XP of its own.
type masteryView struct {
	share  float32
	words  string
	picked bool // words are the mastery's name
	due    bool // one can be picked
}

// masteryOf gives a weapon's Mastery row for a keeper.
func masteryOf(t *progress.Tuning, c progress.Character, f progress.Type) masteryView {
	level := max(1, c.Weapons[f].Level)
	if level < t.MasteryLevel {
		return masteryView{share: float32(level) / float32(t.MasteryLevel), words: fmt.Sprintf("Level %d of %d", level, t.MasteryLevel)}
	}
	v := masteryView{share: 1, words: "Coming soon!"}
	for _, r := range twistRows(t, c, f) {
		switch {
		case r.at != progress.TwistMastery:
		case r.state == twistPicked:
			v.words, v.picked = r.picked.Name, true
		case r.state == twistDue:
			v.words, v.due = "Pick one! Press K", true
		}
	}
	return v
}

// The Weapons menu's sizes, in design units.
const (
	weaponGridShare = 0.56 // of the room, for the grid
	weaponFamilyW   = 84   // the families' names
	weaponCellGap   = 8    // between two cells side by side
	weaponRowGap    = 6    // between two families
	weaponFootH     = 22   // under a cell's picture: its level
)

// weaponsPlan is where the parts of Weapons go.
type weaponsPlan struct {
	offer ui.Rect // the offer to bare hands, empty for none
	grid  ui.Rect
	found float32 // the top of the words "4 of 16 found"
	names [progress.Families]ui.Rect
	cells [progress.Families][4]ui.Rect
	card  ui.Rect
}

// planWeapons gives where the parts go in a room; bare says there is the
// offer to bare hands.
func planWeapons(room ui.Rect, bare bool) weaponsPlan {
	var p weaponsPlan
	if bare {
		p.offer = ui.Rect{X: room.X, Y: room.Y, W: room.W, H: offerTall}
		room.Y += offerTall + rpgGap
		room.H -= offerTall + rpgGap
	}
	p.grid = ui.Rect{X: room.X, Y: room.Y, W: room.W * weaponGridShare, H: room.H}
	p.card = ui.Rect{X: p.grid.X + p.grid.W + rpgGap, Y: room.Y, H: room.H}
	p.card.W = room.X + room.W - p.card.X
	const pad, top = 12, 30
	p.found = p.grid.Y + 9
	x, y := p.grid.X+pad+weaponFamilyW, p.grid.Y+top
	cw := (p.grid.X + p.grid.W - pad - x - 3*weaponCellGap) / 4
	ch := (p.grid.Y + p.grid.H - pad - y - 3*weaponRowGap) / float32(progress.Families)
	for m := range p.cells {
		cy := y + float32(m)*(ch+weaponRowGap)
		p.names[m] = ui.Rect{X: p.grid.X + 16, Y: cy, W: weaponFamilyW - 12, H: ch}
		for i := range p.cells[m] {
			p.cells[m][i] = ui.Rect{X: x + float32(i)*(cw+weaponCellGap), Y: cy, W: cw, H: ch}
		}
	}
	return p
}

// weaponCardPlan is where the parts of the weapon chosen go in its card.
type weaponCardPlan struct {
	icon    ui.Rect
	level   ui.Rect // the weapon level, its bar and its XP, in one line
	rows    [1 + progress.BarSlots]ui.Rect
	pics    bool // a row has room for its skill's picture
	mastery ui.Rect
	button  ui.Rect
}

// planWeaponCard gives where they go in the card r at a UI scale: the
// skills' rows take what is left, and are tall enough for their pictures at
// the pictures' own size in the smallest window.
func planWeaponCard(r ui.Rect, scale float32) weaponCardPlan {
	pad, head, line, mast, btn, gap := float32(16), float32(64), float32(24), float32(44), float32(44), float32(8)
	if r.H < 480 { // a small window
		pad, head, line, mast, btn, gap = 10, 48, 20, 34, 40, 4
	}
	x, wide := r.X+16, r.W-32
	var p weaponCardPlan
	p.icon = ui.Rect{X: x, Y: r.Y + pad, W: head, H: head}
	p.level = ui.Rect{X: x, Y: p.icon.Y + head + gap, W: wide, H: line}
	p.button = ui.Rect{X: x, Y: r.Y + r.H - pad - btn, W: wide, H: btn}
	p.mastery = ui.Rect{X: x, Y: p.button.Y - 6 - mast, W: wide, H: mast}
	top := p.level.Y + line + gap
	h := (p.mastery.Y - top) / float32(len(p.rows))
	for i := range p.rows {
		p.rows[i] = ui.Rect{X: x, Y: top + float32(i)*h, W: wide, H: h}
	}
	p.pics = h >= iconNative/scale
	return p
}

// drawWeapons draws Weapons (U): every weapon type by its family, and at
// the right the one chosen, with its level, its basic attack and what is on
// keys 1 to 4, its mastery and Equip Weapon, or the quest that gives it.
// Holding another asks the server (SetWeapon); its Progress puts it in hand.
func (s *scene) drawWeapons(g *game) {
	k := s.hud
	c := g.progress.Character
	why := g.weaponWhy()
	beside := "Switch any time outside a fight"
	if why != "" {
		beside = why
	}
	have := 0
	for _, f := range progress.AllBuilt() {
		if c.Has(f) {
			have++
		}
	}
	room, closed := s.rpgFrame("WEAPONS", beside, "U / ESC Close  ·  Quests give you new weapons  ·  Level each one up on its own!", nil)
	if closed {
		g.closeRPG()
		return
	}
	v := &g.rpg.weapons
	if !v.picked {
		v.pick = max(0, g.inHand())
	}
	bare := !g.inHand().Built()
	p := planWeapons(room, bare)
	if bare {
		s.drawFirstWeapon(g, p.offer, why)
		if g.rpg.open != rpgWeapons {
			return
		}
	}
	k.Box(p.grid, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	found := fmt.Sprintf("%d of %d found", have, int(progress.AllTypes))
	k.Label(p.grid.X+p.grid.W-16-k.Measure(found, ui.Small, ui.Plain), p.found, found, ui.Small, ui.Plain, ui.TextDim)
	for m := range progress.Families {
		n := p.names[m]
		k.Label(n.X, n.Y+(n.H-float32(ui.Body))/2, strings.ToUpper(lineWords[gear.LineOf(m.Basic())]), ui.Body, ui.Strong, ui.TextDim)
		for i, f := range typesOf(m) {
			if s.weaponCell(p.cells[m][i], c, f, f == v.pick, f == g.inHand()) {
				v.pick, v.picked = f, true
			}
		}
	}
	s.drawWeaponCard(g, p.card, v.pick, why)
}

// weaponCell draws a type's place in the menu, and reports whether it was
// used: its picture and level, or its picture alone, dark, with a padlock.
func (s *scene) weaponCell(r ui.Rect, c progress.Character, f progress.Type, on, hand bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	has := c.Has(f)
	body, edge, width := ui.PanelRaised, fadedBy(ui.Border, 0.7), float32(ui.BorderWidth)
	if !has {
		body, edge = ui.Well, fadedBy(ui.Border, 0.4)
	}
	if on || over {
		edge = ui.Gold
	}
	if on {
		width = ui.SelectWidth
	}
	k.Box(r, body, edge, width)
	foot := ui.Rect{X: r.X, Y: r.Y + r.H - weaponFootH, W: r.W, H: weaponFootH - 4}
	side := min(foot.Y-r.Y, r.W-16, 64)
	s.drawWeapon(r.X+(r.W-side)/2, r.Y+(foot.Y-r.Y-side)/2+1, side, f, has)
	switch {
	case !has:
		k.Icon(r.X+(r.W-14)/2, foot.Y+(foot.H-14)/2, 14, ui.IconLock, ui.TextDim)
	case hand:
		w := k.Measure("In Hand", ui.Small, ui.Strong) + 20
		tag := ui.Rect{X: r.X + (r.W-w)/2, Y: foot.Y - 1, W: w, H: foot.H}
		k.Inner(tag, fadedBy(ui.Gold, 0.16), ui.Gold, ui.BorderWidth)
		k.LabelIn(tag, "In Hand", ui.Small, ui.Strong, ui.Gold)
	default:
		k.LabelIn(foot, fmt.Sprintf("Lv %d", c.Weapons[f].Level), ui.Small, ui.Strong, ui.Text)
	}
	return used
}

// lockedTint darkens the picture of a weapon type the keeper has not found.
var lockedTint = color.RGBA{0x5C, 0x54, 0x4A, 0xFF}

// drawWeapon draws a weapon type in the menu, in a square of side from x, y:
// the picture of the weapon as it is built, dark for one the keeper has not
// found. A type with no picture yet has its shape.
func (s *scene) drawWeapon(x, y, side float32, f progress.Type, has bool) {
	tint, ink := lockedTint, ui.Border
	if has {
		tint, ink = ui.White, ui.Gold
	}
	if draw := s.icons.weapon(f); draw != nil {
		draw(pixels(s.hud, ui.Rect{X: x, Y: y, W: side, H: side}), tint)
		return
	}
	drawWeaponShape(s.hud, x, y, side, f, ink)
}

// drawWeaponCard draws the chosen type at the right of the menu.
func (s *scene) drawWeaponCard(g *game, r ui.Rect, f progress.Type, why string) {
	k := s.hud
	c := g.progress.Character
	k.Box(r, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	p := planWeaponCard(r, k.Scale())
	x, wide := p.button.X, p.button.W
	if !c.Has(f) {
		side := min(r.H*0.3, 120)
		s.drawWeapon(r.X+(r.W-side)/2, r.Y+24, side, f, false)
		y := r.Y + 24 + side + 20
		k.LabelIn(ui.Rect{X: x, Y: y, W: wide, H: 28}, "Not yours yet", ui.Heading, ui.Strong, ui.Text)
		k.LabelIn(ui.Rect{X: x, Y: y + 36, W: wide, H: 22}, fitIn(k, lockedWords(quest.Built(), f), ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.TextDim)
		s.drawTryOut(g, p.button, f, why)
		return
	}
	t, w := progress.Built(), c.Weapons[f]
	s.drawWeapon(p.icon.X, p.icon.Y, p.icon.W, f, true)
	tx := p.icon.X + p.icon.W + 14
	mid := p.icon.Y + p.icon.H/2
	k.Label(tx, mid-float32(ui.Heading)-1, fitIn(k, weaponName(f), ui.Heading, ui.Strong, x+wide-tx), ui.Heading, ui.Strong, ui.Gold)
	k.Label(tx, mid+5, fitIn(k, weaponTags[f], ui.Small, ui.Plain, x+wide-tx), ui.Small, ui.Plain, ui.TextDim)
	words := fmt.Sprintf("Weapon Level %d", w.Level)
	ww := k.Measure(words, ui.Body, ui.Strong) + 14
	k.Label(x, p.level.Y+(p.level.H-float32(ui.Body))/2, words, ui.Body, ui.Strong, ui.Text)
	xpLine(k, x+ww, p.level.Y+(p.level.H-float32(ui.Small))/2, wide-ww, w.Level, w.XP, t.WeaponXP)
	for i, row := range skillRows(t, c, f) {
		if i > 0 {
			k.Hair(p.rows[i].X, p.rows[i].Y, wide)
		}
		s.drawSkillRow(p.rows[i], row, p.pics)
	}
	s.drawMastery(p.mastery, masteryOf(t, c, f))
	switch {
	case g.inHand() == f:
		inHandMark(k, p.button, "In Hand")
	case k.ButtonArt(p.button, "Equip Weapon", ui.Body, ui.Primary, why == "", 0, nil) && why == "":
		g.pickWeapon(f)
	}
}

// inHandMark draws, where the main button would be, that there is nothing
// to do: a gold outline round its words.
func inHandMark(k *ui.Kit, r ui.Rect, words string) {
	k.Box(r, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
	k.LabelIn(r, words, ui.Body, ui.Strong, ui.Gold)
}

// drawSkillRow draws a skill's row: its picture, its name and its key, and
// the Twist on for it in a gold badge; or, for a key that is still empty,
// the skill to come, dim, with a padlock and "Level 6". Its line is in its
// tooltip.
func (s *scene) drawSkillRow(r ui.Rect, row skillRow, pics bool) {
	k := s.hud
	key := "[" + row.key + "]"
	x, right := r.X, r.X+r.W
	if row.sk == nil {
		k.Label(x, r.Y+(r.H-float32(ui.Body))/2, "Empty "+key, ui.Body, ui.Plain, ui.TextDim)
		return
	}
	ink, tint := ui.Text, ui.White
	if row.level > 0 {
		ink, tint = ui.TextDim, fadedBy(ui.White, 0.4)
	}
	if pics {
		side := min(r.H, 48)
		if draw := s.icons.skill(row.sk.Name); draw != nil {
			draw(pixels(k, ui.Rect{X: x, Y: r.Y + (r.H-side)/2, W: side, H: side}), tint)
		}
		x += 48 + 12
	}
	if row.level > 0 {
		words := fmt.Sprintf("Level %d", row.level)
		right -= k.Measure(words, ui.Small, ui.Strong)
		k.Label(right, r.Y+(r.H-float32(ui.Small))/2, words, ui.Small, ui.Strong, ui.TextDim)
		right -= 20
		k.Icon(right, r.Y+(r.H-14)/2, 14, ui.IconLock, ui.TextDim)
		right -= 10
	}
	keyW := k.Measure(key, ui.Small, ui.Plain) + 6
	name := fitIn(k, row.sk.Name, ui.Body, ui.Strong, right-x-keyW)
	nameW := k.Measure(name, ui.Body, ui.Strong)
	y := r.Y + (r.H-float32(ui.Body))/2
	title, line := row.sk.Name, row.line
	if row.badge != "" {
		title += " · " + row.badge
		if room := right - x - nameW - keyW - 12; k.ChipWidth(row.badge) <= room {
			k.Chip(right-k.ChipWidth(row.badge), r.Y+(r.H-24)/2, row.badge, ui.Gold)
		} else { // too long to stand beside the name: under it
			y = r.Y + r.H/2 - float32(ui.Body) - 1
			drawStar(k.Scale(), x+6, y+27, 6, ui.Gold)
			k.Label(x+18, y+20, fitIn(k, row.badge, ui.Small, ui.Strong, right-x-18), ui.Small, ui.Strong, ui.Gold)
		}
	}
	k.Label(x, y, name, ui.Body, ui.Strong, ink)
	k.Label(x+nameW+6, y+2, key, ui.Small, ui.Plain, ui.TextDim)
	k.Tooltip(r, title, line)
}

// drawMastery draws the Mastery row: the bar to the level that opens it,
// then the mastery picked, with a star, or that one can be picked.
func (s *scene) drawMastery(r ui.Rect, v masteryView) {
	k := s.hud
	k.Hair(r.X, r.Y, r.W)
	y := r.Y + (r.H-float32(ui.Body))/2
	k.Label(r.X, y, "Mastery", ui.Body, ui.Strong, ui.Text)
	x := r.X + k.Measure("Mastery", ui.Body, ui.Strong) + 14
	ink, face := ui.TextDim, ui.Plain
	if v.picked || v.due {
		ink, face = ui.Gold, ui.Strong
	}
	right := r.X + r.W - k.Measure(v.words, ui.Small, face)
	k.Label(right, y+2, v.words, ui.Small, face, ink)
	if v.picked {
		right -= 18
		drawStar(k.Scale(), right+7, r.Y+r.H/2, 7, ui.Gold)
	}
	k.Bar(ui.Rect{X: x, Y: r.Y + (r.H-6)/2, W: right - 14 - x, H: 6}, v.share, ui.Gold)
}

// mayTry says whether the training grounds lend a type the keeper has not
// found (#469): one that is built.
func (g *game) mayTry(f progress.Type) bool {
	return f.Built() && g.at.realm == proto.Grounds && !g.progress.Character.Has(f)
}

// drawTryOut draws, in the training grounds, the button that lends a weapon
// not found yet, to try it on the dummy.
func (s *scene) drawTryOut(g *game, r ui.Rect, f progress.Type, why string) {
	k := s.hud
	switch {
	case !g.mayTry(f):
	case g.inHand() == f:
		inHandMark(k, r, "Trying it out!")
	case k.ButtonArt(r, "Try it here!", ui.Body, ui.Primary, why == "", 0, nil) && why == "":
		g.pickWeapon(f)
	}
}

// drawBareHands draws Character's weapon box of a keeper with none.
func (s *scene) drawBareHands(g *game, r ui.Rect) {
	k := s.hud
	in := s.section(r, "EQUIPPED WEAPON", "", "")
	k.Label(in.X, in.Y+8, weaponName(progress.NoWeapon), ui.Heading, ui.Strong, ui.Text)
	if k.ButtonArt(ui.Rect{X: in.X, Y: in.Y + 44, W: 180, H: 38}, "Get a weapon", ui.Body, ui.Primary, true, 0, nil) {
		g.openRPG(rpgWeapons)
	}
}

// drawFirstWeapon draws the offer to a keeper with bare hands.
func (s *scene) drawFirstWeapon(g *game, r ui.Rect, why string) {
	k := s.hud
	k.Box(r, ui.PanelRaised, ui.Gold, ui.BorderWidth)
	q := firstWeaponQuest()
	bw := float32(180)
	know := ui.Rect{X: r.X + r.W - 14 - bw, Y: r.Y + (r.H-40)/2, W: bw, H: 40}
	words := "You need a weapon first. Pip has one for you!"
	if q == nil {
		words = "You need a weapon first."
	}
	kind := ui.Primary
	if q != nil {
		kind = ui.Quiet
		show := know
		show.X -= bw + 12
		if k.ButtonArt(show, "Show me!", ui.Body, ui.Primary, why == "", 0, nil) && why == "" {
			g.takeLesson(q)
			return
		}
	}
	k.Label(r.X+18, r.Y+(r.H-float32(ui.Body))/2, words, ui.Body, ui.Strong, ui.Text)
	if k.ButtonArt(know, "I know all this!", ui.Body, kind, why == "", 0, nil) && why == "" {
		g.tell(proto.QuestAct{Act: proto.QuestKnowAll})
	}
}

// demoWeapons sets Weapons for a picture (-menu): weapons-bare is a keeper
// with nothing unlocked, and weapons-locked has a locked type chosen.
func demoWeapons(g *game, what string) {
	switch what {
	case "weapons-bare":
		g.progress.Character = progress.Newcomer()
		g.gear.last = proto.Gear{Kit: gear.StartBare(gear.Built())}
		g.wield(progress.NoWeapon)
	case "weapons-locked":
		g.rpg.weapons = weaponsView{pick: progress.GreatAxe, picked: true}
	}
}
