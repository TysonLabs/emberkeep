package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestTheListOfWorldsReadFromAFile(t *testing.T) {
	if got := tidyWorlds(nil); !reflect.DeepEqual(got, []world{{firstWorld, firstName}}) {
		t.Errorf("with no list: %v", got)
	}
	long := strings.Repeat("n", 80)
	got := tidyWorlds([]world{
		{"w2", " The moon "}, {"main", "Home"}, {"w2", "again"}, {"../x", "bad"}, {"w0", "bad"}, {"w12345", "bad"},
		{"w7", ""}, {"w3", long}, {"w4", "a"}, {"w5", "b"}, {"w6", "over the top"},
	})
	want := []world{{"main", "Home"}, {"w2", "The moon"}, {"w7", "World 7"}, {"w3", long[:nameMax]}, {"w4", "a"}, {"w5", "b"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("a list from a file:\n got %v\nwant %v", got, want)
	}
	if chosenWorld(got, "w7") != "w7" || chosenWorld(got, "w9") != firstWorld || chosenWorld(got, "") != firstWorld {
		t.Error("the chosen world")
	}
	dir := t.TempDir()
	if worldHome(dir, firstWorld) != dir || worldHome(dir, "w3") != filepath.Join(dir, "worlds", "w3") || worldHome(dir, "../../etc") != dir {
		t.Error("where a world is kept")
	}
	// Settings with a list are read back as written.
	set := settings{Name: "Ann", Worlds: want, World: "w3"}
	if err := set.save(dir); err != nil {
		t.Fatal(err)
	}
	if back := loadSettings(dir); !reflect.DeepEqual(back.Worlds, want) || back.World != "w3" {
		t.Errorf("read back: %v, chosen %q", back.Worlds, back.World)
	}
	// Settings from before there was a list: the first world only.
	os.WriteFile(filepath.Join(dir, settingsFile), []byte(`{"name":"Ann"}`), 0o644)
	if back := loadSettings(dir); len(back.Worlds) != 1 || back.World != firstWorld {
		t.Errorf("old settings: %v, chosen %q", back.Worlds, back.World)
	}
}

func TestTheListOfWorldsReservesANewFolder(t *testing.T) {
	// Two launchers with the same stale list cannot allocate the same
	// folder: making the first world reserves its id before settings save.
	list := []world{{firstWorld, firstName}}
	shared := t.TempDir()
	firstList, first, err := addWorld(shared, list, "Moon")
	if err != nil || first.ID != "w1" || len(firstList) != 2 {
		t.Fatalf("first new world: list %v, world %v, error %v", firstList, first, err)
	}
	secondList, second, err := addWorld(shared, list, "Mars")
	if err != nil || second.ID != "w2" || len(secondList) != 2 {
		t.Errorf("second launcher reused the first new world's folder: list %v, world %v, error %v", secondList, second, err)
	}
}

func TestTheListOfWorldsDoesNotMistakeOurServerForAnother(t *testing.T) {
	u := &ui{
		worlds: []world{{firstWorld, firstName}, {"w1", "Moon"}},
		world:  firstWorld,
		backOf: "w1",
		srv:    &proc{},
		info:   &served{listening: true},
		// This is the cached result the real port probe gets from our server.
		askedAt:   time.Now(),
		askedBusy: true,
	}
	if why := u.worldBusy(); why != "" {
		t.Errorf("the other world's restore was refused because our server owns the port: %s", why)
	}
	u.backOf = firstWorld
	if why := u.worldBusy(); why != "Stop your server first." {
		t.Errorf("the open world's restore was allowed: %q", why)
	}
}

func TestMakingNamingChoosingAndRemovingWorlds(t *testing.T) {
	port(t, false)
	t.Setenv(actEnv, "server")
	u := readyUI(t, true)
	if len(u.worlds) != 1 || u.world != firstWorld || u.home() != u.dir {
		t.Fatalf("at first: %v, chosen %q", u.worlds, u.world)
	}
	// A new world is the one chosen, and has a folder of its own.
	u.renaming, u.wname.text = false, "  The moon  "
	u.show(atWorldName)
	u.nameWorld()
	if len(u.worlds) != 2 || u.world != "w1" || u.named("w1") != "The moon" || u.at != atWorlds || u.msgBad {
		t.Fatalf("a new world: %v, chosen %q, %q", u.worlds, u.world, u.msg)
	}
	if u.home() != filepath.Join(u.dir, "worlds", "w1") {
		t.Errorf("its folder is %s", u.home())
	}
	if back := loadSettings(u.dir); back.World != "w1" || len(back.Worlds) != 2 {
		t.Errorf("the settings: %v, %q", back.Worlds, back.World)
	}
	// A name that is none makes nothing.
	u.renaming, u.wname.text = false, "   "
	if u.nameWorld(); len(u.worlds) != 2 || !u.msgBad {
		t.Errorf("a world with no name: %v", u.worlds)
	}
	// Hosting opens the chosen world, in its own folder, and its copies
	// are its own.
	u.host(u.hostPass.text)
	if u.srv == nil {
		t.Fatalf("the server was not started: %q", u.msg)
	}
	// With a world open, another is not chosen, made or removed.
	u.chooseWorld(firstWorld)
	u.renaming, u.wname.text = false, "Another"
	u.nameWorld()
	u.dropWorld()
	if u.world != "w1" || len(u.worlds) != 2 {
		t.Errorf("with a world open: %v, chosen %q", u.worlds, u.world)
	}
	// It can be renamed all the same.
	u.renaming, u.wname.text = true, "Luna"
	if u.nameWorld(); u.named("w1") != "Luna" {
		t.Errorf("renamed to %q: %q", u.named("w1"), u.msg)
	}
	u.stopServer()
	ended, err := os.ReadFile(filepath.Join(u.dir, "worlds", "w1", "world", "ended"))
	if err != nil || !strings.HasPrefix(string(ended), "-dir "+filepath.Join(u.dir, "worlds", "w1", "world")+" ") {
		t.Errorf("the server was started with %q, %v", ended, err)
	}
	if _, err := os.Stat(filepath.Join(u.dir, "world")); err == nil {
		t.Error("the first world's folder was made for another world's server")
	}

	// Copies are per world.
	moon := filepath.Join(u.dir, "worlds", "w1", "world", "world.emberkeep")
	home := filepath.Join(u.dir, "world", "world.emberkeep")
	os.MkdirAll(filepath.Dir(home), 0o755)
	os.WriteFile(moon, []byte("the moon"), 0o600)
	os.WriteFile(home, []byte("home"), 0o600)
	u.at = atWorlds
	u.showBackups("w1")
	u.backUpNow()
	if got := backups(worldHome(u.dir, "w1")); len(got) != 1 || len(backups(u.dir)) != 0 || !strings.Contains(u.msg, "Luna") {
		t.Fatalf("a copy of the moon: %v, %q", got, u.msg)
	}
	os.WriteFile(moon, []byte("the moon, cratered"), 0o600)
	u.restoring = backups(worldHome(u.dir, "w1"))[0]
	u.restore()
	if data, _ := os.ReadFile(moon); string(data) != "the moon" || u.msgBad {
		t.Errorf("the moon is %q: %q", data, u.msg)
	}
	if data, _ := os.ReadFile(home); string(data) != "home" {
		t.Errorf("the first world was changed to %q", data)
	}
	// A world that this launcher has open is not put back; another one is.
	u.chooseWorld(firstWorld)
	u.host(u.hostPass.text)
	u.showBackups(firstWorld)
	if u.worldBusy() == "" {
		t.Error("the open world could be put back")
	}
	u.showBackups("w1")
	if why := u.worldBusy(); why != "" {
		t.Errorf("a world that is not open could not be put back: %s", why)
	}
	u.stopServer()

	// Removing: the first world stays; another goes off the list and its
	// files are kept.
	u.dropWorld()
	if len(u.worlds) != 2 || !u.msgBad {
		t.Errorf("the first world was removed: %v", u.worlds)
	}
	u.chooseWorld("w1")
	u.removing = true
	u.dropWorld()
	if len(u.worlds) != 1 || u.world != firstWorld || u.msgBad || u.removing {
		t.Fatalf("after removing: %v, chosen %q, %q", u.worlds, u.world, u.msg)
	}
	if _, err := os.Stat(filepath.Join(u.dir, "worlds", "w1")); err == nil {
		t.Error("the removed world's folder is still in place")
	}
	kept, _ := filepath.Glob(filepath.Join(u.dir, "worlds", "removed", "w1-*", "world", "world.emberkeep"))
	if len(kept) != 1 {
		t.Fatalf("the removed world's files: %v", kept)
	}
	if data, _ := os.ReadFile(kept[0]); string(data) != "the moon" {
		t.Errorf("the removed world's save is %q", data)
	}
	if back := loadSettings(u.dir); len(back.Worlds) != 1 || back.World != firstWorld {
		t.Errorf("the settings: %v, %q", back.Worlds, back.World)
	}
	// The next new world does not get the removed one's saves, nor a
	// folder that is there already.
	os.MkdirAll(filepath.Join(u.dir, "worlds", "w1"), 0o755) // put back by hand
	u.renaming, u.wname.text = false, "Mars"
	u.nameWorld()
	if u.world != "w2" {
		t.Errorf("the new world took the folder %q", u.world)
	}
	// The list is full at six.
	for i := 0; i < 10; i++ {
		u.renaming, u.wname.text = false, "More"
		u.nameWorld()
	}
	if len(u.worlds) != worldsMax || !u.msgBad {
		t.Errorf("%d worlds: %q", len(u.worlds), u.msg)
	}
}

func TestRemovingAWorldsFolder(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 15, 17, 30, 0, 0, time.UTC)
	for _, id := range []string{firstWorld, "", "../x", "removed"} {
		if _, err := removeWorld(dir, id, at); err == nil {
			t.Errorf("%q was removed", id)
		}
	}
	// A world that was never played has no folder: nothing to move.
	if to, err := removeWorld(dir, "w3", at); to != "" || err != nil {
		t.Errorf("a world with no folder: %q, %v", to, err)
	}
	os.MkdirAll(filepath.Join(dir, "worlds", "w3", "world"), 0o755)
	to, err := removeWorld(dir, "w3", at)
	if err != nil || to != filepath.Join(dir, "worlds", "removed", "w3-20261215-173000") {
		t.Fatalf("removing: %q, %v", to, err)
	}
	// The same world made and removed again in the same second does not
	// write over the first.
	os.MkdirAll(filepath.Join(dir, "worlds", "w3"), 0o755)
	if _, err := removeWorld(dir, "w3", at); err == nil {
		t.Error("a removed world was written over")
	}
}
