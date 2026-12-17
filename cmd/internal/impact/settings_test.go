package impact

import (
	"bytes"
	"math"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/data"
)

// TestTheSettingsAreTheEffectsAsTheyWere checks the built-in file holds
// the numbers the code held before the effect settings, so moving them to
// a file changed nothing on screen, with the hit-stops of issue #205: the
// swing on a target 50 ms (was 40) and the slam in the ground 80 ms (was
// 60), and its new kinds.
func TestTheSettingsAreTheEffectsAsTheyWere(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-12 {
			t.Errorf("%s = %v, want %v", name, got, want)
		}
	}
	for k, want := range [Kinds]Feel{{0.050, 2, 0.090}, {0.080, 5, 0.160}, {0.080, 6, 0.200}, {0, 1, 0.060}, {0, 3, 0.120}, {0, 0, 0}} {
		near("Feels hold", Feels[k].Hold, want.Hold)
		near("Feels shake", Feels[k].Shake, want.Shake)
		near("Feels last", Feels[k].Last, want.Last)
	}
	if Throws != [Kinds]Throw{{0, 2, 0}, {0, 2, 0}, {12, 4, 0.15}} {
		t.Errorf("Throws = %v", Throws)
	}
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"debrisLife", debrisLife, 0.70}, {"debrisWhole", debrisWhole, 0.45},
		{"debrisFall", debrisFall, 20}, {"debrisSpin", debrisSpin, 3 * math.Pi},
		{"PuffLife", PuffLife, 0.50}, {"puffRise", puffRise, 0.3},
		{"flashShare", flashShare, 0.35}, {"pieceEdge", pieceEdge, 0.55},
		{"crackHold", crackHold, 20}, {"crackFade", crackFade, 0.8},
		{"AimFill", AimFill, 0.35}, {"BlowFill", BlowFill, 0.50}, {"HitFill", HitFill, 0.80},
		{"HitGlow", HitGlow, 0.10}, {"HitFade", HitFade, 0.15},
		{"HitFlash", HitFlash, 0.08}, {"DummyRock", DummyRock, 0.35}, {"dummyLean", dummyLean, 14},
		{"spread", tuned.Debris.SpreadRadians, 0.6}, {"bounce", tuned.Debris.BounceShare, 0.3},
		{"dust spread", tuned.Dust.SpreadBlocks, 0.6},
	} {
		near(c.name, c.got, c.want)
	}
	if maxPieces != 64 || maxPuffs != 32 || maxCracks != 96 || crackBlocks != 6 {
		t.Errorf("counts %d %d %d %d", maxPieces, maxPuffs, maxCracks, crackBlocks)
	}
	d := tuned.Debris
	if d.OutBlocksS != [2]float64{2, 4} || d.UpBlocksS != [2]float64{2, 3} ||
		len(d.SizesBlocks) != 3 || d.SizesBlocks[0] != 5.0/32 || d.SizesBlocks[1] != 7.0/32 || d.SizesBlocks[2] != 9.0/32 {
		t.Errorf("debris %+v", d)
	}
	if tuned.Dust.SizeBlocks != [2]float64{0.8, 1.2} {
		t.Errorf("dust sizes %v", tuned.Dust.SizeBlocks)
	}
	for _, c := range []struct {
		name      string
		got, want rl.Color
	}{
		{"Friendly", Friendly, rl.NewColor(0xD9, 0xA4, 0x41, 255)},
		{"EdgeDark", EdgeDark, rl.NewColor(0x14, 0x11, 0x0F, 255)},
		{"EdgePale", EdgePale, rl.NewColor(0xFF, 0xF4, 0xDC, 255)},
		{"flashColour", flashColour, rl.NewColor(0xFF, 0xF4, 0xDC, 255)},
	} {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestTheSettingsWriteBackTheSame(t *testing.T) {
	b, err := data.Effects.ReadFile("effects/impact.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := ReadSettings("impact.json", b)
	if err != nil {
		t.Fatal(err)
	}
	if got := WriteSettings(s); !bytes.Equal(got, b) {
		t.Errorf("written back differently:\n%s", got)
	}
}

func TestWrongSettingsAreRefused(t *testing.T) {
	good, err := data.Effects.ReadFile("effects/impact.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, from, to, says string }{
		{"a wrong version", `"$schema_version": 1`, `"$schema_version": 2`, "version"},
		{"a field left out", `"most": 64`, `"mostly": 64`, `unknown field "mostly"`},
		{"a wrong case", `"hold_ms": 50`, `"Hold_ms": 50`, `unknown field "Hold_ms"`},
		{"a field twice", `"hold_ms": 50`, `"hold_ms": 50, "hold_ms": 4`, "twice"},
		{"a negative time", `"hold_ms": 50`, `"hold_ms": -50`, "kinds.light.hold_ms"},
		{"a new kind left out", `"crystal": {
      "hold_ms": 0,
      "shake_px": 0,
      "shake_ms": 0,
      "pieces": 0,
      "puffs": 0,
      "flash_ms": 0
    }`, `"crystal": {}`, `no "hold_ms"`},
		{"more lights than the shaders take", `"high": 4`, `"high": 5`, "lights.most_by_quality.high"},
		{"more lights on Low than on High", `"low": 2`, `"low": 5`, "lights.most_by_quality.low"},
		{"lights with Effects Off past Low", `"off": 0`, `"off": 3`, "lights.most_by_quality.off"},
		{"a light with no reach", `"radius_blocks": 3`, `"radius_blocks": 0`, "lights.kinds.light.radius_blocks"},
		{"a light gone before its peak", `"length_ms": 120`, `"length_ms": 40`, "lights.kinds.ground.length_ms"},
		{"an unknown ease", `"ease": "cubic"`, `"ease": "bounce"`, "lights.kinds.ground.ease"},
		{"a bad light colour", `"edge_colour": "#EAF6FF"`, `"edge_colour": "pale"`, "lights.kinds.ground.edge_colour"},
		{"a negative peak", `"peak": 0.6`, `"peak": -0.6`, "lights.kinds.light.peak"},
		{"a share above 1", `"bounce_share": 0.3`, `"bounce_share": 1.3`, "debris.bounce_share"},
		{"a bad colour", `"colour": "#D9A441"`, `"colour": "gold"`, "ground_shape.colour"},
		{"no sizes", `"sizes_blocks": [
      0.15625,
      0.21875,
      0.28125
    ]`, `"sizes_blocks": []`, "no sizes"},
		{"a size of 0", `0.21875`, `0`, "debris.sizes_blocks"},
		{"a dust size of 0", `"size_blocks": [
      0.8,`, `"size_blocks": [
      0,`, "dust.size_blocks"},
		{"the least above the most", `"out_blocks_s": [
      2,`, `"out_blocks_s": [
      5,`, "least is above"},
		{"a whole longer than the life", `"whole_ms": 450`, `"whole_ms": 900`, "not longer"},
		{"no room for one piece", `"most": 64`, `"most": 0`, "debris.most"},
		{"a dust that never lasts", `"life_ms": 500`, `"life_ms": 0`, "dust.life_ms"},
		{"no release line", `"release_line_blocks": 0.06`, `"release_line_blocks": 0`, "ground_shape.release_line_blocks"},
		{"a release line wider than half a square", `"release_line_blocks": 0.06`, `"release_line_blocks": 0.3`, "ground_shape.release_line_blocks"},
		{"a negative release hold", `"release_hold_ms": 80`, `"release_hold_ms": -1`, "ground_shape.release_hold_ms"},
	} {
		f := strings.Replace(string(good), c.from, c.to, 1)
		if f == string(good) {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := ReadSettings("impact.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}
