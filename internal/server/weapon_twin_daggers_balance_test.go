package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Twin Daggers' balance (#469): at equal level they are within
// daggerBand of the Sword & Shield, the first weapon of their family, and
// neither Twist of a pair is more than twistBand better at its job.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestTwinDaggersBalance -v
//
// prints the numbers.
const daggerBand = 0.15

// closeBars are the skills both weapons fight with, all that do harm.
var closeBars = map[progress.Type][]int{
	progress.SwordShield: {5, 4, 3, 1},
	progress.TwinDaggers: {burglarDance, littleBoo, buttonToss, behindYou},
	progress.FireStaff:   {5, 4, 3, 1}, // the partner at the boss
}

func setBar(p *player, f progress.Type, w *combat.Weapon, bar []int) {
	p.char.Loadout[f] = [progress.BarSlots]uint8{}
	for i, n := range bar {
		p.char.Loadout[f][i] = uint8(w.Pick(n).Level)
	}
}

// closeBlow is a melee keeper's next blow: the first skill of the bar that
// is ready, else the basic attack, the sword's whole combo with it. It gives
// when the keeper is free again.
type closeHand struct {
	bar   []int
	ready [combat.MaxSkills + 2]float64
	busy  float64
	again float64 // when the second press comes, and of which skill
	press int
	step  int
	t0    float64
}

// next strikes if the hand is free. held says that a skill waits for
// something: Slip Away for a blow to slip.
func (h *closeHand) next(s *Server, p *player, w *combat.Weapon, yaw float64, point [3]float64, basic bool, held func(*combat.Skill) bool) (used *combat.Skill) {
	if h.press > 0 && s.now >= h.again {
		n := h.press
		h.press = 0
		s.robotStrikes(p.number, proto.Strike{Skill: n, Press: 1, Yaw: yaw, Point: point})
		if a := w.Pick(n).Again; a != nil {
			h.busy = s.now + a.Skill.Act.Length()/kidPace
			return a.Skill
		}
	}
	if s.now < h.busy {
		return nil
	}
	if h.step == 0 {
		for _, n := range h.bar {
			k := w.Pick(n)
			if s.now < h.ready[n] || held(k) {
				continue
			}
			s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
			h.ready[n], h.busy = s.now+k.Wait+0.3, s.now+k.Act.Length()/kidPace
			if k.Again != nil {
				h.press, h.again = n, s.now+k.Act.Length()+0.3
				h.busy = max(h.busy, h.again)
			}
			return k
		}
	}
	if !basic {
		return nil
	}
	if w.Back.Act == nil {
		s.robotStrikes(p.number, proto.Strike{Yaw: yaw})
		h.busy = s.now + w.Basic.Act.Length()/kidPace
		return &w.Basic
	}
	f := fluidity.Tuned()
	if h.step == 0 {
		h.t0 = s.now
	}
	s.robotStrikes(p.number, proto.Strike{Combo: h.step, At: int(f.StepStartMS(h.step)), Yaw: yaw})
	if h.step++; h.step < 3 {
		h.busy = h.t0 + f.StepStartMS(h.step)/1000
	} else {
		h.step, h.busy = 0, h.t0+pose.Combo.Length()/kidPace
	}
	return &w.Basic
}

// closeBoss is fightBoss for melee keepers who use all their skills: the
// boss is as it is there, and the keepers step out of its shapes as there.
func closeBoss(t *testing.T, fs []progress.Type) fightResult {
	t.Helper()
	s, who := partyOfN(t, len(fs), Config{OpenEnd: true, SkipTo: 99})
	var ks []*simKeeper
	var hands []*closeHand
	for i, w := range who {
		p, f := s.at(w), fs[i]
		p.char.Hand, p.char.Level = f, expected.keeper
		p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, expected.weapon
		p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: expected.damage}})
		p.kit.Worn[loot.MainHand] = 9000
		s.levelHealth(p)
		setBar(p, f, s.held(p), closeBars[f])
		ks = append(ks, &simKeeper{who: w, p: p, f: progress.SwordShield, angle: -math.Pi/2 - 0.7*float64(i), from: -1})
		hands = append(hands, &closeHand{bar: closeBars[f]})
	}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	if r.delve.boss == nil {
		t.Fatal("no boss")
	}
	bf := r.delve.boss
	for _, k := range ks {
		s.Handle(k.who, proto.Stance{Fighting: true})
	}
	start := s.now
	for s.now-start < freshLimit {
		if bf.t.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		for i, k := range ks {
			p, b := k.p, bf.t.brain
			s.Events(k.who)
			if p.down || !r.has(p) {
				continue
			}
			danger := b.attack != nil && s.now < b.hitAt()
			goal := homeOf(k, r, bf.t)
			switch {
			case danger && (b.inside(p.pos, physics.HalfWidth) || k.from == b.start):
				if k.from != b.start {
					k.from, k.dodge = b.start, safeFrom(r, b, p.pos)
				}
				goal = k.dodge
			case danger && b.inside(goal, physics.HalfWidth):
				goal = p.pos
			}
			if flat(goal, p.pos) > 0.05 {
				walkToward(s, k, goal, bf.t)
				hands[i].step = 0
				continue
			}
			yaw := math.Atan2(bf.t.pos[2]-p.pos[2], bf.t.pos[0]-p.pos[0])
			hands[i].next(s, p, s.held(p), yaw, bf.t.pos, true, func(k *combat.Skill) bool {
				return k.Around > 0 && flat(bf.t.pos, p.pos) > k.Around+bf.t.girth
			})
		}
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(bf.t.health) / float64(bf.t.most)}
}

