package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Gardener comes to the table of the hall as the keeper looks: she rises
// in light at her own place, and then sits down. The Old Keeper, who was
// there, sits, and is where he is.
func TestTheGardenerArrivesAndSits(t *testing.T) {
	g := &game{}
	g.at.realm, g.at.scene, g.entered, g.quests.entered = proto.Scene, "hall_seat", 2, 2
	g.quests.came, g.quests.age = 5, 5.1
	g.castAt(proto.CastAt{Who: "old_keeper", Shown: true, Awake: true, Pos: [3]float64{22, 4, 40}})
	g.quests.age = 8
	g.castAt(proto.CastAt{Who: "gardener", Shown: true, Awake: true, Pos: [3]float64{40, 4, 26}})
	old, her := &g.folk[0], &g.folk[1]
	if old.Comes || old.Rest != castmodel.Sit {
		t.Errorf("he is %+v", old)
	}
	if !her.Comes || her.Rest != castmodel.Stand {
		t.Errorf("she is %+v", her)
	}
	g.castSits()
	if her.Rest != castmodel.Stand {
		t.Error("she sits before she is there")
	}
	g.quests.age += arriveSits
	if g.castSits(); her.Rest != castmodel.Sit {
		t.Error("she does not sit down")
	}
}
