package server

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// duelists puts n keepers in the ring, with their weapons out.
func duelists(t *testing.T, n int) (*Server, []*player) {
	t.Helper()
	s := newServer(t, 6)
	var all []*player
	for i := range n {
		w, err := s.Join(hello(fmt.Sprintf("Duelist %c", 'A'+i)))
		if err != nil {
			t.Fatal(err)
		}
		toGrounds(s, w, [3]float64{proto.SparX - 2 + float64(i), groundsFloor, proto.SparZ - 1})
		s.Handle(w, proto.Stance{Fighting: true})
		all = append(all, s.at(w))
	}
	hush(all)
	return s, all
}

func hush(all []*player) {
	for _, p := range all {
		p.out = nil
	}
}

// goTo says where a player's game has them.
func goTo(s *Server, p *player, x, z float64) {
	s.Handle(p.number, proto.Moved{Pos: p.pos, Yaw: p.yaw}) // where Up put them
	s.Handle(p.number, proto.Moved{Pos: [3]float64{proto.SparX + x, groundsFloor, proto.SparZ + z}, Yaw: p.yaw})
}

// begin has the players accept a duel, and with fight lets the countdown pass.
func begin(t *testing.T, s *Server, size int, equal, fight bool, all ...*player) {
	t.Helper()
	s.Handle(all[0].number, proto.DuelAct{Act: proto.DuelAsk, Who: all[1].number, Size: size, EqualGear: equal})
	if s.duel == nil {
		t.Fatal("no challenge")
	}
	for _, p := range s.duel.all()[1:] {
		s.Handle(p.number, proto.DuelAct{Act: proto.DuelAccept, Who: all[0].number})
	}
	for _, p := range s.duel.all() {
		s.Handle(p.number, proto.DuelAct{Act: proto.DuelAccept, Who: all[0].number})
	}
	if s.duel.phase != proto.DuelCounting {
		t.Fatal("no countdown after all said yes")
	}
	if fight {
		pass(s, duelCount+0.05)
		if s.duel.phase != proto.DuelFighting {
			t.Fatal("no fight after the countdown")
		}
	}
}

func duelsHeard(p *player) (out []proto.Duel) {
	for _, e := range p.out {
		if e, ok := e.(proto.Duel); ok {
			out = append(out, e)
		}
	}
	p.out = nil
	return out
}

// arm gives a player a weapon at its last level, with one skill on the bar.
func arm(p *player, f progress.Type, level int, tw progress.Twists) {
	p.char.Hand = f
	w := &p.char.Weapons[f]
	w.Unlocked, w.Level, w.Twists = true, progress.MaxLevel, tw
	p.char.Loadout[f] = [progress.BarSlots]uint8{uint8(level)}
}

