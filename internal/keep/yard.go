package keep

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The optional parts of part K5, the Hearthyard: the yard's
// paving, its fountain, the keepers' timber-frame houses, its old tree,
// crates, barrels, stalls and lamps, the banners on its walls, the
// dungeon arches and the quest board. They are laid after the stone of
// the Keep, so an arch is cut into the terrace behind it. Like the other
// parts they are whole-number maths on half blocks; unlike the shell they
// need not be the same either side of the Keep's mirror.

// Yard is the Hearthyard's dressing. Every part of it stands at its base,
// over the Crag's top (0 for the yard itself).
type Yard struct {
	Paths     []Path     `json:"paths,omitempty"`
	Plazas    []Plaza    `json:"plazas,omitempty"`
	Fountains []Fountain `json:"fountains,omitempty"`
	Houses    []House    `json:"houses,omitempty"`
	Trees     []Tree     `json:"trees,omitempty"`
	Props     []Prop     `json:"props,omitempty"`
	Hangings  []Hanging  `json:"hangings,omitempty"`
}

// Path is a paved way: flagstones a block deep in the ground, from one
// point to another, with a kerb of dark stone each side.
type Path struct {
	From  [2]int `json:"from"`
	To    [2]int `json:"to"`
	Width int    `json:"width"`
	Base  int    `json:"base,omitempty"`
}

// Plaza is a round paved place, ringed with dark stone.
type Plaza struct {
	At     [2]int `json:"at"`
	Radius int    `json:"radius"`
	Base   int    `json:"base,omitempty"`
}

// Fountain is a round basin of pale stone sunk in the ground, with a
// raised inner basin and a pedestal in its middle for a statue. Its water
// is still: the rims hold it.
type Fountain struct {
	Name   string `json:"name"`
	At     [2]int `json:"at"`
	Radius int    `json:"radius"` // the outer rim's outside
	Inner  int    `json:"inner"`  // the inner basin's wall's outside
	Middle int    `json:"middle"` // the pedestal's radius, under the statue
	Base   int    `json:"base,omitempty"`
}

// House is a keepers' timber-frame house: a stone sill, cream plaster
// between dark timbers, a jettied upper storey a block out, lit windows,
// an open door and a steep roof of slate or red tile over the longer way.
type House struct {
	Name    string `json:"name"`
	Min     [2]int `json:"min"`    // the ground storey's corner to the north-west
	Max     [2]int `json:"max"`    // and to the south-east, not included
	Storey  int    `json:"storey"` // the upper storey's floor over the base
	Walls   int    `json:"walls"`  // the eaves' height over the base
	Roof    string `json:"roof"`   // slate or tiles
	Door    string `json:"door"`   // the side of the door: north, south, east or west
	Chimney bool   `json:"chimney,omitempty"`
	Base    int    `json:"base,omitempty"`
	// Stone (part K6) builds it of the Keep's stone, not timber and
	// plaster: a ward building.
	Stone bool `json:"stone,omitempty"`
}

// The roofs a house may have.
const (
	RoofSlate = "slate"
	RoofTiles = "tiles"
)

// Tree is a big old tree: a thick trunk on spreading roots, boughs, and a
// crown of leaves.
type Tree struct {
	Name   string `json:"name"`
	At     [2]int `json:"at"`
	Height int    `json:"height"`
	Crown  int    `json:"crown"` // the crown's radius
	Base   int    `json:"base,omitempty"`
}

// Prop is a small thing of the yard, of a kind (see propKinds), facing a
// way: its front is towards it.
type Prop struct {
	Kind   string `json:"kind"`
	At     [2]int `json:"at"`
	Facing string `json:"facing,omitempty"`
	Base   int    `json:"base,omitempty"`
}

// propKinds are the kinds of props, with the most blocks each reaches
// from its middle (for Reach).
var propKinds = map[string]int{
	"crates":  2,
	"barrels": 2,
	"stall":   4,
	"lamp":    1,
	"bush":    2,
	"well":    3,
	"cart":    3,
	"bench":   2,
	"bed":     4,
	"brazier": 1,
}

// Hanging is a long banner of the Hearthyard's blue cloth hung from an
// iron rod against a wall: At is the column of cloth nearest the wall's
// face, at the middle of its width, and Facing the way the cloth looks.
type Hanging struct {
	At     [2]int `json:"at"`
	Facing string `json:"facing"`
	Top    int    `json:"top"`    // the rod's height over the Crag's top
	Length int    `json:"length"` // the cloth's length under the rod
	Width  int    `json:"width"`
}

