package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// keepExtPanel is a relief on a wall: one of the Two Hands, or the height
// chart by the great gate.
type keepExtPanel struct {
	side int
	// across and foot are the lowest corner of the panel in the plan's
	// blocks, along its side and up; wide and high its size.
	across, foot, wide, high int
	chart                    bool
	flip                     bool // the thumb on the other side
}

// layPanels lays the nine Two Hands and the height chart. The first two
// hands are held up over the Causeway's parapets; there is one more at
// each gate of the climb, one at the great gate and one at the Spire's
// foot. They do nothing. A child who has seen two will look for the rest.
func (k *keepExt) layPanels(s *keepExtSketch) {
	put := func(p keepExtPanel, from, to int) {
		// from and to are the depths the wall's face may stand at.
		i := int16(len(k.panels))
		k.panels = append(k.panels, p)
		for a := p.across; a < p.across+p.wide; a++ {
			for d := from; d <= to; d++ {
				x, z := a, d
				if detail.Sides[p.side].Axis == 0 {
					x, z = d, a
				}
				s.lay(x, z, keepExtEntry{y0: int16(p.foot), y1: int16(p.foot + p.high), kind: keepExtPanelKind, i: i})
			}
		}
	}
	hand := func(side, across, foot, from, to int, flip bool) {
		put(keepExtPanel{side: side, across: across, foot: foot, wide: 4, high: 4, flip: flip}, from, to)
	}
	hand(0, 286, -95, -15, -15, false)
	hand(1, 286, -95, 14, 14, true)
	hand(4, -10, -86, 262, 264, false)
	hand(0, 229, -43, 77, 80, false)
	hand(1, 229, -43, -81, -78, true)
	hand(1, 228, -13, 13, 15, false)
	hand(0, 228, -13, -16, -14, true)
	hand(4, 26, 4, 216, 217, false)
	hand(0, -86, 66, 21, 23, false)
	// The chart, between the west drum's belts: a keeper's part and the
	// giants' child's.
	put(keepExtPanel{side: 4, across: -32, foot: 0, wide: 2, high: 3, chart: true}, 216, 217)
	put(keepExtPanel{side: 4, across: -32, foot: 11, wide: 2, high: 3, chart: true}, 216, 217)
}

// keepExtHand is the giants' open hand, one letter two cubes by two.
var keepExtHand = [16]string{
	"................",
	".....##.##......",
	"..##.##.##......",
	"..##.##.##.##...",
	"..##.##.##.##...",
	"..##.##.##.##...",
	"..##.##.##.##.##",
	"..###########.##",
	"..#############.",
	"..#############.",
	"..############..",
	"...##########...",
	"...#########....",
	"....#######.....",
	"....#######.....",
	"................",
}

// keepExtLittleHand is a keeper's, one letter a cube.
var keepExtLittleHand = [6]string{"#.#.#.", "#.#.#.", "#####.", "######", "#####.", ".###.."}

// relief paints a block of a panel.
func (b *keepExtBlock) relief() {
	p := &b.k.panels[b.e.i]
	b.paint(func(q *keepExtCube) detail.Material {
		if q.side != p.side {
			return detail.Empty
		}
		a := q.p[along(p.side)] - p.across*detail.Cubes
		v := q.p[1] - p.foot*detail.Cubes
		if p.chart {
			return keepExtChart(a, q.p[1])
		}
		if p.flip {
			a = p.wide*detail.Cubes - 1 - a
		}
		if a < 1 || a > 30 || v < 1 || v > 30 {
			return keepExtTrim
		}
		if la, lv := a-11, 17-v; la >= 0 && la < 6 && lv >= 0 && lv < 6 && keepExtLittleHand[lv][la] == '#' {
			return keepExtGold
		}
		if keepExtHand[15-v/2][a/2] == '#' {
			return keepExtPaleLit
		}
		return keepExtShade | keepExtCut
	})
}

