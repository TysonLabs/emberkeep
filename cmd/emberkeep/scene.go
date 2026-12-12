package main

import (
	"errors"
	"fmt"
	"time"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// uploadBudget is the longest one frame spends sending new chunk meshes to
// the graphics card, so loading does not freeze the camera.
const uploadBudget = 4 * time.Millisecond

// The block shaders are raylib's defaults (texture × vertex colour × tint)
// with two changes, both there to keep each face inside its own atlas tile.
//
// First, the texture coordinate is interpolated at the centroid. With
// anti-aliasing on, a pixel on the edge of a face is otherwise sampled just
// outside the face, which lands in the neighbouring tile of the atlas.
//
// They also fade distant blocks into a fog colour, which gives the valley
// depth in the air and hides everything but the near water when diving.
//
// Second, the fragment shader picks the mipmap level itself and never goes
// past the last level that keeps tiles apart. It works the level out from a
// second, ordinary copy of the coordinate, because the rate of change of a
// centroid value is not reliable at face edges.
const blockVertexShader = `#version 330
in vec3 vertexPosition;
in vec2 vertexTexCoord;
in vec4 vertexColor;
uniform mat4 mvp;
centroid out vec2 fragTexCoord;
out vec2 smoothTexCoord;
out vec4 fragColor;
out float fragDepth;
void main() {
    fragTexCoord = vertexTexCoord;
    smoothTexCoord = vertexTexCoord;
    fragColor = vertexColor;
    gl_Position = mvp * vec4(vertexPosition, 1.0);
    fragDepth = gl_Position.w; // distance in front of the camera, in blocks
}
`

// The two %d are the atlas size in pixels and the last usable mipmap level.
const blockFragmentShader = `#version 330
centroid in vec2 fragTexCoord;
in vec2 smoothTexCoord;
in vec4 fragColor;
in float fragDepth;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
uniform vec3 fogColor;
uniform vec3 fogRange; // where fog starts, where it is thickest, and how thick
out vec4 finalColor;
void main() {
    vec2 px = smoothTexCoord * %d.0;
    vec2 dx = dFdx(px), dy = dFdy(px);
    float level = 0.5 * log2(max(dot(dx, dx), dot(dy, dy)));
    vec4 color = textureLod(texture0, fragTexCoord, clamp(level, 0.0, %d.0)) * colDiffuse * fragColor;
    float fog = clamp((fragDepth - fogRange.x) / (fogRange.y - fogRange.x), 0.0, 1.0) * fogRange.z;
    finalColor = vec4(mix(color.rgb, fogColor, fog), color.a);
}
`

// part is one mesh on the graphics card and where to draw it.
type part struct {
	mesh      rl.Mesh
	transform rl.Matrix
}

// fog is how blocks fade with distance. Distances are in blocks.
type fog struct {
	color      rl.Color
	start, end float32 // where it begins and where it is thickest
	most       float32 // how much of the block colour it replaces at the end
}

var (
	// airFog also gives the sky its colour. It never fully hides the far
	// mountains: the whole valley should stay in view.
	airFog = fog{rl.NewColor(135, 190, 235, 255), 90, 760, 0.8}
	// waterFog is what the player sees with the eyes under water.
	waterFog = fog{rl.NewColor(28, 78, 128, 255), 0, 56, 1}
)

// fieldOfView is the vertical view angle in degrees.
const fieldOfView = 70

// scene is everything drawn in the 3D view.
type scene struct {
	material rl.Material
	fogColor int32 // shader locations
	fogRange int32
	opaque   []part
	water    []part
	faces    int // faces on the graphics card, for the overlay
}

// newScene loads the block atlas. The window must be open.
func newScene() (*scene, error) {
	image := rl.NewImageFromImage(atlas.Image())
	texture := rl.LoadTextureFromImage(image)
	rl.UnloadImage(image)
	if texture.ID == 0 {
		return nil, errors.New("could not load the block texture atlas")
	}
	// Up close, each texture pixel stays a crisp square. Far away, smaller
	// copies of the atlas (mipmaps) are used, which stops distant ground
	// from shimmering.
	rl.GenTextureMipmaps(&texture)
	rl.SetTextureFilter(texture, rl.FilterPoint)
	rl.TextureParameters(texture.ID, rl.TextureMinFilter, rl.TextureFilterNearestMipLinear)

	shader := rl.LoadShaderFromMemory(blockVertexShader, fmt.Sprintf(blockFragmentShader, atlas.Size, atlas.MaxMipLevel))
	if shaderLoadFailed(shader.ID, rl.GetShaderIdDefault()) {
		// A compile failure has ID zero; a link failure falls back to the
		// default shader. UnloadShader also releases the locations raylib
		// allocates for the zero-ID case.
		rl.UnloadShader(shader)
		rl.UnloadTexture(texture)
		return nil, errors.New("could not compile the block shader")
	}

	s := &scene{
		material: rl.LoadMaterialDefault(),
		fogColor: rl.GetShaderLocation(shader, "fogColor"),
		fogRange: rl.GetShaderLocation(shader, "fogRange"),
	}
	s.material.Shader = shader
	rl.SetMaterialTexture(&s.material, rl.MapDiffuse, texture)
	return s, nil
}

func shaderLoadFailed(id, defaultID uint32) bool {
	return id == 0 || id == defaultID
}

// unload frees everything the scene put on the graphics card.
func (s *scene) unload() {
	for _, list := range [][]part{s.opaque, s.water} {
		for i := range list {
			rl.UnloadMesh(&list[i].mesh)
		}
	}
	rl.UnloadMaterial(s.material) // also unloads the atlas texture and the shader
}

// receive uploads chunk meshes that the background workers have finished,
// until none are waiting or this frame's time budget is spent. It returns how
// many chunks it took, including chunks with nothing to draw.
func (s *scene) receive(meshes <-chan mesh.Result) int {
	taken := 0
	for start := time.Now(); time.Since(start) < uploadBudget; {
		select {
		case r, ok := <-meshes:
			if !ok {
				return taken
			}
			taken++
			at := rl.MatrixTranslate(float32(r.CX*world.ChunkSize), float32(r.CY*world.ChunkSize), float32(r.CZ*world.ChunkSize))
			s.opaque = s.add(s.opaque, &r.Mesh.Opaque, at)
			s.water = s.add(s.water, &r.Mesh.Water, at)
		default:
			return taken
		}
	}
	return taken
}

// add uploads one mesh and appends it to a draw list. An empty mesh is skipped.
func (s *scene) add(list []part, m *mesh.Mesh, at rl.Matrix) []part {
	if m.VertexCount() == 0 {
		return list
	}
	gpu := rl.Mesh{
		VertexCount:   int32(m.VertexCount()),
		TriangleCount: int32(m.VertexCount() / 3),
		Vertices:      &m.Positions[0],
		Texcoords:     &m.UVs[0],
		Colors:        &m.Colors[0],
	}
	rl.UploadMesh(&gpu, false)
	// The graphics card has its own copy now. Drop ours so it can be freed.
	gpu.Vertices, gpu.Texcoords, gpu.Colors = nil, nil, nil
	s.faces += m.VertexCount() / 6
	return append(list, part{gpu, at})
}

// draw clears the frame and renders the scene from the camera. underwater
// says the camera is in water, which changes the fog and tints the view.
func (s *scene) draw(cam *flycam.Camera, underwater bool) {
	f := airFog
	if underwater {
		f = waterFog
	}
	shader := s.material.Shader
	rl.SetShaderValue(shader, s.fogColor, []float32{float32(f.color.R) / 255, float32(f.color.G) / 255, float32(f.color.B) / 255}, rl.ShaderUniformVec3)
	rl.SetShaderValue(shader, s.fogRange, []float32{f.start, f.end, f.most}, rl.ShaderUniformVec3)

	rl.ClearBackground(f.color)
	fx, fy, fz := cam.Forward()
	rl.BeginMode3D(rl.Camera3D{
		Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
		Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       fieldOfView,
		Projection: rl.CameraPerspective,
	})
	for i := range s.opaque {
		rl.DrawMesh(s.opaque[i].mesh, s.material, s.opaque[i].transform)
	}
	// Water is see-through, so it is drawn after everything solid.
	for i := range s.water {
		rl.DrawMesh(s.water[i].mesh, s.material, s.water[i].transform)
	}
	rl.EndMode3D()
	if underwater {
		rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), rl.NewColor(20, 70, 130, 70))
	}
}
