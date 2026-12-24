package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Throwing Axes' balance (#469): at equal level they are within
// cleaverBand of the Bow, the first weapon of their family, and neither
// Twist of a pair is more than twistBand better at its job.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestThrowingAxesBalance -v
//
// prints the numbers.
const cleaverBand = 0.15

// Against the end boss, alone and beside a Sword & Shield.
func TestThrowingAxesBalanceAtTheBoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		var took [2]float64
		for i, f := range []progress.Type{progress.Bow, progress.ThrowingAxes} {
			fs := []progress.Type{f, progress.SwordShield}[:n]
			got := fightBoss(t, crew(n, expected), fs, false, freshLimit)
			if took[i] = got.seconds; !got.won {
				t.Errorf("%d %s: %v", n, f.ID(), got)
			}
		}
		if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
			t.Logf("%d keepers: bow %s, axes %s", n, clock(took[0]), clock(took[1]))
		}
		if gapOf(took[0], took[1]) > cleaverBand {
			t.Errorf("%d keepers: the Bow takes %s and the Throwing Axes %s", n, clock(took[0]), clock(took[1]))
		}
	}
}

// cleaverRing plays the fights of the Twists' balance as a child who knows
// the Throwing Axes does: it whistles when two cleavers lie out there, and it
// slides to one side and then to the other. With basic it throws between
// its skills. What it slides stays: it walks back by itself.
//
// They stand well behind their friends, as who throws and shoots does, and
// use the storm only when somebody has come near.
type cleaverRing struct{ *twistRing }

const cleaverStands = 7.0 // from the middle, in blocks

func (r cleaverRing) score(f progress.Type, tw progress.Twists, bar []int, basic bool, how twistFight, seed int) (harm, health float64) {
	s := r.twistRing
	p, run, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = f
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	w := s.held(p)
	p.char.Loadout[f] = [progress.BarSlots]uint8{}
	for i, n := range bar {
		p.char.Loadout[f][i] = uint8(w.Pick(n).Level)
	}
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
	at := func(i int) [3]float64 {
		a := turn + 2.1*float64(i)
		if how.walks {
			a += (s.now - start) * 0.7
		}
		d := 2.0
		if i == 0 {
			a, d = a+math.Pi, cleaverStands
		}
		return [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
	}
	ready := map[int]float64{}
	busy := s.now + 0.5
	var slides combat.CleaverSlide
	slideUntil, slideYaw, side := 0.0, 0.0, 1.0
	var was [3]int
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
	}
	for s.now < start+twistLasts {
		for i, k := range ks {
			to := at(i)
			if d := flat(to, k.pos); s.now > start && d > 5*simStep {
				f := 5 * simStep / d
				to = [3]float64{k.pos[0] + (to[0]-k.pos[0])*f, groundsFloor, k.pos[2] + (to[2]-k.pos[2])*f}
			}
			if i == 0 && s.now < slideUntil {
				step := slides.Blocks / slides.Seconds * simStep
				to = [3]float64{k.pos[0] + step*math.Cos(slideYaw), groundsFloor, k.pos[2] + step*math.Sin(slideYaw)}
			}
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: k.yaw, Aim: k.yaw})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most()
			}
		}
		if s.now >= busy {
			use := func(n int, k *combat.Skill) {
				yaw, point := s.twistAim(p, ks, k)
				s.Handle(p.number, proto.Moved{Pos: p.pos, Yaw: yaw, Aim: yaw}) // they look at what they aim at
				b := proto.Strike{Skill: n, Yaw: yaw, Point: point}
				rest := k.Act.Length()
				if d := w.Basic.Draw; n == 0 && d != nil {
					b.Draw = int(d.Full * 1000)
					rest += d.Full - k.Act.WindUp
				}
				s.robotStrikes(p.number, b)
				ready[n], busy = s.now+k.Wait+0.5, s.now+rest/kidPace
				if c, ok := combat.Own[combat.CleaverSlide](k); ok {
					slides, slideUntil, slideYaw, side = c, s.now+c.Seconds, c.Side(yaw, side), -side
				}
			}
			used := false
			for _, n := range bar {
				k := w.Pick(n)
				if s.now < ready[n] || k.Recall != nil && len(s.parts.marks) < 2 && !(len(bar) > 1 && !basic && len(s.parts.marks) > 0) ||
					k.Move != nil && k.Harm == 0 ||
					k.Self && k.Spot != nil && flat(nearestThing(run.foes, p.pos).pos, p.pos) > k.Spot.Radius {
					continue
				}
				use(n, k)
				used = true
				break
			}
			if !used && basic {
				use(0, &w.Basic)
			}
		}
		s.Tick(simStep)
		for _, k := range ks {
			k.out = nil
		}
	}
	for _, o := range run.foes {
		harm += float64(lots - o.health)
	}
	return harm, health
}

// worth is harm done and health saved, over every kind of fight, against
// the same fights with nothing done.
func (r cleaverRing) worth(f progress.Type, tw progress.Twists, bar []int, basic bool, bare [][]float64) (each []float64, all float64) {
	for i, how := range twistFights {
		sum := 0.0
		for seed, without := range bare[i] {
			harm, with := r.score(f, tw, bar, basic, how, seed)
			sum += (harm + with - without) / float64(len(bare[i]))
		}
		each = append(each, math.Round(sum))
		all += sum / float64(len(twistFights))
	}
	return each, all
}

// With friends, against one, throwers and a crowd: the whole weapon.
func TestThrowingAxesBalanceInTheRing(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 3)
	r := cleaverRing{newTwistRing(t)}
	bar := []int{5, 4, 3, 1} // all but the one that gets out of the way
	bows, bow := r.worth(progress.Bow, progress.Twists{}, bar, true, bare)
	ours, axes := r.worth(progress.ThrowingAxes, progress.Twists{}, bar, true, bare)
	if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
		t.Logf("bow  %5.0f %v", bow, bows)
		t.Logf("axes %5.0f %v", axes, ours)
	}
	if gapOf(bow, axes) > cleaverBand {
		t.Errorf("the Bow is worth %.0f and the Throwing Axes %.0f", bow, axes)
	}
}

// A Twist of Come Back! is counted by what the whistle adds to throwing, and
// one of Sidestep Toss with the whistle that calls its cleavers home.
func TestThrowingAxesBalanceOfTheTwists(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 48) // with fewer, luck or how a processor rounds decides
	w := combat.Of(progress.ThrowingAxes)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			r := cleaverRing{newTwistRing(t)}
			bar, basic, less := []int{w.Twists[at][0].Skill}, false, 0.0
			switch bar[0] {
			case cleaverBack:
				basic = true
				_, less = r.worth(progress.ThrowingAxes, progress.Twists{}, nil, true, bare)
			case cleaverSide:
				bar = append(bar, cleaverBack)
			}
			one, a := r.worth(progress.ThrowingAxes, picked(at, 1), bar, basic, bare)
			two, b := r.worth(progress.ThrowingAxes, picked(at, 2), bar, basic, bare)
			a, b = a-less, b-less
			if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
				base, c := r.worth(progress.ThrowingAxes, progress.Twists{}, bar, basic, bare)
				t.Logf("%-14s %5.0f %v (less %.0f)", w.Pick(bar[0]).ID, c-less, base, less)
				t.Logf("%-14s %5.0f %v", w.Twists[at][0].ID, a, one)
				t.Logf("%-14s %5.0f %v", w.Twists[at][1].ID, b, two)
			}
			if a <= 0 || b <= 0 || gapOf(a, b) > twistBand {
				t.Errorf("%s is worth %.0f and %s %.0f", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b)
			}
		})
	}
}
