package combat

import (
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// five gives a weapon with a skill at each of levels 1, 2, 4, 6 and 8, as
// docs/skills.md's weapons have once every part is built.
func five() *Weapon {
	w := &Weapon{Name: "Test", Basic: Skill{Name: "Swing", Act: pose.Slash, Harm: 1}}
	for _, l := range []int{1, 2, 4, 6, 8} {
		w.Skills = append(w.Skills, Skill{ID: "s", Level: l, Name: "Skill", Act: pose.Slam, Harm: 1, Wait: 1})
	}
	return w
}

type slots = [progress.BarSlots]uint8

func TestTheDefaultBarIsTheFirstFourSkillsUnlocked(t *testing.T) {
	w := five()
	for _, c := range []struct {
		level int
		want  [progress.BarSlots]int
	}{
		{1, [4]int{1, 0, 0, 0}},
		{2, [4]int{1, 2, 0, 0}},
		{5, [4]int{1, 2, 3, 0}},
		{7, [4]int{1, 2, 3, 4}},
		// At level 8 the fifth skill waits off the bar until the keeper
		// puts it on.
		{8, [4]int{1, 2, 3, 4}},
		{10, [4]int{1, 2, 3, 4}},
	} {
		if got := w.Bar(c.level, slots{}); got != c.want {
			t.Errorf("level %d: bar %v, want %v", c.level, got, c.want)
		}
	}
}

func TestAKeptBarKeepsItsSlotsAndANewSkillTakesTheFirstEmptyOne(t *testing.T) {
	w := five()
	// Chosen at level 8: Meteor-like skill 5 in slot 1, the signature off.
	kept := slots{8, 2, 4, 6}
	if got := w.Bar(8, kept); got != [4]int{5, 2, 3, 4} {
		t.Errorf("bar %v", got)
	}
	// A slot left empty takes the next unlocked skill not on the bar.
	if got := w.Bar(6, slots{0, 4, 0, 0}); got != [4]int{1, 3, 2, 4} {
		t.Errorf("bar %v", got)
	}
	// A kept skill above the weapon level (after the tuning moved a level
	// up) leaves its slot, and one the weapon does not have is no skill.
	if got := w.Bar(4, slots{8, 3, 0, 0}); got != [4]int{1, 2, 3, 0} {
		t.Errorf("bar %v", got)
	}
	// A kept skill twice is on the bar once.
	if got := w.Bar(4, slots{4, 4, 0, 0}); got != [4]int{3, 1, 2, 0} {
		t.Errorf("bar %v", got)
	}
	if w.OnBar(1, 8, kept) || !w.OnBar(5, 8, kept) || w.OnBar(0, 8, kept) || w.OnBar(6, 8, kept) {
		t.Error("on the bar is not what Bar gives")
	}
	if w.Loadout(w.Bar(8, kept)) != kept {
		t.Error("a bar is not kept as the loadout it came from")
	}
}

func TestALoadoutIsChecked(t *testing.T) {
	w := five()
	for _, c := range []struct {
		level int
		slots slots
		want  error
	}{
		{8, slots{8, 2, 4, 6}, nil},
		{8, slots{0, 0, 0, 0}, nil},
		{6, slots{8, 2, 4, 6}, ErrLocked},
		{8, slots{3, 2, 4, 6}, ErrNoSkill},
		{8, slots{2, 2, 4, 6}, ErrSkillTwice},
	} {
		if err := w.CheckLoadout(c.level, c.slots); !errors.Is(err, c.want) {
			t.Errorf("level %d, %v: %v, want %v", c.level, c.slots, err, c.want)
		}
	}
}

// A signature skill (#606: Volley) is on key 1 for a keeper who never chose
// their bar. One who did keeps every skill they have on it, in its slot, and
// what would have come to it still comes.
func TestASignatureSkillTakesKeyOneOnlyFromAKeeperWhoNeverChose(t *testing.T) {
	old, w := five(), five()
	w.Skills = append(w.Skills, Skill{ID: "sig", Level: 1, Name: "Signature", Act: pose.Slam, Harm: 1, Wait: 1})
	w.Signature = 6
	for level, want := range map[int][progress.BarSlots]int{1: {6, 1}, 2: {6, 1, 2}, 4: {6, 1, 2, 3}, 6: {6, 1, 2, 3}, 8: {6, 1, 2, 3}} {
		if got := w.Bar(level, slots{}); got != want {
			t.Errorf("level %d, never chosen: %v, want %v", level, got, want)
		}
	}
	for _, kept := range []slots{{1}, {2, 1}, {4}, {8, 2, 4, 6}, {0, 0, 1, 0}, {6, 1, 0, 2}} {
		for level := 1; level <= progress.MaxLevel; level++ {
			was, is := old.Bar(level, kept), w.Bar(level, kept)
			for i, n := range was {
				if is[i] != n {
					t.Errorf("level %d, kept %v: the bar was %v and is %v", level, kept, was, is)
					break
				}
			}
		}
	}
	// Chosen, it is kept by its own number, and the first skill by its own.
	bar := [progress.BarSlots]int{1, 6, 2, 0}
	if kept := w.Loadout(bar); kept != (slots{1, SignatureNumber, 2, 0}) || w.CheckLoadout(2, kept) != nil || w.Bar(2, kept) != bar {
		t.Errorf("a bar of both: kept %v, back %v, %v", kept, w.Bar(2, kept), w.CheckLoadout(2, kept))
	}
	if err := w.CheckLoadout(8, slots{SignatureNumber, SignatureNumber}); !errors.Is(err, ErrSkillTwice) {
		t.Errorf("the signature twice: %v", err)
	}
	if err := old.CheckLoadout(8, slots{SignatureNumber}); !errors.Is(err, ErrNoSkill) {
		t.Errorf("a signature the weapon has not got: %v", err)
	}
}

func TestAQuestsSkillGoesToKeyOne(t *testing.T) {
	for _, c := range []struct{ bar, want [progress.BarSlots]int }{
		{[4]int{6, 1, 0, 0}, [4]int{1, 6, 0, 0}},
		{[4]int{1, 2, 3, 0}, [4]int{1, 2, 3, 0}},
		{[4]int{6, 2, 3, 4}, [4]int{1, 2, 3, 4}}, // it was not on the bar
	} {
		if got := ToKeyOne(c.bar, 1); got != c.want {
			t.Errorf("%v: %v, want %v", c.bar, got, c.want)
		}
	}
}

// A saved bar with room gets no Volley by itself.
func TestSavedBowLoadoutKeepsEmptySlots(t *testing.T) {
	w := Of(progress.Bow)
	kept := slots{2, 1}
	if err := w.CheckLoadout(2, kept); err != nil {
		t.Fatal(err)
	}
	if got := w.Bar(2, kept); got != [4]int{2, 1} {
		t.Fatalf("saved bar %v became %v", kept, got)
	}
}
