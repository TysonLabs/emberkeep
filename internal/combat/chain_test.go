package combat

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func shipped() *fluidity.Fluidity { return fluidity.MustBuiltIn() }

func slashAt(ms float64) Going { return Going{Act: pose.Slash, Basic: true, Since: ms / 1000} }

// backAt is slash up, ms from its step's start (500 ms into the combo),
// played on the clip of the combo broken after hit 2.
func backAt(ms float64) Going {
	return Going{Act: pose.ComboBroken, Basic: true, Step: StepSlashBack, Since: (500 + ms) / 1000}
}

// finisherAt is the finisher, ms from the combo's start.
func finisherAt(ms float64) Going {
	return Going{Act: pose.Combo, Basic: true, Step: StepFinisher, Since: ms / 1000}
}
func slamAt(ms float64) Going   { return Going{Act: pose.Slam, Since: ms / 1000} }
func clickAt(g Going) (c Chain) { c.Click(g, 0, false, shipped()); return c }

// The combo's window and buffer (#235, #243): a click from 260 ms (the
// 140 ms buffer before the 400 ms window) to 660 ms of slash down
// continues the combo; an earlier one is dropped. The same for slash up,
// from its step's start: 760 to 1160 ms of the combo.
func TestTheComboWindowsEdges(t *testing.T) {
	for _, g := range []func(float64) Going{slashAt, backAt} {
		for _, c := range []struct {
			ms            float64
			kept, chained bool
		}{
			{0, false, false},
			{259, false, false},
			{259.99, false, false},
			{260, true, true},
			{399, true, true},
			{400, true, true},
			{410, true, true}, // the split
			{411, true, true}, // after it: a late click, still the combo
			{659.9, true, true},
			{660, true, true},
		} {
			ch := clickAt(g(c.ms))
			if kept, chained := ch.Kept(); kept != c.kept || chained != c.chained {
				t.Errorf("%s step %d at %v ms: kept %v chained %v, want %v %v", g(0).Act.Name, g(0).Step, c.ms, kept, chained, c.kept, c.chained)
			}
		}
		// At 660 ms the blow has ended: a click starts a blow at once.
		var ch Chain
		if !ch.Click(Going{}, 0, false, shipped()) {
			t.Error("with no blow going, a click does not start one")
		}
	}
	// Exactly at the edge as a frame's time in seconds gives it.
	var ch Chain
	ch.Click(Going{Act: pose.Slash, Basic: true, Since: 0.26}, 0, false, shipped())
	if kept, _ := ch.Kept(); !kept {
		t.Error("a click at 0.26 s is not kept")
	}
}

func TestOnlyOneClickIsKept(t *testing.T) {
	var ch Chain
	f := shipped()
	ch.Click(slashAt(300), 0, false, f)
	// A second click, and a slam pressed later, change nothing.
	ch.Click(slashAt(500), 0, false, f)
	ch.Click(slashAt(600), 1, false, f)
	if kept, chained := ch.Kept(); !kept || !chained {
		t.Errorf("kept %v chained %v, want the first click's: kept and chained", kept, chained)
	}
	if start, chained, skill := ch.Release(); !start || !chained || skill != 0 {
		t.Errorf("release gives %v %v", start, chained)
	}
	if kept, _ := ch.Kept(); kept {
		t.Error("after release a press is still kept")
	}
	if start, _, _ := ch.Release(); start {
		t.Error("a second release starts a blow")
	}
}

func TestClearDropsTheKeptPress(t *testing.T) {
	ch := clickAt(slashAt(450))
	ch.Clear()
	if start, _, _ := ch.Release(); start {
		t.Error("a cleared press starts a blow")
	}
}

func TestAPressDuringARollIsDropped(t *testing.T) {
	var ch Chain
	if ch.Click(Going{}, 0, true, shipped()) {
		t.Error("a press during a roll starts a blow")
	}
	ch.Click(slashAt(500), 0, true, shipped())
	if kept, _ := ch.Kept(); kept {
		t.Error("a press during a roll is kept")
	}
}

