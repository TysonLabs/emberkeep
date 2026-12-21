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
// nil when the chunk holds nothing. A blueprint is kept in chunk form 3
// (world.AppendRuns), never packed: it is saved in the gzipped save, and
// an older server must still read it.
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
				if b == world.Air {
					continue
				}
				count[b]++
				s.Blocks++
				c := [3]int{x, y, z}
				for a := range c {
					s.Lo[a] = min(s.Lo[a], c[a])
					s.Hi[a] = max(s.Hi[a], c[a]+1)
				}
			}
		}
	}
	if s.Blocks == 0 {
		return nil, nil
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
				if s.w.At(x, y, z) == world.Air {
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
	if b := s.w.At(c.from[0], c.from[1], c.from[2]); !Placeable(b) {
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
// there; a solid block is not placed into a keepOut box. Small cubes are
// turned with their block. It reports the chunks to draw again.
func Stamp(w *world.World, s *Shape, at [3]int, turn int, may May, keepOut ...Box) Edit {
	turn = ((turn % 4) + 4) % 4
	var changed [][3]int
	glowChanged := false
	for _, c := range s.cells(at, turn) {
		if !stampable(w, s, c, may, keepOut) {
			continue
		}
		fx, fy, fz := c.from[0], c.from[1], c.from[2]
		part := s.w.PartAt(fx, fy, fz)
		has := func(sx, sy, sz int) bool { return true }
		if part != nil {
			has = func(sx, sy, sz int) bool {
				// The piece at (sx, sz) of the placed block is the one
				// the turn brought there: turn the other way to find it.
				px, pz := turnXZ(sx, sz, world.Parts, world.Parts, (4-turn)%4)
				return part.Has(px, sy, pz)
			}
		}
		b := s.w.At(fx, fy, fz)
		was := w.At(c.to[0], c.to[1], c.to[2])
		if w.PutPieces(c.to[0], c.to[1], c.to[2], b, has) {
			changed = append(changed, c.to)
			glowChanged = glowChanged || was.Glows() != b.Glows()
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

// Placed is what a stamp put in a world, to take it back (#296: undo the
// last placed copy): the cells it filled, what each held before (air or
// water), and the block and pieces put there.
type Placed struct {
	Cells     [][3]int
	Was, Now  []world.BlockID
	NowPieces []*world.Part
}

func clonePart(p *world.Part) *world.Part {
	if p == nil {
		return nil
	}
	q := *p
	return &q
}

func samePart(a, b *world.Part) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// StampPlaced is Stamp, and also gives what it placed.
func StampPlaced(w *world.World, s *Shape, at [3]int, turn int, may May, keepOut ...Box) (Edit, Placed) {
	cells, _ := StampPlan(w, s, at, turn, may, keepOut...)
	was := make([]world.BlockID, len(cells))
	for i, c := range cells {
		was[i] = w.At(c[0], c[1], c[2])
	}
	e := Stamp(w, s, at, turn, may, keepOut...)
	var p Placed
	for i, c := range cells {
		if now := w.At(c[0], c[1], c[2]); now != was[i] {
			p.Cells, p.Was, p.Now = append(p.Cells, c), append(p.Was, was[i]), append(p.Now, now)
			p.NowPieces = append(p.NowPieces, clonePart(w.PartAt(c[0], c[1], c[2])))
		}
	}
	return e, p
}

// Unplace takes back a stamp: each of its cells that still holds the
// block placed there, and may be changed, gets back what it held before.
// A cell changed since is kept. It reports the chunks to draw again.
func Unplace(w *world.World, p Placed, may May) Edit {
	var changed [][3]int
	glowChanged := false
	for i, c := range p.Cells {
		x, y, z := c[0], c[1], c[2]
		if w.At(x, y, z) == p.Now[i] && samePart(w.PartAt(x, y, z), p.NowPieces[i]) &&
			may.allows(x, y, z) && w.Set(x, y, z, p.Was[i]) {
			changed = append(changed, c)
			glowChanged = glowChanged || p.Now[i].Glows() != p.Was[i].Glows()
		}
	}
	return result(w, changed, glowChanged)
}