func TestADuelNeedsEverybodysYes(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 5)
	a, b, c := all[0], all[1], all[2]
	ask := proto.DuelAct{Act: proto.DuelAsk, Who: b.number, Size: 1}

	// What no game sends, and an answer to nothing.
	for _, r := range []proto.DuelAct{
		{Act: proto.DuelAsk, Who: a.number, Size: 1}, {Act: proto.DuelAsk, Who: 0, Size: 1}, {Act: proto.DuelAsk, Who: -1 << 40, Size: 1},
		{Act: proto.DuelAsk, Who: b.number}, {Act: proto.DuelAsk, Who: b.number, Size: 3}, {Act: -1, Who: b.number, Size: 1}, {Act: 99},
		{Act: proto.DuelAccept, Who: b.number}, {Act: proto.DuelDecline}, {Act: proto.DuelLeave}, {Act: proto.DuelRematch},
	} {
		s.Handle(a.number, r)
		if s.duel != nil {
			t.Fatalf("%+v made a duel", r)
		}
	}

	s.Handle(a.number, ask)
	if e := duelsHeard(b); len(e) != 1 || e[0].Phase != proto.DuelAsked || e[0].Teams != [2][2]int{{a.number}, {b.number}} {
		t.Fatalf("the asked hears %+v", e)
	}
	if e := duelsHeard(c); len(e) != 0 {
		t.Fatalf("a watcher hears of the challenge: %+v", e)
	}
	// Only the asked can say yes, and only to the one who asked.
	s.Handle(c.number, proto.DuelAct{Act: proto.DuelAccept, Who: a.number})
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAccept, Who: a.number})
	s.Handle(b.number, proto.DuelAct{Act: proto.DuelAccept, Who: c.number})
	s.Handle(c.number, proto.DuelAct{Act: proto.DuelDecline, Who: a.number})
	s.Handle(c.number, proto.DuelAct{Act: proto.DuelLeave})
	if s.duel == nil || s.duel.phase != proto.DuelAsked {
		t.Fatal("somebody else answered for the asked")
	}
	s.Handle(b.number, proto.DuelAct{Act: proto.DuelDecline, Who: a.number})
	if e := duelsHeard(a); s.duel != nil || len(e) != 2 || e[1].Phase != proto.DuelOver || e[1].Until != 0 {
		t.Fatalf("after a no the asker hears %+v", e)
	}
	// They are left alone for a while: others may be asked before that.
	pass(s, duelAskRest+0.1)
	s.Handle(a.number, ask)
	if s.duel != nil {
		t.Fatal("asked again soon after a no")
	}
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAsk, Who: c.number, Size: 1})
	if s.duel == nil {
		t.Fatal("another cannot be asked")
	}
	// No answer is a no.
	pass(s, duelAnswer+0.1)
	if s.duel != nil {
		t.Fatal("the challenge waits for ever")
	}
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAsk, Who: c.number, Size: 1})
	if s.duel != nil {
		t.Fatal("asked again soon after no answer")
	}
	pass(s, duelTurnDown)
	s.Handle(a.number, ask)
	if s.duel == nil {
		t.Fatal("never asked again")
	}
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelLeave})

	// Two against two waits for all four; the one nearest the asker is on
	// their side.
	d, e := all[3], all[4]
	goTo(s, e, -9, 0)
	goTo(s, d, 0, 9)
	goTo(s, a, -9, 1)
	pass(s, duelAskRest+0.1)
	e.pos[0] = proto.SparX - 20
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAsk, Who: b.number, Size: 2, EqualGear: true})
	if s.duel == nil {
		t.Fatal("no challenge for two against two")
	}
	if s.duel.side(e) >= 0 {
		t.Fatal("one who does not stand in the ring is in it")
	}
	for i, p := range s.duel.all()[1:] {
		if s.duel.phase != proto.DuelAsked {
			t.Fatalf("it starts with %d of 4", i+1)
		}
		s.Handle(p.number, proto.DuelAct{Act: proto.DuelAccept, Who: a.number})
	}
	if s.duel.phase != proto.DuelCounting || !s.duel.equal {
		t.Fatal("it does not start with all four")
	}
}

func TestTheRingIsSharedWithSparring(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 3)
	a, b, c := all[0], all[1], all[2]
	goTo(s, c, 0, 0)
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAsk, Who: b.number, Size: 1})
	s.Handle(c.number, proto.Spar{Act: proto.SparStart})
	if s.spar == nil || s.duel != nil {
		t.Fatal("a challenge holds up the sparring")
	}
	pass(s, duelAskRest+0.1)
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelAsk, Who: b.number, Size: 1})
	if s.duel != nil {
		t.Fatal("a duel in the middle of a run")
	}
	for _, p := range all {
		s.Handle(p.number, proto.Spar{Act: proto.SparLeave})
	}
	begin(t, s, 1, false, true, a, b)
	if !s.dummy.hidden {
		t.Error("the target stands in the ring")
	}
	s.Handle(c.number, proto.Spar{Act: proto.SparStart})
	if s.spar != nil {
		t.Fatal("a run in the middle of a duel")
	}
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelLeave})
	if s.dummy.hidden {
		t.Error("the target is not back")
	}
	goTo(s, c, 0, 0)
	s.Handle(c.number, proto.Spar{Act: proto.SparStart})
	if s.spar == nil {
		t.Fatal("the ring is not free after the duel")
	}
}

// touchedBy says what came to a player since the last look.
func touchedBy(p *player) string {
	switch k := p.parts; {
	case p.health != p.most():
		return fmt.Sprintf("health %d of %d", p.health, p.most())
	case k.slowUntil > 0:
		return "a slow"
	case p.down:
		return "down"
	}
	return ""
}

