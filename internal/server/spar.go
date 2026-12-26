package server

import (
	"math"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
)

// Sparring: a short run of creature waves in the training grounds. A
// player in the ring asks to start; every player in the grounds joins the
// run. The run goes through its phases on the server's clock, s.now:
// the "Wave N" banner, the spawn cue, the fight, the clear, and after the
// last wave "You did it!" and the end screen. Every time it sends is the
// time the thing is due, as planned, never the time of the tick that saw
// it.
//
// Players in a run have health. A creature's hit takes it; a player whose
// health is gone is downed, and gets up at the edge of the ring a little
// later. Nobody loses: the run always goes on to the end screen.
//
// The design is design/sparring/sparring_mode_v1.md on the design branch.
// Numbers marked there as estimates are estimates here too.

// The times of a run, in seconds.
const (
	sparBanner = 0.24 + 2.0 + 0.2 // a banner: in, hold, out
	sparCue    = 0.6              // the spawn cue: a creature grows, and cannot move, attack or be hurt
	sparFade   = 0.4              // a defeated creature fades out
	sparRest   = 1.3              // the breather after "Wave clear!", with no creatures
	// sparClear is the time from the last defeat of a wave to the next
	// "Wave N" banner: the fade, the "Wave clear!" banner, and the
	// breather: 4140 ms (design, #177).
	sparClear = sparFade + sparBanner + sparRest
	// sparShown is the longest the end screen stays: then the players
	// still on it are back in the grounds, and the run is over.
	sparShown = 30.0
	// sparWon is the time from the last defeat of the run to the end
	// screen: the fade, then the "You did it!" banner.
	sparWon = sparFade + sparBanner
)

// sparLevel is every Sparring creature's level (#367 part 2): Sparring is
// practice, so a keeper of any level does full harm there. Its numbers
// are here with the creatures' (foes), not in a data file.
const sparLevel = 1

// Player health in a run.
const (
	playerMost = progress.BaseHealth // health when whole, at keeper level 1 with no gear
	downTime   = 3.0                 // how long a downed player stays down, in seconds
	upHealth   = 50                  // the health a player gets up with
	safeTime   = 1.5                 // how long a player who got up cannot be hurt, in seconds
	calmTime   = 2.0                 // after all players were down and are up, how long the creatures wait
	// settleReach is how near the place a player got up at a game's Moved
	// must be before the server takes it again: one sent before the game
	// heard Up is not. After the safe time it is taken wherever it is.
	settleReach = 2.0
)

// The ring and the spawn points, in blocks.
const (
	sparRing   = 2.5  // the radius of the ring drawn on the sand: a player gets up on it
	spawnClear = 6.0  // a creature appears at least this far from every player in the run, if it can
	spawnNudge = 1.5  // how far towards the middle a creature moves that has to share a point
	sparKeep   = 12.5 // creatures stay within this of the middle, on the sand
)

// The spawn points, as offsets from the middle of the ring. +Z is away
// from where a player arrives.
const (
	pointN = iota
	pointNE
	pointNW
	pointE
)

var spawnPoints = [...][2]float64{
	pointN:  {0, 10},
	pointNE: {7, 7},
	pointNW: {-7, 7},
	pointE:  {10, 0},
}

