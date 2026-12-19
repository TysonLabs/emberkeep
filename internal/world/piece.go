package world

// Building with small cubes (the Tiny brush): a player can add one small
// cube, a "piece", to the world or take one away. A block built up from
// pieces is stored the same way as a block that has lost pieces: a block
// type and the grid of the pieces that are there (part.go). One block holds
// pieces of one block type only.

// AllPieces is how many pieces make a whole block.
const AllPieces = Parts * Parts * Parts

// inBlock reports whether (sx, sy, sz) is a piece's place in a block.
func inBlock(sx, sy, sz int) bool {
	return sx >= 0 && sx < Parts && sy >= 0 && sy < Parts && sz >= 0 && sz < Parts
}

// HasPiece reports whether the piece at (sx, sy, sz) of the block at
// (x, y, z) is there. Every piece of a whole block that can hold pieces is
// there; air, water and places outside the world hold none.
func (w *World) HasPiece(x, y, z, sx, sy, sz int) bool {
	if !inBlock(sx, sy, sz) || !InWorld(x, y, z) || !w.At(x, y, z).Opaque() {
		return false
	}
	p := w.PartAt(x, y, z)
	return p == nil || p.Has(sx, sy, sz)
}

// AddPiece puts one piece of block type b at (sx, sy, sz) of the block at
// (x, y, z). Into air it starts a block of b that holds only that piece.
// Into a block of b that is missing pieces it adds the piece, and a block
// that then has every piece is a whole block again. It changes nothing, and
// reports false, when b cannot hold pieces (air, water), when the place is
// outside the world or not a piece's place, when the piece is there
// already, and when the block is of another type: water included.
func (w *World) AddPiece(x, y, z, sx, sy, sz int, b BlockID) bool {
	if !inBlock(sx, sy, sz) || !InWorld(x, y, z) || !b.Known() || !b.Opaque() {
		return false
	}
	key := [3]int32{int32(x), int32(y), int32(z)}
	i, bit := partIndex(sx, sy, sz)
	switch w.At(x, y, z) {
	case Air:
		p := &Part{left: 1}
		p.bits[i] = bit
		w.Set(x, y, z, b) // also forgets any grid
		if w.parts == nil {
			w.parts = make(map[[3]int32]*Part)
		}
		w.parts[key] = p
		w.parted[chunkIndex(x, y, z)]++
		return true
	case b:
		p := w.PartAt(x, y, z)
		if p == nil || p.bits[i]&bit != 0 {
			return false // whole, or the piece is there
		}
		p.bits[i] |= bit
		if p.left++; p.left == AllPieces {
			w.forget(x, y, z) // whole again: no grid is kept
		}
		return true
	default:
		return false
	}
}

// TakePiece takes the piece at (sx, sy, sz) out of the block at (x, y, z).
// A block left with no pieces becomes air. It reports false when the piece
// is not there.
func (w *World) TakePiece(x, y, z, sx, sy, sz int) bool {
	if !w.HasPiece(x, y, z, sx, sy, sz) {
		return false
	}
	return w.Carve(x, y, z, func(px, py, pz int) bool { return px == sx && py == sy && pz == sz }) == 1
}

// Firm reports whether the block at (x, y, z) stops a body. A block that is
// solid stops it while it holds at least half of its pieces: a whole block,
// and ground a blow has carved (at most two layers of eight, see
// internal/carve). A few pieces built in the air, or a block chipped down
// to less than half, are passed through. Places outside the world are
// air here; physics walls them in itself.
func (w *World) Firm(x, y, z int) bool {
	if !w.At(x, y, z).Solid() {
		return false
	}
	p := w.PartAt(x, y, z)
	return p == nil || 2*p.Left() >= AllPieces
}

// PutPieces makes the block at (x, y, z) a block of type b holding the
// pieces for which has reports true: a whole block when it holds them all,
// and air when it holds none. A type that cannot hold pieces (water) is put
// whole when has is true for any piece. It reports false, and changes
// nothing, outside the world or for a type that is not known.
func (w *World) PutPieces(x, y, z int, b BlockID, has func(sx, sy, sz int) bool) bool {
	if !InWorld(x, y, z) || !b.Known() {
		return false
	}
	p := new(Part)
	for sy := 0; sy < Parts; sy++ {
		for sz := 0; sz < Parts; sz++ {
			for sx := 0; sx < Parts; sx++ {
				if has(sx, sy, sz) {
					i, bit := partIndex(sx, sy, sz)
					p.bits[i] |= bit
					p.left++
				}
			}
		}
	}
	switch {
	case p.left == 0:
		w.Set(x, y, z, Air)
	case p.left == AllPieces || !b.Opaque():
		w.Set(x, y, z, b)
	default:
		w.Set(x, y, z, b) // also forgets any grid
		if w.parts == nil {
			w.parts = make(map[[3]int32]*Part)
		}
		w.parts[[3]int32{int32(x), int32(y), int32(z)}] = p
		w.parted[chunkIndex(x, y, z)]++
	}
	return true
}
