package combat

import "math"

// Meets says whether two grounds touch: the shape of one skill and what
// lies there of another (#484). Heights are judged as for a body (Inside).
func (a Area) Meets(b Area) bool {
	if !(math.Abs(a.At[1]-b.At[1]) <= Tall) {
		return false
	}
	if a.Form == Circle {
		return b.Inside(a.At, a.Radius)
	}
	if b.Form == Circle {
		return a.Inside(b.At, b.Radius)
	}
	p, q := a.corners(), b.corners()
	return len(p) > 0 && len(q) > 0 && !apart(p, q) && !apart(q, p)
}

// corners gives a ground as a convex shape. A ring counts whole, with its
// middle: whatever goes over it passes through the ring. So does a fan of
// more than half a circle.
func (a Area) corners() (out [][2]float64) {
	at := func(forward, right float64) {
		dx, dz := Turn(a.Facing, forward, right)
		out = append(out, [2]float64{a.At[0] + dx, a.At[2] + dz})
	}
	const sides = 24
	switch {
	case a.Form == Strip:
		at(0, -a.Width/2)
		at(a.Length, -a.Width/2)
		at(a.Length, a.Width/2)
		at(0, a.Width/2)
	case a.Form == Triangle:
		out = [][2]float64{{a.At[0], a.At[2]}, a.B, a.C}
	case a.Form == Sector && a.Arc <= math.Pi:
		at(0, 0)
		for i := range sides + 1 {
			sin, cos := math.Sincos(a.Arc * (float64(i)/sides - 0.5))
			at(a.Radius*cos, a.Radius*sin)
		}
	case a.Form == Sector || a.Form == Ring:
		for i := range sides {
			sin, cos := math.Sincos(2 * math.Pi * float64(i) / sides)
			at(a.Radius*cos, a.Radius*sin)
		}
	}
	return out
}

// apart says whether an edge of p has all of p on one side and all of q
// beyond it.
func apart(p, q [][2]float64) bool {
	for i, a := range p {
		b := p[(i+1)%len(p)]
		nx, nz := b[1]-a[1], a[0]-b[0]
		if math.Hypot(nx, nz) < 1e-9 {
			continue
		}
		span := func(of [][2]float64) (lo, hi float64) {
			lo, hi = math.Inf(1), math.Inf(-1)
			for _, c := range of {
				d := c[0]*nx + c[1]*nz
				lo, hi = min(lo, d), max(hi, d)
			}
			return lo, hi
		}
		plo, phi := span(p)
		qlo, qhi := span(q)
		if phi < qlo-1e-9 || qhi < plo-1e-9 {
			return true
		}
	}
	return false
}
