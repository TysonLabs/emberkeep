package main

import "image/color"

// The pictures that the steps of quests 1 to 6 name (docs/quests/scripts),
// drawn as the skills' icons are: 48 x 48, one dark outline, no words and
// no digits. A child who cannot read finishes the quest from them, so each
// shows the thing to touch or the thing to do. The files are
// cmd/emberkeep/art/quest/<id>_48.png; "go test ./cmd/skillicons -run
// TestTheEarlyQuestIcons -write-early-icons" writes them again.
//
// Four steps show a skill that has a picture already: shield_slam,
// rain_of_arrows, burning_ground and ring_of_embers are in
// cmd/emberkeep/art, and EarlyQuestSkills names them.

// The colours that the skills' palette has not. They start well after it,
// so that a colour added there keeps its number.
const (
	qRed = iota + 64
	qRedDark
	qPlum
	qPlumDark
	qStraw
	qStrawDark
	qTeal
	qStone
	qStoneDark
	qStoneLit
	qIron
	qIronLit
	qSack
	qSackDark
	qSkin
	qPink
	qSoot
	qPetal
	qPetalLit
	qNewt
	qNewtDark
	qBark
	qOrange
	qEnd
)

func init() {
	for len(palette) < qEnd {
		palette = append(palette, color.NRGBA{})
	}
	for i, c := range map[int]uint32{
		qRed: 0xB8443A, qRedDark: 0x8C2F2A, qPlum: 0x8A5684, qPlumDark: 0x5E3A5C, qStraw: 0xE2C060, qStrawDark: 0xB08A3A,
		qTeal: 0x2F7F78, qStone: 0x8C8C90, qStoneDark: 0x66666C, qStoneLit: 0xB4B4B8, qIron: 0x44444C, qIronLit: 0x6A6A74,
		qSack: 0xCDB388, qSackDark: 0xA88C60, qSkin: 0xE8B48C, qPink: 0xE89AA8, qSoot: 0x3A2C24, qPetal: 0x4A86E0,
		qPetalLit: 0x86B4F4, qNewt: 0x4E9080, qNewtDark: 0x35665C, qBark: 0x7A5030, qOrange: 0xF08A34,
	} {
		palette[i] = color.NRGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 0xFF}
	}
}

// EarlyQuestSkills are the step icons of quests 1 to 6 that are a skill's
// own picture: cmd/emberkeep/art/<id>_48.png.
var EarlyQuestSkills = []string{"shield_slam", "rain_of_arrows", "burning_ground", "ring_of_embers"}

// EarlyQuestIcons are the others, in the order the scripts name them.
var EarlyQuestIcons = []Icon{
	// 1. A Very Small Fire
	{"sword_and_shield", "Sword & Shield", swordAndShield},
	{"sproutling_twig", "A sproutling with a twig", sproutlingTwig},
	{"sproutling_log", "Sproutlings with a log", sproutlingLog},
	{"dodge_roll", "Roll out of the shape", dodgeRoll},
	{"campfire_small", "Pip's fire", campfireSmall},
	{"twig_trail", "A trail of twigs", twigTrail},
	{"burning_twig", "A burning twig", burningTwig},
	// 2. Hats Off
	{"bow", "Bow", bowIcon},
	{"hat_straw", "The straw hat", hatStraw},
	{"bow_drawn", "The bow drawn", bowDrawn},
	{"hat_pot", "The soup pot hat", hatPot},
	{"hat_running", "The hat that runs", hatRunning},
	{"hat_giant", "The enormous hat", hatGiant},
	{"pip_hat", "A hat for Pip", pipHat},
	// 3. Do Not Burn the Soup
	{"fire_staff", "Fire Staff", fireStaff},
	{"pot_small", "A pot over its fire", potSmall},
	{"newt_towel", "A newt with a towel", newtTowel},
	{"spoon_soup", "A spoon of soup", spoonSoup},
	// 4. The Dummy Is Not Feeling Well
	{"ember_censer", "Ember Censer", emberCenser},
	{"dust_puff", "A dust puff", dustPuff},
	{"dummies_two", "Two dummies", dummiesTwo},
	{"keeper_in_ring", "Stand in the ring", keeperInRing},
	{"dummy_smile", "The dummy smiles", dummySmile},
	// 5. Better Together
	{"pip", "Pip", pipIcon},
	{"job_shield", "The guard's job", jobShield},
	{"job_arrow", "The archer's job", jobArrow},
	{"job_flame", "The fire job", jobFlame},
	{"job_plus", "The kind job", jobPlus},
	{"lantern_full", "The full lantern", lanternFull},
	{"old_keeper", "The Old Keeper", oldKeeperIcon},
	// 6. The Very Polite Weeds
	{"stair_lantern", "The stair lantern", stairLantern},
	{"brazier_cold", "A cold brazier", brazierCold},
	{"gardener", "The Gardener", gardenerIcon},
	{"cracked_wall", "A cracked wall", crackedWall},
	{"tower_flower", "A flower up a tower", towerFlower},
	{"sproutling_flower", "A flower with feet", sproutlingFlower},
	{"flower_beds", "Each flower in its bed", flowerBeds},
	{"water_wheel", "Turn the wheel", waterWheel},
	{"rude_weed", "The rude weed", rudeWeed},
	{"rude_weed_smile", "The rude weed smiles", rudeWeedSmile},
	{"seat_taken", "Someone at the table", seatTaken},
}

