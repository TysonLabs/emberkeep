package build

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// Blueprints: a build saved from a player's workshop, to place copies of.
// A blueprint is the bytes of the workshop's one chunk, as
// world.AppendChunk writes them, so it is checked, stored and sent the
// way chunks are. Shape is a blueprint read back, ready to place.

// Slots is how many blueprints a player keeps: 100 to start (#296), a
// starting point and not a cap of the design. The build bar shows them a
// page of len(Palette) at a time.
const Slots = 100

// World gives the shape's blocks: a world of their own, in chunk (0, 0, 0).
// It is for reading only.
func (s *Shape) World() *world.World { return s.w }

// Shape is a blueprint ready to place: its blocks in a world of their own,
// in chunk (0, 0, 0), and the box they fill there.
type Shape struct {
	w      *world.World
	Lo, Hi [3]int        // the box the blocks fill: Lo inside, Hi just past it
	Block  world.BlockID // the block type it has most of, to show it by
	Blocks int           // how many blocks it has
	// Fittings is how many fittings it has. With none, a stamp needs no
	// count of the plot's (Rules).
	Fittings int
}

// TakeBlueprint gives the bytes of a chunk of a world as a blueprint, or
// nil when the chunk holds nothing. A blueprint is kept as
// world.AppendRuns gives it, never packed: it is saved in the gzipped save.
// Mixed blocks and fittings are part of it.
func TakeBlueprint(w *world.World, chunk [3]int) []byte {
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			for x := 0; x < world.ChunkSize; x++ {
				if w.At(chunk[0]*world.ChunkSize+x, chunk[1]*world.ChunkSize+y, chunk[2]*world.ChunkSize+z) != world.Air {
					return w.AppendRuns(nil, chunk[0], chunk[1], chunk[2])
				}
			}
		}
	}
	const n = world.ChunkSize
	if w.CountFittings([3]int{chunk[0] * n, chunk[1] * n, chunk[2] * n}, [3]int{chunk[0]*n + n, chunk[1]*n + n, chunk[2]*n + n}) > 0 {
		return w.AppendRuns(nil, chunk[0], chunk[1], chunk[2])
	}
	return nil
}

// ReadBlueprint reads a blueprint's bytes. Bytes that are not a chunk are
// an error; a chunk that holds nothing gives nil.
func ReadBlueprint(data []byte) (*Shape, error) {
	w := new(world.World)
	if err := w.LoadChunk(0, 0, 0, data); err != nil {
		return nil, err
	}
	s := &Shape{w: w, Lo: [3]int{world.ChunkSize, world.ChunkSize, world.ChunkSize}}
	count := map[world.BlockID]int{}
	for y := 0; y < world.ChunkSize; y++ {
		for z := 0; z < world.ChunkSize; z++ {
			for x := 0; x < world.ChunkSize; x++ {
				b := w.At(x, y, z)
				if b == world.Air && len(w.Fittings(x, y, z)) == 0 {
					continue
				}
				if b != world.Air {
					count[b]++
					s.Blocks++
				}
				s.Fittings += len(w.Fittings(x, y, z))
				c := [3]int{x, y, z}
				for a := range c {
					s.Lo[a] = min(s.Lo[a], c[a])
					s.Hi[a] = max(s.Hi[a], c[a]+1)
				}
			}
		}
	}
	if s.Hi == [3]int{} {
		return nil, nil
	}
	if s.Blocks == 0 {
		s.Block = world.Planks // fittings alone: shown by any block
	}
	for b, n := range count {
		if n > count[s.Block] || n == count[s.Block] && b < s.Block {
			s.Block = b
		}
	}
	return s, nil
}

// Size gives the box the shape fills, turned turn quarter turns.
func (s *Shape) Size(turn int) [3]int {
	d := [3]int{s.Hi[0] - s.Lo[0], s.Hi[1] - s.Lo[1], s.Hi[2] - s.Lo[2]}
	if turn%2 == 1 {
		d[0], d[2] = d[2], d[0]
	}
	return d
}

// turnXZ turns a place in a box of n by m on x and z by a number of
// quarter turns about the vertical, and gives its place in the turned box.
func turnXZ(x, z, n, m, turn int) (int, int) {
	for ; turn > 0; turn-- {
		x, z, n, m = m-1-z, x, m, n
	}
	return x, z
}

