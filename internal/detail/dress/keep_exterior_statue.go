package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
)

// The figures: the two guardians over the Causeway, and the first giant.
//
// A figure is painted by projection. A cube's place is turned into the
// figure's own axes, u across (its left is +), v up from its feet and w
// forward, in half cubes of a figure 86 blocks tall, and keepExtSkin says
// what is there: the hood, a face with its eyes closed in a smile, the
// folds of the robe, the sword with its runes. Everything is two cubes
// wide or more, so that it is still there at 12 cm: the faces are seen
// from the Causeway's foot, 90 to 130 blocks away.

// keepExtTall is the height the figures are drawn at, in blocks; a smaller
// one is scaled.
const keepExtTall = 86

// keepExtUnit is half cubes in a block.
const keepExtUnit = 2 * detail.Cubes

// figure is a block of a statue's figure.
func (b *keepExtBlock) figure() {
	s := &b.k.statues[b.e.i]
	tall := s.Height * 10
	if s.Pose == keep.PoseFlame {
		tall = s.Height * 88 / 10 // its body: the brazier is held over it
	}
	f := keepExtFigureOf{west: s.At[0] < 0, flame: s.Pose == keep.PoseFlame, x: iabs(s.At[0]), z: s.At[1]}
	b.paint(func(q *keepExtCube) detail.Material {
		// The head, but not the arm held up beside it.
		if x, y := q.p[0]-s.At[0]*detail.Cubes, q.p[1]-s.Base*detail.Cubes; f.flame && y >= 26*detail.Cubes && iabs(x) < 5*detail.Cubes {
			return f.friend(x, y, q, q.p[2] >= s.At[1]*detail.Cubes && q.side != 5)
		}
		scale := func(p, at int) int { return (2*(p-at*detail.Cubes) + 1) * keepExtTall * 10 / tall }
		u, v, w := scale(q.p[0], s.At[0]), scale(q.p[1], s.Base), scale(q.p[2], s.At[1])
		return f.skin(u, v, w, q)
	})
}

type keepExtFigureOf struct {
	west, flame bool
	x, z        int
}

// skin gives the stone of a figure at u, v, w, in half cubes.
func (f *keepExtFigureOf) skin(u, v, w int, q *keepExtCube) detail.Material {
	const b = keepExtUnit
	au := iabs(u)
	front := w > 0 && q.side != 5
	switch {
	case v >= 66*b && au < 9*b:
		return f.head(u, v, w, q, front)
	case !f.flame && f.west && v >= 63*b && v < 66*b+8 && au < 8*b:
		return keepExtScarf(q)
	}
	if !f.flame && w >= 12*b {
		if m := f.sword(u, v, q); m != detail.Empty {
			return m
		}
	}
	if q.side == 2 {
		// What faces up has the weather on it.
		if v > 40*b {
			h := detail.Hash(fdiv(q.a, 8), fdiv(q.p[2], 8), b, keepExtSaltMoss)
			switch {
			case h%3 == 0:
				return keepExtMoss
			case h%11 == 1:
				return keepExtLichen
			}
		}
		return keepExtPale
	}
	if q.side == 3 {
		return keepExtPaleShade
	}
	switch {
	case v < 5*b:
		return keepExtHem(v, q)
	case v >= 41*b && v < 43*b && au < 10*b && w < 12*b:
		if front && au < b {
			return keepExtGold
		}
		return keepExtPaleDeep
	case v >= 43*b:
		return f.chest(u, v, w, q, front)
	}
	return keepExtFolds(v, q, w < 0)
}

// keepExtFolds is the robe's cloth: a lit ridge, a shaded side and a dark
// cut, over and over. A fold keeps its line for four blocks and may then
// move over. The cloak's folds, behind, are twice as wide.
func keepExtFolds(v int, q *keepExtCube, cloak bool) detail.Material {
	wide := 16
	if cloak && detail.Sides[q.side].Axis == 2 {
		wide = 32
	}
	row := fdiv(v, 5*keepExtUnit)
	a := q.a + 2*int(detail.Hash(row, wide, 0, keepExtSaltFold)%3)
	switch n := fmod(a, wide) * 8 / wide; {
	case n < 4:
		return keepExtPale
	case n < 6:
		return keepExtPaleShade
	}
	return keepExtPaleDeep | keepExtCut
}

