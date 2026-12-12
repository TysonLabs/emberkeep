// Command emberkeep is the game client. It generates the valley, draws all of
// it, and lets you fly a camera through it.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

const (
	windowWidth  = 1280
	windowHeight = 720

	moveSpeed      = 16.0  // blocks per second (8 m/s)
	fastMultiplier = 5.0   // while the fast key is held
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
	flag.Parse()
	if *seed > 1<<32-1 {
		fmt.Fprintln(os.Stderr, "emberkeep: -seed must fit in 32 bits")
		os.Exit(2)
	}
	if err := run(uint32(*seed), *screenshot); err != nil {
		fmt.Fprintln(os.Stderr, "emberkeep:", err)
		os.Exit(1)
	}
}

// startCamera stands on the south shore, above the ground, looking north
// across the lake to the peak.
func startCamera(seed uint32) flycam.Camera {
	const x, z = world.WorldSizeX/2 - 30, world.WorldSizeZ / 5
	cam := flycam.Camera{X: x, Y: float32(worldgen.Height(seed, x, z) + 24), Z: z}
	cam.LookAt(world.WorldSizeX/2, worldgen.WaterLevel+14, world.WorldSizeZ*0.62)
	return cam
}

func run(seed uint32, screenshot string) error {
	valley := worldgen.Generate(seed)
	cam := startCamera(seed)

	// Mesh on every core but one, which is left for drawing. The chunks near
	// the camera go first, so the view fills in from the middle outwards.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	chunks := world.ChunksNearestFirst(float64(cam.X), float64(cam.Y), float64(cam.Z))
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
			update(&cam, captured, rl.GetFrameTime())
		}

		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(135, 190, 235, 255))
		sc.draw(&cam)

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

		rl.DrawText("WASD move   Space/Shift up/down   Ctrl fast   Tab free the mouse   Esc quit", 12, 12, 18, rl.RayWhite)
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

// update applies one frame of keyboard and mouse input to the camera.
func update(cam *flycam.Camera, captured bool, dt float32) {
	if captured {
		d := rl.GetMouseDelta()
		cam.Look(d.X*mouseSpeed, -d.Y*mouseSpeed)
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
	step := moveSpeed * dt
	if rl.IsKeyDown(rl.KeyLeftControl) {
		step *= fastMultiplier
	}
	cam.Move(axis(rl.KeyW, rl.KeyS)*step, axis(rl.KeyD, rl.KeyA)*step, axis(rl.KeySpace, rl.KeyLeftShift)*step)
}
