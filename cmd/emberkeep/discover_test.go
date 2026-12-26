package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestTheCodexTheGameIsBuiltWithHasNothingWrong(t *testing.T) {
	for _, err := range codexWrong {
		t.Error(err)
	}
}

func TestAGameStartsKnowingItsWeaponAndItsLand(t *testing.T) {
	w := new(world.World)
	g := newGame(worldgen.New(1, 1), w, ownX+0.5, ownZ+0.5)
	for _, id := range []string{"sword_and_shield", "family_melee", "place_your_land"} {
		if !g.found[id] {
			t.Errorf("%s is not found at the start", id)
		}
	}
	for _, id := range []string{"place_training_grounds", "training_dummy", "place_hearth", "block_planks"} {
		if g.found[id] {
			t.Errorf("%s is found before it was met", id)
		}
	}
}

func TestMeetingThingsFindsTheirEntries(t *testing.T) {
	g := fighter()
	if !g.enters(proto.Entered{World: proto.Grounds, At: [3]float64{1, 2, 3}}) {
		t.Fatal("did not enter the grounds")
	}
	if !g.found["place_training_grounds"] {
		t.Error("entering the grounds did not find them")
	}
	g.things = map[int]*seen{7: {kind: proto.Dummy, health: 100, most: 100, struck: neverHit}}
	g.hurts(proto.Hurt{ID: 7, By: me + 1, Harm: 10, Health: 90})
	if g.found["training_dummy"] {
		t.Error("another player's blow found the dummy for this one")
	}
	g.hurts(proto.Hurt{ID: 7, By: me, Harm: 10, Health: 80})
	if !g.found["training_dummy"] {
		t.Error("hitting the dummy did not find it")
	}
}

func TestEveryBlockOnTheBarHasAnEntry(t *testing.T) {
	for _, b := range build.Palette[:build.Everyday] {
		f := codex.Found{}
		if got := codexBook.Meet(f, codex.PlaceBlock, b.String()); len(got) != 1 {
			t.Errorf("placing %s finds %d entries, want 1", b, len(got))
		}
	}
}
