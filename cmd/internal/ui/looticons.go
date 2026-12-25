package ui

import (
	"embed"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/loot"
)

// The pictures of loot (#604): Design's icon pack, 64 pixels square. The
// lookups give a PNG by the ids of package loot, or nil for an id with none.

//go:embed art/*_64.png
var lootArt embed.FS

// LootIconNative is the size the loot pictures are drawn at.
const LootIconNative = 64

func lootPNG(name string) []byte {
	b, err := lootArt.ReadFile("art/" + name + "_64.png")
	if err != nil {
		return nil
	}
	return b
}

// slotPictures name a slot's picture where it is not the slot's id.
var slotPictures = map[loot.Slot]string{loot.MainHand: "sword", loot.OffHand: "shield"}

// PieceIcon gives the picture of a piece by its slot and tier. Design has drawn
// each tier's amulet and ring, and Heartfire's shield. Any other piece has the
// one picture of its slot, which is Ashen Obsidian's: the name and the rarity
// tell the tiers apart until the rest are drawn. A main-hand piece's picture is
// a sword: the game has its own pictures of the other weapon types.
func PieceIcon(slot loot.Slot, tier loot.Tier) []byte {
	name := slot.ID()
	if n, ok := slotPictures[slot]; ok {
		name = n
	}
	if b := lootPNG(name + "_" + tier.ID()); b != nil {
		return b
	}
	return lootPNG(name + "_" + loot.AshenObsidian.ID())
}

// MaterialIcon gives the picture of a crafting material by its id in the
// catalogue, such as "amber_sap".
func MaterialIcon(id string) []byte { return lootPNG("material_" + id) }

// RarityIcon gives a rarity's badge. Each has its own shape as well as its own
// colour.
func RarityIcon(r loot.Rarity) []byte { return lootPNG("rarity_badge_" + r.ID()) }

// SalvageIcon is the picture of the salvage hammer.
func SalvageIcon() []byte { return lootPNG("utility_salvage_hammer") }

// StandIcon is the picture of the armour stand.
func StandIcon() []byte { return lootPNG("utility_armor_stand") }

// LoadIcon puts one of these pictures on the graphics card, with its pixels
// kept sharp. The window must be open. The caller unloads it.
func LoadIcon(png []byte) rl.Texture2D {
	if len(png) == 0 {
		return rl.Texture2D{}
	}
	img := rl.LoadImageFromMemory(".png", png, int32(len(png)))
	defer rl.UnloadImage(img)
	t := rl.LoadTextureFromImage(img)
	rl.SetTextureFilter(t, rl.FilterPoint)
	return t
}
