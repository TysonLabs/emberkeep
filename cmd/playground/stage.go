package main

import (
	"errors"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
)

// The stage is where a character stands to be looked at: flat ground with
// a line every block, so that sizes can be read, under a plain sky. The
// ground takes the character's shadow.

var (
	paper  = rl.NewColor(236, 236, 232, 255) // behind the cells
	ink    = rl.NewColor(40, 44, 52, 255)    // the writing
	warn   = rl.NewColor(150, 30, 24, 255)   // trouble with a character's files
	sky    = rl.NewColor(156, 170, 186, 255)
	ground = [3]float32{0.50, 0.52, 0.46}
)

// stageSide is how far the ground reaches, in blocks.
const stageSide = 24

const stageVertexShader = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragWorld;
void main() {
    fragWorld = (matModel * vec4(vertexPosition, 1.0)).xyz;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}`

const stageFragmentShader = `#version 330
in vec3 fragWorld;
uniform vec3 ground;
uniform float sun; // how much of the sun reaches the stage, from 0 to 1
out vec4 finalColor;
// SHADOW
void main() {
    vec3 c = ground;
    // A line at every block, and a stronger one through the middle.
    vec2 cell = abs(fract(fragWorld.xz + 0.5) - 0.5);
    float edge = min(cell.x, cell.y);
    vec2 wide = fwidth(fragWorld.xz);
    c *= mix(0.86, 1.0, smoothstep(0.0, max(wide.x, wide.y) * 1.5, edge));
    // With no sun, the whole stage is as dark as a shadow.
    float shade = max(figureShade(fragWorld) * shadowTint.a, 1.0 - sun);
    c = mix(c, c * shadowTint.rgb, shade);
    finalColor = vec4(c, 1.0);
}`

type stage struct {
	floor    rl.Mesh
	material rl.Material
	sun      int32
}

func newStage() (*stage, error) {
	shader := rl.LoadShaderFromMemory(stageVertexShader, figure.WithShadow(stageFragmentShader))
	plain := rl.LoadMaterialDefault()
	if shader.ID == 0 || shader.ID == plain.Shader.ID {
		rl.UnloadMaterial(plain)
		return nil, errors.New("the graphics card could not build the stage's shader")
	}
	s := &stage{floor: rl.GenMeshPlane(stageSide, stageSide, 1, 1), material: plain}
	s.material.Shader = shader
	rl.SetShaderValue(shader, rl.GetShaderLocation(shader, "ground"), ground[:], rl.ShaderUniformVec3)
	s.sun = rl.GetShaderLocation(shader, "sun")
	figure.UseShadow(&s.material)
	return s, nil
}

// shown is what stands on the stage: a character or an item on its own.
type shown struct {
	cast, draw func()
	sun        float32
}

func showFigure(f *figure.Figure) shown {
	return shown{cast: func() { figure.CastShadow(f) }, draw: f.Draw, sun: f.Sun}
}

func showItem(d *figure.Display) shown {
	return shown{cast: d.CastShadow, draw: d.Draw, sun: d.Sun}
}

// hands gives what a character holds: the items it came with, or the item
// chosen in the hand that item goes in. hold is the place of the chosen
// item, ownItems for the character's own, or noItems for empty hands.
func hands(m *figure.Model, items []*figure.Item, hold int) (main, off *figure.Item) {
	switch {
	case hold == noItems:
		return nil, nil
	case hold < 0 || hold >= len(items):
		return m.Weapon, m.Shield
	}
	main, off = m.Weapon, m.Shield
	if it := items[hold]; it.Slot == figure.OffHand {
		off = it
	} else {
		main = it
	}
	return main, off
}

// draw renders what is shown on the stage into a picture, seen from a place.
func (s *stage) draw(into rl.RenderTexture2D, who shown, from, at [3]float32) {
	s.light(who)
	rl.BeginTextureMode(into)
	rl.ClearBackground(sky)
	s.scene(who, from, at)
	rl.EndTextureMode()
}

// light casts the character's shadow and sets the stage's light. It draws
// into the shadow's own picture, so it comes before the view is drawn.
func (s *stage) light(who shown) {
	who.cast()
	rl.SetShaderValue(s.material.Shader, s.sun, []float32{who.sun}, rl.ShaderUniformFloat)
}

// scene draws the stage and the character on it, seen from a place, into
// whatever is being drawn into.
func (s *stage) scene(who shown, from, at [3]float32) {
	rl.BeginMode3D(rl.Camera3D{
		Position:   rl.NewVector3(from[0], from[1], from[2]),
		Target:     rl.NewVector3(at[0], at[1], at[2]),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	})
	rl.DrawMesh(s.floor, s.material, rl.MatrixIdentity())
	who.draw()
	rl.EndMode3D()
}

func (s *stage) unload() {
	rl.UnloadMesh(&s.floor)
	// The shadow's picture belongs to the figure package: it is taken out
	// of the material so that it is not unloaded with it.
	s.material.GetMap(rl.MapEmission).Texture = rl.Texture2D{}
	rl.UnloadMaterial(s.material)
}
