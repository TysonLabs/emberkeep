package creature

import (
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

// howl is a special's clip for these tests: a burst round the hound, whose
// jaw opens as it hits. No creature built in has a special yet.
const howl = `{
  "$schema_version": 1,
  "action": "howl",
  "layer": "full",
  "phases": {"windup_ms": 1000, "strike_ms": 700, "recover_ms": 600},
  "hit_ms": 1000,
  "hit": {"shape": "circle", "radius": 3},
  "keys": [
    {"ms": 0, "name": "stand", "ease": "in-out", "joints": {"jaw.pitch": 0}},
    {"ms": 1000, "name": "howl", "ease": "in-out", "joints": {"jaw.pitch": -30}},
    {"ms": 2300, "name": "stand", "joints": {"jaw.pitch": 0}}
  ]
}`

func howling(t *testing.T) (*Kind, *Attack) {
	t.Helper()
	k := freshKind(t, "cinderhound")
	c, err := k.ReadClip("howl.json", []byte(howl))
	if err != nil {
		t.Fatal(err)
	}
	k.Clips["howl"] = c
	a := &Attack{ID: 900, Name: "Test Howl", Range: 4, Harm: 5, Cooldown: 8, Around: true}
	if err := k.armSpecial(a, c); err != nil {
		t.Fatal(err)
	}
	return k, a
}

func TestASpecialIsMadeFromItsOwnClip(t *testing.T) {
	k, a := howling(t)
	if err := k.Check(); err != nil {
		t.Fatal(err)
	}
	if a.Form != combat.Circle || a.Radius != 3 || a.WindUp != 1 || a.OpenEnd != 1.7 || a.RecoverEnd != 2.3 {
		t.Errorf("the special is %+v", a)
	}
	if pa, pc := k.Played(a); pa != a || pc != k.SpecialClip {
		t.Errorf("the special plays %v", pc.Name)
	}
	for _, other := range []*Attack{k.Attack, RootSlam, nil} {
		if pa, pc := k.Played(other); pa != k.Attack || pc != k.AttackClip {
			t.Errorf("%v plays %v", other, pc.Name)
		}
	}
	// A change to its clip changes its times, and only its.
	windUp := k.Attack.WindUp
	if err := k.Edit(k.SpecialClip, func() error { return k.SpecialClip.EndWindUp(1.2) }); err != nil {
		t.Fatal(err)
	}
	if a.WindUp != 1.2 || k.Attack.WindUp != windUp {
		t.Errorf("after an edit the special winds up for %v, the attack for %v", a.WindUp, k.Attack.WindUp)
	}
}

func TestAWrongSpecialIsFound(t *testing.T) {
	for name, change := range map[string]func(k *Kind){
		"no clip":                  func(k *Kind) { k.SpecialClip = nil },
		"a clip alone":             func(k *Kind) { k.Special = nil },
		"the attack again":         func(k *Kind) { k.Special = k.Attack },
		"the attack's clip":        func(k *Kind) { k.SpecialClip = k.AttackClip },
		"a clip that is not its":   func(k *Kind) { delete(k.Clips, "howl") },
		"an attack that is wrong":  func(k *Kind) { k.Special.Harm = 0 },
		"a kind without an attack": func(k *Kind) { k.Attack, k.AttackClip, k.Act = nil, nil, nil },
	} {
		k, _ := howling(t)
		change(k)
		if k.Check() == nil {
			t.Errorf("%s passes", name)
		}
	}
}

func TestACircleIsRoundTheCreatureOnlyWhenItSaysSo(t *testing.T) {
	_, a := howling(t)
	from, aim := [3]float64{100, 8, 100}, [3]float64{100, 9, 104}
	area, facing := a.Area(from, aim)
	if area.At != from || !near(facing, math.Pi/2) {
		t.Errorf("a circle round the creature is at %v, facing %v", area.At, facing)
	}
	a.Around = false
	if area, _ = a.Area(from, aim); area.At != [3]float64{100, 8, 104} {
		t.Errorf("a circle is at %v, want where the target stood", area.At)
	}
	for name, change := range map[string]func(a *Attack){
		"a strip": func(a *Attack) { *a = *EmberLunge },
		"a leap":  func(a *Attack) { a.Leap = true },
		"a lob":   func(a *Attack) { a.Lob = 12 },
	} {
		b := *a
		change(&b)
		b.Around = false
		before := b.Check()
		b.Around = true
		if err := b.Check(); err == nil || before != nil && name != "a leap" {
			t.Errorf("%s round the creature passes (without: %v)", name, before)
		}
	}
}

func TestASpecialPlaysItsClip(t *testing.T) {
	k, a := howling(t)
	jaw := k.JointNamed("jaw.pitch")
	pose := func(play func(an *Animator)) float64 {
		an := &Animator{Kind: k}
		play(an)
		an.Advance(Input{}, 0)
		return an.Values(nil)[jaw]
	}
	want := valuesAt(k, k.SpecialClip, 1)[jaw]
	if got := pose(func(an *Animator) { an.PlayAttackAt(a, 1, 0) }); math.Abs(got-want) > 1e-9 || got == 0 {
		t.Errorf("at its hit the special's jaw is %v, want %v", got, want)
	}
	plain := pose(func(an *Animator) { an.AttackAt(1, 0) })
	if got := pose(func(an *Animator) { an.PlayAttackAt(k.Attack, 1, 0) }); got != plain || got == want {
		t.Errorf("the attack's jaw is %v, want %v", got, plain)
	}
	// It ends with its own recovery, not the attack's (2.6 s).
	an := &Animator{Kind: k}
	if an.PlayAttackAt(a, 2.2, 0); !an.attacking {
		t.Error("the special ends early")
	}
	if an.PlayAttackAt(a, 2.3, 0); an.attacking {
		t.Error("the special goes on after its recovery")
	}
}

// A row of specialClips is read, refused and put in use as one of
// attackClips is.
func TestTheSpecialClipsTableIsUsed(t *testing.T) {
	a := &Attack{ID: 900, Name: "Test Howl", Range: 4, Harm: 5, Cooldown: 8}
	was := specialClips
	specialClips = []attackClip{{a, "cinderhound", "howl"}}
	t.Cleanup(func() {
		specialClips = was
		Cinderhound.Special, Cinderhound.SpecialClip = nil, nil
		clips, err := ReadClips(nil, "")
		if err != nil {
			t.Fatal(err)
		}
		UseClips(clips)
	})
	lunge := Cinderhound.WriteClip(Cinderhound.AttackClip)
	dir := fstest.MapFS{"cinderhound/lunge.json": {Data: lunge}}
	if _, err := ReadClips(dir, "work"); err == nil || !strings.Contains(err.Error(), `no clip howl.json for the attack "Test Howl"`) {
		t.Errorf("with no clip: %v", err)
	}
	if _, err := BuiltIn(); err == nil {
		t.Error("the built-in creatures are read without the special's clip")
	}
	dir["cinderhound/howl.json"] = &fstest.MapFile{Data: []byte(howl)}
	clips, err := ReadClips(dir, "work")
	if err != nil {
		t.Fatal(err)
	}
	UseClips(clips)
	if Cinderhound.Special != a || Cinderhound.SpecialClip != Cinderhound.Clips["howl"] || a.WindUp != 1 {
		t.Errorf("in use: special %v, from %v", Cinderhound.Special, Cinderhound.SpecialClip)
	}
}
