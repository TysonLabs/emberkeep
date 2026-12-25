package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Monsters in the open world: the Keep's wards (part K9, #443,
// docs/keep.md "Monsters in the open world", data/keep/wards.json).
//
// A ward is a place of the Keep on the land with creatures of its own
// levels. It sleeps, with no creatures and no cost, until a keeper comes
// within its wake reach; then its creatures come out at its spawn points,
// as many as the caps allow (most in a ward, most awake in the Keep). An
// awake ward is a run on the land: its keepers are those who stand in it,
// joining and leaving as they walk in and out, and its creatures think,
// target, telegraph and harm as a dungeon run's do. Only the keepers near
// it (its watch reach) are told of its creatures (interest management):
// a keeper who comes near is told of each, one who goes away sees them
// go. A creature walks on the ward's floors, a block up or down at a
// step, and never leaves its ward, so none ever comes into the
// Hearthyard. A defeated creature comes back after a while, at its spawn
// point, when no keeper stands on it. With nobody in it for a while its
// creatures are whole again; with nobody near it for longer it sleeps.
//
// A keeper whose health is gone in a ward is downed, as in a dungeon: a
// friend who stands by long enough helps them up where they knelt.
// Alone, or when no friend comes in time, they wake in the Hearthyard
// with their health whole. Nothing is lost. A keeper out of every ward
// for a while is whole again.

// keepWard is one of the Keep's wards on the land, in the world's blocks.
type keepWard struct {
	name    string
	outline [][2]float64 // x and z; the last joins the first
	lo, hi  float64      // its floors' heights: a keeper's feet in it are in this range
	levels  [2]int
	slots   []*wardSlot

	run   *run      // its run while it is awake; nil asleep
	watch []*player // who is told of its creatures, by number
	// left is when the last keeper went out of its wake reach, while it
	// is awake and nobody is in it; empty says nobody is.
	left  float64
	empty bool
	// lastIn is when a keeper last stood in it, and whole whether its
	// creatures were made whole since.
	lastIn float64
	whole  bool

	// packs is set for the one ward that is no part of the Keep: every
	// encounter pocket of the land (pockets.go, #567). It uses run and
	// watch, and none of the rest: its name and levels are those of the zone
	// each keeper is in.
	packs *landPacks
}

// wardSlot is one creature of a ward: what it is and where it comes out,
// and the creature out now, or when it may come out again.
type wardSlot struct {
	kind         int    // its proto kind
	kindID       string // its kind's id in the dungeons' file, for bounties
	enemy        dungeon.Enemy
	level        int
	health, harm float64 // its band's (dungeon.Tier.Band)
	loot         gear.Source
	at           [3]float64 // its spawn point: the middle of a column, its feet on the floor
	thing        *thing
	back         float64 // with no thing: when it may come out
	den          *den    // a creature of an encounter pocket's (pockets.go), nil in the Keep
}

// wardRules gives the wards' rules: the game's, or a test's.
func (s *Server) wardRules() *keepplan.Wards {
	if s.wardsRules != nil {
		return s.wardsRules
	}
	w, err := keepplan.ShippedWards()
	if err != nil {
		panic(err) // the shipped file is checked by its tests
	}
	return w
}

// makeWards places the Keep's wards on the land, once: their outlines in
// the world's blocks and each spawn point on its floor.
func (s *Server) makeWards() {
	if s.wardsMade {
		return
	}
	s.wardsMade = true
	if !s.land.HasKeep() {
		return // no wards, and no chests
	}
	rules := s.wardRules()
	ox, oy, oz := s.land.KeepOrigin()
	tier := s.tier()
	for _, w := range rules.Wards {
		kw := &keepWard{name: w.Name, levels: w.Levels, lo: float64(oy + w.Y[0]), hi: float64(oy + w.Y[1])}
		for _, p := range w.Points {
			kw.outline = append(kw.outline, [2]float64{float64(ox) + p[0], float64(oz) + p[1]})
		}
		for _, sl := range w.Slots() {
			x, z := float64(ox)+sl.At[0]+0.5, float64(oz)+sl.At[1]+0.5
			y, ok := s.floorIn(kw, x, z)
			if !ok {
				continue // no floor there in this world: that creature stays away
			}
			health, harm := tier.Band(sl.Level)
			loot := gear.FromEnemy
			if sl.Loot == dungeon.LootStrong {
				loot = gear.FromStrongEnemy
			}
			kw.slots = append(kw.slots, &wardSlot{
				kind: kindNumbers[sl.Kind], kindID: sl.Kind, enemy: tier.Enemies[sl.Kind], level: sl.Level,
				health: health, harm: harm, loot: loot, at: [3]float64{x, y, z},
			})
		}
		s.keepWards = append(s.keepWards, kw)
	}
	s.makeChests()
}

