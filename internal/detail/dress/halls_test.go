package dress

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// hallsWorld is one world the halls dress, with detail's inputs for it.
type hallsWorld struct {
	name string
	w    *world.World
	in   detail.Inputs
	h    *halls
	lay  *dungeon.Layout // nil for the grounds
}

var hallsServer = sync.OnceValues(func() (*world.World, error) {
	s, err := server.New(server.Config{})
	if err != nil {
		return nil, err
	}
	return s.Grounds(), nil
})

// hallsDungeons gives the three dungeons and the end one.
func hallsDungeons() []*dungeon.Dungeon {
	b := dungeon.Built()
	return append(slices.Clone(b.Dungeons), &b.End.Dungeon)
}

// hallsRun lays a run out and enters it as the game does.
func hallsRun(t testing.TB, d *dungeon.Dungeon, seed uint64) hallsWorld {
	t.Helper()
	lay := dungeon.Build(d, seed)
	return hallsEnter(t, fmt.Sprintf("%s, seed %d", d.Look, seed), lay.World, detail.RealmDungeon, lay)
}

func hallsEnter(t testing.TB, name string, w *world.World, realm detail.Realm, lay *dungeon.Layout) hallsWorld {
	t.Helper()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	set := detail.NewSetFor(realm, w, nil)
	for _, p := range set.Places() {
		if h, ok := p.(*halls); ok {
			return hallsWorld{name, w, detail.Inputs{Set: set, Pieces: lib}, h, lay}
		}
	}
	t.Fatalf("%s: the halls have no place in it", name)
	return hallsWorld{}
}

func hallsArenaWorld(t testing.TB) hallsWorld {
	t.Helper()
	w, err := hallsServer()
	if err != nil {
		t.Fatal(err)
	}
	return hallsEnter(t, "the grounds", w, detail.RealmGrounds, nil)
}

// hallsAll gives every world the halls dress, one run of each dungeon.
func hallsAll(t testing.TB, seed uint64) []hallsWorld {
	t.Helper()
	out := []hallsWorld{hallsArenaWorld(t)}
	for _, d := range hallsDungeons() {
		out = append(out, hallsRun(t, d, seed))
	}
	return out
}

// hallsBlock is one block a recipe dresses, with what it is dressed as.
type hallsBlock struct {
	x, y, z int
	b       world.BlockID
	out     *detail.Block
}

func (v hallsWorld) dressed() []hallsBlock {
	var out []hallsBlock
	lo, hi := v.h.Bounds()
	for y := lo[1]; y < hi[1]; y++ {
		for z := lo[2]; z < hi[2]; z++ {
			for x := lo[0]; x < hi[0]; x++ {
				if r, c := v.in.Set.For(v.w, x, y, z); r != nil {
					b := detail.NewBlock(x, y, z)
					r.Dress(c, b)
					out = append(out, hallsBlock{x, y, z, c.Block, b})
				}
			}
		}
	}
	return out
}

// hallsVoxels calls f with every voxel of every piece in the world, on
// the world's grid.
func (v hallsWorld) voxels(t testing.TB, f func(piece string, at [3]int)) (pieces int) {
	t.Helper()
	for _, b := range v.dressed() {
		for _, pl := range b.out.Places() {
			p := v.in.Pieces.Piece(pl.Piece)
			if p == nil {
				t.Errorf("%s: %q is not in data/pieces", v.name, pl.Piece)
				continue
			}
			pieces++
			for y := range p.Size[1] {
				for z := range p.Size[2] {
					for x := range p.Size[0] {
						if p.At(x, y, z) != detail.Empty {
							f(pl.Piece, pl.Voxel(p.Anchor, x, y, z))
						}
					}
				}
			}
		}
	}
	return pieces
}

