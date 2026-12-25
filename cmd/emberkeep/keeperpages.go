package main

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The two pages of the ten slots' pane that are of the keeper and not of their
// gear alone (#604): Stats, and Pack with the materials.

// keeperStatsLayout is the page Stats: the level, the stats and the end boss's
// Epic piece at the left, the weapon in hand and its Twists at the right.
type keeperStatsLayout struct {
	level, stats, pity ui.Rect
	weapon, twists     ui.Rect
}

const levelH = 56 // what is in the level's section

func layKeeperStats(room ui.Rect) (l keeperStatsLayout) {
	w := room.W*0.5 - rpgGap/2
	l.level = ui.Rect{X: room.X, Y: room.Y, W: w, H: rpgSecHead + levelH + rpgSecPad}
	l.stats = ui.Rect{X: room.X, Y: l.level.Y + l.level.H + rpgGap, W: w, H: rpgSecHead + statH + rpgSecPad}
	l.pity = ui.Rect{X: room.X, Y: l.stats.Y + l.stats.H + rpgGap, W: w, H: pityHintH}
	x := room.X + w + rpgGap
	l.weapon = ui.Rect{X: x, Y: room.Y, W: w, H: rpgSecHead + equippedH + rpgSecPad}
	y := l.weapon.Y + l.weapon.H + rpgGap
	l.twists = ui.Rect{X: x, Y: y, W: w, H: room.Y + room.H - y}
	return l
}

func (s *scene) drawKeeperStats(g *game, room ui.Rect) {
	k := s.hud
	l := layKeeperStats(room)
	t, kit, pt, c, f := gear.Built(), g.kit(), progress.Built(), g.progress.Character, g.inHand()
	in := s.section(l.level, fmt.Sprintf("KEEPER LEVEL %d", c.Level), "", "")
	xpLine(k, in.X, in.Y+4, in.W, c.Level, c.XP, pt.KeeperXP)
	// What the Keeper Level gives (#338, #367).
	k.Label(in.X, in.Y+30, fitIn(k, keeperGives(pt, c.Level), ui.Small, ui.Plain, in.W), ui.Small, ui.Plain, ui.TextDim)

	in = s.section(l.stats, "KEEPER STATS", "", "")
	// Power first (#367 part 4): one number that rises with the levels
	// and the gear.
	st := append([][2]string{{"Power", fmt.Sprint(powerOf(t, pt, kit, c, f))}}, keeperStats(t, pt, kit, c, f)...)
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
	// The end boss's Epic piece (#367 part 4): how many wins, at most, until
	// it is sure.
	s.drawPityHint(t, kit, l.pity)

	if !f.Built() {
		s.drawBareHands(g, l.weapon)
		return
	}
	in = s.section(l.weapon, "EQUIPPED WEAPON", "", weaponGivesAt(pt, f, c.Weapons[f].Level))
	if s.drawEquipped(g, in, f) {
		g.openRPG(rpgWeapons)
		return
	}
	in = s.section(l.twists, "ACTIVE TWISTS", "", combat.Of(f).Name)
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

// layKeeperPack gives the page Pack: every piece at the left, the materials at
// the right.
func layKeeperPack(room ui.Rect) (pack, stuff ui.Rect) {
	w := min(400, room.W*0.36)
	pack = ui.Rect{X: room.X, Y: room.Y, W: room.W - w - rpgGap, H: room.H}
	return pack, ui.Rect{X: pack.X + pack.W + rpgGap, Y: room.Y, W: w, H: room.H}
}

// drawKeeperPack draws every piece in the pack, the newest first, each with
// Wear, and the materials with Visit Hearth. A press on a piece shows its card
// on the page of its slot.
func (s *scene) drawKeeperPack(g *game, p *lootPane, v *keeperLoot, room ui.Rect) {
	const cols = 2
	pack, stuff := layKeeperPack(room)
	n := len(v.Pack)
	in := s.section(pack, "PACK", "", fmt.Sprintf("%d of %d", n, gear.Built().PackSize))
	if n == 0 {
		s.hud.Lines(in.X, in.Y+8, in.W, "Your pack is empty. Win a fight or open a chest!", ui.Body, ui.Plain, ui.TextDim)
	}
	rows, pages := lootRows(in, cols, n)
	per := rows * cols
	p.page = min(p.page, pages-1)
	for i := range min(per, n-p.page*per) {
		it := &v.Pack[n-1-p.page*per-i]
		if used, _ := s.lootPackLine(p, v, it, lootRowAt(in, cols, i)); used {
			p.show(it)
			g.followPane()
			return
		}
	}
	s.lootPager(&p.page, pages, in)
	s.lootSays(v, in)
	s.drawMaterials(g, gear.Built(), g.kit(), stuff)
}
