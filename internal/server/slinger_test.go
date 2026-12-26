package server

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// slingerDid lets time pass, and gives what he did in turn: the numbers of
// his attacks, and of his moods as they start, below 0.
func slingerDid(s *Server, who int, foe *thing, seconds float64, each func()) (did []int) {
	for end := s.now + seconds; s.now < end; {
		s.players[who-1].health, foe.health = 1e6, 1e6
		if each != nil {
			each()
		}
		s.Tick(0.05)
		for _, e := range s.Events(who) {
			switch e := e.(type) {
			case proto.WindUp:
				if e.ID == foe.id {
					did = append(did, e.Attack)
				}
			case proto.Status:
				if e.Thing == foe.id && e.Until > s.now {
					did = append(did, -e.What)
				}
			}
		}
	}
	return did
}

func slingerAt(t *testing.T, away float64) (*Server, int, *player, *thing) {
	t.Helper()
	s, who, foe := bogFoe(t, proto.AcornSlinger, away)
	foe.since = s.now - sparCue
	return s, who, s.players[who-1], foe
}

// He has three acorns. After the third he finds none, runs and digs, and
// has three again.
func TestTheSlingerRunsOutOfAcorns(t *testing.T) {
	t.Parallel()
	s, who, p, foe := slingerAt(t, 5)
	p.safeUntil = 1e9 // nobody is hit, so he does not gloat
	foe.brain.tricked = map[*creature.Attack]float64{creature.AcornBomb: 1e9, creature.AcornBazooka: 1e9}
	got := slingerDid(s, who, foe, 32, nil)
	lob := proto.AcornLob
	want := []int{lob, lob, lob, -proto.StatusEmpty, -proto.StatusPanics, -proto.StatusDigs, lob, lob, lob, -proto.StatusEmpty}
	if len(got) < len(want) || !slices.Equal(got[:len(want)], want) {
		t.Errorf("he did %v; want %v", got, want)
	}
}

// He gloats when he hits, once for a hit, and not when he misses. It costs
// him nothing: his next shot waited longer than that.
func TestTheSlingerGloats(t *testing.T) {
	t.Parallel()
	s, who, _, foe := slingerAt(t, 5)
	got := slingerDid(s, who, foe, 6, nil)
	if want := []int{proto.AcornLob, -proto.StatusGloats, proto.AcornLob}; len(got) < 3 || !slices.Equal(got[:3], want) {
		t.Errorf("he did %v; want %v", got, want)
	}
}

// He bolts from a keeper who comes near, twice, and is then puffed out.
func TestTheSlingerBoltsTwiceAndTires(t *testing.T) {
	t.Parallel()
	s, who, p, foe := slingerAt(t, 5)
	p.safeUntil = 1e9
	var bolts, puffs, far int
	was := foe.pos
	chase := func() { // the keeper stays right behind him, off the sand's edge
		p.pos = [3]float64{foe.pos[0] + 1.5, foe.pos[1], foe.pos[2]}
		p.prev = p.pos
		if foe.brain.mood != nil && foe.brain.mood.what == proto.StatusPuffed && foe.pos != was {
			far++
		}
		was = foe.pos
	}
	for _, d := range slingerDid(s, who, foe, 12, chase) {
		switch d {
		case -proto.StatusPanics:
			bolts++
		case -proto.StatusPuffed:
			if puffs++; puffs == 1 && bolts != 2 {
				t.Errorf("he bolted %d times before he was puffed out, want 2", bolts)
			}
		}
	}
	if puffs == 0 {
		t.Error("he was never puffed out")
	}
	if far > 1 {
		t.Errorf("he moved in %d ticks while he was puffed out", far)
	}
}

// Crowded once he is rested, he scatters his acorns.
func TestTheSlingerScattersWhenCrowded(t *testing.T) {
	t.Parallel()
	s, who, p, foe := slingerAt(t, 5)
	p.safeUntil = 1e9
	got := slingerDid(s, who, foe, 30, func() {
		p.pos = [3]float64{foe.pos[0] + 1.5, foe.pos[1], foe.pos[2]}
		p.prev = p.pos
	})
	if !slices.Contains(got, proto.AcornScatter) {
		t.Errorf("chased for half a minute he did %v, and never scattered", got)
	}
}

