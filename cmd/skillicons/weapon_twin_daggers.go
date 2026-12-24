package main

import "math"

// The pictures of the Twin Daggers' skills (#469): gold for a cut and for the
// keepers, soft violet for the shy ghost and all that is a little late.
var _ = iconsOf("twin_daggers",
	weaponIcon{Icon: Icon{ID: "twin_daggers_basic", Name: "Quick Cuts", draw: quickCutsIcon}},
	weaponIcon{Icon: Icon{ID: "behind_you", Name: "Behind You", draw: behindYouIcon}},
	weaponIcon{Icon: Icon{ID: "slip_away", Name: "Slip Away", draw: slipAwayIcon}},
	weaponIcon{Icon: Icon{ID: "little_boo", Name: "Little Boo", draw: littleBooIcon}},
	weaponIcon{Icon: Icon{ID: "button_toss", Name: "Button Toss", draw: buttonTossIcon}},
	weaponIcon{Icon: Icon{ID: "burglars_dance", Name: "Burglar's Dance", draw: burglarsDanceIcon}},
)

// cutIcon draws the daggers' mark: a cross of two cuts with a violet edge.
func cutIcon(c *canvas, x, y, r float64) {
	bar := func(s, k, w float64, col uint8) {
		c.poly(col, x-s*r*k, y-r*k, x+w*s, y-w, x+s*r*k, y+r*k, x-w*s, y+w)
	}
	for _, s := range []float64{-1, 1} {
		bar(s, 1, r*0.3, smoke)
	}
	for _, s := range []float64{-1, 1} {
		bar(s, 0.86, r*0.2, gold)
	}
	for _, s := range []float64{-1, 1} {
		bar(s, 0.66, r*0.1, cream)
	}
}

// runner draws somebody in a hat who runs to the right.
func runner(c *canvas, x, y float64, coat, skin, hat uint8) {
	c.line(x-1, y+13, x-9, y+21, 3.6, coat)
	c.line(x-1, y+13, x+6, y+17, 3.6, coat)
	c.line(x+6, y+17, x+4, y+23, 3.4, coat)
	c.line(x+3, y+4, x-2, y+13, 7.4, coat)
	c.line(x+3, y+6, x+11, y+8, 3, coat)
	c.disc(x+5, y-2, 4.6, skin)
	c.ellipse(x+5, y-4.6, 8, 1.8, hat)
	c.ellipse(x+5, y-7, 4.6, 3.4, hat)
}

// Two blades that have just crossed: one steel, one violet.
func quickCutsIcon(c *canvas) {
	for _, s := range []float64{-1, 1} {
		at := func(u, v float64) (float64, float64) { // u across the blade, v along it from the grip
			return 24 + s*(-15+v*0.72+u*0.7), 41 - v*0.72 + u*0.7
		}
		poly := func(col uint8, uv ...float64) {
			pts := make([]float64, len(uv))
			for i := 0; i < len(uv); i += 2 {
				pts[i], pts[i+1] = at(uv[i]*s, uv[i+1])
			}
			c.poly(col, pts...)
		}
		blade, lit, guard := uint8(steel), uint8(steelLit), uint8(ink)
		if s > 0 {
			blade, lit, guard = smoke, smokeLit, smokeDark
		}
		poly(blade, -3.4, 8, 3.4, 8, 3.4, 38, 0, 46)
		poly(lit, -3.4, 8, 0.4, 8, 0.4, 44, -3.4, 38)
		poly(guard, -8, 5, 8, 5, 8, 9.5, -8, 9.5)
		poly(goldDark, -2.2, -6, 2.2, -6, 2.2, 5, -2.2, 5)
		poly(gold, -5, 6, -1.6, 6, -1.6, 8.6, -5, 8.6)
		poly(gold, 1.6, 6, 5, 6, 5, 8.6, 1.6, 8.6)
	}
	c.sparkle(24, 6, 3)
}

