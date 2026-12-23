//go:build w3

package main

// What the tools builder must make true (docs/fine-building.md, "The left
// button"). Run with go test -tags w3 -run TestFineTools ./cmd/emberkeep.
// When they pass, take the tag off.

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A lamp in front of a wall, the brush a new player starts with, and the
// left button: the lamp is gone, and the wall is whole, after a click and
// after half a second. So it is with a lamp and with a block in hand.
func TestFineToolsTheLeftButtonTakesTheLampAndNotTheWall(t *testing.T) {
	for _, hand := range []proto.BarSlot{{Kind: proto.BarFitting, Index: int(world.LitFitting)}, {Kind: proto.BarBlock}} {
		for _, frames := range []int{1, 30} { // of 1/60 s
			g, floor := buildGame(t)
			link := new(said)
			g.link = link
			g.bar[g.slot] = hand
			if g.brush != build.DefaultBrush {
				t.Fatal("this is not the brush a player starts with")
			}
			for dy := range 4 {
				for dz := -2; dz <= 2; dz++ {
					for dx := range 2 {
						g.valley.Set(floor[0]+1+dx, floor[1]+dy, floor[2]+dz, world.Brick)
					}
				}
			}
			home := [3]int{floor[0], floor[1] + 1, floor[2]}
			lamp := world.Fitting{ID: world.LitFitting, At: [3]uint8{12, 6, 6}, Turn: 1}
			if !g.valley.AddFitting(home[0], home[1], home[2], lamp) {
				t.Fatal("no lamp")
			}
			bricks := func() (n int) {
				for _, b := range snapshot(g.valley, [3]int{floor[0], floor[1], floor[2] - 3}, [3]int{floor[0] + 3, floor[1] + 5, floor[2] + 3}) {
					if b == world.Brick {
						n++
					}
				}
				return n
			}
			was := bricks()
			// The line of aim goes through the lamp to the wall behind it.
			s := world.Voxels
			g.rayFrom = [3]float64{float64(home[0]) - 3, float64(home[1]) + 8.0/float64(s), float64(home[2]) + 8.0/float64(s)}
			g.rayDir = [3]float64{1, 0, 0}
			g.target = aimAt([3]int{home[0] + 1, home[1], home[2]}, home)
			for i := range frames {
				if dig, _ := g.buildButtons(true, [2]bool{i == 0, false}, [2]bool{frames > 1, false}, 1.0/60); dig {
					g.leftClick(i == 0)
				}
			}
			if len(g.valley.Fittings(home[0], home[1], home[2])) != 0 {
				t.Errorf("with %+v in hand, %d frames: the lamp is still there", hand, frames)
			}
			if n := bricks(); n != was {
				t.Errorf("with %+v in hand, %d frames: %d blocks of the wall are gone", hand, frames, was-n)
			}
			if len(link.asked) != 1 || link.asked[0] != proto.Request(proto.TakeFitting{Cell: home, Fitting: lamp}) {
				t.Errorf("with %+v in hand, %d frames: the server was asked %#v", hand, frames, link.asked)
			}
		}
	}
}
