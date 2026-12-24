package homecheck

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

const ground = 40 // the highest block of the test's land

// site is a flat land to build on, with its hearth at 200, 200.
type site struct {
	t *testing.T
	w *world.World
}

func newSite(t *testing.T) *site {
	s := &site{t, new(world.World)}
	s.box(world.Stone, 100, 1, 100, 300, ground-1, 300)
	s.box(world.Grass, 100, ground, 100, 300, ground, 300)
	s.box(world.Brick, 198, ground, 198, 202, ground, 202)
	s.w.Set(200, ground+1, 200, world.Embers)
	return s
}

func (s *site) land() Land {
	return Land{W: s.w, Mine: func(x, z int) bool { return math.Hypot(float64(x-200), float64(z-200)) < 80 },
		Ground: func(x, z int) int { return ground }, Home: [2]float64{200.5, 200.5}, Across: 80}
}

// box fills a box, its corners in it.
func (s *site) box(b world.BlockID, x0, y0, z0, x1, y1, z1 int) {
	for x := x0; x <= x1; x++ {
		for y := y0; y <= y1; y++ {
			for z := z0; z <= z1; z++ {
				s.w.Set(x, y, z, b)
			}
		}
	}
}

// shell is a hollow box.
func (s *site) shell(b world.BlockID, x0, y0, z0, x1, y1, z1 int) {
	s.box(b, x0, y0, z0, x1, y1, z1)
	s.box(world.Air, x0+1, y0+1, z0+1, x1-1, y1-1, z1-1)
}

// cubes makes a block of the small cubes for which has is true.
func (s *site) cubes(b world.BlockID, x, y, z int, has func(x, y, z int) bool) {
	s.w.Set(x, y, z, world.Air)
	s.w.PutPieces(x, y, z, b, has)
}

// thing puts a small thing in the middle of a block, on its floor.
func (s *site) thing(piece string, x, y, z int) {
	s.t.Helper()
	cat, err := fitting.Shipped()
	if err != nil {
		s.t.Fatal(err)
	}
	i := slices.IndexFunc(cat.All(), func(k fitting.Spec) bool { return k.Piece == piece })
	if i < 0 || !s.w.AddFitting(x, y, z, world.Fitting{ID: cat.All()[i].ID, At: [3]uint8{8, 0, 8}}) {
		s.t.Fatalf("%s does not go to %d, %d, %d", piece, x, y, z)
	}
}

// look looks at all of the land, as a keeper at a place.
func (s *site) look(at Cell) Found {
	k := New(s.land())
	for range 100000 {
		k.Work(at, 20000)
		if k.Rounds() > 0 && k.next >= 2*len(k.order) {
			return k.Found()
		}
	}
	s.t.Fatal("it looks for ever")
	return Found{}
}

var hearth = Cell{200, ground + 1, 206}

type build struct {
	name string
	make func(s *site)
}

const g = ground + 1 // the first block over the ground

