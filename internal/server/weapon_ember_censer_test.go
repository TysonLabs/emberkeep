package server

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Ember Censer's moves (#606), with four keepers.

// menders is a sparring run of four: Ann holds the censer, and Bob, Cat and
// Dan are her friends, all whole.
type menders struct {
	*partRun
	cat, dan *player
}

func fourMenders(t *testing.T) *menders {
	t.Helper()
	r := playWeapon(t, progress.EmberCenser)
	m := &menders{partRun: r}
	for i, to := range []**player{&m.cat, &m.dan} {
		c := join(t, r.Server, []string{"Cat", "Dan"}[i])
		p := r.at(c.who)
		p.in, p.fighting = r.ann.in, true
		r.spar.players = append(r.spar.players, p)
		*to = p
	}
	r.ann.char.Weapons[progress.EmberCenser].Level = 1
	r.stand(m.cat, -4, 4)
	r.stand(m.dan, -4, -4)
	for _, o := range []*player{r.bob, m.cat, m.dan} {
		r.Events(o.number)
	}
	return m
}

func (m *menders) hurt(p *player, by int) { p.health = p.most() - by }

// lost gives how much of their health a keeper has not.
func lost(p *player) int { return p.most() - p.health }

func (m *menders) click(yaw float64) {
	m.Handle(m.ann.number, proto.Strike{Skill: 0, Yaw: yaw})
}

// pulse uses Sanctuary Pulse and lets it land.
func (m *menders) pulse(p *player) {
	m.Handle(p.number, proto.Strike{Skill: combat.Of(progress.EmberCenser).Signature})
	pass(m.Server, 0.3)
}

// The orb goes to the nearest hurt friend, whichever way the keeper looks, and
// touches no enemy. Those who are whole, down or behind a wall are not for it.
func TestHearthMendFindsTheNearestHurtFriend(t *testing.T) {
	t.Parallel()
	const heal = 12
	for name, c := range map[string]struct {
		set           func(m *menders)
		bob, cat, dan int // healed
		foe           bool
	}{
		"the nearest, behind her": {set: func(m *menders) { m.hurt(m.bob, 50); m.hurt(m.cat, 50); m.hurt(m.dan, 50) }, bob: heal},
		"the far one is hurt":     {set: func(m *menders) { m.stand(m.dan, -9, -9); m.hurt(m.dan, 50) }, dan: heal},
		"only what is missing":    {set: func(m *menders) { m.hurt(m.cat, 3) }, cat: 3},
		"nobody is hurt":          {set: func(m *menders) {}, foe: true},
		"she herself is hurt":     {set: func(m *menders) { m.hurt(m.ann, 50) }, foe: true},
		"the hurt one is down":    {set: func(m *menders) { m.hurt(m.bob, 50); m.bob.down = true }, foe: true},
		"too far":                 {set: func(m *menders) { m.stand(m.bob, -16.5, 0); m.hurt(m.bob, 50) }, foe: true},
		"in another world":        {set: func(m *menders) { m.hurt(m.bob, 50); m.bob.in = proto.Land }, foe: true},
		"a wall before the nearest": {set: func(m *menders) {
			m.hurt(m.bob, 50)
			m.stand(m.cat, 0, 6)
			m.hurt(m.cat, 50)
			m.wall(-2)
		}, cat: heal},
	} {
		m := fourMenders(t)
		c.set(m)
		hp := [3]int{m.bob.health, m.cat.health, m.dan.health}
		m.click(0) // toward the enemy, away from her friends
		pass(m.Server, 0.19)
		if len(m.shots) != 0 {
			t.Errorf("%s: the orb left before 200 ms", name)
		}
		pass(m.Server, 1)
		if got := [3]int{m.bob.health - hp[0], m.cat.health - hp[1], m.dan.health - hp[2]}; got != [3]int{c.bob, c.cat, c.dan} {
			t.Errorf("%s: healed %v, want %v", name, got, [3]int{c.bob, c.cat, c.dan})
		}
		if got := hurtBy(m.foe) > 0; got != c.foe {
			t.Errorf("%s: the enemy lost %d", name, hurtBy(m.foe))
		}
	}
}

