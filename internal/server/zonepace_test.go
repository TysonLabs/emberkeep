package server

import (
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/amberwood"
	"github.com/TysonLabs/emberkeep/internal/bog"
	"github.com/TysonLabs/emberkeep/internal/crags"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/meadow"
	"github.com/TysonLabs/emberkeep/internal/mountain"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// The pace of the zones (#549 Phase 2): how much of an hour a keeper fights,
// and what it gives them. It is counted, not played: keepers go from the
// site they are at to the nearest that is ready, at a walk, and beat its
// creatures one after another. The sites are the generator's, and every
// number that can be tuned is read from the game's own data, so an edit of
// the data that breaks the pace fails here. docs/balance.md has the table.

// paceHarm is the harm a keeper of a zone's levels does in a second when they
// miss nothing: by the robots' fights in docs/balance.md.
var paceHarm = map[string]float64{
	meadow.ZoneID: 12, crags.ZoneID: 17, bog.ZoneID: 19, amberwood.ZoneID: 21, mountain.ZoneID: 23,
}

// paceZones are the zones from the lowest to the highest.
var paceZones = []string{meadow.ZoneID, crags.ZoneID, bog.ZoneID, amberwood.ZoneID, mountain.ZoneID}

// paceWho is who plays: so many keepers, who do so much of paceHarm.
type paceWho struct {
	name    string
	keepers int
	harm    float64
}

var (
	paceCasual  = paceWho{"one, casual", 1, 0.5}
	paceFast    = paceWho{"one, fast", 1, 1}
	paceCasuals = paceWho{"four, casual", 4, 0.5}
	paceFasts   = paceWho{"four, fast", 4, 1}
)

const (
	paceWalk  = 9.0    // blocks in a second (internal/physics)
	paceSpell = 1800.0 // seconds played in each world
	paceSeeds = 12
)

// pace is what an hour in a zone has for each keeper. The first two are
// shares of the time.
type pace struct {
	fight, empty, xp, essence, materials, gear, bossGear float64
	salvage                                              float64 // the materials that every piece broken down gives
}

// set is the hours a whole crafted set takes, with all that drops salvaged.
func (p pace) set(t *testing.T, zone string) (hours float64) {
	t.Helper()
	tier, _ := loot.Built().TierOf(zone)
	cost := 0
	for slot := range loot.Slots {
		_, stuff, ok := loot.Built().Recipe(slot, tier, progress.SwordShield)
		if !ok {
			t.Fatalf("no recipe for %v of %v", slot, tier)
		}
		cost += stuff.Count
	}
	return float64(cost) / (p.materials + p.salvage)
}

// lootMean is what one creature's roll of the loot catalogue gives, the mean.
type lootMean struct{ pieces, materials, salvage float64 }

// lootOf counts it over many rolls, with the zone's share of the pieces, as
// zoneDrops does.
func lootOf(t *testing.T, tune *encounter.Tuning, from loot.Source) (m lootMean) {
	t.Helper()
	tier, ok := loot.Built().TierOf(tune.Zone)
	if !ok {
		t.Fatalf("%s has no tier of loot", tune.Zone)
	}
	share := tune.PieceShare
	if share == 0 {
		share = 1
	}
	rng := rand.New(rand.NewPCG(604, uint64(from)))
	const rolls = 200000
	for range rolls {
		h := loot.Built().Roll(from, tier, progress.AllBuilt(), rng)
		m.materials += float64(h.Stuff.Count) / rolls
		m.pieces += share * float64(len(h.Items)) / rolls
		for _, it := range h.Items {
			back, ok := loot.Built().Salvage(it)
			if !ok {
				t.Fatalf("%v gives nothing back", it)
			}
			m.salvage += share * float64(back.Count) / rolls
		}
	}
	return m
}

// paceSites gives a zone's sites in a world of its own.
func paceSites(zone string, seed uint32) []encounter.Site {
	l := worldgen.New(seed, 1)
	at := func(q, r int) hexgrid.Hex { return hexgrid.Hex{Q: q, R: r} }
	switch zone {
	case meadow.ZoneID:
		return meadowSites(l.WithMeadow(at(1, 3), at(2, 2)))
	case crags.ZoneID:
		return cragsSites(l.WithCrags(at(4, -2), at(4, -3), at(5, -3)))
	case bog.ZoneID:
		return bogSites(l.WithBog(at(2, 2), at(3, 1)))
	case amberwood.ZoneID:
		return amberwoodSites(l.WithAmberwood(amberHexes...))
	}
	return mountainSites(l.WithMountain(mountainHex))
}

// paceIn counts an hour of a zone, the mean of some worlds.
func paceIn(t *testing.T, tune *encounter.Tuning, who paceWho) (mean pace) {
	t.Helper()
	bands := (&Server{}).keepLoot()
	per := map[string]lootMean{
		encounter.LootCommon: lootOf(t, tune, loot.FromPackLeader), encounter.LootStrong: lootOf(t, tune, loot.FromBoss),
	}
	for seed := range uint32(paceSeeds) {
		sites := paceSites(tune.Zone, seed)
		if len(sites) == 0 {
			t.Fatalf("%s: no sites", tune.Zone)
		}
		rng := rand.New(rand.NewPCG(uint64(seed), 549))
		one := paceSpellIn(tune, sites, who, rng, func(c encounter.Creature, boss bool, add *pace) {
			add.xp += float64((&Server{}).tuning().Awards.Enemy) * c.XPShare
			if c.Loot == encounter.LootNone {
				return
			}
			band := bands.Band(c.Levels[0] + rng.IntN(c.Levels[1]-c.Levels[0]+1))
			w, chance := band.Drop, 1.0
			if c.Loot == encounter.LootStrong {
				w = band.StrongDrop
			}
			if c.LootChance != nil {
				chance = *c.LootChance
			}
			add.essence += chance * float64(w.Essence[0]+w.Essence[1]) / 2
			got := per[c.Loot]
			add.materials += chance * got.materials
			add.salvage += chance * got.salvage
			add.gear += chance * got.pieces
			if boss {
				add.bossGear += chance * got.pieces
			}
		})
		mean.fight += one.fight / paceSeeds
		mean.empty += one.empty / paceSeeds
		mean.xp += one.xp / paceSeeds
		mean.essence += one.essence / paceSeeds
		mean.materials += one.materials / paceSeeds
		mean.gear += one.gear / paceSeeds
		mean.salvage += one.salvage / paceSeeds
		mean.bossGear += one.bossGear / paceSeeds
	}
	return mean
}

// paceSpellIn plays paceSpell in one world. gives adds what a creature gives
// each keeper.
func paceSpellIn(tune *encounter.Tuning, sites []encounter.Site, who paceWho, rng *rand.Rand, gives func(encounter.Creature, bool, *pace)) pace {
	type camp struct {
		encounter.Site
		has    []encounter.Creature
		health float64
		wait   float64 // 0 when it is ready
	}
	var camps []*camp
	fill := func(c *camp, of []encounter.Creature) {
		c.has, c.health, c.wait = nil, 0, 0
		for i, k := range of {
			with := []encounter.Creature{k} // those of its share, one count between them
			for j, o := range of {
				if k.Share == "" || o.Share != k.Share || j == i {
					continue
				}
				if j < i {
					with = nil
					break
				}
				with = append(with, o)
			}
			if with == nil {
				continue
			}
			n := k.CountFor(who.keepers)
			if !k.ByParty {
				n = k.Count[0] + rng.IntN(k.Count[1]-k.Count[0]+1)
			}
			for range n {
				one := with[rng.IntN(len(with))]
				kind, _ := openLandKind(one.ID)
				c.has = append(c.has, one)
				c.health += max(1, math.Round(float64(foes[kind].health)*one.Health*tune.Party(who.keepers)))
			}
		}
	}
	of := map[*camp][]encounter.Creature{}
	nth := 0
	for _, site := range sites {
		c := &camp{Site: site}
		of[c] = tune.Of(site.Role)
		if site.Role == encounter.Pocket {
			of[c] = tune.OfPocket(nth)
			nth++
		}
		fill(c, of[c])
		camps = append(camps, c)
	}
	x, z := camps[0].X, camps[0].Z
	var sum pace
	now := 0.0
	away := func(c *camp) float64 { return max(0, math.Hypot(c.X-x, c.Z-z)-c.Radius) }
	spend := func(secs float64) {
		now += secs
		for _, c := range camps {
			if c.wait > 0 && away(c) > tune.ClearReach {
				if c.wait -= secs; c.wait <= 0 {
					fill(c, of[c])
				}
			}
		}
	}
	// Advance timers along the walk, including the part outside the
	// previous site's clear reach. Sample at most one block apart.
	walk := func(toX, toZ float64) {
		dx, dz := toX-x, toZ-z
		d := math.Hypot(dx, dz)
		n := math.Ceil(d)
		for range int(n) {
			x, z = x+dx/n, z+dz/n
			spend(d / n / paceWalk)
		}
		x, z = toX, toZ
	}
	for now < paceSpell {
		var next, soon *camp
		for _, c := range camps {
			if c.wait <= 0 && (next == nil || away(c) < away(next)) {
				next = c
			}
			if c.wait > 0 && (soon == nil || c.wait < soon.wait) {
				soon = c
			}
		}
		if next == nil { // none is ready: they wait past the reach of the soonest
			if d := math.Hypot(soon.X-x, soon.Z-z); d <= soon.Radius+tune.ClearReach {
				far := soon.Radius + tune.ClearReach + 1
				if d < 1e-9 {
					walk(soon.X+far, soon.Z)
				} else {
					walk(soon.X+(x-soon.X)*far/d, soon.Z+(z-soon.Z)*far/d)
				}
				continue
			}
			spend(1)
			sum.empty++
			continue
		}
		if d := math.Hypot(next.X-x, next.Z-z); d > next.Radius {
			walk(next.X+(x-next.X)*next.Radius/d, next.Z+(z-next.Z)*next.Radius/d)
		}
		x, z = next.X, next.Z // finish the fight at the middle
		fight := next.health / (paceHarm[tune.Zone] * who.harm * float64(who.keepers))
		sum.fight += fight
		for _, c := range next.has {
			gives(c, next.Role == encounter.Arena || next.Role == encounter.Court, &sum)
		}
		next.has = nil
		respawn := tune.RespawnOf(next.Role)
		next.wait = respawn[0] + rng.Float64()*(respawn[1]-respawn[0])
		spend(fight)
	}
	hour := now / 3600
	return pace{sum.fight / now, sum.empty / now, sum.xp / hour, sum.essence / hour, sum.materials / hour, sum.gear / hour, sum.bossGear / hour, sum.salvage / hour}
}

// paceHours is how long the zones alone take from level 1 to 10: each level
// in the zones for it, the mean where there are two.
func paceHours(rate map[string]pace) (hours float64) {
	for i, need := range (&Server{}).tuning().KeeperXP {
		n, sum := 0.0, 0.0
		for _, id := range paceZones {
			if z := zoneByID(id); i+1 >= z.MinLevel && (i+1 <= z.MaxLevel) {
				n++
				sum += float64(need) / rate[id].xp
			}
		}
		hours += sum / n
	}
	return hours
}

// paceTable counts every zone for each who, and gives it as a table too.
func paceTable(t *testing.T) (map[string]map[string]pace, string) {
	t.Helper()
	var b strings.Builder
	fmt.Fprintln(&b, "| Zone | Who | Fighting | Empty | XP an hour | Hours, 1 to 10 at that | Gear an hour (from bosses) | Materials | Essence | A crafted set, minutes |")
	fmt.Fprintln(&b, "|---|---|---|---|---|---|---|---|---|---|")
	all := map[string]map[string]pace{}
	total := 0
	for _, xp := range (&Server{}).tuning().KeeperXP {
		total += xp
	}
	for _, who := range []paceWho{paceCasual, paceFast, paceCasuals, paceFasts} {
		all[who.name] = map[string]pace{}
	}
	for _, id := range paceZones {
		for _, who := range []paceWho{paceCasual, paceFast, paceCasuals, paceFasts} {
			p := paceIn(t, tuneOf(id), who)
			all[who.name][id] = p
			fmt.Fprintf(&b, "| %s | %s | %.0f%% | %.0f%% | %.0f | %.1f | %.1f (%.1f) | %.0f | %.0f | %.0f |\n",
				zoneByID(id).Name, who.name, 100*p.fight, 100*p.empty, p.xp, float64(total)/p.xp, p.gear, p.bossGear, p.materials, p.essence, 60*p.set(t, id))
		}
	}
	for _, who := range []paceWho{paceCasual, paceFast, paceCasuals, paceFasts} {
		fmt.Fprintf(&b, "all zones, %s: %.1f hours\n", who.name, paceHours(all[who.name]))
	}
	return all, b.String()
}

// TestZonePaceTable logs the table of docs/balance.md, with
// EMBERKEEP_ZONE_PACE=1.
func TestZonePaceTable(t *testing.T) {
	t.Parallel()
	if os.Getenv("EMBERKEEP_ZONE_PACE") == "" {
		t.Skip("set EMBERKEEP_ZONE_PACE=1 to see it")
	}
	_, table := paceTable(t)
	t.Log("\n" + table)
}

// What an hour in each zone gave a keeper alone at a casual pace, counted the
// same way, when every site came back in 3 to 5 minutes and every creature
// dropped its loot (main 623f57fd).
var paceBefore = map[string]pace{
	meadow.ZoneID:    {gear: 6.0, materials: 64, essence: 269},
	crags.ZoneID:     {gear: 13.0, materials: 167, essence: 611},
	bog.ZoneID:       {gear: 10.7, materials: 68, essence: 445},
	amberwood.ZoneID: {gear: 12.0, materials: 41, essence: 514},
	mountain.ZoneID:  {gear: 10.2, materials: 42, essence: 338},
}

// paceMostGear is the most pieces an hour in a zone may give: what gear.json's
// drops gave there in 2.8.0, before the loot catalogue's took their place (#604), in the
// order of paceWho's four. More action must not mean faster progress.
var paceMostGear = map[string][4]float64{
	meadow.ZoneID:    {5.7, 8.1, 7.4, 9.0},
	crags.ZoneID:     {11.3, 18.8, 16.4, 25.7},
	bog.ZoneID:       {9.1, 15.3, 12.9, 19.3},
	amberwood.ZoneID: {11.1, 17.6, 15.9, 23.0},
	mountain.ZoneID:  {11.0, 13.2, 13.1, 17.1},
}

// paceStuff is the materials an hour a casual keeper alone had then. The
// crags gave more than twice what the others did, and now give about the same.
var paceStuff = map[string]float64{
	meadow.ZoneID: 61, crags.ZoneID: 155, bog.ZoneID: 60, amberwood.ZoneID: 38, mountain.ZoneID: 45,
}

// The zones are full of fights, take a casual keeper about seven hours from
// level 1 to 10 and a fast party no less than three and a half, and give a
// casual keeper about the loot they gave before the packs came back fast.
//
// It is a report and not a gate (Tyson, 25 December 2026): health and harm go
// by how a fight feels, and there is no set time to the end of the game yet.
func TestTheZonesKeepTheirPace(t *testing.T) {
	t.Parallel()
	if os.Getenv("EMBERKEEP_ZONE_PACE") == "" {
		t.Skip("set EMBERKEEP_ZONE_PACE=1 to count it")
	}
	all, table := paceTable(t)
	for _, id := range paceZones {
		alone := all[paceCasual.name][id]
		if alone.xp < 450 || alone.xp > 750 {
			t.Errorf("%s: a casual keeper alone has %.0f XP an hour, want about 600", id, alone.xp)
		}
		for who, of := range all {
			if p := of[id]; p.xp > 1150 || p.empty > 0.05 {
				t.Errorf("%s: %s has %.0f XP an hour, want at most 1150, and nothing to fight for %.0f%% of it", id, who, p.xp, 100*p.empty)
			}
		}
		if k := alone.essence / paceBefore[id].essence; k < 0.8 || k > 1.2 {
			t.Errorf("%s: %.0f essence an hour, and %.0f before", id, alone.essence, paceBefore[id].essence)
		}
		if k := alone.materials / paceStuff[id]; k < 0.5 || k > 1.4 {
			t.Errorf("%s: %.0f materials an hour, and %.0f from gear.json", id, alone.materials, paceStuff[id])
		}
		for i, who := range []paceWho{paceCasual, paceFast, paceCasuals, paceFasts} {
			p := all[who.name][id]
			if most := paceMostGear[id][i]; p.gear > most || p.gear < most/4 {
				t.Errorf("%s: %s finds %.1f pieces an hour, want at most %.1f, and at least a quarter of that", id, who.name, p.gear, most)
			}
			if h := p.set(t, id); h < 0.6 {
				t.Errorf("%s: %s has a whole crafted set in %.0f minutes, want 36 or more", id, who.name, 60*h)
			}
		}
	}
	if h := paceHours(all[paceCasual.name]); h < 6 || h > 8.5 {
		t.Errorf("a casual keeper alone is level 10 in %.1f hours, want about 7", h)
	}
	if h := paceHours(all[paceFasts.name]); h < 3.5 {
		t.Errorf("a fast party of four is level 10 in %.1f hours, want 3.5 or more", h)
	}
	if t.Failed() {
		t.Log("\n" + table)
	}
}

// paceGot sums the XP a client is told of, and counts how often.
func paceGot(s *Server, c *client) (xp, times int) {
	for _, g := range gainsOf(s.Events(c.who)) {
		xp, times = xp+g.XP, times+1
	}
	return xp, times
}

// paceWorth is a pocket's XP for a keeper within its zone's levels.
func paceWorth(s *Server, pk *pocket) (xp float64) {
	for _, sl := range pk.slots {
		xp += float64(s.tuning().Awards.Enemy) * sl.den.kind.XPShare
	}
	return xp
}

// A pack's XP comes as its last creature falls, all of it to each keeper who
// was there, and what is less than one XP is kept for the next pack. A keeper
// outside it has none.
func TestAPacksXPComesWithItsLastCreature(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 3, encounter.Pocket)
	ann, bob, cat := join(t, s, "Ann"), join(t, s, "Bob"), join(t, s, "Cat")
	for _, c := range []*client{ann, bob, cat} {
		s.at(c.who).char.Level = 6
	}
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	stepTo(s, bob, offEdge(s, pk, 0))
	stepTo(s, cat, offEdge(s, pk, s.encounters[0].Leash+5))
	pass(s, 0.05)
	paceGot(s, ann)
	worth := paceWorth(s, pk)
	if worth == math.Trunc(worth) {
		pk.slots[0].den.kind.XPShare += 0.05
		worth = paceWorth(s, pk)
	}
	for i, sl := range pk.slots {
		if xp, _ := paceGot(s, ann); xp != 0 {
			t.Fatalf("Ann had %d XP with %d still there", xp, len(pk.slots)-i)
		}
		s.defeat(sl.thing, s.now)
	}
	want := int(worth + 1e-9)
	if xp, n := paceGot(s, ann); xp != want || n != 1 {
		t.Errorf("Ann had %d XP in %d parts, want %d in one", xp, n, want)
	}
	if a, b := s.at(ann.who).char.XP, s.at(bob.who).char.XP; a != b {
		t.Errorf("Ann has %d XP and Bob %d", a, b)
	}
	if p := s.at(ann.who); math.Abs(p.packRemainder-(worth-float64(want))) > 1e-6 {
		t.Errorf("%v XP is kept of %v", p.packRemainder, worth)
	}
	if p := s.at(cat.who); p.char.XP != 0 || len(p.packXP) != 0 || p.packRemainder != 0 {
		t.Error("Cat outside the pocket had XP")
	}
}

