package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// count gives how many of a kind a moment has thrown up.
func count(mo moment, kind string) int {
	n := 0
	for _, p := range mo.thrown.Pieces() {
		if p.Kind == kind {
			n++
		}
	}
	return n
}

// -vfx dodge: three puffs behind the feet as the roll starts, two at the
// feet as it ends.
func TestTheDodgePuffsAtItsStartAndItsEnd(t *testing.T) {
	e, err := effectNamed("dodge")
	if err != nil {
		t.Fatal(err)
	}
	m := pose.Motions[e.motion]
	c := newClipWith(m, pose.Standard, preview{on: e.effects, block: world.Sand})
	start := 0.9 // the roll's lead, then the roll
	if n := count(c.at(start-2*tick), "dust"); n != 0 {
		t.Errorf("%d puffs before the roll", n)
	}
	if n := count(c.at(start+0.05), "dust"); n != 3 {
		t.Errorf("%d puffs as the roll starts, want 3", n)
	}
	mo := c.at(start + 0.05)
	for _, p := range mo.thrown.Pieces() {
		if p.Pos[0] > -0.15 {
			t.Errorf("a start puff is at %v, not behind the feet", p.Pos)
		}
	}
	if n := count(c.at(start+0.5+0.05), "dust"); n != 2 {
		t.Errorf("%d puffs as the roll ends, want 2 (the first three gone)", n)
	}
}

// -vfx slam -telegraph: under a Cinderhound's telegraph the slam throws
// fewer pieces, no sparks on stone, and the flash leaves its ground out.
func TestUnderATelegraphTheSlamThrowsLess(t *testing.T) {
	hit := pose.Slam.HitTime() + tick
	open := newClipWith(pose.Motions["slam"], pose.Standard, preview{on: true, block: world.Stone, seed: 4}).at(hit)
	under := newClipWith(pose.Motions["slam"], pose.Standard, preview{on: true, block: world.Stone, seed: 4, danger: true}).at(hit)
	if count(open, "spark") != 14 || count(under, "spark") >= 14 {
		t.Errorf("sparks: %d in the open, %d under the telegraph", count(open, "spark"), count(under, "spark"))
	}
	if count(under, "debris") >= count(open, "debris") {
		t.Errorf("pieces: %d in the open, %d under the telegraph", count(open, "debris"), count(under, "debris"))
	}
	tg := dangerTelegraph()
	for _, p := range under.thrown.Pieces() {
		if p.Kind == "spark" && tg.Covers(hit, p.Pos[0], p.Pos[2]) {
			t.Fatal("a spark started inside the telegraph")
		}
	}
	if !strings.Contains((preview{on: true, block: world.Sand, danger: true}).describe(), "telegraph") {
		t.Error("the title does not say the telegraph is there")
	}
}

// -vfx sproutling-land and -vfx lunge show the pieces their attack throws
// from its hit on, and none before.
func TestACreaturesAttackThrowsItsPiecesFromTheHit(t *testing.T) {
	for _, c := range []struct {
		name string
		want int
	}{{"Sproutling", 10}, {"Cinderhound", 12}} {
		var k *creature.Kind
		for _, kk := range creature.Kinds {
			if kk.Name == c.name {
				k = kk
			}
		}
		if k == nil || k.Attack == nil {
			t.Fatalf("no %s with an attack", c.name)
		}
		if e := creatureThrown(k, k.Attack.WindUp-0.01, world.Sand, 0); e != nil {
			t.Errorf("%s: pieces before the hit", c.name)
		}
		e := creatureThrown(k, k.Attack.WindUp+0.1, world.Sand, 0)
		if d, _, _ := e.Count(); d != c.want {
			t.Errorf("%s: %d pieces after the hit, want %d", c.name, d, c.want)
		}
		again := creatureThrown(k, k.Attack.WindUp+0.1, world.Sand, 0)
		if a, b := e.Pieces(), again.Pieces(); len(a) != len(b) || a[0] != b[0] {
			t.Errorf("%s: the same moment shows different pieces", c.name)
		}
	}
}

// The slam on sand: 30 pieces, its 10 dust puffs and the 2 on the dummy.
func TestTheCountsOverlaySaysEachCap(t *testing.T) {
	t.Cleanup(func() { impact.SetQuality(impact.High) })
	c := newClipWith(pose.Motions["slam"], pose.Standard, preview{on: true, block: world.Sand})
	mo := c.at(pose.Slam.HitTime() + 0.2)
	got := strings.Join(countLines(&mo.thrown, mo.glows), "\n")
	for _, want := range []string{"effects high: 30 pieces a hit at most", "pieces 30 / 300", "puffs 12 / 64", "sparks, blades, splinters 0 / 120", "lights 0 / 4"} {
		if !strings.Contains(got, want) {
			t.Errorf("the overlay says %q; no %q", got, want)
		}
	}
	impact.SetQuality(impact.Low)
	mo = newClipWith(pose.Motions["slam"], pose.Standard, preview{on: true, block: world.Sand}).at(pose.Slam.HitTime() + 0.01)
	got = strings.Join(countLines(&mo.thrown, mo.glows), "\n")
	for _, want := range []string{"effects low: 12", "pieces 12 / 96", "lights 1 / 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("at Low the overlay says %q; no %q", got, want)
		}
	}
}
