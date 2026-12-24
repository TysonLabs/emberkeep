package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// The Sling's things: a clod, a pot, a jar, balls, a marble, smoke, bread and
// ants, each a few hundred little blocks. A model is the faces that show, made
// once; drawing turns and shades them. What is gold and cream is a keeper's.

var (
	slingPlum    = rl.NewColor(0x8D, 0x5F, 0x86, 255)
	slingPlumDim = rl.NewColor(0x6A, 0x46, 0x66, 255)
	slingMint    = rl.NewColor(0x9F, 0xD8, 0xB8, 255)
	slingBerry   = rl.NewColor(0x5B, 0x2E, 0x72, 255)
	slingBerryHi = rl.NewColor(0x8E, 0x55, 0xA8, 255)
	slingWhite   = rl.NewColor(0xFA, 0xF7, 0xFF, 255)
	slingLilac   = rl.NewColor(0xD3, 0xC7, 0xE8, 255)
	slingCrust   = rl.NewColor(0x9A, 0x6A, 0x3C, 255)
	slingCrumb   = rl.NewColor(0xF3, 0xDF, 0xB4, 255)
	slingLeafCol = rl.NewColor(0x6B, 0xA8, 0x45, 255)
)

// slingDirt gives a ground's three colours: most of it, its dark and its light.
var slingDirt = [slingGrounds][3]rl.Color{
	slingGrass: {rl.NewColor(107, 74, 46, 255), rl.NewColor(84, 58, 36, 255), slingLeafCol},
	slingSnow:  {rl.NewColor(238, 245, 249, 255), rl.NewColor(208, 222, 232, 255), rl.NewColor(255, 255, 255, 255)},
	slingMud:   {rl.NewColor(82, 58, 38, 255), rl.NewColor(61, 42, 26, 255), rl.NewColor(112, 82, 55, 255)},
	slingStone: {rl.NewColor(145, 143, 139, 255), rl.NewColor(108, 106, 104, 255), rl.NewColor(184, 181, 174, 255)},
	slingSand:  {rl.NewColor(222, 198, 146, 255), rl.NewColor(196, 169, 118, 255), rl.NewColor(240, 222, 178, 255)},
	slingWood:  {rl.NewColor(158, 118, 74, 255), rl.NewColor(122, 88, 54, 255), rl.NewColor(190, 150, 100, 255)},
}

// slingFace is a face of a model that shows: its little block, the way it looks
// (an axis and a side) and its colour.
type slingFace struct {
	at   [3]float64
	axis int
	side float64
	col  rl.Color
}

// slingModel gives the faces of a box of little blocks that show, round its middle.
func slingModel(w, h, d int, at func(x, y, z int) (rl.Color, bool)) (out []slingFace) {
	size := [3]int{w, h, d}
	for x := range w {
		for y := range h {
			for z := range d {
				col, ok := at(x, y, z)
				if !ok {
					continue
				}
				for axis := range 3 {
					for _, side := range []int{-1, 1} {
						p := [3]int{x, y, z}
						p[axis] += side
						if p[axis] >= 0 && p[axis] < size[axis] {
							if _, full := at(p[0], p[1], p[2]); full {
								continue
							}
						}
						out = append(out, slingFace{at: [3]float64{float64(x) + 0.5 - float64(w)/2, float64(y) + 0.5 - float64(h)/2, float64(z) + 0.5 - float64(d)/2},
							axis: axis, side: float64(side), col: col})
					}
				}
			}
		}
	}
	return out
}

// slingRound gives a ball of n little blocks across.
func slingRound(n int, col func(x, y, z float64) rl.Color) []slingFace {
	r := float64(n) / 2
	return slingModel(n, n, n, func(x, y, z int) (rl.Color, bool) {
		px, py, pz := float64(x)+0.5-r, float64(y)+0.5-r, float64(z)+0.5-r
		return col(px/r, py/r, pz/r), px*px+py*py+pz*pz <= r*r+0.3
	})
}

func slingPick(i int, of ...rl.Color) rl.Color { return of[((i%len(of))+len(of))%len(of)] }

const (
	marbleCells = 16
	ballCells   = 10
	puppyCells  = 6
	potCells    = 9
	clodCells   = 6
	puffCells   = 9
	breadCells  = 16
)

