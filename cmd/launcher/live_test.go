package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/TysonLabs/emberkeep/internal/update"
)

// liveUI gives a launcher left open on version 0.1.0.
func liveUI(t *testing.T) (*ui, *flow, *site) {
	t.Helper()
	f, s, _ := newFlow(t)
	f.ctx = context.Background()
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

func TestALauncherWithNoGameGetsOneWhenItCan(t *testing.T) {
	f, s, _ := newFlow(t)
	f.ctx = context.Background()
	f.run(f.ctx)
	if f.status().stage != failed {
		t.Fatalf("%+v", f.status())
	}
	u := newUI(f, f.store.Dir)
	s.publish("0.1.0", "the game, 0.1.0", priv)
	ageLook(f, lookEvery)
	u.keepUp(time.Now())
	wait(t, "the game to come", func() bool { return f.status().stage == ready })
}

// A launcher that an older one started does not swap in its first check,
// and does when it is still open at the next release.
func TestASwappedLauncherCanUpdateItselfLater(t *testing.T) {
	f, s, _ := newFlow(t)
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
