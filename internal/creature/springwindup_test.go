package creature

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
)

// The Spring wind-ups (#339): every standard enemy a Spring dungeon or
// the training grounds sends winds up for 0.65 to 1.0 s, a fair reaction
// window that is still hard to walk out of while attacking. The
// mini-bosses keep at least the floor, and the Nature Elemental's own
// wind-ups (1.2 to 2.2 s, the dungeon file) stay as they were.
func TestSpringStandardEnemiesWindUpFrom650msTo1s(t *testing.T) {
	const floor, ceiling = 0.65, 1.0
	if SpringMinWindUp < floor || dungeon.MinWindUp < floor {
		t.Errorf("the Spring floors are %v (clips) and %v (dungeon file), want at least %v", SpringMinWindUp, dungeon.MinWindUp, floor)
	}
	standard := 0
	for _, kind := range dungeon.Kinds {
		k := Named(kind)
		if k == nil || k.Attack == nil {
			t.Errorf("%s: no creature with an attack", kind)
			continue
		}
		w := k.Attack.WindUp
		switch {
		case kind == dungeon.NatureElemental:
			// Its patterns' wind-ups are the dungeon file's (below).
		case dungeon.MiniBoss(kind):
			if w < floor {
				t.Errorf("mini-boss %s winds up for %v s, want at least %v", kind, w, floor)
			}
		default:
			standard++
			if w < floor || w > ceiling {
				t.Errorf("%s (%s) winds up for %v s, want %v to %v", kind, k.Attack.Name, w, floor, ceiling)
			}
		}
	}
	if standard < 5 {
		t.Errorf("checked %d standard enemies, want the five", standard)
	}
	for name, p := range dungeon.Built().End.Boss.Attacks {
		if p.WindUp < 1.2 || p.WindUp > 2.2 {
			t.Errorf("the Nature Elemental's %s winds up for %v s, want 1.2 to 2.2 (unchanged)", name, p.WindUp)
		}
	}
}
