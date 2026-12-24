package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/telegraph"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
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
	was := g.underSpot(spot)
	(&scene{}).queue(nil) // a frame in which nothing changed
	(&scene{}).remesh(g.valley, nil)
	if g.underSpot(spot) != was {
		t.Error("a frame with no change of the land works the ground out again")
	}
	g.valley.Set(ownX+3, 13, ownZ, world.Air)
	(&scene{}).queue([][3]int{{ownX / world.ChunkSize, 13 / world.ChunkSize, ownZ / world.ChunkSize}})
	if up := g.underSpot(spot).Rise(at[0]+3, at[2], at[1]); up != 2 {
		t.Errorf("a step that was dug is still %v up", up)
	}
	if g.underSpot(spotLook{at: at, radius: 4, form: proto.Triangle, fxOnly: true}) != nil {
		t.Error("a spot that draws nothing has ground")
	}
}

// A crater that grows back under a warning does not cover it: the sand is
// drawn over the carved blocks, which stay carved until it has grown.
func TestSandThatGrowsBackStaysUnderAWarning(t *testing.T) {
	g := fighter()
	now := 100.0
	g.wall = func() float64 { return now }
	g.at.realm = proto.Grounds
	var cells []proto.CarvedCell
	var blocks [][3]int
	for x := range 3 {
		b := [3]int{ownX + x, 10, ownZ}
		cells = append(cells, proto.CarvedCell{Block: b, Top: math.MaxUint64, Second: 0x0F0F0F0F0F0F0F0F})
		blocks = append(blocks, b)
	}
	at := [3]float64{ownX - 1.5, 11, ownZ + 0.5}
	ground := func(x, z float64) float64 {
		w := telegraph.Telegraph{Shape: telegraph.Shape{Form: telegraph.Circle, At: [3]float32{float32(at[0]), float32(at[1]), float32(at[2])}, Radius: 5}}
		if on := g.warned([]telegraph.Telegraph{w})[0].On; on != nil {
			return at[1] + on.Rise(x, z, at[1])
		}
		return at[1]
	}
	carved := proto.Carved{World: proto.Grounds, Cells: cells}
	g.hear([]proto.Event{carved})
	(&scene{}).queue(carve.Chunks(blocks))
	if y := ground(ownX+0.1, ownZ+0.1); y != 10.75 {
		t.Fatalf("in the crater the warning is at %v", y)
	}
	g.hear([]proto.Event{proto.Healed{World: proto.Grounds, Blocks: blocks}})
	for ; now <= 100+carve.Tuned().Regrow.GrowMs/1000+0.1; now += 1.0 / 30 {
		(&scene{}).queue(g.regrown(now))
		sand, _ := g.regrow.Geometry(now)
		for i := 0; i < len(sand.Positions); i += 3 {
			x, y, z := float64(sand.Positions[i]), float64(sand.Positions[i+1]), float64(sand.Positions[i+2])
			if on := ground(x, z); on < y-1e-6 {
				t.Fatalf("%.2f s on, the sand at %v, %v is at %v and the warning at %v", now-100, x, z, y, on)
			}
		}
	}
	g.regrow.Clear()
	g.hear([]proto.Event{carved, proto.Healed{World: proto.Grounds, Blocks: blocks}})
	ground(ownX+0.1, ownZ+0.1)
	g.hear([]proto.Event{carved})
	if y := ground(ownX+0.1, ownZ+0.1); y != 10.75 {
		t.Errorf("carved again as it grew, the warning is at %v", y)
	}
}

// The effects still lie on the ground after the player went to another world.
func TestEffectsLieOnTheGroundAfterTravel(t *testing.T) {
	g := onStair()
	if !g.enters(proto.Entered{World: proto.Grounds, At: g.player.Pos}) {
		t.Fatal("did not travel")
	}
	*g.valley = *onStair().valley
	if g.thrown.Lay == nil || g.thrown.Lay(g.player.Pos, 4) == nil {
		t.Error("the effects lie flat on a stair")
	}
}

// The ring that a bell leaves for a mix stands on the steps, as the bell's
// own did.
func TestABellsLeftRingStandsOnTheSteps(t *testing.T) {
	g := onStair()
	at := g.player.Pos
	g.hearsRing(proto.Spot{ID: 7, Who: me, Family: progress.WardingBell, Skill: 1, At: at, Radius: 5, From: 100, Until: 100.3, Heal: true})
	still := combat.BuiltMixes().Of("ding_a_zap").Still
	for _, s := range g.volleyAt(100.3 + still/2).spots {
		if s.mix != ringsOn {
			continue
		}
		if s.on == nil {
			t.Fatal("the ring is flat on a stair")
		}
		lying(s, func() {
			if y := standsLow(v3([3]float64{at[0] + 5, at[1] + 0.16, at[2]})).Y; float64(y) < at[1]+5 {
				t.Errorf("the bead on the fifth step is at %v", y)
			}
		})
		return
	}
	t.Fatal("no ring")
}
