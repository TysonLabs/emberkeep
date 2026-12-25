package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Every piece that has a file lies on the ground, with its middle over its
// place, flat unless it stands.
func TestEveryPieceWithAFileLies(t *testing.T) {
	c := shippedLoot(t)
	var all []loot.Item
	for _, tier := range Tiers() {
		all = append(all, c.UniquesOf(tier)...)
		for slot := range loot.Slots {
			it, ok := c.Piece(slot, tier, loot.Common, progress.SwordShield)
			if !ok {
				t.Fatalf("no %v of %v", slot, tier)
			}
			all = append(all, it)
		}
	}
	files := map[string]bool{}
	for _, it := range all {
		name := LyingFile(it)
		if name == "" {
			if it.Unique != "" {
				t.Errorf("%s drops and has no model to lie as", it.Unique)
			}
			continue
		}
		files[name] = true
		l, err := NewLying(it, false)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		lo, hi := l.Box()
		if math.Abs(lo[1]) > 1e-6 || math.Abs(lo[0]+hi[0]) > 1e-6 || math.Abs(lo[2]+hi[2]) > 1e-6 {
			t.Errorf("%s lies from %v to %v", name, lo, hi)
		}
		stands := it.Slot == loot.Helm || it.Slot == loot.Boots
		if tall := hi[1]; !stands && (tall > hi[0]-lo[0]+1e-6 || tall > hi[2]-lo[2]+1e-6) || tall > 1.6 {
			t.Errorf("%s is %.2f tall, %.2f by %.2f", name, tall, hi[0]-lo[0], hi[2]-lo[2])
		}
	}
	if len(files) != 5*6+6 {
		t.Errorf("%d files lie, want five for each tier and six uniques", len(files))
	}
	bow, ok := c.Piece(loot.MainHand, loot.BogHide, loot.Common, progress.GreatAxe)
	if !ok || LyingFile(bow) != "" {
		t.Error("a great axe lies as a sword")
	}
}