// Arch is a great arch cut into a face of the Keep, the way into a
// dungeon: walking into it asks to start that dungeon. At is the middle
// of its mouth on the face, Facing the way it opens; its passage goes
// Depth blocks back. A sealed arch is ringed in embers.
type Arch struct {
	Name    string `json:"name"`
	Dungeon string `json:"dungeon"` // the dungeon's id (dungeon.Dungeon.ID)
	At      [2]int `json:"at"`
	Facing  string `json:"facing"`
	Width   int    `json:"width"`
	Height  int    `json:"height"` // to the crown of its round head
	Depth   int    `json:"depth"`
	Sealed  bool   `json:"sealed,omitempty"`
	Base    int    `json:"base,omitempty"`
}

// Board is the quest board: a board of planks on two posts under a little
// roof, with notices on it. Its bounties are part K10's (bounty.go).
type Board struct {
	At     [2]int `json:"at"`
	Facing string `json:"facing"`
	Base   int    `json:"base,omitempty"`
}

// The sizes the Hearthyard's parts keep to.
const (
	archLeast  = 6 // the narrowest arch
	boardWide  = 9 // the quest board's width
	boardTall  = 8 // its posts' height
	houseLeast = 6 // the narrowest house
)

// facingAxes gives the way out of a facing: +z for south.
func facingAxes(f string) (dx, dz int) {
	switch f {
	case "north":
		return 0, -1
	case "east":
		return 1, 0
	case "west":
		return -1, 0
	}
	return 0, 1
}

// place gives the column a along the face and d out of it (towards the
// front) from a middle column, for a thing facing f. Along the face is
// east for a thing facing north or south, south for one facing east or
// west.
func place(at [2]int, f string, a, d int) (x, z int) {
	fx, fz := facingAxes(f)
	ax, az := abs(fz), abs(fx)
	return at[0] + a*ax + d*fx, at[1] + a*az + d*fz
}

// yardSpans lays the Hearthyard: its paving, fountains, houses, trees,
// props and hangings, then the arches and the quest board.
func (p *Plan) yardSpans(out emit) {
	if y := p.Yard; y != nil {
		for _, l := range y.Plazas {
			l.spans(lift(out, l.Base))
		}
		for _, l := range y.Paths {
			l.spans(lift(out, l.Base))
		}
		for _, f := range y.Fountains {
			f.spans(lift(out, f.Base))
		}
		for _, h := range y.Houses {
			h.spans(lift(out, h.Base))
		}
		for _, t := range y.Trees {
			t.spans(lift(out, t.Base))
		}
		for _, pr := range y.Props {
			pr.spans(lift(out, pr.Base))
		}
		for _, h := range y.Hangings {
			h.spans(out)
		}
	}
	for _, a := range p.Arches {
		a.spans(lift(out, a.Base))
	}
	if b := p.Board; b != nil {
		b.spans(lift(out, b.Base))
	}
}

// spans lays a path's flagstones in the ground, with its kerbs.
func (l Path) spans(out emit) {
	half := int64(l.Width) // doubled
	x0, x1 := min(l.From[0], l.To[0])-l.Width, max(l.From[0], l.To[0])+l.Width
	z0, z1 := min(l.From[1], l.To[1])-l.Width, max(l.From[1], l.To[1])+l.Width
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			d2 := segDist2(l.From, l.To, 2*x+1, 2*z+1)
			switch {
			case d2 < (half-2)*(half-2):
				out(x, z, -1, 0, world.Flagstone)
			case d2 < half*half:
				out(x, z, -1, 0, world.KeepStoneDark)
			}
		}
	}
}

// spans lays a plaza: flagstones in a ring of dark stone, with a ring of
// pale stone half way in.
func (l Plaza) spans(out emit) {
	r := l.Radius
	for x := l.At[0] - r; x < l.At[0]+r; x++ {
		for z := l.At[1] - r; z < l.At[1]+r; z++ {
			dx, dz := 2*(x-l.At[0])+1, 2*(z-l.At[1])+1
			switch {
			case !within(dx, dz, 2*r):
			case !within(dx, dz, 2*r-2):
				out(x, z, -1, 0, world.KeepStoneDark)
			case within(dx, dz, r+1) && !within(dx, dz, r-1):
				out(x, z, -1, 0, world.KeepStonePale)
			default:
				out(x, z, -1, 0, world.Flagstone)
			}
		}
	}
}

// fountainDeep is how deep a fountain's outer basin is, under the ground.
const fountainDeep = 4

