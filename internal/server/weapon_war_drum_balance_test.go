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

// The balance of the War Drum (docs/storyboards/war-drum.md): at equal level
// it is as good for a party as the Ember Censer, the first weapon of its
// family, and neither Twist of a pair is the right one.
//
// The fights are those of TestTwistPairsAreBalanced, but the two friends
// fight too, one with the Sword & Shield and one with the Fire Staff, with
// every skill they have: a drum does its work through them. What a weapon is
// worth is the harm the three do and the health they have more than in the
// same fight with nothing in the third one's hands. The keepers' waits run
// in their games, so the bots take a drum roll off theirs as a game does.
// The drummer presses a Boom on the beat when it is a third of a second off
// or less, and does not wait for it else: about every second one is big.
//
//	EMBERKEEP_DRUM_TABLE=1 go test ./internal/server -run TestWarDrumIsAsGood -v
const (
	drumBand  = 0.15 // of the Ember Censer
	drumSeeds = 24
	drumWaits = 0.35
)

// drumPlay is what the keeper with the weapon does.
type drumPlay struct {
	f      progress.Type
	tw     progress.Twists
	places []int // the skills used, each as soon as it is ready
	basic  bool
	level  int
	// idle says that the friends stand there, as in the test of the other
	// Twists: for a skill that does not work through them. took counts the
	// seconds a drum roll takes off the three's waits, and nothing else.
	idle, took bool
}

// drumBot is one of the three.
type drumBot struct {
	p      *player
	w      *combat.Weapon
	places []int
	basic  bool
	ready  map[int]float64
	busy   float64
	dice   uint32
}

// slow gives how long a child takes to press the next key, in seconds: up to
// a quarter, never twice the same, so that no two fights fall into one
// step. It is the same in every run of the test.
func (b *drumBot) slow() float64 {
	b.dice = b.dice*1664525 + 1013904223
	return 0.25 * float64(b.dice>>16) / 65536
}

// drumScore plays one fight, and gives the harm the three did and the
// health they gained (below 0: lost).
func (s *twistRing) drumScore(how twistFight, seed int, play drumPlay) (worth float64) {
	r, ks := s.spar, s.ks
	s.now = combat.DrumRound * math.Ceil(s.now/combat.DrumRound+1) // every fight starts with a round of the beat
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != r })
	r.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	var bots []*drumBot
	for i, k := range ks {
		f, tw := play.f, play.tw
		if i > 0 {
			f, tw = []progress.Type{progress.SwordShield, progress.FireStaff}[i-1], progress.Twists{}
		}
		k.blows, k.ward, k.guard, k.parts, k.down, k.fighting = nil, 0, nil, keeperParts{}, false, true
		k.char.Hand = f
		k.char.Weapons[f].Unlocked, k.char.Weapons[f].Level, k.char.Weapons[f].Twists = true, play.level, tw
		b := &drumBot{p: k, w: s.held(k), places: play.places, basic: play.basic, ready: map[int]float64{}, busy: s.now + 0.5 + 0.1*float64(i), dice: uint32(100*seed + i)}
		if i > 0 {
			b.places, b.basic = drumPlaces(b.w, play.level), true
			if play.idle {
				b.places, b.basic = nil, false
			}
		}
		bots = append(bots, b)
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
		if far, step := flat(want, ks[i].pos), 5*simStep*ks[i].hasteOf(s.now); far > step && s.now > start {
			g := step / far
			return [3]float64{ks[i].pos[0] + (want[0]-ks[i].pos[0])*g, groundsFloor, ks[i].pos[2] + (want[2]-ks[i].pos[2])*g}
		}
		return want
	}
	var was [3]int
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
		s.Events(k.number)
	}
	took := 0.0
	for s.now < start+twistLasts {
		for i, b := range bots {
			k := b.p
			near := r.foes[0]
			for _, o := range r.foes {
				if flat(o.pos, k.pos) < flat(near.pos, k.pos) {
					near = o
				}
			}
			yaw := math.Atan2(near.pos[2]-k.pos[2], near.pos[0]-k.pos[0])
			to := stand(i)
			for range 2 {
				s.Handle(k.number, proto.Moved{Pos: to, Yaw: yaw})
			}
			worth += float64(k.health - was[i])
			if was[i] = k.health; 3*k.health < k.most() {
				k.health, was[i] = k.most(), k.most() // made whole, uncounted
			}
			for _, e := range s.Events(k.number) {
				if e, ok := e.(proto.Spot); ok && e.Family == progress.WarDrum && e.Follow == k.number && e.Radius == combat.DrumMark {
					took += combat.DrumGives(e.Twist/16, e.Twist%16)
					for n := range b.ready {
						if _, drums := combat.Own[combat.Hurry](b.w.Pick(n)); !drums {
							b.ready[n] -= combat.DrumGives(e.Twist/16, e.Twist%16)
						}
					}
				}
			}
			if s.now >= b.busy {
				s.drumAct(b, yaw, near)
			}
		}
		s.Tick(simStep)
	}
	if play.took {
		return took
	}
	for _, o := range r.foes {
		worth += float64(lots - o.health)
	}
	return worth
}