var (
	marbleModel = slingRound(marbleCells, func(x, y, z float64) rl.Color {
		turn := math.Atan2(z, x)/(2*math.Pi)*5 + 2.2*y + 0.5*math.Sin(3*y+2*x)
		return slingPick(int(math.Floor(turn)), friendGold, partCream, slingPlum, partCream, slingMint)
	})
	ballModel  = slingRound(ballCells, slingBeach)
	puppyModel = slingRound(puppyCells, slingBeach)
	// A puff in the light, and one in the shade of the others.
	puffModels = [2][]slingFace{
		slingRound(puffCells, func(_, y, _ float64) rl.Color {
			if y < -0.2 {
				return slingLilac
			}
			return slingWhite
		}),
		slingRound(puffCells, func(_, y, _ float64) rl.Color {
			if y > 0.5 {
				return slingWhite
			}
			return slingLilac
		}),
	}
	potModel = slingJug(func(y int, up bool) rl.Color {
		if up {
			return slingPlumDim // the cloth tied over it
		}
		return slingPick(y/2, slingPlum, partCream)
	})
	jarModel = slingJug(func(y int, up bool) rl.Color {
		if up {
			return partCream
		}
		return slingPick(y/3, slingBerry, slingBerryHi, slingBerry)
	})
	clodModels = func() (out [slingGrounds][]slingFace) {
		for k := range out {
			c := slingDirt[k]
			out[k] = slingRound(clodCells, func(x, y, z float64) rl.Color {
				if slingGround(k) == slingGrass && y > 0.4 {
					return c[2]
				}
				return slingPick(int(math.Abs(x*13+y*7+z*11)), c[0], c[1], c[0], c[2])
			})
			if slingGround(k) == slingGrass {
				// Earth has no green but on its top.
				for i := range out[k] {
					if f := &out[k][i]; f.at[1] <= 1.2 && f.col == c[2] {
						f.col = c[0]
					}
				}
			}
		}
		return out
	}()
	// A slice of bread from the side it lies on, with a crust all round and two
	// round humps on top.
	breadModel = slingModel(breadCells, 3, breadCells, func(x, y, z int) (rl.Color, bool) {
		in := func(x, z int) bool {
			if x < 0 || z < 0 || x >= breadCells || z >= breadCells {
				return false
			}
			if x >= 11 { // the humps
				a := math.Abs(math.Abs(float64(z)-7.5) - 4)
				return a <= 4.2-0.8*float64(x-11)*float64(x-11)/6
			}
			return z >= 1 && z <= 14 && (x > 0 || z > 1 && z < 14)
		}
		if !in(x, z) {
			return rl.Color{}, false
		}
		if !in(x-1, z) || !in(x+1, z) || !in(x, z-1) || !in(x, z+1) {
			return slingCrust, true
		}
		if (x*7+z*5)%11 == 0 {
			return shaded(slingCrumb, 0.9), true
		}
		return slingCrumb, true
	})
	// An ant, its head toward +X: three beads, six feet and two feelers.
	antModel = slingModel(9, 4, 5, func(x, y, z int) (rl.Color, bool) {
		switch {
		case y >= 1 && y <= 2 && z >= 1 && z <= 3 && (x <= 2 || x >= 6 && x <= 8):
			if x >= 6 {
				return partCream, true
			}
			return friendGold, true
		case y == 1 && z == 2 && x >= 3 && x <= 5:
			return friendGold, true
		case y == 0 && (z == 0 || z == 4) && (x == 2 || x == 4 || x == 6), y == 3 && x == 8 && (z == 1 || z == 3):
			return slingPlumDim, true
		}
		return rl.Color{}, false
	})
	daisyModel = slingModel(9, 2, 9, func(x, y, z int) (rl.Color, bool) {
		dx, dz := float64(x)-4, float64(z)-4
		r, a := math.Hypot(dx, dz), math.Atan2(dz, dx)
		if r <= 1.5 {
			return friendGold, true
		}
		return partCream, y == 0 && r <= 4.3 && math.Cos(4*a) > -0.35
	})
	// A striped mitten that points at +X, its thumb up.
	mittenModel = slingModel(16, 11, 5, func(x, y, z int) (rl.Color, bool) {
		hand := x >= 4 && y <= 7 && !(x >= 14 && (y == 0 || y == 7)) && !(z%4 == 0 && (y == 0 || y == 7))
		thumb := x >= 7 && x <= 10 && y > 7 && z >= 1 && z <= 3
		cuff := x < 4 && y >= 0 && y <= 7
		switch {
		case cuff:
			return partCream, true
		case hand, thumb:
			return slingPick(x/3, slingPlum, partCream), true
		}
		return rl.Color{}, false
	})
	bootModel = slingModel(6, 5, 4, func(x, y, z int) (rl.Color, bool) {
		if y == 4 && x < 3 {
			return friendGold, true
		}
		return slingPlum, x < 3 || y < 2
	})
)