// spans lays a fountain: from the outside in, a rim a block over the
// ground, the outer basin of water sunk fountainDeep-1 deep, the inner
// basin's wall two blocks over the ground, its water a block over the
// outer basin's, and the pedestal's stone under the statue. The water
// stands still: every rim is as high as the water it holds.
func (f Fountain) spans(out emit) {
	r := f.Radius
	for x := f.At[0] - r; x < f.At[0]+r; x++ {
		for z := f.At[1] - r; z < f.At[1]+r; z++ {
			dx, dz := 2*(x-f.At[0])+1, 2*(z-f.At[1])+1
			switch {
			case !within(dx, dz, 2*r):
			case !within(dx, dz, 2*r-4):
				// The outer rim: two blocks wide, a block over the ground.
				out(x, z, -fountainDeep, 1, world.KeepStonePale)
			case !within(dx, dz, 2*f.Inner):
				out(x, z, -fountainDeep, -fountainDeep+1, world.KeepStone)
				out(x, z, -fountainDeep+1, 1, world.Water)
			case !within(dx, dz, 2*f.Inner-4):
				// The inner basin's wall, a block over the outer rim.
				out(x, z, -fountainDeep, 2, world.KeepStonePale)
			case !within(dx, dz, 2*f.Middle):
				out(x, z, -fountainDeep, 0, world.KeepStone)
				out(x, z, 0, 2, world.Water)
			default:
				// Under the statue's pedestal, up to the inner water's top,
				// so no water stands next to air.
				out(x, z, -fountainDeep, 2, world.KeepStone)
			}
		}
	}
}

// houseJetty is how far a house's upper storey stands out over its
// ground storey, in blocks.
const houseJetty = 1

// DoorAt reports whether a column of the plan is in a house's doorway:
// two blocks wide in the middle of its door's side, four high.
func (h House) DoorAt(x, z int) bool {
	switch h.Door {
	case "north":
		return z == h.Min[1] && abs(2*x+1-(h.Min[0]+h.Max[0])) <= 2
	case "south":
		return z == h.Max[1]-1 && abs(2*x+1-(h.Min[0]+h.Max[0])) <= 2
	case "west":
		return x == h.Min[0] && abs(2*z+1-(h.Min[1]+h.Max[1])) <= 2
	}
	return x == h.Max[0]-1 && abs(2*z+1-(h.Min[1]+h.Max[1])) <= 2
}

// BesideDoor reports whether the column is next to the doorway along its
// wall. A timber house has no window there: its frame would run into the
// doorway's, and the open door has nowhere to stand.
func (h House) BesideDoor(x, z int) bool {
	if h.Stone || h.DoorAt(x, z) {
		return false
	}
	if h.Door == "north" || h.Door == "south" {
		return h.DoorAt(x-1, z) || h.DoorAt(x+1, z)
	}
	return h.DoorAt(x, z-1) || h.DoorAt(x, z+1)
}

// Stack gives the lowest column of a house's chimney, which is two
// blocks square: in the middle of a gable, against the upper storey. It
// is the west gable of a house whose ridge runs east, and the north
// gable of one whose ridge runs south; but the other gable, east or
// south, when the house's door is in that one. A door and a chimney in
// the middle of one wall would be one in the other.
func (h House) Stack() (x, z int) {
	if h.Max[0]-h.Min[0] >= h.Max[1]-h.Min[1] {
		x, z = h.Min[0]-houseJetty, (h.Min[1]+h.Max[1])/2-1
		if h.Door == "west" {
			x = h.Max[0] + houseJetty - 2
		}
		return x, z
	}
	x, z = (h.Min[0]+h.Max[0])/2-1, h.Min[1]-houseJetty
	if h.Door == "north" {
		z = h.Max[1] + houseJetty - 2
	}
	return x, z
}

