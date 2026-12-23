package detail

import "sync"

// OWNER: MESHER. This file is the mesher of the small cubes: it turns the
// Grids of a dressed cell into the fewest quads that look the same as one
// quad a cube face would.
//
// How it works, one flat slice of the cell at a time (a plane between two
// layers of cubes, for each of the six ways a face can look):
//
//  1. Every cube face of the slice that can be seen is written into a
//     mask, as its material. Hidden faces never get there.
//  2. Light is on a grid: the Light is asked once for each point it is
//     needed at, of a lattice a quarter block apart, the same at every
//     level: at the corners of the blocks, and where a lamp shines also
//     at the middles of their faces. A cube's corner takes the light of
//     its block's corners, in a straight line between them (vertex). The
//     slices inside a layer of blocks take the light of the layer's own
//     face, the one they look out of: a recess is not darker, and its
//     light is not asked for again. A corner in a nook of the cubes gets
//     less of the sky's light: the soft dark crease.
//  3. Faces of one material are joined into rectangles, as large as they
//     go, also across a shaded edge: wherever the light the joined
//     rectangle will show, run in a straight line between its four
//     corners, is the grid's light at every cube corner it covers, to
//     within shadeSlack.

// joinShell says whether the cube faces of a shell are joined into
// larger rectangles. Tests turn it off to compare: the shell is then one
// quad for every cube face, with the same light at its corners.
var joinShell = true

// lattice is how many points of the light grid there are along a block:
// a quarter block apart, the finest docs/detail.md allows, and the same
// at every level. Every fourth one is a corner of the block grid.
const lattice = 4

// shadeSlack is how far the light a joined rectangle shows may be from
// the grid's light at a cube corner inside it, in quarters of one step
// of the 255 a Code holds. It is one step, which cannot be seen. Half of
// it is used up by writing the rectangle's own corners as whole steps.
// The other half lets a join run on over the land's slow patches of
// light and dark (mesh.Lighter), which change by a step every block or
// two and would otherwise end every join there: with half a step the
// sample wall of the tests is 5.8 quads a side at Fine in the game's
// daylight (2.0 at Coarse), with one step 4.5 (1.7), and with two steps
// 4.3 (1.7).
const shadeSlack = 4

// The sky's share of the light at a cube corner in a nook is
// (nookWhole - nooks) / nookWhole of what the grid gives: 5/6, 4/6 and
// 3/6 for one, two and three cubes in the way. It is the measure of the
// lit look's corners of whole blocks (mesh's cornerDark).
const nookWhole = 6

// What a block of the cell or its rim is to the mesher.
const (
	blockOpen  uint8 = iota // hides nothing, shows nothing
	blockOwn                // dressed, of the cell: its cubes give the faces
	blockRim                // dressed, of the next cell: whole to us
	blockWhole              // without detail, opaque and whole
	blockHoled              // without detail, opaque, with pieces lost
)

const (
	// shellSize is the most cubes across a cell, and shellVerts the
	// corners of those cubes.
	shellSize  = CellSize * Cubes
	shellVerts = shellSize + 1
	// shellPoints is the lattice's points across a cell, with two more
	// at either end: the lamps' light of a block's corner is taken at
	// the middles of the four block faces round it.
	shellPoints  = CellSize*lattice + 5
	shellCorners = CellSize + 1
	blockCount   = dressedSide * dressedSide * dressedSide
)

