package figure

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// actionAt gives an action's third-person pose, and its first-person pose
// and placement offsets, ms after it starts, as the game plays it.
func actionAt(t *testing.T, motion string, ms float64) (third, first pose.Pose, off pose.Offsets) {
	t.Helper()
	m, ok := pose.Motions[motion]
	if !ok || m.Act == nil {
		t.Fatalf("no action %q", motion)
	}
	var a pose.Animator
	a.Settle(m)
	a.Start(m.Act)
	left := ms / 1000
	for left > 1e-9 {
		dt := math.Min(left, pose.StrikeFrame)
		a.Advance(m.Then, dt)
		left -= dt
	}
	first, off = a.FirstPerson()
	return a.Pose(), first, off
}

// held is one view of a character holding a sword: third person or the
// viewmodel, with the camera looking along +X so the world's axes are the
// view's: +X ahead (into the screen), +Y up, +Z right.
type heldView struct {
	name  string
	place func(p pose.Pose) []rig.Mat
	item  func(p pose.Pose) *Item
	blade func(p pose.Pose) (tip, edge [3]float64)
	line  func(p pose.Pose) (low, tip [3]float64)
}

// heldViews gives the two views of Ironbound, who holds a sword.
func heldViews(t *testing.T, view viewmodel.Settings) []heldView {
	t.Helper()
	m := newModel("test", "", gearSets[1].sculpt(), false)
	if m.Weapon == nil {
		t.Fatal("no sword")
	}
	third := &Figure{Model: &m, Main: m.Weapon, Off: m.Shield}
	first := &FirstPerson{Model: &m, Main: m.Weapon, Off: m.Shield, Eye: [3]float64{0, 1.7, 0}, View: view}
	return []heldView{
		{
			name:  "third person",
			place: func(p pose.Pose) []rig.Mat { third.Pose = p; return third.place() },
			item:  func(p pose.Pose) *Item { third.Pose = p; return third.main() },
			blade: func(p pose.Pose) (tip, edge [3]float64) {
				third.Pose = p
				tip, edge, _ = third.Blade()
				return tip, edge
			},
			line: func(p pose.Pose) (low, tip [3]float64) {
				third.Pose = p
				low, tip, _ = third.BladeLine()
				return low, tip
			},
		},
		{
			name:  "first person",
			place: func(p pose.Pose) []rig.Mat { first.Pose = p; return first.place() },
			item:  func(p pose.Pose) *Item { first.Pose = p; return first.main() },
			blade: func(p pose.Pose) (tip, edge [3]float64) {
				first.Pose = p
				tip, edge, _ = first.Blade()
				return tip, edge
			},
			line: func(p pose.Pose) (low, tip [3]float64) {
				first.Pose = p
				low, tip, _ = first.BladeLine()
				return low, tip
			},
		},
	}
}

func unit3(v [3]float64) [3]float64 {
	n := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if n == 0 {
		return v
	}
	return [3]float64{v[0] / n, v[1] / n, v[2] / n}
}

func sub3(a, b [3]float64) [3]float64 { return [3]float64{a[0] - b[0], a[1] - b[1], a[2] - b[2]} }

func dot3(a, b [3]float64) float64 { return a[0]*b[0] + a[1]*b[1] + a[2]*b[2] }

func angleDeg(a, b [3]float64) float64 {
	return math.Acos(max(-1, min(1, dot3(unit3(a), unit3(b))))) * 180 / math.Pi
}

// itemBasis gives the world ways of a held item's own x, y and z, at
// unit length.
func itemBasis(grip rig.Mat, it *Item) (basis [3][3]float64) {
	at := grip.Then(it.at)
	o := at.Origin()
	for k := range 3 {
		var e [3]float64
		e[k] = 1
		basis[k] = unit3(sub3(at.Apply(e), o))
	}
	return basis
}

