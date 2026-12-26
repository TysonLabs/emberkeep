//go:build fixturegen

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/vox"
)

// TestWriteHerdRigs writes the made-up creatures -bench-herd measures
// (docs/models.md, "Measuring a creature's bones"):
//
//	go test -tags fixturegen -run TestWriteHerdRigs ./cmd/emberkeep/
//
// The mobs all have about as many faces as each other, near a goblin's, and
// so have the bosses, near the Crystal Troll's: only the bones differ.
func TestWriteHerdRigs(t *testing.T) {
	const mobFaces, bossFaces = 2400, 30000
	for _, r := range herdRigs {
		faces, line := mobFaces, 4
		if r.boss {
			faces, line = bossFaces, 8
		}
		writeHerdRig(t, r, faces, line)
	}
}

// writeHerdRig makes a body with lines of bones, each at most line long, that
// stand out from it to all sides. Every bone turns all three ways, which is
// more than a real creature's do, and its clip moves every turn.
func writeHerdRig(t *testing.T, r herdRig, faces, line int) {
	side := boxOf(float64(faces) / float64(r.parts))
	part := &vox.File{Models: []vox.Model{{Size: side}}}
	part.Palette[1], part.Palette[2] = color.RGBA{96, 122, 84, 255}, color.RGBA{128, 108, 82, 255}
	for x := range side[0] {
		for y := range side[1] {
			for z := range side[2] {
				c := uint8(1)
				if z == 0 {
					c = 2
				}
				part.Models[0].Voxels = append(part.Models[0].Voxels, vox.Voxel{X: uint8(x), Y: uint8(y), Z: uint8(z), Colour: c})
			}
		}
	}
	var b bytes.Buffer
	if err := vox.Encode(&b, part); err != nil {
		t.Fatal(err)
	}

	limits := []float64{-60, 60}
	turns := map[string]any{"pitch": limits, "yaw": limits, "roll": limits}
	joint := []float64{float64(side[0]) / 2, float64(side[1]) / 2, float64(side[2]) / 2}
	step := float64(side[2])
	reach := step * float64(line+1)
	var bones []map[string]any
	add := func(name, parent string, at []float64) {
		bone := map[string]any{"name": name, "turns": turns}
		if parent != "" {
			bone["parent"], bone["at"] = parent, at
		}
		if len(bones) >= r.bones-r.parts { // the first ones carry nothing
			bone["part"], bone["joint"] = "part.vox", joint
		}
		bones = append(bones, bone)
	}
	add("root", "", nil)
	add("body", "root", []float64{0, 0, 0})
	lines := (r.bones - 2 + line - 1) / line
	for i := 0; len(bones) < r.bones; i++ {
		n := i / line
		parent := "body"
		if i%line > 0 {
			parent = fmt.Sprintf("line_%d_%d", n, i%line-1)
		}
		// The lines share out the upper half of a ball.
		up := (float64(n) + 0.5) / float64(lines)
		round := float64(n) * math.Pi * (3 - math.Sqrt(5))
		flat := math.Sqrt(1 - up*up)
		at := []float64{flat * math.Cos(round), up, flat * math.Sin(round)}
		for a := range at {
			at[a] = math.Round(at[a]*step*100) / 100
		}
		add(fmt.Sprintf("line_%d_%d", n, i%line), parent, at)
	}

	const keys, length = 5, 1200
	var list []any
	for k := range keys {
		joints := map[string]float64{}
		for i, bone := range bones {
			for a, axis := range []string{"pitch", "yaw", "roll"} {
				turn := 2 * math.Pi * (float64(k)/(keys-1) + float64(i)*0.13 + float64(a)/3)
				joints[bone["name"].(string)+"."+axis] = math.Round(120*math.Sin(turn)) / 10
			}
		}
		key := map[string]any{"ms": k * length / (keys - 1), "joints": joints}
		if k < keys-1 {
			key["ease"] = "in-out"
		}
		list = append(list, key)
	}

	write := func(name string, v any) {
		raw, ok := v.([]byte)
		if !ok {
			made, err := json.Marshal(v)
			if err != nil {
				t.Fatal(err)
			}
			raw = append(made, '\n')
		}
		path := filepath.Join(herdFolder, r.name, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	size := math.Round(2*reach/16*100) / 100
	write("part.vox", b.Bytes())
	write("creature.json", map[string]any{
		"$schema_version": 1, "name": fmt.Sprintf("Bench %d", r.bones), "note": "made up, to measure with -bench-herd; never in the game",
		"voxels_per_block": 16, "vary_shades": true,
		"size":  map[string]any{"long": size, "tall": size, "wide": size, "stand": math.Round(step/16*100) / 100},
		"bones": bones,
	})
	write("animation/move.json", map[string]any{"$schema_version": 1, "action": "move", "layer": "full", "loop": true, "blend_ms": 100, "keys": list})
}

// boxOf gives the box, near a cube, with the number of faces nearest to one.
func boxOf(faces float64) (best [3]int) {
	off := math.Inf(1)
	for a := 1; a < 60; a++ {
		for b := a; b <= a+1; b++ {
			for c := b; c <= a+2; c++ {
				if d := math.Abs(float64(2*(a*b+b*c+c*a)) - faces); d < off {
					off, best = d, [3]int{a, b, c}
				}
			}
		}
	}
	return best
}
