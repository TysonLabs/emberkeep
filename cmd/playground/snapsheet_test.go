package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

func TestEachMomentIsJumpedToBeforeItsPicture(t *testing.T) {
	for k := range 4 {
		jump, take := -1, -1
		for f := range snapAfter + 5*shotEvery {
			if shotJump(f, k) {
				jump = f
			}
			if shotTake(f, k) {
				take = f
			}
		}
		if jump < 0 || take != jump+shotSettle || (k > 0 && jump <= snapAfter+(k-1)*shotEvery) {
			t.Errorf("moment %d: jumped to at frame %d, pictured at %d", k, jump, take)
		}
	}
}

func TestASheetOfWindowPicturesWrapsAtThree(t *testing.T) {
	for _, c := range []struct{ n, cols, rows int }{{2, 2, 1}, {3, 3, 1}, {4, 3, 2}, {7, 3, 3}} {
		w, h, cols := shotSheetSize(c.n, 550, 400)
		if cols != c.cols || w != shotGap+c.cols*(550+shotGap) || h != shotTitle+c.rows*(400+shotLabel+shotGap) {
			t.Errorf("%d pictures: %dx%d in %d columns", c.n, w, h, cols)
		}
	}
}

func TestMomentsAreLabelledAsOnAnActionSheet(t *testing.T) {
	c := newClip(pose.Motions["slash"], pose.Standard)
	tm, said, err := c.timeNamed("hit")
	if err != nil {
		t.Fatal(err)
	}
	label, hit := c.momentLabel(1, tm, said)
	if !hit || label != "2  332 ms  hit, strike  HIT" {
		t.Errorf("the hit is labelled %q, hit %v", label, hit)
	}
}
