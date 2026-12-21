package main

import "testing"

// Ground cover keeps its vertex alpha at 255 unless the prop shader reads
// it as lamp light (#400): the default material would make props with no
// lamp near see-through.
func TestPropsStayOpaqueWithoutThePropShader(t *testing.T) {
	old := propLamps
	defer func() { propLamps = old }()
	propLamps = false
	for _, lamp := range []float32{0, 0.5, 1} {
		if got := propAlpha(lamp); got != 255 {
			t.Errorf("without the prop shader a lamp of %v gives alpha %d, want 255", lamp, got)
		}
	}
	propLamps = true
	if propAlpha(0) != 0 || propAlpha(1) != 255 || propAlpha(2) != 255 || propAlpha(-1) != 0 {
		t.Error("with the prop shader the alpha is not the lamp light, 0 to 255")
	}
}
