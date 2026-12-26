package pose

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/rig"
)

// v1Fields are the fields a pose had before rig v2, in the order
// testdata/rig_v1_poses.json holds them.
func v1Fields(p *Pose) []float64 {
	out := []float64{p.Hips, p.Lean, p.Roll, p.Twist, p.HipTwist, p.HeadYaw, p.HeadPitch}
	for _, a := range [][2]float64{p.Hip, p.HipOut, p.Knee, p.Arm, p.ArmOut, p.Elbow} {
		out = append(out, a[0], a[1])
	}
	return append(out, p.Wrist, p.Tumble, p.Breath, p.Blended[0], p.Blended[1], p.Blended[2])
}

// v2Fields are the joints rig v2 added: 0 in every pose of a clip that
// does not key them.
func v2Fields(p *Pose) []float64 {
	out := []float64{p.ChestTwist, p.ChestLean, p.ChestRoll, p.AutoBendOff, p.NeckTwist, p.NeckNod, p.GripL, p.BladeEdge}
	for _, a := range [][2]float64{p.ShoulderUp, p.ShoulderFwd, p.ForearmRoll, p.WristRoll, p.WristBend, p.WristSide, p.Ankle, p.Toe, p.GripTwist} {
		out = append(out, a[0], a[1])
	}
	return out
}

// v1Samples gives the poses of every movement and clip at the moments
// testdata/rig_v1_poses.json was recorded at, from main before rig v2
// (d3f003a), by the same steps: each named as the file names it. A
// first-person sample has the placement offsets after its fields.
func v1Samples() map[string]Pose {
	out := map[string]Pose{}
	for _, name := range MotionNames() {
		if name == "turn in place" || Motions[name].Script != nil || Motions[name].Then.Rest != RestGuard || skillClip(Motions[name].Act) { // since #202, #235, #270 and #371
			continue
		}
		m := Motions[name]
		clipped := m.Act != nil || m.Stance != nil || m.Then.Ready
		var a Animator
		a.Watch(m, 6, 0.1, func(i int, p Pose) {
			out[fmt.Sprintf("%s watch %d", name, i)] = p
			under := a.UnderStance()
			for _, n := range []string{"", " fp", " fp travel"} {
				unders[fmt.Sprintf("%s watch %d%s", name, i, n)] = under
			}
			if clipped {
				fp, off := a.FirstPerson()
				fpOffsets[fmt.Sprintf("%s watch %d fp", name, i)] = off
				out[fmt.Sprintf("%s watch %d fp", name, i)] = fp
				fr, offr := a.FirstPersonTravel(0.5)
				fpOffsets[fmt.Sprintf("%s watch %d fp travel", name, i)] = offr
				out[fmt.Sprintf("%s watch %d fp travel", name, i)] = fr
			}
		})
		var c Animator
		c.Settle(m)
		clock := 0.0
		for i := 1; i <= 150; i++ {
			c.Play(m, clock, 1.0/60)
			clock += 1.0 / 60
			if i%25 == 0 {
				out[fmt.Sprintf("%s play %d", name, i)] = c.Pose()
				unders[fmt.Sprintf("%s play %d", name, i)] = c.UnderStance()
			}
		}
	}
	var a Animator
	for range 30 {
		a.Advance(Input{Forward: 3, Ground: true}, 1.0/60)
	}
	for range 6 {
		a.Advance(Input{Forward: 3, Ground: true, Ready: true}, 1.0/60)
	}
	a.Start(Slash)
	for i := 1; i <= 48; i++ {
		a.Advance(Input{Forward: 3, Ground: true, Ready: true}, 1.0/60)
		if i%8 == 0 {
			out[fmt.Sprintf("blend slash %d", i)] = a.Pose()
			unders[fmt.Sprintf("blend slash %d", i)] = a.UnderStance()
		}
	}
	return out
}

// fpOffsets are the first-person samples' placement offsets, filled by
// v1Samples.
var fpOffsets = map[string]Offsets{}