// turnAxis gives the axis, in the world, that turns one frame's basis
// into another's, and the angle in degrees, + by the right hand about the
// axis.
func turnAxis(from, to [3][3]float64) (axis [3]float64, deg float64) {
	// R = to · fromᵀ, with each basis way a column.
	var r [3][3]float64
	for i := range 3 {
		for j := range 3 {
			for k := range 3 {
				r[i][j] += to[k][i] * from[k][j]
			}
		}
	}
	axis = [3]float64{r[2][1] - r[1][2], r[0][2] - r[2][0], r[1][0] - r[0][1]}
	s := math.Sqrt(dot3(axis, axis)) / 2
	c := (r[0][0] + r[1][1] + r[2][2] - 1) / 2
	return unit3(axis), math.Atan2(s, c) * 180 / math.Pi
}

// wristJoints are the joints docs/animation.md's axis table covers.
var wristJoints = []string{"ForearmRoll", "WristRoll", "WristBend", "WristSide", "Wrist", "GripTwistR", "BladeEdgeR"}

// axisRow is what turning a joint does to the held sword, measured.
type axisRow struct {
	axis               [3]float64         // the axis in the view: +X ahead or into the screen, +Y up, +Z right
	along              map[string]float64 // |cos| between the axis and each of the arm's own lines
	reaim              float64            // degrees the blade's length turns
	tipMoved, fistMove float64            // blocks
	edgeTurn           float64            // degrees the edge turns
}

// measure turns one joint by deg from a pose in a view and measures what
// the held sword does.
func measure(t *testing.T, v heldView, p pose.Pose, joint string, deg float64) axisRow {
	t.Helper()
	j := &pose.Joints[pose.JointNamed(joint)]
	q := p
	j.Set(&q, j.Value(&p)+deg)
	if math.Abs(j.Value(&q)-j.Value(&p)-deg) > 1e-9 {
		t.Fatalf("%s: %v is past the joint's range", joint, j.Value(&p)+deg)
	}
	// place gives the same slice each time: take what is needed from the
	// first pose before placing the second.
	was := v.place(p)
	b0 := itemBasis(was[pose.BoneGripR], v.item(p))
	way := func(m rig.Mat, e [3]float64) [3]float64 { return unit3(sub3(m.Apply(e), m.Origin())) }
	hand, grip := was[pose.BoneHandR], was[pose.BoneGripR]
	lines := map[string][3]float64{
		"blade":       b0[1],
		"forearm":     unit3(sub3(hand.Origin(), was[pose.BoneForearmR].Origin())),
		"knuckles":    way(hand, [3]float64{0, 0, 1}),
		"fist ahead":  way(hand, [3]float64{1, 0, 0}),
		"grip length": way(grip, [3]float64{0, 1, 0}),
	}
	fist0 := grip.Origin()
	now := v.place(q)
	b1 := itemBasis(now[pose.BoneGripR], v.item(q))
	fist1 := now[pose.BoneGripR].Origin()
	axis, _ := turnAxis(b0, b1)
	tip0, edge0 := v.blade(p)
	tip1, edge1 := v.blade(q)
	r := axisRow{axis: axis, along: map[string]float64{}, reaim: angleDeg(b0[1], b1[1]), tipMoved: dist(tip0, tip1), fistMove: dist(fist0, fist1), edgeTurn: angleDeg(edge0, edge1)}
	for name, l := range lines {
		r.along[name] = math.Abs(dot3(axis, l))
	}
	return r
}