// slingBeach is a beach ball's stripes, from one end to the other.
func slingBeach(x, y, z float64) rl.Color {
	if math.Abs(z) > 0.86 {
		return friendGold
	}
	return slingPick(int(math.Floor((math.Atan2(y, x)+math.Pi)/(math.Pi/3))), friendGold, partCream, slingPlum)
}

// slingJug is a round pot with a neck and what is tied over it.
func slingJug(col func(y int, up bool) rl.Color) []slingFace {
	return slingModel(potCells, potCells, potCells, func(x, y, z int) (rl.Color, bool) {
		r := []float64{3, 4, 4.5, 4.5, 4.3, 3.6, 2.4, 3.2, 3.0}[y]
		return col(y, y >= 7), math.Hypot(float64(x)-4, float64(z)-4) <= r
	})
}

// slingTurn is how a model stands: where its three axes point.
type slingTurn [3][3]float64

// slingFacing turns a model's +X to a yaw.
func slingFacing(yaw float64) slingTurn {
	sin, cos := math.Sincos(yaw)
	return slingTurn{{cos, 0, sin}, {0, 1, 0}, {-sin, 0, cos}}
}

// slingRoll turns it that way, rolled forward by an angle.
func slingRoll(yaw, a float64) slingTurn {
	t := slingFacing(yaw)
	sin, cos := math.Sincos(a)
	ahead := t[0]
	for i := range 3 {
		up := 0.0
		if i == 1 {
			up = 1
		}
		t[0][i], t[1][i] = ahead[i]*cos-up*sin, up*cos+ahead[i]*sin
	}
	return t
}

// slingLight is where the light on the little blocks comes from.
var slingLight = [3]float64{0.36, 0.84, 0.40}

// drawSlingModel draws a model with its middle at a place, its little blocks so
// big, seen through at an alpha below 255.
func drawSlingModel(m []slingFace, at [3]float64, cell float64, t slingTurn, alpha uint8) {
	drawSlingShaded(m, at, cell, t, alpha, 0.5)
}

// drawSlingShaded is drawSlingModel with the light its dark side has, from 0
// to 1: snow has much.
func drawSlingShaded(m []slingFace, at [3]float64, cell float64, t slingTurn, alpha uint8, dark float64) {
	if cell <= 0.002 {
		return
	}
	for _, f := range m {
		var mid, u, v, n [3]float64
		a, b := (f.axis+1)%3, (f.axis+2)%3
		for i := range 3 {
			n[i] = t[f.axis][i] * f.side
			u[i], v[i] = t[a][i]*cell/2*f.side, t[b][i]*cell/2
			mid[i] = at[i] + cell*(t[0][i]*f.at[0]+t[1][i]*f.at[1]+t[2][i]*f.at[2]) + n[i]*cell/2
		}
		lit := n[0]*slingLight[0] + n[1]*slingLight[1] + n[2]*slingLight[2]
		col := shaded(f.col, dark+(1-dark)*max(0, (lit+0.5)/1.5))
		col.A = alpha
		p := func(s, w float64) rl.Vector3 {
			return rl.NewVector3(float32(mid[0]+s*u[0]+w*v[0]), float32(mid[1]+s*u[1]+w*v[1]), float32(mid[2]+s*u[2]+w*v[2]))
		}
		p0, p1, p2, p3 := p(-1, -1), p(1, -1), p(1, 1), p(-1, 1)
		rl.DrawTriangle3D(p0, p1, p2, col)
		rl.DrawTriangle3D(p0, p2, p3, col)
	}
}

