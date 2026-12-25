package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// Serve signed releases in memory so tests can control the order of responses.
type liveSite struct{ *site }

func (s liveSite) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	s.ServeHTTP(w, r)
	return w.Result(), nil
}

func liveFlow(t *testing.T) (*flow, *site) {
	s := &site{asked: map[string]int{}}
	return &flow{
		ctx:    context.Background(),
		store:  update.Store{Dir: t.TempDir()},
		source: update.Source{Base: "https://release.test", Client: &http.Client{Transport: liveSite{s}}},
		keys:   []ed25519.PublicKey{priv.Public().(ed25519.PublicKey)},
		os:     "windows", arch: "amd64",
	}, s
}

// liveUI gives a launcher left open on version 0.1.0.
func liveUI(t *testing.T) (*ui, *flow, *site) {
	t.Helper()
	f, s := liveFlow(t)
	upTo(t, f, s, "0.1.0")
	return newUI(f, f.store.Dir), f, s
}

// lookNow waits for a look to end, and for the window to take what it found.
func lookNow(t *testing.T, u *ui, begin func()) status {
	t.Helper()
	begin()
	wait(t, "the look to end", func() bool {
		u.f.mu.Lock()
		defer u.f.mu.Unlock()
		return !u.f.looking && !u.f.running
	})
	u.keepUp(time.Now())
	return u.f.status()
}

func ageLook(f *flow, by time.Duration) {
	f.mu.Lock()
	f.lookedAt = time.Now().Add(-by)
	f.mu.Unlock()
}

func TestAnOpenLauncherFindsANewVersionByItself(t *testing.T) {
	u, f, s := liveUI(t)
	game := update.FileName(update.Client, "windows", "amd64")
	s.publish("0.2.0", "the game, 0.2.0", priv)

	// Too soon: nothing is asked.
	lists := s.asked["manifest.json"]
	if st := lookNow(t, u, func() { u.keepUp(time.Now()) }); st.newer != "" || s.asked["manifest.json"] != lists {
		t.Fatalf("a look right after a check: %+v", st)
	}
	ageLook(f, lookEvery)
	st := lookNow(t, u, func() { u.keepUp(time.Now()) })
	if st.stage != ready || st.version != "0.1.0" || st.newer != "0.2.0" || s.asked[game] != 1 || u.msg != "" {
		t.Fatalf("after a look: %+v, the game asked for %d times, told %q", st, s.asked[game], u.msg)
	}
	if label, can := u.playLabel(st); label != "UPDATE" || !can {
		t.Errorf("PLAY reads %q, %v", label, can)
	}

	// While something runs, nothing is replaced.
	u.srv = &proc{}
	if label, _ := u.playLabel(st); label != "PLAY" {
		t.Errorf("PLAY reads %q while hosting", label)
	}
	if _, _, press := versionLine(st, false); press {
		t.Error("the version line can be pressed while hosting")
	}
	if u.update(); f.status().stage != ready || f.status().newer != "0.2.0" {
		t.Errorf("an update began while hosting: %+v", f.status())
	}
	u.srv = nil

	// PLAY gets it, and starts nothing on the old version meanwhile.
	u.alone()
	if u.game != nil || u.srv != nil {
		t.Error("the old version was started")
	}
	if st = settle(t, f); st.stage != ready || st.version != "0.2.0" || st.newer != "" {
		t.Fatalf("after UPDATE: %+v", st)
	}
	if label, _ := u.playLabel(st); label != "PLAY" {
		t.Errorf("after the update PLAY reads %q", label)
	}
}

func TestAGameThatEndsLooksForANewVersion(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "the game, 0.2.0", priv)
	u.waiting = true
	u.keepUp(time.Now())
	u.waiting = false
	ageLook(f, lookSoon)
	if st := lookNow(t, u, func() { u.keepUp(time.Now()) }); st.newer != "0.2.0" {
		t.Errorf("after a game: %+v", st)
	}
}