// Copy says where and how a copy of a shape goes.
type Copy struct {
	// At is the middle of the bottom of the copy: the shape's lowest layer is on
	// At's layer, and its middle on x and z is at At (leaning to the low
	// side for an even width).
	At [3]int
	// Turn is quarter turns about the vertical, any number.
	Turn int
	// Mirror flips the shape west to east, before it is turned. With the
	// turns that gives every mirror image there is.
	Mirror bool
}

func (c Copy) turns() int { return ((c.Turn % 4) + 4) % 4 }

// axis is the axis world.World.CopyCell mirrors on.
func (c Copy) axis() int {
	if c.Mirror {
		return 0
	}
	return world.NoMirror
}

// cell is one block of a placed shape: where it goes, and where it comes
// from in the shape.
type cell struct{ to, from [3]int }

// cells gives where each block of the shape goes when it is placed as c.
func (s *Shape) cells(c Copy) []cell {
	turn, at := c.turns(), c.At
	size := s.Size(turn)
	n, m := s.Hi[0]-s.Lo[0], s.Hi[2]-s.Lo[2]
	corner := [3]int{at[0] - size[0]/2, at[1], at[2] - size[2]/2}
	var out []cell
	for y := s.Lo[1]; y < s.Hi[1]; y++ {
		for z := s.Lo[2]; z < s.Hi[2]; z++ {
			for x := s.Lo[0]; x < s.Hi[0]; x++ {
				if s.w.At(x, y, z) == world.Air && len(s.w.Fittings(x, y, z)) == 0 {
					continue
				}
				bx := x - s.Lo[0]
				if c.Mirror {
					bx = n - 1 - bx
				}
				tx, tz := turnXZ(bx, z-s.Lo[2], n, m, turn)
				out = append(out, cell{
					to:   [3]int{corner[0] + tx, corner[1] + y - s.Lo[1], corner[2] + tz},
					from: [3]int{x, y, z},
				})
			}
		}
	}
	return out
}

// solid reports whether the shape's block at a place could stop a body: a
// solid block, whole or in pieces, since a body meets pieces one by one.
func (s *Shape) solid(from [3]int) bool { return s.w.At(from[0], from[1], from[2]).Solid() }

// Stamping is a copy of a shape worked out before it is placed. The
// preview draws it, and Do does exactly it, so the game and the server
// agree when their worlds and their Rules do.
type Stamping struct {
	// Cells are the cells it changes, and Barred those it leaves: a block or a
	// fitting is there, or they are not the player's to change, or outside
	// the world, or a solid block would be in a body.
	Cells, Barred [][3]int
	// LeftOut is how many of the shape's fittings it leaves out, but for
	// those that are there already. Full says that some are left out
	// because the plot has all it may (MaxPlotFittings): the player is told.
	LeftOut int
	Full    bool

	shape *Shape
	copy  Copy
	todo  []stamped // one for each of Cells
}

// stamped is what a Stamping does in one cell: whether the shape's block
// goes in, and the fittings to add.
type stamped struct {
	from     [3]int
	block    bool
	fittings []world.Fitting
}