// A blow or a shield as the acorn comes sends it back: the keeper is not
// hurt, and he is, and sees stars. Too early, too late or facing away does
// not.
func TestAnAcornIsBattedBack(t *testing.T) {
	t.Parallel()
	some, _, _, _ := slingerAt(t, 5)
	swing := some.weaponOf(progress.SwordShield).Blow(0, 0, fluidity.Tuned())
	arrow := some.weaponOf(progress.Bow).Blow(0, 0, fluidity.Tuned())
	for _, c := range []struct {
		name string
		set  func(p *player, hit float64)
		bats bool
	}{
		{"nothing", func(*player, float64) {}, false},
		{"a swing just before", func(p *player, hit float64) { p.swungAt = hit - 0.1 }, true},
		{"a swing long before", func(p *player, hit float64) { p.swungAt = hit - 0.4 }, false},
		{"a swing on its way", func(p *player, hit float64) { p.blows = []blow{{skill: swing, lands: hit + 0.15}} }, true},
		{"a swing that comes too late", func(p *player, hit float64) { p.blows = []blow{{skill: swing, lands: hit + 0.5}} }, false},
		{"an arrow", func(p *player, hit float64) {
			p.blows = []blow{{skill: arrow, lands: hit + 0.15}}
		}, false},
		{"a shield", func(p *player, hit float64) {
			p.guard, p.guardFrom, p.guardUntil = &combat.Guard{Share: 0.3, Arc: 2, Seconds: 2}, hit-1, hit+1
		}, true},
		{"a swing the other way", func(p *player, hit float64) { p.swungAt = hit - 0.1; p.yaw = 0 }, false},
	} {
		s, who, foe, w := bogStart(t, proto.AcornSlinger, creature.AcornLob, 5)
		p := s.players[who-1]
		p.yaw = math.Pi // towards him
		hit := w.Start + w.WindUp
		c.set(p, hit)
		was, his := p.health, foe.health
		var stars, sent bool
		for s.now < hit+0.6 {
			s.Tick(0.05)
			for _, e := range s.Events(who) {
				switch e := e.(type) {
				case proto.Status:
					stars = stars || e.Thing == foe.id && e.What == proto.StatusDazed
				case proto.LobStopped:
					sent = sent || e.Back && e.By == who
				}
			}
		}
		if hurt := p.health < was; hurt == c.bats || stars != c.bats || sent != c.bats || (foe.health < his) != c.bats {
			t.Errorf("%s: keeper hurt %v, sent back %v, stars %v, health %d of %d", c.name, hurt, sent, stars, foe.health, his)
		}
	}
}

// An acorn that is batted by the one in front does not hit who is behind,
// and his own acorn can beat him.
func TestABattedAcornCanBeatHim(t *testing.T) {
	t.Parallel()
	s, who, foe, w := bogStart(t, proto.AcornSlinger, creature.AcornLob, 5)
	p := s.players[who-1]
	p.yaw, p.swungAt, foe.health = math.Pi, w.Start+w.WindUp-0.05, 1
	for range 40 {
		s.Tick(0.05)
	}
	if slices.Contains(s.things, foe) {
		t.Error("he is still there")
	}
}

// meadowPack is a keeper in a pack of the meadow, with a slinger of it and
// a Sproutling, and the others gone.
func meadowPack(t *testing.T) (*Server, *client, *pocket, *thing, *thing) {
	t.Helper()
	s := apartZones(t, 1, encounter.Pocket)
	ann := join(t, s, "Ann")
	var pk *pocket
	for _, o := range s.packs.pockets {
		if o.zone.tune.Zone == meadowID {
			pk = o
		}
	}
	approach(t, s, ann, pk)
	var foe, sprout *thing
	for _, sl := range pk.slots {
		switch o := sl.thing; {
		case o == nil:
		case foe == nil && o.kind == proto.AcornSlinger:
			foe = o
		case sprout == nil && o.kind == proto.MeadowSproutling:
			sprout = o
		default:
			s.defeat(o, s.now)
		}
	}
	if foe == nil || sprout == nil {
		t.Fatal("the pack has no slinger and Sproutling")
	}
	s.at(ann.who).loadsUntil = 0
	stepTo(s, ann, [3]float64{foe.pos[0] + 5, foe.pos[1], foe.pos[2]})
	pass(s, sparCue+0.2)
	return s, ann, pk, foe, sprout
}