// spans lays a house.
func (h House) spans(out emit) {
	jetty := houseJetty
	wide, deep := h.Max[0]-h.Min[0], h.Max[1]-h.Min[1]
	alongX := wide >= deep // the ridge runs along x
	// The roof's footprint: the upper storey's and a block of eaves.
	rx0, rz0, rx1, rz1 := h.Min[0]-jetty-1, h.Min[1]-jetty-1, h.Max[0]+jetty+1, h.Max[1]+jetty+1
	in := func(x, z, grow int) bool {
		return x >= h.Min[0]-grow && x < h.Max[0]+grow && z >= h.Min[1]-grow && z < h.Max[1]+grow
	}
	edge := func(x, z, grow int) bool {
		return in(x, z, grow) && (x == h.Min[0]-grow || x == h.Max[0]+grow-1 || z == h.Min[1]-grow || z == h.Max[1]+grow-1)
	}
	// along gives how far along its wall a column is, from the wall's
	// west or north end, for a footprint grown by grow.
	along := func(x, z, grow int) int {
		if z == h.Min[1]-grow || z == h.Max[1]+grow-1 {
			return x - (h.Min[0] - grow)
		}
		return z - (h.Min[1] - grow)
	}
	corner := func(x, z, grow int) bool {
		return (x == h.Min[0]-grow || x == h.Max[0]+grow-1) && (z == h.Min[1]-grow || z == h.Max[1]+grow-1)
	}
	door := h.DoorAt
	// wall lays a column of timber-frame wall from y0 to y1: a post every
	// four blocks, beams at the foot and the top, lit windows in the
	// panels, and on the upper storey braces across the panels between
	// them.
	panel, frame := world.Plaster, world.Timber
	if h.Stone {
		panel, frame = world.KeepStone, world.KeepStoneDark
	}
	wall := func(x, z, y0, y1, grow int, upper bool) {
		a := along(x, z, grow)
		post := corner(x, z, grow) || a%4 == 0
		for y := y0; y < y1; y++ {
			b := panel
			k := y - y0
			switch {
			case post || y == y1-1:
				b = frame
			case !upper && k == 0:
				b = world.KeepStoneDark // the stone sill
			case !upper && a%4 == 2 && k >= 2 && k < 4 && !h.BesideDoor(x, z):
				b = world.LitWindow
			case upper && (a/4)%2 == 0 && a%4 == 2 && k >= 2 && k < 4:
				b = world.LitWindow
			case upper && !h.Stone && (a/4)%2 == 1 && (a%4 == k || 4-a%4 == k):
				b = world.Timber // the braces of a panel without a window
			}
			out(x, z, y, y+1, b)
		}
	}
	roof := world.Slate
	if h.Roof == RoofTiles {
		roof = world.RoofTile
	}
	for x := rx0; x < rx1; x++ {
		for z := rz0; z < rz1; z++ {
			// The ground storey.
			if in(x, z, 0) {
				switch {
				case door(x, z):
					out(x, z, -1, 0, world.Planks)
					out(x, z, 0, 4, world.Air)
					out(x, z, 4, h.Storey, world.Timber)
				case edge(x, z, 0):
					wall(x, z, 0, h.Storey, 0, false)
				default:
					out(x, z, -1, 0, world.Planks)
					out(x, z, 0, h.Storey-1, world.Air)
					out(x, z, h.Storey-1, h.Storey, world.Planks)
				}
			} else if in(x, z, jetty) {
				// The jetty's joists, under the upper storey's overhang.
				out(x, z, h.Storey-1, h.Storey, world.Timber)
			}
			// The upper storey.
			if in(x, z, jetty) {
				if edge(x, z, jetty) {
					wall(x, z, h.Storey, h.Walls, jetty, true)
				} else {
					out(x, z, h.Storey, h.Walls, world.Air)
				}
			}
			// The roof: it rises a block and a half for each block in from
			// its eaves, and is two blocks thick; under it, over the walls,
			// plaster fills the gables.
			across, lo, hi := 2*z+1, rz0, rz1
			if !alongX {
				across, lo, hi = 2*x+1, rx0, rx1
			}
			e2 := (hi - lo) - abs(across-(lo+hi)) // doubled, from the eaves
			rise := (e2*3 + 1) / 4
			if rise <= 0 {
				continue
			}
			top := h.Walls + rise
			if in(x, z, jetty) {
				out(x, z, h.Walls, max(top-2, h.Walls), panel)
				if rise > 2 {
					out(x, z, h.Walls, h.Walls+1, frame) // the tie beam
				}
			}
			out(x, z, max(top-2, h.Walls), top, roof)
		}
	}
	if h.Chimney {
		// A stone chimney at a gable, through the ridge.
		cx, cz := h.Stack()
		ridge := h.Walls + ((rz1-rz0)*3+1)/4
		if !alongX {
			ridge = h.Walls + ((rx1-rx0)*3+1)/4
		}
		for dx := range 2 {
			for dz := range 2 {
				out(cx+dx, cz+dz, 0, ridge+3, world.KeepStone)
			}
		}
	}
}

