package pose

import (
	"math"
	"testing"
)

// A later weapon's clips are found by their names alone (#469).
func TestALaterWeaponsClipsNeedNoCode(t *testing.T) {
	r := RestFor("great_axe")
	if r != "great-axe" || r.Idle() == nil || r.Ready() == nil || r.Run() != nil {
		t.Errorf("the Great Axe rests as %q", r)
	}
	if RestFor("frost_staff").Run() == nil {
		t.Error("the Frost Staff has a run of its own")
	}
	if RestFor("slash") != RestRelaxed || RestFor("no_such") != RestRelaxed {
		t.Error("a weapon with no clips does not rest relaxed")
	}
	a := SkillClip("great-axe-big-chop")
	if a == nil || !a.Steps || a.HitTime() != 0.42 {
		t.Fatalf("Big Chop's clip is %+v", a)
	}
	if m := Motions["great-axe-big-chop"]; m.Act != a || m.Then.Rest != r {
		t.Errorf("a tool plays it from %+v", m.Then)
	}
	if SkillClip("great-axe-idle") != nil || SkillClip("echo-ptoo") != nil || SkillClip("slash") != nil {
		t.Error("a stance, an emote or a built-in clip is a later weapon's skill")
	}
}

// The part of a held skill's clip that repeats goes round, and the rest
// plays once.
func TestAHeldClipGoesRound(t *testing.T) {
	roll := SkillClip("war-drum-drum-roll")
	from, to, ok := roll.Repeats()
	if !ok || from != 0.25 || to != 0.75 {
		t.Fatalf("Drum Roll repeats from %v to %v, %v", from, to, ok)
	}
	for held, want := range map[float64]float64{0.1: 0.1, 0.7: 0.7, 0.75: 0.25, 1.35: 0.35, 2.75: 0.25} {
		if got := roll.Round(held); math.Abs(got-want) > 1e-9 {
			t.Errorf("held %v s it is at %v, want %v", held, got, want)
		}
	}
	if got := Slash.Round(99); got != Slash.Length() {
		t.Errorf("a clip that does not repeat is at %v", got)
	}
}
