package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A drawn arrow (#341): a tap looses a light shot at the tap's power and
// speed, a full draw the whole harm times the full draw's bonus (#366) at
// the whole speed, and a draw held longer is no stronger. Letting go
// always shoots.
func TestADrawnArrowGrowsWithTheDraw(t *testing.T) {
	arrow := &Of(progress.Bow).Basic
	d := arrow.Draw
	tap := Drawn(arrow, 0)
	full := Drawn(arrow, d.Full*1000)
	longer := Drawn(arrow, d.Full*3000)
	half := Drawn(arrow, d.Full*500)
	if tap.Harm != int(math.Round(float64(arrow.Harm)*d.TapPower)) || tap.Shot.Speed != arrow.Shot.Speed*d.TapSpeed {
		t.Errorf("a tap: harm %d speed %v", tap.Harm, tap.Shot.Speed)
	}
	if full.Harm != int(math.Round(float64(arrow.Harm)*d.FullBonus)) || full.Shot.Speed != arrow.Shot.Speed || *longer.Shot != *full.Shot || longer.Harm != full.Harm {
		t.Errorf("a full draw: harm %d speed %v; held longer: harm %d speed %v", full.Harm, full.Shot.Speed, longer.Harm, longer.Shot.Speed)
	}
	if !(half.Shot.Speed > tap.Shot.Speed && half.Shot.Speed < full.Shot.Speed) || half.Harm < tap.Harm || half.Harm > full.Harm {
		t.Errorf("half a draw: harm %d speed %v", half.Harm, half.Shot.Speed)
	}
	if arrow.Shot.Speed != 30 || arrow.Harm != Of(progress.Bow).Basic.Harm {
		t.Error("Drawn changed the weapon's own arrow")
	}
	for _, ms := range []float64{-5, math.NaN(), math.Inf(-1)} {
		if got := Drawn(arrow, ms); got.Harm != tap.Harm || got.Shot.Speed != tap.Shot.Speed {
			t.Errorf("held %v ms: %+v, want a tap", ms, got)
		}
	}
	if got := Drawn(&Of(progress.FireStaff).Basic, 700); got != &Of(progress.FireStaff).Basic {
		t.Error("a bolt is not drawn")
	}
	if !(LooseIn(arrow) > 0 && LooseIn(arrow) < 0.1) {
		t.Errorf("the arrow leaves %v s after the draw is let go", LooseIn(arrow))
	}
}

// The Bow rewards a full draw (#366): tap spam does less harm a second
// than full draws, a half draw is still weak, and only the full draw gets
// the bonus. A shot costs the time held plus the clip after the wind-up.
func TestAFullDrawBeatsTapping(t *testing.T) {
	arrow := &Of(progress.Bow).Basic
	d, act := arrow.Draw, arrow.Act
	after := act.Length() - act.WindUp
	perSecond := func(heldS float64) float64 {
		return float64(Drawn(arrow, heldS*1000).Harm) / (heldS + after)
	}
	tap, full := perSecond(0.02), perSecond(d.Full)
	if !(full > tap*1.5) {
		t.Errorf("full draws do %.1f harm a second, tapping %.1f: want full well ahead", full, tap)
	}
	for _, held := range []float64{0.1, 0.2, 0.35, 0.5} {
		if got := perSecond(held); !(got < full) {
			t.Errorf("a draw of %.2f s does %.1f harm a second, not less than a full draw's %.1f", held, got, full)
		}
	}
	almost := Drawn(arrow, d.Full*990)
	if whole := Drawn(arrow, d.Full*1000); !(whole.Harm > almost.Harm) {
		t.Errorf("a full draw does %d, an almost full one %d: the bonus is for the full draw", whole.Harm, almost.Harm)
	}
	if half := Drawn(arrow, d.Full*500); !(half.Harm*2 < arrow.Harm) {
		t.Errorf("half a draw does %d of %d", half.Harm, arrow.Harm)
	}
	plain := Draw{Full: 0.7, TapPower: 0.5, TapSpeed: 0.7}
	if plain.Power(1) != 1 {
		t.Errorf("a draw without a bonus is %v at full", plain.Power(1))
	}
}

// The quick shot and the power shot (#606): let go before Starts it is a tap,
// however near, and from there it grows evenly to the full, going through
// more enemies on the way.
func TestAPowerShotStartsAfterTheTap(t *testing.T) {
	arrow := &Of(progress.Bow).Basic
	d := arrow.Draw
	if d.Starts != 0.2 || d.Full != 0.8 || d.FullThrough != 2 {
		t.Fatalf("the draw is %+v", d)
	}
	tap := Drawn(arrow, 0)
	if at := Drawn(arrow, 199); at.Harm != tap.Harm || at.Shot.Speed != tap.Shot.Speed || at.Shot.Through != 0 {
		t.Errorf("let go at 199 ms: %+v, want a tap", at.Shot)
	}
	for ms, through := range map[float64]int{250: 0, 499: 0, 500: 1, 799: 1, 800: 2, 5000: 2, math.Inf(1): 2} {
		if got := Drawn(arrow, ms).Shot.Through; got != through {
			t.Errorf("held %v ms it goes through %d, want %d", ms, got, through)
		}
	}
	if got := d.Share(500); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("at 500 ms the share is %v, want 0.5", got)
	}
	if arrow.Shot.Through != 0 {
		t.Error("Drawn changed the weapon's own arrow")
	}
}
