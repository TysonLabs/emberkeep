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
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The Crossbow, the Stone Wand, the Storm Rod and the Spear: art made ahead
// of the weapons themselves (docs/storyboards). Nothing in the game refers
// to them yet, so these tests are what loads them.
var crossbowToSpear = []struct {
	id   string // of its icon, and with hyphens of its clips, -idle and -ready
	item func(upload bool) *Item
	grid func() *grid
	name string
	// The least and the most it may be from end to end, in blocks.
	short, long float64
	bothHands   bool // held in both hands when ready
}{
	{"crossbow", CrossbowItem, crossbowGrid, CrossbowName, 2, 2.5, true},
	{"stone_wand", StoneWandItem, stoneWandGrid, StoneWandName, 1.5, 2, false},
	{"storm_rod", StormRodItem, stormRodGrid, StormRodName, 2.3, 2.9, false},
	{"spear", SpearItem, spearGrid, SpearName, 3.5, 4.5, true}, // longer than a keeper is tall
}

func TestTheCrossbowToTheSpearLoad(t *testing.T) {
	seen := map[string]bool{}
	for _, it := range Items(Shapes()) {
		seen[it.Name] = true
	}
	for _, it := range StarterItems(false) {
		seen[it.Name] = true
	}
	for _, w := range crossbowToSpear {
		it, g := w.item(false), w.grid()
		if it.Name != w.name || seen[it.Name] {
			t.Errorf("%s is called %q, which is empty, wrong or taken", w.id, it.Name)
		}
		seen[it.Name] = true
		if it.Slot != MainHand || !it.Alone {
			t.Errorf("%s: slot %v, alone %v", it.Name, it.Slot, it.Alone)
		}
		if l := it.Hi[1] - it.Lo[1]; l < w.short || l > w.long {
			t.Errorf("%s is %.2f blocks long, want %v to %v", it.Name, l, w.short, w.long)
		}
		if pos, nrm, col := g.faces(); len(pos) == 0 || len(pos) != len(nrm) || len(col) != len(pos)/3*4 {
			t.Errorf("%s has no mesh", it.Name)
		}
		// The fist closes on the weapon itself, and no voxel is cut off by
		// the edge of the box it is sculpted in.
		if !g.filled(int(g.px), int(g.py), int(g.pz)) {
			t.Errorf("%s has nothing at its grip", it.Name)
		}
		for y := range g.ny {
			for z := range g.nz {
				for x := range g.nx {
					if g.filled(x, y, z) && (x == 0 || y == 0 || z == 0 || x == g.nx-1 || y == g.ny-1 || z == g.nz-1) {
						t.Fatalf("%s touches the edge of its box at %d, %d, %d", it.Name, x, y, z)
					}
				}
			}
		}
	}
}

// stanceOf reads one of a weapon's stances. They are kept apart from
// data/animation, which the game loads whole: a clip moves there when its
// weapon is built.
func stanceOf(t *testing.T, id, part string) *pose.Action {
	t.Helper()
	name := strings.ReplaceAll(id, "_", "-") + "-" + part + ".json"
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "data", "later", "animation", name))
	if err != nil {
		t.Fatal(err)
	}
	a, err := pose.ReadClip(name, b)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Loop {
		t.Fatalf("%s is not a stance", name)
	}
	return a
}

// posed gives a keeper holding a weapon in one of its stances.
func posed(m *Model, it *Item, stance *pose.Action) (*Figure, *FirstPerson) {
	// The animator takes only a stance it knows as a new movement.
	pose.Moves[stance.Name] = stance
	defer delete(pose.Moves, stance.Name)
	a := pose.Animator{Body: pose.Standard}
	still := pose.Input{Ground: true, Ready: true}
	a.Settle(pose.Motion{Lead: still, Then: still, Still: 30, Stance: stance})
	f := &Figure{Model: m, Pose: a.Pose(), Main: it}
	p, off := a.FirstPerson()
	return f, &FirstPerson{Model: m, Pose: p, Main: it, View: viewmodel.Tuned().Moved(off)}
}