// kindsOf says which families of effect a skill is of.
func kindsOf(k *combat.Skill) (out []string) {
	add := func(name string, is bool) {
		if is {
			out = append(out, name)
		}
	}
	add("shot", k.Shot != nil && k.Shot.Mend == 0)
	add("spot", k.Spot != nil && (k.Spot.FirstHarm > 0 || k.Harm > 0))
	add("wave", k.Wave != nil)
	add("circle", k.Around > 0 && k.Harm > 0)
	add("dash", k.Move != nil && k.Harm > 0)
	add("burn", k.Burn != nil)
	add("push", k.Knock > 0)
	add("toss", k.Toss > 0)
	add("pull", k.Pull > 0)
	add("stop", k.Stop > 0)
	add("sleep", k.Spot != nil && k.Spot.Sleep != nil)
	add("slow", k.Spot != nil && k.Spot.Slow > 0)
	add("pin", k.Shot != nil && k.Shot.Pin > 0)
	add("mark", k.Mark != nil)

	add("blow", len(out) == 0 && k.Harm > 0)
	return out
}

// Every skill of every weapon, plain and with each pick of Twists and
// masteries, is done to a rival with a teammate and a watcher beside them.
// Only the rival feels it. Then the watcher does it all, past the server's
// bar too, and nobody feels it.
func TestEverySkillHurtsARivalOnly(t *testing.T) {
	t.Parallel()
	picks := []progress.Twists{{}, {Picks: [progress.Perks]uint8{1, 1, 1, 1}, Mastery: 1}, {Picks: [progress.Perks]uint8{2, 2, 2, 2}, Mastery: 0}}
	for f := range progress.Type(progress.Types) {
		if !f.Built() {
			continue
		}
		t.Run(f.ID(), func(t *testing.T) {
			t.Parallel()
			s, all := duelists(t, 5)
			a, b, watcher := all[0], all[1], all[4]
			never := map[string]bool{}
			for n := range len(combat.Of(f).Skills) + 1 {
				for v, tw := range picks {
					for _, from := range []*player{a, watcher} {
						if s.duel != nil {
							s.Handle(a.number, proto.DuelAct{Act: proto.DuelLeave})
						}
						for _, p := range all {
							p.pos = [3]float64{proto.SparX - 2 + float64(p.number), groundsFloor, proto.SparZ - 3}
						}
						watcher.pos[2] = proto.SparZ + 13 // not of the four
						s.duelAsked, s.duelLeft = nil, nil
						arm(from, f, combat.Of(f).Skills[max(n-1, 0)].Level, tw)
						s.Handle(from.number, proto.Stance{Fighting: true})
						begin(t, s, 2, true, true, a, b)
						mate := s.duel.teams[0][1]
						// The caster looks along +Z at the rival; the others
						// stand at the rival's sides.
						goTo(s, from, 0, 0)
						goTo(s, b, 0, 2)
						goTo(s, mate, 0.6, 2)
						other := watcher
						if from == watcher {
							other = a
						}
						goTo(s, other, -0.6, 2)
						goTo(s, s.duel.teams[1][1], 0, -11)
						hush(all)
						r := proto.Strike{Skill: n, Yaw: math.Pi / 2, Seed: 1, Point: b.pos, Target: [3]float64{b.pos[0], b.pos[1] + 1, b.pos[2]}}
						skill := s.held(from).Blow(n, 0, fluidity.Tuned())
						if from == a {
							s.Handle(a.number, r)
						} else {
							// The bar first, then past it.
							s.Handle(from.number, r)
							if len(from.blows) > 0 {
								t.Fatalf("skill %d: a watcher strikes during a round", n)
							}
							from.blows = append(from.blows, blow{skill: skill, n: n, reach: s.held(from).Reach(skill), family: f, from: from.pos, yaw: r.Yaw, point: b.pos, target: &r.Target, lands: s.now + 0.2, seed: 1})
						}
						hinders := false
						for range 60 {
							pass(s, 0.05)
							hinders = hinders || b.parts.slowUntil > 0
						}
						if from == a {
							s.Handle(a.number, proto.Strike{Skill: n, Press: 1, Yaw: math.Pi / 2, Seed: 2, Point: b.pos})
						}
						for range 60 {
							pass(s, 0.05)
							hinders = hinders || b.parts.slowUntil > 0
						}
						name := fmt.Sprintf("skill %d %q, picks %d", n, skill.Name, v)
						for _, p := range all {
							if p != b && touchedBy(p) != "" {
								t.Errorf("%s of player %d: player %d has %s", name, from.number, p.number, touchedBy(p))
							}
						}
						if got := touchedBy(b); from == watcher && got != "" {
							t.Errorf("%s of a watcher: the fighter has %s", name, got)
						} else if from == a {
							harmed := slices.ContainsFunc(watcher.out, func(e proto.Event) bool {
								h, ok := e.(proto.PlayerHurt)
								return ok && h.Who == b.number && h.Keeper == a.number && h.By == 0
							})
							for _, k := range kindsOf(skill) {
								if !harmed && !hinders {
									never[name+": "+k] = true
								}
							}
						}
					}
				}
			}
			var names []string
			for k := range never {
				names = append(names, k)
			}
			slices.Sort(names)
			for _, k := range names {
				t.Log("does nothing to a rival: ", k)
			}
		})
	}
}