func TestAskingForAnUpdateIsAnswered(t *testing.T) {
	u, f, s := liveUI(t)
	if lookNow(t, u, u.checkNow); u.msgBad || !strings.Contains(u.msg, "no newer version") {
		t.Errorf("with nothing new: told %q", u.msg)
	}
	good := s.files
	s.files = nil
	if st := lookNow(t, u, u.checkNow); !u.msgBad || !strings.Contains(u.msg, "online") || st.stage != ready || st.version != "0.1.0" {
		t.Errorf("with no network: told %q, %+v", u.msg, st)
	}
	// Started with no network, which came back.
	f.run(context.Background())
	if st := f.status(); st.behind != offline {
		t.Fatalf("a check with no network: %+v", st)
	}
	s.files = good
	if st := lookNow(t, u, u.checkNow); st.behind != "" {
		t.Errorf("the network came back: %+v", st)
	}
	s.publish("0.2.0", "the game, 0.2.0", priv)
	if st := lookNow(t, u, u.checkNow); st.newer != "0.2.0" || !strings.Contains(u.msg, "0.2.0 is out") {
		t.Errorf("with a new version: told %q, %+v", u.msg, st)
	}
	// An update that cannot be had gives PLAY back.
	s.files[update.FileName(update.Client, "windows", "amd64")] = "something else...."
	u.update()
	st := settle(t, f)
	if label, can := u.playLabel(st); label != "PLAY" || !can || st.version != "0.1.0" {
		t.Errorf("after an update that failed: %q %v %+v", label, can, st)
	}
}

func TestAVersionThatDidNotStartOrIsOlderIsNotOffered(t *testing.T) {
	u, f, s := liveUI(t)
	upTo(t, f, s, "0.2.0")
	if !u.goBack("0.2.0") {
		t.Fatal("not gone back")
	}
	settle(t, f)
	if st := lookNow(t, u, u.checkNow); st.newer != "" || st.rejected != "0.2.0" {
		t.Errorf("the rejected version: %+v", st)
	}
	s.publish("0.0.9", "old", priv)
	if st := lookNow(t, u, u.checkNow); st.newer != "" {
		t.Errorf("an older version: %+v", st)
	}
}

func TestNoGameWaitsForUpdate(t *testing.T) {
	for _, manual := range []bool{false, true} {
		f, s := liveFlow(t)
		f.run(f.ctx)
		u := newUI(f, f.store.Dir)
		s.publish("0.1.0", "the game, 0.1.0", priv)
		begin := u.checkNow
		if !manual {
			ageLook(f, lookEvery)
			begin = func() { u.keepUp(time.Now()) }
		}
		st := lookNow(t, u, begin)
		if label, can := u.playLabel(st); label != "UPDATE" || !can || st.stage != failed || st.newer != "0.1.0" || f.store.Current() != "" || s.asked[update.FileName(update.Client, f.os, f.arch)] != 0 {
			t.Fatalf("manual=%v: expected an offer only, got %+v", manual, st)
		}
		u.alone()
		if st := settle(t, f); st.stage != ready || st.version != "0.1.0" {
			t.Fatalf("after UPDATE: %+v", st)
		}
	}
}

func TestLateLookDoesNotUndoFailedUpdate(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "game", priv)
	lookNow(t, u, u.checkNow)
	m, err := f.source.Latest(f.ctx, f.keys)
	if err != nil {
		t.Fatal(err)
	}
	// A second look has fetched its manifest but has yet to deliver it.
	f.looking, f.owed = true, true
	s.files = nil
	u.update()
	settle(t, f)
	f.looked(m, nil)
	if label, can := u.playLabel(f.status()); label != "PLAY" || !can || f.answered() != nil {
		t.Fatalf("late look replaced fallback: %+v", f.status())
	}
}

func TestGameExitWhileHostingLooksAgain(t *testing.T) {
	u, f, s := liveUI(t)
	u.game, u.srv = &proc{}, &proc{}
	u.keepUp(time.Now())
	u.game = nil
	s.publish("0.2.0", "game", priv)
	ageLook(f, lookSoon)
	if st := lookNow(t, u, func() { u.keepUp(time.Now()) }); st.newer != "0.2.0" || u.srv == nil {
		t.Fatalf("still hosting: %+v", st)
	}
}

func TestLookWithdrawsOfferWithoutMatchingClient(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "game", priv)
	lookNow(t, u, u.checkNow)
	f.looked(&update.Manifest{Version: "0.3.0", Files: []update.File{{Kind: update.Client, OS: "linux", Arch: "amd64"}}}, nil)
	if st := f.status(); st.newer != "" {
		t.Fatalf("obsolete offer: %+v", st)
	}
}