// spans lays a tree: roots spreading over the ground, a trunk two blocks
// across that thins as it rises, boughs out to the crown, and the crown,
// a cluster of rounded clumps of leaves.
func (t Tree) spans(out emit) {
	type ball struct{ x, y, z, r int } // doubled
	trunkTop := t.Height * 6 / 10
	c := t.Crown
	clumps := []ball{{0, 2 * (t.Height - c), 0, 2 * c}}
	for i := range 5 {
		// Five clumps round the middle one, a little lower, each way
		// round the tree set by the tree's place.
		h := int(hash(t.At[0], t.At[1], i, 31))
		ways := [][2]int{{7, 2}, {-2, 7}, {-7, -1}, {1, -7}, {5, -5}}
		w := ways[(i+h%2)%len(ways)]
		r := c * (6 + h%3) / 10
		clumps = append(clumps, ball{w[0] * c / 5, 2*(t.Height-c) - c + h%c, w[1] * c / 5, 2 * r})
	}
	in := func(dx, dy, dz int) bool {
		for _, b := range clumps {
			ex, ey, ez := dx-b.x, dy-b.y, dz-b.z
			if ex*ex+ey*ey*2+ez*ez <= b.r*b.r {
				return true
			}
		}
		return false
	}
	// The boughs: from the trunk's top out to each outer clump.
	bough := func(dx, dy, dz int) bool {
		for _, b := range clumps[1:] {
			a := [3]int64{0, int64(2 * trunkTop), 0}
			e := [3]int64{int64(b.x * 7 / 10), int64(b.y), int64(b.z * 7 / 10)}
			if dist3(a, e, [3]int64{int64(dx), int64(dy), int64(dz)}) <= 9 {
				return true
			}
		}
		return false
	}
	reach := c*2 + 2
	for x := t.At[0] - reach; x < t.At[0]+reach; x++ {
		for z := t.At[1] - reach; z < t.At[1]+reach; z++ {
			dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			// The roots and the trunk: wide at the foot, two across above.
			trunk := 0
			switch {
			case within(dx, dz, 4):
				trunk = trunkTop
			case within(dx, dz, 6):
				trunk = 4
			case abs(abs(dx)-abs(dz)) <= 1 && within(dx, dz, 14):
				trunk = 1 // the roots, out the four diagonals
			}
			start, last := 0, world.Air
			put := func(y int, b world.BlockID) {
				if b != last {
					if last != world.Air {
						out(x, z, start, y, last)
					}
					start, last = y, b
				}
			}
			for y := 0; y < t.Height+1; y++ {
				b := world.Air
				switch {
				case y < trunk:
					b = world.Log
				case y >= trunkTop/2 && bough(dx, 2*y+1, dz):
					b = world.Log
				case y >= trunkTop/2 && in(dx, 2*y+1, dz):
					b = world.Leaves
				}
				put(y, b)
			}
			put(t.Height+1, world.Air)
		}
	}
}

// spans lays a prop.
func (pr Prop) spans(out emit) {
	put := func(a, d, y0, y1 int, b world.BlockID) {
		x, z := place(pr.At, pr.Facing, a, d)
		out(x, z, y0, y1, b)
	}
	switch pr.Kind {
	case "crates":
		// Four crates in a square, one more on top, one by itself.
		for _, c := range [][3]int{{0, 0, 2}, {1, 0, 1}, {0, 1, 1}, {1, 1, 1}, {-1, 1, 1}} {
			put(c[0], c[1], 0, c[2], world.Crate)
		}
	case "barrels":
		for _, c := range [][3]int{{0, 0, 2}, {1, 0, 1}, {0, -1, 1}, {-1, 1, 1}} {
			put(c[0], c[1], 0, c[2], world.Barrel)
		}
	case "stall":
		// A market stall: a counter of planks along the front, a crate at
		// each end, timber posts at the corners and a striped awning that
		// falls towards the front; barrels and crates behind.
		for a := -3; a <= 3; a++ {
			switch {
			case a == -3 || a == 3:
				put(a, 1, 0, 5, world.Timber)
				put(a, -2, 0, 6, world.Timber)
			case a == -2 || a == 2:
				put(a, 1, 0, 2, world.Crate)
			default:
				put(a, 1, 0, 2, world.Planks)
			}
			cloth := world.Banner
			if (a+3)%2 == 1 {
				cloth = world.BannerBlue
			}
			put(a, 2, 4, 5, cloth)
			put(a, 1, 5, 6, cloth)
			put(a, 0, 5, 6, cloth)
			put(a, -1, 6, 7, cloth)
			put(a, -2, 6, 7, cloth)
		}
		put(-2, -1, 0, 2, world.Barrel)
		put(-1, -1, 0, 1, world.Barrel)
		put(1, -1, 0, 1, world.Crate)
		put(2, -1, 0, 2, world.Crate)
	case "lamp":
		put(0, 0, 0, 4, world.Timber)
		put(0, 0, 4, 5, world.Lantern)
	case "well":
		// A round well of stone, full of still water to the ground, so a
		// keeper who falls in swims out over its low rim; a little roof
		// of tile on two timber posts over it, the bucket's chain from a
		// beam.
		for a := -2; a <= 2; a++ {
			for d := -2; d <= 2; d++ {
				r2 := a*a + d*d
				switch {
				case r2 <= 2:
					put(a, d, -9, -8, world.KeepStoneDark)
					put(a, d, -8, 0, world.Water)
					put(a, d, 0, 1, world.Air)
				case r2 <= 5:
					put(a, d, -9, 1, world.KeepStone)
				}
			}
		}
		for _, a := range []int{-2, 2} {
			put(a, 0, 1, 5, world.Timber)
		}
		for a := -2; a <= 2; a++ {
			put(a, 0, 5, 6, world.Timber)
			put(a, -1, 5, 6, world.RoofTile)
			put(a, 1, 5, 6, world.RoofTile)
			put(a, 0, 6, 7, world.RoofTile)
		}
		put(0, 0, 3, 5, world.Iron) // the chain
	case "cart":
		// A handcart: a bed of planks with sides, on two wheels, its
		// shafts to the front.
		for a := -1; a <= 1; a++ {
			for d := -2; d <= 1; d++ {
				put(a, d, 1, 2, world.Planks)
				if a != 0 || d == -2 {
					put(a, d, 2, 3, world.Planks)
				}
			}
			put(a, 2, 1, 2, world.Timber)
		}
		put(0, 0, 2, 3, world.Crate)
		for _, a := range []int{-2, 2} {
			put(a, -1, 0, 2, world.Log) // the wheels
		}
	case "bench":
		for a := -2; a <= 2; a++ {
			if a == -2 || a == 2 {
				put(a, 0, 0, 1, world.Timber)
			}
			put(a, 0, 1, 2, world.Planks)
		}
	case "bed":
		// A garden bed: rows of herbs in dark earth, in a border of stone.
		for a := -4; a <= 4; a++ {
			for d := -2; d <= 2; d++ {
				switch {
				case a == -4 || a == 4 || d == -2 || d == 2:
					put(a, d, -1, 0, world.KeepStone)
				case d == 0:
					put(a, d, -1, 0, world.Dirt)
				default:
					put(a, d, -1, 0, world.Dirt)
					put(a, d, 0, 1, world.Leaves)
				}
			}
		}
	case "brazier":
		// A stone pillar with an iron bowl of embers on it, that lights
		// the yard round it at night.
		put(0, 0, 0, 3, world.KeepStone)
		for a := -1; a <= 1; a++ {
			for d := -1; d <= 1; d++ {
				if a != 0 || d != 0 {
					put(a, d, 3, 4, world.Iron)
				}
			}
		}
		put(0, 0, 3, 5, world.Embers)
	case "bush":
		for a := -1; a <= 1; a++ {
			for d := -1; d <= 1; d++ {
				hi := 2
				if a == 0 && d == 0 {
					hi = 3
				} else if a != 0 && d != 0 {
					hi = 1
				}
				put(a, d, 0, hi, world.Leaves)
			}
		}
	}
}

