package figure

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Rig v2 (#201) adds hidden joints and cuts the torso and the forearms
// into pieces; the tests here prove a pose that does not turn the new
// joints draws exactly as before. The person's rig before rig v2, from
// main d3f003a, is kept frozen below for that, with the parts each of its
// bones carried.

const (
	v1Root = iota
	v1Pelvis
	v1ThighR
	v1ShinR
	v1ThighL
	v1ShinL
	v1Torso
	v1UpperArmR
	v1ForearmR
	v1HandR
	v1UpperArmL
	v1ForearmL
	v1HandL
	v1Head
	v1Count
)

func v1Rig(b pose.Body) *rig.Rig {
	const hipApart, shoulderApart, shoulderDrop, handUp = 3.5 / 16, 8.0 / 16, 2.0 / 16, 1.5 / 16
	bones := make([]rig.Bone, v1Count)
	set := func(i int, name string, parent int, x, y, z float64) {
		bones[i] = rig.Bone{Name: name, Parent: parent, At: [3]float64{x, y, z}}
	}
	set(v1Root, "root", -1, 0, 0, 0)
	set(v1Pelvis, "pelvis", v1Root, 0, 0, 0)
	set(v1ThighR, "thigh_r", v1Pelvis, 0, 0, hipApart)
	set(v1ShinR, "shin_r", v1ThighR, 0, -b.Thigh, 0)
	set(v1ThighL, "thigh_l", v1Pelvis, 0, 0, -hipApart)
	set(v1ShinL, "shin_l", v1ThighL, 0, -b.Thigh, 0)
	set(v1Torso, "torso", v1Root, 0, 0, 0)
	set(v1UpperArmR, "upper_arm_r", v1Torso, 0, b.Torso-shoulderDrop, shoulderApart)
	set(v1ForearmR, "forearm_r", v1UpperArmR, 0, -b.UpperArm, 0)
	set(v1HandR, "hand_r", v1ForearmR, 0, -b.Forearm+handUp, 0)
	set(v1UpperArmL, "upper_arm_l", v1Torso, 0, b.Torso-shoulderDrop, -shoulderApart)
	set(v1ForearmL, "forearm_l", v1UpperArmL, 0, -b.UpperArm, 0)
	set(v1HandL, "hand_l", v1ForearmL, 0, -b.Forearm+handUp, 0)
	set(v1Head, "head", v1Torso, 0, b.Torso+b.Neck, 0)
	r, err := rig.New(bones)
	if err != nil {
		panic(err)
	}
	return r
}

func v1Stance(p *pose.Pose) rig.Stance {
	const wristFree, wristGive = 0.35, 0.8
	s := make(rig.Stance, v1Count)
	s[v1Pelvis] = rig.Turns{{Axis: rig.Yaw, Angle: p.HipTwist}}
	s[v1Torso] = rig.Turns{{Axis: rig.Pitch, Angle: -p.Lean}, {Axis: rig.Tilt, Angle: p.Roll}, {Axis: rig.Yaw, Angle: p.Twist}}
	s[v1Head] = rig.Turns{{Axis: rig.Yaw, Angle: p.HeadYaw}, {Axis: rig.Pitch, Angle: p.HeadPitch}}
	for i, side := range [2]float64{1, -1} {
		thigh, shin, upper, fore, hand := v1ThighR, v1ShinR, v1UpperArmR, v1ForearmR, v1HandR
		if i == pose.Left {
			thigh, shin, upper, fore, hand = v1ThighL, v1ShinL, v1UpperArmL, v1ForearmL, v1HandL
		}
		s[thigh] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.HipOut[i]}, {Axis: rig.Pitch, Angle: p.Hip[i]}}
		s[shin] = rig.Turns{{Axis: rig.Pitch, Angle: -p.Knee[i]}}
		s[upper] = rig.Turns{{Axis: rig.Tilt, Angle: -side * p.ArmOut[i]}, {Axis: rig.Pitch, Angle: p.Arm[i]}}
		s[fore] = rig.Turns{{Axis: rig.Pitch, Angle: p.Elbow[i]}}
		if i == pose.Right {
			s[hand] = rig.Turns{{Axis: rig.Pitch, Angle: p.Wrist - wristGive*math.Max(0, p.Elbow[i]-wristFree)}}
		}
	}
	return s
}

