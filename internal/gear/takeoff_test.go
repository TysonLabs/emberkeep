package gear

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// Taking a piece off puts it in the pack and nothing else changes; with no
// room there it stays on, and asking twice is the same as once.
func TestTakeOff(t *testing.T) {
	tn := Built()
	k := rich(Start(tn, progress.Bow))
	id := k.Worn[loot.MainHand]
	off, err := k.TakeOff(tn, id)
	if err != nil || off.IsWorn(id) || len(off.Pieces) != len(k.Pieces) || len(off.Pack()) != len(k.Pack())+1 || !k.IsWorn(id) {
		t.Fatalf("taken off: %v, worn %v", err, off.Worn)
	}
	if again, err := off.TakeOff(tn, id); err != nil || !again.Equal(off) {
		t.Errorf("taken off twice: %v", err)
	}
	if on, err := off.Equip(id); err != nil || !on.Equal(k) {
		t.Errorf("put on again: %v", err)
	}
	if _, err := k.TakeOff(tn, 999); !errors.Is(err, ErrNoPiece) {
		t.Errorf("a piece not owned: %v", err)
	}
	for len(k.Pack()) < tn.PackSize {
		k, _, _ = k.Craft(tn, loot.Helm, Melee, seeded(1))
		k.Essence, k.Materials["root_fibre"] = 10000, 100
	}
	if full, err := k.TakeOff(tn, id); !errors.Is(err, ErrPackFull) || !full.Equal(k) {
		t.Errorf("into a full pack: %v", err)
	}
}
