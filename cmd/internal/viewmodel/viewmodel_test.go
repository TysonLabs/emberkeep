package viewmodel

import (
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
)

func TestTheBuiltInFileReadsAndWritesBackTheSame(t *testing.T) {
	b, err := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Read("viewmodel.json", b)
	if err != nil {
		t.Fatal(err)
	}
	again, err := Read("viewmodel.json", Write(s))
	if err != nil || again != s {
		t.Errorf("written and read again: %+v, %v", again, err)
	}
	if s.Side(false) != &s.Right || s.Side(true) != &s.Left {
		t.Error("Side gives the wrong arm")
	}
}

func TestAWrongFileIsRefused(t *testing.T) {
	b, _ := data.Viewmodel.ReadFile("viewmodel/viewmodel.json")
	good := string(b)
	for _, c := range []struct{ name, from, to, says string }{
		{"another version", `"$schema_version": 1`, `"$schema_version": 2`, "version 1"},
		{"a scale too small", `"scale": 0.5`, `"scale": 0.1`, "right.scale is 0.1"},
		{"a turn too far", `"yaw": -54`, `"yaw": -200`, "left.yaw is -200"},
		{"an unknown field", `"forward": 0.64,`, `"forward": 0.64, "fov": 90,`, "fov"},
		{"a missing field", `"forward": 0.64,`, ``, "forward"},
	} {
		f := strings.Replace(good, c.from, c.to, 1)
		if f == good {
			t.Fatalf("%s: the change did not apply", c.name)
		}
		if _, err := Read("viewmodel.json", []byte(f)); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}
