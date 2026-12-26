package figure

import (
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The Fire Staff's bodies (#478), drawn by the processor alone: no window
// opens. The sheet of silhouettes and the check that no two skills share a
// shape use the same pictures.
//
//	STAFF_SHEET=/tmp/staff.png go test -run TestStaffSheet ./cmd/internal/figure

// staffCanvas is a picture with a depth for each point. Its scale is
// staffDot points a block, and the feet stand staffFloor points above its
// bottom edge.
type staffCanvas struct {
	img   *image.RGBA
	depth []float64
}

const (
	staffDot   = 38
	staffSide  = 300
	staffFloor = 40
)

func newStaffCanvas() *staffCanvas {
	c := &staffCanvas{image.NewRGBA(image.Rect(0, 0, staffSide, staffSide)), make([]float64, staffSide*staffSide)}
	draw.Draw(c.img, c.img.Bounds(), image.NewUniform(color.RGBA{233, 220, 192, 255}), image.Point{}, draw.Src)
	for i := range c.depth {
		c.depth[i] = math.Inf(1)
	}
	return c
}

// staffView is where the picture is taken from, in degrees: yaw 0 is from
// ahead of the keeper, 90 from its right and 180 from behind; pitch looks
// down.
type staffView struct{ yaw, pitch float64 }

// draw puts a part at its place in the picture, in black or in its own
// colours.
func (c *staffCanvas) draw(g *grid, at rig.Mat, v staffView, black bool) {
	pos, _, col := g.faces()
	sy, cy := math.Sincos(v.yaw * math.Pi / 180)
	sp, cp := math.Sincos(v.pitch * math.Pi / 180)
	for i := 0; i+9 <= len(pos); i += 9 {
		var s [3][3]float64
		for k := range s {
			q := at.Apply([3]float64{float64(pos[i+3*k]), float64(pos[i+3*k+1]), float64(pos[i+3*k+2])})
			near := q[0]*cy + q[2]*sy // toward the camera, on the level
			s[k] = [3]float64{
				staffSide/2 + staffDot*(q[0]*sy-q[2]*cy),
				staffSide - staffFloor - staffDot*(q[1]*cp-near*sp),
				-(near*cp + q[1]*sp),
			}
		}
		area := (s[1][0]-s[0][0])*(s[2][1]-s[0][1]) - (s[2][0]-s[0][0])*(s[1][1]-s[0][1])
		if math.Abs(area) < 1e-9 {
			continue
		}
		ink := color.RGBA{12, 11, 10, 255}
		if !black {
			ink = color.RGBA{col[i/3*4], col[i/3*4+1], col[i/3*4+2], 255}
		}
		x0, x1 := min(s[0][0], s[1][0], s[2][0]), max(s[0][0], s[1][0], s[2][0])
		y0, y1 := min(s[0][1], s[1][1], s[2][1]), max(s[0][1], s[1][1], s[2][1])
		for y := max(0, int(y0)); y <= min(staffSide-1, int(y1)); y++ {
			for x := max(0, int(x0)); x <= min(staffSide-1, int(x1)); x++ {
				px, py := float64(x)+0.5, float64(y)+0.5
				a := ((s[1][0]-px)*(s[2][1]-py) - (s[2][0]-px)*(s[1][1]-py)) / area
				b := ((s[2][0]-px)*(s[0][1]-py) - (s[0][0]-px)*(s[2][1]-py)) / area
				if a < 0 || b < 0 || a+b > 1 {
					continue
				}
				z := a*s[0][2] + b*s[1][2] + (1-a-b)*s[2][2]
				if at := y*staffSide + x; z < c.depth[at] {
					c.depth[at] = z
					c.img.SetRGBA(x, y, ink)
				}
			}
		}
	}
}

// drawStaffKeeper draws a keeper in a pose with the Fire Staff in hand.
func drawStaffKeeper(parts []*grid, p pose.Pose, v staffView, black bool) *staffCanvas {
	c := newStaffCanvas()
	at := voxBody.Rig().Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
	for bone, g := range parts {
		if g != nil {
			c.draw(g, at[bone], v, black)
		}
	}
	c.draw(staffGrid(), staffAt(at), v, black)
	return c
}

// staffAt gives where the staff in the weapon hand is.
func staffAt(at []rig.Mat) rig.Mat {
	return at[pose.BoneGripR].Then(held(MainHand, 0))
}

// staffPoses plays a movement from the staff's rest, as the game does, and
// gives its pose at some moments, in seconds from its start.
func staffPoses(t *testing.T, act *pose.Action, in pose.Input, moments ...float64) []pose.Pose {
	t.Helper()
	pose.RelaxedFrom(fluidity.TunedRelaxed) // as the game has it
	defer pose.RelaxedFrom(nil)
	m := pose.Motions[act.Name]
	m.Lead, m.Then = in, in
	var a pose.Animator
	a.Settle(m)
	a.Start(act)
	var out []pose.Pose
	const frame = 1.0 / 1000
	for i := 0; len(out) < len(moments); i++ {
		if float64(i)*frame >= moments[len(out)]-1e-9 {
			out = append(out, a.Pose())
		}
		a.Advance(in, frame)
	}
	return out
}

var staffStanding = pose.Input{Ground: true, Ready: true, Rest: pose.RestStaff}

// staffSkill is a skill of the Fire Staff on the sheet, and the moment its
// shape is taken at: its hit, but for the Fireball, whose board shows the
// thrower on one leg just after the ball leaves.
type staffSkill struct {
	name string
	act  *pose.Action
	at   float64
}

func staffSheetSkills() []staffSkill {
	w := combat.Of(progress.FireStaff)
	out := []staffSkill{{w.Basic.Name, w.Basic.Act, w.Basic.Act.HitTime()}}
	for _, s := range w.Skills {
		at := s.Act.HitTime()
		if s.Act == pose.StaffFireball {
			at = 0.58
		}
		out = append(out, staffSkill{s.Name, s.Act, at})
	}
	return out
}

// Draw the sheet: a column for each skill, its shape from the right, a
// little ahead and behind (the game's own camera), then its colours.
func TestStaffSheet(t *testing.T) {
	out := os.Getenv("STAFF_SHEET")
	if out == "" {
		t.Skip("STAFF_SHEET is not set")
	}
	parts := gearSets[0].sculpt().parts()
	skills := staffSheetSkills()
	views := []staffView{{90, 0}, {55, 8}, {180, 12}}
	sheet := image.NewRGBA(image.Rect(0, 0, len(skills)*staffSide, 4*(staffSide+4)))
	draw.Draw(sheet, sheet.Bounds(), image.White, image.Point{}, draw.Src)
	put := func(col, row int, c *staffCanvas) {
		at := image.Pt(col*staffSide, row*(staffSide+4))
		draw.Draw(sheet, image.Rectangle{Min: at, Max: at.Add(image.Pt(staffSide-4, staffSide))}, c.img, image.Point{}, draw.Src)
	}
	for i, s := range skills {
		t.Logf("column %d: %s (%s) at %.0f ms", i+1, s.name, s.act.Name, s.at*1000)
		p := staffPoses(t, s.act, staffStanding, s.at)[0]
		for row, v := range views {
			put(i, row, drawStaffKeeper(parts, p, v, true))
		}
		put(i, 3, drawStaffKeeper(parts, p, views[1], false))
	}
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, sheet); err != nil {
		t.Fatal(err)
	}
}

