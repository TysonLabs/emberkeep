package atlas

import "math"

// The tiles of the Whispering Amberwood (#576, docs/amberwood.md): golden
// yellow, honey and deep russet leaves, moss, dark bark and pale gold light.
// None may be taken for the oranges kept for danger (#FF8A24, #FF5A1F):
// every bright pixel leans to yellow, and the russet is dark.

var (
	amberGold   = rgb{0.950, 0.705, 0.290}
	amberHoney  = rgb{0.800, 0.590, 0.265}
	amberRusset = rgb{0.470, 0.250, 0.185}
	amberGreen  = rgb{0.345, 0.420, 0.190}
	amberLight  = rgb{1.000, 0.930, 0.620}
	oldStone    = rgb{0.455, 0.470, 0.430}
)

func amberEarth(px, py int) rgb {
	return rgb{0.300, 0.240, 0.190}.scale(0.82 + 0.26*noise(float64(px)/5, float64(py)/5, 190) + 0.10*hash(px, py, 191))
}

// amberLitter is fallen leaves, each a few pixels wide, over dark earth. The
// gold ones are dull here: a telegraph on this ground is brighter.
func amberLitter(px, py int) rgb {
	bx, by := (px+2*(py/3%2))/4, py/3
	n := hash(bx, by, 192)
	c := amberHoney.scale(0.68)
	switch {
	case n < 0.20:
		c = amberEarth(px, py)
	case n < 0.44:
		c = amberRusset.scale(0.92)
	case n > 0.86:
		c = amberGold.scale(0.70)
	}
	return c.scale(0.80 + 0.24*hash(px/2, py/2, 193))
}

// leafPile is the leaves alone, a little brighter than those on the ground.
func leafPile(px, py int) rgb {
	c := amberHoney
	if hash(px/4, py/4, 220) > 0.6 {
		c = amberRusset
	}
	return c.scale(0.80 + 0.24*hash(px/2, py/2, 221))
}

func amberMoss(px, py int) rgb {
	c := amberGreen.scale(0.72 + 0.44*noise(float64(px)/4, float64(py)/4, 194) + 0.10*hash(px, py, 195))
	if n := hash(px/3, py/3, 196); n > 0.93 {
		c = amberHoney.scale(0.85)
	}
	return c
}

// amberBark is dark, warm bark in long ridges.
func amberBark(px, py int) rgb {
	c := rgb{0.330, 0.255, 0.205}.scale(0.62 + 0.70*noise(float64(px)/2, float64(py)/12, 197))
	if noise(float64(px)/5, float64(py)/5, 198) > 0.80 { // a little moss
		return mixed(c, amberGreen, 0.6)
	}
	return c
}

func amberBarkTop(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	if d > 13.5 {
		return amberBark(px, py)
	}
	return rgb{0.60, 0.50, 0.33}.scale(0.8 + 0.2*math.Sin(d*1.4))
}

func amberLeaves(c rgb, salt int) func(px, py int) rgb {
	return func(px, py int) rgb {
		out := c.scale(0.76 + 0.32*noise(float64(px)/4, float64(py)/4, salt) + 0.14*hash(px/2, py/2, salt+1))
		if hash(px/2, py/2, salt+2) > 0.88 { // gaps between the leaves
			out = out.scale(0.66)
		}
		return out
	}
}

// shrineStone is old grey stone with moss in its hollows.
func shrineStone(px, py int) rgb {
	c := oldStone.scale(0.78 + 0.24*noise(float64(px)/5, float64(py)/5, 210) + 0.10*hash(px, py, 211))
	return mixed(c, amberGreen, 0.85*min(max(4*(noise(float64(px)/7, float64(py)/7, 212)-0.52), 0), 1))
}

// shrineRune is the same stone, carved with a small lantern that glows.
func shrineRune(px, py int) rgb {
	x, y := math.Abs(float64(px)-15.5), float64(py)
	ring := math.Abs(math.Hypot(x, y-17)-7) < 1.2
	if ring || x < 1 && y >= 4 && y < 11 || math.Hypot(x, y-17) < 2.6 || x < 5 && y >= 26 && y < 28 {
		return amberLight
	}
	return shrineStone(px, py)
}

// bridgeStone is worn blocks laid in courses.
func bridgeStone(px, py int) rgb {
	row := py / 8
	x := px + 8*(row%2)
	c := rgb{0.520, 0.505, 0.455}.scale(0.78 + 0.22*hash(x/16%2, row, 213) + 0.10*hash(px/2, py/2, 214))
	if py%8 == 7 || x%16 == 15 {
		return c.scale(0.58)
	}
	return mixed(c, amberGreen, 0.7*min(max(4*(noise(float64(px)/6, float64(py)/6, 215)-0.62), 0), 1))
}

// lanternCap is a honey brown cap with pale spots.
func lanternCap(px, py int) rgb {
	if hash(px/5, py/5, 216) > 0.84 {
		return rgb{0.92, 0.86, 0.66}
	}
	return rgb{0.580, 0.450, 0.215}.scale(0.84 + 0.26*noise(float64(px)/6, float64(py)/6, 217))
}

// lanternGill is lit gills that run from the middle outward.
func lanternGill(px, py int) rgb {
	a := math.Atan2(float64(py)-15.5, float64(px)-15.5)
	return mixed(amberLight, rgb{0.95, 0.80, 0.42}, 0.5+0.5*math.Sin(a*14))
}

func lanternShrooms(px, py int) rgb {
	return mixed(rgb{0.98, 0.90, 0.58}, rgb{0.80, 0.74, 0.58}, float64(py)/TileSize).scale(0.92 + 0.10*hash(px/4, py/4, 218))
}

func amberFern(px, py int) rgb {
	return mixed(rgb{0.600, 0.520, 0.210}, amberGreen, float64(py)/TileSize).scale(0.82 + 0.26*hash(px/4, py/6, 219))
}
