package keep

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The shapes of part K2 (format version 2): the Chasm, the ledges cut in
// the Crag's cliff, the terraces, the ramps and the statues. Like the
// others they are whole-number maths on half blocks.

const (
	// parapetWide is how wide a ledge's parapet is, at its outer edge.
	parapetWide = 2
	// deck is how thick a ramp's deck is.
	deck = 2
	// statueLeast is the shortest statue: below it the figure's parts are
	// under a block.
	statueLeast = 20
	// pedestalCap is how thick a pedestal's cap is, a block wider than
	// its pillar.
	pedestalCap = 3
)

// landFunc gives the height of the land's surface (the first block of
// air over it) at the column x, z, both over and from the Keep's middle at
// the Crag's top; ok is false where it is not known.
type landFunc func(x, z int) (y int, ok bool)

// cross is the cross product of two directions, x and z.
func cross(a, b [2]int) int64 { return int64(a[0])*int64(b[1]) - int64(a[1])*int64(b[0]) }

// floorDiv divides, rounding down; b > 0.
func floorDiv(a, b int64) int64 {
	q := a / b
	if a%b != 0 && a < 0 {
		q--
	}
	return q
}

// chasm opens the ring between the Crag and the Chasm's outer edge from
// its floor to the sky.
func (p *Plan) chasm(out emit) {
	c := p.Chasm
	for x := -c.Outer; x < c.Outer; x++ {
		for z := -c.Outer; z < c.Outer; z++ {
			dx, dz := 2*x+1, 2*z+1
			if within(dx, dz, 2*c.Outer) && !within(dx, dz, 2*p.Crag.Radius) {
				out(x, z, c.Floor, sky, world.Air)
			}
		}
	}
}

// floorAt gives the ledge's floor at the doubled point x2, z2, and whether
// the ledge holds that point: in its band, and on the way round from From
// to To. The floor rises from Y[0] to Y[1] by the share of the way round,
// measured by the cross products with From and To, so it is the same at
// a point and at its mirror on the mirrored ledge.
func (l Ledge) floorAt(x2, z2 int) (int, bool) {
	if !within(x2, z2, 2*l.Outer) || within(x2, z2, 2*l.Inner) {
		return 0, false
	}
	turn := cross(l.From, l.To)
	pt := [2]int{x2, z2}
	a, b := cross(l.From, pt), cross(pt, l.To)
	if turn < 0 {
		a, b = -a, -b
	}
	if a < 0 || b < 0 || a+b == 0 {
		return 0, false
	}
	return l.Y[0] + int(floorDiv(int64(l.Y[1]-l.Y[0])*a, a+b)), true
}

// box gives a square of columns round the middle that holds the ledge.
func (l Ledge) box() (x0, z0, x1, z1 int) {
	x0, z0, x1, z1 = l.Outer, l.Outer, -l.Outer, -l.Outer
	// The corners of the band, and the four ways along the axes inside it.
	// Only for speed: floorAt decides each column.
	ways := [][2]float64{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	for _, d := range [][2]int{l.From, l.To} {
		n := math.Hypot(float64(d[0]), float64(d[1]))
		ways = append(ways, [2]float64{float64(d[0]) / n, float64(d[1]) / n})
	}
	for i, w := range ways {
		if i < 4 {
			if _, in := l.floorAt(int(w[0]*float64(2*l.Outer-2)), int(w[1]*float64(2*l.Outer-2))); !in {
				continue
			}
		}
		for _, r := range []int{l.Inner, l.Outer} {
			x, z := int(math.Floor(w[0]*float64(r))), int(math.Floor(w[1]*float64(r)))
			x0, z0, x1, z1 = min(x0, x), min(z0, z), max(x1, x), max(z1, z)
		}
	}
	return max(x0-2, -l.Outer), max(z0-2, -l.Outer), min(x1+2, l.Outer), min(z1+2, l.Outer)
}

// spans cuts the ledge: open from its floor to the sky, with a parapet
// along its outer edge.
func (l Ledge) spans(out emit) {
	x0, z0, x1, z1 := l.box()
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			dx, dz := 2*x+1, 2*z+1
			f, in := l.floorAt(dx, dz)
			if !in {
				continue
			}
			out(x, z, f, sky, world.Air)
			// A paved road on a bed of rock, so the cliff's broken bands
			// under it leave no hole.
			out(x, z, f-2, f-1, world.CragRock)
			out(x, z, f-1, f, world.Flagstone)
			if l.Parapet > 0 && !within(dx, dz, 2*(l.Outer-parapetWide)) {
				out(x, z, f, f+l.Parapet, world.KeepStone)
				if hash(mx(x), 0, z, 6)%lanternOdds == 0 {
					out(x, z, f+l.Parapet, f+l.Parapet+1, world.Lantern)
				}
			}
		}
	}
}