func TestHarmOnlyBetweenHornAndEnd(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 3)
	a, b := all[0], all[1]
	hit := func() { s.Handle(a.number, proto.Strike{Yaw: math.Pi / 2, Seed: 1}) }
	begin(t, s, 1, true, false, a, b)
	goTo(s, a, 0, 0)
	goTo(s, b, 0, 1.6)
	hit()
	if len(a.blows) != 0 {
		t.Fatal("a blow in the countdown")
	}
	// One that is on its way as the fight starts does not land in it.
	k := combat.Of(a.char.Hand).Blow(0, 0, fluidity.Tuned())
	a.blows = append(a.blows, blow{skill: k, reach: 3, family: a.char.Hand, from: a.pos, yaw: math.Pi / 2, lands: s.now + duelCount + 0.2})
	s.burns = append(s.burns, &burn{by: a, t: &thing{of: b, in: proto.Grounds}, harm: 5, left: 9, every: 0.5, next: s.now + duelCount + 0.1})
	pass(s, duelCount+1)
	if b.health != b.most() {
		t.Fatalf("hurt by what came before: %d", b.health)
	}
	hit()
	pass(s, 1)
	hurt := b.health
	if hurt >= b.most() || hurt <= 0 {
		t.Fatalf("health %d after a blow in the fight", hurt)
	}
	// Out of the ring they cannot be hurt, and have lost.
	hit()
	b.pos[2] = proto.SparZ + duelRing + 1
	a.pos[2] = b.pos[2] - 1.6
	if s.rivals(a, b, s.now) {
		t.Fatal("harm outside the ring")
	}
	a.pos[2] = proto.SparZ
	duelsHeard(a)
	pass(s, 0.05)
	if e := duelsHeard(a); len(e) != 1 || e[0].Phase != proto.DuelOver || e[0].Score != [2]int{1, 0} || e[0].Until <= s.now {
		t.Fatalf("after b left the ring: %+v", e)
	}
	b.pos[2] = proto.SparZ + 1.6
	hit()
	pass(s, 1)
	if a.health != a.most() || b.health != b.most() || a.down || b.down {
		t.Fatal("not whole after the round")
	}
	for _, x := range s.things {
		if x.of != nil {
			t.Fatal("a body is left")
		}
	}
	// One button for each, and it goes on with the score.
	s.Handle(a.number, proto.DuelAct{Act: proto.DuelRematch})
	s.Handle(all[2].number, proto.DuelAct{Act: proto.DuelRematch})
	if s.duel.phase != proto.DuelOver {
		t.Fatal("a rematch only one asked for")
	}
	s.Handle(b.number, proto.DuelAct{Act: proto.DuelRematch})
	if s.duel.phase != proto.DuelCounting || s.duel.score != [2]int{1, 0} {
		t.Fatal("no rematch")
	}
	if e := s.duelScores().Scores; !reflect.DeepEqual(e, []proto.DuelScore{{Who: a.number, Wins: 1, Streak: 1}, {Who: b.number}}) {
		t.Fatalf("the board says %+v", e)
	}
}