// eyes are two dark eyes with a glint, d apart, about (x, y).
func (c *canvas) eyes(x, y, d int) {
	for _, ex := range []int{x - d, x + d - 1} {
		c.rect(ex, y, ex+1, y+2, qSoot)
		c.px(ex+1, y, white)
	}
}

// smile is a mouth w wide with its corners up, or down when sad.
func (c *canvas) smile(x, y, w int, sad bool) {
	c.rect(x-w/2+1, y, x+w/2-1, y, qSoot)
	d := -1
	if sad {
		d = 1
	}
	c.px(x-w/2, y+d, qSoot)
	c.px(x+w/2, y+d, qSoot)
}

// fire is a flame in the keepers' golds.
func (c *canvas) fire(x, y, w, h float64) { c.flame(x, y, w, h, gold, amber, cream) }

func (c *canvas) logs(x, y, w float64) {
	c.line(x-w/2, y+2, x+w/2, y-2, 4, qBark)
	c.line(x-w/2, y-2, x+w/2, y+2, 4, wood)
	c.disc(x-w/2, y-2, 1.4, dust)
	c.disc(x+w/2, y-2, 1.4, dust)
}

// sprout is a sproutling, r its size, with two leaves on its head.
func (c *canvas) sprout(x, y, r float64) {
	c.line(x-r*0.5, y+r, x-r*0.5, y+r+1.5, 3, wood)
	c.line(x+r*0.5, y+r, x+r*0.5, y+r+1.5, 3, wood)
	c.disc(x, y, r, leaf)
	c.ellipse(x-r*0.3, y-r*0.45, r*0.45, r*0.3, leafLight)
	c.line(x, y-r-3, x, y-r, 2, wood)
	c.ellipse(x-4, y-r-4, 4, 2, leafDark)
	c.ellipse(x+4, y-r-4, 4, 2, leafDark)
	c.rect(int(x)-5, int(y)-1, int(x)-3, int(y)+2, white)
	c.rect(int(x)+2, int(y)-1, int(x)+4, int(y)+2, white)
	c.rect(int(x)-4, int(y), int(x)-3, int(y)+2, qSoot)
	c.rect(int(x)+2, int(y), int(x)+3, int(y)+2, qSoot)
}

func swordAndShield(c *canvas) {
	c.line(39, 6, 14, 35, 5, steel)
	c.line(38, 6, 15, 33, 1.4, steelLit)
	c.line(9, 30, 19, 40, 3.5, gold)
	c.line(13, 36, 8, 42, 4, wood)
	shield(c, 29, 28, 24)
}

func sproutlingTwig(c *canvas) {
	c.sprout(22, 29, 12)
	c.line(26, 37, 44, 19, 3.5, qBark)
	c.line(37, 26, 43, 28, 2, qBark)
	c.ellipse(42, 15, 3, 2, leaf)
	c.smile(21, 34, 4, false)
}

func sproutlingLog(c *canvas) {
	for _, x := range []float64{12, 34} {
		c.sprout(x, 33, 9)
	}
	c.line(7, 15, 40, 15, 13, qBark)
	c.line(6, 12, 38, 12, 1.5, woodLit)
	c.line(8, 18, 36, 18, 1.5, wood)
	c.ellipse(41, 15, 4, 6.5, dustLit)
	c.ellipse(41, 15, 2.2, 4, dust)
	c.ellipse(41, 15, 1, 1.6, dustLit)
}

// Orange on the floor means move your feet: the only orange shape here.
func dodgeRoll(c *canvas) {
	c.ellipse(16, 36, 14, 7, qOrange)
	c.ellipse(16, 36, 10, 4.5, qRed)
	c.band(28, 19, 17, 14, 4, 175, 350, gold)
	c.band(28, 19, 16, 13, 1.5, 190, 340, goldLight)
	c.arrowHead(43, 26, 0.15, 1, 10, gold)
	c.disc(28, 24, 7, blue)
	c.disc(31, 20, 4.5, qSkin)
	c.line(23, 28, 29, 31, 3.5, wood)
	c.line(27, 19, 33, 16, 3, qRed)
}