var rooms = []build{
	{"a dirt hut", func(s *site) {
		s.box(world.Dirt, 220, g, 220, 225, g+3, 225)
		s.box(world.Air, 221, g, 221, 224, g+2, 224)
		s.box(world.Air, 222, g, 220, 222, g+2, 220)
		s.w.Set(221, g, 221, world.Torch)
		s.thing("home_bed_red", 223, g, 223)
	}},
	{"a cave", func(s *site) {
		s.box(world.Air, 220, g-9, 220, 228, g-6, 226)
		for i := range 9 { // a slope down to it
			s.box(world.Air, 211+i, g-i, 222, 211+i, g-i+3, 224)
		}
		s.w.Set(221, g-9, 220, world.Lantern)
		s.box(world.Planks, 225, g-9, 221, 226, g-9, 224)
	}},
	{"a palace", func(s *site) {
		s.shell(world.KeepStonePale, 150, g-1, 180, 185, g+14, 215)
		s.box(world.Flagstone, 151, g-1, 181, 184, g-1, 214)
		for x := 156; x < 184; x += 7 {
			for z := 186; z < 214; z += 7 {
				s.box(world.KeepStone, x, g, z, x, g+13, z)
			}
		}
		s.box(world.Air, 166, g, 215, 170, g+6, 215)
		s.box(world.LitWindow, 150, g+3, 190, 150, g+6, 192)
		s.thing("home_bed_blue", 160, g, 190)
	}},
	{"a tree house", func(s *site) {
		s.box(world.Log, 222, g, 222, 223, g+8, 223)
		s.shell(world.Planks, 219, g+9, 219, 226, g+14, 226)
		s.box(world.Leaves, 217, g+15, 217, 228, g+17, 228)
		s.box(world.Air, 219, g+10, 222, 219, g+12, 223)
		s.thing("great_hall_lamp_small", 221, g+10, 221)
		s.thing("home_bed_red", 224, g+10, 223)
	}},
	{"a boat", func(s *site) {
		s.box(world.Water, 215, g-3, 215, 235, g-1, 230)
		s.box(world.Planks, 218, g-1, 219, 232, g-1, 226)
		s.box(world.Planks, 218, g, 219, 232, g, 226)
		s.box(world.Air, 219, g, 220, 231, g, 225)
		s.box(world.Timber, 224, g, 220, 230, g+3, 225)
		s.box(world.Air, 225, g, 221, 229, g+2, 224)
		s.box(world.Air, 224, g, 222, 224, g+2, 223)
		s.thing("great_hall_lantern_paper", 227, g+2, 222)
		s.thing("home_bed_blue", 228, g, 223)
	}},
	{"a glass box", func(s *site) {
		s.shell(world.StainedGlass, 220, g, 220, 227, g+5, 227)
		s.box(world.Air, 220, g+1, 223, 220, g+3, 223)
		s.thing("home_bed_red", 224, g+1, 224)
	}},
	{"an igloo", func(s *site) {
		for x := -6; x <= 6; x++ {
			for z := -6; z <= 6; z++ {
				for y := 0; y <= 6; y++ {
					if r := x*x + y*y + z*z; r <= 38 && r > 22 {
						s.w.Set(225+x, g+y, 225+z, world.Plaster)
					}
				}
			}
		}
		s.box(world.Air, 225, g, 217, 225, g+2, 221)
		s.thing("great_hall_candle_stub_c", 224, g, 227)
		s.box(world.Planks, 226, g, 224, 227, g, 227)
	}},
	{"a room of small cubes", func(s *site) {
		thin := func(x, y, z int) bool { return z == 3 }
		side := func(x, y, z int) bool { return x == 4 }
		for y := g; y < g+4; y++ {
			for i := 220; i <= 226; i++ {
				if i != 223 || y == g+3 {
					s.cubes(world.Planks, i, y, 220, thin)
				}
				s.cubes(world.Planks, i, y, 226, thin)
				s.cubes(world.Planks, 220, y, i, side)
				s.cubes(world.Planks, 226, y, i, side)
			}
		}
		for x := 220; x <= 226; x++ {
			for z := 220; z <= 226; z++ {
				s.cubes(world.RoofTile, x, g+4, z, func(x, y, z int) bool { return y == 0 })
			}
		}
		for x := 222; x <= 223; x++ {
			for z := 222; z <= 225; z++ { // a bed on small legs
				s.cubes(world.Banner, x, g, z, func(x, y, z int) bool { return y == 5 || y < 5 && x%7 == 0 && z%7 == 0 })
			}
		}
		s.thing("home_fairy_lights", 224, g+2, 222)
	}},
	{"a tower", func(s *site) {
		s.shell(world.Stone, 220, g-1, 220, 226, g+30, 226)
		for y := g + 7; y < g+30; y += 8 {
			s.box(world.Planks, 221, y, 221, 225, y, 224)
		}
		s.box(world.Air, 223, g, 220, 223, g+2, 220)
		s.thing("door_leaf", 223, g, 220)
		s.w.Set(224, g, 225, world.Torch)
		s.thing("home_bed_red", 222, g+8, 223)
	}},
	{"a tarpaulin", func(s *site) {
		s.box(world.Brick, 220, g, 220, 228, g+3, 228)
		s.box(world.Air, 221, g, 221, 227, g+3, 227)
		s.box(world.Air, 220, g, 222, 220, g+3, 225)
		s.box(world.Banner, 219, g+4, 220, 228, g+4, 228)
		s.thing("trees_glowcaps", 226, g, 226)
		s.box(world.BannerBlue, 224, g, 222, 225, g, 225)
	}},
	{"a hut with log posts and a roof of leaves", func(s *site) { s.hut(8, world.Log, world.Planks, world.Leaves) }},
	{"a tall hollow tower", func(s *site) {
		s.shell(world.Brick, 220, g-1, 220, 229, g+64, 229)
		s.box(world.Air, 223, g, 220, 224, g+2, 220)
		s.w.Set(221, g, 221, world.Torch)
		s.thing("home_bed_red", 226, g, 225)
	}},
}

