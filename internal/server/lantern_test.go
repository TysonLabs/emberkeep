package server

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The party's lantern and the Old Keeper (#485).

// lanternRun gives a party of n in a dungeon's first fight, its foes held
// still and with health to spare, and everything heard so far forgotten.
func lanternRun(t *testing.T, n int, id string, c Config) (*Server, *run, []*player, *lantern) {
	t.Helper()
	s, who := partyOfN(t, n, c)
	r := goDungeon(t, s, who[0], id)
	pass(s, dungeonBanner+sparCue+0.1)
	if r.phase != proto.DungeonFight {
		t.Fatalf("phase %d", r.phase)
	}
	hold(r)
	var ps []*player
	for _, w := range who {
		p := s.at(w)
		p.safeUntil = 0
		ps = append(ps, p)
		s.Events(w)
	}
	for _, f := range r.foes {
		f.health, f.most = 5000, 5000
	}
	return s, r, ps, s.lanternOf(ps[0])
}

func lanternHeard[E proto.Event](s *Server, p *player) (out []E) {
	for _, e := range s.Events(p.number) {
		if e, ok := e.(E); ok {
			out = append(out, e)
		}
	}
	return out
}

func holdKeys(s *Server, ps ...*player) {
	for _, p := range ps {
		s.Handle(p.number, proto.HoldKey{On: true})
	}
}

func TestHittingFillsTheLanternAloneToo(t *testing.T) {
	t.Parallel()
	took := map[int]float64{}
	for _, n := range []int{1, 2, 4} {
		s, r, ps, l := lanternRun(t, n, "root_cellar", Config{})
		from := s.now
		for l.full < 1 && s.now < from+400 {
			for _, p := range ps {
				s.hurt(p, r.foes[0], 1, s.now)
			}
			pass(s, 0.5)
		}
		took[n] = s.now - from
	}
	t.Logf("only hitting fills it in %.0f s alone, %.0f s for two, %.0f s for four", took[1], took[2], took[4])
	if took[4] < 80 || took[4] > 120 || took[1] <= took[4] || took[1] > 170 {
		t.Error("a party of four should fill it in about 90 s, and one keeper more slowly, but not much")
	}
}

func TestOneKeeperCannotFillItAll(t *testing.T) {
	t.Parallel()
	s, _, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	for range 20 {
		s.lanternAdds(ps[0], lanternDodge)
	}
	if math.Abs(l.full-lanternMost) > 1e-9 {
		t.Errorf("twenty dodges at once filled %.3f", l.full)
	}
	s.lanternAdds(ps[1], lanternDodge)
	if math.Abs(l.full-lanternMost-lanternDodge) > 1e-9 {
		t.Errorf("a friend's dodge did not count: %.3f", l.full)
	}
	was := l.full
	s.lanternMixed(ps[1], ps[1])
	if l.full != was {
		t.Error("a mix with oneself counted")
	}
	pass(s, lanternWindow+0.1)
	s.lanternMixed(ps[0], ps[1])
	if math.Abs(l.full-was-lanternMix) > 1e-9 {
		t.Errorf("a mix filled %.3f", l.full-was)
	}
	pass(s, 30)
	if math.Abs(l.full-was-lanternMix) > 1e-9 {
		t.Error("the lantern drained")
	}
}

// A mix played with the weapons (#484) fills the lantern, half from each.
func TestAMixInAFightFillsTheLantern(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	for i, f := range []progress.Type{progress.SwordShield, progress.FireStaff} {
		ps[i].char.Hand = f
		ps[i].char.Weapons[f].Level = progress.MaxLevel
	}
	for _, f := range r.foes { // out of reach: only the mix may fill it
		f.pos[0] += 200
	}
	m := &mixRun{Server: s, t: t}
	m.lay(ps[1], "burning_ground", ps[0].pos)
	pass(s, 0.1)
	was := l.full
	s.hit(ps[0], m.blow(ps[0], "spin_slash", ps[0].pos, 0, s.now))
	if got := of[proto.Mixed](s.Events(ps[0].number)); len(got) != 1 {
		t.Fatalf("told of the mixes %+v", got)
	}
	if math.Abs(l.full-was-lanternMix) > 1e-9 {
		t.Errorf("the mix filled %.3f", l.full-was)
	}
}

