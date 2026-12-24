package server

import (
	"bytes"
	"errors"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

func progressIn(events []proto.Event) (out []proto.Progress) {
	for _, e := range events {
		if p, ok := e.(proto.Progress); ok {
			out = append(out, p)
		}
	}
	return out
}

// lastProgress gives the last Progress a player was told, and fails when
// there is none.
func lastProgress(t *testing.T, s *Server, who int) proto.Progress {
	t.Helper()
	got := progressIn(s.Events(who))
	if len(got) == 0 {
		t.Fatal("no Progress was told")
	}
	return got[len(got)-1]
}

// grow gives a player's weapon family in hand enough XP for a level.
func grow(s *Server, who, level int) {
	p := s.at(who)
	for p.char.Weapons[p.char.Hand].Level < level {
		p.char.Gain(s.tuning(), 50)
	}
}

func saveAndLoad(t *testing.T, s *Server) *Server {
	t.Helper()
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	return loaded
}

func TestANewKeeperIsToldLevelOne(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	got := progressIn(joinEvents(t, s, "Ann"))
	if len(got) != 1 || got[0].Character != progress.New() || got[0].XP != 0 {
		t.Fatalf("Ann was told %+v, want a new keeper once", got)
	}
}

func TestSparringGivesCappedXPToEveryKeeperInTheRun(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	s.clock = func() int64 { return 20000 }
	ann, bob := who[0], who[1]
	s.Handle(ann, proto.Spar{Act: proto.SparStart})
	passTo(s, sparBanner)
	freeze(s)
	passTo(s, sparBanner+sparCue)
	s.Events(ann)
	s.Events(bob)
	s.Snapshot()
	beat(t, s, ann, s.spar.foes[0].id)
	tu := s.tuning()
	for _, w := range who {
		got := lastProgress(t, s, w)
		if got.XP != tu.Awards.SparEnemy || got.Character.XP != tu.Awards.SparEnemy || got.Character.Weapons[progress.SwordShield].XP != tu.Awards.SparEnemy {
			t.Errorf("player %d was told %+v", w, got)
		}
	}
	if !s.Changed() {
		t.Error("Sparring XP did not mark the world to be saved")
	}
	// At the day's cap a defeat gives nothing and tells nothing.
	s.at(bob).char.SparXP = tu.Awards.SparDailyCap
	s.Handle(ann, proto.Stance{Fighting: true})
	s.Events(bob)
	beat(t, s, ann, s.spar.foes[0].id)
	if got := progressIn(s.Events(bob)); len(got) != 0 {
		t.Errorf("at the cap Bob was told %+v", got)
	}
}

func TestProgressIsSavedAndToldOnJoining(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	p.char.Hand = progress.Bow
	grow(s, ann.who, 6)
	p.char.Weapons[progress.Bow].Perks[1] = 1 // from before Twists
	s.Handle(ann.who, proto.PickTwist{Type: progress.Bow, At: 1, Choice: 2})
	want := p.char
	if want.Weapons[progress.Bow].Twists.Picks[1] != 2 {
		t.Fatal("the Twist was not picked")
	}
	loaded := saveAndLoad(t, s)
	if loaded.players[0].char != want {
		t.Fatalf("progress loaded as %+v, want %+v", loaded.players[0].char, want)
	}
	got := progressIn(joinEvents(t, loaded, "Ann"))
	if len(got) != 1 || got[0].Character != want {
		t.Errorf("on joining again Ann was told %+v", got)
	}
}

func TestASavedProgressThatIsNotOneIsRefused(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.at(ann.who).char.Level = progress.MaxLevel + 1
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(saved.Bytes()), 0); !errors.Is(err, ErrSave) {
		t.Errorf("loading a save with a keeper at level 11: %v", err)
	}
}
