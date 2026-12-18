package figure

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

func nearAt(a, b [3]float64) bool {
	return math.Abs(a[0]-b[0]) < 1e-9 && math.Abs(a[1]-b[1]) < 1e-9 && math.Abs(a[2]-b[2]) < 1e-9
}

func firstPerson(t *testing.T) *FirstPerson {
	t.Helper()
	m := newModel("test", "", gearSets[1].sculpt(), false) // Ironbound: sword and shield
	var a pose.Animator
	a.Settle(pose.Motions["stand"])
	return &FirstPerson{Model: &m, Pose: a.Pose(), Main: m.Weapon, Off: m.Shield, Eye: [3]float64{4, 2, -3}, View: viewmodel.Tuned()}
}

// Each shoulder is where the viewmodel file puts it, in the camera's
// frame, whichever way the camera looks; the left mirrors the right.
func TestTheShouldersArePlacedInTheView(t *testing.T) {
	f := firstPerson(t)
	f.View.Right = viewmodel.Place{Forward: 0.5, Up: -0.2, Out: 0.6, Scale: 1}
	f.View.Left = f.View.Right
	for _, look := range [][2]float64{{0, 0}, {1.2, 0}, {-2, 0.5}, {0.4, -0.7}} {
		f.Yaw, f.Pitch = look[0], look[1]
		placed := f.place()
		cam := f.Camera()
		if got, want := placed[pose.BoneUpperArmR].Origin(), cam.Apply([3]float64{0.5, -0.2, 0.6}); !nearAt(got, want) {
			t.Errorf("look %v: right shoulder at %v, want %v", look, got, want)
		}
		if got, want := placed[pose.BoneUpperArmL].Origin(), cam.Apply([3]float64{0.5, -0.2, -0.6}); !nearAt(got, want) {
			t.Errorf("look %v: left shoulder at %v, want %v", look, got, want)
		}
	}
}

// The arm keeps its own bend: the hand is as far from the shoulder as in
// the body, times the scale; and yaw turns it in toward the middle.
func TestTheArmKeepsItsBendAndTurnsIn(t *testing.T) {
	f := firstPerson(t)
	f.View.Right = viewmodel.Place{Forward: 0.5, Out: 0.6, Scale: 1}
	body := f.Model.Rig.Place(f.Pose.Stance(nil), rig.Shift(0, f.Pose.Hips, 0), nil)
	reach := dist(body[pose.BoneUpperArmR].Origin(), body[pose.BoneHandR].Origin())
	placed := f.place()
	if got := dist(placed[pose.BoneUpperArmR].Origin(), placed[pose.BoneHandR].Origin()); math.Abs(got-reach) > 1e-9 {
		t.Errorf("shoulder to hand %v, want the body's %v", got, reach)
	}
	f.View.Right.Scale = 2
	placed = f.place()
	if got := dist(placed[pose.BoneUpperArmR].Origin(), placed[pose.BoneHandR].Origin()); math.Abs(got-2*reach) > 1e-9 {
		t.Errorf("scaled 2: shoulder to hand %v, want %v", got, 2*reach)
	}
	f.View.Right.Scale = 1
	sideOf := func() float64 { return f.place()[pose.BoneHandR].Origin()[2] - f.Eye[2] }
	straight := sideOf()
	f.View.Right.Yaw = 30
	if turned := sideOf(); !(turned < straight) {
		t.Errorf("yaw 30 moves the right hand from %v to %v to the side, not in", straight, turned)
	}
}

// The shield's box is held in the left hand, in the view.
func TestTheShieldBoxIsInTheLeftHand(t *testing.T) {
	f := firstPerson(t)
	c, ok := f.ItemCorners(OffHand)
	if !ok {
		t.Fatal("no shield")
	}
	hand := f.place()[pose.BoneHandL].Origin()
	var mid [3]float64
	for _, p := range c {
		for k := range 3 {
			mid[k] += p[k] / 8
		}
	}
	if d := dist(mid, hand); d > 1 {
		t.Errorf("the shield's middle is %v blocks from the left hand", d)
	}
	f.Off = nil
	if _, ok := f.ItemCorners(OffHand); ok {
		t.Error("an empty hand has a box")
	}
}

func dist(a, b [3]float64) float64 { return math.Sqrt(sq(a[0]-b[0]) + sq(a[1]-b[1]) + sq(a[2]-b[2])) }
func sq(v float64) float64         { return v * v }