func TestHelpingUpFillsTheLanternOnceAMinute(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	help := func() {
		down(s, r, ps[1])
		ps[1].pos = ps[0].pos
		pass(s, s.revive().Seconds+0.2)
		if ps[1].down {
			t.Fatal("not helped up")
		}
	}
	help()
	if math.Abs(l.full-lanternHelp) > 1e-9 {
		t.Errorf("helping up filled %.3f", l.full)
	}
	help()
	if math.Abs(l.full-lanternHelp) > 1e-9 {
		t.Errorf("the same friend counted twice in a minute: %.3f", l.full)
	}
	pass(s, lanternAgain)
	help()
	if math.Abs(l.full-2*lanternHelp) > 1e-9 {
		t.Errorf("after a minute it is %.3f", l.full)
	}
}

// Nothing the games are told of the lantern names anybody, but for who
// holds the key.
func TestTheGamesAreToldOnlyHowFullItIs(t *testing.T) {
	t.Parallel()
	s, _, ps, _ := lanternRun(t, 2, "root_cellar", Config{})
	s.lanternAdds(ps[0], lanternDodge)
	pass(s, 0.05)
	for _, p := range ps {
		got := lanternHeard[proto.Lantern](s, p)
		if len(got) != 1 || got[0].Full != lanternDodge {
			t.Errorf("%s was told %+v", p.name, got)
		}
	}
	if pass(s, 1); len(lanternHeard[proto.Lantern](s, ps[0])) != 0 {
		t.Error("told again with nothing new")
	}
}

func TestHeAlwaysComes(t *testing.T) {
	t.Parallel()
	for n := 1; n <= 4; n++ {
		for holds := 1; holds <= n; holds++ {
			s, _, ps, l := lanternRun(t, n, "root_cellar", Config{})
			l.full = 1
			holdKeys(s, ps[0])
			pass(s, keyHold/2)
			if l.call != nil {
				t.Fatal("a touch of the key called him")
			}
			pass(s, keyHold/2+0.05)
			if n > 1 && l.call == nil {
				t.Fatal("nobody waits for the friends")
			}
			holdKeys(s, ps[1:holds]...)
			pass(s, 0.05)
			if holds < n {
				if l.giant != nil {
					t.Fatal("he did not wait for the friends")
				}
				for _, p := range ps {
					for _, k := range lanternHeard[proto.KeyHeld](s, p) {
						if !k.On {
							t.Errorf("somebody was told who does not hold it: %+v", k)
						}
					}
				}
				pass(s, keyWait)
			}
			if l.giant == nil {
				t.Fatalf("%d of %d hold the key and he did not come", holds, n)
			}
			built := 0
			for _, k := range l.giant.said.Parts {
				built += k
			}
			if built != holds || l.giant.said.Alone != (n == 1) {
				t.Errorf("%d of %d: %+v", holds, n, l.giant.said)
			}
			if l.full != 0 {
				t.Error("the lantern is still full")
			}
			pass(s, 20)
			if l.giant != nil {
				t.Errorf("%d of %d: he did not go home", holds, n)
			}
			got := lanternHeard[proto.OldKeeper](s, ps[0])
			if len(got) == 0 || got[len(got)-1].Phase != proto.OldKeeperGone {
				t.Errorf("the last a game heard: %+v", got)
			}
		}
	}
}

func TestAKeeperWhoIsDownOrGoneIsNotWaitedFor(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 4, "root_cellar", Config{})
	l.full = 1
	down(s, r, ps[1])
	holdKeys(s, ps[0])
	pass(s, keyHold+0.05)
	if l.call == nil || !l.call.yes[ps[1]] {
		t.Fatal("the place of a keeper who is down did not light")
	}
	s.Leave(ps[2].number)
	holdKeys(s, ps[3])
	pass(s, 0.05)
	g := l.giant
	if g == nil {
		t.Fatal("he waits for a keeper whose connection was lost")
	}
	if g.said.Parts != [progress.Families]int{1, 1, 1, 1} {
		t.Errorf("a part is missing: %v", g.said.Parts)
	}
	if !ps[1].down {
		t.Fatal("up already")
	}
	pass(s, giantComing+0.05)
	if ps[1].down {
		t.Error("he did not stand them up as he arrived")
	}
	// One more goes home in the middle of his move: it lands all the same.
	s.travel(ps[3], proto.Land)
	was := g.glows
	pass(s, giantMove)
	if was != nil || g.glows == nil {
		t.Error("his arrow did not land")
	}
	pass(s, 15)
	if l.giant != nil {
		t.Error("he did not go home")
	}
}

