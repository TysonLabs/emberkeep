package ui

import (
	"bytes"
	"image/png"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
)

func TestEveryLootIDHasAPicture(t *testing.T) {
	b, err := os.ReadFile("../../../data/gear/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := loot.Read("catalogue.json", b)
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	check := func(what string, b []byte) {
		t.Helper()
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Errorf("%s has no picture: %v", what, err)
			return
		}
		if s := img.Bounds().Size(); s.X != LootIconNative || s.Y != LootIconNative {
			t.Errorf("%s: %v pixels, want %d square", what, s, LootIconNative)
		}
		used[string(b)] = true
	}
	for slot := range loot.Slots {
		for tier := loot.NoTier; tier < loot.Tiers; tier++ {
			check(slot.ID()+" of "+tier.ID(), PieceIcon(slot, tier))
		}
	}
	badges := map[string]bool{}
	for r := range loot.Rarities {
		check("rarity "+r.ID(), RarityIcon(r))
		badges[string(RarityIcon(r))] = true
	}
	if len(badges) != int(loot.Rarities) {
		t.Errorf("%d different badges for %d rarities", len(badges), loot.Rarities)
	}
	for _, tier := range c.TierList {
		check("material "+tier.Material.ID, MaterialIcon(tier.Material.ID))
	}
	check("salvage", SalvageIcon())
	check("the stand", StandIcon())

	files, err := lootArt.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 34 || len(used) != len(files) {
		t.Errorf("%d of the %d pictures are used, want all 34", len(used), len(files))
	}
}

func TestATiersOwnPictureIsUsedWhereThereIsOne(t *testing.T) {
	for _, slot := range []loot.Slot{loot.Amulet, loot.Ring} {
		seen := map[string]bool{}
		for tier := loot.NoTier + 1; tier < loot.Tiers; tier++ {
			seen[string(PieceIcon(slot, tier))] = true
		}
		if len(seen) != int(loot.Tiers-1) {
			t.Errorf("%s: %d different pictures, want one for each tier", slot.ID(), len(seen))
		}
	}
	if bytes.Equal(PieceIcon(loot.OffHand, loot.HeartfireDragonscale), PieceIcon(loot.OffHand, loot.AshenObsidian)) {
		t.Error("Heartfire's shield has its own picture, and it is not used")
	}
	if MaterialIcon("mud") != nil || PieceIcon(loot.Slots, loot.BogHide) != nil {
		t.Error("an id that is not there has a picture")
	}
}
