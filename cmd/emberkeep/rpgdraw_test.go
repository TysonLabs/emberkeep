package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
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
		// Active Twists, under the stats and the weapon.
		above := (rpgSecHead + statH + rpgSecPad) + rpgGap + (rpgSecHead + equippedH + rpgSecPad) + rpgGap
		in := sectionRoom(room.W*0.5-rpgGap/2, room.H-float32(above))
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
		// TWISTS, under the abilities.
		in = sectionRoom(room.W-min(280, room.W*0.27)-rpgGap, room.H-(rpgSecHead+abilitiesTall+rpgSecPad)-rpgGap)
		rows = nil
		for i := range progress.TwistMastery + 1 {
			rows = append(rows, twistPlace(in, i, progress.TwistMastery+1))
		}
		check("Twist's row", in, rows, 32)
		// Two rows of found gear, over the pager, at their full height.
		if in = sectionRoom(room.W, room.H); 2*foundCardH+foundGap+28 > in.H {
			t.Errorf("%v: two rows of found gear need %d, there is %v", size, 2*foundCardH+foundGap+28, in.H)
		}
	}
}

// A common piece has the panels' own line; a better one has its colour.
func TestABetterPieceStandsOut(t *testing.T) {
	if qualityEdge(loot.Common) != ui.Border || qualityEdge(loot.Uncommon) != impact.LootColour(loot.Uncommon) || qualityEdge(loot.Epic) != impact.LootColour(loot.Epic) {
		t.Error("the lines round the qualities are not told apart")
	}
}

// An empty slot names a place that gives pieces for it.
func TestEmptySlotPointsToItsLootSource(t *testing.T) {
	for slot := range loot.Slots {
		want := "Find in dungeons!"
		if slot == loot.Cape || slot == loot.Ring || slot == loot.OffHand {
			want = "Find in a zone!"
		}
		if got := slotHint(slot); got != want {
			t.Errorf("%s: got %q, want %q", slot.ID(), got, want)
		}
	}
}

func TestInventoryShowsShieldGainWithBowInHand(t *testing.T) {
	tu := gear.Built()
	k := gear.Start(tu, progress.Bow)
	it, ok := loot.Built().Piece(loot.OffHand, loot.MeadowCopper, loot.Common, progress.NoWeapon)
	if !ok {
		t.Fatal("missing Copper Shield")
	}
	p := gear.PieceOf(it)
	p.ID = k.Next
	k.Next++
	k.Pieces = append(k.Pieces, p)
	after, err := k.Equip(p.ID)
	if err != nil || after.Worn[loot.MainHand] != 0 || tu.Stats(after, progress.NoWeapon).Armour-tu.Stats(k, progress.Bow).Armour != 3 {
		t.Fatal("expected the shield to remove the bow and add three armour")
	}
	if got, more := gainWords(tu, k, p, progress.Bow); !more || got != "+3 Armour" {
		t.Errorf("shield preview: %q, more %v", got, more)
	}
}
