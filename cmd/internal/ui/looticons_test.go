package ui

import (
	"bytes"
	"image/color"
	"image/png"
	"os"
	"slices"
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
	if len(files) != 34 {
		t.Errorf("%d pictures, want 34", len(files))
	}
	for _, f := range files {
		b, err := lootArt.ReadFile("art/" + f.Name())
		if err != nil || !used[string(b)] {
			t.Errorf("%s is not used: %v", f.Name(), err)
		}
	}
}

// A borrowed picture has the tier's colours: every tier's differs, none of
// Ashen Obsidian's own greys are left, and none is like the orange and the red
// of danger.
func TestABorrowedPictureHasItsTiersColours(t *testing.T) {
	danger := []color.NRGBA{tone(0xff8a24), tone(0xff5a1f)}
	for slot := range loot.Slots {
		seen := map[string]bool{}
		for tier := loot.MeadowCopper; tier < loot.Tiers; tier++ {
			b := PieceIcon(slot, tier)
			seen[string(b)] = true
			img, err := png.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			name := slot.ID()
			if n, ok := slotPictures[slot]; ok {
				name = n
			}
			if lootPNG(name+"_"+tier.ID()) != nil {
				continue // its own
			}
			bad := map[color.NRGBA]bool{}
			for i := range LootIconNative * LootIconNative {
				c := color.NRGBAModel.Convert(img.At(i%LootIconNative, i/LootIconNative)).(color.NRGBA)
				if c.A == 0 || c == tone(0x0e1016) || c == tone(0x7a5230) { // the outline and a grip
					continue
				}
				near := slices.ContainsFunc(danger, func(d color.NRGBA) bool {
					r, g, b := int(c.R)-int(d.R), int(c.G)-int(d.G), int(c.B)-int(d.B)
					return r*r+g*g+b*b < 50*50
				})
				if tint := tierTints[tier]; near || !slices.Contains(tint[:], c) {
					bad[c] = true
				}
			}
			if len(bad) > 0 {
				t.Errorf("%s of %s has the colours %v", slot.ID(), tier.ID(), bad)
			}
		}
		if len(seen) != int(loot.Tiers-1) {
			t.Errorf("%s: %d different pictures, want one for each tier", slot.ID(), len(seen))
		}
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
