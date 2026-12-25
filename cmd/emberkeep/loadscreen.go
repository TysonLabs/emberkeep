package main

import (
	"bytes"
	_ "embed"
	"errors"
	"image/jpeg"
	"math"
	"math/rand/v2"
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/client"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The loading screen (#545): a picture, what is being done, a bar and a tip.
// It is there from the first moment of the game until the player comes into
// the world (arrival.go), and over a travel that takes a while.

//go:embed art/loading/keep.jpg
var loadingPicture []byte

// loadTips are the tips, one a start. A child of six may read them.
var loadTips = []string{
	"Press Tab to open the Guide.",
	"Press F to talk to somebody and to use things.",
	"Press B to change between building and fighting.",
	"Hold Left Alt to use the mouse pointer.",
	"Press P to look at your character.",
	"Press I to see what you carry.",
}

// loadStep is what is being done.
type loadStep int

const (
	stepMake   loadStep = iota // this program makes the land
	stepCome                   // the land comes from a server
	stepDraw                   // its chunks are meshed and sent to the graphics card
	stepNear                   // the plants and the fine detail near the player
	stepTravel                 // the next world comes
)

// words says it on the screen.
func (s loadStep) words() string {
	return [...]string{"Making the land", "Joining the world", "Building the land", "Adding the last details", "On the way"}[s]
}

// span gives the part of the bar a step fills, from and to.
func (s loadStep) span() (from, to float32) {
	switch s {
	case stepDraw:
		return 0.4, 0.9
	case stepNear:
		return 0.9, 1
	}
	return 0, 0.4
}

// unknown is the part of a step that is done when nobody can say.
const unknown = -1

// loadShare gives how full the bar is with a part of a step done, 0 to 1.
// A part nobody knows leaves it at the step's start.
func loadShare(s loadStep, part float32) float32 {
	from, to := s.span()
	return from + (to-from)*min(max(part, 0), 1)
}

// loadScreen draws the loading screen.
type loadScreen struct {
	hud     *ui.Kit
	picture rl.Texture2D
	tip     string
	offset  float32 // the player's UI size
	calm    bool    // reduced motion
	full    float32 // how full the bar has been: it never goes back
}

func newLoadScreen(hud *ui.Kit, s settings) *loadScreen {
	l := &loadScreen{hud: hud, tip: loadTips[rand.IntN(len(loadTips))], offset: s.uiOffset(), calm: s.ReducedMotion}
	if img, err := jpeg.Decode(bytes.NewReader(loadingPicture)); err == nil {
		i := rl.NewImageFromImage(img)
		l.picture = rl.LoadTextureFromImage(i)
		rl.UnloadImage(i)
		rl.SetTextureFilter(l.picture, rl.FilterBilinear)
	}
	return l
}

func (l *loadScreen) unload() {
	if l.picture.ID != 0 {
		rl.UnloadTexture(l.picture)
	}
}

// again empties the bar for the next world.
func (l *loadScreen) again() { l.full = 0 }

// fill moves the bar to a share, never back, and gives where it is.
func (l *loadScreen) fill(share float32) float32 {
	l.full = max(l.full, share)
	return l.full
}

// frame draws a whole frame of the screen, before there is a world.
func (l *loadScreen) frame(s loadStep, part float32) {
	rl.BeginDrawing()
	l.draw(s, part, false)
	rl.EndDrawing()
}

// covering gives the part of a picture w by h that fills a window sw by sh
// with no edge left bare and nothing stretched.
func covering(w, h, sw, sh float32) rl.Rectangle {
	k := min(w/sw, h/sh)
	return rl.NewRectangle((w-sw*k)/2, (h-sh*k)/2, sw*k, sh*k)
}

// draw draws the screen in a frame. With stalled, loading has stopped, and
// it offers the way out: it reports whether that was pressed.
func (l *loadScreen) draw(s loadStep, part float32, stalled bool) (quit bool) {
	k := l.hud
	k.SetScale(ui.AutoScale(rl.GetScreenWidth(), rl.GetScreenHeight(), l.offset))
	k.ShowOnly(!stalled)
	k.Hovers(false)
	k.Begin()
	defer k.End()
	k.Fill(ui.Ground)
	if l.picture.ID != 0 {
		sw, sh := float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())
		rl.DrawTexturePro(l.picture, covering(float32(l.picture.Width), float32(l.picture.Height), sw, sh), rl.NewRectangle(0, 0, sw, sh), rl.Vector2{}, 0, rl.White)
	}
	const wide, tall, pad = 640, 132, 6 * ui.Grid
	r := ui.Rect{X: (k.W() - wide) / 2, Y: k.H() - tall - 12*ui.Grid, W: wide, H: tall}
	k.PlainPanel(r)
	in := r.W - 2*pad
	if stalled {
		k.Label(r.X+pad, r.Y+pad, "The land has stopped loading", ui.Heading, ui.Strong, ui.Danger)
		k.Lines(r.X+pad, r.Y+pad+8*ui.Grid, in-200, "Close the game and start it again. The log says what happened.", ui.Body, ui.Plain, ui.Text)
		return k.Button(ui.Rect{X: r.X + r.W - pad - 180, Y: r.Y + (r.H-ui.ButtonHeight)/2, W: 180, H: ui.ButtonHeight}, "Close the game", ui.Primary, true)
	}
	k.Label(r.X+pad, r.Y+pad, s.words(), ui.Heading, ui.Strong, ui.Text)
	share := l.fill(loadShare(s, part))
	bar := ui.Rect{X: r.X + pad, Y: r.Y + pad + 9*ui.Grid, W: in, H: 4 * ui.Grid}
	k.Bar(bar, share, ui.Ember)
	if part == unknown && !l.calm {
		// Nobody can say how far it is: a light goes along the part of the
		// bar the step will fill, so it is seen that the game works.
		from, to := s.span()
		const long = 0.08
		at := from + (to-from-long)*float32(0.5-0.5*math.Cos(rl.GetTime()*2.2))
		k.Swatch(ui.Rect{X: bar.X + bar.W*at, Y: bar.Y, W: bar.W * long, H: bar.H}, ui.Ember)
	}
	k.Label(r.X+pad, bar.Y+bar.H+4*ui.Grid, l.tip, ui.Body, ui.Plain, ui.TextDim)
	return false
}

