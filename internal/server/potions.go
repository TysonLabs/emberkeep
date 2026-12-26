package server

import (
	"math"

	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/survival"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// Health Potions and the rest out of a fight (#670, docs/architecture.md
// "Potions, orbs and sealed arenas"). The numbers are data/world/survival.json.
// Nothing here is saved: charges are full when a world loads and when a keeper
// joins. Health Orbs are in orbs.go.

// flask is a keeper's Health Potion.
type flask struct {
	charges   int
	next      float64 // when they may drink again
	slowDrink         // latest drink, whose times are sent to the game
	earlier   []slowDrink
	told      proto.Potions // what their game knows
}

type slowDrink struct {
	from, until float64
	slow, had   int
}

// cut stops the slow part of a drink.
func (f *flask) cut() { f.slowDrink, f.earlier = slowDrink{}, nil }

// survivalTick is potions, orbs and rest, once a Tick and before its blows.
func (s *Server) survivalTick() {
	for _, p := range s.players {
		if !p.here {
			continue
		}
		s.fillUp(p)
		s.slowHeal(p)
		s.rest(p)
		s.orbTick(p)
		if now := s.potions(p); now != p.flask.told {
			s.tellPotions(p, proto.DrinkOK)
		}
	}
}

func (s *Server) mostCharges(p *player) int { return survival.Built().Potion.Most(p.deeds) }

func (s *Server) potions(p *player) proto.Potions {
	f := &p.flask
	return proto.Potions{Charges: f.charges, Most: s.mostCharges(p), Next: f.next, From: f.from, Until: f.until}
}

func (s *Server) tellPotions(p *player, refused int) {
	e := s.potions(p)
	if p.flask.told.Until > s.now && e.Until == 0 {
		s.status(p, proto.StatusDrinks, 0, 0, s.now) // the others' motes end too
	}
	p.flask.told = e
	e.Refused = refused
	p.out = append(p.out, e)
}

// potionsJoin fills the potions of a keeper who joins and tells them.
func (s *Server) potionsJoin(p *player) {
	p.flask = flask{charges: s.mostCharges(p)}
	p.orbs, p.foughtAt, p.rested, p.atStone = nil, s.now, 0, false
	s.tellPotions(p, proto.DrinkOK)
}

// refill gives a keeper all their charges. survivalTick tells them.
func (s *Server) refill(p *player) { p.flask.charges = s.mostCharges(p) }

// drink is a keeper's press of the potion key.
func (s *Server) drink(p *player) {
	n, f := &survival.Built().Potion, &p.flask
	why := proto.DrinkOK
	switch {
	case p.down || p.health <= 0 || s.dueling(p) || s.now < p.q.film.until && p.q.film.key != "":
		why = proto.DrinkCannot
	case p.health >= p.most():
		why = proto.DrinkFull
	case f.charges <= 0:
		why = proto.DrinkEmpty
	case s.now < f.next:
		why = proto.DrinkSoon
	}
	if why != proto.DrinkOK {
		s.tellPotions(p, why)
		return
	}
	most := float64(p.most())
	f.charges--
	f.next = s.now + n.Wait
	if f.had < f.slow {
		f.earlier = append(f.earlier, f.slowDrink)
	}
	f.slowDrink = slowDrink{from: s.now, until: s.now + n.Slow, slow: int(math.Round(n.SlowHeal * most))}
	s.heal(p, int(math.Round(n.Heal*most)))
	s.status(p, proto.StatusDrinks, 0, 0, f.until)
	s.tellPotions(p, proto.DrinkOK)
}

// slowHeal gives the parts of the slow heal that are due.
func (s *Server) slowHeal(p *player) {
	f := &p.flask
	if f.until == 0 || p.down {
		f.cut()
		return
	}
	for i := range f.earlier {
		s.heal(p, f.earlier[i].take(s.now))
	}
	for len(f.earlier) > 0 && s.now >= f.earlier[0].until {
		f.earlier = f.earlier[1:]
	}
	s.heal(p, f.take(s.now))
	if s.now >= f.until {
		f.cut()
	}
}

func (f *slowDrink) take(now float64) int {
	n := &survival.Built().Potion
	due := f.slow
	if now < f.until {
		part := math.Floor((now-f.from)/n.SlowEvery+1e-9) * n.SlowEvery / (f.until - f.from)
		due = int(math.Round(float64(f.slow) * min(1, part)))
	}
	give := due - f.had
	f.had = due
	return give
}

// heal gives a keeper health that comes of no keeper's skill.
func (s *Server) heal(p *player, heal int) {
	if heal = min(heal, p.most()-p.health); heal > 0 && !p.down {
		p.health += heal
		s.tellIn(p.in, nil, proto.Mended{Who: p.number, Heal: heal, Health: p.health})
	}
}

// restEvery is the seconds between two parts of the rest.
const restEvery = 0.5

// rest heals a keeper who has taken and done no harm for a while. In Sparring
// and in a duel nobody rests: they are whole when it is over.
func (s *Server) rest(p *player) {
	n := &survival.Built().Rest
	since := s.now - p.foughtAt - n.After
	if since < 0 || p.down || p.health >= p.most() || s.dueling(p) || s.spar != nil && s.spar.has(p) {
		p.rested = 0
		return
	}
	if p.rested == 0 {
		p.rested = s.now
	}
	if s.now < p.rested+restEvery-1e-9 {
		return
	}
	p.rested += restEvery
	p.health = min(p.most(), p.health+max(1, int(math.Round(n.Share*restEvery*float64(p.most())))))
	s.tellIn(p.in, nil, p.vitals())
}

// fillUp fills the potions of a keeper who comes to a lit waystone or home, and
// of one who stays there out of a fight. In a fight it does so only as they
// come, or nobody could ever lose beside one.
func (s *Server) fillUp(p *player) {
	if most := s.mostCharges(p); p.flask.told.Most > 0 && most > p.flask.told.Most {
		p.flask.charges = min(most, p.flask.charges+most-p.flask.told.Most) // a new charge comes full
	}
	was := p.atStone
	p.atStone = p.in == proto.Land && !p.down && s.fillsAt(p.pos)
	if p.atStone && (!was || s.now >= p.foughtAt+survival.Built().Rest.After) {
		s.refill(p)
	}
}

// fillsAt says whether potions are filled at a place of the land.
func (s *Server) fillsAt(pos [3]float64) bool {
	for _, w := range s.land.Waystones() {
		if s.lit(w.Zone) && flat(pos, w.Pos) <= waystoneNear && math.Abs(pos[1]-w.Pos[1]) <= waystoneHigh {
			return true
		}
	}
	if !s.land.HasKeep() { // the Home Hex
		return s.land.KindAt(int(math.Floor(pos[0])), int(math.Floor(pos[2]))) == worldgen.Heart
	}
	ox, _, oz := s.land.KeepOrigin()
	return keepplan.Inside(s.wardRules().Hearthyard.Points, pos[0]-float64(ox), pos[2]-float64(oz))
}
