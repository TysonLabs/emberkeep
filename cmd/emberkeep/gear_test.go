package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The answers to the hearth's requests say what HearthKeeper's copy on
// #323 says.
func TestGearAnswersSayTheCopy(t *testing.T) {
	tu := gear.Built()
	old := sampleKit()
	hood := gear.Piece{ID: old.Next, Slot: loot.Helm, Rarity: loot.Common, Line: gear.Ranged, Numbers: loot.Numbers{Defense: 2}}
	made := old
	made.Pieces = append(append([]gear.Piece(nil), old.Pieces...), hood)
	gloves := old.Pieces[len(old.Pieces)-2] // the Epic gloves, +2
	full := old
	full.Pieces = append([]gear.Piece(nil), old.Pieces...)
	full.Pieces[len(full.Pieces)-2].Gild = gear.MaxGild
	broken := old
	broken.Fragments += 3
	scales := old
	scales.Materials = map[string]int{"root_fibre": 7, "bright_sap": 3, "bog_hide_moss_iron": 2}
	essence := old
	essence.Essence += 8
	for _, c := range []struct {
		e    proto.Gear
		want string
	}{
		{proto.Gear{Kit: made, Act: proto.ActCraft, Piece: hood.ID}, "Made! Common Bramble Hood"},
		{proto.Gear{Kit: old, Act: proto.ActGild, Piece: gloves.ID}, "Gilded! +2"},
		{proto.Gear{Kit: full, Act: proto.ActGild, Piece: gloves.ID}, "Fully gilded! +5"},
		{proto.Gear{Kit: broken, Act: proto.ActBreakDown, Piece: 99}, "+3 Fragments"},
		{proto.Gear{Kit: scales, Act: proto.ActBreakDown, Piece: 99}, "+2 Bog-Hide"},
		{proto.Gear{Kit: essence, Act: proto.ActBreakDown, Piece: 99}, "+8 Ember Essence"},
		{proto.Gear{Kit: old, Act: proto.ActForge, Refused: proto.NotEnough}, "Need 4 more fragments"},
		{proto.Gear{Kit: old, Act: proto.ActEquip, Refused: proto.NotFighting}, "Not while fighting!"},
		{proto.Gear{Kit: old, Act: proto.ActEquip, Refused: proto.NotDungeon}, "Not inside a dungeon!"},
		{proto.Gear{Kit: old, Act: proto.ActEquip}, ""},
	} {
		if got := gearSaid(tu, old, c.e); got != c.want {
			t.Errorf("act %d refused %d: %q, want %q", c.e.Act, c.e.Refused, got, c.want)
		}
	}
}

// A second request made before the first answer can name a piece whose
// state the first request changed. Its refusal still tells the player why.
func TestAStaleGearRequestSaysWhy(t *testing.T) {
	e := proto.Gear{Kit: sampleKit(), Act: proto.ActUpgrade, Refused: proto.NotThat}
	if got := gearSaid(gear.Built(), e.Kit, e); got != "That piece can't be changed." {
		t.Errorf("NotThat said %q", got)
	}
}

// A request's terminal answer replaces the last request's words even when
// the new answer, such as a kept Equip, deliberately has no success copy.
func TestEachGearAnswerReplacesTheLastWords(t *testing.T) {
	g := fighter()
	k := sampleKit()
	g.learnGear(proto.Gear{Kit: k, Act: proto.ActEquip, Refused: proto.NotFighting})
	if g.gear.said != "Not while fighting!" {
		t.Fatalf("refusal said %q", g.gear.said)
	}
	g.learnGear(proto.Gear{Kit: k, Act: proto.ActEquip, Refused: proto.Kept})
	if g.gear.said != "" {
		t.Errorf("kept Equip left the old refusal %q", g.gear.said)
	}
}

// Loot shows as the copy's toasts, an Epic piece as the big
// banner, and the rarity's word is always in a piece's toast.
func TestLootToasts(t *testing.T) {
	tu := gear.Built()
	f := gear.Found{Essence: 5, Fragments: 1, Materials: map[string]int{"root_fibre": 2},
		Pieces: []gear.Piece{
			{ID: 1, Slot: loot.Helm, Rarity: loot.Uncommon, Line: gear.Ranged},
			{ID: 2, Slot: loot.MainHand, Rarity: loot.Epic, Line: gear.Ranged},
		}}
	got, big := toastsFor(tu, f)
	want := []string{"Found! Uncommon Bramble Hood", "+5 Ember Essence", "+2 Root Fibre", "+1 Fragment"}
	if len(got) != len(want) {
		t.Fatalf("toasts %+v", got)
	}
	for i, ts := range got {
		words := ts.words
		if ts.kind == toastPiece {
			words += tu.Name(ts.piece)
		}
		if words != want[i] {
			t.Errorf("toast %d: %q, want %q", i, words, want[i])
		}
	}
	if big != "Epic! Bow" {
		t.Errorf("banner %q", big)
	}
}

