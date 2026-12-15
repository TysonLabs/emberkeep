package ui

import (
	"bytes"
	"os"
	"strings"
	"testing"
)

func TestTheFacesAreInTheProgram(t *testing.T) {
	for name, data := range map[string][]byte{"text": textFace, "strong": strongFace, "title": titleFace} {
		if len(data) < 20000 || !bytes.HasPrefix(data, []byte{0, 1, 0, 0}) {
			t.Errorf("the %s face is not a TrueType file (%d bytes)", name, len(data))
		}
	}
	// A face ships with the licence that lets it ship.
	for _, f := range []string{"fonts/OFL-BarlowSemiCondensed.txt", "fonts/OFL-Cinzel.txt"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "SIL Open Font License, Version 1.1") {
			t.Errorf("%s is not the licence of a face (%v)", f, err)
		}
	}
	// The letters asked for are each asked for once.
	seen := map[rune]bool{}
	for _, r := range glyphs() {
		if seen[r] {
			t.Errorf("the letter %q is loaded twice", r)
		}
		seen[r] = true
	}
	for _, r := range "Aa09 é•…›’" {
		if !seen[r] {
			t.Errorf("the letter %q is not loaded", r)
		}
	}
}

func TestSmallHelpers(t *testing.T) {
	for n, want := range map[int]string{0: "0", 7: "7", 64: "64", 1240: "1240"} {
		if got := itoa(n); got != want {
			t.Errorf("itoa(%d) = %q", n, got)
		}
	}
	// The one radius, on boxes of every size.
	if got := round(Rect{0, 0, 200, 48}); got != 0.25 {
		t.Errorf("a button's roundness is %v", got)
	}
	if got := round(Rect{0, 0, 8, 8}); got != 1 {
		t.Errorf("a box smaller than the radius has roundness %v", got)
	}
	if got := round(Rect{0, 0, 10, 0}); got != 0 {
		t.Errorf("a box of no height has roundness %v", got)
	}
}