// inPolygon reports whether the doubled point x2, z2 is inside the closed
// outline of points, by counting the edges a line from it to +x crosses.
func inPolygon(pts [][2]int, x2, z2 int) bool {
	in := false
	for i, a := range pts {
		b := pts[(i+1)%len(pts)]
		ax, az, bx, bz := 2*a[0], 2*a[1], 2*b[0], 2*b[1]
		if (az > z2) == (bz > z2) {
			continue
		}
		// Left of the crossing: x2 < ax + (z2-az)(bx-ax)/(bz-az).
		l, r := int64(x2-ax)*int64(bz-az), int64(z2-az)*int64(bx-ax)
		if bz > az && l < r || bz < az && l > r {
			in = !in
		}
	}
	return in
}

// spans lays a terrace: stone from the Crag's top up to its top inside its
// outline, and its parapet along the edge.
func (t Terrace) spans(out emit) {
	x0, z0, x1, z1 := t.Points[0][0], t.Points[0][1], t.Points[0][0], t.Points[0][1]
	segs := make([]segment, len(t.Points))
	for i, a := range t.Points {
		segs[i] = seg(a, t.Points[(i+1)%len(t.Points)])
		x0, z0, x1, z1 = min(x0, a[0]), min(z0, a[1]), max(x1, a[0]), max(z1, a[1])
	}
	edge := int64(2 * t.Edge)
	for x := x0 - 1; x <= x1; x++ {
		for z := z0 - 1; z <= z1; z++ {
			px, pz := 2*x+1, 2*z+1
			if !inPolygon(t.Points, px, pz) {
				continue
			}
			out(x, z, 0, t.Top-1, world.KeepStone)
			out(x, z, t.Top-1, t.Top, world.Flagstone)
			if t.Edge == 0 {
				continue
			}
			bestD, at, l2 := int64(-1), int64(0), int64(0)
			for _, s := range segs {
				d2, tt, sl2 := s.near(px, pz)
				if bestD < 0 || d2 < bestD || d2 == bestD && fromMiddle(tt, sl2) < fromMiddle(at, l2) {
					bestD, at, l2 = d2, tt, sl2
				}
			}
			if bestD > edge*edge {
				continue
			}
			top := t.Top + t.Parapet
			if t.Crenel > 0 && (fromMiddle(at, l2)/2/t.Crenel)%2 == 1 {
				top -= t.Crenel
			}
			out(x, z, t.Top, top, world.KeepStone)
		}
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// landAt is the highest land under the corner of columns at a ramp's end:
// the four columns round it, so the same either side of a mirror.
func landAt(land landFunc, x, z int) (int, bool) {
	best, found := 0, false
	for _, c := range [][2]int{{x - 1, z - 1}, {x, z - 1}, {x - 1, z}, {x, z}} {
		if y, ok := land(c[0], c[1]); ok && (!found || y > best) {
			best, found = y, true
		}
	}
	return best, found
}

// spans lays a ramp: its deck, the stone under it, the air over it, and
// its parapets or covered walls.
func (m Ramp) spans(out emit, land landFunc) {
	y0, y1 := m.From[1], m.To[1]
	if land != nil {
		if y, ok := landAt(land, m.From[0], m.From[2]); ok && m.Land == LandFrom {
			y0 = y
		}
		if y, ok := landAt(land, m.To[0], m.To[2]); ok && m.Land == LandTo {
			y1 = y
		}
	}
	ax, az, bx, bz := 2*m.From[0], 2*m.From[2], 2*m.To[0], 2*m.To[2]
	vx, vz := int64(bx-ax), int64(bz-az)
	l2 := vx*vx + vz*vz
	length := max(isqrt(l2), 1)
	half := int64(m.Width) // the doubled half-width
	in := half - 2         // one block in from each side
	x0, x1 := min(m.From[0], m.To[0])-m.Width, max(m.From[0], m.To[0])+m.Width
	z0, z1 := min(m.From[2], m.To[2])-m.Width, max(m.From[2], m.To[2])+m.Width
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			wx, wz := int64(2*x+1-ax), int64(2*z+1-az)
			t := wx*vx + wz*vz
			if t < 0 || t > l2 {
				continue
			}
			c := wx*vz - wz*vx
			d2 := (c*c + l2 - 1) / l2
			if d2 > half*half {
				continue
			}
			f := y0 + int(floorDiv(int64(y1-y0)*t, l2))
			edge := d2 > in*in
			// A stair of giant steps: the middle climbs Steps at a time, a
			// step up as soon as the climb passes its foot, so the top tread
			// is level with the stair's top. The keeper stairs each side,
			// inside the parapets, climb a block at a time.
			lane := int64(in - 2*int64(m.Keeper))
			if m.Steps > 0 && !edge && (m.Keeper == 0 || d2 <= lane*lane) {
				n := int64((y1 - y0) / m.Steps)
				if y1 < y0 {
					n = -n
				}
				k := -floorDiv(-abs64(n)*t, l2) // rounded up
				if y1 < y0 {
					k = -k
				}
				f = y0 + m.Steps*int(k)
			}
			switch m.Under {
			case UnderFill:
				out(x, z, m.Down, f, world.KeepStone)
			case UnderArches:
				out(x, z, f-deck, f, world.KeepStone)
				k := int(t/length/2) % (m.Span + m.Pier)
				if k < m.Pier {
					out(x, z, m.Down, f-deck, world.KeepStone)
					break
				}
				// A round arch: its crown one block under the deck.
				dx := int64(2*(k-m.Pier) + 1 - m.Span)
				r := int64(m.Span)
				spring := f - deck - 1 - m.Span/2
				if top := spring + int(isqrt(r*r-dx*dx)/2); top < f-deck {
					out(x, z, top, f-deck, world.KeepStone)
				}
			case UnderArch:
				u := 2*t - l2
				out(x, z, f-deck-int(int64(m.Depth-deck)*u*u/(l2*l2)), f, world.KeepStone)
			default:
				out(x, z, f-deck, f, world.KeepStone)
			}
			// The road is paved.
			out(x, z, f-1, f, world.Flagstone)
			if m.Clear > 0 {
				b := world.Air
				if edge && m.Covered {
					b = world.KeepStone
				}
				out(x, z, f, f+m.Clear, b)
			}
			if edge && m.Parapet > 0 && !m.Covered {
				out(x, z, f, f+m.Parapet, world.KeepStone)
				// A lantern on the parapet every lanternEvery blocks, so
				// the way is lit at night.
				if int(t/length/2)%lanternEvery == lanternEvery/2 {
					out(x, z, f+m.Parapet, f+m.Parapet+1, world.Lantern)
				}
			}
			if m.Covered {
				out(x, z, f+m.Clear, f+m.Clear+deck, world.KeepStone)
			}
		}
	}
}