// With a Sproutling about he gets behind it.
func TestTheSlingerHidesBehindASproutling(t *testing.T) {
	t.Parallel()
	s, who, p, foe := slingerAt(t, 6)
	front := *foe
	front.id, front.kind, front.brain = foe.id+1000, proto.MeadowSproutling, &brain{ready: 1e9, turn: 1}
	front.pos = [3]float64{proto.SparX + 3.5, foe.pos[1], proto.SparZ + 1.5}
	s.things, foe.run.foes = append(s.things, &front), append(foe.run.foes, &front)
	p.safeUntil = 1e9
	at := front.pos
	slingerDid(s, who, foe, 5, func() { front.pos = at; foe.brain.ready = s.now + 1 })
	d, stand := flat(at, p.pos), flat(foe.pos, p.pos)
	ax, az := (at[0]-p.pos[0])/d, (at[2]-p.pos[2])/d
	along := (foe.pos[0]-p.pos[0])*ax + (foe.pos[2]-p.pos[2])*az
	if off := math.Sqrt(max(0, stand*stand-along*along)); off > 0.7 || along < d+0.8 {
		t.Errorf("he is %.2f off the line behind it, %.2f along it with the Sproutling at %.2f", off, along, d)
	}
}

// The last of his pack runs for it. Caught, he drops for sure; left, he is
// gone with nothing for anyone, and the site is cleared.
func TestTheLastSlingerRunsForIt(t *testing.T) {
	t.Parallel()
	for _, caught := range []bool{true, false} {
		s, ann, pk, foe, sprout := meadowPack(t)
		p := s.at(ann.who)
		p.health = 1e6
		if foe.brain.mood == nil || !foe.brain.mood.pack || foe.brain.mood.last {
			t.Fatalf("in company his mood is %+v", foe.brain.mood)
		}
		for foe.brain.attack != nil || foe.brain.mood.what != 0 {
			s.Tick(0.05)
		}
		s.defeat(sprout, s.now)
		pass(s, 0.1)
		if k := foe.brain.mood; !k.last || k.what != proto.StatusPanics {
			t.Fatalf("alone his mood is %+v", k)
		}
		if caught {
			kit := fmt.Sprint(p.kit)
			s.defeat(foe, s.now)
			if fmt.Sprint(p.kit) == kit && len(p.drops) == 0 {
				t.Error("caught, he dropped nothing")
			}
		} else {
			drops, xp := len(p.drops), p.packXP[pk]
			pass(s, fleeFor+0.5)
			if slices.Contains(s.things, foe) || len(p.drops) != drops || p.packXP[pk] > xp {
				t.Errorf("he is still here: %v; drops %d, were %d", slices.Contains(s.things, foe), len(p.drops), drops)
			}
		}
		if !pk.cleared {
			t.Errorf("caught %v: the site is not cleared", caught)
		}
		pass(s, 1)
	}
}

// Whoever comes while he digs is told so, and one made whole again has
// three acorns.
func TestTheSlingersMoodIsToldAndForgotten(t *testing.T) {
	t.Parallel()
	s, _, _, foe := slingerAt(t, 5)
	foe.brain.moodOf(slinger).acorns = 0
	s.feels(foe, proto.StatusDigs, s.now, digFor)
	if !slices.ContainsFunc(s.thingStates(foe), func(e proto.Event) bool {
		m, ok := e.(proto.Status)
		return ok && m.What == proto.StatusDigs && m.Until == s.now+digFor
	}) {
		t.Error("one who comes now is not told that he digs")
	}
	s.calmed(foe)
	if k := foe.brain.moodOf(slinger); k.acorns != 3 || k.what != 0 {
		t.Errorf("made whole his mood is %+v", k)
	}
}

