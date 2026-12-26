package server

import (
	"fmt"
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The balance of the Warding Bell (docs/storyboards/warding-bell.md): at
// equal level it is as good for a party as the Ember Censer, the first weapon
// of its family, and neither Twist of a pair is the right one.
//
// The fights are those of TestTwistPairsAreBalanced: a keeper with the weapon
// and two friends, creatures that think and never run out of health, eight
// kinds of fight. But the keepers begin whole, as in a game, since the bell
// guards and does not mend; and the one with the weapon uses its basic attack
// between the skills of its best bar. What a weapon is worth is the harm it does and the health
// the three have more than in the same fight with no weapon at all.
//
//	EMBERKEEP_BELL_TABLE=1 go test ./internal/server -run TestWardingBellIsBalanced -v
const (
	bellBand  = 0.15 // of the Ember Censer
	bellSeeds = 6
)

// bellPlay is what the keeper with the weapon does.
type bellPlay struct {
	f      progress.Type
	tw     progress.Twists
	places []int // the skills used, each as soon as it is ready
	basic  bool
	level  int
}

// bellScore plays one fight, and gives the harm done and the health the
// keepers gained (below 0: lost).
func (s *twistRing) bellScore(how twistFight, seed int, play bellPlay) (harm, health float64) {
	p, r, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = play.f
	p.char.Weapons[play.f].Unlocked, p.char.Weapons[play.f].Level = true, play.level
	p.char.Weapons[play.f].Twists = play.tw
	w := s.held(p)
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != r })
	r.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	for _, k := range ks {
		k.blows, k.ward, k.parts, k.down, k.fighting = nil, 0, keeperParts{}, false, true
	}
	const lots = 1 << 20
	start, turn := s.now, float64(seed)*2.399
	for i, kind := range how.kinds {
		s.lastID++
		a := turn + 0.9*float64(i)
		o := &thing{in: proto.Grounds, id: s.lastID, kind: kind, pos: [3]float64{proto.SparX + 6*math.Cos(a), groundsFloor, proto.SparZ + 6*math.Sin(a)},
			health: lots, most: lots, girth: foes[kind].girth, since: s.now - 10, run: r,
			brain: &brain{at: s.now, turn: float64(1 - 2*(i%2)), ready: s.now + 0.3*float64((seed+i)%5)}}
		s.things = append(s.things, o)
		r.foes = append(r.foes, o)
	}
	stand := func(i int) [3]float64 {
		a, d := turn+2.1*float64(i), 2.0
		if how.walks {
			a += (s.now - start) * 0.7
		}
		if i == 0 {
			a, d = a+math.Pi, 3.5
		}
		want := [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
		// A keeper who was moved by a hop walks back.
		if far, step := flat(want, ks[i].pos), 5*simStep; far > step && s.now > start {
			g := step / far
			return [3]float64{ks[i].pos[0] + (want[0]-ks[i].pos[0])*g, groundsFloor, ks[i].pos[2] + (want[2]-ks[i].pos[2])*g}
		}
		return want
	}
	var was [3]int
	for i, k := range ks {
		k.health = k.most() // whole, as a fight begins
		was[i] = k.health
	}
	var ready [combat.MaxSkills + 2]float64
	busy := s.now + 0.5
	for s.now < start+twistLasts {
		// The nearest enemy that is awake: nobody rings at a sleeper.
		var near *thing
		for _, o := range r.foes {
			if !o.asleep(s.now) && (near == nil || flat(o.pos, p.pos) < flat(near.pos, p.pos)) {
				near = o
			}
		}
		yaw := p.yaw
		if near != nil {
			yaw = math.Atan2(near.pos[2]-p.pos[2], near.pos[0]-p.pos[0])
		}
		for i, k := range ks {
			to, face := stand(i), k.yaw
			if i == 0 {
				face = yaw
			}
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: face})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most() // made whole, uncounted
			}
		}
		if s.now >= busy && near != nil {
			n := -1
			if play.basic {
				n = 0
			}
			for _, place := range play.places {
				if s.now >= ready[place] && s.bellWants(w.Pick(place), play) {
					n = place
					break
				}
			}
			switch {
			case n > 0:
				k := w.Pick(n)
				p.char.Loadout[play.f] = w.Loadout([progress.BarSlots]int{n})
				_, point := s.twistAim(p, ks, k)
				if !(k.Spot != nil && k.Spot.Friendly()) {
					point = near.pos
				}
				s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
				ready[n] = s.now + k.Wait + 0.5
				busy = s.now + k.Act.Length()/kidPace
			case n == 0:
				s.robotStrikes(p.number, proto.Strike{Yaw: yaw})
				busy = s.now + w.Basic.Act.Length()/kidPace
			}
		}
		s.Tick(simStep)
		for _, k := range ks {
			k.out = nil
		}
	}
	for _, o := range r.foes {
		harm += float64(lots - o.health)
	}
	return harm, health
}

