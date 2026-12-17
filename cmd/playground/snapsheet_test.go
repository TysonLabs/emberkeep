package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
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

func TestJumpingToAShotRefreshesTheOverlayCounts(t *testing.T) {
	v := viewer{clip: newClip(pose.Motions["slash"], pose.Standard)}
	frame := snapAfter + shotEvery - shotSettle
	v.fp.countedAt = frame
	v.jumpForShot(shot{t: pose.Slash.HitTime()}, frame)
	if v.clock != pose.Slash.HitTime() || !v.paused {
		t.Fatalf("jumped to %v, paused %v", v.clock, v.paused)
	}
	if frame >= v.fp.countedAt {
		t.Errorf("the overlay count from frame %d still looks current at frame %d", v.fp.countedAt, frame)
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

func TestDefeatMomentsCanBePickedForSheetsAndSnapshots(t *testing.T) {
	fx := preview{defeat: true}
	r := request{
		kind: "motion", model: 0, motion: "stand", item: -1,
		kinds: []*creature.Kind{creature.Sproutling}, at: []string{"100"}, fx: fx,
	}
	cells, _, err := r.cells(nil, nil, pose.Body{})
	if err != nil {
		t.Fatalf("defeat sheet: %v", err)
	}
	if len(cells) != 1 || math.Abs(cells[0].since-0.1) > nearly || cells[0].beast == nil {
		t.Fatalf("defeat sheet moment: %+v", cells)
	}

	v := viewer{beast: creature.Animator{Kind: creature.Sproutling}, motions: creature.MotionNames(), fx: fx}
	v.motion = slices.Index(v.motions, "stand")
	shots, err := v.snapShots([]string{"100"})
	if err != nil {
		t.Fatalf("defeat snapshot: %v", err)
	}
	if len(shots) != 1 || math.Abs(shots[0].t-0.1) > nearly {
		t.Fatalf("defeat snapshot moment: %+v", shots)
	}
}
