package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Stone Wand looks (#469, docs/storyboards/stone-wand.md): bricks you
// can count, laid row by row with golden mortar. The gold says that they are
// magic and will not stay. Nothing here is a block of the land.

// Its skills' places.
const (
	wandUp = 1 + iota
	wandWall
	wandStones
	wandTeeth
	wandTower
)

var _ = lookAs(weaponLook{
	of:    progress.StoneWand,
	tag:   "Build & Topple · Far Away",
	about: "It is one brick short. So is every tower it builds!",
	make:  func(_ figure.Grown, upload bool) weaponMade { return weaponMade{main: figure.StoneWandItem(upload)} },
	shot:  "wand_brick",
	skills: map[string]skillLook{
		"up_you_go":       {burst: "wand_up"},
		"little_wall":     {burst: "wand_wall"},
		"stepping_stones": {burst: "wand_stones"},
		"stone_teeth":     {burst: "wand_teeth"},
		"one_brick_short": {burst: "wand_crash"},
	},
	drawShot: drawBrickShot,
	drawSpot: drawWandSpot,
	drawLaid: drawWandLaid,
	aims:     wandAims,
	hears:    wandHears,
	show:     showWand,
	sounds: weaponSounds{
		onHurt: map[string]bool{"up_you_go": false, "one_brick_short": false},
		spot:   wandHeard,
		laid:   wandLaidHeard,
	},
})

// wandHeard: what comes out of the ground is heard from its dust and goes with
// the stone itself, and a tower is heard as it waits, as its last brick is
// pulled, as each piece lands and as its heap goes.
func wandHeard(stem string, s spotLook, m moments) moments {
	switch s.skill {
	case wandUp, wandWall:
		if s.tw.follow {
			return moments{} // a keeper it threw
		}
		return moments{begins: m.begins}
	case wandStones:
		return moments{} // each stone is heard
	case wandTower:
		switch {
		case s.patch:
			return moments{begins: stem + "_hit"}
		case s.length > 0:
			return moments{begins: stem + "_pull", ends: stem + "_end"}
		}
		return moments{goes: stem + "_loop"}
	}
	return m
}

func wandLaidHeard(stem string, e proto.Laid) moments {
	if e.Skill == wandStones {
		return moments{stem + "_hit", stem + "_loop", stem + "_end"}
	}
	return moments{ends: stem + "_end"}
}

var (
	brickRed  = rl.NewColor(0xB0, 0x59, 0x3D, 255)
	brickLit  = rl.NewColor(0xC6, 0x6F, 0x4E, 255)
	brickDark = rl.NewColor(0x93, 0x45, 0x2F, 255)
	palest    = rl.NewColor(0xEF, 0xE6, 0xD4, 255)
	paleStone = rl.NewColor(0xD6, 0xCB, 0xB6, 255)
	paleShade = rl.NewColor(0xC2, 0xB6, 0x9F, 255)
)

// brickHue gives the colour of a brick: always the same for its number.
func brickHue(n int) rl.Color {
	return [5]rl.Color{brickRed, brickLit, brickRed, brickDark, paleStone}[int(5*emberScatter(n, 3.1))%5]
}

// wandAims shows the ground of a tower and of the steps while they are aimed.
func wandAims(g *game, s *combat.Skill, add func(combat.Area)) {
	if a, ok := combat.WandGround(s, g.player.Pos, g.aimYaw()); ok {
		add(a)
	}
}

// wandHears throws the player's own body when the server says that they were
// on a Catapult.
func wandHears(g *game, e proto.Event) bool {
	s, ok := e.(proto.Spot)
	if !ok || s.Follow != me || s.Family != progress.StoneWand || twistID(s.Family, s.Twist) != "catapult" || !finite(s.Yaw) || g.flying || g.downed() {
		return false
	}
	if c, ok := combat.Own[combat.WandCatapult](wandTwisted(progress.Twists{Picks: [progress.Perks]uint8{1}}, wandUp)); ok {
		g.stepping = combat.MoveStep(c.Throw(), s.Yaw)
	}
	return false
}

func wandTwisted(tw progress.Twists, n int) *combat.Skill {
	return combat.Of(progress.StoneWand).Twisted(tw).Pick(n)
}

// course is where a row of bricks is: its middle, and the ways ahead, to the
// right and up, which lean as a tower does.
type course struct{ at, ahead, right, up [3]float64 }

func courseAt(at [3]float64, yaw float64) course {
	sin, cos := math.Sincos(yaw)
	return course{at, [3]float64{cos, 0, sin}, [3]float64{-sin, 0, cos}, [3]float64{0, 1, 0}}
}

// p gives a place so far ahead, right and up of its middle.
func (c course) p(a, r, u float64) [3]float64 {
	for i := range c.at {
		c.at[i] += a*c.ahead[i] + r*c.right[i] + u*c.up[i]
	}
	return c.at
}

// moved is the course so far on.
func (c course) moved(a, r, u float64) course { c.at = c.p(a, r, u); return c }

// leans tips it ahead by an angle.
func (c course) leans(by float64) course {
	sin, cos := math.Sincos(by)
	was := c
	for i := range c.at {
		c.up[i] = was.up[i]*cos + was.ahead[i]*sin
		c.ahead[i] = was.ahead[i]*cos - was.up[i]*sin
	}
	return c
}

// turns turns it about its own up.
func (c course) turns(by float64) course {
	sin, cos := math.Sincos(by)
	was := c
	for i := range c.at {
		c.ahead[i] = was.ahead[i]*cos + was.right[i]*sin
		c.right[i] = was.right[i]*cos - was.ahead[i]*sin
	}
	return c
}

// stone draws a box round the course's middle, so long, wide and high.
func (c course) stone(long, wide, high float64, col rl.Color) {
	a, r, u := long/2, wide/2, high/2
	k := func(x, y, z float64) rl.Vector3 { return v3(c.p(x*a, y*r, z*u)) }
	top, side, end := col, shaded(col, 0.86), shaded(col, 0.76)
	quad(k(-1, -1, 1), k(1, -1, 1), k(1, 1, 1), k(-1, 1, 1), top)
	quad(k(-1, -1, -1), k(1, -1, -1), k(1, 1, -1), k(-1, 1, -1), end)
	quad(k(-1, -1, -1), k(1, -1, -1), k(1, -1, 1), k(-1, -1, 1), side)
	quad(k(-1, 1, -1), k(1, 1, -1), k(1, 1, 1), k(-1, 1, 1), side)
	quad(k(1, -1, -1), k(1, 1, -1), k(1, 1, 1), k(1, -1, 1), end)
	quad(k(-1, -1, -1), k(-1, 1, -1), k(-1, 1, 1), k(-1, -1, 1), end)
}

// wandStack is a square tower, row by row.
type wandStack struct {
	at    [3]float64
	yaw   float64
	side  float64
	rows  float64 // how many stand; a part of one is a row that lands
	bend  float64 // how far its top has gone over, in radians
	bow   float64 // under 1 its foot turns first, over 1 its top does
	loose float64 // how far bricks shake out near the top
	short bool    // its last brick is out: a hole low on the near side
	crown bool
	ends  bool // it goes soon
	seed  int
}

const rowHigh = 0.5

// draw draws it, and gives where its top is.
func (w wandStack) draw() course {
	c := courseAt(w.at, w.yaw)
	n := max(1, int(math.Round(w.side/0.8)))
	long := w.side / float64(n)
	whole := int(math.Ceil(w.rows - 1e-6))
	mortar := friendGold
	if w.ends {
		mortar = partCream
	}
	for y := range whole {
		share := func(i int) float64 { return math.Pow(float64(i)/max(1, w.rows), w.bow) }
		if w.bend != 0 {
			c = c.leans(w.bend * (share(y+1) - share(y)))
		}
		row := c.moved(0, 0, rowHigh/2)
		if drop := float64(y+1) - w.rows; drop > 0 {
			row = row.moved(0, 0, 1.2*drop) // it comes down on the others
		}
		if !w.short || y != 1 {
			row.stone(w.side-0.14, w.side-0.14, rowHigh*1.01, mortar)
		} else {
			row.moved(0.25, 0, 0).stone(w.side-0.64, w.side-0.14, rowHigh*1.01, mortar)
		}
		out := w.loose * float64(y) / max(1, w.rows)
		for f := range 4 {
			face := row.turns(float64(f) * math.Pi / 2)
			for i := range n {
				if w.short && y == 1 && f == 2 && i == n/2 {
					continue
				}
				id := w.seed + y*41 + f*7 + i
				along := (float64(i)+0.5)*long - w.side/2
				if y%2 == 1 { // each row half a brick on from the last
					along += long / 2
					if i == n-1 {
						along = -w.side/2 + long/4
						face.moved(w.side/2-0.13, w.side/2-long/4, 0).stone(0.3, long/2-0.06, rowHigh-0.07, brickHue(id+3))
						face.moved(w.side/2-0.13, along, 0).stone(0.3, long/2-0.06, rowHigh-0.07, brickHue(id))
						continue
					}
				}
				b := face.moved(w.side/2-0.13+out*emberScatter(id, 1), along+out*(emberScatter(id, 2)-0.5), out*(emberScatter(id, 4)-0.3))
				if out > 0.05 {
					b = b.leans(out * (emberScatter(id, 5) - 0.5)).turns(out * (emberScatter(id, 6) - 0.5))
				}
				b.stone(0.3, long-0.06, rowHigh-0.07, brickHue(id))
			}
		}
		c = c.moved(0, 0, rowHigh)
	}
	if w.crown && whole > 0 {
		at := w.side/2 - 0.22
		for _, a := range []float64{-at, at} {
			for _, r := range []float64{-at, at} {
				c.moved(a, r, 0.2).stone(0.44, 0.44, 0.4, paleStone)
			}
		}
	}
	return c
}

// wandAge gives a spot's age, or the moment that shows it best with reduced
// motion.
func wandAge(s spotLook, still float64) float64 {
	if s.still {
		return still
	}
	return s.age
}

// smooth goes from 0 to 1 as u does, gently at both ends.
func smoothly(u float64) float64 { u = max(0, min(1, u)); return u * u * (3 - 2*u) }

// drawBrickShot draws the basic attack: one brick that turns over and over.
func drawBrickShot(s shotLook) bool {
	if s.skill != 0 {
		return false
	}
	if s.stopped >= 0 {
		return true // its effect has the chips
	}
	c := courseAt(s.at, math.Atan2(s.dir[2], s.dir[0])).leans(s.gone * 1.1)
	c.stone(0.46, 0.8, 0.4, brickLit)
	c.stone(0.5, 0.12, 0.43, friendGold)
	return true
}

// drawWandSpot draws one of the wand's spots.
func drawWandSpot(s spotLook) bool {
	if s.aimed || s.mix != "" {
		return false
	}
	switch s.skill {
	case wandUp:
		if s.look == "catapult" && !s.tw.follow {
			drawCatapult(s)
		} else if !s.tw.follow {
			drawRingBand(s.at, s.radius-0.06, s.radius+0.06, friendGold)
		}
	case wandWall:
		if s.look == "shove" && s.life > 1 {
			drawFlop(s)
		} else {
			return false
		}
	case wandStones:
		if s.length > 0 {
			drawStrip(s)
		} else {
			drawBonk(s)
		}
	case wandTeeth:
		if s.patch { // the wave itself is not seen
			drawTeeth(s)
		}
	case wandTower:
		switch {
		case s.patch: // where it lands: its effect
		case s.length > 0:
			drawTopple(s)
		default:
			drawTowers(s)
		}
	default:
		return false
	}
	return true
}

// catapultBack is how far the spoon bends back, and catapultFlick when it
// flicks, in seconds, as the keepers on it are thrown (after_s).
const (
	catapultBack  = 0.6
	catapultFlick = 0.35
)

func drawCatapult(s spotLook) {
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, friendGold)
	t := wandAge(s, catapultFlick+0.1)
	bend := -catapultBack * smoothly(t/(catapultFlick*0.8))
	if t > catapultFlick {
		u := t - catapultFlick
		bend = -catapultBack + (catapultBack+0.75)*smoothly(u/0.1) - 0.35*smoothly((u-0.1)/0.3) // and it wobbles home
	}
	rows := 5 * min(1, t/0.12)
	if !s.still && s.life > 0 {
		rows = min(rows, 5*(s.life-s.age)/0.25)
	}
	if rows <= 0 {
		return
	}
	solidly(func() {
		top := wandStack{at: s.at, yaw: s.yaw, side: s.radius * 1.5, rows: rows, bend: bend, bow: 1.4, seed: 11}.draw()
		top.moved(0, 0, 0.06).stone(s.radius*1.5+0.1, s.radius*1.5+0.1, 0.12, friendGold)
	})
}

