package creature

import (
	"strings"
	"testing"
)

// A clip hides a bone, and what hangs on it, between its two times, and is
// written as it was read.
func TestAClipHidesBones(t *testing.T) {
	k := Named("acorn_slinger")
	own := string(k.WriteClip(k.Clips["cheeky"]))
	with := func(h string) string { return strings.Replace(own, "  \"keys\"", h+"  \"keys\"", 1) }
	c, err := k.ReadClip("cheeky.json", []byte(with("  \"hides\": {\n    \"bones\": [\"sling\"],\n    \"from_ms\": 100,\n    \"to_ms\": 400\n  },\n")))
	if err != nil {
		t.Fatal(err)
	}
	a := Animator{Kind: k}
	for _, x := range []struct {
		at   float64
		hide bool
	}{{0.05, false}, {0.1, true}, {0.39, true}, {0.4, false}} {
		a.PlayClip(c, x.at)
		h := a.Hidden()
		if (h != nil) != x.hide {
			t.Errorf("at %v it hides %v", x.at, h)
		}
		for i, b := range k.Rig.Bones {
			if x.hide && h[i] != (b.Name == "sling" || b.Name == "bands" || b.Name == "sling_tip") {
				t.Errorf("%s is hidden: %v", b.Name, h[i])
			}
		}
	}
	a.PlayClip(c, 0.2)
	a.PlayClip(nil, 0) // broken off in the middle
	if a.Hidden() != nil {
		t.Error("it hides bones after its clip was broken off")
	}
	again, err := k.ReadClip("cheeky.json", k.WriteClip(c))
	if err != nil || again.Hides == nil || again.Hides.From != c.Hides.From || again.Hides.To != c.Hides.To {
		t.Errorf("written and read again: %+v, %v", again, err)
	}
	for _, bad := range []string{`{"bones": ["hat"], "from_ms": 0, "to_ms": 9}`, `{"bones": ["sling"], "from_ms": 9, "to_ms": 9}`, `{"from_ms": 0, "to_ms": 9}`, `{"bones": ["sling"], "from_ms": 0, "to_ms": 99999}`} {
		if _, err := k.ReadClip("cheeky.json", []byte(with("  \"hides\": "+bad+",\n"))); err == nil {
			t.Errorf("%s is taken", bad)
		}
	}
}
