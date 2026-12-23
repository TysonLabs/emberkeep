package dress

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/detail"
)

// houseItem is one piece a house places: at says where its anchor voxel
// goes, in voxels from the house's own corner (the plan's 0, its base).
type houseItem struct {
	name   string
	at     [3]int
	turn   int
	mirror bool
}

// place puts the item on the block of the plan at own.
func (it *houseItem) place(out *detail.Block, own [3]int) {
	out.Place(it.name, it.at[0]-own[0]*detail.Voxels, it.at[1]-own[1]*detail.Voxels, it.at[2]-own[2]*detail.Voxels, it.turn, it.mirror)
}

// box gives the voxels the item fills: lo, and hi not included.
func (it *houseItem) box() (lo, hi [3]int) {
	m := houseSizes[it.name]
	pl := detail.Placement{At: [3]int32{int32(it.at[0]), int32(it.at[1]), int32(it.at[2])}, Turn: uint8(it.turn & 3), Mirror: it.mirror}
	a := pl.Voxel(m.anchor, 0, 0, 0)
	b := pl.Voxel(m.anchor, m.size[0]-1, m.size[1]-1, m.size[2]-1)
	for i := range a {
		lo[i], hi[i] = min(a[i], b[i]), max(a[i], b[i])+1
	}
	return lo, hi
}

// housePiece is a piece's size and anchor. The recipe has no library to
// ask, so house_sizes.go says them again, and
// TestTheHousesKnowTheirPiecesSizes holds them to data/pieces.
type housePiece struct{ size, anchor [3]int }

// houseBuild furnishes one house: it works out where each piece goes and
// which block places it. It reads the plan alone, never the world.
type houseBuild struct {
	p *house
	// chimneyAt is the chimney's low column along its wall.
	chimneyAt float64
	placed    []houseItem
}

// houseSides gives the side of a wall by its letter: C is the wall the
// chimney stands against, D the front, the door's.
func (b *houseBuild) side(letter byte) int {
	switch letter {
	case 'E':
		return 0
	case 'W':
		return 1
	case 'S':
		return 4
	case 'N':
		return 5
	case 'C':
		return b.p.stackSide()
	case 'D':
		return b.p.doorSide
	}
	panic("dress: no wall " + string(letter))
}

func houseVoxels(blocks float64) int { return int(math.Round(blocks*detail.Voxels/2)) * 2 }

// at stands a piece at a wall, facing away from it. a is how far along the
// ground wall its low end is, from the wall's west or north end, y its
// foot over the ground, and d how far its back is out from the ground
// wall's face, all in blocks; below 0 is into the room. quarter turns it
// more, within the same low corner.
func (b *houseBuild) at(letter byte, a, y, d float64, name string, quarter ...int) houseItem {
	p := b.p
	side := b.side(letter)
	q := 0
	if len(quarter) > 0 {
		q = quarter[0]
	}
	it := houseItem{name: name, turn: (turns[side].turn + q) % 4}
	ax, across := along(side), detail.Sides[side].Axis
	lo, hi := it.box()
	var want [3]int
	h := [3]int{p.h.Min[0], 0, p.h.Min[1]}
	want[ax] = h[ax]*detail.Voxels + houseVoxels(a)
	want[1] = houseVoxels(y)
	if detail.Sides[side].Normal[across] > 0 {
		h = [3]int{p.h.Max[0], 0, p.h.Max[1]}
		want[across] = h[across]*detail.Voxels + houseVoxels(d)
	} else {
		want[across] = h[across]*detail.Voxels - houseVoxels(d) - (hi[across] - lo[across])
	}
	for i := range want {
		it.at[i] = want[i] - lo[i]
	}
	b.add(it)
	return it
}

// on stands a piece on another: (x, y, z) is its low corner in the voxels
// of the piece under it, which faces south as its file has it.
func (b *houseBuild) on(host houseItem, name string, x, y, z int) houseItem {
	m, s := houseSizes[host.name], houseSizes[name].size
	pl := detail.Placement{At: [3]int32{int32(host.at[0]), int32(host.at[1]), int32(host.at[2])}, Turn: uint8(host.turn & 3), Mirror: host.mirror}
	u, v := pl.Voxel(m.anchor, x, y, z), pl.Voxel(m.anchor, x+s[0]-1, y+s[1]-1, z+s[2]-1)
	it := houseItem{name: name, turn: host.turn}
	lo, _ := it.box()
	for i := range lo {
		it.at[i] = min(u[i], v[i]) - lo[i]
	}
	b.add(it)
	return it
}