// wall puts a wall along Z, so far along X from Ann, two blocks to each side.
func (m *menders) wall(x float64) {
	at := m.by(x, 0)
	for z := -1; z <= 1; z++ {
		for y := range 4 {
			m.blocksOf(m.ann.in).Set(int(math.Floor(at[0])), int(math.Floor(at[1]))+y, int(math.Floor(at[2]))+z, world.Brick)
		}
	}
}

// The orb reaches a friend who runs across it or away from it, and the games
// are told of its turns.
func TestHearthMendFollowsAFriendWhoRuns(t *testing.T) {
	t.Parallel()
	for name, way := range map[string][2]float64{"across": {0, 1}, "away": {-1, 0}} {
		m := fourMenders(t)
		at := [2]float64{-12, 0}
		m.stand(m.bob, at[0], at[1])
		m.hurt(m.bob, 50)
		m.click(0)
		pass(m.Server, 0.2)
		turned := 0
		for range 60 {
			at[0], at[1] = at[0]+way[0]*7/60, at[1]+way[1]*7/60
			m.stand(m.bob, at[0], at[1])
			pass(m.Server, 1.0/60)
		}
		for _, e := range events[proto.ShotTurned](m.Server, m.cat.number) {
			if turned++; e.How != proto.ShotHops || e.Thing != 0 || !(e.Range > 0) {
				t.Errorf("%s: turned by %+v", name, e)
			}
		}
		if lost(m.bob) != 38 {
			t.Errorf("%s: %d of his health is still gone", name, lost(m.bob))
		}
		if (turned > 0) != (name == "across") {
			t.Errorf("%s: told of %d turns", name, turned)
		}
	}
}

// A wall that comes between stops it.
func TestHearthMendStopsAtAWall(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	m.stand(m.bob, -12, 0)
	m.hurt(m.bob, 50)
	m.click(0)
	pass(m.Server, 0.22)
	m.wall(-8)
	pass(m.Server, 1)
	if lost(m.bob) != 50 || len(m.shots) != 0 {
		t.Errorf("he is healed to %d through a wall; %d shots fly", m.bob.health, len(m.shots))
	}
}

// With nobody hurt it goes for the enemy nearest the aim, up to a quarter turn
// off it, follows them, and hits for less than a sword.
func TestHearthMendGoesForTheEnemyNearTheAim(t *testing.T) {
	t.Parallel()
	for deg, hit := range map[float64]bool{0: true, -40: true, -85: true, -120: false} {
		m := fourMenders(t)
		m.click(deg * math.Pi / 180)
		pass(m.Server, 1)
		if got := hurtBy(m.foe) == combat.Of(progress.EmberCenser).Basic.Harm; got != hit {
			t.Errorf("aimed %v degrees off: the enemy lost %d", deg, hurtBy(m.foe))
		}
	}
}

// A roll before the orb leaves, or before the ring, stops it.
func TestARollStopsTheCensersMoves(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		skill  int
		after  float64
		healed bool
	}{{0, 0.15, false}, {0, 0.22, true}, {combat.Of(progress.EmberCenser).Signature, 0.2, false}, {combat.Of(progress.EmberCenser).Signature, 0.27, true}} {
		m := fourMenders(t)
		m.hurt(m.bob, 50)
		m.Handle(m.ann.number, proto.Strike{Skill: c.skill})
		pass(m.Server, c.after)
		m.Handle(m.ann.number, proto.Roll{})
		pass(m.Server, 1)
		if (lost(m.bob) < 50) != c.healed {
			t.Errorf("skill %d, a roll after %v s: %d of his health is gone", c.skill, c.after, lost(m.bob))
		}
	}
}