// sheller is what meshShell works with for one cell. It is large, and
// kept between cells (shellers); nothing in it outlives a call but the
// memory.
type sheller struct {
	d      *Dressed
	light  Light
	origin [3]int

	// n is the cubes along a block at this level (8, or 4 at Coarse),
	// shift its logarithm, size the cubes across the cell and unit a
	// cube's side in voxels.
	n, size, unit int
	shift         uint

	kind [blockCount]uint8
	// cubes is the cubes of each dressed block, n by n by n, in the
	// order of a Grid.
	cubes [blockCount][]Material
	// full has, for each axis, a bit for each layer of a block of the
	// cell that has no Empty cube.
	full   [blockCount][3]uint8
	coarse []Material

	// The slice being worked on: the side its faces look along, its
	// place along that side's axis in cubes, and the layer of cubes in
	// front of it. lightPlane is where its light is asked for: the face
	// of its layer of blocks that it looks out of.
	side                     int
	plane, front, lightPlane int
	axis, ua, va             int
	// flipU and flipV say the side's Right and Up run against the
	// world's axes.
	flipU, flipV bool
	// mask is the slice's faces, [v*size+u]: the material, or Empty.
	// lo and hi bound what is written.
	mask   [shellSize * shellSize]Material
	lo, hi [2]int
	// sheet is a second mask of the slice: the sheets across a recess
	// that runs on over the cell's border (backing), which are kept
	// apart from the shell (CellMesh.Sheets). sheeted says it has any.
	sheet   [shellSize * shellSize]Material
	sheeted bool

	// vert is the light of the cube corners of the slice, packed, and
	// ahead the cubes that stand in front of the slice, a bit a cube
	// for each block ([v+1][u+1], the rim too); each is good where its
	// stamp is gen. point is the lattice's light and corners the light
	// at the corners of the blocks, good where their stamp is
	// lightGen: they are kept from slice to slice of one lightPlane.
	gen, lightGen uint32
	vert          [shellVerts * shellVerts]uint32
	vertGen       [shellVerts * shellVerts]uint32
	ahead         [dressedSide * dressedSide]uint64
	aheadGen      [dressedSide * dressedSide]uint32
	point         [shellPoints * shellPoints]uint32
	pointGen      [shellPoints * shellPoints]uint32
	corners       [shellCorners * shellCorners]uint32
	cornerGen     [shellCorners * shellCorners]uint32
	glows         [MaxMaterials]uint8
	own           []int32
	out           []Quad
	sheets        [len(Sides)][]Quad
	cubeStep      [3]int
	blockStep     [3]int
}

var shellers = sync.Pool{New: func() any { return new(sheller) }}

// meshShell gives the faces of the small cubes of a dressed cell, in
// voxels from the cell's lowest corner.
//
// What it promises:
//
//   - Inside the cell, a face of a cube shows if the cube next to it on
//     that side is Empty. The cube next to it may be in the next block:
//     a dressed one, or one without detail, which counts as full when it
//     is opaque and whole and as empty otherwise.
//   - Backing: where a dressed block has an Empty cube against a block
//     without detail that is opaque (whole or holed), the face of that
//     block shows through the gap. It is drawn here, in the block's base
//     material (Dressed.Backing), because the chunk mesher hides it.
//   - Every cell is closed by itself. A dressed block of the rim (the
//     next cell) counts as a WHOLE block, whatever its cubes are: the
//     cell's cubes draw no face against it, and through an Empty cube of
//     the cell its face is drawn as backing, in the material of the rim
//     block's cube there, or its base material where that cube is Empty
//     too. So the face on a cell's border is drawn by the cell that has
//     the gap, exactly once, and no cell needs the next one to be drawn
//     in detail, or at the same level, to have no hole.
//   - Only the cell's own blocks give faces; the rim is only looked at.
//   - At Coarse, cubes are taken two by two by two (Grid.coarse): the
//     12 cm level is made from the 6 cm grid, with nothing for a recipe
//     to do.
//   - Light is on a grid (lattice), the same for every level, and asked
//     for once a point, at the corners of the blocks (vertex, cornerLamp).
//     A quad's four corners have the grid's light, and
//     faces are joined only where the joined quad shows the grid's light
//     at every cube corner in it, to within shadeSlack. A quad of a
//     material that glows is SelfLit, and no light is asked for it.
//   - A cube corner in a nook of the cubes has less of the sky's light
//     (nook). The cubes of a dressed block of the rim count here as they
//     are, so the crease runs on over a cell's border.
//   - It asks d.Stopped() once for each layer of blocks, for each of the
//     six sides, and returns nil at once when that is true.
//   - The quads come in the same order every time: by side, then by
//     slice, then by row.
func meshShell(d *Dressed, light Light, level Level) []Quad {
	shell, sheets := meshShellParts(d, light, level)
	for i := range sheets {
		shell = append(shell, sheets[i]...)
	}
	return shell
}