// TestHallsReadTheRooms: the rooms and the look read from a run's blocks
// are the layout's own, for every dungeon and many seeds; and a world
// that is no dungeon has no halls.
func TestHallsReadTheRooms(t *testing.T) {
	for _, d := range hallsDungeons() {
		for seed := range uint64(20) {
			lay := dungeon.Build(d, seed)
			h := hallsRead(lay.World)
			if h == nil || h.look != d.Look || len(h.rooms) != len(lay.Rooms) {
				t.Fatalf("%s, seed %d: read %+v, want the look %q and %d rooms", d.Look, seed, h, d.Look, len(lay.Rooms))
			}
			for i, p := range lay.Rooms {
				want := hallsRoom{int(p.Lo[0]), int(p.Hi[0]), int(p.Lo[1]), int(p.Hi[1])}
				if h.rooms[i] != want {
					t.Errorf("%s, seed %d: room %d is %v, want %v", d.Look, seed, i, h.rooms[i], want)
				}
			}
			// Doors open while keepers are inside, and one may come back
			// into such a run: the place is the same.
			for _, p := range lay.Rooms {
				for _, b := range p.Door {
					lay.World.Set(b[0], b[1], b[2], world.Air)
				}
			}
			if again := hallsRead(lay.World); !reflect.DeepEqual(h, again) {
				t.Errorf("%s, seed %d: with its doors open the rooms are read otherwise", d.Look, seed)
			}
		}
	}
	if h := hallsRead(new(world.World)); h != nil {
		t.Errorf("an empty world has the halls %+v", h)
	}
}

// TestTheHallsKnowTheGrounds: the ring the recipe has is the server's.
func TestTheHallsKnowTheGrounds(t *testing.T) {
	v := hallsArenaWorld(t)
	lo, hi := v.h.Bounds()
	bricks := 0
	for x := lo[0] - 4; x < hi[0]+4; x++ {
		for z := lo[2] - 4; z < hi[2]+4; z++ {
			for y := range 20 {
				if v.w.At(x, y, z) != world.Brick {
					continue
				}
				bricks++
				if x < lo[0] || x >= hi[0] || y < v.h.foot || y >= hi[1] || z < lo[2] || z >= hi[2] {
					t.Fatalf("a brick of the wall at %d, %d, %d is outside the place", x, y, z)
				}
			}
		}
	}
	if bricks == 0 || v.w.At(hallsMid, hallsGroundFoot-1, hallsMid) != world.Sand || v.w.At(hallsMid, hallsGroundFoot, hallsMid) != world.Air {
		t.Errorf("the grounds are not where the halls have them (%d bricks)", bricks)
	}
	placed := map[string]int{}
	for _, b := range v.dressed() {
		for _, p := range b.out.Places() {
			placed[p.Piece]++
		}
	}
	want := map[string]int{}
	for _, s := range hallsArena {
		want[s.piece]++
	}
	if !reflect.DeepEqual(placed, want) {
		t.Errorf("the grounds have %v, want all of the table: %v", placed, want)
	}
}

// TestHallsAreTheSameEveryTime: two builds of every cell are equal, and
// so is a second reading of the world.
func TestHallsAreTheSameEveryTime(t *testing.T) {
	for _, v := range hallsAll(t, 1) {
		again := hallsEnter(t, v.name, v.w, map[bool]detail.Realm{true: detail.RealmGrounds, false: detail.RealmDungeon}[v.lay == nil], v.lay)
		lo, hi := v.h.Bounds()
		for _, c := range cellsOf(lo, hi) {
			if a, b := detail.Build(v.w, v.in, c, detail.Full), detail.Build(v.w, again.in, c, detail.Full); !reflect.DeepEqual(a, b) {
				t.Errorf("%s: two builds of the cell %v differ", v.name, c)
			}
		}
	}
}

// The most quads the halls may hold, in the tests' one even light. There
// is one such world at a time and the land's detail is freed on the way
// in, so nobody shares with it; it is held to a small part of Low's
// limit all the same, since the same laptop draws a fight in it.
const (
	hallsMostDungeon = 64_000
	hallsMostGrounds = 16_000
	hallsMostCell    = 8_000
)

