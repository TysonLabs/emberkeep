package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// The Nature Elemental (#325): the end boss of the Elemental's Garden, in
// its arena, the end dungeon's last room. It is a grumpy, jealous
// guardian of the Spring Ember, rooted in the far half of the arena. It
// fights in three phases, each from a share of its health (the dungeon
// file's boss.phases), and never goes back to one:
//
//   - Roots: Root Sweep, a wide fan towards a keeper, and Root Slam, a
//     circle under each keeper. Its seedlings rise as the fight starts.
//   - Thorns: thorn walls across the arena, each with a gap to walk
//     through, and Bloom Blast, a great circle round it; while it charges
//     the blast its gold weak spot glows, and a hit then takes boss.weak
//     times the harm.
//   - Blossom: Falling Petals, circles round each keeper, and Blossom
//     Mending: it heals in a blossom-pink patch, more for each seedling
//     still growing.
//
// Every shape leaves room to stand: a fan has its back, walls their gaps,
// the blast its outside, the petals the ground between them. Its numbers
// are the file's, made stronger only for a bigger party (End.Party).
// Seedlings are things of the run with no brain: they never attack or
// move, and a keeper may break them (Let them grow; Root and branch).

// bossFight is the end boss's fight.
type bossFight struct {
	t     *thing
	e     *dungeon.End
	phase int // proto.PhaseRoots, PhaseThorns or PhaseBlossom
	turn  int // how many attacks it started in this phase
	// weak and mend are when its weak spot glows and when it heals, from
	// and until; mendAt is where it heals, mendHeal how much it heals in
	// all, and mended how much of that it has healed.
	weak, mend [2]float64
	mendAt     [3]float64
	mendHeal   int
	mended     int
	// toldWeak and toldMend: the banners show once a fight.
	toldWeak, toldMend bool
	seedlings          []*thing
	grown, broken      int
	// aimed is when it last aimed an attack at each keeper (#326).
	aimed map[*player]float64
}

// endOf gives the tier's end dungeon, with its boss's numbers.
func (s *Server) endOf() *dungeon.End { return &s.tier().End }

// spawnBoss brings the end boss out in its arena, at the moment its spawn
// cue starts, with its seedlings risen round the middle, for a party of
// so many keepers.
func (s *Server) spawnBoss(r *run, at float64) {
	dv := r.delve
	e := s.endOf()
	place := dv.lay.Rooms[dv.room]
	party := e.Party(dv.size) // the party at the start (#326)
	health := max(1, int(math.Round(float64(e.Boss.Health)*party)))
	s.lastID++
	bf := &bossFight{e: e}
	t := &thing{
		in: r.in, id: s.lastID, kind: proto.NatureElemental, pos: place.Spots[0], yaw: -math.Pi / 2,
		health: health, most: health, girth: foes[proto.NatureElemental].girth, since: at, run: r,
		loot: gear.FromEndBoss, level: e.LevelOf(place.Room.Foes[0]),
		brain: &brain{at: at + sparCue, ready: at + sparCue + e.Boss.Pause, rooted: true, wait: e.Boss.Pause, boss: bf},
	}
	bf.t = t
	dv.boss, dv.arena.boss = bf, t
	s.things = append(s.things, t)
	r.foes = append(r.foes, t)
	s.tellIn(r.in, nil, t.said())
	seed := max(1, int(math.Round(float64(e.Boss.SeedlingHealth)*party)))
	for _, g := range place.Grows[:min(e.Boss.Seedlings, len(place.Grows))] {
		s.lastID++
		sd := &thing{in: r.in, id: s.lastID, kind: proto.Seedling, pos: g, yaw: math.Atan2(t.pos[2]-g[2], t.pos[0]-g[0]),
			health: seed, most: seed, girth: foes[proto.Seedling].girth, since: at, run: r, level: e.FoeLevel}
		bf.seedlings = append(bf.seedlings, sd)
		s.things = append(s.things, sd)
		s.tellIn(r.in, nil, sd.said())
	}
	bf.grown = len(bf.seedlings)
	tellParty(r, proto.DungeonNote{Note: proto.NoteBoss, At: at})
	s.tellBoss(bf)
}