func campfireSmall(c *canvas) {
	c.fire(24, 34, 22, 30)
	c.logs(24, 35, 26)
	for i, x := range []float64{7, 15, 24, 33, 41} {
		col := uint8(qStone)
		if i%2 == 1 {
			col = qStoneLit
		}
		c.ellipse(x, 41, 4.5, 3.2, col)
	}
}

func twigTrail(c *canvas) {
	for _, t := range [][3]float64{{9, 41, 1}, {20, 34, -1}, {13, 26, 1}} {
		x, y, s := t[0], t[1], t[2]
		c.line(x-6, y+2*s, x+6, y-2*s, 3, qBark)
		c.line(x+1, y-1, x+3, y-5, 2, qBark)
	}
	c.disc(27, 14, 7, leafDark)
	c.disc(40, 14, 6, leafDark)
	c.disc(34, 11, 8, leaf)
	c.ellipse(34, 19, 12, 5, leaf)
	c.rect(29, 13, 31, 16, white)
	c.rect(36, 13, 38, 16, white)
	c.rect(30, 14, 31, 16, qSoot)
	c.rect(36, 14, 37, 16, qSoot)
	c.ellipse(28, 7, 3, 1.5, leafLight)
}

func burningTwig(c *canvas) {
	c.line(8, 41, 30, 21, 4.5, qBark)
	c.line(9, 39, 28, 21, 1.4, woodLit)
	c.line(18, 32, 14, 25, 3, qBark)
	c.ellipse(12, 22, 3.5, 2.2, leaf)
	c.fire(33, 24, 17, 21)
}

func (c *canvas) bow(pull float64) {
	c.band(15, 24, 21, 20, 5, 275, 85, wood)
	c.band(15, 24, 20, 19, 1.8, 285, 75, woodLit)
	c.line(18, 5, 18-pull, 24, 1.6, cream)
	c.line(18, 43, 18-pull, 24, 1.6, cream)
	c.rect(32, 19, 36, 28, qRed)
}

func bowIcon(c *canvas) {
	c.bow(0)
	c.sparkle(41, 9, 2)
}

func bowDrawn(c *canvas) {
	c.bow(12)
	c.line(8, 24, 40, 24, 2.5, woodLit)
	c.disc(41, 24, 3.5, qRed)
	c.line(7, 21, 12, 24, 2, cream)
	c.line(7, 27, 12, 24, 2, cream)
	c.sparkle(41, 10, 3)
	c.sparkle(41, 38, 2)
}

func (c *canvas) strawHat(x, y, s float64, band uint8) {
	c.ellipse(x, y, 20*s, 6*s, qStraw)
	c.ellipse(x, y+1.5*s, 18*s, 4*s, qStrawDark)
	c.ellipse(x, y-0.5*s, 19*s, 4.8*s, qStraw)
	c.ellipse(x, y-13*s, 10.5*s, 4*s, goldLight)
	c.poly(qStraw, x-10.5*s, y-13*s, x+10.5*s, y-13*s, x+12*s, y-1*s, x-12*s, y-1*s)
	c.ellipse(x, y-14*s, 10*s, 3.4*s, goldLight)
	c.poly(band, x-11.3*s, y-7*s, x+11.3*s, y-7*s, x+12*s, y-1*s, x-12*s, y-1*s)
}

func hatStraw(c *canvas) {
	c.strawHat(24, 30, 1, blue)
	c.sparkle(40, 11, 2)
}

func hatPot(c *canvas) {
	c.line(36, 22, 45, 17, 3.5, wood)
	c.ellipse(21, 14, 13, 4, steelLit)
	c.poly(steel, 8, 14, 34, 14, 36, 34, 6, 34)
	c.poly(steelDark, 24, 17, 34, 14, 36, 34, 26, 34)
	c.ellipse(21, 35, 17, 4.5, steelDark)
	c.ellipse(21, 34, 16, 3.5, steel)
	c.rect(12, 19, 14, 29, steelLit)
	c.ellipse(21, 12, 4, 2.4, gold)
	c.disc(16, 24, 2.5, amber)
}

func hatRunning(c *canvas) {
	for i, y := range []float64{16, 23, 30} {
		c.line(3+float64(i%2)*4, y, 12, y, 2, dustLit)
	}
	c.ellipse(28, 17, 10, 10, leafDark)
	c.ellipse(28, 15, 8, 6, leaf)
	c.rect(18, 17, 38, 20, gold)
	c.ellipse(28, 22, 15, 3, leafDark)
	c.line(20, 13, 10, 7, 3, cream)
	c.line(13, 9, 9, 6, 1.5, qRed)
	c.line(18, 33, 40, 33, 5, woodLit)
	c.line(28, 24, 28, 31, 3, wood)
	for _, x := range []float64{20, 37} {
		c.disc(x, 39, 4, qIron)
		c.disc(x, 39, 1.4, gold)
	}
}

