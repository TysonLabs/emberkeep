package figure

import (
	"github.com/TysonLabs/emberkeep/internal/creature"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// Where a bone is in the world follows the character's place, the way it
// faces, and its pose. No window is needed to ask.
func TestWhereFollowsTheCharacter(t *testing.T) {
	m := newModel("test", "", nil, false)
	b := m.Body
	f := Figure{Model: &m, X: 10, Y: 4, Z: -3, Pose: pose.Pose{Body: b, Hips: b.HipHeight()}}
	hand, ok := f.Where("hand_r")
	if !ok {
		t.Fatal("the character has no right hand")
	}
	if math.Abs(hand[0]-10) > 1e-6 || hand[2] <= -3 || hand[1] <= 4 || hand[1] >= 4+b.Height() {
		t.Errorf("facing +X, the right hand is at %v", hand)
	}
	out := hand[2] + 3 // how far the hand is to the right of the middle
	// Turned a quarter turn to the right, the character faces +Z and its
	// right is -X.
	f.Yaw = math.Pi / 2
	turned, _ := f.Where("hand_r")
	if math.Abs(turned[0]-(10-out)) > 1e-6 || math.Abs(turned[2]+3) > 1e-6 || math.Abs(turned[1]-hand[1]) > 1e-9 {
		t.Errorf("facing +Z, the right hand is at %v; it was %v out", turned, out)
	}
	// Half way through a dodge roll the body is upside down: the head is
	// below where the hips would be.
	f.Yaw = 0
	head, _ := f.Where("head")
	f.Pose.Tumble = math.Pi
	over, _ := f.Where("head")
	if !(over[1] < head[1]-1) {
		t.Errorf("upside down, the head is at height %v; upright it was %v", over[1], head[1])
	}
	if _, ok := f.Where("tail"); ok {
		t.Error("a person has a tail")
	}
}

// The matrix handed to the graphics library moves a point as the placing does.
func TestMatrixKeepsThePlacing(t *testing.T) {
	m := rig.Shift(1, 2, 3).Then(rig.Turned(rig.Turn{Axis: rig.Yaw, Angle: 0.7})).Then(rig.Turned(rig.Turn{Axis: rig.Pitch, Angle: -0.4}))
	g := matrix(m)
	p := [3]float64{0.5, -1.5, 2}
	want := m.Apply(p)
	x, y, z := float32(p[0]), float32(p[1]), float32(p[2])
	got := [3]float32{
		g.M0*x + g.M4*y + g.M8*z + g.M12,
		g.M1*x + g.M5*y + g.M9*z + g.M13,
		g.M2*x + g.M6*y + g.M10*z + g.M14,
	}
	for i := range got {
		if math.Abs(float64(got[i])-want[i]) > 1e-5 {
			t.Fatalf("the point went to %v, want %v", got, want)
		}
	}
	if g.M3 != 0 || g.M7 != 0 || g.M11 != 0 || g.M15 != 1 {
		t.Errorf("the last row is %v %v %v %v", g.M3, g.M7, g.M11, g.M15)
	}
}

// Every bone with a part is drawn, once.
func TestEveryPartIsDrawnOnce(t *testing.T) {
	seen := map[int]bool{}
	for _, b := range drawOrder {
		if seen[b] {
			t.Errorf("bone %d is drawn twice", b)
		}
		seen[b] = true
	}
	for _, b := range []int{pose.BonePelvis, pose.BoneTorso, pose.BoneHead, pose.BoneThighR, pose.BoneThighL, pose.BoneShinR,
		pose.BoneShinL, pose.BoneUpperArmR, pose.BoneUpperArmL, pose.BoneForearmR, pose.BoneForearmL} {
		if !seen[b] {
			t.Errorf("bone %d has a part and is not drawn", b)
		}
	}
}

// Every creature has its parts made from its files, each on a bone it has,
// and can be placed by its own stance.
func TestEveryCreatureIsSculpted(t *testing.T) {
	for _, k := range creature.Kinds {
		parts, err := creatureParts(k)
		if err != nil {
			t.Fatal(err)
		}
		for bone, g := range parts {
			if bone <= 0 || bone >= len(k.Rig.Bones) || g == nil {
				t.Errorf("%s has a part on bone %d", k.Name, bone)
			}
		}
		for _, l := range k.Legs {
			if parts[l.Upper] == nil || parts[l.Lower] == nil {
				t.Errorf("%s has a leg with no part", k.Name)
			}
		}
		m := newCreature(k, parts, false)
		if m.Kind != k || m.Rig != k.Rig || m.Name != k.Name || m.Weapon != nil {
			t.Errorf("the model of %s is wrong", k.Name)
		}
		a := creature.Animator{Kind: k}
		a.Settle(creature.Motions["stand"])
		f := Figure{Model: &m, X: 10, Y: 2, Z: -3}
		f.Stance, f.Lift = a.Stance(nil)
		body, _ := f.Where("body")
		if math.Abs(body[1]-(2+k.Stand)) > 1e-9 {
			t.Errorf("%s: body at %v", k.Name, body)
		}
		// The Barf Blob, the Bog Goblin Mage (#567), four of the Mossy
		// Meadowlands' (#570), the Goblin Crags' five (#575), three of the
		// Amberwood's (#576) and the mountain's, all but the hatchling (#578),
		// stand upright: their heads' joints are over their bodies'. The wisp
		// has neither head, foot nor arm.
		// Its head is ahead of its body, or with no head its right foot is
		// to its right. Turned to face +Z, it is turned with it.
		// A creature with neither (#325: the Old Rootmother) has its right
		// arm to its right; the seedling, a sprout, has no way it faces.
		probe := "head"
		if k.Head < 0 {
			probe = "foot_r"
			if _, ok := f.Where(probe); !ok {
				probe = "arm_r"
			}
		}
		if k.Folder == "seedling" || k.Folder == "shrine_wisp" {
			continue
		}
		if slices.Contains([]string{"barf_blob", "bog_goblin_mage", "acorn_slinger", "mossy_ruin_golem", "glasswing_moth", "vine_lash",
			"goblin_scavenger", "goblin_sapper", "goblin_shaman", "crag_troll", "crystal_troll_boss",
			"hollow_scarecrow", "amber_treant", "elder_owlbear",
			"skeleton_warrior", "skeleton_mage", "ashen_dread_knight", "keep_phantom", "obsidian_gargoyle"}, k.Folder) {
			if at, ok := f.Where(probe); !ok || !(at[0] >= body[0]) || !(at[1] > body[1]) || math.Abs(at[2]-body[2]) > 0.1 {
				t.Errorf("%s: body at %v, %s at %v", k.Name, body, probe, at)
			}
			continue
		}
		at, ok := f.Where(probe)
		d := [3]float64{at[0] - body[0], at[1] - body[1], at[2] - body[2]}
		aside := 1e-9
		if k.Folder == "meadow_snake" {
			aside = 0.3 // it lies in bends (#570)
		}
		if !ok || (probe == "head" && !(d[0] >= 0.5 && math.Abs(d[2]) < aside)) || (probe != "head" && !(d[2] > 0.1)) {
			t.Fatalf("%s: body at %v, %s at %v", k.Name, body, probe, at)
		}
		f.Yaw = math.Pi / 2
		body, _ = f.Where("body")
		if at, _ = f.Where(probe); math.Abs(at[0]-body[0]+d[2]) > 1e-6 || math.Abs(at[2]-body[2]-d[0]) > 1e-6 {
			t.Errorf("%s turned, its %s is at %v", k.Name, probe, at)
		}
	}
}

// A creature is sized about the ground under it: squashed, its feet stay
// where they are and its body comes down; grown, it is larger all ways.
func TestScaleAndSquashAreAboutTheGround(t *testing.T) {
	k := creature.Sproutling
	parts, err := creatureParts(k)
	if err != nil {
		t.Fatal(err)
	}
	m := newCreature(k, parts, false)
	f := Figure{Model: &m, X: 4, Y: 1, Z: 2, Stance: make(rig.Stance, len(k.Rig.Bones)), Lift: k.Stand}
	body, _ := f.Where("body")
	foot, _ := f.Where("foot_r")
	f.Squash = 0.5
	squashed, _ := f.Where("body")
	if math.Abs(squashed[1]-(1+0.5*k.Stand)) > 1e-9 || squashed[0] != body[0] || squashed[2] != body[2] {
		t.Errorf("squashed by half, the body went from %v to %v", body, squashed)
	}
	f.Squash, f.Scale = 0, 0.6
	grown, _ := f.Where("foot_r")
	for i, centre := range [3]float64{4, 1, 2} {
		if want := centre + 0.6*(foot[i]-centre); math.Abs(grown[i]-want) > 1e-6 {
			t.Errorf("at 0.6 of its size the foot is at %v, want %v on axis %d", grown, want, i)
		}
	}
	f.Scale, f.Squash = 1, 1
	if same, _ := f.Where("foot_r"); same != foot {
		t.Error("a size of 1 moved it")
	}
}

// The skeleton a tool draws is the one the figure is drawn with: every
// bone, at the place Where gives, joined to its parent.
func TestJointsAreWhereTheBonesAre(t *testing.T) {
	m := newModel("test", "", nil, false)
	b := m.Body
	f := Figure{Model: &m, X: 2, Z: 5, Yaw: 0.7, Pose: pose.Pose{Body: b, Hips: b.HipHeight(), Arm: [2]float64{1.2, -0.4}, Knee: [2]float64{0.6, 0}}}
	js := f.Joints()
	if len(js) != pose.BoneCount {
		t.Fatalf("%d joints, want %d", len(js), pose.BoneCount)
	}
	roots := 0
	for _, j := range js {
		at, ok := f.Where(j.Name)
		if !ok || at != j.At {
			t.Errorf("joint %s is at %v, Where gives %v", j.Name, j.At, at)
		}
		if j.Root {
			roots++
			if j.Parent != j.At {
				t.Errorf("the root %s is joined to %v", j.Name, j.Parent)
			}
			continue
		}
		i, _ := m.Rig.Find(j.Name)
		parent := js[m.Rig.Bones[i].Parent]
		if j.Parent != parent.At {
			t.Errorf("joint %s is joined to %v, its parent %s is at %v", j.Name, j.Parent, parent.Name, parent.At)
		}
	}
	if roots != 1 {
		t.Errorf("%d roots, want 1", roots)
	}
	// A creature's skeleton comes from its own rig.
	hound := Model{Kind: creature.Cinderhound, Rig: creature.Cinderhound.Rig}
	hf := Figure{Model: &hound, Stance: make(rig.Stance, len(hound.Rig.Bones))}
	if got := len(hf.Joints()); got != len(hound.Rig.Bones) {
		t.Errorf("the hound has %d joints, its rig %d bones", got, len(hound.Rig.Bones))
	}
}
