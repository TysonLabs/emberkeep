package glow

import (
	"strings"
	"testing"
)

func TestWithPutsTheLookupInPlaceOfItsLine(t *testing.T) {
	src := "#version 330\n// GLOW\nvoid main() {}\n"
	got := With(src)
	if strings.Contains(got, "// GLOW") || !strings.Contains(got, "vec3 glowLit(") ||
		!strings.Contains(got, "uniform vec4 glowAt[4];") || !strings.Contains(got, "baked * 1.40") {
		t.Errorf("With gave:\n%s", got)
	}
	if strings.Contains(got, "MOST") || strings.Contains(got, "BRIGHTEST") {
		t.Error("a name to fill in is left in the shader")
	}
}

func TestLitAddsOnlyTheFirstMostLights(t *testing.T) {
	one := Light{At: [3]float32{0, 0, 0}, Reach: 2, Core: [3]float32{1, 1, 1}, Edge: [3]float32{1, 1, 1}, Strength: 0.1}
	baked := [3]float32{1, 1, 1}
	var lights []Light
	for range Most + 2 {
		lights = append(lights, one)
	}
	got := Lit([3]float32{}, baked, lights)
	if want := float32(1 + 0.1*Most); got[0] < want-1e-6 || got[0] > want+1e-6 {
		t.Errorf("at the middle of %d lights: %v, want %v", len(lights), got[0], want)
	}
	if got := Lit([3]float32{}, [3]float32{}, lights); got != [3]float32{} {
		t.Errorf("a point with no baked light is lit to %v: a glow only brightens what is lit", got)
	}
}

func TestPackLaysTheLightsOutAsTheShaderTakesThem(t *testing.T) {
	at, core, edge := Pack([]Light{{At: [3]float32{1, 2, 3}, Reach: 4, Core: [3]float32{0.1, 0.2, 0.3}, Edge: [3]float32{0.4, 0.5, 0.6}, Strength: 0.7}})
	if len(at) != 4 || at[3] != 4 || len(core) != 4 || core[3] != 0.7 || len(edge) != 3 || edge[2] != 0.6 {
		t.Errorf("Pack gave %v %v %v", at, core, edge)
	}
}

// A lamp lights what is dark, up to full light, and takes none away; the
// shader takes it as a strength below 0.
func TestALampLightsTheDark(t *testing.T) {
	lamp := Light{Reach: 10, Core: [3]float32{1, 1, 1}, Edge: [3]float32{1, 1, 1}, Strength: 0.5, Lamp: true}
	for _, c := range []struct{ baked, want float32 }{{0.1, 0.6}, {0.9, 1}, {1.2, 1.2}} {
		if got := Lit([3]float32{}, [3]float32{c.baked, c.baked, c.baked}, []Light{lamp}); got[0] != c.want {
			t.Errorf("baked %v is lit to %v, want %v", c.baked, got[0], c.want)
		}
	}
	if _, core, _ := Pack([]Light{lamp}); core[3] != -0.5 {
		t.Errorf("the shader takes %v", core[3])
	}
}