func TestTheRooms(t *testing.T) {
	for _, b := range rooms {
		t.Run(b.name, func(t *testing.T) {
			s := newSite(t)
			b.make(s)
			f := s.look(hearth)
			if f.Room == nil || f.Light == nil || f.Bed == nil {
				t.Fatalf("room %+v, light %v, bed %v", f.Room, f.Light, f.Bed)
			}
			t.Logf("%+v light %v bed %v window %+v", *f.Room, *f.Light, *f.Bed, f.Window)
			// A visitor walks in, or waits on the ground under it.
			way, there := s.land().Way(f.Room.Door.At, f.Room.In, 3)
			if there != (b.name != "a tree house") || len(way) == 0 {
				t.Errorf("from %v to %v: %v", f.Room.Door.At, f.Room.In, way)
			}
			// It is found again from where it was, and it is gone when it is.
			k := Beside(s.land(), f.Room.In)
			for k.Rounds() == 0 {
				k.Work(Cell{}, 5000)
			}
			if r := k.Found().Room; r == nil || k.Found().Bed == nil || k.Found().Light == nil {
				t.Errorf("beside it there is %+v", k.Found())
			}
		})
	}
}

func TestWhatIsNoRoom(t *testing.T) {
	for _, c := range []struct {
		build
		at Cell
	}{
		{build{"the bare land", func(*site) {}}, hearth},
		{build{"a pen with no roof", func(s *site) {
			s.box(world.Planks, 220, g, 220, 226, g+3, 226)
			s.box(world.Air, 221, g, 221, 225, g+3, 225)
			s.box(world.Air, 223, g, 220, 223, g+2, 220)
		}}, Cell{223, g, 223}},
		{build{"a roof on four posts", func(s *site) {
			for _, x := range []int{220, 230} {
				for _, z := range []int{220, 230} {
					s.box(world.Planks, x, g, z, x, g+4, z)
				}
			}
			s.box(world.Planks, 220, g+5, 220, 230, g+5, 230)
		}}, Cell{225, g, 225}},
		{build{"a box with no way in", func(s *site) { s.shell(world.Planks, 220, g, 220, 226, g+5, 226) }}, Cell{223, g + 1, 223}},
		{build{"a room too low to stand in", func(s *site) {
			s.shell(world.Planks, 220, g, 220, 226, g+3, 226)
			s.box(world.Air, 220, g+1, 223, 220, g+2, 223)
		}}, hearth},
		{build{"a wood", func(s *site) {
			for x := 210; x < 240; x += 4 {
				for z := 210; z < 240; z += 4 {
					s.box(world.Leaves, x-2, g+5, z-2, x+2, g+7, z+2)
					s.box(world.Log, x, g, z, x, g+5, z)
				}
			}
		}}, hearth},
		{build{"a cave nobody was in", func(s *site) {
			s.box(world.Air, 220, g-20, 220, 228, g-16, 226)
			s.box(world.Air, 224, g-15, 224, 224, g, 224)
		}}, hearth},
		{build{"next door's hut", func(s *site) {
			s.shell(world.Planks, 284, g, 200, 292, g+6, 208)
			s.box(world.Air, 284, g+1, 203, 284, g+4, 204)
		}}, hearth},
		{build{"a wood in a hollow they stand in", func(s *site) {
			s.box(world.Stone, 205, g, 205, 245, g+4, 245)
			s.box(world.Air, 212, g, 212, 238, g+4, 238)
			s.box(world.Leaves, 210, g+7, 210, 240, g+9, 240)
			for x := 213; x < 240; x += 5 {
				for z := 213; z < 240; z += 5 {
					s.box(world.Log, x, g, z, x, g+8, z)
				}
			}
		}}, Cell{215, g, 216}},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSite(t)
			c.make(s)
			f := s.look(c.at)
			if f.Room != nil {
				t.Errorf("a room: %+v", *f.Room)
			}
			if f.Light != nil || f.Bed != nil {
				t.Errorf("light %v, bed %v", f.Light, f.Bed)
			}
		})
	}
	// A bed and a lamp a long way from the room are not in it, but count while
	// there is no room.
	s := newSite(t)
	s.thing("home_bed_red", 170, g, 200)
	s.w.Set(230, g, 230, world.Torch)
	if f := s.look(hearth); f.Bed == nil || f.Light == nil {
		t.Errorf("with no room yet: %+v", f)
	}
	s.shell(world.Planks, 220, g, 180, 226, g+5, 186)
	s.box(world.Air, 220, g+1, 183, 220, g+3, 183)
	if f := s.look(hearth); f.Room == nil || f.Bed != nil || f.Light != nil {
		t.Errorf("with a room far from both: %+v", f)
	}
}

