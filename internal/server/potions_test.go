package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
)

// wounded puts Ann in the first room of a dungeon with some health lost, its
// foes gone still, and her events heard.
func wounded(t *testing.T, health int) (*Server, *run, *player) {
	t.Helper()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	p := s.at(ann.who)
	s.scene.NoHarm = true
	p.health, p.out = health, nil
	p.foughtAt = s.now + 1e6 // no rest: it has its own test
	return s, r, p
}

func lastPotions(t *testing.T, s *Server, p *player) proto.Potions {
	t.Helper()
	all := events[proto.Potions](s, p.number)
	if len(all) == 0 {
		t.Fatal("no Potions")
	}
	return all[len(all)-1]
}

func TestADrinkHealsAtOnceAndThenSlowly(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 10)
	most := float64(p.most())
	now, slow := int(math.Round(0.35*most)), int(math.Round(0.15*most))
	s.Handle(p.number, proto.Drink{})
	if p.health != 10+now {
		t.Fatalf("health %d after a drink, want %d", p.health, 10+now)
	}
	if e := lastPotions(t, s, p); e.Charges != 3 || e.Most != 4 || e.Refused != proto.DrinkOK || e.Next != s.now+1 || e.Until != s.now+3 {
		t.Errorf("told %+v", e)
	}
	// At once again: it is too soon, and costs nothing.
	s.Handle(p.number, proto.Drink{})
	if e := lastPotions(t, s, p); e.Refused != proto.DrinkSoon || e.Charges != 3 || p.health != 10+now {
		t.Errorf("a second press at once: %+v, health %d", e, p.health)
	}
	pass(s, 1.6)
	if got := p.health - 10 - now; got <= 0 || got >= slow {
		t.Errorf("after 1.6 s the slow part gave %d of %d", got, slow)
	}
	pass(s, 2)
	if p.health != 10+now+slow {
		t.Errorf("health %d in the end, want %d", p.health, 10+now+slow)
	}
	if e := lastPotions(t, s, p); e.Until != 0 {
		t.Errorf("the slow part is still told of: %+v", e)
	}
}

// Two drinks one after the other heal as much as two apart.
func TestASecondDrinkKeepsTheRestOfTheFirst(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 1)
	p.health = 1
	s.Handle(p.number, proto.Drink{})
	pass(s, 1.05)
	p.health = 1
	had := p.flask.had
	s.Handle(p.number, proto.Drink{})
	pass(s, 3.1)
	most := float64(p.most())
	want := 1 + int(math.Round(0.35*most)) + 2*int(math.Round(0.15*most)) - had
	if had == 0 || p.health != want {
		t.Errorf("health %d, want %d (the first had given %d)", p.health, want, had)
	}
}

func TestDrinksThatAreRefusedCostNothing(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 10)
	refused := func(what string, why, charges int) {
		t.Helper()
		was := p.health
		s.Handle(p.number, proto.Drink{})
		if e := lastPotions(t, s, p); e.Refused != why || e.Charges != charges || p.health != was {
			t.Errorf("%s: %+v, want refused %d with %d charges", what, e, why, charges)
		}
	}
	p.health, p.flask.charges = p.most(), 2
	refused("at full health with charges missing", proto.DrinkFull, 2)
	p.health, p.flask.charges = 10, 0
	refused("with none", proto.DrinkEmpty, 0)
	p.flask.charges, p.down = 4, true
	refused("while down", proto.DrinkCannot, 4)
	p.down = false
	p.q.film = questFilm{key: "x", from: s.now, until: s.now + 5}
	refused("on a film", proto.DrinkCannot, 4)

	d, all := duelists(t, 2)
	begin(t, d, 1, false, true, all...)
	all[0].health = 5
	d.Handle(all[0].number, proto.Drink{})
	if e := lastPotions(t, d, all[0]); e.Refused != proto.DrinkCannot || all[0].health != 5 {
		t.Errorf("in a duel: %+v", e)
	}
}