// The viewmodel's shield grip moves the shield on the hand, along its own
// frame and by the arm's scale, in first person only: the hand and the
// sword stay, and the item keeps where third person holds it.
func TestTheShieldGripMovesTheShieldOnly(t *testing.T) {
	f := firstPerson(t)
	f.View.ShieldGrip = viewmodel.Grip{} // from no grip, whatever ships
	shieldWas, _ := f.ItemCorners(OffHand)
	swordWas, _ := f.ItemCorners(MainHand)
	hand := f.place()[pose.BoneGripL]
	heldWas := f.Off.at
	f.View.ShieldGrip = viewmodel.Grip{Out: 7, Up: 1, Side: -2}
	shield, _ := f.ItemCorners(OffHand)
	sword, _ := f.ItemCorners(MainHand)
	want := hand.Then(f.Off.at).Then(rig.Shift(-2*vox, 1*vox, 7*vox))
	for i := range shield {
		lo := f.Off.Lo
		for k := range 3 {
			if i&(1<<k) != 0 {
				lo[k] = f.Off.Hi[k]
			}
		}
		if d := dist(shield[i], want.Apply(lo)); d > 1e-9 {
			t.Fatalf("corner %d is %v blocks from where the grip puts it", i, d)
		}
	}
	if d := dist(shield[0], shieldWas[0]); !(d > 7*vox*f.View.Left.Scale*0.99) {
		t.Errorf("the shield moved %v blocks, want 7 voxels and more at scale %v", d, f.View.Left.Scale)
	}
	if sword != swordWas || f.place()[pose.BoneGripL] != hand {
		t.Error("the grip moved the sword or the hand")
	}
	if f.Off.at != heldWas {
		t.Error("the grip changed how third person holds the shield")
	}
}

// With the shipped grip the shield hides the fist from the enemy, as
// design's rule says (#131, #275), while the player's eye sees the hand on
// the shield's back. The grip of #161 (out 7, up -5) hid the fist from the
// eye, which the old rule checked, by putting the shield in front of the
// fist: the fist was on the outward side, in the enemy's full view. With
// the shield moved well out of the way, the fist shows. An empty left
// hand has no fist rule.
func TestTheShieldHidesTheFistFromTheEnemy(t *testing.T) {
	f := firstPerson(t)
	seen, tried, ok := f.FistSight()
	if !ok || tried == 0 || len(seen) != 0 {
		t.Errorf("with the shipped grip: %d of %d fist points seen by the enemy, ok %v", len(seen), tried, ok)
	}
	if eye, _ := f.fistFrom(f.Eye); len(eye) == 0 {
		t.Error("with the shipped grip the eye sees no fist: the old rule would pass, so this does not show the change")
	}
	f.View.ShieldGrip = viewmodel.Grip{Out: 7, Up: -5}
	if eye, triedEye := f.fistFrom(f.Eye); len(eye) != 0 || triedEye == 0 {
		t.Errorf("with the grip of #161: the eye sees %d of %d fist points, want none (the old rule passed)", len(eye), triedEye)
	}
	if seen, tried, _ := f.FistSight(); len(seen) == 0 {
		t.Errorf("with the grip of #161: the enemy sees none of %d fist points, want the fist poking out", tried)
	}
	f.View.ShieldGrip = viewmodel.Grip{Out: 0, Up: 40, Side: 0}
	if seen, tried, _ := f.FistSight(); len(seen) == 0 {
		t.Errorf("with the shield lifted away: none of %d fist points seen", tried)
	}
	f.Off = nil
	if _, _, ok := f.FistSight(); ok {
		t.Error("an empty hand has a fist rule")
	}
	if f.EnemyEye() != f.Eye {
		t.Error("with no shield the enemy's eye is not the eye")
	}
}

// The enemy's eye is in front of the shield's outward face, along it, at
// enemyAt blocks.
func TestTheEnemyLooksAtTheOutwardFace(t *testing.T) {
	f := firstPerson(t)
	mid, way, ok := f.ShieldOutward()
	if !ok || math.Abs(dot(way, way)-1) > 1e-9 {
		t.Fatalf("outward way %v, ok %v", way, ok)
	}
	e := f.EnemyEye()
	for k := range 3 {
		if math.Abs(e[k]-(mid[k]+enemyAt*way[k])) > 1e-9 {
			t.Fatalf("the enemy's eye is at %v, want %v blocks out from %v along %v", e, enemyAt, mid, way)
		}
	}
	// The middle of the face is on the box's outward side.
	shield, _ := f.ItemCorners(OffHand)
	var c [3]float64
	for _, p := range shield {
		for k := range 3 {
			c[k] += p[k] / 8
		}
	}
	var d [3]float64
	for k := range 3 {
		d[k] = mid[k] - c[k]
	}
	if !(dot(d, way) > 0) {
		t.Error("the outward face's middle is not on the outward side of the shield's middle")
	}
}

