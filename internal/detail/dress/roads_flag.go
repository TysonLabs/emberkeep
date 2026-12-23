package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// roadsFlag dresses every flagstone that no place has claimed: the Keep's
// terraces, stairs and floors, and what players lay. Flags three blocks by
// two, in courses that break joint, joints flush: a floor is large and
// gets few quads (docs/detail.md, rule 8). The edge of a step is a shade
// paler, so a stair is read from above.
//
// It is plain at Coarse: at 12 cm its joints are gone and the tile shows
// more.
type roadsFlag struct{}

func init() { detail.RegisterBlock(roadsFlag{}, world.Flagstone) }

func (roadsFlag) Name() string { return "roads_flag" }

func (roadsFlag) Claims(*detail.Context) bool { return true }

// PlainWhenCoarse: the tile has the joints that 12 cm cubes cannot show.
func (roadsFlag) PlainWhenCoarse() bool { return true }

// A flag's length and depth in small cubes, its joints included.
const roadsFlagLong, roadsFlagDeep = 24, 16

// The colours: the mean is the tile's own (83, 83, 87).
var (
	roadsFlagBody  = roadsDefine("flag", 88, 88, 92, detail.Speckle(16))
	roadsFlagWarm  = roadsDefine("flag_warm", 97, 93, 88, detail.Speckle(16))
	roadsFlagCool  = roadsDefine("flag_cool", 78, 81, 90, detail.Speckle(16))
	roadsFlagJoint = roadsDefine("flag_joint", 58, 58, 62, detail.Speckle(10))
	roadsFlagEdge  = roadsDefine("flag_edge", 108, 106, 102, detail.Speckle(14))
)

func (roadsFlag) Dress(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(roadsFlagBody)
	if !c.Open(0, 1, 0) {
		return
	}
	x0, z0 := c.X*detail.Cubes, c.Z*detail.Cubes
	for z := 0; z < detail.Cubes; z++ {
		row := fdiv(z0+z, roadsFlagDeep)
		shift := roadsFlagLong / 2 * fmod(row, 2)
		for x := 0; x < detail.Cubes; x++ {
			at := x0 + x + shift
			m := roadsFlagBody
			if fmod(z0+z, roadsFlagDeep) == 0 || fmod(at, roadsFlagLong) == 0 {
				m = roadsFlagJoint
			} else {
				switch detail.Hash(row, fdiv(at, roadsFlagLong), c.Y, roadsSaltSlab+9) % 6 {
				case 0:
					m = roadsFlagWarm
				case 1:
					m = roadsFlagCool
				}
			}
			g.Set(x, 7, z, m)
		}
	}
	for _, side := range walls {
		if open(c, side) {
			for a := 0; a < detail.Cubes; a++ {
				x, y, z := face(side, a, 7, 0)
				g.Set(x, y, z, roadsFlagEdge)
			}
		}
	}
}