// drawFlop draws a wall that falls flat on the strip before it, and lies
// there.
func drawFlop(s spotLook) {
	drawStrip(s)
	t := wandAge(s, 1)
	tip := math.Pi / 2 * min(1, (t/0.22)*(t/0.22))
	sink := 0.0
	if !s.still {
		sink = 0.7 * max(0, 1-(s.life-s.age)/0.5)
	}
	solidly(func() {
		c := courseAt(up(s.at, 0.3*math.Sin(tip)-sink), s.yaw).leans(tip)
		drawBricks(c, s.width, 5, 0.6, "", friendGold, 1)
	})
}

// drawBricks draws a wall that stands on a course: rows of so many bricks
// across, with a gap for a window.
func drawBricks(c course, wide, rows, deep float64, look string, mortar rl.Color, seed int) {
	const high, long = 0.4, 0.8
	for y := range int(math.Ceil(rows - 1e-6)) {
		row := c.moved(0, 0, (float64(y)+0.5)*high)
		if drop := float64(y+1) - rows; drop > 0 {
			row = row.moved(0, 0, drop)
		}
		off := 0.0
		if y%2 == 1 {
			off = long / 2
		}
		gap := 0.0
		if look == "window" && y >= 3 && y <= 5 {
			gap = 0.7 // bricks left out on purpose
		}
		i := 0
		for from := -wide/2 - off; from < wide/2-1e-6; from, i = from+long, i+1 {
			a, b := max(from, -wide/2), min(from+long, wide/2)
			for _, p := range [][2]float64{{a, min(b, -gap)}, {max(a, gap), b}} {
				if gap == 0 {
					p = [2]float64{a, b}
				}
				if p[1]-p[0] < 0.08 {
					continue
				}
				mid, w := (p[0]+p[1])/2, p[1]-p[0]
				col := brickHue(seed + y*13 + i)
				if col == paleStone {
					col = brickRed
				}
				if y < 2 && i < 2-y {
					col = paleStone // a stone or two at the bottom corner
				}
				row.moved(0, mid, 0).stone(deep, w-0.06, high-0.06, col)
				row.moved(0, mid, 0).stone(deep-0.1, w+0.02, high+0.01, mortar)
				if gap == 0 {
					break
				}
			}
		}
	}
}

