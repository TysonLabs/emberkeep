package main

import (
	"strconv"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// showFine sets up a picture of fine building (#459 part 5), for -menu with
// -workshop -demo: the Small Things of the Build Library (librarysmall), a
// lantern about to go where -point aims (small), a barrel there (smallfloor),
// a table lamp just placed there (smalldone: run places it, and meshes the
// chunks again), and paint (paint). It reports
// whether what is one of them.
//
// librarytab0 to librarytab10 are the Build Library at each of its tabs
// (#637), with some things starred and placed, but for librarytabempty: the
// Favorites of a new player.
func showFine(g *game, what string) bool {
	lantern := proto.BarSlot{Kind: proto.BarFitting, Index: int(world.LitFitting)}
	table := proto.BarSlot{Kind: proto.BarFitting, Index: int(world.LitFitting) + 2}
	hold := func(item proto.BarSlot) {
		bar := proto.DefaultBar()
		bar[2], bar[5] = item, table
		g.setBar(bar)
		g.pickBar(2)
		g.holdSmall()
	}
	aim := func() { g.target = g.look(demoAim[0], demoAim[1]) }
	if tab, ok := strings.CutPrefix(what, "librarytab"); ok {
		n, err := strconv.Atoi(tab)
		if err != nil && tab != "empty" || n < 0 || n >= int(libTabs) {
			return false
		}
		if tab != "empty" {
			for i := range 8 {
				g.star(proto.BarSlot{Kind: proto.BarFitting, Index: 7 + 9*i})
				g.placedItem(proto.BarSlot{Kind: proto.BarBlock, Index: 12 + 7*i})
			}
			g.star(proto.BarSlot{Kind: proto.BarBlueprint, Index: keep.FreeSlot})
		}
		g.toggleLibrary()
		g.library.tab = libTab(n)
		return true
	}
	switch what {
	case "librarysmall":
		hold(lantern)
		g.toggleLibrary()
		g.library.tab = libFurniture
	case "small":
		hold(lantern)
		aim()
	case "smalldone":
		hold(table)
		aim()
	case "smallfloor":
		hold(proto.BarSlot{Kind: proto.BarFitting, Index: 7})
		aim()
	case "paint":
		g.brush, g.paint = demoBrush, true
		g.pickBar(1)
		aim()
	default:
		return false
	}
	return true
}
