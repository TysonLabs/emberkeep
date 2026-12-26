package main

import (
	"hash/fnv"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Those who talk (#463, docs/cast.md): Pip, the giants of light and the
// Old Keeper (#485), drawn from data/castmodel. They are only drawn, for
// this keeper alone: nothing collides with them and the server knows
// nothing of them.
//
// Who is where is not known here. The quests fill game.folk with a castSpot
// for each one this keeper sees, every frame or when it changes, and the
// view does the rest: it wakes them, turns them to the keeper and lets
// them go.

// castSpot is one of the cast in this keeper's world.
type castSpot struct {
	// Key tells the spots apart: the same key is the same one, moved on.
	Key string
	// Who is the figure's id in data/castmodel (cast.json's model).
	Who string
	// At is the ground under it, and Yaw the way it faces, as a player's.
	At  [3]float64
	Yaw float64
	// Rest is stand, kneel, sit or seat, and Clip what it does over it: ""
	// is its idle. A changed Beat plays the same clip again.
	Rest, Clip string
	Beat       int
	// Asleep keeps it unseen but for its embers: a cold brazier. One that
	// is asleep and then not wakes up: light runs up it, and it stretches.
	Asleep bool
	// Comes has it wake as it first shows: it was not here a moment ago
	// (quest_arrive.go). sits is when one who came sits down, by the quests'
	// age; 0 is never.
	Comes bool
	sits  float64
	// Near has one of the giants who stands kneel, to talk to a keeper.
	Near bool
	// Show are its extras (castmodel.Figure.Extras). nil shows the Old
	// Keeper's crook and lantern.
	Show []string
	// Faint is how much of a bone is there, 0 to 1, for the parts of the
	// Old Keeper that nobody has brought yet (#485). A bone not named is 1.
	// An extra after a colon, as ":shield", goes before its bone.
	Faint map[string]float32
	// Pin has a place on one of its bones stand somewhere in the world,
	// whatever At and its movement are; Bare draws no shadow under it. Both
	// are for one part of the Old Keeper by itself.
	Pin  *castPin
	Bare bool
	// Veiled is one who is before something the keeper must see: it hides
	// nothing that is drawn after it.
	Veiled bool
	// Carved is one who is a part of the Keep that stands in this land, as its
	// statues are: here to talk to, and not drawn.
	Carved bool
	// Scale is how many times its own size it is drawn; 0 is once.
	Scale float64
	// grown is the Scale it is coming to, and eased how long it has leaned back
	// in a chair, in seconds (quest_film.go).
	grown, eased float64
	// Flash is how white a blow has just turned a quest's foe, 0 to 1.
	Flash float32
}

// scale gives how many times its own size one is drawn.
func (s castSpot) scale() float64 {
	if s.Scale > 0 {
		return s.Scale
	}
	return 1
}

// castPin is a place on a bone, in blocks from its joint, and where in the
// world it is.
type castPin struct {
	bone     string
	from, to [3]float64
}

// pin moves a figure so that its Pin's place on it is where it must be.
func (a *castActor) pin() {
	p := a.spot.Pin
	if p == nil {
		return
	}
	for i, b := range a.body.Figure.Bones.Bones {
		if b.Name == p.bone {
			at := a.pose.Bones[i].To(p.from)
			s, c := a.turned()
			a.spot.At = [3]float64{p.to[0] - s*at[0] - c*at[2], p.to[1] - at[1]*a.spot.scale(), p.to[2] + c*at[0] - s*at[2]}
		}
	}
}

// turned gives the sine and the cosine of the way it faces, as long as it is
// drawn large. Heights are scaled by scale.
func (a *castActor) turned() (sin, cos float64) {
	sin, cos = math.Sincos(a.spot.Yaw)
	return sin * a.spot.scale(), cos * a.spot.scale()
}

// where gives the place in the world of a place on a bone of one who is
// here, in blocks from the bone's joint.
func (v *castView) where(key, bone string, from [3]float64) ([3]float64, bool) {
	if v == nil {
		return [3]float64{}, false
	}
	for _, a := range v.actors {
		if a.spot.Key != key || len(a.pose.Bones) == 0 {
			continue
		}
		for i, b := range a.body.Figure.Bones.Bones {
			if b.Name == bone {
				at := a.pose.Bones[i].To(from)
				s, c := a.turned()
				o := a.spot.At
				return [3]float64{o[0] + s*at[0] + c*at[2], o[1] + at[1]*a.spot.scale(), o[2] - c*at[0] + s*at[2]}, true
			}
		}
	}
	return [3]float64{}, false
}

// there gives how much of a part is there.
func (a *castActor) there(bone, show string) float32 {
	if k, ok := a.spot.Faint[":"+show]; ok && show != "" {
		return k
	}
	if k, ok := a.spot.Faint[bone]; ok {
		return k
	}
	return 1
}

const (
	// castReach is how far away one of the cast is drawn, in blocks.
	castReach = 220
	// castLooks is from how near it looks at the keeper.
	castLooks = 48
	// castTall is how tall one is that kneels to talk.
	castTall = 8
	// castRise is how long the light takes to run up one that wakes, and
	// castGo to run down one that goes, in seconds.
	castRise = 2.2
	castGo   = 1.6
	// castThrough is how much of what is behind a memory it hides.
	castThrough = 0.86
)

// castLines is how dark the line round each cube of a figure is, by how many
// cubes it has a block. The line is a pixel or two wide however large the
// cube is. On cubes of 1 or 2 cm it blurs into a texture, as on Pip and the
// weeds; on a giant's of 12 cm it stood out as graph paper, so there each
// cube has its shade and its creases alone, as the stone giants of the Keep.
func castLines(perBlock float64) float32 {
	if perBlock < castFine {
		return 0
	}
	return 0.13
}

// castFine is how many cubes a block a small figure has at least.
const castFine = 16

const castVertexShader = `#version 330
in vec3 vertexPosition;
in vec3 vertexNormal;
in vec2 vertexTexCoord; // the crease, and the light of its own
in vec4 vertexColor;
uniform mat4 mvp;
uniform mat4 matModel;
out vec3 col;
out vec3 own;   // the place on the bone, for its cubes
out vec3 ownN;
out vec3 place;
out vec3 normal;
out float crease;
out float glow;
out float depth;
void main() {
    col = vertexColor.rgb;
    own = vertexPosition;
    ownN = vertexNormal;
    place = (matModel * vec4(vertexPosition, 1.0)).xyz;
    normal = mat3(matModel) * vertexNormal;
    crease = vertexTexCoord.x;
    glow = vertexTexCoord.y;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
    depth = gl_Position.w;
}
`

const castFragmentShader = `#version 330
in vec3 col;
in vec3 own;
in vec3 ownN;
in vec3 place;
in vec3 normal;
in float crease;
in float glow;
in float depth;
uniform vec4 colDiffuse;
uniform vec3 eye;
uniform vec3 light;    // the light where it stands
uniform vec3 fogCol;
uniform vec3 fogRange;
uniform float cubes;   // a block
uniform float lines;   // how dark the line round each cube is (castLines)
uniform float solid;   // 1: really there; 0: a memory
uniform float flash;
uniform float shine;   // the clip's glow
uniform float through; // how much is there
uniform float edge;    // the height the light has come up to
uniform float band;    // the height of the bright band at that edge
out vec4 finalColor;
float hash(vec3 p) {
    p = fract(p * vec3(0.1031, 0.1030, 0.0973));
    p += dot(p, p.yxz + 33.33);
    return fract((p.x + p.y) * p.z);
}
void main() {
    vec3 cell = floor(own * cubes - ownN * 0.5);
    float h = hash(cell + 71.0);
    float over = edge - place.y - h * band * 0.8;
    if (over < 0.0) discard;
    vec3 n = normalize(normal), to = normalize(eye - place);
    // Each cube is a shade of its own, and a small one has a fine line round it.
    vec3 f = abs(fract(own * cubes) - 0.5), w = fwidth(own * cubes);
    vec3 e = smoothstep(vec3(0.5) - w * 1.2, vec3(0.5), f) * (1.0 - abs(ownN)) * (1.0 - smoothstep(0.12, 0.45, w));
    vec3 base = pow(col * (0.965 + 0.07 * h), vec3(1.1));
    base *= 1.0 - lines * max(e.x, max(e.y, e.z));
    float soft = 0.62 + 0.38 * crease;
    float up = 0.80 + 0.16 * n.y + 0.08 * n.x + 0.10 * abs(n.z);
    float rim = pow(1.0 - max(dot(n, to), 0.0), 3.0);
    vec3 c;
    float a = through;
    if (solid > 0.5) {
        c = base * up * soft * light;
        c = mix(c, col * 1.08, glow);
    } else {
        // Light of its own, a little more in a bright place.
        float l = max(max(light.r, light.g), light.b);
        float dim = up * mix(0.76, 1.0, crease) * (0.94 + 0.12 * l);
        // Its shade is amber and not grey: it is a light, not a wall.
        c = base * pow(vec3(dim), vec3(0.45, 0.85, 1.35)) * shine;
        c += vec3(1.0, 0.90, 0.66) * rim * 0.20 * shine;
        c = mix(c, col * 1.1, glow);
        a *= mix(0.94, 1.0, glow) + 0.06 * rim;
    }
    if (solid > 0.5) c *= shine > 1.0 ? 1.0 + 0.35 * (shine - 1.0) : shine;
    float hot = 1.0 - smoothstep(0.0, band, over);
    c = mix(c, vec3(1.0, 0.96, 0.82), hot * 0.85);
    float k = clamp((depth - fogRange.x) / max(fogRange.y - fogRange.x, 0.001), 0.0, 1.0) * fogRange.z;
    finalColor = vec4(mix(mix(min(c, vec3(1.0)), vec3(1.0), flash), fogCol, k), min(a, 1.0));
}
`

// The embers that rise from a memory: small cubes, moved by the time.
const castMoteVertexShader = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord; // its number, and its phase
uniform mat4 mvp;
uniform float t;
uniform float tall;
uniform float wide;
uniform float size;
uniform float much; // how many show, 0 to 1
out float life;
out float warm;
void main() {
    float id = vertexTexCoord.x, ph = vertexTexCoord.y;
    float k = fract(t * (0.045 + 0.035 * fract(id * 0.37)) + ph);
    float a = id * 2.399 + 0.7 * sin(t * 0.5 + id);
    float r = wide * (0.35 + 0.65 * fract(id * 0.618)) * (1.0 - 0.35 * k);
    vec3 at = vec3(r * cos(a) + 0.02 * tall * sin(t * 0.9 + id * 1.7), tall * 1.12 * k, r * sin(a));
    float s = size * (0.5 + 0.5 * fract(id * 0.77)) * smoothstep(0.0, 0.08, k) * (1.0 - smoothstep(0.6, 1.0, k));
    if (fract(id * 0.291) > much) s = 0.0;
    life = 1.0 - k;
    warm = fract(id * 0.45);
    gl_Position = mvp * vec4(at + vertexPosition * s, 1.0);
}
`

const castMoteFragmentShader = `#version 330
in float life;
in float warm;
out vec4 finalColor;
void main() {
    finalColor = vec4(mix(vec3(1.0, 0.96, 0.84), vec3(1.0, 0.82, 0.42), warm), 0.35 + 0.6 * life);
}
`

// castMotes is how many embers there are round a memory.
const castMotes = 56

// castPart is one part's mesh on the graphics card.
type castPart struct {
	bone int
	show string
	mesh rl.Mesh
}

// castActor is one of the cast that is here.
type castActor struct {
	spot  castSpot
	body  *castmodel.Actor
	rise  float64 // how much of it the light has reached, 0 to 1
	going bool
	held  bool // a picture's: it stands still
	pose  castmodel.Pose
	// The light of the place, before the hour: the ground's and the lamps'.
	ground [3]uint8
	lamp   float32
	litAt  [3]float64
	litT   float64
	lit    bool
}

// castView is the cast as this keeper sees it.
type castView struct {
	cast   *castmodel.Cast
	w      *world.World          // the land, for the light where each stands
	parts  map[string][]castPart // by figure, made when one is first seen
	actors []*castActor
	ready  bool // the shaders and the meshes below are made
	mat    rl.Material
	motes  rl.Material
	pool   rl.Material
	mote   rl.Mesh
	flat   rl.Mesh
	loc    map[string]int32
	t      float64
	calm   bool
	drawn  int // figures in the last frame
}

// newCastView gives the view of the shipped cast, or nil when its files
// cannot be read (TestTheWholeCastIsThere).
func newCastView(w *world.World) *castView {
	c, err := castmodel.Shipped()
	if err != nil {
		glog.Printf("nobody to talk to: %v", err)
		return nil
	}
	return &castView{cast: c, w: w, parts: map[string][]castPart{}}
}

// update moves the cast on. spots are those in this keeper's world now, and
// eye is where the keeper's eyes are.
func (v *castView) update(spots []castSpot, eye [3]float64, calm bool, dt float64) {
	if v == nil {
		return
	}
	v.t += dt
	v.calm = calm
	for _, a := range v.actors {
		a.going = !slices.ContainsFunc(spots, func(s castSpot) bool { return s.Key == a.spot.Key && s.Who == a.spot.Who })
	}
	for _, s := range spots {
		i := slices.IndexFunc(v.actors, func(a *castActor) bool { return a.spot.Key == s.Key && a.spot.Who == s.Who })
		if i < 0 {
			h := fnv.New32a()
			_, _ = h.Write([]byte(s.Key + s.Who))
			body := v.cast.New(s.Who, h.Sum32())
			if body == nil {
				continue // nobody of that name
			}
			a := &castActor{spot: s, body: body}
			a.spot.Rest = a.rest(s)
			body.Rest(a.spot.Rest, true)
			body.Play(s.Clip)
			if s.Comes {
				body.Play(castmodel.Wake)
			} else if !s.Asleep {
				a.rise = 1
			}
			v.actors = append(v.actors, a)
			continue
		}
		a := v.actors[i]
		was := a.spot
		s.Rest = a.rest(s)
		if s.Pin == nil {
			s.At = walked(was.At, s.At, dt) // quest_people.go
		}
		a.spot = s
		if s.Rest != was.Rest {
			a.body.Rest(s.Rest, false)
		}
		switch {
		case was.Asleep && !s.Asleep:
			a.body.Play(castmodel.Wake)
		case s.Clip != was.Clip || s.Beat != was.Beat:
			a.body.Play(s.Clip)
		}
	}
	keep := v.actors[:0]
	for _, a := range v.actors {
		if a.held {
			a.pose = a.body.Pose()
			a.pin()
			keep = append(keep, a)
			continue
		}
		if a.going || a.spot.Asleep {
			a.rise -= dt / castGo
		} else {
			a.rise += dt / castRise
		}
		a.rise = min(max(a.rise, 0), 1)
		if a.going && a.rise == 0 {
			continue
		}
		a.look(eye)
		a.body.Update(dt)
		a.pose = a.body.Pose()
		a.pin()
		keep = append(keep, a)
	}
	v.actors = keep
}

// rest gives the posture of one at a spot: a giant kneels to a keeper.
func (a *castActor) rest(s castSpot) string {
	if s.Near && s.Rest == castmodel.Stand && a.body.Figure.Top > castTall {
		return castmodel.Kneel
	}
	return s.Rest
}

// castAt takes from the server where one of the cast is for this keeper and
// what they do (proto.CastAt). A movement that is the name of a posture is
// kept until the next one that is; any other is made over the posture. One
// of the giants who talks to a keeper kneels, to bring their face near.
func (g *game) castAt(e proto.CastAt) {
	i := slices.IndexFunc(g.folk, func(s castSpot) bool { return s.Key == e.Who })
	if !e.Shown {
		if i >= 0 {
			g.folk = slices.Delete(g.folk, i, i+1)
		}
		return
	}
	if !finite(e.Pos[0], e.Pos[1], e.Pos[2], e.Yaw) {
		return
	}
	who, ok := quest.Built().Cast.Member(e.Who)
	if !ok {
		return
	}
	first := i < 0
	if first {
		s := castSpot{Key: e.Who, Who: who.Model, Rest: castmodel.Stand, Carved: who.Carved && g.land.HasKeep()}
		if e.Who == "old_keeper" {
			s.Rest = castmodel.Sit
		}
		g.folk = append(g.folk, s)
		i = len(g.folk) - 1
	}
	s := &g.folk[i]
	s.At, s.Yaw, s.Asleep, s.Near = e.Pos, e.Yaw, !e.Awake, e.Sees != 0
	if s.grown = min(max(e.Size, 0), 8); first || s.Scale == 0 {
		s.Scale = s.grown // else it grows or shrinks to it (quest_film.go)
	}
	if first {
		g.castComes(s)
		if e.Clip == castmodel.Ease {
			s.eased = helmetOff // they have sat there for a while
		}
	}
	switch e.Clip {
	case castmodel.Stand, castmodel.Kneel, castmodel.Sit, castmodel.Seat, castmodel.Ease, castmodel.Lie:
		s.Rest, s.Clip = e.Clip, ""
	default:
		s.Clip = e.Clip
	}
	s.Beat++
}

// tend is the frame's work: who is here, and what they do. Those who talk
// are only on the land and in the quests' scenes, once it is drawn; the Old
// Keeper comes with a party to a dungeon too (giant.go).
func (v *castView) tend(g *game, ready bool, dt float64) {
	if v == nil {
		return
	}
	folk := g.folkNow(dt)
	if !ready || g.at.realm != proto.Land && g.at.realm != proto.Scene && len(folk) == 0 && !v.leaving() {
		v.actors = nil
		return
	}
	v.castDemo(g)
	g.castSits() // quest_arrive.go
	stood := slices.DeleteFunc(append(slices.Clone(folk), g.crossFolk...), func(s castSpot) bool { return s.Carved })
	eye := [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	v.update(stood, eye, g.settings.ReducedMotion, min(dt, 0.1))
	for ; g.giant.demo > 0; g.giant.demo -= 0.05 {
		v.update(stood, eye, g.settings.ReducedMotion, 0.05) // a picture (giantdemo.go)
	}
}

// leaving says whether a part of the Old Keeper is still here or going. The
// first frame without its spot must reach update so that it can begin going.
func (v *castView) leaving() bool {
	return slices.ContainsFunc(v.actors, func(a *castActor) bool { return a.spot.Who == "old_keeper" })
}

// look has it look at the keeper, when the keeper is near.
func (a *castActor) look(eye [3]float64) {
	d := [3]float64{eye[0] - a.spot.At[0], eye[1] - a.spot.At[1], eye[2] - a.spot.At[2]}
	if d[0]*d[0]+d[1]*d[1]+d[2]*d[2] > castLooks*castLooks {
		a.body.Look = nil
		return
	}
	s, c := math.Sincos(a.spot.Yaw)
	// The way it faces is its z, and its left is its x.
	a.body.Look = &[3]float64{s*d[0] - c*d[2], d[1], c*d[0] + s*d[2]}
}

// place is where the figure stands: its z ahead goes to its heading.
func (a *castActor) place() rl.Matrix {
	s, c := math.Sincos(a.spot.Yaw)
	k := a.spot.scale()
	return castMatrix([3][3]float64{{k * s, 0, -k * c}, {0, k, 0}, {k * c, 0, k * s}}, a.spot.At)
}

func castMatrix(turn [3][3]float64, at [3]float64) rl.Matrix {
	f := func(v float64) float32 { return float32(v) }
	return rl.Matrix{
		M0: f(turn[0][0]), M1: f(turn[0][1]), M2: f(turn[0][2]),
		M4: f(turn[1][0]), M5: f(turn[1][1]), M6: f(turn[1][2]),
		M8: f(turn[2][0]), M9: f(turn[2][1]), M10: f(turn[2][2]),
		M12: f(at[0]), M13: f(at[1]), M14: f(at[2]), M15: 1,
	}
}

// castArrays lays a part's faces out for the graphics card.
func castArrays(quads []castmodel.Quad) (pos, normal, tex []float32, col []uint8) {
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

// make puts the shaders and the shared meshes on the graphics card.
func (v *castView) make(glow rl.Texture2D) {
	v.ready = true
	v.mat, v.motes, v.pool = rl.LoadMaterialDefault(), rl.LoadMaterialDefault(), rl.LoadMaterialDefault()
	v.loc = map[string]int32{}
	if s := rl.LoadShaderFromMemory(castVertexShader, castFragmentShader); !shaderLoadFailed(s.ID, rl.GetShaderIdDefault()) {
		v.mat.Shader = s
		for _, n := range []string{"eye", "light", "fogCol", "fogRange", "cubes", "lines", "solid", "flash", "shine", "through", "edge", "band"} {
			v.loc[n] = rl.GetShaderLocation(s, n)
		}
	}
	if s := rl.LoadShaderFromMemory(castMoteVertexShader, castMoteFragmentShader); !shaderLoadFailed(s.ID, rl.GetShaderIdDefault()) {
		v.motes.Shader = s
		for _, n := range []string{"t", "tall", "wide", "size", "much"} {
			v.loc["mote "+n] = rl.GetShaderLocation(s, n)
		}
		var pos, tex []float32
		for i := range castMotes {
			for _, f := range wildFaces {
				for _, k := range [6]int{0, 1, 2, 0, 2, 3} {
					for a := range 3 {
						pos = append(pos, float32(f.corners[k][a])-0.5)
					}
					tex = append(tex, float32(i), float32(i)/castMotes)
				}
			}
		}
		// By itself, and then into v: see setPieces.draw.
		m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Texcoords: &tex[0]}
		gpumesh.Upload(&m)
		v.mote = m
	}
	pos := []float32{-0.5, 0, -0.5, -0.5, 0, 0.5, 0.5, 0, 0.5, -0.5, 0, -0.5, 0.5, 0, 0.5, 0.5, 0, -0.5}
	tex := []float32{0, 0, 0, 1, 1, 1, 0, 0, 1, 1, 1, 0}
	m := rl.Mesh{VertexCount: 6, TriangleCount: 2, Vertices: &pos[0], Texcoords: &tex[0]}
	gpumesh.Upload(&m)
	v.flat = m
	v.pool.GetMap(rl.MapDiffuse).Texture = glow
}

// partsOf gives a figure's meshes, made when it is first drawn.
func (v *castView) partsOf(f *castmodel.Figure) []castPart {
	if p, ok := v.parts[f.ID]; ok {
		return p
	}
	var out []castPart
	for _, p := range f.Sculpt() {
		pos, normal, tex, col := castArrays(p.Quads)
		m := rl.Mesh{VertexCount: int32(len(pos) / 3), TriangleCount: int32(len(pos) / 9), Vertices: &pos[0], Normals: &normal[0], Texcoords: &tex[0], Colors: &col[0]}
		gpumesh.Upload(&m)
		out = append(out, castPart{bone: p.Bone, show: p.Show, mesh: m})
	}
	v.parts[f.ID] = out
	return out
}

func (v *castView) set(name string, f ...float32) {
	kind := rl.ShaderUniformFloat
	if len(f) == 3 {
		kind = rl.ShaderUniformVec3
	}
	m := v.mat
	if len(name) > 5 && name[:5] == "mote " {
		m = v.motes
	}
	rl.SetShaderValue(m.Shader, v.loc[name], f, kind)
}

// draw draws the cast. Call it inside the 3D view, after everything solid
// and before the water: a memory is seen through.
func (v *castView) draw(s *scene, lens rl.Camera3D, eye, ahead [3]float64, aspect float64, f fog) {
	if v == nil {
		return
	}
	v.drawn = 0
	type seen struct {
		a *castActor
		d float64
	}
	var list []seen
	for _, a := range v.actors {
		at, top := a.spot.At, a.body.Figure.Top*a.spot.scale()
		r, mid := top*0.75+1, [3]float64{at[0], at[1] + top/2, at[2]}
		d := math.Sqrt(sq(mid[0]-eye[0]) + sq(mid[1]-eye[1]) + sq(mid[2]-eye[2]))
		if d > castReach || !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, mid, r) {
			continue
		}
		list = append(list, seen{a, d})
	}
	if len(list) == 0 {
		return
	}
	slices.SortStableFunc(list, func(a, b seen) int { // the furthest first
		switch {
		case a.d > b.d:
			return -1
		case a.d < b.d:
			return 1
		}
		return 0
	})
	if !v.ready {
		v.make(s.glow())
	}
	rl.DrawRenderBatchActive()
	v.set("eye", lens.Position.X, lens.Position.Y, lens.Position.Z)
	v.set("fogCol", float32(f.color.R)/255, float32(f.color.G)/255, float32(f.color.B)/255)
	v.set("fogRange", f.start, f.end, f.most)
	// Many memories together share the light in the air, or it is a fog.
	air := float32(0)
	for _, l := range list {
		if !l.a.body.Figure.Solid {
			air++
		}
	}
	for _, l := range list {
		v.drawn++
		v.one(s, lens, l.a, 1/max(air, 1))
	}
}

func (v *castView) one(s *scene, lens rl.Camera3D, a *castActor, air float32) {
	fig, at := a.body.Figure, a.spot.At
	tall := float32(fig.Top * a.spot.scale())
	light, dark := v.light(s, a)
	rise := float32(a.rise)
	pulse := float32(a.pose.Glow)
	if !v.calm {
		pulse *= float32(1 + 0.02*math.Sin(v.t*2.1+at[0]))
	}

	// What it does to the ground: a memory and a lantern light it, and one
	// who is really there throws a shadow.
	flat := func(size, up float32, c rl.Color, add bool) {
		rl.DisableDepthMask()
		if add {
			rl.BeginBlendMode(rl.BlendAdditive)
		}
		v.pool.GetMap(rl.MapDiffuse).Color = c
		m := rl.MatrixMultiply(rl.MatrixScale(size, 1, size), rl.MatrixTranslate(float32(at[0]), float32(at[1])+up, float32(at[2])))
		rl.DrawMesh(v.flat, v.pool, m)
		if add {
			rl.EndBlendMode()
		}
		rl.EnableDepthMask()
	}
	if a.spot.Bare {
		// only a part of him, off the ground
	} else if fig.Solid {
		flat(tall*0.62, 0.10, rl.NewColor(30, 18, 8, uint8(150*rise)), false)
	} else {
		flat(tall*1.5, 0.12, rl.Fade(rl.NewColor(255, 214, 140, 255), (0.16+0.26*dark)*(0.3+0.7*air)*rise*min(pulse, 1.5)), true)
		// The light in the air round it, behind it.
		mid := rl.NewVector3(float32(at[0]), float32(at[1])+tall*0.58*rise, float32(at[2]))
		rl.DisableDepthMask()
		rl.BeginBlendMode(rl.BlendAdditive)
		rl.DrawBillboard(lens, s.glow(), mid, tall*1.45, rl.Fade(rl.NewColor(255, 206, 122, 255), (0.10+0.20*dark)*air*rise*min(pulse, 1.6)))
		rl.EndBlendMode()
		rl.DrawRenderBatchActive()
		rl.EnableDepthMask()
	}

	if rise > 0 {
		v.set("light", light[0], light[1], light[2])
		v.set("cubes", float32(fig.PerBlock))
		v.set("lines", castLines(fig.PerBlock))
		solid := float32(0)
		if fig.Solid {
			solid = 1
		}
		v.set("solid", solid)
		v.set("flash", a.spot.Flash)
		v.set("shine", pulse)
		band := tall * 0.10
		v.set("band", band)
		edge := float32(at[1]) + rise*rise*(tall*1.35)
		if rise >= 1 {
			edge = float32(at[1]) + 1000
		}
		v.set("edge", edge)
		parts, body := v.partsOf(fig), a.place()
		pass := func(faint bool) {
			for i := range parts {
				p := &parts[i]
				if !a.shows(p.show) {
					continue
				}
				b := a.pose.Bones[p.bone]
				t := a.there(fig.Bones.Bones[p.bone].Name, p.show)
				if t <= 0 || faint != (t < 1) {
					continue
				}
				if !fig.Solid {
					t *= castThrough
				}
				v.set("through", t)
				rl.DrawMesh(p.mesh, v.mat, rl.MatrixMultiply(castMatrix(b.Turn, b.At), body))
			}
		}
		through := func(faint bool) {
			// First only how far away it is, so that of a body seen through
			// just the outside shows, and not every arm behind.
			rl.ColorMask(false, false, false, false)
			pass(faint)
			rl.ColorMask(true, true, true, true)
			pass(faint)
		}
		if a.spot.Veiled {
			rl.DisableDepthMask()
			pass(false)
			pass(true)
			rl.EnableDepthMask()
		} else if fig.Solid {
			pass(false)
		} else {
			through(false)
		}
		if len(a.spot.Faint) > 0 && !a.spot.Veiled {
			through(true)
		}
	}
	v.lanterns(s, lens, a, dark)

	if !fig.Solid && v.mote.VertexCount > 0 {
		much := 0.25 + 0.75*rise // a cold brazier still has an ember or two
		if v.calm {
			much *= 0.5
		}
		v.set("mote t", float32(math.Mod(v.t, 4000)))
		v.set("mote tall", tall)
		v.set("mote wide", tall*0.34)
		v.set("mote size", tall*0.011)
		v.set("mote much", much)
		rl.DisableDepthMask()
		rl.DrawMesh(v.mote, v.motes, rl.MatrixTranslate(float32(at[0]), float32(at[1]), float32(at[2])))
		rl.EnableDepthMask()
	}
}

// lanterns draws the soft light round the Old Keeper's lantern, his heart,
// and Pip.
func (v *castView) lanterns(s *scene, lens rl.Camera3D, a *castActor, dark float32) {
	fig := a.body.Figure
	if !fig.Solid || a.rise < 1 {
		return
	}
	glow := func(show, bone string, from [3]float64, size float32) {
		if !a.shows(show) || !slices.Contains(fig.Extras, show) || a.there(bone, show) < 0.9 && !a.spot.Veiled || a.there(bone, show) == 0 {
			return
		}
		for i, b := range fig.Bones.Bones {
			if b.Name != bone {
				continue
			}
			p := a.pose.Bones[i].To(from)
			q := rl.Vector3Transform(rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])), a.place())
			rl.DisableDepthMask()
			rl.BeginBlendMode(rl.BlendAdditive)
			rl.DrawBillboard(lens, s.glow(), q, size, rl.Fade(rl.NewColor(255, 214, 130, 255), 0.28+0.34*dark))
			rl.EndBlendMode()
			rl.DrawRenderBatchActive()
			rl.EnableDepthMask()
		}
	}
	n := fig.PerBlock
	glow("crook", "held_r", [3]float64{-9 / n, 40 / n, 2 / n}, 9)
	glow("heart", "heart", [3]float64{0, 0, 3 / n}, 8)
}

// shows says whether a part of it is drawn now.
func (a *castActor) shows(show string) bool {
	if a.pose.Shows(show) {
		return true
	}
	if a.spot.Show == nil {
		return show == "crook"
	}
	return slices.Contains(a.spot.Show, show)
}

// castLit is how long the light of a place is kept before it is worked out
// again, in seconds: a lamp may have been put beside it.
const castLit = 4

// light gives the light where one of the cast stands, and how dark it is
// there, 0 to 1. One who is really there is lit by the place, and never
// less than by his own lantern: nobody meets a shape in the dark.
func (v *castView) light(s *scene, a *castActor) (light [3]float32, dark float32) {
	if at := a.spot.At; !a.lit || a.litAt != at || v.t-a.litT > castLit {
		x, y, z := int(math.Floor(at[0])), int(math.Floor(at[1]+0.01)), int(math.Floor(at[2]))
		a.ground = topLight(v.w, x, y-1, z)
		a.lamp = mesh.LampsNear(v.w, x/world.ChunkSize, y/world.ChunkSize, z/world.ChunkSize).At(x, y, z)
		a.lit, a.litAt, a.litT = true, at, v.t
	}
	_, _, lamp, _ := mesh.LightCode()
	for c := range light {
		light[c] = float32(a.ground[c])/255*s.day.tint[c] + a.lamp*lamp[c]*0.6
	}
	dark = min(max((0.85-max(light[0], light[1], light[2]))/0.6, 0), 1)
	if a.body.Figure.Solid {
		for c, own := range [3]float32{0.66, 0.55, 0.40} {
			light[c] = min(light[c]+own*(0.35+0.65*dark), 1.12)
		}
	}
	return light, dark
}

// unload frees the meshes.
func (v *castView) unload() {
	if v == nil {
		return
	}
	for _, list := range v.parts {
		for i := range list {
			gpumesh.Free(&list[i].mesh)
		}
	}
	v.parts = map[string][]castPart{}
	if v.mote.VertexCount > 0 {
		gpumesh.Free(&v.mote)
	}
	if v.flat.VertexCount > 0 {
		gpumesh.Free(&v.flat)
	}
	v.mote, v.flat = rl.Mesh{}, rl.Mesh{}
}
