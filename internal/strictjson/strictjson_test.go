package strictjson

import (
	"strings"
	"testing"
)

type inner struct {
	Ms   float64 `json:"ms"`
	Name string  `json:"name,omitempty"`
}

type doc struct {
	Version int              `json:"$schema_version"`
	Hit     float64          `json:"hit_ms"`
	Keys    []inner          `json:"keys"`
	Kinds   map[string]inner `json:"kinds"`
}

func TestAGoodDocumentIsRead(t *testing.T) {
	var d doc
	err := Decode([]byte(`{"$schema_version": 1, "hit_ms": 332, "keys": [{"ms": 0}, {"ms": 5, "name": "x"}], "kinds": {"light": {"ms": 40}}}`), &d)
	if err != nil || d.Hit != 332 || len(d.Keys) != 2 || d.Keys[1].Name != "x" || d.Kinds["light"].Ms != 40 {
		t.Fatalf("%v %+v", err, d)
	}
}

func TestAMistakeIsRefused(t *testing.T) {
	const good = `{"$schema_version": 1, "hit_ms": 332, "keys": [{"ms": 0}], "kinds": {"light": {"ms": 40}}}`
	for _, c := range []struct{ name, file, says string }{
		{"a name twice", strings.Replace(good, `"hit_ms": 332`, `"hit_ms": 332, "hit_ms": 1`, 1), "twice"},
		{"a name twice, deep", strings.Replace(good, `{"ms": 0}`, `{"ms": 0, "ms": 1}`, 1), "twice"},
		{"a wrong case", strings.Replace(good, `"hit_ms"`, `"Hit_ms"`, 1), `unknown field "Hit_ms"`},
		{"a wrong case beside the right one", strings.Replace(good, `"hit_ms": 332`, `"hit_ms": 332, "HIT_MS": 1`, 1), "unknown field"},
		{"a wrong case in a list", strings.Replace(good, `{"ms": 0}`, `{"MS": 0}`, 1), `keys[1]: unknown field "MS"`},
		{"a wrong case in a map", strings.Replace(good, `{"ms": 40}`, `{"ms": 40, "Ms": 1}`, 1), "kinds.light: unknown field"},
		{"an unknown field", strings.Replace(good, `"hit_ms": 332`, `"hit_ms": 332, "speed": 2`, 1), `unknown field "speed"`},
		{"a field left out", strings.Replace(good, `"hit_ms": 332, `, ``, 1), `no "hit_ms"`},
		{"a required field set to null", strings.Replace(good, `"hit_ms": 332`, `"hit_ms": null`, 1), `"hit_ms" is null`},
		{"more after", good + ` {}`, "more after"},
		{"the wrong type", strings.Replace(good, `332`, `"332"`, 1), "cannot unmarshal"},
	} {
		var d doc
		if err := Decode([]byte(c.file), &d); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: got %v, want an error saying %q", c.name, err, c.says)
		}
	}
}

func TestAnArrayHasItsDeclaredLength(t *testing.T) {
	for _, c := range []struct{ file, says string }{
		{`{"pair": [1]}`, "want 2"},
		{`{"pair": [1, 2, 3]}`, "want 2"},
		{`{"pair": [null, 2]}`, "null"},
	} {
		var d struct {
			Pair [2]float64 `json:"pair"`
		}
		if err := Decode([]byte(c.file), &d); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("Decode(%s) = %v, want an error saying %q", c.file, err, c.says)
		}
	}
}