// coming counts the chunks of the world as they come, for the screen.
type coming struct{ got, all atomic.Int64 }

// part gives how much of the world has come, or unknown before the first of
// it. No world to count, as in a test, counts nothing.
func (c *coming) part() float32 {
	all := c.all.Load()
	if all <= 0 {
		return unknown
	}
	return float32(c.got.Load()) / float32(all)
}

func (c *coming) set(got, all int) {
	if c != nil {
		c.all.Store(int64(all))
		c.got.Store(int64(got))
	}
}

// errClosed says the player closed the window while the world was coming.
var errClosed = errors.New("the window was closed")

// enterBehind is enter with the loading screen showing. The world is made or
// fetched beside the drawing, so that the window lives.
func enterBehind(l *loadScreen, seed uint32) (client.Link, proto.Welcome, *world.World, []proto.Event, error) {
	type came struct {
		link    client.Link
		welcome proto.Welcome
		valley  *world.World
		early   []proto.Event
		err     error
	}
	c, done := new(coming), make(chan came, 1)
	go func() {
		var w came
		w.link, w.welcome, w.valley, w.early, w.err = enter(seed, c)
		done <- w
	}()
	step := stepMake
	if joinAddr != "" {
		step = stepCome
	}
	for {
		select {
		case w := <-done:
			return w.link, w.welcome, w.valley, w.early, w.err
		default:
		}
		if rl.WindowShouldClose() {
			// The world may still be on its way: it ends with the program.
			return nil, proto.Welcome{}, nil, nil, errClosed
		}
		l.frame(step, c.part())
	}
}

// drawLoadingDemo draws the loading screen over the picture for -menu
// loading, loading-join and loading-stopped.
func drawLoadingDemo(hud *ui.Kit, s settings) {
	step, part := stepDraw, float32(0.6)
	switch menuDemo {
	case "loading", "loading-stopped":
	case "loading-join":
		step, part = stepCome, unknown
	default:
		return
	}
	l := newLoadScreen(hud, s)
	defer l.unload()
	l.tip = loadTips[0]
	l.draw(step, part, menuDemo == "loading-stopped")
	rl.DrawRenderBatchActive() // before the picture is unloaded
}