// meshShellParts is meshShell with the sheets kept apart, by the side of
// the cell they are on (an index into Sides: the way to the next cell).
//
// A sheet is the face of a dressed block of the NEXT cell, seen through
// an Empty cube of this cell where the next cell's cube is Empty too: a
// recess that runs on over the border (a panel set back, a joint). It is
// needed only while the next cell is not drawn in detail at the same
// fineness, to close the cell by itself; when it is, the recess runs on
// and the sheet would stand across it, one small cube deep, as a mark
// every 16 blocks. So the client draws a side's sheets only then
// (docs/detail.md, "The sheets at a cell's border").
func meshShellParts(d *Dressed, light Light, level Level) (shell []Quad, sheets [len(Sides)][]Quad) {
	sh := shellers.Get().(*sheller)
	defer func() {
		sh.d, sh.light = nil, nil
		for i := range sh.cubes {
			sh.cubes[i] = nil
		}
		shellers.Put(sh)
	}()
	sh.start(d, light, level)
	for side := range Sides {
		if !sh.meshSide(side) {
			return nil, sheets
		}
	}
	if len(sh.out) > 0 {
		shell = make([]Quad, len(sh.out))
		copy(shell, sh.out)
	}
	for i := range sh.sheets {
		if len(sh.sheets[i]) > 0 {
			sheets[i] = append([]Quad(nil), sh.sheets[i]...)
		}
	}
	return shell, sheets
}

// start reads the cell: what each block of it and of its rim is, and its
// cubes at the level.
func (sh *sheller) start(d *Dressed, light Light, level Level) {
	sh.d, sh.light, sh.origin = d, light, d.Cell.Origin()
	sh.n, sh.shift = Cubes, 3
	if level == Coarse {
		sh.n, sh.shift = Cubes/2, 2
	}
	sh.size, sh.unit = CellSize*sh.n, Voxels/sh.n
	sh.cubeStep = [3]int{1, sh.n * sh.n, sh.n}
	sh.blockStep = [3]int{1, dressedSide * dressedSide, dressedSide}
	sh.out, sh.coarse = sh.out[:0], sh.coarse[:0]
	for i := range sh.sheets {
		sh.sheets[i] = sh.sheets[i][:0]
	}
	sh.lightPlane = -1
	n := sh.n
	if level == Coarse {
		dressed := 0
		for _, b := range d.blocks {
			if b != nil {
				dressed++
			}
		}
		if need := dressed * n * n * n; cap(sh.coarse) < need {
			sh.coarse = make([]Material, 0, need)
		}
	}
	for y := -1; y <= CellSize; y++ {
		for z := -1; z <= CellSize; z++ {
			for x := -1; x <= CellSize; x++ {
				i := dressedIndex(x, y, z)
				b := d.blocks[i]
				if b == nil {
					sh.cubes[i] = nil
					switch {
					case d.base[i] == Empty:
						sh.kind[i] = blockOpen
					case d.holed[i]:
						sh.kind[i] = blockHoled
					default:
						sh.kind[i] = blockWhole
					}
					continue
				}
				if level == Coarse {
					c := b.Grid.coarse()
					at := len(sh.coarse)
					for cy := 0; cy < Cubes; cy += 2 {
						for cz := 0; cz < Cubes; cz += 2 {
							for cx := 0; cx < Cubes; cx += 2 {
								sh.coarse = append(sh.coarse, c.m[gridIndex(cx, cy, cz)])
							}
						}
					}
					sh.cubes[i] = sh.coarse[at:len(sh.coarse):len(sh.coarse)]
				} else {
					sh.cubes[i] = b.Grid.m[:]
				}
				if !inCell(x, y, z) {
					sh.kind[i] = blockRim
					continue
				}
				sh.kind[i] = blockOwn
				all := uint8(1)<<n - 1
				full := [3]uint8{all, all, all}
				k := 0
				for cy := 0; cy < n; cy++ {
					for cz := 0; cz < n; cz++ {
						for cx := 0; cx < n; cx++ {
							if sh.cubes[i][k] == Empty {
								full[0] &^= 1 << cx
								full[1] &^= 1 << cy
								full[2] &^= 1 << cz
							}
							k++
						}
					}
				}
				sh.full[i] = full
			}
		}
	}
}

