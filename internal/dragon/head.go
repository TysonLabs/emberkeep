package dragon

import "math"

// The head is round and wide, with a short soft nose, low cheeks and large
// eyes set wide apart: the face of something young. Its middle is 0, 0, 0
// and it looks along z.

const (
	eyeX, eyeY = 2.75, 0.55
	eyeWide    = 1.5
	eyeHigh    = 1.8
)

func skullSkin(p V3) float64 {
	q := V3{math.Abs(p[0]), p[1], p[2]}
	d := oval(q, V3{0, 0.7, -0.4}, V3{5.1, 4.5, 4.7})
	d = melt(d, oval(q, V3{2.9, -1.9, 1.9}, V3{2.5, 2.1, 2.5}), 1.6)  // the cheeks
	d = melt(d, oval(q, V3{0, -1.5, 4.2}, V3{3.15, 2.15, 3.3}), 1.5)  // the nose
	d = melt(d, oval(q, V3{1.1, -0.75, 6.0}, V3{1.1, 1.0, 1.1}), 0.8) // round the nostrils
	return min(d, oval(q, V3{eyeX, eyeY, 2.7}, V3{1.75, 2.0, 1.75}))  // the eyes stand out a little
}

// eyeSpot gives a place on the front of an eye: 1 at its rim, with y up.
func eyeSpot(p V3) (x, y, r float64) {
	x, y = (math.Abs(p[0])-eyeX)/eyeWide, (p[1]-eyeY)/eyeHigh
	return x, y, math.Hypot(x, y)
}

func inEye(p V3) bool {
	_, _, r := eyeSpot(p)
	return p[2] > 2.2 && r <= 1
}

// mouthSpot is the part of the nose that the mouths are painted on.
func inMouth(p V3) bool {
	return p[2] > 4.2 && math.Abs(p[0]) < 2.3 && p[1] < -1.5 && p[1] > -3.35
}

// Pieces of the face that change are marks above any colour, so that the
// head hides behind them and each face has just its own.
const (
	eyeMark paint = 40 + iota
	mouthMark
)

func headAt(p V3) paint {
	d := skullSkin(p)
	q := V3{math.Abs(p[0]), p[1], p[2]}
	if d < 0 {
		if d > -0.5 {
			if inEye(p) {
				return eyeMark
			}
			if inMouth(p) {
				return mouthMark
			}
			if p[2] > 5.4 && math.Hypot((q[0]-1.15)/0.30, (p[1]+0.45)/0.26) < 1 {
				return brownDeep // a nostril
			}
		}
		if p[2] > 1 && math.Hypot((q[0]-4.0)/1.05, (p[1]+1.75)/0.75) < 1 {
			return blush
		}
		if p[2] > 2 && p[1] < -1.35-0.02*q[0]*q[0] || p[1] < -2.4 {
			return cream // the muzzle and the chin
		}
		if p[1] > -0.2 && q[0] < 0.95-0.12*(p[1]-0.3) && p[2] > 1.5 {
			return goldPale // a stripe up the nose
		}
		if p[2] < 2.4 && p[1] > 1.2 && speck(p, 2.1, 0.45, 0.38) {
			return brown
		}
		// Freckles, on the top of the cheeks.
		for _, f := range [4][2]float64{{3.0, -1.35}, {3.45, -0.98}, {2.55, -0.95}, {3.9, -0.62}} {
			if p[2] > 2 && math.Abs(q[0]-f[0]) < 0.17 && math.Abs(p[1]-f[1]) < 0.17 {
				return goldDeep
			}
		}
		return gold
	}
	// Two round horns, laid back.
	h, t := limb(q, V3{2.1, 4.0, -1.2}, V3{3.0, 6.6, -3.2}, 1.0, 0.78)
	h2, t2 := limb(q, V3{3.0, 6.6, -3.2}, V3{3.1, 7.4, -5.9}, 0.78, 0.42)
	if h < 0 || h2 < 0 {
		if h2 < h {
			t = 1 + t2
		}
		if math.Mod(t*3, 1) < 0.25 {
			return creamDeep
		}
		return horn
	}
	// And a very small one on the nose.
	if n, _ := limb(p, V3{0, 0.1, 5.7}, V3{0, 1.15, 6.0}, 0.55, 0.36); n < 0 {
		return horn
	}
	// The fringe, and the first locks of the mane.
	for _, l := range [...][6]float64{
		{0, 5.1, 0.9, 1.25, 1.0, 1.7}, {0.9, 5.0, 0.2, 1.1, 1.0, 1.4}, {-0.8, 4.7, 1.8, 0.75, 0.75, 1.2}, {0.35, 4.55, 2.3, 0.6, 0.7, 1.0},
		{0, 5.2, -1.6, 1.5, 1.25, 1.7}, {0, 4.0, -3.6, 1.7, 1.6, 1.6}, {0, 2.2, -4.7, 1.7, 1.9, 1.3},
	} {
		if oval(p, V3{l[0], l[1], l[2]}, V3{l[3], l[4], l[5]}) < 0 {
			return brown
		}
	}
	return air
}