// Each mood lasts as long as the clip a game plays for it.
func TestTheSlingersMoodsLastAsTheirClips(t *testing.T) {
	t.Parallel()
	k := creature.Named("acorn_slinger")
	for name, long := range map[string]float64{"cheeky": gloatFor, "empty": emptyFor, "dig": digFor, "puffed": puffFor, "dazed": dazeFor, "spots": spotFor, "boast": boastFor} {
		if c := k.Clips[name]; c == nil || math.Abs(c.Length()-long) > 0.01 {
			t.Errorf("%s does not last %v s", name, long)
		}
	}
}

func TestSlingerLateTickBatWindow(t *testing.T) {
	t.Parallel()
	s, who, foe, w := bogStart(t, proto.AcornSlinger, creature.AcornLob, 5)
	p := s.at(who)
	p.yaw = math.Pi
	hit := w.Start + w.WindUp
	pass(s, hit-s.now-0.1)
	p.blows = []blow{{skill: s.weaponOf(progress.SwordShield).Blow(0, 0, fluidity.Tuned()), lands: hit + 0.3, yaw: math.Pi}}
	before := p.health
	s.Tick(0.5)
	if p.health >= before || !foe.brain.landed {
		t.Fatal("a swing 0.3 s after impact batted the acorn")
	}
}

func TestSlingerEscapeWhileAsleep(t *testing.T) {
	t.Parallel()
	s, _, pk, foe, sprout := meadowPack(t)
	s.defeat(sprout, s.now)
	k := foe.brain.mood
	k.last, k.why = true, runFlees
	s.feels(foe, proto.StatusPanics, s.now, fleeFor)
	pass(s, fleeFor-0.1)
	foe.parts.sleepFrom, foe.parts.sleepUntil = s.now, s.now+2
	s.Tick(0.2)
	if s.has(foe) || !pk.cleared {
		t.Fatal("sleep extended the escape past its deadline")
	}
}

func TestSlingerLateWatcherSeesAttack(t *testing.T) {
	t.Parallel()
	s, _, foe, w := bogStart(t, proto.AcornSlinger, creature.AcornLob, 5)
	s.Tick(0.1)
	if !slices.Contains(s.thingStates(foe), proto.Event(w)) {
		t.Fatal("missing original wind-up for late watcher")
	}
}

func TestSlingerOpenMoodEvents(t *testing.T) {
	t.Parallel()
	s, who, _, foe := slingerAt(t, 5)
	foe.brain.moodOf(slinger)
	s.feels(foe, proto.StatusDigs, s.now, digFor)
	open := proto.Opened{ID: foe.id, At: s.now, Until: s.now + digFor}
	s.Tick(0.2)
	if !slices.Contains(s.thingStates(foe), proto.Event(open)) {
		t.Error("late watcher missed opening")
	}
	s.calmed(foe)
	if !slices.Contains(s.Events(who), proto.Event(proto.Closed{ID: foe.id, At: s.now})) {
		t.Error("stars stayed after reset")
	}
}

func TestSlingerCannotBatFromHome(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, _ := meadowPack(t)
	p := s.at(ann.who)
	s.windUp(foe, creature.AcornLob, p)
	p.yaw, p.swungAt = math.Pi, foe.brain.hitAt()
	p.prev = p.pos
	if s.batted(foe, p.swungAt) != p {
		t.Fatal("expected a bat before stepping home")
	}
	pk.home = func(pos [3]float64) bool { return pos == p.pos }
	if s.batted(foe, p.swungAt) != nil {
		t.Error("a keeper safe at home batted the acorn")
	}
}

func TestSlingerLosesCompanyBeforeFirstTurn(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, sprout := meadowPack(t)
	// A fresh fight can lose its other creature to a blow before thinkRun.
	s.pocketWhole(pk, 1, true)
	s.defeat(sprout, s.now)
	s.at(ann.who).health = 1e6
	pass(s, 6)
	if k := foe.brain.mood; k == nil || !k.last {
		t.Errorf("the last slinger never fled: %+v", k)
	}
}

