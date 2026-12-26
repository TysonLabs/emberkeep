package main

import "image"

// Icon is one skill's picture: its id in data/weapons (the file is
// <id>_48.png) and how it is drawn.
type Icon struct {
	ID   string
	Name string // the skill's name, the key of iconArt in cmd/emberkeep
	draw func(c *canvas)
}

// laterIcons are the pictures of the later weapons' skills, by weapon id.
var laterIcons = map[string][]weaponIcon{}

// iconsOf gives the pictures of a later weapon, from its own file
// weapon_<id>.go (#469, docs/weapons.md): of its basic attack, whose ID is
// <weapon id>_basic, and of each skill, whose ID is the skill's.
func iconsOf(weapon string, icons ...weaponIcon) bool {
	if laterIcons[weapon] != nil {
		panic("the icons of " + weapon + " are given twice")
	}
	laterIcons[weapon] = icons
	return true
}

// Draw gives the icon's picture, outlined.
func (ic Icon) Draw() *image.NRGBA {
	var c canvas
	ic.draw(&c)
	c.outline()
	return c.image()
}

// Icons are the skills of levels 2 to 8, a family a row in level order:
// Sword & Shield, Bow, Fire Staff, Ember Censer. Each shows what happens, in the colours
// of its family: steel and blue for the shield, wood and cream for the
// bow, golds for fire (orange and red are the enemies'), and sky blue with a plus for a heal or
// a ward (docs/ui.md, "Icons").
var Icons = []Icon{
	{"raise_shield", "Raise Shield", raiseShield},
	{"shield_bang", "Shield Bang", shieldBang},
	{"spin_slash", "Spin Slash", spinSlash},
	{"shield_charge", "Shield Charge", shieldCharge},
	{"leap_back", "Leap Back", leapBack},
	{"triple_shot", "Triple Shot", tripleShot},
	{"piercing_arrow", "Piercing Arrow", piercingArrow},
	{"snare_arrow", "Snare Arrow", snareArrow},
	{"volley", "Volley", volley},
	{"fire_ring", "Fire Ring", fireRing},
	{"flame_line", "Flame Line", flameLine},
	{"fireball", "Fireball", fireball},
	{"meteor", "Meteor", meteor},
	{"arcane_nova", "Arcane Nova", arcaneNova},
	{"warm_glow", "Warm Glow", warmGlow},
	{"ember_shield", "Ember Shield", emberShield},
	{"drowsy_smoke", "Drowsy Smoke", drowsySmoke},
	{"rekindle", "Rekindle", rekindle},
	{"sanctuary_pulse", "Sanctuary Pulse", sanctuaryPulse},
}

// shield draws a kite shield centred on (x, y), w wide: a steel rim, a
// blue field and a gold boss.
func shield(c *canvas, x, y, w float64) {
	h := w * 1.25
	top, bot := y-h/2, y+h/2
	outer := []float64{x - w/2, top, x + w/2, top, x + w/2, top + h*0.45, x, bot, x - w/2, top + h*0.45}
	c.poly(steel, outer...)
	in := w * 0.13
	c.poly(blue, x-w/2+in, top+in, x+w/2-in, top+in, x+w/2-in, top+h*0.45-in*0.3, x, bot-in*1.6, x-w/2+in, top+h*0.45-in*0.3)
	c.poly(blueDark, x, top+in, x+w/2-in, top+in, x+w/2-in, top+h*0.45-in*0.3, x, bot-in*1.6)
	c.line(x-w/2+1, top+1, x+w/2-1, top+1, 1, steelLit)
	c.disc(x, top+h*0.38, w*0.16, gold)
	c.disc(x-0.6, top+h*0.38-0.6, w*0.07, goldLight)
}

// Raise Shield: the shield held up, a gold half-circle of guard over it.
func raiseShield(c *canvas) {
	c.band(24, 30, 20, 19, 3, 195, 345, gold)
	c.band(24, 30, 18.5, 17.5, 1, 205, 335, goldLight)
	shield(c, 24, 28, 22)
	c.sparkle(8, 13, 2)
	c.sparkle(40, 13, 2)
}

// Shield Bang: the shield in the middle, rings of sound out both sides.
func shieldBang(c *canvas) {
	for i, r := range []float64{10, 15, 20} {
		col := uint8(gold)
		if i == 1 {
			col = goldLight
		}
		c.band(24, 25, r+2, r+4, 2, 140, 220, col)
		c.band(24, 25, r+2, r+4, 2, 320, 40, col)
	}
	shield(c, 24, 25, 15)
	c.poly(amber, 24, 2, 26, 6, 30, 5, 27, 8, 29, 11, 24, 9, 19, 11, 21, 8, 18, 5, 22, 6)
	c.disc(24, 7, 1.5, cream)
}