// keepExtChart is the height chart: chalk lines low down, each with a
// mark of its own, and one more where the giants' child was measured. a
// is cubes from its corner, v cubes over the yard.
func keepExtChart(a, v int) detail.Material {
	marks := [5]struct {
		at  int
		pic [3]string
		m   detail.Material
	}{
		{7, [3]string{".#.", "###", ".#."}, keepExtGold},
		{11, [3]string{"#..", ".##", "#.."}, detail.RoofTileLit},
		{15, [3]string{"..#", ".#.", "#.."}, keepExtMossLight},
		{19, [3]string{"###", "###", "###"}, keepExtGold},
		{23, [3]string{".##", "#..", ".##"}, keepExtChalk},
	}
	for _, m := range marks {
		if v == m.at && a >= 1 && a < 10 {
			return keepExtChalk
		}
		if r := m.at - v; r >= 0 && r < 3 && a >= 12 && a < 15 && m.pic[r][a-12] == '#' {
			return m.m
		}
	}
	if v == 104 && a >= 1 && a < 15 {
		return keepExtChalk
	}
	if u, w := a-8, v-97; u*u+w*w < 16 && (u*u+w*w >= 9 || u*u+w*w < 3) {
		return keepExtBlush
	}
	return detail.Empty
}

// both hangs a piece and its mirror image on the other side of the Keep.
func (s *keepExtSketch) both(block [3]int, b world.BlockID, piece string, at [3]int, turn int, mirror bool) {
	s.hold(block, b, piece, at, turn, mirror)
	block[0], at[0] = -1-block[0], -1-at[0]
	s.hold(block, b, piece, at, (4-turn)&3, !mirror)
}

// flat gives the place, turn and mirror of a piece wide voxels wide with
// its anchor at its lowest corner, set against a wall that faces side
// with its face at the grid line plane (put, over the whole plan).
func (keepExtSketch) flat(side, low, y, plane, wide int, mirror bool) (at [3]int, turn int, m bool) {
	d := &detail.Sides[side]
	at[along(side)] = low
	if turns[side].with == mirror {
		at[along(side)] = low + wide - 1
	}
	at[1] = y
	at[d.Axis] = plane - 1
	if d.Normal[d.Axis] > 0 {
		at[d.Axis] = plane
	}
	return at, turns[side].turn, mirror
}

// find gives what was laid last in a column at height y.
func (s *keepExtSketch) find(x, z, y int) *keepExtEntry {
	for n := s.head[(z+keepExtReach)*2*keepExtReach+x+keepExtReach]; n > 0; n = s.next[n-1] {
		if e := &s.entries[n-1]; y >= int(e.y0) && y < int(e.y1) {
			return e
		}
	}
	return nil
}

// facing gives the grid line, in voxels, of the first solid face met from
// x, z against the way side faces, and the block that has it.
func (s *keepExtSketch) facing(side, x, y, z int) (plane int, block [3]int, ok bool) {
	d := &detail.Sides[side]
	p := [3]int{x, y, z}
	for range 24 {
		if s.find(p[0], p[2], y) != nil {
			plane = p[d.Axis] * detail.Voxels
			if d.Normal[d.Axis] > 0 {
				plane += detail.Voxels
			}
			return plane, p, true
		}
		p[d.Axis] -= d.Normal[d.Axis]
	}
	return 0, p, false
}

const keepExtV = detail.Voxels

// layThings hangs the pieces that stand at one place each: the gates'
// leaves, teeth and shoulders, the roofs' vanes and dormers, the towers'
// badges, and what the keepers left about.
func (k *keepExt) layThings(s *keepExtSketch) {
	for i := range k.walls {
		k.walls[i].hang(s)
		if w := &k.walls[i]; len(w.gates) > 0 && w.gates[0].at[0] == 0 {
			k.hangGate(s, w)
		}
	}
	for i := range k.towers {
		k.hangRoof(s, &k.towers[i])
	}
	k.hangHall(s)
	k.hangBridges(s)
	k.hangKeepers(s)
}

// keepExtLeafWide is how a gate's leaf is made up, from its hinge: the
// widths of its pieces, in blocks.
var keepExtLeafWide = map[int][]int{10: {4, 4, 2}, 8: {4, 4}, 4: {4}}

