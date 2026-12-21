package main

import (
	"errors"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/buildfx"
	"github.com/TysonLabs/emberkeep/cmd/internal/carving"
	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The carved ground (issue #203, spec vfx_destruction_v1.md section 12):
// with -carved N the stage's floor is real blocks of the -material,
// carved by the game's own rules (internal/carve, data/effects/carve.json)
// as N hits of the movement shown left it, and carved again by the hit
// itself when it lands. -vfx regrow shows that ground growing back as the
// game shows it (cmd/internal/carving). -carve-depth colours each carved
// column by its depth. The stage is open sand: nothing is protected, so a
// slam's whole footprint shows. -protected protects the dummy's place as
// the training grounds protect their target, and colours the blocks that
// never carve. See "Carved ground" in docs/playground.md.

// carvedSpec is what the options ask of the carved ground. The zero value
// shows the flat stage.
type carvedSpec struct {
	on        bool
	prior     int  // hits that carved the spot before the movement starts
	regrow    bool // the prior hits' carves grow back from the start
	depth     bool // colour each carved column by its depth
	protected bool // colour the blocks that never carve
	place     bool // a Build Mode place pops in on the ground (-vfx build-place, #280)
	// placeWhole shows the place whole from the start: Reduced motion has
	// no pop.
	placeWhole bool
}

// mostPrior is the most -carved takes: past two layers nothing more goes.
const mostPrior = 20

// carvedOrigin is the block under the middle of the stage, where the
// character stands: the stage's (0, 0, 0) is the middle of its top.
var carvedOrigin = [3]int{96, 8, 96}

// carvedReach is how far the carved ground reaches from the middle, in
// blocks: as far as the stage.
const carvedReach = stageSide / 2

// toStage is what is added to a place in the world to put it on the stage.
var toStage = [3]float32{-float32(carvedOrigin[0]) - 0.5, -float32(carvedOrigin[1]) - 1, -float32(carvedOrigin[2]) - 0.5}

// carveSource is how the movement shown carves: the hit, and when it
// lands, in seconds from the movement's start. A move that grows (the
// Cinderhound's furrow) lands in steps, one time each; any other at one
// time.
type carveSource struct {
	hit carve.Hit
	at  []float64
}

// step gives the hit of step i (from 0).
func (s carveSource) step(i int) carve.Hit {
	h := s.hit
	if len(s.at) >= 2 {
		h.Step, h.Steps = i+1, len(s.at)
	}
	return h
}

// landed gives how many steps have landed at t seconds into the movement.
func (s carveSource) landed(t float64) int {
	n := 0
	for n < len(s.at) && t >= s.at[n] {
		n++
	}
	return n
}

// carveOf works out how a movement carves, as the server carves it: the
// character's swing and slam from the middle of the stage, facing +X; the
// Sproutling's landing and the Cinderhound's skid where their attacks
// end. ok is false for a movement that does not carve.
func carveOf(kind *creature.Kind, motion string) (carveSource, bool) {
	feet := [3]float64{float64(carvedOrigin[0]) + 0.5, float64(carvedOrigin[1] + 1), float64(carvedOrigin[2]) + 0.5}
	if kind != nil {
		a := kind.Attack
		if a == nil || motion != "attack" {
			return carveSource{}, false
		}
		h := carve.Hit{Origin: feet}
		switch a.ID {
		case proto.SeedlingHop:
			h.Move = carve.SproutlingLand
			h.Origin[0] += leapOf(a)
		case proto.EmberLunge:
			h.Move = carve.CinderhoundSkid
			h.Travel = leapOf(a)
		default:
			return carveSource{}, false
		}
		// As the server does: once at the hit or at the travel's end, or
		// in steps from the hit for a furrow that grows.
		rest := a.WindUp
		if a.Form != combat.Circle && len(a.Path) > 0 {
			rest = max(a.WindUp, a.Path[len(a.Path)-1].At)
		}
		return carveSource{hit: h, at: carve.Tuned().Times(h.Move, a.WindUp, rest)}, true
	}
	m, ok := pose.Motions[motion]
	if !ok || m.Act == nil {
		return carveSource{}, false
	}
	h := carve.Hit{Origin: feet, BlowLength: reachOf(m.Act), BlowWidth: m.Act.Wide}
	switch m.Act {
	case pose.Slam:
		h.Move = carve.Slam
	case pose.Slash:
		h.Move = carve.Swing
	default:
		return carveSource{}, false
	}
	return carveSource{hit: h, at: []float64{m.Act.HitTime()}}, true
}

// carvedWorlds lays the stage's floor as blocks of a material and carves
// it: stages[0] is the ground as prior hits of src left it, and each next
// stage the same with one more step of the movement's own hit; the last
// has the whole hit. ground is the carving, which says which blocks are
// protected: with guard, the dummy's place, as in the training grounds;
// none without.
func carvedWorlds(block world.BlockID, src carveSource, prior int, seed uint32, guard bool) (stages []*world.World, ground *carve.Ground) {
	lay := func() *world.World {
		w := new(world.World)
		for x := -carvedReach; x < carvedReach; x++ {
			for z := -carvedReach; z < carvedReach; z++ {
				w.Set(carvedOrigin[0]+x, carvedOrigin[1], carvedOrigin[2]+z, block)
			}
		}
		return w
	}
	r := carve.Tuned()
	dummy := [2]float64{float64(carvedOrigin[0]) + 0.5 + dummyAt[0], float64(carvedOrigin[2]) + 0.5 + dummyAt[2]}
	far := [2]float64{-1000, -1000}
	spots := carve.Spots{Arrival: far, Target: far}
	if guard {
		spots.Target = dummy
	}
	steps := max(1, len(src.at))
	// carveIn carves the prior hits, whole, then the first n steps of the
	// movement's own hit.
	carveIn := func(w *world.World, n int) *carve.Ground {
		g := carve.NewGround(r, r.Grounds, proto.Grounds, w, spots, nil)
		for i := 0; i <= prior; i++ {
			for k := 0; k < steps && (i < prior || k < n); k++ {
				// Hits 2 s apart, so the budget never refuses one.
				g.Carve(float64(i)*2+float64(k)*0.1, src.step(k), seed+uint32(i))
			}
		}
		return g
	}
	stages = make([]*world.World, steps+1)
	for n := range stages {
		stages[n] = lay()
		if g := carveIn(stages[n], n); n == 0 {
			ground = g
		}
	}
	return stages, ground
}

// carvedBlocks gives the blocks of the floor a world has carved.
func carvedBlocks(w *world.World) [][3]int {
	var out [][3]int
	for x := -carvedReach; x < carvedReach; x++ {
		for z := -carvedReach; z < carvedReach; z++ {
			b := [3]int{carvedOrigin[0] + x, carvedOrigin[1], carvedOrigin[2] + z}
			if top, _ := w.TopLayers(b[0], b[1], b[2]); top != 0 {
				out = append(out, b)
			}
		}
	}
	return out
}

// carvedChunks are the chunks the stage's floor is in.
func carvedChunks() [][3]int {
	var out [][3]int
	lo := [2]int{carvedOrigin[0] - carvedReach, carvedOrigin[2] - carvedReach}
	hi := [2]int{carvedOrigin[0] + carvedReach - 1, carvedOrigin[2] + carvedReach - 1}
	for cx := lo[0] / world.ChunkSize; cx <= hi[0]/world.ChunkSize; cx++ {
		for cz := lo[1] / world.ChunkSize; cz <= hi[1]/world.ChunkSize; cz++ {
			out = append(out, [3]int{cx, carvedOrigin[1] / world.ChunkSize, cz})
		}
	}
	return out
}

// Colours of the overlays: one layer gone, two, and a protected block.
var (
	depthOne  = [4]uint8{0xF2, 0xC1, 0x4E, 150}
	depthTwo  = [4]uint8{0xE0, 0x53, 0x3D, 170}
	protected = [4]uint8{0x58, 0xC4, 0xFF, 110}
)

// overlayLift is how far above the ground the overlays lie, in blocks.
const overlayLift = 0.006

// depthOverlay gives the carve-depth overlay of a world's floor, on the
// stage: a square over each carved column, at its floor, coloured by how
// many layers it lost.
func depthOverlay(w *world.World) *mesh.Mesh {
	m := new(mesh.Mesh)
	for _, b := range carvedBlocks(w) {
		top, second := w.TopLayers(b[0], b[1], b[2])
		for c := 0; c < world.Parts*world.Parts; c++ {
			bit := uint64(1) << c
			if top&bit == 0 {
				continue
			}
			colour, y := depthOne, float32(world.Parts-1)/world.Parts
			if second&bit != 0 {
				colour, y = depthTwo, float32(world.Parts-2)/world.Parts
			}
			x0 := float32(b[0]) + float32(c%world.Parts)/world.Parts
			z0 := float32(b[2]) + float32(c/world.Parts)/world.Parts
			flatQuad(m, x0, z0, x0+1.0/world.Parts, z0+1.0/world.Parts, float32(b[1])+y+overlayLift, colour)
		}
	}
	return m
}

// protectedOverlay gives the protected-cell overlay: a square over the top
// of each block of the floor the ground never carves.
func protectedOverlay(g *carve.Ground) *mesh.Mesh {
	m := new(mesh.Mesh)
	for x := -carvedReach; x < carvedReach; x++ {
		for z := -carvedReach; z < carvedReach; z++ {
			b := [3]int{carvedOrigin[0] + x, carvedOrigin[1], carvedOrigin[2] + z}
			if g.Protected(b[0], b[1], b[2]) {
				flatQuad(m, float32(b[0]), float32(b[2]), float32(b[0]+1), float32(b[2]+1), float32(b[1]+1)+overlayLift, protected)
			}
		}
	}
	return m
}

// flatQuad adds a square facing up, in world blocks, to a mesh of
// untextured triangles.
func flatQuad(m *mesh.Mesh, x0, z0, x1, z1, y float32, c [4]uint8) {
	for _, p := range [6][2]float32{{x0, z1}, {x1, z1}, {x1, z0}, {x0, z1}, {x1, z0}, {x0, z0}} {
		m.Positions = append(m.Positions, p[0], y, p[1])
		m.UVs = append(m.UVs, 0, 0)
		m.Normals = append(m.Normals, 0, 1, 0)
		m.Colors = append(m.Colors, c[0], c[1], c[2], c[3])
	}
}

// regrowLoop is how long -vfx regrow takes in the window before it plays
// again: the growing, then a moment whole.
func regrowLoop() float64 { return carve.Tuned().Regrow.GrowMs/1000 + 0.6 }

// checkCarved checks what -carved and the overlays ask for against the
// movement shown.
func checkCarved(spec carvedSpec, kind *creature.Kind, motion string) (carveSource, error) {
	if !spec.on {
		return carveSource{}, nil
	}
	if spec.prior < 0 || spec.prior > mostPrior {
		return carveSource{}, fmt.Errorf("-carved %d: from 0 to %d hits", spec.prior, mostPrior)
	}
	if spec.place {
		// A place carves nothing: the ground stays flat (as -carved 0).
		return carveSource{at: []float64{math.Inf(1)}}, nil
	}
	if spec.regrow {
		if spec.prior < 1 {
			return carveSource{}, errors.New("-vfx regrow shows carved ground growing back: -carved is at least 1")
		}
		// The ground grows back from what slams left.
		src, _ := carveOf(nil, "slam")
		src.at = []float64{math.Inf(1)}
		return src, nil
	}
	src, ok := carveOf(kind, motion)
	if !ok {
		return carveSource{}, errors.New("-carved shows the ground a movement carves: the swing (slash), the slam, the Sproutling's or the Cinderhound's attack")
	}
	return src, nil
}

// carvedGround is the stage's floor as carved blocks, on the graphics
// card. The window must be open to make one.
type carvedGround struct {
	spec   carvedSpec
	src    carveSource
	floors []groundMeshes // before the movement's hit, then after each of its steps
	whole  groundMeshes   // with -vfx regrow: grown back
	regrow carving.Regrow
	depth  []*mesh.Mesh // the carve-depth overlay of each of floors
	guard  *mesh.Mesh   // the protected-cell overlay

	atlas    rl.Texture2D
	tint     carving.Tint // paints the atlas again when -data changes the tints
	material rl.Material
	sun      int32
	model    int32
	overlay  carving.Overlay
	shimmer  *mesh.Mesh // the current frame's mend shimmer, drawn after the figures
	// pop is the Build Mode place popping in (-vfx build-place, #280),
	// drawn through popOverlay; nil without.
	pop        *buildfx.Pops
	popOverlay carving.Overlay
}

// groundMeshes are the chunk meshes of the floor at one moment.
type groundMeshes []struct {
	gpu rl.Mesh
	at  rl.Matrix
}

const carvedVertexShader = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 fragWorld;
out vec2 fragTexCoord;
out vec4 fragColor;
void main() {
    fragWorld = (matModel * vec4(vertexPosition, 1.0)).xyz;
    fragTexCoord = vertexTexCoord;
    fragColor = vertexColor;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}`

// The blocks lit as the game's mesh lit them, with the character's shadow
// and a hit's flash of light, as on the flat stage.
const carvedFragmentShader = `#version 330
in vec3 fragWorld;
in vec2 fragTexCoord;
in vec4 fragColor;
uniform sampler2D texture0;
uniform float sun; // how much of the sun reaches the stage, from 0 to 1
out vec4 finalColor;
// SHADOW
// GLOW
void main() {
    vec3 c = texture(texture0, fragTexCoord).rgb * fragColor.rgb;
    float shade = max(figureShade(fragWorld) * shadowTint.a, 1.0 - sun);
    c = mix(c, c * shadowTint.rgb, shade);
    c = glowLit(fragWorld, c);
    finalColor = vec4(c, 1.0);
}`

// newCarvedGround carves the floor and puts it on the graphics card.
func newCarvedGround(spec carvedSpec, src carveSource, block world.BlockID, seed uint32) (*carvedGround, error) {
	shader := rl.LoadShaderFromMemory(carvedVertexShader, glow.With(figure.WithShadow(carvedFragmentShader)))
	plain := rl.LoadMaterialDefault()
	if shader.ID == 0 || shader.ID == plain.Shader.ID {
		rl.UnloadMaterial(plain)
		return nil, errors.New("the graphics card could not build the carved ground's shader")
	}
	painted, tint := carving.Atlas()
	img := rl.NewImageFromImage(painted)
	tex := rl.LoadTextureFromImage(img)
	rl.UnloadImage(img)
	c := &carvedGround{spec: spec, src: src, atlas: tex, tint: tint, material: plain}
	c.material.Shader = shader
	c.material.GetMap(rl.MapDiffuse).Texture = tex
	c.sun = rl.GetShaderLocation(shader, "sun")
	figure.UseShadow(&c.material)
	glow.Use(shader)

	stages, ground := carvedWorlds(block, src, spec.prior, seed, spec.protected)
	for _, w := range stages {
		c.floors = append(c.floors, upGround(w))
		c.depth = append(c.depth, depthOverlay(w))
	}
	if spec.regrow {
		w, _ := carvedWorlds(block, src, 0, seed, false)
		c.whole = upGround(w[0])
		c.regrow.Start(stages[0], carvedBlocks(stages[0]), 0, carving.LitLight(stages[0]))
	}
	c.guard = protectedOverlay(ground)
	if spec.place {
		w, _ := carvedWorlds(block, src, spec.prior, seed, false) // a world of its own to place on
		c.pop = placedPop(w[0], block, spec.placeWhole)
	}
	return c, nil
}

// upGround meshes the floor of a world as the game's lit look does, and
// puts it on the graphics card.
func upGround(w *world.World) groundMeshes {
	var out groundMeshes
	for _, ch := range carvedChunks() {
		m := mesh.BuildLit(w, ch[0], ch[1], ch[2]).Opaque
		if m.VertexCount() == 0 {
			continue
		}
		mesh.ToDay(&m) // the game's shader reads the light's parts; this one, plain colours
		gpu := rl.Mesh{VertexCount: int32(m.VertexCount()), TriangleCount: int32(m.VertexCount() / 3),
			Vertices: &m.Positions[0], Texcoords: &m.UVs[0], Colors: &m.Colors[0]}
		gpumesh.Upload(&gpu)
		at := rl.MatrixTranslate(float32(ch[0]*world.ChunkSize)+toStage[0], float32(ch[1]*world.ChunkSize)+toStage[1], float32(ch[2]*world.ChunkSize)+toStage[2])
		out = append(out, struct {
			gpu rl.Mesh
			at  rl.Matrix
		}{gpu, at})
	}
	return out
}

// drawGround draws the opaque floor as it is at t seconds into the
// movement, inside the 3D view, in place of the flat stage: before the hit
// lands, after it, or growing back. The see-through parts are left for
// drawShimmer, after the figures as in the game.
func (c *carvedGround) drawGround(t float64, sun float32) {
	rl.SetShaderValue(c.material.Shader, c.sun, []float32{sun}, rl.ShaderUniformFloat)
	c.tint.Keep(&c.atlas, nil)
	floor := c.floors[c.src.landed(t)]
	grown := c.spec.regrow && t >= carve.Tuned().Regrow.GrowMs/1000
	if grown {
		floor = c.whole
	}
	for _, m := range floor {
		rl.DrawMesh(m.gpu, c.material, m.at)
	}
	if c.pop != nil {
		// The place lands as the swing starts: its pop at the time into
		// this playing, whole after it.
		c.popOverlay.Show(c.pop.Geometry(t))
		c.popOverlay.Draw(c.material, rl.MatrixTranslate(toStage[0], toStage[1], toStage[2]))
	}
	// The rising parts draw with the floor's material, the see-through
	// squares over them; all are in world blocks, moved onto the stage.
	c.shimmer = nil
	if c.spec.regrow && !grown {
		var solid *mesh.Mesh
		solid, c.shimmer = c.regrow.Geometry(max(t, 0))
		c.overlay.Show(solid)
		c.overlay.Draw(c.material, rl.MatrixTranslate(toStage[0], toStage[1], toStage[2]))
	}
}

// drawShimmer draws the current frame's mend shimmer and diagnostic
// overlays after the figures and before the hit's decals.
func (c *carvedGround) drawShimmer(t float64) {
	grown := c.spec.regrow && t >= carve.Tuned().Regrow.GrowMs/1000
	rl.PushMatrix()
	rl.Translatef(toStage[0], toStage[1], toStage[2])
	if c.shimmer != nil {
		carving.DrawShimmer(c.shimmer)
	}
	if c.spec.depth && !grown {
		carving.DrawShimmer(c.depth[c.src.landed(t)])
	}
	if c.spec.protected {
		carving.DrawShimmer(c.guard)
	}
	rl.DrawRenderBatchActive()
	rl.PopMatrix()
}

// clock gives the time the carved ground shows. Regrow is a looping
// effect in sheets as well as in the window.
func (s carvedSpec) clock(t float64) float64 {
	if s.regrow {
		return math.Mod(t, regrowLoop())
	}
	return t
}

func (c *carvedGround) unload() {
	for _, f := range append(c.floors, c.whole) {
		for i := range f {
			gpumesh.Free(&f[i].gpu)
		}
	}
	c.overlay.Unload()
	c.popOverlay.Unload()
	c.material.GetMap(rl.MapEmission).Texture = rl.Texture2D{}
	glow.Forget(c.material.Shader)
	rl.UnloadMaterial(c.material) // also the atlas
}

// describe says what the carved ground shows, for a sheet's title.
func (s carvedSpec) describe() string {
	var out string
	switch {
	case s.regrow:
		out = fmt.Sprintf("growing back after %d %s", s.prior, plural(s.prior, "slam", "slams"))
	default:
		out = fmt.Sprintf("carved by %d %s before", s.prior, plural(s.prior, "hit", "hits"))
	}
	if s.depth {
		out += ", carve depth shown"
	}
	if s.protected {
		out += ", protected blocks shown"
	}
	return out
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// carvedClock gives the time into the movement the window's carved ground
// shows: the time into this playing of the clip, into a creature's
// attack, or into the loop of -vfx regrow.
func (v *viewer) carvedClock(act *pose.Action, since float64) float64 {
	switch {
	case v.fx.carved.regrow:
		return v.fx.carved.clock(v.clock)
	case v.beast.Kind != nil:
		if act == nil {
			return -1 // between attacks: as the ground was before
		}
		return since
	}
	_, into := v.clip.cycle(v.clock)
	return into
}

// carvedSurface gives where the stage's ground is for a movement's hit
// effects on the carved ground, after its hit: on the stage, with its top
// at 0. Nil with no carved ground, or for a movement that does not carve.
func (p preview) carvedSurface(m pose.Motion) func(x, y, z float64) (float64, bool) {
	if !p.carved.on || p.carved.regrow || m.Act == nil {
		return nil
	}
	var src carveSource
	var ok bool
	for name, mm := range pose.Motions {
		if mm.Act == m.Act {
			if src, ok = carveOf(nil, name); ok {
				break
			}
		}
	}
	if !ok {
		return nil
	}
	stages, _ := carvedWorlds(p.block, src, p.carved.prior, p.seed, p.carved.protected)
	after := stages[len(stages)-1]
	return func(x, y, z float64) (float64, bool) {
		// The stage's top is at 0; the carved world's at carvedOrigin.
		top, _, carved := carving.Floor(after, x-float64(toStage[0]), y-float64(toStage[1]), z-float64(toStage[2]))
		return top + float64(toStage[1]), carved
	}
}
