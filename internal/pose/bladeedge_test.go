package pose

import (
	"fmt"
	"strings"
	"testing"
)

// BladeEdgeR (#220) is keyed in a clip's own keys and in its first-person
// block, from −180 to 180, writes back the same, takes over the right arm
// on its own, and a value past its range is refused with the reader's
// message.
func TestClipFilesKeyTheBladeEdge(t *testing.T) {
	src := `{
  "$schema_version": 1,
  "action": "edge",
  "layer": "upper",
  "keys": [
    {"ms": 0, "ease": "linear", "joints": {"BladeEdgeR": -180}},
    {"ms": 100, "ease": "in-out", "joints": {"BladeEdgeR": 180}},
    {"ms": 200, "joints": {}}
  ],
  "first_person": {
    "keys": [
      {"ms": 0, "ease": "linear", "joints": {"BladeEdgeR": 45}},
      {"ms": 200, "joints": {}}
    ]
  }
}
`
	a, err := ReadClip("edge.json", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Arms[Right] || a.Arms[Left] {
		t.Errorf("BladeEdgeR alone takes over the arms %v, want the right only", a.Arms)
	}
	b, err := ReadClip("edge.json", WriteClip(a))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(WriteClip(b)), string(WriteClip(a)); got != want {
		t.Errorf("it does not write back the same:\n%s\n%s", got, want)
	}
	j := JointNamed("BladeEdgeR")
	for i, want := range []float64{-180, 180} {
		if v, ok := b.Keys[i].Value(j); !ok || v != want {
			t.Errorf("key %d: BladeEdgeR reads back as %v, %v; want %v", i+1, v, ok, want)
		}
	}
	if v, ok := b.FP[0].Value(j); !ok || v != 45 {
		t.Errorf("the first-person BladeEdgeR reads back as %v, %v", v, ok)
	}
	if lo, hi := Joints[j].Range(false); lo != -180 || hi != 180 {
		t.Errorf("the range is %v to %v, want −180 to 180", lo, hi)
	}
	if s := Joints[j].Sign; !strings.HasPrefix(s, "+ ") || !strings.Contains(s, "edge") {
		t.Errorf("the sign says %q", s)
	}
	for _, bad := range []string{"181", "-180.5"} {
		file := fmt.Sprintf(`{"$schema_version": 1, "action": "edge", "layer": "upper", "keys": [{"ms": 0, "ease": "linear", "joints": {"BladeEdgeR": %s}}, {"ms": 200, "joints": {}}]}`, bad)
		_, err := ReadClip("edge.json", []byte(file))
		if err == nil || !strings.Contains(err.Error(), "BladeEdgeR") {
			t.Errorf("BladeEdgeR %s: got %v, want a mistake naming the joint", bad, err)
		}
	}
}