// statue is a giant keeper's figure, in thousandths of its height: a long
// robe, a body, a hooded head, and arms down to the hands on the pommel of
// a sword standing point down in front of them.
type statuePart struct {
	kind int // ball, capsule or box
	// a and b are the ends of a capsule, the middle of a ball, or a box's
	// corners: across (from the middle line), up, forward.
	a, b [3]int
	r    int // a ball's or a capsule's radius
}

const (
	ball = iota
	capsule
	box
)

var statueParts = []statuePart{
	{kind: ball, a: [3]int{140, 705, 0}, r: 62},                             // shoulders
	{kind: ball, a: [3]int{-140, 705, 0}, r: 62},                            //
	{kind: ball, a: [3]int{0, 858, 6}, r: 70},                               // head
	{kind: ball, a: [3]int{0, 915, -12}, r: 90},                             // hood, up to the top
	{kind: capsule, a: [3]int{0, 735, 0}, b: [3]int{0, 800, 0}, r: 46},      // neck
	{kind: capsule, a: [3]int{150, 700, 0}, b: [3]int{122, 572, 75}, r: 44}, // upper arms
	{kind: capsule, a: [3]int{-150, 700, 0}, b: [3]int{-122, 572, 75}, r: 44},
	{kind: capsule, a: [3]int{122, 572, 75}, b: [3]int{32, 560, 160}, r: 38}, // forearms
	{kind: capsule, a: [3]int{-122, 572, 75}, b: [3]int{-32, 560, 160}, r: 38},
	{kind: ball, a: [3]int{0, 560, 165}, r: 46},                      // hands
	{kind: box, a: [3]int{-28, 0, 152}, b: [3]int{28, 470, 180}},     // blade
	{kind: box, a: [3]int{-110, 470, 140}, b: [3]int{110, 505, 192}}, // guard
	{kind: box, a: [3]int{-18, 505, 154}, b: [3]int{18, 600, 178}},   // grip
	{kind: ball, a: [3]int{0, 618, 166}, r: 32},                      // pommel
}