// drawStoneStep draws a stone of the stairs: pale or brick, gold beneath.
func drawStoneStep(c course, long, wide, thick float64, n int) {
	col := paleStone
	if n%2 == 1 {
		col = brickLit
	}
	c.stone(long-0.08, wide, thick, col)
	c.moved(0, 0, -thick/2-0.04).stone(long-0.2, wide-0.12, 0.09, friendGold)
}

// drawBonk draws a stone that drops, and the ring where it lands.
func drawBonk(s spotLook) {
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, friendGold)
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 40))
	t := wandAge(s, 0.12)
	high := max(0, s.inner-16*t*t) // the server's wandStoneFall
	flat := 1.0
	if !s.still {
		flat = min(1, (s.life-s.age)/0.2)
	}
	solidly(func() {
		c := courseAt(up(s.at, high+0.18), s.yaw)
		if high > 0 {
			c = c.leans(0.5 * min(1, t/0.3))
		}
		if flat > 0 {
			drawStoneStep(c, 1.33*flat, 1.5*flat, 0.35*flat, s.id)
		}
	})
}

// drawTooth draws one blunt stone, stepped, on a golden foot. Up is how much
// of it is out of the ground.
func drawTooth(c course, high, wide, up float64) {
	if up <= 0.01 {
		return
	}
	c.moved(0, 0, 0.05).stone(wide*1.25, wide*1.25, 0.1, friendGold)
	c = c.moved(0, 0, -high*(1-up))
	for _, b := range []struct {
		lo, hi, w float64
		col       rl.Color
	}{{0, 0.6, 1, paleShade}, {0.6, 0.86, 0.82, paleStone}, {0.86, 1, 0.55, palest}} {
		lo := max(b.lo, 1-up) // what is under the ground is not drawn
		if b.hi > lo {
			c.moved(0, 0, high*(lo+b.hi)/2).stone(wide*b.w, wide*b.w, high*(b.hi-lo), b.col)
		}
	}
}