// A keeper who goes before the last creature falls, on foot or out of the
// game, has the XP of those beaten with them there.
func TestAKeeperWhoLeavesAPackHasTheirXP(t *testing.T) {
	t.Parallel()
	for how, leave := range map[string]func(*Server, *client, *pocket){
		"on foot":         func(s *Server, c *client, pk *pocket) { stepTo(s, c, offEdge(s, pk, 500)); pass(s, 0.1) },
		"out of the game": func(s *Server, c *client, _ *pocket) { s.Leave(c.who) },
	} {
		s := bogServer(t, 1, encounter.Pocket)
		ann := join(t, s, "Ann")
		p := s.at(ann.who)
		p.char.Level = 6
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.05)
		worth := paceWorth(s, pk) - float64(s.tuning().Awards.Enemy)*pk.slots[len(pk.slots)-1].den.kind.XPShare
		for _, sl := range pk.slots[:len(pk.slots)-1] {
			s.defeat(sl.thing, s.now)
		}
		if p.char.XP != 0 || pk.cleared {
			t.Fatalf("%s: %d XP, cleared %v", how, p.char.XP, pk.cleared)
		}
		leave(s, ann, pk)
		if want := int(worth + 1e-9); want < 1 || p.char.XP != want {
			t.Errorf("%s: %d XP, want %d", how, p.char.XP, want)
		}
	}
}

