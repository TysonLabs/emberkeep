package world

import "slices"

// Blocks of several materials (#459, docs/fine-building.md). A block built
// or painted with a brush under a block may hold up to MaxKinds block
// types, one for each small cube. It is a parted block (part.go) whose Part
// also says which type each cube is.
//
// The block stored in the chunk, what At gives, is the MAIN type: the one
// most of the cubes are of, the lowest ID in a tie. Everything that knows
// nothing of small cubes (water, light, the far view, a body's first
// place) works with that one. It is kept so by every edit, so the same
// cubes are always stored, written and compared the same way.

// MaxKinds is the most block types one block may hold.
const MaxKinds = 16

// mix is the types of a block's cubes, packed as they are written
// (codec.go), so a block of 2 types takes 68 bytes and one of 16 takes 288:
//
//	1 byte    how many types there are, n
//	kinds     each type as two bytes, low byte first: the main type, then
//	          the others going up by ID
//	at        each cube's place among the types, in kindBits(n) bits, the
//	          lowest bits of a byte first; 0 for a cube that is not there
//
// A block of one type has "". It is a string because it never changes, so
// Parts may share it, and two are the same types when they are equal.
type mix string

// newMix packs types and each cube's place among them.
func newMix(kinds []BlockID, at *[AllPieces]uint8) mix {
	wide := kindBits(len(kinds))
	var room [1 + MaxKinds*2 + AllPieces/2]byte
	b := append(room[:0], byte(len(kinds)))
	for _, k := range kinds {
		b = append(b, byte(k), byte(k>>8))
	}
	each := 8 / wide
	for i := 0; i < AllPieces; i += each {
		var v byte
		for j := range each {
			v |= at[i+j] << (j * wide)
		}
		b = append(b, v)
	}
	return mix(b)
}

func (m mix) n() int { return int(m[0]) }

// kind is type number k: 0 is the main one.
func (m mix) kind(k int) BlockID { return BlockID(m[1+2*k]) | BlockID(m[2+2*k])<<8 }

// at is the packed places of the cubes among the types.
func (m mix) at() mix { return m[1+2*m.n():] }

// index is the place among the types of cube number i.
func (m mix) index(i int) int {
	wide := kindBits(m.n())
	return int(m.at()[i*wide/8]>>(i*wide%8)) & (1<<wide - 1)
}

// cubeIndex is a small cube's place in its block, in the order of
// Part.bits.
func cubeIndex(x, y, z int) int { return (y*Parts+z)*Parts + x }

// Mixed reports whether the block holds more than one type.
func (p *Part) Mixed() bool { return p != nil && p.mix != "" }

// Full reports whether every small cube is there. A block with a Part is
// Full only when it is Mixed: a whole block of one type has no Part.
func (p *Part) Full() bool { return p.left == AllPieces }

// Kinds gives the types a mixed block holds, the main one first, or nil
// for a block of one type.
func (p *Part) Kinds() []BlockID {
	if !p.Mixed() {
		return nil
	}
	out := make([]BlockID, p.mix.n())
	for k := range out {
		out[k] = p.mix.kind(k)
	}
	return out
}

// Kind gives the type of the small cube at (x, y, z) of a block whose
// chunk holds main, or Air when it is not there.
func (p *Part) Kind(main BlockID, x, y, z int) BlockID {
	if !p.Has(x, y, z) {
		return Air
	}
	if p.mix == "" {
		return main
	}
	return p.mix.kind(p.mix.index(cubeIndex(x, y, z)))
}

// Equal reports whether two Parts hold the same cubes of the same types;
// nil is a whole block of one type. Never compare Parts with ==: it only
// says that they are the same one.
func (p *Part) Equal(q *Part) bool {
	if p == nil || q == nil {
		return p == q
	}
	return p == q || p.left == q.left && *p.bits == *q.bits && p.mix == q.mix
}

// CubeAt gives the type of one small cube: Air where there is none, and
// for air, water, torches and places outside the world, which have none.
func (w *World) CubeAt(x, y, z, sx, sy, sz int) BlockID {
	b := w.At(x, y, z)
	if !b.Opaque() || !inBlock(sx, sy, sz) {
		return Air
	}
	p := w.PartAt(x, y, z)
	if p == nil {
		return b
	}
	return p.Kind(b, sx, sy, sz)
}

// Cubes is the small cubes of one block, each a type or Air, by
// (y*Parts+z)*Parts+x.
type Cubes [AllPieces]BlockID

// At gives a pointer to the cube at (x, y, z), each 0 to Parts-1.
func (c *Cubes) At(x, y, z int) *BlockID { return &c[cubeIndex(x, y, z)] }

// CubesAt gives the small cubes of the block at (x, y, z), to change and
// put back with PutCubes. All are Air for a block that has none.
func (w *World) CubesAt(x, y, z int) *Cubes {
	c := new(Cubes)
	b := w.At(x, y, z)
	if !b.Opaque() {
		return c
	}
	p := w.PartAt(x, y, z)
	for i := range c {
		switch {
		case p == nil:
			c[i] = b
		case p.bits[i/8]&(1<<(i%8)) == 0:
		case p.mix == "":
			c[i] = b
		default:
			c[i] = p.mix.kind(p.mix.index(i))
		}
	}
	return c
}

