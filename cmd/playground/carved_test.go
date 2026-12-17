package main

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestCarvedSheetClocksFollowTheShownMoment(t *testing.T) {
	k := creature.Cinderhound
	src, ok := carveOf(k, "attack")
	if !ok {
		t.Fatal("the Cinderhound attack does not carve")
	}
	cells, _, err := (request{kind: "motion", motion: "attack", frames: 8, every: 0.05}).beastCells(k)
	if err != nil {
		t.Fatal(err)
	}
	var after bool
	for _, c := range cells {
		if c.act != nil && c.clock != c.since {
			t.Errorf("attack cell at %.3f s draws carved ground at %.3f s", c.since, c.clock)
		}
		after = after || c.clock >= src.at
	}
	if !after {
		t.Fatal("the attack sheet has no carved-ground frame at or after the hit")
	}

	at, _, err := (request{kind: "motion", motion: "attack", at: []string{fmt.Sprintf("%.0f", src.at*1000)}}).attackAtCells(k)
	if err != nil {
		t.Fatal(err)
	}
	if len(at) != 1 {
		t.Fatalf("got %d picked attack cells, want 1", len(at))
	}
	if at[0].clock != at[0].since || at[0].clock < src.at {
		t.Errorf("the picked hit cell has carve clock %.3f and attack time %.3f", at[0].clock, at[0].since)
	}

}

func TestRegrowSheetClockLoops(t *testing.T) {
	loop := regrowLoop()
	if got := (carvedSpec{regrow: true}).clock(loop + 0.2); math.Abs(got-0.2) > 1e-9 {
		t.Errorf("a regrow sheet at %.3f s shows %.3f s instead of looping", loop+0.2, got)
	}
}

// TestTheMovementsThatCarve: the swing and the slam carve from the middle
// of the stage, the Sproutling's and the Cinderhound's attacks as their
// moves; other movements do not carve.
func TestTheMovementsThatCarve(t *testing.T) {
	for _, c := range []struct {
		kind   string
		motion string
		move   string
		ok     bool
	}{
		{motion: "slam", move: carve.Slam, ok: true},
		{motion: "slash", move: carve.Swing, ok: true},
		{motion: "walk"},
		{kind: "Sproutling", motion: "attack", move: carve.SproutlingLand, ok: true},
		{kind: "Cinderhound", motion: "attack", move: carve.CinderhoundSkid, ok: true},
		{kind: "Sproutling", motion: "walk"},
	} {
		var k *creature.Kind
		if c.kind != "" {
			if k = creature.Named(strings.ToLower(c.kind)); k == nil {
				t.Fatalf("no creature %s", c.kind)
			}
		}
		src, ok := carveOf(k, c.motion)
		if ok != c.ok || (ok && (src.hit.Move != c.move || src.at <= 0)) {
			t.Errorf("%s %s: %+v, %v", c.kind, c.motion, src, ok)
		}
	}
}

// TestCarvedAsksForWhatCarves: -carved takes 0 to 20 hits of a movement
// that carves; -vfx regrow needs at least 1 and grows back what slams
// carved; nothing is asked when -carved is not given.
func TestCarvedAsksForWhatCarves(t *testing.T) {
	for _, c := range []struct {
		spec   carvedSpec
		motion string
		says   string
	}{
		{spec: carvedSpec{}, motion: "walk"},
		{spec: carvedSpec{on: true, prior: 3}, motion: "slam"},
		{spec: carvedSpec{on: true, prior: 21}, motion: "slam", says: "from 0 to 20"},
		{spec: carvedSpec{on: true, prior: -1}, motion: "slam", says: "from 0 to 20"},
		{spec: carvedSpec{on: true, prior: 2}, motion: "walk", says: "the ground a movement carves"},
		{spec: carvedSpec{on: true, regrow: true}, motion: "stand", says: "at least 1"},
		{spec: carvedSpec{on: true, regrow: true, prior: 1}, motion: "stand"},
	} {
		src, err := checkCarved(c.spec, nil, c.motion)
		switch {
		case c.says == "" && err != nil:
			t.Errorf("%+v %s: %v", c.spec, c.motion, err)
		case c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)):
			t.Errorf("%+v %s: got %v, want an error saying %q", c.spec, c.motion, err, c.says)
		case c.spec.regrow && err == nil && (src.hit.Move != carve.Slam || src.at < 1e9):
			t.Errorf("regrow grows back from %+v: want slams before the start", src)
		}
	}
}

