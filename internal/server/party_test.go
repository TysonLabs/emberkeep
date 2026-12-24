package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Parties, difficulty by party size, and downed and revive (#326).

// partyOfN gives a server with n keepers here, each holding the next
// starter weapon (so no two of one family), in one party.
func partyOfN(t *testing.T, n int, c Config) (*Server, []int) {
	t.Helper()
	c.Seed, c.Capacity, c.AllWeapons = 7, 4, true
	s, err := New(c)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{"Ann", "Bo", "Cy", "Di"}
	var who []int
	for i := range n {
		k := join(t, s, names[i])
		s.at(k.who).char.Hand = progress.Type(i)
		who = append(who, k.who)
	}
	for _, w := range who[1:] {
		s.Handle(who[0], proto.PartyAct{Act: proto.PartyInvite, Who: w})
		s.Handle(w, proto.PartyAct{Act: proto.PartyJoin, Who: who[0]})
	}
	for _, w := range who {
		s.Events(w)
	}
	return s, who
}

// lastParty gives the last Party among events.
func lastParty(events []proto.Event) *proto.Party {
	var out *proto.Party
	for _, e := range events {
		if p, ok := e.(proto.Party); ok {
			out = &p
		}
	}
	return out
}

// withoutParty gives events but the Party ones.
func withoutParty(events []proto.Event) (out []proto.Event) {
	for _, e := range events {
		if _, ok := e.(proto.Party); !ok {
			out = append(out, e)
		}
	}
	return out
}

func whoOf(ks []proto.PartyKeeper) (out []int) {
	for _, k := range ks {
		out = append(out, k.Who)
	}
	return out
}

// hold takes the minds out of a run's foes: they stand and never attack.
func hold(r *run) {
	for _, t := range r.foes {
		t.brain = nil
	}
}

// down takes a keeper's health in a run, once their safe time is over.
func down(s *Server, r *run, p *player) {
	if s.now < p.safeUntil {
		passTo(s, p.safeUntil)
	}
	s.harm(p, r.foes[0], p.health, s.now)
}

func TestAPartyFormsByInviteAndJoin(t *testing.T) {
	t.Parallel()
	s := newServer(t, 4)
	ann, bo, cy := join(t, s, "Ann"), join(t, s, "Bo"), join(t, s, "Cy")
	s.at(bo.who).char.Hand = progress.Bow
	// Cy is not invited: joining does nothing.
	s.Handle(cy.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bo.who})
	told := lastParty(s.Events(bo.who))
	if told == nil || !slices.Equal(whoOf(told.Invites), []int{ann.who}) || !slices.Equal(whoOf(told.Members), []int{bo.who}) {
		t.Fatalf("Bo was told %+v", told)
	}
	if k := lastParty(s.Events(ann.who)); k == nil || !slices.ContainsFunc(k.Keepers, func(k proto.PartyKeeper) bool { return k.Who == bo.who && k.Invited }) {
		t.Errorf("Ann does not see Bo invited: %+v", k)
	}
	s.Handle(bo.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	told = lastParty(s.Events(bo.who))
	if told == nil || !slices.Equal(whoOf(told.Members), []int{ann.who, bo.who}) || len(told.Invites) != 0 {
		t.Fatalf("Bo was told %+v", told)
	}
	if told.Members[1].Weapon != progress.Bow || told.Members[1].Name != "Bo" {
		t.Errorf("Bo shows as %+v", told.Members[1])
	}
	if got := partyOf(s.at(cy.who)); len(got) != 1 {
		t.Errorf("Cy joined without an invitation: %d keepers", len(got))
	}
	// Leaving: Bo goes, and Ann is alone, in no party.
	s.Handle(bo.who, proto.PartyAct{Act: proto.PartyLeave})
	if s.at(ann.who).party != nil || s.at(bo.who).party != nil {
		t.Error("a party of one is left")
	}
}

func TestAPartyIsAtMostFour(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{})
	if len(partyOf(s.at(who[0]))) != 4 {
		t.Fatalf("%d keepers", len(partyOf(s.at(who[0]))))
	}
	s.capacity = 5
	five := join(t, s, "Ed")
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyInvite, Who: five.who})
	s.Handle(five.who, proto.PartyAct{Act: proto.PartyJoin, Who: who[0]})
	if len(partyOf(s.at(who[0]))) != 4 || s.at(five.who).party != nil {
		t.Error("a fifth keeper joined")
	}
}

