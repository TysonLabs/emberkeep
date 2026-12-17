package strictjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Version checks a data file's "$schema_version" before the file is read,
// and gives it. known are the versions the reader reads. Every reader of a
// data file calls it first, so a file of another version is refused for
// its version, not for a field that version added or dropped, and a
// missing or unknown version always says the same thing:
//
//	no $schema_version: this game reads version 3
//	$schema_version 1: this game reads version 3; the file is older (see docs/tooling.md)
//
// A document that is not a JSON object is left to the reader's own read,
// which says what is wrong with it. The reader adds the file's name.
func Version(b []byte, known ...int) (int, error) {
	var top map[string]json.RawMessage
	if json.Unmarshal(b, &top) != nil {
		return 0, nil
	}
	reads := "this game reads " + versions(known)
	raw, ok := top["$schema_version"]
	if !ok {
		return 0, fmt.Errorf("no $schema_version: %s", reads)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return 0, err
	}
	n, isNumber := v.(json.Number)
	i, err := strconv.Atoi(string(n))
	if !isNumber || err != nil {
		return 0, fmt.Errorf("$schema_version is %s: it is a whole number; %s", raw, reads)
	}
	lo, hi := known[0], known[0]
	for _, k := range known {
		if k == i {
			return i, nil
		}
		lo, hi = min(lo, k), max(hi, k)
	}
	switch {
	case i < lo:
		return 0, fmt.Errorf("$schema_version %d: %s; the file is older (see docs/tooling.md)", i, reads)
	case i > hi:
		return 0, fmt.Errorf("$schema_version %d: %s; the file is newer than this game", i, reads)
	}
	return 0, fmt.Errorf("$schema_version %d: %s", i, reads)
}

// versions says a list of versions: "version 3", "versions 2 and 3".
func versions(known []int) string {
	s := make([]string, len(known))
	for i, k := range known {
		s[i] = strconv.Itoa(k)
	}
	if len(s) == 1 {
		return "version " + s[0]
	}
	return "versions " + strings.Join(s[:len(s)-1], ", ") + " and " + s[len(s)-1]
}
