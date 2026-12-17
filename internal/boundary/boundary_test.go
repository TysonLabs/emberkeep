package boundary

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const module = "github.com/TysonLabs/emberkeep/"

// moduleDir gives the module's folder.
func moduleDir(t *testing.T) string {
	t.Helper()
	root, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
	if err != nil {
		t.Fatalf("go list -m: %v", err)
	}
	return strings.TrimSpace(string(root))
}

// goList runs go list in the module's folder and gives what it prints.
func goList(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"list"}, args...)...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list %v: %v\n%s", args, err, stderr.String())
	}
	return string(out)
}

// tools gives the patterns of Tools whose folder is there.
func tools(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	for _, p := range Tools {
		_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(strings.TrimSuffix(p, "/..."))))
		switch {
		case err == nil:
			out = append(out, p)
		case !errors.Is(err, fs.ErrNotExist):
			t.Fatal(err)
		}
	}
	return out
}

// TestNoToolImportsTheGame is the boundary: the tools reach only shared
// packages.
func TestNoToolImportsTheGame(t *testing.T) {
	dir := moduleDir(t)
	patterns := tools(t, dir)
	var roots []string
	for _, p := range strings.Fields(goList(t, dir, patterns...)) {
		roots = append(roots, strings.TrimPrefix(p, module))
	}
	if len(roots) == 0 {
		t.Fatal("go list found no tool: the patterns in Tools are wrong")
	}
	imports := map[string][]string{}
	args := append([]string{"-deps", "-f", "{{.ImportPath}}{{range .Imports}} {{.}}{{end}}"}, patterns...)
	for _, line := range strings.Split(goList(t, dir, args...), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || !strings.HasPrefix(f[0], module) {
			continue
		}
		p := strings.TrimPrefix(f[0], module)
		for _, q := range f[1:] {
			if strings.HasPrefix(q, module) {
				imports[p] = append(imports[p], strings.TrimPrefix(q, module))
			}
		}
	}
	if len(imports["cmd/playground"]) == 0 {
		t.Fatalf("go list gave no imports for cmd/playground: %v", imports)
	}
	for _, b := range Check(roots, imports) {
		t.Errorf("%s. A tool imports only shared packages: see docs/tooling.md", b)
	}
}

func TestABreachNamesItsChain(t *testing.T) {
	imports := map[string][]string{
		"cmd/playground":  {"internal/pose", "internal/carve"},
		"internal/carve":  {"internal/world", "internal/client"},
		"internal/client": {"internal/server"},
		"internal/pose":   {"internal/world"},
		"tools/sheets":    {"internal/pose"},
	}
	got := Check([]string{"tools/sheets", "cmd/playground"}, imports)
	want := []Breach{
		{"cmd/playground", "internal/client", Denied["internal/client"], []string{"cmd/playground", "internal/carve", "internal/client"}},
		{"cmd/playground", "internal/server", Denied["internal/server"], []string{"cmd/playground", "internal/carve", "internal/client", "internal/server"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Check = %v\nwant %v", got, want)
	}
	if s := got[1].String(); s != "cmd/playground imports internal/server (the server: the world's game state): cmd/playground -> internal/carve -> internal/client -> internal/server" {
		t.Errorf("String = %q", s)
	}
}