// The shield grip's turns turn the shield about the grip in the fist: the
// arm, the fist, the sword and third person stay; every corner keeps its
// distance from the grip; a yaw of 180 turns the outward face round, a
// pitch of 90 turns it a quarter, and a roll keeps it.
func TestTheShieldGripTurnsTheShieldAboutTheGrip(t *testing.T) {
	f := firstPerson(t)
	f.View.ShieldGrip = viewmodel.Grip{Out: 2, Up: -1}
	flat, _ := f.ItemCorners(OffHand)
	_, way, _ := f.ShieldOutward()
	grip := f.place()[pose.BoneGripL]
	sword, _ := f.ItemCorners(MainHand)
	held := f.Off.at
	for _, c := range []struct {
		g   viewmodel.Grip
		dot float64
	}{
		{viewmodel.Grip{Out: 2, Up: -1, Yaw: 180}, -1},
		{viewmodel.Grip{Out: 2, Up: -1, Pitch: 90}, 0},
		{viewmodel.Grip{Out: 2, Up: -1, Roll: 70}, 1},
	} {
		f.View.ShieldGrip = c.g
		turned, _ := f.ItemCorners(OffHand)
		for i := range turned {
			if a, b := dist(turned[i], grip.Origin()), dist(flat[i], grip.Origin()); math.Abs(a-b) > 1e-9 {
				t.Errorf("%+v: corner %d is %v from the grip, was %v", c.g, i, a, b)
			}
		}
		if _, w, _ := f.ShieldOutward(); math.Abs(dot(w, way)-c.dot) > 1e-9 {
			t.Errorf("%+v: the outward way turned to a dot of %v with the old, want %v", c.g, dot(w, way), c.dot)
		}
		if s, _ := f.ItemCorners(MainHand); s != sword || f.place()[pose.BoneGripL] != grip || f.Off.at != held {
			t.Errorf("%+v: the turn moved the sword, the hand or third person's shield", c.g)
		}
	}
}

// The turns are made in the documented order about the shield's own
// axes: roll, then pitch, then yaw. Mixed turns distinguish that from
// applying the same three turns in reverse order.
func TestTheShieldGripTurnsInOrder(t *testing.T) {
	f := firstPerson(t)
	f.View.ShieldGrip = viewmodel.Grip{Roll: 90, Pitch: 90, Yaw: 30}
	_, got, ok := f.ShieldOutward()
	if !ok {
		t.Fatal("the shield has no outward face")
	}
	rad := func(deg float64) float64 { return deg * math.Pi / 180 }
	wantAt := f.place()[OffHand.bone()].
		Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: rad(f.View.ShieldGrip.Roll)})).
		Then(rig.Turned(rig.Turn{Axis: rig.Tilt, Angle: rad(f.View.ShieldGrip.Pitch)})).
		Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: rad(f.View.ShieldGrip.Yaw)})).
		Then(f.Off.at)
	o, z := wantAt.Origin(), wantAt.Apply([3]float64{0, 0, f.Off.Outward()})
	var want [3]float64
	var n float64
	for k := range 3 {
		want[k] = z[k] - o[k]
		n += want[k] * want[k]
	}
	n = math.Sqrt(n)
	for k := range 3 {
		want[k] /= n
	}
	if dist(got, want) > 1e-9 {
		t.Errorf("roll, pitch, yaw turned the outward face to %v, want %v", got, want)
	}
}