// The creatures of a run: health, and half their width for blows.
var foes = map[int]struct {
	health int
	girth  float64
}{
	proto.Sproutling:  {20, 0.5},
	proto.Cinderhound: {30, 0.7},
	proto.Brambleback: {40, 0.8},
	// The Mossy Meadowlands' (#570), for levels 1 to 3: first values for
	// Design and the playtest.
	proto.MeadowSproutling:  {14, 0.5},
	proto.AcornSlinger:      {18, 0.5},
	proto.MeadowBrambleback: {60, 0.8},
	proto.MossyRuinGolem:    {220, 1.3},
	proto.MeadowSnake:       {12, 0.5},
	proto.GlasswingMoth:     {20, 0.5},
	proto.VineLash:          {26, 0.6},
	// The Spring dungeons' (#325): their health is the dungeon file's.
	proto.MireNewt:        {18, 0.5},
	proto.BloomSpitter:    {22, 0.6},
	proto.DrownedGardener: {100, 0.9},
	proto.Bloomwarden:     {110, 0.9},
	proto.OldRootmother:   {120, 1.2},
	proto.NatureElemental: {1500, 2.2},
	proto.Seedling:        {30, 0.4},
	// The Bubbling Bog's (#567): health at their own level, with no level
	// band to put on it. The blob and the mage are level 5 to 6, the bear 6
	// and the hound 7.
	proto.BarfBlob:      {32, 0.5},
	proto.BogGoblinMage: {50, 0.5},
	proto.SwampBear:     {140, 1.1},
	proto.BarfHound:     {300, 1.8},
	// The Goblin Crags' (#575), at their own level too: the scavenger 4,
	// the sapper and the shaman 5, the Crag Troll 5 to 6, the boss 6.
	proto.GoblinScavenger:  {30, 0.5},
	proto.GoblinSapper:     {38, 0.5},
	proto.GoblinShaman:     {44, 0.5},
	proto.CragTroll:        {130, 1.2},
	proto.CrystalTrollBoss: {280, 1.5},
	// The Whispering Amberwood's (#576), as the bog's: the myconid is
	// level 7, the scarecrow 8, the wisp 7 to 8, the treant 8 to 9 and the
	// owlbear 9.
	proto.LanternMyconid:  {44, 0.6},
	proto.HollowScarecrow: {64, 0.6},
	proto.ShrineWisp:      {56, 0.5},
	proto.AmberTreant:     {190, 1.2},
	proto.ElderOwlbear:    {380, 1.3},
	// The mountain's (#578), at their own level too: the warrior, the mage,
	// the phantom and the hatchling 9, the gargoyle and the knight 10.
	proto.SkeletonWarrior:  {70, 0.5},
	proto.SkeletonMage:     {58, 0.5},
	proto.KeepPhantom:      {62, 0.5},
	proto.AshenDreadKnight: {260, 1.1},
	proto.CinderHatchling:  {36, 0.6},
	proto.ObsidianGargoyle: {190, 1.2},
}

// arrival is a creature of a wave and the spawn point it is meant for.
type arrival struct{ kind, point int }

// wave gives the creatures of a wave, for so many players in the run.
// Waves 1 and 3 have a Sproutling more for each player past the first, at
// most two more. Wave 4 is the bonus wave.
func wave(n, players int) []arrival {
	extra := min(max(players-1, 0), 2)
	sprouts := func(out []arrival) []arrival {
		out = append(out, arrival{proto.Sproutling, pointNE}, arrival{proto.Sproutling, pointNW})
		for i := 0; i < extra; i++ {
			// The second player's is meant for NE, the third's for NW.
			out = append(out, arrival{proto.Sproutling, []int{pointNE, pointNW}[i]})
		}
		return out
	}
	switch n {
	case 1:
		return sprouts(nil)
	case 2:
		return []arrival{{proto.Cinderhound, pointN}}
	case 3:
		return sprouts([]arrival{{proto.Cinderhound, pointN}})
	case 4:
		return []arrival{{proto.Brambleback, pointN}}
	}
	return nil
}

