package figure

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// drawnSample is where every bone of a creature is at one moment of one
// movement: its frame, rounded to a ten-millionth of a block.
type drawnSample struct {
	Motion string        `json:"motion"`
	At     float64       `json:"at"`
	Frames [][12]float64 `json:"frames"`
}

// framesOf places a creature through its movements: a few moments of each
// stance movement, and its attack every 100 ms.
func framesOf(k *creature.Kind) []drawnSample {
	var out []drawnSample
	place := func(a *creature.Animator, motion string, at float64) {
		s, lift := a.Stance(nil)
		root := rig.Shift(a.Shift(), 0, 0).Then(rig.Scaled(1, a.Squash(), 1)).Then(rig.Shift(0, lift, 0))
		placed := k.Rig.Place(s, root, nil)
		d := drawnSample{Motion: motion, At: at}
		for _, m := range placed {
			var f [12]float64
			for i, v := range m {
				f[i] = math.Round(v*1e7) / 1e7
			}
			d.Frames = append(d.Frames, f)
		}
		out = append(out, d)
	}
	for _, name := range []string{"stand", "walk", "run", "turn"} {
		m := creature.Motions[name]
		a := creature.Animator{Kind: k}
		a.Settle(m)
		in := creature.Input{Forward: m.In.Forward * k.Trot, Turn: m.In.Turn}
		for i := 0; i < 6; i++ {
			place(&a, name, float64(i)*0.1)
			for j := 0; j < 10; j++ {
				a.Advance(in, 0.01)
			}
		}
	}
	end := k.Attack.RecoverEnd
	var times []float64
	for t := 0.0; t < end+0.025; t += 0.1 {
		times = append(times, math.Round(t*1000)/1000)
	}
	for _, t := range times {
		a := creature.Animator{Kind: k}
		a.At(creature.Motions["attack"], t)
		place(&a, "attack", t)
	}
	return out
}

// drawn is what each built-in creature drew when it was code, before it
// was moved into files (#131): a fingerprint of the triangles of each
// part, where every bone was through its movements, and a fingerprint of
// the creature's files as they were moved.
type drawn struct {
	Files  string            `json:"files"`
	Parts  map[string]string `json:"parts"`
	Frames []drawnSample     `json:"frames"`
}

// filesOf fingerprints a creature's files: its folder in models/creatures
// and its clips in data/animation.
func filesOf(t *testing.T, folder string) string {
	h := sha256.New()
	for _, dir := range []string{"../../../models/creatures/" + folder, "../../../data/animation/" + folder} {
		names, err := filepath.Glob(filepath.Join(dir, "*"))
		if err != nil {
			t.Fatal(err)
		}
		sort.Strings(names)
		for _, n := range names {
			b, err := os.ReadFile(n)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(h, "%s %d\n", filepath.Base(n), len(b))
			h.Write(b)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// partPrint fingerprints a part's triangles: their corners, which way
// they face, and their colours.
func partPrint(g *grid) string {
	pos, nrm, col := g.faces()
	h := sha256.New()
	binary.Write(h, binary.LittleEndian, pos)
	binary.Write(h, binary.LittleEndian, nrm)
	h.Write(col)
	return fmt.Sprintf("%x", h.Sum(nil))
}

// The creatures from their files draw exactly as they did when they were
// code: every part has the same triangles and colours, and every bone is
// in the same place, standing, walking, running, turning and through its
// attack. A creature whose files have changed since they were moved is
// design's now, and is left out, with a note in the log.
func TestTheCreaturesDrawAsTheCodeDid(t *testing.T) {
	b, err := os.ReadFile("testdata/creatures_drawn.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]drawn
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	if len(want) != 2 {
		t.Fatalf("%d creatures in the record", len(want))
	}
	for folder, w := range want {
		var k *creature.Kind
		for _, kind := range creature.Kinds {
			if kind.Folder == folder {
				k = kind
			}
		}
		if k == nil {
			t.Errorf("there is no creature %s", folder)
			continue
		}
		if got := filesOf(t, folder); got != w.Files {
			t.Logf("%s: its files have changed since they were moved from the code, so it is not compared", folder)
			continue
		}
		parts, err := creatureParts(k)
		if err != nil {
			t.Fatal(err)
		}
		if len(parts) != len(w.Parts) {
			t.Errorf("%s has %d parts, and had %d", folder, len(parts), len(w.Parts))
		}
		for bone, g := range parts {
			name := k.Rig.Bones[bone].Name
			if got := partPrint(g); got != w.Parts[name] {
				t.Errorf("%s: the part on %s draws differently", folder, name)
			}
		}
		got := framesOf(k)
		if len(got) != len(w.Frames) {
			t.Fatalf("%s: %d moments, want %d", folder, len(got), len(w.Frames))
		}
		for i, g := range got {
			ws := w.Frames[i]
			if g.Motion != ws.Motion || g.At != ws.At || len(g.Frames) != len(ws.Frames) {
				t.Fatalf("%s: moment %d is %s at %v, want %s at %v", folder, i, g.Motion, g.At, ws.Motion, ws.At)
			}
			for bone := range g.Frames {
				for n := range g.Frames[bone] {
					if d := math.Abs(g.Frames[bone][n] - ws.Frames[bone][n]); d > 2e-7 {
						t.Errorf("%s %s at %v s: bone %s is %v away from where it was", folder, g.Motion, g.At, k.Rig.Bones[bone].Name, d)
						break
					}
				}
			}
		}
	}
}
