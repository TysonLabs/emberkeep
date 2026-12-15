package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cut is a body that gives some bytes and then breaks, as a link that
// drops does.
type cut struct {
	r    io.Reader
	left int
}

func (c *cut) Read(p []byte) (int, error) {
	if c.left <= 0 {
		return 0, errors.New("the link broke")
	}
	if len(p) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= n
	return n, err
}
func (c *cut) Close() error { return nil }

// host serves one file as a release server does. ranges says whether it
// can give the rest of a file; breakAt, if not 0, breaks each answer
// after that many bytes. asked lists the Range header of each request.
type host struct {
	body    string
	ranges  bool
	breakAt int
	asked   []string
}

func (h *host) source() Source {
	return Source{Base: "https://release.invalid", Client: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
		h.asked = append(h.asked, req.Header.Get("Range"))
		body, status, header := h.body, http.StatusOK, make(http.Header)
		var from int
		if r := req.Header.Get("Range"); r != "" && h.ranges {
			fmt.Sscanf(r, "bytes=%d-", &from)
			if from >= len(h.body) {
				return &http.Response{StatusCode: http.StatusRequestedRangeNotSatisfiable, Status: "416", Body: io.NopCloser(strings.NewReader("")), Header: header}, nil
			}
			body, status = h.body[from:], http.StatusPartialContent
			header.Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(h.body)-1, len(h.body)))
		}
		var rc io.ReadCloser = io.NopCloser(strings.NewReader(body))
		if h.breakAt > 0 {
			rc = &cut{r: strings.NewReader(body), left: h.breakAt}
		}
		return &http.Response{StatusCode: status, Status: fmt.Sprint(status), Body: rc, Header: header}, nil
	})}}
}

func bigFile() (string, File) {
	body := strings.Repeat("the game, a long one. ", 20000) // 440 KB
	return body, File{Name: "emberkeep-darwin-arm64", Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len(body)), SHA256: hashOf(body)}
}

func listed(t *testing.T, dir string) []string {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out
}

func TestADownloadThatStoppedIsGoneOnWith(t *testing.T) {
	body, f := bigFile()
	dir := t.TempDir()
	h := &host{body: body, ranges: true, breakAt: 100_000}
	ctx := context.Background()

	if _, err := h.source().Fetch(ctx, f, dir, nil); err == nil || errors.Is(err, ErrFile) {
		t.Fatalf("a link that broke: %v", err)
	}
	if got := listed(t, dir); len(got) != 1 || got[0] != partName(f) {
		t.Fatalf("after the break the folder holds %v", got)
	}
	if info, _ := os.Stat(filepath.Join(dir, partName(f))); info.Size() != 100_000 {
		t.Fatalf("the part is %d bytes", info.Size())
	}
	// The next time only the rest is asked for, and progress starts from
	// what there was.
	h.breakAt = 0
	var first int64 = -1
	path, err := h.source().Fetch(ctx, f, dir, func(done, of int64) {
		if first < 0 {
			first = done
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); string(data) != body {
		t.Error("the file that was gone on with is not the game")
	}
	if h.asked[len(h.asked)-1] != "bytes=100000-" || first != 100_000 {
		t.Errorf("asked for %q; progress began at %d", h.asked[len(h.asked)-1], first)
	}
	if got := listed(t, dir); len(got) != 1 || got[0] != f.Name {
		t.Errorf("afterwards the folder holds %v", got)
	}
}

func TestGoingOnWhenItCannotBeDone(t *testing.T) {
	body, f := bigFile()
	ctx := context.Background()
	for name, c := range map[string]struct {
		part   string
		ranges bool
	}{
		"a server that cannot give the rest":   {body[:50_000], false},
		"a part that is not of this file":      {strings.Repeat("x", 50_000), true},
		"a part longer than the file":          {body + "more", true},
		"a part that is the whole file":        {body, true},
		"a part that is the whole, wrong file": {strings.Repeat("y", len(body)), true},
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, partName(f)), []byte(c.part), 0o644)
		h := &host{body: body, ranges: c.ranges}
		path, err := h.source().Fetch(ctx, f, dir, nil)
		if err != nil {
			// A part with the wrong bytes is found out by the hash, and is
			// not kept: the next time begins again and ends well.
			if !errors.Is(err, ErrFile) {
				t.Errorf("%s: %v", name, err)
				continue
			}
			if got := listed(t, dir); len(got) != 0 {
				t.Errorf("%s: a wrong download left %v", name, got)
			}
			if path, err = h.source().Fetch(ctx, f, dir, nil); err != nil {
				t.Errorf("%s, the second time: %v", name, err)
				continue
			}
		}
		if data, _ := os.ReadFile(path); string(data) != body {
			t.Errorf("%s: the file is not the game", name)
		}
		if got := listed(t, dir); len(got) != 1 {
			t.Errorf("%s: the folder holds %v", name, got)
		}
	}
	// A file from another release has another part: it is not touched.
	dir := t.TempDir()
	other := File{Name: f.Name, Size: 5, SHA256: hashOf("other")}
	os.WriteFile(filepath.Join(dir, partName(other)), []byte("oth"), 0o644)
	if _, err := (&host{body: body, ranges: true}).source().Fetch(ctx, f, dir, nil); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, partName(other))); string(data) != "oth" {
		t.Error("the part of another file was touched")
	}
}

