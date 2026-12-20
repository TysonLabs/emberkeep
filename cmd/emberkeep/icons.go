package main

import (
	_ "embed"
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The pictures of the fighting bar's attacks and skills. Each is pixel art drawn for
// Emberkeep, at the size of a slot's icon (48 px), drawn with point
// filtering and scaled in whole steps only, so its pixels stay square.
// See "Action bar" in docs/ui.md.

//go:embed art/shield_slam_48.png
var shieldSlamPNG []byte // original art made for Emberkeep (design/ui/icons, 16 December 2026)

//go:embed art/swing_48.png
var swingPNG []byte // original art made for Emberkeep (design/ui/icons, 16 December 2026)

// iconArt is the picture of each slot that has one, by the slot's name.
var iconArt = map[string][]byte{
	"Swing":       swingPNG,
	"Shield Slam": shieldSlamPNG,
}

// iconNative is the size the pictures are drawn at.
const iconNative = 48

// icons holds the slot pictures, once the window is open.
type icons struct {
	byName map[string]rl.Texture2D
}

// loadIcons loads the slot pictures. The window must be open.
func loadIcons() icons {
	ic := icons{byName: map[string]rl.Texture2D{}}
	for name, png := range iconArt {
		img := rl.LoadImageFromMemory(".png", png, int32(len(png)))
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(t, rl.FilterPoint)
		ic.byName[name] = t
	}
	return ic
}

// unload gives back what loadIcons took.
func (ic icons) unload() {
	for _, t := range ic.byName {
		rl.UnloadTexture(t)
	}
}

// skill gives the drawing of a slot's picture (an attack or a skill), or
// nil for a slot that has none.
func (ic icons) skill(name string) func(rl.Rectangle, color.RGBA) {
	t, ok := ic.byName[name]
	if !ok || t.ID == 0 {
		return nil
	}
	return func(box rl.Rectangle, tint color.RGBA) {
		src := rl.NewRectangle(0, 0, float32(t.Width), float32(t.Height))
		rl.DrawTexturePro(t, src, wholeSteps(box, iconNative), rl.NewVector2(0, 0), 0, tint)
	}
}

// wholeSteps gives where a picture native pixels across goes in a box: as
// large as it fits in whole steps (1, 2, 3 times), centred on whole
// pixels. A box smaller than the picture takes it at its own size.
func wholeSteps(box rl.Rectangle, native float32) rl.Rectangle {
	step := float32(math.Max(1, math.Floor(float64(min(box.Width, box.Height)/native))))
	side := native * step
	x := float32(math.Round(float64(box.X + (box.Width-side)/2)))
	y := float32(math.Round(float64(box.Y + (box.Height-side)/2)))
	return rl.NewRectangle(x, y, side, side)
}