func TestLookChecksOtherLaunchersInstall(t *testing.T) {
	u, f, s := liveUI(t)
	other, site2 := liveFlow(t)
	other.store = f.store
	upTo(t, other, site2, "0.3.0")
	s.publish("0.2.0", "game", priv)
	if st := lookNow(t, u, u.checkNow); st.newer != "" {
		t.Fatalf("older than installed: %+v", st)
	}
}

// A launcher that an older one started does not swap in its first check,
// and does when it is still open at the next release.
func TestASwappedLauncherCanUpdateItselfLater(t *testing.T) {
	f, s := liveFlow(t)
	f.ctx, f.launcher, f.swapped = context.Background(), "0.1.0", true
	swaps := 0
	f.swap = func(string) error { swaps++; return errors.New("not in a test") }
	withLauncher := func(v string) {
		s.publish(v, "the game, "+v, priv)
		s.addLauncher(t, "the launcher, "+v)
	}
	withLauncher("0.2.0")
	if f.run(f.ctx); swaps != 0 || f.status().version != "0.2.0" {
		t.Fatalf("the first check: %d swaps, %+v", swaps, f.status())
	}
	withLauncher("0.3.0")
	u := newUI(f, f.store.Dir)
	lookNow(t, u, u.checkNow)
	u.update()
	if st := settle(t, f); swaps != 1 || st.version != "0.3.0" {
		t.Errorf("UPDATE: %d swaps, %+v", swaps, st)
	}
}

// addLauncher adds a launcher for a Windows PC to the release on the site.
func (s *site) addLauncher(t *testing.T, body string) {
	t.Helper()
	var m update.Manifest
	if err := json.Unmarshal([]byte(s.files["manifest.json"]), &m); err != nil {
		t.Fatal(err)
	}
	name, sum := update.FileName(update.Launcher, "windows", "amd64"), sha256.Sum256([]byte(body))
	m.Files = append(m.Files, update.File{Name: name, Kind: update.Launcher, OS: "windows", Arch: "amd64", Size: int64(len(body)), SHA256: hex.EncodeToString(sum[:])})
	data, _ := json.Marshal(m)
	s.files["manifest.json"], s.files["manifest.json.sig"], s.files[name] = string(data), string(update.Sign(data, priv)), body
}

func TestUpdateRechecksRejectionAfterOffer(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "game", priv)
	lookNow(t, u, u.checkNow)
	other, site2 := liveFlow(t)
	other.store = f.store
	upTo(t, other, site2, "0.2.0")
	if _, err := other.store.Reject("0.2.0"); err != nil {
		t.Fatal(err)
	}
	s.addLauncher(t, "launcher")
	swapped := false
	f.launcher = "0.1.0"
	f.swap = func(string) error { swapped = true; return nil }
	before := s.asked["manifest.json"]
	u.update()
	if st := settle(t, f); st.newer != "" || st.stage != ready || swapped || s.asked["manifest.json"] != before {
		t.Fatalf("began an update for a rejected release: %+v", st)
	}
}

// Home, a world's card and the button over the player all lead to the
// update, and none of them starts the old version.
func TestEveryPlaceThatOffersTheUpdateGetsIt(t *testing.T) {
	for name, press := range map[string]func(*ui){
		"PLAY on Home":     func(u *ui) { u.alone() },
		"a world's card":   func(u *ui) { u.playWorld(u.world) },
		"over the sidebar": func(u *ui) { u.tryUpdate(u.f.status()) },
	} {
		u, f, s := liveUI(t)
		s.publish("0.2.0", "the game, 0.2.0", priv)
		st := lookNow(t, u, func() { u.f.look(false) })
		if line, bad := u.homeLine(st); line != "Version 0.2.0 is out. Press UPDATE to get it." || bad {
			t.Errorf("Home says %q", line)
		}
		u.at = atWorlds
		if hints := u.keyHints(); hints[0][1] != "Update" {
			t.Errorf("Enter on Worlds: %v", hints)
		}
		press(u)
		if u.game != nil || u.srv != nil {
			t.Errorf("%s started the old version", name)
		}
		if st = settle(t, f); st.stage != ready || st.version != "0.2.0" || st.newer != "" {
			t.Errorf("%s: %+v", name, st)
		}
		if hints := u.keyHints(); hints[0][1] != "Play" {
			t.Errorf("%s: Enter on Worlds after the update: %v", name, hints)
		}
	}
}