// A keeper well above the zone's levels has less of its XP, and never none; a
// friend within them, in the same fight, has all of theirs.
func TestAKeeperAboveTheZoneHasLessXP(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 2, encounter.Arena)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	low, high := s.at(ann.who), s.at(bob.who)
	low.char.Level, high.char.Level = 6, 9
	pk := s.packs.pockets[0]
	approach(t, s, ann, pk)
	stepTo(s, ann, offEdge(s, pk, 0))
	stepTo(s, bob, offEdge(s, pk, 0))
	pass(s, 0.05)
	worth := paceWorth(s, pk)
	clearOut(s, pk)
	if low.char.XP != int(worth) {
		t.Errorf("the lower keeper had %d XP, want %v", low.char.XP, worth)
	}
	if want := int(0.75 * worth); high.char.XP != want {
		t.Errorf("the higher keeper had %d XP, want %d", high.char.XP, want)
	}
	for _, id := range []string{meadow.ZoneID, crags.ZoneID, bog.ZoneID} {
		tune, z := tuneOf(id), zoneByID(id)
		if tune.XPFor(1, z.MaxLevel) != 1 || tune.XPFor(z.MaxLevel+1, z.MaxLevel) != 1 {
			t.Errorf("%s: a keeper of its levels, or one above, has less", id)
		}
	}
	if k := tuneOf(meadow.ZoneID).XPFor(7, zoneByID(meadow.ZoneID).MaxLevel); k != 0.25 {
		t.Errorf("a keeper of level 7 has %v of the meadow's XP", k)
	}
}