// meshSide adds the faces that look along one side. It gives false if
// the build was called off.
func (sh *sheller) meshSide(side int) bool {
	s := &Sides[side]
	sh.side, sh.axis, sh.ua, sh.va = side, s.Axis, s.RightAxis, s.UpAxis
	sh.flipU, sh.flipV = s.Right[s.RightAxis] < 0, s.Up[s.UpAxis] < 0
	n, a := sh.n, sh.axis
	pos := s.Normal[a] > 0
	bs, bu, bv := sh.blockStep[a], sh.blockStep[sh.ua], sh.blockStep[sh.va]
	cs := sh.cubeStep[a]
	zero := dressedIndex(0, 0, 0)
	for layer := 0; layer <= CellSize; layer++ {
		if sh.d.Stopped() {
			return false
		}
		// The slice between this layer of blocks and the one before it:
		// behind it the cubes whose faces show, in front of it what they
		// look into.
		behind, ahead := layer-1, layer
		behindCube, aheadCube := (n-1)*cs, 0
		if !pos {
			behind, ahead = ahead, behind
			behindCube, aheadCube = aheadCube, behindCube
		}
		sh.open(layer*n, pos)
		sh.own = sh.own[:0]
		for v := 0; v < CellSize; v++ {
			for u := 0; u < CellSize; u++ {
				at := zero + u*bu + v*bv
				ib, ia := at+behind*bs, at+ahead*bs
				kb, ka := sh.kind[ib], sh.kind[ia]
				if layer < CellSize && sh.kind[at+layer*bs] == blockOwn {
					sh.own = append(sh.own, int32(u), int32(v))
				}
				switch {
				case kb == blockOwn && ka == blockOwn:
					sh.faces(u, v, sh.cubes[ib], behindCube, sh.cubes[ia], aheadCube)
				case kb == blockOwn && (ka == blockOpen || ka == blockHoled):
					sh.faces(u, v, sh.cubes[ib], behindCube, nil, 0)
				case ka == blockOwn && kb != blockOwn && kb != blockOpen:
					// The face of the block behind, seen through the
					// gaps of the cell's block: it looks at us.
					var its []Material
					if kb == blockRim {
						its = sh.cubes[ib]
					}
					sh.backing(u, v, sh.cubes[ia], aheadCube, its, behindCube, sh.d.base[ib])
				}
			}
		}
		sh.join()
		if layer == CellSize {
			break
		}
		// The slices inside this layer of blocks.
		for k := 0; k < n-1; k++ {
			behindCube, aheadCube := k, k+1
			if !pos {
				behindCube, aheadCube = aheadCube, behindCube
			}
			sh.open(layer*n+k+1, pos)
			for o := 0; o < len(sh.own); o += 2 {
				u, v := int(sh.own[o]), int(sh.own[o+1])
				i := zero + u*bu + v*bv + layer*bs
				if sh.full[i][a]&(1<<aheadCube) != 0 {
					continue // nothing of this block shows through a full layer
				}
				sh.faces(u, v, sh.cubes[i], behindCube*cs, sh.cubes[i], aheadCube*cs)
			}
			sh.join()
		}
	}
	return true
}

// open begins the slice at plane, in cubes along the side's axis.
func (sh *sheller) open(plane int, pos bool) {
	// Its light is that of the face of the layer of blocks it looks out
	// of: the next whole block along the side.
	n := sh.n
	sh.plane, sh.front = plane, plane
	at := (plane + n - 1) / n * n
	if !pos {
		sh.front = plane - 1
		at = plane / n * n
	}
	if at = at<<3 | sh.side; at != sh.lightPlane {
		sh.lightPlane = at
		sh.lightGen++
		if sh.lightGen == 0 { // the stamps have gone round: none is good
			sh.pointGen, sh.cornerGen = [shellPoints * shellPoints]uint32{}, [shellCorners * shellCorners]uint32{}
			sh.lightGen = 1
		}
	}
	sh.lo, sh.hi = [2]int{sh.size, sh.size}, [2]int{0, 0}
}

// touch widens the slice's bounds to the block (u, v).
func (sh *sheller) touch(u, v int) {
	n := sh.n
	sh.lo[0], sh.lo[1] = min(sh.lo[0], u*n), min(sh.lo[1], v*n)
	sh.hi[0], sh.hi[1] = max(sh.hi[0], u*n+n), max(sh.hi[1], v*n+n)
}

