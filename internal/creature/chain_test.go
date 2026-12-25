package creature

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"math"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/vox"
)

// Chains of bones (#557): a bone carries every bone that hangs from it, and
// those that hang from them, however long the chain. These are the shapes
// "Chains of bones" in docs/models.md tells how to make, read from files by
// the game's own reader.

// chainKind reads a creature with these bones after the root, 16 voxels to
// the block. Each bone's part is the same small box.
func chainKind(t *testing.T, bones []map[string]any) *Kind {
	t.Helper()
	box := &vox.File{Models: []vox.Model{{Size: [3]int{2, 2, 2}, Voxels: []vox.Voxel{{X: 0, Y: 0, Z: 0, Colour: 1}, {X: 1, Y: 1, Z: 1, Colour: 1}}}}}
	box.Palette[1] = color.RGBA{90, 90, 90, 255}
	var part bytes.Buffer
	if err := vox.Encode(&part, box); err != nil {
		t.Fatal(err)
	}
	file, err := json.Marshal(map[string]any{
		"$schema_version": 1, "name": "Chainling", "note": "a test of chains", "voxels_per_block": 16, "vary_shades": false,
		"size":  map[string]any{"long": 3, "tall": 2, "wide": 1, "stand": 1},
		"bones": append([]map[string]any{{"name": "root"}}, bones...),
	})
	if err != nil {
		t.Fatal(err)
	}
	k, err := ReadKind(fstest.MapFS{File: {Data: file}, "box.vox": {Data: part.Bytes()}}, "models/creatures/chainling", nil, "")
	if err != nil {
		t.Fatal(err)
	}
	return k
}

// chainBone is a bone with a part that turns up and down and from side to side,
// at a place in its parent in voxels.
func chainBone(name, parent string, at ...float64) map[string]any {
	return map[string]any{"name": name, "parent": parent, "at": at, "part": "box.vox", "joint": []float64{1, 1, 1},
		"turns": map[string]any{"pitch": []float64{-90, 90}, "yaw": []float64{-90, 90}}}
}

// turned places a creature with some bones turned, in degrees, by
// "bone.axis", and gives where each bone's joint is, in voxels.
func turned(t *testing.T, k *Kind, turns map[string]float64) map[string][3]float64 {
	t.Helper()
	s := make(rig.Stance, len(k.Rig.Bones))
	for i, b := range k.Rig.Bones {
		n := 0
		for _, a := range []struct {
			name string
			axis rig.Axis
		}{{"pitch", rig.Pitch}, {"yaw", rig.Yaw}} {
			if d, ok := turns[b.Name+"."+a.name]; ok {
				s[i][n] = rig.Turn{Axis: a.axis, Angle: d * math.Pi / 180}
				n++
			}
		}
	}
	out := map[string][3]float64{}
	for i, m := range k.Rig.Place(s, rig.Shift(0, 0, 0), nil) {
		at := m.Origin()
		out[k.Rig.Bones[i].Name] = [3]float64{at[0] * 16, at[1] * 16, at[2] * 16}
	}
	return out
}

func wantAt(t *testing.T, what string, got map[string][3]float64, bone string, want ...float64) {
	t.Helper()
	for a, w := range want {
		if math.Abs(got[bone][a]-w) > 1e-9 {
			t.Errorf("%s: %s is at %.3f, want %v", what, bone, got[bone], want)
			return
		}
	}
}

