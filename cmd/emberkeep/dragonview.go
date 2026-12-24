package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/dragon"
	"github.com/TysonLabs/emberkeep/internal/view"
)

// The dragon and its egg (#473, docs/dragon.md), drawn from internal/dragon.
// They are only drawn: nothing collides with them here. The quest's scene
// makes a dragonView with newDragonView, moves it with update and draws it
// with draw, and unloads it when the scene closes.

const dragonVertexShader = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec2 vertexTexCoord; // the crease, and the light of its own
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 col;
out vec3 own;
out vec3 ownN;
out vec3 place;
out vec3 normal;
out vec2 crease;
out float depth;
void main() {
    col = vertexColor.rgb;
    own = vertexPosition;
    ownN = vertexNormal;
    place = (matModel * vec4(vertexPosition, 1.0)).xyz;
    normal = mat3(matModel) * vertexNormal;
    crease = vertexTexCoord;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
    depth = gl_Position.w;
}
`

const dragonFragmentShader = `#version 330
in vec3 col;
in vec3 own;
in vec3 ownN;
in vec3 place;
in vec3 normal;
in vec2 crease;
in float depth;
uniform vec3 light;  // the light of the room
uniform vec3 fire;   // where the Heartfire is
uniform float warm;  // and how bright
uniform float cubes; // a block
uniform float shine; // of what glows
uniform vec3 fogCol;
uniform vec3 fogRange;
out vec4 finalColor;
void main() {
    vec3 n = normalize(normal);
    vec3 f = abs(fract(own * cubes) - 0.5), w = fwidth(own * cubes);
    vec3 e = smoothstep(vec3(0.5) - w * 1.2, vec3(0.5), f) * (1.0 - abs(ownN)) * (1.0 - smoothstep(0.12, 0.45, w));
    vec3 base = col * (1.0 - 0.08 * max(e.x, max(e.y, e.z)));
    float soft = 0.58 + 0.42 * crease.x;
    vec3 c = light * (0.74 + 0.20 * n.y + 0.08 * abs(n.z)) * soft;
    vec3 to = fire - place;
    float far = length(to);
    c += vec3(1.0, 0.80, 0.48) * warm * max(dot(n, to / far), 0.0) * 1.25 / (1.0 + far * far / 90.0) * soft;
    c = mix(base * c, col * max(1.1, 1.1 * crease.y * shine), min(crease.y, 1.0) * min(shine, 1.0));
    float k = clamp((depth - fogRange.x) / max(fogRange.y - fogRange.x, 0.001), 0.0, 1.0) * fogRange.z;
    finalColor = vec4(mix(min(c, vec3(1.0)), fogCol, k), 1.0);
}
`

// dragonPart is one part's mesh on the graphics card.
type dragonPart struct {
	bone  int
	show  string
	cubes float32
	mesh  rl.Mesh
}

// dragonView is the dragon and the egg in one place.
type dragonView struct {
	// At is the floor in the middle of the curl. The face looks along Yaw,
	// a heading as a player's.
	At  [3]float64
	Yaw float64
	// Light is the room's on them, and Fire how bright the Heartfire is.
	Light [3]float32
	Fire  float32

	dragon *dragon.Dragon
	egg    *dragon.Egg

	made       chan [2][]dragon.Part
	wait       [2][]dragon.Part // still to go to the graphics card
	parts      [2][]dragonPart
	mat        rl.Material
	loc        map[string]int32
	begun, bad bool
	drawn      int // the frames it was drawn in, all of it
}

// newDragonView puts the dragon, asleep, and its egg at a place. The voxels
// are made meanwhile: make it before the scene opens. fine false is for the
// low picture settings.
func newDragonView(at [3]float64, yaw float64, fine bool) *dragonView {
	v := &dragonView{At: at, Yaw: yaw, Light: [3]float32{0.62, 0.58, 0.56}, Fire: 1,
		dragon: dragon.New(), egg: dragon.NewEgg(), made: make(chan [2][]dragon.Part, 1)}
	go func() { v.made <- [2][]dragon.Part{dragon.Sculpt(fine), dragon.SculptEgg()} }()
	return v
}

// update moves both on.
func (v *dragonView) update(dt float64) {
	if v == nil {
		return
	}
	v.dragon.Update(dt)
	v.egg.Update(dt)
}

// matrix is a bone's place in the world. off is where its body stands in
// the curl.
func (v *dragonView) matrix(b dragon.Placed, off [3]float64) rl.Matrix {
	s, c := math.Sincos(v.Yaw)
	// Its z goes to the heading, and its x to the right of one who looks at it.
	turn := func(p [3]float64) rl.Vector3 {
		return rl.NewVector3(float32(s*p[0]+c*p[2]), float32(p[1]), float32(-c*p[0]+s*p[2]))
	}
	x, y, z := turn(b.Turn[0]), turn(b.Turn[1]), turn(b.Turn[2])
	at := turn([3]float64{b.At[0] + off[0], b.At[1] + off[1], b.At[2] + off[2]})
	return rl.Matrix{
		M0: x.X, M1: x.Y, M2: x.Z, M4: y.X, M5: y.Y, M6: y.Z, M8: z.X, M9: z.Y, M10: z.Z,
		M12: at.X + float32(v.At[0]), M13: at.Y + float32(v.At[1]), M14: at.Z + float32(v.At[2]), M15: 1,
	}
}

// ready says that all of it is on the graphics card. Until then draw puts
// a part there each frame.
func (v *dragonView) ready() bool {
	return v != nil && len(v.parts[0]) > 0 && len(v.wait[0])+len(v.wait[1]) == 0
}

func (v *dragonView) load() {
	if !v.begun {
		v.begun = true
		v.mat = rl.LoadMaterialDefault()
		s := rl.LoadShaderFromMemory(dragonVertexShader, dragonFragmentShader)
		if v.bad = shaderLoadFailed(s.ID, rl.GetShaderIdDefault()); v.bad {
			return
		}
		v.mat.Shader = s
		v.loc = map[string]int32{}
		for _, n := range []string{"light", "fire", "warm", "cubes", "shine", "fogCol", "fogRange"} {
			v.loc[n] = rl.GetShaderLocation(s, n)
		}
	}
	select {
	case v.wait = <-v.made:
	default:
	}
	for i := range v.wait {
		if len(v.wait[i]) == 0 {
			continue
		}
		p := v.wait[i][0]
		v.wait[i] = v.wait[i][1:]
		pos, normal, tex, col := dragonArrays(p.Quads)
		// By itself, and then into v: see setPieces.draw.
		m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Normals: &normal[0], Texcoords: &tex[0], Colors: &col[0]}
		gpumesh.Upload(&m)
		v.parts[i] = append(v.parts[i], dragonPart{bone: p.Bone, show: p.Show, cubes: float32(p.PerBlock), mesh: m})
		return
	}
}

// dragonArrays lays a part's faces out for the graphics card.
func dragonArrays(quads []dragon.Quad) (pos, normal, tex []float32, col []uint8) {
	n := len(quads) * 6
	pos, normal = make([]float32, 0, n*3), make([]float32, 0, n*3)
	tex, col = make([]float32, 0, n*2), make([]uint8, 0, n*4)
	for _, q := range quads {
		// Cut across the brighter pair of corners, so a crease is even.
		order := [6]int{0, 1, 2, 0, 2, 3}
		if q.Shade[0]+q.Shade[2] < q.Shade[1]+q.Shade[3] {
			order = [6]int{1, 2, 3, 1, 3, 0}
		}
		for _, i := range order {
			pos = append(pos, q.At[i][:]...)
			normal = append(normal, q.Normal[:]...)
			tex = append(tex, q.Shade[i], q.Glow)
			col = append(col, q.Colour[0], q.Colour[1], q.Colour[2], 255)
		}
	}
	return pos, normal, tex, col
}

func (v *dragonView) set(name string, f ...float32) {
	kind := rl.ShaderUniformFloat
	if len(f) == 3 {
		kind = rl.ShaderUniformVec3
	}
	rl.SetShaderValue(v.mat.Shader, v.loc[name], f, kind)
}

// draw draws both. Call it inside the 3D view, with the solid things.
func (v *dragonView) draw(eye, ahead [3]float64, aspect float64, f fog) {
	if v == nil {
		return
	}
	v.load()
	mid := [3]float64{v.At[0], v.At[1] + dragon.Top/2, v.At[2]}
	if v.bad || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, mid, dragon.Reach+3) {
		return
	}
	if v.ready() {
		v.drawn++
	}
	rl.DrawRenderBatchActive()
	fire := v.matrix(dragon.Placed{Turn: [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}, At: dragon.FireAt}, [3]float64{0, 4, 0})
	v.set("fire", fire.M12, fire.M13, fire.M14)
	v.set("warm", v.Fire)
	v.set("light", v.Light[0], v.Light[1], v.Light[2])
	v.set("fogCol", float32(f.color.R)/255, float32(f.color.G)/255, float32(f.color.B)/255)
	v.set("fogRange", f.start, f.end, f.most)
	poses := [2]dragon.Pose{v.dragon.Pose(), v.egg.Pose()}
	off := [2][3]float64{{}, dragon.EggAt}
	for i := range v.parts {
		v.set("shine", float32(poses[i].Glow))
		for k := range v.parts[i] {
			p := &v.parts[i][k]
			if !poses[i].Shows(p.show) {
				continue
			}
			v.set("cubes", p.cubes)
			rl.DrawMesh(p.mesh, v.mat, v.matrix(poses[i].Bones[p.bone], off[i]))
		}
	}
}

// unload gives back what is on the graphics card.
func (v *dragonView) unload() {
	if v == nil {
		return
	}
	for i := range v.parts {
		for k := range v.parts[i] {
			gpumesh.Free(&v.parts[i][k].mesh)
		}
		v.parts[i], v.wait[i] = nil, nil
	}
	if v.begun && !v.bad {
		rl.UnloadShader(v.mat.Shader)
	}
	v.begun = false
}