func TestAPartyStartsADungeonTogether(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{})
	r := goDungeon(t, s, who[1], "glasshouse") // any member starts it
	for _, w := range who {
		if s.runOf(s.at(w)) != r {
			t.Errorf("keeper %d is not in the run", w)
		}
	}
	if r.delve.size != 3 || r.delve.windsMost != 0 {
		t.Errorf("size %d, second winds %d; want 3 and none for a party", r.delve.size, r.delve.windsMost)
	}
}

func TestTwoOfOneFamilyMayNotStart(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{})
	s.at(who[2]).char.Hand = progress.SwordShield // as Ann's
	s.Handle(who[1], proto.DungeonAct{Act: proto.DungeonGo, ID: "glasshouse"})
	if s.Dungeons() != 0 {
		t.Fatal("a party with two melee weapons started")
	}
	for _, w := range who {
		ns := notes(s.Events(w))
		if len(ns) != 1 || ns[0].Note != proto.NoteFamily || ns[0].Who != [2]int{who[0], who[2]} {
			t.Errorf("keeper %d was told %+v", w, ns)
		}
	}
	s.at(who[2]).char.Hand = progress.FireStaff
	goDungeon(t, s, who[1], "glasshouse")
}

func TestNobodyJoinsARunThatStarted(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	s.capacity = 3
	cy := join(t, s, "Cy")
	s.at(cy.who).char.Hand = progress.FireStaff
	s.Handle(who[0], proto.PartyAct{Act: proto.PartyInvite, Who: cy.who})
	r := goDungeon(t, s, who[0], "root_cellar")
	s.Events(cy.who)
	s.Handle(cy.who, proto.PartyAct{Act: proto.PartyJoin, Who: who[0]})
	if ns := notes(s.Events(cy.who)); len(ns) != 1 || ns[0].Note != proto.NoteStarted {
		t.Errorf("Cy was told %+v", ns)
	}
	if len(partyOf(s.at(who[0]))) != 2 || r.has(s.at(cy.who)) {
		t.Error("Cy joined a party in a run")
	}
	// Bo goes home: Ann hears it, and Bo cannot come back into the run.
	s.Events(who[0])
	s.Handle(who[1], proto.DungeonAct{Act: proto.DungeonLeave})
	ns := notes(s.Events(who[0]))
	if len(ns) != 1 || ns[0].Note != proto.NoteHome || ns[0].Name != "Bo" || ns[0].Who[0] != who[1] {
		t.Errorf("Ann was told %+v", ns)
	}
	s.Handle(who[1], proto.DungeonAct{Act: proto.DungeonGo, ID: "root_cellar"})
	if ns := notes(s.Events(who[1])); len(ns) != 1 || ns[0].Note != proto.NoteStarted || r.has(s.at(who[1])) || s.Dungeons() != 1 {
		t.Errorf("Bo was told %+v; in the run %v; runs %d", ns, r.has(s.at(who[1])), s.Dungeons())
	}
	// The run stays as hard as it started.
	if r.delve.size != 2 {
		t.Errorf("size %d after a drop-out", r.delve.size)
	}
}

func TestAKeeperWhoLeavesTheServerLeavesTheRunAndTheParty(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	r := goDungeon(t, s, who[0], "root_cellar")
	s.Events(who[0])
	s.Leave(who[1])
	events := s.Events(who[0])
	if ns := notes(events); len(ns) != 1 || ns[0].Note != proto.NoteHome {
		t.Errorf("Ann was told %+v", ns)
	}
	if len(r.players) != 1 || s.at(who[0]).party != nil {
		t.Errorf("%d keepers in the run; Ann's party %v", len(r.players), s.at(who[0]).party)
	}
	if p := lastParty(events); p == nil || len(p.Members) != 1 || len(p.Keepers) != 0 {
		t.Errorf("Ann's party is %+v", p)
	}
}

