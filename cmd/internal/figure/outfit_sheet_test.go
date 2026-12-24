package figure

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/mesh"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The outfits' sheets, drawn by the processor with no window and no
// graphics card:
//
//	OUTFIT_SHEETS=/tmp/sheets go test -run TestDrawOutfitSheets ./cmd/internal/figure
//
// writes one picture for each outfit: how it grows, its rest and its held
// pose, first person, and its shape in black.

// painter is a picture with a depth for each pixel, seen from an eye.
type painter struct {
	img   *image.NRGBA
	depth []float64
	cam   rig.Mat // the eye's frame: +X ahead, +Y up, +Z right
	zoom  float64 // pixels to a block, one block ahead
	black bool
}

// newPainter looks at a point from round it: a yaw of 0 sees the face of a
// figure that faces +X, and 90 sees its right side.
func newPainter(w, h int, look [3]float64, yaw, pitch, dist, fov float64) *painter {
	const deg = math.Pi / 180
	sy, cy := math.Sincos(yaw * deg)
	sp, cp := math.Sincos(pitch * deg)
	eye := [3]float64{look[0] + dist*cp*cy, look[1] + dist*sp, look[2] + dist*cp*sy}
	p := &painter{zoom: float64(h) / 2 / math.Tan(fov/2*deg)}
	p.cam = rig.Shift(eye[0], eye[1], eye[2]).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Atan2(-sy, -cy)})).
		Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -pitch * deg}))
	p.clear(w, h)
	return p
}

func (p *painter) clear(w, h int) {
	p.img = image.NewNRGBA(image.Rect(0, 0, w, h))
	p.depth = make([]float64, w*h)
	for i := range p.depth {
		p.depth[i] = math.Inf(1)
	}
	for y := range h {
		k := 1 - 0.18*float64(y)/float64(h)
		c := color.NRGBA{uint8(196 * k), uint8(208 * k), uint8(214 * k), 255}
		for x := range w {
			p.img.SetNRGBA(x, y, c)
		}
	}
}

// triangle fills one triangle of the world in one colour, near things over
// far ones.
func (p *painter) triangle(world [3][3]float64, c color.NRGBA) {
	var s [3][3]float64
	b := p.img.Bounds()
	for i, w := range world {
		v := localIn(p.cam, w)
		if v[0] < 0.05 {
			return
		}
		s[i] = [3]float64{float64(b.Dx())/2 + v[2]/v[0]*p.zoom, float64(b.Dy())/2 - v[1]/v[0]*p.zoom, 1 / v[0]}
	}
	area := (s[1][0]-s[0][0])*(s[2][1]-s[0][1]) - (s[2][0]-s[0][0])*(s[1][1]-s[0][1])
	if area == 0 {
		return
	}
	x0, x1 := min(s[0][0], s[1][0], s[2][0]), max(s[0][0], s[1][0], s[2][0])
	y0, y1 := min(s[0][1], s[1][1], s[2][1]), max(s[0][1], s[1][1], s[2][1])
	for y := max(0, int(y0)); y < b.Dy() && float64(y) <= y1; y++ {
		for x := max(0, int(x0)); x < b.Dx() && float64(x) <= x1; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			u := ((s[1][0]-px)*(s[2][1]-py) - (s[2][0]-px)*(s[1][1]-py)) / area
			v := ((s[2][0]-px)*(s[0][1]-py) - (s[0][0]-px)*(s[2][1]-py)) / area
			w := 1 - u - v
			if u < 0 || v < 0 || w < 0 {
				continue
			}
			d := 1 / (u*s[0][2] + v*s[1][2] + w*s[2][2])
			if i := y*b.Dx() + x; d < p.depth[i] {
				p.depth[i] = d
				p.img.SetNRGBA(x, y, c)
			}
		}
	}
}

// part paints a part placed in the world, lit as the figure's shader lights
// it, and its shadow on the ground when it stands on one.
func (p *painter) part(g *grid, at rig.Mat, ground bool) {
	if g == nil {
		return
	}
	pos, nrm, col := g.faces()
	sun, sky, direct := mesh.Sun()
	o := at.Origin()
	for i := 0; i < len(pos)/3; i += 3 {
		var w, flat [3][3]float64
		for k := range 3 {
			j := 3 * (i + k)
			w[k] = at.Apply([3]float64{float64(pos[j]), float64(pos[j+1]), float64(pos[j+2])})
			t := w[k][1] / float64(sun[1])
			flat[k] = [3]float64{w[k][0] - t*float64(sun[0]), 0.002, w[k][2] - t*float64(sun[2])}
		}
		n := at.Apply([3]float64{float64(nrm[3*i]), float64(nrm[3*i+1]), float64(nrm[3*i+2])})
		var toSun, length float64
		for k := range 3 {
			n[k] -= o[k]
			length += n[k] * n[k]
		}
		length = math.Sqrt(length)
		for k := range 3 {
			toSun += n[k] / length * float64(sun[k])
		}
		c := color.NRGBA{A: 255}
		for k, to := range []*uint8{&c.R, &c.G, &c.B} {
			// One colour a face: the mean of its corners.
			v := (float64(col[4*i+k]) + float64(col[4*(i+1)+k]) + float64(col[4*(i+2)+k])) / 3
			if col[4*i+3] != 0 {
				v *= float64(sky[k])*(0.86+0.14*n[1]/length) + float64(direct[k])*math.Max(toSun, 0)
			}
			*to = uint8(math.Min(255, v))
		}
		if p.black {
			c = color.NRGBA{12, 10, 9, 255}
		}
		p.triangle(w, c)
		if ground && !p.black {
			p.triangle(flat, color.NRGBA{120, 132, 112, 255})
		}
	}
}

