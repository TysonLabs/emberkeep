package ground

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A keeper walks and jumps up two blocks, and not three; falls any way; goes
// under a ceiling three high, and not two; and swims.
func TestTheWalk(t *testing.T) {
	w := new(world.World)
	for x := range 12 {
		for z := range 3 {
			w.Set(x, 1, z, world.Stone)
		}
	}
	fill := func(x, y int, b world.BlockID) {
		for z := range 3 {
			w.Set(x, y, z, b)
		}
	}
	fill(3, 2, world.Stone) // up two blocks
	fill(3, 3, world.Stone)
	fill(5, 5, world.Stone) // a ceiling three high
	fill(7, 4, world.Water) // water to swim through
	fill(9, 2, world.Stone) // a wall three high
	fill(9, 3, world.Stone)
	fill(9, 4, world.Stone)
	k := newWalk(w, [3]int{8, 0, 8}, 8)
	k.from(0, 2, 1)
	for _, c := range []struct {
		x, y int
		want bool
	}{{0, 2, true}, {3, 4, true}, {4, 2, true}, {5, 2, true}, {8, 2, true}, {9, 5, false}, {10, 2, false}} {
		if k.reached(c.x, c.y, 1) != c.want {
			t.Errorf("a keeper at %d, %d: %v, want %v", c.x, c.y, !c.want, c.want)
		}
	}
	fill(5, 5, world.Air)
	fill(5, 4, world.Stone) // two high
	k = newWalk(w, [3]int{8, 0, 8}, 8)
	k.from(0, 2, 1)
	if k.reached(6, 2, 1) {
		t.Error("a keeper went under a ceiling two high")
	}
}

// Every hidden room of the real Keep can be walked into, and what is wrong
// with a place is said.
func TestTheGroundOfTheKeep(t *testing.T) {
	t.Parallel()
	g, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if len(g.secrets.Rooms) == 0 {
		t.Fatal("no hidden rooms")
	}
	for _, r := range g.secrets.Rooms {
		if wrong, _ := g.Look(quest.Place{In: quest.InKeep, ID: r.ID}); wrong != "" {
			t.Errorf("%s: %s", r.ID, wrong)
		}
	}
	at := func(in string, x, y, z float64) quest.Place { return quest.Place{In: in, At: &[3]float64{x, y, z}} }
	for _, c := range []struct {
		name   string
		p      quest.Place
		want   string
		advice bool
	}{
		{"in the Garden Ward", at(quest.InKeep, -120, 0, 84), "", false},
		{"no such room", quest.Place{In: quest.InKeep, ID: "sock_drawer"}, "no hidden room", false},
		{"in the rock", at(quest.InKeep, -120, -3, 84), "inside a block", false},
		{"in the sky", at(quest.InKeep, -120, 60, 84), "no keeper can walk", false},
		{"a little high", at(quest.InKeep, -120, 3, 84), "over the floor", true},
		{"on the sand of the grounds", at(quest.InGrounds, 96.5, 8, 88.5), "", false},
		{"past the grounds' wall", at(quest.InGrounds, 130, 8, 96), "no keeper can walk", false},
		{"over the floor of the Causeway", at(quest.InKeep, 0, -98, 288), "", false},
		{"at the hearth", quest.Place{In: quest.InHearth}, "", false},
		{"off the keeper's land", at(quest.InHearth, 200, 0, 0), "own land ends", false},
	} {
		wrong, advice := g.Look(c.p)
		if (c.want == "") != (wrong == "") || !strings.Contains(wrong, c.want) || advice != c.advice {
			t.Errorf("%s: %q (advice %v), want %q", c.name, wrong, advice, c.want)
		}
	}
}