// tellBoss tells the keepers in the boss's run how it is doing.
func (s *Server) tellBoss(bf *bossFight) {
	t := bf.t
	tellParty(t.run, proto.Boss{ID: t.id, Kind: t.kind, Phase: bf.phase, Health: t.health,
		Weak: bf.weak, Mend: bf.mend, MendAt: bf.mendAt, MendRadius: bf.e.Boss.Mend.Radius})
}

// tellMiniBoss tells the keepers in a run that a mini-boss came out, for
// its bar at the top.
func tellMiniBoss(t *thing) {
	tellParty(t.run, proto.Boss{ID: t.id, Kind: t.kind, Phase: -1, Health: t.health})
}

// bossThink is the end boss's turn: its phase follows its health, its
// mending goes on, and when its last attack's pause is over it starts the
// next of its phase's patterns, aiming targeted ones round the party.
func (s *Server) bossThink(t *thing) {
	b, bf, r := t.brain, t.brain.boss, t.run
	s.nextPhase(bf)
	s.mendOn(bf)
	if b.attack != nil || t.staggered(s.now) || s.now < b.ready || s.now < bf.mend[1] || s.now < r.calm {
		return
	}
	pats := bf.e.Boss.Attacks
	switch bf.phase {
	case proto.PhaseRoots:
		if bf.turn%2 == 0 {
			p := s.bossAim(t) // targeted attacks go round the party (#326)
			if p == nil {
				return
			}
			s.rootSweep(t, pats[dungeon.PatternSweep], p)
		} else {
			s.rootSlam(t, pats[dungeon.PatternSlam])
		}
	case proto.PhaseThorns:
		if bf.turn%3 == 2 {
			s.bloomBlast(t, pats[dungeon.PatternBlast])
		} else {
			p := s.bossAim(t)
			if p == nil {
				return
			}
			s.thornWalls(t, pats[dungeon.PatternWalls], p)
		}
	default:
		if bf.turn%3 == 1 && t.health < t.most {
			s.blossomMending(t)
		} else {
			p := s.bossAim(t)
			if p == nil {
				return
			}
			s.fallingPetals(t, pats[dungeon.PatternPetals], p)
		}
	}
	bf.turn++
}

// nextPhase moves the boss to the phase its health is in, telling the
// keepers. It never goes back: mending does not undo a phase.
func (s *Server) nextPhase(bf *bossFight) {
	t := bf.t
	next := bf.phase
	for i, share := range bf.e.Boss.Phases {
		if float64(t.health) <= share*float64(t.most) {
			next = max(next, i+1)
		}
	}
	if next == bf.phase {
		return
	}
	bf.phase, bf.turn = next, 0
	note := proto.NoteThorns
	if next == proto.PhaseBlossom {
		note = proto.NoteBlossom
	}
	tellParty(t.run, proto.DungeonNote{Note: note, At: s.now})
	s.tellBoss(bf)
}

// windUpOf gives how much later than its attack's own wind-up a pattern
// hits: its file's wind-up, never under the spring tier's floor.
func windUpOf(a *creature.Attack, p dungeon.Pattern) float64 {
	return max(p.WindUp, dungeon.MinWindUp) - a.WindUp
}

// rootSweep is a wide fan from the boss towards a keeper: behind it and
// to its sides are safe.
func (s *Server) rootSweep(t *thing, p dungeon.Pattern, at *player) {
	a := creature.ElementalSweep
	facing := math.Atan2(at.pos[2]-t.pos[2], at.pos[0]-t.pos[0])
	area := combat.Area{Form: combat.Sector, At: t.pos, Facing: facing, Radius: p.Radius, Arc: p.Arc * math.Pi / 180}
	s.startAttack(t, a, facing, []combat.Area{area}, windUpOf(a, p), p.Harm)
}

