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
	family progress.Type
	age    float64
}

// levels is what the HUD shows of the keeper's levels.
type levels struct {
	seen    bool // a Progress has come since joining
	ticks   []xpTick
	floats  []xpFloat // +XP rising from what gave it (#367 part 4)
	fill    stripFill // how full the HUD strip's XP bar shows (#367 part 4)
	banners []levelUp // the first shows; the rest wait
	// wait holds them until the end of a quest is closed: the level of a
	// weapon nobody has been shown yet says nothing.
	wait bool
}

// learnProgress takes the server's Progress: the weapon in hand and its
// Twists, and, after the first since joining, a +XP rising from what gave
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
	for _, f := range progress.AllBuilt() {
		was, is := old.Weapons[f].Level, now.Weapons[f].Level
		before := old
		for level := was + 1; level <= is; level++ {
			after := before
			after.Weapons[f].Level = level
			// The banner says what the level gives, and where (#338): its
			// damage first (#367).
			more := fmt.Sprintf("+%d%% %s", percent(t.Power.WeaponHarm), levelGains(f))
			switch {
			case level >= t.MasteryLevel && len(combat.Of(f).Due(t, after)) > len(combat.Of(f).Due(t, before)):
				more += " · Pick your mastery! Press K"
			case len(combat.Of(f).Due(t, after)) > len(combat.Of(f).Due(t, before)):
				more += " · Pick a Twist! Press K"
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
func newSkill(w *combat.Weapon, after progress.Character, f progress.Type) string {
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
	if len(lv.banners) > 0 && !lv.wait {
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
	if len(lv.banners) > 0 && !lv.wait {
		h = levelBannerHeight(lv.banners[0])
	}
	return levelBannerTop + h + 16
}

// weaponIcon is the menu icon standing for a weapon family.
func weaponIcon(f progress.Type) ui.Icon {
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
	if len(lv.banners) == 0 || lv.wait {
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
		drawWeaponIcon(k, ix, iy, icon, b.family, ink)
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
	family progress.Type
	chosen bool // a weapon was chosen in the pane; else the one in hand shows
	// putting is the skill (its place) whose "Put on bar" was clicked:
	// its tile shows the four slot buttons (#371). 0 for none.
	putting int
	// choosing says the choice screen shows, for a pick place (#477).
	choosing bool
	place    int
}

const talentWeaponGap = 8

// talentDetail is the least height of a row of the list with a weapon's
// experience in it. Lower rows have its name and its level alone (talentRow).
const talentDetail = 62

// talentGap is the gap between two rows: a long list has a small one.
func talentGap(rows int) float32 {
	if rows > 8 {
		return 3
	}
	return talentWeaponGap
}

// talentWeaponRowHeight fits so many weapons in the left side of Talents
// & Abilities, however many a keeper has.
func talentWeaponRowHeight(tall float32, rows int) float32 {
	return min(92, (tall-float32(rows-1)*talentGap(rows))/float32(rows))
}

// drawTalents draws Talents & Abilities (K): the four weapons at the
// left, each with its Weapon Level and "Pick one!" while a pick waits; at
// the right, the chosen weapon's skills, then its Twists (twistpane.go); or
// the choice screen of a Twist.
func (s *scene) drawTalents(g *game) {
	k := s.hud
	t := progress.Built()
	c := g.progress.Character
	v := &g.rpg.skills
	if v.choosing {
		s.drawTwistChoice(g)
		return
	}
	if !v.chosen {
		v.family = max(0, g.inHand())
	}
	// The bar and a first Twist are picked where weapons are: anywhere
	// outside a fight and outside a dungeon (docs/design.md); the server
	// checks it too.
	why := g.weaponWhy()
	room, closed := s.rpgFrame("TALENTS & ABILITIES", "", "K / ESC Close  ·  Pick Twists at Levels 3, 5, 7 and 9, and a mastery at 10", func(x, y float32) {
		words, ink := "Change Twists for free at a hearth", ui.TextDim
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
	types := talentTypes(c)
	rh := talentWeaponRowHeight(list.H, len(types))
	for i, f := range types {
		r := ui.Rect{X: list.X, Y: list.Y + float32(i)*(rh+talentGap(len(types))), W: list.W, H: rh}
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
		if rh < talentDetail {
			s.talentRow(r, f, c.Weapons[f].Level, len(combat.Of(f).Due(t, c)) > 0) // #469
			if used {
				v.family, v.chosen = f, true
			}
			continue
		}
		side := min(rh-20, 48)
		k.Box(ui.Rect{X: r.X + 8, Y: r.Y + (rh-side)/2, W: side, H: side}, ui.Panel, ui.Border, 1)
		drawWeaponIcon(k, r.X+8+side*0.2, r.Y+(rh-side)/2+side*0.2, side*0.6, f, ui.Gold)
		x := r.X + 8 + side + 10
		wide := r.X + r.W - 8 - x
		nameW := wide
		due := len(combat.Of(f).Due(t, c)) > 0
		if due {
			nameW -= k.Measure("Pick one!", ui.Small, ui.Strong) + 28
		}
		k.Label(x, r.Y+8, fitIn(k, combat.Of(f).Name, ui.Body, ui.Strong, nameW), ui.Body, ui.Strong, ui.Text)
		k.Label(x, r.Y+30, fmt.Sprintf("Weapon Level %d", c.Weapons[f].Level), ui.Small, ui.Strong, ui.TextDim)
		if due {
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
	// The Twists.
	tr := ui.Rect{X: x, Y: ab.Y + ab.H + 12, W: wide}
	tr.H = room.Y + room.H - tr.Y
	s.drawTwists(g, tr, f)
}

// talentTypes gives the weapons the Talents & Abilities list has: the four
// basic ones, and each later one the keeper has (#469).
func talentTypes(c progress.Character) (out []progress.Type) {
	for _, f := range progress.AllBuilt() {
		if f < progress.Basics || c.Has(f) {
			out = append(out, f)
		}
	}
	return out
}

// talentRow draws a weapon's row where there are many: its shape,
// its name and its level on one line, and a gold dot while a pick waits.
func (s *scene) talentRow(r ui.Rect, f progress.Type, level int, due bool) {
	k := s.hud
	side := min(r.H-8, 32)
	drawWeaponIcon(k, r.X+8, r.Y+(r.H-side)/2, side, f, ui.Gold)
	words := fmt.Sprintf("Lv %d", level)
	right := r.X + r.W - 10 - k.Measure(words, ui.Small, ui.Strong)
	k.Label(right, r.Y+(r.H-float32(ui.Small))/2, words, ui.Small, ui.Strong, ui.TextDim)
	x := r.X + 8 + side + 10
	wide := right - 10 - x
	if due {
		wide -= 16
		k.Dot(right-16, r.Y+r.H/2-4, 8, ui.WarmGold, ui.WarmGold, 0)
	}
	k.Label(x, r.Y+(r.H-float32(ui.Body))/2, fitIn(k, combat.Of(f).Name, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
}

// levelChip draws a Twist row's "Level n": gold while a pick waits there,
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
	weaponGives = "Brings damage, Twists and skills. Press K"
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
// Equipped Weapon: "+30% Damage · Twists and skills: Press K" at level 6,
// or weaponGives at level 1.
func weaponGivesAt(t *progress.Tuning, f progress.Type, level int) string {
	if level <= 1 {
		return weaponGives
	}
	return fmt.Sprintf("+%d%% %s · Twists and skills: Press K", percent(t.Power.WeaponHarm*float64(min(level, progress.MaxLevel)-1)), levelGains(f))
}

// levelGains names what a weapon level makes more: its damage, and its
// healing for a weapon that heals or wards (#371 S3: the Ember Censer).
func levelGains(f progress.Type) string {
	if combat.Of(f).Heals() {
		return "Damage and Healing"
	}
	return "Damage"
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

// talentsDue says whether a Twist or a mastery waits to be picked, for any
// weapon: the Talents & Abilities button shows its gold dot (#337).
func talentsDue(c progress.Character, t *progress.Tuning) bool {
	for _, f := range progress.AllBuilt() {
		if len(combat.Of(f).Due(t, c)) > 0 {
			return true
		}
	}
	return false
}

// sampleKeeper is a keeper part way through Season 1, for pictures of the
// Character and Talents & Abilities menus: keeper level 4, the Bow at level 6
// with one Twist picked and one to pick. With -all-weapons they have the later
// weapons too.
func sampleKeeper() progress.Character {
	c := progress.New()
	for f := progress.Type(progress.Basics); allWeapons > 0 && f < progress.Types; f++ {
		if c.Unlock(f) {
			c.Weapons[f].Level = allWeapons
		}
	}
	c.Level, c.XP, c.Hand = 4, 120, progress.Bow
	c.Weapons[progress.SwordShield].Level, c.Weapons[progress.SwordShield].XP = 3, 40
	c.Weapons[progress.Bow].Level, c.Weapons[progress.Bow].XP = 6, 210
	c.Weapons[progress.Bow].Twists.Picks[0] = 1
	return c
}
