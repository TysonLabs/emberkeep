package detail

// OWNER: MESHER. This file is the mesher of the small cubes. What is here
// is a first, plain one that is correct and slow: one quad for every face
// of a cube that can be seen, lit once at its middle. The real one joins
// faces (also across shaded edges), lights them from a grid of points and
// holds the budgets of docs/detail.md. Keep meshShell's signature and
// what it promises; TestEveryCellIsClosedByItself and the tests beside
// it must hold for any mesher.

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
//   - At Coarse, cubes are taken two by two by two (Grid.coarse).
//   - It asks d.Stopped() once for each layer of blocks and returns at
//     once when that is true.
//   - The quads come in the same order every time.
func meshShell(d *Dressed, light Light, level Level) []Quad {
	step := 1
	var coarse map[*Block]*Grid
	if level == Coarse {
		step = 2
		coarse = map[*Block]*Grid{}
	}
	grid := func(b *Block) *Grid {
		if coarse == nil {
			return &b.Grid
		}
		g, ok := coarse[b]
		if !ok {
			c := b.Grid.coarse()
			g = &c
			coarse[b] = g
		}
		return g
	}
	// full reports whether the cube c of the block l (from the cell's
	// lowest block) hides a face against it; c may be one step outside
	// the block. backing is the material to draw towards an Empty cube
	// there, or Empty.
	full := func(l, c [3]int) (is bool, backing Material) {
		for a := 0; a < 3; a++ {
			if c[a] < 0 {
				c[a] += Cubes
				l[a]--
			} else if c[a] >= Cubes {
				c[a] -= Cubes
				l[a]++
			}
		}
		b := d.Block(l[0], l[1], l[2])
		if b != nil && inCell(l[0], l[1], l[2]) {
			return grid(b).At(c[0], c[1], c[2]) != Empty, Empty
		}
		m, holed := d.Backing(l[0], l[1], l[2])
		if b != nil {
			// A dressed block of the next cell: whole to us, and drawn
			// through our gaps in its own cube's material.
			if own := grid(b).At(c[0], c[1], c[2]); own != Empty {
				m = own
			}
		}
		return m != Empty && !holed, m
	}
	origin := d.Cell.Origin()
	var out []Quad
	add := func(l, c [3]int, side int, m Material) {
		s := &Sides[side]
		q := Quad{Side: uint8(side), W: uint16(step * 2), H: uint16(step * 2), Mat: m}
		for a := 0; a < 3; a++ {
			q.At[a] = int16((l[a]*Cubes + c[a]) * 2)
		}
		if s.Normal[s.Axis] > 0 {
			q.At[s.Axis] += int16(step * 2)
		}
		lit(light, origin, &q)
		out = append(out, q)
	}
	for y := 0; y < CellSize; y++ {
		if d.Stopped() {
			return nil
		}
		for z := 0; z < CellSize; z++ {
			for x := 0; x < CellSize; x++ {
				b := d.Block(x, y, z)
				if b == nil {
					continue
				}
				g, l := grid(b), [3]int{x, y, z}
				for cy := 0; cy < Cubes; cy += step {
					for cz := 0; cz < Cubes; cz += step {
						for cx := 0; cx < Cubes; cx += step {
							c := [3]int{cx, cy, cz}
							m := g.At(cx, cy, cz)
							for side := range Sides {
								n := &Sides[side].Normal
								next := [3]int{cx + n[0]*step, cy + n[1]*step, cz + n[2]*step}
								is, backing := full(l, next)
								switch {
								case m != Empty && !is:
									add(l, c, side, m)
								case m == Empty && backing != Empty:
									// The face of the block behind, seen
									// through this gap: it looks back at us.
									q := len(out)
									add(l, c, side, backing)
									out[q].Side = uint8(Opposite(side))
									lit(light, origin, &out[q])
								}
							}
						}
					}
				}
			}
		}
	}
	return out
}
