package main

import "github.com/TysonLabs/emberkeep/internal/gear"

// demoKeepsakes puts every keepsake in the sample keeper's pack, the last one
// worn, for the picture -menu inventory-keepsakes (#466).
func demoKeepsakes(g *game) {
	kit := gear.Start(gear.Built(), g.progress.Character.Hand)
	for _, k := range gear.Keepsakes() {
		var p gear.Piece
		if kit, p, _ = kit.GiveKeepsake(gear.Built(), k.ID); p.ID != 0 && k.Slot == gear.Charm {
			kit.Worn[gear.Charm] = p.ID
		}
	}
	g.gear.last.Kit = kit
}