// A download that fails is not taken for no network: Home says why, and
// the sidebar has Try again.
func TestHomeShowsFailedDownload(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "game", priv)
	lookNow(t, u, u.checkNow)
	delete(s.files, update.FileName(update.Client, f.os, f.arch))
	u.update()
	st := settle(t, f)
	if line, _ := u.homeLine(st); !strings.Contains(line, "could not be downloaded") || st.behind == offline {
		t.Fatalf("Home says %q, %+v", line, st)
	}
}

// A new version that crashes while others play on this launcher's server
// does not begin a check, which could start a newer launcher and stop it.
func TestGoingBackWhileHostingDoesNotUpdate(t *testing.T) {
	u, f, s := liveUI(t)
	upTo(t, f, s, "0.2.0")
	s.publish("0.3.0", "the game, 0.3.0", priv)
	s.addLauncher(t, "the launcher, 0.3.0")
	f.launcher = "0.2.0"
	f.swap = func(string) error { t.Error("the launcher was replaced while hosting"); return nil }
	u.srv = &proc{}
	if !u.goBack("0.2.0") {
		t.Fatal("not gone back")
	}
	settle(t, f)
	ageLook(f, lookEvery)
	if st := lookNow(t, u, func() { u.keepUp(time.Now()) }); st.stage != ready || st.version != "0.1.0" || st.newer != "0.3.0" {
		t.Errorf("while hosting: %+v", st)
	}
}

// A host who joins a newer server is turned away. Looking for the newer
// version must not put a new launcher in place, which stops their server.
func TestTurnedAwayWhileHostingOnlyLooks(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.3.0", "the game, 0.3.0", priv)
	s.addLauncher(t, "the launcher, 0.3.0")
	f.launcher = "0.2.0"
	f.swap = func(string) error { t.Error("the launcher was replaced while hosting"); return nil }
	u.srv = &proc{}
	if st := lookNow(t, u, u.olderGame); st.stage != ready || st.newer != "0.3.0" || u.srv == nil {
		t.Errorf("while hosting: %+v", st)
	}
}

// slowEnd is a download that sends a part and then waits to be stopped,
// and a disk that takes a moment to keep what came.
type slowEnd struct {
	liveSite
	name  string
	begun chan struct{}
}

func (d slowEnd) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Path != "/"+d.name {
		return d.liveSite.RoundTrip(r)
	}
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: &slowBody{ctx: r.Context(), begun: d.begun}}, nil
}

type slowBody struct {
	ctx   context.Context
	begun chan struct{}
	sent  bool
}

func (b *slowBody) Read(p []byte) (int, error) {
	if !b.sent {
		b.sent = true
		return copy(p, "the g"), nil
	}
	close(b.begun)
	<-b.ctx.Done()
	time.Sleep(50 * time.Millisecond)
	return 0, b.ctx.Err()
}

func (b *slowBody) Close() error { return nil }

// Closing the launcher during an UPDATE keeps what was downloaded.
func TestClosingDuringAnUpdateKeepsWhatCame(t *testing.T) {
	u, f, s := liveUI(t)
	s.publish("0.2.0", "the game, 0.2.0", priv)
	lookNow(t, u, u.checkNow)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	name, begun := update.FileName(update.Client, f.os, f.arch), make(chan struct{})
	f.ctx, f.source.Client.Transport = ctx, slowEnd{liveSite{s}, name, begun}
	u.update()
	<-begun
	cancel() // the window was closed
	f.rest(3 * time.Second)
	parts, _ := filepath.Glob(filepath.Join(f.store.VersionDir("0.2.0"), "*part*"))
	if len(parts) != 1 {
		all, _ := filepath.Glob(filepath.Join(f.store.VersionDir("0.2.0"), "*"))
		t.Errorf("what is left of the download: %v", all)
	}
}

func TestTryAgainTakesTheWaitingWordsAway(t *testing.T) {
	u, f, _ := liveUI(t)
	u.say("Looking for a newer version…", false)
	u.tryUpdate(status{stage: ready, version: "0.1.0", behind: updateFailed})
	settle(t, f)
	if u.msg != "" {
		t.Errorf("still says %q", u.msg)
	}
}