// Behind a friend who stands close to his target he goes back until he is
// far enough, and does not stop just short of it.
func TestTheSlingerHidesFarEnough(t *testing.T) {
	t.Parallel()
	s, ann, _, foe, sprout := meadowPack(t)
	p := s.at(ann.who)
	sprout.pos = [3]float64{p.pos[0] + 3, foe.pos[1], p.pos[2]}
	foe.pos = [3]float64{p.pos[0] + slinger.back - 0.2, foe.pos[1], p.pos[2]}
	if _, _, far, ok := s.hides(foe, slinger, p); !ok || math.Abs(far-0.2) > 1e-6 {
		t.Errorf("he goes %v back, %v; want 0.2", far, ok)
	}
}

// From afar he fires his bazooka, and nearer he throws his giant acorn: never
// first, never two in a row, and each only after its wait.
func TestTheSlingerDoesHisTricks(t *testing.T) {
	t.Parallel()
	for away, want := range map[float64]int{7: proto.AcornBomb, 12: proto.AcornBazooka} {
		s, who, p, foe := slingerAt(t, away)
		p.safeUntil = 1e9
		var last, tricks int
		at := -1e9
		for end := s.now + 45; s.now < end; {
			p.pos = [3]float64{foe.pos[0] - away, foe.pos[1], foe.pos[2]}
			p.prev = p.pos
			for _, a := range slingerDid(s, who, foe, 0.05, nil) {
				if a <= 0 {
					continue
				}
				if a == proto.AcornBomb || a == proto.AcornBazooka {
					if last != proto.AcornLob {
						t.Errorf("from %v: %d came after %d", away, a, last)
					}
					if s.now-at < 10 && a == want {
						t.Errorf("from %v: again after %.1f s", away, s.now-at)
					}
					if a == want {
						at = s.now
						tricks++
					}
				}
				last = a
			}
		}
		if tricks < 2 {
			t.Errorf("from %v he did %d of trick %d in 45 s", away, tricks, want)
		}
	}
}

// The giant acorn hurts who stays, and goes back to him from who hits it as
// it lies there, but not from who hits too early, too far off or facing away.
func TestTheGiantAcornGoesBack(t *testing.T) {
	t.Parallel()
	a := creature.AcornBomb
	for _, c := range []struct {
		name     string
		at, away float64
		faces    float64
		back     bool
	}{
		{"nothing", -1, 0, math.Pi, false},
		{"a swing as it lies", a.Lands + 0.6, 1.5, math.Pi, true},
		{"a swing before it lands", a.Lands - 0.5, 1.5, math.Pi, false},
		{"a swing from too far", a.Lands + 0.6, 4, math.Pi, false},
		{"a swing the other way", a.Lands + 0.6, 1.5, 0, false},
	} {
		s, who, foe, w := bogStart(t, proto.AcornSlinger, a, 8)
		p := s.players[who-1]
		foe.health, foe.most = 500, 500
		p.pos[0] += c.away
		p.prev, p.yaw = p.pos, c.faces
		was := p.health
		var sent, stars bool
		for s.now < w.Start+w.WindUp+0.3 {
			if c.at > 0 && s.now >= w.Start+c.at && p.swungAt == 0 {
				p.swungAt = s.now
			}
			s.Tick(0.05)
			for _, e := range s.Events(who) {
				switch e := e.(type) {
				case proto.LobStopped:
					sent = sent || e.Back
				case proto.Status:
					stars = stars || e.What == proto.StatusDazed
				}
			}
		}
		near := c.away < a.Radius
		if sent != c.back || stars != c.back || (foe.health < 500) != c.back || (p.health < was) != (near && !c.back) {
			t.Errorf("%s: sent back %v, stars %v, his health %d, keeper %d of %d", c.name, sent, stars, foe.health, p.health, was)
		}
	}
}

// Hit as he gets a trick ready, he drops it at his own feet.
func TestTheSlingerFumbles(t *testing.T) {
	t.Parallel()
	for _, a := range []*creature.Attack{creature.AcornBomb, creature.AcornBazooka} {
		for after, drops := range map[float64]bool{0.2: false, 1: true} {
			s, who, foe, w := bogStart(t, proto.AcornSlinger, a, 10)
			p := s.players[who-1]
			foe.health, foe.most = 500, 500
			for s.now < w.Start+after {
				s.Tick(0.05)
			}
			s.hurtBy(p, foe, 1, s.now, proto.CauseBlow)
			for end := s.now + 0.6; s.now < end; {
				s.Tick(0.05)
			}
			if got := foe.health < 499-5; got != drops {
				t.Errorf("%s, hit after %v s: health %d", a.Name, after, foe.health)
			}
		}
	}
}

