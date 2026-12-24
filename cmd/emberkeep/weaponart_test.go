package main

import (
	"bytes"
	"image/png"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Weapons menu has a picture of its own for every weapon that is built.
func TestEveryBuiltWeaponHasItsPicture(t *testing.T) {
	seen := map[string]progress.Type{}
	for _, f := range progress.AllBuilt() {
		b := weaponArt(f)
		img, err := png.Decode(bytes.NewReader(b))
		if err != nil {
			t.Errorf("%s: %v", f.ID(), err)
			continue
		}
		if img.Bounds().Dx() != iconNative || img.Bounds().Dy() != iconNative {
			t.Errorf("%s is %v", f.ID(), img.Bounds())
		}
		if o, twice := seen[string(b)]; twice {
			t.Errorf("%s has the picture of %s", f.ID(), o.ID())
		}
		seen[string(b)] = f
	}
}

// A slot's tooltip holds for the skill as it is: a Window lets bricks through.
func TestATwistedSkillsTooltipIsItsTwists(t *testing.T) {
	w := combat.Of(progress.StoneWand)
	sl := fightSlot{kind: skillSlot, skill: 2}
	if got := sl.tip(w); got != w.Skills[1].Note {
		t.Errorf("a Little Wall says %q", got)
	}
	if got := sl.tip(w.Twisted(progress.Twists{Picks: [progress.Perks]uint8{1: 1}})); got != "You can shoot through it. Enemies cannot!" {
		t.Errorf("a Window says %q", got)
	}
}

// The drum's light reads as a square: its cut corners are far shorter than its
// sides.
func TestTheDrumsLightIsSquare(t *testing.T) {
	long := func(i int) float64 {
		a, b := drumCorners[i], drumCorners[(i+1)%8]
		return math.Hypot(a[0]-b[0], a[1]-b[1])
	}
	for i := range 8 {
		if side, cut := long(i&^1), long(i|1); cut > side/4 {
			t.Errorf("a side is %.2f and a cut %.2f", side, cut)
		}
	}
}
