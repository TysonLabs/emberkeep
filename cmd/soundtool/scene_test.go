package main

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

const smallScene = `{"title": "Small", "about": "A test.", "seconds": 2, "seed": 1,
 "path": [{"at": 0, "pos": [0, 3, 0], "yaw": 0}],
 "changes": [{"at": 0, "zones": ["workshop"], "hour": 12, "mood": "calm"}],
 "loops": [{"event": "places.fire", "pos": [0, 3, 4], "from": 1}],
 "cues": [{"at": 0.25, "event": "hits.stone", "pos": [0, 3, -4]}],
 "repeats": [{"event": "movement.step_stone", "from": 0.6, "to": 0.9, "every": 0.2, "off": [0, -3, 0]}]}`

// A scene is as long as it says, and what happens in it is heard when it
// says and on the side it says, the same each time.
func TestASceneIsPlayed(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "small.json")
	if err := os.WriteFile(file, []byte(smallScene), 0o644); err != nil {
		t.Fatal(err)
	}
	if said, err := tool(t, "scene", "-out", dir, file); err != nil {
		t.Fatal(err, said)
	}
	s, err := readWAV(filepath.Join(dir, "small.wav"))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(s.Seconds()-2) > 0.02 {
		t.Errorf("it lasts %v s", s.Seconds())
	}
	loud := func(ear []float32, from, to float64) float64 {
		sum := 0.0
		for _, v := range ear[int(from*synth.Rate):int(to*synth.Rate)] {
			sum += float64(v) * float64(v)
		}
		return math.Sqrt(sum / ((to - from) * synth.Rate))
	}
	if before, hit := loud(s.L, 0.05, 0.24), loud(s.L, 0.26, 0.4); !(hit > 5*before) {
		t.Errorf("the hit is %v loud, and what is before it %v", hit, before)
	}
	// Looking along x, a thing at -z is on the left.
	if l, r := loud(s.L, 0.26, 0.4), loud(s.R, 0.26, 0.4); !(l > 1.2*r) {
		t.Errorf("a hit on the left is %v left and %v right", l, r)
	}
}

func TestAWrongSceneIsRefused(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct{ old, new, says string }{
		{"hits.stone", "hits.nothing", "no event"},
		{"places.fire", "hits.stone", "not of this kind"},
		{`["workshop"]`, `["moon"]`, "no zone"},
		{`"calm"`, `"cross"`, "no mood"},
		{`"seed"`, `"sead"`, "sead"},
		{`"every": 0.2`, `"every": 0`, "every"},
	} {
		file := filepath.Join(dir, "bad.json")
		if err := os.WriteFile(file, []byte(strings.Replace(smallScene, c.old, c.new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := tool(t, "scene", "-out", dir, file); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s in place of %s: %v", c.new, c.old, err)
		}
	}
}
