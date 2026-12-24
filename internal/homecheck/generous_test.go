package homecheck

import (
	"fmt"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// What a child really builds with the big brushes, and what a palace builder
// does: all of it counts.

// cube is one cube of the biggest brush, with arms and a back on it so thick
// and so high.
func (s *site) cube(arms, back, high int) {
	s.box(world.Planks, 220, g, 220, 227, g+7, 227)
	if arms > 0 {
		s.box(world.Planks, 220, g+8, 220, 219+arms, g+7+high, 227)
		s.box(world.Planks, 228-arms, g+8, 220, 227, g+7+high, 227)
	}
	if back > 0 {
		s.box(world.Planks, 220, g+8, 228-back, 227, g+14, 227)
	}
}

// One cube of the biggest brush is a seat, and nothing that is put on it as a
// back or as arms makes it none.
func TestABackNeverUndoesASeat(t *testing.T) {
	for arms := 0; arms <= 2; arms++ {
		for back := 0; back <= 4; back++ {
			for _, high := range []int{2, 3, 5} {
				s := newSite(t)
				s.cube(arms, back, high)
				f := s.look(hearth)
				name := fmt.Sprintf("arms %d, %d high, back %d", arms, high, back)
				if f.Seat == nil || back > 0 && !f.Seat.Back {
					t.Errorf("%s: %+v", name, f.Seat)
					continue
				}
				if back > 0 && f.Seat.Out != [2]int{0, -1} {
					t.Errorf("%s: it looks %v", name, f.Seat.Out)
				}
				if f.Seat.At[1] != g+8 || f.Seat.Foot[1] != g {
					t.Errorf("%s: the top is at %d and the boots at %d", name, f.Seat.At[1], f.Seat.Foot[1])
				}
				if back > 0 && s.w.At(f.Seat.At[0], f.Seat.At[1], f.Seat.At[2]).Solid() {
					t.Errorf("%s: who sits at %v sits in the back", name, f.Seat.At)
				}
			}
		}
	}
}

// hut is a hut of planks with a log post at each corner and a roof of leaves.
func (s *site) hut(wide int, posts, walls, roof world.BlockID) {
	hi := 219 + wide
	s.box(walls, 220, g, 220, hi, g+3, hi)
	s.box(world.Air, 221, g, 221, hi-1, g+3, hi-1)
	for _, x := range []int{220, hi} {
		for _, z := range []int{220, hi} {
			s.box(posts, x, g, z, x, g+3, z)
		}
	}
	s.box(roof, 220, g+4, 220, hi, g+4, hi)
	s.box(world.Air, 222, g, 220, 223, g+2, 220)
	s.w.Set(221, g, hi-1, world.Torch)
	s.thing("home_bed_red", hi-2, g, 223)
}

// A corner post of logs is no tree, and leaves on it are a roof.
func TestAHutWithARoofOfLeaves(t *testing.T) {
	for wide := 6; wide <= 14; wide++ {
		for _, walls := range []world.BlockID{world.Planks, world.Dirt, world.Log} {
			s := newSite(t)
			s.hut(wide, world.Log, walls, world.Leaves)
			if f := s.look(hearth); f.Room == nil || f.Light == nil || f.Bed == nil {
				t.Errorf("%d wide, of %v: room %v, light %v, bed %v", wide, walls, f.Room, f.Light, f.Bed)
			}
		}
	}
}

// A large hole in a wall is a window as a small one is.
func TestALargeHoleIsAWindow(t *testing.T) {
	for _, h := range [][2]int{{6, 6}, {8, 8}, {12, 4}, {3, 8}} {
		s := newSite(t)
		s.shell(world.Planks, 215, g, 220, 234, g+12, 232)
		s.box(world.Air, 218, g+2, 220, 217+h[0], g+1+h[1], 220)
		mid := 217 + h[0]/2
		s.things("flower_box_geranium", g+1, 219, mid-1, mid+2)
		if f := s.look(hearth); f.Flowers < 6 || f.Window == nil {
			t.Errorf("a hole of %v: %d flowers, by %v", h, f.Flowers, f.Window)
		}
	}
}

// A room is one however high its roof is, for who stands in it and who does
// not.
func TestATallRoomIsARoom(t *testing.T) {
	for _, c := range []struct{ wide, high int }{{10, 50}, {10, 60}, {10, 100}, {25, 55}} {
		for _, in := range []bool{true, false} {
			s := newSite(t)
			hi := 219 + c.wide
			s.shell(world.Planks, 220, g, 220, hi, g+c.high, hi)
			s.box(world.Air, 223, g+1, 220, 224, g+3, 220)
			s.w.Set(221, g+1, 221, world.Torch)
			s.thing("home_bed_red", 225, g+1, 225)
			at := hearth
			if in {
				at = Cell{224, g + 1, 224}
			}
			if f := s.look(at); f.Room == nil || f.Light == nil || f.Bed == nil || !f.Room.Fits {
				t.Errorf("%+v, in it %v: room %+v, light %v, bed %v", c, in, f.Room, f.Light, f.Bed)
			}
		}
	}
}

// What is far under the sky is no room for that: neither the grass under a
// high floor, nor does such a floor hide the hut that stands under it.
func TestAHighFloorIsNoRoofOfTheGrass(t *testing.T) {
	s := newSite(t)
	s.box(world.Planks, 180, g+70, 180, 250, g+70, 250)
	if f := s.look(Cell{215, g, 215}); f.Room != nil {
		t.Errorf("under a high floor: %+v", *f.Room)
	}
	s.hut(7, world.Planks, world.Planks, world.Planks)
	if f := s.look(Cell{215, g, 215}); f.Room == nil || f.Room.beside(Cell{223, g, 223}) > 0 || f.Light == nil || f.Bed == nil {
		t.Errorf("the hut under a high floor: %+v", f)
	}
}

// A bed at one end of a great hall and a light at the other are both in it.
func TestAGreatHallIsOneRoom(t *testing.T) {
	for _, high := range []int{15, 30} {
		s := newSite(t)
		s.shell(world.Planks, 160, g, 215, 239, g+high, 239)
		s.box(world.Air, 200, g+1, 215, 202, g+4, 215)
		s.thing("home_bed_red", 164, g+1, 227)
		s.w.Set(235, g+1, 227, world.Torch)
		for _, at := range []Cell{{201, g + 1, 220}, {165, g + 1, 225}, {234, g + 1, 225}} {
			if f := s.look(at); f.Room == nil || f.Light == nil || f.Bed == nil {
				t.Errorf("%d high, from %v: room %+v, light %v, bed %v", high, at, f.Room, f.Light, f.Bed)
			}
		}
	}
}

// A block that shines counts in a room at any height, for who stands in it.
func TestALightCountsAtAnyHeight(t *testing.T) {
	for _, floor := range []int{g + 130, g - 38} {
		for _, b := range []world.BlockID{world.Torch, world.Lantern} {
			s := newSite(t)
			s.box(world.Planks, 220, floor-1, 220, 230, floor+6, 230)
			s.box(world.Air, 221, floor, 221, 229, floor+5, 229)
			s.box(world.Air, 220, floor, 224, 220, floor+3, 225)
			s.box(world.Air, 212, floor, 224, 219, floor+3, 225) // a way up or down begins there
			s.box(world.Air, 212, floor, 224, 213, max(g, floor)+3, 225)
			s.w.Set(228, floor, 228, b)
			s.thing("home_bed_red", 224, floor, 227)
			if f := s.look(Cell{223, floor, 224}); f.Room == nil || f.Light == nil || f.Bed == nil {
				t.Errorf("a %v at %d: room %+v, light %v, bed %v", b, floor, f.Room, f.Light, f.Bed)
			}
		}
	}
}
