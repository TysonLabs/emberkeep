package server

import (
	"fmt"
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The balance of the Crossbow (#469): the end boss takes it as long as the
// Bow, the first weapon of its family, and no Twist of a pair is more than
// twistBand better than the other at the skill's job. Both are played on the
// real server, as bossbalance_test.go and twistbalance_test.go do, by a
// keeper who winds up, turns while they wind, and fetches their bolt.
//
//	go test ./internal/server -run TestCrossbowBalance -v
//
// prints the numbers.

// xbowBand is how far the Crossbow may be from the Bow.
const xbowBand = 0.15

// xbowBoss gives how long one keeper with a weapon needs for the end boss,
// or ok false when they do not win: the mean of a few places to stand.
func xbowBoss(t *testing.T, f progress.Type, l loadout, limit float64) (seconds float64, ok bool) {
	t.Helper()
	ok = true
	for _, turn := range bossPlaces {
		took, won := xbowBossFrom(t, turn, f, l, limit)
		seconds, ok = seconds+took/float64(len(bossPlaces)), ok && won
	}
	return seconds, ok
}

func xbowBossFrom(t *testing.T, turn float64, f progress.Type, l loadout, limit float64) (seconds float64, ok bool) {
	t.Helper()
	if f != progress.Crossbow {
		r := fightBossFrom(t, turn, crew(1, l), []progress.Type{f}, false, limit)
		return r.seconds, r.won
	}
	s, who := partyOfN(t, 1, Config{OpenEnd: true, SkipTo: 99})
	p := s.at(who[0])
	p.char.Hand, p.char.Level = f, l.keeper
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, l.weapon
	// The four that harm the most, as slingBars: with the first four on the bar
	// it would go without its mastery, and the Bow has its own on its first.
	p.char.Loadout[f] = [progress.BarSlots]uint8{1, 4, 6, 8}
	if l.damage > 0 {
		p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: l.damage}})
		p.kit.Worn[loot.MainHand] = 9000
	}
	s.levelHealth(p)
	k := &simKeeper{who: who[0], p: p, f: f, angle: -math.Pi/2 + turn, from: -1}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	bf := r.delve.boss
	s.Handle(k.who, proto.Stance{Fighting: true})
	wind := combat.Of(f).Pick(4)
	for start := s.now; s.now-start < limit; s.Tick(simStep) {
		if bf.t.health <= 0 || r.delve.boss == nil {
			return s.now - start, true
		}
		if s.now >= k.busy && s.now >= k.ready[4] && l.weapon >= wind.Level {
			// They wind three clicks, and it goes by itself.
			before := len(p.blows)
			s.robotStrikes(k.who, proto.Strike{Skill: 4, Yaw: p.yaw})
			if len(p.blows) > before {
				k.ready[4] = s.now + wind.Wait
				k.busy = s.now + (wind.Act.HitTime()+wind.Held.Most+windUpRest)/kidPace
			}
		}
		simAct(s, k, r, bf, false)
		aim := math.Atan2(bf.t.pos[2]-p.pos[2], bf.t.pos[0]-p.pos[0])
		s.Handle(k.who, proto.Moved{Pos: p.pos, Yaw: aim, Aim: aim})
		s.Events(k.who)
	}
	return limit, false
}

// windUpRest is how long the clip goes on after it is let go, in seconds.
const windUpRest = 0.7

func TestCrossbowBalanceWithTheBow(t *testing.T) {
	t.Parallel()
	for _, l := range []loadout{expected, {10, 10, 16}} {
		bow, ok := xbowBoss(t, progress.Bow, l, 600)
		own, won := xbowBoss(t, progress.Crossbow, l, 600)
		t.Logf("level %d: the Bow %.0f s, the Crossbow %.0f s", l.weapon, bow, own)
		if !ok || !won || math.Abs(own-bow) > xbowBand*bow {
			t.Errorf("level %d: the Crossbow needs %.0f s and the Bow %.0f: more than %.0f%% apart", l.weapon, own, bow, 100*xbowBand)
		}
	}
}