// The faces: eyes and a mouth, one of each at a time.
const (
	EyesOpen   = "eyes_open"
	EyesHalf   = "eyes_half" // sleepy
	EyesShut   = "eyes_shut"
	EyesPeek   = "eyes_peek" // one shut and one just open
	MouthSmile = "mouth_smile"
	MouthSmall = "mouth_small" // unsure
	MouthHum   = "mouth_hum"
)

var eyeFaces = []string{EyesOpen, EyesHalf, EyesShut, EyesPeek}
var mouthFaces = []string{MouthSmile, MouthSmall, MouthHum}

// lashes are short lines at the outer corner of an eye, in eyeSpot's x and y.
var lashes = map[string][][4]float64{
	EyesOpen: {{0.95, 0.24, 1.30, 0.40}, {0.80, 0.56, 1.10, 0.84}, {0.56, 0.80, 0.74, 1.16}},
	EyesHalf: {{0.95, 0.10, 1.32, 0.10}, {0.90, 0.34, 1.24, 0.46}},
	EyesShut: {{0.92, -0.06, 1.28, -0.20}, {0.98, 0.04, 1.32, 0.10}},
}

// eyeAt paints the eyes of a face on the marks of the head.
func eyeAt(face string) func(V3) paint {
	return func(p V3) paint {
		c := headAt(p)
		x, y, r := eyeSpot(p)
		f := face
		if f == EyesPeek {
			f = EyesShut
			if p[0] < 0 {
				f = EyesHalf
			}
		}
		if c != eyeMark {
			// The lashes stand off the outer corner.
			if c == air && p[2] > 1.6 && p[2] < 4.6 && skullSkin(p) < 0.42 && x > 0.2 {
				for _, l := range lashes[f] {
					if d, _ := limb(V3{x * eyeWide, y * eyeHigh, 0}, V3{l[0] * eyeWide, l[1] * eyeHigh, 0}, V3{l[2] * eyeWide, l[3] * eyeHigh, 0}, 0.16, 0.09); d < 0 {
						return lash
					}
				}
			}
			return c
		}
		switch f {
		case EyesOpen:
			if r > 0.86 && y > -0.1 {
				return lash
			}
			return eyeball(r)
		case EyesHalf:
			edge := halfLid(x)
			if y > edge+0.14 {
				return lid
			}
			if y > edge || r > 0.9 && y > -0.1 {
				return lash
			}
			return eyeball(r)
		}
		// Shut: a happy bow, low down.
		bow := -0.42 + 0.42*x*x
		if math.Abs(y-bow) < 0.085 && math.Abs(x) < 0.88 {
			return lash
		}
		return lid
	}
}

// eyeball is white at its rim only. Under the iris it is the iris's colour,
// so that none of it shows through when the eyes look aside.
func eyeball(r float64) paint {
	if r > 0.84 {
		return white
	}
	return iris
}

