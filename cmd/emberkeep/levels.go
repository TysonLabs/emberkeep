package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Season 1 levels on screen (#322): the +XP tick, the level-up banners,
// the Keeper Level and Weapon Level bars, and the Talents & Abilities
// menu (#337, formerly Skills & Perks).
// Words are HearthKeeper's copy on #322. See "Levels" in docs/ui.md.

const (
	xpTickTime      = 1.2 // seconds a +XP tick rises and fades
	xpTickRise      = 40  // design units it rises
	levelBannerTime = 4.0 // seconds a level-up banner shows: time to read what it gives (#338)
	levelBannerFade = 0.25
	levelBannerTop  = 72 // design units from the top of the screen
	levelBannerTall = 56
	levelBannerMore = 28 // more height for what the level gives (#338)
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

// levelUp is a banner: its words, what the level gives under them ("" for
// none), and the weapon it is for, or the keeper.
type levelUp struct {
	words  string
	more   string
	keeper bool
	family progress.Family
	age    float64
}

// levels is what the HUD shows of the keeper's levels.
type levels struct {
	seen    bool // a Progress has come since joining
	ticks   []xpTick
	floats  []xpFloat // +XP rising from what gave it (#367 part 4)
	fill    stripFill // how full the HUD strip's XP bar shows (#367 part 4)
	banners []levelUp // the first shows; the rest wait
}

// learnProgress takes the server's Progress: the weapon in hand and its
// perks, and, after the first since joining, a +XP rising from what gave
// it (a tick by the banner when the server did not say), and for each
// level gained a banner, with the burst of light and the sound cue
// (#367 part 4).
func (g *game) learnProgress(e proto.Progress) {
	old := g.progress.Character
	g.progress = e
	g.wield(e.Character.Hand)
	lv := &g.levels
	if !lv.seen {
		lv.seen = true
		return
	}
	if fs := xpFloats(e); len(fs) > 0 {
		lv.floats = append(lv.floats, fs...)
	} else if e.XP > 0 {
		lv.ticks = append(lv.ticks, xpTick{n: e.XP})
	}
	ups := levelUps(old, e.Character, progress.Built())
	if len(ups) > 0 {
		g.levelBurst()
	}
	lv.banners = append(lv.banners, ups...)
}

// levelUps gives the banners for the levels gained from old to now: the
// keeper's first, then each weapon's, in the copy's words.
func levelUps(old, now progress.Character, t *progress.Tuning) []levelUp {
	var out []levelUp
	for level := old.Level + 1; level <= now.Level; level++ {
		out = append(out, levelUp{words: fmt.Sprintf("Keeper Level %d!", level), more: keeperLevelGives(t), keeper: true})
	}
	for f := progress.Family(0); f < progress.Families; f++ {
		was, is := old.Weapons[f].Level, now.Weapons[f].Level
		before := old
		for level := was + 1; level <= is; level++ {
			after := before
			after.Weapons[f].Level = level
			// The banner says what the level gives, and where (#338): its
			// damage first (#367).
			more := fmt.Sprintf("+%d%% %s", percent(t.Power.WeaponHarm), levelGains(f))
			switch {
			case level >= t.MasteryLevel && before.Weapons[f].Level < t.MasteryLevel:
				more += " · Pick your mastery! Press K"
			case after.PerksDue(t, f) > before.PerksDue(t, f):
				more += " · Pick a perk! Press K"
			case isSkillLevel(t, level):
				more += " · " + newSkill(combat.Of(f), after, f)
			}
			out = append(out, levelUp{words: fmt.Sprintf("%s Level %d!", combat.Of(f).Name, level), more: more, family: f})
			before = after
		}
	}
	return out
}

// newSkill gives a level-up's words for the skill a weapon level brings
// (#371): "New skill: Fire Ring!" when it went on the fighting bar by
// itself, with "Press K to put it on your bar" when the bar was full, and
// "Coming soon!" for a skill level whose skill is not built yet.
func newSkill(w *combat.Weapon, after progress.Character, f progress.Family) string {
	level := after.Weapons[f].Level
	for n := 1; n <= len(w.Skills); n++ {
		if w.Skills[n-1].Level != level {
			continue
		}
		if w.OnBar(n, level, after.Loadout[f]) {
			return fmt.Sprintf("New skill: %s!", w.Skills[n-1].Name)
		}
		return fmt.Sprintf("New skill: %s! Press K to put it on your bar", w.Skills[n-1].Name)
	}
	return "New skill: Coming soon!"
}

// isSkillLevel says whether a weapon level brings a new skill (#338).
func isSkillLevel(t *progress.Tuning, level int) bool {
	for _, l := range t.SkillLevels {
		if l == level {
			return true
		}
	}
	return false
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
	floats := lv.floats[:0]
	for _, f := range lv.floats {
		if f.age += dt; f.age < xpFloatTime {
			floats = append(floats, f)
		}
	}
	lv.floats = floats
	if len(lv.banners) > 0 {
		if lv.banners[0].age += dt; lv.banners[0].age >= levelBannerTime {
			lv.banners = lv.banners[1:]
		}
	}
}

// levelBannerHeight gives the height of one- and two-line banners.
func levelBannerHeight(b levelUp) float32 {
	h := float32(levelBannerTall)
	if b.more != "" {
		h += levelBannerMore
	}
	return h
}

// levelTickTop gives the unmoved top of the XP ticks. They start below the
// banner that is actually showing; two-line banners are taller (#338).
func levelTickTop(lv levels) float32 {
	h := float32(levelBannerTall)
	if len(lv.banners) > 0 {
		h = levelBannerHeight(lv.banners[0])
	}
	return levelBannerTop + h + 16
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
		y := levelTickTop(lv) + float32(i)*4 - rise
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
	words := k.Measure(b.words, ui.Title, ui.Display)
	tall := levelBannerHeight(b)
	if b.more != "" {
		words = max(words, k.Measure(b.more, ui.Heading, ui.Strong))
	}
	wide := 48 + icon + 12 + words
	r := ui.Rect{X: (k.W() - wide) / 2, Y: levelBannerTop, W: wide, H: tall}
	body, edge, ink := ui.Panel, ui.Gold, ui.Gold
	body.A, edge.A, ink.A = uint8(float64(body.A)*alpha), uint8(255*alpha), uint8(255*alpha)
	k.Box(r, body, edge, 2)
	ix, iy := r.X+24, r.Y+(r.H-icon)/2
	if b.keeper {
		drawStar(k.Scale(), ix+icon/2, iy+icon/2, icon/2, ink)
	} else {
		k.Icon(ix, iy, icon, weaponIcon(b.family), ink)
	}
	if b.more == "" {
		k.Label(ix+icon+12, r.Y+(r.H-float32(ui.Title))/2, b.words, ui.Title, ui.Display, ink)
		return
	}
	k.Label(ix+icon+12, r.Y+12, b.words, ui.Title, ui.Display, ink)
	cream := ui.Cream
	cream.A = ink.A
	k.Label(ix+icon+12, r.Y+r.H-14-float32(ui.Heading), b.more, ui.Heading, ui.Strong, cream)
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

// skillsView is the Talents & Abilities menu's state: which weapon shows.
type skillsView struct {
	family progress.Family
	chosen bool // a weapon was chosen in the pane; else the one in hand shows
	// putting is the skill (its place) whose "Put on bar" was clicked:
	// its tile shows the four slot buttons (#371). 0 for none.
	putting int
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

// drawTalents draws Talents & Abilities (K): the four weapons at the
// left, each with its Weapon Level and "Pick one!" while a pick waits; at
// the right, the chosen weapon's skills, then its perks, a row for each
// perk level with its two choices, and the mastery. Picks go to the
// server (PickPerk, PickMastery); its Progress changes the menu.
func (s *scene) drawTalents(g *game) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	v := &g.rpg.skills
	if !v.chosen {
		v.family = g.inHand()
	}
	// Perks change where weapons do: anywhere outside a fight and outside
	// a dungeon (docs/design.md); the server checks it too.
	why := g.weaponWhy()
	room, closed := s.rpgFrame("TALENTS & ABILITIES", "", "K / ESC Close  ·  Pick perks at Levels 3, 5, 7, 9, and 10", func(x, y float32) {
		words, ink := "Change perks and your bar any time outside a fight", ui.TextDim
		if why != "" {
			words, ink = why, ui.Text
		}
		k.Label(x-k.Measure(words, ui.Body, ui.Plain), y-float32(ui.Body)/2, words, ui.Body, ui.Plain, ink)
	})
	if closed {
		g.closeRPG()
		return
	}
	// The weapons.
	lw := min(280, room.W*0.27)
	list := s.section(ui.Rect{X: room.X, Y: room.Y, W: lw, H: room.H}, "YOUR WEAPONS", "", "Pick one to see")
	rh := min(92, (list.H-3*8)/4)
	for f := progress.Family(0); f < progress.Families; f++ {
		r := ui.Rect{X: list.X, Y: list.Y + float32(f)*(rh+8), W: list.W, H: rh}
		used, over := k.Pressed(r, true)
		on := f == v.family
		edge, width := ui.Border, float32(ui.BorderWidth)
		if on || over {
			edge = ui.Gold
		}
		if on {
			width = 2
		}
		k.Box(r, ui.PanelRaised, edge, width)
		side := min(rh-20, 48)
		k.Box(ui.Rect{X: r.X + 8, Y: r.Y + (rh-side)/2, W: side, H: side}, ui.Panel, ui.Border, 1)
		k.Icon(r.X+8+side*0.2, r.Y+(rh-side)/2+side*0.2, side*0.6, weaponIcon(f), ui.Gold)
		x := r.X + 8 + side + 10
		wide := r.X + r.W - 8 - x
		nameW := wide
		if c.PerksDue(t, f) > 0 || c.Weapons[f].Level >= t.MasteryLevel && c.Weapons[f].Mastery == 0 {
			nameW -= k.Measure("Pick one!", ui.Small, ui.Strong) + 28
		}
		k.Label(x, r.Y+8, fitIn(k, combat.Of(f).Name, ui.Body, ui.Strong, nameW), ui.Body, ui.Strong, ui.Text)
		k.Label(x, r.Y+30, fmt.Sprintf("Weapon Level %d", c.Weapons[f].Level), ui.Small, ui.Strong, ui.TextDim)
		if c.PerksDue(t, f) > 0 || c.Weapons[f].Level >= t.MasteryLevel && c.Weapons[f].Mastery == 0 {
			w := k.Measure("Pick one!", ui.Small, ui.Strong) + 20
			pill(k, r.X+r.W-8-w, r.Y+8, "Pick one!", true)
		}
		share, words := levelShare(c.Weapons[f].Level, c.Weapons[f].XP, t.WeaponXP)
		words = strings.TrimSuffix(words, " XP")
		ww := k.Measure(words, ui.Small, ui.Plain)
		k.Bar(ui.Rect{X: x, Y: r.Y + rh - 16, W: wide - ww - 8, H: 6}, share, ui.Gold)
		k.Label(x+wide-ww, r.Y+rh-21, words, ui.Small, ui.Plain, ui.TextDim)
		if used {
			v.family, v.chosen = f, true
		}
	}
	f := v.family
	w := c.Weapons[f]
	x := room.X + lw + rpgGap
	wide := room.X + room.W - x
	// The skills.
	ab := ui.Rect{X: x, Y: room.Y, W: wide, H: rpgSecHead + abilitiesTall + rpgSecPad}
	in := s.section(ab, "ABILITIES", fmt.Sprintf("%s · Weapon Level %d", combat.Of(f).Name, w.Level), skillsGive)
	s.drawAbilities(g, ui.Rect{X: in.X, Y: in.Y, W: in.W, H: abilitiesTall}, f, why) // #371
	// The perks.
	pr := ui.Rect{X: x, Y: ab.Y + ab.H + 12, W: wide}
	pr.H = room.Y + room.H - pr.Y
	ready := ""
	if n := c.PerksDue(t, f); n == 1 {
		ready = "1 perk ready to pick!"
	} else if n > 1 {
		ready = fmt.Sprintf("%d perks ready to pick!", n)
	}
	in = s.section(pr, "PERKS", "Pick one at each perk level", "")
	if ready != "" {
		k.Label(pr.X+pr.W-rpgSecPad-k.Measure(ready, ui.Small, ui.Strong), pr.Y+(rpgSecHead-float32(ui.Small))/2+2, ready, ui.Small, ui.Strong, ui.Gold)
	}
	rows := len(t.Weapons[f].Perks) + 1
	rowH := min(48, (in.H-float32(rows-1)*6)/float32(rows))
	chipW := float32(64)
	cardW := (in.W - chipW - 2*8) / 2
	y := in.Y
	for at, pair := range t.Weapons[f].Perks {
		need := t.PerkLevels[at]
		reached := w.Level >= need
		waits := reached && w.Perks[at] == 0
		levelChip(k, ui.Rect{X: in.X, Y: y, W: chipW, H: rowH}, need, reached, waits)
		for i := range pair {
			r := ui.Rect{X: in.X + chipW + 8 + float32(i)*(cardW+8), Y: y, W: cardW, H: rowH}
			label, can := perkButton(int(w.Perks[at]), i+1, reached)
			can = can && why == ""
			name, line := perkWords(t, f, at, i)
			if s.perkCard(r, name, line, perkTotal(t, c, f, at, i), int(w.Perks[at]) == i+1, reached, need, label, can, waits) {
				g.tell(proto.PickPerk{Family: f, At: at, Choice: i + 1})
			}
		}
		y += rowH + 6
	}
	need := t.MasteryLevel
	reached := w.Level >= need
	levelChip(k, ui.Rect{X: in.X, Y: y, W: chipW, H: rowH}, need, reached, reached && w.Mastery == 0)
	picked, _ := c.Mastered(t, f)
	ms := t.Weapons[f].Masteries
	mw := (in.W - chipW - 8 - float32(len(ms)-1)*8) / float32(max(1, len(ms)))
	for i, m := range ms {
		r := ui.Rect{X: in.X + chipW + 8 + float32(i)*(mw+8), Y: y, W: mw, H: rowH}
		mine := picked.Name == m.Name && w.Mastery == uint8(i+1)
		label, can := perkButton(int(w.Mastery), i+1, reached)
		can = can && why == ""
		line := m.Line
		if reached && w.Mastery == 0 {
			line = "Choose one skill to master!"
		}
		if s.perkCard(r, "Mastery · "+m.Name, line, "", mine, reached, need, label, can, reached && w.Mastery == 0) {
			g.tell(proto.PickMastery{Family: f, Choice: i + 1})
		}
	}
}

// levelChip draws a perk row's "Level n": gold while a pick waits there,
// dim before the weapon reaches it.
func levelChip(k *ui.Kit, r ui.Rect, level int, reached, waits bool) {
	body, edge, ink := ui.PanelRaised, ui.Border, ui.Text
	switch {
	case waits:
		body, edge, ink = ui.WarmGold, ui.WarmGold, ui.TextOnLight
	case !reached:
		ink = ui.TextDim
	}
	k.Box(r, body, edge, ui.BorderWidth)
	k.Label(r.X+(r.W-k.Measure("Level", ui.Small, ui.Plain))/2, r.Y+r.H/2-float32(ui.Small)-1, "Level", ui.Small, ui.Plain, ink)
	n := fmt.Sprint(level)
	k.Label(r.X+(r.W-k.Measure(n, ui.Body, ui.Strong))/2, r.Y+r.H/2, n, ui.Body, ui.Strong, ink)
}

// What the levels give, said plainly (#338, #367).
const (
	weaponGives = "Brings damage, perks and skills. Press K"
	skillsGive  = "New skills at Levels 2, 4, 6 and 8"
)

// percent gives a share as a whole percent: 0.06 is 6.
func percent(share float64) int { return int(math.Round(share * 100)) }

// keeperGives says what a keeper level gives in all (#367): its health
// and its damage, from the tuning, or what levels will give at level 1.
func keeperGives(t *progress.Tuning, level int) string {
	health := t.Health(level)
	if health == 0 {
		return "Level up for more Health and Damage!"
	}
	return fmt.Sprintf("Gives +%d Health · +%d%% Damage", health, percent(t.Power.KeeperHarm*float64(min(level, progress.MaxLevel)-1)))
}

// keeperLevelGives says what one keeper level gives (#367), for its
// banner.
func keeperLevelGives(t *progress.Tuning) string {
	return fmt.Sprintf("+%d Health · +%d%% Damage", t.Power.KeeperHealth, percent(t.Power.KeeperHarm))
}

// weaponGivesAt says what a weapon's level gives in all (#367), for
// Equipped Weapon: "+30% Damage · Perks and skills: Press K" at level 6,
// or weaponGives at level 1.
func weaponGivesAt(t *progress.Tuning, f progress.Family, level int) string {
	if level <= 1 {
		return weaponGives
	}
	return fmt.Sprintf("+%d%% %s · Perks and skills: Press K", percent(t.Power.WeaponHarm*float64(min(level, progress.MaxLevel)-1)), levelGains(f))
}

// levelGains names what a weapon level makes more: its damage, and its
// healing for a weapon that heals or wards (#371 S3: the Ember Censer).
func levelGains(f progress.Family) string {
	if combat.Of(f).Heals() {
		return "Damage and Healing"
	}
	return "Damage"
}

// rankLines are the words of a perk offered again (#338): the data offers
// the level 3 and 5 pairs again at 7 and 9, and a perk picked twice
// counts twice. HearthKeeper's style; any perk not here says "Even
// stronger!".
var rankLines = map[string]string{
	"mighty_slam":    "Shield Slam hits even harder!",
	"quick_slam":     "Shield Slam is ready even sooner!",
	"big_finish":     "Your third swing hits even harder!",
	"long_step":      "Step even further when you swing!",
	"swift_arrows":   "Your arrows fly even faster!",
	"wide_rain":      "Rain of Arrows covers even more ground!",
	"far_shot":       "Far arrows hit even harder!",
	"quick_rain":     "Rain of Arrows is ready even sooner!",
	"lasting_flames": "Burning Ground lasts even longer!",
	"big_blaze":      "Burning Ground covers even more ground!",
	"hot_bolts":      "Fire Bolts hit even harder!",
	"sizzle":         "Fire Bolts burn even longer!",
	"warm_glow":      "Ring of Embers heals even more!",
	"wide_ring":      "Ring of Embers covers even more ground!",
	"hot_wave":       "Ember Wave hits even harder!",
	"quick_ring":     "Ring of Embers is ready even sooner!",
}

// perkRank is how many times a perk is offered up to and with place at:
// 1 the first time, 2 at the place it is offered again.
func perkRank(t *progress.Tuning, f progress.Family, at, i int) int {
	id := t.Weapons[f].Perks[at][i].ID
	n := 0
	for a := 0; a <= at; a++ {
		for _, p := range t.Weapons[f].Perks[a] {
			if p.ID == id {
				n++
			}
		}
	}
	return n
}

// romans are the ranks' numbers on a perk's name.
var romans = [...]string{"", "", " II", " III", " IV"}

// perkWords gives a perk card's name and line: a perk offered again has
// its rank on its name ("Swift Arrows II") and its own line.
func perkWords(t *progress.Tuning, f progress.Family, at, i int) (name, line string) {
	p := t.Weapons[f].Perks[at][i]
	rank := perkRank(t, f, at, i)
	if rank < 2 {
		return p.Name, p.Line
	}
	line = rankLines[p.ID]
	if line == "" {
		line = "Even stronger!"
	}
	return p.Name + romans[min(rank, len(romans)-1)], line
}

// perkTotal gives a perk offered again its total once it stacks: "Now
// +30%" when it is picked here and before, "" otherwise. A wait's perk
// shows its size, as its line says "sooner".
func perkTotal(t *progress.Tuning, c progress.Character, f progress.Family, at, i int) string {
	p := t.Weapons[f].Perks[at][i]
	if perkRank(t, f, at, i) < 2 || int(c.Weapons[f].Perks[at]) != i+1 {
		return ""
	}
	total := 0.0
	for a := 0; a <= at; a++ {
		if pick := int(c.Weapons[f].Perks[a]); pick > 0 && t.Weapons[f].Perks[a][pick-1].ID == p.ID {
			total += math.Abs(t.Weapons[f].Perks[a][pick-1].Amount)
		}
	}
	if total <= math.Abs(p.Amount) {
		return "" // picked here only: nothing stacks yet
	}
	return fmt.Sprintf("Now +%d%%", int(math.Round(total*100)))
}

// comingSkill draws a skill still to come (#338): a dashed tile with a
// padlock, "Lv 2 Skill" and "Coming soon!".
func comingSkill(k *ui.Kit, r ui.Rect, level int) {
	dashed(k, r, ui.Border)
	k.Icon(r.X+14, r.Y+(r.H-18)/2, 18, ui.IconLock, ui.TextDim)
	x := r.X + 44
	k.Label(x, r.Y+r.H/2-float32(ui.Body)-1, fitIn(k, fmt.Sprintf("Lv %d Skill", level), ui.Body, ui.Strong, r.X+r.W-8-x), ui.Body, ui.Strong, ui.TextDim)
	k.Label(x, r.Y+r.H/2+3, fitIn(k, "Coming soon!", ui.Small, ui.Plain, r.X+r.W-8-x), ui.Small, ui.Plain, ui.TextDim)
}

// talentsDue says whether a perk or a mastery waits to be picked, for any
// weapon: the Talents & Abilities button shows its gold dot (#337).
func talentsDue(c progress.Character, t *progress.Tuning) bool {
	for f := progress.Family(0); f < progress.Families; f++ {
		if c.PerksDue(t, f) > 0 || c.Weapons[f].Level >= t.MasteryLevel && c.Weapons[f].Mastery == 0 {
			return true
		}
	}
	return false
}

// perkCard draws a perk or a mastery in a row: its name and line; a gold
// edge and star when picked, with "Chosen"; before its level, a padlock
// and "Reach Level n"; else its button, Pick (gold while a pick waits)
// or Swap. total ("Now +30%", #338) shows in gold before the right end.
// It gives whether the button was used.
func (s *scene) perkCard(r ui.Rect, name, line, total string, picked, reached bool, need int, button string, can, waits bool) bool {
	k := s.hud
	edge, ink := ui.Border, ui.Text
	if picked {
		edge = ui.Gold
	}
	if !reached {
		ink = ui.TextDim
	}
	k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
	x := r.X + 12
	switch {
	case picked:
		drawStar(k.Scale(), x+7, r.Y+r.H/2, 8, ui.Gold)
		x += 22
	case !reached:
		k.Icon(x, r.Y+(r.H-16)/2, 16, ui.IconLock, ui.TextDim)
		x += 24
	}
	rightW := float32(0)
	switch {
	case !reached:
		rightW = k.Measure(fmt.Sprintf("Reach Level %d", need), ui.Small, ui.Plain) + 12
		k.Label(r.X+r.W-rightW, r.Y+(r.H-float32(ui.Small))/2, fmt.Sprintf("Reach Level %d", need), ui.Small, ui.Plain, ui.TextDim)
	case picked:
		rightW = k.Measure("Chosen", ui.Small, ui.Strong) + 20 + 12
		pill(k, r.X+r.W-rightW, r.Y+(r.H-24)/2, "Chosen", false)
	case button != "":
		rightW = 84
	}
	if total != "" {
		tw := k.Measure(total, ui.Small, ui.Strong)
		rightW += tw + 8
		k.Label(r.X+r.W-rightW, r.Y+(r.H-float32(ui.Small))/2, total, ui.Small, ui.Strong, ui.Gold)
	}
	wide := r.X + r.W - rightW - 8 - x
	nw := k.Measure(name, ui.Body, ui.Strong)
	if nw+k.Measure(" — "+line, ui.Small, ui.Plain) <= wide || r.H < 40 {
		name = fitIn(k, name, ui.Body, ui.Strong, wide)
		k.Label(x, r.Y+(r.H-float32(ui.Body))/2, name, ui.Body, ui.Strong, ink)
		rest := fitIn(k, " — "+line, ui.Small, ui.Plain, wide-k.Measure(name, ui.Body, ui.Strong))
		k.Label(x+k.Measure(name, ui.Body, ui.Strong), r.Y+(r.H-float32(ui.Small))/2+1, rest, ui.Small, ui.Plain, ui.TextDim)
	} else {
		k.Label(x, r.Y+r.H/2-float32(ui.Body), fitIn(k, name, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ink)
		k.Label(x, r.Y+r.H/2+2, fitIn(k, line, ui.Small, ui.Plain, wide), ui.Small, ui.Plain, ui.TextDim)
	}
	if button == "" || !reached || picked {
		return false
	}
	kind := ui.Quiet
	if waits {
		kind = ui.Positive
	}
	return k.ButtonArt(ui.Rect{X: r.X + r.W - 80, Y: r.Y + (r.H-30)/2, W: 70, H: 30}, button, ui.Body, kind, can, 0, nil) && can
}

// sampleKeeper is a keeper part way through Season 1, for pictures of the
// Character and Talents & Abilities menus: keeper level 4, the Bow at level 6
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
