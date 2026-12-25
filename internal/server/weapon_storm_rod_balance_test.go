package server

import (
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Storm Rod's balance (#469): at equal level it is within stormBand of
// the Fire Staff, the first weapon of its family, and neither Twist of a
// pair is more than twistBand better at its job.
//
//	EMBERKEEP_TWIST_TABLE=1 go test ./internal/server -run TestStormRodBalance -v
//
// prints the numbers.
const stormBand = 0.15

// fightBossStorm is fightBoss with a keeper who knows the Storm Rod: they
// put up all three stars, and shuffle on the spot while the socks gather.
func fightBossStorm(t *testing.T, kits []loadout, families []progress.Type, limit float64) fightResult {
	t.Helper()
	s, who := partyOfN(t, len(kits), Config{OpenEnd: true, SkipTo: 99})
	var ks []*simKeeper
	for i, w := range who {
		p, f := s.at(w), families[i]
		p.char.Hand, p.char.Level = f, kits[i].keeper
		p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, kits[i].weapon
		p.kit.Pieces = append(p.kit.Pieces, gear.Piece{ID: 9000, Slot: loot.MainHand, Rarity: loot.Uncommon, Line: gear.LineOf(f), Numbers: loot.Numbers{Attack: kits[i].damage}})
		p.kit.Worn[loot.MainHand] = 9000
		s.levelHealth(p)
		ks = append(ks, &simKeeper{who: w, p: p, f: f, angle: -math.Pi/2 + []float64{0, -0.7}[i], from: -1})
	}
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	bf := r.delve.boss
	boss := bf.t
	for _, k := range ks {
		s.Handle(k.who, proto.Stance{Fighting: true})
	}
	start := s.now
	for n := 0; s.now-start < limit; n++ {
		if boss.health <= 0 || r.delve.boss == nil {
			return fightResult{won: true, seconds: s.now - start}
		}
		for i, k := range ks {
			if i == 0 && flat(boss.pos, k.p.pos) > 5+boss.girth {
				k.ready[weatherVane] = max(k.ready[weatherVane], s.now+0.1) // the arrow would find nobody
			}
			simAct(s, k, r, bf, false)
			if i == 0 {
				if s.starsUp(k.p)%combat.StarCount != 0 {
					k.ready[joinTheStars] = 0
				}
				if s.gathers(k.p) {
					to := k.p.pos
					to[0] += 0.2 * float64(1-2*(n/4%2))
					s.Handle(k.who, proto.Moved{Pos: to, Yaw: k.p.yaw})
				}
			}
			s.Events(k.who)
		}
		s.Tick(simStep)
	}
	return fightResult{seconds: s.now - start, left: float64(boss.health) / float64(boss.most)}
}

// starsUp counts the stars a keeper has put up, or is putting up.
func (s *Server) starsUp(p *player) int {
	n := len(p.parts.stars)
	for _, b := range p.blows {
		if b.skill.Stars != nil {
			n++
		}
	}
	return n
}

func (s *Server) gathers(p *player) bool {
	for _, o := range keeps[stormKept](s).socks {
		if o.by == p && !o.ready {
			return true
		}
	}
	return false
}

// Against the end boss, alone and beside a Sword & Shield.
func TestStormRodBalanceAtTheBoss(t *testing.T) {
	t.Parallel()
	for _, n := range []int{1, 2} {
		fs := []progress.Type{progress.FireStaff, progress.SwordShield}[:n]
		fire := fightBoss(t, crew(n, expected), fs, false, freshLimit)
		storm := fightBossStorm(t, crew(n, expected), append([]progress.Type{progress.StormRod}, fs[1:]...), freshLimit)
		if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
			t.Logf("%d keepers: fire %s, storm %s", n, clock(fire.seconds), clock(storm.seconds))
		}
		if !fire.won || !storm.won || gapOf(fire.seconds, storm.seconds) > stormBand {
			t.Errorf("%d keepers: the Fire Staff takes %s and the Storm Rod %s", n, clock(fire.seconds), clock(storm.seconds))
		}
	}
}

// stormRing plays the fights of the Twists' balance as a child who knows the
// Storm Rod does: shuffles for its stars and then pokes somebody, puts all
// three stars of a triangle round who is there, and blinks away from what is
// about to land. A friend takes a hand held out, and gets a spark passed on.
type stormRing struct {
	*twistRing
	idle bool // it stands where it does with the skill, and uses none
}

