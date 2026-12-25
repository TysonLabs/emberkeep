package atlas

import "math"

// The tiles of Dragon's Mountain Keep (#578, docs/mountain.md): dark basalt,
// slate brick, the paler stone its dragons are carved of, and amber-gold
// embers. The embers are yellower and dimmer than the oranges kept for
// danger (#FF8A24, #FF5A1F), so none may be taken for a mark on the ground.

var (
	basaltMid  = rgb{0.205, 0.195, 0.230}
	mountSlate = rgb{0.335, 0.335, 0.390}
	scalePale  = rgb{0.520, 0.545, 0.560}
	emberGold  = rgb{0.880, 0.690, 0.270}
	emberPale  = rgb{0.960, 0.860, 0.520}
	emberDark  = rgb{0.420, 0.320, 0.150}
)

// basaltTile is a face of columnar basalt: upright ribs with fine cracks.
func basaltTile(c rgb, salt int) func(px, py int) rgb {
	return func(px, py int) rgb {
		rib := px / 8
		out := c.scale(0.86 + 0.20*hash(rib, 0, salt) + 0.12*noise(float64(px)/5, float64(py)/9, salt+1))
		switch px % 8 {
		case 0:
			out = out.scale(0.66)
		case 1:
			out = out.scale(1.16)
		}
		if (py+int(32*hash(rib, 1, salt+2)))%TileSize == 0 {
			out = out.scale(0.72)
		}
		return out
	}
}

// ashEarth is grey ash with cinders in it.
func ashEarth(px, py int) rgb {
	c := rgb{0.385, 0.365, 0.375}.scale(0.86 + 0.18*noise(float64(px)/8, float64(py)/8, 196) + 0.08*hash(px, py, 197))
	if hash(px/2, py/2, 198) > 0.95 {
		c = c.scale(0.62)
	}
	return c
}

// slateBrick is brick in courses of 8 with mortar between, worn or not.
func slateBrick(px, py int, worn float64) rgb {
	row := py / 8
	x := px + 8*(row%2)
	c := mountSlate.scale(0.84 + 0.24*hash(x/16%2, row, 199) + 0.10*noise(float64(px)/4, float64(py)/4, 200))
	if py%8 == 0 || x%16 == 0 {
		return c.scale(0.60)
	}
	if py%8 == 1 {
		c = c.scale(1.10)
	}
	if n := noise(float64(px)/5, float64(py)/5, 201); n < worn {
		c = mixed(c, rgb{0.27, 0.27, 0.27}, 0.75)
	}
	return c
}

func mountainBrick(px, py int) rgb     { return slateBrick(px, py, 0) }
func mountainBrickWorn(px, py int) rgb { return slateBrick(px, py, 0.48) }

// courtPaving is broad slabs, two to a side.
func courtPaving(px, py int) rgb {
	c := rgb{0.430, 0.430, 0.475}.scale(0.90 + 0.14*hash(px/16, py/16, 202) + 0.10*noise(float64(px)/6, float64(py)/6, 203))
	if px%16 == 0 || py%16 == 0 {
		return c.scale(0.66)
	}
	if px%16 == 1 || py%16 == 1 {
		return c.scale(1.08)
	}
	return c
}

// dragonScale is rows of rounded scales, each over the next.
func dragonScale(px, py int) rgb {
	row := py / 8
	x := float64((px+4*(row%2))%8) - 3.5
	y := float64(py%8) + 0.5
	d := math.Hypot(x, y*0.72)
	c := scalePale.scale(0.92 + 0.14*hash((px+4*(row%2))/8%4, row, 204))
	switch {
	case d > 5.2:
		return c.scale(0.58)
	case d > 4.1:
		return c.scale(1.16)
	}
	return c.scale(0.86 + 0.06*y/2)
}

// dragonHorn is pale carved horn with rings.
func dragonHorn(px, py int) rgb {
	c := rgb{0.780, 0.745, 0.655}.scale(0.90 + 0.12*noise(float64(px)/3, float64(py)/10, 205))
	if py%8 == 0 {
		c = c.scale(0.82)
	}
	return c
}

// dragonEye is an amber eye with an upright pupil.
func dragonEye(px, py int) rgb {
	x, y := math.Abs(float64(px)-15.5), math.Abs(float64(py)-15.5)
	if x < 3.6*(1-y/15) {
		return rgb{0.10, 0.08, 0.06}
	}
	return mixed(emberPale, emberGold, min(math.Hypot(x, y)/15, 1))
}

// emberVent is a bed of amber embers under grey crust.
func emberVent(px, py int) rgb {
	n := noise(float64(px)/5, float64(py)/5, 206)
	if n < 0.36 {
		return mixed(rgb{0.24, 0.21, 0.20}, emberDark, n/0.36)
	}
	return mixed(emberGold, emberPale, min((n-0.36)*2.2, 1)).scale(0.90 + 0.10*hash(px/2, py/2, 207))
}

// emberCrack is basalt with one amber seam, which meets itself on every side
// of the tile.
func emberCrack(px, py int) rgb {
	x := 2 * math.Pi * float64(px) / TileSize
	d := math.Abs(float64(py) - (15.5 + 4.5*math.Sin(x) + 2*math.Sin(3*x+2)))
	y := 2 * math.Pi * float64(py) / TileSize
	d = min(d, math.Abs(float64(px)-(15.5+4*math.Sin(y+1)+2*math.Sin(2*y))))
	switch {
	case d < 1.6:
		return mixed(emberPale, emberGold, d/1.6)
	case d < 3.4:
		return emberDark
	}
	return basaltTile(basaltMid, 190)(px, py)
}

// fireBowl is the dark iron side of a bowl, with amber at its rim.
func fireBowl(px, py int) rgb {
	if py < 5 {
		return emberVent(px, py)
	}
	c := rgb{0.235, 0.225, 0.245}.scale(0.88 + 0.16*hash(px/3, py/3, 208))
	if py < 9 || py > 28 {
		c = c.scale(1.30)
	}
	return c
}

// summitDoor is dark iron in tall panels, with studs.
func summitDoor(px, py int) rgb {
	c := rgb{0.240, 0.245, 0.300}.scale(0.90 + 0.12*noise(float64(px)/4, float64(py)/8, 209))
	switch px % 16 {
	case 0:
		return c.scale(0.58)
	case 1, 15:
		return c.scale(1.30)
	}
	if x, y := px%16-8, py%16-8; x*x+y*y <= 5 {
		return rgb{0.520, 0.480, 0.360}.scale(0.90 + 0.10*hash(px, py, 210))
	}
	return c
}

func ashTuft(px, py int) rgb {
	return mixed(rgb{0.56, 0.52, 0.45}, rgb{0.33, 0.30, 0.29}, float64(py)/TileSize).scale(0.85 + 0.25*hash(px/4, py/8, 211))
}