// floorIn finds the highest floor in a ward's range in the column of a
// place: a solid block under it and room for a body over it.
func (s *Server) floorIn(kw *keepWard, x, z float64) (float64, bool) {
	cx, cz := int(math.Floor(x)), int(math.Floor(z))
	for y := int(kw.hi); y >= int(kw.lo); y-- {
		if s.standable(cx, y, cz) {
			return float64(y), true
		}
	}
	return 0, false
}

// standable says whether a creature's feet may be at a block: solid under
// it, and room for a body two blocks high.
func (s *Server) standable(x, y, z int) bool {
	w := s.world
	return w.At(x, y-1, z).Solid() && !w.At(x, y, z).Solid() && !w.At(x, y+1, z).Solid()
}

// holds says whether a keeper stands in a ward.
func (kw *keepWard) holds(pos [3]float64) bool {
	return pos[1] >= kw.lo-0.5 && pos[1] <= kw.hi+0.5 && keepplan.Inside(kw.outline, pos[0], pos[2])
}

// reach gives how far a place is from a ward: across from its outline or
// up or down from its floors, whichever is farther; 0 in it.
func (kw *keepWard) reach(pos [3]float64) float64 {
	up := max(0, kw.lo-pos[1], pos[1]-kw.hi)
	return max(up, keepplan.Reach(kw.outline, pos[0], pos[2]))
}

// awake counts the creatures out in every ward.
func (s *Server) awake() int {
	n := 0
	for _, kw := range s.keepWards {
		if kw.run != nil {
			n += len(kw.run.foes)
		}
	}
	return n
}

// wardTick moves the wards on to now: each wakes, sleeps, takes in and
// lets out keepers, tells those near it of its creatures, helps up or
// sends home its downed keepers and heals its creatures; then creatures
// come out where they may, and keepers out of every ward rest.
func (s *Server) wardTick() {
	s.makeWards()
	rules := s.wardRules()
	for _, kw := range s.keepWards {
		s.wardMoveOn(kw, rules)
	}
	s.wardSpawns(rules)
	// Rest: only a keeper who left a ward or the packs (restAt set) is made
	// whole, and once; a keeper hurt anywhere else heals as before. A world
	// with no Keep has no wards of its own, but its packs' keepers rest too.
	for _, p := range s.players {
		if p.restAt == 0 || s.now < p.restAt || !p.here || p.in != proto.Land || p.inWard != nil || p.down {
			continue
		}
		p.restAt = 0
		if p.health < p.most() {
			p.health = p.most()
			s.tellIn(proto.Land, nil, p.vitals())
		}
	}
}

// wardMoveOn moves one ward on to now.
func (s *Server) wardMoveOn(kw *keepWard, rules *keepplan.Wards) {
	var in, watch []*player
	near := 0
	for _, p := range s.players {
		if !p.here || p.in != proto.Land {
			continue
		}
		d := kw.reach(p.pos)
		if d > rules.WatchReach && !s.wardsTellAll {
			continue
		}
		watch = append(watch, p)
		if d <= rules.WakeReach {
			near++
		}
		if d == 0 && kw.holds(p.pos) {
			in = append(in, p)
		}
	}
	if kw.run == nil {
		if near == 0 {
			return
		}
		s.wake(kw, near)
	}
	s.setWatch(kw, watch)
	s.setKeepers(kw, in)
	r := kw.run
	s.rise(r)
	s.revives(r)
	s.sendHome(kw, rules)
	if len(r.players) > 0 {
		kw.lastIn, kw.whole = s.now, false
	} else if !kw.whole && s.now >= kw.lastIn+rules.HealAfter {
		s.healWard(kw)
	}
	switch {
	case near > 0:
		kw.empty = false
	case !kw.empty:
		kw.empty, kw.left = true, s.now
	case s.now >= kw.left+rules.SleepAfter:
		s.sleep(kw)
	}
}

// wake makes a ward's run: its creatures come out in wardSpawns, as the
// caps allow.
func (s *Server) wake(kw *keepWard, near int) {
	kw.run = &run{in: proto.Land, kw: kw, ticked: s.now}
	kw.empty, kw.lastIn, kw.whole = false, s.now, true
	for _, sl := range kw.slots {
		sl.thing, sl.back = nil, s.now
	}
	kw.run.near = near
}

