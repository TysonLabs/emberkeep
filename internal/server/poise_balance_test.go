package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// How often a fight staggers a creature (#639), by the robot of
// whole_balance_test.go: one keeper with each weapon, who steps out of what
// the ground shows.

// poiseFight is so many seconds of a fight, as it went.
type poiseFight struct{ breaks, attacks int }

// poiseSolo is one keeper against one creature for so many seconds. Neither
// falls: it is how often that is looked at.
func poiseSolo(t *testing.T, f progress.Type, kind, level int, seconds float64) (out poiseFight) {
	t.Helper()
	s, who, foe := lone(t, 1, [3]float64{proto.SparX, groundsFloor, proto.SparZ})
	p := s.at(who[0])
	p.char.Hand, p.char.Level = f, level
	p.char.Weapons[f] = progress.Weapon{Level: level, Unlocked: true}
	p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: 2 * level}})
	p.kit.Worn[loot.MainHand] = 9000
	s.levelHealth(p)
	s.Handle(p.number, proto.Stance{Fighting: true})
	foe.kind, foe.girth, foe.loot, foe.level = kind, foes[kind].girth, gear.FromEnemy, level
	foe.health, foe.most = 100000, 100000
	r := s.spar
	b := s.wholeMake(p, 0, wholeKit{fs: []progress.Type{f}})
	mid := foe.pos
	s.placeMoved(foe, mid, 0)
	start, hurt := s.now, false
	for s.now-start < seconds {
		s.wholeHear(b, nil)
		p.health, p.down = p.most(), false
		goal, near := p.pos, 0.3
		if d := b.stand + foe.girth; flat(foe.pos, p.pos) > d+0.5 {
			dir, _ := toward(foe.pos, p.pos)
			goal = [3]float64{foe.pos[0] + dir[0]*d, p.pos[1], foe.pos[2] + dir[2]*d}
		}
		danger := func(at [3]float64) bool {
			for _, o := range s.wholeShapes(r) {
				if s.now >= o.start+seesAfter && o.inside(at, physics.HalfWidth+0.1) {
					return true
				}
			}
			return false
		}
		if danger(p.pos) {
			best := math.Inf(1)
			for x := -7.0; x <= 7; x += 0.5 {
				for z := -7.0; z <= 7; z += 0.5 {
					c := [3]float64{p.pos[0] + x, p.pos[1], p.pos[2] + z}
					if d := flat(c, p.pos) + 0.3*flat(c, mid); d < best && !danger(c) && flat(c, foe.pos) > foe.girth+physics.HalfWidth+0.2 {
						best, goal, near = d, c, 0.01
					}
				}
			}
		} else if danger(goal) {
			goal = p.pos
		}
		if flat(goal, p.pos) > near {
			s.wholeWalk(b, goal, foe.pos)
			b.step = 0
		} else {
			s.wholeStrike(b, r, foe)
		}
		was, winds := foe.poise.from, foe.brain.start
		s.Tick(simStep)
		if foe.poise.from != was {
			out.breaks++
		}
		if foe.brain.attack != nil && foe.brain.start != winds {
			out.attacks++
		}
		hurt = hurt || foe.health < foe.most
	}
	if !hurt {
		t.Fatalf("%s did %s no harm", f.ID(), kindNames[kind])
	}
	return out
}

// In 45 seconds a zone's boss or a strong creature staggers two or three
// times, whatever the weapon, and attacks more often than that. The robot is
// quick and beats the bosses in 15 to 35 seconds; a child takes longer.
func TestHowOftenAFightStaggers(t *testing.T) {
	t.Parallel()
	for _, f := range combatTypes() {
		for _, c := range []struct{ kind, level int }{{proto.CrystalTrollBoss, 6}, {proto.MossyRuinGolem, 3}, {proto.AmberTreant, 9}} {
			r := poiseSolo(t, f, c.kind, c.level, 45)
			t.Logf("%-14s %-20s %d breaks, %2d attacks", f.ID(), kindNames[c.kind], r.breaks, r.attacks)
			if r.breaks < 2 || r.breaks > 3+1 || r.breaks >= r.attacks {
				t.Errorf("%s broke %s %d times and it attacked %d times", f.ID(), kindNames[c.kind], r.breaks, r.attacks)
			}
		}
	}
}
