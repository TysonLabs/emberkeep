package server

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/physics"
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
// brains, player health, going down and getting up are the same. A keeper
// who goes down gets up at the way into the room after the same time as
// in Sparring, and nothing is lost; #326 brings downed and revive.
//
// The run holds a party: one keeper today, who starts it. #326 adds
// parties of up to four, each keeper's loot their own.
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
func inDungeon(in int) bool { return in >= dungeonBase }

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
		d := s.tier().Find(a.ID)
		if d == nil || s.inRun(p) || inDungeon(p.in) {
			return
		}
		s.startDungeon(d, []*player{p}, nil)
	case proto.DungeonLeave:
		if inDungeon(p.in) {
			s.travel(p, proto.Land)
		}
	case proto.DungeonAgain:
		r := s.runOf(p)
		if r == nil || r.delve == nil || r.phase != proto.DungeonClear {
			return
		}
		s.startDungeon(r.delve.d, slices.Clone(r.players), r)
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
		Rooms: len(r.delve.lay.Rooms), From: r.from, Until: r.until}
}

// startDungeon starts a run of a dungeon for a party: a new world, laid
// out now, with the party at its start. old is the run whose clear screen
// they come from (Again), or nil.
func (s *Server) startDungeon(d *dungeon.Dungeon, party []*player, old *run) {
	s.runs++
	lay := dungeon.Build(d, uint64(s.rand().IntN(1<<62)))
	r := &run{number: s.runs, in: dungeonIn(s.runs), players: party, delve: &delve{
		d: d, lay: lay, w: lay.World, start: s.now, near: map[*player]bool{}, hauls: map[*player]*haul{},
	}}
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
		s.move(p, proto.Dungeon, r.in, r.delve.w, lay.Start, lay.StartYaw)
		p.resetVitals()
		for _, pr := range r.delve.props {
			p.out = append(p.out, pr.said())
		}
		s.tellIn(r.in, nil, p.vitals())
	}
	if old != nil && len(old.players) == 0 {
		s.closeDungeon(old)
	}
	s.enterPhase(r, proto.DungeonStart, 0, s.now, s.now+dungeonBanner)
}

// quitDungeon takes a keeper out of their dungeon run, if they are in
// one: the run goes on for the rest, and ends when nobody is left. The
// keeper is whole again and hears DungeonOff; the caller moves them.
func (s *Server) quitDungeon(p *player) {
	r := s.runOf(p)
	if r == nil || r.delve == nil {
		return
	}
	r.players = slices.DeleteFunc(r.players, func(o *player) bool { return o == p })
	delete(r.delve.hauls, p)
	delete(r.delve.near, p)
	wasDown := p.down
	s.dropBlows(p)
	p.resetVitals()
	if p.here {
		p.out = append(p.out, proto.DungeonState{}, p.vitals())
	}
	if len(r.players) == 0 {
		s.closeDungeon(r)
		return
	}
	if !wasDown {
		s.allDown(r)
	}
}