// spans lays a hanging: the iron rod a block wider than the cloth, and
// the cloth under it, cut in two tails at the bottom.
func (h Hanging) spans(out emit) {
	half := h.Width / 2
	for a := -half - 1; a < h.Width-half+1; a++ {
		x, z := place(h.At, h.Facing, a, 0)
		out(x, z, h.Top, h.Top+1, world.Iron)
		if a < -half || a >= h.Width-half {
			continue
		}
		cut := 0
		if k := a + half; k > 0 && k < h.Width-1 && (k == h.Width/2 || k == (h.Width-1)/2) {
			cut = 3 // the notch between the tails
		}
		out(x, z, h.Top-h.Length+cut, h.Top, world.BannerBlue)
	}
}

// archOpen gives how high an arch's opening is at the doubled offset u
// from its middle: upright sides, then a round head as wide as the arch.
// 0 is outside it.
func archOpen(u, width, height int) int {
	if abs(u) >= width {
		return 0
	}
	r := width // the head's doubled radius
	spring := height - width/2
	return spring + int(isqrt(int64(r*r-u*u))/2)
}

// archFrame is how wide an arch's frame of pale stone is round its mouth.
const archFrame = 2

// spans lays an arch: its mouth and passage cut into the face, flagged,
// its walls of mossy stone, a frame of pale stone standing a block proud
// of the face with a dark keystone, the portcullis's teeth at the top of
// the mouth, torches on brackets either side of the passage, and at its
// end a pair of iron doors in a dark arch. A sealed arch's mouth is
// ringed with embers.
func (a Arch) spans(out emit) {
	w := a.Width
	for u2 := -w - 2*archFrame; u2 < w+2*archFrame; u2 += 2 {
		u := u2 + 1 // doubled offset of the column's middle
		open := archOpen(u, w, a.Height)
		outer := archOpen(u, w+2*archFrame, a.Height+archFrame)
		for d := -a.Depth; d <= 0; d++ {
			x, z := place(a.At, a.Facing, u2/2, d)
			switch {
			case d == 0:
				// The frame, proud of the face, round the mouth and over its
				// head, with the keystone at the top.
				if outer > 0 {
					out(x, z, -1, 0, world.Flagstone)
					out(x, z, open, outer, world.KeepStonePale)
					if abs(u) <= 3 {
						out(x, z, max(open, outer-archFrame-1), outer, world.KeepStoneDark)
					}
				}
			case open > 0:
				out(x, z, -1, 0, world.Flagstone)
				out(x, z, 0, open, world.Air)
				out(x, z, open, open+2, world.MossStone) // the vault
				if d == -1 {
					// The portcullis's teeth, up in the head.
					if abs(u)%4 == 1 && open > 2 {
						out(x, z, open-2, open, world.Iron)
					}
					if a.Sealed {
						// Embers round the mouth: up its sides and over its head.
						if abs(u) >= w-2 {
							out(x, z, 0, open, world.Embers)
						} else {
							out(x, z, open-1, open, world.Embers)
						}
					}
				}
				if d == -a.Depth {
					// The end: iron doors in a dark arch.
					out(x, z, 0, open, world.KeepStoneDark)
					if abs(u) < w-4 {
						out(x, z, 0, archOpen(u, w-4, a.Height-4), world.Iron)
					}
				}
			default:
				// The passage's walls, of mossy stone.
				if lining := archOpen(u, w+4, a.Height+2); lining > 0 {
					out(x, z, -1, lining, world.MossStone)
				}
			}
		}
	}
	// Torches on brackets either side of the passage, half way along.
	for _, along := range []int{-w / 2, w/2 - 1} {
		x, z := place(a.At, a.Facing, along, -a.Depth/2)
		out(x, z, 5, 6, world.KeepStone)
		out(x, z, 6, 7, world.Torch)
	}
}