// Against the end boss, alone and beside a Fire Staff.
func TestTwinDaggersBalanceAtTheBoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		var took [2]float64
		for i, f := range []progress.Type{progress.SwordShield, progress.TwinDaggers} {
			got := closeBoss(t, []progress.Type{f, progress.FireStaff}[:n])
			if took[i] = got.seconds; !got.won {
				t.Errorf("%d %s: %v", n, f.ID(), got)
			}
		}
		if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
			t.Logf("%d keepers: sword %s, daggers %s", n, clock(took[0]), clock(took[1]))
		}
		if gapOf(took[0], took[1]) > daggerBand {
			t.Errorf("%d keepers: the Sword & Shield takes %s and the Twin Daggers %s", n, clock(took[0]), clock(took[1]))
		}
	}
}

// daggerRing plays the fights of the Twists' balance close up: the keeper
// goes to the nearest enemy and cuts it, a run or a slide moves them, and
// Slip Away waits for a blow to slip. Two friends beside them strike with
// the sword's basic attack, for the card, and for Boo to copy.
type daggerRing struct{ *twistRing }

const ringWalk = 6.0 // blocks a second

func (r daggerRing) score(f progress.Type, tw progress.Twists, bar []int, basic bool, how twistFight, seed int) (worth float64) {
	s := r.twistRing
	p, run, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = f
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	w := s.held(p)
	setBar(p, f, w, bar)
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != run })
	run.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	for _, k := range ks {
		k.blows, k.ward, k.parts, k.down, k.fighting = nil, 0, keeperParts{}, false, true
	}
	const lots = 1 << 20
	start := s.now
	turn := float64(seed) * 2.399
	for i, kind := range how.kinds {
		s.lastID++
		a := turn + 0.9*float64(i)
		o := &thing{in: proto.Grounds, id: s.lastID, kind: kind, pos: [3]float64{proto.SparX + 6*math.Cos(a), groundsFloor, proto.SparZ + 6*math.Sin(a)},
			health: lots, most: lots, girth: foes[kind].girth, since: s.now - 10, run: run,
			brain: &brain{at: s.now, turn: float64(1 - 2*(i%2)), ready: s.now + 0.3*float64((seed+i)%5)}}
		s.things = append(s.things, o)
		run.foes = append(run.foes, o)
	}
	nearest := func(k *player) *thing { return nearestThing(run.foes, k.pos) }
	friends := func(i int) [3]float64 {
		a := turn + 2.1*float64(i)
		if how.walks {
			a += (s.now - start) * 0.7
		}
		return [3]float64{proto.SparX + 2*math.Cos(a), groundsFloor, proto.SparZ + 2*math.Sin(a)}
	}
	step := func(from, to [3]float64) [3]float64 {
		if d := flat(to, from); d > ringWalk*simStep {
			g := ringWalk * simStep / d
			return [3]float64{from[0] + (to[0]-from[0])*g, groundsFloor, from[2] + (to[2]-from[2])*g}
		}
		return to
	}
	var was [3]int
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
	}
	hand := &closeHand{bar: bar, busy: s.now + 0.5}
	mates := []*closeHand{{busy: s.now + 0.4}, {busy: s.now + 0.7}}
	place := [3]float64{proto.SparX - 3.5*math.Cos(turn), groundsFloor, proto.SparZ - 3.5*math.Sin(turn)}
	home := place
	for s.now < start+twistLasts {
		near := nearest(p)
		yaw := math.Atan2(near.pos[2]-p.pos[2], near.pos[0]-p.pos[0])
		if d := flat(near.pos, place); s.now >= hand.busy-0.25 && d > near.girth+1.4 {
			g := 1 - (near.girth+1.2)/d
			place = step(place, [3]float64{place[0] + (near.pos[0]-place[0])*g, groundsFloor, place[2] + (near.pos[2]-place[2])*g})
		}
		for i, k := range ks {
			to := place
			if i > 0 {
				to = friends(i)
				if s.now > start {
					to = step(k.pos, to)
				}
			}
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: k.yaw})
			}
			worth += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most()
			}
		}
		in := flat(near.pos, place) < near.girth+2
		used := hand.next(s.Server, p, w, yaw, near.pos, basic && in, func(k *combat.Skill) bool {
			if _, slip := combat.Own[combat.EmptyCoat](k); slip {
				for _, o := range run.foes { // a blow is about to land on them
					if b := o.brain; b.winding() && b.hitAt()-s.now < 0.5 && b.inside(p.pos, physics.HalfWidth) {
						return false
					}
				}
				return true
			}
			return !in && (k.Move == nil || flat(near.pos, place) > k.Move.Blocks)
		})
		if used != nil && used.Move != nil {
			sin, cos := math.Sincos(yaw)
			far := used.Move.Blocks
			switch {
			case used.Move.Back:
				far = -far
			case used.Move.To == combat.ToHome:
				place, far = home, 0
			}
			home = p.pos
			place = [3]float64{place[0] + cos*far, groundsFloor, place[2] + sin*far}
			if d := math.Hypot(place[0]-proto.SparX, place[2]-proto.SparZ); d > 9 {
				place[0], place[2] = proto.SparX+(place[0]-proto.SparX)*9/d, proto.SparZ+(place[2]-proto.SparZ)*9/d
			}
		}
		for i, m := range mates {
			k := ks[i+1]
			o := nearest(k)
			k.char.Hand = progress.SwordShield
			if flat(o.pos, k.pos) < o.girth+2.5 {
				m.next(s.Server, k, s.held(k), math.Atan2(o.pos[2]-k.pos[2], o.pos[0]-k.pos[0]), o.pos, true, nil)
			}
		}
		s.Tick(simStep)
		for _, k := range ks {
			k.out = nil
		}
	}
	for _, o := range run.foes {
		worth += float64(lots - o.health)
	}
	return worth
}