func TestEveryWayOutEndsTheRound(t *testing.T) {
	t.Parallel()
	for name, out := range map[string]func(*Server, *player){
		"leave":  func(s *Server, p *player) { s.Handle(p.number, proto.DuelAct{Act: proto.DuelLeave}) },
		"lost":   func(s *Server, p *player) { s.Leave(p.number) },
		"travel": func(s *Server, p *player) { s.Handle(p.number, proto.Travel{To: proto.Land}) },
		"spar":   func(s *Server, p *player) { s.Handle(p.number, proto.Spar{Act: proto.SparLeave}) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			s, all := duelists(t, 5)
			a, b := all[0], all[1]
			for _, phase := range []int{proto.DuelCounting, proto.DuelFighting} {
				for _, p := range all[:4] {
					if !p.here {
						if _, err := s.Join(hello(p.name)); err != nil {
							t.Fatal(err)
						}
					}
					if p.in != proto.Grounds {
						toGrounds(s, p.number, ringSpot(0))
					}
					s.Handle(p.number, proto.Stance{Fighting: true})
					goTo(s, p, float64(p.number), 0)
				}
				all[4].pos[2] = proto.SparZ + 13
				s.duelAsked = nil
				begin(t, s, 2, true, phase == proto.DuelFighting, a, b)
				wins := s.duelBoard[a.number].wins
				b.health = 3
				hush(all)
				out(s, b)
				if s.duel != nil {
					t.Fatalf("phase %d: the ring is not free", phase)
				}
				if got := s.duelBoard[a.number].wins - wins; got != phase {
					t.Errorf("phase %d: %d wins", phase, got)
				}
				if e := duelsHeard(all[4]); len(e) != 1 || e[0].Phase != proto.DuelOver || e[0].Until != 0 {
					t.Errorf("phase %d: a watcher hears %+v", phase, e)
				}
				for _, p := range all {
					if p.health != p.most() || p.equal || p.down {
						t.Errorf("phase %d: player %d has %d of %d, equal %v", phase, p.number, p.health, p.most(), p.equal)
					}
				}
			}
		})
	}
}

func TestAWarpIsRefusedInADuel(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	begin(t, s, 1, false, true, all[0], all[1])
	if !s.inDanger(all[0]) {
		t.Fatal("a keeper in a duel may warp")
	}
}

// Nothing of a duel is kept: no XP, no loot, no gear, no health.
func TestADuelChangesNothingSaved(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	a.char.Level, b.char.Level = 6, 2
	s.refit(a)
	s.refit(b)
	most := [2]int{a.most(), b.most()}
	kits, chars := [2]any{a.kit, b.kit}, [2]progress.Character{a.char, b.char}
	begin(t, s, 1, true, true, a, b)
	if a.most() != playerMost || b.most() != playerMost || s.gearStats(a) != s.gearStats(b) {
		t.Fatal("the gear is not equal")
	}
	s.dirty = false
	fightOut(t, s, a, b, 0)
	if s.duel.score != [2]int{1, 0} {
		t.Fatalf("score %v", s.duel.score)
	}
	if got := [2]int{a.most(), b.most()}; got != most || a.health != most[0] || b.health != most[1] {
		t.Errorf("most health %v after, %v before", got, most)
	}
	if !reflect.DeepEqual([2]any{a.kit, b.kit}, kits) || !reflect.DeepEqual([2]progress.Character{a.char, b.char}, chars) {
		t.Error("the duel changed a keeper")
	}
	if s.dirty {
		t.Error("there is something to save")
	}
}

// fightOut has a hit b with the basic attack until the round ends, and gives
// how long that took. It strikes every seconds, or with 0 as fast as the
// attack comes.
func fightOut(t *testing.T, s *Server, a, b *player, every float64) float64 {
	t.Helper()
	goTo(s, a, 0, 0)
	goTo(s, b, 0, 1.6)
	from, next := s.now, s.now
	if every == 0 {
		every = 0.05
	}
	for s.duel.phase == proto.DuelFighting {
		if s.now >= next {
			next += every
			s.Handle(a.number, proto.Strike{Yaw: math.Pi / 2, Seed: 1, Draw: 1, Target: [3]float64{b.pos[0], b.pos[1] + 1, b.pos[2]}})
		}
		pass(s, 0.05)
	}
	return s.now - from
}

func TestSlowsDoNotChain(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	begin(t, s, 1, true, true, a, b)
	goTo(s, a, 0, 0)
	goTo(s, b, 0, 1.6)
	n := s.duelNumbers().Slow
	body, slowed, longest, run := s.duel.bodies[b], 0.0, 0.0, 0.0
	for range 200 {
		s.stop(body, a, 4, s.now)
		s.pin(body, s.now+4)
		s.shove(body, a.pos, 4)
		s.toss(body, 3, s.now)
		if s.now < b.parts.slowUntil {
			slowed, run = slowed+0.05, run+0.05
		} else {
			run = 0
		}
		longest = max(longest, run)
		pass(s, 0.05)
	}
	if slowed == 0 || longest > n.Most+0.1 || slowed > 10*(n.Most+0.1)/(n.Most+n.Rest)+n.Most {
		t.Errorf("slowed %.1f of 10 s, %.1f s at a time", slowed, longest)
	}
	if b.parts.slow != n.Share || b.pos[2] != proto.SparZ+1.6 {
		t.Error("a rival is held or moved")
	}
}