func (r stormRing) score(tw progress.Twists, bar []int, basic bool, how twistFight, seed int) (harm, health float64) {
	const f = progress.StormRod
	s := r.twistRing
	p, run, ks := s.ks[0], s.spar, s.ks
	p.char.Hand = f
	p.char.Weapons[f].Unlocked, p.char.Weapons[f].Level = true, progress.MaxLevel
	p.char.Weapons[f].Twists = tw
	w := s.held(p)
	p.char.Loadout[f] = [progress.BarSlots]uint8{}
	only := 0
	if !basic && len(bar) == 1 {
		only = bar[0]
	}
	for i, n := range bar {
		p.char.Loadout[f][i] = uint8(w.Pick(n).Level)
	}
	s.things = keepIf(s.things, func(t *thing) bool { return t.run != run })
	run.foes, s.shots, s.spots, s.burns, s.parts = nil, nil, nil, nil, parts{at: s.now}
	for _, k := range ks {
		k.blows, k.ward, k.parts, k.down, k.fighting = nil, 0, keeperParts{}, false, true
	}
	const lots = 1 << 20
	start, turn := s.now, float64(seed)*2.399
	for i, kind := range how.kinds {
		s.lastID++
		a := turn + 0.9*float64(i)
		o := &thing{in: proto.Grounds, id: s.lastID, kind: kind, pos: [3]float64{proto.SparX + 6*math.Cos(a), groundsFloor, proto.SparZ + 6*math.Sin(a)},
			health: lots, most: lots, girth: foes[kind].girth, since: s.now - 10, run: run,
			brain: &brain{at: s.now, turn: float64(1 - 2*(i%2)), ready: s.now + 0.3*float64((seed+i)%5)}}
		s.things = append(s.things, o)
		run.foes = append(run.foes, o)
	}
	home := func(i int) [3]float64 {
		a := turn + 2.1*float64(i)
		if how.walks {
			a += (s.now - start) * 0.7
		}
		d := 2.0
		if i == 0 {
			a, d = a+math.Pi, 3.5
			switch only {
			case blinkAway, staticSocks: // beside a friend
				a, d = a-math.Pi+2.1, 3.3
			case weatherVane: // in the middle of it
				d = 1
			}
		}
		return [3]float64{proto.SparX + d*math.Cos(a), groundsFloor, proto.SparZ + d*math.Sin(a)}
	}
	ready := map[int]float64{}
	busy := s.now + 0.5
	var was [3]int
	var gone [3]float64 // until when each stays where a Blink put them
	for i, k := range ks {
		k.health = 2 * k.most() / 3
		was[i] = k.health
	}
	blinked, left := math.Inf(1), [3]float64{}
	yaw := 0.0
	for n := 0; s.now < start+twistLasts; n++ {
		for i, k := range ks {
			to := home(i)
			if i == 0 && s.gathers(p) { // up and down, as fast as it goes
				sin, cos := math.Sincos(turn)
				step := 5 * simStep * float64(1-2*(n/8%2))
				to = [3]float64{k.pos[0] + step*cos, groundsFloor, k.pos[2] + step*sin}
			}
			if d := flat(to, k.pos); s.now > start && d > 5*simStep {
				g := 5 * simStep / d
				to = [3]float64{k.pos[0] + (to[0]-k.pos[0])*g, groundsFloor, k.pos[2] + (to[2]-k.pos[2])*g}
			}
			if s.now < gone[i] {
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
		put := func(i int, to [3]float64) {
			for range 2 {
				s.Handle(ks[i].number, proto.Moved{Pos: to, Yaw: ks[i].yaw})
			}
			gone[i] = s.now + 0.8
		}
		if s.now >= blinked { // it has landed
			sin, cos := math.Sincos(yaw)
			put(0, [3]float64{left[0] + 8*cos, left[1], left[2] + 8*sin})
			blinked = math.Inf(1)
			for _, h := range keeps[stormKept](s.Server).hands {
				for i, k := range ks[1:] {
					took := len(h.took)
					if s.Handle(k.number, proto.Touch{ID: h.id}); len(h.took) > took {
						put(i+1, p.pos)
					}
				}
			}
		}
		danger := false
		for _, o := range run.foes {
			b := o.brain
			for i, k := range ks[:2] {
				danger = danger || b.attack != nil && s.now < b.hitAt() && b.hitAt() < s.now+0.6 && b.inside(k.pos, physics.HalfWidth) && s.now >= gone[i]
			}
		}
		if only == staticSocks { // whoever wears the stars hits who they can reach
			for _, o := range keeps[stormKept](s.Server).socks {
				if near := nearestThing(run.foes, o.on.pos); o.ready && o.touched == nil && (o.on == p || flat(near.pos, o.on.pos) < 2.5+near.girth) {
					s.hurtBy(o.on, near, 1, s.now, proto.CauseBlow)
				}
			}
		}
		if s.now >= busy && !r.idle {
			use := func(n int, k *combat.Skill) {
				var point [3]float64
				yaw, point = s.twistAim(p, ks, k)
				switch {
				case k.Stars != nil:
					up := s.starsUp(p) % combat.StarCount
					sin, cos := math.Sincos(float64(up) * 2 * math.Pi / 3)
					point[0], point[2] = point[0]+3.5*cos, point[2]+3.5*sin
					if up < combat.StarCount-1 {
						s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
						busy = s.now + k.Poked().Act.Length()/kidPace
						return
					}
				case k.Move != nil:
					yaw += math.Pi
					left, blinked = p.pos, s.now+0.25
				}
				s.robotStrikes(p.number, proto.Strike{Skill: n, Yaw: yaw, Point: point})
				ready[n], busy = s.now+k.Wait+0.5, s.now+k.Act.Length()/kidPace
			}
			used := false
			for _, n := range bar {
				if k := w.Pick(n); s.now >= ready[n] && (k.Move == nil || danger) {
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
func (r stormRing) worth(tw progress.Twists, bar []int, basic bool, bare [][]float64) (each []float64, all float64) {
	for i, how := range twistFights {
		sum := 0.0
		for seed, without := range bare[i] {
			harm, with := r.score(tw, bar, basic, how, seed)
			sum += (harm + with - without) / float64(len(bare[i]))
		}
		each = append(each, math.Round(sum))
		all += sum / float64(len(twistFights))
	}
	return each, all
}

func (r stormRing) bare(only int) (out [][]float64) {
	r.idle = true
	for _, how := range twistFights {
		var hs []float64
		for seed := range stormSeeds {
			var bar []int
			if only > 0 {
				bar = []int{only} // it stands where it does with the skill
			}
			_, health := r.score(progress.Twists{}, bar, false, how, seed)
			hs = append(hs, health)
		}
		out = append(out, hs)
	}
	return out
}

const stormSeeds = 10

// With friends, against one, throwers and a crowd: the whole weapon.
func TestStormRodBalanceInTheRing(t *testing.T) {
	t.Parallel()
	bare := stormRing{twistRing: newTwistRing(t)}.bare(0)
	ring := newTwistRing(t)
	fires, fire := frostRing{ring}.worth(progress.FireStaff, progress.Twists{}, []int{5, 4, 3, 1}, true, bare)
	r := stormRing{twistRing: ring}
	bar := []int{joinTheStars, weatherVane, staticSocks, leapfrog}
	storms, storm := r.worth(progress.Twists{}, bar, true, bare)
	if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
		t.Logf("fire  %5.0f %v", fire, fires)
		t.Logf("storm %5.0f %v", storm, storms)
		each, all := r.worth(progress.Twists{}, nil, true, bare)
		t.Logf("  Spark alone %5.0f %v", all, each)
		for _, n := range bar {
			each, one := r.worth(progress.Twists{}, []int{n}, true, bare)
			t.Logf("  + %-14s %5.0f %v", r.held(r.ks[0]).Pick(n).ID, one-all, each)
		}
	}
	if gapOf(fire, storm) > stormBand {
		t.Errorf("the Fire Staff is worth %.0f and the Storm Rod %.0f", fire, storm)
	}
}

func TestStormRodBalanceOfTheTwists(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.StormRod)
	for at := range progress.Perks {
		t.Run(w.Twists[at][0].ID, func(t *testing.T) {
			t.Parallel()
			r := stormRing{twistRing: newTwistRing(t)}
			bar := []int{w.Twists[at][0].Skill}
			bare := r.bare(bar[0])
			one, a := r.worth(picked(at, 1), bar, false, bare)
			two, b := r.worth(picked(at, 2), bar, false, bare)
			if os.Getenv("EMBERKEEP_TWIST_TABLE") != "" {
				base, c := r.worth(progress.Twists{}, bar, false, bare)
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
