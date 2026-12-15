package update

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// put installs the game of a version from a release made for the test.
func put(t *testing.T, st Store, version string) error {
	t.Helper()
	f := File{Name: FileName(Client, "darwin", "arm64"), Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len(game)), SHA256: hashOf(game)}
	m := &Manifest{Version: version, Files: []File{f}}
	src := Source{Base: "https://release.invalid", Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(game)), Header: make(http.Header)}, nil
	})}}
	_, err := st.Install(context.Background(), src, m, f, nil)
	return err
}

func versionsOn(t *testing.T, st Store) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(st.Dir, "versions"))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestTheVersionBeforeIsKeptAndOlderOnesGo(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if st.Prune() != nil || st.Previous() != "" {
		t.Fatal("an empty store has something to remove or go back to")
	}
	for _, v := range []string{"0.1.0", "0.2.0", "0.10.0"} {
		if err := put(t, st, v); err != nil {
			t.Fatal(err)
		}
	}
	if st.Current() != "0.10.0" || st.Previous() != "0.2.0" {
		t.Fatalf("in use %s, before it %s", st.Current(), st.Previous())
	}
	// Things in the versions folder that are not the launcher's stay.
	other := filepath.Join(st.Dir, "versions", "notes")
	inside := filepath.Join(st.versionDir("0.1.0"), "mods")
	foreign := filepath.Join(st.versionDir("0.1.0"), "notes.txt")
	active := filepath.Join(st.versionDir("0.1.0"), ".download-active")
	newer := st.versionDir("0.11.0") // a newer version, half put in
	for _, d := range []string{other, inside, newer} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range []string{foreign, active} {
		if err := os.WriteFile(p, []byte("not the launcher's"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := st.Prune(); len(got) != 0 {
		// 0.1.0 has a folder inside it that is not the launcher's.
		t.Errorf("removed %v", got)
	}
	if _, err := os.Stat(filepath.Join(st.versionDir("0.1.0"), "emberkeep-darwin-arm64")); err == nil {
		t.Error("the game of the old version is still there")
	}
	for _, p := range []string{foreign, active} {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s was removed: %v", filepath.Base(p), err)
		}
	}
	os.Remove(inside)
	if got := st.Prune(); len(got) != 0 {
		t.Errorf("removed %v", got)
	}
	os.Remove(foreign)
	os.Remove(active)
	if got := st.Prune(); !reflect.DeepEqual(got, []string{"0.1.0"}) {
		t.Errorf("after removing things that were not the launcher's, removed %v", got)
	}
	if got := versionsOn(t, st); !reflect.DeepEqual(got, []string{"0.10.0", "0.11.0", "0.2.0", "notes"}) {
		t.Errorf("left on disk: %v", got)
	}
	if _, ok := st.Path("emberkeep-darwin-arm64"); !ok || st.Previous() != "0.2.0" {
		t.Error("the game in use, or the one before, is gone")
	}
	if got := st.Prune(); got != nil {
		t.Errorf("a second time removed %v", got)
	}
}

func TestAVersionThatDoesNotStart(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if err := put(t, st, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	// With nothing before it there is nothing to go back to.
	if _, err := st.Reject("0.1.0"); !errors.Is(err, ErrNoPrevious) {
		t.Fatalf("rejecting the only version: %v", err)
	}
	if err := put(t, st, "0.2.0"); err != nil {
		t.Fatal(err)
	}
	// Only the version in use is rejected.
	for _, v := range []string{"0.1.0", "", "9.9.9"} {
		if _, err := st.Reject(v); !errors.Is(err, ErrNoPrevious) {
			t.Errorf("rejecting %q: %v", v, err)
		}
	}
	if st.Ran("0.2.0") || st.MarkRan("0.2.0") != nil || !st.Ran("0.2.0") || st.Ran("0.1.0") {
		t.Error("what has run is not noted rightly")
	}
	if st.MarkRan("0.3.0") == nil || st.MarkRan("../x") == nil || st.Ran("../x") {
		t.Error("a version that is not there has run")
	}
	if _, err := st.Reject("0.2.0"); !errors.Is(err, ErrRan) || st.Current() != "0.2.0" || st.Rejected() != "" {
		t.Fatalf("rejecting a version that has run: %v, in use %s, rejected %q", err, st.Current(), st.Rejected())
	}
	os.Remove(filepath.Join(st.versionDir("0.2.0"), ranName)) // the remaining test is of an unproven version
	back, err := st.Reject("0.2.0")
	if err != nil || back != "0.1.0" || st.Current() != "0.1.0" || st.Rejected() != "0.2.0" || st.Previous() != "" {
		t.Fatalf("went back to %q (%v): in use %s, rejected %s, before %q", back, err, st.Current(), st.Rejected(), st.Previous())
	}
	// It is not put in again, and it is not removed: it may be tried again.
	if err := put(t, st, "0.2.0"); !errors.Is(err, ErrRejected) {
		t.Errorf("installing the rejected version: %v", err)
	}
	if got := st.Prune(); got != nil || !st.has("0.2.0") {
		t.Errorf("pruning removed %v", got)
	}
	// Forgiven, it goes in. Forgiving twice is no error.
	if st.Forgive() != nil || st.Forgive() != nil || st.Rejected() != "" {
		t.Fatal("the version was not forgiven")
	}
	if err := put(t, st, "0.2.0"); err != nil || st.Current() != "0.2.0" || st.Previous() != "0.1.0" {
		t.Fatalf("after forgiving: %v, in use %s, before %s", err, st.Current(), st.Previous())
	}
	// A newer version ends the matter by itself.
	if _, err := st.Reject("0.2.0"); err != nil {
		t.Fatal(err)
	}
	if err := put(t, st, "0.3.0"); err != nil || st.Rejected() != "" || st.Previous() != "0.1.0" {
		t.Errorf("a newer version: %v, rejected %q, before %s", err, st.Rejected(), st.Previous())
	}
}

func TestWhatAStoppedLauncherLeftIsClearedAway(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if st.Tidy(time.Now()) != 0 {
		t.Fatal("an empty store had something to clear")
	}
	if err := put(t, st, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	long := now.Add(-2 * StrayAge)
	make := func(path string, when time.Time) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, when, when); err != nil {
			t.Fatal(err)
		}
		return path
	}
	gone := []string{
		make(filepath.Join(st.versionDir("0.1.0"), ".download-123"), long),
		make(filepath.Join(st.Dir, ".current-9"), long),
		make(filepath.Join(st.Dir, ".note-9"), long),
	}
	kept := []string{
		make(filepath.Join(st.versionDir("0.1.0"), ".download-now"), now), // another launcher's, at work
		make(filepath.Join(st.Dir, "launcher.json"), long),
		make(filepath.Join(st.Dir, "player.key"), long),
		make(filepath.Join(st.Dir, "world", ".download-1"), long), // not the launcher's folder
		make(filepath.Join(st.Dir, "versions", "notes", ".download-1"), long),
		filepath.Join(st.versionDir("0.1.0"), "emberkeep-darwin-arm64"),
		filepath.Join(st.Dir, "current"),
	}
	fetched := make(filepath.Join(st.Dir, "launcher", "0.2.0", FileName(Launcher, "darwin", "arm64")), long)
	foreign := make(filepath.Join(st.Dir, "launcher", "0.2.0", "notes.txt"), long)
	os.Chtimes(filepath.Dir(fetched), long, long)
	os.Chtimes(filepath.Join(st.Dir, "launcher"), long, long)
	if n := st.Tidy(now); n != 4 {
		t.Errorf("cleared %d things", n)
	}
	for _, p := range append(gone, fetched, filepath.Join(st.Dir, "launcher")) {
		if p == filepath.Join(st.Dir, "launcher") {
			continue // a file that is not the launcher's keeps the folder here
		}
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s is still there", p)
		}
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Errorf("a file that is not the launcher's is gone: %v", err)
	}
	for _, p := range kept {
		if _, err := os.Stat(p); err != nil {
			t.Errorf("%s is gone", p)
		}
	}
	// A newer launcher that is being fetched now is left.
	make(filepath.Join(st.Dir, "launcher", "0.3.0", ".download-7"), now)
	if n := st.Tidy(now); n != 0 {
		t.Errorf("cleared %d things of a launcher at work", n)
	}
}