// v1Parts gives the part each bone of the rig before rig v2 carried: the
// torso whole, and the fist in the forearm.
func v1Parts(c *sculpt) []*grid {
	out := make([]*grid, v1Count)
	out[v1Pelvis], out[v1Torso], out[v1Head] = c.hips, c.torso, c.head
	out[v1ThighR], out[v1ThighL] = c.thigh, c.thigh.mirror()
	out[v1ShinR], out[v1ShinL] = c.shin, c.shin.mirror()
	out[v1UpperArmR], out[v1UpperArmL] = c.upperArm, c.upperArm.mirror()
	arm := wholeArm(c)
	out[v1ForearmR], out[v1ForearmL] = arm, arm.mirror()
	return out
}

// wholeArm gives a character's forearm with its hand, as one part, as it
// was before the hand was a part of its own (#193): the hand's cells put
// back in the forearm where joinAtWrist sets them.
func wholeArm(c *sculpt) *grid {
	if c.hand == nil {
		return c.forearm
	}
	h, f := joinAtWrist(c.hand, c.forearm)
	if h.beside == nil {
		panic("the hand does not line up with the forearm")
	}
	arm := newGrid(f.nx, f.ny, f.nz, f.px, f.py, f.pz)
	arm.size, arm.exact = f.size, f.exact
	copy(arm.cells, f.cells)
	o := h.besideOff
	for y := range h.ny {
		for z := range h.nz {
			for x := range h.nx {
				if c := h.cells[(y*h.nz+z)*h.nx+x]; c.A != 0 {
					if !arm.in(x+o[0], y+o[1], z+o[2]) || arm.filled(x+o[0], y+o[1], z+o[2]) {
						panic("the hand is outside the forearm's box, or on its voxels")
					}
					arm.set(x+o[0], y+o[1], z+o[2], c)
				}
			}
		}
	}
	return arm
}

// v1BoneOf gives the bone before rig v2 whose part a bone's part was cut
// from, or that carried what the bone carries now.
var v1BoneOf = map[int]int{
	pose.BonePelvis: v1Pelvis, pose.BoneThighR: v1ThighR, pose.BoneShinR: v1ShinR, pose.BoneThighL: v1ThighL, pose.BoneShinL: v1ShinL,
	pose.BoneTorso: v1Torso, pose.BoneChest: v1Torso, pose.BoneHead: v1Head,
	pose.BoneUpperArmR: v1UpperArmR, pose.BoneForearmR: v1ForearmR, pose.BoneHandR: v1ForearmR, pose.BoneGripR: v1HandR,
	pose.BoneUpperArmL: v1UpperArmL, pose.BoneForearmL: v1ForearmL, pose.BoneHandL: v1ForearmL, pose.BoneGripL: v1HandL,
	pose.BoneNeck: v1Head, pose.BoneFootR: v1ShinR, pose.BoneToeR: v1ShinR, pose.BoneFootL: v1ShinL, pose.BoneToeL: v1ShinL,
}

// cellsOf gives the middle of each filled cell of a part, in the frame of
// the bone that carries it, keyed by role (the bone before rig v2 it
// belongs to) and the cell.
func cellsOf(g *grid, role int, out map[[4]int][3]float64) {
	v := float64(g.voxel())
	lo, hi := g.rows()
	cl, ch := g.cols()
	for y := lo; y < hi; y++ {
		for z := 0; z < g.nz; z++ {
			for x := cl; x < ch; x++ {
				if g.filled(x, y, z) {
					out[[4]int{role, x, y, z}] = [3]float64{(float64(x) + 0.5 - float64(g.px)) * v, (float64(y) + 0.5 - float64(g.py)) * v, (float64(z) + 0.5 - float64(g.pz)) * v}
				}
			}
		}
	}
}

// cellPair is one voxel: where it is on the bone that carried it before
// rig v2, and on the bone that carries it now.
type cellPair struct {
	oldBone, newBone int
	oldAt, newAt     [3]float64
}

