package main

import (
	"fmt"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Season 1 levels on screen (#322): the +XP tick, the level-up banners,
// the Keeper Level and Weapon Level bars, and the Skills & Perks pane.
// Words are HearthKeeper's copy on #322. See "Levels" in docs/ui.md.

const (
	xpTickTime      = 1.2 // seconds a +XP tick rises and fades
	xpTickRise      = 40  // design units it rises
	levelBannerTime = 2.5 // seconds a level-up banner shows
	levelBannerFade = 0.25
	levelBannerTop  = 72 // design units from the top of the screen
	levelBannerTall = 56
	levelBarH       = 12
	perkCardH       = 60
	perkRowGap      = 8
	perkLevelW      = 76
	skillsListW     = 280
)

// xpTick is XP the keeper was given, rising by the fighting bar.
type xpTick struct {
	n   int
	age float64
}

// levelUp is a banner: its words, and the weapon it is for, or the keeper.
type levelUp struct {
	words  string
	keeper bool
	family progress.Family
	age    float64
}

// levels is what the HUD shows of the keeper's levels.
type levels struct {
	seen    bool // a Progress has come since joining
	ticks   []xpTick
	banners []levelUp // the first shows; the rest wait
}

// learnProgress takes the server's Progress: the weapon in hand and its
// perks, and, after the first since joining, a +XP tick and a banner for
// each level gained.
func (g *game) learnProgress(e proto.Progress) {
	old := g.progress.Character
	g.progress = e
	g.wield(e.Character.Hand)
	lv := &g.levels
	if !lv.seen {
		lv.seen = true
		return
	}
	if e.XP > 0 {
		lv.ticks = append(lv.ticks, xpTick{n: e.XP})
	}
	lv.banners = append(lv.banners, levelUps(old, e.Character, progress.Built())...)
}

// levelUps gives the banners for the levels gained from old to now: the
// keeper's first, then each weapon's, in the copy's words.
func levelUps(old, now progress.Character, t *progress.Tuning) []levelUp {
	var out []levelUp
	for level := old.Level + 1; level <= now.Level; level++ {
		out = append(out, levelUp{words: fmt.Sprintf("Level %d!", level), keeper: true})
	}
	for f := progress.Family(0); f < progress.Families; f++ {
		was, is := old.Weapons[f].Level, now.Weapons[f].Level
		before := old
		for level := was + 1; level <= is; level++ {
			after := before
			after.Weapons[f].Level = level
			words := fmt.Sprintf("%s Level %d!", combat.Of(f).Name, level)
			switch {
			case level >= t.MasteryLevel && before.Weapons[f].Level < t.MasteryLevel:
				words = fmt.Sprintf("Level %d! Pick your mastery!", level)
			case after.PerksDue(t, f) > before.PerksDue(t, f):
				words = fmt.Sprintf("Level %d! Pick a perk!", level)
			}
			out = append(out, levelUp{words: words, family: f})
			before = after
		}
	}
	return out
}

// pass lets dt seconds pass for the ticks and the banner showing.
func (lv *levels) pass(dt float64) {
	keep := lv.ticks[:0]
	for _, t := range lv.ticks {
		if t.age += dt; t.age < xpTickTime {
			keep = append(keep, t)
		}
	}
	lv.ticks = keep
	if len(lv.banners) > 0 {
		if lv.banners[0].age += dt; lv.banners[0].age >= levelBannerTime {
			lv.banners = lv.banners[1:]
		}
	}
}

// weaponIcon is the menu icon standing for a weapon family.
func weaponIcon(f progress.Family) ui.Icon {
	switch f {
	case progress.Bow:
		return ui.IconTarget
	case progress.FireStaff:
		return ui.IconFlame
	case progress.EmberCenser:
		return ui.IconFriends
	}
	return ui.IconSword
}

// drawLevels draws the banner showing at the top middle, and the +XP
// ticks under it.
func (s *scene) drawLevels(lv levels, still bool) {
	k := s.hud
	for i, t := range lv.ticks {
		share := t.age / xpTickTime
		rise := float32(xpTickRise * share)
		if still {
			rise = 0
		}
		c := ui.Gold
		c.A = uint8(255 * math.Min(1, 2*(1-share)))
		words := fmt.Sprintf("+%d XP", t.n)
		x := (k.W()-k.Measure(words, ui.Heading, ui.Strong))/2 + 9
		y := levelBannerTop + levelBannerTall + 16 + float32(i)*4 - rise
		drawSparkle(k.Scale(), x-18, y+4, 12, c)
		k.Outlined(x, y, words, ui.Heading, ui.Strong, c)
	}
	if len(lv.banners) == 0 {
		return
	}
	b := lv.banners[0]
	alpha := math.Min(1, math.Min(b.age, levelBannerTime-b.age)/levelBannerFade)
	if still {
		alpha = 1
	}
	icon := float32(28)
	wide := 48 + icon + 12 + k.Measure(b.words, ui.Title, ui.Display)
	r := ui.Rect{X: (k.W() - wide) / 2, Y: levelBannerTop, W: wide, H: levelBannerTall}
	body, edge, ink := ui.Panel, ui.Gold, ui.Gold
	body.A, edge.A, ink.A = uint8(float64(body.A)*alpha), uint8(255*alpha), uint8(255*alpha)
	k.Box(r, body, edge, 2)
	ix, iy := r.X+24, r.Y+(r.H-icon)/2
	if b.keeper {
		drawStar(k.Scale(), ix+icon/2, iy+icon/2, icon/2, ink)
	} else {
		k.Icon(ix, iy, icon, weaponIcon(b.family), ink)
	}
	k.Label(ix+icon+12, r.Y+(r.H-float32(ui.Title))/2, b.words, ui.Title, ui.Display, ink)
}

// drawSparkle draws a four-pointed sparkle of side d at x, y (its top left),
// in design units.
func drawSparkle(scale, x, y, d float32, c color.RGBA) {
	cx, cy, r, w := (x+d/2)*scale, (y+d/2)*scale, d/2*scale, d/7*scale
	pts := [][2]rl.Vector2{
		{rl.NewVector2(cx, cy-r), rl.NewVector2(cx+w, cy)},
		{rl.NewVector2(cx+r, cy), rl.NewVector2(cx, cy+w)},
		{rl.NewVector2(cx, cy+r), rl.NewVector2(cx-w, cy)},
		{rl.NewVector2(cx-r, cy), rl.NewVector2(cx, cy-w)},
	}
	mid := rl.NewVector2(cx, cy)
	for _, p := range pts {
		rl.DrawTriangle(mid, p[0], p[1], c)
		rl.DrawTriangle(mid, p[1], p[0], c)
		side := rl.NewVector2(2*cx-p[1].X, 2*cy-p[1].Y)
		rl.DrawTriangle(mid, p[0], side, c)
		rl.DrawTriangle(mid, side, p[0], c)
	}
}

// drawStar draws a five-pointed star round cx, cy of radius r, in design
// units.
func drawStar(scale, cx, cy, r float32, c color.RGBA) {
	mid := rl.NewVector2(cx*scale, cy*scale)
	at := func(i int, rad float32) rl.Vector2 {
		a := -math.Pi/2 + float64(i)*math.Pi/5
		return rl.NewVector2((cx+rad*float32(math.Cos(a)))*scale, (cy+rad*float32(math.Sin(a)))*scale)
	}
	for i := 0; i < 10; i++ {
		ra, rb := r, r*0.45
		if i%2 == 1 {
			ra, rb = rb, ra
		}
		a, b := at(i, ra), at(i+1, rb)
		rl.DrawTriangle(mid, a, b, c)
		rl.DrawTriangle(mid, b, a, c)
	}
}

// levelShare gives how far a level is to the next, from 0 to 1, and the
// words at the bar's right: "120 / 400 XP", or "Top level!" at the top.
func levelShare(level, xp int, curve [progress.MaxLevel - 1]int) (float32, string) {
	if level >= progress.MaxLevel || level < 1 {
		return 1, "Top level!"
	}
	need := curve[level-1]
	return float32(xp) / float32(max(1, need)), fmt.Sprintf("%d / %d XP", xp, need)
}

// drawLevelBar draws a level and its bar in a row: "Keeper Level 4" at the
// left, the XP at the right, the bar under them.
func (s *scene) drawLevelBar(r ui.Rect, label string, level, xp int, curve [progress.MaxLevel - 1]int) {
	k := s.hud
	share, right := levelShare(level, xp, curve)
	k.Label(r.X, r.Y, fmt.Sprintf("%s %d", label, level), ui.Body, ui.Strong, ui.Text)
	k.Label(r.X+r.W-k.Measure(right, ui.Small, ui.Plain), r.Y+2, right, ui.Small, ui.Plain, ui.TextDim)
	bar := ui.Rect{X: r.X, Y: r.Y + float32(ui.Body) + 8, W: r.W, H: levelBarH}
	k.Box(bar.Inset(-2), ui.Panel, ui.Border, ui.BorderWidth)
	k.Bar(bar, share, ui.Gold)
}

// drawKeeperLevels draws the Keeper Level and, beside it, the Weapon Level
// of the weapon in hand, for the Progress pane, from y; it gives the
// bottom.
func (s *scene) drawKeeperLevels(g *game, x, y, wide float32) float32 {
	t := progress.Built()
	c := g.progress.Character
	f := g.inHand()
	k := s.hud
	k.Label(x, y, "KEEPER", ui.Heading, ui.Display, ui.Gold)
	words := "Skills & Perks"
	if t := progress.Built(); c.PerksDue(t, f) > 0 {
		words = "Skills & Perks · Pick one!"
	}
	bw := k.Measure(words, ui.Body, ui.Strong) + 40
	if k.Button(ui.Rect{X: x + wide - bw, Y: y - 4, W: bw, H: 30}, words, ui.Quiet, true) {
		g.openSkills()
	}
	// My Gear (#323) opens from here too: the game menu has no room for
	// another row.
	gw := k.Measure("My Gear", ui.Body, ui.Strong) + 40
	if k.Button(ui.Rect{X: x + wide - bw - 12 - gw, Y: y - 4, W: gw, H: 30}, "My Gear", ui.Quiet, true) {
		g.openGear()
	}
	y += 36
	// Side by side: the weapon in hand is named in the facts above.
	half := (wide - 24) / 2
	s.drawLevelBar(ui.Rect{X: x, Y: y, W: half, H: 40}, "Keeper Level", c.Level, c.XP, t.KeeperXP)
	w := c.Weapons[f]
	s.drawLevelBar(ui.Rect{X: x + half + 24, Y: y, W: half, H: 40}, "Weapon Level", w.Level, w.XP, t.WeaponXP)
	return y + 48
}

// skillsView is the Skills & Perks pane's state: which weapon shows.
type skillsView struct {
	family progress.Family
	chosen bool // a weapon was chosen in the pane; else the one in hand shows
}

// openSkills opens the Skills & Perks pane at the weapon in hand.
func (g *game) openSkills() {
	g.menu.pane = paneSkills
	g.menu.skills = skillsView{}
}

// perkButton gives a perk card's button: its words and whether it works.
// "" is no button: the card is the pick.
func perkButton(picked, choice int, reached bool) (string, bool) {
	switch {
	case !reached:
		return "", false
	case picked == choice:
		return "", false
	case picked == 0:
		return "Pick", true
	}
	return "Swap", true
}

// drawSkills draws the Skills & Perks pane: the four weapons with their
// Weapon Level at the left, and the perks and mastery of the one chosen
// at the right.
func (s *scene) drawSkills(g *game) {
	k := s.hud
	p, back := s.paneFrame("SKILLS & PERKS", "Change perks any time outside a fight.")
	if back {
		g.menu.pane = paneProgress // Skills & Perks opens from Progress
		return
	}
	t := progress.Built()
	c := g.progress.Character
	v := &g.menu.skills
	if !v.chosen {
		v.family = g.inHand()
	}
	top := p.Y + codexHead + 20
	left := p.X + codexEdge
	y := top
	for f := progress.Family(0); f < progress.Families; f++ {
		r := ui.Rect{X: left, Y: y, W: skillsListW, H: 76}
		on := f == v.family
		edge := ui.Border
		if on {
			edge = ui.Gold
		}
		k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
		k.Icon(r.X+12, r.Y+10, 20, weaponIcon(f), ui.Gold)
		name := combat.Of(f).Name
		if due := c.PerksDue(t, f); due > 0 {
			name += " · Pick one!"
		}
		k.Label(r.X+40, r.Y+10, name, ui.Body, ui.Strong, ui.Text)
		s.drawLevelBar(ui.Rect{X: r.X + 12, Y: r.Y + 36, W: r.W - 24, H: 32}, "Weapon Level", c.Weapons[f].Level, c.Weapons[f].XP, t.WeaponXP)
		if px, py, _ := k.Pointer(); rl.IsMouseButtonPressed(rl.MouseButtonLeft) && r.Has(px, py) {
			v.family, v.chosen = f, true
		}
		y += 84
	}

	// The chosen weapon's perks: a row for each perk level, two cards in
	// each, then the mastery.
	f := v.family
	w := c.Weapons[f]
	x := left + skillsListW + 24
	wide := p.X + p.W - codexEdge - x
	cardW := (wide - perkLevelW - 16) / 2
	y = top
	for at, pair := range t.Weapons[f].Perks {
		need := t.PerkLevels[at]
		reached := w.Level >= need
		ink := ui.Text
		if !reached {
			ink = ui.TextDim
		}
		k.Label(x, y+(perkCardH-float32(ui.Body))/2, fmt.Sprintf("Level %d", need), ui.Body, ui.Strong, ink)
		for i, perk := range pair {
			r := ui.Rect{X: x + perkLevelW + float32(i)*(cardW+16), Y: y, W: cardW, H: perkCardH}
			label, can := perkButton(int(w.Perks[at]), i+1, reached)
			if s.perkCard(r, perk.Name, perk.Line, int(w.Perks[at]) == i+1, reached, label, can) {
				g.tell(proto.PickPerk{Family: f, At: at, Choice: i + 1})
			}
		}
		y += perkCardH + perkRowGap
	}
	need := t.MasteryLevel
	reached := w.Level >= need
	ink := ui.Text
	if !reached {
		ink = ui.TextDim
	}
	k.Label(x, y+(perkCardH-float32(ui.Body))/2, fmt.Sprintf("Level %d", need), ui.Body, ui.Strong, ink)
	picked, _ := c.Mastered(t, f)
	for i, m := range t.Weapons[f].Masteries {
		r := ui.Rect{X: x + perkLevelW + float32(i)*(cardW+16), Y: y, W: cardW, H: perkCardH}
		mine := picked.Name == m.Name && w.Mastery == uint8(i+1)
		label, can := perkButton(int(w.Mastery), i+1, reached)
		if s.perkCard(r, m.Name, m.Line, mine, reached, label, can) {
			g.tell(proto.PickMastery{Family: f, Choice: i + 1})
		}
	}
	y += perkCardH + 8
	if reached && w.Mastery == 0 {
		k.Label(x+perkLevelW, y, "Choose one skill to master!", ui.Small, ui.Strong, ui.Gold)
	}
	s.drawHintRow([]menuHint{{key: "ESC", words: "Back to Menu"}, {key: "Mouse", words: "Click"}})
}

// perkCard draws a perk or a mastery: its name and line, a gold edge when
// picked, dim before its level, and its button. It gives whether the
// button was used.
func (s *scene) perkCard(r ui.Rect, name, line string, picked, reached bool, button string, can bool) bool {
	k := s.hud
	edge, ink, dim := ui.Border, ui.Text, ui.TextDim
	if picked {
		edge = ui.Gold
	}
	if !reached {
		ink = ui.TextDim
	}
	k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
	k.Label(r.X+12, r.Y+10, name, ui.Body, ui.Strong, ink)
	k.Label(r.X+12, r.Y+34, line, ui.Small, ui.Plain, dim)
	if picked {
		drawStar(k.Scale(), r.X+r.W-20, r.Y+18, 9, ui.Gold)
	}
	if button == "" {
		return false
	}
	return k.Button(ui.Rect{X: r.X + r.W - 84, Y: r.Y + 8, W: 72, H: 28}, button, ui.Quiet, can) && can
}

// sampleKeeper is a keeper part way through Season 1, for pictures of the
// Progress and Skills & Perks panes: keeper level 4, the Bow at level 6
// with one perk picked and one to pick.
func sampleKeeper() progress.Character {
	c := progress.New()
	c.Level, c.XP, c.Hand = 4, 120, progress.Bow
	c.Weapons[progress.SwordShield].Level, c.Weapons[progress.SwordShield].XP = 3, 40
	c.Weapons[progress.SwordShield].Perks[0] = 1
	c.Weapons[progress.Bow].Level, c.Weapons[progress.Bow].XP = 6, 210
	c.Weapons[progress.Bow].Perks[0] = 2
	return c
}