// The poses a statue may stand in.
const (
	PoseSword = "sword"
	PoseFlame = "flame"
)

// flameParts are a giant keeper holding a brazier of embers high over its
// head in its right hand, its left arm at its side, in thousandths of the
// height of its body (flameBody of the statue's): the robe and the body are
// the sword pose's. It is the first figure anybody meets in the Keep, so its
// face is broad and flat, with no step across it to make a scowl of, over a
// full beard that stands on its shoulders.
var flameParts = []statuePart{
	{kind: ball, a: [3]int{140, 705, 0}, r: 62}, // shoulders
	{kind: ball, a: [3]int{-140, 705, 0}, r: 62},
	{kind: box, a: [3]int{-85, 795, 0}, b: [3]int{85, 937, 85}},               // face
	{kind: box, a: [3]int{-60, 735, 0}, b: [3]int{60, 795, 85}},               // beard
	{kind: ball, a: [3]int{0, 895, -40}, r: 115},                              // hood
	{kind: capsule, a: [3]int{0, 735, 0}, b: [3]int{0, 770, 0}, r: 85},        // neck
	{kind: capsule, a: [3]int{-150, 700, 0}, b: [3]int{-175, 540, 10}, r: 44}, // the left arm, down
	{kind: capsule, a: [3]int{-175, 540, 10}, b: [3]int{-160, 400, 40}, r: 38},
	{kind: ball, a: [3]int{-158, 385, 44}, r: 44},
	{kind: capsule, a: [3]int{150, 700, 0}, b: [3]int{235, 860, 20}, r: 44}, // the right arm, up
	{kind: capsule, a: [3]int{235, 860, 20}, b: [3]int{200, 1030, 30}, r: 38},
	{kind: ball, a: [3]int{198, 1045, 30}, r: 44},
}

// flameBody is how much of a flame statue's height its body takes, in
// thousandths: the brazier is held over it, up to the top.
const flameBody = 880

// The brazier a giant holds up in the flame pose: its middle (across, up,
// forward) and its radius, in thousandths of the statue's height, the
// height of its brim, and the top of the embers heaped in it.
var (
	brazierAt                      = [3]int{176, 935, 26}
	brazierR, brazierRim, emberTop = 62, 955, 1000
)

// statueBlock gives the block of a statue's figure at the doubled point
// (across, up, forward) from its middle at its feet, in a statue of
// doubled height h2 standing in a pose: pale stone, the brazier's iron and
// its embers, or air.
func statueBlock(pose string, u, v, w, h2 int64) world.BlockID {
	if pose != PoseFlame {
		if inStatue(u, v, w, h2, h2, statueParts) {
			return world.KeepStonePale
		}
		return world.Air
	}
	d := func(k int) int64 { return h2 * int64(k) / 1000 }
	// The brazier: an iron cup, its brim level, the embers heaped over it.
	bu, bw, r := u-d(brazierAt[0]), w-d(brazierAt[2]), d(brazierR)
	across := bu*bu + bw*bw
	switch {
	case v >= d(brazierRim) && v < d(emberTop):
		// The embers: a mound, narrowing to its top.
		top := d(emberTop) - d(brazierRim)
		rr := r * (top - (v - d(brazierRim))) / max(top, 1)
		if across <= rr*rr {
			return world.Embers
		}
	case v >= d(brazierAt[1]) && v < d(brazierRim):
		// The cup, widening from its foot to its brim.
		rr := r * (v - d(brazierAt[1]) + d(20)) / max(d(brazierRim)-d(brazierAt[1])+d(20), 1)
		if across <= rr*rr {
			if v >= d(brazierRim)-d(12) && across <= (rr-d(14))*(rr-d(14)) {
				return world.Embers
			}
			return world.Iron
		}
	}
	// The figure, its body in flameBody of the height.
	if inStatue(u, v, w, h2*flameBody/1000, h2, flameParts) {
		return world.KeepStonePale
	}
	return world.Air
}