// hangGate hangs a gate that faces north and south: the leaves standing
// open against the jambs, the portcullis's teeth, and the shoulders that
// make an arch of its square head.
func (k *keepExt) hangGate(s *keepExtSketch, w *keepExtWall) {
	g := &w.gates[0]
	half, z0 := g.width/2, g.at[1]-w.Thickness/2
	iron := w.Base + g.height - 3
	// The leaves, on the east jamb and its mirror on the west.
	rows := []int{4}
	for h := 4; h+4+3 <= g.height-4; h += 4 {
		rows = append(rows, 4)
	}
	rows = append(rows, 3)
	y := w.Base
	for r, high := range rows {
		z := z0
		for _, wide := range keepExtLeafWide[w.Thickness] {
			name := "keepext_leaf"
			switch r {
			case 0:
				name += "_foot"
			case len(rows) - 1:
				name += "_top"
			}
			if wide == 2 {
				name += "_half"
			}
			at, turn, m := s.flat(1, z*keepExtV, y*keepExtV, half*keepExtV, wide*keepExtV, false)
			s.both([3]int{half, y + 1, z + wide/2}, world.KeepStone, name, at, turn, m)
			z += wide
		}
		y += high
	}
	// The giants' ring, high on each leaf.
	at := [3]int{half*keepExtV - 5, (w.Base + 14) * keepExtV, (z0 + 3) * keepExtV}
	s.both([3]int{half, w.Base + 13, z0 + 3}, world.KeepStone, "keepext_ring", at, turns[1].turn, false)
	// The shoulders, right under the iron, on both faces.
	clear := 0
	if g.width >= 14 {
		clear = 4
		top := iron*keepExtV - 1
		z1 := z0 + w.Thickness
		s.both([3]int{half, iron - 1, z1 - 1}, world.KeepStone, "keepext_haunch", [3]int{half*keepExtV - 1, top, z1*keepExtV - 16}, 0, true)
		s.both([3]int{half, iron - 1, z0}, world.KeepStone, "keepext_haunch", [3]int{half*keepExtV - 1, top, z0*keepExtV + 15}, 2, false)
	}
	// The teeth, one under each block of iron.
	for x := 0; x < half-clear; x++ {
		for z := z0; z < z0+w.Thickness; z++ {
			if e := s.find(x, z, iron); e != nil && e.kind == keepExtWallKind && e.flags&(keepExtFace|keepExtGate) == keepExtFace|keepExtGate {
				s.both([3]int{x, iron, z}, world.Iron, "keepext_tooth", [3]int{x*keepExtV + 8, iron*keepExtV - 1, z*keepExtV + 8}, 0, false)
			}
		}
	}
	if g.width < 20 {
		return
	}
	// The great gate: a keeper's own door cut in the giants' east leaf,
	// and the portcullis's chains.
	at, turn, m := s.flat(1, (z0+4)*keepExtV+6, 0, half*keepExtV-4, 26, false)
	s.hold([3]int{half, 1, z0 + 5}, world.KeepStone, "keepext_wicket", at, turn, m)
	for _, z := range [2]int{z0 + 2, z0 + w.Thickness - 3} {
		s.both([3]int{half - 3, g.height, z}, world.KeepStone, "keepext_chain", [3]int{(half-3)*keepExtV + 8, g.height*keepExtV - 1, z*keepExtV + 8}, 0, false)
	}
}

// keepExtBadges are the towers' badges and the side each hangs on: a
// keeper says "meet me at the Bell Tower".
var keepExtBadges = map[string]struct {
	piece string
	side  int
}{
	"south-east tower":        {"bell", 5},
	"south-west tower":        {"ladle", 5},
	"west tower":              {"leaf", 0},
	"east tower":              {"shield", 1},
	"north-west tower":        {"book", 4},
	"north-east tower":        {"hammer", 4},
	"middle south-east tower": {"snail", 4},
	"middle east tower":       {"owl", 0},
	"middle north-east tower": {"fish", 5},
	"middle north-west tower": {"hare", 5},
	"middle west tower":       {"bee", 1},
	"middle south-west tower": {"whale", 4},
}

