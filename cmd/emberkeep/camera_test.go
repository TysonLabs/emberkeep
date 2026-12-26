package main

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// column puts a stone column up from the floor at blocks from the player.
func column(g *game, dx, dz int) {
	for y := 11; y < 30; y++ {
		g.valley.Set(int(math.Floor(g.player.Pos[0]))+dx, y, int(math.Floor(g.player.Pos[2]))+dz, world.Stone)
	}
}

func camAt(g *game) [3]float64 {
	return [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
}

// boomNow is how far behind the point it turns about the camera is.
func boomNow(g *game) float64 {
	at := g.eye
	at[1] += g.follow.lift
	return dist(camAt(g), at)
}

// frame passes a frame of a sixtieth of a second for the camera.
func frame(g *game) {
	g.easeCamera(1.0 / 60)
	g.aim()
}

// Turned past a column, the camera goes in and out in steps no eye takes for
// a jump, and is never in the column or behind it (#641).
func TestTheCameraGoesInAndOutSmoothly(t *testing.T) {
	g := placedGame(t, 0, 0)
	column(g, -4, 0)
	g.cam.Look(-math.Pi/2, 0)
	frame(g)
	was, least := boomNow(g), boomLength
	if was < boomLength-1 {
		t.Fatalf("clear of the column the camera is %.2f behind", was)
	}
	for i := range 180 {
		g.cam.Look(float32(math.Pi/180), 0) // 60 degrees a second
		frame(g)
		now := boomNow(g)
		if math.Abs(now-was) > 1.3 {
			t.Errorf("frame %d: the camera went from %.2f to %.2f behind in one frame", i, was, now)
		}
		least, was = min(least, now), now
		eye := g.eye
		eye[1] += g.follow.lift
		if back := g.camBack(); view.Sight(g.valley, eye, back, now) < now {
			t.Errorf("frame %d: the column is between the player and the camera", i)
		}
	}
	if least > 4 {
		t.Errorf("before the column the camera came to %.2f, want it before the column", least)
	}
	if was < boomLength-1 {
		t.Errorf("past the column it is %.2f behind, want it back out", was)
	}
}

// Under a door the point the camera turns about comes down smoothly too.
func TestTheCameraComesDownUnderACeilingSmoothly(t *testing.T) {
	g := placedGame(t, 0, 0)
	x, z := int(math.Floor(g.player.Pos[0])), int(math.Floor(g.player.Pos[2]))
	frame(g)
	open := g.follow.lift
	for dz := -3; dz <= 3; dz++ {
		for dx := 0; dx < 12; dx++ {
			g.valley.Set(x+dx, int(g.player.Pos[1])+4, z+dz, world.Stone)
		}
	}
	for range 60 {
		frame(g)
	}
	low := g.follow.lift
	if !(low < open) {
		t.Fatalf("the lift is %.2f under the ceiling and %.2f in the open", low, open)
	}
	for dz := -3; dz <= 3; dz++ {
		for dx := 0; dx < 12; dx++ {
			g.valley.Set(x+dx, int(g.player.Pos[1])+4, z+dz, world.Air)
		}
	}
	frame(g)
	if up := g.follow.lift - low; up > 0.1 {
		t.Errorf("out of the door the view rose %.2f in one frame", up)
	}
}

// Put elsewhere, the camera is in place at once.
func TestTheCameraIsInPlaceAtOnceAfterAJump(t *testing.T) {
	g := placedGame(t, 0, 0)
	column(g, -2, 0)
	for range 30 {
		frame(g)
	}
	if boomNow(g) > 2 {
		t.Fatalf("against the column it is %.2f behind", boomNow(g))
	}
	g.player.Pos[2] += 20
	g.eye[2] += 20
	frame(g)
	if boomNow(g) < boomLength-0.5 {
		t.Errorf("after the jump it is %.2f behind", boomNow(g))
	}
}

// With a wall at the player's back the body does not fill the view, and in
// the open it is whole.
func TestTheBodyFadesWhenTheCameraIsClose(t *testing.T) {
	g := placedGame(t, 0, 0)
	frame(g)
	if f := g.ownFade(); f != 0 {
		t.Errorf("in the open the body has faded %.2f", f)
	}
	column(g, -1, 0)
	for range 60 {
		frame(g)
	}
	if f := g.ownFade(); f < 1 {
		t.Errorf("with the camera %.2f from the eye the body has faded only %.2f", dist(camAt(g), g.eye), f)
	}
}

// In fighting mode a shot meets what is under the reticle, near and far, with
// a wall beside the player, and with one at their back that brings the camera
// in.
func TestAShotMeetsWhatIsUnderTheReticle(t *testing.T) {
	for name, walls := range map[string][][2]int{
		"open": nil, "wall on the left": {{-1, -1}, {0, -1}, {1, -1}, {2, -1}}, "wall on the right": {{-1, 1}, {0, 1}, {1, 1}, {2, 1}}, "wall behind": {{-1, 0}, {-2, 0}},
	} {
		for _, far := range []int{3, 6, 12, 22} {
			for _, pitch := range []float64{-6, 0, 6} {
				g := placedGame(t, 0, pitch)
				for _, w := range walls {
					column(g, w[0], w[1])
				}
				for dz := -2; dz <= 2; dz++ {
					column(g, far, dz)
				}
				for range 60 {
					frame(g)
				}
				at := g.reticle(24, false)
				chest := g.chestNow()
				face := math.Floor(g.player.Pos[0]) + float64(far)
				if math.Abs(at[0]-face) > 1e-3 || offLine(g, at) > 0.01 {
					t.Errorf("%s, %d away at %v°: aimed at %.2f, want the reticle's place on the face at x %.0f", name, far, pitch, at, face)
					continue
				}
				way := minus(at, chest)
				length := math.Sqrt(dot3(way, way))
				for a := range way {
					way[a] /= length
				}
				if got := view.Sight(g.valley, chest, way, length+1); math.Abs(got-length) > 0.01 {
					t.Errorf("%s, %d away at %v°: the shot stops after %.2f of %.2f blocks", name, far, pitch, got, length)
				}
			}
		}
	}
}

// The face that is lit is the one that gets the block: the first the player
// sees from the camera, and the block goes on the camera's side of it, also
// with the camera brought in by a wall, thin or whole.
func TestTheLitFaceGetsTheBlock(t *testing.T) {
	for _, back := range []string{"open", "wall", "thin wall"} {
		for _, pitch := range []float64{-35, -15, 0, 10} {
			g := placedGame(t, 0, pitch)
			g.mode = building
			x, y, z := int(math.Floor(g.player.Pos[0])), int(math.Floor(g.player.Pos[1])), int(math.Floor(g.player.Pos[2]))
			for dz := -6; dz <= 6; dz++ {
				column(g, 5, dz)
				switch back {
				case "wall":
					column(g, -3, dz)
				case "thin wall":
					for dy := range 12 {
						g.valley.PutPieces(x-3, y+dy, z+dz, world.Stone, func(sx, _, _ int) bool { return sx < 2 })
					}
				}
			}
			for range 60 {
				frame(g)
			}
			hit := g.lookAt(0, 0, 16.0/9)
			if hit.before == hit.hit || (hit.hit == [3]int{}) {
				t.Errorf("%s at %v°: nothing is lit", back, pitch)
				continue
			}
			if hit.hit[0] < x-2 {
				t.Errorf("%s at %v°: the lit block %v is behind the player at x %d", back, pitch, hit.hit, x)
			}
			// The block goes on the lit face: the point the line meets is on
			// it, on the reticle's line, and the place is on the camera's side.
			at, face := hit.face.At, math.Floor(g.player.Pos[0])+5
			if hit.hit[1] >= 11 && hit.hit[0] == x+5 && (math.Abs(at[0]-face) > 1e-3 || hit.before != [3]int{x + 4, hit.hit[1], hit.hit[2]}) {
				t.Errorf("%s at %v°: lit %v at %.2f gets the block at %v", back, pitch, hit.hit, at, hit.before)
			}
			if off := offLine(g, at); off > 0.01 {
				t.Errorf("%s at %v°: the lit place is %.3f blocks off the reticle's line", back, pitch, off)
			}
		}
	}
}

func TestTheCameraTurnsSmoothlyPastAThinWall(t *testing.T) {
	g := placedGame(t, 0, 0)
	x, z := int(g.eye[0]), int(g.eye[2])
	for y := 11; y < 30; y++ {
		g.valley.PutPieces(x-4, y, z, world.Stone, func(sx, _, _ int) bool { return sx == 4 })
	}
	g.cam.Look(-math.Pi/2, 0)
	frame(g)
	for range 180 {
		was := boomNow(g)
		g.cam.Look(float32(math.Pi/180), 0)
		frame(g)
		if now := boomNow(g); math.Abs(now-was) > 1.3 {
			t.Fatalf("camera jumped from %.2f to %.2f blocks in one frame", was, now)
		}
	}
}
