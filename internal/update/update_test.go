package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// key makes a key pair that is the same every time.
func key(seed byte) (ed25519.PublicKey, ed25519.PrivateKey) {
	priv := ed25519.NewKeyFromSeed([]byte(strings.Repeat(string(rune(seed)), ed25519.SeedSize)))
	return priv.Public().(ed25519.PublicKey), priv
}

func hashOf(data string) string {
	sum := sha256.Sum256([]byte(data))
	return hex.EncodeToString(sum[:])
}

const game = "this is the game"

// release serves a release: a manifest, its signature, and files.
type release struct {
	files map[string]string
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func (r *release) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	data, ok := r.files[strings.TrimPrefix(req.URL.Path, "/")]
	if !ok {
		http.NotFound(w, req)
		return
	}
	w.Write([]byte(data))
}

// publish makes a release of one version with the game for two systems.
func publish(t *testing.T, version string, priv ed25519.PrivateKey) (*release, Source) {
	t.Helper()
	m := Manifest{Version: version, Files: []File{
		{Name: "emberkeep-windows-amd64.exe", Kind: Client, OS: "windows", Arch: "amd64", Size: int64(len(game)), SHA256: hashOf(game)},
		{Name: "emberkeep-darwin-arm64", Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len(game)), SHA256: hashOf(game)},
		{Name: "emberkeep-server-linux-amd64", Kind: Server, OS: "linux", Arch: "amd64", Size: int64(len(game)), SHA256: hashOf(game)},
	}}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	r := &release{files: map[string]string{"manifest.json": string(data), "manifest.json.sig": string(Sign(data, priv))}}
	for _, f := range m.Files {
		r.files[f.Name] = game
	}
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return r, Source{Base: srv.URL, Client: srv.Client()}
}

func TestVersionsCompare(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{{"0.1.0", "0.1.0", 0}, {"0.1.0", "0.2.0", -1}, {"1.0.0", "0.99.99", 1}, {"0.10.0", "0.9.0", 1}, {"2.0.1", "2.0.10", -1}} {
		if got, err := Compare(c.a, c.b); err != nil || got != c.want {
			t.Errorf("%s against %s: %d, %v", c.a, c.b, got, err)
		}
	}
	for _, bad := range []string{"", "1.0", "v1.0.0", "1.0.0-beta", "01.0.0", "1.0.0.0", "1.0.x", " 1.0.0", "1.0.9999999", "../1.0.0"} {
		if _, err := Compare(bad, "1.0.0"); err == nil {
			t.Errorf("%q was taken for a version", bad)
		}
	}
}

