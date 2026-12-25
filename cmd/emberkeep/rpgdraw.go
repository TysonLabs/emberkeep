package main

import (
	"fmt"
	"image/color"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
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
	return rpgRoom(k.W(), k.H()), closed
}

// rpgRoom gives the room rpgFrame leaves for a menu on a screen of w by h
// design units.
func rpgRoom(w, h float32) ui.Rect {
	p := paneRect(w, h)
	return ui.Rect{X: p.X + rpgPad, Y: p.Y + rpgHead + 16, W: p.W - 2*rpgPad, H: p.H - rpgHead - 16 - rpgFoot - 12}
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

// section draws a section's box and its gold title (Cinzel is for the
// menu's own title only, #542), with words after the
// title and words at its right; it gives the room inside, under the title.
func (s *scene) section(r ui.Rect, title, after, right string) ui.Rect {
	k := s.hud
	k.Box(r, fadedBy(ui.PanelRaised, 0.6), ui.Border, ui.BorderWidth)
	k.Label(r.X+rpgSecPad, r.Y+(rpgSecHead-float32(ui.Body))/2+2, title, ui.Body, ui.Strong, ui.Gold)
	if after != "" {
		x := r.X + rpgSecPad + k.Measure(title, ui.Body, ui.Strong) + 12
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

// weaponTags are the weapons' short tags, in the mock-ups' words.
var weaponTags = [progress.Types]string{
	progress.SwordShield: "Guard & Smash",
	progress.Bow:         "Hold to Draw · Long Range",
	progress.FireStaff:   "Cast & Burn · Mid Range",
	progress.EmberCenser: "Ranged Wave & Heal",
}

// --- Character ---

// drawCharacter draws Character (P): the gear worn round a figure, the
// keeper's stats, the weapon in hand, and its Twists.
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
	stats := ui.Rect{X: x, Y: room.Y, W: right, H: rpgSecHead + statH + rpgSecPad}
	in := s.section(stats, "KEEPER STATS", "", "")
	// Power first (#367 part 4): one number that rises with the levels
	// and the gear.
	power := fmt.Sprint(powerOf(t, pt, kit, c, g.inHand()))
	st := append([][2]string{{"Power", power}}, keeperStats(t, pt, kit, c, g.inHand())...)
	tw := in.W / float32(len(st))
	for i, v := range st {
		r := ui.Rect{X: in.X + float32(i)*tw, Y: in.Y, W: tw, H: statH}
		ink := ui.Text
		switch v[0] {
		case "Power":
			ink = ui.Gold
			k.Tooltip(r, "Power", "How strong you are: your damage times the harm you can take. Levels and gear raise it.")
		case "Health":
			ink = ui.Good
		}
		if i > 0 {
			k.HairDown(r.X, r.Y+4, r.H-8)
		}
		k.Label(r.X+(r.W-k.Measure(v[0], ui.Small, ui.Plain))/2, r.Y+4, v[0], ui.Small, ui.Plain, ui.TextDim)
		k.Label(r.X+(r.W-k.Measure(v[1], ui.Heading, ui.Strong))/2, r.Y+24, v[1], ui.Heading, ui.Strong, ink)
	}
	// The weapon in hand.
	y := stats.Y + stats.H + rpgGap
	f := g.inHand()
	wb := ui.Rect{X: x, Y: y, W: right, H: rpgSecHead + equippedH + rpgSecPad}
	if !f.Built() {
		s.drawBareHands(g, wb)
		return
	}
	in = s.section(wb, "EQUIPPED WEAPON", "", weaponGivesAt(pt, f, c.Weapons[f].Level))
	if s.drawEquipped(g, in, f) {
		g.openRPG(rpgWeapons)
		return
	}
	// The Twists picked for it.
	y = wb.Y + wb.H + rpgGap
	pb := ui.Rect{X: x, Y: y, W: right, H: room.Y + room.H - y}
	in = s.section(pb, "ACTIVE TWISTS", "", combat.Of(f).Name)
	picked := activeTwists(pt, c, f)
	if len(picked) == 0 {
		k.Label(in.X, in.Y+4, "No Twists yet. Reach Weapon Level 3 to pick one!", ui.Small, ui.Plain, ui.TextDim)
		return
	}
	places, lines := activeRows(in, len(picked))
	for i, pk := range picked {
		r := places[i]
		if lines && i > 0 {
			k.Hair(r.X, r.Y, r.W)
		}
		size := ui.Body
		if !lines {
			size = ui.Small
		}
		y := r.Y + (r.H-float32(size))/2
		drawStar(k.Scale(), r.X+8, r.Y+r.H/2, 7, ui.Gold)
		name := fitIn(k, pk[0], size, ui.Strong, r.W-24)
		k.Label(r.X+24, y, name, size, ui.Strong, ui.Text)
		if lines {
			lx := r.X + 24 + max(120, k.Measure(name, size, ui.Strong)+16)
			k.Label(lx, y+1, fitIn(k, pk[1], ui.Small, ui.Plain, r.X+r.W-lx), ui.Small, ui.Plain, ui.TextDim)
		}
		k.Tooltip(r, pk[0], pk[1])
	}
}

// statH is the height of Keeper Stats' columns.
const statH = 50

// activeRows gives where the n Twists picked go in Active Twists: a row
// each with its line, or, where they do not all fit (a small window), two
// across with their names only.
func activeRows(in ui.Rect, n int) (places []ui.Rect, lines bool) {
	const row = 30
	cols, h := 1, float32(row)
	lines = float32(n)*row <= in.H
	if !lines {
		cols = 2
		h = min(row, in.H/float32((n+1)/2))
	}
	w := in.W / float32(cols)
	for i := range n {
		places = append(places, ui.Rect{X: in.X + float32(i%cols)*w, Y: in.Y + float32(i/cols)*h, W: w, H: h})
	}
	return places, lines
}

// equippedH is the height of what drawEquipped draws.
const equippedH = 98

// drawEquipped draws the weapon in hand in Character: its name, level and
// Switch Weapon, then its basic attack and what is on keys 1 to 4. It
// reports whether Switch Weapon was used.
func (s *scene) drawEquipped(g *game, r ui.Rect, f progress.Type) bool {
	k := s.hud
	const hint = "Switch any time outside a fight. Quests give you new weapons!"
	pt, c := progress.Built(), g.progress.Character
	sw := ui.Rect{X: r.X + r.W - 156, Y: r.Y, W: 156, H: 36}
	wide := sw.X - r.X - 16
	k.Label(r.X, r.Y-2, fitIn(k, weaponName(f), ui.Heading, ui.Strong, wide), ui.Heading, ui.Strong, ui.Text)
	level := fmt.Sprintf("Level %d", c.Weapons[f].Level)
	lw := k.Measure(level, ui.Small, ui.Strong) + 12
	k.Label(r.X, r.Y+24, level, ui.Small, ui.Strong, ui.Gold)
	xpLine(k, r.X+lw, r.Y+24, wide-lw, c.Weapons[f].Level, c.Weapons[f].XP, pt.WeaponXP)
	// The words make room at their right for the arrow, drawn over.
	used := k.ButtonArt(sw, "Switch Weapon      ", ui.Body, ui.Primary, true, 0, nil)
	k.Tooltip(sw, "Switch Weapon", hint)
	ax, ay, sc := sw.X+sw.W-34, sw.Y+sw.H/2, k.Scale()
	ink := k.PlayInk()
	rl.DrawRectangleRec(rl.NewRectangle(ax*sc, (ay-1.2)*sc, 14*sc, 2.4*sc), ink)
	rl.DrawTriangle(rl.NewVector2((ax+19)*sc, ay*sc), rl.NewVector2((ax+12)*sc, (ay-6)*sc), rl.NewVector2((ax+12)*sc, (ay+6)*sc), ink)
	// The bar as it is in a fight.
	const side = 50
	x := r.X
	for _, row := range skillRows(pt, c, f) {
		box := ui.Rect{X: x, Y: r.Y + equippedH - side, W: side, H: side}
		x += side + 8
		if row.sk == nil {
			dashed(k, box, fadedBy(ui.Border, 0.7))
			continue
		}
		tint := ui.White
		if row.level > 0 {
			tint = fadedBy(ui.White, 0.3)
		}
		k.Inner(box, ui.Well, fadedBy(ui.Border, 0.7), ui.BorderWidth)
		if draw := s.icons.skill(row.sk.Name); draw != nil {
			draw(pixels(k, box.Inset(1)), tint)
		}
		title := row.sk.Name + " [" + row.key + "]"
		if row.level > 0 {
			k.Icon(box.X+(side-16)/2, box.Y+(side-16)/2, 16, ui.IconLock, ui.Text)
			title = fmt.Sprintf("%s · Level %d", row.sk.Name, row.level)
		} else if row.badge != "" {
			title += " · " + row.badge
		}
		k.Tooltip(box, title, row.line)
	}
	if room := r.X + r.W - x - 8; room >= 150 {
		k.Lines(x+8, r.Y+equippedH-side+4, room, hint, ui.Small, ui.Plain, ui.TextDim)
	}
	return used
}

// activeTwists gives the Twists and the mastery on for a weapon: each its
// name and line.
func activeTwists(t *progress.Tuning, c progress.Character, f progress.Type) [][2]string {
	var out [][2]string
	for _, r := range twistRows(t, c, f) {
		if r.picked != nil {
			out = append(out, [2]string{r.picked.Name, r.picked.Line})
		}
	}
	return out
}

// The paper doll's columns (#604): the armour at the left of the figure; the
// Cape, the Amulet, the Ring and what the hands hold at its right.
var dollLeft = [...]loot.Slot{loot.Helm, loot.Chest, loot.Legs, loot.Boots, loot.Gloves}
var dollRight = [...]loot.Slot{loot.Cape, loot.Amulet, loot.Ring, loot.MainHand, loot.OffHand}

// drawWornGear draws "Equipped Gear": a tile for each slot round a plain
// figure. A click on a slot opens Inventory at what fits it.
func (s *scene) drawWornGear(g *game, t *gear.Tuning, kit gear.Kit, r ui.Rect) {
	k := s.hud
	in := s.section(r, "EQUIPPED GEAR", "", fmt.Sprintf("%d slots", loot.Slots))
	// The end boss's Epic piece (#367 part 4): how many wins, at
	// most, until it is sure. Its card is at the bottom; the tiles make
	// room for it.
	hint := ui.Rect{X: in.X, Y: in.Y + in.H - pityHintH, W: in.W, H: pityHintH}
	s.drawPityHint(t, kit, hint)
	in.H -= pityHintH + 8
	// In a small window the figure is slim, so the pieces' names fit.
	figW := float32(110)
	if in.W < 440 {
		figW = in.W * 0.17
	}
	tileW := (in.W - figW - 16) / 2
	const rows = float32(len(dollLeft))
	tileH := min(84, (in.H-(rows-1)*8)/rows)
	// The figure, plain, in the middle of the columns' height with its
	// name under it.
	cx := in.X + tileW + 8 + figW/2
	sc := k.Scale()
	shade := fadedBy(ui.Unknown, 0.55)
	tall := rows*tileH + (rows-1)*8
	u := min((tall-24)/16, figW/6.4)
	top := in.Y + (tall-16*u-24)/2
	rl.DrawCircleV(rl.NewVector2(cx*sc, (top+1.6*u)*sc), 1.5*u*sc, shade)
	for _, b := range [...]ui.Rect{{X: -1.9, Y: 3.5, W: 3.8, H: 5.5}, {X: -3, Y: 3.7, W: 0.9, H: 4.8}, {X: 2.1, Y: 3.7, W: 0.9, H: 4.8}, {X: -1.8, Y: 9.2, W: 1.6, H: 6.6}, {X: 0.2, Y: 9.2, W: 1.6, H: 6.6}} {
		k.Inner(ui.Rect{X: cx + b.X*u, Y: top + b.Y*u, W: b.W * u, H: b.H * u}, shade, shade, 0)
	}
	k.Label(cx-k.Measure("Keeper", ui.Small, ui.Strong)/2, top+16*u+8, "Keeper", ui.Small, ui.Strong, ui.TextDim)
	for i, slot := range dollLeft {
		s.slotTile(g, t, kit, slot, ui.Rect{X: in.X, Y: in.Y + float32(i)*(tileH+8), W: tileW, H: tileH})
	}
	for i, slot := range dollRight {
		s.slotTile(g, t, kit, slot, ui.Rect{X: in.X + in.W - tileW, Y: in.Y + float32(i)*(tileH+8), W: tileW, H: tileH})
	}
}

// slotHint says where a piece for an empty slot is found: Spring's dungeons
// give no cape, ring or off-hand piece. It fits a tile in one line.
func slotHint(slot loot.Slot) string {
	if gear.Spring(slot) {
		return "Find in dungeons!"
	}
	return "Find in a zone!"
}

// slotTile draws a slot of the doll: its picture, its name, what is worn
// and its quality; an empty slot is dashed, with where to find gear.
func (s *scene) slotTile(g *game, t *gear.Tuning, kit gear.Kit, slot loot.Slot, r ui.Rect) {
	k := s.hud
	worn, ok := kit.WornIn(slot)
	used, over := k.Pressed(r, true)
	name := strings.ToUpper(t.SlotList[slot].Name)
	side := min(r.H-20, 44)
	if r.W < 170 {
		side = min(side, 36)
	}
	icon := ui.Rect{X: r.X + 10, Y: r.Y + (r.H-side)/2, W: side, H: side}
	x := icon.X + side + 10
	wide := r.X + r.W - 8 - x
	ty := r.Y + (r.H-50)/2 // the three lines
	if !ok {
		edge := fadedBy(ui.Border, 0.9)
		if over {
			edge = ui.Gold
		}
		dashed(k, r, edge)
		s.drawSlotIcon(slot, icon.Inset(2), gear.Piece{}, fadedBy(ui.TextDim, 0.5))
		find := slotHint(slot)
		if k.Measure(find, ui.Small, ui.Plain) > wide {
			ty = r.Y + 6 // it takes two lines
		}
		k.Label(x, ty, name, ui.Small, ui.Strong, ui.TextDim)
		k.Label(x, ty+14, "Empty", ui.Body, ui.Strong, ui.TextDim)
		k.Lines(x, ty+32, wide, find, ui.Small, ui.Plain, ui.TextDim)
	} else {
		edge, width := qualityEdge(worn.Rarity), float32(ui.BorderWidth)
		hand := slot == loot.MainHand
		if hand {
			edge = ui.Gold
		}
		if over {
			edge, width = ui.Gold, ui.SelectWidth
		}
		k.Box(r, ui.PanelRaised, edge, width)
		s.drawSlotIcon(slot, icon.Inset(2), worn, qualityInk(worn.Rarity))
		s.drawGild(icon.X+icon.W-16, icon.Y+1, worn.Gild)
		k.Label(x, ty, name, ui.Small, ui.Strong, ui.TextDim)
		item, sub, subInk := t.Plain(worn), worn.Rarity.Name(), qualityInk(worn.Rarity)
		if hand {
			f := g.inHand()
			item = handWords(g.progress.Character, f)
			sub, subInk = "In Hand", ui.Gold
		}
		k.Label(x, ty+15, fitIn(k, item, ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
		k.Label(x, ty+36, sub, ui.Small, ui.Strong, subInk)
	}
	if used {
		g.openRPG(rpgInventory)
		g.rpg.gear.only, g.rpg.gear.slot = true, slot
	}
}

// qualityEdge is the line round a piece of a rarity: its colour, or the
// panels' own line for a common one.
func qualityEdge(q loot.Rarity) color.RGBA {
	if q == loot.Common {
		return ui.Border
	}
	return qualityInk(q)
}

// --- Inventory ---

// The Inventory's found-gear cards, in design units.
const (
	foundCardH = 124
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
func gainWords(t *gear.Tuning, kit gear.Kit, p gear.Piece, hand progress.Type) (string, bool) {
	of := func(q gear.Piece) gear.Stats {
		if f, ok := q.WeaponType(); ok {
			return t.Of(q, f)
		}
		return t.Of(q, hand)
	}
	now := of(p)
	if p.Slot == loot.OffHand {
		// Equip puts a two-handed weapon away, so the shield will count.
		now = t.Of(p, progress.NoWeapon)
	}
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
	if v.only && k.TextButton(ui.Rect{X: left.X + rpgSecPad + k.Measure("FOUND GEAR", ui.Body, ui.Strong) + 20 + k.Measure(after, ui.Small, ui.Plain), Y: left.Y + 8, W: 72, H: 24}, "Show all", ui.Small, true) {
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
	ink := qualityInk(p.Rarity)
	k.Box(r, ui.PanelRaised, qualityEdge(p.Rarity), ui.BorderWidth)
	side := min(r.H-24, 56)
	icon := ui.Rect{X: r.X + 14, Y: r.Y + 14, W: side, H: side}
	s.drawSlotIcon(p.Slot, icon.Inset(3), p, ink)
	s.drawGild(icon.X+icon.W-16, icon.Y+1, p.Gild)
	x := icon.X + side + 14
	wide := r.X + r.W - 12 - x
	k.Label(x, r.Y+12, fitIn(k, t.Name(p), ui.Body, ui.Strong, wide), ui.Body, ui.Strong, ui.Text)
	cx := x
	cx += k.Chip(cx, r.Y+36, p.Rarity.Name(), ink) + 6
	k.Chip(cx, r.Y+36, t.SlotList[p.Slot].Name, ui.TextDim)
	gain, more := gainWords(t, kit, p, g.inHand())
	if words := keepsakeWords(p); words != "" {
		gain, more = words, false
	}
	gi := ui.Good
	if !more {
		gi = ui.TextDim
	}
	// The gain has the card's whole width above the button, so it reads in
	// full even in a 1024 by 600 window.
	bw := float32(92)
	k.Label(x, r.Y+66, fitIn(k, gain, ui.Small, ui.Strong, wide), ui.Small, ui.Strong, gi)
	if vs := "vs. equipped"; more && k.Measure(vs, ui.Small, ui.Plain) <= wide-bw-8 {
		k.Label(x, r.Y+r.H-32, vs, ui.Small, ui.Plain, ui.TextDim)
	}
	btn := ui.Rect{X: r.X + r.W - 12 - bw, Y: r.Y + r.H - 10 - 30, W: bw, H: 30}
	if k.ButtonArt(btn, equipWords(p), ui.Body, ui.Quiet, why == "", 0, nil) && why == "" {
		g.tell(proto.Equip{Piece: p.ID})
	}
}

// drawMaterials draws "Crafting Materials": a row for Ember Essence and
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
	for _, id := range materialIDs(t) {
		n := kit.Materials[id]
		if n == 0 && t.Material(id) < 0 {
			continue // a tier's material shows once some is found
		}
		tiles = append(tiles, tile{toastMaterial, t.MaterialName(id), fmt.Sprintf("×%d", n), n > 0})
	}
	tiles = append(tiles, tile{toastFragment, "Fragments", fmt.Sprintf("%d / %d", kit.Fragments, t.ForgeFragments), kit.Fragments > 0})
	if kit.Embers > 0 {
		tiles = append(tiles, tile{toastEmber, "Spring Ember", fmt.Sprintf("×%d", kit.Embers), true})
	}
	const hearthH = 48
	for i, tl := range tiles {
		b := materialRow(in, i, len(tiles), hearthH+56)
		if i > 0 {
			k.Hair(b.X, b.Y, b.W)
		}
		alpha, ink := 1.0, ui.Text
		if !tl.have {
			alpha, ink = 0.45, ui.TextDim
		}
		is := min(24, b.H-8)
		s.drawLootIcon(tl.kind, b.X+4, b.Y+(b.H-is)/2, is, alpha)
		y := b.Y + (b.H-float32(ui.Body))/2
		k.Label(b.X+42, y, tl.name, ui.Body, ui.Strong, ink)
		k.Label(b.X+b.W-4-k.Measure(tl.count, ui.Body, ui.Strong), y, tl.count, ui.Body, ui.Strong, ink)
	}
	inside := g.at.realm == proto.Dungeon
	line := "Bring materials to the Hearth to craft and gild stronger gear!"
	if inside {
		line = "Not inside a dungeon!"
	}
	hy := in.Y + in.H - hearthH
	k.Lines(in.X, hy-44, in.W, line, ui.Small, ui.Plain, ui.TextDim)
	if k.ButtonArt(ui.Rect{X: in.X, Y: hy, W: in.W, H: hearthH}, "Visit Hearth", ui.Heading, ui.Primary, !inside, 0, nil) && !inside {
		g.openHearthMenu()
	}
}

// materialRow gives row i of n of Crafting Materials, over foot.
func materialRow(in ui.Rect, i, n int, foot float32) ui.Rect {
	h := min(44, (in.H-foot)/float32(n))
	return ui.Rect{X: in.X, Y: in.Y + float32(i)*h, W: in.W, H: h}
}
