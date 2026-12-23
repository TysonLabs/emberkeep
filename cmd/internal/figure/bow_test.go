package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// bareBow is the starter bow held by its own middle.
func bareBow() *Item {
	it := *StarterItems(false)[0]
	it.at = rig.Shift(0, 0, 0)
	return &it
}

func bowPiecesOf(b *bow) []bowPiece {
	var buf [bowPieces]bowPiece
	return append([]bowPiece(nil), b.pieces(&buf)...)
}

func countPieces(ps []bowPiece, shape int) (n int) {
	for _, p := range ps {
		if p.shape == shape {
			n++
		}
	}
	return n
}

// The bow bends as its string is drawn (#478): the string goes to the
// hand, the tips come in and back, and the string stays as long as it is.
func TestTheBowBendsAsItsStringIsDrawn(t *testing.T) {
	it := bareBow()
	if it.bow == nil {
		t.Fatal("the starter bow does not bend")
	}
	long := func(b *bow) float64 {
		top, low := b.tips()
		return apart(top, b.string()) + apart(low, b.string())
	}
	rest := *it.bow
	was, _ := rest.tips()
	if got := rest.string(); math.Abs(got[0]-was[0]) > 1e-9 || got[1] != 0 {
		t.Errorf("at rest the string is at %v, not straight between the tips at %v", got, was)
	}
	restLong := long(&rest)
	for _, pull := range []float64{0.5, 0.7, 0.9} {
		fist := rig.Shift(-pull, 0, 0)
		b := drawnBow(it, rig.Shift(0, 0, 0), fist, 1, 0, stringThird).bow
		at := b.string()
		if apart(at, [3]float64{-pull + 0.1, 0, 0}) > 1e-9 {
			t.Errorf("drawn %v, the string is at %v", pull, at)
		}
		top, low := b.tips()
		if !(top[1] < was[1] && top[0] < was[0]) || math.Abs(top[1]+low[1]) > 1e-9 {
			t.Errorf("drawn %v, the tips go from %v to %v and %v", pull, was, top, low)
		}
		if got := long(b); math.Abs(got-restLong) > 0.01 {
			t.Errorf("drawn %v, the string is %.3f long, at rest %.3f", pull, got, restLong)
		}
		was = top
	}
	if rest != *it.bow {
		t.Error("drawing the bow changed the item itself")
	}
}

// An arrow lies on the string while a hand holds it, three for Triple
// Shot, and none once it is let go.
func TestTheArrowsOnTheString(t *testing.T) {
	it := bareBow()
	for _, c := range []struct {
		held, fan float64
		want      int
	}{{0, 0, 0}, {1, 0, 1}, {1, 12, 3}, {0, 12, 0}} {
		b := drawnBow(it, rig.Shift(0, 0, 0), rig.Shift(-0.8, 0, 0), c.held, c.fan, stringThird).bow
		if got := countPieces(bowPiecesOf(b), bowArrow); got != c.want {
			t.Errorf("held %v, fan %v: %d arrows, want %d", c.held, c.fan, got, c.want)
		}
	}
}

// Every shot of the Bow draws the string to the hand by its full draw and
// lets it go at the loose, in both views.
func TestEveryShotDrawsTheStringAndLetsItGo(t *testing.T) {
	for _, s := range silhouetteSkills(progress.Bow) {
		if s.Shot == nil && s.Act.Name != "volley" {
			continue
		}
		for _, first := range []bool{false, true} {
			at := func(sec float64) float64 {
				a := playedTo(s.Act, sec)
				p := a.Pose()
				if first {
					p, _ = a.FirstPerson()
				}
				return p.StringDraw
			}
			if v := at(s.Act.WindUp); v < 0.99 {
				t.Errorf("%s, first person %v: at the full draw the string is %.2f in the hand", s.Name, first, v)
			}
			if v := at(s.Act.HitTime() + 0.001); v > 0.01 {
				t.Errorf("%s, first person %v: after the loose the string is still %.2f in the hand", s.Name, first, v)
			}
		}
	}
}
