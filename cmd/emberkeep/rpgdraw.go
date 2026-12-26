package main

import (
	"fmt"
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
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
	progress.FireStaff:   "Cast & Burn · Long Range",
	progress.EmberCenser: "Ranged Wave & Heal",
}

// --- Character ---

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

// materialTile is a row of Crafting Materials.
type materialTile struct {
	kind  toastKind
	zone  string // a zone's material, which has a picture of its own, or ""
	name  string
	count string
	have  bool
}

func materialTiles(t *gear.Tuning, kit gear.Kit) []materialTile {
	tiles := []materialTile{{kind: toastEssence, name: "Ember Essence", count: fmt.Sprintf("×%d", kit.Essence), have: kit.Essence > 0}}
	for _, id := range materialIDs(t) {
		n, zone := kit.Materials[id], ""
		if t.Material(id) < 0 {
			if n == 0 {
				continue // a tier's material shows once some is found
			}
			zone = id
		}
		tiles = append(tiles, materialTile{toastMaterial, zone, t.MaterialName(id), fmt.Sprintf("×%d", n), n > 0})
	}
	tiles = append(tiles, materialTile{kind: toastFragment, name: "Fragments", count: fmt.Sprintf("%d / %d", kit.Fragments, t.ForgeFragments), have: kit.Fragments > 0})
	if kit.Embers > 0 {
		tiles = append(tiles, materialTile{kind: toastEmber, name: "Spring Ember", count: fmt.Sprintf("×%d", kit.Embers), have: true})
	}
	return tiles
}

// drawMaterials draws "Crafting Materials": a row for Ember Essence and
// each material, the fragments, and a Spring Ember once found; a line
// about the Hearth; and Visit Hearth.
func (s *scene) drawMaterials(g *game, t *gear.Tuning, kit gear.Kit, r ui.Rect) {
	k := s.hud
	in := s.section(r, "CRAFTING MATERIALS", "", "")
	tiles := materialTiles(t, kit)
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
		if tl.zone != "" {
			s.materialIcon(tl.zone, ui.Rect{X: b.X + 4, Y: b.Y + (b.H-is)/2, W: is, H: is}, fadedBy(ui.White, float32(alpha)))
		} else {
			s.drawLootIcon(tl.kind, b.X+4, b.Y+(b.H-is)/2, is, alpha)
		}
		y := b.Y + (b.H-float32(ui.Body))/2
		k.Label(b.X+42, y, tl.name, ui.Body, ui.Strong, ink)
		k.Label(b.X+b.W-4-k.Measure(tl.count, ui.Body, ui.Strong), y, tl.count, ui.Body, ui.Strong, ink)
	}
	inside := g.at.realm == proto.Dungeon
	line := "Gild and upgrade at the Hearth. Use a zone's stuff in Make."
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
