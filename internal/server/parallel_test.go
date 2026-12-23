package server

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// alone are the tests that must not run beside others: one measures the
// process's CPU, and one changes the finisher for the whole process
// (fluidity.Use). Go runs them before the parallel tests start.
var alone = map[string]bool{"TestMeasureWards": true, "TestTheFinisherIsReadFromData": true,
	"TestABigStampAndItsUndoDoNotStallTheTick": true}

// processWide are calls that change state for the whole test process. A
// test beside one would run with the change (#439: the end-boss sim won
// faster while a test had a stronger finisher in use).
var processWide = map[string]bool{
	"fluidity.Use": true, "carve.Use": true,
	"pose.RelaxedFrom": true, "pose.AimFrom": true, "pose.LeansFrom": true,
	"pose.UseClips": true, "pose.UseBlending": true, "pose.UseVersions": true, "creature.UseClips": true,
	"os.Setenv": true, "os.Unsetenv": true, "os.Chdir": true,
}

// TestEveryTestRunsInParallel holds that each test of this package starts
// with t.Parallel(), so the package's tests run side by side (#439): one
// after another they took about 19 minutes on a Mac. Each test makes its
// own server; nothing in the package is shared between them but the worlds
// main_test.go copies. A function that makes a process-wide change is a
// test that runs alone, never a parallel test or a helper.
func TestEveryTestRunsInParallel(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, name := range files {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Name.Name == "TestMain" {
				continue
			}
			test := fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test")
			if call := processWideCall(fn); call != "" && !(test && alone[fn.Name.Name]) {
				t.Errorf("%s: %s calls %s, which changes the whole process: only a test in alone may", fset.Position(fn.Pos()), fn.Name.Name, call)
			}
			if !test {
				continue
			}
			if par := startsParallel(fn); par == alone[fn.Name.Name] {
				if par {
					t.Errorf("%s: %s runs alone and must not call t.Parallel()", fset.Position(fn.Pos()), fn.Name.Name)
				} else {
					t.Errorf("%s: %s does not start with t.Parallel()", fset.Position(fn.Pos()), fn.Name.Name)
				}
			}
		}
	}
}

// processWideCall gives the first process-wide call in fn, or "".
func processWideCall(fn *ast.FuncDecl) (found string) {
	if fn.Body == nil {
		return ""
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectorExpr)
		if !ok || found != "" {
			return found == ""
		}
		if id, ok := sel.X.(*ast.Ident); ok && processWide[id.Name+"."+sel.Sel.Name] {
			found = id.Name + "." + sel.Sel.Name
		}
		return true
	})
	return found
}

func startsParallel(fn *ast.FuncDecl) bool {
	if fn.Body == nil || len(fn.Body.List) == 0 {
		return false
	}
	st, ok := fn.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return false
	}
	call, ok := st.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && sel.Sel.Name == "Parallel"
}
