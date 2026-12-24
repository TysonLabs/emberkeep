package main

import (
	"embed"
	"fmt"
	"image/color"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/flycam"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How the Echoes look (#486): the small things round a body, all of cream
// light, leaves, petals and mud, and never of the danger's orange or the
// healing blue; and on the screen the wheel, the leaves and "Join in".

// echoPictures are the wheel's pictures, one for each Echo, cut from the
// storyboards by tools/echo_pictures.py.
//
//go:embed art/echoes/*.jpg
var echoPictures embed.FS

var (
	echoCream  = rl.NewColor(255, 242, 216, 255)
	echoShade  = rl.NewColor(236, 216, 180, 255)
	echoLeafA  = rl.NewColor(112, 184, 76, 255)
	echoLeafB  = rl.NewColor(82, 150, 62, 255)
	echoTwig   = rl.NewColor(196, 164, 120, 255)
	echoMudA   = rl.NewColor(62, 40, 26, 255)
	echoMudB   = rl.NewColor(44, 28, 18, 255)
	echoPetalA = rl.NewColor(246, 178, 200, 255)
	echoPetalB = rl.NewColor(252, 212, 224, 255)
	echoTin    = rl.NewColor(140, 154, 132, 255)
	echoTinB   = rl.NewColor(100, 116, 98, 255)
	echoSeed   = rl.NewColor(52, 40, 34, 255)
)

// smooth is t from 0 to 1, slow at both ends.
func smooth(t float64) float64 { t = max(0, min(1, t)); return t * t * (3 - 2*t) }

// drawEchoes draws the small things of the Echoes, in the 3D view.
func (s *scene) drawEchoes(looks []echoLook) {
	if len(looks) == 0 {
		return
	}
	for _, l := range looks {
		s.drawEcho(l)
	}
	rl.DrawRenderBatchActive()
}

func (s *scene) drawEcho(l echoLook) {
	lit := s.litAt(l.at)
	box := func(x, y, z, w, h, d float64, ink rl.Color) {
		rl.DrawCube(rl.NewVector3(float32(x), float32(y), float32(z)), float32(w), float32(h), float32(d), lit(ink))
	}
	on := func(bone string, draw func()) { figure.OnBone(l.bones[bone], draw) }
	// head is the top of the head and of what is worn on it.
	const head = 0.66
	switch l.id {
	case "sprout_hop", "grow_up":
		tall, from := 0.34, 0.0
		if l.id == "grow_up" {
			tall, from = 0.5, -0.9 // it comes up with the keeper
		}
		v := smooth((l.pop-from)/0.35) * l.left
		if v <= 0 {
			return
		}
		on("head", func() {
			sway := 0.0
			if !l.still {
				sway = 0.05 * math.Sin(7*l.t)
			}
			h := tall * v
			box(0, head+h/2, 0, 0.09, h, 0.09, echoLeafB)
			for _, side := range [2]float64{-1, 1} {
				for i := range 3 {
					f := float64(i)
					box(sway*f/2, head+h+0.05*f*v, side*(0.08+0.13*f)*v, 0.2-0.03*f, 0.06, 0.14, []rl.Color{echoLeafB, echoLeafA, echoLeafA}[i])
				}
			}
		})
	case "puppy_pounce":
		v := smooth((l.t-0.7)/0.25) * l.left
		if v <= 0 {
			return
		}
		on("head", func() {
			for _, side := range [2]float64{-1, 1} {
				box(-0.04, head+0.12*v, side*0.17, 0.09, 0.3*v, 0.13, echoCream)
				box(-0.04, head+0.32*v, side*0.17, 0.08, 0.14*v, 0.08, echoShade)
			}
		})
		on("pelvis", func() {
			wag := 0.0
			if !l.still {
				wag = math.Sin(l.t * 2 * math.Pi / 0.36)
			}
			for i := range 8 {
				f := float64(i) / 7
				ink := echoCream
				if i >= 6 {
					ink = markInk // the tip, gold
				}
				box((-0.22-0.42*f)*v, (0.1+0.85*f)*v, 0.45*wag*f*f*v, 0.15, 0.15, 0.15, ink)
			}
		})
	case "mud_pie":
		up := l.pop + 0.74 // since it was thrown
		if up >= 0 && l.pop < 0 {
			k := up / 0.74
			y := l.at[1] + 2.9 + 4*1.5*k*(1-k)
			box(l.at[0], y, l.at[2], 0.36, 0.3, 0.36, echoMudA)
			box(l.at[0]+0.1, y+0.14, l.at[2]-0.06, 0.22, 0.16, 0.2, echoMudB)
			return
		}
		if l.pop < 0 {
			if l.t > 0.3 { // the handful, before the throw
				on("hand_r", func() { box(0.05, -0.2, -0.2, 0.3, 0.22, 0.3, echoMudA) })
			}
			return
		}
		v := min(1, 0.5+l.pop/0.12) * l.left
		on("head", func() {
			box(0, head+0.06*v, 0, 0.72*v, 0.2*v, 0.72*v, echoMudA)
			box(0.03, head+0.2*v, 0.04, 0.44*v, 0.16*v, 0.42*v, echoMudB)
			for i := range 7 {
				a := float64(i) * 2 * math.Pi / 7
				drip := (0.16 + 0.1*float64(i%3)) * smooth(l.pop/0.8) * v
				box(0.36*math.Cos(a)*v, head-drip/2, 0.36*math.Sin(a)*v, 0.13*v, drip, 0.13*v, []rl.Color{echoMudA, echoMudB}[i%2])
			}
		})
		s.echoPuff(l, 2.9, l.pop, echoMudB, 0.1, box)
	case "ptoo":
		if k := l.pop / ptooFlies; k >= 0 && k < 1 {
			sin, cos := math.Sincos(l.yaw)
			far := 0.4 + (ptooFar-0.4)*k
			box(l.at[0]+far*cos, l.at[1]+2.4*(1-k*k)+0.6*k*(1-k), l.at[2]+far*sin, 0.13, 0.09, 0.09, echoSeed)
		}
	case "roly_poly":
		s.echoPuff(l, 0.15, l.pop+0.1, echoShade, 0.16, box)
		s.echoPuff(l, 0.5, l.pop+0.25, echoLeafA, 0.12, box)
	case "watering_time":
		v := smooth((l.t-0.15)/0.25) * l.left
		on("hand_r", func() {
			box(0, -0.3*v, 0, 0.4*v, 0.34*v, 0.32*v, echoTin)
			box(0, -0.48*v, 0, 0.42*v, 0.05*v, 0.34*v, echoTinB)
			box(0, -0.1, 0, 0.3*v, 0.06*v, 0.08*v, echoTinB)
			for i := range 4 { // the spout
				f := float64(i)
				box((0.24+0.09*f)*v, -(0.22+0.07*f)*v, 0, 0.11*v, 0.09*v, 0.09*v, echoTinB)
			}
			box(0.6*v, -0.48*v, 0, 0.06*v, 0.2*v, 0.2*v, echoTin)
		})
		if l.pop > 0 && l.t < 2.4 && l.left == 1 {
			for i := range 16 {
				f := math.Mod(l.t*1.9+float64(i)*0.381, 1)
				if l.still {
					f = math.Mod(float64(i)*0.381, 1)
				}
				a := float64(i*i) * 1.7
				r := 0.08 + 0.2*math.Mod(float64(i)*0.618, 1)
				box(l.at[0]+r*math.Cos(a), l.at[1]+3.75-0.75*f, l.at[2]+r*math.Sin(a), 0.06, 0.16, 0.06, echoCream)
			}
		}
	case "petal_twirl":
		v := smooth((l.t-0.55)/0.3) * l.left
		if v > 0 {
			on("pelvis", func() { echoPetals(box, 11, 0.24*v, 0.92*v, 0.05, 0.24) })
		}
		if k := smooth(l.pop/0.6) * l.left; l.many > 0 && k > 0 {
			// Together: one big flower round all of them.
			rl.PushMatrix()
			rl.Translatef(float32(l.mid[0]), float32(l.mid[1])+0.12, float32(l.mid[2]))
			if !l.still {
				rl.Rotatef(float32(20*l.t), 0, 1, 0)
			}
			echoPetals(box, 9, 0.9*k, (2.6+0.45*float64(l.many))*k, 0.08, 0.9)
			rl.PopMatrix()
		}
	case "granny_hug":
		s.echoArms(l, box)
	case "grumpy_stomp":
		v := smooth((l.t-0.35)/0.3) * l.left
		if v > 0 {
			on("head", func() {
				for _, side := range [2]float64{-1, 1} {
					z := side * 0.18
					box(-0.05, head+0.16*v, z, 0.08, 0.36*v, 0.08, echoTwig)
					box(-0.05, head+0.42*v, z+side*0.09*v, 0.07, 0.24*v, 0.07, echoTwig)
					box(-0.05, head+0.36*v, z-side*0.08*v, 0.07, 0.18*v, 0.07, echoTwig)
					box(-0.05, head+0.58*v, z+side*0.12*v, 0.13*v, 0.1*v, 0.13*v, echoLeafA)
					box(-0.05, head+0.48*v, z-side*0.1*v, 0.11*v, 0.08*v, 0.11*v, echoLeafB)
				}
			})
		}
		s.echoPuff(l, 0.12, l.t-1.3, echoShade, 0.15, box)
	}
}

type boxDrawer func(x, y, z, w, h, d float64, ink rl.Color)

// echoPetals draws n petals round the middle, from one distance out to
// another, up high, each as wide as wide at its widest.
func echoPetals(box boxDrawer, n int, from, to, up, wide float64) {
	for i := range n {
		rl.PushMatrix()
		rl.Rotatef(float32(360*float64(i)/float64(n)), 0, 1, 0)
		const parts = 5
		for j := range parts {
			f := (float64(j) + 0.5) / parts
			w := wide * (0.55 + 0.9*math.Sin(math.Pi*math.Pow(f, 0.8))) * (to / max(to, 0.01))
			ink := echoPetalA
			if (i+j)%2 == 0 {
				ink = echoPetalB
			}
			drop := up * math.Sin(math.Pi*f)
			box(from+(to-from)*f, drop+0.012*float64(i%2), 0, (to-from)/parts, up, w, ink)
		}
		rl.PopMatrix()
	}
}

// echoPuff draws small pieces flying up and out from over the feet, for
// half a second from age 0.
func (s *scene) echoPuff(l echoLook, up, age float64, ink rl.Color, size float64, box boxDrawer) {
	const lasts = 0.55
	if age < 0 || age >= lasts || l.left < 1 {
		return
	}
	k := age / lasts
	for i := range 9 {
		a := float64(i)*2*math.Pi/9 + 0.3
		r := (0.4 + 0.12*float64(i%3)) * (0.5 + 1.2*k)
		v := size * (1 - k)
		box(l.at[0]+r*math.Cos(a), l.at[1]+up+(0.5+0.2*float64(i%2))*math.Sin(math.Pi*k*0.8), l.at[2]+r*math.Sin(a), v, v, v, ink)
	}
}

// echoArms draws the Granny Hug's long arms: from one hand round the friend
// and back to the other, of light and leaves. They touch nobody: the friend
// walks out of them as through air.
func (s *scene) echoArms(l echoLook, box boxDrawer) {
	v := smooth((l.pop+0.45)/0.5) * l.left
	if v <= 0 {
		return
	}
	hands := [2][3]float64{l.bones["hand_r"].Origin(), l.bones["hand_l"].Origin()}
	sin, cos := math.Sincos(l.yaw)
	mid := [3]float64{l.at[0] + 1.3*cos, l.at[1], l.at[2] + 1.3*sin}
	round := 0.7
	if l.hugs {
		mid = l.hug
	}
	if l.many > 0 {
		mid, round = l.mid, 1.5 // a group hug: round them all
	}
	facing := math.Atan2(mid[2]-l.at[2], mid[0]-l.at[0])
	up := mid[1] + 1.55
	// Enough links that they touch, however long the arms are.
	long := math.Pi*round + 2*math.Hypot(mid[0]-l.at[0], mid[2]-l.at[2])
	links := max(24, min(90, int(long/0.13)))
	for i := range links {
		f := float64(i) / float64(links-1)
		if f > v*0.5 && f < 1-v*0.5 {
			continue // the two arms have not met yet
		}
		// Out from the right hand, round the far side, and in to the left.
		turn := facing + math.Pi/2 - math.Pi*math.Min(1, math.Max(0, (f-0.25)/0.5))
		p := [3]float64{mid[0] + round*math.Cos(turn), up + 0.12*math.Sin(6*math.Pi*f), mid[2] + round*math.Sin(turn)}
		if arm := math.Min(f, 1-f) / 0.25; arm < 1 {
			hand := hands[0]
			if f > 0.5 {
				hand = hands[1]
			}
			for c := range p {
				p[c] = hand[c] + (p[c]-hand[c])*arm
			}
			p[1] += 0.12 * math.Sin(math.Pi*arm)
		}
		ink, size := echoCream, 0.15
		switch i % 4 {
		case 1:
			ink = echoShade
		case 3:
			ink, size = echoLeafA, 0.17
		}
		box(p[0], p[1], p[2], size, size, size, ink)
	}
}

// litAt gives how the light of the ground at a place dims a colour, as it
// does an animal's.
func (s *scene) litAt(at [3]float64) func(rl.Color) rl.Color {
	if s.wild == nil || s.wild.valley == nil {
		return func(ink rl.Color) rl.Color { return ink }
	}
	l := topLight(s.wild.valley, int(math.Floor(at[0])), int(math.Floor(at[1]+0.1))-1, int(math.Floor(at[2])))
	var k [3]float32
	for i := range k {
		k[i] = min(1, max(0.25, float32(l[i])/255*s.wild.dim[i]))
	}
	return func(ink rl.Color) rl.Color {
		return rl.NewColor(uint8(float32(ink.R)*k[0]), uint8(float32(ink.G)*k[1]), uint8(float32(ink.B)*k[2]), ink.A)
	}
}

// --- On the screen ---

// drawEchoHUD draws the Echoes' words over the keepers who do them, the
// player's leaves, "Join in", and the wheel.
func (s *scene) drawEchoHUD(g *game, cam *flycam.Camera) {
	if g.echoes.wheel {
		s.drawEchoWheel(g)
		return
	}
	k := s.hud
	for _, l := range s.echoes {
		e := echo.Built().Of(l.id)
		if l.pop < 0 || l.pop > 1 || l.left < 1 || e == nil {
			continue
		}
		at := l.at
		at[1] += 3.9
		if x, y, ok := s.onScreen(cam, at); ok {
			if !l.still {
				y -= 10 * float32(smooth(l.pop/0.3))
			}
			w := k.Measure(e.Word, ui.Heading, ui.Strong) + 20
			r := ui.Rect{X: x - w/2, Y: y - 17, W: w, H: 34}
			k.Box(r, fadedBy(ui.Panel, 0.9), fadedBy(ui.Border, 0.9), 1)
			k.LabelIn(r, e.Word, ui.Heading, ui.Strong, echoCream)
		}
	}
	s.drawEchoLeaves(g, cam)
	if who, do := g.echoOffer(); do != nil && !g.inMenu() {
		words := strings.TrimSuffix(do.Name, "!") + "!"
		if o := g.others[who]; o != nil {
			words = o.name + " does " + words
		}
		k.Notice(k.W()/2, k.H()*0.56, words, "Y", "Join in", 1)
	}
}

// onScreen gives where a place in the world is on the screen, in design
// units, and whether the camera looks its way.
func (s *scene) onScreen(cam *flycam.Camera, at [3]float64) (x, y float32, ok bool) {
	fx, fy, fz := cam.Forward()
	if (float32(at[0])-cam.X)*fx+(float32(at[1])-cam.Y)*fy+(float32(at[2])-cam.Z)*fz <= 0 {
		return 0, 0, false
	}
	p := rl.GetWorldToScreen(rl.NewVector3(float32(at[0]), float32(at[1]), float32(at[2])), rl.Camera3D{
		Position: rl.NewVector3(cam.X, cam.Y, cam.Z), Target: rl.NewVector3(cam.X+fx, cam.Y+fy, cam.Z+fz),
		Up: rl.NewVector3(0, 1, 0), Fovy: fieldOfView, Projection: rl.CameraPerspective,
	})
	return p.X / s.hud.Scale(), p.Y / s.hud.Scale(), true
}

// leavesHush says whether the leaves show without their words: in a fight of
// the quest step a keeper follows its objective says what to do, and "Now win!"
// is not it. Sparring and dungeons keep them.
func (g *game) leavesHush() bool {
	_, on := g.objective()
	return on && g.spar == nil && g.at.realm != proto.Dungeon
}

// drawEchoLeaves shows the player the leaf that was just lit, with the
// others of its Echo: over their head, or above the middle of the view in
// first person. Nobody else sees them.
func (s *scene) drawEchoLeaves(g *game, cam *flycam.Camera) {
	h := &g.echoes
	n, age := h.leaves[h.leaf], g.now()-h.leafAt
	if n <= 0 || age < 0 || age > leavesShown || g.inMenu() {
		return
	}
	k := s.hud
	x, y := k.W()/2, k.H()*0.17
	if g.third {
		at := g.player.Pos
		at[1] += 3.6
		if px, py, ok := s.onScreen(cam, at); ok {
			x, y = px, max(k.H()*0.12, py)
		}
	}
	words := []string{"Two more dodges!", "One more dodge!", "Now win!"}[n-1]
	w, tall := max(124, k.Measure(words, ui.Body, ui.Strong)+24), float32(74)
	if g.leavesHush() {
		words, w, tall = "", 124, 48
	}
	k.Box(ui.Rect{X: x - w/2, Y: y - 24, W: w, H: tall}, fadedBy(ui.Panel, 0.85), fadedBy(ui.Border, 0.85), 1)
	for i := range codex.EchoLeaves {
		size := float32(13)
		if i == n-1 && !g.settings.ReducedMotion {
			size *= 1 + 0.6*float32(max(0, 1-age/0.35)) // the new one pops
		}
		s.echoLeaf(x+float32(i-1)*36, y, size, i < n)
	}
	k.LabelIn(ui.Rect{X: x - w/2, Y: y + 21, W: w, H: 24}, words, ui.Body, ui.Strong, echoCream)
}

// echoLeaf draws one of the three leaves, lit or not, its middle at x, y.
func (s *scene) echoLeaf(x, y, size float32, lit bool) {
	k := s.hud.Scale()
	leaf := func(r float32, c color.RGBA) {
		rl.DrawEllipse(int32(x*k), int32(y*k), r*0.72*k, r*k, c)
	}
	leaf(size+2, ui.Panel)
	if !lit {
		leaf(size, fadedBy(ui.TextDim, 0.35))
		return
	}
	leaf(size, ui.Gold)
	rl.DrawLineEx(rl.NewVector2(x*k, (y-size*0.75)*k), rl.NewVector2(x*k, (y+size*0.75)*k), 2.5*k, echoCream)
}

const (
	wheelTileW, wheelTileH = 140, 106
	wheelWide, wheelTall   = 350, 226
)

// wheelTile gives the box of a tile of the wheel, the first at the top and
// the rest clockwise.
func wheelTile(i, n int, w, h float32) ui.Rect {
	sin, cos := math.Sincos(2*math.Pi*float64(i)/float64(n) - math.Pi/2)
	return ui.Rect{X: w/2 + wheelWide*float32(cos) - wheelTileW/2, Y: h/2 + wheelTall*float32(sin) - wheelTileH/2, W: wheelTileW, H: wheelTileH}
}

// drawEchoWheel draws the ten Echoes in a ring, the learned ones with their
// picture, the others dark with the leaves of the best try, and in the
// middle what the chosen one is, or the riddle that leads to it.
func (s *scene) drawEchoWheel(g *game) {
	k, h, all := s.hud, &g.echoes, echo.Built().Echoes
	k.Darken(0.45)
	for i := range all {
		e := &all[i]
		r := wheelTile(i, len(all), k.W(), k.H())
		used, over := k.Pressed(r, true)
		if over {
			h.pick = i
		}
		if used {
			g.pickEcho(i)
		}
		has := h.known.Has(e.ID)
		edge, wide := fadedBy(ui.Border, 0.9), float32(1)
		if i == h.pick {
			edge, wide = ui.Gold, 3
		}
		k.Box(r, fadedBy(ui.Panel, 0.95), edge, wide)
		pic := ui.Rect{X: r.X + 5, Y: r.Y + 5, W: r.W - 10, H: 78}
		if has {
			s.echoPicture(e.ID, pic, rl.White)
			k.LabelIn(ui.Rect{X: r.X, Y: r.Y + 83, W: r.W, H: 22}, e.Name, ui.Small, ui.Strong, ui.Text)
		} else {
			s.echoPicture(e.ID, pic, rl.NewColor(26, 24, 26, 255))
			k.LabelIn(pic, "?", ui.Title, ui.Display, ui.TextDim)
			for j := range codex.EchoLeaves {
				s.echoLeaf(r.X+r.W/2+float32(j-1)*22, r.Y+94, 7, j < triedLeaves(h.known, e.ID))
			}
		}
		key := fmt.Sprint((i + 1) % 10)
		k.Box(ui.Rect{X: r.X + 7, Y: r.Y + 7, W: 22, H: 22}, fadedBy(ui.Panel, 0.9), ui.Border, 1)
		k.LabelIn(ui.Rect{X: r.X + 7, Y: r.Y + 7, W: 22, H: 22}, key, ui.Small, ui.Strong, ui.Text)
	}
	e := &all[h.pick]
	mid := ui.Rect{X: k.W()/2 - 200, Y: k.H()/2 - 78, W: 400, H: 156}
	k.PlainPanel(mid)
	title, words, foot := e.Name, e.Does, "Enter or click: do it"
	if !h.known.Has(e.ID) {
		title, words, foot = "How do you learn it?", e.Hint, "Dodge it three times in one go, then win"
	}
	k.LabelIn(ui.Rect{X: mid.X, Y: mid.Y + 14, W: mid.W, H: 26}, title, ui.Heading, ui.Display, ui.Gold)
	k.Lines(mid.X+24, mid.Y+52, mid.W-48, words, ui.Body, ui.Plain, ui.Text)
	k.LabelIn(ui.Rect{X: mid.X, Y: mid.Y + mid.H - 52, W: mid.W, H: 20}, foot, ui.Small, ui.Strong, ui.Text)
	k.LabelIn(ui.Rect{X: mid.X, Y: mid.Y + mid.H - 30, W: mid.W, H: 20}, "Just for fun.  Y or Esc closes", ui.Small, ui.Plain, ui.TextDim)
}

// triedLeaves gives the most leaves the keeper lit for an Echo in one run.
func triedLeaves(k codex.Known, id string) int {
	for _, t := range k.Tries {
		if t.ID == id {
			return t.Leaves
		}
	}
	return 0
}

// echoPicture draws an Echo's picture in a box, tinted, cut to its shape.
func (s *scene) echoPicture(id string, r ui.Rect, tint rl.Color) {
	t := s.sparArt.picture(echoPictures, "art/echoes/"+id+".jpg")
	if t.ID == 0 {
		return
	}
	k := s.hud.Scale()
	tall := float32(t.Width) * r.H / r.W
	rl.DrawTexturePro(t, rl.NewRectangle(0, (float32(t.Height)-tall)/2, float32(t.Width), tall), rl.NewRectangle(r.X*k, r.Y*k, r.W*k, r.H*k), rl.Vector2{}, 0, tint)
}
