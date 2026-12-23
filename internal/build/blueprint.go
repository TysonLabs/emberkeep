package build

import (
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

// cell is one block of a placed shape: where it goes, and where it comes
// from in the shape.
type cell struct{ to, from [3]int }

// cells gives where each block of the shape goes when it is placed at at,
// turned turn quarter turns (0 to 3) about the vertical. at is the middle of
// the bottom of the shape: the shape's lowest layer is on at's layer, and
// its middle on x and z is at at (leaning to the low side for an even
// width).
func (s *Shape) cells(at [3]int, turn int) []cell {
	turn = ((turn % 4) + 4) % 4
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
				tx, tz := turnXZ(x-s.Lo[0], z-s.Lo[2], n, m, turn)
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

// StampPlan works out a stamp of the shape at at, turned turn quarter
// turns, as Stamp does it: the cells it fills, and the cells it would fill
// but may not (not empty, not the player's to change, outside the world,
// or a solid block in a body). The preview and the stamp both use it.
func StampPlan(w *world.World, s *Shape, at [3]int, turn int, may May, keepOut ...Box) (cells, barred [][3]int) {
	for _, c := range s.cells(at, turn) {
		if ok := stampable(w, s, c, may, keepOut); ok {
			cells = append(cells, c.to)
		} else {
			barred = append(barred, c.to)
		}
	}
	return cells, barred
}

func stampable(w *world.World, s *Shape, c cell, may May, keepOut []Box) bool {
	x, y, z := c.to[0], c.to[1], c.to[2]
	if !world.InWorld(x, y, z) || !may.allows(x, y, z) {
		return false
	}
	if b := w.At(x, y, z); b != world.Air && !b.Liquid() {
		return false // blocks already there are kept
	}
	if b := s.w.At(c.from[0], c.from[1], c.from[2]); b != world.Air && !Placeable(b) {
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

// Stamp places a copy of the shape at at, turned turn quarter turns about
// the vertical (see cells for where at is). Like Place it fills only empty
// cells (air or water) that may be changed, and keeps the blocks already
// there; a solid block is not placed into a keepOut box. Small cubes
// and fittings are turned with their block. It reports the chunks to draw again.
func Stamp(w *world.World, s *Shape, at [3]int, turn int, may May, keepOut ...Box) Edit {
	turn = ((turn % 4) + 4) % 4
	var changed [][3]int
	glowChanged := false
	for _, c := range s.cells(at, turn) {
		if !stampable(w, s, c, may, keepOut) {
			continue
		}
		light := w.LightAt(c.to[0], c.to[1], c.to[2])
		if w.CopyCell(c.to, s.w, c.from, turn, world.NoMirror) {
			changed = append(changed, c.to)
			glowChanged = glowChanged || light != w.LightAt(c.to[0], c.to[1], c.to[2])
		}
	}
	return result(w, changed, glowChanged)
}

// InTheWay reports whether putting the shape back where it was taken from,
// the chunk at chunk, would put a solid block in a keepOut box: a blueprint
// is not loaded into a body.
func (s *Shape) InTheWay(chunk [3]int, keepOut ...Box) bool {
	if s == nil {
		return false
	}
	var o [3]int
	for i := range o {
		o[i] = chunk[i] * world.ChunkSize
	}
	for y := s.Lo[1]; y < s.Hi[1]; y++ {
		for z := s.Lo[2]; z < s.Hi[2]; z++ {
			for x := s.Lo[0]; x < s.Hi[0]; x++ {
				if !s.solid([3]int{x, y, z}) {
					continue
				}
				for _, k := range keepOut {
					if overlaps(k, o[0]+x, o[1]+y, o[2]+z) {
						return true
					}
				}
			}
		}
	}
	return false
}

// StampPlaced is Stamp, and also gives the step that takes it back (#296:
// undo the last placed copy).
func StampPlaced(w *world.World, s *Shape, at [3]int, turn int, may May, keepOut ...Box) (Edit, Step) {
	cells, _ := StampPlan(w, s, at, turn, may, keepOut...)
	return Record(w, cells, func() Edit { return Stamp(w, s, at, turn, may, keepOut...) })
}