func TestThePartyDoesNotFallWhileHeIsOnHisWay(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	l.full = 1
	holdKeys(s, ps[0])
	pass(s, keyHold+0.05)
	down(s, r, ps[0])
	down(s, r, ps[1])
	if r.phase != proto.DungeonFight {
		t.Fatal("the party fell with him on his way")
	}
	pass(s, 0.05+giantComing+0.05)
	if ps[0].down || ps[1].down || r.phase != proto.DungeonFight {
		t.Error("he did not stand them up")
	}
	// Without him they fall as ever.
	pass(s, 20)
	down(s, r, ps[0])
	down(s, r, ps[1])
	if r.phase != proto.DungeonFell {
		t.Error("the party cannot fall any more")
	}
}

func TestALateKeepersPartFliesIn(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 3, "root_cellar", Config{})
	l.full = 1
	holdKeys(s, ps[0], ps[1])
	pass(s, keyHold+keyWait+0.1)
	if l.giant == nil || l.giant.said.Parts != [progress.Families]int{1, 1, 0, 0} {
		t.Fatalf("%+v", l.giant)
	}
	holdKeys(s, ps[2])
	holdKeys(s, ps[2])
	if l.giant.said.Parts != [progress.Families]int{1, 1, 1, 0} {
		t.Errorf("their part is not in: %v", l.giant.said.Parts)
	}
	foe := s.giantFoe(l, l.giant.at)
	pass(s, giantComing+giantMove+0.1)
	if got := foe.most - foe.health; got != 3*giantHarm {
		t.Errorf("his arrow did %d with three builders", got)
	}
	_ = r
}

func TestTheGreatMove(t *testing.T) {
	t.Parallel()
	for n := 2; n <= 4; n++ {
		s, r, ps, l := lanternRun(t, n, "root_cellar", Config{})
		l.full = 1
		foe := r.foes[0]
		foe.health, foe.most = 6000, 6000 // the one his arrow is for
		at := ps[0].pos                   // on the floor by the door, and not in the wall behind it
		foe.pos = [3]float64{at[0] + 1.5, at[1], at[2] + 9}
		for i, p := range ps {
			p.pos = [3]float64{at[0] + float64(i) - 1.5, at[1], at[2]}
			p.prev = p.pos
			p.health = 20
		}
		holdKeys(s, ps...)
		pass(s, keyHold+0.1)
		pass(s, giantComing)
		if l.giant == nil || l.giant.said.Phase != proto.OldKeeperMove {
			t.Fatalf("%d: %+v", n, l.giant)
		}
		for _, p := range ps {
			if d := flat(p.pos, l.giant.said.Pos); d < giantClear {
				t.Errorf("his feet are %.1f from a keeper", d)
			}
			if s.harm(p, foe, 30, s.now) {
				t.Error("a hit got through behind his shield")
			}
		}
		if foe.health != foe.most {
			t.Error("harm before the circle has shown")
		}
		pass(s, giantMove+0.1)
		if got := foe.most - foe.health; got != n*giantHarm {
			t.Errorf("%d keepers: %d harm", n, got)
		}
		if ps[0].health <= 20 {
			t.Error("his lantern mends nobody")
		}
		// Now it glows: twice the harm, for five seconds.
		was := foe.health
		s.hurt(ps[0], foe, 10, s.now)
		pass(s, giantGlow)
		s.hurt(ps[0], foe, 10, s.now)
		if got := was - foe.health; got != 30 {
			t.Errorf("a blow of 10 in the glow and one after it did %d", got)
		}
		p := ps[0]
		pass(s, 5)
		p.safeUntil = 0
		if !s.harm(p, foe, 1, s.now) {
			t.Error("his shield never went")
		}
	}
}

// His shield stops an enemy's thrown shot, while keepers' shots pass. It
// belongs to the Old Keeper (Who 0), so stopping one must not need a player.
func TestTheOldKeepersShieldStopsEnemyShots(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	l.full = 1
	holdKeys(s, ps...)
	pass(s, keyHold+0.1+giantComing)
	if len(s.parts.solids) == 0 {
		t.Fatal("the shield was not set down")
	}
	wall := s.parts.solids[len(s.parts.solids)-1]
	if wall.shots != combat.StopFoes {
		t.Fatalf("the shield lets enemy shots through: %q", wall.shots)
	}
	foe := r.foes[0]
	c, ok := s.meetsLob(foe, wall.area.At, s.now, false)
	if !ok || c.by != nil {
		t.Fatalf("the enemy shot did not meet the Old Keeper's shield: %+v, %v", c, ok)
	}
	foe.brain = &brain{attack: creature.MudLob}
	s.lobMet(foe, -1, wall.area.At, s.now, c)
	if foe.brain.attack != nil {
		t.Error("the enemy shot continued through the shield")
	}
}

