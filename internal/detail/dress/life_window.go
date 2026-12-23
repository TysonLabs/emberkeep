package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The upper windows of the yard's eighteen houses. A blind comes down in
// the evening, one window after the other, warm from the light behind it.
// Before that, somebody goes past.

var (
	lifeBlind    = lifeColour("blind", [3]uint8{170, 104, 50})
	lifeBlindHem = lifeColour("blind_hem", [3]uint8{206, 140, 72})
	lifeShade    = lifeColour("shade", [3]uint8{122, 66, 32})
	lifeCandle   = lifeColour("candle", [3]uint8{255, 246, 214})
)

// lifeBed is when a house's first blind comes down and when they go up.
type lifeBed struct{ down, up float64 }

var lifeBeds = map[string]lifeBed{
	"the baker's house":       {19.6, 3.5},
	"the beekeeper's house":   {19.8, 4.5},
	"the miller's house":      {19.9, 4.6},
	"the smith's house":       {20.0, 5.0},
	"the tanner's house":      {20.15, 5.4},
	"the mason's house":       {20.3, 5.6},
	"the cooper's house":      {20.5, 5.4},
	"the fletcher's house":    {20.6, 5.5},
	"the weaver's house":      {20.8, 5.7},
	"the roper's house":       {21.0, 5.8},
	"the healer's house":      {21.2, 6.0},
	"the potter's house":      {21.5, 5.0},
	"the herbalist's house":   {21.7, 5.5},
	"the gatekeeper's house":  {22.0, 6.0},
	"the carpenter's house":   {23.0, 6.4},
	"the scribe's house":      {1.5, 7.0},  // the last
	"the lamplighter's house": {6.0, 12.0}, // he works at night
	// The chandler's never come down: she sells candles.
}

// lifePasser is who goes past a window: which of a side's upper windows,
// counted from the west or the north (-1: every one of that side).
type lifePasser struct {
	side, nth int
	who       string
	phase     float32
}

const (
	lifeEast, lifeWest, lifeSouth, lifeNorth = 0, 1, 4, 5
)

var lifePassers = map[string][]lifePasser{
	"the healer's house":      {{lifeSouth, 1, "hat", 0.12}, {lifeNorth, 0, "candle", 0.5}},
	"the gatekeeper's house":  {{lifeNorth, 0, "hat", 0.3}},
	"the lamplighter's house": {{lifeNorth, 1, "hat", 0.7}},
	"the scribe's house":      {{lifeEast, 1, "hat", 0.4}, {lifeNorth, 0, "book", -1}},
	"the baker's house":       {{lifeEast, 0, "pin", 0.2}, {lifeNorth, 0, "pin", 0.65}},
	"the chandler's house":    {{lifeWest, 0, "cat", -1}},
	"the herbalist's house":   {{lifeEast, 0, "cat", -1}},
	"the weaver's house":      {{lifeNorth, 0, "ball", 0}, {lifeNorth, 1, "ball", 0.5}},
	"the tanner's house":      {{lifeEast, 0, "candle", 0.1}},
	"the roper's house":       {{lifeEast, 1, "dance", 0.6}},
}

// lifeShapes are the shadows: boxes from the glass's middle, in voxels:
// the middle across, half the width, the foot and the top.
var lifeShapes = map[string][][4]float32{
	"hat":    {{0, 3, -14, -3}, {0, 4, -3, -1}, {0, 2, -1, 5.4}, {0, 5, 5.4, 6.8}, {0, 2.6, 6.8, 10.4}},
	"pin":    {{0, 3, -14, -3}, {0, 4, -3, -1}, {0, 2, -1, 5.4}, {0, 3.5, 5.4, 10.5}, {0, 6, -8, -6.2}},
	"cat":    {{0, 3, -14, -8}, {0, 2, -8, -5}, {1, 2, -5, -1}, {-0.5, 0.5, -1, 0.4}, {2.5, 0.5, -1, 0.4}, {-4, 0.6, -14, -8}},
	"book":   {{0, 4, -14, -8}, {0, 2, -7, -1}, {0, 2.4, -1, 0.5}, {4.6, 0.6, -9, -4}, {3.2, 1, -9.5, -8.8}},
	"ball":   {{4, 1.5, 0, 3}, {-1, 2.6, -14, -11}, {1.4, 1.4, -12, -8.6}, {-3.4, 0.5, -12, -7}},
	"candle": {{0, 0.7, -3, -1}, {0, 1, -7, -3}},
	"dance":  {{-2, 1.6, 0, 4}, {2, 1.6, -1, 3}, {-2, 2.4, -14, 0}, {2, 2.4, -14, -1}},
}

// lifeWindow is one upper window: the lower of its two blocks and the
// side of the wall it is in.
type lifeWindow struct {
	at        [3]int
	side, nth int
}

// lifeUpper gives a house's upper windows, the door's side first and then
// round the house: the order the blinds come down in.
func lifeUpper(h keep.House, s *detail.Site) (out []lifeWindow) {
	x0, z0, x1, z1 := h.Min[0]-houseJetty, h.Min[1]-houseJetty, h.Max[0]+houseJetty, h.Max[1]+houseJetty
	round := []int{lifeNorth, lifeEast, lifeSouth, lifeWest}
	first := map[string]int{"north": 0, "east": 1, "south": 2, "west": 3}[h.Door]
	for i := range round {
		side := round[(first+i)%4]
		n := x1 - x0
		if side == lifeEast || side == lifeWest {
			n = z1 - z0
		}
		nth := 0
		for a := 2; a < n-1; a += 8 { // every second panel, as keep.House has them
			x, z := x0+a, z0
			switch side {
			case lifeSouth:
				z = z1 - 1
			case lifeEast:
				x, z = x1-1, z0+a
			case lifeWest:
				x, z = x0, z0+a
			}
			out = append(out, lifeWindow{at: [3]int{s.X + x, s.Y + h.Base + h.Storey + 2, s.Z + z}, side: side, nth: nth})
			nth++
		}
	}
	return out
}