// sleep ends a ward's run: its keepers leave it, and its creatures go.
func (s *Server) sleep(kw *keepWard) {
	r := kw.run
	for _, p := range slices.Clone(r.players) {
		s.leaveWard(p)
	}
	for _, t := range r.foes {
		s.removeThing(t)
		s.tellOf(r, proto.Vanished{ID: t.id, At: s.now})
	}
	r.foes = nil
	for _, sl := range kw.slots {
		sl.thing, sl.back = nil, 0
	}
	kw.run, kw.watch = nil, nil
}

// setWatch makes a ward's watchers those near it now: a keeper who comes
// near is told of each of its creatures, and one who went away on the
// land sees them go. One who left the land or the server has had their
// world's things taken away already.
func (s *Server) setWatch(kw *keepWard, watch []*player) {
	r := kw.run
	for _, p := range kw.watch {
		if !slices.Contains(watch, p) && p.here && p.in == proto.Land {
			for _, t := range r.foes {
				p.out = append(p.out, proto.Vanished{ID: t.id, At: s.now})
			}
		}
	}
	for _, p := range watch {
		if !slices.Contains(kw.watch, p) {
			for _, t := range r.foes {
				p.out = append(p.out, t.said())
				p.out = append(p.out, s.thingStates(t)...)
			}
		}
	}
	kw.watch = watch
}

// unwatch forgets a keeper who left the land or the server in every
// ward's watchers, so coming back tells them of its creatures again.
func (s *Server) unwatch(p *player) {
	for _, kw := range s.wardsOnLand() {
		kw.watch = slices.DeleteFunc(kw.watch, func(o *player) bool { return o == p })
	}
}

// watchAt updates which awake wards a keeper sees after the server moves
// them, without waiting for the next ward tick.
func (s *Server) watchAt(p *player, rules *keepplan.Wards) {
	for _, kw := range s.wardsOnLand() {
		if kw.run == nil {
			continue
		}
		watch := slices.DeleteFunc(slices.Clone(kw.watch), func(o *player) bool { return o == p })
		if kw.packs != nil && kw.packs.watches(p.pos) || kw.packs == nil && (s.wardsTellAll || kw.reach(p.pos) <= rules.WatchReach) {
			watch = append(watch, p)
			slices.SortFunc(watch, func(a, b *player) int { return a.number - b.number })
		}
		s.setWatch(kw, watch)
	}
}

// setKeepers makes a ward's keepers those who stand in it now. A keeper
// who is down stays until they are up or sent home: they cannot walk out.
func (s *Server) setKeepers(kw *keepWard, in []*player) {
	r := kw.run
	for _, p := range slices.Clone(r.players) {
		if !p.down && !slices.Contains(in, p) {
			s.leaveWard(p)
		}
	}
	for _, p := range in {
		if p.inWard == kw {
			continue
		}
		if p.inWard != nil {
			s.leaveWard(p)
		}
		p.inWard = kw
		if kw.packs != nil {
			p.packZone = nil // packZones tells them which
		} else {
			p.out = append(p.out, proto.WardState{Name: kw.name, Levels: kw.levels})
			s.tellFallen(r, p)
			s.countReach(p, kw)
		}
		r.players = append(r.players, p)
		slices.SortFunc(r.players, func(a, b *player) int { return a.number - b.number })
	}
}

// leaveWard takes a keeper out of their ward's run: they walked out, were
// sent home, left the land or the server, or the ward slept. A keeper
// who was down (who left the land or the server) is whole again.
func (s *Server) leaveWard(p *player) { s.outOfWard(p, false) }

// outOfWard takes a keeper out of their ward's run, and tells them; home
// says they woke in the Hearthyard after a fall.
func (s *Server) outOfWard(p *player, home bool) {
	kw := p.inWard
	if kw == nil {
		return
	}
	s.sweepLoot(p) // #604
	p.inWard = nil
	p.echo.leaves = nil // #486
	if p.here && p.in == proto.Land {
		p.out = append(p.out, proto.WardState{Home: home})
	}
	if r := kw.run; r != nil {
		r.players = slices.DeleteFunc(r.players, func(o *player) bool { return o == p })
	}
	s.untaunt(p)
	p.restAt = s.now + s.wardRules().RestAfter
	if p.down {
		p.resetVitals()
		if p.here {
			s.tellIn(p.in, nil, p.vitals())
		}
	}
	s.payPacks(p, nil, p.pos)
}