// wallWith is a wall of a house with a hole for a window at 223, g+2.
func (s *site) wallWith(b world.BlockID) {
	s.shell(b, 220, g, 220, 227, g+6, 227)
	s.box(world.Air, 222, g+2, 220, 224, g+3, 220)
	s.box(world.Air, 227, g+1, 223, 227, g+3, 223)
}

func (s *site) things(piece string, y, z int, xs ...int) {
	s.t.Helper()
	for _, x := range xs {
		s.thing(piece, x, y, z)
	}
}

var gardens = []build{
	{"two flower boxes under a hole", func(s *site) {
		s.wallWith(world.Planks)
		s.things("flower_box_geranium", g+1, 219, 222, 225)
	}},
	{"six pots on the grass", func(s *site) {
		s.wallWith(world.Dirt)
		s.things("home_pot_red", g, 218, 220, 221, 222, 223, 224, 225)
	}},
	{"baskets and a lit window", func(s *site) {
		s.box(world.KeepStone, 220, g, 220, 226, g+5, 220)
		s.w.Set(223, g+2, 220, world.LitWindow)
		s.things("great_hall_hang_basket", g+4, 219, 222, 224)
	}},
	{"flowers inside", func(s *site) {
		s.wallWith(world.Brick)
		s.things("hearthfolk_bed_tulip", g+1, 222, 222, 224)
		s.things("hearthfolk_bed_sunflower", g+1, 223, 222, 223, 224, 225)
	}},
	{"climbing roses on a palace", func(s *site) {
		s.shell(world.KeepStonePale, 210, g, 220, 240, g+20, 250)
		s.box(world.StainedGlass, 222, g+3, 220, 226, g+12, 220)
		s.things("hearthfolk_roseclimb", g+2, 219, 222, 226)
	}},
	{"a tree house with a sill", func(s *site) {
		s.shell(world.Log, 220, g+9, 220, 226, g+15, 226)
		s.box(world.Air, 223, g+11, 220, 223, g+12, 220)
		s.things("flower_box_meadow", g+10, 219, 222, 224)
	}},
	{"flowers of small cubes", func(s *site) {
		s.wallWith(world.Timber)
		for x := 220; x < 226; x++ {
			s.cubes(world.RoofTile, x, g, 218, func(x, y, z int) bool { return x > 2 && x < 5 && z > 2 && z < 5 })
		}
	}},
	{"a window of small cubes", func(s *site) {
		s.box(world.Planks, 220, g, 220, 226, g+5, 220)
		s.w.Carve(223, g+2, 220, func(x, y, z int) bool { return x > 0 && x < 7 && y > 0 && y < 7 })
		s.things("flower_box_trailing", g+1, 219, 222, 224)
	}},
	{"a garden wall with a hole", func(s *site) {
		s.box(world.Stone, 210, g, 220, 230, g+4, 221)
		s.box(world.Air, 220, g+1, 220, 221, g+2, 221)
		s.things("home_pot_white", g, 219, 218, 219, 220, 221, 222, 223)
	}},
	{"three windows with two each", func(s *site) {
		s.shell(world.Plaster, 210, g, 220, 240, g+6, 230)
		for _, x := range []int{214, 224, 234} {
			s.box(world.Air, x, g+2, 220, x+1, g+3, 220)
			s.things("home_pot_pink", g, 219, x, x+1)
		}
	}},
	{"a hole of one click of a large brush", func(s *site) {
		s.shell(world.Planks, 216, g, 220, 232, g+11, 232)
		s.box(world.Air, 220, g+2, 220, 227, g+9, 220)
		s.things("flower_box_geranium", g+1, 219, 222, 225)
	}},
}