// drumAct uses the first skill that is ready, or the basic attack.
func (s *twistRing) drumAct(b *drumBot, yaw float64, near *thing) {
	k, p := b.w, b.p
	for _, n := range b.places {
		if s.now < b.ready[n] {
			continue
		}
		sk := k.Pick(n)
		if sk.Around > 0 && sk.Harm > 0 && flat(near.pos, p.pos) > sk.Around+near.girth {
			continue // nobody is in it
		}
		p.char.Loadout[p.char.Hand] = [progress.BarSlots]uint8{uint8(sk.Level)}
		point := near.pos
		if sk.Spot != nil && sk.Spot.Friendly() {
			_, point = s.twistAim(p, s.ks, sk)
		}
		s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
		b.ready[n] = s.now + sk.Wait + 0.5
		b.busy = s.now + sk.Act.Length()/kidPace + b.slow()
		if sk.Held != nil {
			b.busy = s.now + sk.Act.HitTime() + sk.Held.Most + 0.25 + b.slow()
		}
		return
	}
	if !b.basic {
		return
	}
	if p.char.Hand == progress.WarDrum {
		if off := combat.DrumOff(s.now); off < 0 && off > -drumWaits && off < -0.1 {
			return // it waits for the beat
		}
	}
	if sw := k.Back.Act; sw != nil && p.char.Hand == progress.SwordShield && flat(near.pos, p.pos)-near.girth > 2.5 {
		return
	}
	s.robotStrikes(p.number, proto.Strike{Yaw: yaw})
	b.busy = s.now + max(0.5, k.Basic.Act.Length())/kidPace + b.slow()
}

// drumWorth gives what a play does in each kind of fight, and in all.
func (s *twistRing) drumWorth(play drumPlay) (each []float64, all float64) {
	for _, how := range twistFights {
		sum := 0.0
		for seed := range drumSeeds {
			sum += s.drumScore(how, seed, play) / drumSeeds
		}
		each = append(each, sum)
		all += sum / float64(len(twistFights))
	}
	return each, all
}

func drumLine(t *testing.T, name string, each []float64, all float64) {
	if os.Getenv("EMBERKEEP_DRUM_TABLE") == "" {
		return
	}
	out := fmt.Sprintf("%-20s %6.0f |", name, all)
	for _, v := range each {
		out += fmt.Sprintf(" %6.0f", v)
	}
	t.Log(out)
}

// drumPlaces gives the skills a weapon has at a level, the last one first.
func drumPlaces(w *combat.Weapon, level int) (out []int) {
	for i, k := range w.Skills {
		if k.Level <= level && k.Guard == nil && k.Name != "Rekindle" {
			out = append(out, i+1)
		}
	}
	slices.Reverse(out)
	return out
}

func TestWarDrumIsAsGoodAsTheCenser(t *testing.T) {
	t.Parallel()
	for _, level := range []int{1, 5, progress.MaxLevel} {
		t.Run(fmt.Sprint("level ", level), func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			bare, none := ring.drumWorth(drumPlay{f: progress.EmberCenser, level: level})
			drumLine(t, "nothing", bare, none)
			worth := map[progress.Type]float64{}
			for _, f := range []progress.Type{progress.EmberCenser, progress.WarDrum} {
				each, all := ring.drumWorth(drumPlay{f: f, level: level, basic: true, places: drumPlaces(combat.Of(f), level)})
				drumLine(t, f.ID(), each, all-none)
				worth[f] = all - none
			}
			if os.Getenv("EMBERKEEP_DRUM_TABLE") != "" {
				w := combat.Of(progress.WarDrum)
				each, all := ring.drumWorth(drumPlay{f: progress.WarDrum, level: level, basic: true})
				drumLine(t, "only Boom", each, all-none)
				for _, n := range drumPlaces(w, level) {
					each, one := ring.drumWorth(drumPlay{f: progress.WarDrum, level: level, basic: true, places: []int{n}})
					drumLine(t, "+ "+w.Pick(n).ID, each, one-all)
				}
			}
			if a, b := worth[progress.EmberCenser], worth[progress.WarDrum]; math.Abs(b/a-1) > drumBand {
				t.Errorf("the drum is worth %.0f and the censer %.0f: %+.0f%%, want within %.0f%%", b, a, 100*(b/a-1), 100*drumBand)
			}
		})
	}
}

func TestWarDrumTwistsAreBalanced(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.WarDrum)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			ring := newTwistRing(t)
			place := w.Twists[at][0].Skill
			play := drumPlay{f: progress.WarDrum, level: progress.MaxLevel} // nothing but the skill, as in TestTwistPairsAreBalanced
			play.took = place == 3
			play.idle = place == 2 || place == 4
			_, none := ring.drumWorth(play)
			play.places = []int{place}
			each, all := ring.drumWorth(play)
			drumLine(t, w.Pick(place).ID, each, all-none)
			var worth [2]float64
			for i := range worth {
				play.tw = picked(at, i+1)
				each, all := ring.drumWorth(play)
				worth[i] = all - none
				drumLine(t, w.Twists[at][i].ID, each, worth[i])
			}
			if a, b := worth[0], worth[1]; a <= 0 || b <= 0 || max(a, b) > min(a, b)*(1+twistBand) {
				t.Errorf("%s is worth %.0f and %s %.0f: more than %.0f%% apart", w.Twists[at][0].ID, a, w.Twists[at][1].ID, b, 100*twistBand)
			}
		})
	}
}
