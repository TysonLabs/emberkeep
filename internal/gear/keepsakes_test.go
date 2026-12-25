package gear

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The six keepsakes of #466 are there, and one is worn as a piece.
func TestTheKeepsakes(t *testing.T) {
	tu := Built()
	want := map[string]loot.Slot{"gardeners_boots": loot.Legs, "borrowed_boo": loot.Amulet, "night_light": loot.Amulet, "lullaby": loot.Amulet, "egg_warmer": loot.Amulet, "captains_whistle": loot.Amulet}
	if len(Keepsakes()) != len(want) {
		t.Errorf("%d keepsakes", len(Keepsakes()))
	}
	k := StartBare(tu)
	for id, slot := range want {
		n, p, ok := k.GiveKeepsake(tu, id)
		if !ok || p.Slot != slot || p.Keepsake != id || p.Rarity != loot.Uncommon || tu.Name(p) == "" || strings.Contains(tu.Name(p), "Uncommon") {
			t.Fatalf("%s: %+v, %q", id, p, tu.Name(p))
		}
		again, q, _ := n.GiveKeepsake(tu, id)
		if !again.Equal(n) || q != p {
			t.Errorf("%s was given twice", id)
		}
		if n, _ = n.Equip(p.ID); !n.IsWorn(p.ID) {
			t.Errorf("%s is not worn", id)
		}
		if _, _, err := n.BreakDown(tu, p.ID); err == nil || Giftable(p) {
			t.Errorf("%s can be lost", id)
		}
		k = n
	}
	if got, err := ReadRecord(k.Append(nil), tu); err != nil || !got.Equal(k) {
		t.Errorf("the record: %v", err)
	}
	if _, _, ok := k.GiveKeepsake(tu, "spoon"); ok {
		t.Error("a spoon is a keepsake")
	}
}

// The Hearth makes a keepsake as strong as the best uncommon piece, once,
// and never stronger than an Epic one.
func TestAKeepsakeIsRenewedAtTheHearth(t *testing.T) {
	tu := Built()
	r := rand.New(rand.NewPCG(1, 2))
	k, p, _ := StartBare(tu).GiveKeepsake(tu, "gardeners_boots")
	if _, _, err := k.Upgrade(tu, p.ID, r); !errors.Is(err, ErrCost) {
		t.Errorf("with nothing to pay: %v", err)
	}
	k.Essence, k.Materials = 1000, map[string]int{"bright_sap": 100}
	n, up, err := k.Upgrade(tu, p.ID, r)
	st := tu.stats[loot.Legs]
	if err != nil || up.Defense != st.Armour[quality(loot.Uncommon)][1] || up.Health != st.Health[quality(loot.Uncommon)][1] || up.Keepsake != p.Keepsake || up.ID != p.ID {
		t.Fatalf("%+v, %v", up, err)
	}
	if up.Defense > st.Armour[quality(loot.Epic)][0] || n.Essence >= k.Essence {
		t.Errorf("too strong, or free: %+v", up)
	}
	if _, _, err := n.Upgrade(tu, p.ID, r); !errors.Is(err, ErrQuality) || tu.Renewable(up) {
		t.Errorf("a second time: %v", err)
	}
}

// Every mistake in the file is refused, and says where.
func TestReadKeepsakesRefusesMistakes(t *testing.T) {
	good, err := data.Gear.ReadFile(KeepsakesFile)
	if err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string][3]string{
		"twice":            {`"id": "night_light"`, `"id": "lullaby"`, "twice"},
		"slot":             {`"slot": "legs"`, `"slot": "ring"`, "slot"},
		"line":             {`"line": "support"`, `"line": "cloth"`, "line"},
		"look":             {`"show": "ghost"`, `"show": "dragon"`, "show"},
		"kind":             {`"kind": "light"`, `"kind": "smell"`, "kind"},
		"other":            {`"blocks": 16`, `"blocks": 16, "heal": 2`, "a field"},
		"heal":             {`"heal": 2`, `"heal": 900`, "heal"},
		"seconds":          {`"seconds": 4`, `"seconds": 0`, "seconds"},
		"unknown field":    {`"wait": 1`, `"wait": 1, "smell": 2`, "smell"},
		"boots with a use": {`"words": "Flowers grow where you walk.",`, `"words": "x", "use": {"button": "x", "seconds": 1, "wait": 0},`, "use"},
	} {
		bad := strings.Replace(string(good), c[0], c[1], 1)
		if bad == string(good) {
			t.Fatalf("%s: nothing to replace", name)
		}
		if _, err := ReadKeepsakes("k.json", []byte(bad)); err == nil || !strings.Contains(err.Error(), c[2]) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A keeper with bare hands is never given a weapon they may not hold, and
// their first one comes even into a full pack.
func TestBareHands(t *testing.T) {
	tu := Built()
	r := rand.New(rand.NewPCG(3, 4))
	k := StartBare(tu)
	win := Win{PieceChance: 1, Slot: "weapon"}
	for range 300 {
		n, f := k.Loot(tu, FromChest, progress.NoWeapon, r)
		m, g := k.Reward(tu, win, progress.NoWeapon, r)
		if len(g.Pieces) != 1 {
			t.Fatal("no reward")
		}
		for _, p := range append(f.Pieces, g.Pieces...) {
			if p.Slot == loot.MainHand {
				t.Fatalf("a weapon: %+v", p)
			}
		}
		_, _ = n, m
	}
	for len(k.Pack()) < tu.PackSize {
		k = k.clone()
		k.add(Piece{Slot: loot.Helm, Line: Melee})
	}
	n, p := k.FirstWeapon(tu, progress.Bow)
	if f, _ := p.WeaponType(); f != progress.Bow || p.ID == 0 || len(n.Pieces) != len(k.Pieces)+1 {
		t.Errorf("the first bow: %+v", p)
	}
	if again, q := n.FirstWeapon(tu, progress.Bow); !again.Equal(n) || q != p {
		t.Error("a second bow")
	}
}