// teethRun is how fast the teeth come up one after the other, in blocks a
// second: the wave's own speed.
const teethRun = 20.0

func drawTeeth(s spotLook) {
	if s.length == 0 { // Round the Table: the teeth are its fence
		drawRingBand(s.at, s.inner-0.05, s.inner+0.05, friendGold)
		drawRingBand(s.at, s.radius-0.05, s.radius+0.05, friendGold)
		return
	}
	drawStrip(s)
	t := wandAge(s, 0.7)
	// How far tooth i of n is up: a quick pop, and down again, last one first.
	out := func(i, n int) float64 {
		u := (t - (float64(i)+0.3)*s.length/float64(n)/teethRun) / 0.09
		if s.still {
			return 1
		}
		pop := max(0, min(1, u))
		if u > 1 && u < 2 {
			pop = 1 + 0.12*math.Sin(math.Pi*(u-1))
		}
		left := s.life - s.age - 0.06*float64(i)
		return min(pop, max(0, left/0.2))
	}
	solidly(func() {
		if s.look == "big_bite" {
			const n = 5
			shut := smoothly((t - 0.2) / 0.16)
			for i := range n {
				along := (float64(i) + 0.5) * s.length / n
				for _, side := range []float64{-1, 1} {
					at := bearing(s.at, s.yaw)
					p := at.p(along, side*(s.width/2+0.15-0.35*shut), 0)
					// It leans in to the middle: its "ahead" is across the strip.
					c := courseAt([3]float64{float64(p.X), float64(p.Y), float64(p.Z)}, s.yaw-side*math.Pi/2).leans(-0.18 + 0.62*shut)
					drawTooth(c, 1.7, 0.95, min(1, out(i, n)))
				}
			}
			return
		}
		const n = 5
		for i := range n {
			p := bearing(s.at, s.yaw).p((float64(i)+0.5)*s.length/n, 0, 0)
			c := courseAt([3]float64{float64(p.X), float64(p.Y), float64(p.Z)}, s.yaw).leans(0.12)
			drawTooth(c, 0.95+0.36*float64(i), 1.0+0.12*float64(i), out(i, n))
		}
	})
}

