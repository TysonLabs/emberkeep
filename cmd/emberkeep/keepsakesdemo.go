package main

import (
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
)

// demoKeepsakes puts every keepsake in the sample keeper's pack, the last one
// worn, for the picture -menu inventory-keepsakes (#466).
func demoKeepsakes(g *game) {
	kit := gear.Start(gear.Built(), g.progress.Character.Hand)
	for _, k := range gear.Keepsakes() {
		var p gear.Piece
		if kit, p, _ = kit.GiveKeepsake(gear.Built(), k.ID); p.ID != 0 && k.Slot == loot.Amulet {
			kit.Worn[loot.Amulet] = p.ID
		}
	}
	g.gear.last.Kit = kit
}