// The enormous hat beside a keeper, who reaches as high as its ribbon.
func hatGiant(c *canvas) {
	c.strawHat(27, 34, 0.9, qRed)
	c.disc(36, 28, 3.5, white)
	c.disc(36, 28, 1.5, gold)
	c.disc(7, 33, 2.6, qSkin)
	c.line(7, 37, 7, 40, 5, blue)
	c.line(5, 42, 5, 44, 2, wood)
	c.line(9, 42, 9, 44, 2, wood)
}

func (c *canvas) pip(x, y, s float64) {
	c.flame(x, y+4*s, 26*s, 34*s, gold, gold, gold)
	c.disc(x, y, 12*s, gold)
	c.ellipse(x, y+1*s, 10*s, 9*s, amber)
	c.ellipse(x, y+2*s, 8*s, 7*s, goldLight)
}

func pipIcon(c *canvas) {
	c.fire(11, 24, 9, 13)
	c.fire(37, 24, 9, 13)
	c.pip(24, 31, 1.05)
	c.line(14, 23, 20, 25, 2, wood)
	c.line(34, 23, 28, 25, 2, wood)
	c.eyes(24, 28, 5)
	c.rect(20, 34, 28, 34, qSoot)
	c.rect(21, 35, 27, 36, qSoot)
	c.rect(22, 37, 26, 37, qPink)
	c.disc(15, 34, 1.6, qPink)
	c.disc(33, 34, 1.6, qPink)
	c.ellipse(19, 44, 4, 1.8, qSoot)
	c.ellipse(29, 44, 4, 1.8, qSoot)
}

func pipHat(c *canvas) {
	c.disc(24, 33, 12, gold)
	c.ellipse(24, 34, 10, 9, amber)
	c.ellipse(24, 35, 8, 7, goldLight)
	c.eyes(24, 31, 5)
	c.smile(24, 38, 8, true)
	// A very small crown, and a question of taste.
	c.poly(gold, 14, 22, 13, 9, 19, 15, 24, 6, 29, 15, 35, 9, 34, 22)
	c.rect(15, 19, 33, 21, goldDark)
	c.disc(24, 16, 2, qRed)
	c.sparkle(41, 10, 2)
	c.sparkle(7, 14, 2)
}

func fireStaff(c *canvas) {
	c.line(9, 42, 29, 19, 4.5, wood)
	c.line(9, 40, 28, 18, 1.3, woodLit)
	c.line(17, 33, 21, 28, 5, qRed)
	c.line(24, 20, 27, 8, 3, gold)
	c.line(29, 25, 42, 21, 3, gold)
	c.poly(amber, 28, 19, 31, 7, 41, 5, 42, 15, 33, 22)
	c.poly(cream, 31, 17, 33, 9, 38, 8, 37, 14)
	c.sparkle(9, 11, 3)
}

func (c *canvas) pot(x, y, r float64, soup uint8) {
	c.ellipse(x, y, r, r*0.8, qIron)
	c.ellipse(x-r*0.45, y+r*0.05, r*0.25, r*0.4, qIronLit)
	c.ellipse(x, y-r*0.6, r*1.05, r*0.32, qIronLit)
	c.ellipse(x, y-r*0.62, r*0.85, r*0.2, soup)
}

func potSmall(c *canvas) {
	c.fire(16, 41, 10, 13)
	c.fire(32, 41, 10, 13)
	c.fire(24, 43, 11, 14)
	c.logs(24, 42, 30)
	c.pot(24, 24, 14, amber)
	c.disc(19, 9, 2.2, goldLight)
	c.disc(27, 6, 3, goldLight)
	c.disc(30, 13, 1.6, goldLight)
}

func newtTowel(c *canvas) {
	c.line(33, 38, 43, 31, 4, qNewtDark)
	c.ellipse(24, 34, 13, 9, qNewt)
	c.ellipse(24, 37, 8, 5, dustLit)
	c.ellipse(22, 22, 13, 9, qNewt)
	for _, x := range []float64{14, 30} {
		c.disc(x, 15, 4.5, qNewt)
		c.disc(x, 15, 3, white)
	}
	c.rect(14, 14, 15, 16, qSoot)
	c.rect(29, 14, 30, 16, qSoot)
	c.line(14, 24, 30, 24, 1.4, qSoot)
	c.px(13, 23, qSoot)
	c.px(31, 23, qSoot)
	// The towel, on the head, as at a spa.
	c.ellipse(22, 9, 7, 4, white)
	c.line(18, 8, 25, 11, 1.5, qPink)
	c.ellipse(28, 5, 4, 2.4, qPink)
	// And one round the middle.
	c.poly(white, 11, 30, 37, 30, 38, 39, 10, 39)
	for _, x := range []int{14, 21, 28, 34} {
		c.rect(x, 30, x+1, 38, qPink)
	}
}

