package server

import (
	"bytes"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

const troll = "crystal_troll_boss"

// heroicLand is a server for four with all the zones of a new world.
func heroicLand(t *testing.T) *Server {
	t.Helper()
	s := newServer(t, 4)
	s.land = worldgen.FreshHome(7, 4)
	s.world = madeLand(s.land)
	s.makePockets()
	return s
}

// trollServer is a whole land with keepers, and the site and the banner of the
// Crystal Troll.
func trollServer(t *testing.T, names ...string) (s *Server, pk *pocket, banner [3]float64, cs []*client) {
	t.Helper()
	s = heroicLand(t)
	for _, n := range names {
		cs = append(cs, join(t, s, n))
	}
	if pk, banner = s.bannerAt(troll); pk == nil {
		t.Fatal("the Crystal Troll has no banner")
	}
	return s, pk, banner, cs
}

// turn has a keeper turn the troll's banner from beside it.
func turn(s *Server, c *client, banner [3]float64, on bool) {
	putWarp(s, c, banner)
	s.now += bannerRest // as Tick would, with nobody hurt meanwhile
	s.Handle(c.who, proto.HeroicAct{Boss: troll, On: on})
}

// meetBoss wakes a site and has a keeper step into it.
func meetBoss(t *testing.T, s *Server, c *client, pk *pocket) *thing {
	t.Helper()
	approach(t, s, c, pk)
	stepTo(s, c, offEdge(s, pk, -1))
	s.Tick(0.05)
	if !pk.fought {
		t.Fatal("no fight began")
	}
	return first(pk)
}

// strikeDown has a keeper do a boss's health in two hits so many seconds apart.
func strikeDown(s *Server, c *client, boss *thing, apart float64) {
	p := s.at(c.who)
	at := s.now
	s.hurt(p, boss, 1, at)
	for boss.health > 0 && !s.hurt(p, boss, 1<<20, at+apart) {
	}
	s.defeat(boss, at+apart)
}

// heroics gives what a keeper has heard of the banners and of the best times.
func heroics(s *Server, c *client) (turns []proto.Heroic, bests []proto.BestTimes) {
	for _, e := range s.Events(c.who) {
		switch e := e.(type) {
		case proto.Heroic:
			turns = append(turns, e)
		case proto.BestTimes:
			bests = append(bests, e)
		}
	}
	return turns, bests
}

func TestAHeroicBannerIsTurnedOnlyByOneAtIt(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann", "Bob")
	ann, bob := cs[0], cs[1]
	p := putWarp(s, ann, banner)
	s.Events(bob.who)
	for name, no := range map[string]func(){
		"far away":      func() { p.pos[0] += bannerNear + 1 },
		"far over it":   func() { p.pos[1] += bannerHigh + 1 },
		"nowhere":       func() { p.pos[0] = math.NaN() },
		"down":          func() { p.down = true },
		"in the ground": func() { p.in = proto.Grounds },
	} {
		p.pos, p.down, p.in = banner, false, proto.Land
		no()
		s.Handle(ann.who, proto.HeroicAct{Boss: troll, On: true})
		if pk.challenge.on {
			t.Fatalf("a keeper who is %s turned it on", name)
		}
	}
	p.pos, p.down, p.in = banner, false, proto.Land
	for _, boss := range []string{"", "barf_hound", "heartfire_dragon"} {
		s.Handle(ann.who, proto.HeroicAct{Boss: boss, On: true})
	}
	if turns, _ := heroics(s, bob); len(turns) != 0 {
		t.Fatalf("Bob heard %v", turns)
	}
	s.Handle(ann.who, proto.HeroicAct{Boss: troll, On: true})
	turns, _ := heroics(s, bob)
	if !pk.challenge.on || len(turns) != 1 || turns[0].Boss != troll || !turns[0].On || turns[0].Who != ann.who {
		t.Fatalf("on %v, Bob heard %v", pk.challenge.on, turns)
	}
	// One who joins later hears that it is on.
	s.Leave(bob.who)
	who, err := s.Join(hello("Bob"))
	if err != nil {
		t.Fatal(err)
	}
	bob.who = who
	if turns, bests := heroics(s, bob); len(turns) != 1 || !turns[0].On || turns[0].Who != 0 || len(bests) != 1 {
		t.Errorf("one who joins heard %v and %v", turns, bests)
	}
}

// The mode is what the banner says as the fight begins. Nobody can change it
// in the fight, and once the fight is given up the boss is his own again.
func TestTheModeOfAFightIsFixedAsItBegins(t *testing.T) {
	t.Parallel()
	h := heroic.Built()
	for _, on := range []bool{false, true} {
		s, pk, banner, cs := trollServer(t, "Ann", "Bob")
		ann, bob := cs[0], cs[1]
		if on {
			turn(s, ann, banner, true)
		}
		boss := meetBoss(t, s, ann, pk)
		own := int(math.Round(float64(foes[boss.kind].health) * boss.den().kind.Health))
		want, harm, wait := own, 10, creature.MaulChop.Cooldown
		if on {
			want, harm, wait = int(math.Round(float64(own)*h.Health)), int(math.Round(10*h.Harm)), wait*h.Wait
		}
		check := func(when string) {
			t.Helper()
			if boss.most != want || boss.hits(10) != harm || math.Abs(boss.cooldown(creature.MaulChop)-wait) > 1e-9 || boss.isHeroic() != on {
				t.Errorf("heroic %v, %s: %d health, %d harm for 10, rests %v s", on, when, boss.most, boss.hits(10), boss.cooldown(creature.MaulChop))
			}
		}
		check("at the start")
		turn(s, bob, banner, !on)
		if pk.challenge.on != on {
			t.Error("the banner was turned in the fight")
		}
		if turns, _ := heroics(s, bob); len(turns) != 1 || turns[0].On != on || turns[0].Who != 0 {
			t.Errorf("Bob is answered %v", turns)
		}
		check("after Bob's try")

		// Everyone steps away, and the boss is whole and as he always is.
		stepTo(s, ann, offEdge(s, pk, pk.zone.tune.Leash+3))
		stepTo(s, bob, offEdge(s, pk, pk.zone.tune.Leash+5))
		pass(s, pk.zone.tune.HealAfter+0.2)
		if pk.fought || boss.most != own || boss.health != own || boss.hits(10) != 10 || boss.isHeroic() {
			t.Errorf("after the fight he has %d of %d health and does %d for 10", boss.health, boss.most, boss.hits(10))
		}
	}
}

// A blow from inside his arena begins the fight before the boss notices anyone: the
// mode, his health and the clock are those of that blow.
func TestTheFirstBlowBeginsAHeroicFight(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann", "Bob")
	turn(s, cs[0], banner, true)
	approach(t, s, cs[0], pk)
	pass(s, sparCue)
	stepTo(s, cs[0], offEdge(s, pk, -2)) // and no turn of his before the blow
	boss := first(pk)
	own := boss.most
	if pk.fought || !pk.arena.stands(s.at(cs[0].who)) {
		t.Fatal("he noticed her, or she is not in his arena")
	}
	p, at := s.at(cs[0].who), s.now
	if s.hurt(p, boss, 1<<20, at) != true || boss.most != int(math.Round(float64(own)*heroic.Built().Health)) || !boss.isHeroic() {
		t.Errorf("he has %d health of his own %d, heroic %v", boss.most, own, boss.isHeroic())
	}
	boss.health = 10 // as if the blow had been a small one
	turn(s, cs[1], banner, false)
	if !pk.challenge.on {
		t.Error("the banner was turned after the first blow")
	}
	s.Tick(0.05)
	if !pk.fought || !boss.isHeroic() || pk.challenge.from != at {
		t.Errorf("a moment later: fought %v, %+v", pk.fought, pk.challenge)
	}
	s.hurt(p, boss, 1<<20, at+9)
	s.defeat(boss, at+9)
	if len(s.bests) != 1 || !s.bests[0].Heroic || s.bests[0].MS != 9000 {
		t.Errorf("kept %+v", s.bests)
	}
}

// Every warning a Heroic boss gives is shorter than its own, never shorter
// than the least, and the hit comes when the warning said. The normal boss
// keeps every one of his times.
func TestHeroicWarningsAreToldAndKept(t *testing.T) {
	t.Parallel()
	h := heroic.Built()
	s := heroicLand(t)
	ann := join(t, s, "Ann")
	for _, on := range []bool{false, true} {
		for _, b := range h.Bosses {
			pk, _ := s.bannerAt(b.Creature)
			s.pocketEmpty(pk)
			pk.challenge.on = on
			approach(t, s, ann, pk)
			pass(s, sparCue)
			boss := first(pk)
			at := boss.pos
			at[0] += 2
			p := putWarp(s, ann, at)
			pass(s, lookEach+0.05) // he looks round, and notices her
			m := manners[boss.kind]
			for _, a := range []*creature.Attack{m.attack, m.special} {
				p.health, p.down = 1<<20, false
				boss.brain.attack = nil
				s.Events(ann.who)
				s.windUp(boss, a, p)
				start, area := s.now, boss.brain.area
				pass(s, a.WindUp+0.1)
				told, landed := 0.0, 0.0
				for _, e := range s.Events(ann.who) {
					switch e := e.(type) {
					case proto.WindUp:
						if e.ID == boss.id && e.Start == start {
							told = e.WindUp
						}
					case proto.Landed:
						if e.ID == boss.id && landed == 0 {
							landed = e.At - start
						}
					}
				}
				want := a.WindUp
				if on {
					want = h.WindUp(want)
				}
				if math.Abs(told-want) > 1e-9 || math.Abs(landed-want) > 1e-9 || told < h.Least || on && told >= a.WindUp {
					t.Errorf("heroic %v, %s's %s: told %v s, hit after %v s, want %v", on, b.Name, a.Name, told, landed, want)
				}
				if a.Leap && flat(boss.pos, area.At) > 0.5 {
					t.Errorf("heroic %v: %s's %s came down %.2f from its circle", on, b.Name, a.Name, flat(boss.pos, area.At))
				}
			}
		}
	}
}

// A keeper alone and then with a friend, normal and Heroic: each way has its
// time, from the first harm to the last, and only a faster one replaces it.
func TestBestTimesAreKeptByWay(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann", "Bob")
	ann, bob := cs[0], cs[1]
	fight := func(on, party bool, secs float64) {
		t.Helper()
		if on {
			turn(s, ann, banner, true)
		}
		boss := meetBoss(t, s, ann, pk)
		pass(s, 0.3) // the clock has not started
		if party {
			s.hurt(s.at(ann.who), boss, 1, s.now)
			stepTo(s, bob, offEdge(s, pk, -1)) // in the middle of it
			s.Tick(0.05)
			putWarp(s, bob, [3]float64{1, 200, 1}) // and gone again
			pk.challenge.hit = false               // time it from here
		}
		strikeDown(s, ann, boss, secs)
		if on == pk.challenge.on && on {
			t.Error("the banner is still on after the win")
		}
		putWarp(s, ann, [3]float64{1, 200, 1})
		s.pocketEmpty(pk)
	}
	want := func(ms ...int) {
		t.Helper()
		var got []int
		for _, b := range s.bests {
			if b.Boss != troll || len(b.Names) == 0 || b.Names[0] != "Ann" || b.Party != (len(b.Names) == 2) {
				t.Errorf("kept %+v", b)
			}
			got = append(got, b.MS)
		}
		if !slices.Equal(got, ms) || !slices.IsSortedFunc(s.bests, feats.Compare) {
			t.Errorf("the times are %v, want %v", got, ms)
		}
	}
	fight(false, false, 50)
	want(50_000)
	old := s.bests
	fight(false, false, 60)
	want(50_000)
	fight(false, false, 40.5)
	want(40_500)
	if old[0].MS != 50_000 {
		t.Error("a list that a snapshot may share was changed")
	}
	fight(true, false, 90)
	fight(false, true, 30)
	fight(true, true, 70)
	var ways [4]int
	for _, b := range s.bests {
		w := 0
		if b.Heroic {
			w++
		}
		if b.Party {
			w += 2
		}
		ways[w] = b.MS
	}
	if ways != [4]int{40_500, 90_000, 30_000, 70_000} {
		t.Errorf("the ways have %v", ways)
	}

	// They are in the save; a banner that is on and a clock are not.
	turn(s, ann, banner, true)
	s.hurt(s.at(ann.who), meetBoss(t, s, ann, pk), 1, s.now)
	var file bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&file); err != nil {
		t.Fatal(err)
	}
	back, err := Load(&file, 0)
	if err != nil {
		t.Fatal(err)
	}
	back.makePockets()
	again, _ := back.bannerAt(troll)
	if !slices.EqualFunc(back.bests, s.bests, func(a, b feats.Best) bool { return feats.Compare(a, b) == 0 && a.MS == b.MS }) || again.challenge.on || again.challenge.hit {
		t.Errorf("loaded with %v, %+v", back.bests, again.challenge)
	}
}