func TestHelpStaysOnItsSide(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 3)
	a, b, watcher := all[0], all[1], all[2]
	begin(t, s, 1, true, true, a, b)
	a.health = 10
	for _, by := range []*player{b, watcher} {
		s.mend(a, by, 20)
		s.giveWard(a, by, &combat.Ward{Absorb: 20, Seconds: 5}, s.now)
		s.giveHaste(a, by, &combat.Haste{Share: 2, Seconds: 5}, s.now)
		if a.health != 10 || a.ward != 0 || a.parts.hasteUntil != 0 {
			t.Fatalf("player %d helps player %d", by.number, a.number)
		}
	}
	s.mend(a, a, 20)
	if a.health != 30 {
		t.Fatal("a fighter cannot mend themselves")
	}
}

func TestARoundEndsInTime(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	begin(t, s, 1, true, true, all[0], all[1])
	all[1].health--
	pass(s, s.duelNumbers().Round+0.1)
	if s.duel == nil || s.duel.phase != proto.DuelOver || s.duel.score != [2]int{1, 0} {
		t.Fatal("the round goes on for ever")
	}
	pass(s, duelAgain+0.1)
	if s.duel != nil || s.dummy.hidden {
		t.Fatal("the ring is not free after the wait for a rematch")
	}
}

func TestDuelStepOffBetweenTicks(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	begin(t, s, 1, true, true, a, b)
	goTo(s, a, duelRing+0.1, 0)
	goTo(s, a, duelRing-0.1, 0)
	pass(s, 0.05)
	if s.duel.phase != proto.DuelOver || s.duel.score[1] != 1 || a.equal {
		t.Fatal("stepping back on before the tick erased a ring exit")
	}
}

func TestDuelSkillsDoNotRevealCodexHints(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 3)
	a, b := all[0], all[1]
	arm(a, progress.FireStaff, combat.Of(progress.FireStaff).Pick(1).Level, progress.Twists{})
	begin(t, s, 1, true, true, a, b)
	s.dirty = false
	s.Handle(a.number, proto.Strike{Skill: 1, Point: b.pos})
	if len(a.blows) == 0 {
		t.Fatal("no Burning Ground cast")
	}
	if s.dirty || len(all[2].known.Half) > 0 {
		t.Fatal("duel revealed a saved Codex hint")
	}
}

func TestDuelWarmBlanket(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 3)
	a, b := all[0], all[1]
	arm(a, progress.EmberCenser, 1, progress.Twists{})
	begin(t, s, 1, true, true, a, b)
	r := &mixRun{Server: s, t: t}
	goTo(s, b, 0, 5)
	s.giveWard(b, b, &combat.Ward{Absorb: 10, Seconds: 2}, s.now)
	until := b.wardUntil
	s.dirty = false
	r.lay(a, "warm_glow", [3]float64{})
	r.lay(a, "ember_shield", a.pos)
	pass(s, 0.55)
	if len(of[proto.Mixed](a.out)) == 0 {
		t.Fatal("no Warm Blanket")
	}
	if s.dirty || len(s.firsts) > 0 {
		t.Error("duel mix saved a discovery")
	}
	if b.wardUntil != until || b.parts.ward.by == a {
		t.Error("rival changed the ward")
	}
}

func TestDuelEggWarmer(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 4)
	a, b := all[0], all[1]
	wear(t, s, a.number, "egg_warmer")
	begin(t, s, 2, true, true, a, b)
	mate := s.duel.teams[0][1]
	mate.health = 50
	pass(s, 2.1)
	if mate.health != 50 {
		t.Fatal("Egg-Warmer healed during equal gear")
	}
}

func TestDuelThundercloud(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 5)
	a, b, watch := all[0], all[1], all[4]
	goTo(s, watch, 13, 0)
	begin(t, s, 2, true, true, a, b)
	r := &mixRun{Server: s, t: t, dan: a, bob: s.duel.teams[0][1]}
	who, with := r.later("little_thundercloud")
	goTo(s, who, -5, 0)
	goTo(s, with, -8, 0)
	goTo(s, watch, -8, 0)
	goTo(s, b, 2, 0)
	r.lay(with, "smoke_pot", [3]float64{})
	pass(s, 0.2)
	r.hit(who, r.blow(who, "weather_vane", [3]float64{}, 0, s.now))
	if len(s.mixes.later.clouds) == 0 {
		t.Fatal("no cloud")
	}
	if watch.parts.hiddenUntil > 0 {
		t.Fatal("watcher was hidden by the mix")
	}
}