// slingCube draws one little block, turned a little by a number.
func slingCube(at [3]float64, size float64, turn int, col rl.Color) {
	one := [6]slingFace{}
	for i := range one {
		one[i] = slingFace{axis: i / 2, side: float64(2*(i%2) - 1), col: col}
	}
	drawSlingModel(one[:], at, size, slingFacing(float64(turn)*0.7), col.A)
}

// slingEye gives where the camera is. The window's 3D mode must be on.
func slingEye() [3]float64 {
	m := rl.GetMatrixModelview()
	return [3]float64{
		-float64(m.M0*m.M12 + m.M1*m.M13 + m.M2*m.M14),
		-float64(m.M4*m.M12 + m.M5*m.M13 + m.M6*m.M14),
		-float64(m.M8*m.M12 + m.M9*m.M13 + m.M10*m.M14),
	}
}

// How high a scooped clod rises over its straight way.
const scoopHigh = 0.8

func drawSlingShot(s shotLook) bool {
	if s.little || s.skill == slingBall {
		drawSlingPuppy(s)
		return true
	}
	k := slingOf(s.id).ground
	arc := func(gone float64) [3]float64 {
		back := s.gone - gone
		u := max(0, min(1, gone/16))
		return [3]float64{s.at[0] - s.dir[0]*back, s.at[1] - s.dir[1]*back + 4*scoopHigh*u*(1-u), s.at[2] - s.dir[2]*back}
	}
	at := arc(s.gone)
	if s.stopped >= 0 {
		slingMess(k, at, 1.1, s.stopped, 0.35, s.id, false)
		return true
	}
	for i := 1; i <= 6; i++ { // a trail of crumbs and gold
		if g := s.gone - 0.45*float64(i); g > 0 {
			col := slingPick(i, friendGold, slingDirt[k][0], partCream)
			slingCube(arc(g), 0.2-0.025*float64(i), i, faint(col, uint8(230-30*i)))
		}
	}
	drawSlingModel(clodModels[k], at, 0.62/clodCells, slingRoll(math.Atan2(s.dir[2], s.dir[0]), s.gone*1.6), 255)
	return true
}

// drawSlingPuppy draws a little ball that hops along its way.
func drawSlingPuppy(s shotLook) {
	yaw := math.Atan2(s.dir[2], s.dir[0])
	size := 0.66
	if s.stopped >= 0 {
		size *= max(0, 1-s.stopped/0.3)
	}
	hop := math.Abs(math.Sin(s.gone * 1.9))
	at := up(s.at, -0.95+0.8*hop)
	drawSlingModel(puppyModel, at, size/puppyCells, slingRoll(yaw, s.gone*2.4), 255)
	for i := 1; i <= 4; i++ {
		b := 0.3 * float64(i)
		if s.stopped < 0 && s.gone > b {
			h := 0.8*math.Abs(math.Sin((s.gone-b)*1.9)) - 0.95
			slingCube([3]float64{s.at[0] - s.dir[0]*b, s.at[1] - s.dir[1]*b + h, s.at[2] - s.dir[2]*b}, 0.16-0.03*float64(i), i, faint(slingPick(i, friendGold, partCream), uint8(220-40*i)))
		}
	}
}

func drawSlingSpot(s spotLook) bool {
	switch s.skill {
	case slingPot:
		drawSlingPot(s)
	case slingSmoke:
		drawSlingSmoke(s)
	case slingBall:
		drawSlingBounce(s)
	case slingJam:
		drawSlingJam(s)
	case slingMarble:
		drawSlingMarble(s)
	default:
		return false
	}
	return true
}

// slingShare gives how far through its life a spot is, from 0 to 1. What is on
// its way moves with reduced motion too: it says when it lands.
func slingShare(s spotLook) float64 {
	s.still = false
	return s.share(0)
}

// thrown says whether a spot is still in the air: it has where it came from.
func (s spotLook) thrown() bool { return s.points[0] != [3]float64{} }