func TestWhatOnePartDoesAlone(t *testing.T) {
	t.Parallel()
	for _, hand := range []progress.Type{progress.SwordShield, progress.Bow, progress.FireStaff, progress.EmberCenser} {
		s, r, ps, l := lanternRun(t, 1, "root_cellar", Config{})
		p := ps[0]
		p.char.Hand = hand
		foe := r.foes[0]
		foe.pos = r.delve.lay.Rooms[0].Entry
		foe.pos[2] += 6
		foe.health, foe.most = 6000, 6000
		p.pos = [3]float64{foe.pos[0], p.pos[1], foe.pos[2] - 3}
		p.prev, p.health = p.pos, 10
		foe.brain = &brain{at: s.now, ready: math.Inf(1), speed: 0.001} // it hardly walks back
		l.full = 1
		holdKeys(s, p)
		pass(s, keyHold+0.05)
		if l.giant == nil || !l.giant.said.Alone {
			t.Fatalf("%v: %+v", hand, l.giant)
		}
		pass(s, giantPart)
		if foe.health != foe.most {
			t.Errorf("%v: harm with no time to see it coming", hand)
		}
		was := foe.pos
		pass(s, partMove+0.1)
		harm := foe.most - foe.health
		pass(s, thumpNext)
		harm2 := foe.most - foe.health
		switch hand {
		case progress.SwordShield:
			if harm != giantHarm || flat(foe.pos, was) < 2 || len(s.parts.solids) != 1 {
				t.Errorf("Bang! did %d, moved it %.1f, %d walls", harm, flat(foe.pos, was), len(s.parts.solids))
			}
			pass(s, bangStands)
			if len(s.parts.solids) != 0 {
				t.Error("the wall stays")
			}
		case progress.Bow:
			if harm != giantHarm {
				t.Errorf("Twang! did %d", harm)
			}
		case progress.FireStaff:
			if harm != giantHarm/2 || harm2 != giantHarm || flat(foe.pos, was) < 2 {
				t.Errorf("Thump-thump! did %d then %d, moved it %.1f", harm, harm2, flat(foe.pos, was))
			}
		case progress.EmberCenser:
			if harm2 != 0 || p.health < 25 || s.slowAt(foe) != lightSlow {
				t.Errorf("the lantern: harm %d, health %d, slow %.1f", harm2, p.health, s.slowAt(foe))
			}
			pass(s, lightTime)
			if s.slowAt(foe) != 1 {
				t.Error("still slow")
			}
		}
	}
}

// The end boss glows as in its own weak moment, and is not pushed.
func TestTheEndBossGlowsFromHisArrow(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	r.foes[0].brain = &brain{at: s.now, ready: math.Inf(1), rooted: true, boss: &bossFight{t: r.foes[0], e: s.endOf()}}
	bf := r.foes[0].brain.boss
	r.foes[0].most, r.foes[0].health = 6000, 6000
	bf.mend = [2]float64{0, math.Inf(1)} // it does nothing by itself
	at := r.foes[0].pos
	l.full = 1
	holdKeys(s, ps...)
	pass(s, keyHold+0.1+giantComing+giantMove+0.1)
	if !glowing(r.foes[0], s.now) || bf.weak[1] < s.now+giantGlow-0.5 {
		t.Errorf("it does not glow: %v at %.1f", bf.weak, s.now)
	}
	if r.foes[0].pos != at {
		t.Error("the boss was pushed")
	}
	pass(s, giantGlow)
	if glowing(r.foes[0], s.now) {
		t.Error("it glows for ever")
	}
}

func TestHeComesToTheFeast(t *testing.T) {
	t.Parallel()
	s, r, ps, l := lanternRun(t, 2, "root_cellar", Config{})
	l.full = 1
	r.delve.room = len(r.delve.lay.Rooms) - 1
	beatRoom(s, r, ps[0])
	if r.phase != proto.DungeonWon || l.giant == nil || l.giant.kind != giantNods {
		t.Fatalf("phase %d, %+v", r.phase, l.giant)
	}
	// In the middle of a dungeon he nods too, and the party keeps the
	// lantern for the next room.
	s, r, ps, l = lanternRun(t, 2, "root_cellar", Config{})
	l.full = 1
	holdKeys(s, ps[0])
	pass(s, keyHold+0.05)
	beatRoom(s, r, ps[0])
	holdKeys(s, ps[1])
	pass(s, 0.05)
	if l.giant == nil || l.giant.kind != giantNods || l.full != 1 {
		t.Errorf("he came for nothing: full %.1f, %+v", l.full, l.giant)
	}
	pass(s, 12)
	if l.giant != nil || l.full != 1 {
		t.Error("the lantern was used up")
	}
}

