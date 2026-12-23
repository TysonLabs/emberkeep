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
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The silhouette sheet (#478): each skill of a weapon in black at the
// moment that shows it best, drawn here with no window and no graphics
// card, from the game's own characters, clips and items. Each skill has to
// be told from its shape alone.
//
//	SILHOUETTES_OUT=/tmp/shapes go test -run TestSilhouetteSheet ./cmd/internal/figure
//
// saves <weapon>.png for each weapon in the folder, a row of cells in the
// order of the weapon's skills with its basic attack first, and under it
// the same skills a tenth of a second after their hit, and
// <weapon>-clips.png, a row for each skill with its whole clip in colour;
// <weapon>-first.png is the same as the player sees it in first person.

// paper is a picture being drawn, with a depth for each point.
type paper struct {
	img   *image.RGBA
	depth []float64
	// One block is scale points, and the point under at is the middle of
	// the picture's floor line.
	scale, floor float64
	black        bool
	yaw, pitch   float64 // the camera, in radians: 0, 0 sees the right side, ahead to the right
	eyes         bool    // seen from the origin through the character's own eyes, looking along +x
}

func newPaper(w, h int, black bool) *paper {
	p := &paper{img: image.NewRGBA(image.Rect(0, 0, w, h)), depth: make([]float64, w*h), scale: float64(h) / 4.6, floor: float64(h) * 0.86, black: black, pitch: 0.1}
	ground := color.RGBA{0xee, 0xe6, 0xd0, 255}
	if !black {
		ground = color.RGBA{0x9c, 0xc4, 0xe4, 255}
	}
	draw.Draw(p.img, p.img.Bounds(), image.NewUniform(ground), image.Point{}, draw.Src)
	for i := range p.depth {
		p.depth[i] = math.Inf(-1)
	}
	return p
}

// lowest is how high the lowest corner of the character's hips and legs is
// in a pose: 0 on the ground.
func (k *keeper) lowest(q *pose.Pose) float64 {
	at := k.rig.Place(q.Stance(nil), rig.Shift(0, q.Hips, 0), nil)
	low := math.Inf(1)
	for _, bone := range []int{pose.BonePelvis, pose.BoneThighR, pose.BoneThighL, pose.BoneShinR, pose.BoneShinL, pose.BoneFootR, pose.BoneFootL, pose.BoneToeR, pose.BoneToeL} {
		if g := k.parts[bone]; g != nil {
			pos, _, _ := g.faces()
			for i := 0; i < len(pos); i += 3 {
				low = min(low, at[bone].Apply([3]float64{float64(pos[i]), float64(pos[i+1]), float64(pos[i+2])})[1])
			}
		}
	}
	return low
}

// see gives where a point is on the picture, and how near it is.
func (p *paper) see(v [3]float64) (x, y, near float64) {
	if p.eyes {
		h := float64(p.img.Rect.Dy())
		ahead := max(v[0], 0.02)
		far := h / 2 / math.Tan(eyesFOV/2*math.Pi/180) / ahead
		return float64(p.img.Rect.Dx())/2 + v[2]*far, h/2 - v[1]*far, -v[0]
	}
	c, s := math.Cos(p.yaw), math.Sin(p.yaw)
	right, toward := v[0]*c+v[2]*s, -v[0]*s+v[2]*c
	up := v[1]*math.Cos(p.pitch) - toward*math.Sin(p.pitch)
	near = toward*math.Cos(p.pitch) + v[1]*math.Sin(p.pitch)
	return float64(p.img.Rect.Dx())/2 + right*p.scale, p.floor - up*p.scale, near
}

func (p *paper) grid(g *grid, at rig.Mat) {
	if g == nil {
		return
	}
	pos, nrm, col := g.faces()
	o := at.Origin()
	for i := 0; i < len(pos); i += 9 {
		var x, y, z [3]float64
		for k := range 3 {
			x[k], y[k], z[k] = p.see(at.Apply([3]float64{float64(pos[i+3*k]), float64(pos[i+3*k+1]), float64(pos[i+3*k+2])}))
		}
		n := at.Apply([3]float64{float64(nrm[i]), float64(nrm[i+1]), float64(nrm[i+2])})
		light := 0.62 + 0.25*(n[1]-o[1]) + 0.13*(n[2]-o[2])
		c := color.RGBA{0x0a, 0x0a, 0x0a, 255}
		if !p.black {
			j := i / 3 * 4
			c = color.RGBA{shadeByte(col[j], float32(light)), shadeByte(col[j+1], float32(light)), shadeByte(col[j+2], float32(light)), 255}
		}
		p.triangle(x, y, z, c)
	}
}

func (p *paper) triangle(x, y, z [3]float64, c color.RGBA) {
	if p.eyes && max(z[0], z[1], z[2]) > -0.05 {
		return // at the eye or behind it
	}
	w, h := p.img.Rect.Dx(), p.img.Rect.Dy()
	area := (x[1]-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(y[1]-y[0])
	if math.Abs(area) < 1e-9 {
		return
	}
	x0, x1 := max(0, int(min(x[0], x[1], x[2]))), min(w-1, int(max(x[0], x[1], x[2]))+1)
	y0, y1 := max(0, int(min(y[0], y[1], y[2]))), min(h-1, int(max(y[0], y[1], y[2]))+1)
	for py := y0; py <= y1; py++ {
		for px := x0; px <= x1; px++ {
			fx, fy := float64(px)+0.5, float64(py)+0.5
			b := ((fx-x[0])*(y[2]-y[0]) - (x[2]-x[0])*(fy-y[0])) / area
			d := ((x[1]-x[0])*(fy-y[0]) - (fx-x[0])*(y[1]-y[0])) / area
			if b < 0 || d < 0 || b+d > 1 {
				continue
			}
			if near := z[0] + b*(z[1]-z[0]) + d*(z[2]-z[0]); near > p.depth[py*w+px] {
				p.depth[py*w+px] = near
				p.img.SetRGBA(px, py, c)
			}
		}
	}
}

// keeper is a character drawn on paper: its parts and what it can hold.
type keeper struct {
	parts         []*grid
	rig           *rig.Rig
	sword, shield *Item
	swordG        *grid
	shieldG       *grid
	bow           *Item
}

func paperKeeper(t testing.TB) *keeper {
	t.Helper()
	k := &keeper{rig: voxBody.Rig(), bow: StarterItems(false)[0]}
	for i := range gearSets {
		c := gearSets[i].sculpt()
		w, s := c.items(false)
		if gearSets[i].name == "Wayfarer" {
			k.parts = c.parts()
		}
		if w != nil && w.Name == "Arming sword" {
			k.sword, k.swordG = w, c.weapon
		}
		if s != nil && s.Name == "Keep shield" {
			k.shield, k.shieldG = s, c.shield
		}
	}
	if k.parts == nil || k.sword == nil || k.shield == nil {
		t.Fatal("no Wayfarer, Arming sword or Keep shield")
	}
	return k
}

// draw draws the character in a pose, with a family's weapon.
func (k *keeper) draw(p *paper, q *pose.Pose, f progress.Family) {
	at := k.rig.Place(q.Stance(nil), rig.Shift(0, q.Hips, 0), nil)
	for bone, g := range k.parts {
		p.grid(g, at[bone])
	}
	if f != progress.Bow {
		p.grid(k.swordG, at[MainHand.bone()].Then(edged(k.sword, q.BladeEdge).at))
		p.grid(k.shieldG, at[OffHand.bone()].Then(k.shield.at))
		return
	}
	it := drawnBow(k.bow, at[OffHand.bone()], at[MainHand.bone()], q.StringDraw, q.ArrowFan, stringThird)
	hold := at[OffHand.bone()].Then(it.at)
	p.grid(bowGrid(), hold)
	var buf [bowPieces]bowPiece
	for _, piece := range it.bow.pieces(&buf) {
		p.grid(it.bow.grids[piece.shape], hold.Then(piece.at))
	}
}

// eyesFOV is the game's field of view, in degrees.
const eyesFOV = 70.0

// eyes draws the arms as the player sees them in first person.
func (k *keeper) eyes(p *paper, a *pose.Animator, f progress.Family) {
	q, off := a.FirstPerson()
	fp := &FirstPerson{Model: &Model{Rig: k.rig}, Pose: q, Main: k.sword, Off: k.shield, View: viewmodel.Tuned().Moved(off)}
	if f == progress.Bow {
		fp.Main, fp.Off = nil, k.bow
	}
	at := fp.place()
	p.eyes = true
	for bone, g := range k.parts {
		if fp.Drawn(bone) {
			p.grid(g, at[bone])
		}
	}
	hold := at[OffHand.bone()]
	if f != progress.Bow {
		p.grid(k.swordG, at[MainHand.bone()].Then(fp.main().at))
		p.grid(k.shieldG, hold.Then(fp.gripped().at))
		return
	}
	it := fp.off(at)
	hold = hold.Then(it.at)
	p.grid(bowGrid(), hold)
	var buf [bowPieces]bowPiece
	for _, piece := range it.bow.pieces(&buf) {
		p.grid(it.bow.grids[piece.shape], hold.Then(piece.at))
	}
}

// poseAt gives the body's pose at a time into a skill's clip, as the game
// plays it from the weapon's own stance.
func poseAt(act *pose.Action, at float64) pose.Pose {
	a := playedTo(act, at)
	return a.Pose()
}

func playedTo(act *pose.Action, at float64) *pose.Animator {
	a := &pose.Animator{}
	a.Settle(pose.Motions[act.Name])
	a.Start(act)
	in := pose.Motions[act.Name].Then
	for t := 0.0; t < at-1e-9; {
		dt := math.Min(1.0/120, at-t)
		a.Advance(in, dt)
		t += dt
	}
	return a
}

// shown is the moment a skill is told by: its hit, or the last of the
// draw for a shot, while the arrow is still on the string.
func shown(s *combat.Skill) float64 {
	if s.Shot != nil {
		return s.Act.WindUp - 0.001
	}
	return s.Act.HitTime()
}

func silhouetteSkills(f progress.Family) []combat.Skill {
	w := combat.Of(f)
	return append([]combat.Skill{w.Basic}, w.Skills...)
}

func TestSilhouetteSheet(t *testing.T) {
	out := os.Getenv("SILHOUETTES_OUT")
	if out == "" {
		t.Skip("SILHOUETTES_OUT is not set")
	}
	k := paperKeeper(t)
	const cell, frames, wide = 300, 9, 300 * 16 / 9
	for _, f := range []progress.Family{progress.Bow, progress.SwordShield} {
		skills := silhouetteSkills(f)
		sheet := image.NewRGBA(image.Rect(0, 0, cell*len(skills), 2*cell))
		clips := image.NewRGBA(image.Rect(0, 0, cell*frames, cell*len(skills)))
		first := image.NewRGBA(image.Rect(0, 0, wide*frames, cell*len(skills)))
		for i := range skills {
			s := &skills[i]
			for row, at := range []float64{shown(s), s.Act.HitTime() + 0.1} {
				p := newPaper(cell-6, cell-6, true)
				q := poseAt(s.Act, at)
				k.draw(p, &q, f)
				draw.Draw(sheet, image.Rect(i*cell+3, row*cell+3, (i+1)*cell-3, (row+1)*cell-3), p.img, image.Point{}, draw.Src)
			}
			for j := range frames {
				at := s.Act.Length() * float64(j) / (frames - 1)
				if near := s.Act.HitTime(); math.Abs(at-near) <= s.Act.Length()/(frames-1)/2 {
					at = near
				}
				p := newPaper(cell-6, cell-6, false)
				p.yaw = -0.35
				q := poseAt(s.Act, math.Min(at, s.Act.Length()-0.001))
				k.draw(p, &q, f)
				in := image.Rect(j*cell+3, i*cell+3, (j+1)*cell-3, (i+1)*cell-3)
				draw.Draw(clips, in, p.img, image.Point{}, draw.Src)
				p = newPaper(wide-6, cell-6, false)
				k.eyes(p, playedTo(s.Act, math.Min(at, s.Act.Length()-0.001)), f)
				draw.Draw(first, image.Rect(j*wide+3, i*cell+3, (j+1)*wide-3, (i+1)*cell-3), p.img, image.Point{}, draw.Src)
			}
		}
		name := strings.ReplaceAll(f.ID(), "_", "-")
		for file, img := range map[string]image.Image{name + ".png": sheet, name + "-clips.png": clips, name + "-first.png": first} {
			w, err := os.Create(filepath.Join(out, file))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(w, img); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// A skill's clip keeps the body on the ground (#478): the clips that move
// the whole body set how high the hips are, so a foot could sink in or
// the body float. Only a hop leaves the ground.
func TestSkillClipsStandOnTheGround(t *testing.T) {
	k := paperKeeper(t)
	const deep, high = 0.12, 0.1
	for _, f := range []progress.Family{progress.Bow, progress.SwordShield} {
		for _, s := range silhouetteSkills(f) {
			low, top, lowAt, topAt := math.Inf(1), math.Inf(-1), 0.0, 0.0
			for at := 0.0; at < s.Act.Length(); at += 0.02 {
				q := poseAt(s.Act, at)
				l := k.lowest(&q)
				if l < low {
					low, lowAt = l, at
				}
				if l > top {
					top, topAt = l, at
				}
			}
			t.Logf("%s: from %.3f at %.0f ms to %.3f at %.0f ms", s.Act.Name, low, lowAt*1000, top, topAt*1000)
			if low < -deep {
				t.Errorf("%s: a foot is %.2f blocks under the ground at %.0f ms", s.Act.Name, -low, lowAt*1000)
			}
			if hop := s.Act == pose.BowLeap || s.Act == pose.BowTriple; top > high && !hop {
				t.Errorf("%s: the body floats %.2f blocks up at %.0f ms", s.Act.Name, top, topAt*1000)
			}
		}
	}
}
