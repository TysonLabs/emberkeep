package main

import (
	"testing"

	kit "github.com/TysonLabs/emberkeep/cmd/internal/ui"
)

func threeWorlds(t *testing.T) *ui {
	t.Helper()
	u := readyUI(t, false)
	u.worlds = []world{{ID: firstWorld, Name: "Willow Meadow"}, {ID: "w1", Name: "Stonehaven"}, {ID: "w2", Name: "The Deep Delve"}}
	u.world = firstWorld
	u.show(atWorlds)
	return u
}

func TestEveryWorldIsInViewAtEverySize(t *testing.T) {
	for _, size := range [][2]float32{{1280, 720}, {1024, 600}, {1706, 960}} {
		x, w := contentOf(size[0])
		box := kit.Rect{X: x, Y: bodyTop, W: w, H: size[1] - bodyTop - pageFoot}
		for n := 1; n <= worldsMax; n++ {
			rects := worldRects(box, n)
			if len(rects) != n {
				t.Fatalf("%v: %d cards for %d worlds", size, len(rects), n)
			}
			for i, r := range rects {
				if r.X < box.X || r.Y < box.Y || r.X+r.W > box.X+box.W+0.1 || r.Y+r.H > box.Y+box.H+0.1 {
					t.Errorf("%v: card %d of %d is out of view: %v", size, i, n, r)
				}
				if r.W < 230 || r.H-worldFoot-8 < 80 {
					t.Errorf("%v: card %d of %d is too small: %v", size, i, n, r)
				}
				for j, o := range rects[:i] {
					if r.X < o.X+o.W && o.X < r.X+r.W && r.Y < o.Y+o.H && o.Y < r.Y+r.H {
						t.Errorf("%v: cards %d and %d of %d overlap", size, j, i, n)
					}
				}
			}
		}
	}
}

func TestTheArrowsChooseAWorld(t *testing.T) {
	u := threeWorlds(t)
	u.moveWorld(1)
	if u.world != "w1" {
		t.Fatalf("Right chose %q", u.world)
	}
	u.moveWorld(1)
	u.moveWorld(1)
	u.moveWorld(worldColumn)
	if u.world != "w2" {
		t.Fatalf("Right past the last world: chosen %q", u.world)
	}
	if again := newUI(u.f, u.dir); again.world != "w2" {
		t.Errorf("the world chosen with the keys was not kept: %q", again.world)
	}
	u.srv = &proc{}
	u.moveWorld(-1)
	if u.world != "w2" {
		t.Error("the keys chose another world while the server has this one open")
	}
	u.srv = nil
}

func TestPlayOnACardNeverOpensAnotherWorld(t *testing.T) {
	t.Setenv(actEnv, "game")
	u := threeWorlds(t)
	// This launcher hosts the first world: PLAY on another card plays
	// nothing, and does not open the hosted world in its place.
	u.srv = &proc{}
	u.playWorld("w2")
	if u.game != nil || u.waiting || u.world != firstWorld {
		t.Fatalf("PLAY on w2 while %q is open: game %v, waiting %v", u.world, u.game != nil, u.waiting)
	}
	u.srv = nil
	// With nothing open it chooses the world first, then plays it.
	u.playWorld("w2")
	if u.world != "w2" || u.game == nil {
		t.Fatalf("PLAY on w2: chosen %q, game %v (%q)", u.world, u.game != nil, u.msg)
	}
	u.settle(t, "the game to end", func() bool { return u.game == nil })
}

func TestEscClosesTheQuestionThenTheDrawer(t *testing.T) {
	u := threeWorlds(t)
	u.chooseWorld("w1")
	u.drawer, u.removing = true, true
	u.escape()
	if u.removing || !u.drawer || u.at != atWorlds {
		t.Fatalf("the first Esc: asked %v, drawer %v, screen %d", u.removing, u.drawer, u.at)
	}
	u.escape()
	if u.drawer || u.at != atWorlds {
		t.Fatalf("the second Esc: drawer %v, screen %d", u.drawer, u.at)
	}
	u.escape()
	if u.at != atHome || len(u.worlds) != 3 {
		t.Errorf("the third Esc: screen %d, %d worlds", u.at, len(u.worlds))
	}
}

func TestTheWorldNameScreen(t *testing.T) {
	u := threeWorlds(t)
	u.renameWorld()
	if u.at != atWorldName || !u.renaming || u.worldCard.Text != "Willow Meadow" {
		t.Fatalf("rename: screen %d, renaming %v, text %q", u.at, u.renaming, u.worldCard.Text)
	}
	u.escape()
	if u.at != atWorlds || u.named(firstWorld) != "Willow Meadow" {
		t.Fatalf("Esc on the name screen: screen %d, name %q", u.at, u.named(firstWorld))
	}
	u.newWorld()
	if u.renaming || u.worldCard.Text != "" {
		t.Fatal("a new world starts with a name")
	}
	u.worldCard.Text = "Ember Hollow"
	u.wname.text = u.worldCard.Text
	u.nameWorld()
	if u.at != atWorlds || u.named(u.world) != "Ember Hollow" || len(u.worlds) != 4 {
		t.Errorf("a new world: screen %d, chosen %q, %d worlds", u.at, u.named(u.world), len(u.worlds))
	}
}

func TestEscFromFirstWorldReturnsToWorlds(t *testing.T) {
	u := readyUI(t, false)
	u.goTo(spotWorlds)
	u.newWorld()
	u.escape()
	if u.at != atWorlds {
		t.Fatal("Esc skipped Worlds")
	}
}