// Sanctuary Pulse is on key 1 of a keeper who never chose, with Ring of Embers
// on 2, and a chosen bar stays. It heals the keeper and the friends within 6
// blocks for a fifth, and harms nobody.
func TestSanctuaryPulseHealsAllRoundTheKeeper(t *testing.T) {
	t.Parallel()
	w := combat.Of(progress.EmberCenser)
	m := fourMenders(t)
	if bar := w.Bar(1, m.ann.char.Loadout[progress.EmberCenser]); bar[0] != w.Signature || bar[1] != 1 {
		t.Fatalf("a new keeper's bar is %v", bar)
	}
	if bar := w.Bar(progress.MaxLevel, w.Loadout([progress.BarSlots]int{1, 3, 2, 5})); bar != [progress.BarSlots]int{1, 3, 2, 5} {
		t.Errorf("a chosen bar became %v", bar)
	}
	m.stand(m.dan, 0, -(6 + physics.HalfWidth + 0.2))
	for _, p := range []*player{m.ann, m.bob, m.cat, m.dan} {
		m.hurt(p, 50)
	}
	m.Handle(m.ann.number, proto.Strike{Skill: w.Signature})
	pass(m.Server, 0.24)
	if lost(m.bob) != 50 {
		t.Error("healed before 250 ms")
	}
	pass(m.Server, 0.1)
	for name, c := range map[string]struct {
		p    *player
		lost int
	}{"Ann": {m.ann, 30}, "Bob": {m.bob, 30}, "Cat": {m.cat, 30}, "Dan, out of it": {m.dan, 50}} {
		if lost(c.p) != c.lost {
			t.Errorf("%s: %d is gone, want %d", name, lost(c.p), c.lost)
		}
	}
	if hurtBy(m.foe) != 0 {
		t.Errorf("the enemy lost %d", hurtBy(m.foe))
	}
	if healed := events[proto.Mended](m.Server, m.dan.number); len(healed) != 3 {
		t.Errorf("Dan is told of %+v", healed)
	}
}

// In the sparring ring a Pulse halves what a friend who is down still waits.
// A second one in the same fall, of the same or another keeper, does nothing
// more; the next fall may be shortened again.
func TestAPulseHalvesADownTimeOnce(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	m.cat.char.Hand = progress.EmberCenser
	m.cat.char.Weapons[progress.EmberCenser].Unlocked = true
	for fall := range 2 {
		m.knockDown(m.bob, m.now)
		m.Events(m.dan.number)
		m.Handle(m.ann.number, proto.Strike{Skill: combat.Of(progress.EmberCenser).Signature})
		pass(m.Server, 0.24)
		was := m.bob.upAt - m.now
		pass(m.Server, 0.02)
		left := m.bob.upAt - m.now
		if want := was / 2; math.Abs(left-want) > 0.03 || left < 0.5 {
			t.Fatalf("fall %d: %v s left of %v", fall, left, was)
		}
		if told := events[proto.Downed](m.Server, m.dan.number); len(told) != 1 || told[0].UpAt != m.bob.upAt {
			t.Errorf("fall %d: Dan is told %+v", fall, told)
		}
		up := m.bob.upAt
		m.Handle(m.cat.number, proto.Strike{Skill: combat.Of(progress.EmberCenser).Signature})
		pass(m.Server, 0.3)
		if m.bob.upAt != up {
			t.Errorf("fall %d: a second Pulse left %v s", fall, m.bob.upAt-m.now)
		}
		pass(m.Server, up-m.now+0.1)
		if m.bob.down {
			t.Errorf("fall %d: he is still down", fall)
		}
	}
}

