package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/encounter"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
)

// Creatures of the open land are as strong as the keepers who are there
// (#609, docs/onboarding_and_coop.md 4.1): party_health gives how many times
// their own health they have for 1 to 4. While a fight goes on, keepers come
// and go, and the creatures' health eases after them, each keeping the share
// of it that it has left. So coming and going never heals one, beats one or
// makes its bar jump. It grows as soon as a keeper comes into reach, but
// falls only scaleHold after one goes, so that nobody makes a boss weak by
// stepping out for a moment. Their harm stays as it is, and so do XP and loot.
//
// It is for the encounter sites and, in an old world, the Keep's wards. A
// dungeon run keeps the strength it began with, and so do a sparring run and
// a quest's foes.

const (
	scaleRate = 0.6  // times their own health a second: from one keeper to four in 2.5 s
	scaleStep = 0.25 // seconds between two steps on the way
	scaleHold = 10.0 // seconds a keeper who left still counts
)

// partyScale is how strong the creatures of one place are for the keepers
// there, in times their own health. The zero one has no fight.
type partyScale struct {
	on     bool
	now    float64
	heldTo [encounter.MaxParty]float64 // each party size has its own grace period
	next   float64                     // when now may take its next step
}

// follow holds each lost keeper's contribution for scaleHold, even when
// another leaves shortly afterwards.
func (c *partyScale) follow(now float64, n int, health [encounter.MaxParty]float64) (changed, began bool) {
	n = max(1, min(n, len(health)))
	if !c.on {
		*c = partyScale{on: true, now: health[n-1], next: now + scaleStep}
		began = true
	}
	for i := 1; i < n; i++ {
		c.heldTo[i] = now + scaleHold
	}
	if began {
		return true, true
	}
	goal := health[n-1]
	for i := n; i < len(health); i++ {
		if now < c.heldTo[i] {
			goal = health[i]
		}
	}
	if c.now == goal || now < c.next {
		return false, false
	}
	c.next = now + scaleStep
	const step = scaleRate * scaleStep
	c.now += max(-step, min(step, goal-c.now))
	return true, false
}

// weigh gives a creature another whole health, with the share it had left.
// Health is a whole number, so what it has too much of is owed: the next time
// counts from the true share, and many times add up to no change.
func (t *thing) weigh(most int) (changed bool) {
	if t.health <= 0 || most == t.most {
		return false
	}
	left := max(0, float64(t.health)-t.owed) * float64(most) / float64(t.most)
	t.health = max(1, min(most, int(math.Ceil(left-1e-9))))
	t.owed, t.most = max(0, float64(t.health)-left), most
	return true
}

// counts says whether a keeper makes a site's creatures stronger: one near
// enough to help who is not safe at home, or one in a boss's fight (#670).
func (pk *pocket) counts(p *player) bool {
	if pk.arena != nil {
		return pk.arena.has(p)
	}
	return pk.holds(p.pos, pk.zone.tune.Leash+pk.zone.tune.JoinReach) && (pk.home == nil || !pk.home(p.pos))
}

// pocketScale has the health of a site's creatures follow the keepers there
// while they fight. As the fight begins pocketFight has made them whole with
// the same strength.
func (s *Server) pocketScale(pk *pocket) {
	if !pk.fought {
		pk.scale = partyScale{}
		return
	}
	n := 0
	for _, p := range s.packs.ward.run.players {
		if pk.counts(p) {
			n++
		}
	}
	changed, began := pk.scale.follow(s.now, max(n, s.scene.Party), pk.zone.tune.PartyHealth)
	if !changed {
		return
	}
	for _, sl := range pk.slots {
		if sl.thing != nil {
			s.reweigh(sl.thing, sl.den.most(pk.scale.now), began)
		}
	}
}

// wardScale is pocketScale for a ward of the Keep. One that nobody stands in
// stays as strong as it is until its creatures are whole again.
func (s *Server) wardScale(kw *keepWard, rules *keepplan.Wards) {
	if kw.whole {
		kw.scale = partyScale{}
		return
	}
	n := len(kw.run.players)
	if n == 0 {
		return
	}
	changed, began := kw.scale.follow(s.now, n, rules.PartyHealth)
	if !changed {
		return
	}
	for _, t := range kw.run.foes {
		s.reweigh(t, t.slot.most(kw.scale.now), began)
	}
}

// most gives the whole health of a ward's creature, so many times its own.
func (sl *wardSlot) most(party float64) int {
	return max(1, int(math.Round(float64(sl.enemy.Health)*sl.health*party)))
}

// reweigh gives a creature another whole health and tells those who see it.
func (s *Server) reweigh(t *thing, most int, began bool) {
	if began {
		t.owed = 0
	}
	if t.weigh(most) {
		s.tellThing(t, t.said())
	}
}
