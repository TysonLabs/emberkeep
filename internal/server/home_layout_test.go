package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// homeServer is newServer with the Home layout of the land (#549).
func homeServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: capacity, Armed: true, Layout: hexgrid.Home})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// homeGame makes the land as a game does: from the Welcome alone.
func homeGame(t *testing.T, w proto.Welcome) worldgen.Land {
	t.Helper()
	l, err := worldgen.Make(w.Seed, w.Players, hexgrid.Layout(w.Layout), w.KeepStage, w.Zones)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// A world with the Home layout says so in its Welcome, and keeps the layout,
// the Keep's stage and every block when it is saved, loaded, and grown.
func TestAHomeWorldKeepsItsLayout(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 2)
	s.land.KeepStage = 3
	ann := join(t, s, "Ann")
	if got := homeGame(t, ann.welcome); got != s.land {
		t.Fatalf("a game makes the land %+v, not %+v", got, s.land)
	}
	at := own(s, ann.who)
	s.Handle(ann.who, proto.Place{Cell: at, Size: 1, Block: world.Brick})
	if s.world.At(at[0], at[1], at[2]) != world.Brick {
		t.Fatal("Ann cannot build on her plot")
	}
	if again := savedAndGrown(t, s, 0); again.land != s.land || !again.world.Same(s.world) || again.UpgradedFrom() != 0 {
		t.Errorf("saved and loaded, the land is %+v, or its blocks are not the same", again.land)
	}
	want := worldgen.FreshHome(7, 5)
	want.KeepStage = 3
	grown := savedAndGrown(t, s, 5)
	blocks := want.Generate()
	blocks.Set(at[0], at[1], at[2], world.Brick)
	if grown.land != want || !grown.world.Same(blocks) {
		t.Errorf("grown for five, the land is %+v, or its blocks are not the new land's with Ann's brick", grown.land)
	}
	if got := homeGame(t, join(t, grown, "Eve").welcome); got != want {
		t.Errorf("the grown world's Welcome gives %+v", got)
	}
}

// New worlds and the worlds of every older form have the Old layout.
func TestOtherWorldsKeepTheOldLayout(t *testing.T) {
	t.Parallel()
	if l := newServer(t, 1).land; l != worldgen.Fresh(7, 1) || l.Layout != hexgrid.Old || l.KeepStage != 0 {
		t.Errorf("a new world's land is %+v", l)
	}
	s := oldWorld(t, 22, 0)
	if w := join(t, s, "Ann").welcome; s.land.Layout != hexgrid.Old || hexgrid.Layout(w.Layout) != hexgrid.Old || w.KeepStage != 0 {
		t.Errorf("a form 22 world is %+v, and its Welcome %+v", s.land, w)
	}
}

// A file with a layout or a stage this game does not know is refused, by the
// whole reader and by the quick one, and never read as another.
func TestAnUnknownLayoutIsRefused(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 1)
	for _, c := range []struct {
		layout hexgrid.Layout
		stage  uint8
	}{{hexgrid.Home + 1, 0}, {255, 0}, {hexgrid.Home, worldgen.MaxKeepStage + 1}, {hexgrid.Home, 255}, {hexgrid.Old, 1}} {
		n := s.Snapshot()
		n.layout, n.stage = c.layout, c.stage
		var buf bytes.Buffer
		if _, err := n.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		if _, err := ReadLand(bytes.NewReader(buf.Bytes())); !errors.Is(err, ErrSave) {
			t.Errorf("layout %d, stage %d: ReadLand says %v", c.layout, c.stage, err)
		}
		if _, err := Load(&buf, 0); !errors.Is(err, ErrSave) {
			t.Errorf("layout %d, stage %d: Load says %v", c.layout, c.stage, err)
		}
	}
	for _, layout := range []uint64{256, 257, 1 << 40} { // 256 is not 0
		if _, err := savedLand(7, 1, layout, 0, nil); err == nil {
			t.Errorf("the layout %d is taken for another", layout)
		}
	}
}

// Where the Keep would stand there is nothing of it: no wards, no chests, no
// arches, no rooms and no board, and a day goes by without them.
func TestAHomeWorldHasNoKeep(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 1)
	ann := join(t, s, "Ann")
	s.Handle(ann.who, proto.Travel{To: proto.Land})
	for range 200 {
		s.Tick(0.05)
	}
	s.makeWards()
	if len(s.keepWards) != 0 || len(s.keepChests) != 0 || len(s.land.KeepArches()) != 0 || len(s.land.KeepSecrets().Rooms) != 0 {
		t.Errorf("there are %d wards, %d chests and %d arches", len(s.keepWards), len(s.keepChests), len(s.land.KeepArches()))
	}
	if _, _, _, _, ok := s.land.KeepBoard(); ok {
		t.Error("there is a quest board")
	}
}

// A keeper can be saved in the wild, on land that is a plot of a grown world:
// they come back beside their own hearth, not in the ground of the new plot.
// One who stood where nothing changed comes back there.
func TestAKeeperInTheWildIsNotLeftInANewPlot(t *testing.T) {
	t.Parallel()
	s := homeServer(t, 2)
	ann, bob := join(t, s, "Ann").who, join(t, s, "Bob").who
	g := s.land.Grid()
	x, z := g.Centre(hexgrid.Home.Place(3))
	if k := s.land.KindAt(int(x), int(z)); k != worldgen.Wild {
		t.Fatalf("the next plot is %v", k)
	}
	s.players[ann-1].pos = physics.Spawn(s.world, x, z).Pos
	stood := s.players[bob-1].pos
	var file bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	grown, err := Load(&file, 3)
	if err != nil {
		t.Fatal(err)
	}
	hx, hz := grown.home(ann)
	if got, want := grown.players[ann-1].pos, physics.Spawn(grown.world, hx, hz).Pos; got != want {
		t.Errorf("Ann is at %v, not beside her hearth at %v", got, want)
	}
	if got := grown.players[bob-1].pos; got != stood {
		t.Errorf("Bob was moved from %v to %v", stood, got)
	}
}

func TestHomeGrowthClearsTheWholeBody(t *testing.T) {
	t.Parallel()
	before, after := worldgen.FreshHome(7, 3), worldgen.FreshHome(7, 4)
	// Somewhere the road to plot 4 raises a column, but not the one beside it
	// under Ann's centre.
	hx, hz := before.Grid().Centre(hexgrid.Home.Place(4))
	x, z, y, side := 0, 0, 0, 0
	for i := range 400 * 400 {
		x, z = int(hx)-200+i%400, int(hz)-200+i/400
		y = before.Ground(x, z)
		if before.KindAt(x, z) != after.KindAt(x, z) || after.Ground(x, z) != y {
			continue
		}
		for _, d := range []int{-1, 1} {
			if before.Ground(x+d, z) <= y && after.Ground(x+d, z) > y {
				side = d
			}
		}
		if side != 0 {
			break
		}
	}
	if side == 0 {
		t.Fatal("the road raises no column beside one it leaves")
	}
	pos := [3]float64{float64(x) + 0.5 + 0.25*float64(side), float64(y), float64(z) + 0.5}
	p := &player{number: 1, pos: pos}
	s := &Server{land: after, world: after.Generate(), players: []*player{p}}
	if !s.world.At(x+side, y, z).Solid() {
		t.Fatal("the road does not reach Ann")
	}
	s.offNewGround(before)
	if p.pos == pos {
		t.Fatal("Ann still overlaps the road")
	}
}