// wandRow gives the towers of a use: how many there are, where each stands
// along the way they fall, and how many rows it has.
func wandRow(look string) []struct{ along, rows, side float64 } {
	if look == "domino_day" {
		return []struct{ along, rows, side float64 }{{0, 9, 1.8}, {14.0 / 3, 11, 2}, {28.0 / 3, 13, 2.2}}
	}
	return []struct{ along, rows, side float64 }{{0, 14, 1.7}}
}

// towerPart gives the numbers of the tower as this game has them.
func towerPart(look string) combat.WandTower {
	var tw progress.Twists
	if look == "domino_day" {
		tw.Mastery = 1
	}
	w, _ := combat.Own[combat.WandTower](wandTwisted(tw, wandTower))
	return w
}

// drawTowers draws the towers as they build themselves and wait.
func drawTowers(s spotLook) {
	w := towerPart(s.look)
	t := wandAge(s, 9)
	u := min(1, t/max(0.1, w.Builds))
	f := bearing(s.at, s.yaw)
	soon := !s.still && s.life-s.age < endingTime && math.Mod(s.age, 0.25) < 0.125
	drawRingBand(s.at, 0.95, 1.05, faint(friendGold, 200))
	solidly(func() {
		for i, o := range wandRow(s.look) {
			at := f.p(o.along, 0, 0)
			rows := max(0, min(1, u*1.25-0.12*float64(i))) * o.rows
			if rows <= 0 {
				continue
			}
			foot := [3]float64{float64(at.X), float64(at.Y), float64(at.Z)}
			wandStack{at: foot, yaw: s.yaw, side: o.side, rows: rows, bow: 1, crown: u >= 1, ends: soon, seed: 5 + 100*i}.draw()
			// The next bricks fly in from the keeper's side.
			for j := range 5 {
				if v := math.Mod(4*u+0.2*float64(j), 1); u < 1 {
					a := s.yaw + math.Pi + 1.6*(emberScatter(j, 7)-0.5)
					c := courseAt(up(round(foot, a, 2.6*(1-v)), rows*rowHigh*(0.4+0.6*v)+1.1*math.Sin(math.Pi*v)), a).leans(5 * v)
					c.stone(0.36, 0.72, 0.36, brickHue(j+9))
				}
			}
		}
	})
}

