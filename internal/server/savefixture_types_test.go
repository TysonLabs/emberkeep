package server

import "github.com/TysonLabs/emberkeep/internal/madelook"

// sinceBuilt puts what a saved world says of a player in the words of this
// game, which may have more weapon types than the one that wrote it
// (#468): each later type is locked and as new.
func (fp fixturePlayer) sinceBuilt(got fixturePlayer) fixturePlayer {
	if fp.Weapons != nil {
		fp.Weapons = append([]fixtureWeapon(nil), fp.Weapons...)
		for _, w := range got.Weapons[min(len(fp.Weapons), len(got.Weapons)):] {
			fp.Weapons = append(fp.Weapons, fixtureWeapon{ID: w.ID, Level: 1, Locked: true, Perks: make([]uint8, len(w.Perks)), Loadout: make([]uint8, len(w.Loadout))})
		}
	}
	if s, rest, err := madelook.ReadShelf(fp.Looks); fp.Looks != nil && err == nil && len(rest) == 0 {
		fp.Looks = s.Append(nil)
	}
	return fp
}