// xbowScore plays one fight of twistbalance_test.go with a skill of the
// Crossbow (0 for none), and gives the harm done and the health gained.
func (s *twistRing) xbowScore(tw progress.Twists, place int, how twistFight, seed int) (harm, health float64) {
	const f, lots = progress.Crossbow, 1 << 20
	p, r, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = f
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	w := s.held(p)
	if place > 0 {
		p.char.Loadout[f] = [progress.BarSlots]uint8{uint8(w.Pick(place).Level)}
	}
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != r })
	r.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	*keeps[boltsKept](s.Server) = boltsKept{}
	for _, k := range ks {
		k.blows, k.ward, k.parts, k.down, k.fighting = nil, 0, keeperParts{}, false, true
	}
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
	// The three stand and walk as in score; the one with the skill goes to
	// fetch a bolt that waits.
	stand := func(i int) [3]float64 {
		a, d := turn+2.1*float64(i), 2.0
		if how.walks {
			a += (s.now - start) * 0.7
		}
		if i == 0 {
			a, d = a+math.Pi, 3.5
		}
		want := [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
		if i == 0 && len(s.parts.pickups) > 0 {
			want = s.parts.pickups[0].said.Pos
			want[1] = groundsFloor
		}
		k := ks[i]
		if far, step := flat(want, k.pos), 5*simStep; far > step && s.now > start {
			u := step / far
			return [3]float64{k.pos[0] + (want[0]-k.pos[0])*u, groundsFloor, k.pos[2] + (want[2]-k.pos[2])*u}
		}
		return want
	}
	ready := s.now + 0.5
	var was [3]int
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
	}
	for s.now < start+twistLasts {
		for i, k := range ks {
			to, aim := stand(i), k.yaw
			if i == 0 {
				aim, _ = s.twistAim(p, ks, w.Pick(max(1, place)))
			}
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: aim, Aim: aim})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most()
			}
		}
		if place > 0 && s.now >= ready {
			k := w.Pick(place)
			yaw, point := s.twistAim(p, ks, k)
			s.robotStrikes(p.number, proto.Strike{Skill: place, Yaw: yaw, Point: point})
			ready = s.now + k.Wait + 0.5
		}
		lay := len(s.parts.pickups)
		s.Tick(simStep)
		if lay > len(s.parts.pickups) && s.now < ready-0.5 {
			ready = s.now + 0.4 // Back in Stock: they have it, and turn round
		}
		for _, k := range ks {
			k.out = nil
		}
	}
	for _, o := range r.foes {
		harm += float64(lots - o.health)
	}
	return harm, health
}

func TestCrossbowBalanceOfTwists(t *testing.T) {
	t.Parallel()
	const seeds = 6
	ring := newTwistRing(t)
	bare := make([][seeds]float64, len(twistFights))
	for i, how := range twistFights {
		for seed := range seeds {
			_, bare[i][seed] = ring.xbowScore(progress.Twists{}, 0, how, seed)
		}
	}
	w := combat.Of(progress.Crossbow)
	for at := range progress.Perks {
		t.Run(fmt.Sprint(at+1), func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			place := w.Twists[at][0].Skill
			worth := func(name string, tw progress.Twists) (all float64) {
				line := ""
				for i, how := range twistFights {
					sum := 0.0
					for seed := range seeds {
						harm, health := ring.xbowScore(tw, place, how, seed)
						sum += (harm + health - bare[i][seed]) / seeds
					}
					line += fmt.Sprintf(" %6.0f", sum)
					all += sum / float64(len(twistFights))
				}
				t.Logf("%-20s %6.0f |%s", name, all, line)
				return all
			}
			worth(w.Pick(place).ID, progress.Twists{})
			a, b := worth(w.Twists[at][0].ID, picked(at, 1)), worth(w.Twists[at][1].ID, picked(at, 2))
			if a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}