// fallsOver gives how far a tower has gone over, in quarter turns, at a time
// since its brick was pulled: it holds still, leans slowly, then goes.
func fallsOver(t, falls float64) float64 {
	u := max(0, min(1, (t-0.4*falls)/(0.6*falls)))
	return 0.05*min(1, t/(0.4*falls)) + 0.98*u*u*u
}

// drawTopple draws the towers that fall, each on its own piece of the strip,
// and the heaps they leave, which sink from the top.
func drawTopple(s spotLook) {
	drawStrip(s)
	w := towerPart(s.look)
	row := wandRow(s.look)
	f := bearing(s.at, s.yaw)
	t := wandAge(s, w.Falls*0.93)
	solidly(func() {
		for i, o := range row {
			p := f.p(o.along, 0, 0)
			foot := [3]float64{float64(p.X), float64(p.Y), float64(p.Z)}
			mine := t - w.Every*float64(i)
			if mine < w.Falls {
				over := fallsOver(mine, w.Falls)
				wandStack{at: foot, yaw: s.yaw, side: o.side, rows: o.rows, bend: over * math.Pi / 2, bow: 0.55, loose: 0.55 * over * over, short: i == 0, crown: true, seed: 5 + 100*i}.draw()
				continue
			}
			lain := mine - w.Falls
			left := 1.0
			if !s.still {
				left = max(0, min(1, (s.life-s.age)/0.6))
			}
			long := s.length / float64(len(row))
			drawHeap(foot, s.yaw, long, s.width, lain, left, 40*i+3)
		}
		if t < w.Falls+0.4 { // the last brick comes out on the near side
			out := smoothly(t / 0.18)
			c := courseAt(up(s.at, 0.75), s.yaw+math.Pi).moved(row[0].side/2+0.2+0.9*out, 0, -0.45*max(0, t-0.2))
			c.stone(0.6, 0.72, 0.42, brickLit)
		}
	})
}