func TestAKeeperWhoLeavesADungeonTakesTheirHealingSpot(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{})
	r := goDungeon(t, s, who[0], "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	healer, friend := s.at(who[3]), s.at(who[0]) // Ember Censer and Sword & Shield
	walk(s, healer.number, friend.pos)
	friend.health = 20
	s.Handle(healer.number, proto.Stance{Fighting: true})
	s.Handle(healer.number, proto.Strike{Skill: 1, Point: friend.pos})
	if len(healer.blows) != 1 {
		t.Fatal("the healing blow did not start")
	}
	passTo(s, healer.blows[0].lands)
	if !slices.ContainsFunc(s.spots, func(g *spot) bool { return g.by == healer }) {
		t.Fatal("the healing spot was not placed")
	}
	want := friend.health
	s.Handle(healer.number, proto.DungeonAct{Act: proto.DungeonLeave})
	pass(s, 0.6) // past the ring's first healing tick
	if friend.health != want {
		t.Errorf("the friend healed after the healer went home: %d, had %d", friend.health, want)
	}
	if slices.ContainsFunc(s.spots, func(g *spot) bool { return g.by == healer }) {
		t.Error("the departed keeper's healing spot stayed in the run")
	}
}

// roomFoes gives the health of room 0's foes as a run of a dungeon starts
// for a party of n.
func roomFoes(t *testing.T, n int, id string, c Config) (count, health int) {
	t.Helper()
	s, who := partyOfN(t, n, c)
	r := goDungeon(t, s, who[0], id)
	pass(s, dungeonBanner+0.1)
	for _, f := range r.foes {
		health += f.most
	}
	return len(r.foes), health
}

func TestAPartyMakesARunHarderTheEndMore(t *testing.T) {
	t.Parallel()
	tier := dungeon.Built()
	n1, h1 := roomFoes(t, 1, "glasshouse", Config{})
	if want := tier.Dungeons[1].Rooms[0].Count(); n1 != want {
		t.Fatalf("alone: %d foes, want the file's %d", n1, want)
	}
	n4, h4 := roomFoes(t, 4, "glasshouse", Config{})
	if n4 != n1+tier.Party.SoloFoes[3] {
		t.Errorf("four keepers: %d foes, want %d", n4, n1+tier.Party.SoloFoes[3])
	}
	e1, eh1 := roomFoes(t, 1, garden, Config{OpenEnd: true})
	e4, eh4 := roomFoes(t, 4, garden, Config{OpenEnd: true})
	if e4 != e1+tier.Party.EndFoes[3] {
		t.Errorf("four in the end: %d foes, want %d", e4, e1+tier.Party.EndFoes[3])
	}
	// Each foe is stronger, and the end's more than a solo dungeon's.
	solo := float64(h4) / float64(n4) / (float64(h1) / float64(n1))
	end := float64(eh4) / float64(e4) / (float64(eh1) / float64(e1))
	if math.Abs(solo-tier.Party.SoloHealth[3]) > 0.1 || math.Abs(end-tier.End.PartyHealth[3]) > 0.1 || !(solo < end) {
		t.Errorf("each foe for four: %.2f times in a solo dungeon, %.2f in the end", solo, end)
	}
}

func TestTheBossIsAsStrongAsThePartyThatStarted(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{OpenEnd: true, SkipTo: 99})
	r := goDungeon(t, s, who[0], garden)
	s.Handle(who[3], proto.DungeonAct{Act: proto.DungeonLeave})
	pass(s, dungeonBanner+0.1)
	e := s.endOf()
	if want := int(math.Round(float64(e.Boss.Health) * e.PartyHealth[3])); r.delve.boss == nil || r.delve.boss.t.most != want {
		t.Fatalf("the boss for four who started, three left: %+v, want health %d", r.delve.boss, want)
	}
}

func TestTwoIsPlentyWithTwoLeftOfFour(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 4, Config{OpenEnd: true, SkipTo: 99})
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	s.Handle(who[2], proto.DungeonAct{Act: proto.DungeonLeave})
	s.Handle(who[3], proto.DungeonAct{Act: proto.DungeonLeave})
	s.Events(who[0])
	calm(s, r, s.at(who[0]))
	done := doneOf(s.Events(who[0]))
	if !slices.Contains(done, dungeon.TwoAgainstFour) || slices.Contains(done, dungeon.AloneInTheGarden) || slices.Contains(done, dungeon.BraveAndBold) {
		t.Errorf("done %v", done)
	}
}