// spans lays the quest board: two posts, a board of planks between them
// with notices of plaster on it, a ridge of red tile over it and a
// lantern on each post.
func (b Board) spans(out emit) {
	half := boardWide / 2
	for a := -half - 1; a <= half+1; a++ {
		x, z := place(b.At, b.Facing, a, 0)
		switch {
		case a == -half-1 || a == half+1:
			out(x, z, 0, boardTall, world.Timber)
			out(x, z, boardTall, boardTall+1, world.Lantern)
		default:
			out(x, z, 2, 7, world.Planks)
			for y := 2; y < 7; y++ {
				if hash(a, y, 0, 33)%3 == 0 {
					out(x, z, y, y+1, world.Plaster) // a notice
				}
			}
			out(x, z, 7, 8, world.RoofTile)
		}
	}
}

// yardReach is how far from the Keep's middle the Hearthyard's parts
// reach, on x and on z.
func (p *Plan) yardReach() int {
	r := 0
	far := func(at [2]int, d int) { r = max(r, abs(at[0])+d, abs(at[1])+d) }
	if y := p.Yard; y != nil {
		for _, l := range y.Paths {
			far(l.From, l.Width)
			far(l.To, l.Width)
		}
		for _, l := range y.Plazas {
			far(l.At, l.Radius)
		}
		for _, f := range y.Fountains {
			far(f.At, f.Radius)
		}
		for _, h := range y.Houses {
			far(h.Min, 3)
			far(h.Max, 3)
		}
		for _, t := range y.Trees {
			far(t.At, 2*t.Crown+2)
		}
		for _, pr := range y.Props {
			far(pr.At, propKinds[pr.Kind]+1)
		}
		for _, h := range y.Hangings {
			far(h.At, h.Width+2)
		}
	}
	for _, a := range p.Arches {
		far(a.At, a.Width/2+a.Depth+archFrame+3)
	}
	if b := p.Board; b != nil {
		far(b.At, boardWide)
	}
	return r
}

