package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Loot on the ground (#604, docs/architecture.md "Loot on the ground"). A
// zone's leader or boss, and a dungeon's boss, rolls data/gear/catalogue.json
// for each keeper who earned it. The pieces lie on the ground for that keeper
// alone, in player.drops: nobody else is told of them. The material goes to the
// kit at once.
//
// A piece is in exactly one place: on the ground, or in the kit. takeLoot and
// sweepLoot take it from the ground and put it in the kit in one step. A keeper
// who leaves the place, goes down, waits too long or leaves the game has all of
// it, over the pack's size if need be (sweepLoot), and a saved world has it in
// their kit already (wholeKit).

// groundDrop is a piece that lies on the ground for one keeper.
type groundDrop struct {
	id    int
	site  *pocket // nil in a dungeon
	item  loot.Item
	at    [3]float64
	until float64 // when it goes to the kit by itself
}

// The numbers of loot on the ground: placeholders until a playtest.
const (
	lootLies  = 180.0 // seconds a piece lies
	lootReach = 4.0   // blocks from which a keeper picks a piece up
	lootWait  = 8.0   // seconds more a won dungeon waits for them to pick up
	// lootFar is how far from a keeper, along each axis, the ground is
	// searched for a way to where a piece may lie.
	lootFar = 40
	// lootAround is how many places near the creature are enough to choose from.
	lootAround = 80
	// lootSink is how far under a keeper in the air their ground is looked for.
	lootSink = 6
)

// secondWindShare is how much of a keeper's most health the perk Second Wind
// gives back for each enemy beaten: a placeholder.
const secondWindShare = 0.05

// zoneDrops rolls what a zone's leader or boss drops for a keeper.
func (s *Server) zoneDrops(p *player, t *thing, tier loot.Tier) {
	from := loot.FromPackLeader
	if t.loot == gear.FromStrongEnemy {
		from = loot.FromBoss
	}
	pk := t.den().pocket
	before := len(p.drops)
	s.rollDrops(p, t, from, tier, pk.zone.tune.PieceShare, func(x, y, z int) bool {
		at := [3]float64{float64(x) + 0.5, float64(y), float64(z) + 0.5}
		return s.wild(x, z) && pk.holds(at, pk.zone.tune.Leash)
	})
	// Several sites can share a run. Each keeps its own boundary.
	for _, g := range p.drops[before:] {
		g.site = pk
	}
}

// bossDrops rolls what a dungeon's boss drops for a keeper, besides what
// gear.json gives (lootFor).
func (s *Server) bossDrops(r *run, p *player, t *thing) {
	if t.loot != gear.FromBoss && t.loot != gear.FromEndBoss {
		return
	}
	room := r.delve.lay.Rooms[r.delve.room]
	s.rollDrops(p, t, loot.FromBoss, tierOfLevel(t.level), 0, func(x, _, z int) bool {
		return room.Inside([3]float64{float64(x) + 0.5, 0, float64(z) + 0.5}, 1)
	})
}

// tierOfLevel gives the tier of a place that is in no zone, as a dungeon is:
// that of the first zone whose levels reach so high. The raid's is never given.
func tierOfLevel(level int) loot.Tier {
	last := loot.NoTier
	for i, info := range loot.Built().TierList {
		z := zoneByID(info.Zone)
		if info.Raid || z == nil {
			continue
		}
		if last = loot.Tier(i) + loot.MeadowCopper; level <= z.MaxLevel {
			break
		}
	}
	return last
}

// rollDrops rolls the catalogue for a keeper: the material is theirs at once,
// and the pieces lie where lands says one may. share is how much of the
// pieces drop, 0 for all.
func (s *Server) rollDrops(p *player, t *thing, from loot.Source, tier loot.Tier, share float64, lands func(x, y, z int) bool) {
	var holds []progress.Type // an ordinary weapon is of a type they have learned
	for f := range progress.Types {
		if p.char.Has(f) {
			holds = append(holds, f)
		}
	}
	h := loot.Built().Roll(from, tier, holds, s.rand())
	if share > 0 {
		h.Items = slices.DeleteFunc(h.Items, func(loot.Item) bool { return s.rand().Float64() >= share })
	}
	if h.Stuff.Count > 0 {
		kit, f := p.kit.Gather(h.Stuff)
		s.gave(p, kit, f)
	}
	s.layLoot(p, t.pos, h.Items, lands)
}

// layLoot lays pieces on the ground for a keeper, as near from as they can
// walk to. A keeper who is down, or for whom there is no such place, has them
// in the kit.
func (s *Server) layLoot(p *player, from [3]float64, items []loot.Item, lands func(x, y, z int) bool) {
	if len(items) == 0 {
		return
	}
	s.dirty = true
	var places [][3]float64
	if w := s.worldOf(p); w != nil && !p.down {
		places = lootPlaces(w, p.pos, from, lands)
	}
	seed := uint32(s.rand().IntN(1 << 31))
	from[1] += 0.8
	thrown := lootdrop.Fountain(items, from, s.now, seed, func(_, _ float64) float64 { return from[1] })
	told := proto.LootDropped{From: from}
	for i, d := range thrown {
		s.lastID++
		g := &groundDrop{id: s.lastID, item: items[i], until: s.now + lootLies}
		p.drops = append(p.drops, g)
		if len(places) == 0 {
			s.keepLeft(p, g)
			continue
		}
		g.at = freePlace(places, d.To, p.drops[:len(p.drops)-1])
		told.Drops = append(told.Drops, proto.LootDrop{ID: g.id, Item: g.item, To: g.at, At: d.At, Seed: d.Seed})
	}
	if len(told.Drops) > 0 {
		p.out = append(p.out, told)
	}
}

// freePlace gives the place nearest to one wanted that is lootdrop.Gap from
// what lies there already, or the nearest of all where none is.
func freePlace(places [][3]float64, want [3]float64, lie []*groundDrop) [3]float64 {
	best, far := places[0], math.Inf(1)
	for _, at := range places {
		d := flat(at, want)
		if slices.ContainsFunc(lie, func(o *groundDrop) bool { return flat(o.at, at) < lootdrop.Gap }) {
			d += 1000
		}
		if d < far {
			best, far = at, d
		}
	}
	return best
}

// lootPlaces gives places a piece may lie at that a keeper at feet can walk to
// with steps of one block up or down, those near about first: on dry ground, and
// where lands says so. It stops when it has enough near about.
func lootPlaces(w *world.World, feet, about [3]float64, lands func(x, y, z int) bool) (out [][3]float64) {
	stands := func(c [3]int) bool {
		return w.At(c[0], c[1]-1, c[2]).Solid() && !w.At(c[0], c[1], c[2]).Solid() && !w.At(c[0], c[1]+1, c[2]).Solid()
	}
	start, ok := groundUnder(feet, stands)
	if !ok {
		return nil
	}
	seen, next, near := map[[3]int]bool{start: true}, [][3]int{start}, 0
	for len(next) > 0 && near < lootAround {
		c := next[0]
		next = next[1:]
		if !w.At(c[0], c[1], c[2]).Liquid() && lands(c[0], c[1], c[2]) {
			at := [3]float64{float64(c[0]) + 0.5, float64(c[1]), float64(c[2]) + 0.5}
			out = append(out, at)
			if flat(at, about) <= 6 {
				near++
			}
		}
		for _, step := range [...][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			for _, dy := range [...]int{0, 1, -1} {
				n := [3]int{c[0] + step[0], c[1] + dy, c[2] + step[1]}
				if seen[n] || max(n[0]-start[0], start[0]-n[0], n[2]-start[2], start[2]-n[2]) > lootFar || !stands(n) {
					continue
				}
				// Room for the head over the step, on its lower side.
				if low := map[int][3]int{1: c, -1: n}[dy]; dy != 0 && w.At(low[0], low[1]+2, low[2]).Solid() {
					continue
				}
				seen[n] = true
				next = append(next, n)
			}
		}
	}
	return out
}

// groundUnder gives the cell a keeper stands in: theirs, one beside it at an
// edge, or the one under them in a jump.
func groundUnder(feet [3]float64, stands func([3]int) bool) ([3]int, bool) {
	c := [3]int{int(math.Floor(feet[0])), int(math.Floor(feet[1] + 0.01)), int(math.Floor(feet[2]))}
	for _, by := range [...][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		if n := [3]int{c[0] + by[0], c[1], c[2] + by[1]}; stands(n) {
			return n, true
		}
	}
	for dy := 1; dy <= lootSink; dy++ {
		if n := [3]int{c[0], c[1] - dy, c[2]}; stands(n) {
			return n, true
		}
	}
	return c, false
}

// worldOf gives the blocks round a keeper where loot can lie: the land's or
// their dungeon run's.
func (s *Server) worldOf(p *player) *world.World {
	if r := s.runOf(p); r != nil && r.delve != nil {
		return r.delve.w
	}
	if p.in == proto.Land {
		return s.world
	}
	return nil
}

// takeLoot picks a piece up for a keeper: only their own, only one that still
// lies there, and only from near. A full pack leaves it lying.
func (s *Server) takeLoot(p *player, id int) {
	note := func(n int) { p.out = append(p.out, proto.LootNote{Note: n, ID: id}) }
	i := slices.IndexFunc(p.drops, func(g *groundDrop) bool { return g.id == id })
	if i < 0 {
		note(proto.LootNone)
		return
	}
	g := p.drops[i]
	if p.down || apart3(p.pos, g.at) > lootReach {
		note(proto.LootFar)
		return
	}
	kit, f, err := p.kit.Take(s.gearTuning(), g.item, false)
	if err != nil {
		note(proto.LootFull)
		return
	}
	p.drops = slices.Delete(p.drops, i, i+1)
	note(proto.LootTaken)
	s.gave(p, kit, f)
}

// keepLeft puts a piece that a keeper left lying in their kit, over the pack's
// size if need be.
func (s *Server) keepLeft(p *player, g *groundDrop) {
	kit, f, _ := p.kit.Take(s.gearTuning(), g.item, true) // over: never refused
	p.drops = slices.DeleteFunc(p.drops, func(o *groundDrop) bool { return o == g })
	p.out = append(p.out, proto.LootNote{Note: proto.LootKept, ID: g.id})
	s.gave(p, kit, f)
}

// sweepLoot puts all that lies for a keeper in their kit: they leave the
// place, or cannot pick it up.
func (s *Server) sweepLoot(p *player) {
	for _, g := range slices.Clone(p.drops) {
		s.keepLeft(p, g)
	}
}

// lootTick puts what lies too long in its keeper's kit, and all of a keeper's
// who is down.
func (s *Server) lootTick() {
	for _, p := range s.players {
		for _, g := range slices.Clone(p.drops) {
			if p.down || g.until <= s.now || g.site != nil && !g.site.joined(p.pos) {
				s.keepLeft(p, g)
			}
		}
	}
}

// wholeKit gives a keeper's kit as a saved world has it: with what lies on
// the ground for them.
func (s *Server) wholeKit(p *player) gear.Kit {
	kit := p.kit
	for _, g := range p.drops {
		kit, _, _ = kit.Take(s.gearTuning(), g.item, true)
	}
	return kit
}

// gave gives a keeper a kit with something found in it, tells them, and counts
// it in their dungeon run's haul.
func (s *Server) gave(p *player, kit gear.Kit, f gear.Found) {
	s.keepKit(p, kit)
	s.diaryLoot(p, f)
	p.out = append(p.out, proto.Found{Found: f})
	p.toldGear(proto.ActNone, 0, proto.Kept)
	if r := s.runOf(p); r != nil && r.delve != nil {
		if h := r.delve.hauls[p]; h != nil {
			h.add(f)
		}
	}
}

// wears says whether a keeper wears a piece with a perk.
func (p *player) wears(perk string) bool {
	return slices.ContainsFunc(p.kit.Pieces, func(o gear.Piece) bool { return o.Perk == perk && p.kit.IsWorn(o.ID) })
}

// secondWind gives some health back to each keeper of a beaten creature's
// fight who wears the perk (#604), once however many pieces have it.
func (s *Server) secondWind(r *run, t *thing) {
	if r == nil {
		return
	}
	for _, p := range r.players {
		if !p.down && p.health > 0 && t.minds(p) && p.wears(loot.SecondWind) {
			s.mend(p, p, int(math.Ceil(float64(p.most())*secondWindShare)))
		}
	}
}