// inStatue reports whether the doubled point (across, up, forward) from
// the statue's middle at its feet is in a figure of doubled height h2 made
// of parts, nothing of it at top or over.
func inStatue(u, v, w, h2, top int64, parts []statuePart) bool {
	d := func(k int) int64 { return h2 * int64(k) / 1000 }
	switch {
	case v < 0 || v >= top:
		return false
	case v <= d(480):
		// The robe, wide at the hem and narrowing to the waist.
		ru := d(160) - (d(160)-d(110))*v/max(d(480), 1)
		rw := ru * 8 / 10
		if u*u*rw*rw+w*w*ru*ru <= ru*ru*rw*rw {
			return true
		}
	case v <= d(740):
		// The body, widening to the shoulders.
		ru := min(d(165), d(110)+(d(165)-d(110))*(v-d(480))/max(d(720)-d(480), 1))
		rw := d(85)
		if u*u*rw*rw+w*w*ru*ru <= ru*ru*rw*rw {
			return true
		}
	}
	for _, p := range parts {
		a := [3]int64{d(p.a[0]), d(p.a[1]), d(p.a[2])}
		switch p.kind {
		case ball:
			r := d(p.r)
			if (u-a[0])*(u-a[0])+(v-a[1])*(v-a[1])+(w-a[2])*(w-a[2]) <= r*r {
				return true
			}
		case capsule:
			b := [3]int64{d(p.b[0]), d(p.b[1]), d(p.b[2])}
			if dist3(a, b, [3]int64{u, v, w}) <= d(p.r)*d(p.r) {
				return true
			}
		case box:
			b := [3]int64{d(p.b[0]), d(p.b[1]), d(p.b[2])}
			if u >= a[0] && u <= b[0] && v >= a[1] && v <= b[1] && w >= a[2] && w <= b[2] {
				return true
			}
		}
	}
	return false
}

// dist3 is the squared distance from p to the segment a to b, rounded up.
func dist3(a, b, p [3]int64) int64 {
	var v, w [3]int64
	var l2, t int64
	for i := range 3 {
		v[i], w[i] = b[i]-a[i], p[i]-a[i]
		l2 += v[i] * v[i]
		t += w[i] * v[i]
	}
	var d2 int64
	switch {
	case l2 == 0 || t <= 0:
		for i := range 3 {
			d2 += w[i] * w[i]
		}
		return d2
	case t >= l2:
		for i := range 3 {
			e := p[i] - b[i]
			d2 += e * e
		}
		return d2
	}
	// |w|² - t²/l2
	var ww int64
	for i := range 3 {
		ww += w[i] * w[i]
	}
	return ww - t*t/l2
}

// statueReach is how far from its middle a statue's figure reaches, in
// thousandths of its height: the guard and the robe.
const statueReach = 200

// flameReach is statueReach for the flame pose: the arm held up.
const flameReach = 300

// spans lays a statue: its pedestal, a square pillar with a wider cap,
// then the figure on it, facing its way.
func (s Statue) spans(out emit) {
	half := s.Width // the doubled half-side
	h2 := int64(2 * s.Height)
	reach := s.Height*statueReach/1000 + 2
	if s.Pose == PoseFlame {
		reach = s.Height*flameReach/1000 + 2
	}
	r := max(reach, s.Width/2+1)
	for x := s.At[0] - r; x < s.At[0]+r; x++ {
		for z := s.At[1] - r; z < s.At[1]+r; z++ {
			px, pz := 2*(x-s.At[0])+1, 2*(z-s.At[1])+1
			if abs(px) < half && abs(pz) < half {
				// The pillar is a block in from the cap's edge.
				if abs(px) < half-2 && abs(pz) < half-2 {
					out(x, z, s.Pedestal, s.Base-pedestalCap, world.KeepStoneDark)
				}
				out(x, z, s.Base-pedestalCap, s.Base, world.KeepStone)
			}
			u, w := int64(px), int64(pz)
			switch s.Facing {
			case "north":
				u, w = -u, -w
			case "east":
				u, w = -int64(pz), int64(px)
			case "west":
				u, w = int64(pz), -int64(px)
			}
			start, last := 0, world.Air
			for y := 0; y <= s.Height; y++ {
				b := world.Air
				if y < s.Height {
					b = statueBlock(s.Pose, u, int64(2*y+1), w, h2)
				}
				if b != last {
					if last != world.Air {
						out(x, z, s.Base+start, s.Base+y, last)
					}
					start, last = y, b
				}
			}
		}
	}
}
