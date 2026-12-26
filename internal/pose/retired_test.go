package pose

import (
	"bytes"
	"strings"
	"testing"
)

// retiredBlock is a first_person block as a clip file may still hold it
// (#641), spaced as no writer of ours would, with a value no joint allows
// and a name nothing knows: nothing but JSON is asked of it.
const retiredBlock = `{ "keys":[ {"ms":0, "ease":"linear",
	"joints":{"ArmR":  9000, "ChestTwist": 35}, "right": {"dx": 1.50}},
      {"ms": 99999, "joints": {} } ],   "design note": "kept" }`

// retiredClip is a clip file with a block of its own between the keys and
// the end, or with none.
func retiredClip(block string) []byte {
	if block != "" {
		block = ",\n  \"first_person\": " + block
	}
	return []byte(`{
  "$schema_version": 1,
  "action": "swing",
  "layer": "upper",
  "phases": {"windup_ms": 100, "strike_ms": 100, "recover_ms": 200},
  "hit_ms": 150,
  "keys": [
    {"ms": 0, "ease": "in-out", "joints": {"ArmR": 10, "ChestTwist": 5}},
    {"ms": 100, "ease": "hold", "joints": {"ArmR": 80, "ElbowR": 40}},
    {"ms": 150, "ease": "linear", "joints": {"ArmR": 20}},
    {"ms": 200, "ease": "linear", "joints": {"ArmR": 5}},
    {"ms": 400, "joints": {}}
  ]` + block + `
}
`)
}

func readRetired(t *testing.T, file []byte) *Action {
	t.Helper()
	a, err := ReadClip("swing.json", file)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// A clip with the retired block poses exactly as the same clip without it.
func TestTheRetiredBlockIsNotPosed(t *testing.T) {
	with, without := readRetired(t, retiredClip(retiredBlock)), readRetired(t, retiredClip(""))
	if with.Length() != without.Length() || with.Arms != without.Arms || with.HitTime() != without.HitTime() {
		t.Fatalf("the block changes the clip: %v s, arms %v; without it %v s, %v", with.Length(), with.Arms, without.Length(), without.Arms)
	}
	var a, b Animator
	in := Input{Forward: 4, Ground: true, Ready: true}
	a.Start(with)
	b.Start(without)
	for i := range 120 {
		a.Advance(in, 1.0/120)
		b.Advance(in, 1.0/120)
		if p, q := a.Pose(), b.Pose(); p != q {
			t.Fatalf("frame %d: the clip with the block draws %+v, without it %+v", i, p, q)
		}
	}
}

// Reading and writing a clip keeps the retired block byte for byte, also
// through an edit of the clip and an undo of it.
func TestTheRetiredBlockIsKeptOnSave(t *testing.T) {
	a := readRetired(t, retiredClip(retiredBlock))
	kept := func(what string, c *Action) {
		t.Helper()
		file := WriteClip(c)
		if !bytes.Contains(file, []byte("\n  \"first_person\": "+retiredBlock+"\n}\n")) {
			t.Fatalf("%s: the block is not written back as it was:\n%s", what, file)
		}
		if again := readRetired(t, file); string(again.FirstPerson) != retiredBlock {
			t.Fatalf("%s: read again the block is\n%s", what, again.FirstPerson)
		}
	}
	kept("saved", a)
	was := a.State()
	if err := a.DeleteKey(1); err != nil {
		t.Fatal(err)
	}
	kept("edited", a)
	a.FirstPerson = nil
	a.SetState(was)
	kept("undone", a)
	if file := WriteClip(readRetired(t, retiredClip(""))); bytes.Contains(file, []byte("first_person")) {
		t.Errorf("a clip with no block is written with one:\n%s", file)
	}
}

// A block that is not JSON is still a bad file.
func TestABrokenRetiredBlockIsRefused(t *testing.T) {
	for _, bad := range []string{`{"keys": [}`, `{"keys": [`, `{keys: []}`, `{"a": 1, "a": 2}`} {
		if _, err := ReadClip("swing.json", retiredClip(bad)); err == nil || !strings.Contains(err.Error(), "swing.json") {
			t.Errorf("the block %s: got %v, want a mistake naming the file", bad, err)
		}
	}
}
