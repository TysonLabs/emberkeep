package creature

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/vox"
)

// lineKind reads a creature of so many bones by the game's own reader: the
// root and one long line, each bone a voxel behind the one before, with a
// part and three turns. Its one clip turns every bone and marks the last.
func lineKind(t *testing.T, bones int) (*Kind, error) {
	t.Helper()
	file := func(v any) *fstest.MapFile {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return &fstest.MapFile{Data: b}
	}
	box := &vox.File{Models: []vox.Model{{Size: [3]int{1, 1, 1}, Voxels: []vox.Voxel{{Colour: 1}}}}}
	box.Palette[1] = color.RGBA{90, 90, 90, 255}
	var part bytes.Buffer
	if err := vox.Encode(&part, box); err != nil {
		t.Fatal(err)
	}
	list := []map[string]any{{"name": "root"}}
	still, bent := map[string]float64{}, map[string]float64{}
	parent := "root"
	for i := 1; i < bones; i++ {
		name := fmt.Sprintf("seg_%d", i)
		limits := []float64{-90, 90}
		list = append(list, map[string]any{"name": name, "parent": parent, "at": []float64{-1, 0, 0}, "part": "box.vox", "joint": []float64{0.5, 0.5, 0.5},
			"turns": map[string]any{"pitch": limits, "yaw": limits, "roll": limits}})
		for _, axis := range []string{".pitch", ".yaw", ".roll"} {
			still[name+axis], bent[name+axis] = 0, 0
		}
		bent[name+".pitch"] = 0.5
		parent = name
	}
	return ReadKind(fstest.MapFS{
		File: file(map[string]any{
			"$schema_version": 1, "name": "Longling", "note": "a test of many bones", "voxels_per_block": 16, "vary_shades": false,
			"size":   map[string]any{"long": 9, "tall": 2, "wide": 1, "stand": 1},
			"bones":  list,
			"layers": map[string]any{"tip": []string{parent}},
		}),
		"box.vox": {Data: part.Bytes()},
	}, "models/creatures/longling", fstest.MapFS{
		"curl.json": file(map[string]any{
			"$schema_version": 1, "action": "curl", "layer": "full", "loop": true, "blend_ms": 100,
			"events": []any{map[string]any{"ms": 100, "cue": "glint", "bone": parent}},
			"keys": []any{
				map[string]any{"ms": 0, "ease": "in-out", "joints": still},
				map[string]any{"ms": 500, "ease": "in-out", "joints": bent},
				map[string]any{"ms": 1000, "joints": still},
			},
		}),
	}, "data/animation/longling")
}

// A creature may have 256 bones, and no more (#627).
func TestTheMostBones(t *testing.T) {
	k, err := lineKind(t, 256)
	if err != nil {
		t.Fatal(err)
	}
	if len(k.Rig.Bones) != 256 || len(k.Clips) != 1 {
		t.Errorf("%d bones and %d clips were read", len(k.Rig.Bones), len(k.Clips))
	}
	if err := k.Check(); err != nil {
		t.Error(err)
	}
	if _, err := lineKind(t, 257); err == nil || !strings.Contains(err.Error(), "bones: 257 bones; the most is 256") {
		t.Errorf("257 bones: %v", err)
	}
}

// Every bone of a creature with many is moved by its clips: the last as
// the first, with none taken for another.
func TestManyBonesMove(t *testing.T) {
	for _, bones := range []int{65, 128, 256} {
		k, err := lineKind(t, bones)
		if err != nil {
			t.Fatal(err)
		}
		c := k.Clips["curl"]
		s, lift := k.Laid(c, 0.5, make(rig.Stance, len(k.Rig.Bones)), k.Stand, nil)
		if len(s) != bones {
			t.Fatalf("%d bones: %d are turned", bones, len(s))
		}
		placed := k.Rig.Place(s, rig.Shift(0, lift, 0), nil)
		// Each bone is 1/16 of a block from the one before, and turned half a
		// degree further than it.
		at := [3]float64{0, k.Stand, 0}
		for i := 1; i < bones; i++ {
			before := float64(i-1) * 0.5 * deg
			at[0] -= math.Cos(before) / 16
			at[1] -= math.Sin(before) / 16
			got := placed[i].Origin()
			for axis := range at {
				if math.Abs(got[axis]-at[axis]) > 1e-9 {
					t.Fatalf("%d bones: bone %d is at %v, want %v", bones, i, got, at)
				}
			}
		}
		last := fmt.Sprintf("seg_%d", bones-1)
		if b := boneOf(k, c.Marks[0].Bone); b != bones-1 || c.Marks[0].Bone != last {
			t.Errorf("%d bones: the clip's event is at bone %d", bones, b)
		}
	}
}
