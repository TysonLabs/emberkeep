package server

import (
	"math"
	"slices"
	"time"

	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The Keep's loot and bounties (part K10, #451, docs/keep.md "Loot for
// each keeper" and "Daily bounties"). Every chest, drop and reward is each
// keeper's own: each keeper opens each chest for themself, each keeper in
// a ward rolls their own drop when a creature falls, and each takes and
// claims their own bounties. The server keeps what each keeper opened and
// took in their ledger (keep.Ledger), saved with their character. The
// rules are data/keep/loot.json and data/keep/bounties.json.

// keepChest is one of the Keep's chests on the land.
type keepChest struct {
	id     string
	pos    [3]float64 // its feet: the middle of its column, on its floor
	level  int
	secret bool // a hidden room's: opened once for good, not once a day
}

// keepDayEvery is how often, in seconds of the server's time, it looks
// whether a new Keep day has started.
const keepDayEvery = 1.0

// keepLoot gives the Keep's loot rules: the game's, or a test's.
func (s *Server) keepLoot() *keepplan.Loot {
	if s.lootRules != nil {
		return s.lootRules
	}
	l, err := keepplan.ShippedLoot()
	if err != nil {
		panic(err) // the shipped file is checked by its tests
	}
	return l
}

// keepBounties gives the board's rules: the game's, or a test's.
func (s *Server) keepBounties() *keepplan.Bounties {
	if s.bountyRules != nil {
		return s.bountyRules
	}
	b, err := keepplan.ShippedBounties()
	if err != nil {
		panic(err) // the shipped file is checked by its tests
	}
	return b
}

// keepDay gives the Keep's day: days since 1 January 1970 in the server's
// own time zone, each starting at the board's hour (day_starts_hour), so
// the bounties change and the wards' chests fill again at 04:00. Tests set
// the clock.
func (s *Server) keepDay() int64 {
	if s.clock != nil {
		return s.clock()
	}
	return keepDayOf(time.Now(), s.keepBounties().DayStarts)
}

// keepDayOf gives the Keep's day at a time, in that time's zone, for days
// starting at an hour.
func keepDayOf(now time.Time, hour int) int64 {
	_, off := now.Zone()
	t := now.Unix() + int64(off) - int64(hour)*3600
	return int64(math.Floor(float64(t) / 86400))
}

// makeChests places the Keep's chests on the land, with its wards: each
// ward's chest on the highest floor of its column in the ward. A chest
// whose column has no floor in this world is left out.
func (s *Server) makeChests() {
	wards := map[string]*keepWard{}
	for _, kw := range s.keepWards {
		wards[kw.name] = kw
	}
	ox, _, oz := s.land.KeepOrigin()
	for _, c := range s.keepLoot().Chests {
		kw := wards[c.Ward]
		if kw == nil {
			continue
		}
		x, z := float64(ox)+c.At[0]+0.5, float64(oz)+c.At[1]+0.5
		y, ok := s.floorIn(kw, x, z)
		if !ok {
			continue
		}
		s.keepChests = append(s.keepChests, &keepChest{id: c.ID, pos: [3]float64{x, y, z}, level: kw.levels[1]})
	}
	// Each hidden room of the Keep (part K8) has a chest of its own, by
	// the room's id, that opens once for good for each keeper.
	for _, r := range s.land.KeepSecrets().Rooms {
		if pos, ok := s.roomChestAt(r); ok {
			s.keepChests = append(s.keepChests, &keepChest{id: r.ID, pos: pos, secret: true})
		}
	}
}

// roomChestAt gives where a hidden room's chest stands: the cell of its
// floor nearest its middle with room to stand, clear of its dressing.
func (s *Server) roomChestAt(r worldgen.KeepRoom) ([3]float64, bool) {
	mx, mz := float64(r.X0+r.X1)/2, float64(r.Z0+r.Z1)/2
	best, found := math.Inf(1), [3]float64{}
	for y := r.Y0; y < r.Y1-1; y++ {
		for x := r.X0; x < r.X1; x++ {
			for z := r.Z0; z < r.Z1; z++ {
				if !s.standable(x, y, z) {
					continue
				}
				d := math.Hypot(float64(x)+0.5-mx, float64(z)+0.5-mz) + float64(y-r.Y0)*8
				if d < best {
					best, found = d, [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5}
				}
			}
		}
	}
	return found, !math.IsInf(best, 1)
}

// chestNamed gives a chest of the Keep by its id.
func (s *Server) chestNamed(id string) *keepChest {
	for _, c := range s.keepChests {
		if c.id == id {
			return c
		}
	}
	return nil
}

// tellKeep tells a joining keeper where the Keep's chests are, and their
// ledger.
func (s *Server) tellKeep(p *player) {
	s.makeWards()
	e := proto.KeepChests{}
	for _, c := range s.keepChests {
		e.Chests = append(e.Chests, proto.ChestSpot{ID: c.id, Pos: c.pos, Level: c.level, Secret: c.secret})
	}
	p.out = append(p.out, e)
	s.tellLedger(p)
}

// offers gives the bounties the board offers on a day. A world with no giant
// Keep has a list of its own (#549), and of that only what can be done in
// its land.
func (s *Server) offers(day int64) []string {
	if s.land.HasKeep() {
		return s.keepBounties().Offers(day)
	}
	return s.keepBounties().HomeOffers(day, s.hasGoal)
}

// hasGoal says whether a Home bounty can be done in this land: a site of its
// zone has the creature it asks for, or any if it names none.
func (s *Server) hasGoal(g keepplan.Goal) bool {
	s.makePockets()
	if s.packs == nil || g.Kind != keepplan.GoalDefeat {
		return false
	}
	return slices.ContainsFunc(s.packs.pockets, func(pk *pocket) bool {
		return pk.zone.tune.Zone == g.Zone && slices.ContainsFunc(pk.kind, func(k pocketKind) bool {
			return g.Creature == "" || g.Creature == k.ID
		})
	})
}

// tellLedger brings a keeper's ledger to today and tells them it.
func (s *Server) tellLedger(p *player) {
	day := s.keepDay()
	// A keeper may join before the first day tick. Remember the day they
	// were told so that, if the boundary passes before that tick, the tick
	// still sees a change and tells them the new board and ledger.
	if !s.keepDaySeen {
		s.keepDayTold, s.keepDaySeen = day, true
	}
	if l := p.ledger.Today(day); l.Day != p.ledger.Day {
		p.ledger, s.dirty = l, true
	}
	p.out = append(p.out, proto.KeepLedger{Day: day, Offers: s.offers(day), Ledger: p.ledger})
}

// keepDayTick tells every keeper here their ledger when a new Keep day
// starts: new bounties on the board, the wards' chests full again.
func (s *Server) keepDayTick() {
	if s.now < s.keepDayAt {
		return
	}
	s.keepDayAt = s.now + keepDayEvery
	day := s.keepDay()
	if day == s.keepDayTold {
		return
	}
	s.keepDayTold, s.keepDaySeen = day, true
	for _, p := range s.players {
		if p.here {
			s.tellLedger(p)
		}
	}
}

// standsNear says whether a keeper on the land stands within reach of a place:
// across, and up or down.
func standsNear(p *player, at [3]float64, reach float64) bool {
	return p.in == proto.Land && math.Hypot(p.pos[0]-at[0], p.pos[2]-at[2]) <= reach && math.Abs(p.pos[1]-at[1]) <= reach
}

// openKeepChest opens a chest of the Keep for a keeper who stands at it:
// its XP and its loot are theirs, once a day for a ward's chest, once for
// good for a hidden room's. Every keeper opens each chest for themself.
func (s *Server) openKeepChest(p *player, id string) {
	c := s.chestNamed(id)
	if c == nil {
		return // no such chest: their game offers only the chests it was told of
	}
	note := func(n int) { p.out = append(p.out, proto.KeepNote{Note: n, ID: id}) }
	if p.down || !standsNear(p, c.pos, s.keepLoot().ChestReach) {
		note(proto.NoteFar)
		return
	}
	day := s.keepDay()
	p.ledger = p.ledger.Today(day)
	if last, ok := p.ledger.OpenedOn(id); ok && (c.secret || last == day) {
		note(proto.NoteChestEmpty)
		return
	}
	p.ledger, s.dirty = p.ledger.Open(id, day), true
	note(proto.NoteChestOpened)
	r := s.keepLoot().Band(c.level).Chest
	if c.secret {
		r = s.keepLoot().SecretChest
	}
	s.reward(p, r, xpFrom{proto.XPChest, c.pos})
	s.keyDrops(p, func(k keepplan.KeyDrop) bool { return k.Chest == id })
	s.countBounties([]*player{p}, false, func(g keepplan.Goal) bool { return g.Kind == keepplan.GoalChest })
	s.tellLedger(p)
}

// reward gives a keeper a reward: its XP, from what and where, and its
// gear win, and tells them what they found.
func (s *Server) reward(p *player, r keepplan.Reward, from xpFrom) {
	if r.XP > 0 {
		s.gained(p, p.char.Gain(s.tuning(), r.XP), from)
	}
	s.win(p, r.Win)
}

// win gives a keeper a gear win for the weapon in their hands, and tells
// them what they found and their gear.
func (s *Server) win(p *player, w gear.Win) {
	kit, found := p.kit.Reward(s.gearTuning(), w, p.char.Hand, s.rand())
	if found.Empty() {
		return
	}
	s.keepKit(p, kit)
	s.diaryLoot(p, found) // #622
	p.out = append(p.out, proto.Found{Found: found})
	p.toldGear(proto.ActNone, 0, proto.Kept)
}

// wardDrop rolls a keeper's own drop of a ward's creature beaten, by its
// level: a strong one's (loot strong_enemy) is richer.
func (s *Server) wardDrop(p *player, t *thing) {
	b := s.keepLoot().Band(t.level)
	w := b.Drop
	if t.loot == gear.FromStrongEnemy {
		w = b.StrongDrop
	}
	if d := t.den(); d != nil {
		if tier, ok := loot.Built().TierOf(d.pocket.zone.tune.Zone); ok {
			// A creature of a zone with a tier (#604): the pieces and the
			// materials are the catalogue's, and the essence is the band's.
			s.win(p, gear.Win{Essence: w.Essence})
			s.zoneDrops(p, t, tier)
			return
		}
	}
	s.win(p, w)
	if t.run.kw.packs != nil {
		return // the Keep's keys are found in the Keep
	}
	s.keyDrops(p, func(k keepplan.KeyDrop) bool { return k.Ward == t.run.kw.name })
}

// keyDrops gives a keeper each key of the Keep found where match says
// (loot.json keys), at its chance, through K8's giveKey. A key they carry
// already is not rolled for, so they get no "you have it" note.
func (s *Server) keyDrops(p *player, match func(keepplan.KeyDrop) bool) {
	for _, k := range s.keepLoot().Keys {
		if match(k) && !p.finds.Has(k.Key) && s.rand().Float64() < k.Chance {
			s.giveKey(p, k.Key)
		}
	}
}

// countDefeat counts a creature of a kind beaten in a ward on the bounties
// of every keeper in the ward, and of their friends near.
func (s *Server) countDefeat(r *run, kind string) {
	ward := r.kw.name
	s.countBounties(r.players, true, func(g keepplan.Goal) bool {
		return g.Kind == keepplan.GoalDefeat && g.Ward == ward && (g.Creature == "" || g.Creature == kind)
	})
}

// countZoneDefeat counts a creature of a kind beaten in a zone of the open
// land on the bounties of the keepers at its site, and of their friends near.
// Only a Home world's board has such bounties (#549).
func (s *Server) countZoneDefeat(ps []*player, zone, kind string) {
	s.countBounties(ps, true, func(g keepplan.Goal) bool {
		return g.Kind == keepplan.GoalDefeat && g.Zone == zone && (g.Creature == "" || g.Creature == kind)
	})
}

// countReach counts a keeper coming into a ward on their bounties, and on
// their friends' near.
func (s *Server) countReach(p *player, kw *keepWard) {
	s.countBounties([]*player{p}, true, func(g keepplan.Goal) bool {
		return g.Kind == keepplan.GoalReach && g.Ward == kw.name
	})
}

// countBounties counts one more on each bounty of today a keeper took
// whose goal matches, for each of the keepers and, with share, each
// friend in their party here on the land within the share reach. Each
// keeper counts once, however many of the keepers they are near. A
// bounty whose goal is reached is done: claim it at the board.
func (s *Server) countBounties(ps []*player, share bool, match func(keepplan.Goal) bool) {
	rules := s.keepBounties()
	var who []*player
	for _, p := range ps {
		if !slices.Contains(who, p) {
			who = append(who, p)
		}
		if !share {
			continue
		}
		for _, m := range partyOf(p) {
			if m.here && m.in == proto.Land && !slices.Contains(who, m) &&
				math.Hypot(m.pos[0]-p.pos[0], m.pos[2]-p.pos[2]) <= rules.ShareReach {
				who = append(who, m)
			}
		}
	}
	day := s.keepDay()
	for _, p := range who {
		changed := false
		p.ledger = p.ledger.Today(day)
		for _, t := range p.ledger.Bounties {
			b, ok := rules.Bounty(t.ID)
			if !ok || t.Claimed || t.Count >= b.Goal.Count || !match(b.Goal) {
				continue
			}
			var n int
			p.ledger, n = p.ledger.Count(t.ID, 1, b.Goal.Count)
			changed = true
			note := proto.NoteCounted
			if n >= b.Goal.Count {
				note = proto.NoteDone
			}
			p.out = append(p.out, proto.KeepNote{Note: note, ID: t.ID, Count: n})
		}
		if changed {
			s.dirty = true
			s.tellLedger(p)
		}
	}
}

// bountyAct takes or claims a bounty of the board for a keeper who stands
// at it.
func (s *Server) bountyAct(p *player, act int, id string) {
	rules := s.keepBounties()
	note := func(n, count int) { p.out = append(p.out, proto.KeepNote{Note: n, ID: id, Count: count}) }
	b, ok := rules.Bounty(id)
	if !ok {
		return // no such bounty: their game offers only the board's
	}
	bx, by, bz, _, ok := s.land.KeepBoard()
	if !ok || p.down || !standsNear(p, [3]float64{float64(bx) + 0.5, float64(by), float64(bz) + 0.5}, rules.BoardReach) {
		note(proto.NoteFar, 0)
		return
	}
	day := s.keepDay()
	p.ledger = p.ledger.Today(day)
	switch act {
	case proto.BountyTake:
		if !slices.Contains(s.offers(day), id) {
			note(proto.NoteNotOffered, 0)
			s.tellLedger(p)
			return
		}
		l, fresh := p.ledger.Take(id)
		if !fresh {
			t, _ := p.ledger.Taken(id)
			note(proto.NoteTook, t.Count)
			return
		}
		p.ledger, s.dirty = l, true
		note(proto.NoteTook, 0)
	case proto.BountyClaim:
		t, ok := p.ledger.Taken(id)
		if !ok || t.Claimed || t.Count < b.Goal.Count {
			note(proto.NoteNotDone, t.Count)
			s.tellLedger(p)
			return
		}
		p.ledger, s.dirty = p.ledger.Claim(id), true
		note(proto.NoteClaimed, t.Count)
		s.reward(p, b.Reward, xpFrom{proto.XPBounty, p.pos})
	default:
		return
	}
	s.tellLedger(p)
}

// keptLedger gives a ledger read from a saved world with only the chests
// and the bounties the data still has.
func (s *Server) keptLedger(l keepplan.Ledger) keepplan.Ledger {
	chests := map[string]bool{}
	for _, c := range s.keepLoot().Chests {
		chests[c.ID] = true
	}
	for _, r := range s.land.KeepSecrets().Rooms {
		chests[r.ID] = true // a hidden room's chest, by the room's id
	}
	rules := s.keepBounties()
	return l.Keep(func(id string) bool { return chests[id] }, func(id string) bool {
		_, ok := rules.Bounty(id)
		return ok
	})
}
