package codex

import (
	"strings"
	"testing"
	"testing/fstest"
)

// A category's entries may be in files of their own, in the folder with its
// name: a page that is wrong leaves the others.
func TestACategoryMayBeAFolder(t *testing.T) {
	page := func(id string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte(`{"$schema_version": 1, "entries": [{"id": "` + id + `", "name": "` + id + `", "body": "It.", "unlock": {"type": "start"}, "order": 1}]}`)}
	}
	files := fstest.MapFS{
		"c/pets.json":       {Data: []byte(`{"$schema_version": 1, "category": {"id": "pets", "name": "Pets"}}`)},
		"c/pets/cat.json":   page("cat"),
		"c/pets/ant.json":   page("ant"),
		"c/pets/again.json": page("cat"),
		"c/toys/ball.json":  page("ball"),
		"c/pets/own.json":   {Data: []byte(`{"$schema_version": 1, "category": {"id": "own", "name": "Own"}}`)},
	}
	b, errs := Load(files, "c")
	if len(b.Categories) != 1 || len(b.Categories[0].Entries) != 2 || b.Categories[0].Entries[0].ID != "ant" || b.Entry("cat").Category.ID != "pets" {
		t.Errorf("read %+v", b.Categories)
	}
	for _, want := range []string{`c/pets/cat.json: entry "cat": the id is used twice`, `c/toys/ball.json: no file has a category "toys"`, "c/pets/own.json: its category is the folder's"} {
		found := false
		for _, err := range errs {
			found = found || strings.HasPrefix(err.Error(), want)
		}
		if !found {
			t.Errorf("no error %q in %q", want, errs)
		}
	}
}