// drawHeap draws the bricks that lie about after a fall: they bounce once,
// lie still, and the top ones go first.
func drawHeap(at [3]float64, yaw, long, wide, lain, left float64, seed int) {
	f := bearing(at, yaw)
	n := int(4.2 * long)
	hop := 0.0
	if lain < 0.35 {
		hop = math.Sin(math.Pi * lain / 0.35)
	}
	for i := range n {
		id := seed + i
		layer := float64(i % 3)
		size := max(0, min(1, left*3-(2-(2-layer)))) // the top layer first
		if size <= 0 {
			continue
		}
		in := 1 - 0.28*layer
		p := f.p(long*(0.5+in*(emberScatter(id, 1)-0.5)), in*(wide-0.7)*(emberScatter(id, 2)-0.5), 0.18+0.33*layer+hop*(0.3+0.9*emberScatter(id, 3)))
		c := courseAt([3]float64{float64(p.X), float64(p.Y), float64(p.Z)}, 6.28*emberScatter(id, 4)).leans(hop * 1.5 * (emberScatter(id, 5) - 0.5))
		c.stone(0.42*size, 0.8*size, 0.36*size, brickHue(id))
	}
	if left > 0.5 {
		for i := range 5 { // the golden mortar goes last to dust
			ball(up(round(at, yaw+0.5*(emberScatter(seed+i, 6)-0.5), long*(0.2+0.7*emberScatter(seed+i, 7))), 0.75+0.3*emberScatter(seed+i, 8)), 0.07, friendGold)
		}
	}
}

// drawWandLaid draws the things that stand: the pillar, the walls, the
// stones and the fence of teeth.
func drawWandLaid(l laidLook, now float64) bool {
	mortar := friendGold
	ends := l.ending && (now == 0 || math.Mod(now, 0.25) < 0.125)
	if ends {
		mortar = partCream
	}
	share := l.up / max(1e-6, l.size[1])
	c := courseAt(l.at, l.yaw)
	switch l.skill {
	case wandUp:
		if l.look == "catapult" {
			return true // its spot bends
		}
		side := l.size[0] * 0.9 // a square that the body's circle fits
		wandStack{at: l.at, yaw: 0, side: side, rows: share * l.size[1] / rowHigh, bow: 1, ends: ends, crown: l.look == "lookout" && share == 1, seed: l.id % 97}.draw()
		courseAt(up(l.at, l.up+0.01), 0).stone(side-0.5, side-0.5, 0.05, mortar)
	case wandWall:
		drawBricks(c, l.size[0], share*l.size[1]/0.4, l.size[2], l.look, mortar, l.id%97)
	case wandStones:
		drawStoneStep(c.moved(0, 0, l.size[1]/2), l.size[2]*share, l.size[0]*share, l.size[1], l.id)
	case wandTeeth:
		drawTooth(c, l.size[1], min(l.size[0], l.size[2])*0.72, share)
	default:
		return false
	}
	return true
}

