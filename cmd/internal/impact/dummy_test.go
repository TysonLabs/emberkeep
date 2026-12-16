package impact

import "testing"

func TestAFlashedColourIsNearWhite(t *testing.T) {
	c := Flashed(DummyMark)
	if c.R < 220 || c.G < 200 || c.B < 200 || c.A != DummyMark.A {
		t.Errorf("the flashed mark is %v", c)
	}
}