// A fight that is given up has no time, and the next one starts at nought.
func TestAGivenUpFightHasNoTime(t *testing.T) {
	t.Parallel()
	s, pk, _, cs := trollServer(t, "Ann", "Bob")
	ann, bob := cs[0], cs[1]
	boss := meetBoss(t, s, ann, pk)
	stepTo(s, bob, offEdge(s, pk, 1))
	s.Tick(0.05)
	s.hurt(s.at(ann.who), boss, 1, s.now)
	s.Leave(bob.who)
	putWarp(s, ann, offEdge(s, pk, pk.zone.tune.Leash+3))
	pass(s, pk.zone.tune.HealAfter+0.2)
	if pk.fought || pk.challenge.hit || len(s.bests) != 0 {
		t.Fatalf("it is still fought: %+v, %v", pk.challenge, s.bests)
	}
	stepTo(s, ann, offEdge(s, pk, -1))
	s.Tick(0.05)
	strikeDown(s, ann, boss, 20)
	if len(s.bests) != 1 || s.bests[0].MS != 20_000 || s.bests[0].Party {
		t.Errorf("kept %+v", s.bests)
	}
}

// A keeper who comes back in the same fight is no second keeper. A friend keeps
// the fight going meanwhile (#670).
func TestOneWhoComesBackIsNoParty(t *testing.T) {
	t.Parallel()
	s, pk, _, cs := trollServer(t, "Ann", "Bob")
	ann := cs[0]
	boss := meetBoss(t, s, ann, pk)
	stepTo(s, cs[1], offEdge(s, pk, -1))
	s.Tick(0.05)
	s.scene.NoHarm = true
	s.hurt(s.at(ann.who), boss, 1, s.now)
	s.Leave(ann.who)
	pass(s, 1)
	if _, err := s.Join(hello("Ann")); err != nil {
		t.Fatal(err)
	}
	putWarp(s, ann, offEdge(s, pk, -1))
	s.Tick(0.05)
	strikeDown(s, ann, boss, 5)
	if len(s.bests) != 1 || !slices.Equal(s.bests[0].Names, []string{"Ann", "Bob"}) || s.bests[0].MS < 6000 {
		t.Errorf("kept %+v", s.bests)
	}
}