func spoonSoup(c *canvas) {
	c.line(27, 25, 42, 42, 4.5, woodLit)
	c.line(28, 24, 42, 40, 1.3, dustLit)
	c.ellipse(19, 23, 14, 9, woodLit)
	c.ellipse(19, 22, 11.5, 6.5, wood)
	c.ellipse(19, 22, 10.5, 5.5, gold)
	c.disc(15, 21, 2, leaf)
	c.disc(23, 23, 2, cream)
	for _, x := range []float64{12, 20, 28} {
		c.line(x, 12, x+2, 8, 2, smokeLit)
		c.line(x+2, 8, x, 4, 2, smokeLit)
	}
}

func emberCenser(c *canvas) {
	for y := 4; y <= 15; y += 4 {
		c.band(24, float64(y), 2.6, 2.8, 1.4, 0, 0, gold)
	}
	c.poly(goldDark, 17, 20, 31, 20, 27, 14, 21, 14)
	c.ellipse(24, 30, 14, 11, gold)
	c.ellipse(24, 29, 10, 7, qSoot)
	c.ellipse(24, 30, 9, 6, amber)
	c.ellipse(24, 31, 5, 3.6, cream)
	c.rect(18, 22, 19, 37, gold)
	c.rect(28, 22, 29, 37, gold)
	c.ellipse(24, 41, 7, 2.6, goldDark)
	c.disc(41, 16, 3, skyLight)
	c.disc(43, 9, 2, skyLight)
	c.disc(6, 18, 2.4, skyLight)
}

func dustPuff(c *canvas) {
	c.disc(13, 28, 9, dust)
	c.disc(35, 28, 9, dust)
	c.disc(24, 19, 11, dustLit)
	c.ellipse(24, 32, 15, 9, dustLit)
	c.disc(13, 25, 5, dustLit)
	// Asleep: two shut eyes and a round yawn.
	c.band(18, 23, 4, 3, 1.6, 10, 170, qSoot)
	c.band(30, 23, 4, 3, 1.6, 10, 170, qSoot)
	c.ellipse(24, 32, 2.6, 3, qSoot)
	c.disc(14, 30, 1.8, qPink)
	c.disc(34, 30, 1.8, qPink)
	c.line(38, 6, 43, 6, 1.5, smokeLit)
	c.line(43, 6, 38, 11, 1.5, smokeLit)
	c.line(38, 11, 43, 11, 1.5, smokeLit)
}

// dummy is the straw dummy's head and shoulders.
func (c *canvas) dummy(x, y, s float64, bandage bool) {
	for _, d := range []float64{-5, -1, 4} {
		c.line(x+d*s, y-8*s, x+d*1.5*s, y-15*s, 2.5*s, qStraw)
	}
	c.ellipse(x, y+17*s, 9*s, 7*s, qStraw)
	c.rect(int(x-8*s), int(y+17*s), int(x+8*s)-1, int(y+18.5*s), wood)
	c.disc(x, y, 11*s, qSack)
	c.ellipse(x-3*s, y-5*s, 5*s, 3*s, dustLit)
	if bandage {
		c.poly(white, x-10.5*s, y-7*s, x+9.5*s, y-9*s, x+11*s, y-3.5*s, x-11*s, y-2*s)
		c.line(x+2*s, y-6*s, x+6*s, y-6*s, 1.8, qRed)
		c.line(x+4*s, y-8*s, x+4*s, y-4*s, 1.8, qRed)
	}
}

func dummiesTwo(c *canvas) {
	c.dummy(12, 19, 0.75, false)
	c.dummy(35, 19, 0.75, false)
	c.eyes(12, 17, 3)
	c.eyes(35, 17, 3)
	c.rect(10, 23, 13, 23, qSoot)
	c.rect(33, 23, 36, 23, qSoot)
	c.band(24, 38, 22, 6, 2.5, 0, 0, sky)
	c.rect(22, 27, 25, 40, skyLight)
	c.rect(17, 32, 30, 35, skyLight)
}

func keeperInRing(c *canvas) {
	c.ellipse(24, 38, 21, 7, skyDark)
	c.band(24, 38, 21, 7, 2.5, 0, 0, sky)
	c.line(20, 32, 20, 38, 4, wood)
	c.line(28, 32, 28, 38, 4, wood)
	c.poly(blue, 16, 19, 32, 19, 31, 32, 17, 32)
	c.rect(17, 28, 30, 29, gold)
	c.line(14, 21, 10, 12, 3.5, blue)
	c.line(34, 21, 38, 12, 3.5, blue)
	c.disc(9.5, 10.5, 2.4, qSkin)
	c.disc(38.5, 10.5, 2.4, qSkin)
	c.disc(24, 12, 7, qSkin)
	c.ellipse(24, 7, 7.5, 3.5, wood)
	c.eyes(24, 11, 3)
	c.smile(24, 16, 4, false)
	c.sparkle(5, 28, 2)
	c.sparkle(42, 28, 2)
}

