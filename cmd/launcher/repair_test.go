package main

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/update"
)

func TestADamagedGameIsRepaired(t *testing.T) {
	f, s, _ := newFlow(t)
	upTo(t, f, s, "0.2.0")
	name := update.FileName(update.Client, "windows", "amd64")
	path := f.status().path
	asked := s.asked[name]

	// Whole: a check downloads nothing.
	f.run(context.Background())
	if s.asked[name] != asked || !strings.Contains(f.status().note, "is the newest") {
		t.Fatalf("a whole game: asked %d times more, %q", s.asked[name]-asked, f.status().note)
	}
	for what, damage := range map[string]func(){
		"a changed file": func() { os.WriteFile(path, []byte("the game, 0.2.O"), 0o755) },
		"a cut file":     func() { os.WriteFile(path, []byte("the"), 0o755) },
	} {
		damage()
		f.run(context.Background())
		st := f.status()
		if data, _ := os.ReadFile(path); st.stage != ready || string(data) != "the game, 0.2.0" || !strings.Contains(st.note, "was repaired") {
			t.Errorf("%s: %+v", what, st)
		}
	}
	// A repair that cannot be done says so, and the launcher still has a
	// game to try.
	os.WriteFile(path, []byte("broken"), 0o755)
	delete(s.files, name)
	f.run(context.Background())
	if st := f.status(); st.stage != ready || !strings.Contains(st.note, "damaged and could not be fetched again") {
		t.Errorf("a repair that cannot be done: %+v", st)
	}
	// With no release to be had there is nothing to check against: the
	// game on disk is played as it is.
	s.files = nil
	f.run(context.Background())
	if st := f.status(); st.stage != ready || !strings.Contains(st.note, "which is installed") {
		t.Errorf("offline: %+v", st)
	}
}

func TestAMissingServerDoesNotSkipRepairingTheGame(t *testing.T) {
	f, s, _ := newFlow(t)
	s.publishAll("0.2.0", map[string]string{update.Client: "game 2", update.Server: "server 2"})
	f.run(context.Background())
	st := f.status()
	if st.stage != ready {
		t.Fatalf("installing the version: %+v", st)
	}
	if err := os.WriteFile(st.path, []byte("broken"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(st.server); err != nil {
		t.Fatal(err)
	}

	f.run(context.Background())
	st = f.status()
	game, _ := os.ReadFile(st.path)
	server, _ := os.ReadFile(st.server)
	if st.stage != ready || string(game) != "game 2" || string(server) != "server 2" || !strings.Contains(st.note, "was repaired") {
		t.Errorf("after repairing a damaged game and missing server: %+v, game %q, server %q", st, game, server)
	}
}

func TestWhyADownloadDidNotEnd(t *testing.T) {
	if got := notGot(update.ErrSpace); !strings.Contains(got, "not enough room") {
		t.Errorf("no room: %q", got)
	}
	if got := notGot(context.Canceled); !strings.Contains(got, "goes on from there") {
		t.Errorf("a broken link: %q", got)
	}
}
