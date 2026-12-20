package combat

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
)

// A drawn arrow (#341): a tap looses a light shot at the tap's power and
// speed, a full draw the whole harm at the whole speed, and a draw held
// longer is no stronger. Letting go always shoots.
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
	if full.Harm != arrow.Harm || full.Shot.Speed != arrow.Shot.Speed || *longer.Shot != *full.Shot || longer.Harm != full.Harm {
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