func TestNoDownloadWithoutRoomForIt(t *testing.T) {
	body, f := bigFile()
	dir := t.TempDir()
	old := free
	defer func() { free = old }()
	h := &host{body: body, ranges: true}

	free = func(string) (uint64, error) { return uint64(f.Size) + SpaceMargin - 1, nil }
	if _, err := h.source().Fetch(context.Background(), f, dir, nil); !errors.Is(err, ErrSpace) {
		t.Fatalf("with a byte too little room: %v", err)
	}
	if len(h.asked) != 0 || len(listed(t, dir)) != 0 {
		t.Errorf("without room: asked %v, left %v", h.asked, listed(t, dir))
	}
	// A part counts: only the rest needs room. And the part is kept.
	os.WriteFile(filepath.Join(dir, partName(f)), []byte(body[:300_000]), 0o644)
	free = func(string) (uint64, error) { return uint64(f.Size) - 300_000 + SpaceMargin - 1, nil }
	if _, err := h.source().Fetch(context.Background(), f, dir, nil); !errors.Is(err, ErrSpace) {
		t.Fatalf("with a part and too little room: %v", err)
	}
	if got := listed(t, dir); len(got) != 1 || got[0] != partName(f) {
		t.Errorf("the part was not kept: %v", got)
	}
	free = func(string) (uint64, error) { return uint64(f.Size) - 300_000 + SpaceMargin, nil }
	if _, err := h.source().Fetch(context.Background(), f, dir, nil); err != nil {
		t.Errorf("with just room enough: %v", err)
	}
	// A disk that cannot be asked does not stop a download.
	free = func(string) (uint64, error) { return 0, errors.New("no such call") }
	if _, err := h.source().Fetch(context.Background(), f, t.TempDir(), nil); err != nil {
		t.Errorf("with a disk that cannot be asked: %v", err)
	}
	// The real call answers for a real folder.
	if room, err := old(dir); err != nil || room == 0 {
		t.Errorf("the room on this disk: %d, %v", room, err)
	}
}

func TestCheckingTheFilesOfTheVersionInUse(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if err := put(t, st, "0.2.0"); err != nil {
		t.Fatal(err)
	}
	game := File{Name: "emberkeep-darwin-arm64", Kind: Client, OS: "darwin", Arch: "arm64", Size: int64(len("this is the game")), SHA256: hashOf("this is the game")}
	server := File{Name: "emberkeep-server-darwin-arm64", Kind: Server, OS: "darwin", Arch: "arm64", Size: 6, SHA256: hashOf("server")}
	m := &Manifest{Version: "0.2.0", Files: []File{game, server, {Name: "emberkeep-windows-amd64.exe", Kind: Client, OS: "windows", Arch: "amd64", Size: 3, SHA256: hashOf("win")}}}
	names := func(fs []File) string {
		var out []string
		for _, f := range fs {
			out = append(out, f.Name)
		}
		return strings.Join(out, " ")
	}
	// The server program is not there yet; files for other computers do not count.
	if wrong, err := st.Check(m, "darwin", "arm64"); err != nil || names(wrong) != server.Name {
		t.Fatalf("at first: %q, %v", names(wrong), err)
	}
	os.WriteFile(filepath.Join(st.versionDir("0.2.0"), server.Name), []byte("server"), 0o755)
	if wrong, _ := st.Check(m, "darwin", "arm64"); len(wrong) != 0 {
		t.Fatalf("whole: %q", names(wrong))
	}
	path := filepath.Join(st.versionDir("0.2.0"), game.Name)
	for what, damage := range map[string]func(){
		"a changed byte":  func() { os.WriteFile(path, []byte("this is the gamE"), 0o755) },
		"a shorter file":  func() { os.WriteFile(path, []byte("this"), 0o755) },
		"a folder for it": func() { os.Remove(path); os.Mkdir(path, 0o755) },
		"no file":         func() { os.Remove(path) },
	} {
		damage()
		if wrong, _ := st.Check(m, "darwin", "arm64"); names(wrong) != game.Name {
			t.Errorf("%s: %q", what, names(wrong))
		}
	}
	// Only the release of the version in use says anything.
	if _, err := st.Check(&Manifest{Version: "0.3.0", Files: m.Files}, "darwin", "arm64"); err == nil {
		t.Error("a release of another version was checked against")
	}
	if _, err := st.Check(nil, "darwin", "arm64"); err == nil {
		t.Error("no release was checked against")
	}
}

func TestOldPartsAreClearedAwayInTheEnd(t *testing.T) {
	st := Store{Dir: filepath.Join(t.TempDir(), "Emberkeep")}
	if err := put(t, st, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	young := filepath.Join(st.versionDir("0.1.0"), ".part-aaaaaaaaaaaaaaaa")
	old := filepath.Join(st.versionDir("0.1.0"), ".part-bbbbbbbbbbbbbbbb")
	foreign := filepath.Join(st.versionDir("0.1.0"), ".part-player-notes")
	for p, when := range map[string]time.Time{young: now.Add(-PartAge / 2), old: now.Add(-PartAge - time.Hour)} {
		os.WriteFile(p, []byte("x"), 0o644)
		os.Chtimes(p, when, when)
	}
	os.WriteFile(foreign, []byte("not the launcher's"), 0o644)
	os.Chtimes(foreign, now.Add(-PartAge-time.Hour), now.Add(-PartAge-time.Hour))
	if n := st.Tidy(now); n != 1 {
		t.Errorf("cleared %d things", n)
	}
	if _, err := os.Stat(young); err != nil {
		t.Error("a part of this week is gone")
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("a part of last week is still there")
	}
	if data, err := os.ReadFile(foreign); err != nil || string(data) != "not the launcher's" {
		t.Errorf("a player's file was changed: %q, %v", data, err)
	}
}
