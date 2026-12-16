package main

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

var brown = rl.NewColor(120, 80, 40, 255)

func TestPiecesFlyOutFallBounceOnceAndGo(t *testing.T) {
	var e effects
	squares := [][3]float32{{10, 5, 0}, {10.5, 5, 0}, {10, 5, 0.5}}
	e.burst(squares, 0.5, [3]float64{8, 5, 0.25}, 10, func([3]float32) rl.Color { return brown })
	if len(e.pieces) != 10 {
		t.Fatalf("%d pieces thrown, want 10", len(e.pieces))
	}
	for _, p := range e.pieces {
		if p.vel[0] <= 0 {
			t.Errorf("a piece flies back toward the one who struck: %v", p.vel)
		}
		if p.vel[1] < 2 || p.vel[1] > 3 {
			t.Errorf("a piece goes up at %v, want 2 to 3", p.vel[1])
		}
		if p.colour != brown {
			t.Errorf("a piece is %v, not the ground's colour", p.colour)
		}
	}
	bounces := 0
	for i := 0; i < 41; i++ { // 0.683 s
		e.pass(1.0 / 60)
		for _, p := range e.pieces {
			if p.pos[1] < p.floor-1e-9 {
				t.Fatalf("a piece fell through the ground: %v < %v", p.pos[1], p.floor)
			}
			if p.bounced {
				bounces++
			}
		}
	}
	if bounces == 0 {
		t.Error("no piece bounced")
	}
	if len(e.pieces) != 10 {
		t.Errorf("%d pieces before their time is up", len(e.pieces))
	}
	e.pass(0.02)
	if len(e.pieces) != 0 {
		t.Errorf("%d pieces after 700 ms", len(e.pieces))
	}
}

func TestThereAreNeverTooManyPieces(t *testing.T) {
	var e effects
	sq := [][3]float32{{0, 1, 0}}
	for i := 0; i < 10; i++ {
		e.burst(sq, 0.5, [3]float64{-1, 1, 0}, 10, func([3]float32) rl.Color { return brown })
		e.dust([3]float64{}, 6)
	}
	if len(e.pieces) != maxPieces || len(e.puffs) != maxPuffs {
		t.Errorf("%d pieces and %d puffs, want at most %d and %d", len(e.pieces), len(e.puffs), maxPieces, maxPuffs)
	}
	e.burst(nil, 0.5, [3]float64{}, 10, nil) // nothing to throw from
}

func TestHowPiecesAndPuffsLookOverTime(t *testing.T) {
	if s, a := pieceLook(0.25, 0.3); s != 0.25 || a != 1 {
		t.Errorf("a piece at 300 ms is %v at %v", s, a)
	}
	if s, a := pieceLook(0.2, debrisWhole+(debrisLife-debrisWhole)/2); !near(s, 0.1, 1e-9) || !near(a, 0.5, 1e-9) {
		t.Errorf("half way through its fade a piece is %v at %v", s, a)
	}
	if s, _ := pieceLook(0.2, 1); s != 0 {
		t.Errorf("an old piece is %v", s)
	}
	for _, c := range []struct {
		age   float64
		frame int
		size  float64
	}{{0, 0, 0.6}, {0.13, 1, 0.756}, {0.26, 2, 0.912}, {0.49, 3, 1.188}, {0.6, 3, 1.2}} {
		f, size, _ := puffLook(c.age)
		if f != c.frame || !near(size, c.size, 1e-9) {
			t.Errorf("a puff at %v s is frame %d at %v, want %d at %v", c.age, f, size, c.frame, c.size)
		}
	}
}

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
	want := hitThrow[groundHit]
	if len(g.thrown.pieces) != want.pieces || len(g.thrown.puffs) != want.puffs || len(g.thrown.flashes) != 1 {
		t.Fatalf("a slam threw %d pieces, %d puffs, %d flashes", len(g.thrown.pieces), len(g.thrown.puffs), len(g.thrown.flashes))
	}
	stone := atlas.Average(world.Stone.Tile(world.FaceTop))
	for _, p := range g.thrown.pieces {
		if p.colour != stone {
			t.Errorf("a piece of stone ground is %v, want %v", p.colour, stone)
		}
	}
	for i := 0; i < 60; i++ {
		g.animate(1.0 / 60)
	}
	if len(g.thrown.pieces)+len(g.thrown.puffs)+len(g.thrown.flashes) != 0 {
		t.Error("what the slam threw up is still there a second later")
	}
}

func TestShowSlamStillHasItsGroundFlash(t *testing.T) {
	g := fighter()
	g.mode = fighting
	showSlam(g)
	if len(g.thrown.flashes) != 1 {
		t.Fatalf("the -slam picture has %d ground flashes, want 1", len(g.thrown.flashes))
	}
	if f := g.thrown.flashes[0]; !(f.age > 0 && f.age < f.last) {
		t.Errorf("the -slam picture's ground flash is at %v of %v seconds", f.age, f.last)
	}
}

func TestEffectsEndWhileFlying(t *testing.T) {
	g := fighter()
	g.flying = true
	g.thrown.dust(g.eye, 1)
	g.update(false, false, puffLife)
	if len(g.thrown.puffs) != 0 {
		t.Errorf("%d puffs remain after their lifetime in the flying view", len(g.thrown.puffs))
	}
}

func TestAHitOnATargetRaisesDustThere(t *testing.T) {
	g := fighter()
	g.things = map[int]*seen{7: {pos: [3]float64{3, 11, 4}, health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if len(g.thrown.puffs) != 0 {
		t.Error("another player's hit raises dust")
	}
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if len(g.thrown.puffs) != hitThrow[lightHit].puffs {
		t.Errorf("the player's swing raised %d puffs", len(g.thrown.puffs))
	}
	g.blow = 1
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 25, Health: 55})
	if len(g.thrown.puffs) != hitThrow[lightHit].puffs+hitThrow[heavyHit].puffs {
		t.Errorf("after the slam there are %d puffs", len(g.thrown.puffs))
	}
	if len(g.thrown.pieces) != 0 {
		t.Error("a hit on a target threw pieces of ground")
	}
}

func TestWhatWasThrownStaysInTheOldWorld(t *testing.T) {
	g := fighter()
	g.thrown.dust(g.eye, 2)
	g.thrown.burst([][3]float32{{0, 1, 0}}, 0.5, g.eye, 3, func([3]float32) rl.Color { return brown })
	if !g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{1, 2, 3}}) {
		t.Fatal("the game did not enter the grounds")
	}
	if len(g.thrown.pieces)+len(g.thrown.puffs)+len(g.thrown.flashes) != 0 {
		t.Error("debris from the old world came along")
	}
}