// floor paints the ground a figure stands on.
func (p *painter) floor() {
	c := color.NRGBA{156, 170, 146, 255}
	for x := -3; x < 3; x++ {
		for z := -3; z < 3; z++ {
			a, b, d, e := [3]float64{float64(x), 0, float64(z)}, [3]float64{float64(x + 1), 0, float64(z)}, [3]float64{float64(x + 1), 0, float64(z + 1)}, [3]float64{float64(x), 0, float64(z + 1)}
			p.triangle([3][3]float64{a, b, d}, c)
			p.triangle([3][3]float64{a, d, e}, c)
		}
	}
}

// figure paints a character with an outfit on.
func (p *painter) figure(f *Figure, o *Outfit) {
	placed := f.place()
	for bone, g := range f.Model.sculpt.parts() {
		p.part(g, placed[bone], true)
	}
	it := f.main()
	p.part(o.main.grid(), placed[MainHand.bone()].Then(it.at), true)
	for _, w := range o.Worn {
		p.part(w.of.grid(), f.wornAt(w, placed), true)
	}
}

// eyes paints what the keeper's own eyes see of the arms and the outfit.
func (p *painter) eyes(f *FirstPerson, o *Outfit) {
	placed := f.place()
	for bone, g := range f.Model.sculpt.parts() {
		if f.Drawn(bone) {
			p.part(g, placed[bone], false)
		}
	}
	p.part(o.main.grid(), placed[MainHand.bone()].Then(f.main().at), false)
	for _, w := range o.Worn {
		if w.View != nil {
			p.part(w.of.grid(), f.Camera().Then(*w.View), false)
		}
	}
}

// clipPath gives where an outfit's clip is: the Herb Satchel's are in the
// game (#468), and the others wait in later/ until their weapons are built,
// as the game loads every clip in data/animation.
func clipPath(name string) string {
	if strings.HasPrefix(name, "herb-satchel-") {
		return filepath.Join("..", "..", "..", "data", "animation", name+".json")
	}
	return filepath.Join("later", name+".json")
}

// outfitClip reads a clip of an outfit's.
func outfitClip(t testing.TB, name string) (*pose.Action, []byte) {
	t.Helper()
	b, err := os.ReadFile(clipPath(name))
	if err != nil {
		t.Fatal(err)
	}
	a, err := pose.ReadClip(name+".json", b)
	if err != nil {
		t.Fatal(err)
	}
	return a, b
}

// outfitPose gives a stance of an outfit's, by its part's name, at a time.
func outfitPose(t testing.TB, name string, body pose.Body, at float64) (third, first pose.Pose, off pose.Offsets) {
	t.Helper()
	stance, _ := outfitClip(t, name)
	pose.Moves[name] = stance // an animator plays only a clip that is known
	defer delete(pose.Moves, name)
	a := pose.Animator{Body: body}
	in := pose.Input{Ground: true, Ready: true}
	a.Settle(pose.Motion{Lead: in, Then: in, Still: 30, Stance: stance})
	for range int(at * 60) {
		a.Advance(in, 1.0/60)
	}
	first, off = a.FirstPerson()
	return a.Pose(), first, off
}