// hangRoof hangs a tower's vane or finial, its dormers, its turrets'
// finials and its badge.
func (k *keepExt) hangRoof(s *keepExtSketch, t *keep.Tower) {
	if t.Roof == keep.RoofBrazier {
		k.hangCrown(s, t)
		return
	}
	x, z, big := t.At[0], t.At[1], t.Radius+keepExtEaves
	roof := world.Slate
	dormer := "keepext_dormer"
	if t.Tiles {
		roof, dormer = world.RoofTile, "keepext_dormer_red"
	}
	rise := func(d int) int { return t.RoofHeight * (2*big - d) / (2 * big) }
	tip := t.Base + t.Height + rise(1) + keepExtFinialHigh
	top := "keepext_vane"
	if t.Radius < 8 || t.Base+t.Height+t.RoofHeight > 197 {
		// A vane on the Spire's side towers would reach the Heartfire's
		// block.
		top = "keepext_finial"
	}
	s.hold([3]int{x - 1, tip - 1, z - 1}, world.Iron, top, [3]int{x*keepExtV - 1, tip * keepExtV, z*keepExtV - 1}, 0, false)
	if t.Turrets == 4 {
		tr, off, _, up := keepExtTurretSize(t)
		cone := 5*tr + 4
		tip := t.Base + up + cone*(2*(tr+1)-1)/(2*(tr+1)) + keepExtFinialHigh
		for _, w := range [4][2]int{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
			cx, cz := x+w[0]*off, z+w[1]*off
			s.hold([3]int{cx - 1, tip - 1, cz - 1}, world.Iron, "keepext_finial", [3]int{cx*keepExtV - 1, tip * keepExtV, cz*keepExtV - 1}, 0, false)
		}
	}
	if t.Radius >= 18 || t.Tiles && t.Radius >= 10 && t.Height > 84 {
		// A dormer each way, a third of the way up: somebody lives up
		// there. The great towers have a second ring over the first.
		for n, side := range [8]int{0, 1, 4, 5, 0, 1, 4, 5} {
			out := big * 7 / 10
			if n >= 4 {
				out = big * 4 / 10
				if t.Radius < 18 {
					break
				}
			}
			high := t.Base + t.Height + rise(2*out-1)
			d := &detail.Sides[side]
			n := d.Normal[d.Axis]
			var block, at [3]int
			block[0], block[2] = x, z
			at[0], at[2] = x*keepExtV, z*keepExtV
			if !turns[side].with {
				at[along(side)]--
			}
			if n > 0 {
				block[d.Axis] += out - 1
				at[d.Axis] += out*keepExtV - 40
			} else {
				block[d.Axis] -= out
				at[d.Axis] -= out*keepExtV - 40 + 1
			}
			block[1], at[1] = high-1, high*keepExtV-8
			s.hold(block, roof, dormer, at, turns[side].turn, false)
		}
	}
	if b, ok := keepExtBadges[t.Name]; ok {
		d := &detail.Sides[b.side]
		block := [3]int{x, t.Base + 19, z}
		at := [3]int{x * keepExtV, (t.Base + 19) * keepExtV, z * keepExtV}
		if d.Normal[d.Axis] > 0 {
			block[d.Axis] += t.Radius - 1
			at[d.Axis] += t.Radius * keepExtV
		} else {
			block[d.Axis] -= t.Radius
			at[d.Axis] -= t.Radius*keepExtV + 1
		}
		s.hold(block, world.KeepStone, "keepext_badge_"+b.piece, at, turns[b.side].turn, false)
	}
}

// hangCrown sets iron leaves on the Heartfire's crown between its high
// tines.
func (k *keepExt) hangCrown(s *keepExtSketch, t *keep.Tower) {
	y := t.Base + t.Height + 3
	cr := max(t.Radius/3, 2)
	for x := t.At[0]; x <= t.At[0]+cr; x++ {
		for z := t.At[1] - cr - 1; z < t.At[1]+cr+1; z++ {
			e := s.find(x, z, y-1)
			dx, dz := iabs(2*(x-t.At[0])+1), iabs(2*(z-t.At[1])+1)
			if e == nil || e.kind != keepExtCrown || keepExtSlitWay(dx, dz) || (max(dx, dz)-min(dx, dz))%6 != 2 {
				continue
			}
			turn := 1
			if dz > dx {
				turn = 0
			}
			s.both([3]int{x, y - 1, z}, world.Iron, "keepext_tine", [3]int{x*keepExtV + 8, y * keepExtV, z*keepExtV + 8}, turn, false)
		}
	}
}