func dummySmile(c *canvas) {
	c.dummy(21, 20, 1.12, true)
	c.eyes(21, 20, 5)
	c.smile(21, 28, 12, false)
	c.rect(17, 29, 25, 29, qSoot)
	c.disc(12, 26, 1.8, qPink)
	c.disc(30, 26, 1.8, qPink)
	// One thumb.
	c.line(30, 41, 38, 38, 4, qStraw)
	c.ellipse(40, 34, 4.5, 4, qStraw)
	c.line(38, 31, 38, 25, 3.5, qStraw)
}

// badge is the plate behind the four jobs' pictures: the four signs on the
// racks and the banner, seen as one family.
func (c *canvas) badge() {
	c.disc(24, 24, 21, gold)
	c.disc(24, 24, 18.5, wood)
	c.band(24, 24, 20.5, 20.5, 1.2, 190, 320, goldLight)
}

func jobShield(c *canvas) {
	c.badge()
	shield(c, 24, 25, 20)
}

func jobArrow(c *canvas) {
	c.badge()
	c.line(14, 34, 31, 17, 3, dustLit)
	c.arrowHead(37, 11, 1, -1, 12, steelLit)
	c.poly(cream, 9, 33, 14, 28, 18, 30, 18, 34, 15, 39, 14, 34)
}

func jobFlame(c *canvas) {
	c.badge()
	c.fire(24, 34, 18, 26)
}

func jobPlus(c *canvas) {
	c.badge()
	c.rect(20, 12, 27, 35, sky)
	c.rect(12, 20, 35, 27, sky)
	c.rect(22, 14, 23, 33, skyLight)
	c.rect(14, 22, 33, 23, skyLight)
}

func (c *canvas) lantern(x, y, s float64) {
	c.band(x, y-15*s, 5*s, 5*s, 2*s, 0, 0, goldDark)
	c.poly(gold, x-5*s, y-13*s, x+5*s, y-13*s, x+11*s, y-7*s, x-11*s, y-7*s)
	c.poly(amber, x-9*s, y-6*s, x+9*s, y-6*s, x+9*s, y+10*s, x-9*s, y+10*s)
	c.poly(cream, x-5*s, y-3*s, x+5*s, y-3*s, x+5*s, y+8*s, x-5*s, y+8*s)
	c.poly(gold, x-10*s, y-7*s, x-8*s, y-7*s, x-8*s, y+11*s, x-10*s, y+11*s)
	c.poly(gold, x+8*s, y-7*s, x+10*s, y-7*s, x+10*s, y+11*s, x+8*s, y+11*s)
	c.poly(goldDark, x-1*s, y-6*s, x+1*s, y-6*s, x+1*s, y+10*s, x-1*s, y+10*s)
	c.poly(goldDark, x-12*s, y+10*s, x+12*s, y+10*s, x+12*s, y+14*s, x-12*s, y+14*s)
}

func lanternFull(c *canvas) {
	for _, a := range []float64{180, 215, 325, 0} {
		x0, y0 := polar(24, 25, 16, a)
		x1, y1 := polar(24, 25, 21, a)
		c.line(x0, y0, x1, y1, 2, amber)
	}
	c.lantern(24, 27, 1.1)
}

// giant is a giant's face in cream and gold: a nose, two eyes and a smile.
func (c *canvas) giant(x, y float64) {
	c.poly(gold, x-14, y+18, x-10, y+11, x+10, y+11, x+14, y+18)
	c.ellipse(x, y, 11, 12, qSkin)
	c.ellipse(x, y+3, 3, 3.5, qSkin)
	c.eyes(int(x), int(y)-3, 4)
	c.disc(x-7, y+4, 1.8, qPink)
	c.disc(x+7, y+4, 1.8, qPink)
}

func oldKeeperIcon(c *canvas) {
	c.giant(20, 24)
	c.poly(white, 9, 25, 14, 29, 20, 27, 26, 29, 31, 25, 30, 37, 25, 43, 20, 45, 15, 43, 10, 37)
	c.smile(20, 32, 6, false)
	c.ellipse(20, 27, 3, 2.4, dust)
	c.ellipse(20, 15, 16, 3.5, goldDark)
	c.poly(gold, 11, 14, 13, 5, 27, 5, 29, 14)
	c.rect(12, 11, 27, 13, wood)
	c.line(41, 12, 41, 44, 2.5, wood)
	c.lantern(39, 23, 0.5)
}

