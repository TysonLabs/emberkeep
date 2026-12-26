package main

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The slinger has a clip for every mood, and plays it from the start as he
// is put in it, from where it is for one who comes late, and not after.
func TestTheSlingerPlaysHisMoods(t *testing.T) {
	k := kindOf(proto.AcornSlinger)
	for what, name := range moodClips {
		c := k.Clips[name]
		if c == nil {
			t.Fatalf("he has no clip %q", name)
		}
		var m mood
		m.hear(proto.Status{Thing: 1, What: what, Until: 10 + c.Length(), At: 10})
		got, at := m.clip(k, 10)
		if got != c || !c.Loop && at > 1e-9 {
			t.Errorf("%s: plays %v from %v s", name, got, at)
		}
		if _, late := m.clip(k, 10.2); !c.Loop && (late < 0.19 || late > 0.21) {
			t.Errorf("%s: 0.2 s in it is at %v s", name, late)
		}
		if got, _ := m.clip(k, 10+c.Length()+0.01); got != nil {
			t.Errorf("%s goes on after its mood", name)
		}
		m.hear(proto.Status{Thing: 1, What: what, Until: 10.3, At: 10.3})
		if got, _ := m.clip(k, 10.3); got != nil {
			t.Errorf("%s goes on after it was ended", name)
		}
	}
	var m mood
	m.hear(proto.Status{Thing: 1, What: proto.StatusAsleep, Until: 20, At: 10})
	if got, _ := m.clip(k, 11); got != nil {
		t.Errorf("asleep he plays %s", got.Name)
	}
}

// His hop shot and spin shot come up by chance, the same in every game,
// and never for his special.
func TestTheSlingersOtherShots(t *testing.T) {
	k := kindOf(proto.AcornSlinger)
	seen := map[string]int{}
	for n := range uint64(300) {
		name := "attack"
		if c := k.Vary(creature.AcornLob, n); c != nil {
			name = c.Name
		}
		seen[name]++
		if k.Vary(creature.AcornScatter, n) != nil {
			t.Fatal("his scatter is played with another clip")
		}
	}
	for _, name := range []string{"attack", "attack_hop", "attack_spin"} {
		if seen[name] < 60 {
			t.Errorf("of 300 shots %v are %s", seen[name], name)
		}
	}
}

func TestSlingerMoodPoseUsesServerTime(t *testing.T) {
	k := kindOf(proto.AcornSlinger)
	c := k.Clips["dig"]
	b := beast{kind: k, anim: creature.Animator{Kind: k}, mood: mood{what: proto.StatusDigs, until: 10 + c.Length()}}
	b.move(&seen{}, 10.5, 0.1)
	want := creature.Animator{Kind: k}
	want.Advance(creature.Input{}, 0.1)
	_, at := b.mood.clip(k, 10.5)
	want.PlayClip(c, at)
	if !slices.Equal(b.anim.Values(nil), want.Values(nil)) {
		t.Error("mood pose ran ahead of the server")
	}
}