// slingLobs draws a pot on its way up and over, and the circle it will land in,
// with a ring that closes as it falls.
func slingLobs(s spotLook, m []slingFace) {
	u := slingShare(s)
	drawRingBand(s.at, 0, s.radius, faint(friendGold, 26))
	drawRingBand(s.at, s.radius-0.06, s.radius+0.06, faint(friendGold, 220))
	drawRingBand(s.at, s.radius*(1-u), s.radius*(1-u)+0.12, faint(partCream, 200))
	from, to := up(s.points[0], 2), up(s.at, 0.5)
	high := 2.2 + 0.14*dist(from, to)
	arc := func(u float64) [3]float64 { return up(midway(from, to, u), 4*high*u*(1-u)) }
	yaw := math.Atan2(to[2]-from[2], to[0]-from[0])
	solidly(func() {
		drawSlingModel(m, arc(u), 0.95/potCells, slingRoll(yaw, 7*u), 255)
	})
	for i := 1; i <= 9; i++ {
		if b := u - 0.045*float64(i); b > 0 {
			slingCube(arc(b), 0.24-0.018*float64(i), i, faint(slingPick(i, friendGold, partCream), uint8(235-22*i)))
		}
	}
}

func drawSlingPot(s spotLook) {
	k := slingOf(s.id).ground
	switch {
	case s.thrown():
		slingLobs(s, potModel)
	case !s.patch:
		// It lands in this moment: the mess it leaves is a spot of its own.
	case s.look == "pot_in_a_pot" && s.life > burstTold:
		// A little pot hops out of the big one, up and down on its place.
		u := slingShare(s)
		drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(friendGold, 210))
		drawRingBand(s.at, 0, s.radius*u, faint(friendGold, 50))
		solidly(func() {
			drawSlingModel(potModel, up(s.at, 0.3+10*u*(1-u)), 0.6/potCells, slingRoll(float64(s.id), 5*u), 255)
		})
	default:
		slingMess(k, s.at, s.radius, s.age, s.life, s.id, s.still)
		if s.look == "whoops_a_daisy" {
			slingDaisy(s)
		}
	}
}

// burstTold is how long the server shows where something bursts, in seconds,
// and a little: a spot that lasts longer is something on its way.
const burstTold = 0.36

// slingDaisy is a big daisy on a spring that pops up out of the mess.
func slingDaisy(s spotLook) {
	high := 2.4
	if !s.still {
		high *= 1 - math.Exp(-9*s.age)*math.Cos(17*s.age)
	}
	left := min(1, (s.life-s.age)/0.25)
	high = max(0.1, high*max(0, left))
	solidly(func() {
		const coils = 18
		var last rl.Vector3
		for i := range coils + 1 {
			t := float64(i) / coils
			p := v3(up(round(s.at, t*6*2*math.Pi/2, 0.22), t*high))
			if i > 0 {
				rl.DrawCylinderEx(last, p, 0.045, 0.045, 5, friendGold)
			}
			last = p
		}
		drawSlingModel(daisyModel, up(s.at, high+0.1), 0.2*max(0, left), slingFacing(s.age*0.8), 255)
	})
}

