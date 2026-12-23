package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep alive (#369 K11, docs/keep.md "Alive"): birds circling its
// towers, its banners in the wind, the Spire's bell at dawn and dusk, the
// sun's shafts in the Great Hall and spray where its waterfalls land. All
// of it is this game's own: nothing is sent, and the numbers are in
// data/keep/alive.json (keep.Alive). The birds fly only in the empty air
// round their towers and never land (keep.Plan.BirdAt; a test holds it):
// the Keep is no animal's home.

// keepAlive is what makes the Keep alive in this land, where it stands.
type keepAlive struct {
	plan    *keep.Plan
	alive   *keep.Alive
	x, y, z float64      // the Keep's middle at the Crag's top, in the world
	falls   []keep.Fall  // the waterfalls
	cave    []keep.Fall  // the waterfalls in the great cavern (#433)
	windows []hallWindow // the Great Hall's windows, for the light shafts
	shaft   rl.Color     // the shafts' colour: warmer through stained glass
	hall    [2][3]float64
	tolling float64 // how startled the flocks are by the bell, 0 to 1
	// draughts are the hidden doors that breathe mist while closed, the
	// secrets' tell (#444), and w the world their blocks are read from.
	draughts []draught
	w        *world.World
}

// draught is a hidden door that breathes mist while it is closed: the
// middle of its face, the way out of it, and a block of it to see whether
// it is still closed.
type draught struct {
	at, out [3]float64
	cell    [3]int
}

// hallWindow is a column of lit window blocks in a wall of the Great
// Hall: its middle on the wall's outer face, its width and height, and the
// way out of the hall.
type hallWindow struct {
	at     [3]float64
	wide   float64
	high   float64
	out    [3]float64
	across [3]float64 // along the wall, a block long
}

// newKeepAlive readies the Keep's life in land l, reading the Great Hall's
// windows from the world w as it is. It gives nil with no Keep or no
// alive.json.
func newKeepAlive(l worldgen.Land, w *world.World) *keepAlive {
	p, err := keep.Shipped()
	if err != nil {
		return nil
	}
	a, err := keep.ShippedAlive()
	if err != nil {
		glog.Printf("the Keep's alive.json does not read: %v", err)
		return nil
	}
	mx, mz, _, _, _, _, ok := l.KeepMist() // the Keep's middle
	if !ok {
		return nil
	}
	x, z := float64(mx), float64(mz)
	k := &keepAlive{plan: p, alive: a, x: x, y: float64(p.Base()), z: z, falls: p.Falls(), cave: p.CaveFalls(), w: w}
	for _, r := range l.KeepSecrets().Rooms {
		if !r.Mist || len(r.Door) == 0 {
			continue
		}
		var mid [3]float64
		for _, c := range r.Door {
			mid[0] += float64(c.X) + 0.5
			mid[1] += float64(c.Y) + 0.5
			mid[2] += float64(c.Z) + 0.5
		}
		n := float64(len(r.Door))
		mid = [3]float64{mid[0] / n, mid[1] / n, mid[2] / n}
		out := [3]float64{float64(r.Front[0]) + 0.5 - mid[0], 0, float64(r.Front[2]) + 0.5 - mid[2]}
		if l := math.Hypot(out[0], out[2]); l > 0 {
			out[0], out[2] = out[0]/l, out[2]/l
		}
		at := [3]float64{mid[0] + out[0]*0.5, mid[1], mid[2] + out[2]*0.5}
		k.draughts = append(k.draughts, draught{at: at, out: out, cell: [3]int{r.Door[0].X, r.Door[0].Y, r.Door[0].Z}})
	}
	if h, ok := p.HallNamed(a.Shafts.Hall); ok {
		k.hall = [2][3]float64{
			{x + float64(h.Min[0]), k.y + float64(h.Base), z + float64(h.Min[1])},
			{x + float64(h.Max[0]), k.y + float64(h.Base+h.Height), z + float64(h.Max[1])},
		}
		k.windows = hallWindows(w, k.hall, h.Wall, h.Glass())
		k.shaft = rl.NewColor(255, 236, 196, 255)
		if h.Glass() == world.StainedGlass {
			k.shaft = rl.NewColor(255, 214, 172, 255) // amber through the coloured panes
		}
	}
	return k
}

// hallWindows finds the windows in the walls of the hall in the box b,
// whose walls are thick blocks thick: a window is a run of columns side
// by side along a wall with glass blocks (the hall's keep.Hall.Glass:
// stained glass in the Great Hall since K6) in the wall's thickness, as
// high as its tallest column, at the wall's outer face.
func hallWindows(w *world.World, b [2][3]float64, thick int, glass world.BlockID) []hallWindow {
	x0, y0, z0 := int(b[0][0]), int(b[0][1]), int(b[0][2])
	x1, y1, z1 := int(b[1][0]), int(b[1][1]), int(b[1][2])
	var out []hallWindow
	// One wall at a time: the column of its outer face, the way out, and
	// the run of columns along it.
	walls := []struct {
		face, from, to int
		alongX         bool
		out            [3]float64
	}{
		{z0, x0, x1, true, [3]float64{0, 0, -1}},     // north
		{z1 - 1, x0, x1, true, [3]float64{0, 0, 1}},  // south
		{x0, z0, z1, false, [3]float64{-1, 0, 0}},    // west
		{x1 - 1, z0, z1, false, [3]float64{1, 0, 0}}, // east
	}
	for _, wl := range walls {
		inward := -int(wl.out[0] + wl.out[2]) // +1 or -1, along the axis across the wall
		run, lo, hi := 0, y1, y0
		flush := func(end int) {
			if run > 0 {
				mid := float64(end) - float64(run)/2
				face := float64(wl.face) + 0.5 + (wl.out[0]+wl.out[2])*0.5
				at := [3]float64{mid, float64(lo+hi+1) / 2, face}
				across := [3]float64{1, 0, 0}
				if !wl.alongX {
					at, across = [3]float64{face, float64(lo+hi+1) / 2, mid}, [3]float64{0, 0, 1}
				}
				out = append(out, hallWindow{at: at, wide: float64(run), high: float64(hi - lo + 1), out: wl.out, across: across})
			}
			run, lo, hi = 0, y1, y0
		}
		for u := wl.from; u < wl.to; u++ {
			clo, chi := y1, y0
			for d := range max(thick, 1) {
				bx, bz := u, wl.face+inward*d
				if !wl.alongX {
					bx, bz = wl.face+inward*d, u
				}
				for y := y0; y < y1; y++ {
					if w.At(bx, y, bz) == glass {
						clo, chi = min(clo, y), max(chi, y)
					}
				}
			}
			if chi < clo {
				flush(u)
				continue
			}
			run++
			lo, hi = min(lo, clo), max(hi, chi)
		}
		flush(wl.to)
	}
	return out
}

// bellShare is how startled the flocks are at an hour: from the first
// toll it rises over a toll, holds while the bell tolls, and falls away
// over three tolls after the last. daySeconds is the server's real-time
// length of a whole day. The land's daytime and nighttime hours run at
// different rates, so elapsed time is measured through their day phase.
func (k *keepAlive) bellShare(hour, daySeconds float64) float64 {
	b := k.alive.Bell
	d := daytime.Built()
	ring := float64(b.Tolls) * b.Every
	best := 0.0
	for _, h := range b.Hours {
		since := daytime.Wrap(d.Phase(hour)-d.Phase(h)) * daySeconds
		var v float64
		switch {
		case since < b.Every:
			v = since / b.Every
		case since < ring:
			v = 1
		case since < ring+3*b.Every:
			v = 1 - (since-ring)/(3*b.Every)
		}
		best = math.Max(best, v)
	}
	return best
}

// update moves the Keep's life on to the hour: the bell.
func (k *keepAlive) update(hour, daySeconds float64) {
	if k == nil {
		return
	}
	k.tolling = k.bellShare(hour, daySeconds)
}

// windSway gives the block shader's wind: the time in its wave, the
// sway and the wave's seconds.
func (k *keepAlive) windSway(t float64) []float32 {
	if k == nil {
		return []float32{0, 0, 1}
	}
	w := k.alive.Wind
	return []float32{float32(math.Mod(t, w.Wave)), float32(w.Sway), float32(w.Wave)}
}

// birdShade is the colour of the Keep's birds by full day: dark, as crows
// and ravens against the sky.
var birdShade = [3]float32{0.16, 0.15, 0.17}

// drawBirds draws the flocks round the towers: each bird a body and two
// wings that beat and glide, dark against the sky, lit by the hour.
func (k *keepAlive) drawBirds(eye, ahead [3]float64, aspect float64, tint [3]float32, t float64) int {
	if k == nil {
		return 0
	}
	b := k.alive.Bell
	startle := 1 + (b.Startle-1)*k.tolling
	lift := b.Lift * k.tolling
	c := rl.NewColor(uint8(birdShade[0]*tint[0]*255), uint8(birdShade[1]*tint[1]*255), uint8(birdShade[2]*tint[2]*255), 255)
	drawn := 0
	rl.DrawRenderBatchActive()
	rl.DisableBackfaceCulling()
	for _, f := range k.alive.Flocks {
		fx, fz, _, out, low, high, ok := k.plan.FlockSpace(f, startle, lift)
		if !ok {
			continue
		}
		middle := [3]float64{k.x + fx, k.y + (low+high)/2, k.z + fz}
		if !view.InView(eye, ahead, fieldOfView*math.Pi/180, aspect, middle, out+(high-low)/2) {
			continue
		}
		span := f.Wingspan
		for i := range f.Birds {
			at, heading := k.plan.BirdAt(f, i, t, startle, lift)
			p := rl.NewVector3(float32(k.x+at[0]), float32(k.y+at[1]), float32(k.z+at[2]))
			// The bird heads along its circle; its wings beat, then it
			// glides with them out, a while each, its own way.
			fwd := rl.NewVector3(float32(math.Cos(heading)), 0, float32(math.Sin(heading)))
			right := rl.NewVector3(-fwd.Z, 0, fwd.X)
			beat := math.Sin(t*9 + float64(i)*1.7)
			if math.Sin(t*0.6+float64(i)) > 0.2 { // gliding, the wings a little up
				beat = 0.25
			}
			lift := float32(beat * span * 0.35)
			half := float32(span / 2)
			nose := rl.Vector3Add(p, rl.Vector3Scale(fwd, half*0.55))
			tail := rl.Vector3Add(p, rl.Vector3Scale(fwd, -half*0.6))
			for _, side := range []float32{1, -1} {
				tip := rl.Vector3Add(rl.Vector3Add(p, rl.Vector3Scale(right, side*half)), rl.NewVector3(0, lift, 0))
				tip = rl.Vector3Add(tip, rl.Vector3Scale(fwd, -half*0.25))
				rl.DrawTriangle3D(nose, tip, tail, c)
			}
			drawn++
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableBackfaceCulling()
	return drawn
}

// caveSprayTint is the light on the spray in the great cavern: the
// ember's, at every hour (#433).
var caveSprayTint = [3]float32{1, 0.86, 0.7}

// drawSpray draws the mist where each waterfall lands, and a little at
// its lip: white puffs, in cubes, rising, spreading and fading, lit by the hour;
// in the great cavern, by the ember's light.
func (k *keepAlive) drawSpray(lens rl.Camera3D, puff rl.Texture2D, tint [3]float32, t float64) {
	if k == nil || k.alive.Spray.Puffs == 0 {
		return
	}
	k.spray(lens, puff, k.falls, tint, 1, t)
	k.spray(lens, puff, k.cave, caveSprayTint, 2.4, t)
}

// spray draws the mist of the waterfalls falls, its puffs big times as
// big.
func (k *keepAlive) spray(lens rl.Camera3D, puff rl.Texture2D, falls []keep.Fall, tint [3]float32, big float64, t float64) {
	if len(falls) == 0 {
		return
	}
	sp := k.alive.Spray
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	c := rl.NewColor(uint8(225*tint[0]), uint8(232*tint[1]), uint8(240*tint[2]), 255)
	for fi, f := range falls {
		foot := [3]float64{k.x + f.X, k.y + float64(f.Foot), k.z + f.Z}
		lip := [3]float64{k.x + f.X, k.y + float64(f.Top), k.z + f.Z}
		for i := range sp.Puffs {
			own := float64((i*37+fi*11)%sp.Puffs) / float64(sp.Puffs)
			kk := math.Mod(t/sp.Life+own, 1)
			a := 2 * math.Pi * (own*7 + float64(i)*0.61)
			from, rise, spread, size := foot, sp.Rise*big, sp.Spread*big, (5+11*kk)*big
			if i%4 == 3 { // one puff in four is the lip's, smaller
				from, rise, spread, size = lip, sp.Rise*0.3, sp.Spread*0.4, 2+4*kk
			}
			at := rl.NewVector3(
				float32(from[0]+spread*kk*math.Cos(a)),
				float32(from[1]+rise*kk),
				float32(from[2]+spread*kk*math.Sin(a)))
			alpha := float32(0.6 * (1 - kk) * math.Min(1, kk*5))
			rl.DrawBillboard(lens, puff, at, float32(size), rl.Fade(c, alpha))
		}
	}
	rl.DrawRenderBatchActive()
	rl.EnableDepthMask()
}

// draughtNear is how near a hidden door the camera must be, in blocks,
// for its mist to be drawn.
const draughtNear = 64

// drawDraughts draws the mist that breathes out of the cracks of each
// closed hidden door with the tell (#444): small pale puffs drifting out
// of the door and up a little, fading.
func (k *keepAlive) drawDraughts(lens rl.Camera3D, glow rl.Texture2D, eye [3]float64, tint [3]float32, t float64) {
	if k == nil || len(k.draughts) == 0 || k.w == nil {
		return
	}
	const puffs, life = 14, 3.0
	c := rl.NewColor(uint8(200*tint[0]), uint8(214*tint[1]), uint8(232*tint[2]), 255)
	drawn := false
	for di, d := range k.draughts {
		if math.Hypot(d.at[0]-eye[0], d.at[2]-eye[2]) > draughtNear || k.w.At(d.cell[0], d.cell[1], d.cell[2]) == world.Air {
			continue
		}
		if !drawn {
			rl.DrawRenderBatchActive()
			rl.DisableDepthMask()
			drawn = true
		}
		for i := range puffs {
			own := float64((i*29+di*13)%puffs) / puffs
			kk := math.Mod(t/life+own, 1)
			// Each puff leaves the door at its own place across its face
			// and height, drifts out and rises.
			across := (own*2 - 1) * 1.2
			up := -2 + 4*math.Mod(own*3.7, 1)
			at := rl.NewVector3(
				float32(d.at[0]+d.out[0]*2.5*kk-d.out[2]*across),
				float32(d.at[1]+up+0.8*kk),
				float32(d.at[2]+d.out[2]*2.5*kk+d.out[0]*across))
			alpha := float32(0.45 * (1 - kk) * math.Min(1, kk*4))
			rl.DrawBillboard(lens, glow, at, float32(1+2.5*kk), rl.Fade(c, alpha))
		}
	}
	if drawn {
		rl.DrawRenderBatchActive()
		rl.EnableDepthMask()
	}
}

// shaftNear is how near the Great Hall the camera must be, in blocks, for
// its light shafts to be drawn.
const shaftNear = 200

// drawShafts draws the sun's shafts through the Great Hall's windows by
// day: from each window on the sun's side, a beam slanting down into the
// hall along the sun's light, bright at the window and fading into the
// hall, added to what is behind it.
func (k *keepAlive) drawShafts(eye [3]float64, sun [3]float32, day float64) {
	if k == nil || len(k.windows) == 0 || day < 0.05 || sun[1] < 0.05 {
		return
	}
	mid := [3]float64{(k.hall[0][0] + k.hall[1][0]) / 2, (k.hall[0][1] + k.hall[1][1]) / 2, (k.hall[0][2] + k.hall[1][2]) / 2}
	if math.Hypot(eye[0]-mid[0], eye[2]-mid[2]) > shaftNear {
		return
	}
	sh := k.alive.Shafts
	// The light goes the other way from the sun: down and in.
	dir := [3]float64{-float64(sun[0]), -float64(sun[1]), -float64(sun[2])}
	rl.DrawRenderBatchActive()
	rl.DisableDepthMask()
	rl.DisableBackfaceCulling()
	rl.BeginBlendMode(rl.BlendAdditive)
	strong := sh.Strength * day
	for _, w := range k.windows {
		in := dir[0]*-w.out[0] + dir[2]*-w.out[2]
		if in < 0.1 {
			continue // the sun is on the other side of the hall
		}
		// From the window's inner face, along the light, until the floor
		// or the shaft's length.
		start := [3]float64{w.at[0] - w.out[0]*3, w.at[1], w.at[2] - w.out[2]*3}
		long := sh.Long
		if dir[1] < 0 {
			long = math.Min(long, (start[1]-k.hall[0][1])/-dir[1])
		}
		end := [3]float64{start[0] + dir[0]*long, start[1] + dir[1]*long, start[2] + dir[2]*long}
		hw, hh := w.wide/2, w.high/2
		corner := func(at [3]float64, a, u float64) rl.Vector3 {
			return rl.NewVector3(float32(at[0]+w.across[0]*a), float32(at[1]+u), float32(at[2]+w.across[2]*a))
		}
		bright := rl.Fade(k.shaft, float32(strong))
		dim := rl.Fade(k.shaft, 0)
		// Four sides of the beam, each from bright at the window to
		// nothing at its end.
		for _, e := range [4][2][2]float64{
			{{-hw, -hh}, {hw, -hh}}, {{hw, -hh}, {hw, hh}}, {{hw, hh}, {-hw, hh}}, {{-hw, hh}, {-hw, -hh}},
		} {
			a0, a1 := corner(start, e[0][0], e[0][1]), corner(start, e[1][0], e[1][1])
			b0, b1 := corner(end, e[0][0], e[0][1]), corner(end, e[1][0], e[1][1])
			rl.Begin(rl.Quads)
			rl.Color4ub(bright.R, bright.G, bright.B, bright.A)
			rl.Vertex3f(a0.X, a0.Y, a0.Z)
			rl.Vertex3f(a1.X, a1.Y, a1.Z)
			rl.Color4ub(dim.R, dim.G, dim.B, dim.A)
			rl.Vertex3f(b1.X, b1.Y, b1.Z)
			rl.Vertex3f(b0.X, b0.Y, b0.Z)
			rl.End()
		}
	}
	rl.DrawRenderBatchActive()
	rl.EndBlendMode()
	rl.EnableBackfaceCulling()
	rl.EnableDepthMask()
}