// showWand stages a skill for a picture: -skill-fx little-wall, or
// twist-window.
func showWand(g *game, s *combat.Skill, place int) bool {
	yaw := g.turned + 0.5 // to one side, or the keeper stands before it
	sin, cos := math.Sincos(yaw)
	now := g.sclock.server(g.now())
	at := func(d, right float64) [3]float64 {
		return [3]float64{g.player.Pos[0] + d*cos - right*sin, g.player.Pos[1], g.player.Pos[2] + d*sin + right*cos}
	}
	look := 0
	if s.Twist.Choice != 0 {
		look = proto.TwistLook(s.Twist.At, s.Twist.Choice)
	}
	id := twistID(progress.StoneWand, look)
	n := 1<<30 + 700
	spot := func(a combat.Area, patch bool, inner, ago, lasts float64) {
		n++
		g.learnSpot(proto.Spot{ID: n, Who: me, Family: progress.StoneWand, Skill: place, Twist: look, At: a.At, Radius: a.Radius, Length: a.Length, Width: a.Width,
			Yaw: yaw, Inner: a.Inner + inner, Form: a.Form, Patch: patch, From: now - ago, Until: now - ago + lasts})
	}
	laid := func(what int, at [3]float64, size [3]float64, way float64) {
		n++
		g.learnLaid(proto.Laid{ID: n, Who: me, What: what, Type: progress.StoneWand, Skill: place, Twist: look, Pos: at, Yaw: way, Size: size, From: now - 1, Until: now + 9})
		if l := g.parts.laid[n]; l != nil {
			l.heard = now - 1
		}
	}
	foe := func(d, right, high float64) {
		n++
		p := at(d, right)
		p[1] += high
		g.sees(proto.Thing{ID: n, Kind: proto.Sproutling, Pos: p, Yaw: yaw + math.Pi, Health: 60, Most: 60})
	}
	circle := func(at [3]float64, r float64) combat.Area {
		return combat.Area{Form: combat.Circle, At: at, Radius: r}
	}
	g.showClip(s, place, s.Act.HitTime()+0.1)
	now = g.sclock.server(g.now())
	switch s.ID {
	case "up_you_go":
		r := s.Raise
		if id == "catapult" {
			foe(8.5, 0, 3)
			spot(circle(at(5.5, 0), r.Radius), true, 0, catapultFlick+0.1, r.Seconds)
			break
		}
		foe(5.5, 0, r.Height)
		spot(circle(at(5.5, 0), r.Radius), true, 0, 0.1, 0.35)
		laid(proto.LaidPillar, at(5.5, 0), [3]float64{2 * r.Radius, r.Height, 2 * r.Radius}, 0)
	case "little_wall":
		r := s.Raise
		foe(6, 0.6, 0)
		if id == "shove" {
			spot(combat.Area{Form: combat.Strip, At: at(5.2, 0), Length: 2, Width: r.Width}, true, 0, 0.13, 2)
			break
		}
		laid(proto.LaidWall, at(r.Ahead, 0), [3]float64{r.Width, r.Height, r.Depth}, yaw)
	case "stepping_stones":
		d, _ := combat.Own[combat.WandSteps](s)
		if d.Follow {
			for i := range 7 {
				laid(proto.LaidWall, up(at(-2.5+1.25*float64(i), 0), -0.05), [3]float64{1.7, 0.35, 1.7}, yaw)
			}
			break
		}
		long := d.Length / float64(d.Count)
		for i := range d.Count {
			p := at(1+long*(float64(i)+0.5), 0)
			if high := d.High * float64(i+1) / float64(d.Count); d.Drop > 0 && i == 2 {
				foe(1+long*2.5, 0.2, 0)
				spot(circle(p, 1.2), true, high, 0.08, 1)
			} else {
				laid(proto.LaidWall, up(p, high-0.35), [3]float64{d.Width, 0.35, long}, yaw)
			}
		}
	case "stone_teeth":
		d, _ := combat.Own[combat.WandTeeth](s)
		if r := s.Raise; r != nil {
			foe(4.2, 0.5, 0)
			spot(r.Ground(at(0, 0), yaw), true, 0, 0.1, 0.35)
			for i := range 11 {
				a := 2 * math.Pi * float64(i) / 11
				laid(proto.LaidWall, round(at(0, 0), a, r.Radius), [3]float64{1.7, r.Height, r.Depth}, a)
			}
			break
		}
		foe(4.4, 0, 0.8*float64(1-min(1, len(id))))
		spot(combat.Area{Form: combat.Strip, At: at(1, 0), Length: s.Wave.Length, Width: s.Wave.Width}, true, 0, 0.6, d.Stands)
	case "one_brick_short":
		w, _ := combat.Own[combat.WandTower](s)
		foe(6, 0.4, 0)
		a := w.Ground(g.player.Pos, yaw)
		spot(a, false, 0, w.Falls*0.92+0.22*float64(w.Towers-1), w.Falls+w.Every*float64(w.Towers-1)+2)
	default:
		return false
	}
	g.warmAbilities(0.3)
	return true
}