// slingMess is what a throw does to the ground it lands on: each kind has its
// own shape. The gold ring is what it reached.
func slingMess(k slingGround, at [3]float64, r, age, life float64, id int, still bool) {
	c := slingDirt[k]
	left := min(1, max(0, (life-age)/(0.3*life)))
	alpha := uint8(255 * left)
	if still {
		age = max(age, 0.35)
	}
	open := 1 - math.Exp(-14*age)
	if r > 1.2 {
		drawRingBand(at, r-0.06, r+0.06, faint(friendGold, uint8(230*left)))
		slingBlob(at, r*0.92*open, id, c[1], uint8(200*left), 0)
		slingBlob(at, r*0.66*open, id+3, c[0], uint8(230*left), 0.012)
	}
	n := 9 + int(5*r)
	size := 0.12 + 0.045*r
	fly := func(i int) ([3]float64, float64) { // up and out, and down again
		a := 2*math.Pi*float64(i)/float64(n) + 0.5*emberScatter(i, float64(id%97))
		out := r * (0.35 + 0.6*emberScatter(i, 2))
		t := 0.42 + 0.25*emberScatter(i, 3)
		u := min(1, age/t)
		return up(round(at, a, out*u), 4*(0.5+0.32*r)*u*(1-u)+size/2), a
	}
	solidly(func() {
		switch k {
		case slingSnow: // a puff that opens and sinks
			for i := range n {
				p, _ := fly(i)
				drawSlingModel(clodModels[k], p, size*1.5/clodCells*(0.8+0.6*emberScatter(i, 5)), slingFacing(float64(i)), alpha)
			}
		case slingMud: // a crown of fat drops that leans out, and falls back
			up1 := math.Sin(math.Pi * min(1, age/0.6))
			for i := range n {
				a := 2 * math.Pi * float64(i) / float64(n)
				tall := 0.55 * r * up1 * (0.65 + 0.35*float64(i%2))
				for j := range 4 {
					y := tall * float64(j) / 3
					big := size * (1.7 - 0.35*float64(j))
					if j == 3 {
						big = size * 1.25 // the drop at the tip
					}
					slingCube(up(round(at, a+0.05*float64(j), r*(0.6*open+0.1*y)+0.25*y), y+big/3), big, i+j, faint(slingPick(i+j, c[0], c[2], c[1]), alpha))
				}
			}
		case slingStone, slingWood: // straight cracks and flat chips
			for i := range 7 {
				a := 2*math.Pi*float64(i)/7 + 0.3*emberScatter(i, float64(id%31))
				for j := 1; j <= 4; j++ {
					slingCube(up(round(at, a, r*0.23*float64(j)*open), 0.04), size*(0.9-0.15*float64(j)), int(a*3), faint(c[2], alpha))
				}
			}
			for i := range n {
				p, _ := fly(i)
				slingCube(p, size*(0.6+0.6*emberScatter(i, 6)), i, faint(slingPick(i, c[0], c[2], c[1]), alpha))
			}
		default:
			for i := range n {
				p, _ := fly(i)
				slingCube(p, size*(0.6+0.7*emberScatter(i, 6)), i, faint(slingPick(i, c[2], c[0], c[1]), alpha))
				if k == slingGrass && r > 1.2 && i%4 == 0 {
					drawSlingModel(daisyModel, up(p, 0.25), 0.05*left, slingFacing(float64(i)), 255)
				}
			}
		}
	})
}

// slingBlob is a flat round shape with soft lobes, always the same for a seed.
func slingBlob(at [3]float64, r float64, seed int, col rl.Color, alpha uint8, over float64) {
	const sides = 40
	at[1] += spotLift + 0.01 + over
	edge := func(i int) rl.Vector3 {
		a := 2 * math.Pi * float64(i%sides) / sides
		return v3(round(at, a, r*(0.88+0.08*math.Sin(5*a+float64(seed%7))+0.06*math.Sin(8*a+float64(seed%5)))))
	}
	for i := range sides {
		a, b := edge(i), edge(i+1)
		rl.DrawTriangle3D(v3(at), b, a, faint(col, alpha))
		rl.DrawTriangle3D(v3(at), a, b, faint(col, alpha))
	}
}

// drawSlingSmoke heaps soft puffs of white and lilac round the edge, lower in the
// middle, so that the hats of those inside show. From inside only the low ones
// are drawn: nobody is blind in their own smoke.
func drawSlingSmoke(s spotLook) {
	sneaky := s.look == "sneaky_cloud"
	open := min(1, max(0, s.life-s.age)/0.5)
	t := s.age
	if s.still {
		t = 0
	} else {
		open *= 1 - math.Exp(-8*s.age)
	}
	eye := slingEye()
	inside := slingAcross(eye, s.at) < s.radius+0.6 && eye[1] < s.at[1]+3.2
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(friendGold, uint8(190*open)))
	drawRingBand(s.at, 0, s.radius, faint(slingLilac, uint8(60*open)))
	n, size := 15, 1.5
	if sneaky {
		n, size = 9, 0.95
	}
	solidly(func() {
		for ring := range 3 {
			for i := range n {
				if ring > 0 && i%(ring+1) != 0 {
					continue // fewer, nearer the middle
				}
				a := 2*math.Pi*(float64(i)+0.3*float64(ring))/float64(n) + 0.12*t
				r := s.radius * (0.86 - 0.3*float64(ring))
				y := 0.4 + 0.75*emberScatter(i, float64(3+ring)) + 0.07*math.Sin(1.7*t+float64(i))
				big := size * (0.75 + 0.5*emberScatter(i, float64(7+ring)))
				if ring > 0 {
					y *= 0.75
				}
				if inside {
					y, big = 0.3, big*0.65
				}
				drawSlingModel(puffModels[min(1, (i+ring)%3)], up(round(s.at, a, r), y), big*open/puffCells, slingFacing(float64(i)), 255)
			}
		}
		if sneaky && !inside { // it goes on tiptoe
			for i := range 2 {
				side := float64(2*i-1) * 0.42
				step := math.Sin(7*t + math.Pi*float64(i))
				sin, cos := math.Sincos(s.yaw)
				p := [3]float64{s.at[0] + cos*(s.radius+0.25*step) - sin*side, s.at[1] + 0.28 + 0.16*max(0, step), s.at[2] + sin*(s.radius+0.25*step) + cos*side}
				drawSlingModel(bootModel, p, 0.1*open, slingFacing(s.yaw), 255)
			}
		}
	})
}