// The Keep shield's outward face is -z, its boss's side: third person
// holds it with the fist on its +z side, the face to the body.
func TestTheKeepShieldFacesOutAwayFromTheBody(t *testing.T) {
	m := newModel("test", "", gearSets[1].sculpt(), false)
	if got := m.Shield.Outward(); got != -1 {
		t.Fatalf("the Keep shield faces out along %v z, want -1", got)
	}
	for _, motion := range []string{"stand", "ready", "block"} {
		var a pose.Animator
		a.Settle(pose.Motions[motion])
		f := &Figure{Model: &m, Pose: a.Pose(), Main: m.Weapon, Off: m.Shield}
		placed := f.place()
		at := placed[OffHand.bone()].Then(f.Off.at)
		o, out := at.Origin(), at.Apply([3]float64{0, 0, m.Shield.Outward()})
		chest := placed[pose.BoneChest].Origin()
		var w, toChest [3]float64
		for k := range 3 {
			w[k], toChest[k] = out[k]-o[k], chest[k]-o[k]
		}
		if !(dot(w, toChest) < 0) {
			t.Errorf("%s: in third person the outward face turns to the chest", motion)
		}
	}
}

// A face is turned toward the eye only when the eye is beyond that face's
// plane. When it is between a pair of planes, neither face in the pair is
// visible; the fist itself hides both of them.
func TestOnlyFacesTurnedTowardTheEyeAreTried(t *testing.T) {
	f := firstPerson(t)
	// These are valid values accepted by the playground's tuning panel. They
	// put the eye between one pair of the fist's face planes.
	f.View.Left.Forward, f.View.Left.Up, f.View.Left.Out = 0.25, 0.5, -0.25
	seen, tried := f.fistFrom(f.Eye)
	want := 2 * fistSteps * fistSteps
	if tried != want || len(seen) != want {
		t.Errorf("%d of %d fist points seen; want %d eye-facing points", len(seen), tried, want)
	}
}

// boxBlocks finds a box on the way between two points, and a point inside
// the box counts as hidden.
func TestABoxBlocksTheWay(t *testing.T) {
	at := rig.Shift(1, 0, 0).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 0.7})).Then(rig.Mat{2, 0, 0, 0, 2, 0, 0, 0, 2, 0, 0, 0})
	lo, hi := [3]float64{-0.1, -0.1, -0.1}, [3]float64{0.1, 0.1, 0.1}
	for _, c := range []struct {
		a, b [3]float64
		want bool
	}{
		{[3]float64{-2, 0, 0}, [3]float64{4, 0, 0}, true},    // straight through
		{[3]float64{-2, 0, 0}, [3]float64{0, 0, 0}, false},   // stops short
		{[3]float64{-2, 1, 0}, [3]float64{4, 1, 0}, false},   // passes above
		{[3]float64{-2, 0, 0}, [3]float64{1, 0.05, 0}, true}, // ends inside
		{[3]float64{4, 0, 0}, [3]float64{-2, 0, 0}, true},    // the other way
	} {
		if got := boxBlocks(at, lo, hi, c.a, c.b); got != c.want {
			t.Errorf("%v to %v: %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

// Build Mode's first person (#280) is the empty right hand alone: no left
// arm, nothing held, no blade or shield to sight; the right arm is placed
// by build_hand, and its hidden upper arm stays hidden.
func TestBuildModeShowsTheEmptyRightHandAlone(t *testing.T) {
	f := firstPerson(t)
	f.View = viewmodel.Tuned().ForBuild()
	f.View.HideUpperArms = true
	f.Build = true
	for _, bone := range armBones[1] {
		if f.Drawn(bone) {
			t.Errorf("the left arm's bone %d is drawn in Build Mode", bone)
		}
	}
	if f.Drawn(pose.BoneUpperArmR) {
		t.Error("the hidden right upper arm is drawn in Build Mode")
	}
	for _, bone := range armBones[0][1:] {
		if !f.Drawn(bone) {
			t.Errorf("the right arm's bone %d is not drawn in Build Mode", bone)
		}
	}
	if f.main() != nil || f.gripped() != nil {
		t.Error("the Build Mode hand holds something")
	}
	if _, _, ok := f.Blade(); ok {
		t.Error("Build Mode has a blade")
	}
	cam := f.Camera()
	if got, want := f.place()[pose.BoneUpperArmR].Origin(), cam.Apply([3]float64{f.View.BuildHand.Forward, f.View.BuildHand.Up, f.View.BuildHand.Out}); !nearAt(got, want) {
		t.Errorf("the build hand's shoulder is at %v, want build_hand's place %v", got, want)
	}
	// Out of Build Mode, the same view draws both arms as before.
	f.Build = false
	if !f.Drawn(pose.BoneHandL) || f.main() == nil {
		t.Error("fighting first person lost its left hand or its weapon")
	}
}
