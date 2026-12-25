package figure

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The blanket cape (#473, quest 21): a look over whatever a keeper has on and
// holds. The Quartermaster made it of one blanket: red wool with a broad pale
// stripe and a fringe, and one large button. A collar lies on the shoulders,
// and the cloth hangs from it on a hinge, so that it lifts as they run.

// CapeButtons is how many buttons there are: friends in a party have each
// another one.
const CapeButtons = 8

// Cape is a cape of one button, for as many keepers as have that button.
type Cape struct {
	collar, cloth *WornItem
	hinge         rig.Mat // where the cloth hangs from, on the torso's bone
}

// How far a cape's cloth is off the back, in radians: of one who stands, more
// for each block a second, and the most.
const (
	capeHangs = 0.10
	capeFlies = 0.055
	capeMost  = 0.95
)

// CapeLift gives how far a cape's cloth is off the back at a speed in blocks a
// second. t is a clock in seconds, for its sway, and still stops the sway.
func CapeLift(speed, t float64, still bool) float64 {
	lift := capeHangs + capeFlies*max(0, speed)
	if !still {
		lift += 0.03*math.Sin(t*1.7) + min(speed, 12)*0.008*math.Sin(t*11)
	}
	return max(capeHangs/2, min(capeMost, lift))
}

// Unload takes the cape off the graphics card.
func (c *Cape) Unload() {
	if c != nil {
		gpumesh.Free(&c.collar.mesh)
		gpumesh.Free(&c.cloth.mesh)
	}
}

// capeHinge is where the cloth hangs from, on the torso's bone: the back of
// the shoulders.
var capeHinge = rig.Shift(-10.5/32, 29.0/32, 0)

// BlanketCape makes the cape with one of its buttons, from 0.
func BlanketCape(button int, upload bool) *Cape {
	o := &Outfit{Name: "Blanket cape"}
	return &Cape{
		collar: o.wear("Collar", wornBack, rig.Shift(0, 0, 0), capeCollar(((button%CapeButtons)+CapeButtons)%CapeButtons), upload),
		cloth:  o.wear("Cloth", wornBack, rig.Shift(0, 0, 0), capeCloth(), upload),
		hinge:  capeHinge,
	}
}

// draw draws the cape on a body whose bones are placed.
func (c *Cape) draw(placed []rig.Mat, lift float64) {
	part(c.collar.mesh, placed[wornBack])
	part(c.cloth.mesh, c.clothAt(placed[wornBack], lift))
}

func (c *Cape) clothAt(back rig.Mat, lift float64) rig.Mat {
	return back.Then(c.hinge).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -lift}))
}

var (
	capeRed, capeDeep = rgb(190, 58, 52), rgb(164, 46, 44)
	capePale          = rgb(244, 226, 190)
	capeGold          = rgb(226, 170, 74)
)

// capeCloth is the cloth, from the middle of its upper edge down: a little
// wider at the hem, in soft folds that grow as it falls.
func capeCloth() *sculpture {
	const long = 42
	s := newSculpture()
	for d := range long {
		half := 13 + d/6
		for z := -half; z <= half; z++ {
			fold := 1.7 * float64(d) / long * math.Sin(float64(z)*0.52)
			x := nearest(fold - 0.5 - 3*math.Pow(float64(z)/24, 2)*-1)
			c := capeRed
			switch {
			case d >= 28 && d < 34:
				c = capePale
			case d == 26 || d == 35:
				c = capeGold
			case (d/2+(z+40)/2)%2 == 0: // knitted
				c = capeDeep
			}
			s.box(x-1, -d, z, x+1, -d+1, z+1, c)
			if d == long-1 && (z+40)%3 != 0 { // the fringe
				s.box(x-1, -d-3, z, x, -d, z+1, capePale)
			}
		}
	}
	return s
}

// capeCollar lies over the shoulders and closes on the chest with the button.
func capeCollar(button int) *sculpture {
	s := newSculpture()
	for y := 24; y <= 31; y++ {
		rx, rz := 13.5-0.35*float64(y-24), 20-0.7*float64(y-24)
		for x := -15; x <= 15; x++ {
			for z := -21; z <= 21; z++ {
				r := math.Hypot(float64(x)/rx, float64(z)/rz)
				if r > 1 || r < 0.8 {
					continue
				}
				if x > 0 && float64(y) < 24+math.Abs(float64(z))*0.28 {
					continue // open at the front, below the button
				}
				c := capeRed
				if (x+y+z+60)%2 == 0 {
					c = capeDeep
				}
				if y >= 30 {
					c = capePale
				}
				s.set(x, y, z, c)
			}
		}
	}
	face := [CapeButtons]rl.Color{
		rgb(240, 192, 80), rgb(88, 156, 204), rgb(122, 178, 92), rgb(236, 142, 168),
		rgb(246, 238, 222), rgb(150, 112, 190), rgb(232, 136, 62), rgb(80, 178, 168),
	}[button]
	rim := rl.NewColor(uint8(float32(face.R)*0.72), uint8(float32(face.G)*0.72), uint8(float32(face.B)*0.72), 255)
	const cy, r = 26, 5.4
	for y := -6; y <= 6; y++ {
		for z := -6; z <= 6; z++ {
			d := math.Hypot(float64(y), float64(z))
			if button%4 == 1 { // some are square, one is a flower
				d = math.Max(math.Abs(float64(y)), math.Abs(float64(z))) * 1.15
			} else if button%4 == 3 {
				d *= 1 + 0.18*math.Sin(5*math.Atan2(float64(y), float64(z)))
			}
			if d > r {
				continue
			}
			c := face
			if d > r-1.4 {
				c = rim
			}
			if y*y == 1 || z*z == 1 {
				if (y == 1 || y == -1) && (z == 1 || z == -1) {
					c = rgb(84, 52, 40) // where the thread goes through
				}
			}
			s.box(12, cy+y, z, 15, cy+y+1, z+1, c)
		}
	}
	return s
}