// rootSlam is a circle under each keeper who is up, where they stand as
// it starts: stepping out of it is safe.
func (s *Server) rootSlam(t *thing, p dungeon.Pattern) {
	a := creature.ElementalSlam
	var areas []combat.Area
	for _, o := range t.run.players {
		if t.run.up(o) && !walled(o, t) {
			areas = append(areas, combat.Area{Form: combat.Circle, At: [3]float64{o.pos[0], t.pos[1], o.pos[2]}, Radius: p.Radius,
				Facing: math.Atan2(o.pos[2]-t.pos[2], o.pos[0]-t.pos[0])})
		}
	}
	if len(areas) == 0 {
		return // his room holds only the fallen
	}
	s.startAttack(t, a, t.yaw, areas, windUpOf(a, p), p.Harm)
}

// thornWalls are walls of thorns across the arena, one at the keeper and
// the others nearer the way in, each with a gap to walk through. The gaps
// change place from one to the next, so a keeper walks to find them.
func (s *Server) thornWalls(t *thing, p dungeon.Pattern, at *player) {
	a := creature.ThornWalls
	place := t.run.delve.lay.Rooms[t.run.delve.room]
	x0, x1 := place.Lo[0], place.Hi[0]
	bf := t.brain.boss
	var areas []combat.Area
	for i := range p.Count {
		z := at.pos[2] - float64(i)*(p.Width+p.Gap+1)
		z = math.Max(place.Lo[1]+p.Width, math.Min(z, t.pos[2]-t.girth-p.Width))
		// The gap's middle: a third of the way across, from one side or
		// the other, turn by turn and wall by wall.
		side := float64(1 - 2*((bf.turn+i)%2))
		gap := (x0+x1)/2 + side*(x1-x0)/6
		lo, hi := gap-p.Gap/2, gap+p.Gap/2
		if lo > x0 {
			areas = append(areas, combat.Area{Form: combat.Strip, At: [3]float64{x0, t.pos[1], z}, Facing: 0, Length: lo - x0, Width: p.Width})
		}
		if hi < x1 {
			areas = append(areas, combat.Area{Form: combat.Strip, At: [3]float64{hi, t.pos[1], z}, Facing: 0, Length: x1 - hi, Width: p.Width})
		}
	}
	s.startAttack(t, a, t.yaw, areas, windUpOf(a, p), p.Harm)
}

// bloomBlast is a great circle round the boss. While it charges, the
// boss glows gold: any hit on it then takes more (weakened).
func (s *Server) bloomBlast(t *thing, p dungeon.Pattern) {
	a := creature.BloomBlast
	bf := t.brain.boss
	area := combat.Area{Form: combat.Circle, At: t.pos, Facing: t.yaw, Radius: p.Radius}
	s.startAttack(t, a, t.yaw, []combat.Area{area}, windUpOf(a, p), p.Harm)
	bf.weak = [2]float64{s.now, t.brain.hitAt()}
	if !bf.toldWeak {
		bf.toldWeak = true
		tellParty(t.run, proto.DungeonNote{Note: proto.NoteWeak, At: s.now})
	}
	s.tellBoss(bf)
}

// petalRing is how far from a keeper the petals round them fall, in
// blocks: their middles, so that the ground between them is safe.
const petalRing = 4.2