// place picks where each creature of a wave appears. First each creature
// takes its own point, in the wave's order, if no creature before it has
// it and every player is at least spawnClear from it. Then each that has
// none takes the free point farthest from the players, even if that is
// nearer than spawnClear. If every point is taken, it takes the farthest
// point and moves spawnNudge towards the middle for each creature already
// there, so that none stand in another.
func place(wave []arrival, players [][3]float64) [][3]float64 {
	far := func(i int) float64 {
		d := math.Inf(1)
		for _, p := range players {
			d = min(d, math.Hypot(proto.SparX+spawnPoints[i][0]-p[0], proto.SparZ+spawnPoints[i][1]-p[2]))
		}
		return d
	}
	used := make([]int, len(spawnPoints))
	out := make([][3]float64, len(wave))
	put := func(k, pick int) {
		off := spawnPoints[pick]
		scale := 1 - spawnNudge*float64(used[pick])/math.Hypot(off[0], off[1])
		used[pick]++
		out[k] = [3]float64{proto.SparX + off[0]*scale, groundsFloor, proto.SparZ + off[1]*scale}
	}
	placed := make([]bool, len(wave))
	for k, a := range wave {
		if used[a.point] == 0 && far(a.point) >= spawnClear {
			put(k, a.point)
			placed[k] = true
		}
	}
	for k := range wave {
		if placed[k] {
			continue
		}
		pick := -1
		for i := range spawnPoints {
			if used[i] == 0 && (pick < 0 || far(i) > far(pick)) {
				pick = i
			}
		}
		if pick < 0 {
			pick = 0
			for i := range spawnPoints {
				if far(i) > far(pick) {
					pick = i
				}
			}
		}
		put(k, pick)
	}
	return out
}

// run is the sparring run of the training grounds, or a dungeon run
// (dungeon.go, #324). Both share the creatures' brains, player health,
// going down and getting up.
type run struct {
	number      int
	in          int    // the world it is in: proto.Grounds, or a dungeon's
	delve       *delve // a dungeon run's own; nil for Sparring
	phase       int
	wave, waves int
	from, until float64
	players     []*player // in the run, by number
	foes        []*thing  // the creatures of the wave that are not defeated
	closes      float64   // in SparDone: when the end screen goes, if nobody picks
	// calm is when the creatures may attack again, after every player was
	// down at once.
	calm float64
	// ticked is when the helping up of downed keepers last moved on
	// (revives): a dungeon run's or a ward's.
	ticked float64
	// kw is the Keep's ward a run on the land is of (wards.go, #443), nil
	// for any other run; near is how many keepers came near as it woke.
	kw   *keepWard
	near int
	// quest is what a run of a quest's creatures has (quest_fight.go, #462),
	// nil for any other.
	quest *questFight
	peace peaceful // those who read in it (quest_peace.go, #501)
}

func (r *run) has(p *player) bool {
	for _, o := range r.players {
		if o == p {
			return true
		}
	}
	return false
}

// sparring says whether a player is in the run.
func (s *Server) sparring(p *player) bool { return s.spar != nil && s.spar.has(p) }

// runOf gives the run a player is in, a sparring run or a dungeon run, or
// nil.
func (s *Server) runOf(p *player) *run {
	if s.sparring(p) {
		return s.spar
	}
	if p.in == proto.Land && p.inWard != nil && p.inWard.run != nil {
		return p.inWard.run // a ward of the Keep (#443)
	}
	if r := s.questFightOf(p); r != nil {
		return r // a fight of a quest (#462)
	}
	if inDungeon(p.in) {
		if r := s.dungeonOf(p.in); r != nil && r.has(p) {
			return r
		}
	}
	return nil
}

// inRun says whether a player is in a run of either kind, or in a round of a
// duel (#635).
func (s *Server) inRun(p *player) bool { return s.runOf(p) != nil || s.dueling(p) }

// tellRun queues an event for every player in the run.
func (s *Server) tellRun(e proto.Event) {
	for _, p := range s.spar.players {
		p.out = append(p.out, e)
	}
}

func (r *run) state() proto.SparState {
	return proto.SparState{Run: r.number, Phase: r.phase, Wave: r.wave, Waves: r.waves, From: r.from, Until: r.until}
}

// enter puts the run in a phase and tells the players in it.
func (s *Server) enter(phase int, from, until float64) {
	r := s.spar
	r.phase, r.from, r.until = phase, from, until
	s.tellRun(r.state())
}

