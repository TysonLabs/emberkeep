package main

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// What the Map (worldmap.go) looks at: its middle, how near it is, and how
// the wheel, the buttons, the keys and a drag move it. Nothing here draws or
// needs a window. Every movement is worked out from the time that passed, so
// it is the same at any frame rate.

const (
	mapWorldSide = float64(world.WorldSizeX) // the land is square
	// mapNearest is how many blocks the short side of the Map shows at its
	// nearest: one hexagon, 153 blocks across, with a little round it.
	mapNearest = 190.0
	// mapRegion is how many blocks it shows when it opens: the keeper's part
	// of the land.
	mapRegion = 620.0

	mapNotch    = 1.25 // a notch of the wheel, or a press of a key
	mapPress    = 1.6  // a press of a button
	mapEase     = 14.0 // how fast a zoom comes to its end, a second
	mapSlide    = 0.18 // how long a let go drag slides on, in seconds
	mapSlowest  = 8.0  // a slide this slow stops, in design units a second
	mapKeyPace  = 520  // the keys' pace, in design units a second
	mapDragFrom = 4    // a press that moves less is a click
)

// mapLevel is how much the Map tells: the nearer, the more.
type mapLevel int

const (
	mapWorld mapLevel = iota // all of the land: its zones, and people
	mapPart                  // the keeper's part of it: hexagons and plots
	mapLocal                 // a hexagon or two: every word
)

// mapView is the state of the Map open.
type mapView struct {
	set  bool    // it has been placed
	w, h float64 // the picture's size, in design units
	x, z float64 // the block in the middle
	per  float64 // design units a block
	to   float64 // the per it is coming to

	// While it zooms, the block (atX, atZ) stays under the point (offX, offZ)
	// of the picture, from its middle.
	atX, atZ, offX, offZ float64
	// home says it glides to (toX, toZ) (Center on Me).
	home     bool
	toX, toZ float64

	vx, vz float64 // the slide, in design units a second

	// free says the button was up since the Map opened, or since it lost the
	// pointer: a press that began elsewhere drags nothing.
	free   bool
	button bool // this press began outside the picture, after the pointer was free
	// keyed says the same of the keys: one who walks as they press M still
	// has the Map open on them.
	keyed        bool
	down, moved  bool // the button is down on the picture, and it is a drag
	px, py       float64
	fromX, fromY float64
}

// size takes the picture's size, and the keeper's place, where the Map opens.
func (v *mapView) size(w, h float64, x, z float64) {
	if v.set && w == v.w && h == v.h {
		return
	}
	was := min(v.w, v.h)
	v.w, v.h = w, h
	if !v.set {
		v.set, v.x, v.z, v.per = true, x, z, min(w, h)/mapRegion
		v.to = v.per
	} else {
		v.per, v.to = v.per*min(w, h)/was, v.to*min(w, h)/was
	}
	v.per, v.to = v.near(v.per), v.near(v.to)
	v.clamp()
}

// near keeps a zoom between the whole land and one hexagon.
func (v *mapView) near(per float64) float64 {
	short := min(v.w, v.h)
	return max(short/mapWorldSide, min(short/mapNearest, per))
}

// clamp keeps the land in the picture. It reports which way it had to.
func (v *mapView) clamp() (x, z bool) {
	in := func(at, side float64) (float64, bool) {
		half := side / 2 / v.per
		if half >= mapWorldSide/2 {
			return mapWorldSide / 2, true
		}
		to := max(half, min(mapWorldSide-half, at))
		return to, to != at
	}
	v.x, x = in(v.x, v.w)
	v.z, z = in(v.z, v.h)
	return x, z
}

// level says how much the Map tells at its zoom.
func (v *mapView) level() mapLevel {
	switch blocks := min(v.w, v.h) / v.per; {
	case blocks > 1000:
		return mapWorld
	case blocks > 380:
		return mapPart
	}
	return mapLocal
}

// zoom brings the Map nearer by a factor, about a point of the picture from
// its middle. still has it there at once.
func (v *mapView) zoom(by, offX, offZ float64, still bool) {
	to := v.near(v.to * by)
	if to == v.to {
		return
	}
	v.to, v.home, v.vx, v.vz = to, false, 0, 0
	v.atX, v.atZ, v.offX, v.offZ = v.x+offX/v.per, v.z+offZ/v.per, offX, offZ
	if still {
		v.per = to
		v.anchor()
	}
}

// anchor puts the block the zoom is about under its point again.
func (v *mapView) anchor() {
	v.x, v.z = v.atX-v.offX/v.per, v.atZ-v.offZ/v.per
	v.clamp()
}

