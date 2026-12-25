package figure

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// A look swaps, hides and shows parts, and shares the rest; one the
// creature does not have is its own.
func TestALookChangesItsParts(t *testing.T) {
	k := *creature.Named("crag_troll")
	k.Bones = slices.Clone(k.Bones)
	var with []int
	for i, b := range k.Bones {
		if b.Part != "" && !b.Hidden {
			with = append(with, i)
		}
	}
	swapped, hidden, shown := with[0], with[1], with[2]
	k.Bones[shown].Hidden = true
	k.Looks = map[string]creature.Look{creature.DamagedLook: {
		Parts: map[int]string{swapped: k.Bones[with[3]].Part}, Hide: []int{hidden}, Show: []int{shown}}}
	parts, err := creatureParts(&k)
	if err != nil {
		t.Fatal(err)
	}
	m := newCreature(&k, parts, false)
	if err := m.addLooks(parts, false); err != nil {
		t.Fatal(err)
	}
	l := m.looks[creature.DamagedLook]
	if want := []int{swapped, shown}; l == nil || !slices.Equal(l.own, want) {
		t.Fatalf("the look has %+v, want parts of its own on %v", l, want)
	}
	if parts[hidden] == nil || parts[shown] != nil {
		t.Error("making a look changed the creature's own parts")
	}
	m.vox, l.vox = &voxParts{}, &voxParts{}
	for look, want := range map[string]*voxParts{"": m.vox, creature.DamagedLook: l.vox, "no_such_look": m.vox} {
		if got, _ := (&Figure{Model: &m, Look: look}).parts(); got != want {
			t.Errorf("look %q is drawn with the wrong parts", look)
		}
	}
	k.Looks = map[string]creature.Look{"torn": {Parts: map[int]string{swapped: "no_such.vox"}}}
	if m.addLooks(parts, false) == nil {
		t.Error("a look with a part that was not read is no error")
	}
}