// sparRequest does what a player asks of the run, if it may be done.
func (s *Server) sparRequest(p *player, act int) {
	switch act {
	case proto.SparStart:
		if s.spar != nil || p.in != proto.Grounds || math.Hypot(p.pos[0]-proto.SparX, p.pos[2]-proto.SparZ) > proto.SparReach {
			return
		}
		if s.duel != nil && s.duel.phase != proto.DuelAsked {
			return // the ring is taken (#635)
		}
		for _, o := range s.players {
			s.tryOver(o) // Sparring is played with one's own (#469)
		}
		if !p.ownHand().Built() {
			s.offerLesson(p, p) // #466; a friend with bare hands looks on
			return
		}
		var in []*player
		for _, o := range s.players {
			if o.here && o.in == proto.Grounds && o.ownHand().Built() {
				in = append(in, o)
			}
		}
		s.startRun(in)
	case proto.SparAgain:
		if !s.sparring(p) || s.spar.phase != proto.SparDone {
			return
		}
		// Only the players still on the end screen go again; anyone else
		// in the grounds joins by the ring.
		s.startRun(append([]*player(nil), s.spar.players...))
	case proto.SparLeave:
		s.leaveRun(p)
	}
}

// startRun starts a new run from wave 1 for some players in the grounds.
// A run that was on the end screen is over, and the carved ground grows
// back.
func (s *Server) startRun(players []*player) {
	if s.duel != nil {
		s.freeRing() // a challenge nobody took yet does not hold the ring (#635)
	}
	s.runs++
	waves := 3
	if s.sparBonus {
		waves = 4
	}
	r := &run{number: s.runs, in: proto.Grounds, waves: waves, wave: 1, players: players}
	for _, p := range players {
		s.dropBlows(p)
		s.unward(p)
		s.untaunt(p)
		p.resetVitals()
	}
	if old := s.spar; old != nil {
		// The run on the end screen is over.
		s.clearFoes(old)
	}
	// Every run starts on clean ground: every carve in the grounds grows
	// back, those of practice outside a run too, so nobody reads an old
	// crater as part of a new attack (#203).
	s.tellCarving(s.carving.HealAll(s.now))
	s.spar = r
	if !s.dummy.hidden {
		// The target to practise on is out of the way, at once.
		s.dummy.hidden = true
		s.tellIn(proto.Grounds, nil, proto.Vanished{ID: s.dummy.id, At: s.now})
	}
	for _, p := range r.players {
		s.tellIn(proto.Grounds, nil, p.vitals())
	}
	s.enter(proto.SparBanner, s.now, s.now+sparBanner)
}

// resetVitals makes a player whole and up, for a new run or none.
func (p *player) resetVitals() {
	p.health, p.down, p.settling, p.dodges = p.most(), false, false, 0
	p.guard, p.guardFrom, p.guardUntil = nil, 0, 0 // #371 S3
	p.ward, p.wardFrom, p.wardUntil = 0, 0, 0
	p.parts = keeperParts{} // #480
	p.flask.cut()           // #670
	p.echo.leaves = nil     // the Echoes' leaves go out (#486)
	p.prev = p.pos
	p.gate = nil
	p.downAt, p.upAt, p.safeUntil = 0, 0, 0
	p.revive, p.helped, p.wind = 0, false, false
}

func (p *player) vitals() proto.Vitals {
	return proto.Vitals{Who: p.number, Health: p.health, Most: p.most()}
}

// leaveRun takes a player out of the run (design, #177): only they leave,
// and the run goes on for the others. The creatures of the wave stay as
// they are; the next wave is sized for the players still in it. A player
// who is still in the grounds hears SparOff, with no end screen and no
// embers, and everyone there hears that they are whole. They may start or
// join again only when this run is over. When nobody is left, the run is
// over. A downed player who leaves changes nothing for the others; an up
// player who leaves may leave only downed players, who then get up
// together.
func (s *Server) leaveRun(p *player) {
	s.quitDuel(p) // #635
	r := s.spar
	if r == nil || !r.has(p) {
		return
	}
	// The keeper remains in the grounds on SparLeave, so end and tell the
	// states which resetVitals is about to clear. A pending blow is also a
	// run action and must not land after its keeper leaves.
	s.dropBlows(p)
	s.unward(p)
	s.untaunt(p)
	rest := r.players[:0]
	for _, o := range r.players {
		if o != p {
			rest = append(rest, o)
		}
	}
	r.players = rest
	wasDown := p.down
	p.resetVitals()
	s.refill(p) // #670
	if p.here && p.in == proto.Grounds {
		p.out = append(p.out, proto.SparState{})
		s.tellIn(proto.Grounds, nil, p.vitals())
	}
	if len(r.players) == 0 {
		s.endRun()
		return
	}
	if !wasDown {
		s.allDown(r)
	}
}