// On the open land it halves the time of a friend's Hearth-Bubble, which opens
// then by the same rules, and only once for a fall.
func TestAPulseHalvesABubble(t *testing.T) {
	t.Parallel()
	s, pk, cs := bubbleSite(t, "Ann", "Bob")
	stepTo(s, cs[0], offEdge(s, pk, -1))
	stepTo(s, cs[1], offEdge(s, pk, 3))
	pass(s, 0.05)
	bob, ann := s.at(cs[1].who), s.at(cs[0].who)
	s.knockDown(ann, s.now)
	pass(s, 2)
	b := blow{skill: combat.Of(progress.EmberCenser).Pick(combat.Of(progress.EmberCenser).Signature)}
	was := ann.bubbleUntil - s.now
	s.Events(bob.number)
	s.sanctuaryPulse(bob, b)
	if left := ann.bubbleUntil - s.now; math.Abs(left-was/2) > 1e-9 || was < 9 {
		t.Errorf("%v s left of %v", left, was)
	}
	if told := events[proto.Downed](s, bob.number); len(told) != 1 || told[0].UpAt != ann.bubbleUntil {
		t.Errorf("Bob is told %+v", told)
	}
	up := ann.bubbleUntil
	s.sanctuaryPulse(bob, b)
	pass(s, up-s.now-0.1)
	if ann.bubbleUntil != up || !ann.down {
		t.Errorf("a second Pulse moved it to %v from %v, down %v", ann.bubbleUntil, up, ann.down)
	}
	pass(s, 0.2)
	if ann.down {
		t.Error("the bubble is still shut")
	}
}

// In a dungeon a keeper who is down has no time to wait, but needs a friend's
// help: a Pulse gives half of what is left of it, once.
func TestAPulseHelpsHalfwayInADungeon(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	m.bob.down, m.bob.downAt, m.bob.upAt, m.bob.revive = true, m.now, 0, 0.2
	for range 2 {
		m.waitsLess(m.bob, 0.5)
		if math.Abs(m.bob.revive-0.6) > 1e-9 {
			t.Errorf("he is %v of the way up, want 0.6", m.bob.revive)
		}
	}
	if told := events[proto.Revive](m.Server, m.cat.number); len(told) != 1 || told[0].Share != m.bob.revive {
		t.Errorf("Cat is told %+v", told)
	}
}

func TestHearthMendKeepsItsChosenFriend(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	m.stand(m.bob, -12, 0)
	m.hurt(m.bob, 50)
	m.stand(m.cat, -6, 0)
	m.click(0)
	pass(m.Server, 0.25)
	m.hurt(m.cat, 50) // hurt after launch, in the orb's path
	pass(m.Server, 1)
	if lost(m.bob) != 38 || lost(m.cat) != 50 {
		t.Fatalf("Bob missing %d, Cat missing %d", lost(m.bob), lost(m.cat))
	}
}

func TestHearthMendPrefersCloserAimOverGrazingHit(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	m.foe.pos = m.by(2, 1)
	aligned := m.other(0, 10, -2)
	m.click(0)
	pass(m.Server, 1)
	if hurtBy(aligned) == 0 {
		t.Fatalf("better aligned enemy missed, grazing enemy lost %d", hurtBy(m.foe))
	}
}

func TestHearthMendCannotReachAroundBrickCorner(t *testing.T) {
	t.Parallel()
	m := fourMenders(t)
	at := chest(m.by(-6, 1))
	m.blocksOf(m.ann.in).Set(int(math.Floor(at[0])), int(math.Floor(at[1])), int(math.Floor(at[2])), world.Brick)
	m.stand(m.bob, -6.6, 1.0)
	m.hurt(m.bob, 50)
	m.click(0)
	pass(m.Server, 0.21)
	if len(m.shots) != 1 || !m.shots[0].said.Mends {
		t.Fatal("no healing orb launched")
	}
	m.stand(m.bob, -6.6, 1.16)
	if m.clear(m.ann.in, m.shots[0].pos, chest(m.bob.pos)) {
		t.Fatalf("friend still in sight from %v to %v past %v", m.shots[0].pos, chest(m.bob.pos), at)
	}
	pass(m.Server, 1)
	if lost(m.bob) != 50 {
		t.Fatal("orb healed across the corner")
	}
}
