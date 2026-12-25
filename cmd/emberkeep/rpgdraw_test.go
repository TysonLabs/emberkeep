package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// sectionRoom is the room section leaves in a box.
func sectionRoom(w, h float32) ui.Rect {
	return ui.Rect{W: w - 2*rpgSecPad, H: h - rpgSecHead - rpgSecPad}
}

// The rows of Character, Inventory and Talents & Abilities fit their
// sections in every window, each tall enough for its words and button.
func TestTheMenusRowsFit(t *testing.T) {
	for _, size := range menuSizes {
		room := rpgRoom(size.w, size.h)
		check := func(what string, in ui.Rect, rows []ui.Rect, least float32) {
			t.Helper()
			for i, r := range rows {
				if !inside(r, in) || r.H < least {
					t.Errorf("%v: %s %d of %d is %+v in %+v", size, what, i+1, len(rows), r, in)
				}
				for _, o := range rows[:i] {
					if r.X < o.X+o.W-0.1 && o.X < r.X+r.W-0.1 && r.Y < o.Y+o.H-0.1 && o.Y < r.Y+r.H-0.1 {
						t.Errorf("%v: %s %d covers another", size, what, i+1)
					}
				}
			}
		}
		// The page Stats, and Active Twists under the weapon.
		l := layKeeperStats(room)
		check("part of Stats", room, []ui.Rect{l.level, l.stats, l.pity, l.weapon, l.twists}, pityHintH)
		in := sectionRoom(l.twists.W, l.twists.H)
		for n := 1; n <= progress.TwistMastery+1; n++ {
			rows, _ := activeRows(in, n)
			check("Twist picked", in, rows, float32(ui.Small)+4)
		}
		if _, lines := activeRows(in, 1); !lines {
			t.Errorf("%v: one Twist shows without its line", size)
		}
		// The materials, with a Spring Ember found, over Visit Hearth.
		in = sectionRoom(min(400, room.W*0.36), room.H)
		in.H -= 104
		var rows []ui.Rect
		n := len(gear.Built().Materials) + 3
		for i := range n {
			rows = append(rows, materialRow(in, i, n, 0))
		}
		check("material", in, rows, 32)
		// And with some of every zone's.
		rows, n = nil, n+len(loot.Built().TierList)
		for i := range n {
			rows = append(rows, materialRow(in, i, n, 0))
		}
		check("material of many", in, rows, float32(ui.Body)+4)
		// TWISTS, under the abilities.
		in = sectionRoom(room.W-min(280, room.W*0.27)-rpgGap, room.H-(rpgSecHead+abilitiesTall+rpgSecPad)-rpgGap)
		rows = nil
		for i := range progress.TwistMastery + 1 {
			rows = append(rows, twistPlace(in, i, progress.TwistMastery+1))
		}
		check("Twist's row", in, rows, 32)
		// The page Pack: rows as wide as those beside the paper doll, whose
		// names have room beside Wear.
		pack, stuff := layKeeperPack(room)
		check("part of Pack", room, []ui.Rect{pack, stuff}, 300)
		if row := lootRowAt(sectionRoom(pack.W, pack.H), 2, 0); row.W < 220 {
			t.Errorf("%v: a piece in the pack is %.0f wide", size, row.W)
		}
	}
}
