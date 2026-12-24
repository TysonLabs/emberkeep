package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The Twists' own shapes (steeldraw.go, twistlook_ember.go) and the shared
// parts' (partsdraw.go) in the effects language (#479, docs/skills.md "The
// four beats"): another keeper's are fainter than the player's own, danger
// shows over all of them, and Low has fewer of the small ones. What a shape
// says stays: its form, its size, the line of its reach and its moment. All
// of it is drawn through the functions here.

// lightShare is what is kept of the opacity of the shapes drawn now, and
// dangerShows says that an enemy's warning shows in this frame. The scene is
// drawn by one thread.
var (
	lightShare  = 1.0
	dangerShows bool
)

// asWhose draws some shapes as the player's own, or as faint as a friend's.
func asWhose(faint bool, draw func()) {
	if faint {
		lightShare = impact.TunedBeats().Friend.AlphaShare
		defer func() { lightShare = 1 }()
	}
	draw()
}

// dimmed gives a colour as strong as the shapes drawn now.
func dimmed(c rl.Color) rl.Color {
	c.A = uint8(math.Round(float64(c.A) * lightShare))
	return c
}

// secondSlams throws up the ground where a slam's second blow lands
// (Aftershock), as the first does: its hit, the third of the four beats.
func (g *game) secondSlams(now float64) {
	was := g.slammed
	g.slammed = now
	for _, s := range g.spots {
		if s.Length <= 0 || !s.Patch || s.Family != progress.SwordShield {
			continue
		}
		hit := s.Until - aroundFlash // the server shows it a moment longer
		if !(was < hit && hit <= now) || now-hit > 0.25 {
			continue
		}
		area := combat.Area{Form: combat.Strip, At: s.At, Length: s.Length, Width: s.Width, Facing: s.Yaw}
		shape := &impact.Shape{Side: impact.Step}
		n := int(math.Ceil((s.Length + s.Width) / impact.Step))
		for i := -n; i <= n; i++ {
			for j := -n; j <= n; j++ {
				x, z := s.At[0]+float64(i)*impact.Step, s.At[2]+float64(j)*impact.Step
				if !area.Inside([3]float64{x, s.At[1], z}, 0) {
					continue
				}
				if y, ok := floorNear(g.valley, int(math.Floor(x)), int(math.Floor(z)), s.At[1]); ok {
					shape.Squares = append(shape.Squares, [3]float32{float32(x - impact.Step/2), y, float32(z - impact.Step/2)})
				}
			}
		}
		g.slamLands(friend(s.Who), impact.HitSeed(int64(g.at.realm), int64(s.ID)), shape, s.At, s.Yaw)
	}
}

// some gives how many of n small shapes of a kind show: half of a friend's,
// and half on Low.
func (s spotLook) some(n int) int {
	return fewer(n, s.faint, s.low)
}

// some is the same of a shot's.
func (s shotLook) some(n int) int { return fewer(n, s.friend, s.low) }

func fewer(n int, faint, low bool) int {
	k := float64(n)
	if faint {
		k *= impact.TunedBeats().Friend.CountShare
	}
	if low {
		k /= 2
	}
	return max(3, int(math.Ceil(k)))
}

// quad draws a flat four-sided face, both ways round.
func quad(a, b, c, d rl.Vector3, col rl.Color) {
	col = dimmed(col)
	rl.DrawTriangle3D(a, b, c, col)
	rl.DrawTriangle3D(a, c, d, col)
	rl.DrawTriangle3D(a, c, b, col)
	rl.DrawTriangle3D(a, d, c, col)
}

// rod draws a round bar, or a cone.
func rod(from, to rl.Vector3, wide, wideTo float32, sides int32, col rl.Color) {
	rl.DrawCylinderEx(from, to, wide, wideTo, sides, dimmed(col))
}

func orb(at rl.Vector3, r float32, rings, slices int32, col rl.Color) {
	rl.DrawSphereEx(at, r, rings, slices, dimmed(col))
}

func box(at rl.Vector3, w, h, d float32, col rl.Color) { rl.DrawCube(at, w, h, d, dimmed(col)) }

func boxV(at, size rl.Vector3, col rl.Color) { rl.DrawCubeV(at, size, dimmed(col)) }
