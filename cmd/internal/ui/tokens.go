// Package ui is the kit every screen of Emberkeep is drawn with: the game's
// HUD and menus, and the launcher. It holds the tokens of
// docs/ui.md (colours, type sizes, radius, spacing, timings) and the parts
// built from them: a panel, a button, a text field, a slot, a tooltip, a
// tag, a key cap and a bar.
//
// A screen uses these and nothing else: no colour, size or font of its own.
// A value that is missing is added here, and to docs/ui.md.
//
// Sizes are in design units: pixels at a UI scale of 100%. The kit
// multiplies by its scale when it draws, so a screen is laid out once.
package ui

import (
	"image/color"
	"math"
)

// The colours. See "Tokens" in docs/ui.md.
var (
	Panel       = color.RGBA{0x1C, 0x18, 0x14, 0xDB} // the body of a panel, 86% opaque
	PanelRaised = color.RGBA{0x2A, 0x24, 0x1E, 0xFF} // a slot, a field, a row
	PanelActive = color.RGBA{0x3A, 0x2F, 0x1F, 0xFF} // a raised part that is selected
	SlotHover   = color.RGBA{0x39, 0x32, 0x29, 0xFF} // a fighting bar slot under the pointer
	SlotPressed = color.RGBA{0x21, 0x1C, 0x17, 0xFF} // a fighting bar slot held down
	CapFill     = color.RGBA{0x14, 0x11, 0x0F, 0xF0} // under a slot's key cap, 94%
	Border      = color.RGBA{0x6B, 0x5A, 0x3A, 0xFF}
	Gold        = color.RGBA{0xD9, 0xA4, 0x41, 0xFF} // titles, the selected outline
	Copper      = color.RGBA{0xC8, 0x74, 0x2C, 0xFF} // the primary button
	WarmGold    = color.RGBA{0xE6, 0xB8, 0x4C, 0xFF} // a positive button, as Again on Dungeon Clear (#338)
	Ember       = color.RGBA{0xFF, 0x8A, 0x24, 0xFF} // the game's own orange
	Text        = color.RGBA{0xEC, 0xE4, 0xD6, 0xFF}
	White       = color.RGBA{0xFF, 0xFF, 0xFF, 0xFF} // the harm of a blow, over the world
	TextDim     = color.RGBA{0xA6, 0x9E, 0x93, 0xFF} // secondary text and labels
	TextOnLight = color.RGBA{0x1A, 0x12, 0x0A, 0xFF} // text on gold or copper
	Danger      = color.RGBA{0xEB, 0x73, 0x65, 0xFF} // damage, an error; light enough to read on a panel over bright land
	DangerPanel = color.RGBA{0x3A, 0x1B, 0x17, 0xFF} // the body of a destructive button
	DangerText  = color.RGBA{0xF2, 0xB8, 0xAE, 0xFF}
	Good        = color.RGBA{0x6C, 0xC4, 0x6C, 0xFF}
	Ground      = color.RGBA{0x14, 0x11, 0x0F, 0xFF} // behind everything, where there is no world
	Scrim       = color.RGBA{0x00, 0x00, 0x00, 0x73} // over the world behind a full-screen menu
	Well        = color.RGBA{0x1A, 0x15, 0x12, 0xFF} // the empty part of a bar
	Trail       = color.RGBA{0xF5, 0xE8, 0xC1, 0xFF} // the part of a bar just lost, before it eases out
	CoolShade   = color.RGBA{0x00, 0x00, 0x00, 0xAB} // over what is left of a wait, 67%
	Unknown     = color.RGBA{0x5A, 0x50, 0x46, 0xFF} // the ? of what the player has not found
	Cream       = color.RGBA{0xFF, 0xF4, 0xDC, 0xFF} // result words ("Wave clear!", "Up you get!") and a friend's mark over the world
	// Uncommon is the colour of uncommon gear (#323), always beside the
	// word "Uncommon": a stand-in until the quality colours are chosen
	// (docs/ui.md, "Open decisions"). Common gear is Text and ember-forged
	// gear Gold.
	Uncommon = color.RGBA{0x8F, 0xB8, 0xDE, 0xFF}
)