// hangHall hangs the Great Hall's ridge and the windows in its roof.
func (k *keepExt) hangHall(s *keepExtSketch) {
	h := &k.hall
	if h.Name == "" {
		return
	}
	mid := (h.Min[1] + h.Max[1]) / 2
	top := h.Base + h.Ridge - 1
	for x := h.Min[0]; x < h.Max[0]; x += 2 {
		s.hold([3]int{x, top - 1, mid - 1}, world.RoofTile, "keepext_crest", [3]int{x * keepExtV, top * keepExtV, mid * keepExtV}, 0, false)
	}
	for n := range 12 {
		// Two rows, one set off from the other.
		x, up := h.Min[0]+10+n%6*16, 7
		if n >= 6 {
			x, up = x+8, 16
			if x >= h.Max[0]-8 {
				continue
			}
		}
		for _, side := range [2]int{4, 5} {
			z, block := mid+(h.Max[1]-mid)-up, mid+(h.Max[1]-mid)-up-1
			at := [3]int{x * keepExtV, (h.Base+h.Height+up)*keepExtV - 8, z*keepExtV - 40}
			if side == 5 {
				z, block = mid-(h.Max[1]-mid)+up, mid-(h.Max[1]-mid)+up
				at[0]--
				at[2] = z*keepExtV + 39
			}
			s.hold([3]int{x, h.Base + h.Height + up - 1, block}, world.RoofTile, "keepext_dormer_red", at, turns[side].turn, false)
		}
	}
}

// hangBridges hangs a lamp under the middle of each sky bridge's arch.
func (k *keepExt) hangBridges(s *keepExtSketch) {
	for _, m := range k.plan.Ramps {
		if m.Under != keep.UnderArch || m.From[0] < 0 {
			continue
		}
		x, z := fdiv(m.From[0]+m.To[0], 2), fdiv(m.From[2]+m.To[2], 2)
		y := (m.From[1]+m.To[1])/2 - keepExtDeck
		s.both([3]int{x, y, z}, world.KeepStone, "keepext_bridge_lamp", [3]int{x*keepExtV + 8, y*keepExtV - 1, z*keepExtV + 8}, 0, false)
	}
}

// hangKeepers puts the keepers' things about: each stands once.
func (k *keepExt) hangKeepers(s *keepExtSketch) {
	const walk = 60
	lean := func(piece string, side, x, y, z, across int, on world.BlockID) {
		plane, block, ok := s.facing(side, x, y, z)
		if !ok {
			return
		}
		d := &detail.Sides[side]
		at := [3]int{x*keepExtV + across, y * keepExtV, z*keepExtV + across}
		at[d.Axis] = plane
		if d.Normal[d.Axis] < 0 {
			at[d.Axis]--
		}
		s.hold(block, on, piece, at, turns[side].turn, false)
	}
	stone := world.KeepStone
	// By the great gate somebody was sweeping.
	lean("broom", 0, -7, 0, 193, 4, stone)
	// The wall-walk's lookout: a stool with a mug and half a bun, a
	// spyglass in a gap, flowers in others, and the way the cake comes up.
	floor := [3]int{84, walk - 1, 197}
	seat := [3]int{84*keepExtV + 2, walk * keepExtV, 197*keepExtV + 2}
	s.hold(floor, stone, "hearthfolk_stool", seat, 0, false)
	s.hold(floor, stone, "keepext_mug", [3]int{seat[0] + 1, seat[1] + 10, seat[2] + 2}, 0, false)
	s.hold(floor, stone, "keepext_bun", [3]int{seat[0] + 5, seat[1] + 10, seat[2] + 6}, 0, false)
	s.hold([3]int{54, walk - 1, 202}, stone, "keepext_spyglass", [3]int{54*keepExtV + 8, walk * keepExtV, 202*keepExtV + 4}, 0, false)
	for _, x := range [3]int{54, 62, 70} {
		s.both([3]int{x, walk - 1, 196}, stone, "keepext_geranium", [3]int{x * keepExtV, walk * keepExtV, 196*keepExtV + 13}, 2, false)
	}
	at, turn, m := s.flat(4, 77*keepExtV+8, 56*keepExtV+14, 205*keepExtV, 14, false)
	s.hold([3]int{77, 58, 204}, stone, "hearthfolk_sackhoist", at, turn, m)
	s.hold([3]int{77, 58, 204}, stone, "keepext_cake_basket", [3]int{at[0] + 7, at[1] + 18, at[2] + 21}, 0, false)
	// At the ladle's tower somebody is painting.
	lean("hearthfolk_ladder", 5, -109, 0, 176, 12, stone)
	lean("keepext_paint_tin", 5, -107, 0, 176, 8, stone)
	// At the Spire's foot somebody is washing the floor.
	lean("keepext_mop", 0, 27, 64, -80, 8, stone)
	// Up at the Heartfire somebody was toasting a marshmallow.
	lean("keepext_fork", 4, 3, 199, -78, 8, world.Iron)
	// The kite that got away from the loft in the south-east tower.
	for i := range k.towers {
		if t := &k.towers[i]; t.Name == "east-south wall tower" {
			big := t.Radius + keepExtEaves
			tip := t.Base + t.Height + t.RoofHeight*(2*big-1)/(2*big) + keepExtFinialHigh
			s.hold([3]int{t.At[0], tip - 1, t.At[1]}, world.Iron, "great_hall_kite", [3]int{t.At[0] * keepExtV, tip*keepExtV - 4, t.At[1]*keepExtV + 18}, 0, false)
		}
	}
	// The end of the west guardian's scarf hangs down its back.
	for i := range k.statues {
		g := &k.statues[i]
		if g.At[0] >= 0 || g.Pose == keep.PoseFlame {
			continue
		}
		// The body's half depth under the shoulders is 85 thousandths of
		// its height; the cloth hangs a block out from the middle of it.
		z := g.At[1] - (g.Height*85/1000 + 1)
		s.hold([3]int{g.At[0] - 1, g.Base + 61, z + 1}, world.KeepStonePale, "keepext_scarf_end", [3]int{(g.At[0])*keepExtV - 1, (g.Base+64)*keepExtV - 1, z*keepExtV + 15}, 2, false)
	}
}