// keepExtHem is the robe's border: flames in a row between two lines.
func keepExtHem(v int, q *keepExtCube) detail.Material {
	c := v / 2 // cubes up
	switch {
	case c >= 36:
		return keepExtGold
	case c >= 32 || c < 6:
		return keepExtPaleDeep
	}
	u := iabs(2*fmod(q.a, 16) - 15) // from a flame's middle, twice
	if u < 14-(c-6)*14/26 || c < 12 && u < 12 {
		return keepExtPaleLit
	}
	return keepExtPaleShade
}

// keepExtScarf is what the keepers knitted for the west guardian.
func keepExtScarf(q *keepExtCube) detail.Material {
	if q.side == 2 || fmod(q.a, 16) < 8 {
		return keepExtRed
	}
	return keepExtPaleLit
}

// chest is what is between the belt and the neck: sleeves and shoulders,
// the beard or the plait, and on the cloak's back a round of embroidery
// that only those who climb the cliff ever see.
func (f *keepExtFigureOf) chest(u, v, w int, q *keepExtCube, front bool) detail.Material {
	const b = keepExtUnit
	au := iabs(u)
	if w < 0 && q.side == 5 {
		return keepExtEmbroidery(u/2, (v-54*b)/2, q)
	}
	if front && !f.flame && v > 53*b {
		// The east one has a beard in two plaits, the west one a plait
		// over the shoulder.
		n, in := 0, false
		if f.west {
			n, in = u/2+32, u/2+32 >= -8 && u/2+32 < 8
		} else if v < 69*b {
			n, in = au/2-10, au/2 >= 2 && au/2 < 18
		}
		if in {
			c := v / 2
			switch {
			case fmod(c, 24) < 4:
				return keepExtGold
			case iabs(n)+fmod(c, 8) < 8 && fmod(c, 8) < 6:
				return keepExtPaleLit
			}
			return keepExtPaleShade
		}
	}
	switch {
	case front && v >= 58*b && v < 60*b && au >= 5*b && au < 7*b && !f.flame:
		return keepExtGold // the cloak's clasps
	case v >= 44*b && v < 52*b && w > 9*b && !f.flame:
		// The hands: four fingers each side round the pommel.
		if au < 6 || fmod(v/2, 14) < 3 {
			return keepExtPaleDeep
		}
		return keepExtPaleLit
	}
	// The sleeves: folds that lie across.
	if fmod(v/2+au/16, 40) < 4 && au > 6*b {
		return keepExtPaleShade
	}
	return keepExtPale
}

// keepExtEmbroidery is the round on the cloak's back: a hearth with a
// house in its flame. u and v are cubes from its middle.
func keepExtEmbroidery(u, v int, q *keepExtCube) detail.Material {
	au := iabs(u)
	d := u*u + v*v
	switch {
	case d >= 38*38:
		if v > 34 && v < 40 {
			return keepExtGold
		}
		return keepExtFolds(1, q, true)
	case d >= 33*33:
		return keepExtGold
	case d >= 30*30:
		return keepExtPaleDeep
	}
	// The house: walls, a door, a pointed roof; round it the flame.
	switch {
	case v >= -22 && v < -16 && au < 20:
		return keepExtGold // the hearth it stands on
	case v >= -16 && v < -2 && au < 12:
		if au < 3 && v < -7 {
			return keepExtPaleDeep
		}
		if au >= 5 && au < 9 && v >= -11 && v < -6 {
			return keepExtGold
		}
		return keepExtPaleLit
	case v >= -2 && v < 12 && au < 15-(v+2):
		return keepExtRed
	case v >= -16 && v < 27 && au < 20-iabs(v+4)*20/32:
		return keepExtLichen
	}
	return keepExtPaleShade
}

// sword is the great blade in front of a guardian, its guard and its grip.
func (f *keepExtFigureOf) sword(u, v int, q *keepExtCube) detail.Material {
	const b = keepExtUnit
	au := iabs(u) / 2 // cubes
	switch {
	case v < 40*b+6 && au < 20:
		if q.side == 2 || q.side == 3 {
			return keepExtPaleLit
		}
		c := v/2 - 40 // cubes up the blade, from the lowest rune's foot
		if detail.Sides[q.side].Axis == 2 && au < 8 {
			if n := fdiv(c, 38); c >= 0 && n < len(keepExtRunes) && !f.flame {
				row := 7 - fmod(c, 38)/2
				if row >= 0 {
					col := (u/2 + 8) / 2
					if u < 0 {
						col = (u/2 + 7) / 2
					}
					if col >= 0 && col < 8 && keepExtRunes[n][row][col] == '#' {
						return keepExtEmber
					}
				}
			}
			return keepExtPaleDeep
		}
		if au >= 16 {
			return keepExtPaleLit
		}
		return keepExtPale
	case v >= 40*b && v < 44*b && au < 80:
		if au >= 68 || v < 41*b || v >= 43*b {
			return keepExtGold
		}
		return keepExtPaleDeep
	case v >= 50*b && v < 57*b && au < 24:
		return keepExtGold // the pommel
	}
	return detail.Empty
}