// Three heads, each on its own neck with its own jaw: a neck carries its
// head and its jaw, and leaves the other two alone.
func TestThreeHeadsOnThreeNecks(t *testing.T) {
	bones := []map[string]any{chainBone("body", "root", 0, 0, 0)}
	for i, side := range []float64{0, -6, 6} {
		n := [3]string{"", "_l", "_r"}[i]
		bones = append(bones,
			chainBone("neck"+n, "body", 10, 4, side),
			chainBone("head"+n, "neck"+n, 8, 0, 0),
			chainBone("jaw"+n, "head"+n, 4, -2, 0))
	}
	k := chainKind(t, bones)
	still := turned(t, k, nil)
	wantAt(t, "at rest", still, "jaw_r", 22, 2, 6)

	// The right neck straight up: what was ahead of it is above it, and
	// what was below it is ahead.
	up := turned(t, k, map[string]float64{"neck_r.pitch": 90})
	wantAt(t, "neck up", up, "neck_r", 10, 4, 6)
	wantAt(t, "neck up", up, "head_r", 10, 12, 6)
	wantAt(t, "neck up", up, "jaw_r", 12, 16, 6)
	for _, b := range []string{"neck", "head", "jaw", "neck_l", "head_l", "jaw_l"} {
		wantAt(t, "the other heads", up, b, still[b][0], still[b][1], still[b][2])
	}

	// The head turned back level on its raised neck: the turns add up.
	level := turned(t, k, map[string]float64{"neck_r.pitch": 90, "head_r.pitch": -90})
	wantAt(t, "head level", level, "jaw_r", 14, 10, 6)

	// The body carries all three.
	round := turned(t, k, map[string]float64{"body.yaw": 90})
	wantAt(t, "body to the right", round, "jaw", -0, 2, 22)
	wantAt(t, "body to the right", round, "jaw_r", -6, 2, 22)
	wantAt(t, "body to the right", round, "jaw_l", 6, 2, 22)

	// The game's own idle look-about and panting go to the one bone called
	// head and the one called jaw.
	if h, j := k.Rig.Bones[k.Head].Name, k.Rig.Bones[k.Jaw].Name; h != "head" || j != "jaw" {
		t.Errorf("the head the game moves is %s, and the jaw %s", h, j)
	}
}

// An arm of shoulder, forearm and hand holds a lantern on a socket, which
// is a bone with no part: a turn of any of them carries the lantern.
func TestAHandCarriesWhatItsSocketHolds(t *testing.T) {
	k := chainKind(t, []map[string]any{
		chainBone("body", "root", 0, 0, 0),
		chainBone("shoulder", "body", 0, 8, 5),
		chainBone("forearm", "shoulder", 0, -6, 0),
		chainBone("hand", "forearm", 0, -5, 0),
		{"name": "socket", "parent": "hand", "at": []float64{1, -1, 0}, "turns": map[string]any{"pitch": []float64{-90, 90}}},
		chainBone("lantern", "socket", 0, -3, 0),
	})
	if i, _ := k.Rig.Find("socket"); k.Bones[i].Part != "" {
		t.Fatal("the socket has a part")
	}
	wantAt(t, "at rest", turned(t, k, nil), "lantern", 1, -7, 5)
	// The arm straight ahead: what hung below is ahead, what was ahead is
	// above.
	wantAt(t, "arm ahead", turned(t, k, map[string]float64{"shoulder.pitch": 90}), "lantern", 15, 9, 5)
	// The elbow bent: only what is below it moves.
	bent := turned(t, k, map[string]float64{"forearm.pitch": 90})
	wantAt(t, "elbow bent", bent, "forearm", 0, 2, 5)
	wantAt(t, "elbow bent", bent, "lantern", 9, 3, 5)
	// The socket turned back lets the lantern hang straight down from a
	// raised arm.
	wantAt(t, "arm ahead, lantern hanging", turned(t, k, map[string]float64{"shoulder.pitch": 90, "socket.pitch": -90}), "lantern", 12, 6, 5)
}

// A long body of many segments, each hanging from the one before, as many as
// a creature may have bones: every turn is carried to the end.
func TestALongChainCurlsToItsEnd(t *testing.T) {
	const segments = 63 // and the root: the most bones a creature has
	var bones []map[string]any
	parent := "root"
	for i := 1; i <= segments; i++ {
		name := fmt.Sprintf("seg_%d", i)
		at := []float64{-3, 0, 0}
		if i == 1 {
			at[0] = 0
		}
		bones = append(bones, chainBone(name, parent, at...))
		parent = name
	}
	k := chainKind(t, bones)
	last := fmt.Sprintf("seg_%d", segments)
	wantAt(t, "straight", turned(t, k, nil), last, -3*(segments-1), 0, 0)

	// Every segment turned a little: each points as far round as all those
	// before it together.
	const each = 5.0
	turns := map[string]float64{}
	var want [3]float64
	for i := 1; i <= segments; i++ {
		turns[fmt.Sprintf("seg_%d.yaw", i)] = each
		if i < segments {
			a := each * float64(i) * math.Pi / 180
			want[0] -= 3 * math.Cos(a)
			want[2] -= 3 * math.Sin(a)
		}
	}
	wantAt(t, "curled", turned(t, k, turns), last, want[0], want[1], want[2])
}