// faces writes the faces of one layer of a block's cubes, the one at
// from in cubes, that show: those against an Empty cube of the layer at
// to in ahead, or all of them where ahead is nil (nothing is there).
// (u, v) is the block's place in the slice.
func (sh *sheller) faces(u, v int, cubes []Material, from int, ahead []Material, to int) {
	n, su, sv := sh.n, sh.cubeStep[sh.ua], sh.cubeStep[sh.va]
	any := false
	for cv := 0; cv < n; cv++ {
		row := (v*n+cv)*sh.size + u*n
		c := cv * sv
		for cu := 0; cu < n; cu++ {
			if m := cubes[from+c]; m != Empty && (ahead == nil || ahead[to+c] == Empty) {
				sh.mask[row+cu] = m
				any = true
			}
			c += su
		}
	}
	if any {
		sh.touch(u, v)
	}
}

// backing writes the face of the block behind a block of the cell where
// the cell's block has a gap against it: the layer at to of gaps. The
// face has the material of the other block's own cube (its, at from, if
// it is a dressed block of the rim), or base.
func (sh *sheller) backing(u, v int, gaps []Material, to int, its []Material, from int, base Material) {
	n, su, sv := sh.n, sh.cubeStep[sh.ua], sh.cubeStep[sh.va]
	any := false
	for cv := 0; cv < n; cv++ {
		row := (v*n+cv)*sh.size + u*n
		c := cv * sv
		for cu := 0; cu < n; cu++ {
			if gaps[to+c] == Empty {
				any = true
				if its != nil && its[from+c] == Empty {
					// The recess runs on into the next cell: a sheet.
					sh.sheet[row+cu] = base
					sh.sheeted = true
					c += su
					continue
				}
				m := base
				if its != nil {
					m = its[from+c]
				}
				sh.mask[row+cu] = m
			}
			c += su
		}
	}
	if any {
		sh.touch(u, v)
	}
}

// join turns the slice's mask into quads and clears it: each face on its
// own, or joined with the faces of its material beside and over it as
// far as the light allows.
func (sh *sheller) join() {
	if sh.hi[0] <= sh.lo[0] {
		return
	}
	sh.gen++
	if sh.gen == 0 { // the stamps have gone round: none is good
		sh.vertGen, sh.aheadGen = [shellVerts * shellVerts]uint32{}, [dressedSide * dressedSide]uint32{}
		sh.gen = 1
	}
	sh.joinMask(sh.mask[:], &sh.out)
	if sh.sheeted {
		// The sheets of a slice look back into the cell from the block
		// behind it: the next cell is the other way.
		sh.joinMask(sh.sheet[:], &sh.sheets[Opposite(sh.side)])
		sh.sheeted = false
	}
}

// joinMask is join for one mask of the slice, adding its quads to out.
func (sh *sheller) joinMask(mask []Material, out *[]Quad) {
	size := sh.size
	for v := sh.lo[1]; v < sh.hi[1]; v++ {
		row := mask[v*size : v*size+size]
		for u := sh.lo[0]; u < sh.hi[0]; u++ {
			m := row[u]
			if m == Empty {
				continue
			}
			glows := sh.glow(m)
			wide, high := 1, 1
			if joinShell {
				for u+wide < sh.hi[0] && row[u+wide] == m {
					wide++
				}
				if !glows && wide > 1 {
					wide = most(wide, func(w int) bool { return sh.fits(u, v, w, 1) })
				}
			grow:
				for v+high < sh.hi[1] {
					next := mask[(v+high)*size+u:]
					for k := 0; k < wide; k++ {
						if next[k] != m {
							break grow
						}
					}
					high++
				}
				if !glows && high > 1 {
					high = most(high, func(h int) bool { return sh.fits(u, v, wide, h) })
				}
			}
			for dv := 0; dv < high; dv++ {
				clear(mask[(v+dv)*size+u : (v+dv)*size+u+wide])
			}
			*out = append(*out, sh.quad(u, v, wide, high, m, glows))
		}
	}
}

