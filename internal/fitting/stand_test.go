package fitting

import "testing"

// The number that stands for the armour stand is the armour stand's.
func TestTheArmourStandIsInTheCatalogue(t *testing.T) {
	c, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	k := c.Spec(ArmourStand)
	if k == nil || k.Piece != "home_armour_stand" {
		t.Errorf("fitting %d is %+v", ArmourStand, k)
	}
}
