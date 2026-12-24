package quest

import "github.com/TysonLabs/emberkeep/internal/progress"

// Lasting are the ids of the lasting things a quest may give (Rewards.Opens).
// One is here only when the game shows it (cmd/emberkeep/quest_banner.go and
// quest_lasting.go):
// the checker refuses any other, so that nothing is promised and not there.
var Lasting = []string{
	"party_banner",
	"map_librarians_key", "map_smiths_key", // a door on the map
	"house_bell", "two_shadows", "teapot_family", "star_map", "psst_wind",
	// Quests 18 to 20 (#472). Those of the Build Library are in
	// data/fittings/fittings.json by the same name ("earned").
	"toy_marble", "toy_paper_boat", "rag_mouse", "childs_drawing", ChildVisits,
	"giant_daisy", "giant_tulip", "giant_sunflower", "first_prize_ribbon",
	"trophy_stand", CaptainVisits,
	BlanketCape, HighLantern,
	"true_page", "own_seat", "supper_any_time", // #473: quest_table.go
}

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
