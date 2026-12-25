package atlas

import "math"

// The tiles of the Mossy Meadowlands (#570, docs/meadow.md): emerald clover,
// wildflowers in soft colours and pastel glass. The golds are pale, well
// away from the oranges kept for danger.

var (
	emeraldLight = rgb{0.20, 0.60, 0.29}
	emeraldDark  = rgb{0.09, 0.37, 0.18}
)

// clover is a mat of round leaves of 4 pixels, some paler than others.
func clover(px, py int) rgb {
	cx, cy := px/4, py/4
	d := math.Hypot(float64(px%4)-1.5, float64(py%4)-1.5)
	c := mixed(emeraldDark, emeraldLight, 0.25+0.75*hash(cx, cy, 120)).scale(0.84 + 0.2*noise(float64(px)/7, float64(py)/7, 121))
	if d > 1.9 {
		c = c.scale(0.74) // the shade between the leaves
	}
	if hash(cx, cy, 122) > 0.965 && d < 1 {
		return rgb{0.90, 0.95, 0.88} // a small white bloom
	}
	return c
}

func cloverSide(px, py int) rgb {
	if py < 10+int(hash(px/3, 0, 123)*9) {
		return clover(px, py).scale(0.93)
	}
	return dirt(px, py)
}

func meadowGrass(px, py int) rgb {
	return mixed(rgb{0.52, 0.74, 0.32}, emeraldLight, float64(py)/TileSize).scale(0.85 + 0.25*hash(px/4, py/8, 124))
}

// wildflower is a flower's side: petals down to a row, and the stem below.
func wildflower(petal rgb, last int) func(px, py int) rgb {
	return func(px, py int) rgb {
		if py < last {
			return petal.scale(0.90 + 0.14*hash(px/4, py/4, 125))
		}
		return mixed(emeraldLight, emeraldDark, float64(py)/TileSize*0.6)
	}
}

func reeds(px, py int) rgb {
	if py < 11 { // the brown heads
		return rgb{0.44, 0.31, 0.21}.scale(0.9 + 0.2*hash(px/2, py/2, 126))
	}
	return rgb{0.42, 0.60, 0.30}.scale(0.80 + 0.3*hash(px/4, 0, 127))
}

// paleGlass is a pane in a lead frame, brighter to one corner.
func paleGlass(c rgb) func(px, py int) rgb {
	return func(px, py int) rgb {
		if px%16 == 0 || py%16 == 0 {
			return c.scale(0.55)
		}
		return mixed(c.scale(0.86), rgb{1, 1, 1}, 0.32*math.Max(0, 1-float64(px%16+py%16)/16)+0.08*hash(px/3, py/3, 128))
	}
}
