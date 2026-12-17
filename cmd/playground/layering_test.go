package main

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
)

// -base and -then make a movement of their own, named after its parts,
// and refuse what they cannot show.
func TestComposeMotion(t *testing.T) {
	t.Cleanup(func() {
		for n := range pose.Motions {
			if strings.Contains(n, " on ") || strings.Contains(n, " then ") {
				delete(pose.Motions, n)
			}
		}
	})
	name, err := composeMotion(layerOptions{motion: "slash", base: "walk"})
	if err != nil || name != "slash on walk" {
		t.Fatalf("got %q, %v", name, err)
	}
	if m := pose.Motions[name]; m.Act != pose.Slash || m.Then.Forward != 3 || !m.Then.Ready {
		t.Errorf("slash on walk is %+v", m)
	}
	name, err = composeMotion(layerOptions{motion: "slash", base: "dodge", then: "chop", blendMS: 120, blend: true})
	if err != nil || name != "slash on dodge then chop in 120 ms" {
		t.Fatalf("got %q, %v", name, err)
	}
	m := pose.Motions[name]
	if !m.Through || m.Next == nil || m.Next.Act != pose.Chop || !m.Next.Through || m.Fade != 0.12 || !m.OwnFade {
		t.Errorf("the chain is %+v", m)
	}
	if name, err := composeMotion(layerOptions{motion: "run"}); err != nil || name != "run" {
		t.Errorf("with neither: %q, %v", name, err)
	}
	for _, c := range []struct {
		o    layerOptions
		want string
	}{
		{layerOptions{base: "walk"}, "go with -motion"},
		{layerOptions{motion: "slash", blend: true}, "goes with -then"},
		{layerOptions{motion: "slash", base: "ready"}, "-base ready"},
		{layerOptions{motion: "slash", base: "swim"}, "-base swim"},
		{layerOptions{motion: "walk", base: "run"}, "walk has no clip"},
		{layerOptions{motion: "slash", then: "wave"}, `no movement called "wave"`},
		{layerOptions{motion: "slash", then: "chop", blend: true, blendMS: 3000}, "from 0 to 2000"},
		{layerOptions{motion: "slash", then: "chop", effects: true}, "-effects"},
		{layerOptions{motion: "roll", then: "chop"}, "runs through once"},
	} {
		if _, err := composeMotion(c.o); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%+v: got %v, want an error with %q", c.o, err, c.want)
		}
	}
}

// The window's time line starts the next clip of a chain when the first
// ends, each playing.
func TestTheTimeLineStartsTheNextClip(t *testing.T) {
	m := pose.Motions["slash"].Chain(pose.Motions["chop"], -1)
	c := newClip(m, pose.Standard)
	acting := func(t float64) *pose.Action {
		mo := c.at(t)
		act, _, _, _ := mo.anim.Acting()
		return act
	}
	if act := acting(pose.Slash.Length() / 2); act != pose.Slash {
		t.Errorf("in the first part the action is %v", act)
	}
	if act := acting(pose.Slash.Length() + 0.1); act != pose.Chop {
		t.Errorf("after the first part the action is %v, want the chop", act)
	}
	again := c.length() + pose.Slash.Length() + 0.1
	if act := acting(again); act != pose.Chop {
		t.Errorf("in the second playing the action is %v, want the chop", act)
	}
}
