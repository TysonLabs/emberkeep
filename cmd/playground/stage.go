package main

import (
	"errors"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/pose"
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
// GLOW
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
    c = glowLit(fragWorld, c); // a hit's flash, as on the game's land
    finalColor = vec4(c, 1.0);
}`

type stage struct {
	floor    rl.Mesh
	material rl.Material
	sun      int32
	ground   int32         // where the floor's colour goes in the shader
	soft     impact.Frames // the picture of a creature's halos
}

// paint sets the colour of the floor, as a share of full brightness for
// each of red, green and blue.
func (s *stage) paint(c [3]float32) {
	rl.SetShaderValue(s.material.Shader, s.ground, c[:], rl.ShaderUniformVec3)
}

func newStage() (*stage, error) {
	shader := rl.LoadShaderFromMemory(stageVertexShader, glow.With(figure.WithShadow(stageFragmentShader)))
	plain := rl.LoadMaterialDefault()
	if shader.ID == 0 || shader.ID == plain.Shader.ID {
		rl.UnloadMaterial(plain)
		return nil, errors.New("the graphics card could not build the stage's shader")
	}
	s := &stage{floor: gpumesh.Plane(stageSide, stageSide), material: plain}
	s.material.Shader = shader
	s.ground = rl.GetShaderLocation(shader, "ground")
	s.paint(ground)
	s.sun = rl.GetShaderLocation(shader, "sun")
	figure.UseShadow(&s.material)
	glow.Use(shader)
	s.soft = impact.LoadGlow()
	return s, nil
}

// shown is what stands on the stage: a character or an item on its own.
type shown struct {
	cast, draw func()
	sun        float32
	// halos, if set, gives the halos of a creature's glowing voxels.
	halos func() []glow.Halo
	// The ground a hit reaches, when the character is in an action that
	// hits: how far, how wide to each side in radians or, for a
	// rectangle, its whole width in blocks, and whether the hit lands at
	// this moment.
	reach, arc, wide float64
	hit              bool
	// extra draws more on the stage, inside the 3D view, after the
	// character: the preview of a hit.
	extra func(lens rl.Camera3D)
	// glows are the hit's flashes of light that shine on the stage and
	// the character: none without the preview.
	glows []glow.Light
	// ground, if set, draws the floor in place of the flat stage: the
	// carved ground and its regrowing solid parts (-carved).
	ground func()
	// shimmer, if set, draws the carved ground's see-through mend shimmer
	// and diagnostic overlays, after the figures and before the decals.
	shimmer func()
}

// fan marks on the ground how far a hit reaches from a body at the middle
// of the stage, facing +X: a sector, or a rectangle when wide is set. It
// is bright at the moment the hit lands.
func fan(reach, arc, wide float64, hit bool) {
	if !(reach > 0) || !(arc > 0 || wide > 0) {
		return
	}
	c := rl.NewColor(214, 64, 40, 70)
	if hit {
		c = rl.NewColor(240, 60, 30, 200)
	}
	const lift = 0.02 // above the ground, so that it shows
	if wide > 0 {
		h := float32(wide / 2)
		a, b := rl.NewVector3(0, lift, -h), rl.NewVector3(float32(reach), lift, -h)
		d, e := rl.NewVector3(float32(reach), lift, h), rl.NewVector3(0, lift, h)
		for _, t := range [][3]rl.Vector3{{a, e, d}, {a, d, b}} {
			rl.DrawTriangle3D(t[0], t[1], t[2], c) // one side up
			rl.DrawTriangle3D(t[0], t[2], t[1], c) // and the other
		}
		return
	}
	const pieces = 24
	mid := rl.NewVector3(0, lift, 0)
	edge := func(i int) rl.Vector3 {
		a := -arc + 2*arc*float64(i)/pieces
		return rl.NewVector3(float32(reach*math.Cos(a)), lift, float32(reach*math.Sin(a)))
	}
	for i := 0; i < pieces; i++ {
		a, b := edge(i), edge(i+1)
		rl.DrawTriangle3D(mid, b, a, c) // seen from above
		rl.DrawTriangle3D(mid, a, b, c) // and from below
	}
}

func showFigure(f *figure.Figure) shown {
	return shown{cast: func() { figure.CastShadow(f) }, draw: f.Draw, sun: f.Sun,
		halos: func() []glow.Halo { return f.Halos(nil) }}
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
	it := items[hold]
	switch {
	case it.Alone && it.Slot == figure.OffHand:
		return nil, it // the bow (#341): the weapon hand draws the string
	case it.Alone:
		return it, nil
	case it.Slot == figure.OffHand:
		off = it
	default:
		main = it
	}
	return main, off
}

// starters are the starter weapons' stand-ins (#321), made once the
// window is open: -hold "Hunter's bow" and the others.
var starters []*figure.Item

// withStarters gives the characters' items and the starter weapons after
// them. The window must be open.
func withStarters(items []*figure.Item) []*figure.Item {
	if starters == nil {
		starters = figure.StarterItems(true)
	}
	return append(items, starters...)
}

// handsIn is hands for a body in a pose: a relaxed body out of fighting
// mode (#270) holds nothing, as the game draws it.
func handsIn(p *pose.Pose, m *figure.Model, items []*figure.Item, hold int) (main, off *figure.Item) {
	if p.EmptyHanded() {
		return nil, nil
	}
	return hands(m, items, hold)
}

// handsFrom is the character whose hands every character wears (-hands),
// to see the hands slot show its own piece (#193), or "" for their own.
var handsFrom string

// handsSource finds the character -hands names among the loaded ones. It
// must be a person: a creature has no hands. ok is false with no -hands.
func handsSource(models []figure.Model) (which int, ok bool, err error) {
	if handsFrom == "" {
		return 0, false, nil
	}
	names := make([]string, len(models))
	for i := range models {
		names[i] = models[i].Name
	}
	which, err = pickFrom(handsFrom, names, "-hands", "character")
	if err != nil {
		return 0, false, err
	}
	if models[which].Kind != nil {
		return 0, false, fmt.Errorf("-hands: %s is a creature: it has no hands", models[which].Name)
	}
	return which, true, nil
}

// wearHands puts the hands of the character -hands names on every
// character. Creatures are left as they are.
func wearHands(models []figure.Model) error {
	which, ok, err := handsSource(models)
	if !ok {
		return err
	}
	for i := range models {
		if models[i].Kind == nil {
			if err := models[i].WearHands(&models[which]); err != nil {
				return err
			}
		}
	}
	return nil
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
	glow.Shine(who.glows)
	rl.SetShaderValue(s.material.Shader, s.sun, []float32{who.sun}, rl.ShaderUniformFloat)
}

// scene draws the stage and the character on it, seen from a place, into
// whatever is being drawn into.
func (s *stage) scene(who shown, from, at [3]float32) {
	s.sceneThrough(who, lens(from, at))
}

// sceneThrough draws the stage and the character through a camera.
func (s *stage) sceneThrough(who shown, l rl.Camera3D) {
	rl.BeginMode3D(l)
	ground := who.ground
	if ground == nil {
		ground = func() { rl.DrawMesh(s.floor, s.material, rl.MatrixIdentity()) }
	}
	figures := func() {
		who.draw()
		if who.halos != nil {
			impact.DrawHalos(l, &s.soft, who.halos())
		}
	}
	drawStageLayers(ground, figures, who.shimmer,
		func() { fan(who.reach, who.arc, who.wide, who.hit) },
		func() {
			if who.extra != nil {
				who.extra(l)
			}
		})
	rl.EndMode3D()
}

// drawStageLayers keeps the playground in the game's world order: the
// opaque ground and regrowing parts, the figures with their halos, the mend shimmer and
// overlays, then ground shapes and the hit's decals and later effects.
func drawStageLayers(ground, figures, shimmer, shape, effects func()) {
	ground()
	figures()
	if shimmer != nil {
		shimmer()
	}
	shape()
	effects()
}

// lens is the camera the stage is seen through, from a place toward
// another.
func lens(from, at [3]float32) rl.Camera3D {
	return rl.Camera3D{
		Position:   rl.NewVector3(from[0], from[1], from[2]),
		Target:     rl.NewVector3(at[0], at[1], at[2]),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	}
}

func (s *stage) unload() {
	gpumesh.Free(&s.floor)
	s.soft.Unload()
	// The shadow's picture belongs to the figure package: it is taken out
	// of the material so that it is not unloaded with it.
	s.material.GetMap(rl.MapEmission).Texture = rl.Texture2D{}
	glow.Forget(s.material.Shader)
	rl.UnloadMaterial(s.material)
}

// bladeOf gives what reads the two ends of a held weapon from a pose, for
// a character at the middle of the stage facing +X (preview.blade), or
// nil when the hand holds nothing.
func bladeOf(m *figure.Model, main *figure.Item) func(p pose.Pose) (low, tip [3]float64, ok bool) {
	if m == nil || main == nil || m.Kind != nil {
		return nil
	}
	return func(p pose.Pose) (low, tip [3]float64, ok bool) {
		f := figure.Figure{Model: m, Pose: p, Main: main}
		return f.BladeLine()
	}
}