func lifeWindows(s *detail.Site) (out []lifeThing) {
	for _, h := range s.Plan.Yard.Houses {
		if h.Stone {
			continue
		}
		bed, sleeps := lifeBeds[h.Name]
		for i, win := range lifeUpper(h, s) {
			down, up := bed.down+0.1*float64(i), bed.up
			// The healer keeps one window for whoever comes at night.
			awake := !sleeps || h.Name == "the healer's house" && win.side == lifeSouth && win.nth == 1
			var pass []lifePasser
			for _, p := range lifePassers[h.Name] {
				if p.side == win.side && p.nth == win.nth {
					pass = append(pass, p)
				}
			}
			until := down
			if awake {
				until = 23
			}
			if h.Name == "the lamplighter's house" {
				until = 5
			}
			if until >= 24 {
				until -= 24
			}
			out = append(out, lifeThing{name: "window", at: win.at, draw: func(m *lifeMaker) { m.window(win, down, up, awake, pass, until) }})
		}
	}
	return out
}

// Half the glass that shows, across and up, in blocks: a small cube of
// frame is left all round.
const (
	lifeGlassWide = 6 * lifeVoxel
	lifeGlassHigh = 14 * lifeVoxel
)

func (m *lifeMaker) window(win lifeWindow, down, up float64, awake bool, pass []lifePasser, until float64) {
	x, y, z := win.at[0], win.at[1], win.at[2]
	n := detail.Sides[win.side].Normal
	if !m.whole(x, y, z, world.LitWindow) || !m.whole(x, y+1, z, world.LitWindow) || m.w.Covers(x+n[0], y, z+n[2]) {
		return
	}
	// The glass is one small cube in from the wall (stoneWindow).
	in := float32(0.5) - 1.0/detail.Cubes
	mid := [3]float32{float32(x) + 0.5 + float32(n[0])*in, float32(y) + 1, float32(z) + 0.5 + float32(n[2])*in}
	acrossZ := win.side == lifeEast || win.side == lifeWest
	// pane adds a flat box on the glass: from a to b across and lo to hi
	// up, out voxels off it, scaled about about.
	pane := func(about [3]float32, a, b, lo, hi, out float32, k *lifeInk) {
		k.about = &about
		k.glow = max(k.glow, 1)
		const thin = 0.1 * lifeVoxel
		c := [3]float32{mid[0] + float32(n[0])*out*lifeVoxel, mid[1], mid[2] + float32(n[2])*out*lifeVoxel}
		p, q := [3]float32{c[0] + a, c[1] + lo, c[2] - thin}, [3]float32{c[0] + b, c[1] + hi, c[2] + thin}
		if acrossZ {
			p, q = [3]float32{c[0] - thin, c[1] + lo, c[2] + a}, [3]float32{c[0] + thin, c[1] + hi, c[2] + b}
		}
		m.out.quad(win.side, lifeFace(win.side, p, q), k) // only its front is seen
	}
	if !awake {
		if down >= 24 {
			down -= 24
		}
		head := [3]float32{mid[0], mid[1] + lifeGlassHigh, mid[2]}
		k := lifeInk{kind: LifeBlind, phase: float32(down / 24), amount: float32(up / 24), rgb: lifeBlind.Def().RGB}
		pane(head, -lifeGlassWide, lifeGlassWide, -lifeGlassHigh, lifeGlassHigh, 0.3, &k)
		k.kind, k.rgb = LifeBlindHem, lifeBlindHem.Def().RGB
		pane(head, -lifeGlassWide, lifeGlassWide, -lifeGlassHigh, -lifeGlassHigh+2*lifeVoxel, 0.4, &k)
		pane(head, -lifeVoxel, lifeVoxel, -lifeGlassHigh+2*lifeVoxel, -lifeGlassHigh+4*lifeVoxel, 0.4, &k)
	}
	if !m.rich() {
		return
	}
	for _, p := range pass {
		k := lifeInk{kind: LifeShadeX, phase: p.phase, amount: lifeGlassWide, rgb: lifeShade.Def().RGB, glow: float32(2 + until/24)}
		if acrossZ {
			k.kind = LifeShadeZ
		}
		for i, s := range lifeShapes[p.who] {
			k.rgb = lifeShade.Def().RGB
			if p.who == "candle" && i == 0 {
				k.rgb = lifeCandle.Def().RGB
			}
			pane(mid, (s[0]-s[1])*lifeVoxel, (s[0]+s[1])*lifeVoxel, s[2]*lifeVoxel, s[3]*lifeVoxel, 0.2, &k)
		}
	}
}

// LifeBlindDown gives how far down a blind is at an hour, 0 to 1, as the
// shader has it.
func LifeBlindDown(hour, down, up float64) float64 {
	since, long := lifeSince(hour, down), lifeSince(up, down)
	if since < long {
		return min(since/LifeFall, 1)
	}
	return max(1-(since-long)/LifeFall, 0)
}
