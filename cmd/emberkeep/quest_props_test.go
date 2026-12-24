package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
)

// The flowers to mend in the fight with the rude weed are pieces, and shine
// as every thing does that a step wants (#467, #468).
func TestTheThirstyFlowersShine(t *testing.T) {
	q := quest.Built().Quest("polite_weeds")
	if q == nil {
		t.Fatal("there is no quest polite_weeds")
	}
	n := 0
	for i := range q.Steps {
		s := &q.Steps[i]
		if s.Scene == nil || s.Scene.Mends == nil {
			continue
		}
		n++
		if !questWants(s, s.Scene.Mends.Prop) {
			t.Errorf("the step %s does not want its %s", s.ID, s.Scene.Mends.Prop)
		}
		if questWants(s, "stair_lantern") {
			t.Errorf("the step %s wants the stair lantern", s.ID)
		}
	}
	if n == 0 {
		t.Error("no step has things to mend")
	}
}

// Each thing of the Gardener's quest is pieces, none a picture that turns,
// and a planted flower stands on its bed's soil, not in the stone.
func TestTheWeedsThingsArePieces(t *testing.T) {
	q := quest.Built().Quest("polite_weeds")
	if q == nil {
		t.Fatal("there is no quest polite_weeds")
	}
	for _, p := range q.Props {
		if _, ok := questprop.Built().Parts(q, p.Model, 1, false, 0); !ok {
			t.Errorf("the %s has no model %q", p.ID, p.Model)
		}
	}
	n := q.Step("beds")
	for _, m := range q.Steps[n].Match.Pairs {
		p, _ := q.Prop(m.Prop)
		parts, _ := questprop.Built().Parts(q, p.Model, 1, true, n)
		if len(parts) != 1 || parts[0].At[1] != 13 {
			t.Errorf("the planted %s is %+v, not one piece 13 voxels up", m.Prop, parts)
		}
	}
}
