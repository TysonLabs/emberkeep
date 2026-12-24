package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Twists of the Sword & Shield and the Bow look (#481), after their
// panels in docs/storyboards/sword-shield.md and bow.md. Each has a shape
// nothing else has, so that a friend across the room knows it with no
// colour: a plate that falls over, a roof, a cloud, a pair of wings. They
// are plain light of gold and cream, over the shape that shows the reach.
// Nothing here is a block.
//
// s.still is reduced motion: each look then holds one pose.

// stand puts places given along the way a look faces, to its right and up,
// in the world.
type stand struct {
	at       [3]float64
	sin, cos float64
}

func bearing(at [3]float64, yaw float64) stand {
	sin, cos := math.Sincos(yaw)
	return stand{at, sin, cos}
}

func (f stand) p(along, right, up float64) rl.Vector3 {
	return v3([3]float64{f.at[0] + along*f.cos - right*f.sin, f.at[1] + up, f.at[2] + along*f.sin + right*f.cos})
}

// beam draws a line of light.
func beam(a, b rl.Vector3, thick float32, col rl.Color) {
	rl.DrawCylinderEx(a, b, thick, thick, 5, col)
}

// share gives how far a look has come, 0 to 1, or still for reduced motion.
func (s spotLook) share(still float64) float64 {
	if s.still {
		return still
	}
	if !(s.life > 0) {
		return 1
	}
	return max(0, min(1, s.age/s.life))
}

// drawTwistSpot draws a spot's Twist, and says whether that is all of it:
// otherwise its plain shape is drawn too.
func drawTwistSpot(s spotLook) bool {
	if s.aimed {
		return false
	}
	switch s.look {
	case "aftershock", "the_whole_keep":
		if s.length > 0 {
			drawFallingPlate(s)
		}
	case "umbrella":
		drawUmbrella(s)
	case "boing":
		drawTrampoline(s)
	case "come_here":
		drawInward(s)
	case "hurrah":
		drawHurrah(s)
	case "spinning_top":
		drawTopRings(s)
	case "giant_swing":
		drawLongSword(s)
	case "following_cloud":
		if !s.patch {
			drawCloud(s)
		}
	case "downpour":
		if !s.patch {
			drawHanging(s)
		}
	case "encore":
		if !s.patch {
			drawStanding(s)
		}
	case "eagle_hop":
		drawWings(s)
		return true
	case "light_path":
		if s.length > 0 {
			drawRoad(s)
			return true
		}
	}
	return false
}

// drawFallingPlate is Aftershock's second slam: a plate of light stands up
// where the first ended, tips over, and lies flat as it hits.
func drawFallingPlate(s spotLook) {
	f := bearing(s.at, s.yaw)
	hit := max(1e-3, s.life-0.35) // the shape shows a moment after its hit
	u := min(1, s.age/hit)
	if s.still {
		u = 0.5
		if s.age >= hit {
			u = 1
		}
	}
	lean := u * u * u * math.Pi / 2
	along, up := math.Sin(lean)*s.length, math.Cos(lean)*s.length
	h := s.width / 2
	quad(f.p(0, -h, 0.1), f.p(along, -h, 0.1+up), f.p(along, h, 0.1+up), f.p(0, h, 0.1), faint(friendGold, 150))
	// Its rim and the boss in its middle: a shield's face, not a wall.
	for _, e := range [][4]float64{{0, -1, 1, -1}, {1, -1, 1, 1}, {1, 1, 0, 1}, {0, 1, 0, -1}} {
		beam(f.p(along*e[0], h*e[1], 0.1+up*e[0]), f.p(along*e[2], h*e[3], 0.1+up*e[2]), 0.09, partCream)
	}
	for _, e := range []float64{-1, 1} {
		beam(f.p(along*0.25, 0.4*h*e, 0.1+up*0.25), f.p(along*0.75, -0.4*h*e, 0.1+up*0.75), 0.07, partCream)
	}
}

// drawUmbrella is the raised shield's plates of light folded over the
// keeper's back: a roof from the front down to behind, over the friends
// there. Its own keeper sees through it.
func drawUmbrella(s spotLook) {
	f := bearing(s.at, s.yaw)
	open := 1.0
	if !s.still {
		open = easeOut(s.age / 0.25)
	}
	fill, thick := uint8(62), float32(0.05)
	if s.own {
		fill, thick = 0, 0.02 // only its ribs: a warning on the ground must stay clear
	}
	const plates = 6
	// The roof's line, from before the keeper to behind them.
	line := [plates + 1][2]float64{{1.7, 0.5}, {1.75, 1.6}, {1.1, 2.6}, {0, 3.0}, {-1.2, 2.9}, {-2.4, 2.5}, {-3.4, 1.8}}
	for i := range plates {
		if float64(i) >= open*plates {
			break
		}
		a, b := line[i], line[i+1]
		wa, wb := 1.2+0.14*float64(min(i, 4)), 1.2+0.14*float64(min(i+1, 4))
		col := friendGold
		if i%2 == 1 {
			col = partCream
		}
		quad(f.p(a[0], -wa, a[1]), f.p(b[0], -wb, b[1]), f.p(b[0], wb, b[1]), f.p(a[0], wa, a[1]), faint(col, fill))
		for _, e := range []float64{-1, 1} {
			beam(f.p(a[0], wa*e, a[1]), f.p(b[0], wb*e, b[1]), thick, friendGold)
		}
		beam(f.p(b[0], -wb, b[1]), f.p(b[0], wb, b[1]), thick*0.8, partCream)
	}
}

// drawTrampoline is Boing's plate: two sheets of light one behind the
// other, with the zigzag of a spring between them.
func drawTrampoline(s spotLook) {
	f := bearing(s.at, s.yaw)
	wobble := 0.0
	if !s.still {
		wobble = 0.12 * math.Sin(s.age*14) * math.Exp(-1.5*math.Mod(s.age, 1.2))
	}
	tall, fill, thick := 2.6, uint8(48), float32(0.05)
	if s.own {
		tall, fill, thick = 1.7, 14, 0.02
	}
	const n, half = 8, 1.0
	at := func(r float64, i int, up float64) rl.Vector3 {
		sin, cos := math.Sincos(-half + 2*half*float64(i)/n)
		return f.p(r*cos, r*sin, up)
	}
	for k, r := range []float64{1.45 + wobble, 2.0 - wobble} {
		col := []rl.Color{partCream, friendGold}[k]
		for i := range n {
			quad(at(r, i, 0.2), at(r, i+1, 0.2), at(r, i+1, tall), at(r, i, tall), faint(col, fill))
			beam(at(r, i, tall), at(r, i+1, tall), thick, col)
			beam(at(r, i, 0.2), at(r, i+1, 0.2), thick, col)
		}
	}
	for i := range n {
		a, b := 1.45+wobble, 2.0-wobble
		if i%2 == 1 {
			a, b = b, a
		}
		beam(at(a, i, tall), at(b, i+1, tall), thick*0.9, partCream)
		beam(at(a, i, 0.2), at(b, i+1, 0.2), thick*0.9, partCream)
	}
}

// drawInward is Come Here: squares of light that slide in to the keeper,
// each with its point ahead.
func drawInward(s spotLook) {
	u := s.share(0.4)
	const n = 10
	for i := range n {
		f := bearing(s.at, float64(i)*2*math.Pi/n)
		for k := range 2 {
			r := s.radius * (1 - 0.75*u) * (1 - 0.3*float64(k))
			w := 0.42 - 0.1*float64(k)
			// A square on its corner, and its arrowhead before it.
			quad(f.p(r-w, 0, 0.12), f.p(r, w, 0.12), f.p(r+w, 0, 0.12), f.p(r, -w, 0.12), faint(partCream, 220))
			for _, e := range []float64{-1, 1} {
				beam(f.p(r-w-0.45, 0, 0.14), f.p(r-w+0.1, 0.5*e, 0.14), 0.07, friendGold)
			}
		}
	}
}

// drawHurrah is Hurrah's cheer: squares of light that hop up from the
// ground and out.
func drawHurrah(s spotLook) {
	u := s.share(0.5)
	const n = 12
	for i := range n {
		f := bearing(s.at, (float64(i)+0.5)*2*math.Pi/n)
		r := s.radius * (0.2 + 0.7*u)
		up := 0.15 + 1.6*math.Sin(math.Pi*min(1, u*0.9+0.1*float64(i%2)))
		w := 0.3
		quad(f.p(r, -w, up-w), f.p(r, w, up-w), f.p(r, w, up+w), f.p(r, -w, up+w), []rl.Color{friendGold, partCream}[i%2])
		quad(f.p(r-w, -w, 0.1), f.p(r+w, -w, 0.1), f.p(r+w, w, 0.1), f.p(r-w, w, 0.1), faint(friendGold, 150))
	}
}

// drawTopRings is a Spinning Top's turn: three thin rings one over the
// other, narrow at the feet and wide at the shoulders, as a toy top.
func drawTopRings(s spotLook) {
	u := s.share(0.4)
	for k, up := range []float64{0.25, 1.0, 1.75} {
		at := s.at
		at[1] += up
		r := s.radius * (0.4 + 0.25*float64(k))
		col := friendGold
		if k == 1 {
			col = partCream
		}
		const sides = 30
		spin := float64(k)*2 + u*2*math.Pi
		for i := range sides * 3 / 4 { // not whole: the gap shows that it turns
			f0, f1 := bearing(at, spin+2*math.Pi*float64(i)/sides), bearing(at, spin+2*math.Pi*float64(i+1)/sides)
			w := 0.03 + 0.07*float64(i)/sides
			beam(f0.p(r, 0, 0), f1.p(r, 0, 0), float32(w), faint(col, uint8(90+160*i/sides)))
		}
	}
}

// drawLongSword is Giant Swing: a sword of light as long as the reach goes
// once round, and leaves a fan behind it.
func drawLongSword(s spotLook) {
	u := s.share(0.6)
	at := s.yaw + 2*math.Pi*easeOut(u)
	f := bearing(s.at, at)
	long := s.radius
	tip := long - 0.8
	const up, w = 1.2, 0.42
	quad(f.p(1, -w, up), f.p(tip, -w, up), f.p(tip, w, up), f.p(1, w, up), faint(partCream, 235))
	quad(f.p(tip, -w, up), f.p(long, 0, up), f.p(long, 0, up), f.p(tip, w, up), partCream)
	quad(f.p(1, 0, up-w), f.p(tip, 0, up-w), f.p(long, 0, up), f.p(1, 0, up+w), faint(friendGold, 200))
	beam(f.p(1, -1, up), f.p(1, 1, up), 0.12, friendGold) // its crossguard
	const fan = 9
	for i := range fan {
		a, b := bearing(s.at, at-0.14*float64(i)), bearing(s.at, at-0.14*float64(i+1))
		quad(a.p(1.2, 0, up), a.p(long, 0, up), b.p(long, 0, up), b.p(1.2, 0, up), faint(friendGold, uint8(120-12*i)))
	}
}

// cloudHigh is how high over the ground a Following Cloud and a Downpour's
// arrows hang, in blocks.
const cloudHigh = 5.2

// drawCloud is the Following Cloud: a square cloud over the circle.
func drawCloud(s spotLook) {
	bob := 0.0
	if !s.still {
		bob = 0.15 * math.Sin(s.age*3)
	}
	r := float32(s.radius)
	at := v3([3]float64{s.at[0], s.at[1] + cloudHigh + bob, s.at[2]})
	for _, c := range [][6]float32{{0, 0, 0, 1.5, 0.7, 1.1}, {-0.55, 0.12, 0.2, 0.8, 0.7, 0.8}, {0.5, 0.1, -0.25, 0.9, 0.6, 0.8}, {0.05, 0.45, 0, 0.8, 0.5, 0.7}} {
		p := rl.NewVector3(at.X+c[0]*r, at.Y+c[1], at.Z+c[2]*r)
		rl.DrawCubeV(p, rl.NewVector3(c[3]*r, c[4], c[5]*r), partCream)
		rl.DrawCubeV(rl.NewVector3(p.X, p.Y-c[4]/2-0.04, p.Z), rl.NewVector3(c[3]*r*0.96, 0.08, c[5]*r*0.96), friendGold)
	}
}

// drawUpright draws an arrow of light that points up or down.
func drawUpright(at rl.Vector3, down bool) {
	const long = 1.3
	tip, back := at, at
	back.Y += long
	if !down {
		tip, back = back, tip
	}
	d := float32(0.4)
	if !down {
		d = -d
	}
	beam(at, rl.NewVector3(at.X, at.Y+long, at.Z), 0.055, friendGold)
	head := rl.NewVector3(tip.X, tip.Y+d, tip.Z)
	rl.DrawCylinderEx(tip, head, 0.01, 0.17, 5, partCream)
	feather := rl.NewVector3(back.X, back.Y-d*0.7, back.Z)
	rl.DrawCylinderEx(feather, back, 0.04, 0.16, 4, partCream)
}

// scatter gives the place of the i-th of n things spread over a circle.
func scatter(s spotLook, i, n int) (x, z float64) {
	r := s.radius * 0.92 * math.Sqrt((float64(i)+0.5)/float64(n))
	sin, cos := math.Sincos(float64(i) * 2.399963)
	return s.at[0] + r*cos, s.at[2] + r*sin
}

// drawHanging is the Downpour: every arrow hangs over the circle, and they
// all drop together at its end.
func drawHanging(s spotLook) {
	const n, drop = 16, 0.16
	up := cloudHigh
	if left := s.life - s.age; left < drop && !s.still {
		up *= max(0, left/drop)
	}
	for i := range n {
		x, z := scatter(s, i, n)
		shake := 0.0
		if !s.still {
			shake = 0.05 * math.Sin(s.age*30+float64(i))
		}
		drawUpright(v3([3]float64{x + shake, s.at[1] + up, z}), true)
	}
}

// drawStanding is Encore!'s second verse: the arrows that fell stand in the
// ground, and at the end they all take off again.
func drawStanding(s spotLook) {
	const n, leave = 20, 0.3
	up := 0.0
	if left := s.life - s.age; left < leave && !s.still {
		up = 7 * (1 - max(0, left/leave))
	}
	shown := int(math.Ceil(n * s.share(1)))
	for i := range shown {
		x, z := scatter(s, i, n)
		drawUpright(v3([3]float64{x, s.at[1] + 0.05 + up, z}), up == 0)
	}
}

// drawWings is Eagle Hop: a pair of wings of light on the keeper's back.
func drawWings(s spotLook) {
	f := bearing(s.at, s.yaw)
	beat := 0.35
	if !s.still {
		beat = 0.35 + 0.45*math.Sin(s.age*16)
	}
	fade := uint8(235 * min(1, max(0, (s.life-s.age)/0.2)))
	if s.still {
		fade = 235
	}
	for _, e := range []float64{-1, 1} {
		const feathers = 6
		for i := range feathers {
			k := float64(i) / feathers
			a := beat + 0.75 - 1.25*k // the first feather is the highest
			long := 2.5 - 1.1*k
			sin, cos := math.Sincos(a)
			sin2, cos2 := math.Sincos(a - 0.19)
			root := f.p(-0.35, 0.2*e, 1.75-0.12*float64(i))
			col := []rl.Color{partCream, friendGold}[i%2]
			quad(root, f.p(-0.6, (0.2+long*0.75*cos)*e, 1.75+long*0.75*sin), f.p(-0.8, (0.2+long*cos2)*e, 1.75+long*sin2),
				f.p(-0.6, (0.2+long*0.6*cos2)*e, 1.65+long*0.6*sin2-0.14), faint(col, fade))
		}
	}
}

// drawRoad is the Light Path: a road of pale gold with arrowheads that run
// along it, the way the arrow flew.
func drawRoad(s spotLook) {
	f := bearing(s.at, s.yaw)
	h := s.width / 2
	fade := min(1, max(0, (s.life-s.age)/0.5))
	if s.still {
		fade = 1
	}
	a := func(n float64) uint8 { return uint8(n * fade) }
	long := s.length
	if !s.still {
		long *= min(1, s.age/0.3) // it rolls out
	}
	quad(f.p(0, -h, spotLift), f.p(long, -h, spotLift), f.p(long, h, spotLift), f.p(0, h, spotLift), faint(friendGold, a(80)))
	for _, e := range []float64{-1, 1} {
		quad(f.p(0, h*e, spotLift+0.01), f.p(long, h*e, spotLift+0.01), f.p(long, (h-0.14)*e, spotLift+0.01), f.p(0, (h-0.14)*e, spotLift+0.01), faint(partCream, a(240)))
	}
	const gap = 1.6
	slide := gap / 2
	if !s.still {
		slide = math.Mod(s.age*4, gap)
	}
	for d := slide; d < long-0.6; d += gap {
		for _, e := range []float64{-1, 1} {
			quad(f.p(d+0.5, 0, spotLift+0.02), f.p(d+0.85, 0, spotLift+0.02), f.p(d+0.35, h*0.7*e, spotLift+0.02), f.p(d, h*0.7*e, spotLift+0.02), faint(partCream, a(220)))
		}
	}
}

// drawTwistLaid draws a raised thing a Twist has a look for, and says
// whether it was one: The Whole Keep's walls with battlements, and Parting
// Gift's parcel.
func drawTwistLaid(l laidLook, now float64) bool {
	if l.what == proto.LaidTrap {
		drawParcel(l, now)
		return true
	}
	if l.look != "the_whole_keep" {
		return false
	}
	plain := l
	plain.look = ""
	drawLaid(plain, now)
	top := l.at[1] + l.up
	for from := -l.size[0] / 2; from < l.size[0]/2-0.3; from++ {
		drawSlab(l, from, from+0.55, 0.04, top, top+0.5, raisedA)
		drawSlab(l, from, from+0.55, 0.06, top+0.5, top+0.58, friendGold)
	}
	return true
}

// ribbonGreen is the vine a parcel is tied with: the leaves that hold who
// touches it.
var ribbonGreen = rl.NewColor(0x5E, 0x9E, 0x4C, 255)

// drawParcel draws a Parting Gift: a gold box tied with a green vine, with
// a bow on top.
func drawParcel(l laidLook, now float64) {
	at := l.at
	if now != 0 {
		at[1] += 0.06 * (1 + math.Sin(now*4)) // it cannot keep still
	}
	f := bearing(at, l.yaw)
	box := l
	box.at = at
	side := l.size[0] * 0.8
	box.size = [3]float64{side, side, side}
	drawSlab(box, -side/2, side/2, 0, at[1], at[1]+side*0.72, friendGold)
	drawSlab(box, -side/2-0.05, side/2+0.05, 0.05, at[1]+side*0.72, at[1]+side, partCream)
	drawSlab(box, -0.09, 0.09, 0.08, at[1], at[1]+side+0.02, ribbonGreen)
	cross := box
	cross.yaw += math.Pi / 2
	drawSlab(cross, -0.09, 0.09, 0.08, at[1], at[1]+side+0.02, ribbonGreen)
	knot := f.p(0, 0, side+0.05)
	for i := range 4 {
		sin, cos := math.Sincos(float64(i)*math.Pi/2 + math.Pi/4)
		end := f.p(0.34*cos, 0.34*sin, side+0.34)
		beam(knot, end, 0.06, ribbonGreen)
		rl.DrawSphereEx(end, 0.12, 5, 6, ribbonGreen)
	}
	beam(f.p(0, 0, side), f.p(0, 0, side+0.3), 0.08, partCream)
}

// drawCornerStar is where a Ricochet turned: a star of four points.
func drawCornerStar(u puffLook, right [3]float64) {
	share := u.age / puffTime
	r := 0.5 + 0.9*share
	a := uint8(255 * (1 - share*share))
	at := func(x, y float64) rl.Vector3 {
		return v3([3]float64{u.pos[0] + right[0]*x, u.pos[1] + y, u.pos[2] + right[2]*x})
	}
	const thin = 0.17
	for i := range 4 {
		s, c := math.Sincos(float64(i) * math.Pi / 2)
		s0, c0 := math.Sincos(float64(i)*math.Pi/2 - math.Pi/4)
		s1, c1 := math.Sincos(float64(i)*math.Pi/2 + math.Pi/4)
		quad(at(0, 0), at(thin*r*c0*1.6, thin*r*s0*1.6), at(r*c, r*s), at(thin*r*c1*1.6, thin*r*s1*1.6), faint([]rl.Color{partCream, friendGold}[i%2], a))
	}
}

// drawTwistShot draws an arrow a Twist has a look for, and says whether it
// was one: a Boomerang, bent and turning as it goes, and the bright arrow
// of a Ricochet or a Light Path in front of the plain one.
func drawTwistShot(s shotLook) bool {
	at := v3(s.at)
	switch s.look {
	case "boomerangs":
		turn := (s.at[0] + s.at[2]) * 1.3 // by where it is, so it turns as it flies
		f := bearing(s.at, turn)
		for k, e := range []float64{-1, 1} {
			sin, cos := math.Sincos(0.8 * e)
			a, b := f.p(0.3, 0, 0), f.p(0.3-0.95*cos, 0.95*sin, 0)
			beam(a, b, 0.08, arrowWood)
			beam(b, f.p(0.3-0.6*cos, 0.6*sin, 0), 0.11, []rl.Color{partCream, friendGold}[k])
		}
		rl.DrawSphereEx(f.p(0.3, 0, 0), 0.12, 5, 6, arrowTip)
		return true
	case "ricochet":
		// Its head is a small star.
		for _, d := range [][3]float64{{0, 1, 0}, {-s.dir[2], 0, s.dir[0]}, s.dir} {
			beam(alongV(at, d, 0.38), alongV(at, d, -0.38), 0.05, partCream)
		}
	case "light_path":
		for i := 1; i <= 5; i++ {
			if d := 0.5 * float64(i); d <= s.gone {
				p := alongV(at, s.dir, -d)
				rl.DrawCubeV(p, rl.NewVector3(0.16, 0.16, 0.16), partCream)
			}
		}
	}
	return false
}