// unders are the samples' poses with neither the stance nor an action,
// filled by v1Samples.
var unders = map[string]Pose{}

// movingWithClip says a sample is of a body that moves on foot with a
// stance or an action laid over it. Since the layer mask (#202) its legs
// are the stride's own, without the clip's shifts of the legs; the rest of
// the body is as it was.
func movingWithClip(name string) bool {
	for _, pre := range []string{"ready run ", "ready sprint ", "blend slash "} {
		if strings.HasPrefix(name, pre) {
			return true
		}
	}
	return false
}

// skillClip says an action is one of the weapon skills' own clips (#371
// S5) or an Echo's (#486), made after the samples were recorded.
func skillClip(a *Action) bool {
	return a == Spin || a == ShieldBang || a == ShieldCharge || a == BowLeap ||
		a == BowTriple || a == BowPierce || a == BowSnare || a == BowVolley || echoClip(a)
}

// echoClip says an action is an Echo's (#486): the game lays it over the
// body with Over, not as an animator's action.
func echoClip(a *Action) bool { return a != nil && strings.HasPrefix(a.Name, "echo-") }

// rigV2Clip says a sample is of the slash or the slam, which key rig v2
// joints since #232, or of the block, a clip of the whole body since #478.
func rigV2Clip(name string) bool {
	for _, pre := range []string{"slash ", "slam ", "blend slash ", "combo ", "combo-broken ", "block "} {
		if strings.HasPrefix(name, pre) {
			return true
		}
	}
	return false
}

// withV1Ready lays the Ready that was shipped before #232, a still pose
// with no rig v2 joint, in place of ready.json until the test ends.
func withV1Ready(t *testing.T) {
	t.Helper()
	b, err := os.ReadFile("testdata/ready_v1.json")
	if err != nil {
		t.Fatal(err)
	}
	v1, err := ReadClip("ready.json", b)
	if err != nil {
		t.Fatal(err)
	}
	was := *Ready
	*Ready = *v1
	t.Cleanup(func() { *Ready = was })
}

// legNumbers are the places of Hip, HipOut and Knee in v1Fields.
const legFrom, legTo = 7, 12

