package quest

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

func TestTheQuestThatOpensAWeapon(t *testing.T) {
	a := &Quest{ID: "a"}
	b := &Quest{ID: "b", Rewards: Rewards{Weapon: "bow"}}
	c := &Quest{ID: "c", Rewards: Rewards{Weapon: "great_axe"}}
	book := &Book{Quests: []*Quest{a, b, c}}
	if book.Opens(progress.Bow) != b || book.Opens(progress.GreatAxe) != c || book.Opens(progress.Spear) != nil || book.Opens(progress.NoWeapon) != nil {
		t.Error("the wrong quest opens a weapon")
	}
	if book.FirstWeapon() != b || (&Book{}).FirstWeapon() != nil {
		t.Error("the wrong quest gives the first weapon")
	}
}
