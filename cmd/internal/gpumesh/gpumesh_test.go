package gpumesh

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// fakeCard stands in for the graphics card: Upload gives each mesh a
// vertex array and a buffer-name list, and release records what is taken
// off.
type fakeCard struct {
	next     uint32
	released map[*uint32]int // how often each list was freed
}

func useFakeCard(t *testing.T) *fakeCard {
	t.Helper()
	c := &fakeCard{released: map[*uint32]int{}}
	oldUp, oldRel := upload, release
	upload = func(m *rl.Mesh) {
		c.next++
		m.VaoID, m.VboID = c.next, new(uint32)
	}
	release = func(vao uint32, vbo *uint32) { c.released[vbo]++ }
	t.Cleanup(func() { upload, release, owners = oldUp, oldRel, map[*uint32]bool{} })
	return c
}

func triangle() rl.Mesh {
	pos := []float32{0, 0, 0, 1, 0, 0, 0, 1, 0}
	col := []uint8{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255}
	return rl.Mesh{VertexCount: 3, TriangleCount: 1, Vertices: &pos[0], Colors: &col[0]}
}

// Upload leaves the mesh pointing at no Go memory, so nothing a later
// unload sees can hand Go memory to C's free() (#229).
func TestUploadDropsTheGoArrays(t *testing.T) {
	useFakeCard(t)
	m := triangle()
	Upload(&m)
	if m.Vertices != nil || m.Colors != nil || m.Normals != nil || m.Texcoords != nil || m.Indices != nil {
		t.Fatalf("the mesh still points at its arrays: %+v", m)
	}
	if m.VaoID == 0 || m.VboID == nil || Live() != 1 {
		t.Fatalf("not on the card: %+v, %d live", m, Live())
	}
}

// A mesh copied by value and freed through both copies is freed once
// (#229): a second free of the same buffers would be a double free.
func TestACopyFreedTwiceIsFreedOnce(t *testing.T) {
	c := useFakeCard(t)
	m := triangle()
	Upload(&m)
	vbo := m.VboID
	copied := m
	Free(&m)
	Free(&copied)
	Free(&m)
	if c.released[vbo] != 1 {
		t.Fatalf("freed %d times, want once", c.released[vbo])
	}
	if m != (rl.Mesh{}) || copied != (rl.Mesh{}) || Live() != 0 {
		t.Fatalf("not cleared: %+v %+v, %d live", m, copied, Live())
	}
}

// Free of a mesh that was never uploaded, or of an empty one, frees
// nothing: its arrays, if any, are not raylib's to free.
func TestAMeshNeverUploadedFreesNothing(t *testing.T) {
	c := useFakeCard(t)
	m := triangle()
	m.VaoID, m.VboID = 9, new(uint32)
	Free(&m)
	var empty rl.Mesh
	Free(&empty)
	Upload(&empty) // no vertices: nothing goes to the card
	if len(c.released) != 0 || Live() != 0 || empty != (rl.Mesh{}) {
		t.Fatalf("released %v, %d live", c.released, Live())
	}
}

// Every mesh freed at the end leaves nothing on the card, in the order the
// playground frees them at exit: the carved ground, the stage, then the
// characters.
func TestEverythingUploadedIsFreedOnce(t *testing.T) {
	c := useFakeCard(t)
	var all []rl.Mesh
	for range 5 {
		m := triangle()
		Upload(&m)
		all = append(all, m)
	}
	plane := Plane(64, 64)
	if plane.VertexCount != 6 || plane.TriangleCount != 2 || plane.Indices != nil {
		t.Fatalf("plane %+v", plane)
	}
	Free(&plane)
	for i := range all {
		Free(&all[i])
		Free(&all[i])
	}
	if Live() != 0 || len(c.released) != 6 {
		t.Fatalf("%d live, %d freed, want 0 and 6", Live(), len(c.released))
	}
	for vbo, n := range c.released {
		if n != 1 {
			t.Errorf("%p freed %d times", vbo, n)
		}
	}
}

// The programs put meshes on the card and take them off only through this
// package, so the rule above holds everywhere (#229).
func TestOnlyThisPackageCallsRaylibsMeshCalls(t *testing.T) {
	root := filepath.Join("..", "..")
	banned := map[string]bool{"UploadMesh": true, "UnloadMesh": true, "UnloadModel": true, "LoadModelFromMesh": true}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		if filepath.Base(filepath.Dir(p)) == "gpumesh" {
			return nil
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			sel, ok := n.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := sel.X.(*ast.Ident)
			if ok && pkg.Name == "rl" && (banned[sel.Sel.Name] || strings.HasPrefix(sel.Sel.Name, "GenMesh")) {
				t.Errorf("%s calls rl.%s: use package gpumesh", p, sel.Sel.Name)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
