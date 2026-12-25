package gear

import (
	"errors"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func place(x int) Place {
	return Place{Home: [3]int{x, 40, 90}, Fitting: world.Fitting{ID: 95, At: [3]uint8{8, 0, 8}, Turn: 1}}
}

// whole fails when a piece is lost, or is in two places or none.
func whole(t *testing.T, k Kit, pieces int) {
	t.Helper()
	if len(k.Pieces) != pieces {
		t.Fatalf("%d pieces, want %d", len(k.Pieces), pieces)
	}
	pack := k.Pack()
	for _, p := range k.Pieces {
		n := 0
		if slices.Contains(pack, p) {
			n++
		}
		for _, id := range k.Worn {
			if id == p.ID {
				n++
			}
		}
		for _, s := range k.Stands {
			for _, id := range s.On {
				if id == p.ID {
					n++
				}
			}
		}
		if n != 1 {
			t.Errorf("piece %d is in %d places", p.ID, n)
		}
	}
}

// A shown piece stays the keeper's, gives no strength, is not salvaged, not
// worn and not picked for them, and leaves room in the pack.
func TestAShownPieceIsOnlyShown(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.SwordShield)
	k, helm := with(k, made(t, loot.Helm, loot.BogHide, loot.Epic, 0))
	k, bow := with(k, made(t, loot.MainHand, loot.BogHide, loot.Epic, progress.Bow))
	for !k.packFull(tn) {
		k, _ = with(k, Piece{Slot: loot.Helm, Line: Melee})
	}
	all, strength := len(k.Pieces), tn.Stats(k, progress.SwordShield)

	n, err := k.Show(place(1), helm.ID)
	if err != nil {
		t.Fatal(err)
	}
	whole(t, n, all)
	if len(k.Stands) != 0 || n.packFull(tn) || len(n.Pack()) != tn.PackSize-1 {
		t.Errorf("the pack has %d pieces, want one fewer than %d", len(n.Pack()), tn.PackSize)
	}
	if again, err := n.Show(place(1), helm.ID); err != nil || !again.Equal(n) {
		t.Errorf("showing it twice: %v", err)
	}
	if n, err = n.Show(place(1), bow.ID); err != nil {
		t.Fatal(err)
	}
	whole(t, n, all)
	if got := tn.Stats(n, progress.SwordShield); got != strength {
		t.Errorf("shown gear gives %+v, want %+v", got, strength)
	}
	if _, _, err := n.BreakDown(tn, helm.ID); !errors.Is(err, ErrOnStand) {
		t.Errorf("salvage of a shown piece: %v", err)
	}
	if got, err := n.TakeOff(tn, helm.ID); !errors.Is(err, ErrOnStand) || !got.Equal(n) {
		t.Errorf("taken off the keeper: %v", err)
	}
	if _, err := n.Equip(helm.ID); !errors.Is(err, ErrOnStand) {
		t.Errorf("wearing a shown piece: %v", err)
	}
	if held := n.HoldType(tn, progress.Bow); held.Worn[loot.MainHand] == bow.ID || held.Worn[loot.MainHand] == 0 {
		t.Errorf("holding a bow wears piece %d, want the one of the pack", held.Worn[loot.MainHand])
	}
	if _, err := n.Show(place(2), helm.ID); !errors.Is(err, ErrOnStand) {
		t.Errorf("on a second stand: %v", err)
	}
	if _, err := n.Show(place(1), n.Worn[loot.Chest]); !errors.Is(err, ErrWorn) {
		t.Errorf("a worn piece on a stand: %v", err)
	}
	if _, err := n.Show(place(1), 9999); !errors.Is(err, ErrNoPiece) {
		t.Errorf("no piece on a stand: %v", err)
	}
	if seen := n.Seen(n.StandAt(place(1))); seen[loot.Helm].Tier != loot.BogHide || seen[loot.Chest] != (Shown{}) {
		t.Errorf("others see %+v", seen)
	}
}