// look puts a place in the middle: at once, or by a short glide. From the
// whole land it also comes nearer, or nothing would move.
func (v *mapView) look(x, z float64, still bool) {
	v.vx, v.vz = 0, 0
	if v.level() == mapWorld {
		v.to = v.near(min(v.w, v.h) / mapRegion)
	}
	v.home, v.toX, v.toZ = true, x, z
	if still {
		v.x, v.z, v.per, v.home = x, z, v.to, false
		v.clamp()
	}
}

// keys moves the Map by the keys held, -1 to 1 each way.
func (v *mapView) keys(dx, dz, dt float64) {
	if dx == 0 && dz == 0 {
		v.keyed = true
		return
	}
	if !v.keyed {
		return
	}
	v.stay()
	v.x += dx * mapKeyPace * dt / v.per
	v.z += dz * mapKeyPace * dt / v.per
	v.clamp()
}

// stay ends what moves by itself.
func (v *mapView) stay() {
	v.home, v.vx, v.vz, v.to = false, 0, 0, v.per
}

// pointer takes where the pointer is, from the picture's middle, and its
// button. on says it is on the picture and on no part over it. click says the
// button was let go where it went down: something was chosen, not dragged.
func (v *mapView) pointer(px, py float64, down, on bool, dt float64, still bool) (click bool) {
	switch {
	case down && v.free && !on:
		v.button = true
	case down && v.free && on:
		v.stay()
		v.down, v.fromX, v.fromY = true, px, py
	case v.down:
		if !v.moved && math.Hypot(px-v.fromX, py-v.fromY) >= mapDragFrom {
			v.moved, v.px, v.py = true, v.fromX, v.fromY
		}
		if !v.moved {
			break
		}
		dx, dy := px-v.px, py-v.py
		v.x, v.z = v.x-dx/v.per, v.z-dy/v.per
		v.atX, v.atZ = v.atX-dx/v.per, v.atZ-dy/v.per // a zoom still on goes with it
		v.clamp()
		// The release may come only partway through a frame.
		if down && dt > 0 {
			// The pace of the last moment, not of the last frame alone.
			k := 1 - math.Exp(-dt/0.05)
			v.vx += (-dx/dt - v.vx) * k
			v.vz += (-dy/dt - v.vz) * k
		}
	}
	if !down {
		click = on && v.down && !v.moved
		if v.down && (still || !v.moved || math.Hypot(v.vx, v.vz) < mapSlowest) {
			v.vx, v.vz = 0, 0
		}
		v.free, v.down, v.moved, v.button = true, false, false, false
	} else {
		v.free = false
	}
	v.px, v.py = px, py
	return click
}

// controls says whether a button may use this release or key.
func (v *mapView) controls() bool { return v.free || v.button }

// drop lets go of a drag without a slide or a click: the window lost the
// pointer, or something else took it. The button must come up before it
// drags again.
func (v *mapView) drop() {
	v.free, v.down, v.moved, v.button, v.vx, v.vz = false, false, false, false, 0, 0
}

// pass is the time of a frame: zooms, glides and slides go on.
func (v *mapView) pass(dt float64, still bool) {
	if dt <= 0 {
		return
	}
	left := math.Exp(-mapEase * dt)
	if v.per != v.to {
		v.per = v.to * math.Pow(v.per/v.to, left)
		if still || math.Abs(v.per/v.to-1) < 0.001 {
			v.per = v.to
		}
		if !v.home {
			v.anchor()
		}
	}
	if v.home {
		v.x, v.z = v.toX+(v.x-v.toX)*left, v.toZ+(v.z-v.toZ)*left
		if still || v.per == v.to && math.Hypot(v.x-v.toX, v.z-v.toZ)*v.per < 0.5 {
			v.x, v.z, v.home = v.toX, v.toZ, false
		}
		v.clamp()
	}
	if v.down || v.vx == 0 && v.vz == 0 {
		return
	}
	left = math.Exp(-dt / mapSlide)
	if still {
		v.vx, v.vz = 0, 0
		return
	}
	v.x += v.vx * mapSlide * (1 - left) / v.per
	v.z += v.vz * mapSlide * (1 - left) / v.per
	v.vx, v.vz = v.vx*left, v.vz*left
	if x, z := v.clamp(); x || z {
		if x {
			v.vx = 0
		}
		if z {
			v.vz = 0
		}
	}
	if math.Hypot(v.vx, v.vz) < mapSlowest {
		v.vx, v.vz = 0, 0
	}
}

// at gives where a place is in the picture, from its middle.
func (v *mapView) at(x, z float64) (px, py float64) { return (x - v.x) * v.per, (z - v.z) * v.per }

// block gives the place under a point of the picture, from its middle.
func (v *mapView) block(px, py float64) (x, z float64) { return v.x + px/v.per, v.z + py/v.per }
