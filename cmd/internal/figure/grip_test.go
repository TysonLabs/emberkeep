package figure

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The grip sockets (#202): every item is measured from its grip and
// carried on the grip bone of its hand, so any weapon sits with its grip
// in the fist (what -hold swaps), and one clip keys them all. The grip's
// own joints turn what is held about the grip, and not the fist.
func TestEveryItemSitsOnItsGripAndTurnsWithIt(t *testing.T) {
	r := voxBody.Rig()
	place := func(p pose.Pose) []rig.Mat { return r.Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil) }
	still := pose.Pose{Body: voxBody, Hips: voxBody.HipHeight(), Arm: [2]float64{0.8, 0.6}, Elbow: [2]float64{0.4, 1.2}}
	twisted := still
	twisted.GripTwist = [2]float64{0.7, -0.5}
	twisted.GripL = 0.4
	at, tw := place(still), place(twisted)
	var items []*Item
	for i := range gearSets {
		w, s := gearSets[i].sculpt().items(false)
		items = append(items, w)
		if s != nil {
			items = append(items, s)
		}
	}
	if len(items) < 4 {
		t.Fatalf("%d items", len(items))
	}
	for _, it := range items {
		bone, hand := it.Slot.bone(), it.Slot.hand()
		grip := at[bone].Then(it.at)
		// A weapon's grip, the item's origin, is the grip bone's, in the
		// fist, whatever the weapon: a swap keeps the grip where it was. A
		// shield is strapped to the arm at shieldAt from the grip.
		want := at[bone].Origin()
		if it.Slot == OffHand {
			want = at[bone].Then(shieldAt).Origin()
		}
		if d := dist(grip.Origin(), want); d > 1e-12 {
			t.Errorf("%s: its grip is %v blocks from where it is held", it.Name, d)
		}
		tip := [3]float64{0, it.Hi[1], 0}
		if d := dist(tw[bone].Then(it.at).Apply(tip), grip.Apply(tip)); d < 1e-3 {
			t.Errorf("%s: the grip's joints do not turn it", it.Name)
		}
		if d := dist(tw[hand].Apply([3]float64{0, -0.1, 0}), at[hand].Apply([3]float64{0, -0.1, 0})); d > 1e-12 {
			t.Errorf("%s: the grip's joints turn the fist", it.Name)
		}
	}
}
