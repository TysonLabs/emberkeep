package figure

import (
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Painted voxels (an experiment): a creature's colours can name a material,
// and the graphics card draws a fine pattern of that material on each face,
// four small squares to the side of a voxel of 1/32 block. It adds no faces.

// paints are the materials, in the order the shader knows them.
var paints = [...]string{"fur", "leaf", "wood", "leather", "cord", "down", "shell"}

const (
	alphaPaint = 240 // a cell of paints[i] has the alpha alphaPaint - i
	paintStep  = 8   // and its corners 255 - paintStep*(i+1)
)

// PaintOn is how strong the pattern is when the characters are loaded.
var PaintOn float32 = 1

var voxPaint int32

// Paint sets how strong the pattern is: 0 is none.
func Paint(strength float32) {
	PaintOn = strength
	if voxMaterial.Shader.ID != 0 {
		rl.SetShaderValue(voxMaterial.Shader, voxPaint, []float32{strength}, rl.ShaderUniformFloat)
	}
}

// paintWith marks the cells whose colour names a material.
func (g *grid) paintWith(materials map[string][]string) {
	of := map[string]uint8{}
	for i, name := range paints {
		for _, h := range materials[name] {
			of[h] = uint8(alphaPaint - i)
		}
	}
	if len(of) == 0 {
		return
	}
	for i, c := range g.cells {
		if c.A == 255 {
			if a, ok := of[hexOf(c)]; ok {
				g.cells[i].A = a
			}
		}
	}
}

// paintAlpha is the alpha a face's corners carry for a cell's.
func paintAlpha(a uint8) uint8 {
	if a <= alphaPaint && a > alphaPaint-uint8(len(paints)) {
		return 255 - paintStep*(alphaPaint-a+1)
	}
	return 255
}

func withPaint(shader string) string { return strings.Replace(shader, "// PAINT\n", paintGLSL, 1) }

const paintGLSL = `
in vec3 fragPart;
flat in vec3 partNormal;
uniform float paint;
uniform mat4 matNormal;
float h1(float a, float b) { return fract(sin(a * 127.1 + b * 311.7) * 43758.5453); }
float soft(vec2 p) {
    vec2 i = floor(p), f = fract(p); f = f * f * (3.0 - 2.0 * f);
    return mix(mix(h1(i.x, i.y), h1(i.x + 1.0, i.y), f.x), mix(h1(i.x, i.y + 1.0), h1(i.x + 1.0, i.y + 1.0), f.x), f.y);
}
// strands of hair that hang down the part, each lighter towards its tip
float hair(vec2 p, float wide, float len) {
    p.x += floor(5.0 * soft(p / vec2(13.0, 11.0)));    // locks that wave
    float c = floor(p.x / wide), l = len * (0.75 + 0.5 * h1(c, 3.0));
    float v = (p.y + 97.0 * h1(c, 7.0)) / l, s = fract(v), k = h1(c, floor(v));
    float lock = soft(p / vec2(7.0, 12.0)) - 0.5;
    return (0.5 - s) * 0.20 + (k - 0.5) * 0.24 + lock * 0.26 - (s > 0.86 ? 0.07 : 0.0);
}
// how high the material stands at a small square, about 0
float height(int m, vec2 p) {
    if (m == 1) return hair(p, 1.0, 9.0);
    if (m == 6) return 0.5 * hair(p, 1.0, 7.0);
    if (m == 2) {           // small leaves in rows, with a rib and veins
        float row = floor(p.y / 14.0), w = mod(p.y, 14.0) / 14.0;
        float x = mod(p.x + 6.0 * mod(row, 2.0) + 3.0 * floor(3.0 * h1(row, 5.0)), 12.0) - 6.0 + 0.5, e = abs(x) / 6.0;
        float id = h1(floor((p.x + 6.0 * mod(row, 2.0)) / 12.0), row) - 0.5;
        if (e > min(1.0, pow(w * 1.5 + 0.08, 0.8))) return -0.42;
        float vein = mod(p.y - abs(x) * 1.0, 4.0) < 1.0 ? 0.10 : 0.0;
        return 0.16 - 0.34 * w + 0.22 * id + (abs(x) < 1.0 ? 0.20 : vein);
    }
    if (m == 3) {           // grain, and a knot here and there
        vec2 c = floor(p / vec2(22.0, 34.0)), d = p - (c + 0.3 + 0.4 * vec2(h1(c.x, c.y), h1(c.y, c.x))) * vec2(22.0, 34.0);
        float knot = length(d * vec2(1.0, 0.6)), g = soft(vec2(p.x * 0.55 + 6.0 / (1.0 + knot), p.y * 0.045));
        return (fract(g * 5.0) - 0.5) * 0.36 + (knot < 2.2 ? -0.26 : 0.0);
    }
    if (m == 4) return (soft(p * 0.42) - 0.5) * 0.42 + (h1(p.x, p.y) - 0.5) * 0.12;  // hide
    if (m == 5) { float t = mod(p.x + p.y, 6.0); return t < 1.0 ? -0.34 : 0.14 - 0.05 * t; } // twist
    return (soft(vec2(p.x * 0.5, p.y * 0.06)) - 0.5) * 0.26;                              // shell
}
// painted gives how light the material is here, and leans the way the face
// points as its pattern stands up from it.
float painted(float alpha, inout vec3 n) {
    int m = int((1.0 - alpha) * 255.0 / 8.0 + 0.5);
    if (paint <= 0.0 || m == 0) return 1.0;
    vec3 a = abs(partNormal), u = vec3(1.0, 0.0, 0.0), v = vec3(0.0, 1.0, 0.0);
    if (a.y > 0.5) { v = vec3(0.0, 0.0, 1.0); } else if (a.x > 0.5) { u = vec3(0.0, 0.0, 1.0); }
    vec2 p = vec2(dot(fragPart, u), dot(fragPart, v)) * 128.0 + 4096.0 + 1e-3;
    float wide = max(length(dFdx(p)), length(dFdy(p)));    // small squares to a pixel
    float show = paint * (1.0 - smoothstep(1.6, 3.0, wide));   // far away it goes, so nothing shimmers
    if (show <= 0.0) return 1.0;
    float big = smoothstep(0.6, 1.1, wide);
    vec2 q = floor(p), r = floor(p / 2.0) * 2.0;
    float h = mix(height(m, q), height(m, r), big);
    float hu = mix(height(m, q + vec2(1.0, 0.0)), height(m, r + vec2(2.0, 0.0)), big) - h;
    float hv = mix(height(m, q + vec2(0.0, 1.0)), height(m, r + vec2(0.0, 2.0)), big) - h;
    vec3 lean = mat3(matNormal) * (u * clamp(hu, -0.4, 0.4) + v * clamp(hv, -0.4, 0.4));
    n = normalize(n - lean * 0.9 * show);
    return clamp(1.0 + h * show, 0.35, 1.6);
}
`