// alike gives how much of two shapes is shared: the points black in both
// over the points black in either.
func (c *staffCanvas) alike(o *staffCanvas) float64 {
	both, either := 0, 0
	for i := range c.depth {
		a, b := !math.IsInf(c.depth[i], 1), !math.IsInf(o.depth[i], 1)
		if a && b {
			both++
		}
		if a || b {
			either++
		}
	}
	return float64(both) / float64(either)
}

// Each skill of the Fire Staff has a shape of its own (#478): from the
// side no two share much of their black, and from behind, as the game's
// camera sees them, none is another's. They shared all of it while four
// skills played one clip.
func TestTheFireStaffsSkillsHaveShapesOfTheirOwn(t *testing.T) {
	parts := gearSets[0].sculpt().parts()
	skills := staffSheetSkills()
	for _, c := range []struct {
		name string
		view staffView
		most float64
	}{{"the side", staffView{90, 0}, 0.5}, {"behind", staffView{180, 12}, 0.7}} {
		var shapes []*staffCanvas
		for _, s := range skills {
			shapes = append(shapes, drawStaffKeeper(parts, staffPoses(t, s.act, staffStanding, s.at)[0], c.view, true))
		}
		for i := range shapes {
			for j := range i {
				got := shapes[i].alike(shapes[j])
				t.Logf("from %s, %s and %s share %.2f", c.name, skills[j].name, skills[i].name, got)
				if skills[i].name == "Arcane Nova" && skills[j].name == "Fire Ring" {
					continue // it plays a quicker Fire Ring until Design makes its own (#606)
				}
				if got > c.most {
					t.Errorf("from %s, %s and %s share %.2f of their shapes, more than %.2f", c.name, skills[j].name, skills[i].name, got, c.most)
				}
			}
		}
	}
}

// Both fists stay on the staff while the board has them there: at each
// skill's shape, but for the Flame Line, which is drawn with one hand.
func TestBothHandsHoldTheFireStaff(t *testing.T) {
	for _, s := range staffSheetSkills() {
		p := staffPoses(t, s.act, staffStanding, s.at)[0]
		at := voxBody.Rig().Place(p.Stance(nil), rig.Shift(0, p.Hips, 0), nil)
		left, off := at[pose.BoneGripL].Origin(), math.Inf(1)
		for up := -0.85; up < 2; up += 0.05 {
			off = min(off, dist(left, staffAt(at).Apply([3]float64{0, up, 0})))
		}
		if one := s.act == pose.StaffLine; (off > 0.3) != one {
			t.Errorf("%s: the left fist is %.2f blocks from the staff", s.name, off)
		}
	}
}
