package lootdrop

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/loot"
)

func fountain(n int, seed uint32) []Drop {
	items := make([]loot.Item, n)
	for i := range items {
		items[i].Rarity = loot.Rarity(i % int(loot.Rarities))
	}
	return Fountain(items, [3]float64{10, 5, 20}, 100, seed, func(x, z float64) float64 { return 4 + math.Floor(x/8) })
}

func TestAPieceFliesFromWhereItStartsToWhereItLands(t *testing.T) {
	for _, d := range fountain(20, 3) {
		if p := d.Pose(d.At-0.01, false); p.Out {
			t.Error("it shows before its time")
		}
		if p := d.Pose(d.At, false); !p.Out || p.Lies || dist(p.At, d.From) > 1e-9 {
			t.Errorf("at its start it is at %v, not at %v", p.At, d.From)
		}
		top, was := 0.0, d.From
		for now := d.At; now < d.Lies(); now += 1.0 / 120 {
			p := d.Pose(now, false)
			if low := min(d.From[1], d.To[1]); p.At[1] < low-1e-6 {
				t.Fatalf("it goes under the ground: %v", p.At)
			}
			if dist(p.At, was) > 0.35 {
				t.Fatalf("it jumps from %v to %v", was, p.At)
			}
			top, was = max(top, p.At[1]), p.At
		}
		if top < max(d.From[1], d.To[1])+1 {
			t.Errorf("it goes only to %.2f", top)
		}
		p := d.Pose(d.Lies()+2, false)
		if p.At != d.To || !p.Lies || p.Tumble != 0 || math.Abs(p.Since-2) > 1e-9 {
			t.Errorf("in the end it is %+v, not at %v", p, d.To)
		}
		if took := d.Lies() - d.At; took > 2.2 {
			t.Errorf("it takes %.2f s to lie still", took)
		}
	}
}

// A server that sends the same five inputs gives every player the same
// flight, in whatever order the frames ask.
func TestTheFlightFollowsFromItsInputsAlone(t *testing.T) {
	d := fountain(3, 9)[1]
	late := d.Pose(d.At+0.7, false)
	d.Pose(d.At+0.1, false)
	if again := d.Pose(d.At+0.7, false); again != late {
		t.Errorf("%+v, then %+v", late, again)
	}
	other := d
	other.Seed++
	if other.Pose(d.At+0.3, false) == d.Pose(d.At+0.3, false) {
		t.Error("another seed gives the same flight")
	}
	if other.Pose(d.At+9, false).At != d.To {
		t.Error("the seed moves where it lands")
	}
}

func TestWithReducedMotionAPieceDoesNotFly(t *testing.T) {
	d := fountain(1, 1)[0]
	if p := d.Pose(d.At, true); !p.Lies || p.At != d.To || p.Tumble != 0 {
		t.Errorf("%+v", p)
	}
}

func TestPiecesOfAFountainNeverLieOnEachOther(t *testing.T) {
	for seed := range uint32(20) {
		at := Spread(40, seed)
		for i, a := range at {
			if r := math.Hypot(a[0], a[1]); r < innermost-1e-9 {
				t.Errorf("piece %d lands %.2f from the middle", i, r)
			}
			for j := range i {
				if gap := math.Hypot(a[0]-at[j][0], a[1]-at[j][1]); gap < Gap {
					t.Fatalf("seed %d: pieces %d and %d land %.2f apart", seed, j, i, gap)
				}
			}
		}
	}
}

func TestAFountainEndsWithItsBest(t *testing.T) {
	drops := fountain(9, 2)
	for _, d := range drops {
		if d.Item.Rarity != loot.Legendary && d.At >= drops[4].At {
			t.Errorf("a %s piece pops up at %.2f, with the Legendary one at %.2f", d.Item.Rarity.Name(), d.At, drops[4].At)
		}
		if g := 4 + math.Floor(d.To[0]/8); d.To[1] != g {
			t.Errorf("it lands at %.1f, over ground at %.1f", d.To[1], g)
		}
	}
}

func TestAFountainIsOneChimeAndTwoSoftOnes(t *testing.T) {
	for _, still := range []bool{false, true} {
		cs := Chimes(fountain(20, 5), still)
		if len(cs) == 0 || cs[0].Rarity != loot.Legendary || cs[0].Gain != 1 {
			t.Fatalf("still %v: %+v", still, cs)
		}
		if len(cs) > 3 {
			t.Errorf("%d sounds", len(cs))
		}
		for _, c := range cs[1:] {
			if c.Gain > 0.3 || c.Rarity >= loot.Legendary || c.At >= cs[0].At {
				t.Errorf("beside the best: %+v", c)
			}
		}
	}
	if cs := Chimes(fountain(1, 5), false); len(cs) != 1 || cs[0].Rarity != loot.Common || cs[0].Gain != 1 {
		t.Errorf("one Common piece: %+v", cs)
	}
	if cs := Chimes(nil, false); cs != nil {
		t.Errorf("nothing dropped, and %+v is heard", cs)
	}
}

func TestTheCardIsOfThePieceAimedAtElseTheNearest(t *testing.T) {
	at := func(x, z float64) Drop { return Drop{To: [3]float64{x, 0, z}} }
	drops := []Drop{at(4, 0), at(0, 2), at(30, 0), {To: [3]float64{0.5, 0, 0}, At: 1e6}}
	eye := [3]float64{0, 1.6, 0}
	look := func(x, y, z float64) [3]float64 {
		l := math.Sqrt(x*x + y*y + z*z)
		return [3]float64{x / l, y / l, z / l}
	}
	for _, c := range []struct {
		what  string
		ahead [3]float64
		want  int
	}{
		{"at the far one", look(4, -1.2, 0), 0},
		{"at nothing", look(-1, 0, 0), 1},
		{"at one out of reach", look(30, 0.4, 0.001), 1},
	} {
		if got := Looked(drops, 100, false, [3]float64{}, eye, c.ahead); got != c.want {
			t.Errorf("looking %s: piece %d, not %d", c.what, got, c.want)
		}
	}
	if got := Looked(drops[2:], 100, false, [3]float64{}, eye, look(1, 0, 0)); got != -1 {
		t.Errorf("with none near: %d", got)
	}
}

func TestATwoHandedWeaponIsComparedWithBothHandsAndTheShieldToo(t *testing.T) {
	sword := &loot.Item{Slot: loot.MainHand, Numbers: loot.Numbers{Attack: 5}}
	shield := &loot.Item{Slot: loot.OffHand, Numbers: loot.Numbers{Defense: 6}}
	great := loot.Item{Slot: loot.MainHand, TwoHanded: true, Numbers: loot.Numbers{Attack: 9}}
	worn := map[loot.Slot]*loot.Item{loot.MainHand: sword, loot.OffHand: shield}
	if got := loot.ChangeAll(great, TakesOff(great, worn)...); got != (loot.Numbers{Attack: 4, Defense: -6}) {
		t.Errorf("a two-handed weapon: %+v", got)
	}
	if got := TakesOff(*sword, worn); len(got) != 1 || got[0] != sword {
		t.Errorf("a one-handed weapon takes off %v", got)
	}
	worn = map[loot.Slot]*loot.Item{loot.MainHand: &great}
	if got := loot.ChangeAll(*shield, TakesOff(*shield, worn)...); got != (loot.Numbers{Attack: -9, Defense: 6}) {
		t.Errorf("a shield in place of a two-handed weapon: %+v", got)
	}
}