// keepExtRunes are the seven on a blade, from the foot up: hearth, tree,
// wave, hill, star, bread and hand. One letter is two cubes by two.
var keepExtRunes = [7][8]string{
	{"...##...", "..###...", "..####..", ".##..##.", ".#.##.#.", ".#.##.#.", "########", "########"},
	{"...##...", "..####..", ".######.", "...##...", ".######.", "########", "...##...", "...##..."},
	{"........", ".##..##.", "########", "##..##..", "........", ".##..##.", "########", "##..##.."},
	{"........", "...##...", "..####..", "..#..#..", ".##..##.", ".#....#.", "##....##", "########"},
	{"...##...", "...##...", "########", ".######.", "..####..", ".######.", ".##..##.", "##....##"},
	{"........", "..####..", ".######.", "##.##.##", "########", "########", ".######.", "........"},
	{"..#.#...", "..#.#.#.", "#.#.#.#.", "#.#####.", "#######.", ".######.", "..####..", "..####.."},
}

// head is the hood and the face in it: eyes closed in a smile, brows that
// lift, a broad nose, round cheeks.
func (f *keepExtFigureOf) head(u, v, w int, q *keepExtCube, front bool) detail.Material {
	const b = keepExtUnit
	au, y := iabs(u)/2, v/2-576 // cubes: from the middle line, and from V 72
	// The face's oval.
	d := au*au*100/(38*38) + y*y*100/(34*34)
	if !front || d >= 132 {
		if !front && q.side != 2 {
			return keepExtFolds(1, q, true)
		}
		if q.side == 2 && detail.Hash(fdiv(q.a, 4), fdiv(q.p[2], 4), 1, keepExtSaltMoss)%4 == 0 {
			return keepExtMoss
		}
		if d >= 132 && d < 172 && front && y > -24 {
			return keepExtGold // the hood's hem
		}
		if y > 0 && fmod(au+(y-au)/4, 24) < 4 {
			return keepExtPaleShade // its folds, up to its top
		}
		return keepExtPale
	}
	if d >= 100 {
		return keepExtPaleDeep // the hood's shadow
	}
	// An eye: the upper half of a ring.
	ex, ey := au-18, y-6
	if r := ex*ex + ey*ey; ey >= 0 && r >= 5*5 && r < 10*10 {
		return keepExtPaleDeep
	}
	switch {
	case y >= 19+max(au-10, 0)/5 && y < 24+max(au-10, 0)/5 && au >= 8 && au < 30:
		return keepExtPaleShade // a brow
	case au < 5 && y >= -8 && y < 14:
		if y < -4 {
			return keepExtPaleShade
		}
		return keepExtPale // the nose
	case au >= 5 && au < 8 && y >= -8 && y < 0:
		return keepExtPaleShade
	}
	// The mouth: the lower part of a ring.
	if m := y + 2; true {
		if r := au*au + m*m; m < -9 && r >= 16*16 && r < 21*21 {
			return keepExtPaleDeep
		}
	}
	if !f.west && (y < -26 || y < -12 && au > 22) {
		// The east one's beard, round the smile.
		if fmod(au, 8) < 2 {
			return keepExtPale
		}
		return keepExtPaleShade
	}
	if cx, cy := au-24, y+7; cx*cx+cy*cy < 7*7 {
		return keepExtBlush
	}
	return keepExtPaleLit
}

// The first giant's face in cubes: the blocks of keep's flameParts. It is
// six blocks wide and five high, one flat front, over a beard four wide.
const (
	keepExtFriendFoot = 28 * detail.Cubes // from the figure's feet to the face
	keepExtFriendHigh = 5 * detail.Cubes
	keepExtFriendHalf = 3 * detail.Cubes // from the middle line to a side
)

