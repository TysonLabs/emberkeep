package impact

import (
	"bytes"
	"image/color"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

// TestVFXIsTheCodeAsItWas checks that the numbers moved out of the code
// into vfx.json give the same output as the code gave before (#207):
// nothing looks different.
func TestVFXIsTheCodeAsItWas(t *testing.T) {
	// The flash and the cracks lay where the constants put them.
	if flashLift != float32(Lift/2) || crackLift != float32(Lift/4) {
		t.Errorf("lifts %v %v, want %v %v", flashLift, crackLift, float32(Lift/2), float32(Lift/4))
	}
	// The flash of a struck thing: every colour as v/5 + 204.
	for v := 0; v < 256; v++ {
		c := color.RGBA{uint8(v), uint8(v), uint8(v), 200}
		want := uint8(v/5 + 255*4/5)
		if got := Flashed(c); got != (color.RGBA{want, want, want, 200}) {
			t.Fatalf("Flashed(%d) = %v, want %d", v, got, want)
		}
	}
	// The crack pictures by depth: 1 to a quarter, 2 to a half, 3 past.
	for depth := 0; depth <= 8; depth++ {
		want := 3
		switch {
		case depth <= 2:
			want = 1
		case depth <= 4:
			want = 2
		}
		if got := crackStage(depth); got != want {
			t.Errorf("crackStage(%d) = %d, want %d", depth, got, want)
		}
	}
	// The shake turns at 23 and 17 a second.
	for _, age := range []float64{0, 0.013, 0.05, 0.1, 0.17} {
		m := Felt{shake: 6, last: 0.2, age: age}
		side, up := m.Sway(70)
		per := 2 * math.Tan(70*math.Pi/360) / 720
		px := m.Now()
		wantSide := float32(math.Atan(px*per) * math.Sin(age*2*math.Pi*23))
		wantUp := float32(math.Atan(px*per) * math.Cos(age*2*math.Pi*17))
		if side != wantSide || up != wantUp {
			t.Errorf("Sway at %v = %v %v, want %v %v", age, side, up, wantSide, wantUp)
		}
	}
	// The dummy rocks at 30 radians a second, and the crack depths are
	// those of #87.
	v := TunedVFX()
	if v.Target.RockWobbleRadiansS != 30 {
		t.Errorf("rock wobble %v", v.Target.RockWobbleRadiansS)
	}
	if c := v.CrackDepth; c.HeavyParts != 2 || c.MiddleExtraParts != 1 || c.DeepestParts != 4 {
		t.Errorf("crack depths %+v", c)
	}
}

func TestVFXWritesBackTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/vfx.json")
	if err != nil {
		t.Fatal(err)
	}
	v, err := ReadVFX("vfx.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteVFX(v); !bytes.Equal(got, b) {
		t.Errorf("written back differently:\n%s", got)
	}
}

func TestWrongVFXIsRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/vfx.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, says string }{
		{"a wrong version", `"$schema_version": 2`, `"$schema_version": 1`, "version"},
		{"an unknown field", `"side_hz": 23`, `"side": 23`, `unknown field "side"`},
		{"a field left out", `"side_hz": 23,`, ``, `no "side_hz"`},
		{"a share above 1", `"flash_white_share": 0.8`, `"flash_white_share": 1.5`, "target.flash_white_share"},
		{"a crack deeper than a block", `"deepest_parts": 4`, `"deepest_parts": 9`, "crack_depth.deepest_parts"},
		{"stages the wrong way round", `"stage_1_most_parts": 2`, `"stage_1_most_parts": 6`, "stage_1_most_parts is above"},
	} {
		f := strings.Replace(string(good), c.from, c.to, 1)
		if f == string(good) {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := ReadVFX("vfx.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}

func TestCrackDepthCannotStartPastItsDeepestPart(t *testing.T) {
	v, err := BuiltInVFX()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		change func(*CrackDepthFile)
		says   string
	}{
		{"heavy edge", func(c *CrackDepthFile) { c.HeavyParts = c.DeepestParts + 1 }, "heavy_parts is above"},
		{"middle extra", func(c *CrackDepthFile) { c.MiddleExtraParts = c.DeepestParts - c.HeavyParts + 1 }, "plus middle_extra_parts is above"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bad := v
			c.change(&bad.CrackDepth)
			if _, err := ReadVFX("vfx.json", WriteVFX(bad)); err == nil || !strings.Contains(err.Error(), c.says) {
				t.Fatalf("got %v, want an error saying %q", err, c.says)
			}
		})
	}
}

// TestEveryEffectFileIsRead checks each file in data/effects has a File
// that reads it, so a lane that adds a file cannot leave it unread by the
// game's -data or the playground.
func TestEveryEffectFileIsRead(t *testing.T) {
	names, err := fs.Glob(data.Effects, "effects/*.json")
	if err != nil {
		t.Fatal(err)
	}
	var known []string
	for _, f := range Files {
		known = append(known, "effects/"+f.Name)
		if _, err := f.BuiltIn(); err != nil {
			t.Errorf("%s: %v", f.Name, err)
		}
	}
	slices.Sort(names)
	slices.Sort(known)
	if !slices.Equal(names, known) {
		t.Errorf("data/effects holds %v; Files reads %v", names, known)
	}
}
