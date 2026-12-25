package ui

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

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
// each tier's amulet and ring, and Heartfire's shield. Any other piece has its
// slot's Ashen Obsidian picture in the tier's colours (tierTints), a placeholder
// Design agreed to until they draw the rest (#604). A main-hand piece's picture
// is a sword: the game has its own pictures of the other weapon types.
func PieceIcon(slot loot.Slot, tier loot.Tier) []byte {
	name := slot.ID()
	if n, ok := slotPictures[slot]; ok {
		name = n
	}
	if b := lootPNG(name + "_" + tier.ID()); b != nil {
		return b
	}
	b := lootPNG(name + "_" + loot.AshenObsidian.ID())
	tint, ok := tierTints[tier]
	if b == nil || !ok {
		return b
	}
	key := name + "_" + tier.ID()
	if made, ok := tinted.Load(key); ok {
		return made.([]byte)
	}
	b = inTint(b, tint)
	tinted.Store(key, b)
	return b
}

// tierTint is a tier's colours for a borrowed picture, darkest to brightest,
// with the trim before the last.
type tierTint [5]color.NRGBA

var tierTints = map[loot.Tier]tierTint{
	loot.MeadowCopper:         {tone(0x7e4526), tone(0xc87a45), tone(0xf2b27e), tone(0x8ccb5a), tone(0xc4ec8e)},
	loot.CragCrystal:          {tone(0x525d6b), tone(0x8e9baa), tone(0xd6dee8), tone(0x6fe0f5), tone(0xd4faff)},
	loot.BogHide:              {tone(0x3f5a2a), tone(0x6e8c4a), tone(0x9dba6a), tone(0xa98a5a), tone(0xc9b27a)},
	loot.AmberGilt:            {tone(0x9c7330), tone(0xc99a44), tone(0xffd98a), tone(0x704e2e), tone(0xfff0b8)},
	loot.HeartfireDragonscale: {tone(0x1c1714), tone(0x332a24), tone(0x5a4a3a), tone(0xf5c451), tone(0xffe9a8)},
}

// ashenTones says which colour of a tint each of Ashen Obsidian's becomes. The
// outline and the wood of a grip are not here: they stay.
var ashenTones = map[color.NRGBA]int{
	tone(0x15171d): 0, tone(0x1e2029): 0,
	tone(0x3c4050): 1, tone(0xd6dee8): 1, // plate, and a blade
	tone(0x6e7488): 2, tone(0xf4f7fb): 2, // the light on them
	tone(0x9aa3b8): 3,
	tone(0xd0d6e4): 4,
}

// tinted keeps the tinted pictures, as PNGs by name.
var tinted sync.Map

func tone(c uint32) color.NRGBA {
	return color.NRGBA{R: uint8(c >> 16), G: uint8(c >> 8), B: uint8(c), A: 255}
}

// inTint gives an Ashen Obsidian picture in another tier's colours.
func inTint(b []byte, tint tierTint) []byte {
	from, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return b
	}
	to := image.NewNRGBA(from.Bounds())
	draw.Draw(to, to.Rect, from, to.Rect.Min, draw.Src)
	for y := to.Rect.Min.Y; y < to.Rect.Max.Y; y++ {
		for x := to.Rect.Min.X; x < to.Rect.Max.X; x++ {
			if i, ok := ashenTones[to.NRGBAAt(x, y)]; ok {
				to.SetNRGBA(x, y, tint[i])
			}
		}
	}
	var out bytes.Buffer
	if png.Encode(&out, to) != nil {
		return b
	}
	return out.Bytes()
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