// A stand has one piece in each slot, by the rule of what is worn. What comes
// off is in the pack, a full one too.
func TestAStandGivesBackWhatComesOff(t *testing.T) {
	tn := Built()
	k := StartBare(tn)
	k, a := with(k, made(t, loot.OffHand, loot.BogHide, loot.Common, 0))
	k, b := with(k, made(t, loot.OffHand, loot.CragCrystal, loot.Common, 0))
	k, bow := with(k, made(t, loot.MainHand, loot.BogHide, loot.Common, progress.Bow))
	k, moon := with(k, Piece{Slot: loot.Amulet, Line: Support, Keepsake: "night_light"})
	for len(k.Pack()) < tn.PackSize+3 {
		k, _ = with(k, Piece{Slot: loot.Helm, Line: Melee})
	}
	all := len(k.Pieces)
	at := place(1)
	show := func(id uint32) {
		t.Helper()
		n, err := k.Show(at, id)
		if err != nil {
			t.Fatal(err)
		}
		k = n
		whole(t, k, all)
	}
	show(a.ID)
	show(b.ID)
	if on := k.StandAt(at).On; on[loot.OffHand] != b.ID {
		t.Errorf("the stand has %v", on)
	}
	show(bow.ID)
	if on := k.StandAt(at).On; on[loot.OffHand] != 0 || on[loot.MainHand] != bow.ID {
		t.Errorf("a bow beside a shield: %v", on)
	}
	show(moon.ID) // a keepsake is shown as any piece, and is still theirs
	if _, ok := k.Keepsake("night_light"); !ok {
		t.Error("the keepsake is gone")
	}
	k, err := k.Unshow(bow.ID)
	if err != nil {
		t.Fatal(err)
	}
	whole(t, k, all)
	if _, err := k.Unshow(bow.ID); !errors.Is(err, ErrNoPiece) {
		t.Errorf("taking it off twice: %v", err)
	}
	if k, err = k.Unshow(moon.ID); err != nil || len(k.Stands) != 0 {
		t.Errorf("a bare stand is kept: %v, %v", k.Stands, err)
	}
	whole(t, k, all)
	show(a.ID)
	n := k.KeepStands(func(Place) bool { return false })
	whole(t, n, all)
	if len(n.Stands) != 0 || len(n.Pack()) <= tn.PackSize || len(k.Stands) != 1 {
		t.Errorf("a stand that is gone keeps %v", n.Stands)
	}
}

// A keeper has gear on no more than MaxStands stands.
func TestTheMostStands(t *testing.T) {
	k := StartBare(Built())
	var ids []uint32
	for range MaxStands + 1 {
		var p Piece
		k, p = with(k, Piece{Slot: loot.Helm, Line: Melee})
		ids = append(ids, p.ID)
	}
	for i, id := range ids {
		n, err := k.Show(place(i), id)
		if (err == nil) != (i < MaxStands) || i == MaxStands && !errors.Is(err, ErrStands) {
			t.Fatalf("stand %d: %v", i+1, err)
		}
		k = n
	}
	whole(t, k, len(k.Pieces))
}

// A quest's first weapon is one to hold: one on a stand is not.
func TestTheFirstWeaponIsNotTheOneOnAStand(t *testing.T) {
	tn := Built()
	k, bow := with(StartBare(tn), firstWeapon(tn, progress.Bow))
	k, err := k.Show(place(1), bow.ID)
	if err != nil {
		t.Fatal(err)
	}
	n, p := k.FirstWeapon(tn, progress.Bow)
	if p.ID == bow.ID || n.HoldType(tn, progress.Bow).Worn[loot.MainHand] != p.ID {
		t.Errorf("the first bow is piece %d, on the stand is %d", p.ID, bow.ID)
	}
}

// The record keeps the stands, and refuses those there cannot be.
func TestTheRecordKeepsStands(t *testing.T) {
	tn := Built()
	k := Start(tn, progress.SwordShield)
	k, helm := with(k, made(t, loot.Helm, loot.BogHide, loot.Epic, 0))
	k, cape := with(k, made(t, loot.Cape, loot.BogHide, loot.Epic, 0))
	far := place(2)
	far.Fitting.Mirror = true
	k, _ = k.Show(place(1), helm.ID)
	k, _ = k.Show(far, cape.ID)
	got, err := ReadRecord(k.Append(nil), tn)
	if err != nil || !got.Equal(k) || len(got.Stands) != 2 {
		t.Fatalf("read %+v, %v; want %+v", got.Stands, err, k.Stands)
	}
	for name, change := range map[string]func(k *Kit){
		"a piece it does not have": func(k *Kit) { k.Stands[0].On[loot.Boots] = 9000 },
		"a piece of another slot":  func(k *Kit) { k.Stands[0].On[loot.Boots], k.Stands[0].On[loot.Helm] = helm.ID, 0 },
		"a worn piece":             func(k *Kit) { k.Stands[0].On[loot.Chest] = k.Worn[loot.Chest] },
		"a piece on two stands":    func(k *Kit) { k.Stands[1].On[loot.Helm] = helm.ID },
		"a bare stand":             func(k *Kit) { k.Stands[0].On = [loot.Slots]uint32{} },
		"one place twice":          func(k *Kit) { k.Stands[1].Place = k.Stands[0].Place },
		"a place out of the world": func(k *Kit) { k.Stands[0].Home[1] = world.WorldSizeY },
		"no fitting":               func(k *Kit) { k.Stands[0].Fitting.ID = 0 },
		"a voxel out of its block": func(k *Kit) { k.Stands[0].Fitting.At[0] = world.Voxels },
		"a fifth turn":             func(k *Kit) { k.Stands[0].Fitting.Turn = 4 },
		"too many":                 func(k *Kit) { k.Stands = make([]Stand, MaxStands+1) },
	} {
		n := k.clone()
		change(&n)
		if _, err := ReadRecord(n.Append(nil), tn); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