// cellPairs pairs every voxel of a character before rig v2 with the same
// voxel now. Each is drawn once, then and now.
func cellPairs(t *testing.T, c *sculpt) []cellPair {
	t.Helper()
	was := map[[4]int][3]float64{}
	for b, g := range v1Parts(c) {
		if g != nil {
			cellsOf(g, b, was)
		}
	}
	var out []cellPair
	seen := map[[4]int]bool{}
	for b, g := range c.parts() {
		if g == nil {
			continue
		}
		now := map[[4]int][3]float64{}
		cellsOf(g, v1BoneOf[b], now)
		for k, at := range now {
			old, ok := was[k]
			if !ok || seen[k] {
				t.Fatalf("voxel %v of bone %d was not drawn before, or is drawn twice", k, b)
			}
			seen[k] = true
			out = append(out, cellPair{k[0], b, old, at})
		}
	}
	if len(out) != len(was) || len(out) < 1000 {
		t.Fatalf("%d voxels drawn, %d before", len(out), len(was))
	}
	return out
}

// v1Pose gives a pose from the numbers testdata/rig_v1_poses.json holds,
// in the order of v1Fields in internal/pose, with rig v2's joints at 0.
func v1Pose(v []float64) pose.Pose {
	p := pose.Pose{Body: voxBody}
	p.Hips, p.Lean, p.Roll, p.Twist, p.HipTwist, p.HeadYaw, p.HeadPitch = v[0], v[1], v[2], v[3], v[4], v[5], v[6]
	for i, a := range []*[2]float64{&p.Hip, &p.HipOut, &p.Knee, &p.Arm, &p.ArmOut, &p.Elbow} {
		a[0], a[1] = v[7+2*i], v[8+2*i]
	}
	p.Wrist, p.Tumble = v[19], v[20]
	return p
}

func v1Poses(t *testing.T) (names []string, poses map[string]pose.Pose) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "internal", "pose", "testdata", "rig_v1_poses.json"))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string][]float64
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	poses = map[string]pose.Pose{}
	for n, v := range raw {
		names = append(names, n)
		poses[n] = v1Pose(v)
	}
	sort.Strings(names)
	return names, poses
}