// checkV3 checks the parts K5 added (optional in version 2).
func (p *Plan) checkV3(bad badFunc, size sizeFunc, position positionFunc, height heightFunc, named namedFunc) {
	facing := func(at, f string) {
		if !facings[f] {
			bad(at, "facing %q is not north, south, east or west", f)
		}
	}
	if y := p.Yard; y != nil {
		for i, l := range y.Paths {
			at := fmt.Sprintf("yard.paths[%d]", i)
			position(at+".from", l.From)
			position(at+".to", l.To)
			// A kerb takes one block on each side. Width 3 has no column
			// inside both kerbs when the path follows a block axis, so it
			// would contain no flagstones.
			size(at, "width", l.Width, 4)
			height(at, "base", l.Base)
		}
		for i, l := range y.Plazas {
			at := fmt.Sprintf("yard.plazas[%d]", i)
			position(at+".at", l.At)
			size(at, "radius", l.Radius, 3)
			height(at, "base", l.Base)
		}
		for i, f := range y.Fountains {
			at := fmt.Sprintf("yard.fountains[%d]", i)
			named(at, f.Name)
			position(at+".at", f.At)
			height(at, "base", f.Base)
			size(at, "middle", f.Middle, 1)
			size(at, "inner", f.Inner, 1)
			size(at, "radius", f.Radius, 1)
			// Each ring is two blocks wide, and each pool a block or more.
			if f.Inner < f.Middle+3 || f.Radius < f.Inner+3 {
				bad(at, "middle %d, inner %d and radius %d leave no room for the basins", f.Middle, f.Inner, f.Radius)
			}
		}
		for i, h := range y.Houses {
			at := fmt.Sprintf("yard.houses[%d]", i)
			named(at, h.Name)
			position(at+".min", h.Min)
			position(at+".max", h.Max)
			height(at, "base", h.Base)
			size(at, "width (max x - min x)", h.Max[0]-h.Min[0], houseLeast)
			size(at, "depth (max z - min z)", h.Max[1]-h.Min[1], houseLeast)
			size(at, "storey", h.Storey, 6)
			size(at, "walls", h.Walls, h.Storey+5)
			if h.Roof != RoofSlate && h.Roof != RoofTiles {
				bad(at, "roof %q is not slate or tiles", h.Roof)
			}
			if !sides[h.Door] {
				bad(at, "door %q is not north, south, east or west", h.Door)
			}
		}
		for i, t := range y.Trees {
			at := fmt.Sprintf("yard.trees[%d]", i)
			named(at, t.Name)
			position(at+".at", t.At)
			height(at, "base", t.Base)
			size(at, "crown", t.Crown, 3)
			size(at, "height", t.Height, 2*t.Crown+4)
		}
		for i, pr := range y.Props {
			at := fmt.Sprintf("yard.props[%d]", i)
			position(at+".at", pr.At)
			height(at, "base", pr.Base)
			if _, ok := propKinds[pr.Kind]; !ok {
				bad(at, "kind %q is not crates, barrels, stall, lamp, bush, well, cart, bench, bed or brazier", pr.Kind)
			}
			if pr.Facing != "" {
				facing(at, pr.Facing)
			}
		}
		for i, h := range y.Hangings {
			at := fmt.Sprintf("yard.hangings[%d]", i)
			position(at+".at", h.At)
			facing(at, h.Facing)
			height(at, "top", h.Top)
			size(at, "width", h.Width, 2)
			size(at, "length", h.Length, 4)
			if h.Length > h.Top {
				bad(at, "length %d reaches under the ground from top %d", h.Length, h.Top)
			}
		}
	}
	dungeons := map[string]bool{}
	for i, a := range p.Arches {
		at := fmt.Sprintf("arches[%d]", i)
		named(at, a.Name)
		position(at+".at", a.At)
		facing(at, a.Facing)
		height(at, "base", a.Base)
		size(at, "width", a.Width, archLeast)
		size(at, "depth", a.Depth, 2)
		size(at, "height", a.Height, a.Width/2+4)
		switch {
		case a.Dungeon == "":
			bad(at, "no dungeon")
		case dungeons[a.Dungeon]:
			bad(at, "a second arch for the dungeon %q", a.Dungeon)
		}
		dungeons[a.Dungeon] = true
	}
	for i, s := range p.Statues {
		if s.Pose != "" && s.Pose != PoseSword && s.Pose != PoseFlame {
			bad(fmt.Sprintf("statues[%d]", i), "pose %q is not sword or flame", s.Pose)
		}
	}
	for i, m := range p.Ramps {
		at := fmt.Sprintf("ramps[%d]", i)
		size(at, "steps", m.Steps, 0)
		size(at, "keeper", m.Keeper, 0)
		if m.Steps == 1 || m.Steps > 0 && abs(m.To[1]-m.From[1])%m.Steps != 0 {
			bad(at, "steps %d is not 2 or more and a part of its climb, %d", m.Steps, abs(m.To[1]-m.From[1]))
		}
		if m.Keeper > 0 && (m.Steps == 0 || 2*(m.Keeper+1) >= m.Width) {
			bad(at, "a keeper stair %d wide each side needs giant steps and room between them in %d", m.Keeper, m.Width)
		}
	}
	if b := p.Board; b != nil {
		position("board.at", b.At)
		facing("board", b.Facing)
		height("board", "base", b.Base)
	}
}

// ArchWay is where a dungeon arch's passage is, for the game to know who
// walks in (#429): the columns from its mouth to its doors (X0, Z0 up to
// X1, Z1, not included) and the heights from its floor Y0 up to its head
// Y1 (not included), from the Keep's middle and the Crag's top.
type ArchWay struct {
	Name, Dungeon          string
	Sealed                 bool
	X0, Z0, X1, Z1, Y0, Y1 int
}

// ArchWays gives the plan's arches' passages.
func (p *Plan) ArchWays() []ArchWay {
	var out []ArchWay
	for _, a := range p.Arches {
		x0, z0 := place(a.At, a.Facing, -a.Width/2, 0)
		x1, z1 := place(a.At, a.Facing, a.Width/2-1, -a.Depth)
		out = append(out, ArchWay{
			Name: a.Name, Dungeon: a.Dungeon, Sealed: a.Sealed,
			X0: min(x0, x1), Z0: min(z0, z1), X1: max(x0, x1) + 1, Z1: max(z0, z1) + 1,
			Y0: a.Base, Y1: a.Base + a.Height,
		})
	}
	return out
}