// hang puts a pennon on every sixth merlon of a wall's outer parapet, on
// the two outer rings.
func (w *keepExtWall) hang(s *keepExtSketch) {
	if w.Walk < 4 || w.Crenel < 4 {
		return
	}
	type merlon struct{ x, z int }
	best := map[[3]int]merlon{}
	var order [][3]int
	reach := 0
	for _, p := range w.Points {
		reach = max(reach, iabs(p[0]), iabs(p[1]))
	}
	reach += w.Thickness
	half := int64(w.Thickness)
	for z := -reach; z < reach; z++ {
		for x := 0; x < reach; x++ {
			e := s.find(x, z, w.Base+w.Height)
			if e == nil || e.kind != keepExtWallKind || e.flags&(keepExtFace|keepExtOuter|keepExtMerlon) != keepExtFace|keepExtOuter|keepExtMerlon || e.a%4 != 2 || int(e.a)/w.Crenel%6 != 2 {
				continue
			}
			for i, g := range w.segs {
				d2, t, l2 := g.near(2*x+1, 2*z+1)
				if d2 > half*half {
					continue
				}
				n := [3]int{i, int(e.a), 0}
				if 2*t > l2 {
					n[2] = 1
				}
				if _, ok := best[n]; !ok {
					best[n] = merlon{x, z}
					order = append(order, n)
				}
				break
			}
		}
	}
	top := w.Base + w.Height + w.Crenel
	for _, n := range order {
		m := best[n]
		piece := [3]string{"keepext_pennon_red", "keepext_pennon_gold", "keepext_pennon_blue"}[n[1]/(6*w.Crenel)%3]
		clear := true
		for x := m.x - 3; x <= m.x+3; x++ { // a pennon is two blocks long
			clear = clear && s.find(x, m.z, top+1) == nil
		}
		if !clear {
			continue // a tower stands beside it
		}
		for _, x := range [2]int{m.x, -1 - m.x} {
			// All fly the same way, as the vanes do.
			s.hold([3]int{x, top - 1, m.z}, world.KeepStone, piece, [3]int{x*keepExtV + 7, top * keepExtV, m.z*keepExtV + 7}, 0, false)
		}
	}
}