// TestHallsHoldTheBudget: the quads a client holds from where a keeper
// comes into each room, at each quality.
func TestHallsHoldTheBudget(t *testing.T) {
	all := hallsAll(t, 1)
	for seed := uint64(2); seed <= 5; seed++ {
		all = append(all, hallsAll(t, seed)[1:]...)
	}
	for _, v := range all {
		lo, hi := v.h.Bounds()
		cells := cellsOf([3]int{lo[0] - 1, lo[1], lo[2] - 1}, [3]int{hi[0] + 1, hi[1] + 3, hi[2] + 1})
		type built struct {
			c detail.Cell
			l detail.Level
		}
		made := map[built]*detail.CellMesh{}
		eyes := [][3]float64{{hallsMid + 0.5, 10, hallsMid - 7.5}, {hallsMid + 0.5, 10, hallsMid + 0.5}}
		most := hallsMostGrounds
		if v.lay != nil {
			most, eyes = hallsMostDungeon, nil
			for _, r := range v.lay.Rooms {
				eyes = append(eyes, r.Entry)
			}
		}
		for _, q := range []detail.Quality{detail.Low, detail.Medium, detail.High, detail.Ultra} {
			policy := detail.PolicyFor(q)
			worst, worstCell := 0, 0
			for _, eye := range eyes {
				held := 0
				for _, c := range cells {
					l := policy.LevelAt(c.Distance(eye), detail.Plain)
					if l == detail.Plain {
						continue
					}
					k := built{c, l}
					m := made[k]
					if m == nil {
						m = detail.Build(v.w, v.in, c, l)
						made[k] = m
						if m.Missing != 0 {
							t.Errorf("%s: %d pieces are not in data/pieces", v.name, m.Missing)
						}
					}
					held += m.Quads()
					worstCell = max(worstCell, m.Quads())
				}
				worst = max(worst, held)
			}
			t.Logf("%-22s %-6v %6d quads held at most, %.1f%% of %d; the fullest cell %d", v.name, q, worst, 100*float64(worst)/float64(policy.MaxQuads), policy.MaxQuads, worstCell)
			if worst > most || worstCell > hallsMostCell {
				t.Errorf("%s at %v: %d quads (at most %d), one cell %d (at most %d)", v.name, q, worst, most, worstCell, hallsMostCell)
			}
		}
		quads, faces := 0, 0
		for k, m := range made {
			if k.l == detail.Full {
				quads, faces = quads+len(m.Shell), faces+m.Faces
			}
		}
		if mean := float64(quads) / float64(faces); mean > float64(detail.ShellBudget[detail.Fine]) {
			t.Errorf("%s: %.1f quads a side in the shell, at most %d", v.name, mean, detail.ShellBudget[detail.Fine])
		} else {
			t.Logf("%-22s %.1f quads a side in the shell", v.name, mean)
		}
	}
}

// TestTheFightFloorIsFlat: a dressed floor is whole, up to its top; and
// every piece keeps off the floor. Under the height of a head's reach it
// is within three voxels of a wall, and higher within fourteen, but what
// hangs from a roof; only lily pads and a boat are lower, on water.
func TestTheFightFloorIsFlat(t *testing.T) {
	for _, v := range hallsAll(t, 3) {
		floors := 0
		for _, b := range v.dressed() {
			if b.y != v.h.foot-1 {
				continue
			}
			floors++
			if b.out.Grid.Count() != detail.Cubes*detail.Cubes*detail.Cubes || len(b.out.Places()) != 0 {
				t.Fatalf("%s: the floor at %d, %d has a gap or a piece", v.name, b.x, b.z)
			}
		}
		if (floors == 0) != (v.lay == nil) {
			t.Errorf("%s: %d blocks of its floor are dressed", v.name, floors)
		}
		const n = detail.Voxels
		solid := func(x, y, z int) bool { return v.w.Covers(fdiv(x, n), fdiv(y, n), fdiv(z, n)) }
		bad := map[string]bool{}
		v.voxels(t, func(piece string, at [3]int) {
			up := at[1] - v.h.foot*n
			if v.lay == nil && up >= hallsGroundTall*n || bad[piece] {
				return // on the wall's top
			}
			if strings.HasPrefix(piece, "shore_") {
				if v.w.At(fdiv(at[0], n), v.h.foot-1, fdiv(at[2], n)) != world.Water {
					bad[piece] = true
					t.Errorf("%s: %s is not on water at %v", v.name, piece, at)
				}
				return
			}
			most := 3
			switch {
			case strings.HasSuffix(piece, "_nook"):
				most = 13 // a nook is a block deep
			case piece == "great_hall_onion_string":
				most = 14
				if up < 3*n {
					bad[piece] = true
					t.Errorf("%s: %s hangs down to %d voxels over the floor", v.name, piece, up)
				}
			case up >= 9*n/2:
				most = 14
				if piece == "halls_basket" || piece == "trees_root_drop" {
					return
				}
			}
			near := false
			for d := 1; d <= most && !near; d++ {
				near = solid(at[0]+d, at[1], at[2]) || solid(at[0]-d, at[1], at[2]) || solid(at[0], at[1], at[2]+d) || solid(at[0], at[1], at[2]-d)
			}
			if !near {
				bad[piece] = true
				t.Errorf("%s: %s is farther than %d voxels from a wall, %d over the floor", v.name, piece, most, up)
			}
		})
	}
}