// The axis table in docs/animation.md, measured: the line of the arm each
// wrist and grip joint turns the sword about, whether that re-aims the
// blade or only spins it about its length, and whether the fist moves.
// The same holds in third person and in the first-person viewmodel, at
// rest and in the middle of the slash's cut: the viewmodel places the arm,
// it does not change its joints. The cut is measured with its wrist
// straight: the slash bends the wrist since #232, and a bent wrist takes
// the fist off the forearm's line. Run it with -v for the numbers.
func TestTheWristAxesTable(t *testing.T) {
	want := map[string]struct {
		about     string
		reaims    bool
		movesFist bool
	}{
		"ForearmRoll": {"forearm", true, false},
		"WristRoll":   {"forearm", true, false},
		"WristBend":   {"knuckles", true, true},
		"WristSide":   {"fist ahead", true, true},
		"Wrist":       {"knuckles", true, false},
		"GripTwistR":  {"grip length", true, false},
		"BladeEdgeR":  {"blade", false, false},
	}
	var a pose.Animator
	a.Settle(pose.Motions["stand"])
	stand3 := a.Pose()
	stand1, standOff := a.FirstPerson()
	cut3, cut1, cutOff := actionAt(t, "slash", 360)
	for _, p := range []*pose.Pose{&cut3, &cut1} {
		for _, j := range []string{"ForearmRoll", "WristRoll", "WristBend", "WristSide", "BladeEdgeR"} {
			pose.Joints[pose.JointNamed(j)].Set(p, 0)
		}
	}
	for _, at := range []struct {
		name         string
		third, first pose.Pose
		off          pose.Offsets
	}{{"stand", stand3, stand1, standOff}, {"slash 360 ms", cut3, cut1, cutOff}} {
		for vi, v := range heldViews(t, viewmodel.Tuned().Moved(at.off)) {
			p := at.third
			if vi == 1 {
				p = at.first
			}
			for _, name := range wristJoints {
				w := want[name]
				r := measure(t, v, p, name, 20)
				t.Logf("%-12s %-12s %-11s axis %+.2f %+.2f %+.2f  along the %s %.3f (blade %.2f)  re-aim %5.1f°  tip %.3f  fist %.3f  edge %5.1f°",
					at.name, v.name, name, r.axis[0], r.axis[1], r.axis[2], w.about, r.along[w.about], r.along["blade"], r.reaim, r.tipMoved, r.fistMove, r.edgeTurn)
				if r.along[w.about] < 0.999 {
					t.Errorf("%s, %s, %s: the axis is %.3f along the %s", at.name, v.name, name, r.along[w.about], w.about)
				}
				if w.reaims != (r.reaim > 5) || (!w.reaims && (r.reaim > 1e-6 || r.tipMoved > 1e-9)) {
					t.Errorf("%s, %s, %s: the blade turned %.3f° and the tip moved %.3g blocks", at.name, v.name, name, r.reaim, r.tipMoved)
				}
				if w.movesFist != (r.fistMove > 0.01) || (!w.movesFist && r.fistMove > 1e-9) {
					t.Errorf("%s, %s, %s: the fist moved %.3g blocks", at.name, v.name, name, r.fistMove)
				}
			}
		}
	}
}

// Turning only BladeEdgeR, from −90 to 90, spins the blade about its
// length (#220): the tip and the pommel stay where they are, so the blade
// stays on its line, the fist does not move, and the edge turns by the
// joint's value, in both views, at moments through the slash. The
// slash's own BladeEdgeR (#232) is set to 0 first.
func TestTheBladeEdgeOnlySpinsTheBlade(t *testing.T) {
	for _, ms := range []float64{0, 150, 220, 320, 360, 410, 500} {
		third, first, off := actionAt(t, "slash", ms)
		for vi, v := range heldViews(t, viewmodel.Tuned().Moved(off)) {
			p := third
			if vi == 1 {
				p = first
			}
			pose.Joints[pose.JointNamed("BladeEdgeR")].Set(&p, 0)
			low0, tip0 := v.line(p)
			_, edge0 := v.blade(p)
			fist0 := v.place(p)[pose.BoneGripR].Origin()
			for deg := -90.0; deg <= 90; deg += 15 {
				q := p
				pose.Joints[pose.JointNamed("BladeEdgeR")].Set(&q, deg)
				low, tip := v.line(q)
				_, edge := v.blade(q)
				fist := v.place(q)[pose.BoneGripR].Origin()
				if dist(tip, tip0) > 1e-9 || dist(low, low0) > 1e-9 || dist(fist, fist0) > 1e-9 {
					t.Errorf("%v ms, %s, %v°: the tip moved %.3g, the pommel %.3g, the fist %.3g blocks", ms, v.name, deg, dist(tip, tip0), dist(low, low0), dist(fist, fist0))
				}
				if got := angleDeg(edge0, edge); math.Abs(got-math.Abs(deg)) > 1e-6 {
					t.Errorf("%v ms, %s, %v°: the edge turned %.4f°", ms, v.name, deg, got)
				}
				if c := dot3(edge, unit3(sub3(tip, low))); math.Abs(c) > 1e-9 {
					t.Errorf("%v ms, %s, %v°: the edge is not square to the blade (cos %v)", ms, v.name, deg, c)
				}
			}
		}
	}
}

