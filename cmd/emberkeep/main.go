// Command emberkeep is the game client. It generates the valley, shows one
// chunk of it on the lake shore, and lets you fly a camera around it.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

const (
	windowWidth  = 1280
	windowHeight = 720

	moveSpeed      = 12.0  // blocks per second (6 m/s)
	fastMultiplier = 4.0   // while the fast key is held
	mouseSpeed     = 0.003 // radians per pixel of mouse movement

	// screenshotFrames is how many frames to draw before a -screenshot
	// capture, so the window has settled.
	screenshotFrames = 10
)

// The chunk on show: on the east shore of the lake, at water level.
const shownX, shownY, shownZ = 9, 0, 6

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

// upload sends a chunk mesh to the graphics card. The mesh must have at
// least one vertex.
func upload(m *mesh.Mesh) rl.Mesh {
	out := rl.Mesh{
		VertexCount:   int32(m.VertexCount()),
		TriangleCount: int32(m.VertexCount() / 3),
		Vertices:      &m.Positions[0],
		Texcoords:     &m.UVs[0],
		Normals:       &m.Normals[0],
		Colors:        &m.Colors[0],
	}
	rl.UploadMesh(&out, false)
	return out
}

func run(seed uint32, screenshot string) error {
	chunkMesh := mesh.Build(worldgen.Generate(seed), shownX, shownY, shownZ)
	if chunkMesh.Opaque.VertexCount() == 0 {
		return errors.New("the generated chunk has no visible faces")
	}

	rl.SetTraceLogLevel(rl.LogWarning)
	rl.SetConfigFlags(rl.FlagMsaa4xHint | rl.FlagVsyncHint)
	rl.InitWindow(windowWidth, windowHeight, "Emberkeep")
	defer rl.CloseWindow()
	if !rl.IsWindowReady() {
		return errors.New("could not open a window")
	}
	rl.SetTargetFPS(120)

	atlasImage := rl.NewImageFromImage(atlas.Image())
	texture := rl.LoadTextureFromImage(atlasImage)
	rl.UnloadImage(atlasImage)
	if texture.ID == 0 {
		return errors.New("could not load the block texture atlas")
	}
	// Point filtering keeps the 32×32 pixels crisp.
	rl.SetTextureFilter(texture, rl.FilterPoint)

	material := rl.LoadMaterialDefault()
	rl.SetMaterialTexture(&material, rl.MapDiffuse, texture)
	defer rl.UnloadMaterial(material) // also unloads the texture

	gpuMesh := upload(&chunkMesh.Opaque)
	defer rl.UnloadMesh(&gpuMesh)
	var waterMesh rl.Mesh
	hasWater := chunkMesh.Water.VertexCount() > 0
	if hasWater {
		waterMesh = upload(&chunkMesh.Water)
		defer rl.UnloadMesh(&waterMesh)
	}

	// Start outside one corner of the chunk, looking at its middle.
	cam := flycam.Camera{X: -18, Y: 40, Z: -18}
	cam.LookAt(world.ChunkSize/2, 12, world.ChunkSize/2)

	captured := screenshot == ""
	if captured {
		rl.DisableCursor()
	}

	for frame := 0; !rl.WindowShouldClose(); frame++ {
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

		fx, fy, fz := cam.Forward()
		rl.BeginDrawing()
		rl.ClearBackground(rl.NewColor(135, 190, 235, 255))
		rl.BeginMode3D(rl.Camera3D{
			Position:   rl.NewVector3(cam.X, cam.Y, cam.Z),
			Target:     rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
			Up:         rl.NewVector3(0, 1, 0),
			Fovy:       60,
			Projection: rl.CameraPerspective,
		})
		rl.DrawMesh(gpuMesh, material, rl.MatrixIdentity())
		if hasWater {
			// Water is see-through, so it is drawn after everything solid.
			rl.DrawMesh(waterMesh, material, rl.MatrixIdentity())
		}
		rl.EndMode3D()

		if screenshot != "" && frame >= screenshotFrames {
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

		rl.DrawText("WASD move   Space/Shift up/down   Ctrl fast   Tab free the mouse   Esc quit", 12, 12, 18, rl.RayWhite)
		rl.DrawText(fmt.Sprintf("%d faces   %d fps", (chunkMesh.Opaque.VertexCount()+chunkMesh.Water.VertexCount())/6, rl.GetFPS()), 12, 36, 18, rl.RayWhite)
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
