package figure

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
)

func sameGrid(t *testing.T, what string, got, want *grid) {
	t.Helper()
	if (got == nil) != (want == nil) {
		t.Fatalf("%s: got %v, want %v", what, got != nil, want != nil)
	}
	if want == nil {
		return
	}
	if got.nx != want.nx || got.ny != want.ny || got.nz != want.nz || got.px != want.px || got.py != want.py || got.pz != want.pz {
		t.Fatalf("%s: size and joint %d,%d,%d %v,%v,%v; want %d,%d,%d %v,%v,%v", what,
			got.nx, got.ny, got.nz, got.px, got.py, got.pz, want.nx, want.ny, want.nz, want.px, want.py, want.pz)
	}
	if got.voxel() != want.voxel() || got.exact != want.exact {
		t.Fatalf("%s: voxel %v exact %v; want %v %v", what, got.voxel(), got.exact, want.voxel(), want.exact)
	}
	for i := range want.cells {
		if got.cells[i] != want.cells[i] {
			t.Fatalf("%s: cell %d is %v, want %v", what, i, got.cells[i], want.cells[i])
		}
	}
}

// Every built-in character can be written for the editor and read back
// with nothing changed: each voxel, colour, glow and joint.
func TestBuiltInCharactersComeBackFromFiles(t *testing.T) {
	dir := t.TempDir()
	if err := Export(dir, io.Discard); err != nil {
		t.Fatal(err)
	}
	if err := Export(dir, io.Discard); err == nil {
		t.Error("a second export wrote over the first")
	}
	// A creatures folder beside them, as in the source's models folder,
	// is for creatures: it is not read as a character, and not reported.
	if err := os.MkdirAll(filepath.Join(dir, "creatures", "cinderhound"), 0o755); err != nil {
		t.Fatal(err)
	}
	// So is the props folder (docs/quests/props.md).
	if err := os.MkdirAll(filepath.Join(dir, "props"), 0o755); err != nil {
		t.Fatal(err)
	}
	var report bytes.Buffer
	got := loadModelFiles(dir, true, &report)
	if report.Len() != 0 || len(got) != len(gearSets) {
		t.Fatalf("read %d characters of %d: %s", len(got), len(gearSets), report.String())
	}
	byName := map[string]*loadedModel{}
	for _, m := range got {
		byName[m.name] = m
	}
	for i := range gearSets {
		s := &gearSets[i]
		m, want := byName[s.name], s.sculpt()
		if m == nil || m.note != s.note || m.sculpt.weaponTilt != want.weaponTilt {
			t.Fatalf("%s: read back %+v", s.name, m)
		}
		for _, part := range partNames {
			sameGrid(t, s.name+" "+part, *m.sculpt.part(part), *want.part(part))
		}
	}
}

// The editor shows a model from the front with up as up: the front of a
// part, the game's +x, is the editor's -Y, and the game's y is its Z.
func TestThePartFacesTheFrontInTheEditor(t *testing.T) {
	g := newGrid(4, 5, 6, 1, 2, 3)
	g.set(3, 4, 0, rgb(10, 20, 30)) // front, top, at z 0
	var p paletteOf
	m, err := g.toVox(&p)
	if err != nil {
		t.Fatal(err)
	}
	if m.Size != [3]int{6, 4, 5} || !reflect.DeepEqual(m.Voxels, []voxfile.Voxel{{X: 5, Y: 0, Z: 4, Colour: 1}}) {
		t.Errorf("model %+v", m)
	}
	// Two axes turn round together, so the model is not a mirror image:
	// forwards, up and sideways keep their order.
	p.file.Models = []voxfile.Model{m}
	back, err := fromVox(&p.file, [3]float64{3, 3, 2}, nil, 16, false)
	if err != nil {
		t.Fatal(err)
	}
	sameGrid(t, "part", back, g)
}

func TestAGlowingColourKeepsItsOwnPlaceInThePalette(t *testing.T) {
	var p paletteOf
	a, _ := p.index(rgb(255, 150, 40))
	b, _ := p.index(glow(255, 150, 40))
	c, _ := p.index(smooth(rgb(255, 150, 40)))
	if a == b || a != c || p.file.Emit[a] || !p.file.Emit[b] {
		t.Errorf("indexes %d %d %d, emit %v %v", a, b, c, p.file.Emit[a], p.file.Emit[b])
	}
	for i := 0; i < 253; i++ {
		if _, err := p.index(rgb(uint8(i), 0, 1)); err != nil {
			t.Fatalf("colour %d: %v", i+3, err)
		}
	}
	if _, err := p.index(rgb(9, 9, 9)); err == nil {
		t.Error("a 256th colour was given a place")
	}
}

