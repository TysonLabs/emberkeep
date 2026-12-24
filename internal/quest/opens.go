package quest

import "github.com/TysonLabs/emberkeep/internal/progress"

// Opens gives the quest that unlocks a weapon type, the first in the quest
// log's order, or nil while none does.
func (b *Book) Opens(w progress.Type) *Quest {
	if w < 0 || w >= progress.AllTypes {
		return nil
	}
	for _, q := range b.Quests {
		if q.Rewards.Weapon == w.ID() {
			return q
		}
	}
	return nil
}

// FirstWeapon gives the quest a keeper with bare hands is sent to: the first
// that unlocks a weapon type, or nil while there is none.
func (b *Book) FirstWeapon() *Quest {
	for _, q := range b.Quests {
		if q.Rewards.Weapon != "" {
			return q
		}
	}
	return nil
}
