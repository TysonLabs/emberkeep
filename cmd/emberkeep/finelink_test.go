package main

import (
	"bytes"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// TestTheToolsAndTheServerAgreeOnFineDetail: a small thing, paint, a small
// cube and a take, each a press of its own on the player's land. The server
// does the same as the game did and has nothing to put right, and Ctrl+Z and
// Ctrl+Y go back and forth one press at a time (docs/fine-building.md).
func TestTheToolsAndTheServerAgreeOnFineDetail(t *testing.T) {
	oldPlayers, oldJoin, oldMe := startPlayers, joinAddr, me
	startPlayers, joinAddr = 2, ""
	defer func() { startPlayers, joinAddr, me = oldPlayers, oldJoin, oldMe }()
	link, welcome, valley, _, err := enter(5, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	me = welcome.You
	l := worldgen.New(5, 2)
	g := newGame(l, valley, welcome.At[0], welcome.At[2])
	g.link = link
	x, z := l.Grid().Centre(hexgrid.Old.Place(me))
	floor := [3]int{int(x) + 41, 0, int(z) + 39}
	floor[1] = l.Ground(floor[0], floor[2]) + 2
	g.player.Pos = atf(floor, -4, 0, 0.5)
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from

	// A wall of brick, in both worlds.
	brickWall(g, floor)
	for dy := range 5 {
		for dz := -3; dz <= 3; dz++ {
			g.tell(proto.Place{Cell: [3]int{floor[0] + 1, floor[1] + dy, floor[2] + dz}, Size: 1, Block: world.Brick})
		}
	}
	g.hear(link.Events())

	wall := [3]int{floor[0] + 1, floor[1] + 2, floor[2]}
	near := func() (b []byte) {
		for dx := -1; dx <= 1; dx++ {
			for dy := -2; dy <= 2; dy++ {
				for dz := -3; dz <= 3; dz++ {
					b = g.valley.AppendCell(b, wall[0]+dx, wall[1]+dy, wall[2]+dz)
				}
			}
		}
		return b
	}
	aimLantern := func() {
		g.bar[g.slot] = proto.BarSlot{Kind: proto.BarFitting, Index: testLantern}
		g.point(atf(floor, -4, 2, 0.5), atf(floor, 1, 2.5, 0.5))
	}
	states := [][]byte{near()}
	for _, p := range []struct {
		name  string
		press [2]bool
		do    func() build.Edit
	}{
		{"place a lantern", [2]bool{false, true}, func() build.Edit {
			aimLantern()
			return g.placeSmall()
		}},
		{"paint the wall", [2]bool{false, true}, func() build.Edit {
			g.brush, g.paint = world.Parts, true
			defer func() { g.paint = false }()
			g.bar[g.slot] = proto.BarSlot{Kind: proto.BarBlock, Index: 0} // planks
			g.target = aimAt(wall, [3]int{wall[0] - 1, wall[1], wall[2]})
			return g.paintSpot()
		}},
		{"paint one small cube", [2]bool{false, true}, func() build.Edit {
			g.brush, g.paint = 1, true
			defer func() { g.paint = false }()
			g.bar[g.slot] = proto.BarSlot{Kind: proto.BarBlock, Index: 1} // brick
			g.target.tiny, g.target.piece = true, build.Piece{Cell: wall, Sub: [3]int{0, 2, 3}}
			return g.paintSpot()
		}},
		{"take the lantern", [2]bool{true, false}, func() build.Edit {
			aimLantern()
			return g.leftClick(true)
		}},
	} {
		g.markStep(true, p.press)
		if e := p.do(); e.Changed != 1 {
			t.Fatalf("%s: changed %d, said %q", p.name, e.Changed, g.said)
		}
		if again := g.hear(link.Events()); again != nil {
			t.Errorf("%s: the server put right %v", p.name, again)
		}
		states = append(states, near())
	}
	for i := len(states) - 2; i >= 0; i-- {
		g.undoKeys(true, false, true, false)
		if g.hear(link.Events()); !bytes.Equal(near(), states[i]) {
			t.Fatalf("undo did not give back the wall as it was after %d presses", i)
		}
	}
	for i := 1; i < len(states); i++ {
		g.undoKeys(true, false, false, true)
		if g.hear(link.Events()); !bytes.Equal(near(), states[i]) {
			t.Fatalf("redo did not give the wall as it was after %d presses", i)
		}
	}
}
