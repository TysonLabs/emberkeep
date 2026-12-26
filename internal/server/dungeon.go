package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Dungeon runs (#324). A keeper starts a run of a solo dungeon from the
// Game Guide, from anywhere (DungeonGo). The run is a world of its own,
// laid out by package dungeon from the dungeon's data when the run
// starts, and dropped when nobody is left in it: no run is ever saved.
// Its rooms are in a row; the door at the end of each is shut while the
// room's foes are out and opens when they are beaten. The last room's
// foes beaten, every chest not yet opened opens, the dungeon is cleared
// and the clear screen shows what the run gave. A keeper who leaves, early
// or from the clear screen, goes home to where they left the land.
//
// A run is a run as Sparring's is (spar.go), with a delve: the creatures'
// brains and player health are the same. Going down is not (#326): a
// keeper who goes down stays down until a friend stands by them for the
// file's revive seconds, or, alone, until a second wind gets them up.
// When every keeper is down with no second wind coming, the party fell:
// the room's foes go, and "Try again" starts that room again, or the
// keepers go home. Nothing is lost: XP and loot came as they were won.
//
// The run holds a party of one to four keepers (party.go), each keeper's
// loot their own. Its size at the start makes the run harder, for good:
// more health and more foes, less in a solo dungeon than in the end
// dungeon (dungeon.Party).
//
// Nothing may be built or broken inside (Handle), and every gear request
// is refused with NotDungeon. Hits break glass panes and light lanterns;
// a run keeps that for its challenge, as it keeps the time for the flood.

// dungeonBase is above every world number a workshop can have. A dungeon
// run's world is dungeonBase plus the run's number.
const dungeonBase = 1 << 24

// dungeonIn is the server's number for a run's world.
func dungeonIn(run int) int { return dungeonBase + run }

// inDungeon says whether a world number is a dungeon run's.
func inDungeon(in int) bool { return in >= dungeonBase && !inScene(in) }

// The times of a dungeon run, in seconds.
const (
	dungeonBanner = sparBanner // the start banner
	dungeonWon    = sparWon    // from the last foe beaten to the clear screen
	// dungeonShown is the longest the clear screen stays: then the keepers
	// still on it go home, and the run ends.
	dungeonShown = 120.0
)

// Distances in a dungeon run, in blocks.
const (
	doorNear  = 3.5 // a keeper this near a shut door's middle is told it is shut
	chestNear = 2.0 // a keeper this near a chest of a beaten room opens it
	walkIn    = 1.5 // a keeper this far inside the next room's walls brings its foes out
	roomGap   = 0.3 // a creature keeps this far from the walls, past its girth
	propGirth = 0.6 // half the width of a pane or a lantern, for hits
)

// delve is what a dungeon run has besides a sparring run's.
type delve struct {
	d     *dungeon.Dungeon
	lay   *dungeon.Layout
	w     *world.World // its blocks: lay.World, changed as doors open
	room  int          // the room whose foes are out, or that was beaten last
	start float64      // when the run started
	props []*prop
	// near are the keepers who stand by a shut door now, and told whether
	// the door's words have been shown in this run.
	near map[*player]bool
	told bool
	// What the challenges keep track of.
	glass, lit, flooded bool
	// fire: a keeper in the run had a Fire Staff (Wrong tools). guarded:
	// keepers who used their dodge roll or Shield Slam (Brave and bold).
	// size: the keepers at the start, which nobody joins after (#326): it
	// sets how hard the run is, and never changes.
	fire    bool
	guarded map[*player]bool
	size    int
	// winds are the second winds a keeper alone has left, of windsMost
	// (#326).
	winds, windsMost int
	// boss is the end boss's fight, once its arena's foes are out (#325).
	boss *bossFight
	// arena is that of the room whose foes are out, with a boss among them
	// (arena.go, #670), or nil.
	arena *arena
	// lootBy is until when the clear screen waits for loot on the ground
	// to be picked up (#604).
	lootBy float64
	// hauls are what the run gave each keeper.
	hauls map[*player]*haul
}

// prop is a prop of a run, with its ID and its state.
type prop struct {
	dungeon.Prop
	id    int
	state int // 0 as laid; 1 broken, lit or open
}

func (p *prop) said() proto.Prop {
	return proto.Prop{ID: p.id, Kind: int(p.Kind), Pos: p.Pos, Yaw: p.Yaw, State: p.state}
}

// haul is what a run gave one keeper: XP and loot.
type haul struct {
	xp    int
	found gear.Found
}

// add adds a loot to the haul.
func (h *haul) add(f gear.Found) {
	h.found.Pieces = append(h.found.Pieces, f.Pieces...)
	h.found.Essence += f.Essence
	h.found.Fragments += f.Fragments
	h.found.Embers += f.Embers
	for id, n := range f.Materials {
		if h.found.Materials == nil {
			h.found.Materials = map[string]int{}
		}
		h.found.Materials[id] += n
	}
}

// tier gives the dungeons the server plays.
func (s *Server) tier() *dungeon.Tier {
	if s.dungeonTier != nil {
		return s.dungeonTier
	}
	return dungeon.Built()
}

// dungeonOf gives the dungeon run of a world, or nil.
func (s *Server) dungeonOf(in int) *run {
	for _, r := range s.dungeons {
		if r.in == in {
			return r
		}
	}
	return nil
}

// Dungeons gives how many dungeon runs go on now.
func (s *Server) Dungeons() int { return len(s.dungeons) }

// dungeonRequest does what a keeper asks of the dungeons, if it may be
// done.
func (s *Server) dungeonRequest(p *player, a proto.DungeonAct) {
	switch a.Act {
	case proto.DungeonGo:
		tier := s.tier()
		d := tier.Any(a.ID)
		if d == nil || s.inRun(p) || inDungeon(p.in) {
			return
		}
		// The end dungeon opens when each solo dungeon is cleared once, by
		// the keeper who starts it: friends may come along (#326).
		if tier.IsEnd(d) && !tier.EndOpen(p.deeds) && !s.openEnd {
			return
		}
		if keepers, ok := s.partyStart(p); ok {
			s.startDungeon(d, keepers, nil)
		}
	case proto.DungeonLeave:
		if inDungeon(p.in) {
			s.travel(p, proto.Land)
		}
	case proto.DungeonAgain:
		r := s.runOf(p)
		switch {
		case r == nil || r.delve == nil:
		case r.phase == proto.DungeonClear:
			s.startDungeon(r.delve.d, slices.Clone(r.players), r)
		case r.phase == proto.DungeonFell:
			s.tryAgain(r)
		}
	}
}

// tellParty queues an event for every keeper in a run.
func tellParty(r *run, e proto.Event) {
	for _, p := range r.players {
		p.out = append(p.out, e)
	}
}

// enterPhase puts a dungeon run in a phase about a room, and tells its
// keepers.
func (s *Server) enterPhase(r *run, phase, room int, from, until float64) {
	r.phase, r.from, r.until, r.delve.room = phase, from, until, room
	tellParty(r, r.dungeonState())
}

func (r *run) dungeonState() proto.DungeonState {
	return proto.DungeonState{Run: r.number, Dungeon: r.delve.d.ID, Phase: r.phase, Room: r.delve.room,
		Rooms: len(r.delve.lay.Rooms), From: r.from, Until: r.until, Winds: r.delve.winds, WindsMost: r.delve.windsMost}
}

// startDungeon starts a run of a dungeon for a party: a new world, laid
// out now, with the party at its start. old is the run whose clear screen
// they come from (Again), or nil.
func (s *Server) startDungeon(d *dungeon.Dungeon, party []*player, old *run) {
	s.runs++
	lay := dungeon.Build(d, uint64(s.rand().IntN(1<<62)))
	winds := s.tier().SecondWinds(d, len(party))
	r := &run{number: s.runs, in: dungeonIn(s.runs), players: party, ticked: s.now, delve: &delve{
		d: d, lay: lay, w: lay.World, start: s.now, near: map[*player]bool{}, hauls: map[*player]*haul{},
		guarded: map[*player]bool{}, size: len(party), winds: winds, windsMost: winds,
	}}
	// A server that starts runs further in (Config.SkipTo, for pictures
	// and playtests) opens the doors before that room and starts there.
	room, start, yaw := min(s.skipTo, len(lay.Rooms)-1), lay.Start, lay.StartYaw
	for k := range room {
		for _, c := range lay.Rooms[k].Door {
			lay.World.Set(c[0], c[1], c[2], world.Air)
		}
	}
	if room > 0 {
		start = lay.Rooms[room].Entry
	}
	for _, pr := range lay.Props {
		s.lastID++
		r.delve.props = append(r.delve.props, &prop{Prop: pr, id: s.lastID})
	}
	s.dungeons = append(s.dungeons, r)
	for _, p := range party {
		if old != nil {
			old.players = slices.DeleteFunc(old.players, func(o *player) bool { return o == p })
		}
		r.delve.hauls[p] = &haul{}
		s.dropBlows(p)
		s.unward(p)
		s.untaunt(p)
		s.move(p, proto.Dungeon, r.in, r.delve.w, start, yaw)
		if p.weapon().Kind == progress.FireStaff {
			r.delve.fire = true
		}
		p.resetVitals()
		for _, pr := range r.delve.props {
			p.out = append(p.out, pr.said())
		}
	}
	// Each keeper's health, once all are in, so each hears every friend's.
	for _, p := range party {
		s.tellIn(r.in, nil, p.vitals())
	}
	if old != nil && len(old.players) == 0 {
		s.closeDungeon(old)
	}
	s.enterPhase(r, proto.DungeonStart, room, s.now, s.now+dungeonBanner)
}

// quitDungeon takes a keeper out of their dungeon run, if they are in
// one: the run goes on for the rest, and ends when nobody is left. The
// keeper is whole again and hears DungeonOff; the caller moves them. The
// rest hear that they went home and choose to keep going or leave
// (#326), unless the run is won: nobody comes back into it, and it stays
// as hard as it started. If everyone left is down, the party fell.
func (s *Server) quitDungeon(p *player) {
	r := s.runOf(p)
	if r == nil || r.delve == nil {
		return
	}
	s.sweepLoot(p) // #604
	r.players = slices.DeleteFunc(r.players, func(o *player) bool { return o == p })
	delete(r.delve.hauls, p)
	delete(r.delve.near, p)
	s.dropBlows(p)
	s.unward(p)
	s.untaunt(p)
	s.dropOwn(p)
	p.resetVitals()
	s.refill(p)
	if p.here {
		p.out = append(p.out, proto.DungeonState{}, p.vitals())
	}
	if len(r.players) == 0 {
		s.closeDungeon(r)
		return
	}
	if r.phase != proto.DungeonWon && r.phase != proto.DungeonClear {
		tellParty(r, proto.DungeonNote{Note: proto.NoteHome, Who: [2]int{p.number, 0}, Name: p.name, At: s.now})
	}
	s.fellCheck(r, s.now)
}

// closeDungeon ends a run nobody is in: its creatures and its world go.
func (s *Server) closeDungeon(r *run) {
	s.arenaOpens(r.delve.arena)
	s.clearSeedlings(r)
	s.clearFoes(r)
	s.dungeons = slices.DeleteFunc(s.dungeons, func(o *run) bool { return o == r })
	r.delve.w, r.delve.props = nil, nil
}

// dungeonTick moves every dungeon run on to now.
func (s *Server) dungeonTick() {
	for _, r := range slices.Clone(s.dungeons) {
		s.delveTick(r)
	}
}

// delveTick moves a dungeon run on: keepers get up, timed phases end, the
// flood goes down, and what keepers walk up to happens: a shut door, the
// next room, a chest.
func (s *Server) delveTick(r *run) {
	dv := r.delve
	s.rise(r)
	s.revives(r)
	for r.until != 0 && r.until <= s.now {
		at := r.until
		switch r.phase {
		case proto.DungeonStart:
			s.spawnRoom(r, dv.room, at)
		case proto.DungeonWon:
			if s.now < r.delve.lootBy && slices.ContainsFunc(r.players, func(p *player) bool { return len(p.drops) > 0 }) {
				r.until = min(r.delve.lootBy, s.now+0.1) // they may still pick up what dropped (#604)
				continue
			}
			s.clearScreen(r, at)
		case proto.DungeonClear, proto.DungeonFell:
			// The clear screen, or "Try again?", has shown long enough:
			// the keepers on it go home, and the run ends with the last of
			// them.
			for _, p := range slices.Clone(r.players) {
				s.travel(p, proto.Land)
			}
			return
		default:
			r.until = 0
		}
	}
	if dv.d.Challenge == dungeon.Flood && !dv.flooded && r.phase < proto.DungeonWon && s.now >= dv.start+dv.d.FloodSeconds {
		s.flood(r)
	}
	if r.phase == proto.DungeonFight {
		s.packTick(r.foes) // #670
	}
	for _, p := range r.players {
		s.byDoor(r, p)
	}
	if r.phase == proto.DungeonOpen && dv.room+1 < len(dv.lay.Rooms) {
		next := dv.lay.Rooms[dv.room+1]
		for _, p := range r.players {
			if !p.down && next.Inside(p.pos, walkIn) {
				s.spawnRoom(r, dv.room+1, s.now)
				break
			}
		}
	}
	if a := dv.arena; a != nil {
		if r.phase == proto.DungeonFight {
			s.arenaTick(a, r)
		} else { // the boss is beaten, or the party fell
			s.arenaOpens(a)
			dv.arena = nil
		}
	}
	for _, pr := range dv.props {
		if pr.Kind != dungeon.Chest || pr.state != 0 || !s.beaten(r, pr.Room) {
			continue
		}
		for _, p := range r.players {
			if !p.down && flat(p.pos, pr.Pos) <= chestNear {
				s.openChest(r, pr, s.now)
				break
			}
		}
	}
}

// beaten says whether a room's foes are beaten.
func (s *Server) beaten(r *run, room int) bool {
	dv := r.delve
	return room < dv.room || room == dv.room && r.phase >= proto.DungeonOpen
}

// kindNumbers are the protocol's numbers of the dungeon file's enemy
// kinds, and of the creatures of the Bubbling Bog (#567), the Mossy
// Meadowlands (#570), the Goblin Crags (#575), the Whispering Amberwood
// (#576) and the mountain (#578). openLandKind is for the open land.
var kindNumbers = map[string]int{
	dungeon.Sproutling: proto.Sproutling, dungeon.Cinderhound: proto.Cinderhound,
	dungeon.Brambleback: proto.Brambleback, dungeon.MireNewt: proto.MireNewt,
	dungeon.BloomSpitter: proto.BloomSpitter, dungeon.DrownedGardener: proto.DrownedGardener,
	dungeon.Bloomwarden: proto.Bloomwarden, dungeon.OldRootmother: proto.OldRootmother,
	dungeon.NatureElemental: proto.NatureElemental,
	"barf_blob":             proto.BarfBlob, "bog_goblin_mage": proto.BogGoblinMage,
	"swamp_bear": proto.SwampBear, "barf_hound": proto.BarfHound,
	"acorn_slinger": proto.AcornSlinger, "mossy_ruin_golem": proto.MossyRuinGolem,
	"meadow_snake": proto.MeadowSnake, "glasswing_moth": proto.GlasswingMoth, "vine_lash": proto.VineLash,
	"goblin_scavenger": proto.GoblinScavenger, "goblin_sapper": proto.GoblinSapper,
	"goblin_shaman": proto.GoblinShaman, "crag_troll": proto.CragTroll,
	"crystal_troll_boss": proto.CrystalTrollBoss,
	"lantern_myconid":    proto.LanternMyconid, "hollow_scarecrow": proto.HollowScarecrow,
	"shrine_wisp":      proto.ShrineWisp,
	"amber_treant":     proto.AmberTreant,
	"elder_owlbear":    proto.ElderOwlbear,
	"skeleton_warrior": proto.SkeletonWarrior, "skeleton_mage": proto.SkeletonMage,
	"keep_phantom": proto.KeepPhantom, "ashen_dread_knight": proto.AshenDreadKnight,
	"cinder_hatchling": proto.CinderHatchling, "obsidian_gargoyle": proto.ObsidianGargoyle,
}

// spawnRoom brings a room's foes out, each at its spot, facing the way in,
// at the moment their spawn cue starts. Each is as strong as the
// dungeon's band makes it, from its kind's numbers in the file, and
// stronger for a bigger party at the start (#326): a party also brings
// out more of the room's first common foe, each at its spot's mirror
// across the room. The end boss's arena brings out the boss (spawnBoss).
func (s *Server) spawnRoom(r *run, k int, at float64) {
	dv := r.delve
	place := dv.lay.Rooms[k]
	dv.room = k
	s.arenaOpens(dv.arena)
	dv.arena = roomArena(r, place)
	if len(place.Room.Foes) == 1 && place.Room.Foes[0].Kind == dungeon.NatureElemental {
		s.spawnBoss(r, at)
		s.enterPhase(r, proto.DungeonFight, k, at, 0)
		return
	}
	tier := s.tier()
	party := tier.Health(dv.d, dv.size)
	i := 0
	var common *dungeon.Foe
	for j, f := range place.Room.Foes {
		if common == nil && !dungeon.MiniBoss(f.Kind) {
			common = &place.Room.Foes[j]
		}
		for range f.Count {
			s.spawnFoe(r, f, place.Spots[i], i, at, party)
			i++
		}
	}
	if common != nil && i > 0 {
		mid := (place.Lo[0] + place.Hi[0]) / 2
		for j := range tier.MoreFoes(dv.d, dv.size) {
			spot := place.Spots[j%i]
			spot[0] = 2*mid - spot[0]
			spot[2] -= 1.5 * float64(1+j/i)
			s.spawnFoe(r, *common, place.Keep(spot, 2), i+j, at, party)
		}
	}
	s.enterPhase(r, proto.DungeonFight, k, at, 0)
}

// spawnFoe brings one foe of a room out at a spot: the i-th of the room,
// its health times the party's.
func (s *Server) spawnFoe(r *run, f dungeon.Foe, spot [3]float64, i int, at, party float64) {
	dv := r.delve
	kind := kindNumbers[f.Kind]
	n := s.tier().Enemies[f.Kind]
	loot := gear.FromEnemy
	switch f.Drops() {
	case dungeon.LootStrong:
		loot = gear.FromStrongEnemy
	case dungeon.LootBoss:
		loot = gear.FromBoss
	}
	health := max(1, int(math.Round(float64(n.Health)*dv.d.Health*f.Strength()*party)))
	s.lastID++
	t := &thing{
		in: r.in, id: s.lastID, kind: kind, pos: spot, yaw: -math.Pi / 2,
		health: health, most: health, girth: foes[kind].girth, since: at, run: r,
		power: dv.d.Harm, loot: loot, level: dv.d.LevelOf(f),
		brain: &brain{at: at + sparCue, turn: float64(1 - 2*(i%2)),
			harm: n.Harm, speed: n.Speed, reach: n.Range, wait: n.Wait},
	}
	if a := dv.d.Aggro; a != nil && !dungeon.MiniBoss(f.Kind) {
		t.brain.wits = &wits{tune: a, notice: a.Notice, home: spot, next: t.brain.at + lookEach*float64(i%5)/5}
	}
	s.things = append(s.things, t)
	r.foes = append(r.foes, t)
	s.tellIn(r.in, nil, t.said())
	if dungeon.MiniBoss(f.Kind) {
		if dv.arena != nil { // as in every room that the file gives one
			dv.arena.boss = t
		}
		tellMiniBoss(t)
	}
}

// delveDefeat is a dungeon foe beaten: every keeper in the run gets the
// enemy's XP and their own loot. The last of a room opens its door, or
// in the last room clears the dungeon.
func (s *Server) delveDefeat(r *run, t *thing, at float64) {
	if t.kind == proto.Seedling {
		s.seedlingBroken(r, t)
		return
	}
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	s.orbFrom(t, r.players) // #670
	for _, p := range r.players {
		s.award(r, p, s.tuning().Awards.Enemy, xpFrom{proto.XPEnemy, t.pos})
		s.lootFor(r, p, t.loot)
		s.bossDrops(r, p, t) // #604
	}
	if a := r.delve.arena; a != nil && a.boss == t {
		// Beaten, so its room opens and is not reset any more: a reset would
		// bring the boss out again, with its XP and its loot.
		s.arenaOpens(a)
		r.delve.arena = nil
	}
	if len(r.foes) > 0 || r.phase != proto.DungeonFight {
		return
	}
	s.echoWon(r, "") // #486
	dv := r.delve
	if dv.room == len(dv.lay.Rooms)-1 {
		s.dungeonWon(r, at)
		return
	}
	s.sendBlocks(r, dv.lay.Rooms[dv.room].Door, world.Air)
	tellParty(r, proto.DungeonNote{Note: proto.NoteOpen, At: at, Place: dv.lay.Rooms[dv.room].DoorAt})
	s.enterPhase(r, proto.DungeonOpen, dv.room, at, 0)
}

// award gives a keeper in a run XP, from what and where, and adds it to
// their haul.
func (s *Server) award(r *run, p *player, xp int, from xpFrom) {
	g := p.char.Gain(s.tuning(), xp)
	s.gained(p, g, from)
	if h := r.delve.hauls[p]; h != nil {
		h.xp += g.XP
	}
}

// lootFor gives a keeper in a run their own loot of a source, and adds it
// to their haul.
func (s *Server) lootFor(r *run, p *player, from gear.Source) {
	f := s.loot(p, from)
	if h := r.delve.hauls[p]; h != nil {
		h.add(f)
	}
}

// openChest opens a chest for every keeper in the run: each gets the
// chest's XP and their own chest loot.
func (s *Server) openChest(r *run, pr *prop, at float64) {
	pr.state = 1
	s.tellIn(r.in, nil, pr.said())
	tellParty(r, proto.DungeonNote{Note: proto.NoteChest, At: at})
	for _, p := range r.players {
		s.award(r, p, s.tuning().Awards.Chest, xpFrom{proto.XPChest, pr.Pos})
		s.lootFor(r, p, gear.FromChest)
	}
}

// dungeonWon clears the dungeon: every chest left opens, so nothing is
// missed; each keeper gets the clear's XP and has cleared the dungeon;
// the challenges the run kept to are done. In the end dungeon the boss is
// calmed: its seedlings go, and each keeper's own end-boss loot, with the
// Spring Ember, came as it fell (delveDefeat). The clear screen comes
// after the "Dungeon clear!" moment.
func (s *Server) dungeonWon(r *run, at float64) {
	dv := r.delve
	for _, pr := range dv.props {
		if pr.Kind == dungeon.Chest && pr.state == 0 {
			s.openChest(r, pr, at)
		}
	}
	if dv.boss != nil {
		tellParty(r, proto.DungeonNote{Note: proto.NoteCalmed, At: at})
		tellParty(r, proto.DungeonNote{Note: proto.NoteEmber, At: at})
	}
	common := s.challengesDone(r, at)
	day := s.today()
	for _, p := range r.players {
		s.award(r, p, s.tuning().Awards.DungeonClear, xpFrom{proto.XPClear, p.pos})
		deeds, changed := p.deeds.Clear(dv.d.ID)
		// The first clear of this dungeon today gives more (#367 part 4).
		deeds, first := deeds.FirstToday(dv.d.ID, day)
		changed = changed || first
		if first {
			s.award(r, p, s.tuning().Awards.DailyFirstClear, xpFrom{proto.XPDaily, p.pos})
		}
		done := common
		if s.braveAndBold(r, p) {
			done = append(slices.Clone(common), dungeon.BraveAndBold)
		}
		for _, c := range done {
			var finished bool
			deeds, finished = deeds.Finish(c)
			changed = changed || finished
		}
		if changed {
			p.deeds, s.dirty = deeds, true
			p.out = append(p.out, proto.Deeds{Deeds: p.deeds})
		}
		s.refill(p)
		for _, c := range done {
			p.out = append(p.out, proto.DungeonNote{Note: proto.NoteChallenge, Challenge: c, At: at})
		}
	}
	s.raiseHome() // #549
	s.clearSeedlings(r)
	dv.lootBy = at + dungeonWon + lootWait
	s.enterPhase(r, proto.DungeonWon, dv.room, at, at+dungeonWon)
	s.giantFeast(r) // #485
}

// challengesDone gives the challenges a run cleared at a moment kept to,
// for every keeper in it: its dungeon's (no glass broken, no lantern lit,
// or before the water went down), or the end boss's (#325).
func (s *Server) challengesDone(r *run, at float64) []string {
	dv := r.delve
	var done []string
	switch dv.d.Challenge {
	case dungeon.Glass:
		if !dv.glass {
			done = append(done, dungeon.Glass)
		}
	case dungeon.Lights:
		if !dv.lit {
			done = append(done, dungeon.Lights)
		}
	case dungeon.Flood:
		// Tick advances timed dungeon state before it resolves blows and
		// projectiles. A hit whose precise landing time beat the deadline
		// can therefore be resolved after flood has already changed the
		// blocks; judge the challenge by that landing time, not by the state
		// at the later tick.
		if at < dv.start+dv.d.FloodSeconds {
			done = append(done, dungeon.Flood)
		}
	}
	if bf := dv.boss; bf != nil {
		if bf.broken == 0 {
			done = append(done, dungeon.LetThemGrow)
		}
		if bf.broken == bf.grown && bf.grown > 0 {
			done = append(done, dungeon.RootAndBranch)
		}
		if !dv.fire {
			done = append(done, dungeon.WrongTools)
		}
		if dv.size == 1 {
			done = append(done, dungeon.AloneInTheGarden)
		}
		// Two is plenty (#326): two keepers finish it, while it is as
		// strong as for the four who started.
		if dv.size == dungeon.MaxParty && len(r.players) == 2 {
			done = append(done, dungeon.TwoAgainstFour)
		}
	}
	return done
}

// braveAndBold says whether a keeper finished a run alone without their
// dodge roll or Shield Slam (#325).
func (s *Server) braveAndBold(r *run, p *player) bool {
	return r.delve.size == 1 && !r.delve.guarded[p]
}

// delveStrike keeps what a keeper's blow in a dungeon run means for the
// challenges: a Fire Staff in the party, or a Shield Slam.
func (s *Server) delveStrike(p *player, family progress.Type, shieldSlam bool) {
	r := s.runOf(p)
	if r == nil || r.delve == nil {
		return
	}
	if family == progress.FireStaff {
		r.delve.fire = true
	}
	if shieldSlam {
		r.delve.guarded[p] = true
	}
}

// delveRoll keeps a keeper's dodge roll in a dungeon run (Brave and
// bold).
func (s *Server) delveRoll(p *player) {
	if r := s.runOf(p); r != nil && r.delve != nil {
		r.delve.guarded[p] = true
	}
}

// clearScreen shows the clear screen: each keeper is told what the run
// gave them.
func (s *Server) clearScreen(r *run, at float64) {
	for _, p := range r.players {
		s.sweepLoot(p) // #604
		h := r.delve.hauls[p]
		if h == nil {
			h = &haul{}
		}
		p.out = append(p.out, proto.DungeonHaul{XP: h.xp, Found: h.found})
	}
	s.enterPhase(r, proto.DungeonClear, r.delve.room, at, at+dungeonShown)
}

// byDoor tells a keeper who comes up to the shut door of the room whose
// foes are out that it is shut: with its words the first time in the
// run, after that only the lock.
func (s *Server) byDoor(r *run, p *player) {
	dv := r.delve
	place := dv.lay.Rooms[dv.room]
	near := r.phase == proto.DungeonFight && place.Door != nil && !p.down && flat(p.pos, place.DoorAt) <= doorNear
	if near && !dv.near[p] {
		p.out = append(p.out, proto.DungeonNote{Note: proto.NoteLocked, First: !dv.told, At: s.now})
		dv.told = true
	}
	dv.near[p] = near
}

// flood takes the flood's water down: it becomes mud, and the run can no
// longer beat the flood.
func (s *Server) flood(r *run) {
	r.delve.flooded = true
	s.sendBlocks(r, r.delve.lay.Water, world.Dirt)
}

// sendBlocks puts a block in cells of a run's world and sends the
// changed chunks to everyone in it.
func (s *Server) sendBlocks(r *run, cells [][3]int, b world.BlockID) {
	w := r.delve.w
	var chunks [][3]int
	for _, c := range cells {
		if !w.Set(c[0], c[1], c[2], b) {
			continue
		}
		at := [3]int{c[0] / world.ChunkSize, c[1] / world.ChunkSize, c[2] / world.ChunkSize}
		if !slices.Contains(chunks, at) {
			chunks = append(chunks, at)
		}
	}
	for _, c := range chunks {
		ev := proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])}
		for _, o := range s.players {
			if o.here && o.in == r.in {
				o.out = sendChunk(o.out, ev)
			}
		}
	}
}

