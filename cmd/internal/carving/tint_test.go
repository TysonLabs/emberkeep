package carving

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/carve"
)

// TestTintFollowsTheRules: the atlas is painted again only when the rules
// in use tint the carved faces differently, as when design saves a
// carve.json with other percentages under -data.
func TestTintFollowsTheRules(t *testing.T) {
	t.Cleanup(func() { carve.Use(carve.MustBuiltIn()) })
	carve.Use(carve.MustBuiltIn())
	_, tint := Atlas()
	if _, stale := tint.stale(); stale {
		t.Fatal("a fresh atlas is stale")
	}
	b, err := data.Effects.ReadFile("effects/carve.json")
	if err != nil {
		t.Fatal(err)
	}
	read := func(from, to string) *carve.Rules {
		t.Helper()
		s := strings.Replace(string(b), from, to, 1)
		r, err := carve.Read("carve.json", []byte(s))
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// Other rules with the same tints: nothing to paint.
	carve.Use(read(`"after_ms": 20000`, `"after_ms": 15000`))
	if r, stale := tint.stale(); stale {
		t.Error("a change that is not a tint paints the atlas again")
	} else {
		tint.rules = r
	}
	// Sand 20% darker: paint again.
	carve.Use(read(`"exposed_percent": -12`, `"exposed_percent": -20`))
	if _, stale := tint.stale(); !stale {
		t.Error("a new tint does not paint the atlas again")
	}
	var zero Tint
	if _, stale := zero.stale(); !stale {
		t.Error("an atlas never painted is not stale")
	}
}
