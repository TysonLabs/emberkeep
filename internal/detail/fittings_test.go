package detail

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Every fitting's piece is one the game has, no larger than its faces'
// limit, and fills exactly the box the catalogue says, however it is turned
// and mirrored: the ghost, the pick and the picture agree. Turning and
// mirroring the block it is in moves every voxel as it moves a small cube.
func TestAFittingIsDrawnWhereTheCatalogueSaysItIs(t *testing.T) {
	c, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	home := [3]int{50, 60, 70}
	for i := range c.All() {
		s := &c.All()[i]
		p := lib.Piece(s.Piece)
		if p == nil {
			t.Errorf("there is no piece %s", s.Piece)
			continue
		}
		if p.Size != s.Size || p.Anchor != s.Anchor || p.Glows != (s.ID.Light() > 0) {
			t.Errorf("%s: %v about %v, the catalogue says %v about %v", s.Piece, p.Size, p.Anchor, s.Size, s.Anchor)
		}
		for turn := range uint8(4) {
			for _, mirror := range []bool{false, true} {
				f := world.Fitting{ID: s.ID, At: [3]uint8{3, 14, 9}, Turn: turn, Mirror: mirror}
				lo, hi := s.Box(home, f)
				at := FittingPlacement(s, home, f)
				corner := func(g world.Fitting, x, y, z int) [3]int {
					q := FittingPlacement(s, home, g)
					return q.Voxel(p.Anchor, x*(p.Size[0]-1), y*(p.Size[1]-1), z*(p.Size[2]-1))
				}
				gotLo, gotHi := at.Voxel(p.Anchor, 0, 0, 0), at.Voxel(p.Anchor, 0, 0, 0)
				for k := range 8 {
					x, y, z := k&1, k>>1&1, k>>2
					v := corner(f, x, y, z)
					in := func(v [3]int) (r [3]int) {
						for a := range v {
							r[a] = v[a] - home[a]*Voxels
						}
						return r
					}
					for a := range v {
						gotLo[a], gotHi[a] = min(gotLo[a], v[a]), max(gotHi[a], v[a])
					}
					v = in(v)
					if got, want := in(corner(f.Turned(1), x, y, z)), [3]int{Voxels - 1 - v[2], v[1], v[0]}; got != want {
						t.Fatalf("%s %+v turned: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
					if got, want := in(corner(f.Mirrored(0), x, y, z)), [3]int{Voxels - 1 - v[0], v[1], v[2]}; got != want {
						t.Fatalf("%s %+v mirrored on x: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
					if got, want := in(corner(f.Mirrored(2), x, y, z)), [3]int{v[0], v[1], Voxels - 1 - v[2]}; got != want {
						t.Fatalf("%s %+v mirrored on z: corner %d at %v, want %v", s.Piece, f, k, got, want)
					}
				}
				for a := range gotHi {
					gotHi[a]++
				}
				if gotLo != lo || gotHi != hi {
					t.Errorf("%s %+v fills %v to %v, the catalogue says %v to %v", s.Piece, f, gotLo, gotHi, lo, hi)
				}
			}
		}
	}
}

// The players' pieces need no recipe and no block, come after the recipes'
// own, whole at Full, at half fineness at Fine and not at all at Coarse, and
// FittingQuads says whose each quad is. A kind the game does not know is not
// drawn. The same world gives the same quads.
func TestTheCellsFittings(t *testing.T) {
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	w := new(world.World)
	lamp, sign := world.Fitting{ID: world.LitFitting, At: [3]uint8{4, 0, 4}}, world.Fitting{ID: 7, At: [3]uint8{8, 0, 8}, Turn: 1, Mirror: true}
	list := []Fitted{{[3]int{40, 40, 40}, lamp}, {[3]int{40, 40, 41}, sign}, {[3]int{33, 41, 33}, lamp}}
	for _, f := range list {
		w.AddFitting(f.Home[0], f.Home[1], f.Home[2], f.Fitting)
	}
	w.AddFitting(41, 40, 40, world.Fitting{ID: world.FittingEnd - 1})
	cell := CellOf(40, 40, 40)
	if got := FittingsIn(w, cell); !reflect.DeepEqual(got, list) {
		t.Fatalf("the cell has %+v", got)
	}
	for _, level := range []Level{Coarse, Fine, Full} {
		m := Build(w, Inputs{Pieces: lib}, cell, level) // no Set: detail is off
		if level == Coarse {
			if m.Quads() != 0 || len(m.Fittings) != 0 {
				t.Errorf("at Coarse there are %d quads", m.Quads())
			}
			continue
		}
		at := 0
		for i, q := range m.Fittings {
			alone, items := MeshFittings(lib, FlatLight{}, cell, list[i:i+1], level == Fine)
			if q.Fitted != list[i] || q.From != at || q.N != len(alone) || items[0].N != q.N || q.N == 0 || !reflect.DeepEqual(alone, m.Pieces[q.From:q.From+q.N]) {
				t.Errorf("%v: fitting %d is %+v, alone it has %d quads", level, i, q, len(alone))
			}
			at += q.N
		}
		if at != len(m.Pieces) || len(m.Fittings) != len(list) || m.Missing != 0 || len(m.Shell) != 0 {
			t.Errorf("%v: %d of %d quads are somebody's, %d missing", level, at, len(m.Pieces), m.Missing)
		}
		if !reflect.DeepEqual(m, Build(w, Inputs{Pieces: lib}, cell, level)) {
			t.Errorf("%v: another mesh of the same world", level)
		}
		// Each part alone is that part of the whole.
		in := Inputs{Pieces: lib, Set: NewSetOf(map[world.BlockID]Recipe{world.Planks: posted{}})}
		w.Set(36, 40, 36, world.Planks)
		whole := Build(w, in, cell, level)
		one := func(p Parts) *CellMesh {
			return BuildChunk(t.Context(), w, in, cell.Chunk(), []Job{{cell, level, p}})[0]
		}
		own, theirs := one(PartPlaced), one(PartFittings)
		if len(own.Pieces) == 0 || len(own.Fittings) != 0 || len(theirs.Fittings) != len(list) || len(theirs.Shell) != 0 || !reflect.DeepEqual(append(own.Pieces, theirs.Pieces...), whole.Pieces) {
			t.Errorf("%v: %d quads of the recipe and %d of the player, %d together", level, len(own.Pieces), len(theirs.Pieces), len(whole.Pieces))
		}
		if whole.Fittings[0].From != len(own.Pieces) {
			t.Errorf("%v: the player's begin at %d, want %d", level, whole.Fittings[0].From, len(own.Pieces))
		}
		w.Set(36, 40, 36, world.Air)
	}
}

// posted is a recipe that puts a lantern on each block.
type posted struct{}

func (posted) Name() string         { return "test_posted" }
func (posted) Claims(*Context) bool { return true }
func (posted) Dress(_ *Context, out *Block) {
	out.Grid.Fill(Stone)
	out.Place("house_lantern", 8, 16, 8, 0, false)
}

// The face budget of a plot: with its 4,096 fittings, of all kinds alike, at
// half fineness it is within the quads of Medium. Near by the client's own
// budget holds (Policy.MaxQuads).
func TestAPlotsFittingsAreWithinTheirFaces(t *testing.T) {
	kinds, err := fitting.Shipped()
	if err != nil {
		t.Fatal(err)
	}
	lib, err := ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	whole, half, most := 0, 0, 0
	for i := range kinds.All() {
		p := lib.Piece(kinds.All()[i].Piece)
		whole += len(p.Quads(false))
		half += len(p.Quads(true))
		most = max(most, len(p.Quads(false)))
	}
	n := len(kinds.All())
	const plot = 4096 // build.MaxPlotFittings
	t.Logf("%d kinds: %d quads each whole (%d at most), %d at half fineness; a full plot is %d and %d", n, whole/n, most, half/n, whole*plot/n, half*plot/n)
	if got := half * plot / n; got > PolicyFor(Medium).MaxQuads {
		t.Errorf("a full plot at half fineness is %d quads", got)
	}
}
