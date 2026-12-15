package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/update"
)

func TestAFileSaysWhatItIsByItsName(t *testing.T) {
	for name, want := range map[string]update.File{
		"emberkeep-windows-amd64.exe":          {Kind: update.Client, OS: "windows", Arch: "amd64"},
		"emberkeep-darwin-arm64":               {Kind: update.Client, OS: "darwin", Arch: "arm64"},
		"emberkeep-server-linux-amd64":         {Kind: update.Server, OS: "linux", Arch: "amd64"},
		"emberkeep-launcher-windows-amd64.exe": {Kind: update.Launcher, OS: "windows", Arch: "amd64"},
	} {
		want.Name = name
		if got, ok := describe(name); !ok || got != want {
			t.Errorf("%s: %+v, %v", name, got, ok)
		}
	}
	for _, name := range []string{"manifest.json", "playground-windows-amd64.exe", "emberkeep", "emberkeep-windows.exe", "emberkeep-windows-amd64.exe.tmp", "README.md"} {
		if _, ok := describe(name); ok {
			t.Errorf("%s was taken for a file of a release", name)
		}
	}
}

func TestAReleaseIsListedAndALauncherReadsIt(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "emberkeep-windows-amd64.exe"), []byte("the game"), 0o755)
	os.WriteFile(filepath.Join(dir, "emberkeep-server-linux-amd64"), []byte("the server"), 0o755)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("not part of it"), 0o644)
	os.Mkdir(filepath.Join(dir, "emberkeep-darwin-arm64"), 0o755) // a folder with a file's name

	data, err := manifest("0.4.2", dir)
	if err != nil {
		t.Fatal(err)
	}
	seed := strings.Repeat("k", ed25519.SeedSize)
	key, err := readKey(base64.StdEncoding.EncodeToString([]byte(seed)) + "\n")
	if err != nil {
		t.Fatal(err)
	}
	m, err := update.Parse(data, update.Sign(data, key), []ed25519.PublicKey{key.Public().(ed25519.PublicKey)})
	if err != nil || m.Version != "0.4.2" || len(m.Files) != 2 {
		t.Fatalf("the launcher read %+v, %v", m, err)
	}
	if f, ok := m.For(update.Client, "windows", "amd64"); !ok || f.Size != 8 {
		t.Errorf("the game is listed as %+v", f)
	}
	// Written to the folder, it is taken as a launcher takes it; with a
	// file changed, with another key, or with no signature, it is not.
	pub := []ed25519.PublicKey{key.Public().(ed25519.PublicKey)}
	os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644)
	if _, err := verify(dir, pub); err == nil {
		t.Error("a release with no signature was taken")
	}
	os.WriteFile(filepath.Join(dir, "manifest.json.sig"), update.Sign(data, key), 0o644)
	if m, err := verify(dir, pub); err != nil || len(m.Files) != 2 {
		t.Errorf("a good release: %v", err)
	}
	if _, err := verify(dir, update.Keys(update.ReleaseKeys)); err == nil {
		t.Error("a release signed by a test key was taken with the real keys")
	}
	os.WriteFile(filepath.Join(dir, "emberkeep-windows-amd64.exe"), []byte("the gamf"), 0o755)
	if _, err := verify(dir, pub); err == nil {
		t.Error("a release with a changed file was taken")
	}
	os.Remove(filepath.Join(dir, "emberkeep-server-linux-amd64"))
	os.WriteFile(filepath.Join(dir, "emberkeep-windows-amd64.exe"), []byte("the game"), 0o755)
	if _, err := verify(dir, pub); err == nil {
		t.Error("a release with a file missing was taken")
	}
	os.WriteFile(filepath.Join(dir, "emberkeep-server-linux-amd64"), []byte("the server"), 0o755)
	os.Remove(filepath.Join(dir, "manifest.json"))
	os.Remove(filepath.Join(dir, "manifest.json.sig"))

	// Made again it is the same bytes, so the same signature holds.
	if again, _ := manifest("0.4.2", dir); string(again) != string(data) {
		t.Error("the list is different the second time")
	}
	for _, v := range []string{"", "v0.4.2", "0.4"} {
		if _, err := manifest(v, dir); err == nil {
			t.Errorf("version %q was allowed", v)
		}
	}
	if _, err := manifest("0.4.2", t.TempDir()); err == nil {
		t.Error("a release of no files was made")
	}
	for _, k := range []string{"", "not a key", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := readKey(k); err == nil {
			t.Errorf("%q was taken for a key", k)
		}
	}
}
