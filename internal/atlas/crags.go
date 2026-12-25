package atlas

import "math"

// The tiles of the Goblin Crags (#575, docs/crags.md): terracotta in muted
// brick, dark slate, junk iron and cyan crystal. The terracotta is dull and
// leans to red-brown, and the campfires burn pale gold: neither may be taken
// for the oranges kept for danger (#FF8A24, #FF5A1F).

var (
	terracottaMid = rgb{0.560, 0.345, 0.275}
	crystalBright = rgb{0.420, 0.960, 1.000}
	crystalDeep   = rgb{0.090, 0.600, 0.720}
	quarryBlue    = rgb{0.205, 0.235, 0.285}
)

// strata is one bed of a cliff: thin layers that run level, with cracks.
func strata(c rgb, salt int) func(px, py int) rgb {
	return func(px, py int) rgb {
		layer := (float64(py) + 2.4*noise(float64(px)/10, 0.5, salt)) / 6.4
		out := c.scale(0.86 + 0.20*hash(int(layer), 1, salt+1) + 0.14*noise(float64(px)/6, float64(py)/3, salt+2))
		if layer-math.Floor(layer) < 0.16 {
			out = out.scale(0.78)
		}
		if hash(px/2, py/5, salt+3) > 0.965 {
			out = out.scale(0.70)
		}
		return out
	}
}

// cragEarth is trodden dust with small stones in it.
func cragEarth(px, py int) rgb {
	c := rgb{0.545, 0.395, 0.315}.scale(0.86 + 0.18*noise(float64(px)/7, float64(py)/7, 140) + 0.08*hash(px, py, 141))
	if hash(px/3, py/3, 142) > 0.95 {
		c = mixed(c, rgb{0.42, 0.42, 0.45}, 0.7)
	}
	return c
}

// cragScree is broken slate.
func cragScree(px, py int) rgb {
	n := hash((px+py/4)/4, py/3, 143)
	return mixed(rgb{0.24, 0.27, 0.32}, rgb{0.36, 0.38, 0.42}, n).scale(0.88 + 0.16*noise(float64(px)/5, float64(py)/5, 144))
}

func quarrySlate(px, py int) rgb     { return strata(quarryBlue, 145)(px, py) }
func quarrySlateDark(px, py int) rgb { return strata(quarryBlue.scale(0.68), 150)(px, py) }

// crystalVein is dark slate with a seam of crystal through it.
func crystalVein(px, py int) rgb {
	// The seam leaves each side of the tile where it comes in on the other.
	x := 2 * math.Pi * float64(px) / TileSize
	mid := 15 + 5*math.Sin(x) + 2.5*math.Sin(3*x+1)
	if d := math.Abs(float64(py) - mid); d < 3.4 {
		return mixed(crystalBright, crystalDeep, d/3.4)
	} else if d < 5 {
		return mixed(crystalDeep, quarryBlue, 0.55)
	}
	return quarrySlateDark(px, py)
}

// crystal is a face of clear crystal: broad facets, brighter along an edge.
func crystal(px, py int) rgb {
	f := (px + py/2) / 8
	c := mixed(crystalDeep, crystalBright, 0.35+0.5*hash(f%4, 0, 155))
	if (px+py/2)%16 == 0 {
		c = mixed(c, rgb{0.85, 1, 1}, 0.45) // the edge of a facet
	}
	return c.scale(0.92 + 0.10*noise(float64(px)/9, float64(py)/9, 156))
}

// scrapMetal is bits of old iron in a heap: dull plates, each its own.
func scrapMetal(px, py int) rgb {
	bx, by := (px+3*(py/7%2))/8, py/7
	n := hash(bx, by, 157)
	c := rgb{0.38, 0.39, 0.40}
	switch {
	case n > 0.72:
		c = rgb{0.40, 0.27, 0.22} // rust, a dull brown
	case n > 0.52:
		c = rgb{0.50, 0.46, 0.33} // old brass
	case n < 0.2:
		c = rgb{0.25, 0.27, 0.30}
	}
	if py%7 == 0 || (px+3*(py/7%2))%8 == 0 {
		c = c.scale(0.55)
	}
	return c.scale(0.84 + 0.26*hash(px/2, py/2, 158))
}

// scrapPlate is one big iron plate with rivets along its rim.
func scrapPlate(px, py int) rgb {
	c := mixed(rgb{0.36, 0.38, 0.40}, rgb{0.39, 0.28, 0.23}, noise(float64(px)/9, float64(py)/9, 159)*0.8).scale(0.88 + 0.16*hash(px/3, py/2, 160))
	ex, ey := min(px, TileSize-1-px), min(py, TileSize-1-py)
	if min(ex, ey) == 0 {
		return c.scale(0.55)
	}
	if ex >= 3 && ex <= 4 && py%8 >= 3 && py%8 <= 4 || ey >= 3 && ey <= 4 && px%8 >= 3 && px%8 <= 4 {
		return rgb{0.60, 0.60, 0.58}
	}
	return c
}

// tentHide is rough hide sewn from patches.
func tentHide(c rgb, salt int) func(px, py int) rgb {
	return func(px, py int) rgb {
		out := c.scale(0.84 + 0.18*hash(px/16, py/16, salt) + 0.12*noise(float64(px)/4, float64(py)/4, salt+1))
		if px == 20 && py%6 < 3 {
			return mixed(out, rgb{0.76, 0.71, 0.58}, 0.55) // one sewn seam
		}
		return out
	}
}

// goblinEmbers is a bed of ash with pale gold embers in it.
func goblinEmbers(px, py int) rgb {
	n := noise(float64(px)/3, float64(py)/3, 165)
	if n > 0.52 {
		return mixed(rgb{0.86, 0.81, 0.47}, rgb{1.0, 0.95, 0.70}, min((n-0.52)*4, 1))
	}
	return rgb{0.20, 0.18, 0.18}.scale(0.8 + 0.5*hash(px/2, py/2, 166))
}

func cragScrub(px, py int) rgb {
	return mixed(rgb{0.62, 0.60, 0.38}, rgb{0.42, 0.42, 0.29}, float64(py)/TileSize).scale(0.85 + 0.25*hash(px/4, py/8, 167))
}

// stakeTip is fresh cut wood.
func stakeTip(px, py int) rgb {
	return rgb{0.66, 0.53, 0.38}.scale(0.82 + 0.24*hash(px/3, 0, 168) + 0.06*hash(px, py, 169))
}

// crystalShards is a shard's side, pale at its point.
func crystalShards(px, py int) rgb {
	return mixed(rgb{0.80, 1, 1}, crystalDeep, float64(py)/TileSize).scale(0.92 + 0.1*hash(px/4, 0, 185))
}
