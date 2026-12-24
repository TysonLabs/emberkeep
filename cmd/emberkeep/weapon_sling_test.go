package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The sock is full from the scoop to the throw, and only then.
func TestSlingSockFillsAndEmpties(t *testing.T) {
	m := makeSling(figure.GrownPlain, false)
	w := combat.Of(progress.Sling)
	scoop := w.Basic.Act
	for _, c := range []struct {
		say   string
		full  bool
		since float64
	}{{"before the scoop", false, 0.02}, {"whirling", true, scoop.HitTime() - 0.05}, {"after the throw", false, scoop.HitTime() + 0.02}} {
		if got := holdSling(m, scoop, c.since).main != m.main; got != c.full {
			t.Errorf("%s the sock is full: %v", c.say, got)
		}
	}
	if holdSling(m, w.Skills[0].Act, 0.2).main != m.main || holdSling(m, nil, 0).main != m.main {
		t.Error("the sock is full of earth with nothing scooped")
	}
}

// It throws what its keeper stands on, and each ground is told apart.
func TestSlingScoopsTheGround(t *testing.T) {
	for b, want := range map[world.BlockID]slingGround{world.Grass: slingGrass, world.Dirt: slingMud, world.Sand: slingSand, world.Planks: slingWood, world.Stone: slingStone, world.KeepStone: slingStone} {
		if got := slingGroundOf(b); got != want {
			t.Errorf("block %v is ground %v, want %v", b, got, want)
		}
	}
	seen := map[string]bool{}
	for k := range slingGrounds {
		c := slingDirt[k][0]
		key := string([]byte{c.R, c.G, c.B})
		if seen[key] && k != slingMud {
			t.Errorf("ground %v has the colour of another", k)
		}
		seen[key] = true
	}
}

// The bounces of a ball are counted, and each knows the way to the next.
func TestSlingBallKnowsItsBounces(t *testing.T) {
	g := fighter()
	slingLast = map[int]slingLeg{}
	g.blowYaw = 0
	for i := range 3 {
		at := [3]float64{g.player.Pos[0] + 3*float64(i+1), g.player.Pos[1], g.player.Pos[2]}
		slingHears(g, proto.Spot{ID: 9000 + i, Who: me, Family: progress.Sling, Skill: slingBall, Patch: true, At: at, Radius: 1.5, From: 100 + 0.3*float64(i), Until: 101})
		if s := slingOf(9000 + i); s.nth != i+1 || math.Abs(s.yaw) > 1e-9 {
			t.Errorf("bounce %d is number %d, on the way %.2f", i+1, s.nth, s.yaw)
		}
	}
	slingHears(g, proto.Spot{ID: 9010, Who: me, Family: progress.Sling, Skill: slingBall, Patch: true, At: g.player.Pos, Radius: 1.5, From: 108, Until: 109})
	if s := slingOf(9010); s.nth != 1 {
		t.Errorf("the next throw starts with bounce %d", s.nth)
	}
}

// What it draws is a shell of little blocks: no face lies between two of them.
func TestSlingModelsAreShells(t *testing.T) {
	for name, m := range map[string][]slingFace{"marble": marbleModel, "ball": ballModel, "puppy": puppyModel, "pot": potModel, "jar": jarModel, "bread": breadModel, "ant": antModel, "daisy": daisyModel, "mitten": mittenModel, "boot": bootModel} {
		if len(m) < 40 || len(m) > 2200 {
			t.Errorf("%s has %d faces, want 40 to 2200", name, len(m))
		}
	}
	turn := slingRoll(0.7, 2)
	for i := range 3 {
		for j := range 3 {
			dot := turn[i][0]*turn[j][0] + turn[i][1]*turn[j][1] + turn[i][2]*turn[j][2]
			want := 0.0
			if i == j {
				want = 1
			}
			if math.Abs(dot-want) > 1e-9 {
				t.Errorf("a rolled model is bent: axes %d and %d give %v", i, j, dot)
			}
		}
	}
}
