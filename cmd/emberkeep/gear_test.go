package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The answers to the hearth's requests say what HearthKeeper's copy on
// #323 says.
func TestGearAnswersSayTheCopy(t *testing.T) {
	tu := gear.Built()
	old := sampleKit()
	hood := gear.Piece{ID: old.Next, Slot: gear.Head, Quality: gear.Common, Line: gear.Ranged, Armour: 2}
	made := old
	made.Pieces = append(append([]gear.Piece(nil), old.Pieces...), hood)
	gloves := old.Pieces[len(old.Pieces)-2] // the ember-forged gloves, +2
	full := old
	full.Pieces = append([]gear.Piece(nil), old.Pieces...)
	full.Pieces[len(full.Pieces)-2].Gild = gear.MaxGild
	broken := old
	broken.Fragments += 3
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

// Loot shows as the copy's toasts, a rare ember-forged piece as the big
// banner, and the quality word is always in a piece's toast.
func TestLootToasts(t *testing.T) {
	tu := gear.Built()
	f := gear.Found{Essence: 5, Fragments: 1, Materials: map[string]int{"root_fibre": 2},
		Pieces: []gear.Piece{
			{ID: 1, Slot: gear.Head, Quality: gear.Uncommon, Line: gear.Ranged},
			{ID: 2, Slot: gear.Weapon, Quality: gear.EmberForged, Line: gear.Ranged},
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
	if big != "Ember-Forged! Ember-Forged Bow" {
		t.Errorf("banner %q", big)
	}
}

// Compare says Better or Weaker against the worn piece; armour of another
// family is said to fit; a weapon is "Hold it".
func TestCompare(t *testing.T) {
	tu := gear.Built()
	k := sampleKit() // wears a common Bramble Vest, holds the Bow
	var spare, legs gear.Piece
	for _, p := range k.Pack() {
		switch {
		case p.Slot == gear.Chest && p.Line == gear.Melee:
			spare = p
		case p.Slot == gear.Legs:
			legs = p
		}
	}
	c := compare(tu, k, spare, progress.Bow)
	if len(c) != 2 || !c[0].better || c[0].weaker {
		t.Errorf("an uncommon vest beside a common one: %+v", c)
	}
	if !gear.OffFamily(spare, progress.Bow) || gear.OffFamily(legs, progress.Bow) {
		t.Error("the Oakbark vest should fit, but a bit weaker, with the Bow")
	}
	worn, _ := k.WornIn(gear.Chest)
	weaker := spare
	weaker.Armour, weaker.Health = 1, 0
	if c := compare(tu, k, weaker, progress.Bow); !c[0].weaker || c[0].better {
		t.Errorf("a weaker vest than %+v: %+v", worn, c)
	}
	if c := compare(tu, k, worn, progress.Bow); c[0].better || c[0].weaker || !c[0].nothingToMatch {
		t.Errorf("the worn vest against itself: %+v", c)
	}
	if equipWords(gear.Piece{Slot: gear.Weapon}) != "Hold it" || equipWords(spare) != "Wear it" {
		t.Error("the equip words")
	}
}

// Esc in My Gear goes back to Progress, and in the Hearth back to the
// Guide's page.
func TestEscGoesBackFromGearAndTheHearth(t *testing.T) {
	g := fighter()
	g.escape()
	g.choose(rowProgress)
	g.openGear()
	g.escape()
	if !g.menu.open || g.menu.pane != paneProgress {
		t.Fatalf("Esc in My Gear: open %v, pane %d", g.menu.open, g.menu.pane)
	}
	g.escape()
	g.escape()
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