func TestAFriendHelpsADownedKeeperUp(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	r := goDungeon(t, s, who[0], "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	ann, bo := s.at(who[0]), s.at(who[1])
	e := r.delve.lay.Rooms[0].Entry
	knelt := [3]float64{e[0] + 3, e[1], e[2] + 4}
	walk(s, who[1], knelt)
	walk(s, who[0], [3]float64{e[0] - 3, e[1], e[2]}) // far from Bo
	s.Events(who[0])
	down(s, r, bo)
	var told *proto.Downed
	for _, ev := range s.Events(who[0]) {
		if d, ok := ev.(proto.Downed); ok {
			told = &d
		}
	}
	if !bo.down || told == nil || told.UpAt != 0 {
		t.Fatalf("Bo down %v; Ann was told %+v", bo.down, told)
	}
	rv := s.revive()
	pass(s, downTime+rv.Seconds+1)
	if !bo.down {
		t.Fatal("Bo got up with no friend by them")
	}
	// Ann stands by for a while, steps away, and comes back: the time
	// she stood by is kept.
	walk(s, who[0], [3]float64{knelt[0] + 1, knelt[1], knelt[2]})
	pass(s, rv.Seconds/2)
	walk(s, who[0], [3]float64{e[0] - 3, e[1], e[2]})
	pass(s, rv.Seconds)
	if !bo.down || !(bo.revive > 0.4 && bo.revive < 0.6) {
		t.Fatalf("Bo down %v, helped %.2f of the way", bo.down, bo.revive)
	}
	s.Events(who[1])
	walk(s, who[0], [3]float64{knelt[0] + 1, knelt[1], knelt[2]})
	pass(s, rv.Seconds/2+0.1)
	if bo.down || bo.health != rv.Health || bo.pos != knelt || s.now >= bo.safeUntil {
		t.Errorf("Bo down %v with %d at %v, safe until %.2f (now %.2f)", bo.down, bo.health, bo.pos, bo.safeUntil, s.now)
	}
	var rates []float64
	for _, ev := range s.Events(who[1]) {
		if rv, ok := ev.(proto.Revive); ok {
			rates = append(rates, rv.Rate)
		}
	}
	if len(rates) == 0 || rates[0] <= 0 {
		t.Errorf("Bo was told the revive rates %v", rates)
	}
	if ann.down || r.phase != proto.DungeonFight {
		t.Errorf("Ann down %v; phase %d", ann.down, r.phase)
	}
}

func TestADownedKeeperCannotHelp(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{})
	r := goDungeon(t, s, who[0], "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	ann, bo := s.at(who[0]), s.at(who[1])
	e := r.delve.lay.Rooms[0].Entry
	walk(s, who[0], [3]float64{e[0] + 1, e[1], e[2] + 4})
	walk(s, who[1], [3]float64{e[0] + 2, e[1], e[2] + 4})
	walk(s, who[2], [3]float64{e[0] + 1, e[1], e[2] + 12}) // Cy, too far to help
	down(s, r, ann)
	down(s, r, bo)
	// Ann and Bo kneel side by side; neither can help the other up.
	pass(s, s.revive().Seconds+1)
	if !ann.down || !bo.down || ann.revive != 0 || bo.revive != 0 {
		t.Fatalf("Ann down %v (%.2f), Bo down %v (%.2f)", ann.down, ann.revive, bo.down, bo.revive)
	}
	// Then Cy goes down too, with no second winds in a party: the party
	// fell.
	down(s, r, s.at(who[2]))
	if r.phase != proto.DungeonFell || len(r.foes) != 0 {
		t.Fatalf("phase %d with %d foes", r.phase, len(r.foes))
	}
}

func TestSecondWindsThenTheRunFallsKindly(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	p := s.at(ann.who)
	e := r.delve.lay.Rooms[0].Entry
	knelt := [3]float64{e[0] + 2, e[1], e[2] + 4}
	walk(s, ann.who, knelt)
	rv := s.revive()
	if r.delve.winds != rv.SecondWinds {
		t.Fatalf("%d second winds, want %d", r.delve.winds, rv.SecondWinds)
	}
	for i := range rv.SecondWinds {
		s.Events(ann.who)
		down(s, r, p)
		pass(s, rv.WindSeconds+0.05)
		events := s.Events(ann.who)
		if p.down || p.pos != knelt || p.health != rv.Health || !hasNote(events, proto.NoteWind) {
			t.Fatalf("second wind %d: down %v at %v with %d; told %+v", i+1, p.down, p.pos, p.health, notes(events))
		}
		if st := dungeonStates(events); len(st) == 0 || st[0].Winds != rv.SecondWinds-1-i || st[0].WindsMost != rv.SecondWinds {
			t.Errorf("second wind %d: told %+v", i+1, st)
		}
	}
	xp := p.char.XP
	beatRoom(s, r, p) // a foe beaten: its XP is earned
	pass(s, rv.Safe+0.1)
	intoRoom(s, r, ann.who, 1)
	pass(s, sparCue+0.05)
	hold(r)
	earned := p.char.XP
	if earned <= xp {
		t.Fatal("no XP earned")
	}
	down(s, r, p)
	pass(s, rv.WindSeconds+1)
	if r.phase != proto.DungeonFell || !p.down || len(r.foes) != 0 || r.delve.room != 1 {
		t.Fatalf("no second wind left: phase %d, down %v, %d foes, room %d", r.phase, p.down, len(r.foes), r.delve.room)
	}
	if p.char.XP != earned {
		t.Errorf("XP %d after falling, had %d", p.char.XP, earned)
	}
	// Try again: room 1 again, from its way in, whole, with the second
	// winds back and its foes out.
	s.Events(ann.who)
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonAgain})
	events := s.Events(ann.who)
	if r.phase != proto.DungeonFight || r.delve.room != 1 || p.down || p.health != p.most() || p.pos != r.delve.lay.Rooms[1].Entry {
		t.Fatalf("tried again: phase %d room %d, down %v with %d at %v", r.phase, r.delve.room, p.down, p.health, p.pos)
	}
	if len(r.foes) != r.delve.lay.Rooms[1].Room.Count() || r.delve.winds != rv.SecondWinds || !hasNote(events, proto.NoteBack) {
		t.Errorf("%d foes, %d second winds, told %+v", len(r.foes), r.delve.winds, notes(events))
	}
}