// A playtest scene can start before a banner, and starts with it off.
func TestASceneStartsBeforeABanner(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann")
	s.playtest = true
	scene := sceneTroll(t)
	turn(s, cs[0], banner, true)
	scene.Place.Banner = true
	if err := s.ApplyScene(cs[0].who, scene); err != nil {
		t.Fatal(err)
	}
	if away := flat(s.at(cs[0].who).pos, banner); away > 6.5 || pk.challenge.on {
		t.Errorf("%.1f from the banner, on %v", away, pk.challenge.on)
	}
}

// A banner that everybody has left turns itself off, so nobody who comes by
// later meets a Heroic boss that they did not ask for.
func TestABannerThatIsLeftTurnsItselfOff(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann", "Bob")
	turn(s, cs[0], banner, true)
	pass(s, pk.zone.tune.SleepAfter+1)
	if !pk.challenge.on {
		t.Fatal("it went off with a keeper at it")
	}
	putWarp(s, cs[0], [3]float64{1, 200, 1})
	pass(s, pk.zone.tune.SleepAfter+1)
	turns, _ := heroics(s, cs[1])
	if n := len(turns); pk.challenge.on || n != 2 || turns[1].On || turns[1].Who != 0 {
		t.Errorf("on %v, Bob heard %v", pk.challenge.on, turns)
	}
}

