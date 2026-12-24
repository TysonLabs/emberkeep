package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The fight test of #481: neither Twist of a pair is the right one. Ann
// fights with the weapon and all its skills, and Bob fights beside her
// with the basic attack of the other one. Both are played by simple bots:
// they walk, aim, step out of two attacks in three, and use a skill when
// it is ready and an enemy is there for it. The creatures have their own
// minds and never run out of health. What a pick is worth is the harm the
// two deal and the harm they are spared, over the same minutes.

// packs are the creatures of the fights: a crowd, throwers, a mix, and one
// alone.
var packs = [][]int{
	{proto.Sproutling, proto.Sproutling, proto.Sproutling, proto.Cinderhound},
	{proto.Sproutling, proto.Sproutling, proto.MireNewt, proto.BloomSpitter},
	{proto.Brambleback, proto.Cinderhound, proto.Sproutling, proto.MireNewt},
	{proto.Brambleback},
}

const (
	fightTime  = 60.0 // each fight, in seconds
	fightStep  = 0.05
	botWalk    = 6.0 // slower than a keeper's 9 blocks a second: a player steers
	botReacts  = 0.35
	endless    = 1 << 28
	fightTurns = 3 // each pack from so many places
)

// fighter is a bot.
type fighter struct {
	p      *player
	bow    bool
	skills bool
	quiet  bool // it uses no basic attack
	ready  map[int]float64
	busy   float64 // it stands in a blow until then
	basic  float64 // the next basic attack
	hop    float64 // it leaps back until then
	hopWay [2]float64
}

// foeFight plays one fight, and gives the harm dealt and taken.
func foeFight(s *Server, ann, bob *player, weapon progress.Type, tw progress.Twists, quiet bool, pack []int, turn int) (dealt, taken int) {
	r := s.spar
	for _, f := range r.foes {
		s.removeThing(f)
	}
	r.foes = nil
	r.phase, r.until = proto.SparFight, 0
	s.shots, s.spots = nil, nil
	s.parts.solids, s.parts.traps, s.parts.dues, s.parts.flights = nil, nil, nil, nil
	s.now += 60
	way := 2 * math.Pi * float64(turn) / fightTurns
	at := func(d, off float64) [3]float64 {
		return [3]float64{proto.SparX + math.Cos(way+off)*d, groundsFloor, proto.SparZ + math.Sin(way+off)*d}
	}
	other := progress.Bow
	if weapon == progress.Bow {
		other = progress.SwordShield
	}
	bots := []*fighter{
		{p: ann, bow: weapon == progress.Bow, skills: true, quiet: quiet, ready: map[int]float64{}},
		{p: bob, bow: other == progress.Bow, quiet: quiet, ready: map[int]float64{}},
	}
	for i, b := range bots {
		b.p.char.Hand = []progress.Type{weapon, other}[i]
		b.p.char.Weapons[b.p.char.Hand].Level = progress.MaxLevel
		b.p.char.Weapons[b.p.char.Hand].Twists = progress.Twists{}
		b.p.fighting, b.p.down, b.p.blows, b.p.guard, b.p.parts = true, false, nil, nil, keeperParts{}
		b.p.pos = at(3+4*float64(i), math.Pi)
		b.p.prev = b.p.pos
		b.p.health = endless
	}
	ann.char.Weapons[weapon].Twists = tw
	for i, kind := range pack {
		s.lastID++
		f := &thing{in: r.in, id: s.lastID, kind: kind, pos: at(6, (float64(i)-1.5)*0.5), health: endless, most: endless, girth: foes[kind].girth,
			run: r, level: sparLevel, brain: &brain{at: s.now, ready: s.now + 0.4*float64(i), turn: float64(1 - 2*(i%2))}}
		s.things = append(s.things, f)
		r.foes = append(r.foes, f)
	}
	for end := s.now + fightTime; s.now < end; {
		for _, b := range bots {
			b.play(s, bots)
		}
		s.Tick(fightStep)
		s.Events(ann.number)
		s.Events(bob.number)
	}
	for _, f := range r.foes {
		dealt += endless - f.health
	}
	return dealt, 2*endless - ann.health - bob.health
}

