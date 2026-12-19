package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/smallmap"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheSmallMapIsTopRight(t *testing.T) {
	if r := planSmallMap(1280); r != (ui.Rect{X: 1104, Y: 16, W: 160, H: 160}) {
		t.Errorf("at 1280 by 720 the map is %+v, want 160 square 16 from the top and right", r)
	}
	// The design areas of 1024x600, 1280x720 and 1920x1080 (1280x720 at
	// scale 1.5): the map keeps clear of the other parts of the HUD.
	for _, a := range [][2]float32{{1024, 600}, {1280, 720}, {1366, 768}} {
		w, h := a[0], a[1]
		r := planSmallMap(w)
		if r.X+r.W != w-hudMargin || r.Y != hudMargin {
			t.Errorf("%v: the map %+v is not 16 from the top right", a, r)
		}
		band := ui.FightBand(3, w, h)
		if r.Y+r.H >= band.Y {
			t.Errorf("%v: the map's foot %v reaches the fighting bar at %v", a, r.Y+r.H, band.Y)
		}
		// The land border's label is centred at borderTop; it is well under
		// 300 wide.
		if r.X < w/2+150 {
			t.Errorf("%v: the map at %v could meet the land border's label", a, r.X)
		}
		// The health and the debug hint are at the bottom left.
		if hp := planHealth(ui.FightRow(3, w, h)[0]); hp.frame.Y < r.Y+r.H {
			t.Errorf("%v: the health %+v is beside the map", a, hp.frame)
		}
	}
}

func TestTheSmallMapShowsOnTheLandInBothModes(t *testing.T) {
	g := &game{valley: new(world.World), mode: fighting, at: travel{realm: proto.Land}}
	if !g.smallMapShown() {
		t.Error("not shown on the land in fighting mode")
	}
	if g.mode = building; !g.smallMapShown() {
		t.Error("not shown on the land in build mode")
	}
	for name, change := range map[string]func(g *game){
		"the training grounds": func(g *game) { g.at.realm = proto.Grounds },
		"the workshop":         func(g *game) { g.at.realm = proto.Workshop },
		"the game menu":        func(g *game) { g.menu.open = true },
		"on the way":           func(g *game) { g.at.asked = 1 },
		"arriving":             func(g *game) { g.at.arriving = 3 },
	} {
		g := &game{valley: new(world.World), mode: fighting, at: travel{realm: proto.Land}}
		change(g)
		if g.smallMapShown() {
			t.Errorf("shown in %s", name)
		}
	}
}

func TestSmallMarksArePinnedInsideThePicture(t *testing.T) {
	pic := planSmallMap(1280).Inset(smallInset)
	x, y, out := smallPlace(pic, 0, 0)
	if out || x != pic.X+pic.W/2 || y != pic.Y+pic.H/2 {
		t.Errorf("the player's own place is %v, %v (out %v), want the middle", x, y, out)
	}
	// North is up: a thing north of the player (lower z) is above the middle.
	if _, y, _ := smallPlace(pic, 0, -20); y >= pic.Y+pic.H/2 {
		t.Errorf("a thing 20 blocks north is at y %v, under the middle", y)
	}
	for _, d := range [][2]float64{{1000, 0}, {-1000, 400}, {300, -3000}, {-500, -500}} {
		x, y, out := smallPlace(pic, d[0], d[1])
		if !out {
			t.Errorf("%v is not pinned", d)
		}
		if x-smallPin/2 < pic.X-0.01 || x+smallPin/2 > pic.X+pic.W+0.01 || y-smallPin/2 < pic.Y-0.01 || y+smallPin/2 > pic.Y+pic.H+0.01 {
			t.Errorf("%v is pinned at %v, %v: outside the picture %+v", d, x, y, pic)
		}
	}
	// A thing just inside the edge is drawn where it is.
	if _, _, out := smallPlace(pic, smallmap.Across/2-8, 0); out {
		t.Error("a thing inside the picture is pinned")
	}
}

func TestPinnedMarkOutlineStaysInsideThePicture(t *testing.T) {
	pic := planSmallMap(1280).Inset(smallInset)
	// The outer triangle's tip is the point furthest from the mark's
	// centre. Keeping a circle of that radius inside keeps every winding
	// and direction of the outlined mark inside.
	const reach = (smallPin + 3*smallEdge) * 0.6
	for _, d := range [][2]float64{{1000, 0}, {-1000, 0}, {0, 1000}, {0, -1000}, {1000, 1000}} {
		x, y, out := smallPlace(pic, d[0], d[1])
		if !out {
			t.Fatalf("%v is not pinned", d)
		}
		if x-reach < pic.X-0.01 || x+reach > pic.X+pic.W+0.01 || y-reach < pic.Y-0.01 || y+reach > pic.Y+pic.H+0.01 {
			t.Errorf("%v outline centred at %v, %v reaches outside the picture %+v", d, x, y, pic)
		}
	}
}

func TestTheSmallMapForgetsChangedChunks(t *testing.T) {
	w := new(world.World)
	for x := 480; x < 520; x++ {
		for z := 480; z < 520; z++ {
			w.Set(x, 9, z, world.Grass)
		}
	}
	var s scene
	s.small.m.Update(w, 500, 500, 0)
	w.Set(500, 10, 500, world.Brick)
	s.queue([][3]int{{500 / world.ChunkSize, 0, 500 / world.ChunkSize}})
	if !s.small.m.Update(w, 500, 500, smallmap.Every) {
		t.Error("a changed chunk queued for meshing did not build the small map again")
	}
}
