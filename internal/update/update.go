// Package update finds a new version of the game, checks that it is the
// real one, and installs it. The launcher uses it.
//
// A release has a list of its files, the manifest, and a signature of the
// manifest. The launcher holds the public half of the key that signs
// releases. It trusts a manifest only when the signature is good, and a
// file only when it is exactly the size and has exactly the hash the
// manifest gives. Where the files come from is not trusted at all.
//
// It does not use the graphics library.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Limits on what is read from the network.
const (
	MaxManifest = 64 << 10  // bytes of a manifest
	MaxFile     = 512 << 20 // bytes of one file of a release
	maxFiles    = 64        // files in a manifest
)

// The kinds of file a release holds.
const (
	Client   = "client"
	Server   = "server"
	Launcher = "launcher"
)

// File is one file of a release.
type File struct {
	Name   string `json:"name"`   // its name in the release, and on disk
	Kind   string `json:"kind"`   // Client, Server or Launcher
	OS     string `json:"os"`     // as Go names it: windows, darwin, linux
	Arch   string `json:"arch"`   // as Go names it: amd64, arm64
	Size   int64  `json:"size"`   // in bytes
	SHA256 string `json:"sha256"` // in hexadecimal
}

// Manifest is the list of the files of one release.
type Manifest struct {
	Version string `json:"version"` // three numbers with dots between: 0.4.2
	Files   []File `json:"files"`
}

// Errors.
var (
	ErrSignature = errors.New("update: the release is not signed by the makers of the game")
	ErrManifest  = errors.New("update: the list of the release's files is wrong")
	ErrFile      = errors.New("update: a downloaded file is not the one the release lists")
	ErrOlder     = errors.New("update: the release is older than the game that is installed")
	ErrSpace     = errors.New("update: there is not enough room on the disk")
)

