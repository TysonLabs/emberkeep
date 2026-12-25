package gear

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A full pack refuses a piece, unless it comes over the pack's size. A kit as
// full as its record may be breaks it down: it still gives something, and the
// record can still be read.
func TestTakingAPieceFromTheGround(t *testing.T) {
	tn := Built()
	it, ok := loot.Built().Piece(loot.Helm, loot.BogHide, loot.Rare, progress.NoWeapon)
	if !ok {
		t.Fatal("no helm")
	}
	var k Kit
	for range tn.PackSize {
		n, f, err := k.Take(tn, it, false)
		if err != nil || len(f.Pieces) != 1 {
			t.Fatalf("%v %v", f, err)
		}
		if got, ok := n.Piece(f.Pieces[0].ID); !ok || tn.Item(got) != it {
			t.Fatalf("the piece is %+v", got)
		}
		k = n
	}
	if n, f, err := k.Take(tn, it, false); !errors.Is(err, ErrPackFull) || len(n.Pieces) != tn.PackSize || len(f.Pieces) != 0 {
		t.Errorf("a full pack: %v, %d pieces", err, len(n.Pieces))
	}
	for len(k.Pieces) < maxPieces {
		k, _, _ = k.Take(tn, it, true)
	}
	n, f, err := k.Take(tn, it, true)
	if err != nil || len(n.Pieces) != maxPieces || len(f.Pieces) != 0 || f.Materials["bog_hide"] == 0 && len(f.Materials) == 0 {
		t.Errorf("at the most a record holds: %v, %d pieces, found %+v", err, len(n.Pieces), f)
	}
	got, rest, err := ReadKit(n.Append(nil), tn)
	if err != nil || len(rest) != 0 || len(got.Pieces) != maxPieces {
		t.Errorf("the record: %d pieces, %v", len(got.Pieces), err)
	}
}

func TestGatheringATiersMaterial(t *testing.T) {
	info, _ := loot.Built().Tier(loot.BogHide)
	k, f := Kit{}.Gather(loot.Stuff{Material: info.Material.ID, Count: 3})
	if k.Materials[info.Material.ID] != 3 || f.Materials[info.Material.ID] != 3 {
		t.Errorf("kit %v, found %v", k.Materials, f.Materials)
	}
}