// TestTheFloorIsQuiet: the tones of one floor are close to each other, so
// the wash of a warning reads over them; stone's joints a little less.
func TestTheFloorIsQuiet(t *testing.T) {
	far := func(a, b detail.Material) int {
		m, x, y := 0, a.Def().RGB, b.Def().RGB
		for i := range x {
			m = max(m, iabs(int(x[i])-int(y[i])))
		}
		return m
	}
	for name, tones := range map[string][]detail.Material{"turf": hallsTurf[:], "mud": hallsMud[:], "flags": hallsFlag[:], "path": hallsPath[:]} {
		for _, a := range tones {
			for _, b := range tones {
				if d := far(a, b); d > 15 {
					t.Errorf("%s: two tones are %d apart, want at most 15", name, d)
				}
			}
			if name == "flags" && far(a, hallsFlagGap) > 28 {
				t.Errorf("a flagstone's joint is %d from it, want at most 28", far(a, hallsFlagGap))
			}
		}
	}
}

// TestNoWarningColourInTheHalls: no colour of a shell, and none of a
// piece that hangs where bodies are, is near the orange of an enemy's
// warning or the gold of a friend's shape.
func TestNoWarningColourInTheHalls(t *testing.T) {
	warns := func(c [3]uint8) bool {
		r, g, b := float64(c[0])/255, float64(c[1])/255, float64(c[2])/255
		hi, lo := max(r, g, b), min(r, g, b)
		if hi < 0.82 || (hi-lo)/hi < 0.65 || hi != r {
			return false
		}
		hue := math.Mod(60*(g-b)/(hi-lo)+360, 360)
		return hue >= 10 && hue <= 50
	}
	if !warns([3]uint8{0xFF, 0x8A, 0x24}) || !warns([3]uint8{0xD9, 0xA4, 0x41}) {
		t.Fatal("the check does not know a warning's own colour")
	}
	for _, v := range hallsAll(t, 2) {
		mats := map[detail.Material]string{}
		for _, b := range v.dressed() {
			for y := range detail.Cubes {
				for z := range detail.Cubes {
					for x := range detail.Cubes {
						mats[b.out.Grid.At(x, y, z)] = "the shell"
					}
				}
			}
			for _, pl := range b.out.Places() {
				p := v.in.Pieces.Piece(pl.Piece)
				for y := range p.Size[1] {
					for z := range p.Size[2] {
						for x := range p.Size[0] {
							if pl.Voxel(p.Anchor, x, y, z)[1] < v.h.foot*16+72 {
								mats[p.At(x, y, z)] = pl.Piece
							}
						}
					}
				}
			}
		}
		for m, who := range mats {
			if m != detail.Empty && warns(m.Def().RGB) {
				t.Errorf("%s: %s has %v, a warning's colour", v.name, who, m.Def())
			}
		}
	}
}

// TestTheGroundsFloorIsNotDressed: hits carve it all the time, so sand
// and stone stay today's drawing, whoever registers a recipe for them.
func TestTheGroundsFloorIsNotDressed(t *testing.T) {
	v := hallsArenaWorld(t)
	place := v.in.Set.Places()[0]
	set := detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Sand: stone{}, world.Stone: stone{}, world.Brick: stone{}}, place)
	n := 0
	for x := hallsMid - hallsOuter; x <= hallsMid+hallsOuter; x++ {
		for z := hallsMid - hallsOuter; z <= hallsMid+hallsOuter; z++ {
			if b := v.w.At(x, hallsGroundFoot-1, z); b == world.Sand || b == world.Stone {
				n++
				if r, _ := set.For(v.w, x, hallsGroundFoot-1, z); r != nil {
					t.Fatalf("the %v of the floor at %d, %d is dressed by %q", b, x, z, r.Name())
				}
			}
		}
	}
	if n < 1000 {
		t.Errorf("the floor has only %d blocks", n)
	}
}

