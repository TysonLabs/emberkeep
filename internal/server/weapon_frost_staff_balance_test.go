package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Frost Staff's balance (#469): at equal level it is within frostBand of
// the Fire Staff, the first weapon of its family, and neither Twist of a
// pair is more than twistBand better at its job.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestFrostStaffBalance -v
//
// prints the numbers.
const frostBand = 0.15

func gapOf(a, b float64) float64 { return max(a, b)/min(a, b) - 1 }

// Against the end boss, alone and beside a Sword & Shield.
func TestFrostStaffBalanceAtTheBoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		var took [2]float64
		for i, f := range []progress.Type{progress.FireStaff, progress.FrostStaff} {
			fs := []progress.Type{f, progress.SwordShield}[:n]
			got := fightBoss(t, crew(n, expected), fs, false, freshLimit)
			if took[i] = got.seconds; !got.won {
				t.Errorf("%d %s: %v", n, f.ID(), got)
			}
		}
		if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
			t.Logf("%d keepers: fire %s, frost %s", n, clock(took[0]), clock(took[1]))
		}
		if gapOf(took[0], took[1]) > frostBand {
			t.Errorf("%d keepers: the Fire Staff takes %s and the Frost Staff %s", n, clock(took[0]), clock(took[1]))
		}
	}
}

// frostRing plays the fights of the Twists' balance as a child who knows the
// Frost Staff does: it presses a second time, runs up the ramp, and stands
// still as a snowman. With all it uses every skill on its bar and the basic
// attack between.
type frostRing struct{ *twistRing }

func (r frostRing) score(f progress.Type, tw progress.Twists, bar []int, basic bool, how twistFight, seed int) (harm, health float64) {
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
			a, d = a+math.Pi, 3.5
		}
		return [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
	}
	ready := map[int]float64{}
	busy := s.now + 0.5
	again := math.Inf(1)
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
			if i == 0 && keeps[frostKept](s.Server).snowmen[k] != nil {
				to = k.pos
			}
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: k.yaw})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most()
			}
		}
		if len(run.foes) > 0 && s.now >= again {
			s.robotStrikes(p.number, proto.Strike{Skill: snowGlobe, Press: 1, Point: p.pos})
			again = math.Inf(1)
		}
		if s.now >= busy {
			use := func(n int, k *combat.Skill) {
				yaw, point := s.twistAim(p, ks, k)
				s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
				ready[n], busy = s.now+k.Wait+0.5, s.now+k.Act.Length()/kidPace
				if k.Again != nil {
					again = s.now + k.Act.Length() + 0.6
				}
			}
			used := false
			for _, n := range bar {
				if k := w.Pick(n); s.now >= ready[n] {
					use(n, k)
					used = true
					break
				}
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

// worth is harm done and health saved, against the same fights with nothing
// done, over every kind of fight.
func (r frostRing) worth(f progress.Type, tw progress.Twists, bar []int, basic bool, bare [][]float64) (each []float64, all float64) {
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

func bareFights(t *testing.T, seeds int) (bare [][]float64) {
	r := frostRing{newTwistRing(t)}
	for _, how := range twistFights {
		var out []float64
		for seed := range seeds {
			_, health := r.score(progress.FrostStaff, progress.Twists{}, nil, false, how, seed)
			out = append(out, health)
		}
		bare = append(bare, out)
	}
	return bare
}

// With friends, against one, throwers and a crowd: the whole weapon.
func TestFrostStaffBalanceInTheRing(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 3)
	r := frostRing{newTwistRing(t)}
	bar := []int{5, 4, 3, 1}
	fires, fire := r.worth(progress.FireStaff, progress.Twists{}, bar, true, bare)
	frosts, frost := r.worth(progress.FrostStaff, progress.Twists{}, bar, true, bare)
	if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
		t.Logf("fire  %5.0f %v", fire, fires)
		t.Logf("frost %5.0f %v", frost, frosts)
	}
	if gapOf(fire, frost) > frostBand {
		t.Errorf("the Fire Staff is worth %.0f and the Frost Staff %.0f", fire, frost)
	}
}

func TestFrostStaffBalanceOfTheTwists(t *testing.T) {
	t.Parallel()
	bare := bareFights(t, 6)
	w := combat.Of(progress.FrostStaff)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			r := frostRing{newTwistRing(t)}
			bar := []int{w.Twists[at][0].Skill}
			one, a := r.worth(progress.FrostStaff, picked(at, 1), bar, false, bare)
			two, b := r.worth(progress.FrostStaff, picked(at, 2), bar, false, bare)
			if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
				base, c := r.worth(progress.FrostStaff, progress.Twists{}, bar, false, bare)
				t.Logf("%-14s %5.0f %v", w.Pick(bar[0]).ID, c, base)
				t.Logf("%-14s %5.0f %v", w.Twists[at][0].ID, a, one)
				t.Logf("%-14s %5.0f %v", w.Twists[at][1].ID, b, two)
			}
			if a <= 0 || b <= 0 || gapOf(a, b) > twistBand {
				t.Errorf("%s is worth %.0f and %s %.0f", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b)
			}
		})
	}
}
