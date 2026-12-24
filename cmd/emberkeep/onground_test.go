package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// onStair is a keeper at the foot of a stair that goes up a block for each
// block toward +X.
func onStair() *game {
	g := fighter()
	for x := 1; x <= 10; x++ {
		for z := -12; z <= 12; z++ {
			for y := range x {
				g.valley.Set(ownX+x, 11+y, ownZ+z, world.Stone)
			}
		}
	}
	return g
}

// #506: the aimed slam lies on each step of a stair, and does not end where
// the stair is higher than a jump.
func TestTheAimedShapeGoesUpAStair(t *testing.T) {
	g := onStair()
	g.mode = fighting
	g.fight.Aim(1)
	s := g.cover()
	if s == nil || s.On == nil {
		t.Fatalf("the slam's shape is flat on a stair: %+v", s)
	}
	steps := map[int]bool{}
	for _, q := range s.Squares {
		x := int(q[0]+impact.Step/2) - ownX
		if want := float32(11 + x); q[1] != want {
			t.Fatalf("the square %d blocks on is at %v, and the step there is at %v", x, q[1], want)
		}
		steps[x] = true
	}
	if !steps[5] {
		t.Errorf("the shape ends on the way up: it is on %v", steps)
	}
}

// #506: a skill's spot and an enemy's warning get the ground they lie on,
// which follows a change of the land. On a flat floor they are drawn as
// they always were, at no cost.
func TestSpotsAndWarningsGetTheirGround(t *testing.T) {
	at := [3]float64{ownX + 0.5, 11, ownZ + 0.5}
	spot := spotLook{at: at, radius: 4}
	strip := spotLook{at: at, length: 6, width: 2}
	warning := func(g *game) *telegraph.Telegraph {
		w := telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{float32(at[0]), float32(at[1]), float32(at[2])}, Radius: 4}}
		return &g.warned([]telegraph.Telegraph{w})[0]
	}
	flat := fighter()
	if flat.underSpot(spot) != nil || flat.underSpot(strip) != nil || warning(flat).On != nil {
		t.Error("a flat floor cuts the shapes into pieces")
	}
	g := onStair()
	for name, s := range map[string]spotLook{"circle": spot, "strip": strip} {
		p := g.underSpot(s)
		if p == nil {
			t.Fatalf("the %s is flat on a stair", name)
		}
		if up := p.Rise(at[0]+3, at[2], at[1]); up != 3 {
			t.Errorf("the %s is %v up on the third step", name, up)
		}
	}
	if on := warning(g).On; on == nil || on.Rise(at[0]+3, at[2], at[1]) != 3 {
		t.Error("the warning is not on the third step")
	}
	if g.underSpot(spot) != g.underSpot(spot) {
		t.Error("the same spot's ground is worked out again")
	}
	g.valley.Set(ownX+3, 13, ownZ, world.Air)
	(&scene{}).queue(nil)
	if up := g.underSpot(spot).Rise(at[0]+3, at[2], at[1]); up != 2 {
		t.Errorf("a step that was dug is still %v up", up)
	}
	if g.underSpot(spotLook{at: at, radius: 4, form: proto.Triangle, fxOnly: true}) != nil {
		t.Error("a spot that draws nothing has ground")
	}
}