// room stands a piece in the room, facing the door: t is where its low
// end is along the front from the middle of the doorway, deep how far its
// back is behind the front wall's face.
func (b *houseBuild) room(t, y, deep float64, name string) houseItem {
	return b.at('D', float64(b.p.doorA1)+t, y, -deep, name)
}

// far is how deep a room's far wall is behind the front.
func (b *houseBuild) far() float64 {
	if along(b.p.doorSide) == 0 {
		return float64(b.p.h.Max[1] - b.p.h.Min[1] - 1)
	}
	return float64(b.p.h.Max[0] - b.p.h.Min[0] - 1)
}

// add gives an item to the block of the house that places it: a board of
// the floor under it, or the block of the wall behind its foot.
func (b *houseBuild) add(it houseItem) {
	p := b.p
	lo, hi := it.box()
	b.placed = append(b.placed, it)
	var at [3]int
	for i := range at {
		at[i] = fdiv((lo[i]+hi[i])/2, detail.Voxels)
	}
	at[1] = fdiv(lo[1], detail.Voxels)
	if x0, x1, z0, z1 := p.h.Min[0], p.h.Max[0], p.h.Min[1], p.h.Max[1]; at[0] > x0 && at[0] < x1-1 && at[2] > z0 && at[2] < z1-1 {
		at[1] = -1
		p.items[at] = append(p.items[at], it)
		return
	}
	// The nearest block of a wall that has a side to show. The upper
	// storey's walls are a block further out, and so is the chimney.
	best, own := math.MaxInt, at
	for y := max(at[1]-1, 0); y <= max(at[1]+1, 1); y++ {
		for z := p.h.Min[1] - 1; z <= p.h.Max[1]; z++ {
			for x := p.h.Min[0] - 1; x <= p.h.Max[0]; x++ {
				if iabs(x-at[0]) > 4 || iabs(z-at[2]) > 4 {
					continue
				}
				s := p.spot(x, y, z)
				if s.role == houseRoleNone || s.role == houseRoleGable || s.role == houseRoleLintel && y != 4 {
					continue
				}
				n := &detail.Sides[s.side].Normal
				if s.role != houseRoleChimney && p.spot(x+n[0], y, z+n[2]).role != houseRoleNone {
					continue
				}
				if s.role == houseRoleChimney && p.in(x, z, 0) {
					continue
				}
				if d := 4*((x-at[0])*(x-at[0])+(z-at[2])*(z-at[2])) + (y-at[1])*(y-at[1]); d < best {
					best, own = d, [3]int{x, y, z}
				}
			}
		}
	}
	p.items[own] = append(p.items[own], it)
}

// clash reports whether the voxels from lo to hi meet a piece already
// placed.
func (b *houseBuild) clash(lo, hi [3]int) bool {
	for i := range b.placed {
		l, h := b.placed[i].box()
		if l[0] < hi[0] && h[0] > lo[0] && l[1] < hi[1] && h[1] > lo[1] && l[2] < hi[2] && h[2] > lo[2] {
			return true
		}
	}
	return false
}

// furnish places everything of a timber house: first the trade's own
// things, then the door, the sign, the windows' panes and their flowers,
// where the trade's things leave room, and the roof.
func (p *house) furnish() {
	p.folk = houseFolks[p.h.Name]
	if p.folk == nil {
		p.folk = &houseFolkOther
	}
	p.items, p.roofItems, p.bare = map[[3]int][]houseItem{}, map[[3]int][]houseItem{}, map[int]bool{}
	b := &houseBuild{p: p}
	if p.h.Chimney {
		b.chimneyAt = float64(p.cz - p.h.Min[1])
		if !p.alongX {
			b.chimneyAt = float64(p.cx - p.h.Min[0])
		}
	}
	b.door()
	if p.folk.things != nil {
		p.folk.things(b)
	}
	b.windows()
	b.roof()
}

