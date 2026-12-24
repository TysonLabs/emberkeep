package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Stone Wand's balance (#469): at equal level it is within wandBand of
// the Fire Staff, the first weapon of its family, and neither Twist of a
// pair is more than twistBand better at its job.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestStoneWandBalance -v
//
// prints the numbers.
const wandBand = 0.15

func wandTable() bool { return os.Getenv("EMBERKEEP_TWIST_TABLE") != "" }

// Against the end boss, alone and beside a Sword & Shield.
func TestStoneWandBalanceAtTheBoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		var took [2]float64
		for i, f := range []progress.Type{progress.FireStaff, progress.StoneWand} {
			fs := []progress.Type{f, progress.SwordShield}[:n]
			got := fightBoss(t, crew(n, expected), fs, false, freshLimit)
			if took[i] = got.seconds; !got.won {
				t.Errorf("%d %s: %v", n, f.ID(), got)
			}
		}
		if wandTable() {
			t.Logf("%d keepers: fire %s, stone %s", n, clock(took[0]), clock(took[1]))
		}
		if gapOf(took[0], took[1]) > wandBand {
			t.Errorf("%d keepers: the Fire Staff takes %s and the Stone Wand %s", n, clock(took[0]), clock(took[1]))
		}
	}
}

// With friends, against one, throwers and a crowd: the whole weapon, played
// as the Frost Staff's own test plays. The tower falls by itself there, which
// is what a child who forgets the brick gets.
func TestStoneWandBalanceInTheRing(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 3)
	r := frostRing{newTwistRing(t)}
	fires, fire := r.worth(progress.FireStaff, progress.Twists{}, []int{5, 4, 3, 1}, true, bare)
	stones, stone := r.worth(progress.StoneWand, progress.Twists{}, []int{oneBrickShort, stoneTeeth, littleWall, upYouGo}, true, bare)
	if wandTable() {
		t.Logf("fire  %5.0f %v", fire, fires)
		t.Logf("stone %5.0f %v", stone, stones)
	}
	if gapOf(fire, stone) > wandBand {
		t.Errorf("the Fire Staff is worth %.0f and the Stone Wand %.0f", fire, stone)
	}
}

// The Twists of a pair whose job is harm done and harm kept off, in the same
// fights. The stones' pair is below: it wants a keeper who climbs.
func TestStoneWandBalanceOfTheTwists(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 6)
	w := combat.Of(progress.StoneWand)
	for at := range progress.Perks {
		if w.Twists[at][0].Skill == steppingStones {
			continue
		}
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			r := frostRing{newTwistRing(t)}
			bar := []int{w.Twists[at][0].Skill}
			one, a := r.worth(progress.StoneWand, picked(at, 1), bar, true, bare)
			two, b := r.worth(progress.StoneWand, picked(at, 2), bar, true, bare)
			if wandTable() {
				base, c := r.worth(progress.StoneWand, progress.Twists{}, bar, true, bare)
				t.Logf("%-16s %5.0f %v", w.Pick(bar[0]).ID, c, base)
				t.Logf("%-16s %5.0f %v", w.Twists[at][0].ID, a, one)
				t.Logf("%-16s %5.0f %v", w.Twists[at][1].ID, b, two)
			}
			if a <= 0 || b <= 0 || gapOf(a, b) > twistBand {
				t.Errorf("%s is worth %.0f and %s %.0f", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b)
			}
		})
	}
}

// Both Twists of the Stepping Stones do their harm to a row of enemies who
// stand along the way: one keeper walks through them on a Follow Me, the
// other climbs over them and lets every stone drop.
func TestStoneWandBalanceOfTheStones(t *testing.T) {
	t.Parallel()
	var did [2]int
	for i, pick := range []uint8{1, 2} {
		r := playWand(t, 0, 0, pick)
		row := []*thing{r.foe}
		for j := range 5 {
			if j < len(r.spar.foes)-1 {
				row = append(row, r.other(j, 0, 0))
			}
		}
		for j, o := range row {
			o.pos = r.by(1.5+6*float64(j)/float64(max(1, len(row)-1)), 0)
		}
		from := r.ann.pos
		r.use(steppingStones, [3]float64{})
		for s := 0; s < 6*30; s++ {
			along := 8 * math.Min(1, float64(s)/45) // there, and it is done
			at := [3]float64{from[0] + along, from[1] + wandStoneRise, from[2]}
			if pick == 2 {
				at[1] = from[1] + 0.5*math.Min(6, 1+math.Floor(along/(8.0/6)))
			}
			r.Handle(r.ann.number, proto.Moved{Pos: at})
			pass(r.Server, 1.0/30)
		}
		pass(r.Server, 2)
		for _, o := range row {
			did[i] += hurtBy(o)
		}
	}
	if wandTable() {
		t.Logf("follow_me %d, mind_your_head %d", did[0], did[1])
	}
	if did[0] == 0 || did[1] == 0 || gapOf(float64(did[0]), float64(did[1])) > twistBand {
		t.Errorf("a Follow Me did %d and a Mind Your Head %d", did[0], did[1])
	}
}
