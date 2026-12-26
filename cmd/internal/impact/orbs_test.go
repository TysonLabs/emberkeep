package impact

import "testing"

// The colours of healing are the sky blue, the cream and the gold of
// docs/ui.md, never an enemy's red or orange, and a drink's motes end with it.
func TestTheLightOfADrink(t *testing.T) {
	if HealSky.B < HealSky.R || HealSky.R != 0x5C || HealCream.B != 0xDC || HealGold.R != 0xF5 {
		t.Errorf("the colours are %v, %v, %v", HealSky, HealCream, HealGold)
	}
	d := DrinkLook{Lasts: 3, Age: 1}
	if n := len(d.motes(false)); n == 0 || n > drinkMotes {
		t.Errorf("%d motes a second after a drink", n)
	}
	if n := len(d.motes(true)); n != 0 {
		t.Errorf("%d motes with reduced motion", n)
	}
	if d.Age = d.Lasts; len(d.motes(false)) != 0 {
		t.Error("motes rise when the drink is over")
	}
}
