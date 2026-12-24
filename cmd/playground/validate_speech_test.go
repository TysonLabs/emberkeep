package main

import (
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"
)

func TestValidateChecksTheSpokenLines(t *testing.T) {
	sum := sha256.Sum256([]byte("one"))
	files := map[string][]byte{
		"speech/manifest.json": []byte(`{"a-1": {"mp3_sha256": "` + hex.EncodeToString(sum[:]) + `", "text": "One."}}`),
		"speech/pip/a-1.mp3":   []byte("one"),
	}
	if v := validate(dataFolder(t, files)); len(v.problems) > 0 || v.checked != 1 || slices.Contains(v.unchecked, speechList) {
		t.Errorf("a good list: %q, %d checked, not checked %q", v.problems, v.checked, v.unchecked)
	}
	want := func(what string) {
		t.Helper()
		if v := validate(dataFolder(t, files)); len(v.problems) != 1 || !strings.Contains(v.problems[0], what) {
			t.Errorf("got %q, want %q", v.problems, what)
		}
	}
	files["speech/pip/a-1.mp3"] = []byte("two")
	want("a-1 is not the recording that was checked")
	delete(files, "speech/pip/a-1.mp3")
	want("a-1 has no recording")
	files["speech/pip/a-1.mp3"], files["speech/pip/b-1.mp3"] = []byte("one"), []byte("b")
	want("b-1 is recorded and not in the list")
}
