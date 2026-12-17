package figure

import rl "github.com/gen2brain/raylib-go/raylib"

// Canvas is a picture drawn into, the size of a view, laid on the window
// afterwards: so a view keeps its own depth and its own shape.
type Canvas struct {
	rt   rl.RenderTexture2D
	w, h int32
}

// Begin starts drawing into the canvas, made the size asked.
func (c *Canvas) Begin(w, h int32) {
	if c.rt.ID == 0 || c.w != w || c.h != h {
		c.Unload()
		c.rt, c.w, c.h = rl.LoadRenderTexture(max(1, w), max(1, h)), w, h
	}
	rl.BeginTextureMode(c.rt)
}

func (c *Canvas) End() { rl.EndTextureMode() }

// Lay draws the canvas onto the window, in a box.
func (c *Canvas) Lay(box rl.Rectangle) { c.LayTint(box, rl.White) }

// LayTint draws the canvas onto the window, in a box, through a tint: a
// see-through one lays it at part strength.
func (c *Canvas) LayTint(box rl.Rectangle, tint rl.Color) {
	src := rl.NewRectangle(0, 0, float32(c.w), -float32(c.h)) // the picture is upside down
	rl.DrawTexturePro(c.rt.Texture, src, box, rl.Vector2{}, 0, tint)
}

func (c *Canvas) Unload() {
	if c.rt.ID != 0 {
		rl.UnloadRenderTexture(c.rt)
		c.rt = rl.RenderTexture2D{}
	}
}

// Texture gives the canvas's picture, upside down as drawn.
func (c *Canvas) Texture() rl.Texture2D { return c.rt.Texture }