// endRun ends the run: its creatures go at once, the target to practise on
// is back, whole, and the carved ground grows back.
func (s *Server) endRun() {
	s.clearFoes(s.spar)
	s.spar = nil
	s.tellCarving(s.carving.HealAll(s.now))
	d := s.dummy
	d.hidden, d.health = false, d.most
	s.tellIn(proto.Grounds, nil, d.said())
}

// clearFoes takes away the creatures of a run that are still there.
func (s *Server) clearFoes(r *run) {
	for _, t := range r.foes {
		s.removeThing(t)
		s.tellOf(r, proto.Vanished{ID: t.id, At: s.now})
	}
	r.foes = nil
}

func (s *Server) removeThing(t *thing) {
	rest := s.things[:0]
	for _, o := range s.things {
		if o != t {
			rest = append(rest, o)
		}
	}
	s.things = rest
}

// spawnWave puts the creatures of the run's wave in the grounds, at the
// moment their spawn cue starts, each facing the middle of the ring.
func (s *Server) spawnWave(at float64) {
	r := s.spar
	list := wave(r.wave, len(r.players))
	var near [][3]float64
	for _, p := range r.players {
		near = append(near, p.pos)
	}
	for k, pos := range place(list, near) {
		kind := list[k].kind
		f := foes[kind]
		s.lastID++
		t := &thing{
			in: proto.Grounds, id: s.lastID, kind: kind, pos: pos,
			yaw:    math.Atan2(proto.SparZ-pos[2], proto.SparX-pos[0]),
			health: f.health, most: f.health, girth: f.girth, since: at, run: r, level: sparLevel,
			// Creatures next to each other circle opposite ways.
			brain: &brain{at: at + sparCue, turn: float64(1 - 2*(k%2))},
		}
		s.things = append(s.things, t)
		r.foes = append(r.foes, t)
		s.tellIn(proto.Grounds, nil, t.said())
	}
}

// active says whether a creature's spawn cue is over at a moment.
func (t *thing) active(at float64) bool { return t.since == 0 || at >= t.since+sparCue }

// defeat takes away a creature whose health is gone: it fades out. The
// last of a wave clears it, or after the last wave wins the run. In a
// dungeon run, the dungeon's rules follow (delveDefeat).
func (s *Server) defeat(t *thing, at float64) {
	r := t.run
	s.diaryBeaten(t) // #622
	s.removeThing(t)
	if t.brain.winding() {
		// Defeated in its wind-up: the attack stops, and its ground fades.
		s.tellThing(t, proto.Cancelled{ID: t.id, At: at})
		s.telegraphCancelled(t, at)
	}
	s.tellThing(t, proto.Vanished{ID: t.id, At: at, Fade: true})
	s.secondWind(r, t) // #604
	if r != nil && r.quest != nil {
		s.questCalm(r, t) // #462
		return
	}
	s.questCounts(r, t)
	if r != nil && r.delve != nil {
		s.delveDefeat(r, t, at)
		return
	}
	if r != nil && r.kw != nil {
		s.wardDefeat(r, t)
		return
	}
	if r == nil || r != s.spar {
		return
	}
	s.sparXP(r, t.pos)
	rest := r.foes[:0]
	for _, o := range r.foes {
		if o != t {
			rest = append(rest, o)
		}
	}
	r.foes = rest
	if len(r.foes) > 0 || r.phase != proto.SparFight {
		return
	}
	s.echoWon(r, "") // #486
	if r.wave >= r.waves {
		s.enter(proto.SparWon, at, at+sparWon)
	} else {
		s.enter(proto.SparClear, at, at+sparClear)
	}
}

