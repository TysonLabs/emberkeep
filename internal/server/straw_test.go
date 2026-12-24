package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/hints"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// A straw keeper's skill is seen as a friend's is: that half of the mix's
// hint in the Codex has its colours from then on (#483, #484).
func TestAStrawKeepersSkillIsSeen(t *testing.T) {
	t.Parallel()
	s, who := sparGrounds(t, 2)
	ann, bob := s.players[who[0]-1], s.players[who[1]-1]
	for _, o := range s.mixes.straws {
		id, ok := hints.InMix(o.said.Type, o.said.Skill)
		if !ok {
			t.Errorf("%s is in no mix", o.skill.ID)
			continue
		}
		s.Events(who[0])
		ann.pos, bob.pos = o.said.Pos, o.said.Pos
		bob.pos[0] += seesFrom + 1
		s.Handle(who[0], proto.Touch{ID: o.said.ID})
		if got := events[proto.CodexNote](s, who[0]); len(got) != 1 || got[0].What != proto.CodexHalf || got[0].Entry != id {
			t.Errorf("%s: Ann was told %+v", o.skill.ID, got)
		}
	}
	if len(bob.known.Half) != 0 {
		t.Errorf("Bob, who was far away, saw %v", bob.known.Half)
	}
}

// The Herb Satchel fills the lantern as every weapon does: with a hit, with
// a friend mended and with a friend helped up. Its three mixes want a weapon
// that is not built yet (docs/storyboards/mixes.md).
func TestTheHerbSatchelFillsTheLantern(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		skill, twist string
		hurt, down   bool
	}{
		{"tea_time", "", true, false}, {"tea_time", "one_for_the_road", true, false}, {"tea_time", "walking_teapot", true, false},
		{"quick_sip", "two_straws", true, false}, {"big_bloom", "", true, false}, {"big_bloom", "the_whole_garden", false, true},
		{"stinky_cloud", "", false, false}, {"vine_hug", "", false, false},
	} {
		s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
		pass(s, 1) // what hits fill grows with time
		p, o := ps[1], ps[0]
		p.char.Unlock(progress.HerbSatchel)
		p.char.Hand = progress.HerbSatchel
		p.char.Weapons[progress.HerbSatchel].Level = progress.MaxLevel
		p.char.Weapons[progress.HerbSatchel].Twists = progress.Twists{}
		m := &mixRun{Server: s, t: t}
		if c.twist != "" {
			m.pick(p, c.twist)
		}
		o.pos = p.pos
		at := p.pos
		if c.hurt || c.down {
			for _, f := range r.foes {
				f.pos[0] += 200
			}
		} else {
			at = r.foes[0].pos
		}
		if c.hurt {
			o.health = 1
		}
		if c.down {
			down(s, r, o)
			o.pos = p.pos
		}
		s.hit(p, m.blow(p, c.skill, at, 0, s.now))
		if pass(s, 3); !(l.full > 0) || c.down && math.Abs(l.full-lanternHelp) > lanternMost {
			t.Errorf("%s %s: the lantern has %.4f", c.skill, c.twist, l.full)
		}
		if c.down && o.down {
			t.Error("not helped up")
		}
	}
}
