package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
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
			if d, p, _ := e.Count(); d+p != 0 {
				t.Errorf("%s: pieces before the hit", c.name)
			}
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
	for _, want := range []string{"effects high: 100 pieces a hit at most", "pieces 54 / 300", "puffs 12 / 64", "sparks, blades, splinters, sparkles 0 / 120", "embers 0 / 64", "ability motes and ribbon points 0 / 1200", "lights 0 / 4"} {
		if !strings.Contains(got, want) {
			t.Errorf("the overlay says %q; no %q", got, want)
		}
	}
	impact.SetQuality(impact.Low)
	mo = newClipWith(pose.Motions["slam"], pose.Standard, preview{on: true, block: world.Sand}).at(pose.Slam.HitTime() + 0.01)
	got = strings.Join(countLines(&mo.thrown, mo.glows), "\n")
	for _, want := range []string{"effects low: 34", "pieces 18 / 96", "lights 1 / 2"} {
		if !strings.Contains(got, want) {
			t.Errorf("at Low the overlay says %q; no %q", got, want)
		}
	}
}

// -vfx lunge shows the scorch from the start of the Cinderhound's travel,
// growing along its strip, and the embers from its paws after the hit; the
// Sproutling has neither (#204).
func TestTheLungeShowsItsScorchAndEmbers(t *testing.T) {
	kind := func(name string) *creature.Kind {
		for _, k := range creature.Kinds {
			if k.Name == name {
				return k
			}
		}
		t.Fatalf("no %s", name)
		return nil
	}
	hound := kind("Cinderhound")
	a := hound.Attack
	if e := creatureThrown(hound, a.Travel-0.01, world.Sand, 0); e != nil {
		t.Error("something shows before the travel")
	}
	mid := creatureThrown(hound, (a.Travel+a.WindUp)/2, world.Sand, 0)
	if mid == nil {
		t.Fatal("no scorch in the travel")
	}
	if _, _, s, _ := mid.Marks(); s != 1 {
		t.Fatalf("%d scorches in the travel, want 1", s)
	}
	half, _ := mid.ScorchLaid()
	full, _ := creatureThrown(hound, a.WindUp+0.01, world.Sand, 0).ScorchLaid()
	if want := a.Forward(a.WindUp, 0); !(half > 0.3*want && half < 0.7*want) || math.Abs(full-want) > 1e-6 {
		t.Errorf("the scorch is laid %v halfway through the travel and %v at the hit; want about half of %v, then all", half, full, want)
	}
	if n, _ := mid.Embers(); n != 0 {
		t.Errorf("%d embers before the hit", n)
	}
	// 2 every 100 ms from the hit; each lives 600 ms.
	if n, _ := creatureThrown(hound, a.WindUp+0.35, world.Sand, 0).Embers(); n != 8 {
		t.Errorf("%d embers 350 ms after the hit, want 8", n)
	}
	sprout := creatureThrown(kind("Sproutling"), kind("Sproutling").Attack.WindUp+0.35, world.Sand, 0)
	if _, _, s, _ := sprout.Marks(); s != 0 {
		t.Error("the Sproutling scorches the ground")
	}
	if n, _ := sprout.Embers(); n != 0 {
		t.Error("the Sproutling throws embers")
	}
}

func TestTheLungesEmbersFollowItsSkid(t *testing.T) {
	a := creature.Cinderhound.Attack
	// The hound skids another half block after the hit. Its first embers
	// come from where it is then, not from the end of that skid.
	early := creatureThrown(creature.Cinderhound, a.WindUp+0.01, world.Sand, 0)
	if n, _ := early.Embers(); n != 2 {
		t.Fatalf("%d embers just after the hit, want 2", n)
	}
	from := a.Forward(a.WindUp, 0)
	for _, p := range early.Pieces() {
		if p.Kind == "ember" && math.Abs(p.Pos[0]-from) > 0.25+1e-9 {
			t.Errorf("an ember just after the hit starts at x %v; the hound is at x %v", p.Pos[0], from)
		}
	}
	// Later embers rise from where the skid has carried it by then: 300 ms
	// after the hit it has gone on half a block, and most of the embers in
	// the air rose after the first 100 ms of it.
	later := creatureThrown(creature.Cinderhound, a.WindUp+0.31, world.Sand, 0)
	sum, n := 0.0, 0
	for _, p := range later.Pieces() {
		if p.Kind == "ember" {
			sum += p.Pos[0]
			n++
		}
	}
	if end := a.Forward(a.WindUp+0.3, 0); end-from < 0.4 || n == 0 || sum/float64(n) < from+0.2 {
		t.Errorf("300 ms after the hit the embers are at x %v on average; the hound went from x %v to %v", sum/float64(max(n, 1)), from, end)
	}
}

// -vfx defeat: the creature shrinks away over 200 ms, ease-in, and plays
// again every defeatLoop seconds (#204).
func TestTheDefeatPreviewShrinksAndPlaysAgain(t *testing.T) {
	for _, c := range []struct{ at, want float64 }{{0, 1}, {0.1, 0.75}, {defeatLoop + 0.1, 0.75}} {
		who := &figure.Figure{}
		defeatShown(who, c.at, 0, nil)
		if math.Abs(float64(who.Scale)-c.want) > 1e-6 {
			t.Errorf("%v s into the defeat the creature is %v of its size, want %v", c.at, who.Scale, c.want)
		}
	}
}

// The swing preview lays the blade's trail from 250 to 400 ms of the swing,
// read from the sword in the hand, and none in a slam (#204).
func TestTheSwingPreviewLaysItsTrail(t *testing.T) {
	m := &figure.Shapes()[0]
	fx := preview{on: true, block: world.Sand, blade: bladeOf(m, m.Weapon)}
	if fx.blade == nil {
		t.Fatal("no blade to read")
	}
	swing := newClipWith(pose.Motions["slash"], pose.Standard, fx)
	if n := swing.at(0.2).trail.Pieces(); n != 0 {
		t.Errorf("%d pieces of trail at 200 ms, before it starts", n)
	}
	if n := swing.at(0.32).trail.Pieces(); n < 2 {
		t.Errorf("%d pieces of trail at 320 ms, want a trail", n)
	}
	if n := swing.at(0.6).trail.Pieces(); n != 0 {
		t.Errorf("%d pieces of trail at 600 ms, after its last piece has gone", n)
	}
	slam := newClipWith(pose.Motions["slam"], pose.Standard, fx)
	if n := slam.at(0.32).trail.Pieces(); n != 0 {
		t.Errorf("a slam lays %d pieces of trail", n)
	}
}

// Over a dodge roll (-base dodge) the swing's trail stops with the tuck,
// and the swing, cancelled before its hit, throws no chip (#202). The
// roll starts as the strike does, before the trail's first piece.
func TestTheSwingPreviewOverARollLaysNoTrail(t *testing.T) {
	m := &figure.Shapes()[0]
	fx := preview{on: true, block: world.Sand, blade: bladeOf(m, m.Weapon)}
	r := newClipWith(pose.Motions["slash"].OnBase(pose.Motions["roll"]), pose.Standard, fx)
	at := r.at(pose.Slash.HitTime() + 0.02)
	if n := at.trail.Pieces(); n != 0 {
		t.Errorf("%d pieces of trail in the tucked swing", n)
	}
	dust, other := 0, 0
	for _, p := range at.thrown.Pieces() {
		if p.Kind == "dust" { // the roll's own puffs
			dust++
		} else {
			other++
		}
	}
	if dust < 3 || other != 0 {
		t.Errorf("%d of the roll's puffs and %d other pieces: the cancelled swing threw a chip", dust, other)
	}
}
