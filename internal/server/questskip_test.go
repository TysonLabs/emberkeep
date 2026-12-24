package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// A keeper put on a step is there as they join, with what comes before it
// done, and one who is here or a step that is not there is refused.
func TestSkipToStep(t *testing.T) {
	t.Parallel()
	book, errs := quest.Load(os.DirFS("../quest/testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	if _, err := s.SkipToStep(ann.who, book, "every_kind", 1); err == nil {
		t.Error("a keeper who is here was moved")
	}
	s.Leave(ann.who)
	for _, c := range []struct {
		who  int
		id   string
		step int
	}{{0, "every_kind", 1}, {2, "every_kind", 1}, {1, "none", 1}, {1, "every_kind", -1}, {1, "every_kind", 16}} {
		if _, err := s.SkipToStep(c.who, book, c.id, c.step); err == nil {
			t.Errorf("%+v was taken", c)
		}
	}
	if _, err := s.SkipToStep(ann.who, book, "every_kind", 0); err != nil {
		t.Fatal(err)
	}
	if j := s.players[0].journal; len(j.Quests) != 1 || !j.Done("late_book") {
		t.Errorf("just before the quest the journal is %+v", j)
	}
	if _, err := s.SkipToStep(ann.who, book, "every_kind", 8); err != nil { // defeat, in the Garden Ward
		t.Fatal(err)
	}
	ann = join(t, s, "Ann")
	p := s.players[0]
	e, ok := p.journal.Quest("every_kind")
	if !ok || e.Done || e.Step != "s_defeat" || p.journal.Following != "every_kind" || !p.journal.Done("late_book") ||
		len(p.journal.Memories) != 1 || len(p.journal.Opens) != 1 || p.char.Level != 2 {
		t.Errorf("the journal is %+v at level %d", p.journal, p.char.Level)
	}
	if _, rest, err := quest.ReadJournal(p.journal.Append(nil)); err != nil || len(rest) > 0 {
		t.Errorf("the journal cannot be saved: %v", err)
	}
	x, y, z := s.land.KeepOrigin()
	at := ann.welcome.At
	if math.Hypot(at[0]-float64(x-168), at[2]-float64(z-42)) > 2 || math.Abs(at[1]-float64(y)) > 3 {
		t.Errorf("Ann is at %v, want the Garden Ward's corner of the Keep at %d %d %d", at, x, y, z)
	}
}

// A keeper with bare hands put past the quests that give things has them: a
// weapon in hand, its piece, and the keepsake (#466).
func TestSkipToStepGivesWhatTheQuestsBeforeGive(t *testing.T) {
	t.Parallel()
	book, errs := quest.Load(os.DirFS("../quest/testdata"), quest.Dir)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	book.Quest("late_book").Rewards.Keepsake = "night_light"
	s, err := New(Config{Seed: 7, Capacity: 1, Lessons: true})
	if err != nil {
		t.Fatal(err)
	}
	ann := join(t, s, "Ann")
	s.Leave(ann.who)
	if _, err := s.SkipToStep(ann.who, book, "every_kind", 1); err != nil { // it needs the Bow
		t.Fatal(err)
	}
	join(t, s, "Ann")
	p := s.players[0]
	g, worn := p.kit.WornIn(gear.Weapon)
	if f, _ := g.WeaponType(); p.char.Hand != progress.Bow || !worn || f != progress.Bow {
		t.Errorf("they hold %v and wear %+v, want the Bow", p.char.Hand, g)
	}
	if _, ok := p.kit.Keepsake("night_light"); !ok {
		t.Error("they have not the keepsake")
	}
}
