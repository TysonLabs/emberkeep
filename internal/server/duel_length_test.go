package server

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// roundTakes fights a one-against-one round in which one keeper uses everything
// they have as soon as they may, from where the weapon reaches, on a rival
// who stands still. Real rivals dodge and miss: see "duel/duel.json" in
// docs/tooling.md.
func roundTakes(t *testing.T, s *Server, a, b *player, f progress.Type, equal bool) float64 {
	t.Helper()
	s.duelAsked, s.duelLeft = nil, nil
	for _, p := range []*player{a, b} {
		p.char.Hand = f
		s.Handle(p.number, proto.Stance{Fighting: true})
		if p.in != proto.Grounds {
			t.Fatal("not in the grounds")
		}
	}
	goTo(s, a, 1, 1)
	goTo(s, b, 2, 1)
	begin(t, s, 1, equal, true, a, b)
	w := s.held(a)
	away := 1.6
	if w.Basic.Shot != nil {
		away = 6
	}
	goTo(s, a, 0, 0)
	goTo(s, b, 0, away)
	from, busy, ready := s.now, s.now, make([]float64, len(w.Skills)+1)
	for s.duel.phase == proto.DuelFighting {
		for n := len(w.Skills); n >= 0 && s.now >= busy; n-- {
			k := w.Blow(n, 0, fluidity.Tuned())
			if s.now < ready[n] || !s.onBar(a, n) || k.Harm == 0 && k.Spot == nil && n > 0 {
				continue
			}
			ready[n], busy = s.now+k.Wait, s.now+k.Act.Length()
			s.Handle(a.number, proto.Strike{Skill: n, Yaw: math.Pi / 2, Seed: 1, Draw: 1, Point: b.pos,
				Target: [3]float64{b.pos[0], b.pos[1] + physics.Height/2, b.pos[2]}})
		}
		pass(s, 0.05)
	}
	took := s.now - from
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelLeave})
	return took
}

// A round is a fight with every weapon: with every blow landing and none
// coming back it takes 7 to 40 s, so some 15 to 40 with half of them missing.
func TestHowLongARoundLasts(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	for f := range progress.Type(progress.Types) {
		if !f.Built() {
			continue
		}
		line := ""
		for _, level := range []int{1, progress.MaxLevel} {
			for _, p := range all {
				p.char.Level = level
				for at := range p.char.Weapons {
					p.char.Weapons[at].Unlocked, p.char.Weapons[at].Level = true, level
				}
				s.refit(p)
				var bar [progress.BarSlots]uint8
				i := 0
				for _, k := range s.weaponOf(f).Skills {
					if k.Level > 1 && k.Level <= level && i < len(bar) {
						bar[i] = uint8(k.Level)
						i++
					}
				}
				p.char.Loadout[f] = bar
			}
			for _, equal := range []bool{true, false} {
				took := roundTakes(t, s, a, b, f, equal)
				if took < 7 || took > 40 {
					t.Errorf("%s at level %d, equal gear %v: %.1f s with every blow landing", f.ID(), level, equal, took)
				}
				line += fmt.Sprintf("  level %2d equal %-5v %5.1f s", level, equal, took)
			}
		}
		t.Logf("%-16s%s", f.ID(), line)
	}
}
