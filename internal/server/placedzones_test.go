package server

import (
	"bytes"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// serverOn is a server for one player whose world is that land.
func serverOn(t *testing.T, l worldgen.Land) *Server {
	t.Helper()
	s := newServer(t, 1)
	s.land = l
	s.world = madeLand(l)
	return s
}

// oldWorld loads a world of the size asked for that a build of that form
// saved: the whole land with no bog, and nobody in it.
func oldWorld(t *testing.T, form uint64, capacity int) *Server {
	t.Helper()
	n := serverOn(t, worldgen.New(7, 1)).Snapshot()
	n.form = form
	var buf bytes.Buffer
	if _, err := n.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	s, err := Load(&buf, capacity)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// bogBlock is whether a block is one only the bog has.
func bogBlock(b world.BlockID) bool { return b >= world.Peat && b <= world.LilyPad }

// savedAndGrown saves a server's world and loads it again.
func savedAndGrown(t *testing.T, s *Server, capacity int) *Server {
	t.Helper()
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	land, err := ReadLand(bytes.NewReader(buf.Bytes()))
	if err != nil || land != s.land {
		t.Errorf("ReadLand gives %+v, %v, not %+v", land, err, s.land)
	}
	again, err := Load(&buf, capacity)
	if err != nil {
		t.Fatal(err)
	}
	return again
}

// A world saved before the bog was in the game (#567) keeps the land it has,
// block for block, and has no bog: not in the land the server goes by, not in
// the Welcome, and not after it is saved again or grows.
func TestAWorldFromBeforeTheBogHasNone(t *testing.T) {
	t.Parallel()
	for _, capacity := range []int{0, 3} {
		s := oldWorld(t, 21, capacity)
		want := worldgen.New(7, max(capacity, 1))
		if s.land != want || s.land.Bog() != nil {
			t.Fatalf("room for %d: the land is %+v", capacity, s.land)
		}
		if !s.world.Same(madeLand(want)) {
			t.Errorf("room for %d: the blocks are not the land's without a bog", capacity)
		}
		if c := join(t, s, "Ann"); c.welcome.Zones != nil {
			t.Errorf("room for %d: the Welcome says %v", capacity, c.welcome.Zones)
		}
		if again := savedAndGrown(t, s, 0); again.land != want || again.UpgradedFrom() != 0 {
			t.Errorf("room for %d: saved again, the land is %+v", capacity, again.land)
		}
	}
}

// A world made now has all five zones where the world hex map has them, and says so.
func TestANewWorldSaysWhereItsZonesAre(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	// The one list of docs/world_hex_map.md, in the order of homeZones.
	want := []zonefile.Placing{
		{ID: "bubbling_bog", Hexes: [][2]int{{3, 1}, {4, 0}, {4, -1}}},
		{ID: "mossy_meadowlands", Hexes: [][2]int{{0, 1}, {-1, 1}, {-1, 2}}},
		{ID: "goblin_crags", Hexes: [][2]int{{-2, 1}, {-2, 0}, {-3, 1}}},
		{ID: "whispering_amberwood", Hexes: [][2]int{{1, -3}, {2, -3}, {1, -4}}},
		{ID: "dragons_mountain_keep", Hexes: [][2]int{{0, -5}}},
	}
	if !reflect.DeepEqual(join(t, s, "Ann").welcome.Zones, want) {
		t.Errorf("the Welcome does not say %v", want)
	}
	if again := savedAndGrown(t, s, 0); again.land != s.land || !again.world.Same(s.world) {
		t.Error("saved and loaded, the world is not the same")
	}
}

// A world keeps its bog where it was made when the zones file has it
// elsewhere, and when it grows: no block of the bog changes, and no player's
// land comes over it.
func TestAWorldKeepsItsBogWhereItWasMade(t *testing.T) {
	t.Parallel()
	at := []hexgrid.Hex{{Q: 1, R: 3}, {Q: 2, R: 2}} // not where the game has it
	s := serverOn(t, worldgen.New(7, 1).WithBog(at...))
	if again := savedAndGrown(t, s, 0); !slices.Equal(again.land.BogHexes(), at) || !again.world.Same(s.world) {
		t.Fatalf("the bog is on %v, and was made on %v", again.land.BogHexes(), at)
	}

	s = newServer(t, 1)
	grown := savedAndGrown(t, s, 6)
	if grown.land != worldgen.Fresh(7, 6) || !grown.world.Same(madeLand(worldgen.Fresh(7, 6))) {
		t.Errorf("grown, the land is %+v, or its blocks are not that land's", grown.land)
	}
	pass(s, 0.1)
	pass(grown, 0.1)
	if grown.packs == nil || len(grown.packs.pockets) != len(s.packs.pockets) {
		t.Error("the bog's sites are not the same after it grew")
	}
	bogs := 0
	n := world.ChunkSize
	for _, c := range s.world.StoredChunks() {
		for x := c[0] * n; x < (c[0]+1)*n; x++ {
			for z := c[2] * n; z < (c[2]+1)*n; z++ {
				if s.land.KindAt(x, z) != worldgen.Bog {
					continue
				}
				for y := c[1] * n; y < (c[1]+1)*n; y++ {
					b := s.world.At(x, y, z)
					if bogBlock(b) {
						bogs++
					}
					if got := grown.world.At(x, y, z); got != b {
						t.Fatalf("the bog's block at %d, %d, %d was %v and is %v", x, y, z, b, got)
					}
				}
			}
		}
	}
	if bogs == 0 {
		t.Error("the bog has none of its own blocks")
	}
}

// A file with zones that no world can have is refused, and not repaired.
func TestZonesNoWorldHasAreRefused(t *testing.T) {
	t.Parallel()
	later := hexgrid.Old.Place(9)
	small := serverOn(t, worldgen.New(7, 1))
	for what, all := range map[string][]zonefile.Placing{
		"a zone the game has not": {{ID: "dry_bog", Hexes: [][2]int{{2, 2}}}},
		"no hexagons":             {{ID: "bubbling_bog"}},
		"the zone twice":          {{ID: "bubbling_bog", Hexes: [][2]int{{2, 2}}}, {ID: "bubbling_bog", Hexes: [][2]int{{4, 0}}}},
		"the Heart":               {{ID: "bubbling_bog", Hexes: [][2]int{{0, 0}}}},
		"a later player's land":   {{ID: "bubbling_bog", Hexes: [][2]int{{later.Q, later.R}}}},
		"in two parts":            {{ID: "bubbling_bog", Hexes: [][2]int{{1, 3}, {4, -2}}}},
		"far away":                {{ID: "bubbling_bog", Hexes: [][2]int{{900, 900}}}},
	} {
		n := small.Snapshot()
		n.zones = all
		var buf bytes.Buffer
		if _, err := n.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(bytes.NewReader(buf.Bytes()), 0); !errors.Is(err, ErrSave) {
			t.Errorf("%s: loaded: %v", what, err)
		}
		if _, err := ReadLand(bytes.NewReader(buf.Bytes())); !errors.Is(err, ErrSave) {
			t.Errorf("%s: ReadLand: %v", what, err)
		}
	}
}
