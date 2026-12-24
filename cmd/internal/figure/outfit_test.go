package figure

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Every outfit loads in every look: each part has something in it, is cut
// to a size the game can show, and the hand closes on the weapon itself.
func TestTheOutfitsLoadInEveryLook(t *testing.T) {
	worn := map[string]int{GreatAxeName: 0, FrostStaffName: 0, WarDrumName: 2, HerbSatchelName: 3}
	rows := outfitsInEveryLook()
	if len(rows) != len(worn) {
		t.Fatalf("%d outfits, want %d", len(rows), len(worn))
	}
	for _, row := range rows {
		for look, o := range row {
			want, known := worn[o.Name]
			if !known || len(o.Worn) != want {
				t.Fatalf("%s, look %d: %d worn things, want %d", o.Name, look, len(o.Worn), want)
			}
			if o.Main.Slot != MainHand || !o.Main.Alone {
				t.Errorf("%s: slot %v, alone %v", o.Name, o.Main.Slot, o.Main.Alone)
			}
			if _, held := o.main.cells[[3]int{}]; !held {
				t.Errorf("%s, look %d: the fist closes on nothing", o.Name, look)
			}
			check := func(name string, s *sculpture, lo, hi [3]float64) {
				if pos, _, _ := s.grid().faces(); len(pos) == 0 {
					t.Errorf("%s, look %d: %s is empty", o.Name, look, name)
				}
				for k := range 3 {
					if size := hi[k] - lo[k]; size <= 0 || size > 4.6 {
						t.Errorf("%s, look %d: %s is %.2f blocks along axis %d", o.Name, look, name, size, k)
					}
				}
			}
			check(o.Main.Name, o.main, o.Main.Lo, o.Main.Hi)
			for _, w := range o.Worn {
				check(w.Name, w.of, w.Lo, w.Hi)
			}
		}
		// A weapon looks grander as it grows.
		if len(row[0].main.cells) == len(row[2].main.cells) && row[0].Name != HerbSatchelName {
			t.Errorf("%s looks the same at level 1 and level 10", row[0].Name)
		}
	}
	if GrownAt(1) != GrownPlain || GrownAt(5) != GrownFine || GrownAt(10) != GrownGrand {
		t.Error("the three looks are not from levels 1, 5 and 10")
	}
	// A level or a season from bad data still gives a look.
	if o := HerbSatchel(9, 9, false); len(o.Worn) != 3 {
		t.Errorf("%d worn things", len(o.Worn))
	}
}

// Each outfit's resting and held stances load, loop, and are written as
// the playground saves them, so they can move to data/animation. The held
// one has its own arms in first person, with the weapon in the picture.
func TestTheOutfitsStances(t *testing.T) {
	models := Shapes()
	for _, row := range outfitsInEveryLook() {
		o := row[0]
		stances := []string{"-idle", "-ready"}
		if o.Name == FrostStaffName {
			stances = append(stances, "-run")
		}
		for _, end := range stances {
			clip, file := outfitClip(t, o.Rest+end)
			if os.Getenv("WRITE_CLIPS") != "" { // as the playground saves it
				file = pose.WriteClip(clip)
				path := filepath.Join("..", "..", "..", "data", "animation", o.Rest+end+".json")
				if err := os.WriteFile(path, file, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if !bytes.Equal(pose.WriteClip(clip), file) {
				t.Errorf("%s%s.json does not write back the same", o.Rest, end)
			}
			if clip.FP == nil && end == "-ready" {
				t.Errorf("%s%s has no arms of its own in first person", o.Rest, end)
			}
			if !clip.Loop || clip.Length() <= 0 {
				t.Errorf("%s%s: loops %v, %v long", o.Rest, end, clip.Loop, clip.Length())
			}
		}
		_, first, off := outfitPose(t, o.Rest+"-ready", models[0].Body, 0)
		f := &FirstPerson{Model: &models[0], Pose: first, Main: o.Main, View: viewmodel.Tuned().Moved(off)}
		// The whole of the weapon above the hand is in the window: its
		// middle is within the 70 degrees up and down.
		fist, tip := f.Fist(MainHand), [3]float64{}
		_, tip, _ = f.BladeLine()
		mid := [3]float64{(fist[0] + tip[0]) / 2, (fist[1] + tip[1]) / 2, (fist[2] + tip[2]) / 2}
		up := math.Tan(35 * math.Pi / 180)
		if mid[0] <= 0 || math.Abs(mid[1]) > mid[0]*up || math.Abs(mid[2]) > mid[0]*up*16/9 {
			t.Errorf("%s: in first person its middle is at %.2f, out of the picture", o.Name, mid)
		}
	}
}

// At rest the Frost Staff stands on its foot, and in every gear both fists
// are on the Great Axe's haft.
func TestTheOutfitsAreHeldWhereTheyShouldBe(t *testing.T) {
	models := Shapes()
	for i := range models {
		third, _, _ := outfitPose(t, "frost-staff-idle", models[i].Body, 0)
		f := &Figure{Model: &models[i], Pose: third, Main: FrostStaff(GrownPlain, false).Main}
		if foot, _, _ := f.BladeLine(); math.Abs(foot[1]) > 0.15 {
			t.Errorf("model %d: the staff's foot is %.2f off the ground", i, foot[1])
		}
		for _, stance := range []string{"great-axe-idle", "great-axe-ready"} {
			third, _, _ := outfitPose(t, stance, models[i].Body, 0)
			f := &Figure{Model: &models[i], Pose: third, Main: GreatAxe(GrownPlain, false).Main}
			lo, tip, _ := f.BladeLine()
			if d := fromLine(f.Fist(OffHand), lo, tip); d > 0.2 {
				t.Errorf("%s, model %d: the left fist is %.2f from the haft", stance, i, d)
			}
		}
	}
}

// fromLine gives how far a point is from the line through a and b.
func fromLine(p, a, b [3]float64) float64 {
	var along, length float64
	for k := range 3 {
		along += (p[k] - a[k]) * (b[k] - a[k])
		length += (b[k] - a[k]) * (b[k] - a[k])
	}
	var d float64
	for k := range 3 {
		e := p[k] - a[k] - (b[k]-a[k])*along/length
		d += e * e
	}
	return math.Sqrt(d)
}