// play is a bot's step.
func (b *fighter) play(s *Server, bots []*fighter) {
	p, r := b.p, s.spar
	near, best := r.foes[0], math.Inf(1)
	for _, f := range r.foes {
		if d := flat(f.pos, p.pos); d < best {
			near, best = f, d
		}
	}
	aim := math.Atan2(near.pos[2]-p.pos[2], near.pos[0]-p.pos[0])
	move := func(x, z, speed float64) {
		if s.now < p.parts.hasteUntil {
			speed *= p.parts.haste
		}
		to := keep([3]float64{p.pos[0] + x*speed*fightStep, p.pos[1], p.pos[2] + z*speed*fightStep})
		s.Handle(p.number, proto.Moved{Pos: to, Yaw: aim})
	}
	if s.now < b.hop {
		move(b.hopWay[0], b.hopWay[1], 6/0.35)
		return
	}
	guarded := p.guard != nil && s.now < p.guardUntil
	// The attack it is in, if it has seen it: two in three.
	var out *thing
	for _, f := range r.foes {
		if m := f.brain; m.winding() && s.now >= m.start+botReacts && (int(m.start*20)+f.id)%3 != 0 && m.inside(p.pos, physics.HalfWidth+0.2) {
			out = f
		}
	}
	threat := false
	for _, f := range r.foes {
		for _, o := range bots {
			threat = threat || f.brain.winding() && f.brain.inside(o.p.pos, physics.HalfWidth)
		}
	}
	w := s.held(p)
	use := func(n int, point [3]float64, yaw float64) {
		k := w.Skills[n-1]
		s.robotStrikes(p.number, proto.Strike{Skill: n, Point: point, Yaw: yaw})
		b.ready[n] = s.now + k.Wait
		b.busy = s.now + k.Act.HitTime() + 0.15
		if k.Turns() > 1 {
			b.busy = s.now + k.Act.HitTime()*0.5
		}
	}
	count := func(radius float64) (n int) {
		for _, f := range r.foes {
			if flat(f.pos, p.pos) <= radius+f.girth {
				n++
			}
		}
		return n
	}
	want := min(2, len(r.foes))
	if s.now >= b.busy && b.skills {
		can := func(n int) bool { return s.now >= b.ready[n] && len(p.blows) == 0 }
		if b.bow {
			switch {
			case can(2) && (best < 4 || out != nil):
				use(2, [3]float64{}, aim)
				x, z := -math.Cos(aim), -math.Sin(aim)
				b.hop, b.hopWay, b.busy = s.now+0.35, [2]float64{x, z}, s.now+0.5
				return
			case out != nil:
			case can(1):
				use(1, near.pos, aim)
			case can(4):
				use(4, [3]float64{}, aim)
			case can(3) && best < 14:
				use(3, [3]float64{}, aim)
			}
		} else {
			switch {
			case can(2) && threat:
				use(2, [3]float64{}, aim)
			case out != nil && !guarded:
			case can(3) && count(6) >= want:
				use(3, [3]float64{}, aim)
			case can(4) && (count(4.5) >= want || count(3) >= 1 && s.now > b.ready[4]+3):
				use(4, [3]float64{}, aim)
			case can(1) && best < 4.5:
				use(1, [3]float64{}, aim)
			}
		}
	}
	turning := b.skills && !b.bow && len(p.blows) > 0 && p.blows[0].turn > 0
	if s.now < b.busy && !turning {
		move(0, 0, 0)
		return
	}
	if out != nil && !guarded {
		// Out of it by the nearest of eight ways.
		pick, far := [2]float64{}, math.Inf(1)
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			for d := 0.5; d < 8; d += 0.5 {
				to := [3]float64{p.pos[0] + math.Cos(a)*d, p.pos[1], p.pos[2] + math.Sin(a)*d}
				if !out.brain.inside(to, physics.HalfWidth+0.2) && keep(to) == to && d < far {
					pick, far = [2]float64{math.Cos(a), math.Sin(a)}, d
				}
			}
		}
		move(pick[0], pick[1], botWalk)
		return
	}
	stand, slack := 1.6, 0.0
	if b.bow {
		stand, slack = 8, 2
		if !bots[0].bow { // Bob, behind his friend with the shield
			ann := bots[0].p
			back := [3]float64{ann.pos[0] - math.Cos(ann.yaw)*2, ann.pos[1], ann.pos[2] - math.Sin(ann.yaw)*2}
			dir, d := toward(p.pos, back)
			if d > 0.5 {
				move(dir[0], dir[2], botWalk)
			} else {
				move(0, 0, 0)
			}
			stand = math.NaN()
		}
	}
	switch d := best - near.girth; {
	case d > stand+slack:
		move(math.Cos(aim), math.Sin(aim), botWalk)
	case b.bow && d < stand-slack:
		move(-math.Cos(aim), -math.Sin(aim), botWalk*0.65)
	case !math.IsNaN(stand):
		move(0, 0, 0)
	}
	if !b.quiet && s.now >= b.basic && len(p.blows) == 0 {
		switch {
		case b.bow && best < 20:
			draw := combat.Of(progress.Bow).Basic.Draw.Full
			s.robotStrikes(p.number, proto.Strike{Yaw: aim, Draw: int(draw * 1000)})
			b.basic = s.now + draw + 0.2
			if s.now < p.parts.readyUntil {
				b.basic = s.now + 0.3
			}
		case !b.bow && best-near.girth < 2.2:
			s.robotStrikes(p.number, proto.Strike{Yaw: aim})
			b.basic = s.now + combat.SwordAndShield.Basic.Act.HitTime() + 0.25
		}
	}
}