// friend is the first giant's head, at cube x from its middle line and y up
// from its feet: round light eyes with brows that lift, red cheeks, a small
// closed smile and a full beard. It is the first figure a keeper meets in
// the Keep, so nothing in it is a dark gap: from 60 blocks, or at night, a
// dark mouth and eye slits made a skull of it.
func (f *keepExtFigureOf) friend(x, y int, q *keepExtCube, front bool) detail.Material {
	x = max(x, -1-x) // the same on both sides
	y -= keepExtFriendFoot
	if q.side == 3 {
		return keepExtPaleShade
	}
	beard := func() detail.Material {
		if fmod(x+fdiv(y, 6)%2, 4) < 2 {
			return keepExtPale
		}
		return keepExtPaleLit
	}
	if y < 0 {
		if q.p[2]-f.z*detail.Cubes >= detail.Cubes || detail.Sides[q.side].Axis == 0 {
			return beard()
		}
		return keepExtPale
	}
	if !front || x >= keepExtFriendHalf || y >= keepExtFriendHigh || detail.Sides[q.side].Axis != 2 || q.p[2]-f.z*detail.Cubes < 2*detail.Cubes {
		if fmod(x+y/4, 16) < 2 {
			return keepExtPaleShade // the hood's folds
		}
		return keepExtPale
	}
	in := func(cx, cy, twice int) bool { // within half of twice of a point
		dx, dy := 2*x+1-2*cx, 2*y+1-2*cy
		return dx*dx+dy*dy < twice*twice
	}
	// The hood's opening is round at the top.
	hem := x - (keepExtFriendHalf - 2)
	if cx, cy := x-14, y-28; cx >= 0 && cy >= 0 {
		switch r := cx*cx + cy*cy; {
		case r >= 11*11:
			return keepExtPale
		case r >= 9*9:
			hem = 0
		default:
			hem = -1
		}
	}
	switch {
	case hem >= 0 && y >= 10 || y >= keepExtFriendHigh-2:
		return keepExtGold // the hood's hem
	case in(11, 24, 12) && y >= 27:
		return keepExtPale // its lid: a glad eye is not wide open
	case x >= 9 && x < 11 && y >= 25 && y < 27:
		return keepExtEye // a gleam
	case in(11, 24, 7):
		return keepExtIris
	case in(11, 24, 11):
		return keepExtEye
	case x >= 5 && x < 18 && y >= 32+min(x-5, 17-x, 2)/2 && y < 34+min(x-5, 17-x, 2)/2:
		return keepExtPaleShade // a brow
	case x < 4 && y >= 16 && y < 23:
		if y < 18 {
			return keepExtPaleShade
		}
		return keepExtPale // the nose
	case in(16, 16, 8):
		return keepExtBlush
	case x < 8 && y >= 10+x/3 && y < 12+x/3:
		return keepExtLips // the smile
	case y < 7 || x >= 16 && y < 11+(x-16):
		return beard()
	}
	return keepExtPaleLit
}

// pedestal is a block of a guardian's pillar, or of the cap on it.
func (b *keepExtBlock) pedestal() {
	s := &b.k.statues[b.e.i]
	u := s.Base - b.y // 1 is the cap's top row
	b.paint(func(q *keepExtCube) detail.Material {
		v := q.in[1]
		if u <= keepExtCapDeep {
			switch {
			case q.side == 2:
				if m := detail.Hash(fdiv(q.a, 5), fdiv(q.p[2], 5), 2, keepExtSaltMoss); m%5 == 0 {
					return keepExtMoss
				}
				return keepExtTrim
			case !q.upright():
				return keepExtTrimWorn
			case u == 1:
				if v == 0 {
					return keepExtShade | keepExtCut
				}
				return keepExtStone(q.a, 1, 32)
			case u == 2:
				if fmod(q.a, 16) < 8 {
					return keepExtTrimWorn
				}
				return keepExtShade | keepExtCut
			}
			return keepExtStone(q.a, 3, 32)
		}
		if !q.upright() {
			return detail.Empty
		}
		if u == keepExtCapDeep+1 && v >= 4 {
			return keepExtShade
		}
		if u == 20 || u == 21 {
			if u == 21 && v < 2 {
				return keepExtShade | keepExtCut
			}
			return keepExtStone(q.a, u, 32)
		}
		long := 8
		if b.y&2 != 0 {
			long = 14
		}
		// The corners' long and short stones, two blocks high.
		at := s.At[along(q.side)/2]
		from := (s.Width-2)*detail.Cubes - iabs(2*(q.p[along(q.side)]-at*detail.Cubes)+1) // half cubes from the edge
		if from/2 < long {
			if v == 0 && b.y&1 == 0 {
				return keepExtJoint
			}
			return keepExtTrimWorn
		}
		if b.y < -110 {
			h := detail.Hash(fdiv(q.a, 6), fdiv(q.p[1], 4), q.side, keepExtSaltMoss)
			if int(h%40) < -110-b.y {
				if h>>8&1 != 0 {
					return keepExtMossLight
				}
				return keepExtMoss
			}
		}
		return detail.Empty
	})
}
