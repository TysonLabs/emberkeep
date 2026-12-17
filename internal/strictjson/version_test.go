package strictjson

import (
	"strings"
	"testing"
)

func TestVersionIsCheckedFirst(t *testing.T) {
	for _, c := range []struct {
		file  string
		known []int
		want  int
		says  string
	}{
		{`{"$schema_version": 3, "x": 1}`, []int{3}, 3, ""},
		{`{"$schema_version": 2}`, []int{2, 3}, 2, ""},
		{`{"x": 1}`, []int{3}, 0, "no $schema_version: this game reads version 3"},
		{`{"$schema_version": 1}`, []int{3}, 0, "$schema_version 1: this game reads version 3; the file is older (see docs/tooling.md)"},
		{`{"$schema_version": 9}`, []int{2, 3}, 0, "$schema_version 9: this game reads versions 2 and 3; the file is newer than this game"},
		{`{"$schema_version": 2}`, []int{1, 3, 4}, 0, "$schema_version 2: this game reads versions 1, 3 and 4"},
		{`{"$schema_version": "3"}`, []int{3}, 0, `$schema_version is "3": it is a whole number; this game reads version 3`},
		{`{"$schema_version": 3.5}`, []int{3}, 0, `$schema_version is 3.5: it is a whole number`},
		{`{"$schema_version": null}`, []int{3}, 0, `$schema_version is null`},
		// Not an object: the reader's own read says what is wrong.
		{`{"$schema_version": 3,`, []int{3}, 0, ""},
		{`[1]`, []int{3}, 0, ""},
	} {
		got, err := Version([]byte(c.file), c.known...)
		if c.says == "" {
			if err != nil || got != c.want {
				t.Errorf("Version(%s) = %d, %v; want %d, nil", c.file, got, err, c.want)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("Version(%s) = %v; want an error saying %q", c.file, err, c.says)
		}
	}
}
