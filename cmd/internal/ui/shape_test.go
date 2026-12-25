package ui

import (
	"slices"
	"testing"
)

func TestASignedNumberCanBeDrawn(t *testing.T) {
	for by, want := range map[int]string{12: "+12", -9: "−9"} {
		got := Signed(by)
		if got != want {
			t.Errorf("Signed(%d) is %q, not %q", by, got, want)
		}
		for _, r := range got {
			if !slices.Contains(glyphs(), r) {
				t.Errorf("%q has %q, which the faces do not load", got, r)
			}
		}
	}
}
