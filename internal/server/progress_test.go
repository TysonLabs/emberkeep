package server

import (
	"bytes"
	"errors"
	"github.com/TysonLabs/emberkeep/internal/combat"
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
	s := newServer(t, 1)
	got := progressIn(joinEvents(t, s, "Ann"))
	if len(got) != 1 || got[0].Character != progress.New() || got[0].XP != 0 {
		t.Fatalf("Ann was told %+v, want a new keeper once", got)
	}
}

func TestAPerkIsPickedAndSwappedOutsideAFight(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	tu := s.tuning()
	// Before the level: refused, and told as it is.
	s.Handle(ann.who, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 1})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Perks[0] != 0 {
		t.Fatalf("a perk before its level was kept: %+v", got.Character.Weapons[0])
	}
	grow(s, ann.who, tu.PerkLevels[0])
	s.Snapshot() // clears dirty
	s.Handle(ann.who, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 2})
	if !s.Changed() {
		t.Error("a perk pick did not mark the world to be saved")
	}
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Perks[0] != 2 {
		t.Fatalf("the pick was told as %+v", got.Character.Weapons[0])
	}
	// During a blow: refused.
	s.Handle(ann.who, proto.Stance{Fighting: true})
	s.Handle(ann.who, proto.Strike{Skill: 1, Yaw: 0})
	s.Events(ann.who)
	s.Handle(ann.who, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 1})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Perks[0] != 2 {
		t.Fatalf("a swap during a blow was kept: %+v", got.Character.Weapons[0])
	}
	// Once it has landed: swapped, with the weapon still out.
	pass(s, combat.SwordAndShield.Skills[0].Act.HitTime()+0.05)
	s.Events(ann.who)
	s.Handle(ann.who, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 1})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Perks[0] != 1 {
		t.Fatalf("a swap outside a fight was not kept: %+v", got.Character.Weapons[0])
	}
	// A pick that is not one changes nothing and does not ask for a save.
	s.Snapshot()
	s.Handle(ann.who, proto.PickPerk{Family: progress.Families, At: 0, Choice: 1})
	s.Handle(ann.who, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 3})
	if s.Changed() {
		t.Error("a pick that is not one marked the world to be saved")
	}
}

func TestAMasteryIsPickedAtLevelTen(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	s.Handle(ann.who, proto.PickMastery{Family: progress.SwordShield, Choice: 1})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Mastery != 0 {
		t.Fatal("a mastery before level 10 was kept")
	}
	grow(s, ann.who, progress.MaxLevel)
	s.Snapshot()
	s.Handle(ann.who, proto.PickMastery{Family: progress.SwordShield, Choice: 1})
	if got := lastProgress(t, s, ann.who); got.Character.Weapons[0].Mastery != 1 || !s.Changed() {
		t.Fatalf("the mastery was told as %d, saved %v", got.Character.Weapons[0].Mastery, s.Changed())
	}
}

func TestPickingTheSameProgressAgainDoesNotMarkTheWorldChanged(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	grow(s, ann.who, progress.MaxLevel)

	perk := proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 2}
	s.Handle(ann.who, perk)
	s.Snapshot()
	s.Handle(ann.who, perk)
	if s.Changed() {
		t.Error("picking the kept perk again marked the world to be saved")
	}

	mastery := proto.PickMastery{Family: progress.SwordShield, Choice: 1}
	s.Handle(ann.who, mastery)
	s.Snapshot()
	s.Handle(ann.who, mastery)
	if s.Changed() {
		t.Error("picking the kept mastery again marked the world to be saved")
	}
}

func TestSparringGivesCappedXPToEveryKeeperInTheRun(t *testing.T) {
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
	// A pick is refused in the run.
	grow(s, ann, tu.PerkLevels[0])
	s.Handle(ann, proto.Stance{Fighting: false})
	s.Handle(ann, proto.PickPerk{Family: progress.SwordShield, At: 0, Choice: 1})
	if s.at(ann).char.Weapons[0].Perks[0] != 0 {
		t.Error("a perk was picked in a Sparring run")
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
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	p := s.at(ann.who)
	p.char.Hand = progress.Bow
	grow(s, ann.who, 6)
	s.Handle(ann.who, proto.PickPerk{Family: progress.Bow, At: 1, Choice: 2})
	want := p.char
	if want.Weapons[progress.Bow].Perks[1] != 2 {
		t.Fatal("the perk was not picked")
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

func TestASaveFromBeforeProgressStartsSeasonOneNew(t *testing.T) {
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear()
	grow(s, ann.who, 4)
	var old bytes.Buffer
	if _, err := s.Snapshot().writeForm(&old, 5); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(old.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.players[0].char != progress.New() {
		t.Errorf("a form 5 save loaded progress %+v", loaded.players[0].char)
	}
	if loaded.players[0].bar != proto.DefaultBar() {
		t.Errorf("a form 5 save lost its bar: %+v", loaded.players[0].bar)
	}
}

func TestASavedProgressThatIsNotOneIsRefused(t *testing.T) {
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