// sparTick moves the run on to now: players get up, and phases whose time
// is over give way to the next.
func (s *Server) sparTick() {
	r := s.spar
	if r == nil {
		return
	}
	s.rise(r)
	for r.until != 0 && r.until <= s.now {
		at := r.until
		switch r.phase {
		case proto.SparBanner:
			s.spawnWave(at)
			s.enter(proto.SparSpawn, at, at+sparCue)
		case proto.SparSpawn:
			s.enter(proto.SparFight, at, 0)
		case proto.SparClear:
			r.wave++
			s.enter(proto.SparBanner, at, at+sparBanner)
		case proto.SparWon:
			// Until stays 0: the end screen ends on what players pick, and
			// at the latest sparShown later.
			r.closes = at + sparShown
			s.enter(proto.SparDone, at, 0)
			for _, p := range r.players {
				s.tellRun(proto.Embers{Who: p.number, Dodges: p.dodges, Embers: emberCount(p.dodges, r.waves)})
			}
		default:
			return
		}
	}
	if r.phase == proto.SparDone && s.now >= r.closes {
		s.closeRun()
	}
}

// rise stands up the players of a run whose time down is over. A keeper in a
// dungeon who waits for a friend has no time (upAt 0, #326).
func (s *Server) rise(r *run) {
	for _, p := range r.players {
		if p.down && p.upAt > 0 && p.upAt <= s.now {
			s.getUp(p)
		}
	}
}

// settled stops waiting for a keeper who was put somewhere to say they are
// there, once their safe time is over. It is for every keeper, not only those
// of a run: after a slow frame, one who came by a waystone can be more than
// settleReach away at their first Moved, and would not be heeded again.
func (s *Server) settled() {
	for _, p := range s.players {
		if p.settling && s.now >= p.safeUntil {
			p.settling = false
		}
	}
}

// closeRun ends a run whose end screen has shown long enough: the players
// still on it are back in the grounds, whole, outside the run.
func (s *Server) closeRun() {
	for _, p := range s.spar.players {
		s.dropBlows(p)
		s.unward(p)
		s.untaunt(p)
		p.resetVitals()
		s.refill(p) // training costs no potions (#670)
		p.out = append(p.out, proto.SparState{})
		s.tellIn(proto.Grounds, nil, p.vitals())
	}
	s.endRun()
}

// harm takes health from a player in the run, from a creature's hit at a
// moment: after their armour, their raised shield and their ward (#371
// S3). A player who is down, or safe after getting up, is not hurt, and nor
// is one who has just come to the land and is still loading it (#545). It
// says whether the player was hit.
func (s *Server) harm(p *player, by *thing, harm int, at float64) bool {
	r := s.runOf(p)
	if r == nil || p.down || at < p.safeUntil || p.in == proto.Land && at < p.loadsUntil || harm <= 0 || s.scene.NoHarm {
		return false
	}
	if walled(p, by) {
		return false // the edge of an arena is between them (#670)
	}
	if s.behindGiant(p, at) {
		return false // the Old Keeper's shield (#485)
	}
	if s.inPeace(r, p) {
		return false // they read (#501)
	}
	p.foughtAt = s.now         // #670: also when a shield or a ward takes it all
	s.echoStopAt(p, at)        // being hit ends an Echo (#486)
	s.thorns(p, by, harm, at)  // Thorn Bounce (#604)
	harm = s.armoured(p, harm) // #323
	whole := harm
	harm = s.guarded(p, by, harm, at) // a raised shield (#371 S3)
	blocked := harm < whole
	harm = s.ownStruck(p, by, harm, at) // a weapon's own part (#469)
	harm = s.befriended(r, p, harm)     // a friend's Good Friend (#604)
	harm = s.warded(p, harm, at)        // then a ward takes what it can
	if harm <= 0 {
		s.diaryStruck(p, by, 0, blocked)
		return true // the ward took it all: Warded told it
	}
	if a := by.arena(); a != nil {
		a.last = s.now
	}
	harm = min(harm, p.health)
	p.health -= harm
	s.diaryStruck(p, by, harm, blocked) // #622
	s.tellOf(r, proto.PlayerHurt{Who: p.number, By: by.id, Harm: harm, Health: p.health, At: at})
	if p.health == 0 {
		s.knockDown(p, at)
	}
	return true
}

