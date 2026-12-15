package update

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestMovingTheGameToAnotherFolder(t *testing.T) {
	root := t.TempDir()
	st := Store{Dir: filepath.Join(root, "Emberkeep")}
	for _, v := range []string{"0.1.0", "0.2.0"} {
		if err := put(t, st, v); err != nil {
			t.Fatal(err)
		}
	}
	st.MarkRan("0.2.0")
	// Things in the old folder that are not the launcher's.
	keep := []string{
		filepath.Join(st.Dir, "player.key"),
		filepath.Join(st.Dir, "world", "world.emberkeep"),
		filepath.Join(st.versionDir("0.2.0"), "notes.txt"),
	}
	for _, p := range keep {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("mine"), 0o600)
	}
	size := st.Size()
	if size != 2*int64(len(game)) {
		t.Fatalf("the game takes %d bytes", size)
	}

	// Places it cannot go.
	for name, dir := range map[string]string{
		"a path that is not whole":   "games",
		"where it is":                st.Dir,
		"where it is, said longer":   filepath.Join(st.Dir, "world", ".."),
		"inside its versions":        filepath.Join(st.Dir, "versions", "x"),
		"inside its launcher":        filepath.Join(st.Dir, "launcher"),
		"under a file, not a folder": filepath.Join(keep[0], "games"),
	} {
		if _, err := st.MoveTo(dir); !errors.Is(err, ErrPlace) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if st.Current() != "0.2.0" {
		t.Fatal("a move that was refused changed the store")
	}

	// A folder with a file of the player's in it already.
	dir := filepath.Join(root, "Games", "Emberkeep")
	theirs := filepath.Join(dir, "readme.txt")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(theirs, []byte("theirs"), 0o644)
	os.WriteFile(filepath.Join(dir, "rejected"), []byte("0.0.1\n"), 0o644) // of a store that was here once
	to, err := st.MoveTo(dir)
	if err != nil {
		t.Fatal(err)
	}
	if to.Current() != "0.2.0" || to.Previous() != "0.1.0" || to.Rejected() != "" || !to.Ran("0.2.0") || to.Size() != size {
		t.Errorf("the new place: in use %s, before %s, rejected %q, ran %v, %d bytes", to.Current(), to.Previous(), to.Rejected(), to.Ran("0.2.0"), to.Size())
	}
	path, ok := to.Path("emberkeep-darwin-arm64")
	if data, _ := os.ReadFile(path); !ok || string(data) != game {
		t.Error("the game at the new place is not the game")
	}
	// Windows has no mark for a file that can be run.
	if info, _ := os.Stat(path); runtime.GOOS != "windows" && info.Mode().Perm()&0o100 == 0 {
		t.Error("the game at the new place cannot be run")
	}
	// The old place is whole until it is left.
	if st.Current() != "0.2.0" || st.Size() != size {
		t.Error("the old place changed before it was left")
	}
	if n := st.Leave(); n != 5 { // two games, the mark, current and previous
		t.Errorf("leaving removed %d files", n)
	}
	if st.Current() != "" || st.Size() != 0 {
		t.Error("the old place still has a game")
	}
	for _, p := range append(keep, theirs) {
		if data, err := os.ReadFile(p); err != nil || (string(data) != "mine" && string(data) != "theirs") {
			t.Errorf("%s is gone or changed", p)
		}
	}
	if _, err := os.Stat(st.versionDir("0.1.0")); err == nil {
		t.Error("an emptied version folder is still there")
	}
	// Moving to the same place twice is no harm, and moving back works.
	if _, err := to.MoveTo(st.Dir); err != nil {
		t.Fatal(err)
	}
	if st.Current() != "0.2.0" || st.Size() != size {
		t.Error("the game did not come back")
	}
}

func TestAMoveWithoutRoomOrThatFailsLeavesNothingBehind(t *testing.T) {
	root := t.TempDir()
	st := Store{Dir: filepath.Join(root, "Emberkeep")}
	if err := put(t, st, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	old := free
	defer func() { free = old }()
	free = func(string) (uint64, error) { return SpaceMargin, nil }
	dir := filepath.Join(root, "Small")
	if _, err := st.MoveTo(dir); !errors.Is(err, ErrSpace) {
		t.Fatalf("with no room: %v", err)
	}
	free = old
	// A game file that cannot be read stops the move, and what was copied
	// is taken away.
	if err := put(t, st, "0.2.0"); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(st.versionDir("0.2.0"), "emberkeep-darwin-arm64")
	os.Chmod(bad, 0)
	defer os.Chmod(bad, 0o755)
	if os.Getuid() == 0 || runtime.GOOS == "windows" {
		t.Skip("here a file cannot be made unreadable this way")
	}
	dir = filepath.Join(root, "Other")
	if _, err := st.MoveTo(dir); err == nil {
		t.Fatal("a move with a file that cannot be read ended well")
	}
	if (Store{Dir: dir}).Current() != "" || (Store{Dir: dir}).Size() != 0 {
		t.Error("a failed move left a game at the new place")
	}
	if _, err := os.Stat(filepath.Join(dir, "versions")); err == nil {
		t.Error("a failed move left folders at the new place")
	}
	if st.Current() != "0.2.0" {
		t.Error("a failed move changed the old place")
	}
}

func TestTheSameFolderUnderAnotherNameIsNotMovedTo(t *testing.T) {
	root := t.TempDir()
	st := Store{Dir: filepath.Join(root, "Emberkeep")}
	if err := put(t, st, "0.2.0"); err != nil {
		t.Fatal(err)
	}
	// A link to the folder is the folder.
	link := filepath.Join(root, "Link")
	if err := os.Symlink(st.Dir, link); err == nil {
		if _, err := st.MoveTo(link); !errors.Is(err, ErrPlace) {
			t.Errorf("to a link to itself: %v", err)
		}
	}
	// So is its name in other letters, on a disk that does not tell them apart.
	loud := filepath.Join(root, "EMBERKEEP")
	if _, err := os.Stat(loud); err == nil {
		if _, err := st.MoveTo(loud); !errors.Is(err, ErrPlace) {
			t.Errorf("to itself in capitals: %v", err)
		}
		if _, err := st.MoveTo(filepath.Join(loud, "VERSIONS", "x")); !errors.Is(err, ErrPlace) {
			t.Errorf("inside its versions in capitals: %v", err)
		}
	}
	if path, ok := st.Path("emberkeep-darwin-arm64"); !ok || st.Current() != "0.2.0" {
		t.Errorf("the game is gone: %s", path)
	}
}
