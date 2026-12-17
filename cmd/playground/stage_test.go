package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
)

func TestTheStageKeepsTheGamesLayerOrder(t *testing.T) {
	var got []string
	note := func(name string) func() { return func() { got = append(got, name) } }
	drawStageLayers(note("ground and regrow"), note("figures"), note("shimmer"), note("shape"), note("effects"))
	want := []string{"ground and regrow", "figures", "shimmer", "shape", "effects"}
	if !slices.Equal(got, want) {
		t.Errorf("stage layers are %v, want %v", got, want)
	}
}

func TestHandsHoldTheChosenItemInItsOwnHand(t *testing.T) {
	sword, shield := &figure.Item{Name: "sword"}, &figure.Item{Name: "shield", Slot: figure.OffHand}
	axe, buckler := &figure.Item{Name: "axe"}, &figure.Item{Name: "buckler", Slot: figure.OffHand}
	m := &figure.Model{Weapon: sword, Shield: shield}
	bare := &figure.Model{Weapon: sword}
	items := []*figure.Item{sword, shield, axe, buckler}
	for name, c := range map[string]struct {
		m         *figure.Model
		hold      int
		main, off *figure.Item
	}{
		"its own":               {m, ownItems, sword, shield},
		"empty hands":           {m, noItems, nil, nil},
		"another weapon":        {m, 2, axe, shield},
		"another shield":        {m, 3, sword, buckler},
		"a shield it never had": {bare, 3, sword, buckler},
		"past the end: its own": {m, 9, sword, shield},
		"far below: its own":    {m, -7, sword, shield},
	} {
		if main, off := hands(c.m, items, c.hold); main != c.main || off != c.off {
			t.Errorf("%s: holds %v and %v", name, main, off)
		}
	}
}
