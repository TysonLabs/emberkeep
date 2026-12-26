package creature

import (
	"fmt"
	"io/fs"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/models"
)

// houndFolder gives the built-in hound's folder as a file system to spoil,
// with creature.json changed by edit.
func houndFolder(t *testing.T, edit func(string) string) fstest.MapFS {
	t.Helper()
	out := fstest.MapFS{}
	err := fs.WalkDir(models.Creatures, "creatures/cinderhound", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(models.Creatures, p)
		if err != nil {
			return err
		}
		name := strings.TrimPrefix(p, "creatures/cinderhound/")
		if name == File && edit != nil {
			s := edit(string(b))
			if s == string(b) {
				return fmt.Errorf("the edit changed nothing")
			}
			b = []byte(s)
		}
		out[name] = &fstest.MapFile{Data: b}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func readHound(t *testing.T, edit func(string) string) (*Kind, error) {
	return ReadKind(houndFolder(t, edit), "models/creatures/cinderhound", nil, "")
}

func TestTheHoundIsReadAsItIs(t *testing.T) {
	k, err := readHound(t, nil)
	if err != nil {
		t.Fatal(err)
	}
	h := Cinderhound
	if k.Name != h.Name || len(k.Rig.Bones) != len(h.Rig.Bones) || k.Stand != 1.3125 || k.VoxelsPerBlock != 32 || !k.VaryShades {
		t.Fatalf("%+v", k)
	}
	for i, b := range k.Rig.Bones {
		if b != h.Rig.Bones[i] {
			t.Errorf("bone %d is %+v, want %+v", i, b, h.Rig.Bones[i])
		}
	}
	// Fractional voxels are kept: the hind legs' joints are 5.824 voxels
	// below the body.
	hind := boneOf(k, "hind_upper_r")
	if k.Rig.Bones[hind].At[1] != -5.824/32 {
		t.Errorf("the hind leg is at %v", k.Rig.Bones[hind].At)
	}
	// A left leg is the right one mirrored: across the body, its part
	// mirrored, its yaw and roll turned the other way.
	r, l := boneOf(k, "fore_lower_r"), boneOf(k, "fore_lower_l")
	if k.Rig.Bones[l].Parent != boneOf(k, "fore_upper_l") || !k.Bones[l].Mirror || k.Bones[l].Part != k.Bones[r].Part || k.Bones[l].MirrorOf != r {
		t.Errorf("the left fore leg: %+v %+v", k.Rig.Bones[l], k.Bones[l])
	}
	if j := k.Joints[k.JointNamed("fore_upper_l.roll")]; !j.Flip || j.ToInner(20) != -20*deg {
		t.Errorf("the left leg's roll: %+v", j)
	}
	if j := k.Joints[k.JointNamed("fore_upper_l.pitch")]; j.Flip {
		t.Error("a left leg's pitch is flipped")
	}
	// The turns are made in the order the file gives them.
	head := boneOf(k, "head")
	if ts := k.Bones[head].Turns; len(ts) != 2 || ts[0].Axis != rig.Pitch || ts[1].Axis != rig.Yaw || ts[1].Lo != -50 {
		t.Errorf("the head turns %+v", ts)
	}
	if k.Head != head || k.Jaw != boneOf(k, "jaw") || k.Body != boneOf(k, "body") || len(k.Tail) != 2 || k.Tail[1] != boneOf(k, "tail_tip") {
		t.Errorf("the named bones: body %d head %d jaw %d tail %v", k.Body, k.Head, k.Jaw, k.Tail)
	}
	if !k.Gait || len(k.Legs) != 4 || k.Legs[2].Fold != -1 || k.Legs[0].Rest[0] != 0.10 || k.Trot != 7 {
		t.Errorf("the gait: %+v", k.Legs)
	}
}

// A mirrored child still comes after its real parent. If the mirror of
// that parent is listed later, attaching the child to the source parent
// would put (for example) a left lower leg on the right upper leg.
func TestAMirroredParentComesBeforeItsChild(t *testing.T) {
	_, err := readHound(t, func(s string) string {
		upper := `    {"name": "fore_upper_l", "mirror_of": "fore_upper_r"},
`
		lower := `    {"name": "fore_lower_l", "mirror_of": "fore_lower_r"},
`
		return strings.Replace(s, upper+lower, lower+upper, 1)
	})
	if err == nil || !strings.Contains(err.Error(), `fore_lower_l`) || !strings.Contains(err.Error(), "parent") || !strings.Contains(err.Error(), "comes after it") {
		t.Errorf("a mirrored child before its parent: %v", err)
	}
}

// Mirroring works in either direction through a hierarchy: when the
// source bone hangs from a mirrored parent, its mirror hangs from that
// parent's source rather than beside it on the same side.
func TestAMirrorOnAMirroredParentUsesTheOtherParent(t *testing.T) {
	folder := fstest.MapFS{File: &fstest.MapFile{Data: []byte(`{
  "$schema_version": 1,
  "name": "Test",
  "voxels_per_block": 16,
  "vary_shades": false,
  "size": {"long": 1, "tall": 1, "wide": 1, "stand": 1},
  "bones": [
    {"name": "root"},
    {"name": "arm_r", "parent": "root", "at": [0, 0, 2]},
    {"name": "arm_l", "mirror_of": "arm_r"},
    {"name": "claw_l", "parent": "arm_l", "at": [1, 0, -1]},
    {"name": "claw_r", "mirror_of": "claw_l"}
  ]
}`)}}
	k, err := ReadKind(folder, "models/creatures/test", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	claw, _ := k.Rig.Find("claw_r")
	arm, _ := k.Rig.Find("arm_r")
	if got := k.Rig.Bones[claw]; got.Parent != arm {
		t.Errorf("the mirrored claw hangs from bone %d, want the other parent %d", got.Parent, arm)
	}
}

// A creature's file is read strictly: each mistake stops the read with a
// message that names the file and the field.
func TestAWrongCreatureIsRefused(t *testing.T) {
	for _, c := range []struct {
		name     string
		old, new string
		says     string
	}{
		{"an unknown field", `"vary_shades": true,`, `"vary_shades": true, "speed": 2,`, `unknown field "speed"`},
		{"an unknown bone field", `{"name": "root"}`, `{"name": "root", "colour": 1}`, `bones[1]: unknown field "colour"`},
		{"a field twice", `"vary_shades": true,`, `"vary_shades": true, "vary_shades": true,`, "twice"},
		{"a wrong version", `"$schema_version": 1`, `"$schema_version": 3`, "version 3"},
		{"voxels too small", `"voxels_per_block": 32`, `"voxels_per_block": 4`, "voxels_per_block is 4"},
		{"no size", `"size": {"long": 3.4, "tall": 2.1, "wide": 1, "stand": 1.3125},`, ``, "no size"},
		{"a size of nothing", `"long": 3.4`, `"long": 0`, "size.long is 0"},
		{"a root that is not first", `{"name": "root"}`, `{"name": "base"}`, "is called root"},
		{"a parent that comes after", `"parent": "root"`, `"parent": "head"`, `parent "head": no bone of that name comes before it`},
		{"a parent that is not there", `"parent": "body", "at": [34`, `"parent": "neck", "at": [34`, `parent "neck"`},
		{"a bone twice", `{"name": "tail_tip"`, `{"name": "tail"`, `two bones are called "tail"`},
		{"a bad bone name", `{"name": "tail_tip"`, `{"name": "Tail Tip"`, "small letters"},
		{"an unknown axis", `"turns": {"pitch": [-45, 0]}`, `"turns": {"twist": [-45, 0]}`, `bones[4] "jaw": turns: "twist" is not an axis`},
		{"an axis twice", `"turns": {"pitch": [-45, 0]}`, `"turns": {"pitch": [-45, 0], "pitch": [-1, 1]}`, "twice"},
		{"a limit out of range", `"turns": {"pitch": [-45, 0]}`, `"turns": {"pitch": [-45, 200]}`, "from -180 to 180"},
		{"limits the wrong way round", `"turns": {"pitch": [-45, 0]}`, `"turns": {"pitch": [0, -45]}`, "the least is at most the most"},
		{"a spin misspelled", `"turns": {"pitch": [-45, 0]}`, `"turns": {"pitch": "spinning"}`, `"spin"`},
		{"a rest out of range", `"part": "jaw.vox",`, `"rest_pitch": 181, "part": "jaw.vox",`, "rest_pitch 181 is not from -180 to 180"},
		{"a root that rests pitched", `{"name": "root"}`, `{"name": "root", "rest_pitch": 10}`, "the root has no rest_pitch"},
		{"a part with no joint", `"part": "jaw.vox", "joint": [5, 18, 4],`, `"part": "jaw.vox",`, "has no joint"},
		{"a part that is not there", `"part": "jaw.vox"`, `"part": "fang.vox"`, "fang.vox"},
		{"a part outside the folder", `"part": "jaw.vox"`, `"part": "../jaw.vox"`, "in the creature's own folder"},
		{"a mirror with more", `{"name": "fore_upper_l", "mirror_of": "fore_upper_r"}`, `{"name": "fore_upper_l", "mirror_of": "fore_upper_r", "at": [1, 2, 3]}`, "has only its name"},
		{"a mirror of nothing", `"mirror_of": "fore_upper_r"`, `"mirror_of": "wing_r"`, `mirror_of "wing_r"`},
		{"a mirror of a mirror", `"mirror_of": "fore_lower_r"`, `"mirror_of": "fore_upper_l"`, "itself a mirror"},
		{"a gait with no trot", `"gait": {"trot": 7, `, `"gait": {`, "gait: no trot"},
		{"a leg with a bad fold", `"fold": "knee"`, `"fold": "elbow"`, `gait: legs[1]: fold "elbow"`},
		{"a leg's rest out of its limits", `"rest": [5.729577951308232`, `"rest": [95`, "legs[1]: rest"},
		{"a leg that does not pitch", `"turns": {"pitch": [-90, 30]}`, `"turns": {"roll": [-90, 30]}`, "swings about pitch"},
		{"a layer of a bone it has not got", `"gait":`, `"layers": {"front": ["horn"]}, "gait":`, `layers.front: there is no bone called "horn"`},
		{"a layer called full", `"gait":`, `"layers": {"full": ["head"]}, "gait":`, "not full"},
		{"a look of a bone it has not got", `"gait":`, `"looks": {"angry": {"hide": ["horn"]}}, "gait":`, `looks.angry.hide: there is no bone called "horn"`},
		{"a look that shows a part already shown", `"gait":`, `"looks": {"angry": {"show": ["jaw"]}}, "gait":`, "shown already"},
		{"a look that swaps in a missing file", `"gait":`, `"looks": {"angry": {"parts": {"head": "head_angry.vox"}}}, "gait":`, "head_angry.vox"},
		{"more after", "}\n}\n", "}\n}\n{}", "more after"},
	} {
		_, err := readHound(t, func(s string) string { return strings.Replace(s, c.old, c.new, 1) })
		if err == nil || !strings.Contains(err.Error(), c.says) || !strings.HasPrefix(err.Error(), "models/creatures/cinderhound/creature.json: ") {
			t.Errorf("%s: got %v, want an error naming the file and saying %q", c.name, err, c.says)
		}
	}
}

func TestAtMost256BonesParentBeforeChild(t *testing.T) {
	bones := func(n int) func(string) string {
		return func(s string) string {
			var extra []string
			for i := 0; i < n; i++ {
				extra = append(extra, fmt.Sprintf(`{"name": "spike%d", "parent": "body"}`, i))
			}
			return strings.Replace(s, `{"name": "root"},`, `{"name": "root"},`+"\n"+`{"name": "body0", "parent": "root"},`+strings.Join(extra, ",")+",", 1)
		}
	}
	// The hound has 14 bones; body0 and the spikes come before body, so
	// they hang from it only once it is listed.
	if _, err := readHound(t, bones(1)); err == nil || !strings.Contains(err.Error(), "comes before it") {
		t.Errorf("a child before its parent: %v", err)
	}
	fill := func(n int) func(string) string {
		return func(s string) string {
			var extra []string
			for i := 0; i < n; i++ {
				extra = append(extra, fmt.Sprintf(`{"name": "spike%d", "parent": "body"}`, i))
			}
			return strings.Replace(s, `{"name": "hind_lower_l", "mirror_of": "hind_lower_r"}`, `{"name": "hind_lower_l", "mirror_of": "hind_lower_r"},`+strings.Join(extra, ","), 1)
		}
	}
	if k, err := readHound(t, fill(256-14)); err != nil || len(k.Rig.Bones) != 256 {
		t.Errorf("256 bones: %v", err)
	}
	if _, err := readHound(t, fill(257-14)); err == nil || !strings.Contains(err.Error(), "the most is 256") {
		t.Errorf("257 bones: %v", err)
	}
}

// A turn that spins may go round and round; a part hidden by default is
// shown by a look, and a look may swap and hide parts.
func TestSpinsAndLooks(t *testing.T) {
	k, err := readHound(t, func(s string) string {
		s = strings.Replace(s, `"turns": {"pitch": [-30, 30], "yaw": [-45, 45]}}`, `"turns": {"pitch": [-30, 30], "yaw": "spin"}}`, 1)
		s = strings.Replace(s, `"part": "tail_tip.vox", "joint": [2, 0, 2],`, `"part": "tail_tip.vox", "joint": [2, 0, 2], "hidden": true,`, 1)
		return strings.Replace(s, `"gait":`, `"looks": {"phase2": {"parts": {"head": "jaw.vox"}, "hide": ["jaw"], "show": ["tail_tip"]}}, "gait":`, 1)
	})
	if err != nil {
		t.Fatal(err)
	}
	j := k.Joints[k.JointNamed("tail.yaw")]
	if !j.Spin || j.Hi < 3600 {
		t.Errorf("a spin: %+v", j)
	}
	if !k.Bones[boneOf(k, "tail_tip")].Hidden {
		t.Error("the hidden part is shown")
	}
	l := k.Looks["phase2"]
	if l.Parts[boneOf(k, "head")] != "jaw.vox" || len(l.Hide) != 1 || l.Show[0] != boneOf(k, "tail_tip") {
		t.Errorf("the look: %+v", l)
	}
	if _, err := readHound(t, func(s string) string {
		return strings.Replace(s, `"gait":`, `"looks": {"phase2": {"hide": ["root"]}}, "gait":`, 1)
	}); err == nil || !strings.Contains(err.Error(), "no part to hide") {
		t.Errorf("hiding a pivot: %v", err)
	}
}

// The built-in creatures are read from models/creatures and their clips
// from data/animation; a clip folder with no creature is a mistake.
func TestLoadFindsEveryCreature(t *testing.T) {
	creatures, _ := fs.Sub(models.Creatures, "creatures")
	clips, _ := fs.Sub(data.Animation, "animation")
	kinds, err := Load(creatures, "models/creatures", clips, "data/animation")
	var folders []string
	for _, k := range kinds {
		folders = append(folders, k.Folder)
	}
	want := []string{"acorn_slinger", "amber_treant", "ashen_dread_knight", "barf_blob", "barf_hound", "bloom_spitter", "bloomwarden", "bog_goblin_mage", "brambleback", "cinder_hatchling", "cinderhound", "crag_troll",
		"crystal_troll_boss", "drowned_gardener", "duck_family", "elder_owlbear", "glasswing_moth", "goblin_sapper", "goblin_scavenger", "goblin_shaman", "hollow_scarecrow", "keep_phantom", "lantern_myconid", "meadow_snake",
		"mire_newt", "mossy_ruin_golem", "nature_elemental", "obsidian_gargoyle", "old_rootmother", "seedling", "shrine_wisp", "skeleton_mage", "skeleton_warrior", "sproutling", "swamp_bear", "vine_lash"}
	if err != nil || !slices.Equal(folders, want) || kinds[10].Clips["lunge"] == nil {
		t.Fatalf("%v %v", kinds, err)
	}
	extra := fstest.MapFS{"thornling/swarm.json": &fstest.MapFile{Data: []byte("{}")}}
	if _, err := Load(creatures, "models/creatures", extra, "data/animation"); err == nil || !strings.Contains(err.Error(), "data/animation/thornling: there is no creature called thornling") {
		t.Errorf("a clip folder with no creature: %v", err)
	}
	bad := fstest.MapFS{"cinderhound/lunge.json": &fstest.MapFile{Data: []byte(`{"$schema_version": 1}`)}}
	if _, err := Load(creatures, "models/creatures", bad, "data/animation"); err == nil || !strings.HasPrefix(err.Error(), "data/animation/cinderhound/lunge.json: ") {
		t.Errorf("a bad clip: %v", err)
	}
	// The built-in creatures are in the server too: no graphics are read.
	for _, k := range Kinds {
		if len(k.Parts) == 0 || math.IsNaN(k.Stand) {
			t.Errorf("%s: no parts", k.Name)
		}
	}
}
