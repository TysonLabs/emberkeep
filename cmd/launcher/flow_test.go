package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// site serves a release and counts what is asked for.
type site struct {
	files map[string]string
	asked map[string]int
}

func (s *site) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	s.asked[name]++
	data, ok := s.files[name]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Write([]byte(data))
}

var priv = ed25519.NewKeyFromSeed([]byte(strings.Repeat("s", ed25519.SeedSize)))

// publish puts a release of the game for a Windows PC on a site.
func (s *site) publish(version, game string, key ed25519.PrivateKey) {
	sum := sha256.Sum256([]byte(game))
	name := update.FileName(update.Client, "windows", "amd64")
	data, _ := json.Marshal(update.Manifest{Version: version, Files: []update.File{
		{Name: name, Kind: update.Client, OS: "windows", Arch: "amd64", Size: int64(len(game)), SHA256: hex.EncodeToString(sum[:])},
	}})
	s.files = map[string]string{"manifest.json": string(data), "manifest.json.sig": string(update.Sign(data, key)), name: game}
}

func newFlow(t *testing.T) (*flow, *site, *httptest.Server) {
	t.Helper()
	s := &site{asked: map[string]int{}}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	f := &flow{
		store:  update.Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")},
		source: update.Source{Base: srv.URL, Client: srv.Client()},
		keys:   []ed25519.PublicKey{priv.Public().(ed25519.PublicKey)},
		os:     "windows", arch: "amd64",
	}
	return f, s, srv
}

func TestTheLauncherGetsTheNewestGame(t *testing.T) {
	f, s, srv := newFlow(t)
	ctx := context.Background()
	game := update.FileName(update.Client, "windows", "amd64")

	s.publish("0.2.0", "the game, 0.2.0", priv)
	f.run(ctx)
	st := f.status()
	if data, _ := os.ReadFile(st.path); st.stage != ready || st.version != "0.2.0" || string(data) != "the game, 0.2.0" {
		t.Fatalf("a first run: %+v", st)
	}
	// Run again with nothing new: nothing is downloaded.
	f.run(ctx)
	if st := f.status(); st.stage != ready || s.asked[game] != 1 || !strings.Contains(st.note, "newest") {
		t.Errorf("a second run asked for the game %d times: %+v", s.asked[game], st)
	}
	// A newer release is fetched.
	s.publish("0.3.0", "the game, 0.3.0", priv)
	f.run(ctx)
	st = f.status()
	if data, _ := os.ReadFile(st.path); st.stage != ready || st.version != "0.3.0" || string(data) != "the game, 0.3.0" {
		t.Fatalf("after a newer release: %+v", st)
	}

	// Whatever goes wrong from here, version 0.3.0 is still played.
	other := ed25519.NewKeyFromSeed([]byte(strings.Repeat("x", ed25519.SeedSize)))
	for name, spoil := range map[string]func(){
		"a release signed by another":     func() { s.publish("0.4.0", "not the game", other) },
		"a release with a changed game":   func() { s.publish("0.4.0", "the game, 0.4.0", priv); s.files[game] = "the gamf, 0.4.0" },
		"a release that is older":         func() { s.publish("0.1.0", "the game, 0.1.0", priv) },
		"a release with no game for a PC": func() { s.publish("0.4.0", "x", priv); s.files["manifest.json"] = "{}" },
		"a release with no files":         func() { s.files = map[string]string{} },
	} {
		spoil()
		f.run(ctx)
		st := f.status()
		if data, _ := os.ReadFile(st.path); st.stage != ready || st.version != "0.3.0" || string(data) != "the game, 0.3.0" || !strings.Contains(st.note, "0.3.0") {
			t.Errorf("%s: %+v", name, st)
		}
	}
	// A release for a Mac only.
	sum := sha256.Sum256([]byte("m"))
	data, _ := json.Marshal(update.Manifest{Version: "0.5.0", Files: []update.File{{Name: "emberkeep-darwin-arm64", Kind: update.Client, OS: "darwin", Arch: "arm64", Size: 1, SHA256: hex.EncodeToString(sum[:])}}})
	s.files = map[string]string{"manifest.json": string(data), "manifest.json.sig": string(update.Sign(data, priv))}
	f.run(ctx)
	if st := f.status(); st.stage != ready || st.version != "0.3.0" || !strings.Contains(st.note, "no game for this kind of computer") {
		t.Errorf("a release for a Mac only: %+v", st)
	}
	// With the site gone, the game that is installed is played.
	srv.Close()
	f.run(ctx)
	if st := f.status(); st.stage != ready || st.version != "0.3.0" || !strings.Contains(st.note, "online") {
		t.Errorf("with no network: %+v", st)
	}
}

