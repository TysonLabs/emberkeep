package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Walking into a dungeon arch of the Keep offers its dungeon, and Tab
// there opens its party page; the end dungeon's arch, while it is locked,
// opens the Dungeons page with its lock (#429).
func TestADungeonArchOffersItsDungeon(t *testing.T) {
	g, _, _ := joined(t)
	arches := g.land.KeepArches()
	if len(arches) != 4 {
		t.Fatalf("the Keep has %d arches, want 4", len(arches))
	}
	tier := dungeonTier()
	var plain, end worldgen.KeepArch
	for _, a := range arches {
		d := tier.Any(a.Dungeon)
		if d == nil {
			t.Fatalf("arch %q leads to no dungeon %q", a.Name, a.Dungeon)
		}
		if tier.IsEnd(d) {
			end = a
		} else if plain.Dungeon == "" {
			plain = a
		}
	}
	stand := func(a worldgen.KeepArch, back float64) {
		g.player.Pos = [3]float64{float64(a.X0+a.X1) / 2, float64(a.Y0), float64(a.Z1) - back}
	}

	stand(plain, 2)
	want := "Enter " + tier.Any(plain.Dungeon).Name
	if w := g.promptWord(); w != want {
		t.Fatalf("in the arch the prompt says %q, want %q", w, want)
	}
	g.toggleGuide()
	if !g.at.menu || g.guide.entry != guideDungeons || g.guide.party != plain.Dungeon {
		t.Errorf("Tab in the arch opened %d, party %q", g.guide.entry, g.guide.party)
	}
	g.closeMenu()

	stand(end, 2)
	g.toggleGuide()
	if g.guide.entry != guideDungeons || g.guide.party != "" {
		t.Errorf("Tab in the locked end dungeon's arch opened %d, party %q", g.guide.entry, g.guide.party)
	}
	g.closeMenu()
	for _, d := range tier.Dungeons {
		g.deeds.Cleared = append(g.deeds.Cleared, d.ID)
	}
	slices.Sort(g.deeds.Cleared)
	g.toggleGuide()
	if g.guide.party != end.Dungeon {
		t.Errorf("Tab in the open end dungeon's arch opened party %q", g.guide.party)
	}
	g.closeMenu()

	// Out in the yard, in front of the arch, the prompt is not the arch's.
	stand(plain, -3)
	if w := g.promptWord(); strings.HasPrefix(w, "Enter") {
		t.Errorf("in front of the arch the prompt says %q", w)
	}
	g.flying = true
	stand(plain, 2)
	if _, ok := g.inArch(); ok {
		t.Error("flying through the arch offers its dungeon")
	}
}
