package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTheCommand(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"list", "troll"}, &out); err != nil || !strings.Contains(out.String(), "crystal_troll (troll)") {
		t.Errorf("list gave %v:\n%s", err, &out)
	}
	out.Reset()
	// make gives all the words as one.
	if err := run([]string{"-print", "troll level=4 weapon=bow"}, &out); err != nil || !strings.Contains(out.String(), `"level": 4`) {
		t.Errorf("-print gave %v:\n%s", err, &out)
	}
	if err := run([]string{"list", "trol1"}, &out); err == nil || !strings.Contains(err.Error(), "troll") {
		t.Errorf("a wrong word gave %v", err)
	}
}
