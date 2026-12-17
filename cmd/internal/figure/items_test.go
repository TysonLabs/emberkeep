package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"

	"github.com/TysonLabs/emberkeep/internal/combat"
)

// Every built-in character comes with a weapon of its own name, and the
// middle one with a shield. No window is needed to know of them.
func TestTheBuiltInItems(t *testing.T) {
	var models []Model
	for i := range gearSets {
		s := &gearSets[i]
		models = append(models, newModel(s.name, s.note, s.sculpt(), false))
	}
	items := Items(models)
	var names []string
	for _, it := range items {
		names = append(names, it.Name)
	}
	want := []string{"Plain sword", "Arming sword", "Keep shield", "Ember greatsword"}
	if len(names) != len(want) {
		t.Fatalf("items %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("items %v, want %v", names, want)
		}
	}
	if items[2].Slot != OffHand || items[0].Slot != MainHand || OffHand.String() != "off hand" || MainHand.String() != "main hand" {
		t.Error("the shield is not for the off hand, or a sword not for the main hand")
	}
	if models[0].Shield != nil || models[1].Shield == nil {
		t.Error("the wrong characters have a shield")
	}
	// A sword is tall and thin, and its grip is near its lower end.
	for _, it := range []*Item{items[0], items[3]} {
		tall, wide := it.Hi[1]-it.Lo[1], it.Hi[0]-it.Lo[0]
		if !(tall > 2*wide) || !(it.Lo[1] < 0 && -it.Lo[1] < tall/4) {
			t.Errorf("%s runs from %v to %v", it.Name, it.Lo, it.Hi)
		}
	}
	if !(items[3].Hi[1] > items[0].Hi[1]) {
		t.Error("the greatsword is not longer than the plain sword")
	}
}

// A weapon in the hand points ahead and up; a shield sits out to the left.
func TestHowAnItemSitsInTheHand(t *testing.T) {
	tip := held(MainHand, 0.5).Apply([3]float64{0, 1, 0}) // a point up the blade
	if !(tip[0] > 0.5 && tip[1] > 0.2 && math.Abs(tip[2]) < 1e-9) {
		t.Errorf("a point up the blade is at %v from the hand", tip)
	}
	level := held(MainHand, 0).Apply([3]float64{0, 1, 0})
	if math.Abs(level[0]-1) > 1e-9 || math.Abs(level[1]) > 1e-9 {
		t.Errorf("with no raise the blade points to %v", level)
	}
	if at := held(OffHand, 1).Origin(); !(at[2] < 0 && at[1] > 0) {
		t.Errorf("the shield sits at %v from the hand", at)
	}
	if MainHand.bone() != pose.BoneGripR || OffHand.bone() != pose.BoneGripL || MainHand.hand() != pose.BoneHandR || OffHand.hand() != pose.BoneHandL {
		t.Error("a slot is on the wrong hand")
	}
}

// An item on its own stands with its lowest point on the ground.
func TestADisplayedItemStandsOnTheGround(t *testing.T) {
	m := newModel("test", "", gearSets[2].sculpt(), false)
	d := Display{Item: m.Weapon, X: 3, Y: 5, Z: -2}
	f := d.frame()
	if low := f.Apply([3]float64{0, m.Weapon.Lo[1], 0}); math.Abs(low[1]-5) > 1e-9 || math.Abs(low[0]-3) > 1e-9 || math.Abs(low[2]+2) > 1e-9 {
		t.Errorf("the lowest point of the item is at %v", low)
	}
	if top := f.Apply([3]float64{0, m.Weapon.Hi[1], 0}); math.Abs(top[1]-(5+m.Weapon.Hi[1]-m.Weapon.Lo[1])) > 1e-9 {
		t.Errorf("the top of the item is at %v", top)
	}
}

func TestTheSwordIsAsLongAsTheRulesSay(t *testing.T) {
	// The server judges a hit with combat's length; the game draws the
	// sword. They are the same sword.
	var models []Model
	for _, s := range gearSets {
		models = append(models, newModel(s.name, s.note, s.sculpt(), false))
	}
	for _, it := range Items(models) {
		if it.Name == "Arming sword" {
			if it.Hi[1] != combat.SwordAndShield.Length {
				t.Errorf("the arming sword is %v long, and the rules say %v", it.Hi[1], combat.SwordAndShield.Length)
			}
			return
		}
	}
	t.Error("there is no arming sword")
}
