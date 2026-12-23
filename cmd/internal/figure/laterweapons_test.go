package figure

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// laterWeapon is a weapon of a later release, with the name its clips
// begin with. Nothing in the game refers to these yet.
type laterWeapon struct {
	rest  pose.Rest
	up    float64 // -1 for one that hangs from the fist
	items func(Stage) []*Item
	grids func(Stage) []*grid
}

// clip reads one of the weapon's stances, "idle" or "ready". They wait in
// data/later, not in data/animation, which the game loads whole: a clip
// moves there when its weapon is built.
func (w laterWeapon) clip(t *testing.T, part string) *pose.Action {
	t.Helper()
	name := string(w.rest) + "-" + part + ".json"
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "later", "animation", name))
	if err != nil {
		t.Fatal(err)
	}
	c, err := pose.ReadClip(name, b)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func laterWeapons() []laterWeapon {
	return []laterWeapon{
		{"sling", -1, func(s Stage) []*Item { return SlingItems(s, ClodGrass, false) },
			func(s Stage) []*grid { return []*grid{slingGrid(s, ClodGrass)} }},
		{"warding-bell", -1, func(s Stage) []*Item { return WardingBellItems(s, false) },
			func(s Stage) []*grid { return []*grid{bellGrid(s)} }},
		{"twin-daggers", 1, func(s Stage) []*Item { return TwinDaggersItems(s, false) },
			func(s Stage) []*grid { return []*grid{burglarGrid(s), shyGrid(s)} }},
		{"throwing-axes", 1, func(s Stage) []*Item { return ThrowingAxesItems(s, false) },
			func(s Stage) []*grid { return []*grid{cleaverGrid(s), cleaverGrid(s)} }},
	}
}

// Each later weapon loads at every stage: it is cells round a grip that a
// fist can close on, in the hands it should be in, and no larger than a
// keeper can carry.
func TestTheLaterWeaponsLoad(t *testing.T) {
	for _, w := range laterWeapons() {
		for s := range stageCount {
			items, grids := w.items(s), w.grids(s)
			if len(items) != len(grids) {
				t.Fatalf("%s: %d items, %d models", w.rest, len(items), len(grids))
			}
			for i, it := range items {
				if want := []Slot{MainHand, OffHand}[i]; it.Slot != want || !it.Alone || it.Name == "" {
					t.Errorf("%s: item %d is %q in the %v (alone %v), want the %v", w.rest, i, it.Name, it.Slot, it.Alone, want)
				}
				g := grids[i]
				if pos, _, _ := g.faces(); len(pos) == 0 {
					t.Errorf("%s stage %d: nothing to draw", w.rest, s)
				}
				if !g.filled(int(g.px), int(g.py), int(g.pz)) {
					t.Errorf("%s stage %d: the grip is empty", w.rest, s)
				}
				if tall := it.Hi[1] - it.Lo[1]; tall < 1 || tall > 2 {
					t.Errorf("%s stage %d: %.2f blocks long", w.rest, s, tall)
				}
				if wide := it.Hi[0] - it.Lo[0]; wide > 1.4 {
					t.Errorf("%s stage %d: %.2f blocks wide", w.rest, s, wide)
				}
			}
		}
	}
}

// Each stage looks different from the one before, and is reached at levels
// 1, 5 and 10.
func TestTheLaterWeaponsGrow(t *testing.T) {
	for level, want := range map[int]Stage{1: StagePlain, 4: StagePlain, 5: StageBrass, 9: StageBrass, 10: StageGold} {
		if got := StageAt(level); got != want {
			t.Errorf("level %d is stage %d, want %d", level, got, want)
		}
	}
	for _, w := range laterWeapons() {
		seen := map[string]Stage{}
		for s := range stageCount {
			print := partPrint(w.grids(s)[0])
			if was, ok := seen[print]; ok {
				t.Errorf("%s: stages %d and %d look the same", w.rest, was, s)
			}
			seen[print] = s
		}
	}
}

// The sock shows what its keeper stands on.
func TestTheSlingHoldsWhatYouStandOn(t *testing.T) {
	seen := map[string]Clod{}
	for c := range clodCount {
		print := partPrint(slingGrid(StagePlain, c))
		if was, ok := seen[print]; ok {
			t.Errorf("clods %d and %d look the same", was, c)
		}
		seen[print] = c
	}
}

// Each later weapon has its resting and its held pose, stances that loop
// without a jump, and the held one has its own first person.
func TestTheLaterWeaponsHaveTheirPoses(t *testing.T) {
	for _, w := range laterWeapons() {
		for _, part := range []string{"idle", "ready"} {
			c := w.clip(t, part)
			name := c.Name
			if !c.Loop || len(c.Keys) < 2 || !(c.Length() > 0) {
				t.Errorf("%s is not a stance that loops", name)
			}
			for j := range pose.Joints {
				first, set := c.Keys[0].Value(j)
				last, still := c.Keys[len(c.Keys)-1].Value(j)
				if first != last || set != still {
					t.Errorf("%s: %s jumps where its loop starts again", name, pose.Joints[j].Name)
				}
			}
			if fp := len(c.FP) > 0; fp != (part == "ready") {
				t.Errorf("%s has first-person keys: %v", name, fp)
			}
		}
	}
}
