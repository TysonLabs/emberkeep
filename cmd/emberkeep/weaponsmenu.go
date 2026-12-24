package main

import (
	"fmt"
	"image/color"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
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
func lockedMake(c progress.Character, slot gear.Slot, l gear.Line) bool {
	return slot == gear.Weapon && madeType(c, l) == progress.NoWeapon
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
const offerTall = 64

// drawWeapons draws Weapons (U): every weapon type by its family, and at
// the right the one chosen, with its level and two skills and Hold it, or
// the quest that gives it. Holding another asks the server (SetWeapon); its
// Progress puts it in hand.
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
	if !g.inHand().Built() {
		s.drawFirstWeapon(g, ui.Rect{X: room.X, Y: room.Y, W: room.W, H: offerTall}, why)
		if g.rpg.open != rpgWeapons {
			return
		}
		room.Y += offerTall + rpgGap
		room.H -= offerTall + rpgGap
	}
	left := ui.Rect{X: room.X, Y: room.Y, W: room.W * 0.56, H: room.H}
	in := s.section(left, "YOUR WEAPONS", "", fmt.Sprintf("%d of %d found", have, int(progress.AllTypes)))
	const label, gap = 76, 8
	rh := (in.H - 3*gap) / float32(progress.Families)
	cw := (in.W - label - 3*gap) / 4
	for m := progress.Family(0); m < progress.Families; m++ {
		y := in.Y + float32(m)*(rh+gap)
		k.Label(in.X, y+(rh-float32(ui.Body))/2, lineWords[gear.LineOf(m.Basic())], ui.Body, ui.Strong, ui.TextDim)
		for i, f := range typesOf(m) {
			r := ui.Rect{X: in.X + label + float32(i)*(cw+gap), Y: y, W: cw, H: rh}
			if s.weaponCell(r, c, f, f == v.pick, f == g.inHand()) {
				v.pick, v.picked = f, true
			}
		}
	}
	right := ui.Rect{X: left.X + left.W + rpgGap, Y: room.Y, H: room.H}
	right.W = room.X + room.W - right.X
	s.drawWeaponCard(g, right, v.pick, why)
}

// weaponCell draws a type's place in the menu, and reports whether it was
// used: its picture and level, or its picture alone, dark, with a padlock.
func (s *scene) weaponCell(r ui.Rect, c progress.Character, f progress.Type, on, hand bool) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	edge, width := ui.Border, float32(ui.BorderWidth)
	if on || over {
		edge = ui.Gold
	}
	if on {
		width = ui.SelectWidth
	}
	has := c.Has(f)
	body := ui.Well
	if has {
		body = ui.PanelRaised
	}
	k.Box(r, body, edge, width)
	side := min(r.H-30, r.W-16, 64)
	s.drawWeapon(r.X+(r.W-side)/2, r.Y+7, side, f, has)
	foot := r.Y + r.H - 20
	if !has {
		k.Icon(r.X+(r.W-14)/2, foot, 14, ui.IconLock, ui.TextDim)
		return used
	}
	words := fmt.Sprintf("Lv %d", c.Weapons[f].Level)
	if hand {
		words = "In hand"
	}
	k.Label(r.X+(r.W-k.Measure(words, ui.Small, ui.Strong))/2, foot, words, ui.Small, ui.Strong, ui.Text)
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
	hand := g.inHand() == f
	edge := ui.Border
	if hand {
		edge = ui.Gold
	}
	k.Box(r, fadedBy(ui.PanelRaised, 0.6), edge, ui.BorderWidth)
	x, wide := r.X+20, r.W-40
	side := min(r.H*0.3, 120)
	if !c.Has(f) {
		s.drawWeapon(r.X+(r.W-side)/2, r.Y+24, side, f, false)
		y := r.Y + 24 + side + 20
		k.LabelIn(ui.Rect{X: x, Y: y, W: wide, H: 28}, "Not yours yet", ui.Heading, ui.Display, ui.Cream)
		k.LabelIn(ui.Rect{X: x, Y: y + 36, W: wide, H: 22}, fitIn(k, lockedWords(quest.Built(), f), ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
		s.drawTryOut(g, ui.Rect{X: x, Y: r.Y + r.H - 16 - 40, W: wide, H: 40}, f, why)
		return
	}
	s.drawWeapon(x, r.Y+16, 56, f, true)
	k.Label(x+70, r.Y+18, fitIn(k, weaponName(f), ui.Heading, ui.Display, wide-70), ui.Heading, ui.Display, ui.Gold)
	k.Label(x+70, r.Y+48, fitIn(k, weaponTags[f], ui.Small, ui.Plain, wide-70), ui.Small, ui.Plain, ui.TextDim)
	y := r.Y + 86
	w := c.Weapons[f]
	k.Label(x, y, fmt.Sprintf("Weapon Level %d", w.Level), ui.Body, ui.Strong, ui.Text)
	xpLine(k, x, y+24, wide, w.Level, w.XP, progress.Built().WeaponXP)
	y += 52
	btn := ui.Rect{X: x, Y: r.Y + r.H - 16 - 40, W: wide, H: 40}
	skills := skillsOf(f)
	th := min(92, (btn.Y-12-y-float32(len(skills)-1)*8)/float32(len(skills)))
	for i, a := range skills {
		s.abilityTile(ui.Rect{X: x, Y: y + float32(i)*(th+8), W: wide, H: th}, a.sk, a.key, th >= 70)
	}
	if hand {
		k.Box(btn, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
		k.LabelIn(btn, "Holding", ui.Body, ui.Strong, ui.Gold)
	} else if k.ButtonArt(btn, "Hold it", ui.Body, ui.Positive, why == "", 0, nil) && why == "" {
		g.pickWeapon(f)
	}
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
		k.Box(r, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
		k.LabelIn(r, "Trying it out!", ui.Body, ui.Strong, ui.Gold)
	case k.ButtonArt(r, "Try it here!", ui.Body, ui.Positive, why == "", 0, nil) && why == "":
		g.pickWeapon(f)
	}
}

// drawBareHands draws Character's weapon box of a keeper with none.
func (s *scene) drawBareHands(g *game, r ui.Rect) {
	k := s.hud
	in := s.section(r, "EQUIPPED WEAPON", "", "")
	k.Label(in.X, in.Y+8, weaponName(progress.NoWeapon), ui.Heading, ui.Strong, ui.Text)
	if k.ButtonArt(ui.Rect{X: in.X, Y: in.Y + 44, W: 180, H: 38}, "Get a weapon", ui.Body, ui.Positive, true, 0, nil) {
		g.openRPG(rpgWeapons)
	}
}

// drawFirstWeapon draws the offer to a keeper with bare hands.
func (s *scene) drawFirstWeapon(g *game, r ui.Rect, why string) {
	k := s.hud
	k.Box(r, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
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
	k.Label(r.X+18, r.Y+(r.H-float32(ui.Body))/2, words, ui.Body, ui.Strong, ui.Cream)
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