// wardSpawns brings out the creatures whose time has come, ward by ward,
// while the caps allow and nobody stands on their spawn point.
func (s *Server) wardSpawns(rules *keepplan.Wards) {
	awake := s.awake()
	for _, kw := range s.keepWards {
		r := kw.run
		if r == nil {
			continue
		}
		for _, sl := range kw.slots {
			if sl.thing != nil || s.now < sl.back || awake >= rules.MostAwake || len(r.foes) >= rules.MostInWard {
				continue
			}
			if s.keeperNear(sl.at, rules.SpawnClear) {
				continue
			}
			s.spawnSlot(kw, sl, rules)
			awake++
		}
		r.near = 0
	}
}

// keeperNear says whether a keeper on the land stands within reach of a
// place.
func (s *Server) keeperNear(at [3]float64, reach float64) bool {
	for _, p := range s.players {
		if p.here && p.in == proto.Land && flat(p.pos, at) < reach && math.Abs(p.pos[1]-at[1]) < 8 {
			return true
		}
	}
	return false
}

// spawnSlot brings a ward's creature out at its spawn point: as strong as
// its level's band, and stronger for the keepers in the ward (or, as it
// wakes, near it), at most four counted. It stays that strong while it
// lives.
func (s *Server) spawnSlot(kw *keepWard, sl *wardSlot, rules *keepplan.Wards) {
	r := kw.run
	n := max(len(r.players), r.near)
	party := rules.PartyHealth[max(1, min(n, len(rules.PartyHealth)))-1]
	health := max(1, int(math.Round(float64(sl.enemy.Health)*sl.health*party)))
	s.lastID++
	i := len(r.foes)
	// It faces the ward's middle.
	var mx, mz float64
	for _, p := range kw.outline {
		mx, mz = mx+p[0], mz+p[1]
	}
	mx, mz = mx/float64(len(kw.outline)), mz/float64(len(kw.outline))
	t := &thing{
		in: proto.Land, id: s.lastID, kind: sl.kind, pos: sl.at,
		yaw:    math.Atan2(mz-sl.at[2], mx-sl.at[0]),
		health: health, most: health, girth: foes[sl.kind].girth, since: s.now, run: r,
		power: sl.harm, loot: sl.loot, level: sl.level, slot: sl,
		brain: &brain{at: s.now + sparCue, turn: float64(1 - 2*(i%2)),
			harm: sl.enemy.Harm, speed: sl.enemy.Speed, reach: sl.enemy.Range, wait: sl.enemy.Wait},
	}
	sl.thing = t
	s.things = append(s.things, t)
	r.foes = append(r.foes, t)
	s.tellOf(r, t.said())
}

// wardDefeat is a ward's creature beaten: every keeper in the ward gets
// the enemy's XP and rolls their own drop for its level (part K10,
// keeploot.go), its defeat counts on their bounties, and it comes back at
// its spawn point after a while.
func (s *Server) wardDefeat(r *run, t *thing) {
	if r.kw.packs != nil {
		s.pocketDefeat(r, t)
		return
	}
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	kind := ""
	if sl := t.slot; sl != nil {
		kind = sl.kindID
		if sl.thing == t {
			sl.thing, sl.back = nil, s.now+s.wardRules().BackAfter
		}
	}
	for _, p := range r.players {
		g := p.char.Gain(s.tuning(), s.tuning().Awards.Enemy)
		s.gained(p, g, xpFrom{proto.XPEnemy, t.pos})
		s.wardDrop(p, t)
	}
	s.echoWon(r, echoCreature(t)) // #486
	s.countDefeat(r, kind)
}

// healWard makes a ward's creatures whole, with nobody in it to fight
// them, and tells those near it.
func (s *Server) healWard(kw *keepWard) {
	kw.whole = true
	for _, t := range kw.run.foes {
		b := t.brain
		b.target, b.taunt, b.tauntUntil = nil, nil, 0
		t.poise = poise{}
		if t.health < t.most {
			t.health = t.most
			s.tellOf(kw.run, t.said())
		}
	}
}

// wardDown downs a keeper in a ward: they kneel where they are and wait
// for a friend to help them up (revives). With nobody else up in the ward
// they wake in the Hearthyard soon (sendHome); with a friend there, a
// little later if the friend does not come.
func (s *Server) wardDown(r *run, p *player, at float64) {
	p.down, p.downAt, p.upAt = true, at, 0
	p.revive, p.helped, p.wind = 0, false, false
	s.dropBlows(p)
	p.homeAt = r.wakesAt(p, s.wardRules())
	s.tellOf(r, proto.Downed{Who: p.number, At: at, UpAt: 0})
	if r.kw.packs != nil {
		// What they earned so far is theirs. After p.down: a level gained
		// gives a keeper who is down no health.
		s.payPacks(p, nil, p.pos)
	}
}