// strikeProps is a blow landing in a dungeon: every whole pane and unlit
// lantern it meets breaks or lights.
func (s *Server) strikeProps(p *player, b blow) {
	r := s.runOf(p)
	if r == nil || r.delve == nil {
		return
	}
	for _, pr := range r.delve.props {
		foot := [3]float64{pr.Pos[0], dungeon.Floor, pr.Pos[2]}
		if touchable(pr) && combat.Lands(b.skill.Shape(), b.reach, p.pos, b.yaw, foot, propGirth) {
			s.touch(r, pr)
		}
	}
}

// shotProps is a shot's step from one point to another in a dungeon:
// every whole pane and unlit lantern it passes breaks or lights. The shot
// flies on.
func (s *Server) shotProps(f *shot, from, to [3]float64) {
	s.propsMet(f, from, to, func(r *run, pr *prop, _ float64) { s.touch(r, pr) })
}

// propMet gives where a shot's way first comes to a whole pane or an unlit
// lantern, as a share of it, and changes nothing (#505).
func (s *Server) propMet(f *shot, from, to [3]float64) (first float64, ok bool) {
	s.propsMet(f, from, to, func(_ *run, _ *prop, at float64) {
		if !ok || at < first {
			first, ok = at, true
		}
	})
	return first, ok
}

