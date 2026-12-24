package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// fineCell is the side of a voxel of the later weapons, in blocks: 1/32
// block, half a character's voxel, as their storyboards draw them
// (docs/storyboards).
const fineCell = 1.0 / 32

// cellPen sculpts a held thing whose size is not known before it is drawn:
// cells are named from the grip, x forwards, y up the weapon and z to the
// right, and may be less than 0. grid makes the part of them.
type cellPen map[[3]int]rl.Color

// paintBy gives a cell its colour from where it is.
type paintBy func(x, y, z int) rl.Color

func flat(c rl.Color) paintBy { return func(int, int, int) rl.Color { return c } }

func (p cellPen) set(x, y, z int, c rl.Color) { p[[3]int{x, y, z}] = c }

// box fills the cells from the first corner up to but not including the
// second, so a box from -2 to 2 is 4 cells wide with the grip in its middle.
func (p cellPen) box(x0, y0, z0, x1, y1, z1 int, c rl.Color) {
	p.boxBy(x0, y0, z0, x1, y1, z1, flat(c))
}

func (p cellPen) boxBy(x0, y0, z0, x1, y1, z1 int, by paintBy) {
	for y := y0; y < y1; y++ {
		for z := z0; z < z1; z++ {
			for x := x0; x < x1; x++ {
				p.set(x, y, z, by(x, y, z))
			}
		}
	}
}

// ball fills the cells whose middles are in an egg round (cx, cy, cz),
// with a half width along each axis. A half width under 1 makes a disc.
func (p cellPen) ball(cx, cy, cz, rx, ry, rz float64, by paintBy) {
	from := func(c, r float64) int { return int(math.Floor(c - r)) }
	to := func(c, r float64) int { return int(math.Ceil(c + r)) }
	for y := from(cy, ry); y <= to(cy, ry); y++ {
		for z := from(cz, rz); z <= to(cz, rz); z++ {
			for x := from(cx, rx); x <= to(cx, rx); x++ {
				a := (float64(x) + 0.5 - cx) / rx
				b := (float64(y) + 0.5 - cy) / ry
				c := (float64(z) + 0.5 - cz) / rz
				if a*a+b*b+c*c <= 1 {
					p.set(x, y, z, by(x, y, z))
				}
			}
		}
	}
}

// grid makes the part of the cells drawn, just large enough for them,
// turning about the grip.
func (p cellPen) grid() *grid {
	lo := [3]int{math.MaxInt, math.MaxInt, math.MaxInt}
	hi := [3]int{math.MinInt, math.MinInt, math.MinInt}
	for at := range p {
		for k, v := range at {
			lo[k], hi[k] = min(lo[k], v), max(hi[k], v)
		}
	}
	g := newGrid(hi[0]-lo[0]+1, hi[1]-lo[1]+1, hi[2]-lo[2]+1, float32(-lo[0]), float32(-lo[1]), float32(-lo[2]))
	g.size = fineCell
	for at, c := range p {
		g.set(at[0]-lo[0], at[1]-lo[1], at[2]-lo[2], c)
	}
	return g
}

// laterItem makes a held thing that takes no shield beside it. In the off
// hand it sits in the fist as a weapon does, as the bow is held (#341): a
// pair is one of these for each hand. It is put on the graphics card when
// upload is set (the window must be open then).
func laterItem(name string, slot Slot, g *grid, upload bool) *Item {
	it := newItem(name, MainHand, g, 0)
	it.Slot, it.Alone = slot, true
	if upload {
		it.mesh = g.mesh()
	}
	return it
}

// Stage is how far a later weapon has grown with its keeper: its looks at
// levels 1, 5 and 10 (docs/storyboards, "It grows with you").
type Stage uint8

const (
	StagePlain Stage = iota // from level 1
	StageBrass              // from level 5
	StageGold               // from level 10
	stageCount
)

// StageAt gives the look of a weapon at a level.
func StageAt(level int) Stage {
	switch {
	case level >= 10:
		return StageGold
	case level >= 5:
		return StageBrass
	}
	return StagePlain
}

// The colours the later weapons share. Weapons may be any colour (Tyson,
// 23 December 2026); what glows keeps to the player's gold, cream and violet.
var (
	laterBrass   = rgb(196, 158, 72)
	laterWool    = rgb(255, 240, 216)
	laterGold    = rgb(230, 184, 76)
	laterGoldLit = glow(255, 233, 168)
	laterCream   = glow(255, 244, 220)
	laterViolet  = rgb(154, 134, 200)
)
