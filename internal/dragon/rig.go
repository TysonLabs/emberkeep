package dragon

import (
	"math"
	"slices"
	"sync"
)

// The bones, in order. Bone 0 breathes; the neck, the tail and the arms are
// worked out from where the head, the tip and the paws are.
const (
	boneBody = iota
	boneWingOut
	boneWingIn
	boneFoot
	boneTail
	boneNeck   = boneTail + tailBones
	boneHead   = boneNeck + neckBones
	boneEarR   = boneHead + 1
	boneEarL   = boneHead + 2
	boneBrowR  = boneHead + 3
	boneBrowL  = boneHead + 4
	boneIris   = boneHead + 5
	boneUpperR = boneHead + 6
	boneForeR  = boneHead + 7
	bonePawR   = boneHead + 8
	boneUpperL = boneHead + 9
	boneForeL  = boneHead + 10
	bonePawL   = boneHead + 11
	bones      = boneHead + 12
)

// Sculpt makes the dragon's parts: fine, or coarser with well under half the
// faces for a slow computer. It is work for a second or so, so do it before
// the scene opens. The parts are kept, and nobody may change them.
func Sculpt(fine bool) []Part {
	if fine {
		return sculptFine()
	}
	return sculptCoarse()
}

var (
	sculptFine   = sync.OnceValue(func() []Part { return sculpt(3.75, 6) }) // near the giants' voxels
	sculptCoarse = sync.OnceValue(func() []Part { return sculpt(2.25, 4.5) })
)

func sculpt(bodyPer, headPer float64) []Part {
	var out []Part
	part := func(bone int, show string, per float64, lo, hi V3, want func(paint) bool, of func(V3) paint) {
		if q := carve(per, lo, hi, of).faces(coat, want); len(q) > 0 {
			out = append(out, Part{Bone: bone, Show: show, PerBlock: per, Quads: q})
		}
	}
	one := func(c ...paint) func(paint) bool { return func(p paint) bool { return slices.Contains(c, p) } }
	flip := func(of func(V3) paint) func(V3) paint {
		return func(p V3) paint { return of(V3{-p[0], p[1], p[2]}) }
	}
	round := func(r float64) (lo, hi V3) { return V3{-r, -r, -r}, V3{r, r, r} }

	low, high := V3{-26, 0, -26}, V3{27, 19, 21}
	part(boneBody, "", bodyPer, low, high, nil, bodyAt)
	part(boneWingOut, "", bodyPer, low, high, nil, wingAt(1))
	part(boneWingIn, "", bodyPer, low, high, nil, wingAt(-1))
	part(boneFoot, "", bodyPer, V3{-4, 0, -4}, V3{4, 5, 10}, nil, footShape)
	for i := range tailBones {
		part(boneTail+i, "", bodyPer, V3{-4, -4, -4}, V3{4, 5, 7}, nil, tailAt(i))
	}
	lo, hi := round(7)
	for i := range neckBones {
		part(boneNeck+i, "", bodyPer, lo, hi, nil, neckAt(i))
	}
	lo, hi = V3{-6.5, -6, -8}, V3{6.5, 8.5, 9}
	part(boneHead, "", headPer, lo, hi, func(p paint) bool { return p < eyeMark }, headAt)
	for _, f := range eyeFaces {
		part(boneHead, f, headPer, lo, hi, one(white, iris, lash, lid), eyeAt(f))
	}
	for _, f := range mouthFaces {
		part(boneHead, f, headPer, lo, hi, one(lip, lash, tongue, mouthIn), mouthAt(f))
	}
	for _, side := range [2]float64{-1, 1} {
		part(boneIris, EyesOpen, headPer, lo, hi, nil, irisAt(side, false))
		part(boneIris, EyesHalf, headPer, lo, hi, nil, irisAt(side, true))
	}
	part(boneIris, EyesPeek, headPer, lo, hi, nil, irisAt(-1, true))
	lo, hi = V3{-3.5, -7.5, -3}, V3{3.5, 2, 3}
	part(boneEarR, "", headPer, lo, hi, nil, flip(earAt))
	part(boneEarL, "", headPer, lo, hi, nil, earAt)
	part(boneBrowR, "", headPer, V3{-2, -1, -1}, V3{2, 1, 1}, nil, browAt)
	part(boneBrowL, "", headPer, V3{-2, -1, -1}, V3{2, 1, 1}, nil, browAt)
	lo, hi = V3{-4, -4, -4}, V3{4, 4, 13}
	for _, b := range [2]int{boneUpperR, boneUpperL} {
		part(b, "", bodyPer, lo, hi, nil, upperAt)
		part(b+1, "", bodyPer, lo, hi, nil, foreAt)
		part(b+2, "", headPer, lo, hi, nil, pawAt)
	}
	return out
}

