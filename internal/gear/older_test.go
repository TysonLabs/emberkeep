package gear

import (
	"encoding/binary"
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The gear of record forms 1 to 3, as the games that wrote them had it: what
// these tests convert, written and reckoned here on their own, so that they do
// not ask the code under test.

type oldPiece struct {
	id, slot, quality, line, damage, armour, health, essence, gild int
	weapon                                                         progress.Type
	keepsake                                                       string
}

type oldKit struct {
	next, essence, fragments, embers int
	materials                        map[string]int
	pieces                           []oldPiece
	worn                             [7]int
	dry                              int
}

// record writes a kit as form 1, 2 or 3 did.
func (k oldKit) record(form uint64) []byte {
	b := []byte(nil)
	u := func(vs ...int) {
		for _, v := range vs {
			b = binary.AppendUvarint(b, uint64(v))
		}
	}
	u(int(form), k.next, k.essence, k.fragments, k.embers)
	b = appendMaterials(b, k.materials)
	u(len(k.pieces))
	for _, p := range k.pieces {
		u(p.id, p.slot, p.quality, p.line, p.damage, p.armour, p.health, p.essence, p.gild)
		if form >= 3 {
			if p.slot == 0 {
				u(int(p.weapon))
			}
			u(len(p.keepsake))
			b = append(b, p.keepsake...)
		}
	}
	u(7)
	u(k.worn[:]...)
	if form >= 2 {
		u(k.dry)
	}
	return b
}

// might is what gear gave before #604: a piece of another family's armour gave
// three quarters, and a gild 5% a level.
func (k oldKit) might(hand progress.Type) (harm, armour, health float64) {
	family, _ := hand.Family()
	for _, id := range k.worn {
		for _, p := range k.pieces {
			if id == 0 || p.id != id {
				continue
			}
			more := 1 + 0.05*float64(p.gild)
			switch {
			case p.slot == 0 && p.weapon == hand:
				harm += float64(p.damage) * more
			case p.slot >= 1 && p.slot <= 5:
				if p.keepsake == "" && p.line != 4 && p.line != int(family) {
					more *= 0.75
				}
				armour, health = armour+float64(p.armour)*more, health+float64(p.health)*more
			}
		}
	}
	return harm, armour, health
}

// olderKit is a random kit of before #604, with a full pack now and then.
func olderKit(tn *Tuning, r *rand.Rand) oldKit {
	k := oldKit{next: 1, essence: r.IntN(9999), fragments: r.IntN(40), embers: r.IntN(9), dry: r.IntN(11), materials: map[string]int{}}
	for _, m := range tn.Materials {
		if n := r.IntN(50); n > 0 {
			k.materials[m.ID] = n
		}
	}
	keepsakes := map[int]string{3: "a_sleeve", 6: "night_light", 5: "gardeners_boots", 1 + r.IntN(2): "a_hat"}
	for range r.IntN(47) + 1 {
		p := oldPiece{id: k.next, slot: r.IntN(7), quality: r.IntN(3), line: r.IntN(4)}
		k.next += 1 + r.IntN(3) // ids of pieces broken down are not used again
		if p.quality == 2 {
			p.gild = r.IntN(MaxGild + 1)
		}
		switch p.slot {
		case 0:
			var of []progress.Type
			for f := range progress.Types {
				if family, ok := f.Family(); ok && int(family) == p.line {
					of = append(of, f)
				}
			}
			p.weapon, p.damage = of[r.IntN(len(of))], r.IntN(31)
		case 6:
			p.essence = 5 * (p.quality + 1)
		default:
			p.armour, p.health = r.IntN(19), r.IntN(17)
			if p.quality == 0 && r.IntN(3) == 0 {
				p.line = 4
			}
		}
		if id := keepsakes[p.slot]; id != "" && p.line != 4 && r.IntN(4) == 0 {
			p.keepsake = id
			delete(keepsakes, p.slot)
		}
		k.pieces = append(k.pieces, p)
		if r.IntN(2) == 0 {
			k.worn[p.slot] = p.id
		}
	}
	return k
}

// checkConverted checks that a kit is all of an older one: every count and
// piece, in order and with its id, what was worn worn, and one shield for each
// Sword & Shield, and that nobody is weaker.
func checkConverted(t *testing.T, tn *Tuning, was oldKit, k Kit) {
	t.Helper()
	slots := [7]loot.Slot{loot.MainHand, loot.Helm, loot.Chest, loot.Boots, loot.Gloves, loot.Legs, loot.Amulet}
	rarities := [3]loot.Rarity{loot.Common, loot.Uncommon, loot.Epic}
	swords := []oldPiece{}
	for i, p := range was.pieces {
		want := Piece{ID: uint32(p.id), Slot: slots[p.slot], Rarity: rarities[p.quality], Line: Line(p.line), Gild: p.gild, Type: p.weapon, Keepsake: p.keepsake,
			Numbers: loot.Numbers{Attack: p.damage, Defense: p.armour, Health: p.health + p.essence}}
		if i >= len(k.Pieces) || k.Pieces[i] != want {
			t.Fatalf("%+v became %+v, want %+v", p, k.Pieces[min(i, len(k.Pieces)-1)], want)
		}
		if k.IsWorn(uint32(p.id)) != (was.worn[p.slot] == p.id) {
			t.Errorf("%+v is worn: %v", p, k.IsWorn(uint32(p.id)))
		}
		if p.slot == 0 && p.weapon == progress.SwordShield {
			swords = append(swords, p)
		}
	}
	if len(k.Pieces) != len(was.pieces)+len(swords) || int(k.Next) != was.next+len(swords) {
		t.Fatalf("%d pieces, %d of them Swords & Shields, became %d; the next id was %d and is %d", len(was.pieces), len(swords), len(k.Pieces), was.next, k.Next)
	}
	for i, sword := range swords {
		shield := k.Pieces[len(was.pieces)+i]
		if want := (Piece{ID: uint32(was.next + i), Slot: loot.OffHand, Rarity: rarities[sword.quality]}); shield != want {
			t.Errorf("the shield of %+v is %+v, want %+v", sword, shield, want)
		}
		if k.IsWorn(shield.ID) != (was.worn[0] == sword.id) {
			t.Errorf("the shield of %+v is worn: %v", sword, k.IsWorn(shield.ID))
		}
	}
	if k.Essence != was.essence || k.Fragments != was.fragments || k.Embers != was.embers || k.EndBossDry != was.dry || len(k.Materials) != len(was.materials) {
		t.Errorf("the counts of %+v became %+v", was, k)
	}
	for id, n := range was.materials {
		if k.Materials[id] != n {
			t.Errorf("%d %s became %d", n, id, k.Materials[id])
		}
	}
	c, pt := progress.New(), progress.Built()
	for hand := range progress.Types {
		harm, armour, health := was.might(hand)
		m, bare := tn.Might(k, c, hand, pt), tn.Might(Kit{}, c, hand, pt)
		if m.Harm < bare.Harm*(1+harm/100)-1e-9 || m.Armour < armour-1e-9 || m.Health < bare.Health+int(health+0.5) {
			t.Errorf("with a %s: %+v, was harm %v%%, armour %v, health %v", hand.ID(), m, harm, armour, health)
		}
	}
	if again, err := ReadRecord(k.Append(nil), tn); err != nil || !again.Equal(k) {
		t.Errorf("the converted kit is not read again: %v", err)
	}
}

// Every kit of forms 1 to 3 is read and converted, and nothing is lost.
func TestOlderKitsAreConverted(t *testing.T) {
	tn := Built()
	for seed := range uint64(3000) {
		was := olderKit(tn, rand.New(rand.NewPCG(604, seed)))
		form := 1 + seed%3
		if form < 3 { // no types and no keepsakes yet
			for i, p := range was.pieces {
				was.pieces[i].keepsake, was.pieces[i].weapon = "", 0
				if p.slot == 0 {
					was.pieces[i].weapon = progress.Family(p.line).Basic()
				}
			}
		}
		if form < 2 {
			was.dry = 0
		}
		k, err := ReadRecord(was.record(form), tn)
		if err != nil {
			t.Fatalf("seed %d, form %d: %v", seed, form, err)
		}
		if checkConverted(t, tn, was, k); t.Failed() {
			t.Fatalf("seed %d, form %d", seed, form)
		}
	}
}

// The strongest keeper there was, all Ember-Forged and fully gilded, with each
// weapon type in hand.
func TestAFullyGildedKitIsNoWeaker(t *testing.T) {
	tn := Built()
	for hand := range progress.Types {
		family, ok := hand.Family()
		if !ok {
			continue
		}
		for line := range 4 {
			was := oldKit{next: 8}
			for slot, best := range [7][4]int{{30}, {0, 10, 7}, {0, 18, 16}, {0, 7, 4}, {0, 7, 4}, {0, 13, 10}, {0, 0, 0, 15}} {
				p := oldPiece{id: slot + 1, slot: slot, quality: 2, line: line, damage: best[0], armour: best[1], health: best[2], essence: best[3], gild: 5}
				if slot == 0 {
					p.line, p.weapon = int(family), hand
				}
				was.pieces, was.worn[slot] = append(was.pieces, p), p.id
			}
			k, err := ReadRecord(was.record(3), tn)
			if err != nil {
				t.Fatal(err)
			}
			checkConverted(t, tn, was, k)
		}
	}
}

// A pack that the shields fill over its size keeps every piece, and only makes
// and finds no more until there is room.
func TestAPackOverItsSizeIsKept(t *testing.T) {
	tn := Built()
	was := oldKit{next: 1, essence: 1000, fragments: 50, materials: map[string]int{"root_fibre": 100}}
	for range tn.PackSize + 1 {
		was.pieces = append(was.pieces, oldPiece{id: was.next})
		was.next++
	}
	was.worn[0] = 1
	k, err := ReadRecord(was.record(3), tn)
	if err != nil || len(k.Pack()) != 2*tn.PackSize {
		t.Fatalf("%d in the pack, want %d; %v", len(k.Pack()), 2*tn.PackSize, err)
	}
	checkConverted(t, tn, was, k)
	if _, _, err := k.Craft(tn, loot.Helm, Melee, seeded(1)); !errors.Is(err, ErrPackFull) {
		t.Errorf("crafting: %v", err)
	}
	if _, _, err := k.Forge(tn, loot.Helm, Melee, seeded(1)); !errors.Is(err, ErrPackFull) {
		t.Errorf("forging: %v", err)
	}
	// A swap still works, both ways, and so does making room.
	n, err := k.Equip(was.pack(2))
	if err != nil || len(n.Pieces) != len(k.Pieces) {
		t.Errorf("equip: %v", err)
	}
	for len(k.Pack()) >= tn.PackSize {
		if k, _, err = k.BreakDown(tn, k.Pack()[0].ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := k.Craft(tn, loot.Helm, Melee, seeded(1)); err != nil {
		t.Errorf("crafting with room again: %v", err)
	}
}

// pack gives the id of the nth piece.
func (k oldKit) pack(n int) uint32 { return uint32(k.pieces[n-1].id) }

// What an older record may not hold is still refused, and one with no id left
// for a shield is refused, not given an id that is used.
func TestOlderFaultsAreRefused(t *testing.T) {
	tn := Built()
	good := func() oldKit {
		k := oldKit{next: 9, materials: map[string]int{"root_fibre": 2}}
		for slot := range 7 {
			k.pieces, k.worn[slot] = append(k.pieces, oldPiece{id: slot + 1, slot: slot}), slot+1
		}
		return k
	}
	if _, err := ReadRecord(good().record(3), tn); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*oldKit){
		"id twice":          func(k *oldKit) { k.pieces[1].id = 1 },
		"id 0":              func(k *oldKit) { k.pieces[1].id = 0 },
		"id not below next": func(k *oldKit) { k.pieces[1].id = 9 },
		"an eighth slot":    func(k *oldKit) { k.pieces[1].slot = 7 },
		"a fourth quality":  func(k *oldKit) { k.pieces[1].quality = 3 },
		"gilded common":     func(k *oldKit) { k.pieces[1].gild = 1 },
		"cloth charm":       func(k *oldKit) { k.pieces[6].line = 4 },
		"cloth weapon":      func(k *oldKit) { k.pieces[0].line = 4 },
		"another family":    func(k *oldKit) { k.pieces[0].weapon = progress.Bow },
		"worn wrong slot":   func(k *oldKit) { k.worn[1] = 3 },
		"worn not held":     func(k *oldKit) { k.worn[1] = 8 },
		"keepsake twice":    func(k *oldKit) { k.pieces[1].keepsake, k.pieces[2].keepsake = "a", "a" },
		"stat too big":      func(k *oldKit) { k.pieces[1].armour = 1001 },
		"a tier's material": func(k *oldKit) { k.materials["amber_sap"] = 1 },
		"no id left":        func(k *oldKit) { k.next = maxNext },
	} {
		k := good()
		change(&k)
		if got, err := ReadRecord(k.record(3), tn); !errors.Is(err, ErrRecord) {
			t.Errorf("%s: %v, %+v", name, err, got)
		}
	}
	// The most pieces a form 3 record held, all of them Swords & Shields.
	k := oldKit{next: 1}
	for range olderPieces {
		k.pieces = append(k.pieces, oldPiece{id: k.next})
		k.next++
	}
	got, err := ReadRecord(k.record(3), tn)
	if err != nil || len(got.Pieces) != 2*olderPieces {
		t.Fatalf("%d pieces, %v", len(got.Pieces), err)
	}
	checkConverted(t, tn, k, got)
}

// Gilded shares can add up to a half point: the order they are added in tells
// which way it is rounded.
func TestConvertedGildsKeepHalfPointOfHealth(t *testing.T) {
	was := oldKit{
		next: 6,
		worn: [7]int{0, 1, 2, 3, 4, 5},
		pieces: []oldPiece{
			{id: 1, slot: 1, quality: 2, armour: 9, health: 5},
			{id: 2, slot: 2, quality: 2, armour: 15, health: 14},
			{id: 3, slot: 3, quality: 2, armour: 6, health: 3, gild: 2},
			{id: 4, slot: 4, quality: 2, armour: 6, health: 3, gild: 2},
			{id: 5, slot: 5, quality: 2, armour: 11, health: 9, gild: 2},
		},
	}
	tn := Built()
	k, err := ReadRecord(was.record(3), tn)
	if err != nil {
		t.Fatal(err)
	}
	checkConverted(t, tn, was, k)
}