// v1Poses are the poses of testdata/rig_v1_poses.json, by name.
func v1Poses(t testing.TB) map[string][]float64 {
	t.Helper()
	b, err := os.ReadFile("testdata/rig_v1_poses.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string][]float64
	if err := json.Unmarshal(b, &want); err != nil {
		t.Fatal(err)
	}
	return want
}

// Old clips, which key none of rig v2's joints, play exactly as they did:
// every movement, clip and first-person block, at every moment recorded
// before rig v2, gives the same pose, and the new joints stay at 0. A body
// that moves on foot with a clip laid over it has the stride's own legs
// since the layer mask (#202), and the rest as before.
//
// The slash, the slam and Ready are rig v2 clips since #232. The slash's
// and the slam's samples are left out (testdata/no_roll_poses.json holds
// them), and the other clips are laid over the Ready that was shipped
// before #232 (testdata/ready_v1.json), so they still show that nothing
// else changed.
func TestOldClipsPlayAsBeforeRigV2(t *testing.T) {
	withV1Ready(t)
	want := v1Poses(t)
	for name := range want {
		if rigV2Clip(name) {
			delete(want, name)
		}
	}
	got := v1Samples()
	for name := range got {
		if rigV2Clip(name) {
			delete(got, name)
		}
	}
	if len(got) != len(want) || len(got) < 250 {
		t.Fatalf("%d samples, the file has %d", len(got), len(want))
	}
	for name, w := range want {
		p, ok := got[name]
		if !ok {
			t.Errorf("no sample %q", name)
			continue
		}
		g := v1Fields(&p)
		if off, fp := fpOffsets[name]; fp {
			g = append(g, append(off[0][:], off[1][:]...)...)
		}
		if len(g) != len(w) {
			t.Fatalf("%s: %d numbers, the file has %d", name, len(g), len(w))
		}
		var stride []float64
		if movingWithClip(name) {
			u := unders[name]
			stride = v1Fields(&u)
		}
		for i := range w {
			want := w[i]
			if stride != nil && i >= legFrom && i <= legTo {
				want = stride[i] // the stride's own legs
			}
			if math.Abs(g[i]-want) > 1e-12 {
				t.Errorf("%s: number %d is %v, want %v", name, i, g[i], want)
			}
		}
		for i, v := range v2Fields(&p) {
			if v != 0 {
				t.Errorf("%s: rig v2 joint %d is %v", name, i, v)
			}
		}
	}
}

// A turn group's values give back the same turn, and the turn gives back
// the values, over the joints' whole ranges.
func TestTurnGroupsGiveBackTheirValues(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for _, g := range turnGroups {
		for range 500 {
			var v [3]float64
			for i, j := range g.joint {
				jt := &Joints[j]
				v[i] = jt.ToInner(jt.Lo + r.Float64()*(jt.Hi-jt.Lo))
			}
			back := g.valuesOf(g.quatOf(v))
			for i := range v {
				if math.Abs(back[i]-v[i]) > 1e-9 {
					t.Fatalf("%v: %v gives back %v", g.names, v, back)
				}
			}
			// The turn is the one the bone makes in the rig.
			m := rig.Identity
			for _, turn := range g.turns(v) {
				m = m.Then(rig.Turned(turn))
			}
			q := g.quatOf(v)
			for _, p := range [][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}} {
				if a, b := m.Apply(p), rotate(q, p); dist3(a, b) > 1e-12 {
					t.Fatalf("%v at %v: the rig takes %v to %v, the quaternion to %v", g.names, v, p, a, b)
				}
			}
		}
	}
}

func rotate(q quat, p [3]float64) [3]float64 {
	r := q.times(quat{0, p[0], p[1], p[2]}).times(quat{q[0], -q[1], -q[2], -q[3]})
	return [3]float64{r[1], r[2], r[3]}
}

func dist3(a, b [3]float64) float64 {
	return math.Sqrt((a[0]-b[0])*(a[0]-b[0]) + (a[1]-b[1])*(a[1]-b[1]) + (a[2]-b[2])*(a[2]-b[2]))
}

// angleBetween gives the angle of the turn from a to b, in radians.
func angleBetween(a, b quat) float64 {
	d := math.Abs(a[0]*b[0] + a[1]*b[1] + a[2]*b[2] + a[3]*b[3])
	return 2 * math.Acos(math.Min(1, d))
}

// Between two keys a fist turns at an even speed along the shortest turn
// from one to the other: a share k of the way in time, it has turned k of
// the angle between them, and no more. Blending each axis on its own
// would not (the last check proves it would fail).
func TestAFistTurnsTheShortWayAtAnEvenSpeed(t *testing.T) {
	g := groupOf[JointNamed("WristRoll")]
	rad := math.Pi / 180
	from := [3]float64{90 * rad, 60 * rad, 20 * rad}
	to := [3]float64{-90 * rad, 60 * rad, -20 * rad}
	qa, qb := g.quatOf(from), g.quatOf(to)
	whole := angleBetween(qa, qb)
	var axisByAxis float64
	for i := 1; i < 10; i++ {
		k := float64(i) / 10
		q := g.quatOf(g.blend(from, to, k))
		if got := angleBetween(qa, q); math.Abs(got-k*whole) > 1e-9 {
			t.Errorf("at %.1f the fist has turned %.4f of %.4f", k, got, whole)
		}
		if got := angleBetween(q, qb); math.Abs(got-(1-k)*whole) > 1e-9 {
			t.Errorf("at %.1f the fist is %.4f from the next key, want %.4f", k, got, (1-k)*whole)
		}
		var lerp [3]float64
		for c := range lerp {
			lerp[c] = from[c] + (to[c]-from[c])*k
		}
		axisByAxis = math.Max(axisByAxis, math.Abs(angleBetween(qa, g.quatOf(lerp))-k*whole))
	}
	if axisByAxis < 0.05 {
		t.Errorf("blending axis by axis is as even (%v off): the keys do not test the blend", axisByAxis)
	}
	if got := g.blend(from, to, 0); got != from {
		t.Errorf("at 0 the blend is %v", got)
	}
	if got := g.blend(from, to, 1); got != to {
		t.Errorf("at 1 the blend is %v", got)
	}
}