// Compare says Better or Weaker against the worn piece; a weapon is
// "Hold it".
func TestCompare(t *testing.T) {
	tu := gear.Built()
	k := sampleKit() // wears a common Bramble Vest, holds the Bow
	var spare gear.Piece
	for _, p := range k.Pack() {
		if p.Slot == loot.Chest && p.Line == gear.Melee {
			spare = p
		}
	}
	c := compare(tu, k, spare, progress.Bow)
	if len(c) != 3 || c[0].better || c[0].weaker || !c[1].better || !c[2].better {
		t.Errorf("an uncommon vest beside a common one: %+v", c)
	}
	worn, _ := k.WornIn(loot.Chest)
	weaker := spare
	weaker.Defense, weaker.Health = 1, 0
	if c := compare(tu, k, weaker, progress.Bow); !c[1].weaker || c[1].better {
		t.Errorf("a weaker vest than %+v: %+v", worn, c)
	}
	if c := compare(tu, k, worn, progress.Bow); c[0].better || c[0].weaker || !c[0].nothingToMatch {
		t.Errorf("the worn vest against itself: %+v", c)
	}
	if equipWords(gear.Piece{Slot: loot.MainHand}) != "Hold it" || equipWords(spare) != "Wear it" {
		t.Error("the equip words")
	}
}

// Esc in Inventory goes back to play, and in the Hearth back to the
// Guide's page.
func TestEscGoesBackFromGearAndTheHearth(t *testing.T) {
	g := fighter()
	g.openRPG(rpgInventory)
	g.escape()
	if g.rpg.open != rpgNone || g.menu.open || g.inMenu() {
		t.Fatalf("Esc in Inventory: menu %d, game menu %v", g.rpg.open, g.menu.open)
	}
	g.at.menu = true
	g.openHearth()
	g.escape()
	if !g.at.menu || g.guide.hearth.open {
		t.Fatalf("Esc in the Hearth: guide %v, hearth %v", g.at.menu, g.guide.hearth.open)
	}
}

// The game takes a Gear and a Found: the kit, the answer and the toasts.
func TestTheGameLearnsGear(t *testing.T) {
	g := fighter()
	k := sampleKit()
	g.hear([]proto.Event{proto.Gear{Kit: k}})
	if !g.kit().Equal(k) || g.gear.said != "" {
		t.Fatalf("kit %+v, said %q", g.kit(), g.gear.said)
	}
	g.hear([]proto.Event{proto.Gear{Kit: k, Act: proto.ActForge, Refused: proto.NotEnough}})
	if g.gear.said != "Need 4 more fragments" {
		t.Errorf("said %q", g.gear.said)
	}
	g.hear([]proto.Event{proto.Found{Found: gear.Found{Essence: 3}}})
	if len(g.gear.toasts) != 1 {
		t.Fatalf("toasts %+v", g.gear.toasts)
	}
	g.gear.pass(toastTime + 0.1)
	g.gear.pass(gearSaidTime)
	if len(g.gear.toasts) != 0 || g.gear.said != "" {
		t.Errorf("after they show: toasts %+v, said %q", g.gear.toasts, g.gear.said)
	}
}

// Break Down offers a tier's piece for its material, Craft can upgrade only
// Spring's common pieces, and Gild only its Epic ones (#604).
func TestTheHearthTellsSpringFromTheTiers(t *testing.T) {
	k := sampleKit()
	var tiered []uint32
	for _, r := range []loot.Rarity{loot.Common, loot.Epic} {
		it, ok := loot.Built().Piece(loot.Chest, loot.BogHide, r, progress.NoWeapon)
		if !ok {
			t.Fatal("no Bog-Hide chest")
		}
		p := gear.PieceOf(it)
		p.ID = k.Next
		k.Next++
		k.Pieces, tiered = append(k.Pieces, p), append(tiered, p.ID)
	}
	shield := gear.Piece{ID: k.Next, Slot: loot.OffHand, Line: gear.Melee}
	k.Next++
	k.Pieces = append(k.Pieces, shield)
	tu := gear.Built()
	for name, list := range map[string][]gear.Piece{"upgradable": upgradable(tu, k), "gildable": gildable(k)} {
		if len(list) == 0 {
			t.Errorf("nothing is %s", name)
		}
		for _, p := range list {
			if slices.Contains(tiered, p.ID) || p.ID == shield.ID {
				t.Errorf("%+v is %s", p, name)
			}
		}
	}
	for _, p := range upgradable(tu, k) {
		k.Essence, k.Materials = 1000, map[string]int{"root_fibre": 100, "bright_sap": 100}
		if _, _, err := k.Upgrade(tu, p.ID, fixedRand{}); err != nil {
			t.Errorf("%+v is offered, and refused: %v", p, err)
		}
	}
}

// Every rarity's piece has its own word and colour in the Found toast; an Epic
// or a Legendary one has the banner; a tier's material has its name.
func TestToastsOfTheTiers(t *testing.T) {
	tu := gear.Built()
	for r := range loot.Rarities {
		it, _ := loot.Built().Piece(loot.Cape, loot.BogHide, r, progress.NoWeapon)
		p := gear.PieceOf(it)
		ts, big := toastsFor(tu, gear.Found{Pieces: []gear.Piece{p}, Materials: map[string]int{"bog_hide_moss_iron": 3}})
		if banner := r >= loot.Epic; banner != (big == r.Name()+"! "+tu.Plain(p)) || banner == (len(ts) == 2) {
			t.Errorf("%s: %+v and %q", r.Name(), ts, big)
		}
		if last := ts[len(ts)-1]; last.words != "+3 Bog-Hide" {
			t.Errorf("the material says %q", last.words)
		}
	}
}

type fixedRand struct{}

func (fixedRand) Float64() float64 { return 0 }
func (fixedRand) IntN(int) int     { return 0 }