// The rocket comes later to who is farther off; who has stepped aside by then
// has dodged it.
func TestTheRocketTakesItsTime(t *testing.T) {
	t.Parallel()
	a := creature.AcornBazooka
	for _, steps := range []bool{false, true} {
		s, who, _, w := bogStart(t, proto.AcornSlinger, a, 15)
		p := s.players[who-1]
		was, hurt := p.health, 0.0
		for s.now < w.Start+a.WindUp+1 {
			if steps && s.now > w.Start+a.WindUp+0.1 {
				p.pos[2] += 0.7
			}
			p.prev = p.pos
			s.Tick(0.05)
			if p.health < was && hurt == 0 {
				hurt = s.now - w.Start - a.WindUp
			}
		}
		if steps && (hurt != 0 || p.dodges != 1) || !steps && (hurt < 0.45 || hurt > 0.6) {
			t.Errorf("stepped aside %v: hurt after %.2f s, %d dodges", steps, hurt, p.dodges)
		}
	}
}

// He freezes as he sees a keeper, and his pack comes only at his squeal.
func TestTheSlingerSeesAKeeper(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, sprout := meadowPack(t)
	s.at(ann.who).safeUntil = 1e9
	for foe.brain.attack != nil || sprout.brain.attack != nil || foe.brain.mood.what != 0 {
		s.Tick(0.05)
	}
	forget(s, pk)
	foe.brain.ready = s.now
	s.pocketFight(pk)
	k := foe.brain.mood
	if !pk.roused || k.what != proto.StatusSpots || k.until != s.now+spotFor || pk.hush != s.now+squealAt {
		t.Fatalf("roused %v, his mood %+v, hush %v at %v", pk.roused, k, pk.hush, s.now)
	}
	at := sprout.pos
	stepTo(s, ann, [3]float64{sprout.pos[0] + 6, sprout.pos[1], sprout.pos[2]})
	pass(s, squealAt-0.15)
	if sprout.pos != at || sprout.brain.attack != nil {
		t.Error("the Sproutling did not wait for his squeal")
	}
	pass(s, 1)
	if sprout.pos == at && sprout.brain.attack == nil {
		t.Error("the Sproutling did not come at his squeal")
	}
	// A blow wakes them at once.
	pk.hush = s.now + squealAt
	s.alarm(s.at(ann.who), foe)
	if pk.hush > s.now {
		t.Error("they wait though one of them was hurt")
	}
}

// One who got away comes back with a grudge: whoever comes is told, he
// boasts, and caught he drops more, once.
func TestTheOneThatGotAway(t *testing.T) {
	t.Parallel()
	s, ann, pk, foe, sprout := meadowPack(t)
	p := s.at(ann.who)
	p.health = 1e6
	for foe.brain.attack != nil || foe.brain.mood.what != 0 {
		s.Tick(0.05)
	}
	s.defeat(sprout, s.now)
	pass(s, fleeFor+0.5)
	if !pk.cleared || !pk.grudge {
		t.Fatalf("cleared %v, grudge %v after he got away", pk.cleared, pk.grudge)
	}
	s.pocketEmpty(pk)
	approach(t, s, ann, pk)
	foe = nil
	for _, sl := range pk.slots {
		if sl.thing != nil && sl.thing.kind == proto.AcornSlinger {
			foe = sl.thing
		}
	}
	if foe == nil || !foe.grudge() {
		t.Fatal("he did not come back with a grudge")
	}
	told := slices.ContainsFunc(s.thingStates(foe), func(e proto.Event) bool {
		st, ok := e.(proto.Status)
		return ok && st.What == proto.StatusGrudge && st.Amount == 1
	})
	if !told {
		t.Error("one who comes late is not told of his grudge")
	}
	pk.roused, foe.brain.attack, foe.brain.mood = true, nil, nil
	s.spotted(pk.things())
	if k := foe.brain.mood; k == nil || k.what != proto.StatusBoasts {
		t.Errorf("his mood is %+v", k)
	}
	s.at(ann.who).loadsUntil = 0
	stepTo(s, ann, [3]float64{foe.pos[0] + 5, foe.pos[1], foe.pos[2]})
	s.Tick(0.05)
	kit := fmt.Sprint(p.kit)
	s.defeat(foe, s.now)
	if pk.grudge || foe.loot != gear.FromStrongEnemy || fmt.Sprint(p.kit) == kit && len(p.drops) == 0 {
		t.Errorf("grudge %v, loot %v, %d drops", pk.grudge, foe.loot, len(p.drops))
	}
}