// bellWants says whether a child would use a skill now: one that catches shots
// when somebody throws, and a lullaby when there is more than one to face.
func (s *twistRing) bellWants(k *combat.Skill, play bellPlay) bool {
	awake := 0
	throws := false
	for _, o := range s.spar.foes {
		if !o.asleep(s.now) {
			awake++
		}
		if b := o.brain; b.winding() && b.attack.Lob > 0 && b.hitAt() > s.now+k.Act.HitTime() && b.hitAt() < s.now+1.5 {
			throws = true
		}
	}
	switch {
	case k.Parry != nil:
		return throws
	case k.Spot != nil && k.Spot.Sleep != nil:
		return awake > 1 || !play.basic
	}
	return true
}

// bellWorth gives what a play does in each kind of fight, and in all.
func (s *twistRing) bellWorth(play bellPlay) (each []float64, all float64) {
	for _, how := range twistFights {
		sum := 0.0
		for seed := range bellSeeds {
			harm, health := s.bellScore(how, seed, play)
			sum += (harm + health) / bellSeeds
		}
		each = append(each, sum)
		all += sum / float64(len(twistFights))
	}
	return each, all
}

func bellLine(t *testing.T, name string, each []float64, all float64) {
	if os.Getenv("EMBERKEEP_BELL_TABLE") == "" {
		return
	}
	out := fmt.Sprintf("%-24s %6.0f |", name, all)
	for _, v := range each {
		out += fmt.Sprintf(" %6.0f", v)
	}
	t.Log(out)
}

// bellBars gives the bars a weapon may have at a level: all its skills, the
// signature too (#606), or each choice of as many as there is room for.
func bellBars(w *combat.Weapon, level int) (out [][]int) {
	var all []int
	for i, k := range w.Skills {
		if k.Level <= level || i+1 == w.Signature {
			all = append(all, i+1)
		}
	}
	var pick func(bar, rest []int)
	pick = func(bar, rest []int) {
		if len(bar) == progress.BarSlots || len(rest) == 0 {
			if len(bar) == min(len(all), progress.BarSlots) {
				out = append(out, slices.Clone(bar))
			}
			return
		}
		pick(append(slices.Clone(bar), rest[0]), rest[1:])
		pick(bar, rest[1:])
	}
	pick(nil, all)
	return out
}

func TestWardingBellIsBalancedWithTheCenser(t *testing.T) {
	t.Parallel()
	for _, level := range []int{1, 5, progress.MaxLevel} {
		t.Run(fmt.Sprint("level ", level), func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			bare, none := ring.bellWorth(bellPlay{f: progress.EmberCenser, level: level})
			bellLine(t, "nothing", bare, none)
			worth := map[progress.Type]float64{}
			for _, f := range []progress.Type{progress.EmberCenser, progress.WardingBell} {
				// The best bar of each: a party's keeper finds it.
				worth[f] = math.Inf(-1)
				for _, bar := range bellBars(combat.Of(f), level) {
					each, all := ring.bellWorth(bellPlay{f: f, level: level, basic: true, places: bar})
					bellLine(t, fmt.Sprint(f.ID(), bar), each, all-none)
					worth[f] = max(worth[f], all-none)
				}
			}
			if a, b := worth[progress.EmberCenser], worth[progress.WardingBell]; math.Abs(b/a-1) > bellBand {
				t.Errorf("the bell is worth %.0f and the censer %.0f: %+.0f%%, want within %.0f%%", b, a, 100*(b/a-1), 100*bellBand)
			}
		})
	}
}

func TestWardingBellTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.WardingBell)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			place := w.Twists[at][0].Skill
			// The shots that Finders Keepers caught go with a Ding.
			play := bellPlay{f: progress.WardingBell, level: progress.MaxLevel, basic: w.Pick(place).Parry != nil}
			bare, none := ring.bellWorth(play)
			bellLine(t, "without the skill", bare, none)
			play.places = []int{place}
			each, all := ring.bellWorth(play)
			bellLine(t, w.Pick(place).ID, each, all-none)
			var worth [2]float64
			for i := range worth {
				play.tw = picked(at, i+1)
				each, all := ring.bellWorth(play)
				worth[i] = all - none
				bellLine(t, w.Twists[at][i].ID, each, worth[i])
			}
			if a, b := worth[0], worth[1]; a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}

// Alone against the end boss it takes as long as the Ember Censer.
func TestWardingBellAloneAtTheEndBoss(t *testing.T) {
	t.Parallel()
	var secs [2]float64
	for i, f := range []progress.Type{progress.EmberCenser, progress.WardingBell} {
		got := fightBoss(t, crew(1, expected), []progress.Type{f}, false, freshLimit)
		if !got.won {
			t.Fatalf("%s: %v", f.ID(), got)
		}
		secs[i] = got.seconds
		bellLine(t, f.ID(), nil, got.seconds)
	}
	if math.Abs(secs[1]/secs[0]-1) > bellBand {
		t.Errorf("the bell takes %s and the censer %s: want within %.0f%%", clock(secs[1]), clock(secs[0]), 100*bellBand)
	}
}