// Who comes later sees that a friend still drinks.
func TestALateFriendIsToldOfADrink(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	p := s.at(join(t, s, "Ann").who)
	p.health = 5
	s.Handle(p.number, proto.Drink{})
	for _, e := range joinEvents(t, s, "Bob") {
		if st, ok := e.(proto.Status); ok && st.What == proto.StatusDrinks && st.Who == p.number && st.Until == p.flask.until {
			return
		}
	}
	t.Error("Bob was not told that Ann drinks")
}

func TestDeedsGiveMoreCharges(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	p := s.at(join(t, s, "Ann").who)
	p.flask.charges = 1
	p.pos[1] += 100 // not where potions are filled
	p.atStone = false
	p.deeds = dungeon.Deeds{Cleared: []string{"root_cellar"}}
	s.survivalTick()
	if e := lastPotions(t, s, p); e.Most != 5 || e.Charges != 2 {
		t.Errorf("after a first dungeon %+v, want the new charge to come full", e)
	}
}

func TestPotionsFillAtAWaystoneAndAtHome(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	for _, w := range s.land.Waystones() {
		p.pos = w.Pos
		p.pos[0] += 200
		s.survivalTick()
		p.flask.charges, p.atStone = 0, false
		p.pos = w.Pos
		if w.Zone != "" {
			s.fillUp(p)
			if p.flask.charges != 0 {
				t.Errorf("%s fills potions while it is dark", w.Zone)
			}
			s.waystones, p.atStone = append(s.waystones, w.Zone), false
		}
		s.fillUp(p)
		if p.flask.charges != 4 {
			t.Errorf("the waystone %q left %d charges", w.Zone, p.flask.charges)
		}
		// Who fights beside it gets no more by standing there.
		p.flask.charges, p.foughtAt = 0, s.now
		s.fillUp(p)
		if p.flask.charges != 0 {
			t.Errorf("the waystone %q fills potions all through a fight", w.Zone)
		}
	}
	p.flask.charges, p.atStone, p.pos = 0, false, homeStand(s)
	s.fillUp(p)
	if p.flask.charges != 4 {
		t.Errorf("at home %d charges", p.flask.charges)
	}
}

func TestPotionsFillInTheOldHearthyard(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 1)
	p := s.at(join(t, s, "Ann").who)
	x, z, ok := s.land.KeepLanding()
	if !ok || !s.fillsAt([3]float64{x, p.pos[1], z}) {
		t.Error("the Hearthyard does not fill potions")
	}
	if kw := s.keepWards; len(kw) > 0 && s.fillsAt([3]float64{kw[0].outline[0][0], kw[0].lo, kw[0].outline[0][1]}) {
		t.Error("a ward fills potions")
	}
}

func TestPotionsFillForAnotherTry(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.scene.NoHarm = false
	p.flask.charges = 0
	r.delve.winds = 0
	s.knockDown(p, s.now)
	if r.phase != proto.DungeonFell {
		t.Fatalf("phase %d", r.phase)
	}
	s.tryAgain(r)
	if p.flask.charges != 4 {
		t.Errorf("%d charges for another try", p.flask.charges)
	}
}

func TestPotionsFillWhenABubbleOpens(t *testing.T) {
	t.Parallel()
	s := homeZonesServer(t, 7, 1)
	ann := join(t, s, "Ann")
	p := s.at(ann.who)
	pk := homeZones(s)[meadowID][0]
	comeTo(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, -1))
	pass(s, 0.1)
	p.flask.charges, p.health = 0, 0
	s.knockDown(p, s.now)
	s.openBubble(p.inWard, p, s.wardRules())
	if p.down || p.flask.charges != 4 {
		t.Errorf("down %v with %d charges after the bubble", p.down, p.flask.charges)
	}
}