// A clip's keys turn the fist as one turn: lay uses the group's blend.
func TestKeysTurnTheFistAsOneTurn(t *testing.T) {
	a, err := ReadClip("swing.json", []byte(`{"$schema_version": 1, "action": "swing", "layer": "upper",
		"keys": [
			{"ms": 0, "ease": "linear", "joints": {"WristRoll": 90, "WristBend": 60, "WristSide": 20}},
			{"ms": 100, "joints": {"WristRoll": -90, "WristBend": 60, "WristSide": -20}}
		]}`))
	if err != nil {
		t.Fatal(err)
	}
	g := groupOf[JointNamed("WristRoll")]
	p := Pose{Body: Standard}
	lay(a.Keys, 0.03, &p, false, false)
	want := g.blend(g.values(&Pose{WristRoll: [2]float64{math.Pi / 2}, WristBend: [2]float64{math.Pi / 3}, WristSide: [2]float64{math.Pi / 9}}),
		g.values(&Pose{WristRoll: [2]float64{-math.Pi / 2}, WristBend: [2]float64{math.Pi / 3}, WristSide: [2]float64{-math.Pi / 9}}), 0.3)
	if got := g.values(&p); dist3(got, want) > 1e-12 {
		t.Errorf("at 30 ms the fist is %v, want %v", got, want)
	}
	// A key that leaves a joint of the group out takes the movement's.
	b, err := ReadClip("swing.json", []byte(`{"$schema_version": 1, "action": "swing", "layer": "upper",
		"keys": [{"ms": 0, "ease": "linear", "joints": {}}, {"ms": 100, "joints": {"ChestTwist": 30}}]}`))
	if err != nil {
		t.Fatal(err)
	}
	p = Pose{Body: Standard, ChestLean: 0.2}
	lay(b.Keys, 0.05, &p, false, false)
	if math.Abs(p.ChestLean-0.2) > 1e-9 || math.Abs(p.ChestTwist-15*math.Pi/180) > 1e-9 || math.Abs(p.ChestRoll) > 1e-9 {
		t.Errorf("half way to a twist the chest is lean %v, roll %v, twist %v", p.ChestLean, p.ChestRoll, p.ChestTwist)
	}
}

