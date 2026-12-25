package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/server"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/worldmap"
)

// writeSave saves a new world of a seed in a world's folder.
func writeSave(t *testing.T, home string, seed uint32) {
	t.Helper()
	s, err := server.New(server.Config{Seed: seed, Capacity: 1})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(worldDir(home), 0o755)
	if err := os.WriteFile(filepath.Join(worldDir(home), saveFile), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func quietLog(string, ...any) {}

func TestWorldPicture(t *testing.T) {
	dir := t.TempDir()
	home := worldHome(dir, "w1")
	ask := picAsk{dir: dir, id: "w1", home: home, gen: 3}

	// No save yet: the dusk art.
	if f := lookPicture(ask, quietLog); f.kind != picNone || f.gen != 3 {
		t.Fatalf("a world with no save: %+v", f)
	}

	// A save: its picture is drawn and kept.
	writeSave(t, home, 4242)
	f := lookPicture(ask, quietLog)
	key := pictureKey(worldgen.Fresh(4242, 1))
	kept := picturePath(dir, "w1", key)
	if f.kind != picPicture || f.key != key || f.img == nil {
		t.Fatalf("a world with a save: %+v", f)
	}
	if !bytes.Equal(f.img.Pix, worldmap.Draw(worldgen.Fresh(4242, 1)).Pix) {
		t.Error("the picture is not the land's")
	}
	if _, err := os.Stat(kept); err != nil {
		t.Fatalf("the picture was not kept: %v", err)
	}

	// The same save is not read again, and the same land is not drawn
	// again.
	if g := lookPicture(picAsk{dir: dir, id: "w1", home: home, was: f.save, key: key}, quietLog); g.kind != picSame {
		t.Errorf("an unchanged save: %+v", g)
	}
	if g := lookPicture(picAsk{dir: dir, id: "w1", home: home, key: key}, quietLog); g.kind != picSame || g.save != f.save {
		t.Errorf("a save of the land shown: %+v", g)
	}

	// The next start reads the kept picture; it does not draw it again.
	mark := image.NewRGBA(image.Rect(0, 0, worldmap.Width, worldmap.Height))
	mark.Set(5, 5, color.RGBA{1, 2, 3, 255})
	writePNG(t, kept, mark)
	if g := lookPicture(picAsk{dir: dir, id: "w1", home: home}, quietLog); g.kind != picPicture || !bytes.Equal(g.img.Pix, mark.Pix) {
		t.Error("the kept picture was not used")
	}

	// A new seed: a new picture, and the old one is removed.
	writeSave(t, home, 77)
	g := lookPicture(picAsk{dir: dir, id: "w1", home: home, was: f.save, key: key}, quietLog)
	if g.kind != picPicture || g.key != pictureKey(worldgen.Fresh(77, 1)) {
		t.Fatalf("a new seed: %+v", g)
	}
	if _, err := os.Stat(kept); !os.IsNotExist(err) {
		t.Errorf("the picture of the old seed is still kept: %v", err)
	}

	// A save half way, with only the save before: nothing changes.
	save := filepath.Join(worldDir(home), saveFile)
	os.Rename(save, save+".bak")
	if h := lookPicture(picAsk{dir: dir, id: "w1", home: home, was: g.save, key: g.key}, quietLog); h.kind != picSame {
		t.Errorf("a save half way: %+v", h)
	}
	// A save that cannot be read: nothing changes either.
	os.WriteFile(save, []byte("EMBERKEEP-WORLD\nnot gzip"), 0o600)
	if h := lookPicture(picAsk{dir: dir, id: "w1", home: home, key: g.key}, quietLog); h.kind != picSame {
		t.Errorf("a save that cannot be read: %+v", h)
	}
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

// A kept picture is read as untrusted: a file that is not a picture of
// the right size is drawn again, and replaced.
func TestBadKeptPicture(t *testing.T) {
	dir := t.TempDir()
	home := worldHome(dir, firstWorld)
	writeSave(t, home, 9)
	land := worldgen.Fresh(9, 1)
	kept := picturePath(dir, firstWorld, pictureKey(land))
	os.MkdirAll(filepath.Dir(kept), 0o755)
	want := worldmap.Draw(land).Pix
	for name, write := range map[string]func(){
		"not a PNG": func() { os.WriteFile(kept, []byte("hello"), 0o600) },
		"cut short": func() {
			writePNG(t, kept, worldmap.Draw(land))
			data, _ := os.ReadFile(kept)
			os.WriteFile(kept, data[:len(data)/2], 0o600)
		},
		"wrong size": func() { writePNG(t, kept, image.NewRGBA(image.Rect(0, 0, 4000, 4000))) },
		"too big":    func() { os.WriteFile(kept, make([]byte, pictureMaxBytes+1), 0o600) },
		"a folder":   func() { os.Remove(kept); os.Mkdir(kept, 0o755) },
	} {
		write()
		f := lookPicture(picAsk{dir: dir, id: firstWorld, home: home}, quietLog)
		if f.kind != picPicture || !bytes.Equal(f.img.Pix, want) {
			t.Errorf("%s: not drawn again: %+v", name, f.kind)
		}
		os.RemoveAll(kept)
	}
}

func TestForgetPictures(t *testing.T) {
	dir := t.TempDir()
	folder := filepath.Join(dir, picturesDir)
	os.MkdirAll(folder, 0o755)
	for _, name := range []string{"w1-5-1-v1.png", "w1-6-1-v1.png", "w1-123.part", "w12-5-1-v1.png", "main-5-1-v1.png", "w1-notes.txt"} {
		os.WriteFile(filepath.Join(folder, name), nil, 0o600)
	}
	forgetPictures(dir, "w1", filepath.Join(folder, "w1-6-1-v1.png"))
	var left []string
	entries, _ := os.ReadDir(folder)
	for _, e := range entries {
		left = append(left, e.Name())
	}
	want := []string{"main-5-1-v1.png", "w1-6-1-v1.png", "w1-notes.txt", "w12-5-1-v1.png"}
	if len(left) != len(want) {
		t.Fatalf("left %v, want %v", left, want)
	}
	for i := range want {
		if left[i] != want[i] {
			t.Fatalf("left %v, want %v", left, want)
		}
	}
}

// A world's picture goes by where its bog is, too; one with no bog keeps the
// key it had before there were bogs, so its kept picture is not drawn again.
func TestAPictureKeyTellsTheBog(t *testing.T) {
	old := worldgen.New(9, 1)
	if got, want := pictureKey(old), fmt.Sprintf("9-1-v%d", worldmap.Version); got != want {
		t.Errorf("a world with no bog has the key %q, want %q", got, want)
	}
	if a, b := pictureKey(worldgen.Fresh(9, 1)), pictureKey(old.WithBog(hexgrid.Hex{Q: 4, R: -1})); a == b || a == pictureKey(old) {
		t.Errorf("the keys are %q and %q", a, b)
	}
}

// The keys of the worlds players have, letter by letter: a change here draws
// every kept picture again.
func TestAPictureKeyStaysForTheLandOfToday(t *testing.T) {
	bogs := []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}
	for want, l := range map[string]worldgen.Land{
		"9-1-v2":                       worldgen.New(9, 1),
		"9-18-v2":                      worldgen.New(9, 18),
		"9-1-bog3_1-bog4_0-bog4_-1-v2": worldgen.New(9, 1).WithBog(bogs...),
	} {
		if got := pictureKey(l); got != want {
			t.Errorf("the key is %q, want %q", got, want)
		}
	}
}

// The key tells where each zone is, hexagon by hexagon (#599).
func TestAPictureKeyTellsEveryZone(t *testing.T) {
	base, seen := worldgen.New(9, 1), map[string]string{}
	add := func(what string, l worldgen.Land) {
		key := pictureKey(l)
		if was, ok := seen[key]; ok {
			t.Errorf("%s has the key of %s: %q", what, was, key)
		}
		seen[key] = what
	}
	add("no zone", base)
	at := []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}
	for name, with := range map[string]func(...hexgrid.Hex) worldgen.Land{
		"bog": base.WithBog, "meadow": base.WithMeadow, "crags": base.WithCrags, "amberwood": base.WithAmberwood, "mountain": base.WithMountain,
	} {
		if n := len(with(at[0]).Zones()); n != 1 {
			t.Fatalf("%s: the land has %d zones", name, n)
		}
		add(name+" on one hexagon", with(at[0]))
		add(name+" on another", with(at[1]))
		if two := with(at[0], at[1]); len(two.Zones()[0].Hexes) == 2 {
			add(name+" on both", two)
			add(name+" on others", with(at[0], at[2]))
		} else if name != "mountain" {
			t.Errorf("%s has %d hexagons", name, len(two.Zones()[0].Hexes))
		}
	}
}

// The key tells the layout. Home Keeps of two stages have one key as long as
// they have one picture.
func TestAPictureKeyTellsTheLayout(t *testing.T) {
	home := func(stage uint8) worldgen.Land {
		l, err := worldgen.Make(9, 1, hexgrid.Home, stage, worldgen.FreshHome(9, 1).Zones())
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	first, last := home(0), home(worldgen.MaxKeepStage)
	old := first
	old.Layout = hexgrid.Old // with the same zones on the same hexagons
	if key := pictureKey(first); key == pictureKey(old) {
		t.Errorf("both layouts have the key %q", key)
	}
	if same := bytes.Equal(worldmap.Draw(first).Pix, worldmap.Draw(last).Pix); same != (pictureKey(first) == pictureKey(last)) {
		t.Errorf("the pictures of the first and the last stage are the same: %v, and the keys are %q and %q", same, pictureKey(first), pictureKey(last))
	}
}

// A Home world's picture, with all its zones, is kept and found again: its
// file's name is not too long for a disk.
func TestAHomeWorldsPictureIsKept(t *testing.T) {
	dir := t.TempDir()
	home := worldHome(dir, "w123")
	s, err := server.New(server.Config{Seed: 1<<32 - 1, Capacity: 1, Layout: hexgrid.Home})
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(worldDir(home), 0o755)
	if err := os.WriteFile(filepath.Join(worldDir(home), saveFile), buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	f := lookPicture(picAsk{dir: dir, id: "w123", home: home}, t.Logf)
	if f.kind != picPicture {
		t.Fatalf("found %+v", f.kind)
	}
	path := picturePath(dir, "w123", f.key)
	if name := filepath.Base(path); len(name) > 100 {
		t.Errorf("the name has %d letters: %s", len(name), name)
	}
	if kept, err := readPicture(path); err != nil || !bytes.Equal(kept.Pix, f.img.Pix) {
		t.Errorf("the picture is not kept: %v", err)
	}
}
