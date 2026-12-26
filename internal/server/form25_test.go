package server

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// A world of an older form opens in form 25 with everything it had, no
// waystone lit, no best times, every keeper arrived and every door shut
// (checkFixture). The file as it was is kept.
func TestAnOlderWorldIsUpgradedToFormTwentyFive(t *testing.T) {
	t.Parallel()
	for _, w := range []struct {
		form uint64
		more string
	}{{18, "-picks"}, {23, "-home"}, {24, ""}, {24, "-home"}} {
		data, m := readWorld(t, w.form, w.more)
		path := filepath.Join(t.TempDir(), "world.emberkeep")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		s, err := LoadFile(path, 0)
		if err != nil {
			t.Fatal(err)
		}
		if kept, _ := os.ReadFile(OldFormBackup(path, int(w.form))); !bytes.Equal(kept, data) || s.UpgradedFrom() != int(w.form) {
			t.Errorf("form %d%s: upgraded from %d, or the file as it was is not kept", w.form, w.more, s.UpgradedFrom())
		}
		checkFixture(t, s, m, w.form)
		if err := s.Snapshot().SaveFile(path); err != nil {
			t.Fatal(err)
		}
		again, err := LoadFile(path, 0)
		if err != nil || again.UpgradedFrom() != 0 {
			t.Fatalf("form %d%s, saved again: %v", w.form, w.more, err)
		}
		checkFixture(t, again, m, w.form)
	}
}

func TestFormTwentyFiveIsKept(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	join(t, s, "Ann")
	join(t, s, "Bob")
	at := own(s, 1)
	s.waystones = feats.Waystones{"bubbling_bog"}
	s.bests = feats.Bests{{Boss: "crystal_troll", Heroic: true, MS: 5, Names: []string{"Ann"}}}
	s.players[0].arrival, s.players[1].arrival = feats.ArrivalNew, feats.ArrivalSeen
	door := world.Fitting{ID: 7, Open: true}
	if !s.world.AddFitting(at[0], at[1], at[2], door) {
		t.Fatal("the door was not added")
	}
	var buf bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got.waystones, s.waystones) || !reflect.DeepEqual(got.bests, s.bests) ||
		got.players[0].arrival != feats.ArrivalNew || got.players[1].arrival != feats.ArrivalSeen ||
		!slices.Equal(got.world.Fittings(at[0], at[1], at[2]), []world.Fitting{door}) {
		t.Errorf("loaded as %v, %v, %d, %d", got.waystones, got.bests, got.players[0].arrival, got.players[1].arrival)
	}
}

func TestADamagedFormTwentyFiveIsRefused(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	join(t, s, "Ann")
	best := feats.Best{Boss: "crystal_troll", MS: 5, Names: []string{"Ann"}}
	for name, c := range map[string]struct {
		change func(*Snapshot)
		says   string
	}{
		"too many waystones": {func(n *Snapshot) { n.lit = make(feats.Waystones, feats.MaxWaystones+1) }, "numbers"},
		"waystones twice":    {func(n *Snapshot) { n.lit = feats.Waystones{"bog", "bog"} }, "numbers"},
		"a best time twice":  {func(n *Snapshot) { n.bests = feats.Bests{best, best} }, "numbers"},
		"a long record":      {func(n *Snapshot) { n.lit = feats.Waystones{strings.Repeat("a", maxSavedWaystones)} }, "numbers"},
		"an arrival of 3":    {func(n *Snapshot) { n.players[0].arrival = feats.Arrivals }, "too big"},
	} {
		n := s.Snapshot()
		c.change(n)
		var buf bytes.Buffer
		if _, err := n.WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(&buf, 0); !errors.Is(err, ErrSave) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Until their features are built, the requests of protocol 36 change nothing,
// tell nobody anything, and leave nothing to save.
func TestTheRequestsOfProtocolThirtySixDoNothingYet(t *testing.T) {
	t.Parallel()
	s, ann, bob, at := fineTwo(t)
	if s.Handle(ann.who, proto.PlaceFitting{Cell: at, Fitting: fineBarrel}) != 1 {
		t.Fatal("the barrel was not placed")
	}
	ann.hear()
	bob.hear()
	saved := func() []byte {
		var buf bytes.Buffer
		if _, err := s.Snapshot().WriteTo(&buf); err != nil {
			t.Fatal(err)
		}
		return buf.Bytes()
	}
	before := saved()
	for _, r := range []proto.Request{
		proto.Block{On: true},
		proto.DuelAct{Act: proto.DuelAsk, Who: bob.who, Size: 1, EqualGear: true},
		proto.DuelAct{Act: -1, Who: 99, Size: 1 << 30},
		proto.HeroicAct{Boss: "crystal_troll", On: true},
		proto.Warp{Waystone: "mossy_meadowlands"},
		proto.Warp{Who: bob.who},
		proto.Ping{What: proto.PingLook},
		proto.ArrivalAct{Act: proto.ArrivalLight},
		proto.UseFitting{Cell: at, Fitting: fineBarrel, Open: true},
	} {
		if n := s.Handle(ann.who, r); n != 0 {
			t.Errorf("%+v changed %d blocks", r, n)
		}
		if s.Changed() {
			t.Errorf("%+v left something to save", r)
		}
		if a, b := s.Events(ann.who), s.Events(bob.who); len(a)+len(b) != 0 {
			t.Errorf("%+v told %v and %v", r, a, b)
		}
	}
	if !bytes.Equal(saved(), before) {
		t.Error("the world is not as it was")
	}
}

// A door is placed shut, whatever the request says; an open one is the same
// door to place over and to take.
func TestADoorIsPlacedShut(t *testing.T) {
	t.Parallel()
	s, ann, _, at := fineTwo(t)
	open := fineBarrel
	open.Open = true
	if s.Handle(ann.who, proto.PlaceFitting{Cell: at, Fitting: open}) != 1 {
		t.Fatal("it was not placed")
	}
	if got := s.world.Fittings(at[0], at[1], at[2]); !slices.Equal(got, []world.Fitting{fineBarrel}) {
		t.Fatalf("it is %+v", got)
	}
	s.world.TakeFitting(at[0], at[1], at[2], fineBarrel)
	s.world.AddFitting(at[0], at[1], at[2], open)
	if s.Handle(ann.who, proto.PlaceFitting{Cell: at, Fitting: fineBarrel}) != 0 {
		t.Error("the same door was placed twice")
	}
	if s.Handle(ann.who, proto.TakeFitting{Cell: at, Fitting: fineBarrel}) != 1 || len(s.world.Fittings(at[0], at[1], at[2])) != 0 {
		t.Error("the open door was not taken")
	}
}

// A new keeper has nothing of an arrival to see until #609 is built.
func TestANewKeeperHasArrived(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	join(t, s, "Ann")
	if got := s.players[0].arrival; got != feats.ArrivalDone {
		t.Errorf("their arrival is %d", got)
	}
}

func TestABestTimeHoldsAnyName(t *testing.T) {
	t.Parallel()
	if feats.MaxName != proto.MaxNameBytes || proto.MaxDuelScores < 18 {
		t.Errorf("a name of %d bytes, not %d", feats.MaxName, proto.MaxNameBytes)
	}
}
