package server

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The balance of the Spear (docs/storyboards/spear.md): at equal level it is
// as good as the Sword & Shield, the first weapon of its family, and neither
// Twist of a pair is the right one.

// spearBoss is fightBoss for one keeper with the Spear, who stands as close
// as one with the sword and has the same dodges and the same pace: three jabs
// in turn, and every skill that harms as soon as it is ready.
func spearBoss(t *testing.T, kit loadout, picks progress.Twists) fightResult {
	t.Helper()
	s, who := partyOfN(t, 1, Config{OpenEnd: true, SkipTo: 99})
	p, f := s.at(who[0]), progress.Spear
	p.char.Hand, p.char.Level = f, kit.keeper
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level, p.char.Weapons[f].Twists = true, kit.weapon, picks
	p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: kit.damage}})
	p.kit.Worn[loot.MainHand] = 9000
	s.levelHealth(p)
	k := &simKeeper{who: who[0], p: p, f: progress.SwordShield, angle: -math.Pi / 2, from: -1} // its feet are a sword keeper's
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	bf := r.delve.boss
	if bf == nil {
		t.Fatal("no boss")
	}
	s.Handle(k.who, proto.Stance{Fighting: true})
	w := s.held(p)
	busy, step, start := 0.0, 0, s.now
	for s.now-start < freshLimit {
		if bf.t.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		was := p.pos
		k.busy = math.Inf(1)
		simAct(s, k, r, bf, false) // where it stands
		if p.pos != was {
			s.Handle(k.who, proto.Hold{Skill: spearWheel})
			step, busy = 0, min(busy, s.now)
		} else if s.now >= busy && !p.down {
			yaw := math.Atan2(bf.t.pos[2]-p.pos[2], bf.t.pos[0]-p.pos[0])
			n := 0
			for i := 1; i <= len(w.Skills); i++ {
				if s.onBar(p, i) && s.now >= k.ready[i] && w.Pick(i).Harm > 0 {
					n = i
					break
				}
			}
			long := 0.0
			if n > 0 {
				k.ready[n], step = s.now+w.Pick(n).Wait, 0
				s.robotStrikes(k.who, proto.Strike{Skill: n, Yaw: yaw, Point: p.pos})
				long = w.Pick(n).Act.Length()
				if h := w.Pick(n).Held; h != nil {
					long = w.Pick(n).Act.HitTime() + h.Most + 0.4
				}
			} else {
				s.robotStrikes(k.who, proto.Strike{Combo: step, Yaw: yaw})
				b := w.Basic
				if step > 0 {
					b = w.Steps[step-1]
				}
				step = (step + 1) % (1 + len(w.Steps))
				long = b.Act.Length()
			}
			busy = s.now + long/kidPace
		}
		s.Events(k.who)
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(bf.t.health) / float64(bf.t.most)}
}

// At the same level the spear is as good against the end boss as the sword,
// within 15%.
func TestSpearIsAsGoodAsTheSword(t *testing.T) {
	t.Parallel()
	sword := fightBoss(t, crew(1, expected), []progress.Type{progress.SwordShield}, false, freshLimit)
	spear := spearBoss(t, expected, progress.Twists{})
	t.Logf("the end boss at the level band: sword %v, spear %v", sword, spear)
	if !sword.won || !spear.won || spear.seconds > sword.seconds*1.15 || spear.seconds < sword.seconds*0.85 {
		t.Errorf("the spear takes %v and the sword %v: more than 15%% apart", spear, sword)
	}
}

// spearFlight is where a skill has the keeper's body: from a place to
// another, and how high.
type spearFlight struct {
	start, end float64
	from, to   [3]float64
	up         func(at float64) float64
}

func (v *spearFlight) at(now float64) [3]float64 {
	k := max(0, min(1, (now-v.start)/(v.end-v.start)))
	out := v.from
	for i := range out {
		out[i] += (v.to[i] - v.from[i]) * k
	}
	if v.up != nil {
		out[1] += v.up(now)
	}
	return out
}

