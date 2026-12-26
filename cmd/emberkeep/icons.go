package main

import (
	_ "embed"
	"image/color"
	"maps"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The pictures of the fighting bar's attacks and skills. Each is pixel art drawn for
// Emberkeep, at the size of a slot's icon (48 px), drawn with point
// filtering and scaled in whole steps only, so its pixels stay square.
// See "Action bar" in docs/ui.md.

//go:embed art/shield_slam_48.png
var shieldSlamPNG []byte // original art made for Emberkeep (design/ui/icons, 16 December 2026)

//go:embed art/swing_48.png
var swingPNG []byte // original art made for Emberkeep (design/ui/icons, 16 December 2026)

// The starter weapons' attacks and skills (#341, #342, #343): original
// art made for Emberkeep (design/ui/icons, approved 20 December 2026).
var (
	//go:embed art/arrow_48.png
	arrowPNG []byte
	//go:embed art/rain_of_arrows_48.png
	rainOfArrowsPNG []byte
	//go:embed art/fire_bolt_48.png
	fireBoltPNG []byte
	//go:embed art/burning_ground_48.png
	burningGroundPNG []byte
	//go:embed art/hearth_mend_48.png
	hearthMendPNG []byte
	//go:embed art/ring_of_embers_48.png
	ringOfEmbersPNG []byte
)

// The weapon skills of levels 2, 4, 6 and 8 (#371 S5): original pixel
// art made for Emberkeep, drawn by cmd/skillicons in the palette and the
// outline of the pictures above (a test checks they are what it draws).
var (
	//go:embed art/raise_shield_48.png
	raiseShieldPNG []byte
	//go:embed art/shield_bang_48.png
	shieldBangPNG []byte
	//go:embed art/spin_slash_48.png
	spinSlashPNG []byte
	//go:embed art/shield_charge_48.png
	shieldChargePNG []byte
	//go:embed art/leap_back_48.png
	leapBackPNG []byte
	//go:embed art/volley_48.png
	volleyPNG []byte
	//go:embed art/triple_shot_48.png
	tripleShotPNG []byte
	//go:embed art/piercing_arrow_48.png
	piercingArrowPNG []byte
	//go:embed art/snare_arrow_48.png
	snareArrowPNG []byte
	//go:embed art/fire_ring_48.png
	fireRingPNG []byte
	//go:embed art/arcane_nova_48.png
	arcaneNovaPNG []byte
	//go:embed art/flame_line_48.png
	flameLinePNG []byte
	//go:embed art/fireball_48.png
	fireballPNG []byte
	//go:embed art/meteor_48.png
	meteorPNG []byte
	//go:embed art/warm_glow_48.png
	warmGlowPNG []byte
	//go:embed art/ember_shield_48.png
	emberShieldPNG []byte
	//go:embed art/drowsy_smoke_48.png
	drowsySmokePNG []byte
	//go:embed art/rekindle_48.png
	rekindlePNG []byte
	//go:embed art/sanctuary_pulse_48.png
	sanctuaryPulsePNG []byte
)

// iconArt is the picture of each slot that has one, by the slot's name.
var iconArt = map[string][]byte{
	"Swing":           swingPNG,
	"Shield Slam":     shieldSlamPNG,
	"Quick Shot":      arrowPNG,
	"Volley":          volleyPNG,
	"Rain of Arrows":  rainOfArrowsPNG,
	"Lantern Bolt":    fireBoltPNG,
	"Burning Ground":  burningGroundPNG,
	"Hearth-Mend":     hearthMendPNG,
	"Ring of Embers":  ringOfEmbersPNG,
	"Raise Shield":    raiseShieldPNG,
	"Shield Bang":     shieldBangPNG,
	"Spin Slash":      spinSlashPNG,
	"Shield Charge":   shieldChargePNG,
	"Leap Back":       leapBackPNG,
	"Triple Shot":     tripleShotPNG,
	"Piercing Arrow":  piercingArrowPNG,
	"Snare Arrow":     snareArrowPNG,
	"Fire Ring":       fireRingPNG,
	"Arcane Nova":     arcaneNovaPNG,
	"Flame Line":      flameLinePNG,
	"Fireball":        fireballPNG,
	"Meteor":          meteorPNG,
	"Warm Glow":       warmGlowPNG,
	"Ember Shield":    emberShieldPNG,
	"Drowsy Smoke":    drowsySmokePNG,
	"Rekindle":        rekindlePNG,
	"Sanctuary Pulse": sanctuaryPulsePNG,
}

// iconNative is the size the pictures are drawn at.
const iconNative = 48

// icons holds the slot pictures, once the window is open.
type icons struct {
	byName map[string]rl.Texture2D
	// weapons are the pictures of the weapon types themselves.
	weapons map[progress.Type]rl.Texture2D
}

// loadIcons loads the slot pictures. The window must be open.
func loadIcons() icons {
	ic := icons{byName: map[string]rl.Texture2D{}, weapons: map[progress.Type]rl.Texture2D{}}
	art := laterIcons() // #469
	maps.Copy(art, iconArt)
	load := func(png []byte) rl.Texture2D {
		img := rl.LoadImageFromMemory(".png", png, int32(len(png)))
		t := rl.LoadTextureFromImage(img)
		rl.UnloadImage(img)
		rl.SetTextureFilter(t, rl.FilterPoint)
		return t
	}
	for name, png := range art {
		ic.byName[name] = load(png)
	}
	for f := range progress.AllTypes {
		if png := weaponArt(f); png != nil {
			ic.weapons[f] = load(png)
		}
	}
	return ic
}

// unload gives back what loadIcons took.
func (ic icons) unload() {
	for _, t := range ic.byName {
		rl.UnloadTexture(t)
	}
	for _, t := range ic.weapons {
		rl.UnloadTexture(t)
	}
}

// skill gives the drawing of a slot's picture (an attack or a skill), or
// nil for a slot that has none.
func (ic icons) skill(name string) func(rl.Rectangle, color.RGBA) {
	return drawsArt(ic.byName[name])
}

// weapon gives the drawing of a weapon type's own picture, or nil for a type
// that has none.
func (ic icons) weapon(f progress.Type) func(rl.Rectangle, color.RGBA) {
	return drawsArt(ic.weapons[f])
}

func drawsArt(t rl.Texture2D) func(rl.Rectangle, color.RGBA) {
	if t.ID == 0 {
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
