package combat

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

func shipped() *fluidity.Fluidity { return fluidity.MustBuiltIn() }

func slashAt(ms float64) Going  { return Going{Act: pose.Slash, Basic: true, Since: ms / 1000} }
func backAt(ms float64) Going   { return Going{Act: pose.SlashBack, Basic: true, Since: ms / 1000} }
func slamAt(ms float64) Going   { return Going{Act: pose.Slam, Since: ms / 1000} }
func clickAt(g Going) (c Chain) { c.Click(g, false, false, shipped()); return c }

// The combo's window and buffer (#235): a click from 260 ms (the 140 ms
// buffer before the 400 ms window) to the blow's end at 660 ms chains the
// next blow; an earlier one is dropped. The same for slash-back.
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
			{659.9, true, true},
		} {
			ch := clickAt(g(c.ms))
			if kept, chained := ch.Kept(); kept != c.kept || chained != c.chained {
				t.Errorf("%s at %v ms: kept %v chained %v, want %v %v", g(0).Act.Name, c.ms, kept, chained, c.kept, c.chained)
			}
		}
		// At 660 ms the blow has ended: a click starts a blow at once.
		var ch Chain
		if !ch.Click(Going{}, false, false, shipped()) {
			t.Error("with no blow going, a click does not start one")
		}
	}
	// Exactly at the edge as a frame's time in seconds gives it.
	var ch Chain
	ch.Click(Going{Act: pose.Slash, Basic: true, Since: 0.26}, false, false, shipped())
	if kept, _ := ch.Kept(); !kept {
		t.Error("a click at 0.26 s is not kept")
	}
}

func TestOnlyOneClickIsKept(t *testing.T) {
	var ch Chain
	f := shipped()
	ch.Click(slashAt(300), false, false, f)
	// A second click, and a slam pressed later, change nothing.
	ch.Click(slashAt(500), false, false, f)
	ch.Click(slashAt(600), true, false, f)
	if kept, chained := ch.Kept(); !kept || !chained {
		t.Errorf("kept %v chained %v, want the first click's: kept and chained", kept, chained)
	}
	if start, chained := ch.Release(); !start || !chained {
		t.Errorf("release gives %v %v", start, chained)
	}
	if kept, _ := ch.Kept(); kept {
		t.Error("after release a press is still kept")
	}
	if start, _ := ch.Release(); start {
		t.Error("a second release starts a blow")
	}
}

func TestClearDropsTheKeptPress(t *testing.T) {
	ch := clickAt(slashAt(450))
	ch.Clear()
	if start, _ := ch.Release(); start {
		t.Error("a cleared press starts a blow")
	}
}

func TestAPressDuringARollIsDropped(t *testing.T) {
	var ch Chain
	if ch.Click(Going{}, false, true, shipped()) {
		t.Error("a press during a roll starts a blow")
	}
	ch.Click(slashAt(500), false, true, shipped())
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
		aimed bool
		kept  bool
	}{
		{slamAt(659), false, false},
		{slamAt(660), false, true},
		{slamAt(799), false, true},
		{slashAt(519), true, false}, // a slam pressed in a slash
		{slashAt(520), true, true},
	} {
		var ch Chain
		ch.Click(c.g, c.aimed, false, f)
		if kept, chained := ch.Kept(); kept != c.kept || chained {
			t.Errorf("%s at %v ms, aimed %v: kept %v chained %v, want kept %v, never chained", c.g.Act.Name, c.g.Since*1000, c.aimed, kept, chained, c.kept)
		}
	}
	// With the combo off, a slash's press follows the buffer only.
	off := *f
	off.Combo.Enabled = false
	for ms, want := range map[float64]bool{300: false, 519: false, 520: true} {
		var ch Chain
		ch.Click(slashAt(ms), false, false, &off)
		if kept, chained := ch.Kept(); kept != want || chained {
			t.Errorf("combo off, slash at %v ms: kept %v chained %v, want %v", ms, kept, chained, want)
		}
	}
}

func TestNextStep(t *testing.T) {
	for _, c := range []struct {
		step    int
		chained bool
		want    int
	}{
		{StepSlash, true, StepSlashBack},
		{StepSlashBack, true, StepSlash},
		{StepSlash, false, StepSlash},
		{StepSlashBack, false, StepSlash},
	} {
		if got := NextStep(c.step, c.chained); got != c.want {
			t.Errorf("NextStep(%d, %v) = %d, want %d", c.step, c.chained, got, c.want)
		}
	}
}

// The late-recovery cancel window (#235): from 420 ms of the slash and
// slash-back and 460 ms of the slam, to the blow's end, and never before
// the hit.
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
		{backAt(419), false},
		{backAt(420), true},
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
	off.Cancel.SlashOpenMS, off.Cancel.SlamOpenMS = 660, 800
	for _, g := range []Going{slashAt(659), slamAt(799)} {
		if CancelOpen(g, &off) {
			t.Errorf("%s at %v ms: open with the window at the end", g.Act.Name, g.Since*1000)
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

// The basic attack's second blow is slash-back: the basic attack's harm,
// reach and shape, with its own clip.
func TestTheComboStepPicksSlashBack(t *testing.T) {
	w := SwordAndShield
	back := w.Blow(0, StepSlashBack)
	if back == nil || back.Act != pose.SlashBack {
		t.Fatalf("the basic attack at step 1 is %+v", back)
	}
	if back.Harm != w.Basic.Harm || w.Reach(back) != w.Reach(&w.Basic) || back.Act.Arc != w.Basic.Act.Arc || back.Act.Wide != w.Basic.Act.Wide {
		t.Errorf("slash-back's harm %d reach %v arc %v differ from the slash's %d %v %v",
			back.Harm, w.Reach(back), back.Act.Arc, w.Basic.Harm, w.Reach(&w.Basic), w.Basic.Act.Arc)
	}
	if w.Blow(0, StepSlash) != &w.Basic || w.Blow(1, StepSlash) != &w.Skills[0] {
		t.Error("step 0 is not Pick")
	}
	for _, c := range [][2]int{{1, StepSlashBack}, {0, 2}, {0, -1}, {9, 0}} {
		if s := w.Blow(c[0], c[1]); s != nil {
			t.Errorf("Blow(%d, %d) = %+v, want nil", c[0], c[1], s)
		}
	}
	var none *Weapon
	if none.Blow(0, StepSlashBack) != nil || none.Blow(0, StepSlash) != nil {
		t.Error("no weapon gives a blow")
	}
}