func TestTheGardens(t *testing.T) {
	for _, b := range gardens {
		t.Run(b.name, func(t *testing.T) {
			s := newSite(t)
			b.make(s)
			f := s.look(hearth)
			if f.Flowers < 6 || f.Window == nil {
				t.Fatalf("%d flowers, by %+v", f.Flowers, f.Window)
			}
			t.Logf("%d by %+v", f.Flowers, *f.Window)
			k := Beside(s.land(), f.Window.At)
			for k.Rounds() == 0 {
				k.Work(Cell{}, 5000)
			}
			if w := k.Found().Window; w == nil || away(w.At, f.Window.At) > 8 {
				t.Errorf("beside it there is %+v", w)
			}
		})
	}
}

func TestWhatIsNoGarden(t *testing.T) {
	for _, c := range []struct {
		build
		want int
	}{
		{build{"flowers in the meadow", func(s *site) { s.things("home_pot_red", g, 230, 220, 222, 224, 226, 228, 230) }}, 0},
		{build{"a window with none", func(s *site) { s.wallWith(world.Planks) }}, 0},
		{build{"three by it and a box far off", func(s *site) {
			s.wallWith(world.Planks)
			s.things("home_pot_red", g, 218, 222, 223, 224)
			s.things("flower_box_geranium", g, 200, 222)
		}}, 3},
		{build{"a red rug and a red house on the grass", func(s *site) {
			s.wallWith(world.RoofTile)
			s.things("great_hall_rug_hearth", g+1, 223, 223)
		}}, 0},
		{build{"by a doorway", func(s *site) {
			s.box(world.Planks, 220, g, 220, 226, g+5, 220)
			s.box(world.Air, 223, g, 220, 223, g+3, 220)
			s.things("home_pot_red", g, 218, 221, 222, 223, 224, 225, 226)
		}}, 0},
	} {
		s := newSite(t)
		c.make(s)
		if f := s.look(hearth); f.Flowers != c.want {
			t.Errorf("%s: %d flowers, want %d, by %+v", c.name, f.Flowers, c.want, f.Window)
		}
	}
}

var chairs = []build{
	{"a block with a wall", func(s *site) {
		s.box(world.Planks, 220, g, 220, 229, g+9, 229)
		s.box(world.Planks, 220, g+10, 229, 229, g+16, 229)
	}},
	{"a throne", func(s *site) {
		s.box(world.KeepStone, 220, g, 220, 233, g+7, 233)
		s.box(world.KeepStonePale, 220, g+8, 230, 233, g+30, 233)
		s.box(world.KeepStonePale, 220, g+8, 220, 221, g+11, 229)
		s.box(world.KeepStonePale, 232, g+8, 220, 233, g+11, 229)
	}},
	{"a long sofa", func(s *site) {
		s.box(world.Banner, 215, g, 220, 245, g+6, 230)
		s.box(world.Banner, 215, g+7, 229, 245, g+11, 230)
	}},
	{"a hill with a wall", func(s *site) {
		for i := range 8 {
			s.box(world.Dirt, 210+i, g+i, 210+i, 240-i, g+i, 240-i)
		}
		s.box(world.Air, 210, g, 210, 240, g+8, 219)
		s.box(world.Brick, 218, g+8, 231, 232, g+13, 231)
	}},
	{"a chair on four legs", func(s *site) {
		s.box(world.Timber, 220, g+7, 220, 228, g+7, 228)
		for _, x := range []int{220, 228} {
			for _, z := range []int{220, 228} {
				s.box(world.Timber, x, g, z, x, g+7, z)
			}
		}
		s.box(world.Timber, 220, g+8, 220, 220, g+15, 228)
	}},
	{"a hollow box", func(s *site) {
		s.shell(world.Planks, 220, g, 220, 228, g+11, 228)
		s.box(world.Planks, 228, g+12, 220, 228, g+16, 228)
	}},
	{"a house with a tall chimney wall", func(s *site) {
		s.shell(world.Brick, 220, g, 220, 236, g+7, 232)
		s.box(world.Air, 224, g, 220, 225, g+3, 220)
		s.box(world.Brick, 236, g+8, 220, 236, g+13, 232)
	}},
	{"a seat of small cubes", func(s *site) {
		for x := 220; x < 228; x++ {
			for z := 220; z < 228; z++ {
				s.cubes(world.Plaster, x, g+8, z, func(x, y, z int) bool { return y < 3 })
				if z == 227 {
					s.box(world.Plaster, x, g+9, z, x, g+13, z)
				}
			}
		}
	}},
	{"a bumpy one", func(s *site) {
		s.box(world.MossStone, 220, g, 220, 229, g+9, 229)
		for i := range 8 {
			s.w.Set(220+i, g+10, 220+(i*3)%7, world.Stone)
		}
		s.box(world.MossStone, 229, g+10, 220, 230, g+18, 229)
	}},
	{"a cloud with a pillow", func(s *site) {
		s.box(world.Plaster, 215, g+9, 215, 230, g+11, 230)
		s.box(world.BannerBlue, 217, g+12, 226, 228, g+16, 229)
	}},
	{"one cube with arms and a back on it", func(s *site) { s.cube(1, 2, 3) }},
}