// + turns the edge out to the arm's side: with the arm hanging and the
// blade pointing ahead, the edge faces down, and BladeEdgeR 90 turns it to
// face right, the right arm's own side; −90 turns it left.
func TestTheBladeEdgeSign(t *testing.T) {
	m := newModel("test", "", gearSets[1].sculpt(), false)
	w := *m.Weapon
	w.at = held(MainHand, 0)
	f := &Figure{Model: &m, Pose: pose.Pose{Body: voxBody, Hips: voxBody.HipHeight()}, Main: &w}
	for _, c := range []struct {
		deg  float64
		want [3]float64
	}{{0, [3]float64{0, -1, 0}}, {90, [3]float64{0, 0, 1}}, {-90, [3]float64{0, 0, -1}}, {180, [3]float64{0, 1, 0}}} {
		pose.Joints[pose.JointNamed("BladeEdgeR")].Set(&f.Pose, c.deg)
		if _, edge, _ := f.Blade(); !nearAt(edge, c.want) {
			t.Errorf("BladeEdgeR %v: the edge faces %v, want %v", c.deg, edge, c.want)
		}
	}
}

// Every shipped clip and movement but the slash and the combo's clips
// leaves BladeEdgeR at 0 at every frame, in third and in first person, so
// every character draws what it holds with the same item, placed as
// before (#220). The slash keys the edge since #232, and the combo's clips
// since #243. The later weapons' clips turn their own edges (#469).
func TestShippedClipsDrawTheSameWithTheBladeEdge(t *testing.T) {
	models := make([]Model, len(gearSets))
	for i := range gearSets {
		models[i] = newModel(gearSets[i].name, "", gearSets[i].sculpt(), false)
	}
	frames := 0
	for _, name := range pose.MotionNames() {
		m := pose.Motions[name]
		if m.Act == pose.Slash || m.Act == pose.Combo || m.Act == pose.ComboBroken || ofALaterWeapon(name) {
			continue
		}
		n := 120
		if m.Act != nil {
			n = int(m.Act.Length()*60) + 1
		}
		var a pose.Animator
		a.Watch(m, n, 1.0/60, func(i int, p pose.Pose) {
			fp, _ := a.FirstPerson()
			for _, q := range []pose.Pose{p, fp} {
				frames++
				if q.BladeEdge != 0 {
					t.Fatalf("%s frame %d: BladeEdge %v", name, i, q.BladeEdge)
				}
				for mi := range models {
					md := &models[mi]
					f := &Figure{Model: md, Pose: q, Main: md.Weapon}
					fv := &FirstPerson{Model: md, Pose: q, Main: md.Weapon}
					if f.main() != md.Weapon || fv.main() != md.Weapon {
						t.Fatalf("%s frame %d, %s: the held item is placed anew", name, i, md.Name)
					}
				}
			}
		})
	}
	t.Logf("%d frames of %d movements, %d characters", frames, len(pose.MotionNames()), len(models))
}

// ofALaterWeapon says whether a clip or a movement is of a weapon after the
// first four, by its name.
func ofALaterWeapon(name string) bool {
	for t := progress.Type(progress.Basics); t < progress.Types; t++ {
		if strings.HasPrefix(name, strings.ReplaceAll(t.ID(), "_", "-")+"-") {
			return true
		}
	}
	return false
}