// Size is a size of type.
type Size float32

// The sizes of type, at 100% scale. Nothing is smaller than Small.
const (
	Mark    Size = 96 // the large ? of a locked Codex entry
	Title   Size = 32
	Dialog  Size = 24 // the title of a question over a menu
	Item    Size = 22 // the label of a menu row
	Heading Size = 20
	Body    Size = 16
	Small   Size = 13

	// On the fighting bar (action bar v2): the mode pill's words and
	// keys, a slot's name, a slot's key, the seconds of a wait, the
	// player's health ("n / most"), and the clean-dodge count, and that
	// count while it pops. Raised on 16 December 2026 (design answer on
	// #162) so the game matches the mock-ups.
	PillText   Size = 15
	SlotName   Size = 16
	SlotKey    Size = 19
	WaitTime   Size = 33
	HealthText Size = 21
	TallyCount Size = 28
	TallyPop   Size = 33

	// Over a target in the world: the harm of a blow, and a strong one.
	Harm    Size = 36
	HarmBig Size = 44
)

// TitleSpacing is the room between the letters of a menu's title, such
// as the game menu's MENU, in design units (issue #88). Other display
// text keeps the face's own spacing.
const TitleSpacing = 4

// Shape, depth and space.
const (
	Radius      = 6 // every panel, slot, button and field
	BorderWidth = 1
	SelectWidth = 2 // the border of what is selected or focused
	Grid        = 4 // every padding and margin is a multiple of this
	ShadowReach = 8

	OutlineWidth = 3 // round text drawn over the world
	ShadowDrop   = 2 // how far below that text its shadow falls

	ButtonHeight = 48
	FieldHeight  = 48
	SlotSize     = 64
	MinTarget    = 44 // nothing a player presses is smaller
)

// Time.
const (
	TooltipDelay = 0.175 // seconds a pointer rests before a tooltip shows
)

// The UI scales the kit draws at. 3 keeps the UI on a 4K screen as large
// as on a 1080p one. See "Window and scale" in docs/ui.md.
const (
	MinScale = 1.0
	MaxScale = 3.0
)

// The window sizes the scale is worked out from, in pixels: the reference
// the design is drawn at, and the smallest window.
const (
	RefWidth, RefHeight = 1280, 720
	MinWidth, MinHeight = 1024, 600
)

// AutoScale gives the UI scale for a window of w by h pixels, with an
// offset the player chose (0 for Auto, -0.5 Small, +0.5 Large, +1 Extra
// large). It is the window over the reference size, snapped down to
// quarters so that edges land on whole pixels, never below 1 and never
// so large that the smallest layout would not fit.
func AutoScale(w, h int, offset float32) float32 {
	quarter := func(v float64) float32 { return float32(math.Floor(v*4) / 4) }
	fit := quarter(math.Min(float64(w)/RefWidth, float64(h)/RefHeight))
	most := min(MaxScale, quarter(math.Min(float64(w)/MinWidth, float64(h)/MinHeight)))
	s := fit + offset
	if !(s <= most) { // also when s is not a number
		s = most
	}
	return ClampScale(s)
}

// DisabledAlpha is how opaque a disabled part is.
const DisabledAlpha = 0.45

// ClampScale gives a scale the kit can draw at.
func ClampScale(s float32) float32 {
	if !(s >= MinScale) { // also when s is not a number
		return MinScale
	}
	if s > MaxScale {
		return MaxScale
	}
	return s
}

// faded gives a colour at a share of its opacity.
func faded(c color.RGBA, share float32) color.RGBA {
	c.A = uint8(float32(c.A) * share)
	return c
}

// lit gives a colour made brighter, for a part the pointer is over.
func lit(c color.RGBA, by float32) color.RGBA {
	up := func(v uint8) uint8 {
		f := float32(v) + (255-float32(v))*by
		if f > 255 {
			f = 255
		}
		return uint8(f)
	}
	return color.RGBA{up(c.R), up(c.G), up(c.B), c.A}
}