// drawSlingBounce draws a bounce of the ball: a ring of dust, and the ball on its
// way to the next one. After the last it hops up and is gone.
func drawSlingBounce(s spotLook) {
	saw := slingOf(s.id)
	const hop = 0.3 // between two bounces (every_s)
	fade := max(0, 1-s.age/0.35)
	drawRingBand(s.at, s.radius-0.05, s.radius+0.05, faint(friendGold, uint8(60+170*fade)))
	drawRingBand(s.at, s.radius*0.9*(1-fade), s.radius*0.9*(1-fade)+0.25*fade, faint(partCream, uint8(230*fade)))
	u := min(1, s.age/hop)
	last := saw.nth >= 3
	if last && s.look != "hop_on" {
		u *= 0.6
	}
	const size = 1.4
	high := 1.5
	at := func(u float64) [3]float64 { // over the ground as it goes up and down
		return up(round(s.at, saw.yaw, 3*u), saw.rise[0]*(1-u)+saw.rise[1]*u+size/2+4*high*u*(1-u))
	}
	big := size
	if last {
		big *= max(0, 1-s.age/0.34)
	} else if s.age > hop {
		return // the next bounce has it
	}
	squash := 1.0
	if s.age < 0.05 && !s.still {
		squash = 0.7
	}
	solidly(func() {
		turn := slingRoll(saw.yaw, 4*u)
		if squash < 1 {
			for i := range turn {
				turn[i][1] *= squash
			}
		}
		drawSlingModel(ballModel, at(u), big/ballCells, turn, 255)
	})
	for i := 1; i <= 7; i++ {
		if b := u - 0.09*float64(i); b > 0 {
			slingCube(at(b), 0.22-0.02*float64(i), i, faint(slingPick(i, friendGold, partCream, slingPlum), uint8(230-28*i)))
		}
	}
}

func drawSlingJam(s spotLook) {
	switch {
	case s.thrown():
		slingLobs(s, jarModel)
	case s.patch && s.look == "ants_at_the_picnic":
		drawSlingAnts(s)
	case s.patch: // the bread has landed
		slingBread(s, 0, max(0, min(1, (s.life-s.age)/0.12)))
		fade := 1 - slingShare(s)
		drawRingBand(s.at, s.radius*(1+0.12*slingShare(s))-0.2, s.radius*(1+0.12*slingShare(s)), faint(partCream, uint8(230*fade)))
	default:
		open := 1 - math.Exp(-9*s.age)
		if s.still {
			open = 1
		}
		open *= min(1, max(0, s.life-s.age)/0.3)
		wob := 0.0
		if !s.still {
			wob = 0.03 * math.Sin(3*s.age)
		}
		drawRingBand(s.at, s.radius-0.06, s.radius+0.06, faint(friendGold, uint8(220*open)))
		slingBlob(s.at, s.radius*(0.97+wob)*open, s.id, slingBerry, 235, 0)
		slingBlob(s.at, s.radius*(0.6-wob)*open, s.id+2, shaded(slingBerryHi, 0.85), 220, 0.012)
		solidly(func() {
			for i := range 13 { // berries, and a shine on them
				a, r := 2.4*float64(i), s.radius*0.88*math.Sqrt((float64(i)+0.5)/13)
				p := round(s.at, a, r*open)
				b := (0.2 + 0.18*emberScatter(i, 4)) * open
				slingCube(up(p, b*0.4), b, i, slingPick(i, slingBerry, slingBerryHi))
				slingCube(up(p, b*0.9), b*0.35, i, partCream)
			}
		})
		if s.look == "jam_sandwich" {
			if left := s.life - s.age; left < breadFalls {
				slingBread(s, 5.5*left/breadFalls, 1)
			}
		}
	}
}