// worth gives what a set of picks deals and takes over every fight.
func worth(s *Server, ann, bob *player, f progress.Type, tw progress.Twists, quiet bool) (dealt, taken int) {
	for _, pack := range packs {
		for turn := range fightTurns {
			d, t := foeFight(s, ann, bob, f, tw, quiet, pack, turn)
			dealt, taken = dealt+d, taken+t
		}
	}
	return dealt, taken
}

func TestNeitherTwistOfAPairIsTheRightOne(t *testing.T) {
	t.Parallel()
	for _, f := range []progress.Type{progress.SwordShield, progress.Bow} {
		s, ann, bob, _ := pairInRun(t, f)
		w := combat.Of(f)
		// The whole fight decides. The same with Ann's skills alone, which
		// says how much of it is the Twist's, is told and not judged.
		for _, quiet := range []bool{false, true} {
			d0, t0 := worth(s, ann, bob, f, progress.Twists{}, quiet)
			t.Logf("%s, skills alone %v: without Twists: dealt %d, taken %d", f.ID(), quiet, d0, t0)
			job := func(tw progress.Twists) float64 {
				d, tk := worth(s, ann, bob, f, tw, quiet)
				got := float64(d + t0 - tk)
				t.Logf("    %-16s dealt %d, taken %d: %+.1f%%", w.Names(tw), d, tk, 100*(got/float64(d0)-1))
				return got
			}
			for at := range progress.Perks {
				a, b := job(picked(at, 1)), job(picked(at, 2))
				if more := math.Max(a, b)/math.Min(a, b) - 1; more > 0.10 && !quiet {
					t.Errorf("%s: %s and %s are %.0f%% apart", f.ID(), w.Twists[at][0].Name, w.Twists[at][1].Name, 100*more)
				}
			}
			job(progress.Twists{Mastery: 1})
		}
	}
}