// A zone's boss is not back as fast as its packs, and each has its own time.
func TestABossIsNotBackAsFastAsAPack(t *testing.T) {
	t.Parallel()
	s := bogServer(t, 1, encounter.Pocket, encounter.Arena)
	ann := join(t, s, "Ann")
	for _, pk := range s.packs.pockets {
		approach(t, s, ann, pk)
		want := map[string][2]float64{encounter.Pocket: {60, 90}, encounter.Arena: {180, 300}}[pk.Role]
		if pk.respawn < want[0] || pk.respawn > want[1] {
			t.Errorf("a %s is back after %v s, want %v", pk.Role, pk.respawn, want)
		}
	}
	for _, id := range paceZones {
		tune := tuneOf(id)
		if tune.RespawnOf(encounter.Pocket) != [2]float64{60, 90} || tune.RespawnOf(encounter.Arena) != [2]float64{180, 300} ||
			tune.RespawnOf(encounter.Court) != [2]float64{180, 300} {
			t.Errorf("%s: packs are back in %v s and the boss in %v", id, tune.RespawnOf(encounter.Pocket), tune.RespawnOf(encounter.Arena))
		}
	}
}

// A creature with a loot_chance drops its loot that often, and one without
// it always.
func TestACommonCreatureDropsNowAndThen(t *testing.T) {
	t.Parallel()
	const n = 400
	for _, chance := range []float64{0, 0.3} {
		s := bogServer(t, 1, encounter.Roam)
		ann := join(t, s, "Ann")
		pk := s.packs.pockets[0]
		approach(t, s, ann, pk)
		stepTo(s, ann, offEdge(s, pk, 0))
		pass(s, 0.05)
		pk.slots[0].den.kind.LootChance = nil
		if chance > 0 {
			pk.slots[0].den.kind.LootChance = &chance
		}
		drops, r, th := 0, s.packs.ward.run, first(pk)
		for range n {
			before := s.at(ann.who).kit.Essence
			s.pocketDefeat(r, th)
			if s.at(ann.who).kit.Essence > before {
				drops++
			}
		}
		if want := chance * n; chance == 0 && drops != n || chance > 0 && math.Abs(float64(drops)-want) > 50 {
			t.Errorf("a chance of %v dropped %d times of %d", chance, drops, n)
		}
	}
}