// TestTheStageIsCarvedAsTheGroundsCarve: the movement's hit carves the
// stage, and the hits before it are there before it; no column is deeper than 2 layers; the
// dummy's place is protected and stays whole only with -protected; the
// depth overlay has a square for each carved column.
func TestTheStageIsCarvedAsTheGroundsCarve(t *testing.T) {
	src, _ := carveOf(nil, "slam")
	none, first, _ := carvedWorlds(world.Sand, src, 0, 7, false)
	before, after, ground := carvedWorlds(world.Sand, src, 2, 7, false)
	columns := func(w *world.World) (n int) {
		for _, b := range carvedBlocks(w) {
			top, second := w.TopLayers(b[0], b[1], b[2])
			if second&^top != 0 {
				t.Fatalf("block %v lost a second layer under a top that stays", b)
			}
			for c := 0; c < world.Parts*world.Parts; c++ {
				if top&(1<<c) != 0 {
					n++
				}
			}
		}
		return n
	}
	if n0, n1 := columns(none), columns(first); n0 != 0 || n1 == 0 {
		t.Errorf("carved columns with no hits before: %d before the hit, %d after", n0, n1)
	}
	nb, na := columns(before), columns(after)
	if nb == 0 || na < nb {
		t.Errorf("carved columns after 2 hits: %d before the hit, %d after", nb, na)
	}
	if got := depthOverlay(after).VertexCount(); got != 6*na {
		t.Errorf("the depth overlay has %d vertices for %d columns", got, na)
	}
	dummy := [3]int{carvedOrigin[0] + int(dummyAt[0]), carvedOrigin[1], carvedOrigin[2] + int(dummyAt[2])}
	if top, _ := after.TopLayers(dummy[0], dummy[1], dummy[2]); top == 0 || ground.Protected(dummy[0], dummy[1], dummy[2]) {
		t.Errorf("without -protected the dummy's place should carve: top %x, protected %v", top, ground.Protected(dummy[0], dummy[1], dummy[2]))
	}
	if protectedOverlay(ground).VertexCount() != 0 {
		t.Error("without -protected some blocks show as protected")
	}
	_, guarded, g := carvedWorlds(world.Sand, src, 2, 7, true)
	if top, _ := guarded.TopLayers(dummy[0], dummy[1], dummy[2]); top != 0 || !g.Protected(dummy[0], dummy[1], dummy[2]) {
		t.Errorf("with -protected the dummy's place carved: top %x", top)
	}
	if protectedOverlay(g).VertexCount() == 0 {
		t.Error("with -protected no block shows as protected")
	}
}

// TestTheCrackRingFollowsTheStagesCrater: with -carved, a slam's effects
// find the carved floor of the stage: lower in the crater, the stage's top
// elsewhere.
func TestTheCrackRingFollowsTheStagesCrater(t *testing.T) {
	p := preview{block: world.Sand, seed: 7, carved: carvedSpec{on: true, prior: 1}}
	surface := p.carvedSurface(pose.Motions["slam"])
	if surface == nil {
		t.Fatal("no surface for the slam")
	}
	deepest := 0.0
	for x := -3.0; x <= 6; x += 0.125 {
		for z := -3.0; z <= 3; z += 0.125 {
			y, carved := surface(x+0.06, 0, z+0.06)
			if y < -0.25-1e-9 || (y < 0 && !carved) {
				t.Fatalf("at %v,%v the floor is at %v, carved %v", x, z, y, carved)
			}
			deepest = min(deepest, y)
		}
	}
	if deepest != -0.25 {
		t.Errorf("the deepest floor is %v, want 2 layers down (-0.25)", deepest)
	}
	if y, carved := surface(-7.5, 0, -7.5); y != 0 || carved {
		t.Errorf("far from the slam the floor is at %v, carved %v", y, carved)
	}
	if (preview{}).carvedSurface(pose.Motions["slam"]) != nil {
		t.Error("a surface with no carved ground")
	}
}
