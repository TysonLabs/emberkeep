package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Heroic challenges and the best times (#635). A keeper turns a boss's
// challenge on or off at its banner (Land.Banners), for the boss of one site.
// The mode of a fight is what the banner says as the fight begins, and
// nothing changes it until the boss is beaten or whole again. A win turns the
// banner off, and so does nobody being near, so that nobody meets a Heroic
// boss that somebody else left. What is on is not saved.
//
// Every fight with a boss of world/heroic.json is timed, from the first harm a
// keeper does to it to the harm that beats it. The fastest of each way is in
// the save.

const (
	bannerNear = 5.0 // so near to a banner, in blocks, one may turn it
	bannerHigh = 4.0 // and no further over or under it
	bannerRest = 0.5 // seconds until it may be turned again
)

// challenge is a site's part in it.
type challenge struct {
	on     bool    // what the banner says, for the next fight
	turned float64 // when it was last turned
	near   float64 // when a keeper was last near, while it is on

	// Of the fight under way: whether there is one and it is Heroic, who was counted in it
	// and who was where the boss fights, by number, and when the first and
	// the latest harm was done to the boss.
	begun       bool
	heroic      bool
	came, stood []int
	hit         bool
	from, to    float64
}

// bannerAt gives the banner's site of a boss, and where the banner is.
func (s *Server) bannerAt(boss string) (pk *pocket, at [3]float64) {
	if s.packs == nil {
		return nil, at
	}
	for _, b := range s.land.Banners() {
		if b.Boss != boss {
			continue
		}
		if i := slices.IndexFunc(s.packs.pockets, func(pk *pocket) bool { return pk.ID == b.Site }); i >= 0 {
			return s.packs.pockets[i], b.Pos
		}
	}
	return nil, at
}

// heroicAct turns a boss's banner for a keeper who stands at it. In a fight
// with that boss it stays as it is, and the keeper alone is told how it is.
func (s *Server) heroicAct(p *player, r proto.HeroicAct) {
	pk, at := s.bannerAt(r.Boss)
	if pk == nil || p.in != proto.Land || p.down || !(flat(p.pos, at) <= bannerNear && math.Abs(p.pos[1]-at[1]) <= bannerHigh) {
		return
	}
	c := &pk.challenge
	switch {
	case c.on == r.On || c.turned > 0 && s.now < c.turned+bannerRest:
	case c.begun && !pk.cleared:
		p.out = append(p.out, proto.Heroic{Boss: r.Boss, On: c.on, From: s.now})
	default:
		c.turned = s.now
		s.turnBanner(pk, r.Boss, r.On, p.number)
	}
}

// turnBanner turns a banner and tells everyone. who is 0 when it turns itself.
func (s *Server) turnBanner(pk *pocket, boss string, on bool, who int) {
	pk.challenge.on, pk.challenge.near = on, s.now
	s.tellEveryone(proto.Heroic{Boss: boss, On: on, Who: who, From: s.now})
}

// bannerOff turns off the banner of a site, if it has one that is on.
func (s *Server) bannerOff(pk *pocket) {
	if !pk.challenge.on {
		return
	}
	for _, b := range s.land.Banners() {
		if b.Site == pk.ID {
			s.turnBanner(pk, b.Boss, false, 0)
		}
	}
}

// heroicTick turns off the banners that nobody has been near for as long as it
// takes the site to sleep.
func (s *Server) heroicTick() {
	if s.packs == nil {
		return
	}
	for _, pk := range s.packs.pockets {
		c, tune := &pk.challenge, pk.zone.tune
		if !c.on {
			continue
		}
		for _, b := range s.land.Banners() {
			if b.Site == pk.ID && slices.ContainsFunc(s.players, func(p *player) bool {
				return p.here && p.in == proto.Land && min(pk.away(p.pos), flat(p.pos, b.Pos)) <= tune.WakeReach
			}) {
				c.near = s.now
			}
		}
		if s.now >= c.near+tune.SleepAfter {
			s.bannerOff(pk)
		}
	}
}

// toldHeroic tells a keeper who joins which banners are on, and the best times.
func (s *Server) toldHeroic(p *player) {
	p.out = append(p.out, proto.BestTimes{Bests: s.bests})
	for _, b := range s.land.Banners() {
		if pk, _ := s.bannerAt(b.Boss); pk != nil && pk.challenge.on {
			p.out = append(p.out, proto.Heroic{Boss: b.Boss, On: true, From: s.now})
		}
	}
}

// isHeroic says whether a creature is the boss of a Heroic fight.
func (t *thing) isHeroic() bool {
	d := t.den()
	return d != nil && d.pocket.challenge.heroic && heroic.Built().Boss(d.kind.ID) != nil
}

// heroicShift is how much sooner a Heroic boss's attack hits, 0 or less. A lob
// is as it is: its flight is its warning.
func (t *thing) heroicShift(a *creature.Attack) float64 {
	if a.Lob > 0 || !t.isHeroic() {
		return 0
	}
	return heroic.Built().WindUp(a.WindUp) - a.WindUp
}

// fightBegins fixes how a site's fight is, as its creatures notice a keeper or
// at the first blow to its boss, whichever comes first.
func (s *Server) fightBegins(pk *pocket) {
	if pk.challenge.begun {
		return
	}
	s.fightEnds(pk)
	pk.challenge.begun, pk.challenge.heroic = true, pk.challenge.on
	s.heroicMind(pk)
}

// bossOpens begins the fight at a blow to a boss that has noticed nobody yet.
// A Heroic one has its health before the blow counts.
func (s *Server) bossOpens(t *thing) {
	d := t.den()
	if d == nil || d.pocket.challenge.begun || heroic.Built().Boss(d.kind.ID) == nil {
		return
	}
	s.fightBegins(d.pocket)
	s.fightCounts(d.pocket) // the opener may leave before the next tick
	if most := d.most(1); d.pocket.challenge.heroic && t.most < most {
		t.health, t.most = t.health+most-t.most, most
		s.tellThing(t, t.said())
	}
}

// fightEnds is a site's fight over with its boss not beaten.
func (s *Server) fightEnds(pk *pocket) {
	c := &pk.challenge
	c.begun, c.heroic, c.came, c.stood, c.hit = false, false, nil, nil, false
	s.heroicMind(pk)
}

// heroicMind gives a site's boss the harm and the rest of its fight. Its health
// is den.most, and its warnings are heroicShift.
func (s *Server) heroicMind(pk *pocket) {
	h := heroic.Built()
	for _, sl := range pk.slots {
		t := sl.thing
		if t == nil || h.Boss(sl.den.kind.ID) == nil {
			continue
		}
		t.power, t.brain.wait = sl.harm, 0
		if pk.challenge.heroic {
			t.power, t.brain.wait = sl.harm*h.Harm, manners[t.kind].attack.Cooldown*h.Wait
		}
	}
}

// fightCounts notes who is in a site's fight: by the same rule that makes its
// creatures healthier, a fight that ever had two is a party's.
func (s *Server) fightCounts(pk *pocket) {
	c := &pk.challenge
	if !c.begun {
		return
	}
	for _, p := range s.packs.ward.run.players {
		if pk.holds(p.pos, pk.zone.tune.Leash+pk.zone.tune.JoinReach) && (pk.home == nil || !pk.home(p.pos)) && !slices.Contains(c.came, p.number) {
			c.came = append(c.came, p.number)
		}
		if pk.fights(p.pos) && !slices.Contains(c.stood, p.number) {
			c.stood = append(c.stood, p.number)
		}
	}
}

// bossHit starts the clock at the first harm a keeper does to a boss, and
// notes the moment of each after it.
func (t *thing) bossHit(at float64) {
	d := t.den()
	if d == nil || heroic.Built().Boss(d.kind.ID) == nil {
		return
	}
	c := &d.pocket.challenge
	if !c.hit {
		c.hit, c.from = true, at
	}
	c.to = max(c.from, at)
}

// bossBeaten keeps the time of a boss's defeat when it is the fastest of its
// way, and turns the banner off after a Heroic one.
func (s *Server) bossBeaten(pk *pocket, boss string) {
	c := &pk.challenge
	if heroic.Built().Boss(boss) == nil {
		return
	}
	s.fightCounts(pk) // one who came since the last look
	b := feats.Best{Boss: boss, Heroic: c.heroic, Party: len(c.came) > 1 || s.scene.Party > 1, MS: max(1, int(math.Round((c.to-c.from)*1000)))}
	for _, n := range c.stood {
		if len(b.Names) < feats.MaxTeam {
			b.Names = append(b.Names, s.players[n-1].name)
		}
	}
	if c.hit && len(b.Names) > 0 && b.MS <= feats.MaxMS {
		s.keepBest(b)
	}
	if c.heroic {
		s.bannerOff(pk)
	}
	s.fightEnds(pk)
}

// keepBest keeps a time that is faster than the one of its boss and way.
func (s *Server) keepBest(b feats.Best) {
	i, had := slices.BinarySearchFunc(s.bests, b, feats.Compare)
	if had && s.bests[i].MS <= b.MS || !had && len(s.bests) >= feats.MaxBests {
		return
	}
	next := slices.Clone(s.bests) // a snapshot may share the old one
	if had {
		next[i] = b
	} else {
		next = slices.Insert(next, i, b)
	}
	s.bests, s.dirty = next, true
	s.tellEveryone(proto.BestTimes{Bests: next})
}
