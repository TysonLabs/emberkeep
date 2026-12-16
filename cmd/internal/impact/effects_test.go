package impact

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var brown = rl.NewColor(120, 80, 40, 255)

func TestPiecesFlyOutFallBounceOnceAndGo(t *testing.T) {
	var e Effects
	squares := [][3]float32{{10, 5, 0}, {10.5, 5, 0}, {10, 5, 0.5}}
	e.Burst(squares, 0.5, [3]float64{8, 5, 0.25}, 10, func([3]float32) rl.Color { return brown })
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
		e.Pass(1.0 / 60)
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
	e.Pass(0.02)
	if len(e.pieces) != 0 {
		t.Errorf("%d pieces after 700 ms", len(e.pieces))
	}
}

func TestThereAreNeverTooManyPieces(t *testing.T) {
	var e Effects
	sq := [][3]float32{{0, 1, 0}}
	for i := 0; i < 10; i++ {
		e.Burst(sq, 0.5, [3]float64{-1, 1, 0}, 10, func([3]float32) rl.Color { return brown })
		e.Dust([3]float64{}, 6)
	}
	if len(e.pieces) != maxPieces || len(e.puffs) != maxPuffs {
		t.Errorf("%d pieces and %d puffs, want at most %d and %d", len(e.pieces), len(e.puffs), maxPieces, maxPuffs)
	}
	e.Burst(nil, 0.5, [3]float64{}, 10, nil) // nothing to throw from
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
	}{{0, 0, 0.8}, {0.13, 1, 0.904}, {0.26, 2, 1.008}, {0.49, 3, 1.192}, {0.6, 3, 1.2}} {
		f, size, _ := puffLook(c.age)
		if f != c.frame || !near(size, c.size, 1e-9) {
			t.Errorf("a puff at %v s is frame %d at %v, want %d at %v", c.age, f, size, c.frame, c.size)
		}
	}
}

// A clone goes on exactly as the one it was cloned from, and changing one
// leaves the other as it was.
func TestACloneGoesOnAsTheOriginalAndSharesNothing(t *testing.T) {
	var e Effects
	sq := [][3]float32{{0, 1, 0}, {0.5, 1, 0}}
	e.Burst(sq, 0.5, [3]float64{-2, 1, 0}, 6, func([3]float32) rl.Color { return brown })
	e.Dust([3]float64{1, 1, 1}, 3)
	e.CrackUnder(sq, 0.5)
	e.Pass(0.1)
	c := e.Clone()
	for range 10 {
		e.Pass(1.0 / 60)
		c.Pass(1.0 / 60)
	}
	if len(c.pieces) != len(e.pieces) || c.pieces[0] != e.pieces[0] || c.puffs[0] != e.puffs[0] || c.seed != e.seed {
		t.Fatal("a clone went on differently from the original")
	}
	c.pieces[0].pos[0] = 99
	c.Dust([3]float64{}, 1)
	if e.pieces[0].pos[0] == 99 || len(e.puffs) == len(c.puffs) {
		t.Error("changing a clone changed the original")
	}
	if pe, _, _, ce := e.Counts(); pe == 0 || ce == 0 {
		t.Error("the original lost its pieces or cracks")
	}
}