func TestDrawOutfitSheets(t *testing.T) {
	dir := os.Getenv("OUTFIT_SHEETS")
	if dir == "" {
		t.Skip("OUTFIT_SHEETS is not set")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	const w, h, across, fine = 400, 400, 4, 2
	models := Shapes()
	for _, set := range outfitsInEveryLook() {
		o := set[0]
		var panels []*painter
		// Alone, as it grows.
		for _, look := range set[:3] {
			lo, hi := look.Main.Lo, look.Main.Hi
			p := newPainter(w*fine, h*fine, [3]float64{0, (lo[1] + hi[1]) / 2, 0}, 28, 12, (hi[1]-lo[1])*1.7+0.7, 40)
			if len(look.Worn) > 0 { // the big worn thing, with what is in the hand beside it
				p = newPainter(w*fine, h*fine, [3]float64{0, 0.25, 0.05}, 28, 18, 3.4, 40)
				turn := rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 0})
				if look.Worn[1].Hangs {
					turn = rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: -math.Pi / 3})
				}
				first := look.Worn[1].at.Origin()
				for _, worn := range look.Worn[1:] {
					q := worn.at.Origin()
					p.part(worn.of.grid(), turn.Then(rig.Shift(q[0]-first[0], q[1]-first[1], q[2]-first[2])).Then(turnOnly(worn.at)), false)
				}
				p.part(look.main.grid(), rig.Shift(0.3, 0, -0.95), false)
			} else {
				p.part(look.main.grid(), rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: math.Pi / 2}), false)
			}
			panels = append(panels, p)
		}
		stand := func(stance string, model int, at, yaw float64, black bool) {
			third, _, _ := outfitPose(t, o.Rest+"-"+stance, models[model].Body, at)
			f := &Figure{Model: &models[model], Pose: third, Main: o.Main}
			p := newPainter(w*fine, h*fine, [3]float64{0, 2.1, 0}, yaw, 9, 7.8, 40)
			if p.black = black; !black {
				p.floor()
			}
			p.figure(f, o)
			panels = append(panels, p)
		}
		eyes := func(stance string) {
			_, first, off := outfitPose(t, o.Rest+"-"+stance, models[0].Body, 0)
			f := &FirstPerson{Model: &models[0], Pose: first, Main: o.Main, View: viewmodel.Tuned().Moved(off)}
			// As wide as the game's window, with its field of view.
			p := &painter{cam: f.Camera(), zoom: float64(w*fine) * 9 / 16 / 2 / math.Tan(35*math.Pi/180)}
			p.clear(w*fine, h*fine)
			p.eyes(f, o)
			bar := h * fine * 7 / 32
			draw.Draw(p.img, image.Rect(0, 0, w*fine, bar), image.Black, image.Point{}, draw.Src)
			draw.Draw(p.img, image.Rect(0, h*fine-bar, w*fine, h*fine), image.Black, image.Point{}, draw.Src)
			panels = append(panels, p)
		}
		if len(set) > 3 { // the other seasons
			for _, look := range set[3:] {
				p := newPainter(w*fine, h*fine, [3]float64{0, 1.75, 0}, 75, 9, 4.4, 40)
				third, _, _ := outfitPose(t, o.Rest+"-idle", models[0].Body, 0)
				p.floor()
				p.figure(&Figure{Model: &models[0], Pose: third, Main: o.Main}, look)
				panels = append(panels, p)
			}
		}
		eyes("ready")
		for _, stance := range []string{"idle", "ready"} {
			stand(stance, 0, 0, 40, false)
			stand(stance, 0, 0, 90, false)
			stand(stance, 0, 0, 215, false)
			stand(stance, 0, 0, 60, true)
		}
		stand("idle", 1, 0, 40, false) // over the thicker gear too
		stand("idle", 2, 0, 40, false)
		stand("ready", 1, 1, -40, false)
		stand("ready", 2, 1, 0, false)
		sheet := image.NewNRGBA(image.Rect(0, 0, across*w, (len(panels)+across-1)/across*h))
		for i, p := range panels {
			small := image.NewNRGBA(image.Rect(0, 0, w, h))
			for y := range h {
				for x := range w {
					var sum [3]int
					for dy := range fine {
						for dx := range fine {
							c := p.img.NRGBAAt(x*fine+dx, y*fine+dy)
							sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
						}
					}
					small.SetNRGBA(x, y, color.NRGBA{uint8(sum[0] / (fine * fine)), uint8(sum[1] / (fine * fine)), uint8(sum[2] / (fine * fine)), 255})
				}
			}
			at := image.Pt(i%across*w, i/across*h)
			draw.Draw(sheet, image.Rect(at.X, at.Y, at.X+w-2, at.Y+h-2), small, image.Point{}, draw.Src)
		}
		file, err := os.Create(filepath.Join(dir, strings.ReplaceAll(o.Rest, " ", "-")+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(file, sheet); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

// turnOnly is a placing with its shift taken out.
func turnOnly(m rig.Mat) rig.Mat { m[9], m[10], m[11] = 0, 0, 0; return m }

// outfitsInEveryLook makes every outfit, a row for each: plain, fine and
// grand first, then the satchel's other seasons.
func outfitsInEveryLook() [][]*Outfit {
	var rows [][]*Outfit
	for _, build := range []func(Grown, bool) *Outfit{
		GreatAxe, FrostStaff, WarDrum,
		func(n Grown, up bool) *Outfit { return HerbSatchel(n, SpringHerbs, up) },
	} {
		rows = append(rows, []*Outfit{build(GrownPlain, false), build(GrownFine, false), build(GrownGrand, false)})
	}
	for s := SummerHerbs; s <= WinterHerbs; s++ {
		rows[3] = append(rows[3], HerbSatchel(GrownPlain, s, false))
	}
	return rows
}