// StampPlan works out a stamp of the shape. Like a place it fills only
// cells that are empty (air or water) and may be changed: blocks already
// there are kept, and a cell that is the home of a fitting takes no block. A
// cell of the shape with fittings and no block adds them to what is there.
// A fitting that CanPlaceFitting would refuse is left out, and the rest
// is placed.
func StampPlan(w *world.World, s *Shape, c Copy, r Rules) Stamping {
	p := Stamping{shape: s, copy: c}
	near := map[[3]int]int{} // fittings in each world.FittingCell, with those to come
	for _, q := range s.cells(c) {
		x, y, z := q.to[0], q.to[1], q.to[2]
		list := s.w.Fittings(q.from[0], q.from[1], q.from[2])
		block := s.w.At(q.from[0], q.from[1], q.from[2]) != world.Air
		if !world.InWorld(x, y, z) || !r.May.allows(x, y, z) || block && !stampable(w, s, q, r.KeepOut) {
			p.Barred = append(p.Barred, q.to)
			p.LeftOut += len(list)
			continue
		}
		do := stamped{from: q.from, block: block}
		if len(list) > 0 {
			k := [3]int{x / world.FittingCell, y / world.FittingCell, z / world.FittingCell}
			if _, ok := near[k]; !ok {
				near[k] = w.NearFittings(x, y, z)
			}
			here := len(w.Fittings(x, y, z))
			for _, f := range list {
				if c.Mirror {
					f = f.Mirrored(0)
				}
				f = f.Turned(c.turns())
				switch refuse(w, q.to, f, r, here+len(do.fittings), near[k]) {
				case Allowed:
					do.fittings = append(do.fittings, f)
					near[k]++
					r.Fittings++
				case AlreadyIn:
				case PlotFull:
					p.Full = true
					p.LeftOut++
				default:
					p.LeftOut++
				}
			}
		}
		if !block && len(do.fittings) == 0 {
			p.Barred = append(p.Barred, q.to)
			continue
		}
		p.Cells, p.todo = append(p.Cells, q.to), append(p.todo, do)
	}
	return p
}

// stampable reports whether the shape's block, which is not air, may go
// into its cell.
func stampable(w *world.World, s *Shape, c cell, keepOut []Box) bool {
	x, y, z := c.to[0], c.to[1], c.to[2]
	if !free(w, x, y, z) || !Placeable(s.w.At(c.from[0], c.from[1], c.from[2])) {
		return false
	}
	if s.solid(c.from) {
		for _, k := range keepOut {
			if overlaps(k, x, y, z) {
				return false
			}
		}
	}
	return true
}

// Do places the copy in w, the world it was worked out for. It reports the
// chunks to draw again.
func (p Stamping) Do(w *world.World) Edit {
	t := tally{w: w}
	for i, c := range p.Cells {
		do, was := p.todo[i], stand(w, c)
		if do.block {
			w.CopyCell(c, p.shape.w, do.from, p.copy.turns(), p.copy.axis())
			w.ClearFittings(c[0], c[1], c[2]) // only those the plan allows
		}
		for _, f := range do.fittings {
			w.AddFitting(c[0], c[1], c[2], f)
		}
		t.add(c, was)
	}
	return t.edit()
}

// Stamp places a copy of the shape, as StampPlan works it out.
func Stamp(w *world.World, s *Shape, c Copy, r Rules) Edit { return StampPlan(w, s, c, r).Do(w) }

// StampPlaced is Stamp, and also gives the step that takes it back (#296:
// undo the last placed copy).
func StampPlaced(w *world.World, s *Shape, c Copy, r Rules) (Edit, Step) {
	p := StampPlan(w, s, c, r)
	return Record(w, p.Cells, func() Edit { return p.Do(w) })
}

// nothing is a world to compare with where there was nothing. It is only
// read.
var nothing = new(world.World)

// InTheWay reports whether putting the shape back where it was taken from,
// the chunk at chunk, would put something solid in a keepOut box that is
// not there now: a blueprint is not loaded into a body. now is what is in
// the chunk (nil for nothing). It goes by small cube, so somebody who stands
// on half a block is not in that block's way.
func (s *Shape) InTheWay(now *Shape, chunk [3]int, keepOut ...Box) bool {
	if s == nil {
		return false
	}
	old := nothing
	if now != nil {
		old = now.w
	}
	const n = world.ChunkSize
	for _, k := range keepOut {
		var lo, hi [3]int
		for a := range lo {
			lo[a] = max(int(math.Floor(k.Min[a]))-chunk[a]*n, s.Lo[a])
			hi[a] = min(int(math.Ceil(k.Max[a]))-chunk[a]*n, s.Hi[a])
		}
		for y := lo[1]; y < hi[1]; y++ {
			for z := lo[2]; z < hi[2]; z++ {
				for x := lo[0]; x < hi[0]; x++ {
					c := [3]int{x, y, z}
					if shuts(s.w, c, old, c, [3]int{chunk[0]*n + x, chunk[1]*n + y, chunk[2]*n + z}, []Box{k}) {
						return true
					}
				}
			}
		}
	}
	return false
}