// spearScore plays one fight as twistRing.score does, but the keeper's body
// goes where the skill takes it, as their own game does: along the line, back
// and forth again, up on the spear, into the air. The second press comes a
// second after the first hit. It gives the harm done and the health gained.
func (s *twistRing) spearScore(tw progress.Twists, place int, how twistFight, seed int) (harm, health float64) {
	f := progress.Spear
	p, r, ks := s.ks[0], s.spar, s.ks
	p.char.Hand, p.char.Weapons[f].Level, p.char.Weapons[f].Twists = f, progress.MaxLevel, tw
	w := s.held(p)
	if place > 0 {
		p.char.Loadout[f] = [progress.BarSlots]uint8{uint8(w.Pick(place).Level)}
	}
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
	var ways []spearFlight
	stand := func(i int) [3]float64 {
		k := ks[i]
		if i == 0 {
			for j := range ways {
				if v := &ways[j]; s.now >= v.start && s.now < v.end {
					return v.at(s.now)
				}
			}
		}
		a, d := turn+2.1*float64(i), 2.0
		if how.walks {
			a += (s.now - start) * 0.7
		}
		if i == 0 {
			a, d = a+math.Pi, 3.5
		}
		want := [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
		if i == 0 && s.now > start {
			o := nearestThing(r.foes, k.pos)
			dir, _ := toward(o.pos, k.pos)
			want = [3]float64{o.pos[0] + dir[0]*2.5, groundsFloor, o.pos[2] + dir[2]*2.5}
		}
		if far, step := flat(want, k.pos), 5*simStep; far > step && s.now > start {
			g := step / far
			return [3]float64{k.pos[0] + (want[0]-k.pos[0])*g, groundsFloor, k.pos[2] + (want[2]-k.pos[2])*g}
		}
		return want
	}
	ready, again, home := s.now+0.5, math.Inf(1), [3]float64{}
	var was [3]int
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
	}
	for s.now < start+twistLasts {
		for i, k := range ks {
			to := stand(i)
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: k.yaw})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most() // made whole, uncounted
			}
		}
		if place > 0 && s.now >= ready {
			k := w.Pick(place)
			yaw, point := s.twistAim(p, ks, k)
			home = p.pos
			s.robotStrikes(p.number, proto.Strike{Skill: place, Yaw: yaw, Point: point})
			ways = spearWays(k, s.now, p.pos, yaw)
			ready = s.now + k.Wait + 0.5
			if k.Again != nil {
				again = s.now + k.Act.HitTime() + 1
			}
		}
		if s.now >= again {
			again = math.Inf(1)
			yaw := math.Atan2(home[2]-p.pos[2], home[0]-p.pos[0])
			s.robotStrikes(p.number, proto.Strike{Skill: place, Press: 1, Yaw: yaw, Point: home})
			ways = append(ways, spearFlight{start: s.now + 0.28, end: s.now + 0.48, from: p.pos, to: home})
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

// spearWays gives the ways of a skill's body from the press on.
func spearWays(k *combat.Skill, now float64, at [3]float64, yaw float64) []spearFlight {
	sin, cos := math.Sincos(yaw)
	ahead := func(from [3]float64, d float64) [3]float64 {
		return [3]float64{from[0] + cos*d, from[1], from[2] + sin*d}
	}
	lands := now + k.Act.HitTime()
	if v, ok := combat.Own[combat.SpearPerch](k); ok {
		return []spearFlight{{start: now, end: lands + v.Seconds, from: at, to: at, up: func(t float64) float64 { return v.Height * max(0, min(1, (t-lands)/0.25)) }}}
	}
	if v, ok := combat.Own[combat.SpearFloats](k); ok {
		end := now + 0.2 + k.Held.Most
		return []spearFlight{{start: now + 0.2, end: end, from: at, to: at, up: func(t float64) float64 { return v.Up - v.Sink*(t-now-0.2) }}}
	}
	m := k.Move
	if m == nil {
		return nil
	}
	wait := 0.0
	if v, ok := combat.Own[combat.SpearWaits](k); ok {
		wait = v.Seconds
	}
	d := m.Blocks
	if m.Back {
		d = -d
	}
	out := []spearFlight{{start: now + wait, end: now + wait + m.Seconds, from: at, to: ahead(at, d)}}
	if v, ok := combat.Own[combat.SpearSlings](k); ok {
		off := lands + v.After
		out = append(out, spearFlight{start: out[0].end, end: off, from: out[0].to, to: out[0].to},
			spearFlight{start: off, end: off + combat.SpearFlight, from: out[0].to, to: ahead(out[0].to, v.Blocks)})
	}
	return out
}

// The two Twists of a pair are worth the same, within twistBand, as those of
// the first weapons (TestTwistPairsAreBalanced). The kinds of fight are the
// Great Axe's.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestSpearTwists -v
func TestSpearTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	const seeds = 72 // fewer give another answer each time a number changes
	f := progress.Spear
	w := combat.Of(f)
	for at := range progress.Perks {
		place := w.Twists[at][0].Skill // the skill's place
		t.Run(w.Skills[place-1].ID, func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			ring.ks[0].char.Weapons[f].Unlocked = true // or its picks are shut
			bare := map[string][seeds]float64{}
			for _, how := range axeFights {
				var each [seeds]float64
				for seed := range seeds {
					_, each[seed] = ring.spearScore(progress.Twists{}, 0, how, seed)
				}
				bare[how.say] = each
			}
			var sums [3]float64
			for pick := range sums {
				line := ""
				for _, how := range axeFights {
					sum, harms := 0.0, 0.0
					for seed := range seeds {
						harm, with := ring.spearScore(picked(at, pick), place, how, seed)
						sum += (harm + with - bare[how.say][seed]) / seeds
						harms += harm / seeds
					}
					sums[pick] += sum / float64(len(axeFights))
					line += fmt.Sprintf(" %6.0f (%4.0f)", sum, harms)
				}
				if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
					t.Logf("%-16s pick %d %6.0f |%s", w.Pick(place).ID, pick, sums[pick], line)
				}
			}
			if a, b := sums[1], sums[2]; a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}
