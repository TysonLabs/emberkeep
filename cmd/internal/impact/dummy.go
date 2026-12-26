package impact

import (
	"image/color"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The training dummy, and how a blow on it shows: it flashes near white
// and rocks back. See issue #78 and "Hit feedback" in docs/ui.md.

var (
	dummyWood  = rl.NewColor(0x6E, 0x4C, 0x2A, 255)
	dummyDark  = rl.NewColor(0x3F, 0x2B, 0x17, 255)
	dummyStraw = rl.NewColor(0xC9, 0xA2, 0x4B, 255)
	dummySack  = rl.NewColor(0xA8, 0x84, 0x3A, 255)
	// DummyMark is the round mark to aim at on the dummy's front.
	DummyMark = rl.NewColor(0xB2, 0x3A, 0x2E, 255)
)

// DummyTall is to the top of its head, in blocks.
const DummyTall = 2.3

// Set from the effect settings (settings.go).
var (
	DummyRock float64 // seconds it rocks after a blow
	dummyLean float64 // degrees it leans back at the blow
	HitFlash  float64 // seconds a thing is drawn white when a blow lands
)

// DrawDummy draws a target to practise on: a post on a foot, a straw body
// with a round mark, arms on a bar and a sack for a head. Its foot stands
// at pos, and it faces +X before it is turned by yaw radians. struck is
// the seconds since a blow last landed on it: it flashes, then rocks back.
// It must be called inside the 3D view.
func DrawDummy(pos [3]float64, yaw, struck float64) {
	wood, straw, sack, target := dummyWood, dummyStraw, dummySack, DummyMark
	if struck < HitFlash {
		wood, straw, sack, target = Flashed(wood), Flashed(straw), Flashed(sack), Flashed(target)
	}
	lean := float32(0)
	if struck < DummyRock {
		left := 1 - struck/DummyRock
		lean = float32(dummyLean * left * math.Cos(struck*tunedVFX.Target.RockWobbleRadiansS))
	}
	box := func(x, y, z, w, h, d float32, c color.RGBA) {
		rl.DrawCubeV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), c)
		rl.DrawCubeWiresV(rl.NewVector3(x, y+h/2, z), rl.NewVector3(w, h, d), dummyDark)
	}
	rl.PushMatrix()
	rl.Translatef(float32(pos[0]), float32(pos[1]), float32(pos[2]))
	rl.Rotatef(float32(-yaw*180/math.Pi), 0, 1, 0)
	box(0, 0, 0, 0.9, 0.12, 0.9, wood)
	rl.Rotatef(lean, 0, 0, 1) // back, away from where it faces
	box(0, 0.12, 0, 0.2, 1.7, 0.2, wood)
	box(0, 0.75, 0, 0.5, 0.95, 0.75, straw)
	box(0, 1.42, 0, 0.16, 0.16, 1.6, wood)
	box(0, 1.75, 0, 0.44, 0.46, 0.44, sack)
	// The mark to aim at, on its front.
	rl.DrawCubeV(rl.NewVector3(0.26, 1.22, 0), rl.NewVector3(0.02, 0.34, 0.34), target)
	rl.DrawCubeV(rl.NewVector3(0.27, 1.22, 0), rl.NewVector3(0.02, 0.14, 0.14), straw)
	rl.PopMatrix()
}

// Flashed gives a colour as it is drawn in the moment a blow lands: near
// white (target.flash_white_share in vfx.json), with a trace of the
// colour so the shape still reads.
func Flashed(c color.RGBA) color.RGBA {
	return flashedBy(c, tunedVFX.Target.FlashWhiteShare)
}

// HitWhite gives how far towards white a creature is drawn, since seconds
// after a blow landed on it: Flashed's share for HitFlash, then not at all.
func HitWhite(since float64) float64 {
	if since >= HitFlash {
		return 0
	}
	return tunedVFX.Target.FlashWhiteShare
}

// flashedBy mixes a colour toward white by a share. The colour's part is
// rounded down and white's to the nearest, so a share of 0.8 gives
// exactly what the code gave before it was in data: v/5 + 204.
func flashedBy(c color.RGBA, white float64) color.RGBA {
	w := math.Round(255 * white)
	mix := func(v uint8) uint8 {
		return uint8(min(255, math.Floor(float64(v)*(1-white)+1e-9)+w))
	}
	return color.RGBA{mix(c.R), mix(c.G), mix(c.B), c.A}
}