func TestTheChairs(t *testing.T) {
	for _, b := range chairs {
		t.Run(b.name, func(t *testing.T) {
			s := newSite(t)
			b.make(s)
			f := s.look(hearth)
			if f.Seat == nil || !f.Seat.Back {
				t.Fatalf("the seat is %+v", f.Seat)
			}
			t.Logf("%+v", *f.Seat)
			if y := f.Seat.Foot[1]; y != g {
				t.Errorf("the boots are at %d, want %d", y, g)
			}
			k := Beside(s.land(), f.Seat.At)
			for k.Rounds() == 0 {
				k.Work(Cell{}, 5000)
			}
			if c := k.Found().Seat; c == nil || !c.Back {
				t.Errorf("beside it there is %+v", c)
			}
		})
	}
}

func TestWhatIsNoChair(t *testing.T) {
	for _, c := range []struct {
		build
		seat bool
	}{
		{build{"the bare land", func(*site) {}}, false},
		{build{"a stool with no back", func(s *site) { s.box(world.Planks, 220, g, 220, 229, g+9, 229) }}, true},
		{build{"a chair for a keeper", func(s *site) { s.thing("home_chair", 220, g, 220) }}, false},
		{build{"a low bench", func(s *site) {
			s.box(world.Planks, 220, g, 220, 229, g+1, 229)
			s.box(world.Planks, 220, g, 229, 229, g+8, 229)
		}}, false},
		{build{"a wall", func(s *site) { s.box(world.Planks, 220, g, 220, 240, g+9, 221) }}, false},
		{build{"a tall tower", func(s *site) { s.box(world.Planks, 220, g, 220, 229, g+30, 229) }}, false},
	} {
		s := newSite(t)
		c.make(s)
		if f := s.look(hearth); (f.Seat != nil) != c.seat || f.Seat != nil && f.Seat.Back {
			t.Errorf("%s: %+v", c.name, f.Seat)
		}
	}
}

// However much is built, one turn of work is small: a land full of roofs is
// looked at in many turns, and no room is searched for ever.
func TestAPieceOfWorkIsSmall(t *testing.T) {
	s := newSite(t)
	for y := g; y < g+60; y += 5 { // storeys over the whole land, all open to each other
		s.box(world.Planks, 130, y, 130, 270, y, 270)
	}
	k := New(s.land())
	turns := 0
	for ; k.Rounds() == 0; turns++ {
		b := 20000
		if len(k.todo) > 0 {
			for b > 0 && len(k.todo) > 0 && k.todo[0](&b) {
				k.todo = k.todo[1:]
			}
			if b < -25000 {
				t.Fatalf("one turn took %d too many", -b)
			}
			if len(k.todo) > 0 {
				continue
			}
		}
		k.Work(hearth, 1)
	}
	t.Logf("%d turns", turns)
	if turns < 5 {
		t.Errorf("all of it in %d turns", turns)
	}
}

func BenchmarkWork(b *testing.B) {
	s := newSite(&testing.T{})
	rooms[2].make(s)
	k := New(s.land())
	for b.Loop() {
		k.Work(hearth, 20000)
	}
}