// most gives a number from 1 to limit that fits, the largest it finds:
// fits(1) is taken as true. Where fits is true up to some number and
// false past it, that is the number.
func most(limit int, fits func(int) bool) int {
	if fits(limit) {
		return limit
	}
	lo, hi := 1, 2
	for hi < limit && fits(hi) {
		lo, hi = hi, hi*2
	}
	hi = min(hi, limit)
	for hi-lo > 1 {
		if mid := (lo + hi) / 2; fits(mid) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo
}

// glow reports whether a material glows.
func (sh *sheller) glow(m Material) bool {
	if int(m) >= len(sh.glows) {
		return m.Def().Glow
	}
	if sh.glows[m] == 0 {
		sh.glows[m] = 1
		if m.Def().Glow {
			sh.glows[m] = 2
		}
	}
	return sh.glows[m] == 2
}

// turned gives the cube corners of the slice at the four corners of a
// rectangle of faces, in the order of Quad.Light: (0,0) (1,0) (1,1)
// (0,1) of the side's (right, up). (ub, vb) is its corner (0,0), and su
// and sv are the steps along right and up, in the slice's own u and v.
func (sh *sheller) turned(u, v, wide, high int) (ub, vb, su, sv int) {
	ub, vb, su, sv = u, v, 1, 1
	if sh.flipU {
		ub, su = u+wide, -1
	}
	if sh.flipV {
		vb, sv = v+high, -1
	}
	return ub, vb, su, sv
}

// quad gives the quad of a rectangle of faces of the slice.
func (sh *sheller) quad(u, v, wide, high int, m Material, glows bool) Quad {
	q := Quad{Side: uint8(sh.side), W: uint16(wide * sh.unit), H: uint16(high * sh.unit), Mat: m}
	q.At[sh.axis], q.At[sh.ua], q.At[sh.va] = int16(sh.plane*sh.unit), int16(u*sh.unit), int16(v*sh.unit)
	if glows {
		q.Light = [4]Code{SelfLit, SelfLit, SelfLit, SelfLit}
		return q
	}
	ub, vb, su, sv := sh.turned(u, v, wide, high)
	for i, c := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		q.Light[i] = whole(sh.vertex(ub+su*wide*c[0], vb+sv*high*c[1]))
	}
	return q
}

// The light of a cube corner is packed as three numbers of ten bits: the
// sky's share, the sun's and the lamps', each in quarters of a Code's
// step.
const (
	lightBits = 10
	lightMask = 1<<lightBits - 1
)

// whole gives a packed light as the Code a quad carries: whole steps.
func whole(p uint32) Code {
	return Code{uint8((p>>(2*lightBits)&lightMask + 2) / 4), uint8((p>>lightBits&lightMask + 2) / 4), uint8((p&lightMask + 2) / 4)}
}

// fits reports whether the faces of the rectangle at (u, v), wide by
// high, may be one quad: whether the light the quad shows at every cube
// corner in it is the grid's light there, to within shadeSlack. The quad
// is drawn as two triangles, corners 0 1 2 and 0 2 3, each with its
// corners' light in a straight line between them.
func (sh *sheller) fits(u, v, wide, high int) bool {
	ub, vb, su, sv := sh.turned(u, v, wide, high)
	c := [4]uint32{sh.vertex(ub, vb), sh.vertex(ub+su*wide, vb), sh.vertex(ub+su*wide, vb+sv*high), sh.vertex(ub, vb+sv*high)}
	flat := c[0] == c[1] && c[0] == c[2] && c[0] == c[3]
	var k [3][4]int // the corners' light as it is written, in quarters
	for ch := 0; ch < 3; ch++ {
		for i := range c {
			k[ch][i] = int(c[i]>>(uint(2-ch)*lightBits)&lightMask+2) / 4 * 4
		}
	}
	area := wide * high
	for t := 0; t <= high; t++ {
		for r := 0; r <= wide; r++ {
			f := sh.vertex(ub+su*r, vb+sv*t)
			if flat && f == c[0] {
				continue
			}
			for ch := 0; ch < 3; ch++ {
				// The quad's light here, times area.
				var shown int
				if r*high >= t*wide {
					shown = k[ch][0]*area + (k[ch][1]-k[ch][0])*r*high + (k[ch][2]-k[ch][1])*t*wide
				} else {
					shown = k[ch][0]*area + (k[ch][2]-k[ch][3])*r*high + (k[ch][3]-k[ch][0])*t*wide
				}
				off := shown - int(f>>(uint(2-ch)*lightBits)&lightMask)*area
				if off > shadeSlack*area || off < -shadeSlack*area {
					return false
				}
			}
		}
	}
	return true
}