// A stance is everything that moves, as numbers that may be mixed.
const (
	sHead   = iota // the middle of the head
	sTurn          // its yaw, pitch (nose down) and roll, in degrees
	sNeck          // the way the neck leaves the chest
	sHandR         // the wrist of the right arm, the one round the egg
	sElbowR        // where that elbow is drawn to
	sPointR        // the way its fingers go
	sBackR         // the way the back of the paw looks
	sHandL
	sElbowL
	sPointL
	sBackL
	sFace // how much each paw is on the face, right and left, and how far the right one is let down, in blocks
	sTail // the tip of the tail
	sBend // the bend before it
	sEarR // degrees out from the head, forward, and round
	sEarL
	sBrow   // worry 0 to 1, and how far both are lifted
	sGaze   // where the eyes look, -1 to 1 to its left and up
	sFoot   // the back foot's toes, degrees up
	sBreath // how deep, 1 asleep, and the breaths a minute
	sWing   // degrees the outer wing is lifted
	stanceN
)

type stance [stanceN]V3

func (a *stance) mix(b *stance, t float64) (out stance) {
	for i := range a {
		out[i] = mix(a[i], b[i], t)
	}
	return out
}

var (
	shoulderR = V3{11.2, 5.0, 5.2}
	shoulderL = V3{18.6, 5.2, 4.2}
	earAtHead = V3{4.5, 2.6, -1.2}
	browAtH   = V3{2.5, 3.0, 3.42}
)

// place works out every bone. phase is the breath's, 0 to 1.
func (s *stance) place(phase float64) []Placed {
	out := make([]Placed, bones)
	one := [3]V3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}

	// In quickly, out slowly, and a rest before the next.
	b := 0.0
	switch {
	case phase < 0.40:
		b = ease(phase / 0.40)
	case phase < 0.88:
		b = 1 - ease((phase-0.40)/0.48)
	}
	b *= s[sBreath][0]
	body := Placed{Turn: [3]V3{{1 + 0.014*b, 0, 0}, {0, 1 + 0.055*b, 0}, {0, 0, 1 + 0.014*b}}}
	out[boneBody] = body
	out[boneWingIn] = body
	// The outer wing lifts about the line from its shoulder to its tip.
	hinge := V3{17, 11, -6}
	lift := (s[sWing][0] + 1.2*b) * math.Pi / 180
	axis := unit(V3{-0.62, 0, -0.78})
	about := func(v V3) V3 { // Rodrigues' turn
		sn, cs := math.Sincos(-lift)
		return add(add(mul(v, cs), mul(cross(axis, v), sn)), mul(axis, dot(axis, v)*(1-cs)))
	}
	w := Placed{Turn: [3]V3{about(one[0]), about(one[1]), about(one[2])}}
	w.At = sub(hinge, w.To(hinge))
	out[boneWingOut] = Placed{Turn: inner(body.Turn, w.Turn), At: body.To(w.At)}

	out[boneFoot] = Placed{Turn: turned(192, -s[sFoot][0], 0), At: footAt}

	// The tail, on from its last knot.
	line := spine()
	from := line[len(line)-1].at
	way := unit(sub(from, line[len(line)-3].at))
	rod(out[boneTail:boneTail+tailBones], tailLong/tailBones, from, add(from, mul(way, 3.5)), s[sBend], s[sTail], V3{0, 1, 0}, V3{0, 1, 0})

	// The head, and the neck to it. The neck keeps its length: near, it
	// bows, and far, it reaches.
	head := Placed{Turn: turned(s[sTurn][0], s[sTurn][1], s[sTurn][2]), At: s[sHead]}
	head.At[1] += 0.35 * b
	out[boneHead] = head
	start, end := body.To(chestAt), head.To(V3{0, -0.6, -2.6})
	a, z := unit(s[sNeck]), head.Turn[2]
	lo, hi := 1.0, 16.0
	curve := func(k float64) (p, q V3) { return add(start, mul(a, k)), sub(end, mul(z, k*0.8)) }
	for range 18 {
		k := (lo + hi) / 2
		p, q := curve(k)
		if bezierLong(start, p, q, end) < neckLong+1.5 {
			lo = k
		} else {
			hi = k
		}
	}
	p, q := curve(lo)
	rod(out[boneNeck:boneNeck+neckBones], neckLong/neckBones, start, p, q, end, V3{0.2, 1, -0.2}, head.Turn[1])

	for i, side := range [2]float64{-1, 1} {
		e := s[sEarR+i]
		t := inner(head.Turn, inner(turned(0, 0, side*e[0]), inner(turned(side*e[2], 0, 0), turned(0, -e[1], 0))))
		out[boneEarR+i] = Placed{Turn: t, At: head.To(V3{side * earAtHead[0], earAtHead[1], earAtHead[2]})}
		w := s[sBrow]
		out[boneBrowR+i] = Placed{
			Turn: inner(head.Turn, inner(turned(side*24, -14, 0), turned(0, 0, side*lerp(-4, -27, w[0])))),
			At:   head.To(V3{side * (browAtH[0] - 0.25*w[0]), browAtH[1] + w[1], browAtH[2]}),
		}
	}
	out[boneIris] = Placed{Turn: head.Turn, At: head.To(V3{0.24 * s[sGaze][0], 0.16 * s[sGaze][1], 0})}

	for i, side := range [2]float64{-1, 1} {
		k := i * (sHandL - sHandR)
		hand, elbow, point, back := s[sHandR+k], s[sElbowR+k], unit(s[sPointR+k]), unit(s[sBackR+k])
		if f := ease(s[sFace][i]); f > 0 {
			drop := 0.0
			if i == 0 {
				drop = s[sFace][2]
			}
			on := head.To(V3{side * 3.15, -2.5 - drop, 6.2 + 0.2*drop})
			hand = mix(hand, on, f)
			point = unit(mix(point, unit(head.dir(V3{-side * 0.18, 1, -0.10})), f))
			back = unit(mix(back, head.dir(V3{side * 0.25, 0.1, 1}), f))
		}
		sh := body.To([2]V3{shoulderR, shoulderL}[i])
		mid, tip := bend(sh, hand, elbow, upperLong, foreLong)
		up := V3{0, 1, 0}
		long := func(a, b V3, l float64) [3]V3 {
			t := frame(sub(b, a), up)
			t[2] = mul(t[2], length(sub(b, a))/l)
			return t
		}
		out[boneUpperR+3*i] = Placed{Turn: long(sh, mid, upperLong), At: sh}
		out[boneForeR+3*i] = Placed{Turn: long(mid, tip, foreLong), At: mid}
		out[bonePawR+3*i] = Placed{Turn: frame(point, back), At: tip}
	}
	return out
}

