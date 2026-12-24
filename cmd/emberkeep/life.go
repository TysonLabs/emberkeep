package main

import (
	"flag"
	"fmt"
	"math"
	"sort"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/detail/dress"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Signs of life and light (#459, docs/life.md): smoke from the chimneys,
// flames on the torches, washing in the wind, blinds that come down at
// dusk, fireflies, hens and cats. internal/detail/dress/life*.go says what
// there is and where; this file draws it.
//
// Nothing here is in a chunk's mesh or a cell of detail. Each chunk of
// blocks has one small mesh (a patch), which the vertex shader moves by
// the time and the hour, so the processor does nothing for it from frame
// to frame. Smoke is one mesh drawn once a chimney. The animals are parts,
// each drawn with its own place.

// lifeOn is the -life flag, and lifeAt -life-at: the seconds the motion is
// held at, for pictures; below 0 it runs.
var (
	lifeOn = flag.String("life", "on", "draw the signs of life (#459: smoke, flames, washing, blinds, fireflies, hens and cats): on or off")
	lifeAt = flag.Float64("life-at", -1, "hold the motion of the signs of life at this many seconds, for pictures you compare; below 0 it runs")
)

const lifeVertexShader = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec2 vertexTexCoord;
in vec2 vertexTexCoord2;
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
uniform float t;
uniform float hour;
uniform float puff;
uniform float calm; // 1: reduced motion
out vec4 col;
out float glow;
out float heat;
out float depth;
out vec3 place;
float since(float a, float b) { return mod(a - b + 48.0, 24.0); }
// The gust is one field for everything: it comes from the west.
float gust(vec3 p) {
    if (calm > 0.5) return 0.35;
    float a = t * 2.6 - p.x * 0.11 - p.z * 0.05;
    return 0.55 + 0.30 * sin(a * 0.37) + 0.15 * sin(a);
}
void main() {
    int kind = int(vertexTexCoord.x + 0.5);
    float ph = vertexTexCoord.y, amt = vertexTexCoord2.x;
    vec3 c = vertexPosition, o = vertexNormal;
    vec3 w = (matModel * vec4(c, 1.0)).xyz;
    float near = 0.0;
    float run = t * (calm > 0.5 ? 0.33 : 1.0);
    heat = -1.0;
    if (kind == 1 || kind == 2) {
        float s = amt * amt * (0.9 * gust(w) + (calm > 0.5 ? 0.0 : 0.12 * sin(t * 3.1 + ph * 6.28 + c.y * 2.0)));
        if (kind == 1) c.z += s; else c.x += s;
    } else if (kind == 3) {
        float k = fract(t / 9.0 + ph);
        float s = min(1.0, k * 5.0) * (0.8 + 2.3 * k) * (1.0 - smoothstep(0.55, 1.0, k)) * puff;
        float g = gust(w);
        c += vec3(k * k * 9.0 * g + 0.25 * sin(t * 0.7 + ph * 20.0) * k, 11.0 * k, k * k * 3.6 * g);
        o *= s;
    } else if (kind == 4) {
        float spark = vertexTexCoord2.y > 1.5 ? 1.0 : 0.0;
        float n = run / (0.75 + 0.35 * amt) + ph;
        float k = fract(n);
        float r = fract(sin(floor(n) * 12.9 + ph * 78.2) * 437.5);
        c += vec3(0.10 * sin(run * 5.0 + r * 6.28) * k + 0.10 * gust(w) * k * k,
            (0.35 + 0.65 * r) * 0.62 * k * (1.0 + spark), 0.10 * cos(run * 4.3 + r * 6.28) * k) * amt * 1.7;
        o = sign(o) * 0.095 * amt * mix(1.0, 0.35, spark) * (1.0 - k * k) * vec3(1.0, 1.25, 1.0);
        heat = k;
    } else if (kind == 5 || kind == 6) {
        // Shut away until dusk, and once the blind is down.
        float until = (vertexTexCoord2.y - 2.0) * 24.0;
        float there = since(hour, 18.5) < since(until, 18.5) && calm < 0.5 ? 1.0 : 0.0;
        float go = ph < 0.0 ? 0.04 * sin(t * 0.5) : (amt + 0.36) * clamp(1.6 * sin(t * 0.45 + ph * 6.28), -1.0, 1.0);
        if (kind == 5) o.x = clamp(o.x + go, -amt, amt) * there; else o.z = clamp(o.z + go, -amt, amt) * there;
        near = 0.0002;
    } else if (kind == 7 || kind == 11) {
        float gone = since(hour, ph * 24.0), whole = since(amt * 24.0, ph * 24.0);
        float d = gone < whole ? min(gone / 0.15, 1.0) : max(1.0 - (gone - whole) / 0.15, 0.0);
        if (kind == 7) o.y *= d; else o.y = d > 0.0 ? o.y + 1.75 * (1.0 - d) : 0.0;
        near = kind == 7 ? 0.0003 : 0.0004;
    } else if (kind == 8) {
        float a = run * (2.6 + 1.6 * ph) + ph * 60.0, r = 0.6 + 0.5 * ph;
        c += vec3(r * cos(a), 0.15 * sin(run * 3.0 + ph * 40.0), r * sin(a * 0.93));
        o *= smoothstep(6.5, 7.0, hour) * (1.0 - smoothstep(18.0, 18.5, hour));
    } else if (kind == 9) {
        float a = run * (0.35 + 0.2 * ph) + ph * 90.0;
        c += vec3(0.8 * sin(a) + 0.2 * sin(a * 2.7), 0.45 * sin(a * 1.3 + 2.0), 0.8 * cos(a * 0.8 + ph * 7.0));
        float night = hour > 12.0 ? smoothstep(18.6, 20.0, hour) : 1.0 - smoothstep(4.0, 5.0, hour);
        o *= night * smoothstep(-0.35, 0.5, sin(run * (0.8 + 0.5 * ph) + ph * 50.0));
    } else if (kind == 10) {
        float a = run * (3.0 + 2.0 * ph) + ph * 60.0, r = 0.45 + 0.15 * sin(run * 1.3 + ph * 30.0);
        c += vec3(r * cos(a), 0.25 * sin(run * 2.1 + ph * 20.0), r * sin(a));
        float night = hour > 12.0 ? smoothstep(18.6, 20.0, hour) : 1.0 - smoothstep(4.0, 5.0, hour);
        o *= night * vec3(1.0, 1.0, 0.45 + 0.55 * abs(sin(run * 11.0 + ph * 9.0)));
    }
    vec4 p = matModel * vec4(c + o, 1.0);
    place = p.xyz;
    gl_Position = mvp * vec4(c + o, 1.0);
    depth = gl_Position.w;
    gl_Position.z -= near * gl_Position.w;
    col = vertexColor;
    glow = vertexTexCoord2.y;
}
`

const lifeFragmentShader = `#version 330
in vec4 col;
in float glow;
in float heat;
in float depth;
in vec3 place;
uniform vec4 colDiffuse; // the hour's light
uniform vec3 lampCol;
uniform vec3 fogCol;
uniform vec3 fogRange;
uniform float t;
uniform float calm;
out vec4 finalColor;
void main() {
    vec3 q = col.rgb;
    if (heat >= 0.0) {
        q = heat < 0.35 ? mix(vec3(1.0, 0.86, 0.45), vec3(1.0, 0.62, 0.22), heat / 0.35)
                        : mix(vec3(1.0, 0.62, 0.22), vec3(0.86, 0.27, 0.10), (heat - 0.35) / 0.65);
    }
    if (glow < 0.5) {
        // The lamps breathe a little, as one over a few blocks.
        float h = dot(place, vec3(0.135, 0.075, 0.165));
        float f = calm > 0.5 ? 1.0 : 1.0 + 0.06 * (0.6 * sin(t * 6.1 + h) + 0.4 * sin(t * 9.7 - h * 1.7));
        q *= min(colDiffuse.rgb + lampCol * col.a * f, vec3(1.0));
    }
    float fog = clamp((depth - fogRange.x) / (fogRange.y - fogRange.x), 0.0, 1.0) * fogRange.z;
    finalColor = vec4(mix(q, fogCol, fog), 1.0);
}
`

// lifePatch is one chunk's patch on the card. A patch with no vertices is
// kept too, so that it is not made again every frame.
type lifePatch struct {
	mesh   rl.Mesh
	quads  int
	smokes []dress.LifePuffs
	glows  []dress.LifeGlow
	stale  bool // the blocks beside it changed: it is made again when its turn comes
}

// lifePet is what this client remembers of one animal from frame to frame.
type lifePet struct {
	known  bool
	yaw    float64    // eased towards the clock's
	off    [2]float64 // how far a hen has stepped away from a keeper
	head   float64    // a cat's head, turned to a keeper
	still  float64    // seconds a keeper has stood by it
	cell   [3]int     // the block its light was found for
	lit    bool
	top    [3]uint8
	lamp   float32
	litFor int
}

// lifeView draws the signs of life. A nil one draws nothing.
type lifeView struct {
	life    *dress.Life
	w       *world.World
	lib     *detail.Library
	quality detail.Quality
	mat     rl.Material
	loc     map[string]int32
	smoke   rl.Mesh
	parts   map[string]rl.Mesh
	partsN  map[string]int
	patches map[[3]int]*lifePatch
	// edited are the chunks whose patch an edit took since the last frame:
	// they are made again in this one, whatever the budget (forget).
	edited map[[3]int]bool
	// work is the frame's shared budget (framework.go), and waiting says
	// the last frame left patches for the next.
	work    *frameWork
	waiting bool
	lamps   map[[3]int]mesh.Lamps // for the animals
	pets    []lifePet
	animals []dress.LifeAnimal
	version int

	on, land bool
	hour     float64
	clock    dress.LifeClock
	keeper   [3]float64
	speed    float64
	near     bool // the keeper is on foot
	dt, t    float64
	calm     bool
	grows    func(x, z int) bool

	quads, calls int // drawn in the last frame, for F3 and the bench
	slowest      time.Duration
}

// newLife makes the view for a land. It gives nil, and nothing is drawn,
// with -life off or when the shader does not compile. The window must be
// open.
func newLife(w *world.World, l worldgen.Land, grows func(x, z int) bool) *lifeView {
	if *lifeOn == "off" {
		return nil
	}
	lib, err := detail.ShippedPieces()
	if err != nil {
		glog.Printf("the signs of life are off: %v", err)
		return nil
	}
	shader := rl.LoadShaderFromMemory(lifeVertexShader, lifeFragmentShader)
	if shaderLoadFailed(shader.ID, rl.GetShaderIdDefault()) {
		glog.Printf("the signs of life are off: their shader did not compile")
		return nil
	}
	v := &lifeView{w: w, lib: lib, grows: grows, loc: map[string]int32{}, patches: map[[3]int]*lifePatch{}, edited: map[[3]int]bool{}, parts: map[string]rl.Mesh{}, partsN: map[string]int{}, lamps: map[[3]int]mesh.Lamps{}}
	v.mat = rl.LoadMaterialDefault()
	v.mat.Shader = shader
	for _, name := range []string{"t", "hour", "puff", "calm", "lampCol", "fogCol", "fogRange"} {
		v.loc[name] = rl.GetShaderLocation(shader, name)
	}
	_, _, lamp, _ := mesh.LightCode()
	rl.SetShaderValue(shader, v.loc["lampCol"], lamp[:], rl.ShaderUniformVec3)
	v.smoke = lifeUpload(dress.LifeSmokeBuf())
	for _, name := range dress.LifePieces() {
		b := &dress.LifeBuf{}
		b.LifePiece(lib.Piece(name), [3]float32{}, 0, [3]uint8{255, 255, 255}, 0)
		v.partsN[name] = b.Quads()
		v.parts[name] = lifeUpload(b)
	}
	v.enter(l, true)
	return v
}

// enter takes up a world: the land and its Keep, or, when land is false,
// another world, where only fire is left.
func (v *lifeView) enter(l worldgen.Land, land bool) {
	if v == nil {
		return
	}
	v.clear()
	var site *detail.Site
	if land {
		site = lifeSite(l)
	}
	v.life = dress.LifeNew(site, v.lib)
}

// lifeSite gives the land's Keep, or nil: as detailInputs has it.
func lifeSite(l worldgen.Land) *detail.Site {
	if _, _, _, _, ok := l.KeepFar(); !ok {
		return nil
	}
	x, y, z := l.KeepOrigin()
	return &detail.Site{Plan: keep.MustShipped(), X: x, Y: y, Z: z}
}

func lifeUpload(b *dress.LifeBuf) rl.Mesh {
	if b.Quads() == 0 {
		return rl.Mesh{}
	}
	m := rl.Mesh{VertexCount: int32(len(b.Pos) / 3), TriangleCount: int32(len(b.Pos) / 9), Vertices: &b.Pos[0], Normals: &b.Nor[0], Texcoords: &b.UV[0], Texcoords2: &b.UV2[0], Colors: &b.Col[0]}
	cardUpload(&m)
	return m
}

// update takes the moment: call it once a frame, before draw.
func (v *lifeView) update(g *game, ready bool, dt float64) {
	if v == nil {
		return
	}
	if q := g.detailQuality(); q != v.quality {
		v.clear() // fewer flames, or more
		v.quality = q
	}
	v.on = ready && v.quality > detail.Off
	v.land = g.at.realm == proto.Land
	v.hour = g.hour()
	v.calm = g.settings.ReducedMotion
	v.dt = min(dt, 0.1)
	v.t = math.Mod(rl.GetTime(), 3600)
	if *lifeAt >= 0 {
		v.t = *lifeAt
	}
	v.clock = dress.LifeClockAt(v.hour, g.daySeconds())
	if fixedHour < 0 && g.day.Known() {
		v.clock = dress.LifeClock{T: g.day.Phase(g.now()) * g.daySeconds(), Day: g.daySeconds()}
	}
	v.keeper, v.near = g.player.Pos, !g.flying
	v.speed = math.Hypot(g.player.Vel[0], g.player.Vel[2])
}

// light gives the light over a block, with the lamps of its chunk found
// once for a patch.
func (v *lifeView) light(lamps map[[3]int]mesh.Lamps) dress.LifeLight {
	return func(x, y, z int) ([3]uint8, uint8) {
		return topLight(v.w, x, y, z), uint8(min(max(v.lampAt(lamps, x, y+1, z), 0), 1)*255 + 0.5)
	}
}

func (v *lifeView) lampAt(lamps map[[3]int]mesh.Lamps, x, y, z int) float32 {
	c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
	l, ok := lamps[c]
	if !ok {
		l = mesh.LampsNear(v.w, c[0], c[1], c[2])
		lamps[c] = l
	}
	return l.At(x, y, z)
}

// sculpt makes one patch from the world as it is.
func (v *lifeView) sculpt(c [3]int) {
	if old := v.patches[c]; old != nil {
		gpumesh.Free(&old.mesh)
	}
	began := time.Now()
	p := v.life.Patch(v.w, c, v.quality, v.light(map[[3]int]mesh.Lamps{}), v.grows)
	v.patches[c] = &lifePatch{mesh: lifeUpload(&p.LifeBuf), quads: p.Quads(), smokes: p.Smokes, glows: p.Glows}
	v.slowest = max(v.slowest, time.Since(began))
}

// forget is told the chunks whose blocks changed. Their own patches are
// made again at once, so what stood on a changed block is gone in the
// same frame; those beside and under them (a flue's top may be in the
// chunk over its fire) keep what they have until their turn comes.
func (v *lifeView) forget(chunks [][3]int) {
	if v == nil || v.w == nil {
		return
	}
	v.version++
	v.lamps = map[[3]int]mesh.Lamps{}
	for _, c := range chunks {
		for d := range 27 {
			n := [3]int{c[0] + d%3 - 1, c[1] + d/9 - 1, c[2] + d/3%3 - 1}
			p := v.patches[n]
			if p == nil {
				continue
			}
			if d != 13 {
				p.stale = true
				continue
			}
			gpumesh.Free(&p.mesh)
			delete(v.patches, n)
			v.edited[n] = true
		}
	}
}

// lifeAway is how far a point is from a chunk's box.
func lifeAway(c [3]int, eye [3]float64) float64 {
	sum := 0.0
	for a := range c {
		lo := float64(c[a] * world.ChunkSize)
		d := max(lo-eye[a], eye[a]-lo-world.ChunkSize, 0)
		sum += d * d
	}
	return math.Sqrt(sum)
}

// tend makes the patches that are wanted and frees the far ones. One that
// is missing beside the eye is made at once; of the others one a frame.
func (v *lifeView) tend(eye [3]float64, reach int) {
	for c, p := range v.patches {
		if lifeAway(c, eye) > float64(reach)+16 {
			gpumesh.Free(&p.mesh)
			delete(v.patches, c)
		}
	}
	type want struct {
		c [3]int
		d float64
	}
	var list []want
	n := world.ChunkSize
	at := [3]int{int(eye[0]) / n, int(eye[1]) / n, int(eye[2]) / n}
	r := reach/n + 1
	for y := max(at[1]-r, 0); y <= min(at[1]+r, world.WorldChunksY-1); y++ {
		for z := max(at[2]-r, 0); z <= min(at[2]+r, world.WorldChunksZ-1); z++ {
			for x := max(at[0]-r, 0); x <= min(at[0]+r, world.WorldChunksX-1); x++ {
				c := [3]int{x, y, z}
				p := v.patches[c]
				if p != nil && !p.stale {
					continue
				}
				d := lifeAway(c, eye)
				if d > float64(reach) {
					continue
				}
				if p != nil {
					d += 1000 // it has something to show: missing ones first
				}
				list = append(list, want{c, d})
			}
		}
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].d != list[j].d {
			return list[i].d < list[j].d
		}
		a, b := list[i].c, list[j].c
		return a[0] < b[0] || a[0] == b[0] && (a[1] < b[1] || a[1] == b[1] && a[2] < b[2])
	})
	v.waiting = false
	for i, w := range list {
		// A picture held at a moment has everything in its first frame.
		if w.d > 0 && *lifeAt < 0 && !v.edited[w.c] && (i > 0 || !v.work.may(workLife)) {
			v.waiting = true
			continue // an edited one may come later in the list
		}
		began := time.Now()
		v.sculpt(w.c)
		v.work.did1(workLife, began)
	}
	v.edited = map[[3]int]bool{}
}

func (v *lifeView) set(name string, f ...float32) {
	kind := rl.ShaderUniformFloat
	if len(f) == 3 {
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(v.mat.Shader, v.loc[name], f, kind)
}

// draw draws it all. Call it inside the 3D view, before the players and
// before anything that marks the ground.
func (v *lifeView) draw(s *scene, lens rl.Camera3D, eye, ahead [3]float64, aspect float64, f fog) {
	if v == nil {
		return
	}
	v.quads, v.calls = 0, 0
	if !v.on || s.look != lit {
		return
	}
	patch, figure, smoke, chimneys := dress.LifeReach(v.quality)
	v.tend(eye, patch)
	rl.DrawRenderBatchActive()
	calm := float32(0)
	if v.calm {
		calm = 1
	}
	v.set("t", float32(v.t))
	v.set("hour", float32(v.hour))
	v.set("puff", 1)
	v.set("calm", calm)
	v.set("fogCol", float32(f.color.R)/255, float32(f.color.G)/255, float32(f.color.B)/255)
	v.set("fogRange", f.start, f.end, f.most)
	sees := func(middle [3]float64, radius float64) bool {
		return view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, middle, radius)
	}
	diffuse := v.mat.GetMap(rl.MapDiffuse)
	diffuse.Color = colour(s.day.tint)
	const half = world.ChunkSize / 2
	var smokes []dress.LifePuffs
	var glows []dress.LifeGlow
	for c, p := range v.patches {
		if s.detailBlocked(c) {
			continue // the workshop with its top layers hidden: no flame on a hidden torch
		}
		if p.quads == 0 && len(p.smokes) == 0 && len(p.glows) == 0 || lifeAway(c, eye) > float64(patch) ||
			!sees([3]float64{float64(c[0]*world.ChunkSize + half), float64(c[1]*world.ChunkSize + half), float64(c[2]*world.ChunkSize + half)}, 30) {
			continue
		}
		smokes, glows = append(smokes, p.smokes...), append(glows, p.glows...)
		if p.quads > 0 {
			rl.DrawMesh(p.mesh, v.mat, identity)
			v.quads += p.quads
			v.calls++
		}
	}
	if v.land {
		smokes = append(smokes, v.life.Smokes(v.w, v.hour)...)
		v.drawAnimals(s, eye, sees, float64(figure))
	}
	v.drawSmokes(s, smokes, eye, sees, float64(smoke), chimneys)
	v.drawGlows(s, lens, glows, eye)
	s.drawn += v.quads
}

// drawSmokes draws the nearest smokes.
func (v *lifeView) drawSmokes(s *scene, list []dress.LifePuffs, eye [3]float64, sees func([3]float64, float64) bool, reach float64, most int) {
	away := func(p *dress.LifePuffs) float64 {
		return math.Hypot(math.Hypot(float64(p.At[0])-eye[0], float64(p.At[2])-eye[2]), float64(p.At[1])-eye[1])
	}
	sort.Slice(list, func(i, j int) bool {
		a, b := away(&list[i]), away(&list[j])
		return a < b || a == b && list[i].At[0] < list[j].At[0]
	})
	diffuse := v.mat.GetMap(rl.MapDiffuse)
	n := 0
	for i := range list {
		p := &list[i]
		size := float64(p.Scale)
		if n >= most || away(p) > reach {
			break
		}
		if !sees([3]float64{float64(p.At[0]) + 4*size, float64(p.At[1]) + 6*size, float64(p.At[2])}, 9*size) {
			continue
		}
		n++
		v.set("t", float32(v.t)+p.Phase)
		v.set("puff", p.Puff)
		diffuse.Color = colour([3]float32{s.day.tint[0] * p.Tint[0], s.day.tint[1] * p.Tint[1], s.day.tint[2] * p.Tint[2]})
		m := rl.MatrixMultiply(rl.MatrixScale(p.Scale, p.Scale, p.Scale), rl.MatrixTranslate(p.At[0], p.At[1], p.At[2]))
		rl.DrawMesh(v.smoke, v.mat, m)
		v.quads += int(v.smoke.TriangleCount) / 2
		v.calls++
	}
	v.set("t", float32(v.t))
	diffuse.Color = colour(s.day.tint)
}

// drawGlows lays a soft halo round the lights at night: fainter as the
// day comes, and gone in full light.
func (v *lifeView) drawGlows(s *scene, lens rl.Camera3D, list []dress.LifeGlow, eye [3]float64) {
	bright := (s.day.tint[0] + s.day.tint[1] + s.day.tint[2]) / 3
	night := min(max((0.8-bright)/0.4, 0), 1)
	if night <= 0 || len(list) == 0 || v.quality < detail.Medium {
		return
	}
	tex := s.glow()
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.BeginBlendMode(rl.BlendAdditive)
	for i := range list {
		g := &list[i]
		d := [3]float64{eye[0] - float64(g.At[0]), eye[1] - float64(g.At[1]), eye[2] - float64(g.At[2])}
		far := math.Sqrt(d[0]*d[0] + d[1]*d[1] + d[2]*d[2])
		if far < 0.1 {
			continue
		}
		breath := 1.0
		if !v.calm {
			h := float64(g.At[0])*0.9 + float64(g.At[2])*1.1
			breath = 1 + 0.06*(0.6*math.Sin(v.t*6.1+h)+0.4*math.Sin(v.t*9.7-h*1.7))
		}
		// A little towards the eye, so its own wall does not cut it; and
		// fading out where the patches end.
		k := min(0.6, far/2) / far
		at := rl.NewVector3(g.At[0]+float32(d[0]*k), g.At[1]+float32(d[1]*k), g.At[2]+float32(d[2]*k))
		reach, _, _, _ := dress.LifeReach(v.quality)
		fade := min(max((float64(reach)+20-far)/24, 0), 1) * min(far/3, 1)
		rl.DrawBillboard(lens, tex, at, g.Size, rl.Fade(rl.NewColor(255, 176, 84, 255), float32(0.6*float64(night)*breath*fade)))
	}
	rl.EndBlendMode()
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// drawAnimals draws the hens and the cats that are near.
func (v *lifeView) drawAnimals(s *scene, eye [3]float64, sees func([3]float64, float64) bool, reach float64) {
	v.animals = append(append(v.animals[:0], v.life.Hens(v.clock)...), v.life.Cats(v.clock)...)
	if len(v.pets) != len(v.animals) {
		v.pets = make([]lifePet, len(v.animals))
	}
	_, _, lampCol, _ := mesh.LightCode()
	diffuse := v.mat.GetMap(rl.MapDiffuse)
	for i := range v.animals {
		a, pet := &v.animals[i], &v.pets[i]
		if a.Pose == dress.LifeGone || math.Hypot(a.Pos[0]-eye[0], a.Pos[2]-eye[2]) > reach || math.Abs(a.Pos[1]-eye[1]) > reach {
			*pet = lifePet{}
			continue
		}
		shut := v.notice(a, pet)
		if !sees([3]float64{a.Pos[0], a.Pos[1] + 0.5, a.Pos[2]}, 1.2) {
			continue
		}
		cell := [3]int{int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[1] + 0.05)), int(math.Floor(a.Pos[2]))}
		if !pet.lit || pet.cell != cell || pet.litFor != v.version {
			pet.lit, pet.cell, pet.litFor = true, cell, v.version
			pet.top = topLight(v.w, cell[0], cell[1]-1, cell[2])
			pet.lamp = v.lampAt(v.lamps, cell[0], cell[1], cell[2])
		}
		var c [3]float32
		for k := range c {
			c[k] = float32(pet.top[k])/255*s.day.tint[k] + lampCol[k]*pet.lamp
		}
		diffuse.Color = colour(c)
		body := rl.MatrixMultiply(rl.MatrixRotateY(float32(pet.yaw)), rl.MatrixTranslate(float32(a.Pos[0]), float32(a.Pos[1]), float32(a.Pos[2])))
		for _, p := range dress.LifeFigure(a, v.t, shut) {
			yaw := p.Yaw
			if p.HeadLike {
				yaw += pet.head
			}
			m := rl.MatrixMultiply(rl.MatrixScale(1, float32(p.Squash), 1), rl.MatrixRotateX(float32(p.Pitch)))
			m = rl.MatrixMultiply(m, rl.MatrixRotateY(float32(yaw)))
			m = rl.MatrixMultiply(m, rl.MatrixTranslate(float32(p.At[0]/16), float32(p.At[1]/16), float32(p.At[2]/16)))
			part := v.parts[p.Piece]
			if part.VertexCount == 0 {
				continue
			}
			rl.DrawMesh(part, v.mat, rl.MatrixMultiply(m, body))
			v.quads += v.partsN[p.Piece]
			v.calls++
		}
	}
	diffuse.Color = colour(s.day.tint)
}

// notice is what an animal does about the keeper: it is this client's
// alone, eased, and passes. A hen steps out of the way. A cat looks round,
// and at one who stands still beside it for three seconds it closes its
// eyes slowly and opens them: a cat's smile.
func (v *lifeView) notice(a *dress.LifeAnimal, pet *lifePet) (shut bool) {
	if !pet.known {
		pet.known, pet.yaw = true, a.Yaw
	}
	ease := 1 - math.Exp(-6*v.dt)
	pet.yaw += lifeTurnBy(pet.yaw, a.Yaw) * ease
	dx, dz := a.Pos[0]-v.keeper[0], a.Pos[2]-v.keeper[2]
	far := math.Hypot(dx, dz)
	if !v.near || math.Abs(a.Pos[1]-v.keeper[1]) > 4 {
		far = math.Inf(1)
	}
	if a.Kind != "cat" {
		if a.Pose == dress.LifeLoaf {
			return false // asleep
		}
		afraid, step := 3.5, 1.6
		if v.speed > 11 {
			afraid, step = 7, 3
		}
		var to [2]float64
		if far < afraid && far > 0.01 {
			k := step * (1 - far/afraid) / far
			to = [2]float64{dx * k, dz * k}
		}
		slow := 1 - math.Exp(-3*v.dt)
		was := pet.off
		for i, at := range [2]float64{a.Pos[0], a.Pos[2]} {
			pet.off[i] += (to[i] - pet.off[i]) * slow
			if lo, hi := min(a.Lo[i], at), max(a.Hi[i], at); at+pet.off[i] < lo || at+pet.off[i] > hi {
				pet.off[i] = min(max(at+pet.off[i], lo), hi) - at
			}
		}
		if moved := math.Hypot(pet.off[0]-was[0], pet.off[1]-was[1]); v.dt > 0 && moved/v.dt > 0.3 {
			a.Pose, a.Peck = dress.LifeWalk, 0
			a.Step = v.t * 14
		}
		a.Pos[0] += pet.off[0]
		a.Pos[2] += pet.off[1]
		return false
	}
	want := 0.0
	if a.Pose == dress.LifeSit && far < 6 {
		want = min(max(lifeTurnBy(pet.yaw, math.Atan2(-dx, -dz)), -1.2), 1.2)
	}
	pet.head += (want - pet.head) * (1 - math.Exp(-4*v.dt))
	if far < 2.5 && v.speed < 0.2 {
		pet.still += v.dt
	} else {
		pet.still = 0
	}
	return pet.still > 3 && math.Mod(pet.still-3, 6) < 1.1
}

// lifeTurnBy gives the shorter way round from one heading to another.
func lifeTurnBy(from, to float64) float64 {
	return math.Remainder(to-from, 2*math.Pi)
}

// clear frees every patch.
func (v *lifeView) clear() {
	for c, p := range v.patches {
		gpumesh.Free(&p.mesh)
		delete(v.patches, c)
	}
	v.lamps = map[[3]int]mesh.Lamps{}
	v.pets = nil
	v.version++
}

// held is how many quads the patches hold on the card.
func (v *lifeView) held() (quads, patches int) {
	if v == nil {
		return 0, 0
	}
	for _, p := range v.patches {
		if p.quads > 0 {
			quads += p.quads
			patches++
		}
	}
	return quads, patches
}

// flicker gives the block shader's lifeT: the seconds the lamps
// breathe by, or below 0 for no flicker.
func (v *lifeView) flicker() float32 {
	if v == nil || !v.on || v.calm {
		return -1
	}
	return float32(v.t)
}

// unload frees everything.
func (v *lifeView) unload() {
	if v == nil {
		return
	}
	v.clear()
	gpumesh.Free(&v.smoke)
	for name, m := range v.parts {
		gpumesh.Free(&m)
		delete(v.parts, name)
	}
	rl.UnloadShader(v.mat.Shader)
}

// report is the bench's line.
func (v *lifeView) report() string {
	held, patches := v.held()
	if v == nil {
		return "signs of life: off\n"
	}
	return fmt.Sprintf("signs of life: %d quads in %d draw calls in the last frame, %d quads held in %d patches, the slowest patch made in %.2f ms\n", v.quads, v.calls, held, patches, float64(v.slowest.Microseconds())/1000)
}