func TestFallingClosesHomeWhenNobodyPicks(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "glasshouse")
	pass(s, dungeonBanner+sparCue+0.1)
	hold(r)
	p := s.at(ann.who)
	for range s.revive().SecondWinds + 1 {
		down(s, r, p)
		pass(s, s.revive().WindSeconds+0.05)
	}
	if r.phase != proto.DungeonFell {
		t.Fatalf("phase %d", r.phase)
	}
	pass(s, dungeonShown+0.1)
	if p.in != proto.Land || s.Dungeons() != 0 {
		t.Errorf("Ann is in %d; %d runs", p.in, s.Dungeons())
	}
}

func TestFallingStopsVanishedFoesAttacking(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	r := goDungeon(t, s, ann.who, "root_cellar")
	pass(s, dungeonBanner+sparCue+0.1)
	if len(r.foes) < 2 {
		t.Fatalf("%d foes; want at least two", len(r.foes))
	}
	p := s.at(ann.who)
	p.health = 1
	r.delve.winds = 0
	for _, foe := range r.foes[:2] {
		s.windUp(foe, creature.SeedlingHop, p)
		foe.brain.harm = p.most() * 10
		if !foe.brain.inside(p.pos, 0) || !foe.brain.inside(p.prev, 0) {
			t.Fatalf("attack misses keeper at %v (previous %v): %+v", p.pos, p.prev, foe.brain.area)
		}
	}
	s.Events(ann.who)
	s.now = r.foes[0].brain.hitAt()
	s.thinkRun(r)
	vanished := false
	for _, e := range s.Events(ann.who) {
		switch e.(type) {
		case proto.Vanished:
			vanished = true
		case proto.Landed, proto.Opened, proto.ThingMoved:
			if vanished {
				t.Errorf("a vanished foe acted after the party fell: %T", e)
			}
		}
	}
	if !vanished || r.phase != proto.DungeonFell {
		t.Fatalf("vanished %v in phase %d", vanished, r.phase)
	}
}