func TestDuelTeaTime(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	arm(a, progress.HerbSatchel, 1, progress.Twists{Picks: [progress.Perks]uint8{1}})
	begin(t, s, 1, true, true, a, b)
	r := &mixRun{Server: s, t: t}
	r.lay(a, "tea_time", b.pos)
	if len(s.parts.cups) == 0 {
		t.Fatal("no cups")
	}
	b.health = 30
	s.Handle(b.number, proto.Moved{Pos: s.parts.cups[0].said.Pos})
	pass(s, 0.05)
	if b.health != 30 {
		t.Fatal("rival took a healing cup")
	}
}

func TestDuelTwoStraws(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 4)
	a, b := all[0], all[1]
	arm(a, progress.HerbSatchel, 1, progress.Twists{Picks: [progress.Perks]uint8{1, 1}})
	begin(t, s, 2, true, true, a, b)
	mate := s.duel.teams[0][1]
	goTo(s, b, 0, 5)
	b.health, mate.health = 10, 30
	r := &mixRun{Server: s, t: t}
	r.hit(a, r.blow(a, "quick_sip", [3]float64{}, 0, s.now))
	pass(s, 1.1)
	if mate.health <= 30 || b.health != 10 {
		t.Fatal("Two Straws lost its heal to a rival")
	}
}

func TestDuelUmbrella(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 5)
	a, b, watch := all[0], all[1], all[4]
	arm(a, progress.SwordShield, 1, progress.Twists{Picks: [progress.Perks]uint8{1, 1}})
	goTo(s, watch, 13, 0)
	begin(t, s, 2, true, true, a, b)
	mate := s.duel.teams[0][1]
	goTo(s, a, 0, 0)
	goTo(s, b, 0, 1)
	goTo(s, watch, 0, 1.5)
	goTo(s, mate, 0, 2.5)
	r := &mixRun{Server: s, t: t}
	r.hit(a, r.blow(a, "raise_shield", [3]float64{}, a.yaw, s.now))
	if !s.shelters(a, mate) {
		t.Error("watcher and rival took both shelter places")
	}
	goTo(s, b, 0, -2)
	goTo(s, watch, 0, -3)
	s.duelStruck(b, s.duel.bodies[a], 10000, s.now, false)
	if s.shelters(a, mate) {
		t.Error("beaten keeper still shelters teammate")
	}
}

func TestDuelWarmGlow(t *testing.T) {
	t.Parallel()
	for _, pick := range []uint8{1, 2} {
		s, all := duelists(t, 4)
		a, b := all[0], all[1]
		arm(a, progress.EmberCenser, 2, progress.Twists{Picks: [progress.Perks]uint8{1, pick}})
		begin(t, s, 2, true, true, a, b)
		mate := s.duel.teams[0][1]
		goTo(s, b, 1.5, 5)
		goTo(s, mate, -3, 5)
		b.health, mate.health = 10, 30
		r := &mixRun{Server: s, t: t}
		r.lay(a, "warm_glow", [3]float64{})
		pass(s, 3.1)
		if pick == 2 {
			goTo(s, mate, 1.5, 5)
		}
		pass(s, 0.6)
		if mate.health <= 30 {
			t.Errorf("rival took Warm Glow twist %d", pick)
		}
	}
}

func TestDuelSpecialDelivery(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 4)
	a, b := all[0], all[1]
	arm(a, progress.Bow, 1, progress.Twists{})
	begin(t, s, 2, true, true, a, b)
	mate := s.duel.teams[0][1]
	arm(mate, progress.EmberCenser, 1, progress.Twists{})
	goTo(s, a, -8, 0)
	goTo(s, b, 0, 0)
	goTo(s, mate, 4, 0)
	b.health, mate.health = 10, 30
	pass(s, 0.05)
	r := &mixRun{Server: s, t: t}
	r.lay(mate, "ring_of_embers", r.at(-5, 0))
	r.hit(a, r.blow(a, "triple_shot", [3]float64{}, 0, s.now))
	pass(s, 0.6)
	if mate.health <= 30 {
		t.Fatal("wounded rival intercepted a healing arrow")
	}
}

