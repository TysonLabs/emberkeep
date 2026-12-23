// Package glow is the short flashes of light a big hit gives: a few point
// lights that the block, figure and stage shaders add to the light baked
// into what they draw. See issue #205 and "Combat impact" in docs/ui.md.
//
// The land's light is worked out when a chunk is meshed (internal/mesh),
// so it cannot change from frame to frame. A glow is added on top of it in
// the shader, at each point drawn:
//
//	lit = min(baked + colour × strength × (1 − d/r)², 1.4 × baked)
//
// where d is the distance from the light and r its reach. The colour goes
// from the light's core colour at its middle to its edge colour at r.
// A Lamp, a light a keeper carries, is added after that, up to full light,
// so it shows in the dark.
//
// There is no bloom: what is lit gets brighter, and nothing spills.
//
// Which lights there are, and how bright each is now, is worked out in
// cmd/internal/impact. This package only carries them to the shaders.
package glow

import (
	"math"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Most is the most lights a shader takes at once. The shaders keep a
// small, fixed array, so that every GL version raylib uses here takes it.
const Most = 4

// Brightest is how many times the baked light a glow may make a point.
const Brightest = 1.4

// Light is one point light as the shaders take it.
type Light struct {
	At       [3]float32 // where it is, in blocks
	Reach    float32    // how far it lights, in blocks
	Core     [3]float32 // its colour at its middle, each from 0 to 1
	Edge     [3]float32 // its colour at its reach
	Strength float32    // how bright it is now: its peak times its curve
	// Lamp says it is a steady light a keeper carries (#466), not a flash:
	// it lights what is dark too, past Brightest, up to full light. The
	// shaders take it as a strength below 0.
	Lamp bool
}

// lookup is the part of a shader that adds the lights. glowLit gives the
// light at a point in the world, from the light baked in there.
const lookup = `
uniform vec4 glowAt[MOST];   // where each light is, in blocks, and its reach
uniform vec4 glowCore[MOST]; // its colour at its middle, and how bright it is now
uniform vec3 glowEdge[MOST]; // its colour at its reach
uniform int glowCount;
vec3 glowLit(vec3 world, vec3 baked) {
    vec3 add = vec3(0.0), lamp = vec3(0.0);
    for (int i = 0; i < MOST; i++) {
        if (i >= glowCount) break;
        float d = distance(world, glowAt[i].xyz) / glowAt[i].w;
        if (d < 1.0) {
            vec3 here = mix(glowCore[i].rgb, glowEdge[i], d) * glowCore[i].a * (1.0 - d) * (1.0 - d);
            if (glowCore[i].a < 0.0) lamp -= here; else add += here;
        }
    }
    vec3 lit = min(baked + add, baked * BRIGHTEST);
    return max(lit, min(lit + lamp, vec3(1.0)));
}
`

// With puts the lookup into a shader, in place of its GLOW line. The
// shader then calls glowLit.
func With(source string) string {
	l := strings.NewReplacer(
		"MOST", strconv.Itoa(Most),
		"BRIGHTEST", strconv.FormatFloat(Brightest, 'f', 2, 64),
	).Replace(lookup)
	return strings.Replace(source, "// GLOW\n", l, 1)
}

// Lit gives what the shaders give at a point: the light baked in there
// with the lights added, for each of red, green and blue. It is here so
// that the shaders' sums can be tested.
func Lit(at, baked [3]float32, lights []Light) [3]float32 {
	var add, lamp [3]float32
	for i, l := range lights {
		if i >= Most {
			break
		}
		if !(l.Reach > 0) {
			continue
		}
		dx, dy, dz := at[0]-l.At[0], at[1]-l.At[1], at[2]-l.At[2]
		d := float32(math.Sqrt(float64(dx*dx+dy*dy+dz*dz))) / l.Reach
		if d >= 1 {
			continue
		}
		f := (1 - d) * (1 - d) * l.Strength
		for c := range add {
			if here := (l.Core[c] + (l.Edge[c]-l.Core[c])*d) * f; l.Lamp {
				lamp[c] += here
			} else {
				add[c] += here
			}
		}
	}
	var out [3]float32
	for c := range out {
		lit := min(baked[c]+add[c], baked[c]*Brightest)
		out[c] = max(lit, min(lit+lamp[c], 1))
	}
	return out
}

// user is a shader that adds the lights, and where it keeps them.
type user struct {
	shader                rl.Shader
	at, core, edge, count int32
}

// users are the shaders Shine sets.
var users []user

// Use makes Shine set a shader's lights. The shader must have been built
// with With. Call it once for a shader.
func Use(shader rl.Shader) {
	users = append(users, user{
		shader: shader,
		at:     rl.GetShaderLocation(shader, "glowAt"),
		core:   rl.GetShaderLocation(shader, "glowCore"),
		edge:   rl.GetShaderLocation(shader, "glowEdge"),
		count:  rl.GetShaderLocation(shader, "glowCount"),
	})
	shine(&users[len(users)-1], nil)
}

// Forget stops Shine setting a shader: for one about to be unloaded.
func Forget(shader rl.Shader) {
	keep := users[:0]
	for _, u := range users {
		if u.shader.ID != shader.ID {
			keep = append(keep, u)
		}
	}
	users = keep
}

// Shine tells every shader in use the lights to add this frame. More than
// Most are cut to the first Most. No lights takes every glow away.
func Shine(lights []Light) {
	for i := range users {
		shine(&users[i], lights)
	}
}

func shine(u *user, lights []Light) {
	n := min(len(lights), Most)
	if n > 0 {
		at, core, edge := Pack(lights[:n])
		rl.SetShaderValueV(u.shader, u.at, at, rl.ShaderUniformVec4, int32(n))
		rl.SetShaderValueV(u.shader, u.core, core, rl.ShaderUniformVec4, int32(n))
		rl.SetShaderValueV(u.shader, u.edge, edge, rl.ShaderUniformVec3, int32(n))
	}
	// The library takes every value as float32s: an integer goes as its bits.
	rl.SetShaderValue(u.shader, u.count, []float32{math.Float32frombits(uint32(n))}, rl.ShaderUniformInt)
}

// Pack lays lights out as the shader's arrays take them.
func Pack(lights []Light) (at, core, edge []float32) {
	for _, l := range lights {
		at = append(at, l.At[0], l.At[1], l.At[2], l.Reach)
		strength := l.Strength
		if l.Lamp {
			strength = -strength
		}
		core = append(core, l.Core[0], l.Core[1], l.Core[2], strength)
		edge = append(edge, l.Edge[0], l.Edge[1], l.Edge[2])
	}
	return at, core, edge
}