// vertex gives the light of the cube corner (u, v) of the slice, packed:
// the grid's light there, with less of the sky's in a nook.
//
// The light runs in a straight line between the corners of the blocks,
// over the face of each block. Those are the points where the Lighter
// knows the sky's light and the darkness under rock, and where the lit
// look lights the faces of whole blocks: so a flush face of detail has,
// in daylight, exactly the light of the whole block that is drawn in its
// place when the cell falls back to plain, and nothing jumps. The sun is
// looked for from the same corners (a shadow's edge is a slope a block
// wide, as on whole blocks; the Lighter's walk to the sun goes in steps
// of 0.7 blocks, and is no finer). The lamps' light of a corner comes
// from the middles of the block faces round it (cornerLamp).
func (sh *sheller) vertex(u, v int) uint32 {
	i := v*shellVerts + u
	if sh.vertGen[i] == sh.gen {
		return sh.vert[i]
	}
	// The corners of the block the cube corner is on, and how far it is
	// from the first of them, in cubes.
	n := sh.n
	bu, bv, fu, fv := u>>sh.shift, v>>sh.shift, uint32(u&(n-1)), uint32(v&(n-1))
	bu1, bv1 := bu, bv
	if fu > 0 {
		bu1++
	}
	if fv > 0 {
		bv1++
	}
	a := sh.corner(bu, bv)
	p := a
	if fu|fv != 0 {
		b, c, d := sh.corner(bu1, bv), sh.corner(bu, bv1), sh.corner(bu1, bv1)
		if a != b || a != c || a != d {
			whole := uint32(n)
			p = 0
			for at := uint(0); at < 3*lightBits; at += lightBits {
				a, b, c, d := a>>at&lightMask, b>>at&lightMask, c>>at&lightMask, d>>at&lightMask
				p |= ((a*(whole-fu)+b*fu)*(whole-fv) + (c*(whole-fu)+d*fu)*fv + whole*whole/2) >> (2 * sh.shift) << at
			}
		}
	}
	if nooks := sh.nook(u, v); nooks > 0 {
		sky := p >> (2 * lightBits)
		p = p&(1<<(2*lightBits)-1) | (sky*uint32(nookWhole-nooks)+nookWhole/2)/nookWhole<<(2*lightBits)
	}
	sh.vert[i], sh.vertGen[i] = p, sh.gen
	return p
}

// corner gives the grid's light at the corner (bu, bv) of the blocks of
// the slice, packed as vertex's: what the Light gives there, with the
// lamps' light of cornerLamp.
func (sh *sheller) corner(bu, bv int) uint32 {
	i := bv*shellCorners + bu
	if sh.cornerGen[i] == sh.lightGen {
		return sh.corners[i]
	}
	l := sh.lit(bu*lattice, bv*lattice)
	p := l>>16&255*4<<(2*lightBits) | l>>8&255*4<<lightBits
	if l&255 > 0 {
		p |= sh.cornerLamp(bu, bv)
	}
	sh.corners[i], sh.cornerGen[i] = p, sh.lightGen
	return p
}