// TestAnOpenedDoorIsClear: a shut door is dressed as one; open, nothing
// is in it, no piece reaches it from either side, and the sides of the
// wall it leaves are dressed.
func TestAnOpenedDoorIsClear(t *testing.T) {
	for _, v := range hallsAll(t, 4)[1:] {
		inDoor := func(at [3]int) bool {
			for _, r := range v.lay.Rooms {
				for _, b := range r.Door {
					// The doorway, and a body's width before and behind it.
					x, y, z := fdiv(at[0], 16), fdiv(at[1], 16), fdiv(at[2], 16)
					if x == b[0] && y == b[1] && z >= b[2]-1 && z <= b[2]+1 {
						return true
					}
				}
			}
			return false
		}
		check := func(when string) {
			v.voxels(t, func(piece string, at [3]int) {
				if inDoor(at) {
					t.Fatalf("%s, %s: %s has a voxel in a doorway, at %v", v.name, when, piece, at)
				}
			})
		}
		check("shut")
		for _, r := range v.lay.Rooms {
			for _, b := range r.Door {
				if got, _ := v.in.Set.For(v.w, b[0], b[1], b[2]); got == nil {
					t.Errorf("%s: the shut door at %v is not dressed", v.name, b)
				}
				v.w.Set(b[0], b[1], b[2], world.Air)
			}
		}
		check("open")
		for _, r := range v.lay.Rooms[:len(v.lay.Rooms)-1] {
			z := int(r.Hi[1])
			for _, b := range [][3]int{{dungeon.MidX - 2, dungeon.Floor + 1, z}, {dungeon.MidX + 2, dungeon.Floor + 1, z}, {dungeon.MidX, dungeon.Floor + dungeon.DoorTall, z}, {dungeon.MidX, dungeon.Floor - 1, z}} {
				if got, _ := v.in.Set.For(v.w, b[0], b[1], b[2]); got == nil {
					t.Errorf("%s: the %v at %v, beside an open doorway, is not dressed", v.name, v.w.At(b[0], b[1], b[2]), b)
				}
			}
		}
	}
}

// TestPiecesKeepOffTheProps: no piece is where the server has a prop,
// but the trellis, which is flat on the wall behind its pane.
func TestPiecesKeepOffTheProps(t *testing.T) {
	size := map[dungeon.PropKind][3]float64{ // half its width across and along the wall, and its height
		dungeon.Pane: {0.1, 1.3, 3}, dungeon.Lantern: {0.35, 0.35, 0.7}, dungeon.Chest: {0.6, 0.6, 1.1}, dungeon.Glowcap: {0.3, 0.3, 0.6}, dungeon.Flower: {0.3, 0.3, 0.7},
	}
	for seed := range uint64(4) {
		for _, v := range hallsAll(t, seed)[1:] {
			v.voxels(t, func(piece string, at [3]int) {
				p := [3]float64{(float64(at[0]) + 0.5) / 16, (float64(at[1]) + 0.5) / 16, (float64(at[2]) + 0.5) / 16}
				for _, q := range v.lay.Props {
					s, ok := size[q.Kind]
					if !ok || q.Kind == dungeon.Pane && math.Abs(math.Sin(q.Yaw)) > 0.5 {
						continue // a cold frame stands in a bed, far from every wall
					}
					if math.Abs(p[0]-q.Pos[0]) < s[0] && math.Abs(p[2]-q.Pos[2]) < s[1] && p[1] >= q.Pos[1] && p[1] < q.Pos[1]+s[2] {
						t.Fatalf("%s: %s is in the prop %d at %v", v.name, piece, q.Kind, q.Pos)
					}
				}
			})
		}
	}
}

// TestHallsColoursMatchTheTiles: the mean colour of a room's wall, of
// each block type, is near its tile's, so nothing jumps where a cell of
// detail is made.
func TestHallsColoursMatchTheTiles(t *testing.T) {
	type sum struct{ r, g, b, n float64 }
	sums := map[string]*sum{}
	for _, v := range hallsAll(t, 5) {
		for _, b := range v.dressed() {
			if v.lay != nil && v.h.doorway(b.x, b.y, b.z) || v.h.between(b.z) || b.y == v.h.foot-1 {
				continue // a door and its frame are meant to differ
			}
			if b.b == world.Leaves && v.h.look != dungeon.Garden {
				continue // elsewhere their edges are the boards' and the stones'
			}
			key := fmt.Sprintf("%v", b.b)
			s := sums[key]
			if s == nil {
				s = &sum{}
				sums[key] = s
			}
			for _, side := range walls {
				n := detail.Sides[side].Normal
				if v.w.Covers(b.x+n[0], b.y, b.z+n[2]) || v.lay != nil && v.h.inside(b.x+n[0], b.y, b.z+n[2]) < 0 {
					continue
				}
				for u := range detail.Cubes {
					for w := range detail.Cubes {
						m := detail.Empty
						for d := 0; m == detail.Empty && d < detail.Cubes; d++ {
							x, y, z := face(side, u, w, d)
							m = b.out.Grid.At(x, y, z)
						}
						c := m.Def().RGB
						*s = sum{s.r + float64(c[0]), s.g + float64(c[1]), s.b + float64(c[2]), s.n + 1}
					}
				}
			}
		}
	}
	for _, b := range []world.BlockID{world.Stone, world.Brick, world.Log, world.Planks, world.Dirt, world.Leaves} {
		s := sums[fmt.Sprintf("%v", b)]
		if s == nil || s.n == 0 {
			t.Errorf("no %v was seen", b)
			continue
		}
		want := atlas.Average(b.Tile(world.Face(0)))
		got := [3]float64{s.r / s.n, s.g / s.n, s.b / s.n}
		t.Logf("%-8v %.0f, the tile %v", b, got, want)
		for i, w := range [3]uint8{want.R, want.G, want.B} {
			if math.Abs(got[i]-float64(w)) > 20 {
				t.Errorf("%v: the mean colour is %.0f, the tile's %v: more than 20 apart", b, got, want)
				break
			}
		}
	}
}

