package main

import (
	"fmt"
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The keeper menus as drawn, after design's approved mock-ups (#337,
// design/ui/review/rpg_menu_*.png on design/ui-pass-1 at 8bd1ef4): a
// titled panel with a close button, sections in boxes with gold titles,
// and a line of keys at its foot. See "Character, Weapons, Inventory and
// Talents & Abilities" in docs/ui.md.

// The frame's sizes, in design units.
const (
	rpgHead    = 64 // the title's band
	rpgFoot    = 40 // the key line's band
	rpgPad     = 24 // from the panel's side to what is in it
	rpgGap     = 16 // between two sections
	rpgSecHead = 40 // a section's title band
	rpgSecPad  = 16 // inside a section
)

// rpgFrame draws a menu's panel: its title, words beside it, what is at
// the right of the header (drawn by right, from its right end), the close
// button, and the key line at the foot. It gives the room for the menu,
// and whether close was used.
func (s *scene) rpgFrame(title, beside, foot string, right func(x, y float32)) (ui.Rect, bool) {
	k := s.hud
	k.Fill(ui.Scrim)
	p := paneRect(k.W(), k.H())
	k.SolidFrame(p)
	k.Label(p.X+rpgPad, p.Y+(rpgHead-float32(ui.Title))/2+2, title, ui.Title, ui.Display, ui.Gold)
	if beside != "" {
		tx := p.X + rpgPad + k.Measure(title, ui.Title, ui.Display) + 18
		k.Label(tx, p.Y+(rpgHead-float32(ui.Body))/2+4, beside, ui.Body, ui.Plain, ui.TextDim)
	}
	shut := ui.Rect{X: p.X + p.W - rpgPad - 32, Y: p.Y + (rpgHead-32)/2 + 2, W: 32, H: 32}
	closed := s.closeButton(shut)
	if right != nil {
		right(shut.X-16, p.Y+rpgHead/2+2)
	}
	k.Rule(p.X+rpgPad, p.Y+rpgHead+4, p.W-2*rpgPad)
	k.Rule(p.X+rpgPad, p.Y+p.H-rpgFoot, p.W-2*rpgPad)
	k.Label(p.X+(p.W-k.Measure(foot, ui.Small, ui.Plain))/2, p.Y+p.H-rpgFoot+(rpgFoot-float32(ui.Small))/2, foot, ui.Small, ui.Plain, ui.TextDim)
	room := ui.Rect{X: p.X + rpgPad, Y: p.Y + rpgHead + 16, W: p.W - 2*rpgPad, H: p.H - rpgHead - 16 - rpgFoot - 12}
	return room, closed
}

// closeButton draws a square button with a cross and reports whether it
// was used.
func (s *scene) closeButton(r ui.Rect) bool {
	k := s.hud
	used, over := k.Pressed(r, true)
	edge := ui.Border
	if over {
		edge = ui.Gold
	}
	k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
	sc := k.Scale()
	a, b := r.Inset(10), float32(2.4)*sc
	rl.DrawLineEx(rl.NewVector2(a.X*sc, a.Y*sc), rl.NewVector2((a.X+a.W)*sc, (a.Y+a.H)*sc), b, ui.Cream)
	rl.DrawLineEx(rl.NewVector2((a.X+a.W)*sc, a.Y*sc), rl.NewVector2(a.X*sc, (a.Y+a.H)*sc), b, ui.Cream)
	return used
}

// section draws a section's box and its gold title, with words after the
// title and words at its right; it gives the room inside, under the title.
func (s *scene) section(r ui.Rect, title, after, right string) ui.Rect {
	k := s.hud
	k.Box(r, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	k.Label(r.X+rpgSecPad, r.Y+(rpgSecHead-float32(ui.Body))/2+2, title, ui.Body, ui.Display, ui.Gold)
	if after != "" {
		x := r.X + rpgSecPad + k.Measure(title, ui.Body, ui.Display) + 12
		k.Label(x, r.Y+(rpgSecHead-float32(ui.Small))/2+2, after, ui.Small, ui.Plain, ui.TextDim)
	}
	if right != "" {
		k.Label(r.X+r.W-rpgSecPad-k.Measure(right, ui.Small, ui.Plain), r.Y+(rpgSecHead-float32(ui.Small))/2+2, right, ui.Small, ui.Plain, ui.TextDim)
	}
	return ui.Rect{X: r.X + rpgSecPad, Y: r.Y + rpgSecHead, W: r.W - 2*rpgSecPad, H: r.H - rpgSecHead - rpgSecPad}
}

// pixels gives a box in design units as the screen's pixels.
func pixels(k *ui.Kit, r ui.Rect) rl.Rectangle {
	sc := k.Scale()
	return rl.NewRectangle(r.X*sc, r.Y*sc, r.W*sc, r.H*sc)
}

// dashed draws a box of dashes: a place where something can go.
func dashed(k *ui.Kit, r ui.Rect, c color.RGBA) {
	sc := k.Scale()
	const dash, gap = 6, 5
	w := float32(1)
	for x := r.X; x < r.X+r.W; x += dash + gap {
		l := min(dash, r.X+r.W-x)
		rl.DrawRectangleRec(rl.NewRectangle(x*sc, r.Y*sc, l*sc, w*sc), c)
		rl.DrawRectangleRec(rl.NewRectangle(x*sc, (r.Y+r.H-w)*sc, l*sc, w*sc), c)
	}
	for y := r.Y; y < r.Y+r.H; y += dash + gap {
		l := min(dash, r.Y+r.H-y)
		rl.DrawRectangleRec(rl.NewRectangle(r.X*sc, y*sc, w*sc, l*sc), c)
		rl.DrawRectangleRec(rl.NewRectangle((r.X+r.W-w)*sc, y*sc, w*sc, l*sc), c)
	}
}

// pill draws words in a rounded pill: filled gold with dark words, or a
// gold edge with gold words. It gives its width.
func pill(k *ui.Kit, x, y float32, words string, filled bool) float32 {
	w := k.Measure(words, ui.Small, ui.Strong) + 20
	r := ui.Rect{X: x, Y: y, W: w, H: 24}
	ink := ui.Gold
	if filled {
		rl.DrawRectangleRounded(rl.NewRectangle(r.X*k.Scale(), r.Y*k.Scale(), r.W*k.Scale(), r.H*k.Scale()), 1, 8, ui.WarmGold)
		ink = ui.TextOnLight
	} else {
		rl.DrawRectangleRounded(rl.NewRectangle(r.X*k.Scale(), r.Y*k.Scale(), r.W*k.Scale(), r.H*k.Scale()), 1, 8, fadedBy(ui.Gold, 0.12))
		rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(r.X*k.Scale(), r.Y*k.Scale(), r.W*k.Scale(), r.H*k.Scale()), 1, 8, k.Scale(), ui.Gold)
	}
	k.LabelIn(r, words, ui.Small, ui.Strong, ink)
	return w
}

// xpLine draws a level's bar and "x / y XP" (or "Top level!") at its
// right: the bar from x across wide.
func xpLine(k *ui.Kit, x, y, wide float32, level, xp int, curve [progress.MaxLevel - 1]int) {
	share, words := levelShare(level, xp, curve)
	ww := k.Measure(words, ui.Small, ui.Plain)
	k.Bar(ui.Rect{X: x, Y: y + (float32(ui.Small)-6)/2 + 1, W: wide - ww - 12, H: 6}, share, ui.Gold)
	k.Label(x+wide-ww, y, words, ui.Small, ui.Plain, ui.TextDim)
}

// abilityTile draws a weapon's skill: its picture (the action bar's, when
// it has one), its name and its key; with help, the skill's line under.
func (s *scene) abilityTile(r ui.Rect, sk combat.Skill, key string, help bool) {
	k := s.hud
	k.Box(r, ui.PanelRaised, ui.Border, ui.BorderWidth)
	side := min(r.H-16, 52)
	icon := ui.Rect{X: r.X + 8, Y: r.Y + (r.H-side)/2, W: side, H: side}
	k.Box(icon, ui.Panel, ui.Border, 1)
	if draw := s.icons.skill(sk.Name); draw != nil {
		draw(pixels(k, icon.Inset(2)), ui.White)
	}
	x := icon.X + icon.W + 10
	wide := r.X + r.W - 8 - x
	if !help {
		k.Label(x, r.Y+r.H/2-float32(ui.Body)-1, fitIn(k, sk.Name, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
		k.Label(x, r.Y+r.H/2+3, "["+key+"]", ui.Small, ui.Plain, ui.TextDim)
		return
	}
	name := fitIn(k, sk.Name, ui.Body, ui.Strong, wide-k.Measure(" ["+key+"]", ui.Small, ui.Strong))
	k.Label(x, r.Y+8, name, ui.Body, ui.Strong, ui.Text)
	k.Label(x+k.Measure(name, ui.Body, ui.Strong)+6, r.Y+10, "["+key+"]", ui.Small, ui.Strong, ui.TextDim)
	// Two lines at most, the second cut short, so a narrow tile holds it.
	lines := ui.Wrap(sk.Note, wide, func(t string) float32 { return k.Measure(t, ui.Small, ui.Plain) })
	for i, line := range lines[:min(2, len(lines))] {
		if i == 1 && len(lines) > 2 {
			line = fitIn(k, line+" "+strings.Join(lines[2:], " "), ui.Small, ui.Plain, wide)
		}
		k.Label(x, r.Y+30+float32(i)*16, line, ui.Small, ui.Plain, ui.TextDim)
	}
}

// weaponTags are the weapons' short tags, in the mock-ups' words.
var weaponTags = [progress.Families]string{
	progress.SwordShield: "Guard & Smash",
	progress.Bow:         "Hold to Draw · Long Range",
	progress.FireStaff:   "Cast & Burn · Mid Range",
	progress.EmberCenser: "Ranged Wave & Heal",
}

// skillsOf gives a weapon's two skills on the bar, with their keys: the
// basic attack and the signature skill.
func skillsOf(f progress.Family) (out []struct {
	sk  combat.Skill
	key string
}) {
	w := combat.Of(f)
	out = append(out, struct {
		sk  combat.Skill
		key string
	}{w.Basic, "LMB"})
	if len(w.Skills) > 0 {
		out = append(out, struct {
			sk  combat.Skill
			key string
		}{w.Skills[0], "1"})
	}
	return out
}

// --- Character ---

// drawCharacter draws Character (P): the gear worn round a figure, the
// keeper's stats, the weapon in hand, and its perks.
func (s *scene) drawCharacter(g *game) {
	k := s.hud
	t, kit := gear.Built(), g.kit()
	pt := progress.Built()
	c := g.progress.Character
	room, closed := s.rpgFrame("CHARACTER", "", "P / ESC Close  ·  Click any gear slot to see what fits it in Inventory", func(x, y float32) {
		xpW := float32(150)
		share, words := levelShare(c.Level, c.XP, pt.KeeperXP)
		k.Label(x-k.Measure(words, ui.Small, ui.Plain), y-16, words, ui.Small, ui.Plain, ui.TextDim)
		k.Bar(ui.Rect{X: x - xpW, Y: y + 4, W: xpW, H: 6}, share, ui.Gold)
		title := fmt.Sprintf("Keeper Level %d", c.Level)
		k.Label(x-xpW-16-k.Measure(title, ui.Body, ui.Strong), y-float32(ui.Body)-1, title, ui.Body, ui.Strong, ui.Text)
		// What the Keeper Level gives (#338, #367).
		gives := keeperGives(pt, c.Level)
		k.Label(x-xpW-16-k.Measure(gives, ui.Small, ui.Plain), y+3, gives, ui.Small, ui.Plain, ui.TextDim)
	})
	if closed {
		g.closeRPG()
		return
	}
	left := ui.Rect{X: room.X, Y: room.Y, W: room.W*0.5 - rpgGap/2, H: room.H}
	s.drawWornGear(g, t, kit, left)
	x := left.X + left.W + rpgGap
	right := room.X + room.W - x
	// Keeper stats.
	stats := ui.Rect{X: x, Y: room.Y, W: right, H: rpgSecHead + 64 + rpgSecPad}
	in := s.section(stats, "KEEPER STATS", "", "")
	// Power first (#367 part 4): one number that rises with the levels
	// and the gear.
	power := fmt.Sprint(powerOf(t, pt, kit, c, g.inHand()))
	st := append([][2]string{{"Power", power}}, keeperStats(t, pt, kit, c, g.inHand())...)
	tw := (in.W - float32(len(st)-1)*8) / float32(len(st))
	for i, v := range st {
		r := ui.Rect{X: in.X + float32(i)*(tw+8), Y: in.Y, W: tw, H: 64}
		edge, ink := ui.Border, ui.Text
		switch v[0] {
		case "Power":
			edge, ink = ui.Gold, ui.Gold
			k.Tooltip(r, "Power", "How strong you are: your damage times the harm you can take. Levels and gear raise it.")
		case "Health":
			ink = ui.Good
		}
		k.Box(r, ui.PanelRaised, edge, ui.BorderWidth)
		k.Label(r.X+(r.W-k.Measure(v[0], ui.Small, ui.Plain))/2, r.Y+8, v[0], ui.Small, ui.Plain, ui.TextDim)
		k.Label(r.X+(r.W-k.Measure(v[1], ui.Heading, ui.Strong))/2, r.Y+30, v[1], ui.Heading, ui.Strong, ink)
	}
	// The weapon in hand.
	y := stats.Y + stats.H + 12
	f := g.inHand()
	wb := ui.Rect{X: x, Y: y, W: right, H: rpgSecHead + 68 + 26 + rpgSecPad}
	in = s.section(wb, "EQUIPPED WEAPON", "", weaponGivesAt(pt, f, c.Weapons[f].Level))
	card := ui.Rect{X: in.X, Y: in.Y, W: in.W, H: 68}
	k.Box(card, ui.PanelRaised, ui.Gold, ui.BorderWidth)
	ix := card.X + 8
	for _, a := range skillsOf(f) {
		box := ui.Rect{X: ix, Y: card.Y + 8, W: 52, H: 52}
		k.Box(box, ui.Panel, ui.Border, 1)
		if draw := s.icons.skill(a.sk.Name); draw != nil {
			draw(pixels(k, box.Inset(2)), ui.White)
		}
		ix += 58
	}
	bw := float32(150)
	sw := ui.Rect{X: card.X + card.W - bw - 8, Y: card.Y + (card.H-36)/2, W: bw, H: 36}
	tx := ix + 6
	k.Label(tx, card.Y+8, fitIn(k, combat.Of(f).Name, ui.Heading, ui.Strong, sw.X-tx-8), ui.Heading, ui.Strong, ui.Text)
	k.Label(tx, card.Y+32, fmt.Sprintf("Weapon Level %d", c.Weapons[f].Level), ui.Small, ui.Strong, ui.Gold)
	xpLine(k, tx, card.Y+48, sw.X-tx-12, c.Weapons[f].Level, c.Weapons[f].XP, pt.WeaponXP)
	// The words make room at their right for the arrow, drawn over.
	used := k.ButtonArt(sw, "Switch Weapon      ", ui.Body, ui.Positive, true, 0, nil)
	ax, ay, sc := sw.X+sw.W-34, sw.Y+sw.H/2, k.Scale()
	rl.DrawRectangleRec(rl.NewRectangle(ax*sc, (ay-1.2)*sc, 14*sc, 2.4*sc), ui.TextOnLight)
	rl.DrawTriangle(rl.NewVector2((ax+19)*sc, ay*sc), rl.NewVector2((ax+12)*sc, (ay-6)*sc), rl.NewVector2((ax+12)*sc, (ay+6)*sc), ui.TextOnLight)
	if used {
		g.openRPG(rpgWeapons)
		return
	}
	k.Label(in.X, card.Y+card.H+8, "All 4 starter weapons are yours. Switch any time outside a fight.", ui.Small, ui.Plain, ui.TextDim)
	// The perks picked for it.
	y = wb.Y + wb.H + 12
	pb := ui.Rect{X: x, Y: y, W: right, H: room.Y + room.H - y}
	in = s.section(pb, "ACTIVE PERKS", "", combat.Of(f).Name)
	picked := activePerks(pt, c, f)
	if len(picked) == 0 {
		k.Label(in.X, in.Y+4, "No perks yet. Reach Weapon Level 3 to pick one!", ui.Small, ui.Plain, ui.TextDim)
		return
	}
	// Two across with their lines while all fit; else three across, names
	// only, shorter, so every perk and the mastery show in a small window.
	cols, gap := 2, float32(8)
	ch := float32(44)
	rows := (len(picked) + cols - 1) / cols
	full := float32(rows)*ch+float32(rows-1)*gap <= in.H
	if !full {
		cols, gap = min(3, len(picked)), 6
		rows = (len(picked) + cols - 1) / cols
		ch = min(44, (in.H-float32(rows-1)*gap)/float32(rows))
	}
	cw := (in.W - float32(cols-1)*gap) / float32(cols)
	for i, pk := range picked {
		r := ui.Rect{X: in.X + float32(i%cols)*(cw+gap), Y: in.Y + float32(i/cols)*(ch+gap), W: cw, H: ch}
		k.Box(r, ui.PanelRaised, ui.Gold, ui.BorderWidth)
		drawStar(k.Scale(), r.X+14, r.Y+r.H/2, min(7, r.H/3), ui.Gold)
		if full {
			k.Label(r.X+30, r.Y+5, fitIn(k, pk[0], ui.Body, ui.Strong, r.W-38), ui.Body, ui.Strong, ui.Text)
			k.Label(r.X+30, r.Y+25, fitIn(k, pk[1], ui.Small, ui.Plain, r.W-38), ui.Small, ui.Plain, ui.TextDim)
			continue
		}
		k.Label(r.X+26, r.Y+(r.H-float32(ui.Small))/2, fitIn(k, pk[0], ui.Small, ui.Strong, r.W-32), ui.Small, ui.Strong, ui.Text)
	}
}

// activePerks gives the perks and the mastery picked for a weapon: each
// its name and line.
func activePerks(t *progress.Tuning, c progress.Character, f progress.Family) [][2]string {
	var out [][2]string
	w := c.Weapons[f]
	for at, pick := range w.Perks {
		if pick > 0 && int(pick) <= len(t.Weapons[f].Perks[at]) {
			p := t.Weapons[f].Perks[at][pick-1]
			out = append(out, [2]string{p.Name, p.Line})
		}
	}
	if m, ok := c.Mastered(t, f); ok {
		out = append(out, [2]string{m.Name, m.Line})
	}
	return out
}

// The paper doll's columns: Head, Chest, Arms and Legs at the left of the
// figure; Hands, Charm and the Weapon at its right.
var dollLeft = [...]gear.Slot{gear.Head, gear.Chest, gear.Arms, gear.Legs}
var dollRight = [...]gear.Slot{gear.Hands, gear.Charm, gear.Weapon}

// drawWornGear draws "Equipped Gear": a tile for each slot round a plain
// figure. A click on a slot opens Inventory at what fits it.
func (s *scene) drawWornGear(g *game, t *gear.Tuning, kit gear.Kit, r ui.Rect) {
	k := s.hud
	in := s.section(r, "EQUIPPED GEAR", "", fmt.Sprintf("%d slots", gear.Slots))
	// The end boss's Ember-Forged piece (#367 part 4): how many wins, at
	// most, until it is sure. Its card is at the bottom; the tiles make
	// room for it.
	hint := ui.Rect{X: in.X, Y: in.Y + in.H - pityHintH, W: in.W, H: pityHintH}
	s.drawPityHint(t, kit, hint)
	in.H -= pityHintH + 8
	figW := min(110, in.W*0.24)
	tileW := (in.W - figW - 16) / 2
	tileH := min(84, (in.H-3*8)/4)
	// The figure, plain, between the columns.
	cx := in.X + tileW + 8 + figW/2
	sc := k.Scale()
	shade := ui.PanelActive
	body := min(in.H-24, 4*tileH+3*8-24)
	u := min(body/16, figW/6.4)
	rl.DrawCircleV(rl.NewVector2(cx*sc, (in.Y+1.6*u)*sc), 1.5*u*sc, shade)
	k.Box(ui.Rect{X: cx - 1.9*u, Y: in.Y + 3.5*u, W: 3.8 * u, H: 5.5 * u}, shade, shade, 0)
	k.Box(ui.Rect{X: cx - 3*u, Y: in.Y + 3.7*u, W: 0.9 * u, H: 4.8 * u}, shade, shade, 0)
	k.Box(ui.Rect{X: cx + 2.1*u, Y: in.Y + 3.7*u, W: 0.9 * u, H: 4.8 * u}, shade, shade, 0)
	k.Box(ui.Rect{X: cx - 1.8*u, Y: in.Y + 9.2*u, W: 1.6 * u, H: 6.6 * u}, shade, shade, 0)
	k.Box(ui.Rect{X: cx + 0.2*u, Y: in.Y + 9.2*u, W: 1.6 * u, H: 6.6 * u}, shade, shade, 0)
	k.Label(cx-k.Measure("Keeper", ui.Small, ui.Strong)/2, in.Y+body+6, "Keeper", ui.Small, ui.Strong, ui.TextDim)
	for i, slot := range dollLeft {
		s.slotTile(g, t, kit, slot, ui.Rect{X: in.X, Y: in.Y + float32(i)*(tileH+8), W: tileW, H: tileH})
	}
	for i, slot := range dollRight {
		s.slotTile(g, t, kit, slot, ui.Rect{X: in.X + in.W - tileW, Y: in.Y + float32(i)*(tileH+8), W: tileW, H: tileH})
	}
}

// slotTile draws a slot of the doll: its picture, its name, what is worn
// and its quality; an empty slot is dashed, with where to find gear.
func (s *scene) slotTile(g *game, t *gear.Tuning, kit gear.Kit, slot gear.Slot, r ui.Rect) {
	k := s.hud
	worn, ok := kit.WornIn(slot)
	used, over := k.Pressed(r, true)
	name := strings.ToUpper(t.SlotList[slot].Name)
	side := min(r.H-20, 44)
	icon := ui.Rect{X: r.X + 8, Y: r.Y + 10, W: side, H: side}
	x := icon.X + side + 10
	wide := r.X + r.W - 6 - x
	if !ok {
		edge := fadedBy(ui.Border, 0.9)
		if over {
			edge = ui.Gold
		}
		dashed(k, r, edge)
		dashed(k, icon, fadedBy(ui.Border, 0.7))
		s.drawSlotIcon(slot, icon.Inset(6), gear.Piece{}, fadedBy(ui.TextDim, 0.5))
		k.Label(x, r.Y+8, name, ui.Small, ui.Strong, ui.TextDim)
		k.Label(x, r.Y+24, "Empty", ui.Body, ui.Strong, ui.TextDim)
		k.Lines(x, r.Y+44, wide, "Find in Spring dungeons!", ui.Small, ui.Plain, ui.TextDim)
	} else {
		edge, width := qualityInk(worn.Quality), float32(ui.BorderWidth)
		hand := slot == gear.Weapon
		if hand {
			edge = ui.Gold
		}
		if over {
			width = ui.SelectWidth
		}
		k.Box(r, ui.PanelRaised, edge, width)
		k.Box(icon, ui.Panel, edge, 1)
		s.drawSlotIcon(slot, icon.Inset(6), worn, qualityInk(worn.Quality))
		s.drawGild(icon.X+icon.W-16, icon.Y+1, worn.Gild)
		k.Label(x, r.Y+8, name, ui.Small, ui.Strong, ui.TextDim)
		item, sub, subInk := t.Plain(worn), t.Qualities[worn.Quality].Name, qualityInk(worn.Quality)
		if hand {
			f := g.inHand()
			item = fmt.Sprintf("%s · Lv %d", combat.Of(f).Name, g.progress.Character.Weapons[f].Level)
			sub, subInk = "In hand", ui.Gold
		}
		k.Label(x, r.Y+24, fitIn(k, item, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
		k.Label(x, r.Y+44, sub, ui.Small, ui.Strong, subInk)
	}
	if used {
		g.openRPG(rpgInventory)
		g.rpg.gear.only, g.rpg.gear.slot = true, slot
	}
}

// --- Weapons ---

// drawWeapons draws Weapons (U): a card for each starter weapon, with its
// Weapon Level, its two skills, and Hold it, or Holding on the one in
// hand. Holding another asks the server (SetWeapon); its Progress puts it
// in hand.
func (s *scene) drawWeapons(g *game) {
	k := s.hud
	pt := progress.Built()
	c := g.progress.Character
	why := g.weaponWhy()
	beside := "Switch any time outside a fight"
	if why != "" {
		beside = why
	}
	room, closed := s.rpgFrame("WEAPONS", beside, "Every Keeper starts with all 4 weapons  ·  Level each one up to unlock perks!", nil)
	if closed {
		g.closeRPG()
		return
	}
	cw, ch := (room.W-rpgGap)/2, (room.H-rpgGap)/2
	for i, wc := range weaponChoices {
		f := wc.family
		r := ui.Rect{X: room.X + float32(i%2)*(cw+rpgGap), Y: room.Y + float32(i/2)*(ch+rpgGap), W: cw, H: ch}
		hand := g.inHand() == f
		edge, width := ui.Border, float32(ui.BorderWidth)
		if hand {
			edge, width = ui.Gold, 2
		}
		k.Box(r, fadedBy(ui.PanelRaised, 0.6), edge, width)
		name := combat.Of(f).Name
		k.Label(r.X+20, r.Y+16, name, ui.Heading, ui.Display, ui.Gold)
		tx := r.X + 20 + k.Measure(name, ui.Heading, ui.Display) + 12
		if tag := weaponTags[f]; tx+k.ChipWidth(tag) < r.X+r.W-90 {
			k.Chip(tx, r.Y+16, tag, ui.TextDim)
		}
		if hand {
			w := k.Measure("In Hand", ui.Small, ui.Strong) + 20
			pill(k, r.X+r.W-20-w, r.Y+16, "In Hand", true)
		}
		k.Rule(r.X+20, r.Y+50, r.W-40)
		y := r.Y + 62
		lv := fmt.Sprintf("Weapon Level %d", c.Weapons[f].Level)
		k.Label(r.X+20, y, lv, ui.Body, ui.Strong, ui.Text)
		bx := r.X + 20 + max(k.Measure(lv, ui.Body, ui.Strong), 120) + 16
		xpLine(k, bx, y+2, r.X+r.W-20-bx, c.Weapons[f].Level, c.Weapons[f].XP, pt.WeaponXP)
		y += 30
		bh := min(r.Y+r.H-16-y, 100)
		bw := float32(120)
		aw := (r.W - 40 - bw - 2*12) / 2
		for j, a := range skillsOf(f) {
			s.abilityTile(ui.Rect{X: r.X + 20 + float32(j)*(aw+12), Y: y, W: aw, H: bh}, a.sk, a.key, false)
		}
		btn := ui.Rect{X: r.X + r.W - 20 - bw, Y: y + (bh-38)/2, W: bw, H: 38}
		if hand {
			k.Box(btn, fadedBy(ui.Gold, 0.12), ui.Gold, ui.BorderWidth)
			k.LabelIn(btn, "Holding", ui.Body, ui.Strong, ui.Gold)
		} else if k.ButtonArt(btn, "Hold it", ui.Body, ui.Positive, why == "", 0, nil) && why == "" {
			g.pickWeapon(f)
		}
	}
}

// --- Inventory ---

// The Inventory's found-gear cards, in design units.
const (
	foundCardH = 112
	foundGap   = 12
)

// found gives the pieces in the pack to show: all, or those for one slot.
func found(kit gear.Kit, v gearView) []gear.Piece {
	var out []gear.Piece
	for _, p := range kit.Pack() {
		if !v.only || p.Slot == v.slot {
			out = append(out, p)
		}
	}
	return out
}

// gainWords says what a piece gives over the one worn in its slot ("+12
// Health, +3 Armour"), or what it gives when nothing is worn there. It
// gives false when it gives nothing more.
func gainWords(t *gear.Tuning, kit gear.Kit, p gear.Piece, hand progress.Family) (string, bool) {
	of := func(q gear.Piece) gear.Stats {
		if f, ok := q.Family(); ok {
			return t.Of(q, f)
		}
		return t.Of(q, hand)
	}
	now := of(p)
	was := gear.Stats{}
	if worn, ok := kit.WornIn(p.Slot); ok {
		was = of(worn)
	}
	var parts []string
	add := func(d float64, format string) {
		if d > 1e-9 {
			parts = append(parts, fmt.Sprintf(format, d))
		}
	}
	add(now.Health-was.Health, "+%.0f Health")
	add(now.Armour-was.Armour, "+%.0f Armour")
	add(now.Damage-was.Damage, "+%.0f%% Damage")
	add(now.Essence-was.Essence, "+%.0f%% Ember Essence")
	if len(parts) == 0 {
		return "Not better than yours", false
	}
	return strings.Join(parts, ", "), true
}

// drawInventory draws Inventory (I): the gear found, each with Wear it
// (or Hold it), and the crafting materials, with Visit Hearth.
func (s *scene) drawInventory(g *game) {
	k := s.hud
	t, kit, v := gear.Built(), g.kit(), &g.rpg.gear
	room, closed := s.rpgFrame("INVENTORY", "", `I / ESC Close  ·  Click "Wear it" to equip right away`, func(x, y float32) {
		words := fmt.Sprintf("Ember Essence: %d", kit.Essence)
		w := k.Measure(words, ui.Small, ui.Strong) + 44
		r := ui.Rect{X: x - w, Y: y - 14, W: w, H: 28}
		rl.DrawRectangleRounded(rl.NewRectangle(r.X*k.Scale(), r.Y*k.Scale(), r.W*k.Scale(), r.H*k.Scale()), 1, 8, fadedBy(ui.Gold, 0.12))
		rl.DrawRectangleRoundedLinesEx(rl.NewRectangle(r.X*k.Scale(), r.Y*k.Scale(), r.W*k.Scale(), r.H*k.Scale()), 1, 8, k.Scale(), ui.Gold)
		drawEssence(k.Scale(), r.X+10, r.Y+5, 18, ui.Gold)
		k.Label(r.X+34, r.Y+(r.H-float32(ui.Small))/2, words, ui.Small, ui.Strong, ui.Cream)
	})
	if closed {
		g.closeRPG()
		return
	}
	mw := min(400, room.W*0.36)
	left := ui.Rect{X: room.X, Y: room.Y, W: room.W - mw - rpgGap, H: room.H}
	pieces := found(kit, *v)
	right := fmt.Sprintf("%d items · click Wear it to equip", len(pieces))
	after := ""
	if v.only {
		after = t.SlotList[v.slot].Name + " only"
	}
	in := s.section(left, "FOUND GEAR", after, right)
	if v.only && k.TextButton(ui.Rect{X: left.X + rpgSecPad + k.Measure("FOUND GEAR", ui.Body, ui.Display) + 20 + k.Measure(after, ui.Small, ui.Plain), Y: left.Y + 8, W: 72, H: 24}, "Show all", ui.Small, true) {
		v.only = false
	}
	cols := 2
	cw := (in.W - float32(cols-1)*foundGap) / float32(cols)
	ch := min(foundCardH, (in.H-foundGap)/2)
	rows := max(1, int((in.H-28+foundGap)/(ch+foundGap)))
	per := rows * cols
	pages := max(1, (len(pieces)+per-1)/per)
	v.page = min(v.page, pages-1)
	why := g.gearWhy()
	for i := 0; i < per; i++ {
		r := ui.Rect{X: in.X + float32(i%cols)*(cw+foundGap), Y: in.Y + float32(i/cols)*(ch+foundGap), W: cw, H: ch}
		at := v.page*per + i
		if at >= len(pieces) {
			dashed(k, r, fadedBy(ui.Border, 0.7))
			k.LabelIn(r, "Empty slot", ui.Small, ui.Plain, fadedBy(ui.TextDim, 0.7))
			continue
		}
		s.foundCard(g, t, kit, pieces[at], r, why)
	}
	if pages > 1 {
		s.drawPager(&v.page, pages, in.X, in.Y+in.H-28, in.W)
	}
	said := why
	if said == "" {
		said = g.gear.said
	}
	if said != "" {
		k.Label(in.X, in.Y+in.H-20, said, ui.Small, ui.Strong, ui.Text)
	}
	s.drawMaterials(g, t, kit, ui.Rect{X: left.X + left.W + rpgGap, Y: room.Y, W: mw, H: room.H})
}

// foundCard draws a piece found: its picture, its name, its quality and
// slot, what it gives over the piece worn, and Wear it or Hold it.
func (s *scene) foundCard(g *game, t *gear.Tuning, kit gear.Kit, p gear.Piece, r ui.Rect, why string) {
	k := s.hud
	ink := qualityInk(p.Quality)
	k.Box(r, ui.PanelRaised, ink, ui.BorderWidth)
	side := min(r.H-24, 64)
	icon := ui.Rect{X: r.X + 12, Y: r.Y + 12, W: side, H: side}
	k.Box(icon, ui.Panel, ink, 1)
	s.drawSlotIcon(p.Slot, icon.Inset(8), p, ink)
	s.drawGild(icon.X+icon.W-16, icon.Y+1, p.Gild)
	x := icon.X + side + 12
	wide := r.X + r.W - 12 - x
	k.Label(x, r.Y+10, fitIn(k, t.Name(p), ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
	cx := x
	cx += k.Chip(cx, r.Y+34, t.Qualities[p.Quality].Name, ink) + 6
	k.Chip(cx, r.Y+34, t.SlotList[p.Slot].Name, ui.TextDim)
	gain, more := gainWords(t, kit, p, g.inHand())
	gi := ui.Good
	if !more {
		gi = ui.TextDim
	}
	// The gain has the card's whole width above the button, so it reads in
	// full even in a 1024 by 600 window.
	bw := float32(92)
	k.Label(x, r.Y+58, fitIn(k, gain, ui.Small, ui.Strong, wide), ui.Small, ui.Strong, gi)
	if vs := "vs. equipped"; more && k.Measure(vs, ui.Small, ui.Plain) <= wide-bw-8 {
		k.Label(x, r.Y+80, vs, ui.Small, ui.Plain, ui.TextDim)
	}
	btn := ui.Rect{X: r.X + r.W - 12 - bw, Y: r.Y + r.H - 10 - 30, W: bw, H: 30}
	if k.ButtonArt(btn, equipWords(p), ui.Body, ui.Positive, why == "", 0, nil) && why == "" {
		g.tell(proto.Equip{Piece: p.ID})
	}
}

// drawMaterials draws "Crafting Materials": a tile for Ember Essence and
// each material, the fragments, and a Spring Ember once found; a line
// about the Hearth; and Visit Hearth.
func (s *scene) drawMaterials(g *game, t *gear.Tuning, kit gear.Kit, r ui.Rect) {
	k := s.hud
	in := s.section(r, "CRAFTING MATERIALS", "", "")
	type tile struct {
		kind  toastKind
		name  string
		count string
		have  bool
	}
	tiles := []tile{{toastEssence, "Ember Essence", fmt.Sprintf("×%d", kit.Essence), kit.Essence > 0}}
	for _, m := range t.Materials {
		n := kit.Materials[m.ID]
		tiles = append(tiles, tile{toastMaterial, m.Name, fmt.Sprintf("×%d", n), n > 0})
	}
	tiles = append(tiles, tile{toastFragment, "Fragments", fmt.Sprintf("%d / %d", kit.Fragments, t.ForgeFragments), kit.Fragments > 0})
	if kit.Embers > 0 {
		tiles = append(tiles, tile{toastEmber, "Spring Ember", fmt.Sprintf("×%d", kit.Embers), true})
	}
	const hearthH = 48
	foot := float32(hearthH + 56)
	rows := (len(tiles) + 1) / 2
	tw := (in.W - 10) / 2
	th := min(88, (in.H-foot-float32(rows-1)*10)/float32(rows))
	for i, tl := range tiles {
		b := ui.Rect{X: in.X + float32(i%2)*(tw+10), Y: in.Y + float32(i/2)*(th+10), W: tw, H: th}
		k.Box(b, ui.PanelRaised, ui.Border, ui.BorderWidth)
		alpha := 1.0
		if !tl.have {
			alpha = 0.45
		}
		is := min(28, th-40)
		s.drawLootIcon(tl.kind, b.X+(b.W-is)/2, b.Y+6, is, alpha)
		k.Label(b.X+(b.W-k.Measure(tl.name, ui.Small, ui.Strong))/2, b.Y+th-36, tl.name, ui.Small, ui.Strong, ui.Text)
		k.Label(b.X+(b.W-k.Measure(tl.count, ui.Small, ui.Plain))/2, b.Y+th-19, tl.count, ui.Small, ui.Plain, ui.TextDim)
	}
	inside := g.at.realm == proto.Dungeon
	line := "Bring materials to the Hearth to craft and gild stronger gear!"
	if inside {
		line = "Not inside a dungeon!"
	}
	hy := in.Y + in.H - hearthH
	k.Lines(in.X, hy-44, in.W, line, ui.Small, ui.Plain, ui.TextDim)
	if k.ButtonArt(ui.Rect{X: in.X, Y: hy, W: in.W, H: hearthH}, "Visit Hearth", ui.Heading, ui.Positive, !inside, 0, nil) && !inside {
		g.openHearthMenu()
	}
}