// Each joint of rig v2 turns its bone the way its sign says, and the
// joints of the left side mirror the right.
func TestEachRigV2JointTurnsItsBone(t *testing.T) {
	b := Standard
	stand := Pose{Body: b, Hips: b.HipHeight()}
	_, was := placed(t, stand)
	// A point a little in front of the fist, along the forearm's line: a
	// held blade's way.
	ahead := func(at []rig.Mat, hand int) [3]float64 { return at[hand].Apply([3]float64{0.3, -0.1, 0}) }
	moved := func(change func(*Pose), at func([]rig.Mat) [3]float64) [3]float64 {
		p := stand
		change(&p)
		_, now := placed(t, p)
		a, w := at(now), at(was)
		return [3]float64{a[0] - w[0], a[1] - w[1], a[2] - w[2]}
	}
	origin := func(bone int) func([]rig.Mat) [3]float64 {
		return func(at []rig.Mat) [3]float64 { return at[bone].Origin() }
	}
	deg := math.Pi / 180
	for name, c := range map[string]struct {
		change func(*Pose)
		at     func([]rig.Mat) [3]float64
		axis   int
		sign   float64
	}{
		"a chest twist right takes the right shoulder back":  {func(p *Pose) { p.ChestTwist = 30 * deg }, origin(BoneUpperArmR), 0, -1},
		"a chest lean takes the head forwards":               {func(p *Pose) { p.ChestLean = 30 * deg }, origin(BoneHead), 0, 1},
		"a chest roll takes the head right":                  {func(p *Pose) { p.ChestRoll = 30 * deg }, origin(BoneHead), 2, 1},
		"a raised right shoulder lifts the arm":              {func(p *Pose) { p.ShoulderUp[Right] = 20 * deg }, origin(BoneUpperArmR), 1, 1},
		"a raised left shoulder lifts the arm":               {func(p *Pose) { p.ShoulderUp[Left] = 20 * deg }, origin(BoneUpperArmL), 1, 1},
		"the right shoulder forwards takes the arm forwards": {func(p *Pose) { p.ShoulderFwd[Right] = 20 * deg }, origin(BoneUpperArmR), 0, 1},
		"the left shoulder forwards takes the arm forwards":  {func(p *Pose) { p.ShoulderFwd[Left] = 20 * deg }, origin(BoneUpperArmL), 0, 1},
		"a right wrist bend lifts what is ahead of the fist": {func(p *Pose) { p.WristBend[Right] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandR) }, 1, 1},
		"a left wrist bend lifts what is ahead of the fist":  {func(p *Pose) { p.WristBend[Left] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandL) }, 1, 1},
		"a right wrist roll takes the tip right":             {func(p *Pose) { p.WristRoll[Right] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandR) }, 2, 1},
		"a left wrist roll takes the tip left":               {func(p *Pose) { p.WristRoll[Left] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandL) }, 2, -1},
		"a right forearm roll takes the tip right":           {func(p *Pose) { p.ForearmRoll[Right] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandR) }, 2, 1},
		"a left forearm roll takes the tip left":             {func(p *Pose) { p.ForearmRoll[Left] = 40 * deg }, func(at []rig.Mat) [3]float64 { return ahead(at, BoneHandL) }, 2, -1},
		"a right wrist bent out takes the fist's end right":  {func(p *Pose) { p.WristSide[Right] = 20 * deg }, func(at []rig.Mat) [3]float64 { return at[BoneHandR].Apply([3]float64{0, -0.2, 0}) }, 2, 1},
		"a left wrist bent out takes the fist's end left":    {func(p *Pose) { p.WristSide[Left] = 20 * deg }, func(at []rig.Mat) [3]float64 { return at[BoneHandL].Apply([3]float64{0, -0.2, 0}) }, 2, -1},
		"the wrist bend turns the grip with the fist":        {func(p *Pose) { p.WristBend[Right] = 40 * deg }, origin(BoneGripR), 0, 1},
	} {
		if d := moved(c.change, c.at); d[c.axis]*c.sign < 0.01 {
			t.Errorf("%s: it moved by %v", name, d)
		}
	}
	// The hidden pivots leave what they do not carry where it was.
	p := stand
	p.ChestTwist, p.ShoulderUp[Right], p.WristBend[Left] = 0.4, 0.3, 0.5
	_, now := placed(t, p)
	for _, bone := range []int{BoneTorso, BoneChest, BonePelvis, BoneShinR, BoneShinL} {
		if dist3(now[bone].Origin(), was[bone].Origin()) > 1e-12 {
			t.Errorf("bone %d moved", bone)
		}
	}
}