// TestAnEditedBlockOfTheHallsIsPlain: a block that has lost a piece, or
// that is no longer of a type the halls are built from, is drawn as
// today, and what hung on it is gone.
func TestAnEditedBlockOfTheHallsIsPlain(t *testing.T) {
	for _, v := range hallsAll(t, 6) {
		i := slices.IndexFunc(v.dressed(), func(b hallsBlock) bool { return len(b.out.Places()) > 0 })
		if i < 0 {
			t.Fatalf("%s: nothing is placed", v.name)
		}
		b := v.dressed()[i]
		part := v.w.PartAt(b.x, b.y, b.z)
		if part != nil {
			t.Fatal("the block had already lost a piece")
		}
		v.w.Carve(b.x, b.y, b.z, func(x, y, z int) bool { return x+y+z == 0 })
		if r, _ := v.in.Set.For(v.w, b.x, b.y, b.z); r != nil {
			t.Errorf("%s: a chipped block is dressed by %q", v.name, r.Name())
		}
		v.w.Set(b.x, b.y, b.z, world.KeepStone)
		if r, _ := v.in.Set.For(v.w, b.x, b.y, b.z); r != nil {
			t.Errorf("%s: a block of another type is dressed by %q", v.name, r.Name())
		}
		v.w.Set(b.x, b.y, b.z, b.b)
		if r, _ := v.in.Set.For(v.w, b.x, b.y, b.z); r == nil {
			t.Errorf("%s: the block put back is not dressed", v.name)
		}
	}
}

// TestHallsKeepToTheSolidShape: rules 3 and 4 of docs/detail.md, over
// every block of the halls: cubes go only from the outermost layer of a
// side that shows, and no piece is in solid matter.
func TestHallsKeepToTheSolidShape(t *testing.T) {
	for _, v := range hallsAll(t, 7) {
		lo, hi := v.h.Bounds()
		blocks, voxels := 0, 0
		for _, c := range cellsOf(lo, hi) {
			b, _, n := checkDepth(t, v.w, v.in, c, nil)
			blocks, voxels = blocks+b, voxels+n
		}
		t.Logf("%-22s %d blocks, %d voxels of pieces", v.name, blocks, voxels)
	}
}

// TestTheGardenWakesUp: each room of the garden has more blossom than
// the one before, from buds alone to full flowers alone.
func TestTheGardenWakesUp(t *testing.T) {
	for _, v := range hallsAll(t, 1) {
		if v.h.look != dungeon.Garden {
			continue
		}
		kinds := make([]map[string]int, len(v.h.rooms))
		shares := make([]float64, len(v.h.rooms))
		for i, r := range v.h.rooms {
			kinds[i] = map[string]int{}
			for _, b := range v.dressed() {
				if b.z < r.z0 || b.z >= r.z1 {
					continue
				}
				for _, p := range b.out.Places() {
					if strings.HasPrefix(p.Piece, "halls_blossom") {
						kinds[i][p.Piece]++
						shares[i] += 1 / float64(r.z1-r.z0)
					}
				}
			}
		}
		t.Log(kinds)
		last := len(kinds) - 1
		if len(kinds[0]) != 1 || kinds[0]["halls_blossom_bud"] == 0 || len(kinds[last]) != 1 || kinds[last]["halls_blossom_full"] == 0 {
			t.Errorf("the first room has %v and the last %v, want buds alone and full flowers alone", kinds[0], kinds[last])
		}
		for i := 1; i <= last; i++ {
			if shares[i] <= shares[i-1] {
				t.Errorf("room %d has %.1f blossoms a block of wall, the one before %.1f", i, shares[i], shares[i-1])
			}
		}
	}
}