// partOf makes the main type and the Part of cubes: a nil Part for a whole
// block of one type, and Air for no cubes. ok is false when a cube is of a
// type that cannot be a small cube, or there are more than MaxKinds.
func partOf(c *Cubes) (main BlockID, p *Part, ok bool) {
	var kinds [MaxKinds]BlockID // in the order they are found
	var count [MaxKinds]int
	var at [AllPieces]uint8 // each cube's place in kinds
	var there [partBytes]byte
	n, last := 0, 0 // last is where the cube before was found
	for i, b := range c {
		if b == Air {
			continue
		}
		if n == 0 || kinds[last] != b {
			last = slices.Index(kinds[:n], b)
			if last < 0 {
				if n == MaxKinds || !b.Known() || !b.Opaque() {
					return Air, nil, false
				}
				kinds[n], last = b, n
				n++
			}
		}
		count[last]++
		at[i] = uint8(last)
		there[i/8] |= 1 << (i % 8)
	}
	if n == 0 {
		return Air, nil, true
	}
	best := 0
	for k := 1; k < n; k++ {
		if count[k] > count[best] || count[k] == count[best] && kinds[k] < kinds[best] {
			best = k
		}
	}
	main = kinds[best]
	if n == 1 {
		if p = newPart(&there, ""); p.Full() {
			return main, nil, true
		}
		return main, p, true
	}
	sorted := kinds
	sorted[0], sorted[best] = sorted[best], sorted[0]
	slices.Sort(sorted[1:n])
	var to [MaxKinds]uint8 // where each of kinds went
	for k, b := range kinds[:n] {
		to[k] = uint8(slices.Index(sorted[:n], b))
	}
	for i, b := range c {
		if b != Air {
			at[i] = to[at[i]]
		}
	}
	return main, newPart(&there, newMix(sorted[:n], &at)), true
}

// PutCubes makes the block at (x, y, z) hold exactly the given small
// cubes: air for none, a whole block for all of one type. The fittings of
// the block stay unless it now hides them (it is full). It reports false,
// and changes nothing, outside the world, for more than MaxKinds types,
// and for a type that cannot be a small cube (water, a torch).
func (w *World) PutCubes(x, y, z int, c *Cubes) bool {
	if !InWorld(x, y, z) {
		return false
	}
	main, p, ok := partOf(c)
	if !ok {
		return false
	}
	w.putPart(x, y, z, main, p)
	return true
}

// putPart stores a block and its Part (nil for a whole one), and keeps its
// fittings unless they are now inside it.
func (w *World) putPart(x, y, z int, b BlockID, p *Part) {
	w.store(x, y, z, b)
	if p != nil {
		w.setPart(x, y, z, p)
	}
	if b != Air && (p == nil || p.Full()) {
		w.dropFittings(x, y, z)
	}
}

// PaintCube makes the small cube at (sx, sy, sz) of the block at (x, y, z)
// one of type b, where a cube is. It reports whether anything changed: a
// place with no cube, and a cube of b already, do not.
func (w *World) PaintCube(x, y, z, sx, sy, sz int, b BlockID) bool {
	if was := w.CubeAt(x, y, z, sx, sy, sz); was == Air || was == b || b == Air {
		return false
	}
	c := w.CubesAt(x, y, z)
	*c.At(sx, sy, sz) = b
	return w.PutCubes(x, y, z, c)
}

// NoMirror is CopyCell's axis for a block that is not mirrored.
const NoMirror = -1

// CopyCell makes the block at to in w what the block at from in src is: its
// type, its small cubes with their types, and its fittings. It is mirrored
// on axis 0 (x) or 2 (z) first, or not at all (NoMirror), and then turned a
// number of quarter turns clockwise seen from above. It is how a blueprint
// is stamped and a box mirrored. A fitting that would be one too many where
// it goes (MaxFittingsCell) is left out. It reports false, and changes nothing,
// when to is outside the world.
func (w *World) CopyCell(to [3]int, src *World, from [3]int, turn, mirror int) bool {
	if !InWorld(to[0], to[1], to[2]) {
		return false
	}
	b, p := src.At(from[0], from[1], from[2]), src.PartAt(from[0], from[1], from[2])
	list := slices.Clone(src.Fittings(from[0], from[1], from[2]))
	if p != nil && (turn&3 != 0 || mirror != NoMirror) {
		was, c := src.CubesAt(from[0], from[1], from[2]), new(Cubes)
		for y := range Parts {
			for z := range Parts {
				for x := range Parts {
					s := [3]int{x, y, z}
					if mirror != NoMirror {
						s[mirror] = Parts - 1 - s[mirror]
					}
					for range turn & 3 {
						s[0], s[2] = Parts-1-s[2], s[0]
					}
					*c.At(s[0], s[1], s[2]) = *was.At(x, y, z)
				}
			}
		}
		b, p, _ = partOf(c)
	}
	for i, f := range list {
		if mirror != NoMirror {
			f = f.Mirrored(mirror)
		}
		list[i] = f.Turned(turn)
	}
	w.putPart(to[0], to[1], to[2], b, p)
	w.setFittings(to[0], to[1], to[2], nil)
	for _, f := range list {
		w.AddFitting(to[0], to[1], to[2], f)
	}
	return true
}
