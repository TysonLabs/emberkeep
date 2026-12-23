package main

import (
	"math"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The shore: what stands at the edge of still water, on it and under it
// (docs/ground-water.md). A stretch of shore is one of three things by a
// smooth field over the land: a reedbed, a corner of lilies, or open
// beach to get in from. Weed grows on the bed, sand runs out under the
// waterline, and on some beaches somebody left their things.

type shoreBay int

const (
	shoreReeds shoreBay = iota
	shoreLilies
	shoreBeach
)

// shoreBayAt says what a stretch of shore is.
func shoreBayAt(x, z int) shoreBay {
	switch n := coverNoise(x, z, 11, 61); {
	case n < 0.42:
		return shoreReeds
	case n < 0.60:
		return shoreLilies
	}
	return shoreBeach
}

// shoreDeep is the deepest bed that is looked for.
const shoreDeep = 7

// shoreTop gives the highest block of a column that is not of a tree,
// and whether it has open air over it.
func shoreTop(w *world.World, x, z int) (y int, b world.BlockID, ok bool) {
	if !world.InWorld(x, 0, z) {
		return 0, world.Air, false
	}
	above := world.Air
	for y := w.Ceiling(x, z) - 1; y >= 0; y-- {
		switch b := w.At(x, y, z); b {
		case world.Air, world.Leaves, world.Log:
			above = b
		default:
			return y, b, above == world.Air
		}
	}
	return 0, world.Air, false
}

// shoreDepth gives how deep the still water is whose top block is at
// (x, y, z), in blocks, and what its bed is. 0 is no still water with a
// bed of the land's own.
func shoreDepth(w *world.World, x, y, z int) int {
	for d := 0; d <= shoreDeep; d++ {
		switch b := w.At(x, y-d, z); b {
		case world.Water:
		case world.Sand, world.Dirt, world.Grass, world.Stone:
			return d
		default:
			return 0 // it flows, or somebody built its bed
		}
	}
	return shoreDeep
}

// shoreSides are the four ways out of a column: east, west, south, north.
var shoreSides = [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// shoreShoal is where a shoal's anchor goes in the block of water, and
// its turn, when the bank is on each of shoreSides: the piece's back is
// against the bank.
var shoreShoal = [4]struct{ vx, vz, turn int }{{15, 0, 1}, {0, 15, 3}, {15, 15, 2}, {0, 0, 0}}

// shoreAt gives the pieces that stand in one column. It reads the column
// and those round it, and is the same every time.
func shoreAt(w *world.World, x, z int, few bool) (out []coverPiece) {
	y, b, ok := shoreTop(w, x, z)
	if !ok {
		return nil
	}
	const n = detail.Voxels
	// Pieces stand a little off the middle, turned one of four ways.
	put := func(name string, vy int, salt uint32) {
		j := func(k uint32) int { return n/2 + int(chance(x, z, salt+k)*5) - 2 }
		out = append(out, coverPiece{name, [3]int{x*n + j(1), vy, z*n + j(2)}, int(chance(x, z, salt+3) * 4)})
	}
	r := chance(x, z, 62)
	bay := shoreBayAt(x, z)
	surface := (y + 1) * n
	if b == world.Water {
		d := shoreDepth(w, x, y, z)
		if d == 0 {
			return nil
		}
		bed := (y - d + 1) * n
		switch {
		case bay == shoreReeds && d == 1 && r < 0.62:
			switch {
			case r < 0.22:
				put("shore_reed_a", bed, 70)
				if chance(x, z, 63) < 0.08 && !few {
					p := out[len(out)-1]
					// On the tallest stem's tip.
					out = append(out, coverPiece{"shore_dragonfly", [3]int{p.at[0], p.at[1] + 42, p.at[2]}, p.turn})
				}
			case r < 0.42:
				put("shore_reed_b", bed, 70)
			default:
				put("shore_reed_c", bed+4, 70)
			}
		case bay == shoreLilies && d <= 3 && r < 0.30:
			names := [6]string{"shore_lily_a", "shore_lily_a", "shore_lily_b", "shore_lily_b", "shore_lily_pink", "shore_lily_white"}
			name := names[int(r/0.30*6)%6]
			if name == "shore_lily_b" && !shoreAllWater(w, x, y, z) {
				name = "shore_lily_a"
			}
			put(name, surface, 74)
		}
		if few {
			return out
		}
		grove := coverNoise(x, z, 5, 64)
		switch q := chance(x, z, 65); {
		case d >= 2 && grove > 0.5 && q < 0.8*(grove-0.45):
			put("shore_weed_a", bed, 78)
		case d >= 1 && q > 0.96:
			put("shore_weed_b", bed, 78)
		case bay == shoreBeach && d == 1 && q < 0.05:
			put("shore_stones_a", bed, 78)
		}
		for i, o := range shoreSides {
			if w.At(x+o[0], y, z+o[1]) != world.Sand || w.At(x+o[0], y+1, z+o[1]).Opaque() || chance(x, z, uint32(82+i)) > 0.85 {
				continue
			}
			k := shoreShoal[i]
			name := [3]string{"shore_shoal_a", "shore_shoal_b", "shore_shoal_c"}[int(chance(x, z, uint32(86+i))*3)%3]
			// Some lie a hand under the surface; most break it, a voxel
			// high, so the waterline is ragged and not a stair.
			top := y*n + 16
			if r < 0.3 {
				top -= 2
			}
			out = append(out, coverPiece{name, [3]int{x*n + k.vx, top, z*n + k.vz}, k.turn})
		}
		return out
	}
	if b != world.Sand && b != world.Grass && b != world.Dirt || w.PartAt(x, y, z) != nil || pick(b, x, z) != nil {
		return nil
	}
	near := shoreNear(w, x, y, z)
	if near == 1 && bay == shoreReeds && r < 0.34 {
		put("shore_reed_c", surface, 70)
		return out
	}
	if b != world.Sand || few {
		return out
	}
	if coverTread(w, x, y, z) < 2 {
		return nil
	}
	switch {
	case bay == shoreBeach && near == 1 && r < 0.06:
		put("shore_stones_a", surface, 78)
	case bay == shoreBeach && near >= 1 && r > 0.95:
		put("shore_shells", surface, 78)
	case near == 0 && r < 0.012 && shoreLevel(w, x, y, z):
		put("shore_drift", surface, 78)
	case (near == 0 || shoreStep(w, x, y, z)) && r > 0.76 && coverNoise(x, z, 4, 66) > 0.5:
		if r > 0.90 {
			put("shore_marram_a", surface, 78)
		} else {
			put("shore_marram_b", surface, 78)
		}
	}
	return out
}

// shoreNear is how far the nearest still water of the same level is from
// a column, 1 or 2 blocks, or 0 for none.
func shoreNear(w *world.World, x, y, z int) int {
	for reach := 1; reach <= 2; reach++ {
		for _, o := range shoreSides {
			if at := w.At(x+o[0]*reach, y, z+o[1]*reach); at == world.Water {
				return reach
			}
		}
	}
	return 0
}

// shoreStep reports whether the land steps up beside a column.
func shoreStep(w *world.World, x, y, z int) bool {
	for _, o := range shoreSides {
		if b := w.At(x+o[0], y+1, z+o[1]); b == world.Grass || b == world.Sand {
			return true
		}
	}
	return false
}

// shoreAllWater and shoreLevel report whether the eight columns round one
// are still water at its level, and level ground of its kind.
func shoreAllWater(w *world.World, x, y, z int) bool { return shoreRound(w, x, y, z, world.Water) }
func shoreLevel(w *world.World, x, y, z int) bool    { return shoreRound(w, x, y, z, w.At(x, y, z)) }

func shoreRound(w *world.World, x, y, z int, b world.BlockID) bool {
	for dz := -1; dz <= 1; dz++ {
		for dx := -1; dx <= 1; dx++ {
			if w.At(x+dx, y, z+dz) != b || w.At(x+dx, y+1, z+dz) != world.Air {
				return false
			}
		}
	}
	return true
}

// shoreSet is what somebody left on a beach: one set a patch at most.
type shoreSet struct {
	x, z   int // the bank
	pieces []coverPiece
}

// shoreSetOf finds the set of a patch, or nil. It is on open beach, on a
// bank with two level columns behind it and still water three out, at the
// bank that comes first by its chance.
func shoreSetOf(w *world.World, grows func(x, z int) bool, at [2]int) *shoreSet {
	best := float32(math.Inf(1))
	banks := 0
	var bx, by, bz, side int
	for z := at[1] * propSpan; z < (at[1]+1)*propSpan; z++ {
		for x := at[0] * propSpan; x < (at[0]+1)*propSpan; x++ {
			if shoreBayAt(x, z) != shoreBeach {
				continue
			}
			y, b, ok := shoreTop(w, x, z)
			if !ok || b != world.Sand || shoreNear(w, x, y, z) != 1 {
				continue
			}
			banks++
			r := chance(x, z, 67)
			if r >= best || grows != nil && !grows(x, z) {
				continue
			}
			for i, o := range shoreSides {
				if shoreSetFits(w, x, y, z, o) {
					best, bx, by, bz, side = r, x, y, z, i
					break
				}
			}
		}
	}
	if banks < 6 || math.IsInf(float64(best), 1) {
		return nil
	}
	const n = detail.Voxels
	o := shoreSides[side]
	surface := (by + 1) * n
	// spot gives a voxel out blocks towards the water from the middle of
	// the bank and along blocks to its side, in sixteenths.
	spot := func(out, along, vy int) [3]int {
		return [3]int{bx*n + n/2 + o[0]*out + o[1]*along, surface + vy, bz*n + n/2 + o[1]*out + o[0]*along}
	}
	turnTo := [4]int{0, 2, 1, 3}[side] // the rod's line runs east at turn 0
	set := &shoreSet{x: bx, z: bz}
	switch int(chance(bx, bz, 68)*3) % 3 {
	case 0: // somebody fishes here
		set.pieces = []coverPiece{
			{"road_rod", spot(-2, 0, 15), turnTo},
			{"shore_seat", spot(-n, 0, 0), turnTo},
			{"shore_creel", spot(-n, n, 0), turnTo},
		}
	case 1: // two boats, one sailing and one pulled up
		set.pieces = []coverPiece{
			{"shore_boat", spot(n+6, 5, -1), side},
			{"shore_boat", spot(-n+4, -3, 0), side + 1},
			{"shore_shells", spot(-n, 12, 0), 0},
		}
	default: // a place to stop
		set.pieces = []coverPiece{
			{"shore_seat", spot(-n, 0, 0), 0},
			{"shore_shells", spot(-2, 4, 0), 1},
			{"shore_stones_a", spot(-n-2, n, 0), 2},
		}
	}
	return set
}

func shoreSetFits(w *world.World, x, y, z int, o [2]int) bool {
	for along := -1; along <= 1; along++ {
		for out := -2; out <= 3; out++ {
			px, pz := x+o[0]*out+o[1]*along, z+o[1]*out+o[0]*along
			b, over := w.At(px, y, pz), w.At(px, y+1, pz)
			want := world.Sand
			if out > 0 {
				want = world.Water
			}
			// A step of sand behind is a beach too, but nothing stands on
			// it: the set needs its floor level.
			if over != world.Air || b != want && !(out == -2 && b == world.Grass) {
				return false
			}
		}
	}
	return true
}

// shoreClears reports whether a column is so near a set that nothing else
// stands in it.
func (t *shoreSet) shoreClears(x, z int) bool {
	return t != nil && abs(x-t.x) <= 2 && abs(z-t.z) <= 2
}

// coverShore sculpts the shore of one column.
func coverShore(s *coverSculpt, x, z int) {
	if !s.setSet {
		s.setSet = true
		if s.quality != detail.Low {
			s.set = shoreSetOf(s.w, s.grows, s.at)
		}
	}
	lit := false
	light := func() {
		if lit {
			return
		}
		lit = true
		y, _, _ := shoreTop(s.w, x, z)
		s.lit(x, y, z)
	}
	if t := s.set; t != nil && x == t.x && z == t.z {
		light()
		for _, p := range t.pieces {
			s.piece(p)
		}
	}
	for _, p := range shoreAt(s.w, x, z, s.quality == detail.Low) {
		if s.set.shoreClears(x, z) && !strings.HasPrefix(p.name, "shore_shoal") && !strings.HasPrefix(p.name, "shore_weed") {
			continue
		}
		if !s.fine && strings.HasPrefix(p.name, "shore_weed") {
			continue // from there it is a darker patch of water
		}
		if !s.fine && strings.HasPrefix(p.name, "shore_marram") && chance(x, z, 69) < 0.5 {
			continue
		}
		light()
		s.piece(p)
	}
}