// Of two slingers at a site only one is the one that got away, and the
// journal knows him from one that was beaten.
func TestOnlyOneHasTheGrudge(t *testing.T) {
	t.Parallel()
	a, b := &wardSlot{kind: proto.AcornSlinger, den: &den{}}, &wardSlot{kind: proto.AcornSlinger, den: &den{}}
	pk := &pocket{grudge: true, slots: []*wardSlot{{kind: proto.MeadowSproutling, den: &den{}}, a, b}}
	pk.bears()
	pk.bears() // it slept and woke
	if !a.den.grudge || b.den.grudge || pk.slots[0].den.grudge {
		t.Errorf("grudges %v, %v, %v", pk.slots[0].den.grudge, a.den.grudge, b.den.grudge)
	}
	m := &melee{foes: map[*thing]*meleeFoe{{}: {beaten: true}}, keepers: map[*player]*meleeKeeper{}}
	if !m.won() || m.away() {
		t.Error("a fight with all beaten is not won")
	}
	m.takes(&melee{foes: map[*thing]*meleeFoe{{}: {slipped: true, left: 5}}})
	if !m.won() || !m.away() {
		t.Error("a fight that takes in one with an escape forgets it")
	}
}

// Where no enemy throws he throws no giant acorn either.
func TestNoGiantAcornWhereNothingIsThrown(t *testing.T) {
	t.Parallel()
	for _, hushed := range []bool{true, false} {
		s, who, p, foe := slingerAt(t, 7)
		p.safeUntil = 1e9
		foe.brain.attacked, foe.brain.ready = true, 0
		foe.brain.tricked = map[*creature.Attack]float64{creature.AcornBazooka: 1e9}
		if hushed {
			s.spots = append(s.spots, &spot{by: p, in: foe.in, at: foe.pos, from: 0, until: 1e9,
				skill: &combat.Skill{Spot: &combat.Spot{Radius: 30, NoThrow: true, Every: 1}}})
		}
		did := slingerDid(s, who, foe, 1.5, nil)
		if slices.Contains(did, proto.AcornBomb) == hushed {
			t.Errorf("hushed %v: he did %v", hushed, did)
		}
	}
}

// A rocket that a wall stops is an attack of his too, that hit nobody.
func TestTheJournalCountsAStoppedRocket(t *testing.T) {
	t.Parallel()
	for _, wall := range []bool{true, false} {
		s, who, foe, w := bogStart(t, proto.AcornSlinger, creature.AcornBazooka, 12)
		p := s.players[who-1]
		s.KeepJournal(nil)
		foe.health, foe.most = 500, 500
		s.hurt(p, foe, 1, s.now)
		if wall {
			at := foe.pos
			at[0] = (at[0] + p.pos[0]) / 2
			at[2] = (at[2] + p.pos[2]) / 2
			s.parts.solids = append(s.parts.solids, &solid{in: foe.in, by: p, area: combat.Area{Form: combat.Circle, At: at, Radius: 1}, height: 2, until: 1e9})
		}
		for s.now < w.Start+creature.AcornBazooka.WindUp+1 {
			p.prev = p.pos
			s.Tick(0.05)
		}
		landed := 1
		if wall {
			landed = 0
		}
		if c := s.diary.fights[0].foes[foe]; c.attacks != 1 || c.landed != landed {
			t.Errorf("wall %v: %d attacks, %d landed", wall, c.attacks, c.landed)
		}
	}
}