func TestWithNoGameAndNoReleaseThereIsNothingToPlay(t *testing.T) {
	f, s, srv := newFlow(t)
	ctx := context.Background()
	f.run(ctx) // a site with no release
	if st := f.status(); st.stage != failed || st.path != "" {
		t.Errorf("no release and no game: %+v", st)
	}
	// A launcher with no key trusts nothing.
	s.publish("0.2.0", "the game", priv)
	f.keys = nil
	s.asked = map[string]int{}
	f.run(ctx)
	if st := f.status(); st.stage != failed || !strings.Contains(st.note, "no release key") || len(s.asked) != 0 {
		t.Errorf("no key: %+v, asked %v", st, s.asked)
	}
	srv.Close()
	f.keys = []ed25519.PublicKey{priv.Public().(ed25519.PublicKey)}
	f.run(ctx)
	if st := f.status(); st.stage != failed {
		t.Errorf("no network and no game: %+v", st)
	}
}

func TestKeysAndWrapping(t *testing.T) {
	good := base64.StdEncoding.EncodeToString(priv.Public().(ed25519.PublicKey))
	if got := update.Keys([]string{good, "", "not a key", base64.StdEncoding.EncodeToString([]byte("short"))}); len(got) != 1 {
		t.Errorf("%d keys were read, want 1", len(got))
	}
	if len(update.ReleaseKeys) == 0 || len(update.Keys(update.ReleaseKeys)) != len(update.ReleaseKeys) {
		t.Error("a release key in internal/update/keys.go is not a key, or there is none")
	}
	lines := wrap("The newest version could not be looked for. Is this computer online?", 30)
	for _, l := range lines {
		if len(l) > 30 {
			t.Errorf("a line of %d letters: %q", len(l), l)
		}
	}
	if len(lines) != 3 || strings.Join(lines, " ") != "The newest version could not be looked for. Is this computer online?" || wrap("", 10) != nil {
		t.Errorf("wrapped to %q", lines)
	}
}

func TestReleaseSourceRequiresHTTPSOrLoopback(t *testing.T) {
	for _, address := range []string{
		"https://releases.example/game",
		"http://localhost:8080/releases",
		"http://127.0.0.1:8080/releases",
		"http://[::1]:8080/releases",
	} {
		if _, err := sourceBase(address); err != nil {
			t.Errorf("sourceBase(%q): %v", address, err)
		}
	}
	for _, address := range []string{
		"http://releases.example/game",
		"http://localhost:80@releases.example/game",
		"http://127.0.0.1:80@releases.example/game",
		"ftp://localhost/releases",
		"https://",
		"https://releases.example/game?channel=test",
	} {
		if _, err := sourceBase(address); err == nil {
			t.Errorf("sourceBase(%q) was allowed", address)
		}
	}

	c := client()
	remote, _ := http.NewRequest(http.MethodGet, "https://releases.example/manifest.json", nil)
	req, _ := http.NewRequest(http.MethodGet, "http://releases.example/manifest.json", nil)
	if err := c.CheckRedirect(req, []*http.Request{remote}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Errorf("an HTTPS source could redirect to insecure HTTP: %v", err)
	}
	req, _ = http.NewRequest(http.MethodGet, "http://127.0.0.1:8080/manifest.json", nil)
	if err := c.CheckRedirect(req, []*http.Request{remote}); !errors.Is(err, http.ErrUseLastResponse) {
		t.Errorf("a remote source could redirect to a loopback service: %v", err)
	}
	local, _ := http.NewRequest(http.MethodGet, "http://localhost:8080/manifest.json", nil)
	if err := c.CheckRedirect(req, []*http.Request{local}); err != nil {
		t.Errorf("a loopback redirect from a loopback source was refused: %v", err)
	}
	req, _ = http.NewRequest(http.MethodGet, "https://cdn.example/manifest.json", nil)
	if err := c.CheckRedirect(req, []*http.Request{remote}); err != nil {
		t.Errorf("an HTTPS redirect was refused: %v", err)
	}
}