// wakesAt gives when a downed keeper of a ward wakes in the Hearthyard if no
// friend helps them: sooner with nobody there who could. In the Keep that is
// anybody who is up in the ward; the packs are one run over the whole land,
// so there it is only one at the same site.
func (r *run) wakesAt(p *player, rules *keepplan.Wards) float64 {
	if slices.ContainsFunc(r.players, func(o *player) bool {
		return o != p && !o.down && (r.kw.packs == nil || r.kw.packs.together(p.pos, o.pos))
	}) {
		return p.downAt + rules.HomeWait
	}
	return p.downAt + rules.HomeAlone
}

// tellFallen tells a keeper who came into a ward's run who is down in it, and
// how far each is helped up. It goes after the WardState with the name, as
// the game starts its list of the fallen anew with that.
func (s *Server) tellFallen(r *run, p *player) {
	for _, o := range r.players {
		if o == p || !o.down {
			continue
		}
		p.out = append(p.out, proto.Downed{Who: o.number, At: o.downAt, UpAt: o.upAt})
		if o.helped || o.revive > 0 {
			rate := 0.0
			if o.helped {
				rate = 1 / s.revive().Seconds
			}
			p.out = append(p.out, proto.Revive{Who: o.number, Share: o.revive, Rate: rate, At: r.ticked})
		}
	}
}

// sendHome wakes each downed keeper of a ward whose wait is over in the
// Hearthyard, whole, unless a friend is helping them up now. The keepers
// near the ward see them get up there; they are out of the ward.
func (s *Server) sendHome(kw *keepWard, rules *keepplan.Wards) {
	r := kw.run
	for _, p := range slices.Clone(r.players) {
		if !p.down || p.upAt > 0 {
			continue
		}
		// Which fall timeout applies follows the ward now. A friend who
		// walks out or falls cannot leave this keeper waiting as though an
		// upright friend were still able to come; one who arrives gives
		// them the longer wait in which to help.
		p.homeAt = r.wakesAt(p, rules)
		if p.helped || s.now < p.homeAt {
			continue
		}
		x, z, ok := s.land.KeepLanding()
		if !ok {
			x, z = s.home(p.number)
		}
		pos := physics.Spawn(s.world, x, z).Pos
		p.resetVitals()
		p.pos, p.prev, p.yaw = pos, pos, -math.Pi/2 // facing north, to the hearth
		s.dirty = true                              // where they stand is saved
		p.settling, p.safeUntil = true, s.now+s.revive().Safe
		up := proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil}
		s.tellOf(r, up)
		if !slices.Contains(kw.watch, p) {
			p.out = append(p.out, up)
		}
		s.watchAt(p, rules)
		s.outOfWard(p, true)
		s.tell(p, p.shown())
		p.out = append(p.out, p.vitals())
	}
}

// wardKeep gives where a ward's creature that wants to go to a place may
// stand: in its ward, on a floor a step up or down from where it is. It
// stays where it is rather than leave its ward or climb a wall.
func (s *Server) wardKeep(t *thing, to [3]float64) [3]float64 {
	kw := t.run.kw
	if kw.packs != nil {
		return s.pocketKeep(t, to)
	}
	if !keepplan.Inside(kw.outline, to[0], to[2]) {
		return t.pos
	}
	x, z := int(math.Floor(to[0])), int(math.Floor(to[2]))
	feet := int(math.Round(t.pos[1]))
	for _, dy := range [...]int{0, 1, -1, -2} {
		y := feet + dy
		if float64(y) >= kw.lo && float64(y) <= kw.hi && s.standable(x, y, z) {
			to[1] = float64(y)
			return to
		}
	}
	return t.pos
}

// tellOf queues an event of a run for those who see it: everyone in its
// world, or for a ward of the Keep the keepers near it.
func (s *Server) tellOf(r *run, e proto.Event) {
	if r.kw != nil {
		for _, p := range r.kw.watch {
			p.out = append(p.out, e)
		}
		return
	}
	if r.quest != nil {
		tellParty(r, e) // only those in a quest's fight see it (#462)
		return
	}
	s.tellIn(r.in, nil, e)
}

// tellThing queues an event of a thing for those who see it: everyone in
// its world, or for a ward's creature the keepers near the ward.
func (s *Server) tellThing(t *thing, e proto.Event) {
	if t.run != nil && (t.run.kw != nil || t.run.quest != nil) {
		s.tellOf(t.run, e)
		return
	}
	s.tellIn(t.in, nil, e)
}
