package figure

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// A sheet of each later weapon, drawn on the processor: no window, no
// graphics card. It shows the weapon alone from both sides and close up,
// its three stages, and a keeper with it at rest, running, ready and in
// first person, posed as the game poses the starter weapons:
//
//	WEAPON_SHEETS=/tmp/sheets go test -run TestDrawLaterWeaponSheets ./cmd/internal/figure
func TestDrawLaterWeaponSheets(t *testing.T) {
	dir := os.Getenv("WEAPON_SHEETS")
	if dir == "" {
		t.Skip("WEAPON_SHEETS is not set")
	}
	for _, w := range laterWeapons() {
		if err := savePNG(filepath.Join(dir, "weapon-"+string(w.rest)+".png"), laterSheet(t, w)); err != nil {
			t.Fatal(err)
		}
	}
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

const cellW, cellH = 440, 400

func laterSheet(t *testing.T, w laterWeapon) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 4*cellW, 3*cellH))
	put := func(col, row int, s *softView) {
		at := image.Rect(col*cellW, row*cellH, (col+1)*cellW-4, (row+1)*cellH-4)
		draw.Draw(img, at, s.image(), image.Point{}, draw.Src)
	}
	alone := func(items []*Item, grids []*grid, yaw, pitch, near float64) *softView {
		s := newSoftView(cellH - 4)
		var lo, hi float64
		for _, it := range items {
			lo, hi = min(lo, it.Lo[1]), max(hi, it.Hi[1])
		}
		s.look([3]float64{0, (lo + hi) / 2 * w.up, 0}, yaw, pitch, near, 35)
		for i, g := range grids {
			// Each weapon of a pair stands beside the other, as it is
			// sculpted; what hangs in play hangs here.
			side := (float64(i) - float64(len(grids)-1)/2) * 1.05
			m := rig.Shift(side*math.Sin(yaw), 0, -side*math.Cos(yaw))
			if w.up < 0 {
				m = m.Then(rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: math.Pi}))
			}
			s.grid(g, m)
		}
		return s
	}
	deg := math.Pi / 180
	items, grids := w.items(StagePlain), w.grids(StagePlain)
	// The flat of a blade is seen from the keeper's right, along z.
	put(0, 0, alone(items, grids, 90*deg, 8*deg, 3.6))
	put(1, 0, alone(items, grids, 40*deg, 20*deg, 3.4))
	put(2, 0, alone(w.items(StageBrass), w.grids(StageBrass), 70*deg, 10*deg, 3.8))
	put(3, 0, alone(w.items(StageGold), w.grids(StageGold), 70*deg, 10*deg, 3.8))
	still := pose.Input{Ground: true, Ready: true, Rest: w.rest}
	run := still
	run.Forward = 9
	put(0, 1, w.worn(t, still, false, 35*deg))
	put(1, 1, w.worn(t, still, false, 90*deg))
	put(2, 1, w.worn(t, run, false, 70*deg))
	put(3, 1, w.worn(t, still, false, 215*deg))
	put(0, 2, w.worn(t, still, true, 35*deg))
	put(1, 2, w.worn(t, still, true, 90*deg))
	put(2, 2, w.worn(t, still, true, 0))
	put(3, 2, w.firstPerson(t))
	return img
}

// animator gives a body in the weapon's own stances. They are put with
// the built-in stances for as long as the test runs, which is what the
// change that brings the weapon in does.
func (w laterWeapon) animator(t *testing.T, in pose.Input) *pose.Animator {
	t.Helper()
	relaxed := fluidity.TunedRelaxed() // read before the clips below are added
	pose.RelaxedFrom(func() pose.Relaxed { return relaxed })
	t.Cleanup(func() { pose.RelaxedFrom(nil) })
	for _, part := range []string{"idle", "ready"} {
		m := w.clip(t, part)
		name := m.Name
		pose.Stances[name] = m
		t.Cleanup(func() { delete(pose.Stances, name) })
	}
	a := &pose.Animator{Body: voxBody}
	for range 47 {
		a.Advance(in, 1.0/60)
	}
	return a
}

