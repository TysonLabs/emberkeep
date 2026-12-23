package main

import (
	"sync/atomic"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep has light of its own. It is a deep yard of dark stone inside
// high walls: lit by the sky alone, its shade was near black at noon, and
// its halls were black at night between their fires. So its pale stone
// throws the sky's light on into the shade, warmer than the sky (keepFill),
// and indoors its fires and candles fill the room to the floor (keepIndoor).

// keepLight is where that light is: within reach of the Keep's middle,
// from its floor up. The zero keepLight is no Keep.
type keepLight struct{ x, z, reach, floor float32 }

// keepLightReach is how far from its middle the Keep's light is, in blocks:
// the yard and its walls, and not the Crag's side below them.
const keepLightReach = 236

// keepFillShare is how much of the sky's light, red, green and blue, the
// Keep's stone throws into shade. Less blue than red, or shade reads cold.
var keepFillShare = [3]float32{0.62, 0.48, 0.26}

// keepIndoor is the light of the Keep's fires indoors, at every hour.
var keepIndoor = [3]float32{0.30, 0.235, 0.165}

func keepLightOf(l worldgen.Land) keepLight {
	x, z, _, _, ok := l.KeepFar()
	if !ok {
		return keepLight{}
	}
	return keepLight{x: float32(x), z: float32(z), reach: keepLightReach, floor: float32(keep.MustShipped().Base() - 2)}
}

// keepFillAt is the light the Keep throws into shade in the look l: none by
// night, when the lamps and fires are the light.
func keepFillAt(l daytime.Look) [3]float32 {
	sky, _, _, _ := mesh.LightCode()
	for c := range sky {
		sky[c] *= l.SkyLight[c] * keepFillShare[c] * float32(1-min(max(float64(l.Stars), 0), 1))
	}
	return sky
}

// keepLitNow is the Keep's light in the land drawn, for what is lit block
// by block (topLight), on any goroutine.
var keepLitNow atomic.Pointer[keepLight]

func (s *scene) setKeepLight(k keepLight) {
	keepLitNow.Store(&k)
	shader := s.material.Shader
	rl.SetShaderValue(shader, s.keepLoc[0], []float32{k.x, k.z, k.reach, k.floor}, rl.ShaderUniformVec4)
	rl.SetShaderValue(shader, s.keepLoc[2], keepIndoor[:], rl.ShaderUniformVec3)
}

// topLight is mesh.TopLight with the Keep's own light, as the block shader
// adds it, so that what stands on the Keep's ground is lit as the ground is.
func topLight(w *world.World, x, y, z int) [3]uint8 {
	c := mesh.TopLight(w, x, y, z)
	k := keepLitNow.Load()
	if k == nil || k.reach == 0 || float32(y+1) < k.floor {
		return c
	}
	if dx, dz := float32(x)-k.x, float32(z)-k.z; dx*dx+dz*dz > k.reach*k.reach {
		return c
	}
	// How much of the sky reaches it, and of the sun: in the sun there is no
	// shade to fill.
	sky := [3]float32{0.46, 0.52, 0.62}
	lit := float32(c[0]) / 255
	open := min(lit/sky[0], 1)
	shade := 1 - min(max((lit-sky[0])/0.45, 0), 1)
	for i := range c {
		c[i] = uint8(min(float32(c[i])+255*sky[i]*keepFillShare[i]*open*shade, 255))
	}
	return c
}