var (
	versionForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})\.(0|[1-9][0-9]{0,5})$`)
	nameForm    = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	releaseForm = regexp.MustCompile(`^emberkeep(-server|-launcher)?-[a-z0-9]+-[a-z0-9]+(\.exe)?$`)
	hashForm    = regexp.MustCompile(`^[0-9a-f]{64}$`)
	partForm    = regexp.MustCompile(`^\.part-[0-9a-f]{16}$`)
	wordForm    = regexp.MustCompile(`^[a-z0-9]{1,16}$`)
)

// Compare says whether version a is before b (-1), the same (0) or after
// (1). Both must be three numbers with dots between.
func Compare(a, b string) (int, error) {
	pa, pb := versionForm.FindStringSubmatch(a), versionForm.FindStringSubmatch(b)
	if pa == nil || pb == nil {
		return 0, fmt.Errorf("update: %q and %q are not both versions", a, b)
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(pa[i])
		y, _ := strconv.Atoi(pb[i])
		if x != y {
			if x < y {
				return -1, nil
			}
			return 1, nil
		}
	}
	return 0, nil
}

// Sign gives the signature of a manifest's bytes, as a release carries it.
func Sign(manifest []byte, key ed25519.PrivateKey) []byte {
	return []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(key, manifest)) + "\n")
}

// Parse checks the signature of a manifest's bytes against the keys the
// launcher holds, and only then reads it. Any one of the keys may have
// signed it, so that a key can be changed for a new one.
func Parse(manifest, signature []byte, keys []ed25519.PublicKey) (*Manifest, error) {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || len(sig) != ed25519.SignatureSize {
		return nil, ErrSignature
	}
	signed := false
	for _, k := range keys {
		signed = signed || (len(k) == ed25519.PublicKeySize && ed25519.Verify(k, manifest, sig))
	}
	if !signed {
		return nil, ErrSignature
	}
	if len(manifest) > MaxManifest {
		return nil, fmt.Errorf("%w: it is too long", ErrManifest)
	}
	var m Manifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrManifest, err)
	}
	if !versionForm.MatchString(m.Version) {
		return nil, fmt.Errorf("%w: %q is not a version", ErrManifest, m.Version)
	}
	if len(m.Files) == 0 || len(m.Files) > maxFiles {
		return nil, fmt.Errorf("%w: it lists %d files", ErrManifest, len(m.Files))
	}
	names := map[string]bool{}
	for _, f := range m.Files {
		switch {
		case !nameForm.MatchString(f.Name) || strings.Contains(f.Name, ".."):
			return nil, fmt.Errorf("%w: %q is not a file name", ErrManifest, f.Name)
		case names[f.Name]:
			return nil, fmt.Errorf("%w: %s is listed twice", ErrManifest, f.Name)
		case f.Kind != Client && f.Kind != Server && f.Kind != Launcher:
			return nil, fmt.Errorf("%w: %s is of no known kind", ErrManifest, f.Name)
		case !wordForm.MatchString(f.OS) || !wordForm.MatchString(f.Arch):
			return nil, fmt.Errorf("%w: %s does not say what it runs on", ErrManifest, f.Name)
		case f.Size < 1 || f.Size > MaxFile:
			return nil, fmt.Errorf("%w: %s has a size of %d", ErrManifest, f.Name, f.Size)
		case !hashForm.MatchString(f.SHA256):
			return nil, fmt.Errorf("%w: %s has no hash", ErrManifest, f.Name)
		}
		names[f.Name] = true
	}
	return &m, nil
}

// FileName gives the name a file of a release has: emberkeep-windows-amd64.exe
// for the game, emberkeep-server-linux-amd64 for the server, and
// emberkeep-launcher-darwin-arm64 for the launcher.
func FileName(kind, goos, goarch string) string {
	name := "emberkeep-"
	switch kind {
	case Server:
		name += "server-"
	case Launcher:
		name += "launcher-"
	}
	name += goos + "-" + goarch
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// For gives the file of a kind for a system, and whether there is one.
func (m *Manifest) For(kind, goos, goarch string) (File, bool) {
	for _, f := range m.Files {
		if f.Kind == kind && f.OS == goos && f.Arch == goarch {
			return f, true
		}
	}
	return File{}, false
}

// Source is where releases are fetched from.
type Source struct {
	// Base is the address that the files of the newest release are under,
	// with no / at its end.
	Base   string
	Client *http.Client // nil for http.DefaultClient
}

func (s Source) get(ctx context.Context, name string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Base+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "emberkeep-launcher")
	c := s.Client
	if c == nil {
		c = http.DefaultClient
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("update: fetching %s: the answer was %s", name, resp.Status)
	}
	return resp, nil
}

// small fetches a file that must be short.
func (s Source) small(ctx context.Context, name string, limit int64) ([]byte, error) {
	resp, err := s.get(ctx, name)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("update: %s is too long", name)
	}
	return data, nil
}

// Latest fetches the manifest of the newest release and checks its
// signature.
func (s Source) Latest(ctx context.Context, keys []ed25519.PublicKey) (*Manifest, error) {
	manifest, err := s.small(ctx, "manifest.json", MaxManifest)
	if err != nil {
		return nil, err
	}
	sig, err := s.small(ctx, "manifest.json.sig", 1024)
	if err != nil {
		return nil, err
	}
	return Parse(manifest, sig, keys)
}

// getFrom asks for a file from a byte onwards. It gives the answer and
// whether the server sent only the rest, as asked; if not, the answer is
// the whole file.
func (s Source) getFrom(ctx context.Context, name string, from int64) (*http.Response, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Base+"/"+name, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "emberkeep-launcher")
	if from > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", from))
	}
	c := s.Client
	if c == nil {
		c = http.DefaultClient
	}
	resp, err := c.Do(req)
	if err != nil {
		return nil, false, err
	}
	switch {
	case resp.StatusCode == http.StatusOK:
		return resp, false, nil
	case resp.StatusCode == http.StatusPartialContent && from > 0 &&
		strings.HasPrefix(resp.Header.Get("Content-Range"), fmt.Sprintf("bytes %d-", from)):
		return resp, true, nil
	}
	resp.Body.Close()
	if from > 0 {
		// A server that cannot give the rest is asked for the whole.
		return s.getFrom(ctx, name, 0)
	}
	return nil, false, fmt.Errorf("update: fetching %s: the answer was %s", name, resp.Status)
}

// partName is the name a download that stopped half way is kept under,
// to be gone on with. It is named by the hash of the file it is part of,
// so a part is only ever gone on with for the same file.
func partName(f File) string { return ".part-" + f.SHA256[:16] }

// SpaceMargin is how much room must be left on the disk after a download.
const SpaceMargin = 16 << 20

// free is Free, and can be changed by a test.
var free = Free

// claim takes the part of a file that an earlier download left in a
// folder, under a name of this download's own, and gives how much of it
// there is. With no part, or one that cannot be used, it gives an empty
// file. Two launchers cannot claim the same part: a rename gives it to one.
func claim(dir string, f File, h io.Writer) (*os.File, int64, error) {
	tmp, err := os.CreateTemp(dir, ".download-*")
	if err != nil {
		return nil, 0, err
	}
	name := tmp.Name()
	tmp.Close()
	if os.Rename(filepath.Join(dir, partName(f)), name) != nil {
		// There was no part.
		tmp, err = os.OpenFile(name, os.O_RDWR|os.O_TRUNC, 0o644)
		return tmp, 0, err
	}
	tmp, err = os.OpenFile(name, os.O_RDWR, 0o644)
	if err != nil {
		os.Remove(name)
		return nil, 0, err
	}
	have, err := io.Copy(h, io.LimitReader(tmp, f.Size+1))
	if err != nil || have > f.Size {
		// Not a part of this file: begin again.
		have = -1
	}
	return tmp, have, nil
}

// Fetch downloads a file of a release into a folder, and returns where it
// is. The file is kept only if it is exactly the size and has exactly the
// hash the manifest gives; until then it has another name, so a download
// that stops half way never looks like the real thing. progress, if not
// nil, is told how many bytes have come.
//
// A download that stops half way is kept as a part, and the next Fetch of
// the same file goes on from it, if the server can give the rest. Before
// anything is asked for, the disk must have room for what is still to
// come: if not, the error is ErrSpace.
func (s Source) Fetch(ctx context.Context, f File, dir string, progress func(done, of int64)) (string, error) {
	if !nameForm.MatchString(f.Name) || strings.Contains(f.Name, "..") || f.Size < 1 || f.Size > MaxFile || !hashForm.MatchString(f.SHA256) {
		return "", ErrManifest
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	h := sha256.New()
	tmp, done, err := claim(dir, f, h)
	if err != nil {
		return "", err
	}
	// keep says what becomes of the file when Fetch ends: the game, a part
	// to go on with, or nothing.
	const (
		drop = iota
		asPart
		whole
	)
	keep := drop
	defer func() {
		tmp.Close()
		switch keep {
		case drop:
			os.Remove(tmp.Name())
		case asPart:
			if os.Rename(tmp.Name(), filepath.Join(dir, partName(f))) != nil {
				os.Remove(tmp.Name())
			}
		}
	}()
	restart := func() error {
		h.Reset()
		done = 0
		if _, err := tmp.Seek(0, io.SeekStart); err != nil {
			return err
		}
		return tmp.Truncate(0)
	}
	if done < 0 {
		if err := restart(); err != nil {
			return "", err
		}
	}
	if room, err := free(dir); err == nil && room < uint64(f.Size-done)+SpaceMargin {
		if done > 0 {
			keep = asPart
		}
		return "", fmt.Errorf("%w: %s needs %d MB and the disk has %d MB", ErrSpace, f.Name, (f.Size-done+SpaceMargin)>>20+1, room>>20)
	}
	if done < f.Size {
		resp, rest, err := s.getFrom(ctx, f.Name, done)
		if err != nil {
			if done > 0 {
				keep = asPart
			}
			return "", err
		}
		defer resp.Body.Close()
		if !rest && done > 0 {
			if err := restart(); err != nil {
				return "", err
			}
		}
		if _, err := tmp.Seek(done, io.SeekStart); err != nil {
			return "", err
		}
		if progress != nil && done > 0 {
			progress(done, f.Size)
		}
		buf := make([]byte, 64<<10)
		for {
			n, err := resp.Body.Read(buf)
			if n > 0 {
				if done += int64(n); done > f.Size {
					return "", fmt.Errorf("%w: %s is longer than %d bytes", ErrFile, f.Name, f.Size)
				}
				h.Write(buf[:n])
				if _, werr := tmp.Write(buf[:n]); werr != nil {
					return "", werr
				}
				if progress != nil {
					progress(done, f.Size)
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				// The link broke, or the launcher was closed: what has
				// come is kept, to go on from.
				if done > 0 {
					keep = asPart
				}
				return "", err
			}
		}
	}
	if done != f.Size {
		return "", fmt.Errorf("%w: %s is %d bytes, not %d", ErrFile, f.Name, done, f.Size)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != f.SHA256 {
		return "", fmt.Errorf("%w: %s has the wrong hash", ErrFile, f.Name)
	}
	if err := tmp.Chmod(0o755); err != nil {
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	path := filepath.Join(dir, f.Name)
	if err := os.Rename(tmp.Name(), path); err != nil {
		return "", err
	}
	keep = whole
	return path, nil
}

// Check looks at the files of the version in use that a release lists for
// a kind of computer, and gives those that are not on disk as the release
// has them: missing, or with another size or hash. The release must be of
// the version in use.
func (st Store) Check(m *Manifest, goos, goarch string) ([]File, error) {
	if m == nil || m.Version != st.Current() {
		return nil, ErrOlder
	}
	var wrong []File
	for _, kind := range []string{Client, Server} {
		f, ok := m.For(kind, goos, goarch)
		if !ok {
			continue
		}
		if !same(filepath.Join(st.versionDir(m.Version), f.Name), f) {
			wrong = append(wrong, f)
		}
	}
	return wrong, nil
}

// same says whether a file on disk is the one a release lists.
func same(path string, f File) bool {
	in, err := os.Open(path)
	if err != nil {
		return false
	}
	defer in.Close()
	if info, err := in.Stat(); err != nil || !info.Mode().IsRegular() || info.Size() != f.Size {
		return false
	}
	h := sha256.New()
	if _, err := io.Copy(h, in); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == f.SHA256
}

// Store is the folder the launcher keeps the game in. Each version has a
// folder of its own, and a small file says which is in use.
type Store struct {
	Dir string
}

func (st Store) versionDir(version string) string { return filepath.Join(st.Dir, "versions", version) }

// VersionDir gives the folder that the files of a version are kept in.
func (st Store) VersionDir(version string) string { return st.versionDir(version) }

// Current gives the version in use, and "" when there is none.
func (st Store) Current() string {
	data, err := os.ReadFile(filepath.Join(st.Dir, "current"))
	v := strings.TrimSpace(string(data))
	if err != nil || !versionForm.MatchString(v) {
		return ""
	}
	return v
}

// Path gives where a file of the version in use is, and whether it is
// there.
func (st Store) Path(name string) (string, bool) {
	v := st.Current()
	if v == "" || !nameForm.MatchString(name) {
		return "", false
	}
	p := filepath.Join(st.versionDir(v), name)
	if info, err := os.Stat(p); err != nil || !info.Mode().IsRegular() {
		return "", false
	}
	return p, true
}

// Install fetches a file of a release and makes that release the version
// in use. A release older than the version in use is refused: an old
// release with a known fault is still signed, and must not be put back by
// whoever serves the files. The version before is left on disk and noted
// as the one to go back to. A version that was rejected is refused.
func (st Store) Install(ctx context.Context, s Source, m *Manifest, f File, progress func(done, of int64)) (string, error) {
	if m.Version == st.Rejected() {
		return "", ErrRejected
	}
	if cur := st.Current(); cur != "" {
		if c, err := Compare(m.Version, cur); err != nil {
			return "", err
		} else if c < 0 {
			return "", ErrOlder
		}
	}
	path, err := s.Fetch(ctx, f, st.versionDir(m.Version), progress)
	if err != nil {
		return "", err
	}
	// Another launcher may have rejected this release or installed a newer
	// one while this launcher was downloading. Check again before changing
	// which version is in use.
	if m.Version == st.Rejected() {
		return "", ErrRejected
	}
	if cur := st.Current(); cur != "" {
		if c, err := Compare(m.Version, cur); err != nil {
			return "", err
		} else if c < 0 {
			return "", ErrOlder
		}
	}
	// The version before is remembered, to go back to if this one does
	// not start.
	if cur := st.Current(); cur != "" && cur != m.Version {
		if err := st.write("previous", cur); err != nil {
			return "", err
		}
	}
	if err := st.write("current", m.Version); err != nil {
		return "", err
	}
	if bad := st.Rejected(); bad != "" {
		if c, err := Compare(m.Version, bad); err == nil && c > 0 {
			st.Forgive() // a newer version is in use: the old fault is over
		}
	}
	return path, nil
}