func gardenerIcon(c *canvas) {
	c.giant(24, 28)
	c.smile(24, 36, 6, false)
	c.ellipse(24, 18, 21, 5, qStraw)
	c.ellipse(24, 20, 19, 3, qStrawDark)
	c.poly(qStraw, 13, 17, 15, 9, 33, 9, 35, 17)
	c.rect(14, 14, 34, 16, leafDark)
	for _, f := range [][3]float64{{11, 13, 0}, {19, 8, 1}, {28, 7, 0}, {37, 13, 1}} {
		col := uint8(qPetalLit)
		if f[2] == 1 {
			col = white
		}
		c.disc(f[0], f[1], 3.4, col)
		c.disc(f[0], f[1], 1.3, gold)
	}
	// One finger to the lips: plants gossip.
	c.line(31, 42, 26, 37, 3.5, qSkin)
}

func stairLantern(c *canvas) {
	c.poly(qStone, 3, 44, 3, 38, 13, 38, 13, 32, 23, 32, 23, 26, 33, 26, 33, 44)
	c.poly(qStoneLit, 3, 38, 13, 38, 13, 40, 3, 40)
	c.poly(qStoneLit, 13, 32, 23, 32, 23, 34, 13, 34)
	c.poly(qStoneLit, 23, 26, 33, 26, 33, 28, 23, 28)
	c.line(38, 24, 38, 44, 3, qIron)
	c.lantern(37, 15, 0.72)
	c.arrowHead(17, 7, 1, -1, 10, gold)
	c.line(6, 18, 13, 11, 3, gold)
}

func brazierCold(c *canvas) {
	c.poly(qStone, 18, 28, 30, 28, 32, 40, 16, 40)
	c.rect(12, 39, 35, 43, qStoneDark)
	c.poly(qIron, 5, 14, 43, 14, 34, 29, 14, 29)
	c.poly(qIronLit, 7, 16, 14, 16, 18, 27, 14, 27)
	c.ellipse(24, 14, 20, 5, qIronLit)
	c.ellipse(24, 14, 17, 3.4, qSoot)
	c.line(18, 14, 29, 12, 3, wood)
	// One thin curl of smoke: nobody home.
	c.line(26, 9, 23, 6, 2, smokeLit)
	c.line(23, 6, 26, 3, 2, smokeLit)
}

func crackedWall(c *canvas) {
	c.rect(4, 6, 43, 42, qStoneDark)
	for r := 0; r < 4; r++ {
		y := 7 + r*9
		for x := 5 - (r%2)*7; x < 43; x += 14 {
			c.rect(max(x, 5), y, min(x+12, 42), y+7, qStone)
			c.rect(max(x, 5), y, min(x+12, 42), y, qStoneLit)
		}
	}
	for _, l := range [][4]float64{{25, 7, 21, 16}, {21, 16, 27, 23}, {27, 23, 21, 31}, {21, 31, 25, 41}, {21, 16, 12, 20}, {27, 23, 37, 19}, {21, 31, 12, 35}} {
		c.line(l[0], l[1], l[2], l[3], 2.6, qSoot)
	}
	c.disc(25, 24, 5, qSoot)
	c.disc(25, 24, 3.4, qPetal)
	c.disc(25, 24, 1.4, goldLight)
}

// blueFlower is one of the Gardener's: k is 0 for a sun, 1 a moon, 2 a drop.
func (c *canvas) blueFlower(x, y, r float64, k int) {
	switch k {
	case 0:
		for a := 0.0; a < 360; a += 45 {
			px, py := polar(x, y, r, a)
			c.line(x, y, px, py, r*0.4, qPetal)
		}
		c.disc(x, y, r*0.68, qPetal)
	case 1:
		c.fill(qPetal, func(px, py float64) bool {
			return (px-x)*(px-x)+(py-y)*(py-y) <= r*r && (px-x-r*0.6)*(px-x-r*0.6)+(py-y+r*0.4)*(py-y+r*0.4) > r*r*0.55
		})
	case 2:
		c.disc(x, y+r*0.2, r*0.8, qPetal)
		c.poly(qPetal, x, y-r*1.3, x+r*0.72, y, x-r*0.72, y)
	}
}

func towerFlower(c *canvas) {
	c.rect(15, 14, 32, 43, qStone)
	c.rect(27, 14, 32, 43, qStoneDark)
	for x := 13; x <= 31; x += 7 {
		c.rect(x, 9, x+3, 14, qStoneLit)
	}
	c.rect(13, 13, 34, 16, qStoneLit)
	c.rect(21, 34, 26, 43, wood)
	c.rect(22, 22, 25, 27, amber)
	c.line(34, 24, 38, 20, 2, leafDark)
	c.blueFlower(37, 12, 7.5, 0)
	c.disc(37, 12, 2.6, qPetalLit)
	c.poly(gold, 8, 18, 13, 25, 10, 25, 10, 38, 6, 38, 6, 25, 3, 25)
}

func sproutlingFlower(c *canvas) {
	c.sprout(24, 32, 10)
	c.rect(10, 10, 38, 19, clear)
	c.line(24, 18, 24, 23, 2, leafDark)
	c.blueFlower(24, 13, 9, 2)
	c.smile(24, 37, 4, false)
	c.line(7, 41, 12, 41, 2, dustLit)
	c.line(4, 35, 10, 35, 2, dustLit)
	c.line(36, 41, 41, 41, 2, dustLit)
}

