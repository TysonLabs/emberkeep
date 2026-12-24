package server

import (
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// Every weapon a quest gives, the later ones too, is locked until the quest
// is done: the server refuses it. Then it is there for good with a first
// piece, the reward says which, and a restart changes nothing.
func TestAQuestUnlocksItsWeapon(t *testing.T) {
	t.Parallel()
	s, err := New(Config{Seed: 7, Capacity: 1}) // not armed
	if err != nil {
		t.Fatal(err)
	}
	b := quest.Written()
	s.quests = b
	ann := newRobot(t, s, "Ann")
	holds := func(f progress.Type) bool {
		ann.ask(proto.SetWeapon{Family: f})
		return ann.p().char.Hand == f
	}
	given := 0
	for _, q := range b.Quests {
		f, ok := progress.TypeByID(q.Rewards.Weapon)
		if q.Rewards.Weapon == "" {
			continue
		}
		if !ok || !f.Built() {
			t.Errorf("%s gives %q, which is no weapon", q.ID, q.Rewards.Weapon)
			continue
		}
		given++
		if holds(f) {
			t.Errorf("%s could be held before %s", f.ID(), q.ID)
		}
		ann.rewards = nil
		ann.onStep(q.ID, q.Steps[len(q.Steps)-1].ID)
		p := ann.p()
		v, ok := s.ownView(p, q.ID)
		if !ok {
			t.Fatal(q.ID)
		}
		s.stepDone(p, v, v.e, 0)
		ann.hear()
		if len(ann.rewards) != 1 || ann.rewards[0].Type != f || ann.rewards[0].Piece == 0 {
			t.Errorf("%s: the reward is %+v", q.ID, ann.rewards)
			continue
		}
		if !slices.ContainsFunc(p.kit.Pieces, func(g gear.Piece) bool { w, ok := g.WeaponType(); return ok && w == f }) {
			t.Errorf("%s: no first %s", q.ID, f.ID())
		}
		pass(s, 0.3)
		ann.hear()
		if !holds(f) {
			t.Errorf("%s cannot be held after %s", f.ID(), q.ID)
		}
	}
	if given < 14 {
		t.Errorf("%d quests give a weapon", given)
	}
	had := ann.p().char
	s = again(t, s)
	ann.enter(s)
	for f := range progress.AllTypes {
		if had.Has(f) != ann.p().char.Has(f) {
			t.Errorf("%s after a restart: %v", f.ID(), ann.p().char.Has(f))
		}
	}
}