// Each has a resting and a held stance, and the hands are on the weapon in
// the ones that need both: the left fist is beside the weapon's length.
func TestHowTheCrossbowToTheSpearAreHeld(t *testing.T) {
	c := gearSets[0].sculpt()
	m := newModel("Wayfarer", "", c, false)
	for _, w := range crossbowToSpear {
		it := w.item(false)
		for _, part := range []string{"idle", "ready"} {
			stance := stanceOf(t, w.id, part)
			f, fp := posed(&m, it, stance)
			low, tip, _ := f.BladeLine()
			for _, end := range [][3]float64{low, tip} {
				if end[1] < -0.02 {
					t.Errorf("%s-%s: an end is %.2f blocks under the ground", w.id, part, -end[1])
				}
			}
			if part == "idle" {
				continue
			}
			if tip[0] < 0.8 {
				t.Errorf("%s-ready: the end is only %.2f blocks ahead", w.id, tip[0])
			}
			if d := offLine(f.Fist(OffHand), low, tip); w.bothHands && d > 0.3 {
				t.Errorf("%s-ready: the left fist is %.2f blocks off the weapon", w.id, d)
			}
			if stance.FP == nil {
				t.Errorf("%s-ready has no first-person hold", w.id)
			}
			// In first person the weapon's far end is ahead of the eye and in
			// the view.
			at := fp.place()[pose.BoneGripR].Then(fp.main().at).Apply([3]float64{0, it.Hi[1] * 0.9, 0})
			if at[0] < 0.3 || math.Abs(at[2]) > at[0] || math.Abs(at[1]) > at[0]*0.8 {
				t.Errorf("%s-ready: in first person the end is out of sight at %.2f", w.id, at)
			}
		}
	}
}

// offLine is how far a point is from the line between two others.
func offLine(p, a, b [3]float64) float64 {
	var ab, ap [3]float64
	var l, d float64
	for k := range p {
		ab[k], ap[k] = b[k]-a[k], p[k]-a[k]
		l += ab[k] * ab[k]
		d += ab[k] * ap[k]
	}
	s := math.Max(0, math.Min(1, d/l))
	var n float64
	for k := range p {
		e := ap[k] - s*ab[k]
		n += e * e
	}
	return math.Sqrt(n)
}

