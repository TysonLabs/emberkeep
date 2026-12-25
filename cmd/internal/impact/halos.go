package impact

import (
	"cmp"
	"math"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/glow"
)

// Drawing the halos of the creatures' glowing voxels (#557, "Colours and
// glow" in docs/models.md), the way the ability effects' halos are drawn:
// one batch of soft pictures that face the eye and add their light. What is
// in front of a halo hides it, and it writes no depth. The effects quality
// that draws no halos for the abilities draws none for creatures.

// MostHalos is the most creature halos drawn at once: the nearest ones.
const MostHalos = 160

// DrawHalos draws the halos of creatures. It must be called inside the 3D
// view, after everything solid and before the water and the telegraphs.
func DrawHalos(lens rl.Camera3D, f *Frames, halos []glow.Halo) {
	halos = halosShown(lens, halos)
	if len(halos) == 0 || f == nil || f.glow.ID == 0 {
		return
	}
	right, up := facingEye(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	beginGlow()
	batch(f.glow.ID, func() {
		for _, h := range halos {
			quadUV(haloAt(lens, h), right, up, 2*h.Radius, 2*h.Radius,
				rl.NewColor(h.Colour[0], h.Colour[1], h.Colour[2], haloAlpha(h)), 0, 0, 1, 1)
		}
	})
	rl.EndBlendMode()
	rl.SetTexture(0)
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

func haloAlpha(h glow.Halo) uint8 {
	return uint8(math.Round(255 * math.Max(0, math.Min(1, h.Strength))))
}

// haloAt is where a halo is drawn: a little nearer the eye than its middle,
// and never past half the way there.
func haloAt(lens rl.Camera3D, h glow.Halo) [3]float64 {
	to := [3]float64{float64(lens.Position.X) - h.At[0], float64(lens.Position.Y) - h.At[1], float64(lens.Position.Z) - h.At[2]}
	far := math.Sqrt(to[0]*to[0] + to[1]*to[1] + to[2]*to[2])
	if far < 1e-9 {
		return h.At
	}
	k := math.Min(h.Ahead/far, 0.5)
	return [3]float64{h.At[0] + to[0]*k, h.At[1] + to[1]*k, h.At[2] + to[2]*k}
}

// halosShown gives the halos to draw: none at a quality that draws no
// halos, else those with any light that are not behind the eye, and of too
// many the nearest MostHalos. It uses the room
// of the halos it is given.
func halosShown(lens rl.Camera3D, halos []glow.Halo) []glow.Halo {
	if len(halos) == 0 || !AbilityCapsOf(quality, reducedMotion).Glow {
		return nil
	}
	eye := [3]float64{float64(lens.Position.X), float64(lens.Position.Y), float64(lens.Position.Z)}
	ahead := unit([3]float64{float64(lens.Target.X) - eye[0], float64(lens.Target.Y) - eye[1], float64(lens.Target.Z) - eye[2]}, [3]float64{1, 0, 0})
	out := halos[:0]
	for _, h := range halos {
		front := (h.At[0]-eye[0])*ahead[0] + (h.At[1]-eye[1])*ahead[1] + (h.At[2]-eye[2])*ahead[2]
		if h.Radius > 0 && haloAlpha(h) > 0 && front > -h.Radius {
			out = append(out, h)
		}
	}
	if len(out) <= MostHalos {
		return out
	}
	far := func(h glow.Halo) float64 {
		x, y, z := h.At[0]-eye[0], h.At[1]-eye[1], h.At[2]-eye[2]
		return x*x + y*y + z*z
	}
	// The creatures come in no fixed order, so halos as far off as each
	// other go by their place: the same ones are kept each frame.
	slices.SortFunc(out, func(a, b glow.Halo) int {
		return cmp.Or(cmp.Compare(far(a), far(b)), slices.Compare(a.At[:], b.At[:]))
	})
	return out[:MostHalos]
}
