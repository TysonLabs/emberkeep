package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var brown = rl.NewColor(120, 80, 40, 255)

func TestASlamThrowsUpItsOwnGround(t *testing.T) {
	g := fighter() // stands on stone
	g.mode = fighting
	g.fight.Aim(1)
	if !g.attack() {
		t.Fatal("the slam did not start")
	}
	act, _, _, _ := g.anim.Acting()
	for t0 := 0.0; t0 < act.HitTime()+0.05; t0 += 1.0 / 60 {
		g.animate(1.0 / 60)
	}
	want := impact.Throws[impact.Ground]
	if pieces(g) != want.Pieces || puffs(g) != want.Puffs || flashes(g) != 1 {
		t.Fatalf("a slam threw %d pieces, %d puffs, %d flashes", pieces(g), puffs(g), flashes(g))
	}
	stone := atlas.Average(world.Stone.Tile(world.FaceTop))
	for _, c := range g.thrown.PieceColours() {
		if c != stone {
			t.Errorf("a piece of stone ground is %v, want %v", c, stone)
		}
	}
	for i := 0; i < 60; i++ {
		g.animate(1.0 / 60)
	}
	if pieces(g)+puffs(g)+flashes(g) != 0 {
		t.Error("what the slam threw up is still there a second later")
	}
}

func TestShowSlamStillHasItsGroundFlash(t *testing.T) {
	g := fighter()
	g.mode = fighting
	showSlam(g)
	if flashes(g) != 1 {
		t.Fatalf("the -slam picture has %d ground flashes, want 1", flashes(g))
	}
	if age, last := g.thrown.Flash(0); !(age > 0 && age < last) {
		t.Errorf("the -slam picture's ground flash is at %v of %v seconds", age, last)
	}
}

func TestEffectsEndWhileFlying(t *testing.T) {
	g := fighter()
	g.flying = true
	g.thrown.Dust(g.eye, 1)
	g.update(false, false, float32(impact.PuffLife))
	if puffs(g) != 0 {
		t.Errorf("%d puffs remain after their lifetime in the flying view", puffs(g))
	}
}

func TestAHitOnATargetRaisesDustThere(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {pos: [3]float64{3, 11, 4}, health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if puffs(g) != 0 {
		t.Error("another player's hit raises dust")
	}
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if puffs(g) != impact.Throws[impact.Light].Puffs {
		t.Errorf("the player's swing raised %d puffs", puffs(g))
	}
	g.blow = 1
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 25, Health: 55})
	if puffs(g) != impact.Throws[impact.Light].Puffs+impact.Throws[impact.Heavy].Puffs {
		t.Errorf("after the slam there are %d puffs", puffs(g))
	}
	if pieces(g) != 0 {
		t.Error("a hit on a target threw pieces of ground")
	}
}

func TestWhatWasThrownStaysInTheOldWorld(t *testing.T) {
	g := fighter()
	g.thrown.Dust(g.eye, 2)
	g.thrown.Burst([][3]float32{{0, 1, 0}}, 0.5, g.eye, 3, func([3]float32) rl.Color { return brown })
	g.glow(impact.Light, g.eye)
	if !g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{1, 2, 3}}) {
		t.Fatal("the game did not enter the grounds")
	}
	if pieces(g)+puffs(g)+flashes(g) != 0 {
		t.Error("debris from the old world came along")
	}
	if g.glows.Count() != 0 {
		t.Error("a flash of light from the old world came along")
	}
}

// pieces, puffs and flashes count what the player's hits have thrown up.
func pieces(g *game) int  { n, _, _, _ := g.thrown.Counts(); return n }
func puffs(g *game) int   { _, n, _, _ := g.thrown.Counts(); return n }
func flashes(g *game) int { _, _, n, _ := g.thrown.Counts(); return n }
