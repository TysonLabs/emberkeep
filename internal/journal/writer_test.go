package journal

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type numbered struct {
	N    int    `json:"n"`
	Text string `json:"text,omitempty"`
}

func numbers(t *testing.T, path string) (out []int) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for l := range bytes.Lines(b) {
		var v numbered
		if json.Unmarshal(l, &v) == nil {
			out = append(out, v.N)
		}
	}
	return out
}

func TestLinesAreAddedToWhatIsThere(t *testing.T) {
	path := filepath.Join(t.TempDir(), Folder, "x.jsonl")
	for i := range 3 {
		w := Open(path, t.Logf)
		w.Line(numbered{N: i})
		w.Close(5 * time.Second)
		w.Line(numbered{N: 99}) // after the end: counted, no fault
		if w.Lost() != 1 {
			t.Errorf("%d lost", w.Lost())
		}
		// The game stopped in the middle of a line.
		f, _ := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
		f.WriteString(`{"n":7`)
		f.Close()
	}
	if got := numbers(t, path); len(got) != 3 || got[0] != 0 || got[2] != 2 {
		t.Errorf("the whole lines are %v", got)
	}
}

func TestAJournalIsBounded(t *testing.T) {
	const most = 2000
	path := filepath.Join(t.TempDir(), "x.jsonl")
	for range 2 {
		w := open(path, most, t.Logf)
		for i := range 200 {
			w.Line(numbered{N: i, Text: strings.Repeat("a", 50)})
		}
		w.Close(5 * time.Second)
		if w.Lost() > 0 {
			t.Errorf("%d lost", w.Lost())
		}
	}
	for _, p := range []string{path, Older(path)} {
		if s, err := os.Stat(p); err != nil || s.Size() > most {
			t.Errorf("%s: %v, %v", p, s, err)
		}
	}
	if got := numbers(t, path); got[len(got)-1] != 199 {
		t.Errorf("the last line is %d", got[len(got)-1])
	}
	if files, _ := os.ReadDir(filepath.Dir(path)); len(files) != 2 {
		t.Errorf("%d files", len(files))
	}
}

// A disk that does not answer holds nobody up.
func TestNobodyWaitsForTheDisk(t *testing.T) {
	w := &Writer{jobs: make(chan job, 3), pictures: make(chan struct{}, 1), done: make(chan struct{})}
	small := image.NewRGBA(image.Rect(0, 0, 1, 1))
	from := time.Now()
	for i := range 10 {
		w.Line(numbered{N: i})
	}
	w.Picture("mark-20261225-120000.001.jpg", small)
	w.Close(50 * time.Millisecond)
	if took := time.Since(from); took > 3*time.Second {
		t.Errorf("it took %v", took)
	}
	if w.Lost() != 8 {
		t.Errorf("%d lost, want 8", w.Lost())
	}
	if len(w.pictures) != 0 {
		t.Error("a picture not taken keeps its place")
	}
}

func TestADiskThatRefusesIsToldOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	said := 0
	w := Open(filepath.Join(file, "x.jsonl"), func(string, ...any) { said++ })
	for i := range 5 {
		w.Line(numbered{N: i})
	}
	w.Close(5 * time.Second)
	if said != 1 || w.Lost() != 5 {
		t.Errorf("said %d times, %d lost", said, w.Lost())
	}
}

func TestPicturesAreSmallAndTheOldestGo(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"mark-20261225-120000.001.jpg", "mark-20261225-120000.002.jpg", "mark-20261225-120000.003.jpg", "mark-0-family.jpg"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := prune(dir, 2); err != nil {
		t.Fatal(err)
	}
	if left, _ := filepath.Glob(filepath.Join(dir, "*.jpg")); len(left) != 3 || filepath.Base(left[0]) != "mark-0-family.jpg" || filepath.Base(left[1]) != "mark-20261225-120000.002.jpg" {
		t.Errorf("left: %v", left)
	}
	w := Open(filepath.Join(dir, "x.jsonl"), t.Logf)
	w.Picture("mark-4.jpg", image.NewRGBA(image.Rect(0, 0, 3200, 1800)))
	w.Picture("../mark-5.jpg", image.NewRGBA(image.Rect(0, 0, 1, 1)))
	w.Close(10 * time.Second)
	f, err := os.Open(filepath.Join(dir, "mark-4.jpg"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if c, err := jpeg.DecodeConfig(f); err != nil || c.Width != pictureWide || c.Height != 900 {
		t.Errorf("the picture is %+v, %v", c, err)
	}
	if w.Lost() != 1 {
		t.Error("a name with a folder in it was taken")
	}
}

func TestANilWriterKeepsNothing(t *testing.T) {
	var w *Writer
	w.Line(1)
	w.Picture("x", nil)
	w.Close(time.Second)
	if w.Lost() != 0 {
		t.Error("nil lost something")
	}
}

func TestPictureRenameFailureLeavesNoTemporaryFile(t *testing.T) {
	dir := t.TempDir()
	name := PictureName(MarkID(time.Now()))
	if err := os.Mkdir(filepath.Join(dir, name), 0700); err != nil {
		t.Fatal(err)
	}
	w := Writer{path: filepath.Join(dir, MarksFile)}
	if err := w.keep(name, image.NewRGBA(image.Rect(0, 0, 2, 2))); err == nil {
		t.Fatal("rename succeeded")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatal(entries)
	}
}

func TestPruningContinuesPastALockedPicture(t *testing.T) {
	var removed []string
	err := prunePictures([]string{"locked", "older", "newer"}, 2, func(path string) error {
		if path == "locked" {
			return os.ErrPermission
		}
		removed = append(removed, path)
		return nil
	})
	if err == nil || len(removed) != 1 || removed[0] != "older" {
		t.Fatalf("removed %v, error %v", removed, err)
	}
}