// breadFalls is how long the bread is in the air, in seconds.
const breadFalls = 0.55

// slingBread draws a slice of bread as wide as the jam, so high over it.
func slingBread(s spotLook, high, size float64) {
	yaw := float64(s.id%8) * math.Pi / 4
	solidly(func() {
		drawSlingModel(breadModel, up(s.at, 0.42+high), 2*s.radius*0.94/breadCells*size, slingFacing(yaw+0.25*high), 255)
	})
}

// drawSlingAnts draws six ants in two rows under what they carry, walking the way
// it goes.
func drawSlingAnts(s spotLook) {
	saw := slingOf(s.id)
	if d := slingAcross(s.at, saw.at); d > 0.02 && d < 3 {
		saw.yaw, saw.at = math.Atan2(s.at[2]-saw.at[2], s.at[0]-saw.at[0]), s.at
	} else if d >= 3 {
		saw.at = s.at
	}
	drawRingBand(s.at, s.radius-0.04, s.radius+0.04, faint(friendGold, 200))
	sin, cos := math.Sincos(saw.yaw)
	come := max(0, 1-s.age/0.5) // they run in from outside
	if s.still {
		come = 0
	}
	solidly(func() {
		for i := range 6 {
			along, side := 1.05*float64(i%3-1), (0.55*s.radius+0.25+2*come)*float64(2*(i/3)-1)
			bob := 0.0
			if !s.still {
				bob = 0.05 * math.Abs(math.Sin(14*s.age+float64(i)*2))
			}
			p := [3]float64{s.at[0] + cos*along - sin*side, s.at[1] + 0.24 + bob, s.at[2] + sin*along + cos*side}
			drawSlingModel(antModel, p, 0.11, slingFacing(saw.yaw), 255)
			if i%2 == 0 { // with a crumb for the way home
				slingCube(up(p, 0.34), 0.2, i, slingCrumb)
			}
		}
	})
}

// drawSlingMarble rolls the marble down its way. It grows out of the sock and
// fills the band that hits; the Giant Child's comes from a flick of a mitten.
func drawSlingMarble(s spotLook) {
	_, front := waveFront(s)
	full := s.width / 2
	r := min(full, front/2)
	if end := s.length - front; end < 1 {
		r *= max(0, end)
	}
	ground := s
	ground.aimed = true
	drawStrip(ground)
	sin, cos := math.Sincos(s.yaw)
	along := func(d, side, y float64) [3]float64 {
		return [3]float64{s.at[0] + cos*d - sin*side, s.at[1] + y, s.at[2] + sin*d + cos*side}
	}
	mid := max(0, front-r)
	// The track it leaves: gold, with cream rungs.
	quad(v3(along(0, -0.3*s.width, spotLift+0.02)), v3(along(mid, -0.3*s.width, spotLift+0.02)), v3(along(mid, 0.3*s.width, spotLift+0.02)), v3(along(0, 0.3*s.width, spotLift+0.02)), faint(friendGold, 80))
	for d := 0.8; d < mid; d += 1.1 {
		quad(v3(along(d, -0.26*s.width, spotLift+0.03)), v3(along(d+0.25, -0.26*s.width, spotLift+0.03)), v3(along(d+0.25, 0.26*s.width, spotLift+0.03)), v3(along(d, 0.26*s.width, spotLift+0.03)), faint(partCream, 120))
	}
	solidly(func() {
		drawSlingModel(marbleModel, along(mid, 0, r), 2*r/marbleCells, slingRoll(s.yaw, mid/full), 255)
		if s.look == "help_from_a_friend" && s.age < mittenShown {
			u := s.age / mittenShown
			out := math.Sin(math.Pi * min(1, u*1.6+0.2))
			drawSlingModel(mittenModel, along(-1.6+2.6*out, 4.2, 2.6), 0.24*min(1, 4*(1-u)), slingFacing(s.yaw), 255)
		}
	})
}

// mittenShown is how long the Giant Child's mitten is seen, in seconds.
const mittenShown = 0.7

// slingAcross gives how far two places are from each other across the ground.
func slingAcross(a, b [3]float64) float64 { return math.Hypot(a[0]-b[0], a[2]-b[2]) }