// Spin Slash: a sword in the middle, a full circle of its swing round it.
func spinSlash(c *canvas) {
	c.band(24, 25, 20, 13, 3.5, 205, 175, gold)
	c.band(24, 25, 20, 13, 2, 175, 195, goldDark)
	c.band(24, 25, 19, 12, 1.3, 220, 140, cream)
	// The sword, point up.
	c.line(24, 6, 24, 31, 4, steel)
	c.line(25, 8, 25, 30, 1, steelLit)
	c.poly(steel, 22, 7, 24, 3, 26, 7)
	c.line(18, 32, 30, 32, 3, gold)
	c.line(24, 33, 24, 40, 3, wood)
	c.disc(24, 42, 2, goldDark)
}

// Shield Charge: the shield rushing to the right, gold chevrons behind and
// dust thrown up at its foot.
func shieldCharge(c *canvas) {
	for _, x := range []float64{4, 12} {
		c.poly(gold, x, 14, x+7, 24, x, 34, x+4, 34, x+11, 24, x+4, 14)
		c.poly(goldLight, x+1.5, 16, x+6.5, 23, x+8, 23, x+3, 16)
	}
	c.disc(10, 40, 4, dust)
	c.disc(17, 42, 3, dustLit)
	c.disc(5, 43, 2.5, dust)
	shield(c, 33, 24, 20)
	c.sparkle(44, 9, 2)
}

// Leap Back: a jump arcing back to the left, dust where it took off.
func leapBack(c *canvas) {
	c.band(24, 34, 15, 22, 4, 190, 330, gold)
	c.band(24, 34, 13.5, 20.5, 1.2, 205, 320, goldLight)
	c.arrowHead(8, 38, -0.15, 1, 9, gold)
	c.disc(36, 41, 4.5, dust)
	c.disc(42, 39, 3, dustLit)
	c.disc(30, 43, 2.5, dust)
	c.sparkle(24, 4, 2)
}

// arrow draws a shot from (x0, y0) flying to its tip at (x1, y1): a wood
// shaft, a steel tip and cream feathers.
func arrow(c *canvas, x0, y0, x1, y1 float64) {
	dx, dy := x1-x0, y1-y0
	c.line(x0, y0, x1-dx*0.12, y1-dy*0.12, 2.2, wood)
	c.line(x0+dx*0.3, y0+dy*0.3, x1-dx*0.2, y1-dy*0.2, 0.8, woodLit)
	c.arrowHead(x1, y1, dx, dy, 6, steel)
	c.arrowHead(x1-dx*0.03, y1-dy*0.03, dx, dy, 3, steelLit)
	// Feathers: two short strokes back from the tail.
	l := (dx*dx + dy*dy)
	if l == 0 {
		return
	}
	ux, uy := dx/sqrt(l), dy/sqrt(l)
	nx, ny := -uy, ux
	for _, s := range []float64{1, -1} {
		c.line(x0+ux*1, y0+uy*1, x0-ux*3+nx*3*s, y0-uy*3+ny*3*s, 2, cream)
		c.line(x0+ux*4, y0+uy*4, x0+nx*3*s, y0+ny*3*s, 2, cream)
	}
}

// Triple Shot: three arrows in a fan.
func tripleShot(c *canvas) {
	arrow(c, 8, 40, 26, 6)
	arrow(c, 8, 40, 42, 22)
	arrow(c, 8, 40, 38, 10)
	c.sparkle(42, 40, 2)
}

// Volley: three arrows side by side, wide apart, out of one gold ring.
func volley(c *canvas) {
	c.band(24, 40, 9, 5, 2, 0, 0, gold)
	c.band(24, 40, 8.5, 4.5, 1, 200, 340, goldLight)
	arrow(c, 19, 37, 7, 13)
	arrow(c, 29, 37, 41, 13)
	arrow(c, 24, 38, 24, 5)
}

// Piercing Arrow: one arrow through two gold rings, a bright trail behind.
func piercingArrow(c *canvas) {
	c.band(19, 28, 5, 11, 2.5, 0, 0, gold)
	c.band(32, 20, 5, 11, 2.5, 0, 0, gold)
	c.line(3, 42, 20, 32, 3, cream)
	c.line(3, 44, 14, 38, 1.5, goldLight)
	arrow(c, 8, 38, 45, 15)
	c.band(19, 28, 5, 11, 2.5, 270, 90, goldLight)
	c.band(32, 20, 5, 11, 2.5, 270, 90, goldLight)
	c.sparkle(40, 36, 2)
}

