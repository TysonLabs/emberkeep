package main

import (
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// askSmall asks for the pictures that the bar, the open Library and the
// Guide's cards show (scene.thingDraw draws them), so that prepareThumbs
// makes them before they are drawn. Call it just before prepareThumbs.
func (s *scene) askSmall(g *game) {
	want := g.bar[:]
	if g.library.open && !g.library.tab.own() {
		want = append(want[:len(want):len(want)], g.libraryItems(g.library.tab)...)
		want = append(want, g.libraryItems(libFavorites)...) // the strip
	}
	for _, b := range want {
		if b.Kind == proto.BarFitting && b.Index > 0 && b.Index < int(world.FittingEnd) {
			s.askThing(world.FittingID(b.Index))
		}
	}
	if g.at.menu {
		for _, c := range ideas {
			if spec := ideaSmall(c); spec != nil {
				s.askThing(spec.ID)
			}
		}
	}
}