func (w laterWeapon) worn(t *testing.T, in pose.Input, ready bool, yaw float64) *softView {
	a := w.animator(t, in)
	p := a.Pose()
	if ready {
		// The guard a blow comes up into: its first key, on the body.
		g := in
		g.Rest = pose.RestGuard
		was := *pose.Ready
		*pose.Ready = *w.clip(t, "ready")
		b := &pose.Animator{Body: voxBody}
		for range 47 {
			b.Advance(g, 1.0/60)
		}
		p = b.Pose()
		*pose.Ready = was
	}
	c := gearSets[0].sculpt()
	m := newModel("keeper", "", c, false)
	f := &Figure{Model: &m, Pose: p}
	placed := f.place()
	s := newSoftView(cellH - 4)
	s.look([3]float64{0.1, 1.75, 0}, yaw, 6*math.Pi/180, 6.9, 35)
	s.floor()
	for bone, g := range c.parts() {
		if g != nil {
			s.grid(g, placed[bone])
		}
	}
	items := w.items(StagePlain)
	for i, g := range w.grids(StagePlain) {
		it := items[i]
		if it.Slot == MainHand {
			it = edged(it, p.BladeEdge)
		}
		s.grid(g, placed[it.Slot.bone()].Then(it.at))
	}
	return s
}

func (w laterWeapon) firstPerson(t *testing.T) *softView {
	in := pose.Input{Ground: true, Ready: true, Rest: w.rest}
	a := w.animator(t, in)
	p, off := a.FirstPerson()
	c := gearSets[0].sculpt()
	m := newModel("keeper", "", c, false)
	f := &FirstPerson{Model: &m, Pose: p, View: viewmodel.Tuned().Placed(off, a.Gait(), false)}
	placed := f.place()
	s := newSoftView((cellW - 4) * 9 / 16) // the shape of the game's window
	s.look([3]float64{1, 0, 0}, math.Pi, 0, 1, 70)
	for bone, g := range c.parts() {
		if g != nil && f.Drawn(bone) {
			s.grid(g, placed[bone])
		}
	}
	items := w.items(StagePlain)
	for i, g := range w.grids(StagePlain) {
		it := items[i]
		if it.Slot == MainHand {
			it = edged(it, p.BladeEdge)
		}
		s.grid(g, placed[it.Slot.bone()].Then(it.at))
	}
	return s
}

// softView is a small picture with depth, drawn at twice its size and
// halved, lit about as the game lights a figure.
type softView struct {
	w, h                  int
	pix                   []color.NRGBA
	depth                 []float64
	eye, ahead, up, right [3]float64
	focal                 float64
}

func newSoftView(tall int) *softView {
	s := &softView{w: 2 * (cellW - 4), h: 2 * tall}
	s.pix = make([]color.NRGBA, s.w*s.h)
	s.depth = make([]float64, s.w*s.h)
	for i := range s.pix {
		f := float64(i/s.w) / float64(s.h)
		s.pix[i] = color.NRGBA{uint8(150 + 40*f), uint8(195 + 25*f), uint8(232 + 8*f), 255}
		s.depth[i] = math.Inf(1)
	}
	return s
}

// look puts the eye at a distance from a place: yaw 0 is in front of a
// keeper, who faces +x, and a quarter turn is on its right.
func (s *softView) look(at [3]float64, yaw, pitch, dist, fov float64) {
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	back := [3]float64{cp * cy, sp, cp * sy}
	for k := range at {
		s.eye[k] = at[k] + back[k]*dist
		s.ahead[k] = -back[k]
	}
	s.right = [3]float64{sy, 0, -cy}
	r, a := s.right, s.ahead
	s.up = [3]float64{r[1]*a[2] - r[2]*a[1], r[2]*a[0] - r[0]*a[2], r[0]*a[1] - r[1]*a[0]}
	s.focal = float64(s.h) / 2 / math.Tan(fov*math.Pi/360)
}