func TestDuelRingExitEndsWard(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 5)
	a, b, watch := all[0], all[1], all[4]
	goTo(s, watch, 13, 0)
	begin(t, s, 2, true, true, a, b)
	s.giveWard(a, a, &combat.Ward{Absorb: 20, Seconds: 5}, s.now)
	hush(all)
	goTo(s, a, 13, 0)
	pass(s, 0.05)
	if got := of[proto.Warded](watch.out); len(got) != 1 || got[0].Who != a.number || got[0].Left != 0 || got[0].Until > s.now {
		t.Errorf("watcher heard %v on exit", got)
	}
	s.tellStates(watch, a)
	if a.ward != 0 || len(of[proto.Warded](watch.out)) != 1 {
		t.Error("out keeper still shows a ward")
	}
}

func TestDuelSpecialDeliveryNeedsAFriend(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 4)
	a, b := all[0], all[1]
	arm(a, progress.Bow, 1, progress.Twists{})
	begin(t, s, 2, true, true, a, b)
	mate := s.duel.teams[0][1]
	arm(mate, progress.EmberCenser, 1, progress.Twists{})
	goTo(s, a, -8, 0)
	goTo(s, b, 0, 0)
	goTo(s, mate, -5, 3)
	b.health = 50
	pass(s, 0.05)
	r := &mixRun{Server: s, t: t}
	r.lay(mate, "ring_of_embers", r.at(-5, 0))
	r.hit(a, r.blow(a, "triple_shot", [3]float64{}, 0, s.now))
	pass(s, 0.6)
	if b.health >= 50 || len(of[proto.Mixed](a.out)) > 0 {
		t.Fatal("wounded rival turned the attack into a healing arrow")
	}
}

func TestDuelRoomService(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 4)
	a, b := all[0], all[1]
	begin(t, s, 2, true, true, a, b)
	r := &mixRun{Server: s, t: t, dan: a, bob: s.duel.teams[0][1]}
	who, with := r.later("room_service")
	goTo(s, who, -1, 0)
	goTo(s, with, -1, -3)
	goTo(s, b, 5, 0)
	b.health = 10
	r.lay(with, "tea_time", r.at(0, -4))
	r.hit(who, r.blow(who, "kitchen_storm", [3]float64{}, 0, s.now))
	if slices.ContainsFunc(s.parts.flights, func(f *shot) bool { return f.guest == b }) {
		t.Fatal("Room Service sent a healing shot to a rival")
	}
}

// The untouchable middle of a dodge roll counts against a rival too: no harm,
// and no slow.
func TestDuelRollIsUntouchable(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	a, b := all[0], all[1]
	begin(t, s, 1, true, true, a, b)
	body, whole := s.duel.bodies[b], b.health
	s.Handle(b.number, proto.Motion{What: proto.MotionRoll})
	r := fluidity.Tuned().Roll
	middle := s.now + (r.UntouchableStartMS+r.UntouchableMS/2)/1000
	s.duelStruck(a, body, 20, middle, false)
	s.hinder(body, 1, middle)
	if b.health != whole || s.duel.rested[b] != 0 {
		t.Fatalf("a blow reached the middle of a roll: health %d of %d, rested %v", b.health, whole, s.duel.rested[b])
	}
	after := s.now + (r.UntouchableStartMS+r.UntouchableMS)/1000 + 0.01
	s.duelStruck(a, body, 20, after, false)
	s.hinder(body, 1, after)
	if b.health == whole || s.duel.rested[b] == 0 {
		t.Fatal("nothing reached a rival who gets up")
	}
}

// A blow whose hit was dodged starts no burn that hurts after the roll.
func TestDuelRollDodgesTheBurn(t *testing.T) {
	t.Parallel()
	for _, rolls := range []bool{true, false} {
		s, all := duelists(t, 2)
		a, b := all[0], all[1]
		arm(a, progress.FireStaff, 1, progress.Twists{})
		begin(t, s, 1, true, true, a, b)
		goTo(s, a, 0, 0)
		goTo(s, b, 1.5, 0)
		pass(s, 0.05)
		r := fluidity.Tuned().Roll
		lands := s.now
		if rolls {
			s.Handle(b.number, proto.Motion{What: proto.MotionRoll})
			lands += (r.UntouchableStartMS + r.UntouchableMS/2) / 1000
		}
		whole := b.health
		m := &mixRun{Server: s, t: t}
		m.hit(a, m.blow(a, "fire_ring", [3]float64{}, 0, lands))
		pass(s, 2)
		if (b.health == whole) != rolls {
			t.Errorf("rolls %v: health %d of %d", rolls, b.health, whole)
		}
	}
}