// Snare Arrow: an arrow struck into the ground, green vines curling up
// round it.
func snareArrow(c *canvas) {
	c.ellipse(24, 40, 18, 5, leafDark)
	c.ellipse(24, 39, 15, 3.5, leaf)
	arrow(c, 37, 7, 24, 36)
	c.band(24, 30, 9, 9, 2.5, 140, 40, leaf)
	c.band(24, 30, 8.5, 8.5, 1, 160, 20, leafLight)
	c.band(15, 22, 4, 4, 2, 90, 330, leaf)
	c.band(33, 22, 4, 4, 2, 210, 90, leaf)
	c.ellipse(10, 18, 2.5, 1.5, leafLight)
	c.ellipse(38, 18, 2.5, 1.5, leafLight)
}

// Fire Ring: a ring of flames round a clear middle.
func fireRing(c *canvas) {
	c.band(24, 33, 21, 9, 3, 0, 0, goldDark)
	c.band(24, 33, 19.5, 7.5, 1.5, 0, 0, gold)
	for _, f := range [][3]float64{{11, 30, 0.8}, {37, 30, 0.8}, {17, 27, 0.7}, {31, 27, 0.7}, {24, 26, 0.65}, {6, 35, 0.9}, {42, 35, 0.9}, {15, 41, 1}, {33, 41, 1}, {24, 43, 1.05}} {
		c.flame(f[0], f[1], 8*f[2], 15*f[2], gold, goldLight, cream)
	}
}

// Arcane Nova: two rings of light running out from a bright star, no flames.
func arcaneNova(c *canvas) {
	c.band(24, 26, 21.5, 15, 3.5, 0, 0, goldDark)
	c.band(24, 26, 20.5, 14, 2, 0, 0, gold)
	c.band(24, 26, 13.5, 9, 2, 0, 0, goldLight)
	for _, r := range [][4]float64{{24, 16, 24, 6}, {24, 36, 24, 45}, {12, 26, 3, 26}, {36, 26, 45, 26}} {
		c.line(r[0], r[1], r[2], r[3], 2.5, cream)
	}
	c.disc(24, 26, 6, gold)
	c.disc(24, 26, 4.5, cream)
	c.disc(24, 26, 2, white)
	c.sparkle(39, 9, 2)
	c.sparkle(9, 9, 2)
}

// Flame Line: flames in a line running away from the keeper.
func flameLine(c *canvas) {
	c.line(6, 42, 42, 16, 6, goldDark)
	c.line(6, 42, 42, 16, 3, gold)
	c.flame(37, 19, 9, 14, gold, goldLight, cream)
	c.flame(25, 28, 11, 18, gold, goldLight, cream)
	c.flame(11, 39, 13, 22, gold, goldLight, cream)
	c.sparkle(42, 5, 2)
}

// Fireball: a round ball of fire with its tail, sparks bursting off it.
func fireball(c *canvas) {
	c.poly(gold, 4, 44, 20, 22, 32, 32)
	c.poly(goldLight, 8, 41, 22, 25, 28, 30)
	c.disc(29, 19, 13, goldDark)
	c.disc(29, 19, 11, gold)
	c.disc(30, 18, 7.5, goldLight)
	c.disc(31, 17, 4, cream)
	c.px(32, 16, white)
	for _, r := range [][4]float64{{29, 2, 29, 4}, {45, 19, 43, 19}, {42, 6, 40, 8}, {42, 32, 40, 30}} {
		c.line(r[0], r[1], r[2], r[3], 2.5, amber)
	}
}

// Meteor: a falling star streaking down, cracking the ground where it lands.
func meteor(c *canvas) {
	c.ellipse(22, 40, 19, 6, goldDark)
	c.ellipse(22, 40, 14, 4, gold)
	c.ellipse(22, 40, 8, 2.2, amber)
	c.line(10, 40, 5, 37, 1.5, ink)
	c.line(34, 40, 40, 43, 1.5, ink)
	c.line(43, 5, 28, 26, 6, gold)
	c.line(43, 5, 29, 24, 3, goldLight)
	c.line(42, 7, 32, 21, 1.2, cream)
	// The star itself, five points round (24, 29).
	var star []float64
	for i := 0; i < 10; i++ {
		r := 11.0
		if i%2 == 1 {
			r = 4.8
		}
		x, y := polar(24, 29, r, -90+float64(i)*36)
		star = append(star, x, y)
	}
	c.poly(gold, star...)
	c.disc(24, 29.5, 3.2, goldLight)
	c.disc(24, 29.5, 1.6, cream)
	c.px(23, 28, white)
	c.disc(8, 30, 1.6, goldLight)
	c.disc(39, 33, 1.3, goldLight)
}

