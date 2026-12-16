package impact

import "testing"

func TestCrackStagesFollowTheDepth(t *testing.T) {
	for depth, want := range map[int]int{1: 1, 2: 1, 3: 2, 4: 2, 5: 3, 8: 3} {
		if got := crackStage(depth); got != want {
			t.Errorf("crackStage(%d) = %d, want %d", depth, got, want)
		}
	}
	if crackShare(0) != 1 || crackShare(crackHold-crackFade) != 1 || crackShare(crackHold) != 0 {
		t.Error("a crack does not stay whole, then fade to nothing at the end")
	}
	if s := crackShare(crackHold - crackFade/2); s < 0.49 || s > 0.51 {
		t.Errorf("halfway through the fade a crack is %v opaque", s)
	}
}

// slamSquares gives a shape of quarter squares over a 4x4 patch of ground
// at height 10, its middle at 102, 52.
func slamSquares() [][3]float32 {
	var out [][3]float32
	for x := float32(100); x < 104; x += 0.25 {
		for z := float32(50); z < 54; z += 0.25 {
			out = append(out, [3]float32{x, 10, z})
		}
	}
	return out
}

func TestASlamCracksTheBlocksUnderItsMiddle(t *testing.T) {
	got := underShape(slamSquares(), 0.25, crackBlocks)
	if len(got) != crackBlocks {
		t.Fatalf("%d blocks under the shape, want %d", len(got), crackBlocks)
	}
	for _, b := range got {
		if b.y != 9 {
			t.Errorf("block %v is not the one whose top is the ground", b)
		}
		if b.x < 101 || b.x > 102 || b.z < 51 || b.z > 52 {
			if b.x < 100 || b.x > 103 || b.z < 50 || b.z > 53 {
				t.Errorf("block %v is outside the shape", b)
			}
		}
	}
	middle := map[block]bool{{101, 9, 51}: true, {102, 9, 51}: true, {101, 9, 52}: true, {102, 9, 52}: true}
	for _, b := range got[:4] {
		if !middle[b] {
			t.Errorf("the first blocks are not the middle four: %v", got)
			break
		}
	}
	if underShape(nil, 1, 6) != nil || underShape(slamSquares(), 0.25, 0) != nil {
		t.Error("cracks from no shape")
	}
}

func TestCracksDeepenOnlyToHalfAndGoAfterTheirTime(t *testing.T) {
	var e Effects
	e.CrackUnder(slamSquares(), 0.25)
	if len(e.cracks) != crackBlocks || e.cracks[0].depth != heavyDepth+1 || e.cracks[1].depth != heavyDepth {
		t.Fatalf("one slam: %+v", e.cracks)
	}
	e.passCracks(5)
	for range 5 {
		e.CrackUnder(slamSquares(), 0.25)
	}
	if len(e.cracks) != crackBlocks {
		t.Fatalf("slams on the same blocks made %d cracks", len(e.cracks))
	}
	for _, c := range e.cracks {
		if c.depth != deepest || c.age != 0 {
			t.Errorf("crack %+v: not as deep as a chip may go, or its time not started again", c)
		}
	}
	e.passCracks(crackHold - 0.01)
	if len(e.cracks) != crackBlocks {
		t.Fatal("cracks went before their time")
	}
	e.passCracks(0.02)
	if len(e.cracks) != 0 {
		t.Error("cracks stayed after their time")
	}
}

func TestCracksAreCapped(t *testing.T) {
	var e Effects
	for i := range maxCracks/crackBlocks + 3 {
		var sq [][3]float32
		for _, q := range slamSquares() {
			sq = append(sq, [3]float32{q[0] + float32(10*i), q[1], q[2]})
		}
		e.CrackUnder(sq, 0.25)
	}
	if len(e.cracks) != maxCracks {
		t.Errorf("%d cracks, want the cap of %d", len(e.cracks), maxCracks)
	}
	if e.cracks[len(e.cracks)-1].at.x < 100+10*(maxCracks/crackBlocks) {
		t.Error("the newest cracks were dropped, not the oldest")
	}
}