// knockDown downs a player whose health is gone. If every player in the
// run is down now, they all get up together, downTime after this one, and
// the creatures wait calmTime after that.
func (s *Server) knockDown(p *player, at float64) {
	r := s.runOf(p)
	if p.flask.until > 0 {
		p.flask.cut()
		s.tellPotions(p, proto.DrinkOK)
	}
	s.sweepLoot(p) // A dungeon retry can stand them up before the next tick.
	s.untaunt(p)   // Shield Bang ends, rather than resuming if they get up soon.
	if r.delve != nil {
		s.delveDown(r, p, at) // downed and revive (#326)
		return
	}
	if r.kw != nil {
		s.wardDown(r, p, at) // a ward of the Keep (#443)
		return
	}
	p.down, p.downAt, p.upAt = true, at, at+downTime
	s.dropBlows(p)
	s.tellOf(r, proto.Downed{Who: p.number, At: at, UpAt: p.upAt})
	if r.quest != nil {
		// Each gets up by themselves, where they are (#462).
		r.calm = max(r.calm, p.upAt)
		return
	}
	s.allDown(r)
}

// allDown arranges a common recovery when every player left in a run is
// down. Membership can make this become true as well as a knockdown can.
func (s *Server) allDown(r *run) {
	upAt := 0.0
	for _, o := range r.players {
		if !o.down {
			return
		}
		upAt = max(upAt, o.downAt+downTime)
	}
	for _, o := range r.players {
		o.echo.leaves = nil // they lost (#486)
		if o.upAt != upAt {
			o.upAt = upAt
			s.tellOf(r, proto.Downed{Who: o.number, At: o.downAt, UpAt: o.upAt})
		}
	}
	r.calm = upAt + calmTime
}

// getUp stands a downed player up on the edge of the ring, at the point of
// it nearest to where they fell, facing the middle; in a dungeon, where
// they knelt (delveUp, #326). The server moves them; their game moves its
// own body when it hears Up.
func (s *Server) getUp(p *player) {
	if r := s.runOf(p); r != nil && (r.delve != nil || r.kw != nil || r.quest != nil) {
		s.delveUp(r, p)
		return
	}
	dx, dz := p.pos[0]-proto.SparX, p.pos[2]-proto.SparZ
	d := math.Hypot(dx, dz)
	if d < 1e-9 {
		// Fallen in the very middle: up on the side players arrive from.
		dx, dz, d = 0, -1, 1
	}
	p.pos = [3]float64{proto.SparX + dx/d*sparRing, groundsFloor, proto.SparZ + dz/d*sparRing}
	p.yaw = math.Atan2(-dz, -dx) // towards the middle, and the creatures (design, #177)
	p.prev = p.pos
	p.down, p.health = false, upHealth
	s.refill(p) // #670
	p.safeUntil = p.upAt + safeTime
	p.settling = true
	s.tellIn(proto.Grounds, nil, proto.Up{Who: p.number, Pos: p.pos, Yaw: p.yaw, Health: p.health, SafeUntil: p.safeUntil})
}

// heed says whether the server takes a player's Moved. A player who is
// down cannot move. One who just got up is where the server put them until
// their game says it is there too: a Moved sent before the game heard Up
// would put them back where they fell.
func (s *Server) heed(p *player, pos [3]float64) bool {
	if p.down && s.inRun(p) {
		return false
	}
	// A keeper whose bubble opened out of a ward settles all the same (#609).
	if p.settling {
		if math.Hypot(pos[0]-p.pos[0], pos[2]-p.pos[2]) > settleReach {
			return false
		}
		p.settling = false
	}
	return true
}

// joinGrounds tells a player who came into the grounds during a run the
// health of the players in it. They are not in the run: they join at the
// next start or Again.
func (s *Server) joinGrounds(p *player) {
	if s.spar == nil {
		return
	}
	for _, o := range s.spar.players {
		p.out = append(p.out, o.vitals())
	}
}