// plus is the heal mark: a cross arm long and w wide, lit on its left arm.
func plus(c *canvas, x, y, arm, w float64, col, lit uint8) {
	c.line(x-arm, y, x+arm, y, w, col)
	c.line(x, y-arm, x, y+arm, w, col)
	c.line(x-arm+1, y-0.5, x-1, y-0.5, 1, lit)
}

// Warm Glow: a warm glow at the keeper's feet, with the heal's plus.
func warmGlow(c *canvas) {
	for i := 0; i < 8; i++ {
		a := float64(i) * 45
		x, y := polar(24, 22, 19, a)
		x2, y2 := polar(24, 22, 15, a)
		c.line(x, y, x2, y2, 2.5, goldLight)
	}
	c.ellipse(24, 40, 17, 5, skyDark)
	c.ellipse(24, 39, 14, 3.5, sky)
	c.disc(24, 22, 13, gold)
	c.disc(24, 22, 10.5, amber)
	c.disc(24, 22, 7.5, cream)
	plus(c, 24, 22, 5.5, 3.5, skyDark, sky)
}

// Ember Shield: a sky-blue shell over the ground, embers glowing on it.
func emberShield(c *canvas) {
	c.ellipse(24, 40, 21, 5.5, skyDark)
	c.fill(skyLight, func(x, y float64) bool {
		dx, dy := (x-24)/20, (y-38)/30
		return dx*dx+dy*dy <= 1 && y <= 38
	})
	c.fill(sky, func(x, y float64) bool {
		dx, dy := (x-24)/17, (y-38)/27
		return dx*dx+dy*dy <= 1 && y <= 38
	})
	c.fill(skyDark, func(x, y float64) bool {
		dx, dy := (x-24)/14, (y-38)/23.5
		return dx*dx+dy*dy <= 1 && y <= 38
	})
	c.line(12, 20, 18, 13, 2, white)
	plus(c, 24, 27, 5.5, 3.5, cream, white)
	for _, e := range [][2]int{{10, 31}, {37, 22}, {33, 13}, {16, 35}, {40, 33}} {
		c.disc(float64(e[0])+0.5, float64(e[1])+0.5, 1.6, gold)
		c.px(e[0], e[1], amber)
	}
}

// Drowsy Smoke: a soft violet cloud with sleepy z's above it.
func drowsySmoke(c *canvas) {
	puffs := [][3]float64{{12, 34, 8}, {22, 30, 10}, {33, 32, 9}, {40, 37, 6}, {18, 39, 7}, {30, 39, 7}}
	for _, p := range puffs {
		c.disc(p[0], p[1], p[2], smokeDark)
	}
	for _, p := range puffs {
		c.disc(p[0]-0.5, p[1]-1, p[2]-1.8, smoke)
	}
	c.disc(20, 27, 4.5, smokeLit)
	c.disc(31, 29, 3.5, smokeLit)
	zed := func(x, y, s float64) {
		c.line(x, y, x+s, y, 2, cream)
		c.line(x+s, y, x, y+s, 2, cream)
		c.line(x, y+s, x+s, y+s, 2, cream)
	}
	zed(30, 4, 8)
	zed(40, 14, 5)
	zed(22, 13, 4)
}

// Rekindle: a flame rising from a sky-blue circle, sparks and a plus going up.
func rekindle(c *canvas) {
	c.ellipse(24, 40, 20, 6, skyDark)
	c.band(24, 40, 20, 6, 2, 0, 0, sky)
	c.ellipse(24, 40, 15, 3.5, skyLight)
	c.flame(24, 41, 16, 30, gold, goldLight, cream)
	plus(c, 24, 32, 4.5, 3, skyDark, sky)
	c.arrowHead(9, 10, 0, -1, 6, sky)
	c.line(9, 9, 9, 22, 2.5, sky)
	c.arrowHead(39, 10, 0, -1, 6, sky)
	c.line(39, 9, 39, 22, 2.5, sky)
	c.sparkle(16, 4, 2)
	c.sparkle(33, 3, 1)
}

// Sanctuary Pulse (#606): a dashed sky ring on the ground round the keeper,
// a plus rising in the middle and small ones over its edge.
func sanctuaryPulse(c *canvas) {
	c.ellipse(24, 34, 21, 10, skyDark)
	c.ellipse(24, 33, 18, 8, sky)
	c.ellipse(24, 33, 14, 5.5, skyLight)
	for i := 0; i < 6; i++ {
		x, y := polar(24, 33, 19.5, float64(i)*60+30)
		c.disc(x, 33+(y-33)*0.45, 2, cream)
	}
	plus(c, 24, 19, 11, 6, cream, white)
	plus(c, 9, 17, 4, 2.5, skyLight, white)
	plus(c, 39, 17, 4, 2.5, skyLight, white)
}
