package keep

import (
	"fmt"
	"regexp"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Keep's insides (part K6, #430), all optional in version 2: the Great
// Hall furnished, towers with a keeper's stair round the inside of their
// wall and doors onto the wall-walks, the ward buildings (stone houses,
// House.Stone), the dark corridors in the middle ward's terrace with their
// cells, and the authored pieces stamped at named places.

// FurnishGreat furnishes a hall as the Great Hall: an aisle of red cloth
// from the door to a dais at the far end, two rows of pale pillars, and
// stained glass in its windows. Its thrones, tables and chandeliers are
// pieces.
const FurnishGreat = "great"

// TowerDoor is a door through a tower's wall, facing a way, its sill at
// Y over the tower's base.
type TowerDoor struct {
	Way    string `json:"way"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Corridor is a passage of dark mossy stone cut in a straight line along
// x or z, with torches on its walls and, if Cells is set, a cell behind
// iron bars every Cells blocks on both sides; every Chests-th cell has a
// chest (set dressing: the Keep's loot chests are part K10's, loot.json).
type Corridor struct {
	Name   string `json:"name"`
	From   [2]int `json:"from"`
	To     [2]int `json:"to"`
	Width  int    `json:"width"`
	Height int    `json:"height"` // to the crown of its round vault
	Base   int    `json:"base,omitempty"`
	Cells  int    `json:"cells,omitempty"`
	Chests int    `json:"chests,omitempty"`
}

// Piece is an authored piece of the Keep: a blueprint (one chunk, made in
// the workshop and taken with `keeptool export`) in data/keep/pieces,
// stamped with its lowest north-west corner at At, turned Turn quarter
// turns clockwise. Its blocks are laid over the Keep's; its air is not.
type Piece struct {
	Name string `json:"name"`
	File string `json:"file"` // data/keep/pieces/<file>.bp
	At   [3]int `json:"at"`
	Turn int    `json:"turn,omitempty"`
}

// PieceDir is where the pieces' files are, in the game's data.
const PieceDir = "keep/pieces"

// The sizes the insides keep to.
const (
	cellDeep     = 5  // a cell's depth behind the bars
	cellWide     = 5  // and its width
	cellTall     = 6  // its height
	torchEvery   = 8  // a corridor's torches, along each wall, where it has no cells
	towerDoorMin = 3  // a tower door's least width
	stairLane    = 3  // a tower stair's width, inside the wall
	stairLeast   = 12 // the least rise of a tower stair in a turn
	headroom     = 4  // the air a keeper needs over a step
)

var pieceFile = regexp.MustCompile(`^[a-z0-9_]{1,40}$`)

// quarter is a quarter turn in the whole-number angle turnOf gives.
const quarter = 1 << 12

// turnOf gives the way round to the doubled offset (dx, dz) from north
// (-z), turning east first, in quarters of quarter each: a "diamond"
// angle, not even in degrees but always rising, and whole numbers, so the
// same in every build.
func turnOf(dx, dz int) int {
	ax, az := abs(dx), abs(dz)
	if ax+az == 0 {
		return 0
	}
	p := quarter * ax / (ax + az)
	switch {
	case dx >= 0 && dz < 0:
		return p
	case dx > 0 && dz >= 0:
		return 2*quarter - p
	case dx <= 0 && dz > 0:
		return 2*quarter + p
	}
	return 4*quarter - p
}

// wayTurn gives turnOf for a way.
func wayTurn(way string) int {
	switch way {
	case "east":
		return quarter
	case "south":
		return 2 * quarter
	case "west":
		return 3 * quarter
	}
	return 0
}

// stairSpans lays a tower's stair: a lane stairLane blocks wide just
// inside its wall that climbs Stair blocks each turn, starting at the base
// at StairWay and turning east from there, up to the highest floor. Where
// the stair would meet a floor under a keeper's head, the floor is open.
func (t Tower) stairSpans(out emit) {
	if t.Stair == 0 {
		return
	}
	in := 2 * (t.Radius - t.Wall)
	top := 0
	for _, f := range t.Floors {
		top = max(top, f+floorThick)
	}
	start := wayTurn(t.StairWay)
	for x := t.At[0] - t.Radius; x < t.At[0]+t.Radius; x++ {
		for z := t.At[1] - t.Radius; z < t.At[1]+t.Radius; z++ {
			dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
			if !within(dx, dz, in) || within(dx, dz, in-2*stairLane) {
				continue
			}
			turn := (turnOf(dx, dz) - start + 4*quarter) % (4 * quarter)
			off := t.Stair * turn / (4 * quarter)
			for y := off; y <= top; y += t.Stair {
				for _, f := range t.Floors {
					if y > f-headroom && y < f+floorThick {
						out(x, z, f, f+floorThick, world.Air)
					}
				}
				if y > 0 {
					out(x, z, y-1, y, world.Flagstone)
				}
			}
		}
	}
	// A lantern under each floor, in the middle, to light the room under it.
	for _, f := range t.Floors {
		for dx := -1; dx < 1; dx++ {
			for dz := -1; dz < 1; dz++ {
				out(t.At[0]+dx, t.At[1]+dz, f-1, f, world.Lantern)
			}
		}
	}
}

// doorSpans cuts a tower's doors through its wall.
func (t Tower) doorSpans(out emit) {
	in := 2 * (t.Radius - t.Wall)
	for _, d := range t.Doors {
		fx, fz := facingAxes(d.Way)
		for x := t.At[0] - t.Radius; x < t.At[0]+t.Radius; x++ {
			for z := t.At[1] - t.Radius; z < t.At[1]+t.Radius; z++ {
				dx, dz := 2*(x-t.At[0])+1, 2*(z-t.At[1])+1
				if within(dx, dz, in) || !within(dx, dz, 2*t.Radius) {
					continue
				}
				out2, across := dx*fx+dz*fz, dx*fz+dz*fx // doubled: out along the way, and across it
				if out2 > 0 && abs(across) < d.Width {
					out(x, z, d.Y, d.Y+d.Height, world.Air)
				}
			}
		}
	}
}

// furnish dresses a hall's inside when it is the Great Hall: the aisle,
// the dais and the pillars.
func (h Hall) furnish(out emit) {
	if h.Furnish != FurnishGreat {
		return
	}
	x0, z0, x1, z1 := h.Min[0]+h.Wall, h.Min[1]+h.Wall, h.Max[0]-h.Wall, h.Max[1]-h.Wall
	mid := h.Min[0] + h.Max[0] // doubled
	dais := (z1 - z0) / 5
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			u := 2*x + 1 - mid
			switch {
			case z < z0+dais && abs(u) < (x1-x0)*2/5*2:
				// The dais at the north end, two blocks up, a step in front.
				out(x, z, -1, 2, world.KeepStonePale)
				if z == z0+dais-1 {
					out(x, z, 1, 2, world.Air)
				}
			case abs(u) < 8:
				out(x, z, -1, 0, world.Banner) // the aisle's cloth
			}
		}
	}
	// Two rows of pillars, 3 blocks square, every 14 blocks out from the
	// aisle, each with a dark foot and head.
	for _, pz := range []int{z0 + dais + 6, z1 - 9} {
		for off := 21; mid/2+off+2 < x1; off += 14 {
			for _, side := range []int{-1, 1} {
				// The pillar's three columns, either side of a column's
				// middle, so the rows are the same either side of the
				// aisle.
				c := mid + side*(2*off+1)
				for x := (c-3)/2 - 1; x <= (c+3)/2; x++ {
					if abs(2*x+1-c) > 2 {
						continue
					}
					for z := pz; z < pz+3; z++ {
						out(x, z, 0, 2, world.KeepStoneDark)
						out(x, z, 2, h.Inside-3, world.KeepStonePale)
						out(x, z, h.Inside-3, h.Inside, world.KeepStoneDark)
					}
				}
			}
		}
	}
}

// TorchAt reports whether both walls have a torch a blocks from the
// corridor's lower end: every torchEvery blocks, and between two cells
// where there are cells, since a torch in a cell's place would be its bars.
func (c Corridor) TorchAt(a int) bool {
	if c.Cells > cellWide {
		between := c.Cells/2 - 1 - (c.Cells-cellWide)/2
		return a >= 0 && a%c.Cells == between
	}
	return a >= 0 && a%torchEvery == torchEvery/2
}

// spans lays a corridor.
func (c Corridor) spans(out emit) {
	alongX := c.From[1] == c.To[1]
	lo, hi, line := min(c.From[1], c.To[1]), max(c.From[1], c.To[1]), c.From[0]
	bars := world.IronBarsZ
	if alongX {
		lo, hi, line = min(c.From[0], c.To[0]), max(c.From[0], c.To[0]), c.From[1]
		bars = world.IronBars
	}
	at := func(a, across int) (x, z int) {
		if alongX {
			return a, line + across
		}
		return line + across, a
	}
	w := c.Width
	half := w / 2
	cell := 0
	for a := lo; a < hi; a++ {
		// The doubled across of a column's middle: the corridor's columns
		// are -half .. w-half-1.
		for k := -half - 1; k <= w-half; k++ {
			x, z := at(a, k)
			u := 2*k + 1 - (w - 2*half) // doubled, from the corridor's middle
			if k == -half-1 || k == w-half {
				// The walls, of mossy stone, with torches (TorchAt).
				out(x, z, -1, c.Height+2, world.MossStone)
				if c.TorchAt(a - lo) {
					out(x, z, 4, 5, world.Torch)
				}
				continue
			}
			open := archOpen(u, w, c.Height)
			out(x, z, -1, 0, world.Flagstone)
			out(x, z, 0, open, world.Air)
			out(x, z, open, c.Height+2, world.MossStone)
		}
	}
	// The cells after the walls, so their bars are not walled over.
	for a := lo; a < hi; a++ {
		if c.Cells == 0 || (a-lo)%c.Cells != c.Cells/2 || a+cellWide > hi {
			continue
		}
		// A cell either side: bars in the wall, mossy stone round it.
		for _, side := range []int{-1, 1} {
			cell++
			chest := c.Chests > 0 && cell%c.Chests == 0
			wall := -half - 1
			if side > 0 {
				wall = w - half
			}
			for i := 0; i < cellWide; i++ {
				for d := 0; d <= cellDeep+1; d++ {
					x, z := at(a+i, wall+side*d)
					switch {
					case d == 0:
						if i > 0 && i < cellWide-1 {
							out(x, z, 0, cellTall-1, bars)
						}
					case d == cellDeep+1 || i == 0 || i == cellWide-1:
						out(x, z, -1, cellTall+1, world.MossStone)
					default:
						out(x, z, -1, 0, world.Flagstone)
						out(x, z, 0, cellTall, world.Air)
						out(x, z, cellTall, cellTall+1, world.MossStone)
						if chest && d == cellDeep && i == cellWide/2 {
							out(x, z, 0, 1, world.Chest)
						}
					}
				}
			}
		}
	}
}

// pieceRun is a run of one block up a column of a piece, from the piece's
// lowest north-west corner.
type pieceRun struct {
	x, z, y0, y1 int
	b            world.BlockID
}

// pieceShape is a piece read: its runs, and its width (x) and depth (z).
// Only the runs are kept, not the piece's world, so the plan stays small.
type pieceShape struct {
	runs       []pieceRun
	wide, deep int
}

// shapeOf reads a piece's runs from its blueprint.
func shapeOf(s *build.Shape) *pieceShape {
	pw := s.World()
	ps := &pieceShape{wide: s.Hi[0] - s.Lo[0], deep: s.Hi[2] - s.Lo[2]}
	for x := s.Lo[0]; x < s.Hi[0]; x++ {
		for z := s.Lo[2]; z < s.Hi[2]; z++ {
			for y := s.Lo[1]; y < s.Hi[1]; {
				b := pw.At(x, y, z)
				n := y + 1
				for n < s.Hi[1] && pw.At(x, n, z) == b {
					n++
				}
				if b != world.Air {
					ps.runs = append(ps.runs, pieceRun{x - s.Lo[0], z - s.Lo[2], y - s.Lo[1], n - s.Lo[1], b})
				}
				y = n
			}
		}
	}
	return ps
}

// ValidatePiece checks that a blueprint can be used as a Keep piece. A
// player's own blocks need that saved world's painted-block table to draw;
// the Keep is stamped in every world and has no such table of its own.
func ValidatePiece(s *build.Shape) error {
	if s == nil {
		return nil
	}
	w := s.World()
	for x := s.Lo[0]; x < s.Hi[0]; x++ {
		for z := s.Lo[2]; z < s.Hi[2]; z++ {
			for y := s.Lo[1]; y < s.Hi[1]; y++ {
				if w.PartAt(x, y, z) != nil {
					return fmt.Errorf("a chipped block at %d, %d, %d cannot be used in the Keep", x, y, z)
				}
				b := w.At(x, y, z)
				if _, _, custom := b.CustomOf(); custom {
					return fmt.Errorf("a player's own block at %d, %d, %d cannot be used in the Keep", x, y, z)
				}
			}
		}
	}
	return nil
}

// Glass is the block in the hall's windows: stained glass in a hall with
// the great furnishing (K6), lit windows otherwise. The game finds the
// windows of the Great Hall by it, for K11's sun shafts.
func (h Hall) Glass() world.BlockID {
	if h.Furnish == FurnishGreat {
		return world.StainedGlass
	}
	return world.LitWindow
}

// pieceSpans lays the plan's pieces, whose shapes are loaded.
func (p *Plan) pieceSpans(out emit) {
	for i, pc := range p.Pieces {
		if i >= len(p.shapes) || p.shapes[i] == nil {
			continue
		}
		s := p.shapes[i]
		for _, r := range s.runs {
			u, v := r.x, r.z
			switch pc.Turn {
			case 1:
				u, v = s.deep-1-v, u
			case 2:
				u, v = s.wide-1-u, s.deep-1-v
			case 3:
				u, v = v, s.wide-1-u
			}
			b := r.b
			if pc.Turn%2 == 1 {
				switch b {
				case world.IronBars:
					b = world.IronBarsZ
				case world.IronBarsZ:
					b = world.IronBars
				}
			}
			out(pc.At[0]+u, pc.At[2]+v, pc.At[1]+r.y0, pc.At[1]+r.y1, b)
		}
	}
}

// loadPieces reads the plan's pieces from the game's data, each file once.
func (p *Plan) loadPieces(bad badFunc) {
	p.shapes = make([]*pieceShape, len(p.Pieces))
	p.pieceBytes = nil
	read := map[string]*pieceShape{}
	for i, pc := range p.Pieces {
		at := fmt.Sprintf("pieces[%d]", i)
		if s, ok := read[pc.File]; ok {
			p.shapes[i] = s
			continue
		}
		if !pieceFile.MatchString(pc.File) {
			bad(at, "file %q is not a name of a-z, 0-9 and _", pc.File)
			continue
		}
		b, err := data.Keep.ReadFile(PieceDir + "/" + pc.File + ".bp")
		if err != nil {
			bad(at, "file %q: %v", pc.File, err)
			continue
		}
		s, err := build.ReadBlueprint(b)
		switch {
		case err != nil:
			bad(at, "file %q: %v", pc.File, err)
			continue
		case s == nil:
			bad(at, "file %q holds nothing", pc.File)
			continue
		}
		if err := ValidatePiece(s); err != nil {
			bad(at, "file %q: %v", pc.File, err)
			continue
		}
		read[pc.File] = shapeOf(s)
		p.shapes[i] = read[pc.File]
		p.pieceBytes = append(p.pieceBytes, pc.File...)
		p.pieceBytes = append(p.pieceBytes, b...)
	}
}

// insideReach is how far from the Keep's middle the insides' parts reach.
func (p *Plan) insideReach() int {
	r := 0
	far := func(at [2]int, d int) { r = max(r, abs(at[0])+d, abs(at[1])+d) }
	for _, c := range p.Corridors {
		d := c.Width + 2
		if c.Cells > 0 {
			d += cellDeep + 2
		}
		far(c.From, d)
		far(c.To, d)
	}
	for _, pc := range p.Pieces {
		far([2]int{pc.At[0], pc.At[2]}, world.ChunkSize)
	}
	return r
}

// checkInsides checks the parts K6 added (optional in version 2).
func (p *Plan) checkInsides(bad badFunc, size sizeFunc, position positionFunc, height heightFunc, named namedFunc) {
	for i, h := range p.Halls {
		if h.Furnish != "" && h.Furnish != FurnishGreat {
			bad(fmt.Sprintf("halls[%d]", i), "furnish %q is not great", h.Furnish)
		}
	}
	for i, t := range p.Towers {
		at := fmt.Sprintf("towers[%d]", i)
		if t.Stair != 0 {
			hollow := t.Radius - t.Wall
			switch {
			case t.Stair < stairLeast:
				bad(at, "stair %d rises less than %d a turn", t.Stair, stairLeast)
			case hollow < stairLane+3:
				bad(at, "a stair needs a room %d across inside the wall, not %d", stairLane+3, hollow)
			case !facings[t.StairWay]:
				bad(at, "stair_way %q is not north, south, east or west", t.StairWay)
			case len(t.Floors) == 0:
				bad(at, "a stair needs floors to climb to")
			}
			// A floor the stair comes up to is a whole number of turns up.
			for j, f := range t.Floors {
				if (f+floorThick)%t.Stair != 0 {
					bad(at, "floor %d (floors[%d]): its top %d is not a whole number of the stair's turns of %d", f, j, f+floorThick, t.Stair)
				}
			}
		}
		for j, d := range t.Doors {
			dat := fmt.Sprintf("%s.doors[%d]", at, j)
			if !facings[d.Way] {
				bad(dat, "way %q is not north, south, east or west", d.Way)
			}
			size(dat, "width", d.Width, towerDoorMin)
			size(dat, "height", d.Height, headroom+1)
			height(dat, "y", d.Y)
			if d.Y+d.Height > t.Height {
				bad(dat, "the door's top %d is over the tower's %d", d.Y+d.Height, t.Height)
			}
			if t.Wall == t.Radius {
				bad(dat, "a solid tower has no doors")
			}
		}
	}
	for i, c := range p.Corridors {
		at := fmt.Sprintf("corridors[%d]", i)
		named(at, c.Name)
		position(at+".from", c.From)
		position(at+".to", c.To)
		height(at, "base", c.Base)
		size(at, "width", c.Width, 3)
		size(at, "height", c.Height, c.Width/2+headroom+1)
		size(at, "cells", c.Cells, 0)
		size(at, "chests", c.Chests, 0)
		switch {
		case c.From[0] != c.To[0] && c.From[1] != c.To[1]:
			bad(at, "from %v and to %v are not in a line along x or z", c.From, c.To)
		case c.From == c.To:
			bad(at, "from and to are the same")
		case c.Cells > 0 && c.Cells < cellWide+2:
			bad(at, "cells %d is closer than a cell's width and its walls, %d", c.Cells, cellWide+2)
		}
	}
	for i, pc := range p.Pieces {
		at := fmt.Sprintf("pieces[%d]", i)
		named(at, pc.Name)
		position(at+".at", [2]int{pc.At[0], pc.At[2]})
		height(at, "at's height", pc.At[1])
		if pc.Turn < 0 || pc.Turn > 3 {
			bad(at, "turn %d is not 0 to 3", pc.Turn)
		}
	}
	p.loadPieces(bad)
}