func TestAManifestIsTrustedOnlyWhenSigned(t *testing.T) {
	pub, priv := key('a')
	other, otherPriv := key('b')
	data := []byte(`{"version":"0.3.1","files":[{"name":"g.exe","kind":"client","os":"windows","arch":"amd64","size":5,"sha256":"` + hashOf("12345") + `"}],"later":"an unknown field is let through"}`)
	sig := Sign(data, priv)

	m, err := Parse(data, sig, []ed25519.PublicKey{pub})
	if err != nil || m.Version != "0.3.1" || len(m.Files) != 1 {
		t.Fatalf("a signed manifest: %+v, %v", m, err)
	}
	if f, ok := m.For(Client, "windows", "amd64"); !ok || f.Name != "g.exe" {
		t.Error("the file for Windows was not found")
	}
	if _, ok := m.For(Client, "darwin", "arm64"); ok {
		t.Error("a file for a Mac was found where there is none")
	}
	// Either of two keys the launcher holds may have signed it.
	if _, err := Parse(data, Sign(data, otherPriv), []ed25519.PublicKey{pub, other}); err != nil {
		t.Errorf("signed by the second key: %v", err)
	}
	changed := append([]byte{}, data...)
	changed[len(changed)-3] ^= 1
	for name, c := range map[string]struct {
		data, sig []byte
		keys      []ed25519.PublicKey
	}{
		"one byte changed":      {changed, sig, []ed25519.PublicKey{pub}},
		"signed by another":     {data, Sign(data, otherPriv), []ed25519.PublicKey{pub}},
		"no keys":               {data, sig, nil},
		"a key of no length":    {data, sig, []ed25519.PublicKey{{}}},
		"no signature":          {data, nil, []ed25519.PublicKey{pub}},
		"a short signature":     {data, []byte("AAAA"), []ed25519.PublicKey{pub}},
		"not base64":            {data, []byte("!!!"), []ed25519.PublicKey{pub}},
		"the manifest as a sig": {data, data, []ed25519.PublicKey{pub}},
	} {
		if _, err := Parse(c.data, c.sig, c.keys); !errors.Is(err, ErrSignature) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A manifest with a good signature is still checked: a mistake in a
// release must not reach a player's disk.
func TestASignedManifestIsStillChecked(t *testing.T) {
	pub, priv := key('a')
	good := File{Name: "g.exe", Kind: Client, OS: "windows", Arch: "amd64", Size: 5, SHA256: hashOf("12345")}
	file := func(change func(f *File)) []File {
		f := good
		change(&f)
		return []File{f}
	}
	many := make([]File, maxFiles+1)
	for i := range many {
		many[i] = good
		many[i].Name = "g" + strings.Repeat("x", i) + ".exe"
	}
	for name, m := range map[string]Manifest{
		"no version":           {Files: []File{good}},
		"a version with a v":   {Version: "v1.0.0", Files: []File{good}},
		"no files":             {Version: "1.0.0"},
		"too many files":       {Version: "1.0.0", Files: many[:maxFiles+1]},
		"a file listed twice":  {Version: "1.0.0", Files: []File{good, good}},
		"a name with a folder": {Version: "1.0.0", Files: file(func(f *File) { f.Name = "../../evil.exe" })},
		"a name from the root": {Version: "1.0.0", Files: file(func(f *File) { f.Name = "/etc/passwd" })},
		"a Windows path":       {Version: "1.0.0", Files: file(func(f *File) { f.Name = `C:\evil.exe` })},
		"a hidden name":        {Version: "1.0.0", Files: file(func(f *File) { f.Name = ".profile" })},
		"two dots in a name":   {Version: "1.0.0", Files: file(func(f *File) { f.Name = "a..b" })},
		"no name":              {Version: "1.0.0", Files: file(func(f *File) { f.Name = "" })},
		"an unknown kind":      {Version: "1.0.0", Files: file(func(f *File) { f.Kind = "virus" })},
		"no system":            {Version: "1.0.0", Files: file(func(f *File) { f.OS = "" })},
		"no size":              {Version: "1.0.0", Files: file(func(f *File) { f.Size = 0 })},
		"a size below zero":    {Version: "1.0.0", Files: file(func(f *File) { f.Size = -1 })},
		"a huge size":          {Version: "1.0.0", Files: file(func(f *File) { f.Size = MaxFile + 1 })},
		"a short hash":         {Version: "1.0.0", Files: file(func(f *File) { f.SHA256 = "abc" })},
		"a hash in capitals":   {Version: "1.0.0", Files: file(func(f *File) { f.SHA256 = strings.ToUpper(f.SHA256) })},
	} {
		data, _ := json.Marshal(m)
		if _, err := Parse(data, Sign(data, priv), []ed25519.PublicKey{pub}); !errors.Is(err, ErrManifest) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, data := range map[string][]byte{
		"not JSON":    []byte("hello"),
		"too long":    []byte(`{"version":"1.0.0","pad":"` + strings.Repeat("x", MaxManifest) + `"}`),
		"a list":      []byte(`[1,2,3]`),
		"wrong types": []byte(`{"version":7,"files":"none"}`),
	} {
		if _, err := Parse(data, Sign(data, priv), []ed25519.PublicKey{pub}); !errors.Is(err, ErrManifest) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestInstallingARelease(t *testing.T) {
	pub, priv := key('a')
	keys := []ed25519.PublicKey{pub}
	_, src := publish(t, "0.2.0", priv)
	ctx := context.Background()
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if st.Current() != "" {
		t.Fatal("an empty store has a version")
	}
	if _, ok := st.Path("emberkeep-windows-amd64.exe"); ok {
		t.Fatal("an empty store has the game")
	}
	m, err := src.Latest(ctx, keys)
	if err != nil {
		t.Fatal(err)
	}
	f, _ := m.For(Client, "windows", "amd64")
	var seen []int64
	path, err := st.Install(ctx, src, m, f, func(done, of int64) { seen = append(seen, done, of) })
	if err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	info, _ := os.Stat(path)
	if string(data) != game || st.Current() != "0.2.0" || len(seen) == 0 || seen[len(seen)-2] != f.Size || seen[len(seen)-1] != f.Size {
		t.Fatalf("installed %q as %s; progress %v", data, st.Current(), seen)
	}
	if got, ok := st.Path(f.Name); !ok || got != path || info.Mode().Perm()&0o100 == 0 && filepath.Ext(path) != ".exe" {
		t.Errorf("the installed game is at %s, %v", got, ok)
	}
	if _, ok := st.Path("../../" + f.Name); ok {
		t.Error("a path out of the store was allowed")
	}

	// A newer release replaces it, and the old one is left on disk.
	_, newer := publish(t, "0.3.0", priv)
	m3, _ := newer.Latest(ctx, keys)
	f3, _ := m3.For(Client, "windows", "amd64")
	if _, err := st.Install(ctx, newer, m3, f3, nil); err != nil || st.Current() != "0.3.0" {
		t.Fatalf("the newer release: %s, %v", st.Current(), err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("the version before was removed")
	}
	// An older release is refused, though it is signed.
	if _, err := st.Install(ctx, src, m, f, nil); !errors.Is(err, ErrOlder) || st.Current() != "0.3.0" {
		t.Errorf("an older release: %v, now %s", err, st.Current())
	}
	// A note of the version that is not a version is as none.
	os.WriteFile(filepath.Join(st.Dir, "current"), []byte("../../etc\n"), 0o644)
	if st.Current() != "" {
		t.Error("a note that is not a version was believed")
	}
}

func TestAnOlderDownloadCannotReplaceANewerConcurrentInstall(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	for _, v := range []string{"0.1.0", "0.3.0"} {
		if err := os.MkdirAll(st.versionDir(v), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(st.versionDir("0.1.0"), "emberkeep-darwin-arm64"), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := st.write("current", "0.1.0"); err != nil {
		t.Fatal(err)
	}

	f := File{Name: "emberkeep-darwin-arm64", Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len(game)), SHA256: hashOf(game)}
	m := &Manifest{Version: "0.2.0", Files: []File{f}}
	src := Source{Base: "https://release.invalid", Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(game)), Header: make(http.Header)}, nil
	})}}
	newerInstalled := false
	_, err := st.Install(context.Background(), src, m, f, func(_, _ int64) {
		if newerInstalled {
			return
		}
		newerInstalled = true
		if werr := os.WriteFile(filepath.Join(st.versionDir("0.3.0"), f.Name), []byte("newer"), 0o755); werr != nil {
			t.Error(werr)
		}
		if werr := st.write("current", "0.3.0"); werr != nil {
			t.Error(werr)
		}
	})
	if !errors.Is(err, ErrOlder) || st.Current() != "0.3.0" {
		t.Fatalf("the older download finished with %v and made %s current", err, st.Current())
	}
}

func TestADownloadRejectedWhileInProgressIsNotInstalled(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	for _, v := range []string{"0.1.0", "0.2.0"} {
		if err := os.MkdirAll(st.versionDir(v), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(st.versionDir("0.1.0"), "emberkeep-darwin-arm64"), []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := st.write("current", "0.1.0"); err != nil {
		t.Fatal(err)
	}

	f := File{Name: "emberkeep-darwin-arm64", Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len(game)), SHA256: hashOf(game)}
	m := &Manifest{Version: "0.2.0", Files: []File{f}}
	src := Source{Base: "https://release.invalid", Client: &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(game)), Header: make(http.Header)}, nil
	})}}
	rejected := false
	_, err := st.Install(context.Background(), src, m, f, func(_, _ int64) {
		if rejected {
			return
		}
		rejected = true
		if werr := st.write("rejected", "0.2.0"); werr != nil {
			t.Error(werr)
		}
	})
	if !errors.Is(err, ErrRejected) || st.Current() != "0.1.0" || st.Rejected() != "0.2.0" {
		t.Fatalf("the rejected download finished with %v; current %s, rejected %s", err, st.Current(), st.Rejected())
	}
}

