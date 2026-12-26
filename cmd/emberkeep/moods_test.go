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

// His ordinary shot shows nothing on the ground: his acorn flies, and comes
// back when it is batted. His scatter shows its circle.
func TestTheSlingersShotIsReadFromHisAcorn(t *testing.T) {
	creatureModelsForTest(t)
	g, _ := delver(t)
	setNow(g, 0)
	from, to := [3]float64{0, 1, 0}, [3]float64{8, 1, 0}
	a := creature.AcornLob
	hit := a.WindUp + a.Flight(8)
	g.hear([]proto.Event{
		proto.Thing{ID: 2, Kind: proto.AcornSlinger, Pos: from, Health: 18, Most: 18},
		proto.WindUp{ID: 2, Attack: a.ID, Form: a.Form, At: to, Radius: a.Radius, Start: 0, WindUp: hit, Lob: a.Lob},
	})
	if n := len(g.telegraphs(0.3)); n != 0 {
		t.Errorf("it shows %d marks on the ground", n)
	}
	if m := g.gardenNow((a.WindUp + hit) / 2); len(m.nuts) != 1 || len(m.seeds) != 0 {
		t.Errorf("half way there are acorns at %v, seeds at %v", m.nuts, m.seeds)
	}
	setNow(g, hit)
	g.hear([]proto.Event{proto.LobStopped{Thing: 2, By: me, Back: true, Pos: [3]float64{8, 2, 0}, At: hit, Ground: to}})
	if m := g.gardenNow(hit + 0.2); len(m.nuts) != 1 || !(m.nuts[0][0] < 6) {
		t.Errorf("batted, the acorns are at %v", m.nuts)
	}
	if m := g.gardenNow(hit + 1); len(m.nuts) != 0 {
		t.Error("the acorn flies on after it hit him")
	}
	sc := creature.AcornScatter
	setNow(g, 5)
	g.hear([]proto.Event{proto.WindUp{ID: 2, Attack: sc.ID, Form: sc.Form, At: from, Radius: sc.Radius, Start: 5, WindUp: sc.WindUp}})
	if n := len(g.telegraphs(5.3)); n != 1 {
		t.Errorf("his scatter shows %d marks on the ground, want 1", n)
	}
}

// A skill that turns his acorn makes a Shot of it, and he may be beaten while
// a batted one flies: no other acorn is seen to fly back then.
func TestOnlyOneAcornFliesBack(t *testing.T) {
	creatureModelsForTest(t)
	at := [3]float64{8, 2, 0}
	for name, after := range map[string]proto.Event{
		"turned": proto.Shot{ID: 9, From: at, Dir: [3]float64{-1, 0, 0}, Speed: 30, Range: 24, At: 1},
		"beaten": proto.Vanished{ID: 2, Fade: true, At: 1.1},
	} {
		g, _ := delver(t)
		setNow(g, 1)
		g.hear([]proto.Event{
			proto.Thing{ID: 2, Kind: proto.AcornSlinger, Pos: [3]float64{0, 1, 0}, Health: 18, Most: 18},
			proto.LobStopped{Thing: 2, By: me, Back: true, Pos: at, At: 1, Ground: at},
		})
		if len(g.gardenNow(1.2).nuts) != 1 {
			t.Fatal("the batted acorn does not fly")
		}
		g.hear([]proto.Event{after})
		if n := len(g.gardenNow(1.2).nuts); n != 0 {
			t.Errorf("%s: %d acorns fly back too", name, n)
		}
	}
}