// change exports one character, lets the test alter its files, and
// returns what reading the folder reports.
func change(t *testing.T, alter func(dir string, doc *modelJSON)) (int, string) {
	t.Helper()
	top := t.TempDir()
	if err := Export(top, io.Discard); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(top, "wayfarer")
	var doc modelJSON
	data, err := os.ReadFile(filepath.Join(dir, modelFile))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	alter(dir, &doc)
	if doc.Name != "leave the file" {
		data, _ = json.Marshal(&doc)
		if err := os.WriteFile(filepath.Join(dir, modelFile), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var report bytes.Buffer
	got := loadModelFiles(top, true, &report)
	return len(got), report.String()
}

func TestABadCharacterIsLeftOutAndTheRestLoad(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "secret.vox")
	var b bytes.Buffer
	f := &voxfile.File{Models: []voxfile.Model{{Size: [3]int{1, 1, 1}, Voxels: []voxfile.Voxel{{Colour: 1}}}}}
	if err := voxfile.Encode(&b, f); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(secret, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		alter func(dir string, doc *modelJSON)
		says  string
	}{
		"a file outside the folder": {func(dir string, doc *modelJSON) {
			p := doc.Parts["head"]
			p.File = secret
			doc.Parts["head"] = p
		}, "head"},
		"a file up a folder": {func(dir string, doc *modelJSON) {
			p := doc.Parts["head"]
			p.File = "../ironbound/head.vox"
			doc.Parts["head"] = p
		}, "head"},
		"a link out of the folder": {func(dir string, doc *modelJSON) {
			os.Remove(filepath.Join(dir, "head.vox"))
			if err := os.Symlink(secret, filepath.Join(dir, "head.vox")); err != nil {
				t.Skip(err)
			}
		}, "head"},
		"a missing part":      {func(dir string, doc *modelJSON) { delete(doc.Parts, "shin") }, `"shin" is missing`},
		"an unknown part":     {func(dir string, doc *modelJSON) { doc.Parts["tail"] = doc.Parts["shin"] }, `"tail" is not a part`},
		"voxels too small":    {func(dir string, doc *modelJSON) { doc.VoxelsPerBlock = 4096 }, "voxels_per_block"},
		"no voxel size":       {func(dir string, doc *modelJSON) { doc.VoxelsPerBlock = 0 }, "voxels_per_block"},
		"no name":             {func(dir string, doc *modelJSON) { doc.Name = "" }, "name"},
		"a wild joint":        {func(dir string, doc *modelJSON) { p := doc.Parts["hips"]; p.Joint[1] = 1e30; doc.Parts["hips"] = p }, "joint"},
		"a wild weapon raise": {func(dir string, doc *modelJSON) { doc.WeaponRaise = 99 }, "weapon_raise"},
		"a damaged part": {func(dir string, doc *modelJSON) {
			os.WriteFile(filepath.Join(dir, "torso.vox"), []byte("VOX not really"), 0o644)
		}, "torso"},
		"a part too large": {func(dir string, doc *modelJSON) {
			var b bytes.Buffer
			voxfile.Encode(&b, &voxfile.File{Models: []voxfile.Model{{Size: [3]int{200, 2, 2}, Voxels: []voxfile.Voxel{{Colour: 1}}}}})
			os.WriteFile(filepath.Join(dir, "torso.vox"), b.Bytes(), 0o644)
		}, "the most for a part"},
		"two models in a part": {func(dir string, doc *modelJSON) {
			var b bytes.Buffer
			one := voxfile.Model{Size: [3]int{2, 2, 2}, Voxels: []voxfile.Voxel{{Colour: 1}}}
			voxfile.Encode(&b, &voxfile.File{Models: []voxfile.Model{one, one}})
			os.WriteFile(filepath.Join(dir, "torso.vox"), b.Bytes(), 0o644)
		}, "a part is one model"},
		"a field the game does not know": {func(dir string, doc *modelJSON) {
			doc.Name = "leave the file"
			os.WriteFile(filepath.Join(dir, modelFile), []byte(`{"name":"x","voxels_per_block":16,"run":"rm"}`), 0o644)
		}, "unknown field"},
		"a huge model.json": {func(dir string, doc *modelJSON) {
			doc.Name = "leave the file"
			os.WriteFile(filepath.Join(dir, modelFile), bytes.Repeat([]byte(" "), maxModelJSON+1), 0o644)
		}, "larger than"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			n, report := change(t, c.alter)
			if n != len(gearSets)-1 {
				t.Errorf("%d characters loaded, want the %d that were not changed", n, len(gearSets)-1)
			}
			if !strings.Contains(report, "model wayfarer:") || !strings.Contains(report, c.says) {
				t.Errorf("report %q does not name the character and %q", report, c.says)
			}
		})
	}
}

