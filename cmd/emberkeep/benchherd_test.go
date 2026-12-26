package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// herdRig is one made-up creature of testdata/herd, and how many of its
// bones carry a part. They are written by TestWriteHerdRigs.
type herdRig struct {
	name         string
	bones, parts int
	boss         bool
}

// The counts are the Goblin Crags' before their first rework (8, 9 and 11),
// those of the scavenger and the Crystal Troll after it (20 and 41), and the
// most the bone budget of #627 asks for.
var herdRigs = []herdRig{
	{"mob_8", 8, 7, false}, {"mob_9", 9, 7, false}, {"mob_20", 20, 18, false}, {"mob_22", 22, 20, false}, {"mob_24", 24, 22, false},
	{"boss_11", 11, 10, true}, {"boss_41", 41, 39, true}, {"boss_128", 128, 126, true},
}

const herdFolder = "testdata/herd"

func TestHerdRigs(t *testing.T) {
	for _, r := range herdRigs {
		k, err := herdKind(filepath.Join(herdFolder, r.name))
		if err != nil {
			t.Error(err)
			continue
		}
		parts := 0
		for _, b := range k.Bones {
			if b.Part != "" {
				parts++
			}
		}
		if len(k.Rig.Bones) != r.bones || parts != r.parts || !k.AttackClip.Loop {
			t.Errorf("%s has %d bones and %d parts, want %d and %d", r.name, len(k.Rig.Bones), parts, r.bones, r.parts)
		}
	}
}

func TestBenchHerdStandsAndMoves(t *testing.T) {
	mobs, boss := filepath.Join(herdFolder, "mob_20"), filepath.Join(herdFolder, "boss_128")
	var h benchHerd
	if err := h.parse(mobs+",goblin_scavenger,"+boss, true, ""); err != nil {
		t.Fatal(err)
	}
	for _, k := range h.kinds {
		h.models = append(h.models, figure.Model{Name: k.Name, Kind: k, Rig: k.Rig})
	}
	h.stand(func(ahead, right float64) (x, y, z float64) { return ahead, 0, right }, 0)
	if len(h.them) != herdMobs+1 || len(h.them[herdMobs].anim.Kind.Rig.Bones) != 128 {
		t.Fatalf("the herd is %d", len(h.them))
	}
	if h.them[1].anim.Kind != creature.Named("goblin_scavenger") || h.them[2].anim.Kind != h.kinds[0] {
		t.Error("the mobs are not of each kind in turn")
	}
	for _, i := range []int{0, 1, herdMobs} {
		o := &h.them[i]
		bones := o.anim.Kind.Rig.Bones
		last := bones[len(bones)-1].Name
		o.move(0.01)
		was, ok := o.body.Where(last)
		o.move(0.25)
		if now, _ := o.body.Where(last); !ok || now == was {
			t.Errorf("creature %d: %s stays at %v", i, last, was)
		}
	}
}

func TestBenchHerdFlag(t *testing.T) {
	for _, c := range []struct {
		list     string
		pictured bool
		join     string
		want     string
	}{
		{"crag_troll,crystal_troll_boss", false, "", "needs -bench"},
		{"crag_troll,crystal_troll_boss", true, "a:1", "-join"},
		{"crag_troll", true, "", "two creatures or more"},
		{"crag_troll,,crag_troll", true, "", "two creatures or more"},
		{"crag_troll,testdata/herd/none", true, "", "testdata/herd/none"},
	} {
		var h benchHerd
		if err := h.parse(c.list, c.pictured, c.join); err == nil || !strings.Contains(err.Error(), c.want) || h.on() && len(h.kinds) == len(h.names) {
			t.Errorf("%q: %v, want %q", c.list, err, c.want)
		}
	}
	var h benchHerd
	if err := h.parse("", false, "a:1"); err != nil || h.on() || h.report(1) != "" {
		t.Errorf("no flag: %v", err)
	}
}
