package main

import (
	"fmt"
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/mesh"
)

// Blueprint thumbnails (#296): each blueprint is drawn once, as a small 3D
// picture of the whole build, into a texture of its own. The Guide's
// blueprint slots and the build bar show those pictures instead of one
// block's tile.
//
// They are drawn with the block vertex shader and a plain fragment shader:
// the tile of each block of a joined face, the light baked into the mesh,
// and nothing of the land (no fog, mist or shadow).

const (
	// thumbPixels is how wide and tall a thumbnail is.
	thumbPixels = 128
	// thumbFov is the thumbnail camera's field of view, in degrees.
	thumbFov = 30.0
	// thumbsPerFrame is the most thumbnails drawn in one frame, so a
	// player's whole library arriving does not stop a frame.
	thumbsPerFrame = 4
)

// thumbFragmentShader takes a face's own tile on a joined face, as the
// block shader does. The two %s are a tile's width and height in texture
// coordinates (see blockFragmentShader).
const thumbFragmentShader = `#version 330
centroid in vec2 fragTexCoord;
centroid in vec2 fragRepeat;
in vec4 fragColor;
uniform sampler2D texture0;
uniform vec4 colDiffuse;
out vec4 finalColor;
void main() {
    vec2 uv = fragTexCoord - vec2(%s, %s) * floor(fragRepeat);
    finalColor = textureLod(texture0, uv, 0.0) * colDiffuse * fragColor;
}
`

// thumbFragment is the thumbnail fragment shader with its numbers filled in.
func thumbFragment() string {
	u0, v0, u1, v1 := atlas.UV(0)
	span := func(f float32) string { return strconv.FormatFloat(float64(f), 'f', -1, 32) }
	return fmt.Sprintf(thumbFragmentShader, span(u1-u0), span(v0-v1))
}

// thumbs are the blueprint thumbnails on the graphics card.
type thumbs struct {
	material rl.Material
	ready    bool
	shown    map[*build.Shape]rl.RenderTexture2D
}

// thumbView gives the thumbnail camera for a build filling the box from lo
// to hi: where it is and what it looks at. It looks from the front, the
// left and above, far enough back that the whole box is in view.
func thumbView(lo, hi [3]int) (eye, at [3]float32) {
	var radius float64
	for a := range at {
		at[a] = float32(lo[a]+hi[a]) / 2
		d := float64(hi[a] - lo[a])
		radius += d * d
	}
	radius = math.Sqrt(radius) / 2
	dist := radius / math.Sin(thumbFov/2*math.Pi/180) * 1.05
	dir := [3]float64{-0.7, 0.6, -1}
	n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	for a := range eye {
		eye[a] = at[a] + float32(dir[a]/n*dist)
	}
	return eye, at
}

// prepareThumbs draws the thumbnails of the shapes that have none yet, a
// few a frame, and frees those of shapes no longer among them. It must be
// called outside any other drawing mode.
func (s *scene) prepareThumbs(shapes []*build.Shape) {
	t := &s.thumbs
	if !t.ready {
		shader := rl.LoadShaderFromMemory(blockVertexShader, thumbFragment())
		if shaderLoadFailed(shader.ID, rl.GetShaderIdDefault()) {
			rl.UnloadShader(shader)
			return // the slots show the main block's tile instead
		}
		// Finished before it goes into the scene, as the block material is:
		// the library may not be handed a pointer into a Go value that
		// holds Go pointers.
		material := rl.LoadMaterialDefault()
		material.Shader = shader
		rl.SetMaterialTexture(&material, rl.MapDiffuse, s.atlas)
		t.material = material
		t.shown, t.ready = map[*build.Shape]rl.RenderTexture2D{}, true
	}
	live := make(map[*build.Shape]bool, len(shapes))
	drawn := 0
	for _, sh := range shapes {
		if sh == nil {
			continue
		}
		live[sh] = true
		if _, ok := t.shown[sh]; ok || drawn == thumbsPerFrame {
			continue
		}
		t.shown[sh] = s.drawThumb(sh)
		drawn++
	}
	for sh, tex := range t.shown {
		if !live[sh] {
			rl.UnloadRenderTexture(tex)
			delete(t.shown, sh)
		}
	}
}

// drawThumb draws one shape into a new texture.
func (s *scene) drawThumb(sh *build.Shape) rl.RenderTexture2D {
	tex := rl.LoadRenderTexture(thumbPixels, thumbPixels)
	m := mesh.Build(sh.World(), 0, 0, 0)
	opaque, water := upload(&m.Opaque), upload(&m.Water)
	eye, at := thumbView(sh.Lo, sh.Hi)
	lens := rl.Camera3D{
		Position:   rl.NewVector3(eye[0], eye[1], eye[2]),
		Target:     rl.NewVector3(at[0], at[1], at[2]),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       thumbFov,
		Projection: rl.CameraPerspective,
	}
	rl.BeginTextureMode(tex)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(lens)
	if opaque.VertexCount > 0 {
		rl.DrawMesh(opaque, s.thumbs.material, rl.MatrixIdentity())
	}
	if water.VertexCount > 0 {
		rl.DrawMesh(water, s.thumbs.material, rl.MatrixIdentity())
	}
	rl.EndMode3D()
	rl.EndTextureMode()
	gpumesh.Free(&opaque) // an empty mesh frees nothing
	gpumesh.Free(&water)
	return tex
}

// thumbDraw gives a slot's drawing of a shape: its thumbnail, or its main
// block's tile until the thumbnail is drawn. nil for no shape.
func (s *scene) thumbDraw(sh *build.Shape) func(rl.Rectangle) {
	if sh == nil {
		return nil
	}
	if tex, ok := s.thumbs.shown[sh]; ok {
		// A texture drawn to is upside down.
		src := rl.NewRectangle(0, 0, thumbPixels, -thumbPixels)
		return func(box rl.Rectangle) {
			rl.DrawTexturePro(tex.Texture, src, box, rl.NewVector2(0, 0), 0, rl.White)
		}
	}
	src := tileSource(sh.Block)
	return func(box rl.Rectangle) {
		rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
	}
}