// A clip file keys every joint of rig v2, in its third-person keys and in
// its first-person block, writes them back the same, and refuses a value
// outside a joint's range.
func TestClipFilesKeyTheRigV2Joints(t *testing.T) {
	src := `{
  "$schema_version": 1,
  "action": "turnover",
  "layer": "upper",
  "keys": [
    {
      "ms": 0,
      "ease": "in-out",
      "joints": {
        "ChestTwist": 35,
        "ChestLean": -5,
        "ChestRoll": 4,
        "ShoulderUpR": 20,
        "ShoulderFwdR": -15,
        "ForearmRoll": -60,
        "WristBend": 70,
        "WristSide": -25,
        "WristRoll": 90,
        "AutoBendOff": 1,
        "ShoulderUpL": -10,
        "ShoulderFwdL": 25,
        "ForearmRollL": 60,
        "WristBendL": -70,
        "WristSideL": 25,
        "WristRollL": -90
      }
    },
    {
      "ms": 200,
      "joints": {}
    }
  ],
  "first_person": {
    "keys": [
      {"ms": 0, "ease": "linear", "joints": {"ForearmRoll": 30, "WristRoll": -45, "WristBend": 10}},
      {"ms": 200, "joints": {}}
    ]
  }
}
`
	a, err := ReadClip("turnover.json", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if !a.Arms[0] || !a.Arms[1] {
		t.Errorf("the shoulders and the wrists do not take over the arms: %v", a.Arms)
	}
	b, err := ReadClip("turnover.json", WriteClip(a))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(WriteClip(b)), string(WriteClip(a)); got != want {
		t.Errorf("it does not write back the same:\n%s\n%s", got, want)
	}
	for _, j := range []string{"ChestTwist", "WristRollL", "AutoBendOff"} {
		if v, ok := b.Keys[0].Value(JointNamed(j)); !ok || v == 0 {
			t.Errorf("%s reads back as %v, %v", j, v, ok)
		}
	}
	if v, ok := b.FP[0].Value(JointNamed("WristRoll")); !ok || v != -45 {
		t.Errorf("the first-person WristRoll reads back as %v, %v", v, ok)
	}
	for _, bad := range []string{`"ChestTwist": 36`, `"WristBend": -71`, `"WristSideL": 26`, `"WristRoll": 91`, `"ForearmRollL": -61`, `"ShoulderUpR": 21`, `"ShoulderFwdL": -16`, `"AutoBendOff": 1.5`} {
		file := fmt.Sprintf(`{"$schema_version": 1, "action": "turnover", "layer": "upper", "keys": [{"ms": 0, "ease": "linear", "joints": {%s}}, {"ms": 200, "joints": {}}]}`, bad)
		if _, err := ReadClip("turnover.json", []byte(file)); err == nil {
			t.Errorf("%s was read", bad)
		}
	}
}

// The old auto-bend fights the new wrist's snap: through the v2 swing's
// cut the elbow opens from 75° to 10°, and the auto-bend gives back 44° of
// blade rise while the wrist snaps down 50°, so the blade turns only 6°.
// So the new wrist never gets the auto-bend; it stays on the grip, where
// old clips and the run need it, and AutoBendOff takes it away there too.
func TestTheAutoBendFightsTheWristSnap(t *testing.T) {
	deg := math.Pi / 180
	// The blade's pitch against the forearm: the wrist's bend and the grip's turn.
	blade := func(p Pose) float64 {
		s := p.Stance(nil)
		return s[BoneHandR][1].Angle + s[BoneGripR][0].Angle
	}
	chamber := Pose{Body: Standard, Elbow: [2]float64{75 * deg}, WristBend: [2]float64{-20 * deg}}
	hit := Pose{Body: Standard, Elbow: [2]float64{10 * deg}, WristBend: [2]float64{-70 * deg}}
	snap := (blade(hit) - blade(chamber)) / deg
	if math.Abs(snap-(-50+44)) > 0.5 {
		t.Errorf("with the auto-bend on the blade turns %.1f°, want about -6°", snap)
	}
	chamber.AutoBendOff, hit.AutoBendOff = 1, 1
	if snap := (blade(hit) - blade(chamber)) / deg; math.Abs(snap+50) > 1e-9 {
		t.Errorf("with the auto-bend off the blade turns %.1f°, want the wrist's -50°", snap)
	}
}