// door hangs the open leaf, lays the step, and hangs the lantern and the
// sign.
func (b *houseBuild) door() {
	p, f := b.p, b.p.folk
	const wide = 30 // the leaf
	low, high := float64(p.doorA0), float64(p.doorA1+1)
	with := turns[p.doorSide].with
	leaf := "hearthfolk_door_" + f.dye
	switch f.leaf {
	case houseLeafLow:
		b.mirrored(with, func() { b.at('D', low-float64(wide)/detail.Voxels, 0, 0, leaf) })
		p.bare[p.doorA0-1], p.bare[p.doorA0-2] = true, true
	case houseLeafHigh:
		b.mirrored(!with, func() { b.at('D', high, 0, 0, leaf) })
		p.bare[p.doorA1+1], p.bare[p.doorA1+2] = true, true
	default:
		// In the room, at a right angle to the front, beside the doorway:
		// it shows its face to whoever comes in.
		q := 1
		if with {
			q = 3
		}
		b.mirrored(true, func() { b.at('D', low-6.0/detail.Voxels, 0, -1-float64(wide)/detail.Voxels, leaf, q) })
	}
	for a := p.doorA0; a <= p.doorA1; a++ {
		b.at('D', float64(a), 0, 0, "house_doorstep")
	}
	p.bare[f.lantern] = true
	b.at('D', float64(f.lantern)+0.25, 2.75, 0, "lantern_bracket")
	switch f.trade {
	case "baker":
		b.at('D', float64(f.sign)+0.25, 5.5, 1, "sign_bread")
	case "smith":
		b.at('D', float64(f.sign)+0.25, 5.5, 1, "sign_anvil")
	case "chandler":
		b.at('D', float64(f.sign)+0.25, 5.5, 1, "sign_candle")
	case "beekeeper":
		b.at('D', float64(f.sign)+0.25, 5.5, 1, "sign_honey")
	default:
		b.at('D', float64(f.sign)+0.25, 5.5, 1, "hearthfolk_sign_"+f.trade)
	}
}

// mirrored places what f places turned west to east, if on is set. f
// places one piece.
func (b *houseBuild) mirrored(on bool, f func()) {
	n := len(b.placed)
	f()
	if !on {
		return
	}
	it := &b.placed[n]
	lo, _ := it.box()
	was := *it
	it.mirror = true
	now, _ := it.box()
	for i := range now {
		it.at[i] += lo[i] - now[i]
	}
	for at, items := range b.p.items {
		for i := range items {
			if items[i] == was {
				b.p.items[at][i] = *it
			}
		}
	}
}

// windows gives every window its panes, and a box of flowers to each of
// the front's and to half of the others, where nothing stands before it.
func (b *houseBuild) windows() {
	p := b.p
	panes := "house_window_bars"
	if p.folk.round {
		panes = "hearthfolk_panes_round"
	}
	for side, letter := range map[int]byte{0: 'E', 1: 'W', 4: 'S', 5: 'N'} {
		n := p.h.Max[0] - p.h.Min[0]
		if along(side) == 2 {
			n = p.h.Max[1] - p.h.Min[1]
		}
		for _, up := range [2]int{0, 1} {
			foot := up*p.h.Storey + 2
			for a := 0; a < n+2*up; a++ {
				x, z := p.h.Min[0]-up, p.h.Min[1]-up
				if side == 0 {
					x = p.h.Max[0] - 1 + up
				}
				if side == 4 {
					z = p.h.Max[1] - 1 + up
				}
				if along(side) == 0 {
					x += a
				} else {
					z += a
				}
				if s := p.spot(x, foot, z); s.role != houseRoleWindow || s.side != side {
					continue
				}
				col := float64(a - up)
				b.at(letter, col+0.125, float64(foot)+0.125, float64(up)-0.125, panes)
				if up == 0 {
					// And in the recess on the room's side.
					b.at(letter, col+0.125, float64(foot)+0.125, -1, panes)
				}
				h := detail.Hash(x, foot, z, p.style.seed^0x626f78)
				g := a - up
				switch {
				case side != p.doorSide && h>>8&1 == 0,
					// A box is wider than its window: it would reach into
					// the doorway beside it, or into the chimney.
					side == p.doorSide && up == 0 && (g == p.doorA0-1 || g == p.doorA1+1),
					p.h.Chimney && side == p.stackSide() && g >= int(b.chimneyAt)-1 && g <= int(b.chimneyAt)+2:
					continue
				}
				b.unlessClash(letter, col-0.375, float64(foot)-0.5, float64(up), "hearthfolk_box_"+p.folk.box)
			}
		}
	}
}

// unlessClash is at for a piece that is left out where it would meet one
// already placed.
func (b *houseBuild) unlessClash(letter byte, a, y, d float64, name string) {
	probe := &houseBuild{p: &house{h: b.p.h, items: map[[3]int][]houseItem{}, doorSide: b.p.doorSide}}
	it := probe.at(letter, a, y, d, name)
	if lo, hi := it.box(); !b.clash(lo, hi) {
		b.add(it)
	}
}

// ivy grows up a wall from the ground at a: a climb as tall as a storey,
// with a patch beside it.
func (b *houseBuild) ivy(letter byte, a, y, d float64) {
	b.at(letter, a, y, d, "ivy_climb")
	b.at(letter, a+0.75, y+1, d, "ivy_patch")
}

// mouse is the smith's brass mouse: each house has one, and nobody says so.
const houseMouse = "hearthfolk_mouse"
