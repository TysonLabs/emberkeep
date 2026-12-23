package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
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
	// thingPixels is that of a small thing's picture: the Library shows it
	// at 88, and at up to 3 times that on a large screen.
	thingPixels = 192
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
	// pieces draws small things with the same shader: its texture is the
	// palette of fine detail, all of it solid. blank has a white texture.
	pieces, blank rl.Material
	// things are the pictures of the small things, and asked those that
	// something wanted to draw and that have none yet.
	things map[world.FittingID]rl.RenderTexture2D
	asked  []world.FittingID
}

// thumbView gives the thumbnail camera for a build filling the box from lo
// to hi: where it is and what it looks at. It looks from the front, the
// left and above, far enough back that the whole box is in view.
func thumbView(lo, hi [3]int) (eye, at [3]float32) {
	var from, to [3]float64
	for a := range from {
		from[a], to[a] = float64(lo[a]), float64(hi[a])
	}
	return thumbFrom(from, to, [3]float64{-0.7, 0.6, -1})
}

// thumbFrom is thumbView for any box, from the direction dir.
func thumbFrom(lo, hi, dir [3]float64) (eye, at [3]float32) {
	var radius float64
	for a := range at {
		at[a] = float32(lo[a]+hi[a]) / 2
		d := hi[a] - lo[a]
		radius += d * d
	}
	radius = math.Sqrt(radius) / 2
	dist := radius / math.Sin(thumbFov/2*math.Pi/180) * 1.05
	n := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	for a := range eye {
		eye[a] = at[a] + float32(dir[a]/n*dist)
	}
	return eye, at
}

// prepareThumbs draws the thumbnails of the shapes that have none yet, a
// few a frame (most), and frees those of shapes no longer among them. It
// draws the pictures of small things asked for too. It must be called
// outside any other drawing mode.
func (s *scene) prepareThumbs(shapes []*build.Shape, most int) {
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
		blank := rl.LoadMaterialDefault() // its texture is one white pixel
		blank.Shader = shader
		t.blank, t.pieces = blank, blank
		if tex := s.detail.solidPalette(); tex.ID != 0 {
			pieces := rl.LoadMaterialDefault()
			pieces.Shader = shader
			rl.SetMaterialTexture(&pieces, rl.MapDiffuse, tex)
			t.pieces = pieces
		}
		t.things = map[world.FittingID]rl.RenderTexture2D{}
		t.shown, t.ready = map[*build.Shape]rl.RenderTexture2D{}, true
	}
	live := make(map[*build.Shape]bool, len(shapes))
	drawn := 0
	for _, sh := range shapes {
		if sh == nil {
			continue
		}
		live[sh] = true
		if _, ok := t.shown[sh]; ok || drawn == most {
			continue
		}
		t.shown[sh] = s.drawThumb(sh)
		drawn++
	}
	for len(t.asked) > 0 && drawn < most {
		id := t.asked[0]
		t.asked = t.asked[1:]
		if _, ok := t.things[id]; !ok {
			if tex, ok := s.drawThing(id); ok {
				t.things[id] = tex
			}
			drawn++
		}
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
	things := s.showThings(sh.World(), [3]int{}, 255)
	rl.BeginTextureMode(tex)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(thumbLens(thumbView(sh.Lo, sh.Hi)))
	if opaque.VertexCount > 0 {
		rl.DrawMesh(opaque, s.thumbs.material, rl.MatrixIdentity())
	}
	if water.VertexCount > 0 {
		rl.DrawMesh(water, s.thumbs.material, rl.MatrixIdentity())
	}
	drawAndFree(things, s.thumbs.pieces)
	rl.EndMode3D()
	rl.EndTextureMode()
	gpumesh.Free(&opaque) // an empty mesh frees nothing
	gpumesh.Free(&water)
	return tex
}

// thumbLens is a thumbnail's camera.
func thumbLens(eye, at [3]float32) rl.Camera3D {
	return rl.Camera3D{
		Position:   rl.NewVector3(eye[0], eye[1], eye[2]),
		Target:     rl.NewVector3(at[0], at[1], at[2]),
		Up:         rl.NewVector3(0, 1, 0),
		Fovy:       thumbFov,
		Projection: rl.CameraPerspective,
	}
}