// Somebody runs right through, with two copies behind, and the cross is on
// the far side.
func behindYouIcon(c *canvas) {
	runner(c, 10, 17, smokeDark, smokeDark, smokeDark)
	runner(c, 18, 16, smoke, smoke, smoke)
	runner(c, 28, 15, wood, dustLit, woodLit)
	c.poly(gold, 2, 44, 36, 44, 36, 40.5, 46, 45.5, 36, 47.8, 36, 47, 2, 47)
	cutIcon(c, 39, 12, 8)
}

// An empty coat with a hat on top, and heels that slid away from it.
func slipAwayIcon(c *canvas) {
	c.poly(smoke, 15, 20, 7, 34, 12, 37, 18, 28)
	c.poly(smoke, 37, 20, 45, 34, 40, 37, 34, 28)
	c.poly(smokeLit, 17, 17, 35, 17, 38, 43, 14, 43)
	c.poly(white, 22, 17, 30, 17, 26, 25)
	c.line(26, 25, 26, 42, 1.4, smokeDark)
	for i := range 3 {
		c.disc(29.6, 27+float64(i)*5.4, 1.6, gold)
	}
	c.ellipse(26, 11.4, 13, 2.8, smokeDark)
	c.ellipse(26, 7.6, 7.4, 5.2, smoke)
	c.rect(19, 8, 33, 10, gold)
	c.line(2, 41, 10, 41, 2, cream)
	c.line(1, 45.6, 12, 45.6, 2, cream)
}

// Little Boo, who peeps out between his hands.
func littleBooIcon(c *canvas) {
	c.fill(smokeLit, func(x, y float64) bool {
		hem := 42 + 2.4*math.Sin((x-24)*0.9)
		return math.Abs(x-24) < 16 && y < hem && (y > 21 || math.Hypot(x-24, y-21) < 16)
	})
	c.fill(smoke, func(x, y float64) bool {
		hem := 42 + 2.4*math.Sin((x-24)*0.9)
		return math.Abs(x-24) < 16 && y > 37 && y < hem
	})
	c.line(24, 6, 27, 2.6, 2.8, smokeLit)
	c.ellipse(31, 22, 3.4, 4.8, ink) // the eye that peeps
	c.disc(32.2, 20, 1.4, white)
	c.ellipse(17, 23, 6, 5, white) // the hand before the other
	for i := range 2 {
		c.line(15.4+3*float64(i), 19.4, 15.4+3*float64(i), 24, 1, smoke)
	}
	c.ellipse(36, 28.6, 2.4, 1.5, dust)
	c.ellipse(12.4, 30, 2.4, 1.5, dust)
	c.ellipse(24.6, 31, 2, 1.6, ink)
}

// buttonIcon draws a coat button with four holes.
func buttonIcon(c *canvas, x, y, r float64, face, rim uint8) {
	c.disc(x, y, r, rim)
	c.disc(x, y, r*0.76, face)
	for i := range 4 {
		px, py := polar(x, y, r*0.33, 45+90*float64(i))
		c.disc(px, py, max(1, r*0.14), ink)
	}
}

// A handful of buttons, one of them gold.
func buttonTossIcon(c *canvas) {
	c.ellipse(24, 40, 22, 6.6, gold)
	c.ellipse(24, 40, 20, 5, goldDark)
	buttonIcon(c, 36, 35, 7, smokeLit, smoke)
	buttonIcon(c, 11, 36, 6.4, smokeLit, smoke)
	buttonIcon(c, 23, 29, 11, cream, gold)
	buttonIcon(c, 10, 14, 7.4, smokeLit, smoke)
	buttonIcon(c, 36, 12, 8.6, smokeLit, smoke)
}

// Hop, hop, hop, tap: arcs from cross to cross, and a hat over the last.
func burglarsDanceIcon(c *canvas) {
	c.band(14.5, 35, 8.5, 13, 3, 180, 360, smokeLit)
	c.band(31.5, 35, 8.5, 18, 3, 180, 360, smokeLit)
	cutIcon(c, 6, 39, 6)
	cutIcon(c, 23, 39, 6.4)
	cutIcon(c, 40, 38, 7.6)
	c.ellipse(31, 12, 11, 2.6, wood)
	c.ellipse(31, 8, 6.4, 5, woodLit)
	c.rect(25, 9, 37, 11, gold)
}
