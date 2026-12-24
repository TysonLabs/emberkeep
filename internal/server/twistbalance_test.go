package server

import (
	"fmt"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The balance of the Twists of the Fire Staff and the Ember Censer (#482):
// neither pick of a pair is more than twistBand better at the weapon's job.
//
// Three keepers fight on the real server, on the sand of the training
// grounds: one who holds the weapon and uses only the skill, and two friends
// near the creatures. The creatures think, walk and attack as in a game.
// They are the grounds' own and throwers, as in a dungeon, one of them or a
// crowd, and nobody is beaten: a keeper under a third of their health is
// made whole, which is not counted. A keeper stands or walks about. What is
// counted is
//
//	the harm the skill does + the health the three have more than
//	in the same fight without the skill
//
// over many such fights: a push, a stopped shot and a sleepy creature count
// by the health they save. Nothing in it is random.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestTwistPairsAreBalanced -v
//
// prints every pair, and how it does in each kind of fight.
const twistBand = 0.10

// twistFight is one kind of fight.
type twistFight struct {
	say   string
	kinds []int
	walks bool // the keepers walk about
}

var (
	throwers = []int{proto.MireNewt, proto.MireNewt, proto.BloomSpitter}
	crowdOf  = []int{proto.Sproutling, proto.Sproutling, proto.Cinderhound, proto.Sproutling, proto.Sproutling}
	mixed    = []int{proto.Sproutling, proto.Cinderhound, proto.MireNewt, proto.BloomSpitter}
)

var twistFights = []twistFight{
	{"one", []int{proto.Sproutling}, false},
	{"one, walking", []int{proto.Cinderhound}, true},
	{"throwers", throwers, false},
	{"throwers, walking", throwers, true},
	{"a crowd", crowdOf, false},
	{"a crowd, walking", crowdOf, true},
	{"mixed", mixed, false},
	{"mixed, walking", mixed, true},
}

// twistRing is a server with three keepers in a Sparring run, for fight
// after fight.
type twistRing struct {
	*Server
	ks []*player
	// close is how far from the nearest creature the one with the skill
	// stands, for a melee weapon (#469); 0 is behind the friends.
	close float64
	// alone has the friends stand far off: nobody to share with (#475).
	alone bool
}

func newTwistRing(t *testing.T) *twistRing {
	t.Helper()
	s, who := sparGrounds(t, 3)
	r := &twistRing{Server: s}
	for _, n := range who {
		r.ks = append(r.ks, s.at(n))
	}
	s.Handle(who[0], proto.Spar{Act: proto.SparStart})
	for i := 0; s.spar.phase != proto.SparFight && i < 5; i++ {
		passTo(s, s.spar.until+0.01)
	}
	return r
}

// score plays one fight with a skill (0 for none) of a weapon with some
// picks, and gives the harm done and the health the keepers have gained
// (below 0: lost).
func (s *twistRing) score(f progress.Type, tw progress.Twists, place int, how twistFight, seed int) (harm, health float64) {
	p, r, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = f
	p.char.Weapons[f].Level = progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	w := s.held(p)
	if place > 0 {
		p.char.Loadout[f] = [progress.BarSlots]uint8{uint8(w.Pick(place).Level)}
	}
	// Nothing is left of the fight before.
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != r })
	r.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	for _, k := range ks {
		k.blows, k.ward, k.parts, k.down, k.fighting = nil, 0, keeperParts{}, false, true
	}
	const lots = 1 << 20
	start := s.now
	turn := float64(seed) * 2.399 // spread round the circle, never the same twice
	for i, kind := range how.kinds {
		s.lastID++
		a := turn + 0.9*float64(i)
		o := &thing{in: proto.Grounds, id: s.lastID, kind: kind, pos: [3]float64{proto.SparX + 6*math.Cos(a), groundsFloor, proto.SparZ + 6*math.Sin(a)},
			health: lots, most: lots, girth: foes[kind].girth, since: s.now - 10, run: r,
			brain: &brain{at: s.now, turn: float64(1 - 2*(i%2)), ready: s.now + 0.3*float64((seed+i)%5)}}
		s.things = append(s.things, o)
		r.foes = append(r.foes, o)
	}
	// Where each keeper is: the friends in the middle, and the one with the
	// skill a little behind them.
	at := func(i int) [3]float64 {
		a := turn + 2.1*float64(i)
		if how.walks {
			a += (s.now - start) * 0.7
		}
		d := 2.0
		if i == 0 {
			a, d = a+math.Pi, 3.5
		} else if s.alone {
			d = 18
		}
		return [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
	}
	// stand gives where a keeper is to stand now. A hurt one steps over to an
	// ember that lies near, as a child does.
	stand := func(i int) [3]float64 {
		want := at(i)
		k := ks[i]
		if o := nearestThing(r.foes, k.pos); i == 0 && s.close > 0 && s.now > start {
			dir, _ := toward(o.pos, k.pos)
			want = [3]float64{o.pos[0] + dir[0]*s.close, groundsFloor, o.pos[2] + dir[2]*s.close}
		}
		for _, o := range s.parts.ember.embers {
			if 4*k.health < 3*k.most() && (o.by != k || o.apart) && flat(o.said.Pos, want) < 6 {
				want = o.said.Pos
			}
		}
		d := flat(want, k.pos)
		if step := 5 * simStep; d > step && s.now > start {
			f := step / d
			return [3]float64{k.pos[0] + (want[0]-k.pos[0])*f, groundsFloor, k.pos[2] + (want[2]-k.pos[2])*f}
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
			to := stand(i)
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: k.yaw, Aim: k.yaw})
			}
			health += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most() // made whole, uncounted
			}
		}
		if place > 0 && s.now >= ready {
			k := w.Pick(place)
			yaw, point := s.twistAim(p, ks, k)
			s.robotStrikes(p.number, proto.Strike{Skill: place, Yaw: yaw, Point: point})
			ready = s.now + k.Wait + 0.5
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

// twistLasts is how long a fight goes on, in seconds: a few uses of a
// skill.
const twistLasts = 45.0

// twistAim gives how a child uses a skill: a harm skill at the nearest
// enemy, or on it; a healing one on the friend in the middle.
func (s *twistRing) twistAim(p *player, ks []*player, k *combat.Skill) (yaw float64, point [3]float64) {
	near := s.spar.foes[0]
	for _, o := range s.spar.foes {
		if flat(o.pos, p.pos) < flat(near.pos, p.pos) {
			near = o
		}
	}
	yaw = math.Atan2(near.pos[2]-p.pos[2], near.pos[0]-p.pos[0])
	if k.Spot != nil && k.Spot.Friendly() {
		return yaw, [3]float64{(ks[1].pos[0] + ks[2].pos[0]) / 2, p.pos[1], (ks[1].pos[2] + ks[2].pos[2]) / 2}
	}
	return yaw, near.pos
}

// worth gives what a pick is worth in each kind of fight, and in all. bare
// is the same fights without the skill.
func (s *twistRing) worth(f progress.Type, tw progress.Twists, place int, bare [][]float64) (each []float64, all float64) {
	for i, how := range twistFights {
		sum := 0.0
		for seed, without := range bare[i] {
			harm, with := s.score(f, tw, place, how, seed)
			sum += (harm + with - without) / float64(len(bare[i]))
		}
		each = append(each, sum)
		all += sum / float64(len(twistFights))
	}
	return each, all
}

func TestTwistPairsAreBalanced(t *testing.T) {
	t.Parallel()
	const seeds = 6
	bare := make([][]float64, len(twistFights))
	ring := newTwistRing(t)
	for i, how := range twistFights {
		for seed := range seeds {
			_, health := ring.score(progress.FireStaff, progress.Twists{}, 0, how, seed)
			bare[i] = append(bare[i], health)
		}
	}
	for _, f := range []progress.Type{progress.FireStaff, progress.EmberCenser} {
		w := combat.Of(f)
		for at := range progress.Perks {
			t.Run(fmt.Sprintf("%s-%d", f.ID(), at+1), func(t *testing.T) {
				t.Parallel()
				ring := newTwistRing(t)
				place := w.Twists[at][0].Skill
				one, a := ring.worth(f, picked(at, 1), place, bare)
				two, b := ring.worth(f, picked(at, 2), place, bare)
				if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
					base, c := ring.worth(f, progress.Twists{}, place, bare)
					line := func(name string, each []float64, all float64) {
						out := fmt.Sprintf("%-20s %6.0f |", name, all)
						for _, v := range each {
							out += fmt.Sprintf(" %6.0f", v)
						}
						t.Log(out)
					}
					line(w.Pick(place).ID, base, c)
					line(w.Twists[at][0].ID, one, a)
					line(w.Twists[at][1].ID, two, b)
				}
				if a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
					t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
				}
			})
		}
	}
}