// A keeper who goes on to the next pack is paid for each as it is cleared, no
// sooner and no later.
func TestPackXPStaysWithItsSite(t *testing.T) {
	t.Parallel()
	s := bogServerWith(t, 2, 48, 90, encounter.Pocket, encounter.Pocket)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	a, b := s.packs.pockets[0], s.packs.pockets[1]
	approach(t, s, ann, a)
	stepTo(s, ann, offEdge(s, a, 0))
	approach(t, s, bob, b)
	stepTo(s, bob, offEdge(s, a, 0))
	pass(s, 0.1)
	p := s.at(ann.who)
	for range 2 {
		s.defeat(first(a), s.now)
	}
	stepTo(s, ann, offEdge(s, b, 0))
	pass(s, 0.1)
	if p.inWard != s.packs.ward || p.char.XP != 0 {
		t.Fatal("Ann left the packs")
	}
	for range 2 {
		s.defeat(first(b), s.now)
	}
	clearOut(s, a)
	if p.char.XP != 1 {
		t.Errorf("Ann earned 1 XP at the first site, got %d", p.char.XP)
	}
	want := 1 + int(paceWorth(s, b))
	clearOut(s, b)
	if p.char.XP != want {
		t.Errorf("after both sites Ann has %d XP, want %d", p.char.XP, want)
	}
}

// With two sites a long walk apart, the first timer runs for most of
// the walk out. The keeper never needs to wait for it on the way back.
func TestPaceCountsTimeBeyondClearReach(t *testing.T) {
	t.Parallel()
	tune := bogTune()
	sites := []encounter.Site{{Role: encounter.Roam, Radius: 12}, {Role: encounter.Roam, Radius: 12, X: 1000}}
	p := paceSpellIn(tune, sites, paceFast, rand.New(rand.NewPCG(1, 2)), func(encounter.Creature, bool, *pace) {})
	if p.empty != 0 {
		t.Errorf("spent %.2f%% waiting despite a walk longer than respawn", 100*p.empty)
	}
}