// The boss's own fountain has more Epic and Legendary pieces for a Heroic win,
// for the bosses and for the leaders.
func TestHeroicWinsDropMoreEpicAndLegendary(t *testing.T) {
	t.Parallel()
	c := loot.Built()
	odds := func(from loot.Source) (epic, legendary float64) {
		const rolls = 200_000
		rng := rand.New(rand.NewPCG(635, uint64(from)))
		for range rolls {
			for _, it := range c.Roll(from, loot.MeadowCopper+2, progress.AllBuilt(), rng).Items {
				switch it.Rarity {
				case loot.Epic:
					epic += 1.0 / rolls
				case loot.Legendary:
					legendary += 1.0 / rolls
				}
			}
		}
		return epic, legendary
	}
	for normal, hard := range map[loot.Source]loot.Source{loot.FromPackLeader: loot.FromHeroicLeader, loot.FromBoss: loot.FromHeroicBoss} {
		e0, l0 := odds(normal)
		e1, l1 := odds(hard)
		t.Logf("source %d: Epic %.2f%%, Legendary %.2f%%; Heroic %.2f%%, %.2f%%", normal, 100*e0, 100*l0, 100*e1, 100*l1)
		if e1 < 1.5*e0 || l1 < 1.5*l0 {
			t.Errorf("Heroic gives Epic %v for %v and Legendary %v for %v", e1, e0, l1, l0)
		}
	}

	// And it is the mode of the fight that is rolled for.
	for _, on := range []bool{false, true} {
		s, pk, banner, cs := trollServer(t, "Ann")
		s.scene.NoHarm = true
		if on {
			turn(s, cs[0], banner, true)
		}
		boss := meetBoss(t, s, cs[0], pk)
		pk.challenge.on = !on // whatever the banner says by now
		p, epics := s.at(cs[0].who), 0
		const rolls = 3000
		for range rolls {
			p.drops = nil
			s.wardDrop(p, boss)
			for _, g := range p.drops {
				if g.item.Rarity == loot.Epic {
					epics++
				}
			}
		}
		share, normal, hard := float64(epics)/rolls, 0.7*0.13, 0.7*0.30
		if want := map[bool]float64{false: normal, true: hard}[on]; math.Abs(share-want) > 0.04 {
			t.Errorf("heroic %v: %.3f Epic pieces a win, want about %.3f", on, share, want)
		}
	}
}