func TestAFolderThatIsNotThere(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none")
	var report bytes.Buffer
	if got := loadModelFiles(missing, false, &report); got != nil || report.Len() != 0 {
		t.Errorf("the usual folder, not there: %d characters, report %q; want silence", len(got), report.String())
	}
	if got := loadModelFiles(missing, true, &report); got != nil || report.Len() == 0 {
		t.Errorf("a folder the player named, not there: want a report")
	}
}

// A character from files may have finer voxels, and keeps its colours as
// painted when it asks to.
func TestAFinerCharacterWithExactColours(t *testing.T) {
	n, _ := change(t, func(dir string, doc *modelJSON) {})
	if n != len(gearSets) {
		t.Fatalf("an unchanged export loaded %d characters", n)
	}
	top := t.TempDir()
	if err := Export(top, io.Discard); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(top, "wayfarer", modelFile)
	data, _ := os.ReadFile(path)
	var doc modelJSON
	json.Unmarshal(data, &doc)
	doc.VoxelsPerBlock, doc.VaryShades = 64, false
	data, _ = json.Marshal(&doc)
	os.WriteFile(path, data, 0o644)
	var report bytes.Buffer
	for _, m := range loadModelFiles(top, true, &report) {
		if m.name != "Wayfarer" {
			continue
		}
		g := m.sculpt.head
		if g.voxel() != 1.0/64 || !g.exact {
			t.Fatalf("voxel %v, exact %v", g.voxel(), g.exact)
		}
		pos, _, _ := g.faces()
		hi := float32(0)
		for i := 1; i < len(pos); i += 3 {
			hi = max(hi, pos[i])
		}
		coarse, _, _ := gearSets[0].sculpt().head.faces()
		was := float32(0)
		for i := 1; i < len(coarse); i += 3 {
			was = max(was, coarse[i])
		}
		if hi != was/2 || hi == 0 {
			t.Errorf("the head reaches %v blocks above its joint; at half the voxel size, want half of %v", hi, was)
		}
		// With exact colours, a lone voxel's open corners are its colour.
		lone := newGrid(1, 1, 1, 0, 0, 0)
		lone.exact = true
		lone.set(0, 0, 0, rgb(201, 101, 51))
		_, _, col := lone.faces()
		if col[0] != 201 || col[1] != 101 || col[2] != 51 {
			t.Errorf("an exact colour was drawn as %v", col[:3])
		}
		return
	}
	t.Fatalf("Wayfarer did not load: %s", report.String())
}

// A character made before the hand was its own part (#193) has no
// hand.vox: its forearm holds the hand, and it still loads and draws as
// it did, the fist cut from the forearm at the wrist.
func TestACharacterWithNoHandPart(t *testing.T) {
	for i := range gearSets {
		s := &gearSets[i]
		c := s.sculpt()
		old := *c
		old.forearm, old.hand = wholeArm(c), nil
		root, err := os.OpenRoot(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		if err := writeModel(root, s.name, s.note, &old); err != nil {
			t.Fatal(err)
		}
		data, _ := root.ReadFile(modelFile)
		if strings.Contains(string(data), `"hand"`) {
			t.Fatalf("%s: a character with no hand part wrote one: %s", s.name, data)
		}
		m, err := readModel(root)
		root.Close()
		if err != nil {
			t.Fatal(err)
		}
		if m.sculpt.hand != nil {
			t.Fatalf("%s: read a hand part that is not there", s.name)
		}
		was, now := c.parts(), m.sculpt.parts()
		for bone := range was {
			if was[bone] == nil {
				continue
			}
			p0, n0, c0 := was[bone].faces()
			p1, n1, c1 := now[bone].faces()
			if !reflect.DeepEqual([3]any{p0, n0, c0}, [3]any{p1, n1, c1}) {
				t.Errorf("%s: bone %d draws other faces from the old files", s.name, bone)
			}
		}
	}
}