// testModels are the characters the same-drawing test draws: the
// built-in ones, and the same characters read back from the files a
// voxel editor opens, whose parts come by another way.
func testModels(t *testing.T) (names []string, sculpts []*sculpt) {
	t.Helper()
	for i := range gearSets {
		names, sculpts = append(names, gearSets[i].name), append(sculpts, gearSets[i].sculpt())
	}
	dir := t.TempDir()
	if err := Export(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	for _, m := range loadModelFiles(dir, true, io.Discard) {
		names, sculpts = append(names, m.name+" from files"), append(sculpts, m.sculpt)
	}
	if len(sculpts) != 2*len(gearSets) {
		t.Fatalf("%d characters", len(sculpts))
	}
	return names, sculpts
}

// Every voxel of every character, and every held item, is where it was
// before rig v2, in every pose a shipped clip or movement takes (recorded
// on main before rig v2: internal/pose proves the poses are the same), in
// third person and in first person.
func TestOldPosesDrawTheSameVoxels(t *testing.T) {
	names, poses := v1Poses(t)
	modelNames, sculpts := testModels(t)
	old, now := v1Rig(voxBody), voxBody.Rig()
	var oldAt, nowAt []rig.Mat
	var stance rig.Stance
	worst := 0.0
	for mi, c := range sculpts {
		m := newModel(modelNames[mi], "", c, false)
		pairs := cellPairs(t, c)
		for _, name := range names {
			p := poses[name]
			root := rig.Shift(0, p.Hips, 0)
			oldAt = old.Place(v1Stance(&p), root, oldAt)
			stance = p.Stance(stance)
			nowAt = now.Place(stance, root, nowAt)
			for _, c := range pairs {
				worst = math.Max(worst, dist(nowAt[c.newBone].Apply(c.newAt), oldAt[c.oldBone].Apply(c.oldAt)))
			}
			// What the hands hold, at its corners.
			for slot, it := range [slotCount]*Item{MainHand: m.Weapon, OffHand: m.Shield} {
				if it == nil {
					continue
				}
				oldHand := oldAt[v1HandR]
				if Slot(slot) == OffHand {
					oldHand = oldAt[v1HandL]
				}
				for i := range 8 {
					q := it.Lo
					for k := range 3 {
						if i&(1<<k) != 0 {
							q[k] = it.Hi[k]
						}
					}
					worst = math.Max(worst, dist(nowAt[Slot(slot).bone()].Then(it.at).Apply(q), oldHand.Then(it.at).Apply(q)))
				}
			}
			if worst > 1e-9 {
				t.Fatalf("%s, %s: a voxel or an item moved by %v blocks", modelNames[mi], name, worst)
			}
		}
	}
	t.Logf("%d poses, %d characters: the most any voxel or item moved is %.2g blocks", len(names), len(sculpts), worst)
}

// The cut pieces of a part make the faces the whole part makes, in the
// same shades, and only add faces on the cut line, which close each
// piece and are hidden while the joint is straight.
func TestCutPartsDrawTheSameFaces(t *testing.T) {
	_, sculpts := testModels(t)
	for _, c := range sculpts {
		parts := c.parts()
		arm := wholeArm(c)
		for _, cut := range []struct {
			whole        *grid
			below, above int
			line         float32 // the cut, in blocks above the whole's joint
		}{
			{c.torso, pose.BoneTorso, pose.BoneChest, float32(parts[pose.BoneTorso].rowHi-int(c.torso.py)) * c.torso.voxel()},
			{arm, pose.BoneHandR, pose.BoneForearmR, (parts[pose.BoneHandR].py - arm.py) * arm.voxel()},
		} {
			type face struct {
				pos [18]float32
				col [24]uint8
			}
			faces := func(g *grid) map[face]int {
				pos, _, col := g.faces()
				out := map[face]int{}
				shift := (g.py - cut.whole.py) * g.voxel() // the piece's joint from the whole's
				for i := 0; i+18 <= len(pos); i += 18 {
					var f face
					copy(f.pos[:], pos[i:i+18])
					for k := 1; k < 18; k += 3 {
						f.pos[k] += shift
					}
					copy(f.col[:], col[i/18*24:i/18*24+24])
					out[f]++
				}
				return out
			}
			whole := faces(cut.whole)
			pieces := faces(parts[cut.below])
			for f, n := range faces(parts[cut.above]) {
				pieces[f] += n
			}
			line := cut.line
			for f, n := range pieces {
				if whole[f] == n {
					continue
				}
				flat := true // a face on the cut line
				for k := 1; k < 18; k += 3 {
					flat = flat && math.Abs(float64(f.pos[k]-line)) < 1e-6
				}
				if !flat || whole[f] != 0 {
					t.Fatalf("a face of the pieces is not one of the whole's: %v", f.pos)
				}
			}
			for f, n := range whole {
				if pieces[f] != n {
					t.Fatalf("a face of the whole part is not drawn: %v", f.pos)
				}
			}
		}
	}
}

// fistShades are the colours a character's fist is made of: the hand,
// bare or gloved, and the spikes on the top tier's knuckles.
func (s *gear) fistShades() map[[3]uint8]bool {
	hand := s.skin
	if s.tier > 0 {
		hand = s.leather
	}
	return map[[3]uint8]bool{{hand.R, hand.G, hand.B}: true, {bone.R, bone.G, bone.B}: true}
}

// On every built-in character the hand part is the fist, and it ends at
// the wrist line, Forearm-WristUp (10/32 block) below the elbow, where the
// forearm part starts: every voxel of the hand is the fist's, and none of
// the forearm's. The hand's joint, the wrist, is the top of the hand.
func TestTheWristLineIsTheFistOnEveryCharacter(t *testing.T) {
	for i := range gearSets {
		s := &gearSets[i]
		c := s.sculpt()
		fist, arm := c.parts()[pose.BoneHandR], c.parts()[pose.BoneForearmR]
		shades := s.fistShades()
		count := func(g *grid) (in, out int) {
			lo, hi := g.rows()
			for y := lo; y < hi; y++ {
				for z := range g.nz {
					for x := range g.nx {
						if cell := g.cells[(y*g.nz+z)*g.nx+x]; cell.A != 0 {
							if shades[[3]uint8{cell.R, cell.G, cell.B}] {
								in++
							} else {
								out++
							}
						}
					}
				}
			}
			return in, out
		}
		fistIn, fistOut := count(fist)
		armIn, _ := count(arm)
		low := -1 // the forearm's lowest row with a voxel in it
		for y := 0; y < arm.ny && low < 0; y++ {
			for i := y * arm.nz * arm.nx; i < (y+1)*arm.nz*arm.nx; i++ {
				if arm.cells[i].A != 0 {
					low = y
					break
				}
			}
		}
		line := float64(arm.py-float32(low)) * float64(arm.voxel())
		if top := float64(fist.ny) - float64(fist.py); top != 0 {
			t.Errorf("%s: the top of the hand is %v voxels above its joint, want at it", s.name, top)
		}
		t.Logf("%s: the wrist line is %v block below the elbow; the fist is %d voxels", s.name, line, fistIn)
		if math.Abs(line-10.0/32) > 1e-9 || fistOut != 0 || armIn != 0 || fistIn == 0 {
			t.Errorf("%s: the line is %v below the elbow; %d voxels under it are not the fist's, %d above it are", s.name, line, fistOut, armIn)
		}
	}
}

// The fist rule's readout (FistSight) looks at the fist where it is: the
// same points as before rig v2 while the wrist is straight, and with the
// wrist bent, the bent fist.
func TestFistSightFollowsTheFist(t *testing.T) {
	f := firstPerson(t)
	placed := f.place()
	fore, hand := placed[pose.BoneForearmL], placed[pose.BoneHandL]
	for _, corner := range [][2][3]float64{{{-2, -8, -2}, fistLo}, {{2, -5, 2}, fistHi}} {
		old, now := corner[0], corner[1]
		for k := range 3 {
			old[k], now[k] = old[k]*vox, now[k]*vox
		}
		if d := dist(fore.Apply(old), hand.Apply(now)); d > 1e-9 {
			t.Errorf("a corner of the fist is %v blocks from where it was", d)
		}
	}
	// A shield too small to hide anything, so every point tried is seen.
	small := *f.Off
	small.Lo, small.Hi = [3]float64{}, [3]float64{1e-6, 1e-6, 1e-6}
	f.Off = &small
	seen, tried, ok := f.FistSight()
	if !ok || tried == 0 || len(seen) != tried {
		t.Fatalf("%d points seen of %d", len(seen), tried)
	}
	f.Pose.WristBend[pose.Left] = 50 * math.Pi / 180
	bent, triedBent, _ := f.FistSight()
	if fmt.Sprint(seen, tried) == fmt.Sprint(bent, triedBent) {
		t.Error("the readout did not change with the wrist bent")
	}
	// Each point seen lies on the bent fist's box, in the hand's frame.
	hand = f.place()[pose.BoneHandL]
	inv := func(w [3]float64) (q [3]float64) { // the hand's frame has no scale here
		o := hand.Origin()
		for k := range 3 {
			var e [3]float64
			e[k] = 1
			ax := hand.Apply(e)
			for m := range 3 {
				q[k] += (w[m] - o[m]) * (ax[m] - o[m])
			}
		}
		return q
	}
	for _, w := range bent {
		q := inv(w)
		for k := range 3 {
			if q[k] < fistLo[k]*vox-1e-9 || q[k] > fistHi[k]*vox+1e-9 {
				t.Fatalf("a point seen, %v in the hand's frame, is off the fist", q)
			}
		}
	}
}

// The blade's tip is the far end of the sword, and its edge faces down
// while the arm hangs and the blade points ahead: along the blade's flat
// width, square to the blade. Turning the fist with WristRoll turns the
// edge with it.
func TestTheBladeAndItsEdge(t *testing.T) {
	m := newModel("test", "", gearSets[1].sculpt(), false)
	f := &Figure{Model: &m, Pose: pose.Pose{Body: voxBody, Hips: voxBody.HipHeight()}, Main: m.Weapon}
	m.Weapon.at = held(MainHand, 0)
	tip, edge, ok := f.Blade()
	if !ok {
		t.Fatal("no blade")
	}
	if want := f.Tip(MainHand); dist(tip, want) > 1e-12 {
		t.Errorf("the tip is %v, Tip says %v", tip, want)
	}
	if math.Abs(edge[1]+1) > 1e-9 {
		t.Errorf("the edge faces %v, want down", edge)
	}
	f.Pose.WristRoll[pose.Right] = math.Pi / 2
	if _, rolled, _ := f.Blade(); math.Abs(rolled[1]+1) > 1e-9 {
		t.Errorf("rolled about the forearm the edge faces %v, want still down", rolled)
	}
	f.Pose.WristRoll[pose.Right], f.Pose.WristBend[pose.Right] = 0, math.Pi/4
	if _, bent, _ := f.Blade(); !(bent[0] > 0.5) {
		t.Errorf("bent up at the wrist the edge faces %v, want forwards", bent)
	}
	if fist := f.Fist(MainHand); dist(fist, f.place()[pose.BoneGripR].Origin()) > 1e-12 {
		t.Errorf("the fist is at %v", fist)
	}
	f.Main = nil
	if _, _, ok := f.Blade(); ok {
		t.Error("an empty hand has a blade")
	}
}

// The hand as a part of its own (#193) draws exactly what the fist cut
// from the forearm drew: every bone's part makes the same faces, at the
// same places on its bone, in the same shades and creases, as the
// character with its hand in its forearm, built-in and read back from
// files. So every gear set draws as before, in every pose.
func TestTheHandPartDrawsAsTheFistDid(t *testing.T) {
	names, sculpts := testModels(t)
	for i, c := range sculpts {
		if c.hand == nil {
			t.Fatalf("%s has no hand part", names[i])
		}
		was := *c
		was.forearm, was.hand = wholeArm(c), nil
		before, now := was.parts(), c.parts()
		for bone := range now {
			if (before[bone] == nil) != (now[bone] == nil) {
				t.Fatalf("%s: bone %d has a part now %v, before %v", names[i], bone, now[bone] != nil, before[bone] != nil)
			}
			if now[bone] == nil {
				continue
			}
			p0, n0, c0 := before[bone].faces()
			p1, n1, c1 := now[bone].faces()
			if fmt.Sprint(p0, n0, c0) != fmt.Sprint(p1, n1, c1) {
				t.Errorf("%s: bone %s draws other faces than before (%d corners, before %d)", names[i], voxBody.Rig().Bones[bone].Name, len(p1)/3, len(p0)/3)
			}
		}
	}
}

// The hands slot shows its own piece: one character wears another's
// hands. The hand is the other's, on this character's wrist, and the
// forearms and what is held are not moved.
func TestWearingAnothersHands(t *testing.T) {
	models := Shapes()
	way, ember := &models[0], &models[2]
	before := way.sculpt
	if err := way.WearHands(ember); err != nil {
		t.Fatal(err)
	}
	if way.sculpt.hand != ember.sculpt.hand || way.sculpt.forearm != before.forearm || before.hand == ember.sculpt.hand {
		t.Fatal("the hand is not the other's, or the forearm changed")
	}
	// The spikes stand out of the left fist on its outer side, -z.
	if way.fistLo[2] >= fistLo[2]*vox || ember.fistLo != way.fistLo || ember.fistHi != way.fistHi {
		t.Errorf("the fist box %v..%v is not the spiked hand's %v..%v", way.fistLo, way.fistHi, ember.fistLo, ember.fistHi)
	}
	// A creature has no hands to give or to wear.
	creature := Model{Name: "beast"}
	if way.WearHands(&creature) == nil || creature.WearHands(way) == nil {
		t.Error("a creature's hands were worn")
	}
	// A character made before the hand was its own part gives its fist,
	// and wears a hand in place of it.
	old := *gearSets[1].sculpt()
	old.forearm, old.hand = wholeArm(&old), nil
	legacy := newModel("old", "", &old, false)
	if err := way.WearHands(&legacy); err != nil {
		t.Fatal(err)
	}
	sameGrid(t, "the fist of a character with no hand part", way.sculpt.hand, gearSets[1].sculpt().hand)
	if err := legacy.WearHands(ember); err != nil {
		t.Fatal(err)
	}
	sameGrid(t, "the forearm under a worn hand", legacy.sculpt.forearm, gearSets[1].sculpt().forearm)
}

// The fist FistSight looks at is the box of the hand part: for a bare or
// gloved hand the box it always was.
func TestTheFistIsTheHandsBox(t *testing.T) {
	for _, m := range Shapes()[:2] {
		for k := range 3 {
			if math.Abs(m.fistLo[k]-fistLo[k]*vox) > 1e-9 || math.Abs(m.fistHi[k]-fistHi[k]*vox) > 1e-9 {
				t.Errorf("%s: the fist is %v..%v, want %v..%v voxels", m.Name, m.fistLo, m.fistHi, fistLo, fistHi)
			}
		}
	}
}