// fallingPetals are circles of petals: one under each keeper who is up,
// and the rest round the nearest one, with room between.
func (s *Server) fallingPetals(t *thing, p dungeon.Pattern, at *player) {
	a := creature.FallingPetals
	place := t.run.delve.lay.Rooms[t.run.delve.room]
	var areas []combat.Area
	add := func(x, z float64) {
		c := place.Keep([3]float64{x, t.pos[1], z}, p.Radius)
		areas = append(areas, combat.Area{Form: combat.Circle, At: c, Radius: p.Radius})
	}
	for _, o := range t.run.players {
		if t.run.up(o) && len(areas) < p.Count {
			add(o.pos[0], o.pos[2])
		}
	}
	rest := p.Count - len(areas)
	for i := range rest {
		ang := float64(t.brain.boss.turn) + 2*math.Pi*float64(i)/float64(rest)
		add(at.pos[0]+petalRing*math.Cos(ang), at.pos[2]+petalRing*math.Sin(ang))
	}
	s.startAttack(t, a, t.yaw, areas, windUpOf(a, p), p.Harm)
}

// blossomMending heals the boss in a blossom-pink patch round it, over
// the mend's seconds: its heal, and more for each seedling still growing.
func (s *Server) blossomMending(t *thing) {
	bf := t.brain.boss
	m := bf.e.Boss.Mend
	bf.mend = [2]float64{s.now, s.now + m.Seconds}
	bf.mendAt, bf.mended = t.pos, 0
	bf.mendHeal = m.Heal + m.PerSeedling*len(bf.seedlings)
	t.brain.ready = bf.mend[1] + bf.e.Boss.Pause
	if !bf.toldMend {
		bf.toldMend = true
		tellParty(t.run, proto.DungeonNote{Note: proto.NoteMend, At: s.now})
	}
	s.tellBoss(bf)
}

// mendOn heals the boss as far as its mending has gone by now, a step a
// second, and tells the keepers each step. Hits while it mends still
// take health.
func (s *Server) mendOn(bf *bossFight) {
	if bf.mend[1] == 0 || bf.mendHeal == 0 {
		return
	}
	t := bf.t
	secs := bf.mend[1] - bf.mend[0]
	steps := math.Ceil(secs)
	done := math.Min(steps, math.Floor(s.now-bf.mend[0]))
	want := int(math.Round(float64(bf.mendHeal) * done / steps))
	if gain := want - bf.mended; gain > 0 {
		bf.mended = want
		t.health = min(t.most, t.health+gain)
		s.diaryMended(t) // #622
		s.tellBoss(bf)
	}
	if s.now >= bf.mend[1] {
		bf.mendHeal = 0
	}
}

// glowing says whether a creature is the end boss and glows gold at a
// moment: its Bloom Blast charges, and any blow on it does more.
func glowing(t *thing, at float64) bool {
	if t.brain == nil || t.brain.boss == nil {
		return t.opened(at) // from the Old Keeper's arrow (#485)
	}
	bf := t.brain.boss
	return at >= bf.weak[0] && at <= bf.weak[1]
}

// weakened gives the harm of a blow that lands on a creature at a moment:
// more on one that glows, else more on one that is staggered.
func weakened(t *thing, harm int, at float64) int {
	if glowing(t, at) {
		if t.brain == nil || t.brain.boss == nil {
			return int(math.Round(float64(harm) * openHarm)) // #485
		}
		return int(math.Round(float64(harm) * t.brain.boss.e.Boss.Weak))
	}
	if t.staggered(at) {
		return int(math.Round(float64(harm) * t.poise.harm)) // #639
	}
	return harm
}

// seedlingBroken is one of the boss's seedlings beaten: it is gone, and
// the run keeps it for the challenges.
func (s *Server) seedlingBroken(r *run, t *thing) {
	bf := r.delve.boss
	if bf == nil {
		return
	}
	bf.seedlings = slices.DeleteFunc(bf.seedlings, func(o *thing) bool { return o == t })
	bf.broken++
}

// clearSeedlings takes away the seedlings left, as the boss is calmed or
// the run ends.
func (s *Server) clearSeedlings(r *run) {
	bf := r.delve.boss
	if bf == nil {
		return
	}
	for _, t := range bf.seedlings {
		s.removeThing(t)
		s.tellIn(r.in, nil, proto.Vanished{ID: t.id, At: s.now, Fade: true})
	}
	bf.seedlings = nil
}
