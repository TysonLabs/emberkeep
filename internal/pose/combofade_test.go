package pose

import (
	"math"
	"testing"
	"testing/fstest"
)

// StartOver blends over its own time, not the blending file's.
func TestStartOverBlendsOverItsOwnTime(t *testing.T) {
	var a Animator
	if !a.Start(Slash) {
		t.Fatal("the slash did not start")
	}
	run(&a, Input{Ground: true}, Slash.Length()+0.001)
	if act, _, _, _ := a.Acting(); act != nil {
		t.Fatal("the slash did not end")
	}
	if !a.StartOver(Slash, 0.1) {
		t.Fatal("the second slash did not start")
	}
	if !a.fade.on || a.fade.length != 0.1 || a.fade.fromName != "slash" {
		t.Errorf("the fade is %+v, want 0.1 s from the slash", a.fade)
	}
	if a.fadeOwn {
		t.Error("the animator keeps the combo's time for its other fades")
	}
	// A tool's own time still wins.
	var b Animator
	b.SetFade(0.3)
	b.StartOver(Slash, 0.1)
	if b.fade.length != 0.3 {
		t.Errorf("with a tool's time the fade takes %v s", b.fade.length)
	}
}

// A move cancel (#235) blends the upper body from the blow to what is
// under it over its own time.
func TestStopOverBlendsOverItsOwnTime(t *testing.T) {
	var a Animator
	a.Start(Slash)
	run(&a, Input{Ground: true}, 0.45)
	a.StopOver(0.12)
	if act, _, _, _ := a.Acting(); act != nil {
		t.Fatal("the blow goes on")
	}
	if !a.fade.on || a.fade.length != 0.12 || a.fade.from != Slash || math.Abs(a.fade.at-0.45) > 1e-9 {
		t.Errorf("the fade is %+v, want 0.12 s from the slash at 0.45 s", a.fade)
	}
}

// A roll in the cancel window (#235) ends the blow it took over at once.
// The body goes on blending to the roll as the takeover did: the same
// pose a moment later, and never the blow again.
func TestEndTuckedEndsTheBlowAndKeepsTheBlend(t *testing.T) {
	var a, b Animator
	for _, x := range []*Animator{&a, &b} {
		x.Start(Slash)
		run(x, Input{Ground: true}, 0.45)
		x.Tuck()
		run(x, Input{Ground: true, Roll: 0.1}, 0.03) // part of the 80 ms takeover
	}
	b.EndTucked()
	// The body blends to the roll as it did, frame by frame, and the blow
	// ends once the roll has taken it over wholly.
	for i := 0; i < 12; i++ {
		pa, pb := a.Pose(), b.Pose()
		fa, fb := v1Fields(&pa), v1Fields(&pb)
		for j := range fa {
			if d := math.Abs(fa[j] - fb[j]); d > 1e-9 {
				t.Fatalf("frame %d: field %d of the pose differs by %v", i, j, d)
			}
		}
		run(&a, Input{Ground: true, Roll: 0.2}, frame)
		run(&b, Input{Ground: true, Roll: 0.2}, frame)
	}
	if act, _, _, _ := b.Acting(); act != nil || b.Tucked() {
		t.Fatal("the tucked blow goes on after the takeover")
	}
	if act, _, _, _ := a.Acting(); act != Slash {
		t.Fatal("without EndTucked the blow ended")
	}
	// An action not tucked is left alone.
	var c Animator
	c.Start(Slash)
	c.EndTucked()
	if act, _, _, _ := c.Acting(); act != Slash {
		t.Error("EndTucked ended a blow no roll took over")
	}
}

// A data folder without the combo's clips (#243) is refused, with the
// file it needs: the combo is built in.
func TestAFolderWithoutTheComboIsRefused(t *testing.T) {
	clips, err := BuiltInClips()
	if err != nil {
		t.Fatal(err)
	}
	for _, missing := range []string{"combo", "combo-broken"} {
		folder := fstest.MapFS{}
		for n, a := range clips {
			if n != missing {
				folder[n+".json"] = &fstest.MapFile{Data: WriteClip(a)}
			}
		}
		if _, err := LoadClips(folder); err == nil || err.Error() != "no clip file for "+missing+": it is "+missing+".json" {
			t.Errorf("without %s.json: %v", missing, err)
		}
	}
}