// The next-blow buffer: a press in the last 140 ms before a blow ends is
// kept and starts the next blow, unchained. The slam does not chain, and
// a slam pressed during a slash follows this rule only.
func TestTheNextBlowBuffer(t *testing.T) {
	f := shipped()
	for _, c := range []struct {
		g     Going
		skill int
		kept  bool
	}{
		{slamAt(659), 0, false},
		{slamAt(660), 0, true},
		{slamAt(799), 0, true},
		{slashAt(519), 1, false}, // a slam pressed in a slash
		{slashAt(520), 1, true},
	} {
		var ch Chain
		ch.Click(c.g, c.skill, false, f)
		if kept, chained := ch.Kept(); kept != c.kept || chained {
			t.Errorf("%s at %v ms, skill %v: kept %v chained %v, want kept %v, never chained", c.g.Act.Name, c.g.Since*1000, c.skill, kept, chained, c.kept)
		}
	}
	// With the combo off, a slash's press follows the buffer only.
	off := *f
	off.Combo.Enabled = false
	for ms, want := range map[float64]bool{300: false, 519: false, 520: true} {
		var ch Chain
		ch.Click(slashAt(ms), 0, false, &off)
		if kept, chained := ch.Kept(); kept != want || chained {
			t.Errorf("combo off, slash at %v ms: kept %v chained %v, want %v", ms, kept, chained, want)
		}
	}
}

// The finisher does not continue: a click in it is the next-blow
// buffer's, and starts slash down when it ends (#243).
func TestTheFinisherDoesNotChain(t *testing.T) {
	for _, c := range []struct {
		ms   float64
		kept bool
	}{{1260, false}, {1500, false}, {1739, false}, {1740, true}, {1879, true}} {
		ch := clickAt(finisherAt(c.ms))
		if kept, chained := ch.Kept(); kept != c.kept || chained {
			t.Errorf("finisher at %v ms: kept %v chained %v, want kept %v, never chained", c.ms, kept, chained, c.kept)
		}
	}
}

// The combo's clip in each step (#243): the combo's while a press
// continues it and in the finisher, otherwise what a break plays.
func TestTrackClip(t *testing.T) {
	for _, c := range []struct {
		step    int
		chained bool
		want    *pose.Action
	}{
		{StepSlash, false, pose.Slash},
		{StepSlash, true, pose.Combo},
		{StepSlashBack, false, pose.ComboBroken},
		{StepSlashBack, true, pose.Combo},
		{StepFinisher, false, pose.Combo},
		{StepFinisher, true, pose.Combo},
	} {
		if got := TrackClip(c.step, c.chained); got != c.want {
			t.Errorf("step %d chained %v: %s, want %s", c.step, c.chained, got.Name, c.want.Name)
		}
	}
	for _, a := range []*pose.Action{pose.Slash, pose.Combo, pose.ComboBroken} {
		if !OnTrack(a) {
			t.Errorf("%s is not on the track", a.Name)
		}
	}
	if OnTrack(pose.Slam) || OnTrack(nil) {
		t.Error("the slam, or nothing, is on the track")
	}
}

func TestNextStep(t *testing.T) {
	for _, c := range []struct {
		step    int
		chained bool
		want    int
	}{
		{StepSlash, true, StepSlashBack},
		{StepSlashBack, true, StepFinisher},
		{StepFinisher, true, StepSlash},
		{StepSlash, false, StepSlash},
		{StepSlashBack, false, StepSlash},
		{StepFinisher, false, StepSlash},
	} {
		if got := NextStep(c.step, c.chained); got != c.want {
			t.Errorf("NextStep(%d, %v) = %d, want %d", c.step, c.chained, got, c.want)
		}
	}
}

// The late-recovery cancel window (#235, #243): from 420 ms of slash down
// and slash up (from their step's start), 1508 ms of the finisher and 460
// ms of the slam, to the blow's end, and never before the hit.
func TestTheCancelWindowsEdges(t *testing.T) {
	f := shipped()
	for _, c := range []struct {
		g    Going
		open bool
	}{
		{slashAt(332), false},
		{slashAt(419), false},
		{slashAt(420), true},
		{slashAt(659), true},
		{slashAt(660), false},
		{backAt(332), false},
		{backAt(419), false},
		{backAt(420), true},
		{backAt(659), true},
		{backAt(660), false}, // the combo broken after hit 2 ends at 1160
		{finisherAt(1410), false},
		{finisherAt(1507), false},
		{finisherAt(1508), true},
		{finisherAt(1879), true},
		{finisherAt(1880), false},
		{slamAt(459), false},
		{slamAt(460), true},
		{slamAt(799), true},
		{slamAt(800), false},
		{Going{Act: pose.Chop, Since: 0.6}, false}, // no other blow has a window
		{Going{}, false},
	} {
		name := "none"
		if c.g.Act != nil {
			name = c.g.Act.Name
		}
		if got := CancelOpen(c.g, f); got != c.open {
			t.Errorf("%s at %v ms: open %v, want %v", name, c.g.Since*1000, got, c.open)
		}
	}
	// Opening at the blow's end turns the cancel off.
	off := *f
	off.Cancel.SlashOpenMS, off.Cancel.SlamOpenMS, off.Cancel.FinisherOpenMS = 660, 800, 1880
	for _, g := range []Going{slashAt(659), backAt(659), finisherAt(1879), slamAt(799)} {
		if CancelOpen(g, &off) {
			t.Errorf("%s at %v ms: open with the window at the end", g.Act.Name, g.Since*1000)
		}
	}
}

