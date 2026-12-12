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
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

const (
	windowWidth  = 1280
	windowHeight = 720

	flySpeed       = 16.0  // blocks per second (8 m/s) with the fly camera
	fastMultiplier = 5.0   // while the fast key is held, when flying
	mouseSpeed     = 0.003 // radians per pixel of mouse movement

	// The third-person camera's distance behind the player, in blocks.
	boom = 9.0
	// boomLift raises the point the third-person camera turns about above
	// the eye, so the character stands below the middle of the screen and
	// does not hide what the player is looking at.
	boomLift = 1.2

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
	third := flag.Bool("third", false, "start in the third-person view")
	flag.Parse()
	if *seed > 1<<32-1 {
		fmt.Fprintln(os.Stderr, "emberkeep: -seed must fit in 32 bits")
		os.Exit(2)
	}
	if math.IsNaN(*startX) || math.IsNaN(*startZ) {
		fmt.Fprintln(os.Stderr, "emberkeep: -x and -z must be numbers")
		os.Exit(2)
	}
	if err := run(uint32(*seed), *screenshot, *startX, *startZ, *third); err != nil {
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

	third bool // on foot: look from behind the player, not through their eyes
	// swing is how far the third-person camera has been turned away from
	// straight behind the character, in radians. Positive is to the right.
	swing float64

	clock    physics.Clock
	from, to [3]float64 // the eye before and after the latest tick
	eye      [3]float64 // the eye as drawn this frame, between those two
	facing   float32    // the way the body faces and walks
	gait     view.Gait
}

// newGame stands the player on the ground at the column (x, z), or the
// nearest one inside the world, facing the lake and the peak beyond it.
func newGame(valley *world.World, x, z float64) *game {
	g := &game{valley: valley}
	g.player = physics.Spawn(valley, x, z)
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.cam = flycam.Camera{X: float32(g.to[0]), Y: float32(g.to[1]), Z: float32(g.to[2])}
	g.cam.LookAt(world.WorldSizeX/2, worldgen.WaterLevel+14, world.WorldSizeZ*0.62)
	g.facing = g.cam.Yaw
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
	g.to, g.eye = g.from, g.from
	g.clock = physics.Clock{}
	g.facing, g.swing = g.cam.Yaw, 0
}

// toggleThird switches between first person and third person. The character
// turns to face the way the camera looks.
func (g *game) toggleThird() {
	g.third = !g.third
	g.facing, g.swing = g.cam.Yaw, 0
}

// aim puts the camera where this frame is seen from. On foot that is the
// eye, or in third person a point above and behind it on the line of sight,
// as far as the boom reaches before something solid is in the way.
func (g *game) aim() {
	if g.flying {
		return
	}
	at := g.eye
	if g.third {
		fx, fy, fz := g.cam.Forward()
		back := [3]float64{-float64(fx), -float64(fy), -float64(fz)}
		at[1] += view.Reach(g.valley, at, [3]float64{0, 1, 0}, boomLift)
		reach := view.Reach(g.valley, at, back, boom)
		at = [3]float64{at[0] + back[0]*reach, at[1] + back[1]*reach, at[2] + back[2]*reach}
	}
	g.cam.X, g.cam.Y, g.cam.Z = float32(at[0]), float32(at[1]), float32(at[2])
}

// figure returns the character to draw, or nil when the view is through the
// character's own eyes.
func (g *game) figure() *figure {
	if !g.flying && !g.third {
		return nil
	}
	return &figure{
		x:     float32(g.eye[0]),
		y:     float32(g.eye[1] - physics.EyeHeight),
		z:     float32(g.eye[2]),
		yaw:   g.facing,
		swing: float32(g.gait.Swing()),
	}
}

// update applies one frame of keyboard and mouse input.
func (g *game) update(captured bool, dt float32) {
	// In third person, holding the free-look key turns the camera round the
	// character without turning the character.
	freeLook := g.third && !g.flying && rl.IsKeyDown(rl.KeyLeftAlt)
	if captured {
		d := rl.GetMouseDelta()
		g.cam.Look(d.X*mouseSpeed, -d.Y*mouseSpeed)
		if freeLook {
			g.swing = view.Wrap(g.swing + float64(d.X*mouseSpeed))
		}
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
		g.gait.Advance(0, float64(dt)) // the body stands where it was left
		step := flySpeed * dt
		if fast {
			step *= fastMultiplier
		}
		g.cam.Move(forward*step, right*step, axis(rl.KeySpace, rl.KeyLeftShift)*step)
		return
	}

	// Walking on with the camera turned away brings it back behind the
	// character. The character keeps its heading; the camera moves.
	if g.swing != 0 && !freeLook && (forward != 0 || right != 0) {
		settled := view.Settle(g.swing, float64(dt))
		g.cam.Look(float32(settled-g.swing), 0)
		g.swing = settled
	}
	g.facing = g.cam.Yaw - float32(g.swing)

	// The body moves in fixed ticks. The view is drawn part of the way
	// between the last two, so it is smooth at any frame rate.
	in := physics.Input{
		Forward: float64(forward),
		Right:   float64(right),
		Yaw:     float64(g.facing),
		Jump:    rl.IsKeyDown(rl.KeySpace),
		Sprint:  fast,
	}
	ticks, into := g.clock.Advance(float64(dt))
	for i := 0; i < ticks; i++ {
		g.from = g.to
		g.player.Step(g.valley, in)
		g.to = eye(&g.player)
	}
	for a := range g.eye {
		g.eye[a] = g.from[a] + (g.to[a]-g.from[a])*into
	}
	g.gait.Advance(math.Hypot(g.player.Vel[0], g.player.Vel[2]), float64(dt))
}

// underwater reports whether the camera is in water.
func (g *game) underwater() bool {
	x, y, z := math.Floor(float64(g.cam.X)), math.Floor(float64(g.cam.Y)), math.Floor(float64(g.cam.Z))
	return g.valley.At(int(x), int(y), int(z)) == world.Water
}

func run(seed uint32, screenshot string, x, z float64, third bool) error {
	valley := worldgen.Generate(seed)
	g := newGame(valley, x, z)
	g.third = third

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
			if rl.IsKeyPressed(rl.KeyV) && !g.flying {
				g.toggleThird()
			}
			g.update(captured, rl.GetFrameTime())
		}
		g.aim()

		rl.BeginDrawing()
		sc.draw(&g.cam, g.underwater(), g.figure(), g.third && !g.flying)

		if screenshot != "" && done {
			if settled++; settled > screenshotFrames {
				// Capture before the frame is presented, without the overlay.
				// Flat shapes (the reticule, the underwater tint) are queued
				// until the frame ends. Send them now so they are in the image.
				rl.DrawRenderBatchActive()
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

		help := "WASD walk   Space jump or swim up   Ctrl sprint   V third person   F fly   Tab free the mouse   Esc quit"
		if g.third {
			help = "WASD walk   Space jump or swim up   Ctrl sprint   V first person   Alt look round   F fly   Tab free the mouse   Esc quit"
		}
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
