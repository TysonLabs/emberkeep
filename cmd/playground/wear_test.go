package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/loot"
)

func TestTheWearOption(t *testing.T) {
	bog := figure.LookOf(loot.BogHide)
	boots, mixed := bog, bog
	boots.Boots = "bog_walker_boots"
	mixed.Helm, mixed.Cape = "", "amber_gilt"
	for text, want := range map[string]figure.Look{
		"":                                   {},
		"bog_hide":                           bog,
		"bog_hide, bog_walker_boots":         boots,
		"bog_hide,helm=none,cape=amber_gilt": mixed,
		"main_hand=crystal_troll_maul":       {MainHand: "crystal_troll_maul"},
		"crystal_troll_maul,main_hand=none":  {},
		"heartfire_dragon_scale_shield":      {OffHand: "heartfire_dragon_scale_shield"},
		"bog_walker_boots,bog_hide":          bog, // a tier is all its pieces
	} {
		if got, err := lookFrom(text); err != nil || got != want {
			t.Errorf("-wear %q: %+v, %v, want %+v", text, got, err, want)
		}
	}
	for text, says := range map[string]string{
		"mud":           "bog_walker_boots", // it lists what there is
		"hat=bog_hide":  `no slot "hat"`,
		"helm=mud":      `no model "mud"`,
		"ring=bog_hide": `no slot "ring"`,
	} {
		if _, err := lookFrom(text); err == nil || !strings.Contains(err.Error(), says) {
			t.Errorf("-wear %q: %v, want it to say %q", text, err, says)
		}
	}
}

func TestTheGuideNamesWhatCanBeWorn(t *testing.T) {
	doc := readGuide(t, "playground.md")
	for _, name := range strings.Split(wearNames(), ", ") {
		if !strings.Contains(doc, "`"+name+"`") {
			t.Errorf("docs/playground.md does not name %s", name)
		}
	}
}

func TestReducedMotionStopsCapeSway(t *testing.T) {
	fx := preview{reduced: true}
	for _, clock := range []float64{0, 1, 2} {
		if got, want := fx.flying("walk", clock), figure.CapeLift(3, clock, true); got != want {
			t.Fatalf("at %v seconds the cape lifts %v, want %v", clock, got, want)
		}
	}
}