func (p Placed) dir(v V3) V3 { return sub(p.To(v), p.At) }

// bend finds the elbow of an arm from a to b, drawn towards pull. An arm
// that is too short reaches as far as it can.
func bend(a, b, pull V3, la, lb float64) (elbow, tip V3) {
	way := sub(b, a)
	d := length(way)
	z := unit(way)
	if m := (la + lb) * 0.995; d > m {
		d = m
	}
	d = max(d, 2)
	tip = add(a, mul(z, d))
	x := (la*la - lb*lb + d*d) / (2 * d)
	h := math.Sqrt(max(la*la-x*x, 0))
	side := sub(pull, a)
	side = sub(side, mul(z, dot(side, z)))
	return add(a, add(mul(z, x), mul(unit(side), h))), tip
}

func bezier(a, b, c, d V3, t float64) V3 {
	u := 1 - t
	return add(add(mul(a, u*u*u), mul(b, 3*u*u*t)), add(mul(c, 3*u*t*t), mul(d, t*t*t)))
}

const bezierSteps = 40

func bezierLong(a, b, c, d V3) (long float64) {
	was := a
	for i := 1; i <= bezierSteps; i++ {
		at := bezier(a, b, c, d, float64(i)/bezierSteps)
		long += length(sub(at, was))
		was = at
	}
	return long
}

// rod puts a row of bones along a curve, each stretched by as much as the
// curve is longer than they are.
func rod(out []Placed, step float64, a, b, c, d, upA, upD V3) {
	var at [bezierSteps + 1]V3
	var long [bezierSteps + 1]float64
	for i := range at {
		at[i] = bezier(a, b, c, d, float64(i)/bezierSteps)
		if i > 0 {
			long[i] = long[i-1] + length(sub(at[i], at[i-1]))
		}
	}
	find := func(s float64) V3 {
		i := 1
		for i < bezierSteps && long[i] < s {
			i++
		}
		return mix(at[i-1], at[i], (s-long[i-1])/max(long[i]-long[i-1], 1e-9))
	}
	n := float64(len(out))
	each := long[bezierSteps] / n
	for i := range out {
		p, q := find(each*float64(i)), find(each*float64(i+1))
		t := frame(sub(q, p), mix(upA, upD, (float64(i)+0.5)/n))
		t[2] = mul(t[2], each/step)
		out[i] = Placed{Turn: t, At: mul(add(p, q), 0.5)}
	}
}