func flowerBeds(c *canvas) {
	for i := 0; i < 3; i++ {
		x := 9 + float64(i)*15
		c.rect(int(x)-6, 29, int(x)+6, 42, qStone)
		c.rect(int(x)-6, 27, int(x)+6, 29, qStoneLit)
		c.line(x, 18, x, 26, 2, leafDark)
		c.blueFlower(x, 13, 6.5, i)
	}
	// The same shapes, carved.
	c.disc(9, 36, 2.6, cream)
	for _, d := range [][2]int{{-4, 0}, {4, 0}, {0, -4}, {0, 4}} {
		c.px(9+d[0], 36+d[1], cream)
	}
	c.disc(24, 36, 4.2, cream)
	c.disc(26, 34.5, 3.4, qStone)
	c.disc(39, 37, 3, cream)
	c.poly(cream, 39, 31, 42, 36, 36, 36)
}

func waterWheel(c *canvas) {
	c.rect(3, 34, 44, 42, qStoneDark)
	c.rect(3, 34, 24, 38, sky)
	c.rect(6, 35, 14, 35, skyLight)
	c.rect(25, 34, 44, 38, qBark)
	c.line(24, 24, 24, 36, 3, qIron)
	c.band(24, 19, 14, 11, 3.5, 0, 0, qRed)
	c.line(13, 19, 35, 19, 2.5, woodLit)
	c.line(24, 10, 24, 28, 2.5, woodLit)
	c.disc(24, 19, 3.5, gold)
	c.band(24, 20, 20, 15, 3, 195, 262, gold)
	c.arrowHead(30, 6.5, 1, 0.05, 9, gold)
}

func (c *canvas) weed(brow bool) {
	for _, l := range [][4]float64{{24, 14, 11, 6}, {24, 14, 18, 3}, {24, 14, 30, 3}, {24, 14, 37, 7}} {
		c.line(l[0], l[1], l[2], l[3], 5, leafDark)
	}
	c.line(24, 14, 24, 5, 4, leaf)
	c.ellipse(24, 23, 16, 13, leaf)
	c.ellipse(20, 18, 8, 5, leafLight)
	for _, x := range []int{14, 27} {
		c.rect(x, 18, x+6, 24, white)
		c.rect(x+2, 20, x+4, 24, qSoot)
	}
}

func rudeWeed(c *canvas) {
	c.weed(true)
	c.line(12, 15, 21, 20, 3, wood)
	c.line(36, 15, 27, 20, 3, wood)
	c.smile(24, 29, 12, true)
	c.rect(20, 28, 28, 28, qSoot)
	// Arms folded.
	c.line(8, 36, 36, 41, 5, leafDark)
	c.line(40, 36, 12, 41, 5, leafLight)
	c.disc(12, 41, 3, leafLight)
	c.disc(36, 41, 3, leaf)
}

func rudeWeedSmile(c *canvas) {
	c.weed(false)
	c.line(12, 14, 20, 13, 2.5, wood)
	c.line(36, 14, 28, 13, 2.5, wood)
	c.smile(24, 30, 12, false)
	c.rect(20, 31, 28, 31, qSoot)
	c.disc(12, 28, 2, qPink)
	c.disc(36, 28, 2, qPink)
	// A cup of tea, held with great care.
	c.poly(cream, 17, 35, 31, 35, 29, 44, 19, 44)
	c.ellipse(24, 35, 7, 2, woodLit)
	c.band(32, 39, 4, 3.5, 1.6, 270, 90, cream)
	c.disc(16, 40, 2.6, leafDark)
}

func seatTaken(c *canvas) {
	// A tall chair, somebody large in it, and supper.
	c.rect(10, 8, 37, 34, wood)
	c.rect(12, 10, 35, 32, qRed)
	c.disc(10, 7, 2.5, gold)
	c.disc(37, 7, 2.5, gold)
	c.ellipse(24, 32, 12, 8, gold)
	c.disc(24, 19, 8, qSkin)
	c.ellipse(24, 12, 9, 3, goldDark)
	c.band(20.5, 18, 2.6, 2.2, 1.3, 180, 0, qSoot)
	c.band(27.5, 18, 2.6, 2.2, 1.3, 180, 0, qSoot)
	c.smile(24, 23, 6, false)
	c.rect(4, 34, 43, 38, woodLit)
	c.rect(7, 39, 10, 44, wood)
	c.rect(37, 39, 40, 44, wood)
	c.poly(cream, 18, 30, 30, 30, 28, 34, 20, 34)
	c.rect(9, 28, 11, 33, cream)
	c.fire(10, 27, 4, 7)
}
