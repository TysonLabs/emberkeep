package impact

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// Health orbs and the light of a drink (#670). Sky blue, cream and gold only:
// red and orange are an enemy's danger. All of it is drawn see-through and
// small, never as added light, so that it hides no danger mark.

// The colours of healing.
var (
	HealSky   = rl.Color{R: 0x5C, G: 0xC8, B: 0xFF, A: 0xFF}
	HealCream = rl.Color{R: 0xFF, G: 0xF4, B: 0xDC, A: 0xFF}
	HealGold  = rl.Color{R: 0xF5, G: 0xC4, B: 0x51, A: 0xFF}
)

// OrbLook is a health orb to draw.
type OrbLook struct {
	At     [3]float64 // the middle of the droplet
	Ground float64    // the height of its pool of light
	Size   float64    // half its height, in blocks
	Share  float64    // how much of it shows
	Pool   bool       // it lies, and lights the ground under it
}

// DrinkLook is the light round a keeper who drinks a Health Potion.
type DrinkLook struct {
	Feet  [3]float64
	Age   float64 // seconds since the drink
	Lasts float64 // seconds its motes rise
}

const (
	drinkFlash = 0.45 // seconds the soft flash lasts
	drinkMotes = 9
	moteRise   = 1.1 // seconds one mote takes to rise
)

// orbDroplet is the outline of a droplet round 0, 0: round below, with a
// point at the top, 1 high.
var orbDroplet = func() (ps [][2]float64) {
	const round = 0.66 // the radius of its round part
	ps = append(ps, [2]float64{0, 1})
	for a := 35.0; a >= -215; a -= 25 {
		s, c := math.Sincos(a * math.Pi / 180)
		ps = append(ps, [2]float64{round * c, round*s - 0.34})
	}
	return ps
}()

// drinkMote is a small light of a drink.
type drinkMote struct {
	at          [3]float64
	size, share float64
}

// motes gives the motes of a drink: each rises round the keeper and fades, one
// after another. With reduced motion there are none.
func (d DrinkLook) motes(still bool) (out []drinkMote) {
	if still || d.Age < 0 {
		return nil
	}
	for i := range drinkMotes {
		from := 0.07 * float64(i)
		t := d.Age - from
		if t < 0 || d.Age-math.Mod(t, moteRise) > d.Lasts-moteRise {
			continue // not begun, or it would not be over in time
		}
		k := math.Mod(t, moteRise) / moteRise
		s, c := math.Sincos(float64(i)*2.4 + 1.5*k)
		out = append(out, drinkMote{
			at:    [3]float64{d.Feet[0] + 0.55*c, d.Feet[1] + 0.3 + 0.35*float64(i%3) + 1.3*k, d.Feet[2] + 0.55*s},
			size:  0.12 * (1 - 0.4*k),
			share: 0.85 * math.Sin(math.Pi*k),
		})
	}
	return out
}

// DrawOrbs draws the health orbs and the light of drinks.
func DrawOrbs(lens rl.Camera3D, f *Frames, orbs []OrbLook, drinks []DrinkLook) {
	if len(orbs)+len(drinks) == 0 || f == nil || f.glow.ID == 0 {
		return
	}
	right, up := facingEye(lens)
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	beginSeeThrough()
	batch(f.glow.ID, func() {
		glow := func(at [3]float64, side float64, c rl.Color) { quadUV(at, right, up, side, side, c, 0, 0, 1, 1) }
		for _, o := range orbs {
			if o.Pool {
				pool := [3]float64{o.At[0], o.Ground + lootFoot, o.At[2]}
				quadUV(pool, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, 5*o.Size, 5*o.Size, withShare(HealSky, 0.5*o.Share), 0, 0, 1, 1)
			}
			glow(o.At, 5*o.Size, withShare(HealSky, 0.45*o.Share))
			// A dark line round the gold parts it from snow and sky.
			droplet(o.At, right, up, 1.28*o.Size, withShare(lootOutline, 0.8*o.Share))
			droplet(o.At, right, up, 1.16*o.Size, withShare(HealGold, o.Share))
			droplet(o.At, right, up, 0.92*o.Size, withShare(HealSky, o.Share))
			core := o.At
			core[1] -= 0.3 * o.Size
			glow(core, 1.05*o.Size, withShare(HealCream, o.Share))
		}
		for _, d := range drinks {
			if d.Age < drinkFlash {
				at := d.Feet
				at[1] += 1
				// Before the body, which else hides it.
				eye := unit([3]float64{float64(lens.Position.X) - at[0], float64(lens.Position.Y) - at[1], float64(lens.Position.Z) - at[2]}, up)
				for i := range at {
					at[i] += 0.6 * eye[i]
				}
				glow(at, 3, withShare(HealSky, 0.6*(1-d.Age/drinkFlash)))
			}
			for _, m := range d.motes(reducedMotion) {
				glow(m.at, 3.2*m.size, withShare(HealSky, 0.6*m.share))
				glow(m.at, 1.5*m.size, withShare(HealCream, m.share))
			}
		}
	})
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}

// droplet adds a droplet that faces the eye, filled with the middle of the
// glow's picture, as badge does.
func droplet(at, right, up [3]float64, size float64, c rl.Color) {
	place := func(p [2]float64) (out [3]float64) {
		for i := range out {
			out[i] = at[i] + size*(right[i]*p[0]+up[i]*p[1])
		}
		return out
	}
	mid := place([2]float64{0, -0.3})
	for i := range orbDroplet {
		vertex(mid, c, 0.5, 0.5)
		vertex(place(orbDroplet[i]), c, 0.5, 0.5)
		vertex(place(orbDroplet[(i+1)%len(orbDroplet)]), c, 0.5, 0.5)
		vertex(mid, c, 0.5, 0.5)
	}
}
