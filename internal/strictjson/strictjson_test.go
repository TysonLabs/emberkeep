package strictjson

import (
	"errors"
	"fmt"
	"slices"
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

// Every field left out is named at once, in the order of the type's
// fields, so a file is fixed in one pass (#221). A field inside one that
// is left out is not named again.
func TestEveryFieldLeftOutIsNamed(t *testing.T) {
	type light struct {
		Ms   float64 `json:"ms"`
		Hold float64 `json:"hold_ms"`
	}
	type file struct {
		Version int              `json:"$schema_version"`
		Kinds   map[string]light `json:"kinds"`
		Lights  light            `json:"lights"`
		Shape   light            `json:"shape"`
		Hit     float64          `json:"hit_ms"`
	}
	var f file
	err := Decode([]byte(`{"$schema_version": 3, "kinds": {"stone": {"ms": 1}, "heavy": {}}, "shape": {"hold_ms": 2}}`), &f)
	var m *MissingError
	if !errors.As(err, &m) {
		t.Fatalf("got %v, want a MissingError", err)
	}
	want := strings.Join([]string{
		`no "lights"`,
		`no "hit_ms"`,
		`kinds.heavy: no "ms"`,
		`kinds.heavy: no "hold_ms"`,
		`kinds.stone: no "hold_ms"`,
		`shape: no "ms"`,
	}, "\n")
	if err.Error() != want {
		t.Errorf("got\n%s\nwant\n%s", err, want)
	}
}

// Another mistake is said alone, as before: a misspelling is the likely
// cause of a field left out.
func TestAnotherMistakeComesBeforeTheFieldsLeftOut(t *testing.T) {
	var d doc
	err := Decode([]byte(`{"$schema_version": 1, "Hit_ms": 332, "kinds": {"light": {}}}`), &d)
	if err == nil || err.Error() != `unknown field "Hit_ms"` {
		t.Errorf("got %v, want only the unknown field", err)
	}
	err = Decode([]byte(`{"$schema_version": 1, "hit_ms": null}`), &d)
	if err == nil || err.Error() != `"hit_ms" is null` {
		t.Errorf("got %v, want only the null", err)
	}
}

// A type mistake is said alone too. Missing fields do not make
// encoding/json fail, so Decode must still ask it to check the rest of
// the document before returning the MissingError.
func TestATypeMistakeComesBeforeTheFieldsLeftOut(t *testing.T) {
	var d doc
	err := Decode([]byte(`{"$schema_version": 1, "hit_ms": "soon", "keys": []}`), &d)
	if err == nil || !strings.Contains(err.Error(), "cannot unmarshal string") || strings.Contains(err.Error(), `no "kinds"`) {
		t.Errorf("got %v, want only the type error", err)
	}
}

// More than one unknown name still gives one error, but always the same
// one: output from a strict reader must not depend on map iteration.
func TestUnknownFieldsAreReportedDeterministically(t *testing.T) {
	const file = `{"$schema_version": 1, "hit_ms": 332, "keys": [], "kinds": {}, "zzz": 1, "aaa": 2}`
	for range 100 {
		var d doc
		if err := Decode([]byte(file), &d); err == nil || err.Error() != `unknown field "aaa"` {
			t.Fatalf("got %v, want the first unknown field by name", err)
		}
	}
}

// Lines puts the file's name, which a reader adds to the first line, on
// each line of a MissingError, and leaves other errors as they are.
func TestLinesNameTheFileOnEachLine(t *testing.T) {
	var d doc
	err := fmt.Errorf("effects/impact.json: %w", Decode([]byte(`{"$schema_version": 1, "keys": [{}]}`), &d))
	got := Lines(err)
	want := []string{
		`effects/impact.json: no "hit_ms"`,
		`effects/impact.json: no "kinds"`,
		`effects/impact.json: keys[1]: no "ms"`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	other := errors.New("a: b\nc")
	if got := Lines(other); !slices.Equal(got, []string{"a: b", "c"}) {
		t.Errorf("got %q for another error", got)
	}
}

// An embedded struct's fields are read as the outer one's, as
// encoding/json reads them, and checked the same (#325: the end dungeon
// is a dungeon and more).
func TestAnEmbeddedStructsFieldsAreTheOuterOnes(t *testing.T) {
	type inner struct {
		A int `json:"a"`
		B int `json:"b,omitempty"`
	}
	type outer struct {
		inner
		C int `json:"c"`
	}
	var o outer
	if err := Decode([]byte(`{"a": 1, "c": 3}`), &o); err != nil || o.A != 1 || o.C != 3 {
		t.Errorf("%+v %v", o, err)
	}
	var m *MissingError
	if err := Decode([]byte(`{"c": 3}`), &o); !errors.As(err, &m) || len(m.Fields) != 1 || m.Fields[0].Name != "a" {
		t.Errorf("a missing embedded field: %v", err)
	}
	if err := Decode([]byte(`{"a": 1, "c": 3, "d": 4}`), &o); err == nil || !strings.Contains(err.Error(), `unknown field "d"`) {
		t.Errorf("an unknown field: %v", err)
	}
}