func drawAndFree(list []rl.Mesh, material rl.Material) {
	for i := range list {
		rl.DrawMesh(list[i], material, rl.MatrixIdentity())
		gpumesh.Free(&list[i])
	}
}

// thingAt is where a small thing stands for its picture: far enough from the
// world's edge that all of it is in the world.
var thingAt = [3]int{fitting.MaxSide, fitting.MaxSide, fitting.MaxSide}

// thingShown is a small thing as its picture has it: turned to its best side
// (fitting.Spec.PictureTurn).
func thingShown(k *fitting.Spec) detail.Fitted {
	return detail.Fitted{Home: thingAt, Fitting: world.Fitting{ID: k.ID, Turn: k.PictureTurn()}}
}

// thingBox gives the box a small thing fills in its picture, in blocks from
// its cell's lowest corner.
func thingBox(k *fitting.Spec, cell detail.Cell) (lo, hi [3]float64) {
	from, to := k.Box(thingAt, thingShown(k).Fitting)
	o := cell.Origin()
	for a := range from {
		lo[a] = float64(from[a])/world.Voxels - float64(o[a])
		hi[a] = float64(to[a])/world.Voxels - float64(o[a])
	}
	return lo, hi
}

// drawThing draws the picture of a kind of small thing into a new texture,
// from its best side, the left and above. It is false for a kind the game does
// not have.
func (s *scene) drawThing(id world.FittingID) (rl.RenderTexture2D, bool) {
	kinds, err := fitting.Shipped()
	if err != nil || s.detail == nil {
		return rl.RenderTexture2D{}, false
	}
	k := kinds.Spec(id)
	if k == nil {
		return rl.RenderTexture2D{}, false
	}
	cell := detail.CellOf(thingAt[0], thingAt[1], thingAt[2])
	quads, _ := detail.MeshFittings(s.detail.in.Pieces, detail.FlatLight{}, cell, []detail.Fitted{thingShown(k)}, false)
	list := sendShown(shownThings(quads, s.detail.in.PaletteRows, rl.White, 255))
	lo, hi := thingBox(k, cell)
	tex := rl.LoadRenderTexture(thingPixels, thingPixels)
	rl.SetTextureFilter(tex.Texture, rl.FilterBilinear)
	rl.BeginTextureMode(tex)
	rl.ClearBackground(rl.Blank)
	rl.BeginMode3D(thumbLens(thumbFrom(lo, hi, [3]float64{-0.6, 0.45, 1})))
	drawAndFree(list, s.thumbs.pieces)
	rl.EndMode3D()
	rl.EndTextureMode()
	return tex, true
}

// thingDraw gives a slot's drawing of a kind of small thing: its picture. It
// is nil until that is drawn, in one of the next frames, and for a kind the
// game does not have. The pictures are kept.
func (s *scene) thingDraw(id world.FittingID) func(rl.Rectangle) {
	tex, ok := s.thumbs.things[id]
	if !ok {
		s.askThing(id)
		return nil
	}
	return drawnUpright(tex)
}

// askThing asks for the picture of a kind that has none yet.
func (s *scene) askThing(id world.FittingID) {
	t := &s.thumbs
	if _, ok := t.things[id]; !ok && len(t.asked) < world.MaxFittingsCell && !slices.Contains(t.asked, id) {
		t.asked = append(t.asked, id)
	}
}

// drawnUpright draws a picture that was drawn into a texture, which is
// upside down.
func drawnUpright(tex rl.RenderTexture2D) func(rl.Rectangle) {
	src := rl.NewRectangle(0, 0, float32(tex.Texture.Width), -float32(tex.Texture.Height))
	return func(box rl.Rectangle) {
		rl.DrawTexturePro(tex.Texture, src, box, rl.NewVector2(0, 0), 0, rl.White)
	}
}

// thumbDraw gives a slot's drawing of a shape: its thumbnail, or its main
// block's tile until the thumbnail is drawn. nil for no shape.
func (s *scene) thumbDraw(sh *build.Shape) func(rl.Rectangle) {
	if sh == nil {
		return nil
	}
	if tex, ok := s.thumbs.shown[sh]; ok {
		return drawnUpright(tex)
	}
	src := tileSource(sh.Block)
	return func(box rl.Rectangle) {
		rl.DrawTexturePro(s.atlas, src, box, rl.NewVector2(0, 0), 0, rl.White)
	}
}
