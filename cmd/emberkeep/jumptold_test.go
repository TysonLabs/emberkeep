package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The game tells the server each jump, which "Jump 5 times" of The Statue Who
// Blinked counts: once for each, not while Space is held in the air.
func TestEveryJumpIsTold(t *testing.T) {
	g, asked := comboGame(t)
	told := func() (n int) {
		for _, r := range *asked {
			if r == proto.Request(proto.Motion{What: proto.MotionJump}) {
				n++
			}
		}
		return n
	}
	land := func() {
		for range 200 {
			g.tick(physics.Input{})
		}
	}
	land()
	if told() != 0 {
		t.Fatalf("standing still told %d jumps", told())
	}
	for i := 1; i <= 5; i++ {
		g.tick(physics.Input{Jump: true})
		for range 5 {
			g.tick(physics.Input{Jump: true}) // still held, in the air
		}
		if told() != i {
			t.Fatalf("jump %d: told %d", i, told())
		}
		land()
	}
	if g.tick(physics.Input{Hop: 3}); told() != 6 {
		t.Errorf("a high jump from something bouncy was not told")
	}
}