func TestTheArrivalSceneOfALesson(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bo := join(t, s, "Ann"), join(t, s, "Bo")
	p := s.at(ann.who)
	secs := s.arrival(p)
	if secs < 5 || secs > 12 {
		t.Fatalf("it takes %.1f s", secs)
	}
	if s.arrival(s.at(bo.who)) != 0 {
		t.Error("there are two of him")
	}
	pass(s, secs+0.1)
	var phases []int
	for _, e := range lanternHeard[proto.OldKeeper](s, p) {
		phases = append(phases, e.Phase)
	}
	if want := []int{proto.OldKeeperComes, proto.OldKeeperStands, proto.OldKeeperLeaves, proto.OldKeeperGone}; !slices.Equal(phases, want) {
		t.Errorf("phases %v", phases)
	}
	// A lesson may fill the lantern, and then the key brings him.
	s.lessonLantern(p, 1)
	holdKeys(s, p)
	pass(s, keyHold+0.1)
	if l := s.lanternIn(p, nil); l.giant == nil || l.full != 0 {
		t.Errorf("the key did not bring him: %+v", l)
	}
}

func TestSparringHasNoLantern(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	holdKeys(s, s.at(ann.who))
	pass(s, 2)
	if s.lanternOf(s.at(ann.who)); len(lanternHeard[proto.OldKeeper](s, s.at(ann.who))) != 0 {
		t.Error("he came for nothing on the land")
	}
}

// In the Keep's wards the lantern is the party's, and he comes there too.
func TestHeComesInTheKeepsWards(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 3)
	ann, bo, cy := join(t, s, "Ann"), join(t, s, "Bo"), join(t, s, "Cy")
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bo.who})
	s.Handle(bo.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	kw := wardNamed(t, s, "Garden Ward")
	spot := wardSpot(t, s, kw, true, 3, 40, 15)
	for _, c := range []*client{ann, bo, cy} {
		stepTo(s, c, spot)
	}
	pass(s, 0.1)
	hold(kw.run)
	a, b, c := s.at(ann.who), s.at(bo.who), s.at(cy.who)
	l := s.lanternOf(a)
	if l == nil || s.lanternOf(b) != l || s.lanternOf(c) == l || s.lanternOf(c) == nil {
		t.Fatal("a party has one lantern in the Keep, and somebody else has another")
	}
	l.full, s.lanternOf(c).full = 1, 1
	pass(s, sparCue+0.1)
	s.Events(cy.who)
	holdKeys(s, a, b)
	pass(s, keyHold+0.1)
	if l.giant == nil || l.giant.kind != giantFights || l.giant.said.Alone {
		t.Fatalf("%+v", l.giant)
	}
	// There is only one of him: Cy sees him, and calls him later.
	if len(lanternHeard[proto.OldKeeper](s, c)) == 0 {
		t.Error("Cy, who stands there too, does not see him")
	}
	holdKeys(s, c)
	pass(s, 3)
	if lc := s.lanternOf(c); lc.giant != nil || lc.call != nil || lc.full != 1 {
		t.Error("two of him in the Keep")
	}
	pass(s, 12)
	if l.giant != nil {
		t.Error("he did not go home")
	}
	if s.lanternOf(c).giant == nil {
		t.Error("Cy's key does not bring him once he is free")
	}
}

// A Keep party of two becomes two solo keepers when one drops out. The
// keeper who remains still has the party's lantern and may use its call.
func TestTheKeepLanternSurvivesAPartyDropout(t *testing.T) {
	t.Parallel()
	s := wardServer(t, 2)
	ann, bo := join(t, s, "Ann"), join(t, s, "Bo")
	s.Handle(ann.who, proto.PartyAct{Act: proto.PartyInvite, Who: bo.who})
	s.Handle(bo.who, proto.PartyAct{Act: proto.PartyJoin, Who: ann.who})
	kw := wardNamed(t, s, "Garden Ward")
	spot := wardSpot(t, s, kw, true, 3, 40, 15)
	stepTo(s, ann, spot)
	stepTo(s, bo, spot)
	pass(s, sparCue+0.1)
	a := s.at(ann.who)
	l := s.lanternOf(a)
	l.full = 1

	s.Leave(bo.who)
	if got := s.lanternOf(a); got != l || got.full != 1 {
		t.Fatalf("the remaining keeper has lantern %+v, want the full party lantern %+v", got, l)
	}
	holdKeys(s, a)
	pass(s, keyHold+0.1)
	if l.giant == nil {
		t.Error("the surviving lantern could not call the Old Keeper")
	}
}