func (s *Server) propsMet(f *shot, from, to [3]float64, met func(r *run, pr *prop, at float64)) {
	if !inDungeon(f.in) {
		return
	}
	r := s.dungeonOf(f.in)
	if r == nil {
		return
	}
	for _, pr := range r.delve.props {
		if !touchable(pr) {
			continue
		}
		body := &thing{pos: [3]float64{pr.Pos[0], dungeon.Floor, pr.Pos[2]}, girth: propGirth}
		if pr.Kind == dungeon.Lantern {
			body.pos[1] = pr.Pos[1] - physics.Height/2 // the lantern is at the middle of the height a shot meets
		}
		if at, ok := shotMeets(from, to, body, f.skill.Shot.Width); ok {
			met(r, pr, at)
		}
	}
}

// touchable says whether a hit changes a prop: a whole pane or an unlit
// lantern.
func touchable(pr *prop) bool {
	return pr.state == 0 && (pr.Kind == dungeon.Pane || pr.Kind == dungeon.Lantern)
}

// touch breaks a pane or lights a lantern, for the challenges, and tells
// everyone in the run.
func (s *Server) touch(r *run, pr *prop) {
	pr.state = 1
	if pr.Kind == dungeon.Pane {
		r.delve.glass = true
	} else {
		r.delve.lit = true
	}
	s.tellIn(r.in, nil, pr.said())
}