// The first blow and the opener gone in the same moment, before a tick.
func openerLeaves(t *testing.T, friend bool) (*Server, *pocket, *client, *thing) {
	t.Helper()
	s, pk, _, cs := trollServer(t, "Ann", "Bob")
	ann, bob := cs[0], cs[1]
	approach(t, s, ann, pk)
	pass(s, sparCue)
	stepTo(s, ann, offEdge(s, pk, 6))
	s.Tick(0.05)
	if friend {
		stepTo(s, bob, offEdge(s, pk, -2))
	}
	stepTo(s, ann, offEdge(s, pk, -2))
	boss, p := first(pk), s.at(ann.who)
	if pk.fought || !s.mayHurt(p, boss, s.now) {
		t.Fatal("expected a blow before notice")
	}
	s.hurt(p, boss, 10, s.now)
	if !pk.challenge.begun {
		t.Error("the blow began no fight")
	}
	s.Leave(ann.who)
	s.Tick(0.05)
	return s, pk, bob, boss
}

func TestABossIsWholeWhenHisOnlyKeeperLeft(t *testing.T) {
	t.Parallel()
	_, pk, _, boss := openerLeaves(t, false)
	if pk.challenge.begun || boss.health != boss.most || pk.arena.on {
		t.Errorf("%+v, health %d/%d, arena %v", pk.challenge, boss.health, boss.most, pk.arena.on)
	}
}

func TestTheFirstBlowCountsTheKeeperWhoLeft(t *testing.T) {
	t.Parallel()
	s, _, bob, boss := openerLeaves(t, true)
	strikeDown(s, bob, boss, 5)
	if len(s.bests) != 1 || !s.bests[0].Party || !slices.Equal(s.bests[0].Names, []string{"Ann", "Bob"}) {
		t.Errorf("kept %+v", s.bests)
	}
}

// A lost Heroic fight costs nothing (#670): the banner stays, the keeper is up
// at the gate, and the next try is Heroic with a clock of its own.
func TestALostHeroicFightIsTriedAgain(t *testing.T) {
	t.Parallel()
	s, pk, banner, cs := trollServer(t, "Ann")
	turn(s, cs[0], banner, true)
	approach(t, s, cs[0], pk)
	pass(s, sparCue)
	p, boss := s.at(cs[0].who), first(pk)
	stepTo(s, cs[0], offEdge(s, pk, -2))
	pass(s, 0.05)
	if !boss.isHeroic() || !pk.arena.shut() {
		t.Fatal("no Heroic fight")
	}
	own := boss.most
	s.hurt(p, boss, 5, s.now)
	p.safeUntil = 0
	s.knockDown(p, s.now)
	pass(s, 0.05)
	if boss.isHeroic() || boss.health != boss.most || boss.most >= own || !pk.challenge.on || pk.challenge.hit || len(s.bests) != 0 {
		t.Errorf("he has %d of %d, heroic %v, %+v, bests %v", boss.health, boss.most, boss.isHeroic(), pk.challenge, s.bests)
	}
	pass(s, arenas.Built().Retry+arenas.Built().Calm)
	if p.down || pk.arena.on || !pk.challenge.on {
		t.Fatalf("down %v, the fight on %v, the banner %v", p.down, pk.arena.on, pk.challenge.on)
	}
	stepTo(s, cs[0], offEdge(s, pk, -2))
	s.Tick(0.05)
	from := s.now
	if !boss.isHeroic() || boss.most != own {
		t.Errorf("the second try: heroic %v, %d of %d", boss.isHeroic(), boss.most, own)
	}
	s.hurt(p, boss, 5, from)
	s.hurt(p, boss, 1<<20, from+9)
	s.defeat(boss, from+9)
	if len(s.bests) != 1 || !s.bests[0].Heroic || s.bests[0].MS != 9000 {
		t.Errorf("kept %+v", s.bests)
	}
}
