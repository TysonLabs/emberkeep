package smallmap

import (
	"image/color"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func finish(m *Whole, w *world.World, mist func(x, z float64) float64) int {
	n := 0
	for m.Step(w, mist) {
		n++
	}
	return n
}

func (m *Whole) at(x, z int) color.RGBA { return m.Pixels[z/WholePer*WholeSide+x/WholePer] }

func TestTheWholeMapShowsLandAndBuilds(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 40)
	w.Set(500, 10, 500, world.Log) // a cabin's wall shows, unlike on the small map
	var m Whole
	if m.Step(w, nil) {
		t.Fatal("made something before Begin")
	}
	m.Begin(500, 500)
	if !m.Step(w, nil) || m.at(500, 500).A == 0 || m.at(20, 20).A != 0 {
		t.Fatal("the land nearest the keeper was not made first")
	}
	if n := finish(&m, w, nil); n != world.WorldChunksX*world.WorldChunksZ-1 {
		t.Errorf("%d more steps", n)
	}
	if m.at(500, 500) == m.at(490, 490) {
		t.Error("the log has the grass's colour")
	}
	if got := Colour(world.Grass, 10, 10); m.at(490, 490) != got {
		t.Errorf("grass %v, want %v", m.at(490, 490), got)
	}
	if m.at(700, 700) != MistInk {
		t.Error("a place with no ground is not mist")
	}
}

func TestTheWholeMapMakesChangedChunksAgain(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 60)
	var m Whole
	m.Forget([][3]int{{1, 1, 1}}) // before Begin: nothing
	m.Begin(500, 500)
	finish(&m, w, nil)
	before := m.at(500, 500)
	w.Set(500, 10, 500, world.Brick)
	c := [3]int{500 / world.ChunkSize, 0, 500 / world.ChunkSize}
	m.Forget([][3]int{c, c, {c[0], 5, c[2]}, {-1, 0, 0}, {0, 0, world.WorldChunksZ - 1}})
	// The chunk column, the one south of it, and the one at the edge.
	if n := finish(&m, w, nil); n != 3 {
		t.Errorf("%d chunk columns made again, want 3", n)
	}
	if m.at(500, 500) == before {
		t.Error("the brick does not show")
	}
}

func TestMistHidesTheLand(t *testing.T) {
	w := new(world.World)
	flat(w, 500, 500, 60)
	var m Whole
	m.Begin(500, 500)
	finish(&m, w, func(x, _ float64) float64 {
		if x < 480 {
			return 1
		}
		return 0
	})
	if m.at(460, 500) != MistInk || m.at(520, 500) == MistInk {
		t.Errorf("in the mist %v, out of it %v", m.at(460, 500), m.at(520, 500))
	}
}

func TestWindowStaysInTheWorld(t *testing.T) {
	const all = float64(world.WorldSizeX)
	for _, c := range [][6]float64{ // x, z, zoom; middle and half
		{100, 900, 1, all / 2, all / 2, all / 2},
		{100, 900, 4, all / 8, 900, all / 8},
		{all, 0, 2, all * 3 / 4, all / 4, all / 4},
	} {
		if x, z, h := Window(c[0], c[1], c[2]); x != c[3] || z != c[4] || h != c[5] {
			t.Errorf("Window(%v) = %v %v %v", c, x, z, h)
		}
	}
}