func (s *softView) floor() {
	const n = 8
	for x := -n; x < n; x++ {
		for z := -n; z < n; z++ {
			c := rl.NewColor(96, 150, 78, 255)
			if (x+z)&1 == 0 {
				c = rl.NewColor(104, 158, 84, 255)
			}
			a := [3]float64{float64(x), 0, float64(z)}
			b := [3]float64{float64(x + 1), 0, float64(z)}
			d := [3]float64{float64(x + 1), 0, float64(z + 1)}
			e := [3]float64{float64(x), 0, float64(z + 1)}
			s.triangle(a, b, d, [3]float64{0, 1, 0}, c)
			s.triangle(a, d, e, [3]float64{0, 1, 0}, c)
		}
	}
}

func (s *softView) grid(g *grid, at rig.Mat) {
	pos, nrm, col := g.faces()
	zero := at.Apply([3]float64{})
	for i := 0; i+8 < len(pos); i += 9 {
		var p [3][3]float64
		for k := range p {
			p[k] = at.Apply([3]float64{float64(pos[i+3*k]), float64(pos[i+3*k+1]), float64(pos[i+3*k+2])})
		}
		n := at.Apply([3]float64{float64(nrm[i]), float64(nrm[i+1]), float64(nrm[i+2])})
		for k := range n {
			n[k] -= zero[k]
		}
		// The three corners' light, together: a voxel is a few pixels.
		var c [3]int
		for k := range 3 {
			for j := range c {
				c[j] += int(col[i/3*4+4*k+j])
			}
		}
		s.triangle(p[0], p[1], p[2], n, rl.NewColor(uint8(c[0]/3), uint8(c[1]/3), uint8(c[2]/3), col[i/3*4+3]))
	}
}

func (s *softView) triangle(a, b, c, n [3]float64, col rl.Color) {
	var x, y, z [3]float64
	for i, p := range [3][3]float64{a, b, c} {
		v := [3]float64{p[0] - s.eye[0], p[1] - s.eye[1], p[2] - s.eye[2]}
		if z[i] = dot3(v, s.ahead); z[i] < 0.05 {
			return
		}
		x[i] = float64(s.w)/2 + s.focal*dot3(v, s.right)/z[i]
		y[i] = float64(s.h)/2 - s.focal*dot3(v, s.up)/z[i]
	}
	light := 1.0
	if col.A != 0 { // 0 is a cell that glows
		sun := [3]float64{0.45, 0.75, 0.48}
		light = 0.62 + 0.42*max(0, dot3(n, sun)) + 0.06*n[1]
	}
	shade := func(v uint8) uint8 { return uint8(min(255, float64(v)*light)) }
	out := color.NRGBA{shade(col.R), shade(col.G), shade(col.B), 255}
	area := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
	if area == 0 {
		return
	}
	x0, x1 := max(0, int(min(x[0], x[1], x[2]))), min(s.w-1, int(max(x[0], x[1], x[2]))+1)
	y0, y1 := max(0, int(min(y[0], y[1], y[2]))), min(s.h-1, int(max(y[0], y[1], y[2]))+1)
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			u := ((x[1]-fx)*(y[2]-fy) - (x[2]-fx)*(y[1]-fy)) / area
			v := ((x[2]-fx)*(y[0]-fy) - (x[0]-fx)*(y[2]-fy)) / area
			if u < 0 || v < 0 || u+v > 1 {
				continue
			}
			d := 1 / (u/z[0] + v/z[1] + (1-u-v)/z[2])
			if i := py*s.w + px; d < s.depth[i] {
				s.depth[i], s.pix[i] = d, out
			}
		}
	}
}

func (s *softView) image() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, s.w/2, s.h/2))
	for y := range s.h / 2 {
		for x := range s.w / 2 {
			var sum [3]int
			for _, i := range [4]int{2*y*s.w + 2*x, 2*y*s.w + 2*x + 1, (2*y+1)*s.w + 2*x, (2*y+1)*s.w + 2*x + 1} {
				c := s.pix[i]
				sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(sum[0] / 4), uint8(sum[1] / 4), uint8(sum[2] / 4), 255})
		}
	}
	return img
}