// halfLid is the edge of a sleepy lid: round, so that it is never cross.
func halfLid(x float64) float64 { return 0.40 - 0.50*x*x }

// irisAt is the coloured part of one eye. It is a part of its own, just
// before the eye, so that it can look about.
func irisAt(side float64, half bool) func(V3) paint {
	return func(p V3) paint {
		if p[0]*side < 0 || p[2] < 2.2 {
			return air
		}
		d := skullSkin(sub(p, V3{0, 0, 0.46}))
		if d > 0 || d < -0.8 {
			return air
		}
		x, y := (p[0]*side-eyeX)/eyeWide, (p[1]-eyeY)/eyeHigh
		r := math.Hypot(x, y+0.02)
		if r > 0.88 || half && y > halfLid(x)-0.02 {
			return air
		}
		// The light is from one side, so it is on the same side of both.
		up := 0.30
		if half {
			up = 0.02
		}
		a, b := x*side+0.24, y-up
		if math.Hypot(a, b) < 0.27 || math.Hypot(x*side-0.30, y+0.36) < 0.13 {
			return shine
		}
		if y < -0.38-0.25*x*x+0.2*math.Abs(x) || r > 0.80 {
			return iris
		}
		return pupil
	}
}

func mouthAt(face string) func(V3) paint {
	return func(p V3) paint {
		c := headAt(p)
		if c != mouthMark {
			return c
		}
		x, y := p[0], p[1]
		switch face {
		case MouthSmile:
			if math.Abs(y-(-2.62+0.20*x*x)) < 0.13 && math.Abs(x) < 1.75 {
				return lash
			}
			if x > 0.75 && x < 1.15 && y > -2.95 && y < -2.5 {
				return shine // one small tooth
			}
			if x > 1.55 && x < 1.95 && y > -2.2 && y < -1.75 || x < -1.55 && x > -1.95 && y > -2.2 && y < -1.75 {
				return lash
			}
		case MouthSmall:
			if math.Abs(y-(-2.42-0.16*x*x)) < 0.13 && math.Abs(x) < 0.85 {
				return lash
			}
		case MouthHum:
			if r := math.Hypot(x/0.62, (y+2.45)/0.55); r < 1 {
				if y < -2.62 {
					return tongue
				}
				return mouthIn
			}
		}
		return lip
	}
}

// earAt is a long soft leaf of an ear, from its root down along -y to a round
// point. Inside, to z, it is rose, with two ribs. Its lower edge, to -x, is
// in three bows, as a small wing's.
func earAt(p V3) paint {
	y := -p[1]
	back := 0.035 * y * y
	q := V3{p[0] - 0.02*y*y, y, p[2] + back}
	if y < -0.9 || y > 7 {
		return air
	}
	k := clamp((y+0.9)/7.9, 0, 1)
	wide := 2.0 * math.Pow(math.Sin(math.Pi*math.Pow(k, 0.72)), 0.75)
	bow := y / 2.4
	bow -= math.Floor(bow)
	low := wide - 0.42*(1-4*(bow-0.5)*(bow-0.5))
	thick := 0.62 * (1 - 0.45*k)
	if q[0] > wide || q[0] < -low || math.Abs(q[2]) > thick {
		return air
	}
	if e := math.Max(q[0]/max(wide, 0.01), -q[0]/max(low, 0.01)); e*e+math.Pow(q[2]/thick, 2) > 1.35 {
		return air
	}
	if q[2] > thick-0.3 && y > 0.5 {
		if e := math.Max(q[0]/max(wide, 0.01), -q[0]/max(low, 0.01)); e < 0.72 {
			if math.Abs(q[0]+0.10*y-0.1) < 0.12 {
				return blush
			}
			return pad
		}
	}
	if y > 5.9 {
		return brown
	}
	return goldPale
}

// browAt is a soft fold over an eye. Low and lifted inside, it is worry.
func browAt(p V3) paint {
	if oval(p, V3{0, -0.35 * p[0] * p[0], 0}, V3{0.95, 0.30, 0.42}) < 0 {
		return brown
	}
	return air
}