func TestFallingInTheArenaBringsANewBoss(t *testing.T) {
	t.Parallel()
	s, ann, r := arenaServer(t)
	p := s.at(ann.who)
	old := r.delve.boss
	s.hurt(p, old.t, old.t.health/2, s.now)
	hold(r)
	for range s.revive().EndSecondWinds + 1 {
		down(s, r, p)
		pass(s, s.revive().WindSeconds+0.05)
	}
	if r.phase != proto.DungeonFell || r.delve.boss != nil || slices.Contains(s.things, old.t) || len(s.things) != 1 {
		t.Fatalf("phase %d; boss %v; %d things", r.phase, r.delve.boss, len(s.things))
	}
	s.Events(ann.who)
	s.Handle(ann.who, proto.DungeonAct{Act: proto.DungeonAgain})
	bf := r.delve.boss
	if bf == nil || bf == old || bf.t.health != bf.t.most || bf.phase != proto.PhaseRoots || len(bf.seedlings) != s.endOf().Boss.Seedlings {
		t.Fatalf("the boss after trying again: %+v", bf)
	}
	if hasNote(s.Events(ann.who), proto.NoteBack) {
		t.Error("the arena said back to the last room")
	}
}

func TestFoesSpreadOverAParty(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 2, Config{})
	r := goDungeon(t, s, who[0], "glasshouse")
	pass(s, dungeonBanner+sparCue+0.1)
	if len(r.foes) < 2 {
		t.Fatalf("%d foes", len(r.foes))
	}
	// Both keepers stand side by side, Ann a little nearer every foe.
	e := r.delve.lay.Rooms[0].Entry
	walk(s, who[0], [3]float64{e[0], e[1], e[2] + 3})
	walk(s, who[1], [3]float64{e[0], e[1], e[2] + 2})
	for _, t := range r.foes {
		t.brain.target = nil
		s.look(t)
	}
	after := map[*player]int{}
	for _, t := range r.foes {
		after[t.brain.target]++
	}
	if after[s.at(who[0])] == 0 || after[s.at(who[1])] == 0 {
		t.Errorf("foes after Ann %d, after Bo %d", after[s.at(who[0])], after[s.at(who[1])])
	}
}

func TestTheBossAimsRoundTheParty(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{OpenEnd: true, SkipTo: 99})
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	boss := r.delve.boss.t
	bf := boss.brain.boss
	// Five turns contain three targeted sweeps and two untargeted slams.
	for range 5 {
		boss.brain.attack, boss.brain.ready, r.calm, bf.mend[1] = nil, 0, 0, 0
		s.bossThink(boss)
		s.now += 0.5
	}
	aimed := 0
	for _, w := range who {
		if bf.aimed[s.at(w)] > 0 {
			aimed++
		}
	}
	if aimed != 3 {
		t.Errorf("the boss aimed at %d of 3 keepers", aimed)
	}
}

func TestAnUntargetedBossMoveDoesNotTakeAKeepersTurn(t *testing.T) {
	t.Parallel()
	s, who := partyOfN(t, 3, Config{OpenEnd: true, SkipTo: 99})
	r := goDungeon(t, s, who[0], garden)
	pass(s, dungeonBanner+sparCue+0.1)
	boss := r.delve.boss.t
	bf := boss.brain.boss
	// Root Sweep aims at one keeper; Root Slam is under every keeper and
	// must not make another look as though the boss aimed at them.
	for range 2 {
		boss.brain.attack, boss.brain.ready, r.calm, bf.mend[1] = nil, 0, 0, 0
		s.bossThink(boss)
		s.now += 0.5
	}
	aimed := 0
	for _, w := range who {
		if bf.aimed[s.at(w)] > 0 {
			aimed++
		}
	}
	if aimed != 1 {
		t.Errorf("a sweep and an untargeted slam used %d keepers' turns; want 1", aimed)
	}
}