func TestAKeeperRestsOutOfAFight(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	rest := survival.Built().Rest
	p.foughtAt = s.now
	pass(s, rest.After-0.2)
	if p.health != 10 {
		t.Fatalf("health %d before the time", p.health)
	}
	pass(s, 0.3+2)
	want := 10 + int(math.Round(0.16*float64(p.most())))
	if d := p.health - want; d < -4 || d > 4 {
		t.Errorf("health %d after 2 s of rest, want about %d", p.health, want)
	}
	// Harm of a skill of theirs is a fight, a burn's too.
	was := p.health
	s.hurtBy(p, r.foes[0], 1, s.now, proto.CauseBurn)
	pass(s, 1)
	if p.health != was {
		t.Error("a keeper whose burn does harm rests")
	}
	// So is a hit, one that a ward takes too.
	pass(s, rest.After)
	was = p.health
	s.scene.NoHarm = false
	p.ward, p.wardUntil = 1000, s.now+100
	if !s.harm(p, r.foes[0], 1, s.now) || p.health != was {
		t.Fatal("the ward did not take the hit")
	}
	s.scene.NoHarm = true
	pass(s, 1)
	if p.health != was {
		t.Error("a keeper who was hit rests")
	}
	pass(s, 30)
	if p.health != p.most() {
		t.Errorf("health %d of %d in the end", p.health, p.most())
	}
}

func TestNobodyRestsInSparringOrADuel(t *testing.T) {
	t.Parallel()
	s, all := duelists(t, 2)
	p := all[0]
	p.health, p.foughtAt = 5, s.now-100
	s.survivalTick()
	pass(s, 0.6)
	if p.health == 5 {
		t.Fatal("a keeper in the grounds does not rest")
	}
	begin(t, s, 1, false, true, all...)
	p.health, p.foughtAt = 5, s.now-100
	pass(s, 0.7)
	if p.health != 5 {
		t.Error("a duellist rests")
	}

	s, all = duelists(t, 1)
	p = all[0]
	s.startRun(all)
	p.health, p.foughtAt = 5, s.now-100
	pass(s, 0.7)
	if p.health != 5 {
		t.Error("a keeper rests in Sparring")
	}
}

func TestPotionRefillOnDungeonExit(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 10)
	s.drink(p)
	s.Handle(p.number, proto.DungeonAct{Act: proto.DungeonLeave})
	if p.in != proto.Land || p.flask.charges != s.mostCharges(p) {
		t.Fatalf("left dungeon in world %d with %d charges", p.in, p.flask.charges)
	}
}

func TestPotionRefillOnDungeonClear(t *testing.T) {
	t.Parallel()
	s, r, p := wounded(t, 10)
	s.drink(p)
	s.rolls = sameRoll(0.9)
	clearRun(t, s, r, p.number)
	if e := lastPotions(t, s, p); e.Most != 5 || e.Charges != e.Most {
		t.Fatalf("first clear gave %+v", e)
	}
}

func TestOverlappingDrinksKeepTheirDeadlines(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 1)
	s.drink(p)
	pass(s, 1.2)
	p.health = 1
	firstLeft := p.flask.slow - p.flask.had
	s.drink(p)
	before := p.health
	pass(s, 1.9)
	want := before + firstLeft + int(math.Round(math.Round(0.15*float64(p.most()))/3))
	if p.health != want {
		t.Fatalf("at 3.1 seconds health %d, want %d", p.health, want)
	}
}

func TestPotionSceneUsesNewDeeds(t *testing.T) {
	t.Parallel()
	s, p := sceneServer(t)
	p.deeds = dungeon.Deeds{Cleared: []string{"root_cellar"}}
	s.survivalTick()
	if err := s.ApplyScene(p.number, sceneTroll(t)); err != nil {
		t.Fatal(err)
	}
	s.survivalTick()
	if e := lastPotions(t, s, p); e.Charges != e.Most || e.Most != 4 {
		t.Fatalf("new scene gave %+v", e)
	}
}

func TestDrinkStopsAtKnockdown(t *testing.T) {
	t.Parallel()
	s, _, p := wounded(t, 10)
	s.drink(p)
	p.out = nil
	p.health = 0
	s.knockDown(p, s.now)
	for _, e := range events[proto.Status](s, p.number) {
		if e.What == proto.StatusDrinks && e.Until <= s.now && p.flask.until == 0 {
			return
		}
	}
	t.Fatal("drink still active at knockdown")
}