// closeDungeon ends a run nobody is in: its creatures and its world go.
func (s *Server) closeDungeon(r *run) {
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
	for r.until != 0 && r.until <= s.now {
		at := r.until
		switch r.phase {
		case proto.DungeonStart:
			s.spawnRoom(r, 0, at)
		case proto.DungeonWon:
			s.clearScreen(r, at)
		case proto.DungeonClear:
			// The clear screen has shown long enough: the keepers on it go
			// home, and the run ends with the last of them.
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

// spawnRoom brings a room's foes out, each at its spot, facing the way in,
// at the moment their spawn cue starts. Each is as strong as the
// dungeon's band makes it.
func (s *Server) spawnRoom(r *run, k int, at float64) {
	dv := r.delve
	place := dv.lay.Rooms[k]
	i := 0
	for _, f := range place.Room.Foes {
		kind := proto.Sproutling
		if f.Kind == dungeon.Cinderhound {
			kind = proto.Cinderhound
		}
		loot := gear.FromEnemy
		switch f.Drops() {
		case dungeon.LootStrong:
			loot = gear.FromStrongEnemy
		case dungeon.LootBoss:
			loot = gear.FromBoss
		}
		base := foes[kind]
		health := max(1, int(math.Round(float64(base.health)*dv.d.Health*f.Strength())))
		for range f.Count {
			s.lastID++
			t := &thing{
				in: r.in, id: s.lastID, kind: kind, pos: place.Spots[i], yaw: -math.Pi / 2,
				health: health, most: health, girth: base.girth, since: at, run: r,
				power: dv.d.Harm, loot: loot,
				brain: &brain{at: at + sparCue, turn: float64(1 - 2*(i%2))},
			}
			i++
			s.things = append(s.things, t)
			r.foes = append(r.foes, t)
			s.tellIn(r.in, nil, t.said())
		}
	}
	s.enterPhase(r, proto.DungeonFight, k, at, 0)
}

// delveDefeat is a dungeon foe beaten: every keeper in the run gets the
// enemy's XP and their own loot. The last of a room opens its door, or
// in the last room clears the dungeon.
func (s *Server) delveDefeat(r *run, t *thing, at float64) {
	r.foes = slices.DeleteFunc(r.foes, func(o *thing) bool { return o == t })
	for _, p := range r.players {
		s.award(r, p, s.tuning().Awards.Enemy)
		s.lootFor(r, p, t.loot)
	}
	if len(r.foes) > 0 || r.phase != proto.DungeonFight {
		return
	}
	dv := r.delve
	if dv.room == len(dv.lay.Rooms)-1 {
		s.dungeonWon(r, at)
		return
	}
	s.sendBlocks(r, dv.lay.Rooms[dv.room].Door, world.Air)
	tellParty(r, proto.DungeonNote{Note: proto.NoteOpen, At: at})
	s.enterPhase(r, proto.DungeonOpen, dv.room, at, 0)
}

// award gives a keeper in a run XP, and adds it to their haul.
func (s *Server) award(r *run, p *player, xp int) {
	g := p.char.Gain(s.tuning(), xp)
	s.gained(p, g)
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
		s.award(r, p, s.tuning().Awards.Chest)
		s.lootFor(r, p, gear.FromChest)
	}
}

// dungeonWon clears the dungeon: every chest left opens, so nothing is
// missed; each keeper gets the clear's XP and has cleared the dungeon;
// the run's challenge is done if it was kept to. The clear screen comes
// after the "Dungeon clear!" moment.
func (s *Server) dungeonWon(r *run, at float64) {
	dv := r.delve
	for _, pr := range dv.props {
		if pr.Kind == dungeon.Chest && pr.state == 0 {
			s.openChest(r, pr, at)
		}
	}
	done := s.challengeDone(r, at)
	for _, p := range r.players {
		s.award(r, p, s.tuning().Awards.DungeonClear)
		deeds, cleared := p.deeds.Clear(dv.d.ID)
		if done {
			var finished bool
			deeds, finished = deeds.Finish(dv.d.Challenge)
			cleared = cleared || finished
		}
		if cleared {
			p.deeds, s.dirty = deeds, true
			p.out = append(p.out, proto.Deeds{Deeds: p.deeds})
		}
	}
	if done {
		tellParty(r, proto.DungeonNote{Note: proto.NoteChallenge, Challenge: dv.d.Challenge, At: at})
	}
	s.enterPhase(r, proto.DungeonWon, dv.room, at, at+dungeonWon)
}

// challengeDone says whether a run cleared at a moment kept to its
// dungeon's challenge: no glass broken, no lantern lit, or before the
// water went down.
func (s *Server) challengeDone(r *run, at float64) bool {
	dv := r.delve
	switch dv.d.Challenge {
	case dungeon.Glass:
		return !dv.glass
	case dungeon.Lights:
		return !dv.lit
	case dungeon.Flood:
		// Tick advances timed dungeon state before it resolves blows and
		// projectiles. A hit whose precise landing time beat the deadline
		// can therefore be resolved after flood has already changed the
		// blocks; judge the challenge by that landing time, not by the state
		// at the later tick.
		return at < dv.start+dv.d.FloodSeconds
	}
	return false
}

// clearScreen shows the clear screen: each keeper is told what the run
// gave them.
func (s *Server) clearScreen(r *run, at float64) {
	for _, p := range r.players {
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
		if touchable(pr) && combat.Lands(b.skill.Act, b.reach, p.pos, b.yaw, foot, propGirth) {
			s.touch(r, pr)
		}
	}
}

// shotProps is a shot's step from one point to another in a dungeon:
// every whole pane and unlit lantern it passes breaks or lights. The shot
// flies on.
func (s *Server) shotProps(f *shot, from, to [3]float64) {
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
		if _, ok := shotMeets(from, to, body, f.skill.Shot.Width); ok {
			s.touch(r, pr)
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