func TestADownloadThatIsNotTheFileIsNotKept(t *testing.T) {
	pub, priv := key('a')
	keys := []ed25519.PublicKey{pub}
	ctx := context.Background()
	for name, spoil := range map[string]func(r *release){
		"one byte changed": func(r *release) { r.files["emberkeep-windows-amd64.exe"] = "this is the gamf" },
		"cut short":        func(r *release) { r.files["emberkeep-windows-amd64.exe"] = game[:5] },
		"too long":         func(r *release) { r.files["emberkeep-windows-amd64.exe"] = game + strings.Repeat("x", 1<<20) },
		"empty":            func(r *release) { r.files["emberkeep-windows-amd64.exe"] = "" },
	} {
		r, src := publish(t, "0.2.0", priv)
		m, err := src.Latest(ctx, keys)
		if err != nil {
			t.Fatal(err)
		}
		spoil(r)
		st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
		f, _ := m.For(Client, "windows", "amd64")
		if _, err := st.Install(ctx, src, m, f, nil); !errors.Is(err, ErrFile) {
			t.Errorf("%s: %v", name, err)
		}
		if st.Current() != "" {
			t.Errorf("%s: the release was made the version in use", name)
		}
		left, _ := os.ReadDir(filepath.Join(st.Dir, "versions", "0.2.0"))
		if len(left) != 0 {
			t.Errorf("%s: %d files were left on disk", name, len(left))
		}
	}
	// A release that is not there, a changed manifest and a huge manifest.
	r, src := publish(t, "0.2.0", priv)
	delete(r.files, "emberkeep-darwin-arm64")
	m, _ := src.Latest(ctx, keys)
	f, _ := m.For(Client, "darwin", "arm64")
	if _, err := src.Fetch(ctx, f, t.TempDir(), nil); err == nil {
		t.Error("a file that is not there was fetched")
	}
	r.files["manifest.json"] = strings.Replace(r.files["manifest.json"], "0.2.0", "9.9.9", 1)
	if _, err := src.Latest(ctx, keys); !errors.Is(err, ErrSignature) {
		t.Errorf("a changed manifest: %v", err)
	}
	r.files["manifest.json"] = strings.Repeat("x", MaxManifest+1)
	if _, err := src.Latest(ctx, keys); err == nil {
		t.Error("a huge manifest was read")
	}
	delete(r.files, "manifest.json.sig")
	if _, err := src.Latest(ctx, keys); err == nil {
		t.Error("a release with no signature was read")
	}
	// A file from a manifest that was never checked is not fetched.
	if _, err := src.Fetch(ctx, File{Name: "../x", Size: 5, SHA256: hashOf("12345")}, t.TempDir(), nil); !errors.Is(err, ErrManifest) {
		t.Errorf("a file with a path in its name: %v", err)
	}
	// A download can be stopped.
	stopped, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := src.Latest(stopped, keys); err == nil {
		t.Error("a stopped download went on")
	}
}