// cornerLamp gives the lamps' light at the corner (bu, bv) of the blocks
// of the slice, in quarters of a step: the mean of the light at the
// middles of the four block faces that meet there, of those that have
// any. It is what the lit look gives the corner of a whole block's face,
// so a lamp's pool slopes as it does on whole blocks. (The Lighter has
// one brightness of lamp light for a block's cell: asked a quarter block
// apart it would be a stair.) A cell that light does not reach or cannot
// be in (the next block of a wall, the ground a wall stands on) has
// none, and does not make the corner darker.
//
// Where the Lighter gives no lamp light at the corner itself, the corner
// has none and the middles are not asked for: so far from any lamp,
// which is most of the world, light is asked for once a block's corner.
// (At the corner the Lighter looks into one of the four cells and, if
// light cannot be there, into the two beside it.)
func (sh *sheller) cornerLamp(bu, bv int) uint32 {
	var sum, count uint32
	for k := 0; k < 4; k++ {
		if l := sh.lit((bu-k&1)*lattice+lattice/2, (bv-k>>1)*lattice+lattice/2) & 255; l > 0 {
			sum += l
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return (4*sum + count/2) / count
}

// lit gives the light of the lattice point (u, v) of the slice's
// lightPlane, a quarter block apart, each from -2 to 2 past the cell's
// far side: the sky's share in bits 16 to 23, the sun's in 8 to 15 and
// the lamps' in 0 to 7.
func (sh *sheller) lit(u, v int) uint32 {
	i := (v+2)*shellPoints + u + 2
	if sh.pointGen[i] == sh.lightGen {
		return sh.point[i]
	}
	var p [3]float32
	p[sh.axis] = float32(sh.origin[sh.axis]) + float32(sh.lightPlane>>3)/float32(sh.n)
	p[sh.ua] = float32(sh.origin[sh.ua]) + float32(u)/lattice
	p[sh.va] = float32(sh.origin[sh.va]) + float32(v)/lattice
	c := sh.light.At(p, sh.side)
	l := uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
	sh.point[i], sh.pointGen[i] = l, sh.lightGen
	return l
}

// nook says how deep in a nook of the cubes the cube corner (u, v) of
// the slice is: 0 in the open, up to 3. It counts the cubes that stand
// in front of the slice round the corner, of the four that meet there.
// Two that stand across from each other close the corner in, as three
// do. Every face that meets at the corner has the same answer, so the
// light runs on from face to face.
func (sh *sheller) nook(u, v int) int {
	mask := sh.n - 1
	if u&mask != 0 && v&mask != 0 {
		// The four are cubes of one block.
		bits := sh.stands(u>>sh.shift, v>>sh.shift)
		if bits == 0 {
			return 0
		}
		at := uint((v&mask-1)<<sh.shift + u&mask - 1)
		a, b, c, d := int(bits>>at&1), int(bits>>(at+1)&1), int(bits>>(at+uint(sh.n))&1), int(bits>>(at+uint(sh.n)+1)&1)
		if count := a + b + c + d; count != 2 || a != d {
			return min(count, 3)
		}
		return 3
	}
	count, across := 0, 0
	for i := 0; i < 4; i++ {
		cu, cv := u-1+i&1, v-1+i>>1
		if bits := sh.stands(cu>>sh.shift, cv>>sh.shift); bits>>uint((cv&mask)<<sh.shift+cu&mask)&1 != 0 {
			count++
			across += i // 0+3 or 1+2 for two across from each other
		}
	}
	if count == 2 && across == 3 {
		return 3
	}
	return min(count, 3)
}

// stands gives the cubes that stand in front of the slice in the block
// (bu, bv), each -1 to CellSize: bit v*n+u is set for one that is in
// the light's way, a cube of a dressed block or any cube of a whole
// block.
func (sh *sheller) stands(bu, bv int) uint64 {
	k := (bv+1)*dressedSide + bu + 1
	if sh.aheadGen[k] == sh.gen {
		return sh.ahead[k]
	}
	var b [3]int
	b[sh.axis], b[sh.ua], b[sh.va] = sh.front>>sh.shift, bu, bv
	i := dressedIndex(b[0], b[1], b[2])
	var bits uint64
	switch sh.kind[i] {
	case blockOwn, blockRim:
		n, su, sv := sh.n, sh.cubeStep[sh.ua], sh.cubeStep[sh.va]
		cubes, at := sh.cubes[i], (sh.front&(n-1))*sh.cubeStep[sh.axis]
		for cv := 0; cv < n; cv++ {
			c := at + cv*sv
			for cu := 0; cu < n; cu++ {
				if cubes[c] != Empty {
					bits |= 1 << uint(cv*n+cu)
				}
				c += su
			}
		}
	case blockWhole:
		bits = ^uint64(0)
	}
	sh.ahead[k], sh.aheadGen[k] = bits, sh.gen
	return bits
}
