package impact

import (
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/loot"
)

func shippedLoot(t *testing.T) []byte {
	t.Helper()
	b, err := data.Effects.ReadFile("effects/loot.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// The danger colours belong to the enemies: no part of a beam has one, from
// its white heart to its edge, and none of the five is taken for another.
func TestNoLootLightIsADangerColour(t *testing.T) {
	for r := loot.Common; r < loot.Rarities; r++ {
		c := LootColour(r)
		if colourHex(c) != r.Colour() {
			t.Errorf("%s is drawn in %s, not its locked %s", r.Name(), colourHex(c), r.Colour())
		}
		if where, near, bad := dangerInGradient([]string{colourHex(lootHeart(c)), colourHex(c)}); bad {
			t.Errorf("%s: %s reads as the danger colour %s", r.Name(), where, near)
		}
	}
	if c, _ := HexColour("#FF8A24"); !isDanger(c) {
		t.Error("the check does not know the danger orange")
	}
}

func TestARarerPieceHasATallerRicherBeam(t *testing.T) {
	b := shippedLoot(t)
	if _, err := ReadLoot("loot.json", b); err != nil {
		t.Fatal(err)
	}
	flat := strings.Replace(string(b), `"beam_blocks": 4.6`, `"beam_blocks": 3.6`, 1)
	if _, err := ReadLoot("loot.json", []byte(flat)); err == nil || !strings.Contains(err.Error(), "rarities.epic") {
		t.Errorf("an Epic beam as tall as a Rare one: %v", err)
	}
}

func TestEveryRarityHasABadgeOfItsOwn(t *testing.T) {
	seen := map[int]loot.Rarity{}
	for r := loot.Common; r < loot.Rarities; r++ {
		ps := LootBadge(r)
		if was, taken := seen[len(ps)]; taken {
			t.Errorf("%s and %s both have %d corners", r.Name(), was.Name(), len(ps))
		}
		seen[len(ps)] = r
		for i, p := range ps {
			q := ps[(i+1)%len(ps)]
			if math.Hypot(p[0], p[1]) > 1.2 {
				t.Errorf("%s: a corner at %v", r.Name(), p)
			}
			// The kit draws them as triangles, which show from one side only.
			if p[0]*q[1]-p[1]*q[0] <= 0 {
				t.Errorf("%s: its corners do not go round one way at %d", r.Name(), i)
			}
		}
	}
}

func TestQualityAndReducedMotionTakeTheSparklesNotTheBeam(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	l := LootLight{Rarity: loot.Legendary, Lies: true, Since: 5, Popped: 0.2, Seed: 4}
	high, low, off := AbilityCapsOf(High, false), AbilityCapsOf(Low, false), AbilityCapsOf(EffectsOff, false)
	if h, lo := len(l.sparkles(high, false)), len(l.sparkles(low, false)); h == 0 || lo == 0 || lo >= h {
		t.Errorf("%d sparkles at High, %d at Low", h, lo)
	}
	if n := len(l.sparkles(off, false)) + len(l.pop(off, false)); n != 0 {
		t.Errorf("%d sparkles with the effects off", n)
	}
	reduced := AbilityCapsOf(High, true)
	a := l.sparkles(reduced, true)
	l.Since = 6
	b := l.sparkles(reduced, true)
	if len(a) == 0 || len(a) != len(b) || a[0] != b[0] {
		t.Error("with Reduced motion the sparkles move")
	}
	if len(l.pop(reduced, true)) != 0 {
		t.Error("with Reduced motion the pop's motes fly")
	}
	l.Since = 0
	if l.grown(true) != 1 || l.grown(false) != 0 {
		t.Error("a beam rises over time, and with Reduced motion stands at once")
	}
	l.Lies = false
	if l.grown(true) != 0 || len(l.sparkles(high, false)) != 0 {
		t.Error("a piece in the air has a beam")
	}
}

func TestTooManyLootLightsKeepTheNearest(t *testing.T) {
	if err := UseBuiltIn(); err != nil {
		t.Fatal(err)
	}
	lens := rl.Camera3D{Target: rl.NewVector3(1, 0, 0)}
	ls := []LootLight{{At: [3]float64{-20, 0, 0}}}
	for i := range MostLoot + 10 {
		ls = append(ls, LootLight{At: [3]float64{float64(i + 1), 0, 0}})
	}
	got := lootShown(lens, ls)
	if len(got) != MostLoot || got[len(got)-1].At[0] != 1 || got[0].At[0] != MostLoot {
		t.Errorf("%d lights, from %v to %v", len(got), got[0].At, got[len(got)-1].At)
	}
}
