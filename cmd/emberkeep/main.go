// Command emberkeep is the game client. It generates the valley, draws all of
// it, and lets you walk, swim and fly through it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

const (
	windowWidth  = 1280
	windowHeight = 720

	flySpeed       = 16.0  // blocks per second (8 m/s) with the fly camera
	fastMultiplier = 5.0   // while the fast key is held, when flying
	mouseSpeed     = 0.003 // radians per pixel of mouse movement

	// screenshotFrames is how many frames to draw after the last chunk has
	// loaded before a -screenshot capture, so the picture has settled.
	screenshotFrames = 10
)

func init() {
	// The window and the graphics context must stay on the main thread.
	runtime.LockOSThread()
}

func main() {
	seed := flag.Uint("seed", 1, "world seed")
	screenshot := flag.String("screenshot", "", "draw the start view, save it to this PNG file, and exit")
	startX := flag.Float64("x", world.WorldSizeX/2-30, "where to start, in blocks from the west edge")
	startZ := flag.Float64("z", world.WorldSizeZ/5, "where to start, in blocks from the south edge")
	flag.Parse()
	if *seed > 1<<32-1 {
		fmt.Fprintln(os.Stderr, "emberkeep: -seed must fit in 32 bits")
		os.Exit(2)
	}
	if math.IsNaN(*startX) || math.IsNaN(*startZ) {
		fmt.Fprintln(os.Stderr, "emberkeep: -x and -z must be numbers")
		os.Exit(2)
	}
	if err := run(uint32(*seed), *screenshot, *startX, *startZ); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(1)
	}
}

// game is the player and the camera that shows what they see.
type game struct {
	valley *world.World
	player physics.Player
	cam    flycam.Camera // the view; when walking it sits at the player's eye
	flying bool          // the free camera instead of the player's body

	clock    physics.Clock
	from, to [3]float64 // the eye before and after the latest tick
}

// newGame stands the player on the ground at the column (x, z), or the
// nearest one inside the world, facing the lake and the peak beyond it.
func newGame(valley *world.World, x, z float64) *game {
	g := &game{valley: valley}
	g.player = physics.Spawn(valley, x, z)
	g.from = eye(&g.player)
	g.to = g.from
	g.cam = flycam.Camera{X: float32(g.to[0]), Y: float32(g.to[1]), Z: float32(g.to[2])}
	g.cam.LookAt(world.WorldSizeX/2, worldgen.WaterLevel+14, world.WorldSizeZ*0.62)
	return g
}

func eye(p *physics.Player) [3]float64 {
	x, y, z := p.Eye()
	return [3]float64{x, y, z}
}

// toggleFlying switches between the player's body and the free camera. The
// camera starts at the eye. The body comes back at the camera, or at the
// nearest place to it where a body fits.
func (g *game) toggleFlying() {
	g.flying = !g.flying
	if g.flying {
		return
	}
	g.player = physics.Player{Pos: [3]float64{float64(g.cam.X), float64(g.cam.Y) - physics.EyeHeight, float64(g.cam.Z)}}
	g.player.Free(g.valley)
	g.from = eye(&g.player)
	g.to = g.from
	g.clock = physics.Clock{}
}

