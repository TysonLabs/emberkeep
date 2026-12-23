package dress

import (
	"reflect"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The recipe finds each hearth where the land puts it.
func TestTheHearthstonesAreWhereTheLandPutsHearths(t *testing.T) {
	l := worldgen.New(7, 4)
	x, y, z := l.KeepOrigin()
	at := map[[2]int]bool{}
	for _, p := range hearthstones(detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}) {
		h := p.(*hearthstone)
		at[[2]int{h.x, h.z}] = true
	}
	for _, p := range l.Hearths() {
		if !at[[2]int{int(p[0]), int(p[1])}] {
			t.Errorf("no stones for the hearth at %v", p)
		}
	}
}

// ring gives a hearth's ring of stones on flagstones, and its recipe.
func ring() (*world.World, *hearthstone, detail.Inputs) {
	w := new(world.World)
	h := &hearthstone{x: 901, z: 905}
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			w.Set(h.x+dx, 99, h.z+dz, world.Flagstone)
			switch d := dx*dx + dz*dz; {
			case d == 0:
				w.Set(h.x, 100, h.z, world.Embers)
			case d == 1:
				w.Set(h.x+dx, 100, h.z+dz, world.Log)
			case d >= 4 && d <= 5:
				w.Set(h.x+dx, 100, h.z+dz, world.Stone)
			}
		}
	}
	return w, h, detail.Inputs{Set: detail.NewSetOf(map[world.BlockID]detail.Recipe{world.Stone: h})}
}

// The ring has more than one sign cut in it, with plain stones between, and
// each stone keeps to the block it is.
func TestTheHearthsStonesAreNotOneTile(t *testing.T) {
	w, h, _ := ring()
	signs, plain := map[int]int{}, 0
	for dx := -2; dx <= 2; dx++ {
		for dz := -2; dz <= 2; dz++ {
			c := detail.NewContext(w, h.x+dx, 100, h.z+dz)
			if !h.Claims(c) {
				continue
			}
			if n := h.sign(dx, dz); n < 0 {
				plain++
			} else {
				signs[n]++
			}
			out := detail.NewBlock(h.x+dx, 100, h.z+dz)
			h.Dress(c, out)
			if n := out.Grid.Count(); n < 400 {
				t.Errorf("the stone at %d, %d has only %d of its 512 cubes: a keeper would bump into air", dx, dz, n)
			}
		}
	}
	if len(signs) != 3 || plain < 4 {
		t.Errorf("%v signs and %d plain stones, want three signs and plain stones between", signs, plain)
	}
}

func TestTheHearthstonesAreTheSameEveryTimeAndInBudget(t *testing.T) {
	w, h, in := ring()
	total := 0
	for _, c := range cellsOf([3]int{h.x - 2, 100, h.z - 2}, [3]int{h.x + 3, 101, h.z + 3}) {
		a, b := detail.Build(w, in, c, detail.Full), detail.Build(w, in, c, detail.Full)
		if !reflect.DeepEqual(a, b) {
			t.Error("two builds of the same ring differ")
		}
		total += a.Quads()
	}
	if total == 0 || total > 3600 {
		t.Errorf("%d quads for the ring of 12 stones, want up to 300 a stone", total)
	}
	t.Logf("%d quads", total)
}
