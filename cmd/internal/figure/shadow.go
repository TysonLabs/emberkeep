package figure

import (
	"fmt"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// The character's shadow.
//
// The land's shadows are worked out when a chunk is meshed, so a moving
// body cannot cast one of those. Each frame the character is drawn once
// more, seen from the sun, into a small picture that keeps only how far
// from the sun each point of it is. When the land and the character are
// then drawn, each point looks itself up in that picture: if the character
// is nearer the sun there, the point is in its shadow. So the shadow has
// the character's own outline, in its pose, and the character shades
// itself: the brim of a hat shades the face under it.

const (
	shadowSize = 1024 // the picture is this many points each way
	shadowHalf = 4.0  // it covers this far each way from the character, in blocks
	shadowBack = 30.0 // the sun's eye is this far from the character
	shadowNear = 1.0  // it sees from this far
	shadowFar  = 60.0 // to this far
	// shadowLift is how far up the body the picture is centred, in blocks.
	shadowLift = 1.5
	// shadowBias is how much nearer the sun the character must be than a
	// point to shade it, in blocks. It keeps a face from shading itself.
	shadowBias = 0.045
)

// shadowView returns how the sun sees the character whose feet are at a
// place: the view and the projection. The picture is square and has no
// perspective, as the sun's rays are parallel.
func shadowView(x, y, z float32) (view, proj rl.Matrix) {
	dir, _, _ := mesh.Sun()
	at := rl.NewVector3(x, y+shadowLift, z)
	eye := rl.NewVector3(at.X+dir[0]*shadowBack, at.Y+dir[1]*shadowBack, at.Z+dir[2]*shadowBack)
	view = rl.MatrixLookAt(eye, at, rl.NewVector3(0, 1, 0))
	proj = rl.MatrixOrtho(-shadowHalf, shadowHalf, -shadowHalf, shadowHalf, shadowNear, shadowFar)
	return view, proj
}

// shadowPlace returns where a point of the world falls in the sun's
// picture: u and v from 0 to 1 across it, and how far from the sun the
// point is, from 0 at shadowNear to 1 at shadowFar. It is what the shaders
// work out, and is here so that it can be tested.
func shadowPlace(m rl.Matrix, x, y, z float32) (u, v, depth float32) {
	p := rl.Vector3Transform(rl.NewVector3(x, y, z), m)
	return p.X*0.5 + 0.5, p.Y*0.5 + 0.5, p.Z*0.5 + 0.5
}

// shadowLookup is the part of a shader that looks a point up in the sun's
// picture. figureShade returns 0 for a point in the sun and 1 for one the
// character shades, with a soft edge.
const shadowLookup = `
uniform sampler2D shadowMap;
uniform mat4 shadowVP;
uniform vec4 shadowTint; // what the shadow does to a colour, and in a how strong it is
float figureShade(vec3 world) {
    vec3 p = (shadowVP * vec4(world, 1.0)).xyz * 0.5 + 0.5;
    if (p.x <= 0.0 || p.x >= 1.0 || p.y <= 0.0 || p.y >= 1.0) return 0.0;
    float shade = 0.0;
    for (int i = -1; i <= 1; i++) {
        for (int j = -1; j <= 1; j++) {
            vec3 c = texture(shadowMap, p.xy + vec2(i, j) * SPREAD).rgb;
            // The distance is kept in three bytes, most significant first.
            float near = dot(c, vec3(1.0, 1.0 / 255.0, 1.0 / 65025.0));
            shade += step(near + BIAS, p.z);
        }
    }
    return shade / 9.0;
}
`

// The character as the sun sees it: only the distance is kept.
const shadowVertexShader = `#version 330
in vec3 vertexPosition;
uniform mat4 mvp;
void main() {
    gl_Position = mvp * vec4(vertexPosition, 1.0);
}`

const shadowFragmentShader = `#version 330
out vec4 finalColor;
void main() {
    vec3 c = fract(gl_FragCoord.z * vec3(1.0, 255.0, 65025.0));
    c.xy -= c.yz / 255.0;
    finalColor = vec4(c, 1.0);
}`

// WithShadow puts the lookup into a shader, in place of its SHADOW line.
func WithShadow(source string) string {
	lookup := strings.NewReplacer(
		"SPREAD", fmt.Sprintf("%.8f", 1.5/float32(shadowSize)),
		"BIAS", fmt.Sprintf("%.8f", shadowBias/(shadowFar-shadowNear)),
	).Replace(shadowLookup)
	return strings.Replace(source, "// SHADOW\n", lookup, 1)
}

// shadowUser is a shader that looks the shadow up.
type shadowUser struct {
	shader   rl.Shader
	vp, tint int32
}

func newShadowUser(material *rl.Material) shadowUser {
	s := material.Shader
	u := shadowUser{shader: s, vp: rl.GetShaderLocation(s, "shadowVP"), tint: rl.GetShaderLocation(s, "shadowTint")}
	// The picture rides in a texture place of the material that nothing
	// else uses, so that it is bound whenever the material draws.
	s.UpdateLocation(rl.ShaderLocMapEmission, rl.GetShaderLocation(s, "shadowMap"))
	// Written straight into the material's maps: the library may not be
	// handed a pointer into a Go value that holds Go pointers.
	material.GetMap(rl.MapEmission).Texture = figShadow.target.Texture
	u.set(rl.MatrixIdentity(), 0)
	return u
}

func (u *shadowUser) set(vp rl.Matrix, strength float32) {
	rl.SetShaderValueMatrix(u.shader, u.vp, vp)
	t := shadowTint()
	rl.SetShaderValue(u.shader, u.tint, []float32{t[0], t[1], t[2], strength}, rl.ShaderUniformVec4)
}

// shadowTint is what is left of the light on open ground when the sun is
// taken away: the sky's share of it, for each colour. A shadow is a little
// blue, as the sky is.
func shadowTint() [3]float32 {
	dir, sky, direct := mesh.Sun()
	var t [3]float32
	for c := range t {
		t[c] = sky[c] / (sky[c] + direct[c]*dir[1])
	}
	return t
}

// figShadow is the sun's picture of the character.
var figShadow struct {
	target   rl.RenderTexture2D
	material rl.Material
	ok       bool
	users    []shadowUser
}

// loadShadow makes the picture. The window must be open. With no picture,
// nothing is shaded.
func loadShadow() {
	figShadow.target = rl.LoadRenderTexture(shadowSize, shadowSize)
	shader := rl.LoadShaderFromMemory(shadowVertexShader, shadowFragmentShader)
	figShadow.ok = figShadow.target.ID != 0 && !shaderLoadFailed(shader.ID, rl.GetShaderIdDefault())
	// The distance is packed into the colour, so two points must not be
	// blended into one.
	rl.SetTextureFilter(figShadow.target.Texture, rl.FilterPoint)
	rl.SetTextureWrap(figShadow.target.Texture, rl.WrapClamp)
	figShadow.material = rl.LoadMaterialDefault()
	figShadow.material.Shader = shader
}

// CastShadow draws the character into the sun's picture and tells the
// shaders how to read it. With no character, or one in the shade, it
// tells them there is no shadow.
func CastShadow(who *Figure) {
	if who == nil {
		castShadow(0, 0, 0, 0, nil)
		return
	}
	castShadow(who.X, who.Y, who.Z, who.Sun, who.body)
}

// castShadow draws a body at a place as the sun sees it. With no sun on it,
// or no body, the shadow is taken away.
func castShadow(x, y, z, sun float32, body func()) {
	if !figShadow.ok {
		return
	}
	if body == nil || sun <= 0 {
		for i := range figShadow.users {
			figShadow.users[i].set(rl.MatrixIdentity(), 0)
		}
		return
	}
	view, proj := shadowView(x, y, z)
	rl.BeginTextureMode(figShadow.target)
	rl.ClearBackground(rl.White) // as far away as can be
	rl.SetMatrixProjection(proj)
	rl.SetMatrixModelview(view)
	rl.EnableDepthTest()
	partMaterial = figShadow.material
	body()
	partMaterial = voxMaterial
	rl.DisableDepthTest()
	rl.EndTextureMode()
	vp := rl.MatrixMultiply(view, proj)
	for i := range figShadow.users {
		figShadow.users[i].set(vp, sun)
	}
}

// UseShadow makes a material's shader read the character's shadow. The
// shader must have been built with WithShadow. Call it once for a
// material, after Load. With no shadow picture it does nothing.
func UseShadow(material *rl.Material) {
	if figShadow.ok {
		figShadow.users = append(figShadow.users, newShadowUser(material))
	}
}