// The sheets are drawn without a window, by the small painter below:
//
//	WEAPON_SHEETS=dir go test -run TestDrawTheCrossbowToTheSpear ./cmd/internal/figure
//
// Top row: the weapon from three sides, and its icon at 1×, 2× and 6×.
// Bottom row: at rest from the front and the side, ready, and ready in
// first person.
func TestDrawTheCrossbowToTheSpear(t *testing.T) {
	dir := os.Getenv("WEAPON_SHEETS")
	if dir == "" {
		t.Skip("WEAPON_SHEETS is not set")
	}
	c := gearSets[0].sculpt()
	m := newModel("Wayfarer", "", c, false)
	for _, w := range crossbowToSpear {
		it, g := w.item(false), w.grid()
		sheet := image.NewNRGBA(image.Rect(0, 0, 4*sheetW, 2*sheetH))
		put := func(i int, img image.Image) {
			r := image.Rect(0, 0, sheetW, sheetH).Add(image.Pt(i%4*sheetW, i/4*sheetH))
			draw.Draw(sheet, r, img, image.Point{}, draw.Src)
		}
		mid := [3]float64{(it.Lo[0] + it.Hi[0]) / 2, (it.Lo[1] + it.Hi[1]) / 2, 0}
		size := it.Hi[1] - it.Lo[1]
		// Lying on its side as it is carried for the crossbow (its top up),
		// upright for the others.
		at := rig.Shift(-mid[0], -mid[1], 0)
		if w.id == "crossbow" {
			at = held(MainHand, 0).Then(at)
		}
		for i, v := range [][3]float64{{60, 18, 1.25}, {90, 0, 1.25}, {35, 25, 0.6}} {
			if w.id == "crossbow" && i == 0 {
				v[1] = 50 // from above, to see the bow across it
			}
			p := newWeaponPainter()
			target := [3]float64{}
			if i == 2 { // a close look at its head
				target = at.Apply([3]float64{0, it.Hi[1] - 0.22*size, 0})
			}
			p.look(target, v[0], v[1], size*v[2]+0.35, 45)
			p.part(g, at)
			put(i, p.picture())
		}
		put(3, iconCell(t, w.id))
		for i, v := range []struct {
			clip       string
			yaw, ahead float64
		}{{"idle", 40, 0}, {"idle", 90, 0}, {"ready", 65, 0.4}} {
			f, _ := posed(&m, it, stanceOf(t, w.id, v.clip))
			p := newWeaponPainter()
			p.look([3]float64{0.3 + v.ahead*size/2, 1.4 + size/6, 0}, v.yaw, 8, 4.4+size*0.7, 45)
			p.ground = true
			placed := f.place()
			for bone, part := range c.parts() {
				if part != nil {
					p.part(part, placed[bone])
				}
			}
			p.part(g, placed[pose.BoneGripR].Then(f.main().at))
			put(4+i, p.picture())
		}
		_, fp := posed(&m, it, stanceOf(t, w.id, "ready"))
		p := newWeaponPainter()
		// As the player sees it, 70 degrees high on a wide screen (16:9),
		// which fills the cell from side to side.
		wide := math.Tan(35*math.Pi/180) * 16 / 9
		p.eye, p.ahead, p.right, p.up, p.zoom = [3]float64{}, [3]float64{1, 0, 0}, [3]float64{0, 0, 1}, [3]float64{0, 1, 0}, sheetW/wide/sheetH
		placed := fp.place()
		for bone, part := range c.parts() {
			if part != nil && fp.Drawn(bone) {
				p.part(part, placed[bone])
			}
		}
		p.part(g, placed[pose.BoneGripR].Then(fp.main().at))
		eyes := image.NewNRGBA(image.Rect(0, 0, sheetW, sheetH))
		draw.Draw(eyes, eyes.Bounds(), p.picture(), image.Point{}, draw.Src)
		const bar = (sheetH - sheetW*9/16) / 2
		draw.Draw(eyes, image.Rect(0, 0, sheetW, bar), image.Black, image.Point{}, draw.Src)
		draw.Draw(eyes, image.Rect(0, sheetH-bar, sheetW, sheetH), image.Black, image.Point{}, draw.Src)
		put(7, eyes)
		out, err := os.Create(filepath.Join(dir, w.id+".png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(out, sheet); err != nil {
			t.Fatal(err)
		}
		if err := out.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func iconCell(t *testing.T, id string) image.Image {
	cell := image.NewNRGBA(image.Rect(0, 0, sheetW, sheetH))
	draw.Draw(cell, cell.Bounds(), image.NewUniform(color.NRGBA{0x2A, 0x26, 0x30, 0xFF}), image.Point{}, draw.Src)
	f, err := os.Open(filepath.Join("..", "..", "emberkeep", "art", id+"_48.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	icon, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	lay := func(ox, oy, k int) {
		for y := range 48 * k {
			for x := range 48 * k {
				if _, _, _, a := icon.At(x/k, y/k).RGBA(); a != 0 {
					cell.Set(ox+x, oy+y, icon.At(x/k, y/k))
				}
			}
		}
	}
	lay(20, 30, 1)
	lay(10, 110, 2)
	lay(130, 40, 6)
	return cell
}

const sheetW, sheetH = 440, 380

// weaponPainter draws parts into a picture in memory, nearest first by depth, at
// twice the size and then halved: enough to look at a model, with the
// game's own faces, shades and joints, and no graphics card.
type weaponPainter struct {
	eye, ahead, right, up [3]float64
	zoom                  float64
	ground                bool
	depth                 []float64
	col                   []color.NRGBA
}

const paintW, paintH = 2 * sheetW, 2 * sheetH

func newWeaponPainter() *weaponPainter {
	return &weaponPainter{depth: make([]float64, paintW*paintH), col: make([]color.NRGBA, paintW*paintH)}
}

// look puts the eye round a point: yaw 0 sees a keeper from ahead, 90 from
// its right. field is how many degrees the picture is high.
func (p *weaponPainter) look(at [3]float64, yaw, pitch, far, field float64) {
	sy, cy := math.Sincos(yaw * math.Pi / 180)
	sp, cp := math.Sincos(pitch * math.Pi / 180)
	p.ahead = [3]float64{-cy * cp, -sp, -sy * cp}
	p.right = [3]float64{sy, 0, -cy}
	p.up = [3]float64{-cy * sp, cp, -sy * sp}
	for k := range p.eye {
		p.eye[k] = at[k] - p.ahead[k]*far
	}
	p.zoom = 1 / math.Tan(field/2*math.Pi/180)
}

func along(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func (p *weaponPainter) part(g *grid, at rig.Mat) {
	pos, nrm, col := g.faces()
	o := at.Origin()
	sun := [3]float64{0.42, 0.78, 0.46}
	for i := 0; i < len(pos); i += 9 {
		var s [3][3]float64 // on the picture, and how far ahead
		for k := range 3 {
			w := at.Apply([3]float64{float64(pos[i+3*k]), float64(pos[i+3*k+1]), float64(pos[i+3*k+2])})
			for a := range w {
				w[a] -= p.eye[a]
			}
			d := along(w, p.ahead)
			if d < 0.05 {
				d = math.NaN()
			}
			s[k] = [3]float64{paintW/2 + along(w, p.right)/d*p.zoom*paintH/2, paintH/2 - along(w, p.up)/d*p.zoom*paintH/2, d}
		}
		if math.IsNaN(s[0][2] + s[1][2] + s[2][2]) {
			continue
		}
		n := at.Apply([3]float64{float64(nrm[i]), float64(nrm[i+1]), float64(nrm[i+2])})
		for a := range n {
			n[a] -= o[a]
		}
		lit := (0.62 + 0.1*n[1] + 0.5*math.Max(0, along(n, sun))) / math.Sqrt(math.Max(1e-9, along(n, n)))
		c := col[i/3*4:]
		if c[3] == 0 {
			lit = 1
		}
		p.triangle(s, func(b [3]float64) color.NRGBA {
			var v [3]float64
			for k := range 3 {
				for a := range v {
					v[a] += b[k] * float64(c[4*k+a]) * lit
				}
			}
			return color.NRGBA{byteOf(v[0]), byteOf(v[1]), byteOf(v[2]), 255}
		})
	}
}

func byteOf(v float64) uint8 { return uint8(math.Max(0, math.Min(255, v))) }

func (p *weaponPainter) triangle(s [3][3]float64, c func(b [3]float64) color.NRGBA) {
	area := (s[1][0]-s[0][0])*(s[2][1]-s[0][1]) - (s[2][0]-s[0][0])*(s[1][1]-s[0][1])
	if math.Abs(area) < 1e-9 {
		return
	}
	x0 := max(0, int(min(s[0][0], s[1][0], s[2][0])))
	x1 := min(paintW-1, int(max(s[0][0], s[1][0], s[2][0]))+1)
	y0 := max(0, int(min(s[0][1], s[1][1], s[2][1])))
	y1 := min(paintH-1, int(max(s[0][1], s[1][1], s[2][1]))+1)
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			fx, fy := float64(x)+0.5, float64(y)+0.5
			b1 := ((fx-s[0][0])*(s[2][1]-s[0][1]) - (s[2][0]-s[0][0])*(fy-s[0][1])) / area
			b2 := ((s[1][0]-s[0][0])*(fy-s[0][1]) - (fx-s[0][0])*(s[1][1]-s[0][1])) / area
			b := [3]float64{1 - b1 - b2, b1, b2}
			if b[0] < 0 || b1 < 0 || b2 < 0 {
				continue
			}
			near := b[0]/s[0][2] + b1/s[1][2] + b2/s[2][2] // 1 over the distance
			if at := y*paintW + x; near > p.depth[at] {
				p.depth[at], p.col[at] = near, c(b)
			}
		}
	}
}

// picture gives what was drawn, over a sky and, when asked, grass.
func (p *weaponPainter) picture() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, sheetW, sheetH))
	for y := range sheetH {
		for x := range sheetW {
			var sum [3]int
			for i := range 4 {
				px, py := 2*x+i%2, 2*y+i/2
				c := p.col[py*paintW+px]
				if p.depth[py*paintW+px] == 0 {
					c = color.NRGBA{150, 196, 232, 255}
					up := (paintH/2 - float64(py)) / (p.zoom * paintH / 2)
					if down := p.ahead[1] + up*p.up[1]; p.ground && down < 0 {
						c = color.NRGBA{98, 150, 74, 255}
					}
				} else if down, h := p.ahead[1]+(paintH/2-float64(py))/(p.zoom*paintH/2)*p.up[1], p.eye[1]; p.ground && down < 0 && p.depth[py*paintW+px] < -down/h {
					c = color.NRGBA{98, 150, 74, 255} // under the ground
				}
				sum[0] += int(c.R)
				sum[1] += int(c.G)
				sum[2] += int(c.B)
			}
			img.SetNRGBA(x, y, color.NRGBA{uint8(sum[0] / 4), uint8(sum[1] / 4), uint8(sum[2] / 4), 255})
		}
	}
	return img
}