// update applies one frame of keyboard and mouse input.
func (g *game) update(captured bool, dt float32) {
	if captured {
		d := rl.GetMouseDelta()
		g.cam.Look(d.X*mouseSpeed, -d.Y*mouseSpeed)
	}
	axis := func(positive, negative int32) float32 {
		var v float32
		if rl.IsKeyDown(positive) {
			v++
		}
		if rl.IsKeyDown(negative) {
			v--
		}
		return v
	}
	forward, right := axis(rl.KeyW, rl.KeyS), axis(rl.KeyD, rl.KeyA)
	fast := rl.IsKeyDown(rl.KeyLeftControl)

	if g.flying {
		step := flySpeed * dt
		if fast {
			step *= fastMultiplier
		}
		g.cam.Move(forward*step, right*step, axis(rl.KeySpace, rl.KeyLeftShift)*step)
		return
	}

	// The body moves in fixed ticks. The view is drawn part of the way
	// between the last two, so it is smooth at any frame rate.
	in := physics.Input{
		Forward: float64(forward),
		Right:   float64(right),
		Yaw:     float64(g.cam.Yaw),
		Jump:    rl.IsKeyDown(rl.KeySpace),
		Sprint:  fast,
	}
	ticks, into := g.clock.Advance(float64(dt))
	for i := 0; i < ticks; i++ {
		g.from = g.to
		g.player.Step(g.valley, in)
		g.to = eye(&g.player)
	}
	g.cam.X = float32(g.from[0] + (g.to[0]-g.from[0])*into)
	g.cam.Y = float32(g.from[1] + (g.to[1]-g.from[1])*into)
	g.cam.Z = float32(g.from[2] + (g.to[2]-g.from[2])*into)
}

// underwater reports whether the camera is in water.
func (g *game) underwater() bool {
	x, y, z := math.Floor(float64(g.cam.X)), math.Floor(float64(g.cam.Y)), math.Floor(float64(g.cam.Z))
	return g.valley.At(int(x), int(y), int(z)) == world.Water
}

func run(seed uint32, screenshot string, x, z float64) error {
	valley := worldgen.Generate(seed)
	g := newGame(valley, x, z)

	// Mesh on every core but one, which is left for drawing. The chunks near
	// the player go first, so the view fills in from the middle outwards.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	chunks := world.ChunksNearestFirst(g.to[0], g.to[1], g.to[2])
	meshes := mesh.BuildAsync(ctx, valley, chunks, runtime.NumCPU()-1)

	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(windowWidth, windowHeight, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window")
	}
	rl.SetTargetFPS(120)

	sc, err := newScene()
	if err != nil {
		return err
	}
	defer sc.unload()

	captured := screenshot == ""
	if captured {
		rl.DisableCursor()
	}

	loaded, settled := 0, 0
	for !rl.WindowShouldClose() {
		loaded += sc.receive(meshes)
		done := loaded == len(chunks)

		if screenshot == "" {
			if rl.IsKeyPressed(rl.KeyTab) {
				captured = !captured
				if captured {
					rl.DisableCursor()
				} else {
					rl.EnableCursor()
				}
			}
			if rl.IsKeyPressed(rl.KeyF) {
				g.toggleFlying()
			}
			g.update(captured, rl.GetFrameTime())
		}

		rl.BeginDrawing()
		sc.draw(&g.cam, g.underwater())

		if screenshot != "" && done {
			if settled++; settled > screenshotFrames {
				// Capture before the frame is presented, without the overlay.
				shot := rl.LoadImageFromScreen()
				saved := rl.ExportImage(*shot, screenshot)
				rl.UnloadImage(shot)
				rl.EndDrawing()
				if !saved {
					return fmt.Errorf("could not save the screenshot to %s", screenshot)
				}
				return nil
			}
		}

		help := "WASD walk   Space jump or swim up   Ctrl sprint   F fly   Tab free the mouse   Esc quit"
		if g.flying {
			help = "WASD fly   Space/Shift up/down   Ctrl fast   F walk   Tab free the mouse   Esc quit"
		}
		rl.DrawText(help, 12, 12, 18, rl.RayWhite)
		status := fmt.Sprintf("%d faces   %d fps", sc.faces, rl.GetFPS())
		if !done {
			status = fmt.Sprintf("loading chunks %d/%d   %s", loaded, len(chunks), status)
		}
		rl.DrawText(status, 12, 36, 18, rl.RayWhite)
		rl.EndDrawing()
	}
	if screenshot != "" {
		return errors.New("the window closed before the screenshot was taken")
	}
	return nil
}