// worth is harm done and health saved, with what the friends do, against the
// same fights in which the keeper does nothing.
func (r daggerRing) worth(f progress.Type, tw progress.Twists, bar []int, basic bool, bare [][]float64) (each []float64, all float64) {
	for i, how := range twistFights {
		sum := 0.0
		for seed, without := range bare[i] {
			sum += (r.score(f, tw, bar, basic, how, seed) - without) / float64(len(bare[i]))
		}
		each = append(each, math.Round(sum))
		all += sum / float64(len(twistFights))
	}
	return each, all
}

// besideFriends gives the fights without a skill: the keeper does nothing,
// or with basic only the basic attack.
func besideFriends(t *testing.T, seeds int, basic bool) (bare [][]float64) {
	r := daggerRing{newTwistRing(t)}
	for _, how := range twistFights {
		var out []float64
		for seed := range seeds {
			out = append(out, r.score(progress.TwinDaggers, progress.Twists{}, nil, basic, how, seed))
		}
		bare = append(bare, out)
	}
	return bare
}

// With friends, against one, throwers and a crowd: the whole weapon.
func TestTwinDaggersBalanceInTheRing(t *testing.T) {
	t.Parallel()
	bare := besideFriends(t, 4, false)
	r := daggerRing{newTwistRing(t)}
	swords, sword := r.worth(progress.SwordShield, progress.Twists{}, closeBars[progress.SwordShield], true, bare)
	daggers, dagger := r.worth(progress.TwinDaggers, progress.Twists{}, closeBars[progress.TwinDaggers], true, bare)
	if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
		t.Logf("sword   %5.0f %v", sword, swords)
		t.Logf("daggers %5.0f %v", dagger, daggers)
	}
	if gapOf(sword, dagger) > daggerBand {
		t.Errorf("the Sword & Shield is worth %.0f and the Twin Daggers %.0f", sword, dagger)
	}
}

// Little Boo's Twists are played with the basic attack, for him to have a cut
// to copy, and are worth what they add to it.
func TestTwinDaggersBalanceOfTheTwists(t *testing.T) {
	t.Parallel()
	still, cutting := besideFriends(t, 72, false), besideFriends(t, 72, true) // with fewer, luck or how a processor rounds decides
	w := combat.Of(progress.TwinDaggers)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			r := daggerRing{newTwistRing(t)}
			bar := []int{w.Twists[at][0].Skill}
			basic, bare := false, still
			if bar[0] == littleBoo {
				basic, bare = true, cutting
			}
			one, a := r.worth(progress.TwinDaggers, picked(at, 1), bar, basic, bare)
			two, b := r.worth(progress.TwinDaggers, picked(at, 2), bar, basic, bare)
			if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
				base, c := r.worth(progress.TwinDaggers, progress.Twists{}, bar, basic, bare)
				t.Logf("%-18s %5.0f %v", w.Pick(bar[0]).ID, c, base)
				t.Logf("%-18s %5.0f %v", w.Twists[at][0].ID, a, one)
				t.Logf("%-18s %5.0f %v", w.Twists[at][1].ID, b, two)
			}
			if a <= 0 || b <= 0 || gapOf(a, b) > twistBand {
				t.Errorf("%s is worth %.0f and %s %.0f", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b)
			}
		})
	}
}