// Shield Charge played the slam before it got its own clip. Its hit still
// opens the slam's late-recovery cancel window, so movement can free the
// body after the dash has landed.
func TestShieldChargeKeepsTheSlamCancelWindow(t *testing.T) {
	f := shipped()
	open := f.Cancel.SlamOpenMS / 1000
	for _, c := range []struct {
		at   float64
		want bool
	}{
		{open - 0.001, false},
		{open, true},
		{pose.ShieldCharge.Length() - 0.001, true},
		{pose.ShieldCharge.Length(), false},
	} {
		g := Going{Act: pose.ShieldCharge, Since: c.at}
		if got := CancelOpen(g, f); got != c.want {
			t.Errorf("Shield Charge at %.0f ms: open %v, want %v", c.at*1000, got, c.want)
		}
	}
}

func TestMoveCancels(t *testing.T) {
	for _, c := range []struct {
		was, now [2]float64
		want     bool
	}{
		{[2]float64{}, [2]float64{1, 0}, true},      // starts moving
		{[2]float64{1, 0}, [2]float64{0, 1}, true},  // changes direction
		{[2]float64{1, 1}, [2]float64{1, 0}, true},  // one key of two let go
		{[2]float64{1, 0}, [2]float64{1, 0}, false}, // a direction already held
		{[2]float64{}, [2]float64{}, false},         // standing still
		{[2]float64{1, 0}, [2]float64{}, false},     // stopping
	} {
		if got := MoveCancels(c.was, c.now); got != c.want {
			t.Errorf("%v to %v: %v, want %v", c.was, c.now, got, c.want)
		}
	}
}

// The basic attack's second blow is slash up: the basic attack's harm,
// reach and shape. Its third is the shield finisher, with the finisher
// block's harm and ground (#243): a rectangle as the slam's, the shield's
// own, which the sword does not lengthen.
func TestTheComboStepsPickTheirBlows(t *testing.T) {
	w := SwordAndShield
	f := shipped()
	back := w.Blow(0, StepSlashBack, f)
	if back == nil || back != &w.Back {
		t.Fatalf("the basic attack at step 1 is %+v", back)
	}
	if back.Harm != w.Basic.Harm || w.Reach(back) != w.Reach(&w.Basic) || back.Act.Arc != w.Basic.Act.Arc || back.Act.Wide != w.Basic.Act.Wide {
		t.Errorf("slash up's harm %d reach %v arc %v differ from the slash's %d %v %v",
			back.Harm, w.Reach(back), back.Act.Arc, w.Basic.Harm, w.Reach(&w.Basic), w.Basic.Act.Arc)
	}
	fin := w.Blow(0, StepFinisher, f)
	if fin == nil || fin.Harm != 10 || w.Reach(fin) != 3 || fin.Act.Wide != 3 || fin.Act.Arc != 0 || fin.Wait != 0 {
		t.Fatalf("the finisher is %+v, %+v", fin, fin.Act)
	}
	// From data: another file's values are the finisher's.
	tuned := *f
	tuned.Finisher.Damage, tuned.Finisher.LengthBlocks, tuned.Finisher.WidthBlocks = 14, 4, 2
	if fin := w.Blow(0, StepFinisher, &tuned); fin.Harm != 14 || w.Reach(fin) != 4 || fin.Act.Wide != 2 {
		t.Errorf("the tuned finisher is %+v, %+v", fin, fin.Act)
	}
	if !fin.Act.Hits(3, 2.9, 1.4) || fin.Act.Hits(3, 3.1, 0) || fin.Act.Hits(3, 1, 1.6) || fin.Act.Hits(3, -0.1, 0) {
		t.Error("the finisher's ground is not 3 blocks long and 3 wide in front")
	}
	if w.Blow(0, StepSlash, f) != &w.Basic || w.Blow(1, StepSlash, f) != &w.Skills[0] {
		t.Error("step 0 is not Pick")
	}
	for _, c := range [][2]int{{1, StepSlashBack}, {1, StepFinisher}, {0, 3}, {0, -1}, {9, 0}} {
		if s := w.Blow(c[0], c[1], f); s != nil {
			t.Errorf("Blow(%d, %d) = %+v, want nil", c[0], c[1], s)
		}
	}
	var none *Weapon
	if none.Blow(0, StepSlashBack, f) != nil || none.Blow(0, StepSlash, f) != nil || none.Blow(0, StepFinisher, f) != nil {
		t.Error("no weapon gives a blow")
	}
}
