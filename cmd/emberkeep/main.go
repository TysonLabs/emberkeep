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
	// keyTurnSpeed is how fast the turn keys turn the character in third
	// person, in radians a second: half a turn a second.
	keyTurnSpeed = math.Pi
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
// wantsMouse reports whether the cursor should be hidden and the mouse turn
// the view. In third person that is while a mouse button is held. Otherwise
// it is the player's choice, toggled with a key.
func (g *game) wantsMouse(toggled bool) bool {
	if g.third && !g.flying {
		return g.controls().MouseCaptured
	}
	return toggled
}

// controls reads the third-person steering for this frame.
func (g *game) controls() view.Steering {
	return view.Steer(view.Controls{
		Forward:     float64(axis(rl.KeyW, rl.KeyS)),
		Turn:        float64(axis(rl.KeyD, rl.KeyA)),
		Strafe:      float64(axis(rl.KeyE, rl.KeyQ)),
		LeftButton:  rl.IsMouseButtonDown(rl.MouseButtonLeft),
		RightButton: rl.IsMouseButtonDown(rl.MouseButtonRight),
	})
}

// axis is 1 while the positive key is held, -1 for the negative key, and 0
// for both or neither.
func axis(positive, negative int32) float32 {
	var v float32
	if rl.IsKeyDown(positive) {
		v++
	}
	if rl.IsKeyDown(negative) {
		v--
	}
	return v
}

// update applies one frame of keyboard and mouse input. captured says the
// cursor is hidden and the mouse turns the view; wasCaptured says it was
// already hidden last frame, before any cursor lock recentered it.
func (g *game) update(captured, wasCaptured bool, dt float32) {
	var turn float32 // this frame's mouse turn, in radians
	if captured {
		d := rl.GetMouseDelta()
		d.X, d.Y = view.MouseDelta(wasCaptured, d.X, d.Y)
		turn = d.X * mouseSpeed
		g.cam.Look(turn, -d.Y*mouseSpeed)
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

	if g.third {
		st := g.controls()
		forward, right = float32(st.Forward), float32(st.Right)
		switch {
		case st.MouseTurnsCharacter:
			// The character faces where the camera looks, at once.
			g.swing = 0
		case captured:
			// Only the camera turned: it swings round the character.
			g.swing = view.Wrap(g.swing + float64(turn))
		}
		// The turn keys turn the character and the camera together.
		keyTurn := float32(st.KeyTurn) * keyTurnSpeed * dt
		g.cam.Look(keyTurn, 0)
		// Moving on with the camera swung away, and not being held there,
		// brings it back behind the character. The character keeps its
		// heading; the camera moves.
		moving := forward != 0 || right != 0 || keyTurn != 0
		if g.swing != 0 && moving && !captured {
			settled := view.Settle(g.swing, float64(dt))
			g.cam.Look(float32(settled-g.swing), 0)
			g.swing = settled
		}
	} else {
		g.swing = 0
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

	// toggled is the player's choice to let the mouse turn the view, where
	// that is a choice. captured is what the cursor is doing now.
	toggled, captured := true, false

	loaded, settled := 0, 0
	for !rl.WindowShouldClose() {
		loaded += sc.receive(meshes)
		done := loaded == len(chunks)

		if screenshot == "" {
			wasCaptured := captured
			if rl.IsKeyPressed(rl.KeyTab) {
				toggled = !toggled
			}
			if rl.IsKeyPressed(rl.KeyF) {
				g.toggleFlying()
			}
			if rl.IsKeyPressed(rl.KeyV) && !g.flying {
				g.toggleThird()
			}
			if want := g.wantsMouse(toggled); want != captured {
				captured = want
				if captured {
					rl.DisableCursor()
				} else {
					rl.EnableCursor()
				}
			}
			g.update(captured, wasCaptured, rl.GetFrameTime())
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
			help = "Right mouse turn   Left mouse look round   Both run   W S walk   A D turn   Q E strafe   Space jump   Ctrl sprint   V first person   F fly"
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
