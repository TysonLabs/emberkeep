package atlas

import "math"

// The tiles of the Bubbling Bog (#567, docs/bog.md). Its palette is the
// epic's: peat #2C221C and #2A2118, swamp-slate #343D3B, olive vines
// #5A6E36 and #455729, and toxic lime #9BFF2E and #6AE01A for the pools.
// Nothing in it is near the oranges kept for danger, the lanterns' pale
// gold included.

var (
	peatBrown   = rgb{0.200, 0.153, 0.122}
	slateGreen  = rgb{0.235, 0.275, 0.265}
	oliveLight  = rgb{0.353, 0.431, 0.212}
	oliveDark   = rgb{0.271, 0.341, 0.161}
	limeBright  = rgb{0.608, 1.000, 0.180}
	limeDeep    = rgb{0.416, 0.878, 0.102}
	cypressBark = rgb{0.285, 0.250, 0.215}
)

func mixed(a, b rgb, t float64) rgb {
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func peat(px, py int) rgb {
	c := peatBrown.scale(0.82 + 0.42*noise(float64(px)/5, float64(py)/5, 90) + 0.12*hash(px, py, 91))
	if hash(px/2, py/2, 92) > 0.95 { // roots and bits of wood
		c = c.scale(1.45)
	}
	return c
}

func peatMoss(px, py int) rgb {
	// Tufts of two pixels, thick and thin, with the peat between them.
	n := hash(px/2, py/2, 94)
	if n < 0.13 {
		return mixed(peat(px, py), oliveDark, 0.35)
	}
	return mixed(oliveDark, oliveLight, n*0.8).scale(0.66 + 0.16*noise(float64(px)/6, float64(py)/6, 93) + 0.10*hash(px, py, 95))
}

func peatMossSide(px, py int) rgb {
	if py < 5+int(hash(px/2, 0, 96)*8) {
		return peatMoss(px, py).scale(0.92)
	}
	return peat(px, py)
}

// swampSlate splits in flat layers, with a damp dark line between them.
func swampSlate(px, py int) rgb {
	layer := (float64(py) + 2*noise(float64(px)/9, 0.5, 97)) / 5
	c := slateGreen.scale(0.80 + 0.30*hash(int(layer), 0, 98) + 0.18*noise(float64(px)/7, float64(py)/3, 99))
	if layer-math.Floor(layer) < 0.2 {
		c = c.scale(0.62)
	}
	if hash(px/3, py/3, 100) > 0.93 {
		c = mixed(c, oliveLight, 0.5)
	}
	return c
}

// bogPool is slime from above: slow swirls of the two limes, and here and
// there the ring of a bubble that has burst.
func bogPool(px, py int) rgb {
	wrap := func(v int) float64 { return 2 * math.Pi * float64(v) / TileSize }
	n := 0.5 + 0.25*math.Sin(wrap(px)+1.7*math.Sin(wrap(py))) + 0.25*math.Sin(wrap(py)*2+1.3*math.Sin(wrap(px)))
	c := mixed(limeDeep.scale(0.70), limeBright, n)
	for _, b := range [][3]float64{{9, 10, 3.0}, {23, 23, 1.8}} {
		if d := math.Hypot(float64(px)-b[0], float64(py)-b[1]); math.Abs(d-b[2]) < 0.6 {
			c = mixed(c, rgb{0.93, 1, 0.72}, 0.4)
		}
	}
	return c
}

func cypressLog(px, py int) rgb {
	c := cypressBark.scale(0.66 + 0.62*noise(float64(px)/2, float64(py)/11, 101))
	if noise(float64(px)/5, float64(py)/6, 102) > 0.72 { // moss in the bark
		c = mixed(c, oliveDark, 0.7)
	}
	return c
}

func cypressTop(px, py int) rgb {
	d := math.Hypot(float64(px)-15.5, float64(py)-15.5)
	return cypressBark.scale(1.25 + 0.2*math.Sin(d*1.5))
}

func cypressLeaves(px, py int) rgb {
	c := mixed(oliveDark, oliveLight, noise(float64(px)/4, float64(py)/4, 103)).scale(0.72 + 0.45*hash(px/2, py/2, 104))
	if hash(px/2, py/2, 105) > 0.84 {
		c = c.scale(0.5)
	}
	return c
}

func hangingVine(px, py int) rgb {
	return mixed(oliveDark, oliveLight, hash(px/3, py/3, 106)).scale(0.95 + 0.4*noise(float64(px)/2, float64(py)/4, 106))
}

// bogPlanks are boards gone grey with weather: the paler they are against
// the peat, the better the way shows.
func bogPlanks(px, py int) rgb {
	board := py / 8
	c := rgb{0.545, 0.485, 0.395}.scale(0.78 + 0.24*hash(board, 0, 111) + 0.22*noise(float64(px)/9, float64(py)/1.5, 112))
	if py%8 == 7 {
		return c.scale(0.42)
	}
	if noise(float64(px)/4, float64(py)/3, 113) > 0.80 {
		c = mixed(c, oliveLight, 0.45)
	}
	if (px == 3 || px == 28) && py%8 == 3 { // nails
		c = c.scale(0.5)
	}
	return c
}

// bogLantern is a lantern's side with pale gold glass, well away from the
// orange of a danger telegraph.
func bogLantern(px, py int) rgb {
	if py < 10 || py > 29 || px < 10 || px > 21 || px == 15 || px == 16 {
		return lantern(px, py)
	}
	mid := 1 - math.Hypot(float64(px)-15.5, float64(py)-19.5)/10
	return mixed(rgb{1, 0.84, 0.52}, rgb{1, 0.97, 0.82}, min(max(mid, 0), 1))
}

func glowCap(base rgb, seed int) func(px, py int) rgb {
	return func(px, py int) rgb {
		c := base.scale(0.80 + 0.30*noise(float64(px)/6, float64(py)/6, seed))
		if hash(px/4, py/4, seed+1) > 0.86 { // pale spots
			c = mixed(c, rgb{0.95, 1, 0.9}, 0.65)
		}
		return c
	}
}

func glowStem(px, py int) rgb {
	return rgb{0.66, 0.70, 0.55}.scale(0.72 + 0.35*noise(float64(px)/2, float64(py)/9, 114))
}

func glowShrooms(px, py int) rgb {
	return rgb{0.36, 0.92, 0.74}.scale(0.85 + 0.2*noise(float64(px)/4, float64(py)/4, 115))
}

func lilyPad(px, py int) rgb {
	a := math.Atan2(float64(py)-15.5, float64(px)-15.5)
	c := rgb{0.25, 0.47, 0.17}.scale(0.85 + 0.2*hash(px/2, py/2, 116))
	if math.Abs(math.Sin(a*4)) < 0.16 { // veins
		c = c.scale(1.3)
	}
	return c
}
