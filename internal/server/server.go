// Package server owns a world: its blocks, its land, and who is on it. It
// is the one place a block changes. A client asks (a proto.Request); the
// server decides by the rules of the land, changes the world, and tells
// every client what is now true (proto.Events).
//
// It has no window and no network of its own, and does not use the
// graphics library. A program that is both client and server calls it
// directly; a network layer will carry the same messages.
//
// A Server is not safe for use from more than one goroutine at a time.
package server

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/carve"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/duel"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/flow"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homecheck"
	"github.com/TysonLabs/emberkeep/internal/journal"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// DefaultCapacity is how many players may have land on a server whose
// host has not said.
const DefaultCapacity = 12

// Config is how a server is set up.
type Config struct {
	Seed uint32
	// Capacity is how many players may have land: from 1 to
	// worldgen.MaxPlayers. Zero means DefaultCapacity.
	Capacity int
	// SparBonus turns on the fourth wave of a sparring run, the bonus
	// wave with the Brambleback. It is off for the first playtest.
	SparBonus bool
	// OpenEnd opens the tier's end dungeon to every keeper, cleared or
	// not, and SkipTo starts each dungeon run at that room, its doors
	// before it open (#325): for pictures and playtests, never a real
	// server.
	OpenEnd bool
	SkipTo  int
	// Armed starts new keepers with the four basic weapons, without
	// Pip's Lessons (unlock.go, #467): for tests, pictures and
	// measurements. A game or a server for players leaves it false.
	Armed bool
	// AllWeapons, over 0, gives every new keeper all the weapon types that
	// are built, each at this level (#469): to try a weapon that no quest
	// gives yet, never a real server.
	AllWeapons int
	// Quests are the quests to play, nil for the game's (quest.Built, #462):
	// for tests and tools with quests of their own.
	Quests *quest.Book
	// Generate makes the world of a land, nil for the usual way: for tests
	// of other packages that make many servers with the same land.
	Generate func(worldgen.Land) *world.World
	// OldLayout makes the new world with the Old layout of land and not the
	// Home layout (#549): for tests of what a world from before still plays.
	OldLayout bool
	// DayMinutes is how long a whole day and night takes, in real
	// minutes (#400): from daytime.MinDayMinutes to
	// daytime.MaxDayMinutes. Zero means the data's (20).
	DayMinutes float64
	// Playtest makes a world for the playtest scenes (scene.go, #624): only
	// it lets ApplyScene set a keeper up, and it is never saved. Never a
	// server for players, or a kept world.
	Playtest bool
}

// shown is how the other players are told where a player is.
func (p *player) shown() proto.Player {
	return proto.Player{Who: p.number, Name: p.name, Pos: p.pos, Yaw: p.yaw, Aim: p.aim, Weapon: p.char.Hand}
}

// player is someone with land on the server, here now or not.
type player struct {
	number int // from 1; the hexagon of this number is theirs
	key    [32]byte
	name   string
	gait   gait // how fast they go (aggro.go, #670)
	equal  bool // in a duel with equal gear: what they wear and their level count for nothing (#635)
	here   bool
	pos    [3]float64
	yaw    float64
	aim    float64       // the way they aim (protocol 6); not saved
	rise   float64       // and how far up, in radians (protocol 32)
	out    []proto.Event // what has not been sent to them yet

	fighting bool   // the weapon is out
	blows    []blow // blows that have started and not yet landed

	in      int        // the world they are in: proto.Land, or another
	left    [3]float64 // away from the land: where they stood on it
	leftYaw float64

	// blueprints are the player's saved builds, by slot: a chunk's bytes,
	// or nil for an empty slot. shapes are the same, read, and names
	// their names (blueprint.go).
	history    history      // undo and redo in their workshop (undo.go)
	landSteps  landHistory  // undo and redo on their own land (landundo.go)
	clipboard  *build.Shape // their copy of a box in their workshop, to paste
	blueprints [build.Slots][]byte
	shapes     [build.Slots]*build.Shape
	names      [build.Slots]string
	// blocks are the player's own painted blocks, by slot, nil for an
	// empty one (myblocks.go). A block is never changed once kept, so it
	// is shared with snapshots.
	blocks [world.CustomSlots]*myblock.Block
	// bar is the player's build bar (bar.go, #311), and barSeq the Seq of
	// the last SetBar heard since they joined (not saved).
	bar    [proto.BarSlots]proto.BarSlot
	barSeq int
	// char is the keeper's Season 1 progress (progress.go, #322).
	char progress.Character
	// kit is the keeper's gear (gear.go, #323). A Kit is never changed
	// in place, so it is shared with snapshots.
	kit gear.Kit
	// drops are the pieces that lie on the ground for them alone (grounddrops.go).
	drops []*groundDrop
	// lent says that a quest lent the weapon type in hand (unlock.go), over
	// lentOver, which they held before. Not saved.
	lent     bool
	lentOver progress.Type
	// trying says that the lent weapon is one tried in the training grounds
	// (#469, tryOut).
	trying bool
	// charm is the last keepsake they used, in world charmIn, charmAgain when
	// they may use one again, and helpAt when one they wear helps next (charms.go).
	charm              proto.CharmUsed
	charmIn            int
	charmAgain, helpAt float64
	sparkAt            float64 // when their next Warm Spark may fly (perks.go)
	// deeds are the dungeons they have cleared and the challenges they
	// have done (dungeon.go, #324). Never changed in place either.
	deeds dungeon.Deeds
	// finds are the Keep's keys they carry and its hidden rooms they have
	// found (secrets.go, #444). Never changed in place either.
	finds keepplan.Finds
	// ledger is their chests opened and bounties taken in the Keep
	// (keeploot.go, #451). Never changed in place either.
	ledger keepplan.Ledger
	// journal is their quests (#461), known what they have found of the
	// Codex (#483) and looks the looks they made (#487). Never changed in
	// place either.
	journal quest.Journal
	q       questing // what is of the moment of their quests (quest_engine.go, #462)
	known   codex.Known
	looks   madelook.Shelf
	arrival feats.Arrival // how far their first minutes are (#609)
	// outfitTold is what the others were last told they wear (outfit.go),
	// and built what they built since the last Tick (heard.go).
	outfitTold proto.Outfit
	// standsTold is what everyone was last told of their stands (stands.go).
	standsTold []proto.Stand
	built      proto.Built
	// extra is what their worn gear and keeper level add to their most
	// health (gear.go).
	extra int

	// In a sparring run (spar.go): health, and whether the player is
	// down, from when and until when; the time until which they cannot be
	// hurt after getting up; and whether the server waits for their game
	// to say it is where the server put them.
	health         int
	dodges         int        // clean dodges in this run
	prev           [3]float64 // where the Moved before the last said: for fair hits
	down, settling bool
	rolled         float64 // when their last dodge roll that counted started (dodge.go)
	hasRolled      bool
	leap           leap // their way through the air (dodge.go)
	downAt, upAt   float64
	safeUntil      float64
	// loadsUntil is until when a player who joined, or came back to the land, may still be at the
	// loading screen (#545): nothing hurts them before their game first
	// says where they stand, or this time.
	loadsUntil float64
	// In a dungeon run (#326): how far a friend has helped them up, from
	// 0 to 1, whether a friend stands by now, and whether they get up by
	// a second wind.
	revive float64
	helped bool
	wind   bool
	// A raised shield and a ward (#371 S3, states.go): the guard up from
	// guardFrom until guardUntil, and ward harm the ward still takes from
	// wardFrom until wardUntil.
	guard                 *combat.Guard
	guardFrom, guardUntil float64
	block                 holding // the held block (block.go)
	// swungAt is when their last blow that swings something landed.
	swungAt             float64
	ward                int
	wardFrom, wardUntil float64
	parts               keeperParts // the shared skill parts' (#480, parts.go)

	echo echoes // the Echoes (#486, echoes.go)

	// party is their party (party.go, #326), or nil for none, and
	// friendsTold what they were last told of its other keepers' health.
	party       *party
	friendsTold [dungeon.MaxParty]proto.Vitals
	pingAgain   float64 // when they may give a sign again (pings.go, #609)

	// inWard is the Keep's ward they stand in (wards.go, #443), nil for
	// none.
	inWard *keepWard
	// Potions, orbs and the rest out of a fight (potions.go, orbs.go, #670).
	flask    flask
	orbs     []*orb
	foughtAt float64 // when they last took harm or did some
	rested   float64 // up to when their rest has healed them, 0 for none
	atStone  bool    // where their potions are filled
	// The Hearth-Bubble (bubble.go, #609): when, downed in a ward, theirs
	// opens by itself, until when the Old Keeper holds it, and the last safe
	// ground of the land they stood on, nil for none yet.
	bubbleUntil, bubbleHeld float64
	// arena is the boss's arena whose fight they are in, and gate the one they
	// fell in as its boss became whole: they get up at its gate at gateAt.
	// bossBar is the one whose boss their bar shows, and bounced when they may next be
	// shown a blow that its edge stops (arena.go, #670).
	arena, gate, bossBar *arena
	gateAt, bounced      float64
	safeSpot             *[3]float64
	// packZone is the zone they were last told of in the packs' ward
	// (pockets.go, #570).
	packZone *packZone
	// packXP is the XP of the packs' creatures beaten with them there that
	// they do not have yet, site by site, and packRemainder what was less than
	// one XP when they were paid (payPacks).
	packXP        map[*pocket]float64
	packRemainder float64
}

// onLand gives where a player stands on the land, or stood when they left
// it for another world. It is the place that is saved.
func (p *player) onLand() ([3]float64, float64) {
	if p.in != proto.Land {
		return p.left, p.leftYaw
	}
	return p.pos, p.yaw
}

// Server is one world and the players on it.
type Server struct {
	knockTuning *knockback.Tuning // a test's own (knocks); nil is the built-in one
	playtest    bool              // Config.Playtest (#624)
	scene       playtest.Scene    // the one that applies (scene.go): the zero Scene on every other server
	capacity    int
	land        worldgen.Land
	hearths     map[int][3]float64 // where each keeper's is, once asked (hearthOf)
	world       *world.World
	water       *flow.Water // moves the land's water (water.go, #388)
	players     []*player   // by number, less one
	dirty       bool        // something has changed since the last Snapshot
	// upgradedFrom is the form of the file LoadFile upgraded the world
	// from, 0 if none (save.go, #441).
	upgradedFrom int
	// firsts are who found each mix and Echo first (#483). Never changed in
	// place.
	firsts codex.Firsts
	// waystones are the lit ones (#633), and bests the best times against the
	// bosses (#635). Never changed in place.
	waystones feats.Waystones
	bests     feats.Bests
	// open is which of the Keep's hidden rooms have their doors open, by
	// the rooms' ids (secrets.go, #444), and secrets where the Keep's
	// secrets are in this land, worked out once.
	open    map[string]bool
	pulled  leverPull // secrets_pull.go
	secrets *worldgen.KeepSecrets

	now float64 // seconds the server has run, as Tick has counted them
	// day is the phase of the day on the land, 0 at sunrise to 1 at the
	// next, dayLength the seconds a whole day takes, and clockTold when
	// the players were last told it (daytime.go, #400).
	day, dayLength, clockTold float64
	things                    []*thing // what is in the worlds that is not a player
	lastID                    int      // the ID of the newest thing

	grounds *world.World  // the training grounds, beside the land
	dummy   *thing        // the target to practise on, in the grounds
	carving *carve.Ground // what hits have carved in the grounds (carving.go)

	// workshops are the players' workshops, by player number, made the
	// first time each goes there. They are kept while the server runs and
	// are not saved (workshop.go).
	workshops map[int]*world.World

	// progress is the progress rules, nil for the built-in ones, and
	// clock gives the day for the Sparring XP cap, nil for the real one
	// (progress.go). Tests set them.
	progress *progress.Tuning
	clock    func() int64
	// weapons are the weapons the server plays by, nil for the built-in
	// ones (combat.Of). Tests set them, for a weapon with more skills
	// than the data has yet (#371).
	weapons map[progress.Type]*combat.Weapon
	// gearRules is the gear rules, nil for the built-in ones, and rolls
	// where gear's rolls come from, nil for a source the server makes on
	// first use (gear.go). Tests set them.
	gearRules *gear.Tuning
	rolls     gear.Rand

	// shots, spots and burns are the starter weapons' arrows and bolts in
	// flight, placed skills on the ground, and burning hits (weapons.go).
	shots    []*shot
	spots    []*spot
	burns    []*burn
	perkHits []perkHit // sparks and thorns on their way (perks.go)
	parts    parts     // the shared skill parts (#480, parts.go)
	mixes    mixing    // a skill through a friend's (#484, mixes.go)
	// lanterns are the parties' (#485, lantern.go).
	lanterns []*lantern

	spar *run // the sparring run of the grounds, or nil
	// The duel that has the ring or is asked for, the board beside it by
	// player, and who asked when and is left alone by whom until when (#635,
	// duel.go). None of it is saved.
	duel       *bout
	duelBoard  map[int]duelTally
	duelAsked  map[*player]float64
	duelLeft   map[[2]*player]float64
	duelTuning *duel.Tuning // a test's own numbers, or nil
	runs       int          // how many runs have started: the number of the last
	sparBonus  bool         // runs have the bonus wave

	// dungeons are the dungeon runs going on (dungeon.go, #324), each in a
	// world of its own. dungeonTier is the dungeons, nil for the built-in
	// ones; tests set it.
	dungeons    []*run
	dungeonTier *dungeon.Tier
	// openEnd and skipTo are Config's.
	openEnd    bool
	skipTo     int
	armed      bool // Config's (unlock.go)
	allWeapons int  // Config's
	// The quests (#462): the book played by, nil for the game's; the fights
	// and the set pieces that go on now; the set pieces' blocks, by id, once
	// made; and when the quests were last looked at and are next.
	quests               *quest.Book
	questFights          []*run
	questScenesOn        []*questScene
	questStages          map[string]*world.World
	planReady            <-chan struct{}                  // closed when plan has its worlds
	plan                 func() map[string]*world.World   // quest_scene_plan.go
	generate             func(worldgen.Land) *world.World // Config's, or nil
	questLands           map[int]*landLook                // quest_home.go
	questGround          map[int]homecheck.Land
	samples              map[[3]int][3]int // quest_sample.go: where each is
	sampled              [][3]int          // and what a playtest scene changed for them and has not told
	questLast, questNext float64
	questTold            []toldAll // what the whole server was told of lately (quest_told.go)
	// partyNews: a party, an invitation, a keeper here or a weapon
	// changed, and the keepers here are told (party.go, #326).
	partyNews bool

	// keepWards are the Keep's wards (wards.go, #443), placed on the first
	// tick (wardsMade); wardsRules are their rules, nil for the game's.
	// Tests set them.
	keepWards  []*keepWard
	wardsMade  bool
	wardsRules *keepplan.Wards
	// keepChests are the Keep's chests (keeploot.go, #451), placed with
	// the wards; lootRules and bountyRules are the loot's and the
	// board's rules, nil for the game's; keepDayTold is the Keep's day the
	// keepers were last told of, and keepDayAt when it was last looked at.
	// Tests set the rules.
	keepChests  []*keepChest
	lootRules   *keepplan.Loot
	bountyRules *keepplan.Bounties
	keepDayTold int64
	keepDaySeen bool
	keepDayAt   float64
	// wardsTellAll tells every keeper on the land of every ward's
	// creatures, as before interest management: the measure's "before".
	wardsTellAll bool

	// packs is the encounter pockets of the open land (pockets.go, #567),
	// placed on the first tick (pocketsMade); nil with no site. dawns
	// counts the sunrises since the server started. encounters is each zone's
	// tuning, testSites the sites by zone and testKinds the kinds of a test,
	// nil for the game's.
	packs       *landPacks
	pocketsMade bool
	dawns       int
	encounters  []*encounter.Tuning
	testSites   map[string][]encounter.Site
	testKinds   map[string]int

	diary *diary // the playtest journal (diary.go, #622), nil for none
}

// Errors that Join gives.
var (
	ErrFull    = errors.New("server: every place on this server is taken")
	ErrName    = errors.New("server: a name is 1 to 24 letters, digits, spaces, - or _")
	ErrHere    = errors.New("server: this player is here already")
	ErrTaken   = errors.New("server: another player has that name")
	ErrKey     = errors.New("server: the player gave no key")
	ErrVersion = errors.New("server: the game and the server are different versions")
)

// generate makes the world of a new server's land. Tests swap in a copy of
// a world made once (main_test.go): a whole land takes about a second.
var generate = worldgen.Land.Generate

// New makes a server with a new world: the heart alone, and no players.
func New(c Config) (*Server, error) {
	if c.Capacity == 0 {
		c.Capacity = DefaultCapacity
	}
	if c.Capacity < 1 || c.Capacity > worldgen.MaxPlayers {
		return nil, fmt.Errorf("server: the capacity must be from 1 to %d", worldgen.MaxPlayers)
	}
	// The land for every place is made now, so that nothing but a start
	// of the server ever has to wait for land.
	length, err := dayLength(c.DayMinutes)
	if err != nil {
		return nil, err
	}
	land, fresh := worldgen.Fresh(c.Seed, c.Capacity), generate
	if c.OldLayout {
		land = worldgen.FreshOld(c.Seed, c.Capacity)
	}
	if c.Generate != nil {
		fresh = c.Generate
	}
	s := &Server{capacity: c.Capacity, land: land, world: fresh(land), dirty: true, sparBonus: c.SparBonus, openEnd: c.OpenEnd, skipTo: max(0, c.SkipTo), armed: c.Armed, allWeapons: c.AllWeapons, quests: c.Quests, playtest: c.Playtest, generate: c.Generate, day: startPhase(), dayLength: length}
	s.openGrounds()
	s.startWater()
	return s, nil
}

// Land returns the land as it is now.
func (s *Server) Land() worldgen.Land { return s.land }

// Capacity returns how many players may have land.
func (s *Server) Capacity() int { return s.capacity }

// World returns the server's world, to read. Only the server changes it.
func (s *Server) World() *world.World { return s.world }

// CleanName gives a name as the server keeps it, and whether it is one: 1
// to proto.MaxName characters of letters, digits, spaces, - and _, with no
// space at either end and no two together. A name that is too long as it is
// given is refused before it is looked at, so a huge one costs nothing.
func CleanName(name string) (string, bool) {
	if len(name) > proto.MaxNameBytes || utf8.RuneCountInString(name) > proto.MaxName {
		return "", false
	}
	if !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
		return "", false // a tab or a new line is not a space
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || utf8.RuneCountInString(name) > proto.MaxName {
		return "", false
	}
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' && r != '_' {
			return "", false
		}
	}
	return name, true
}

// find gives the player of a name, whatever its case.
// byKey gives the player with a key, here or not.
func (s *Server) byKey(key [32]byte) *player {
	for _, p := range s.players {
		if p.key == key {
			return p
		}
	}
	return nil
}

// named gives the player with a name, here or not. Capitals do not count.
func (s *Server) named(name string) *player {
	for _, p := range s.players {
		if strings.EqualFold(p.name, name) {
			return p
		}
	}
	return nil
}

func (s *Server) at(who int) *player {
	if who < 1 || who > len(s.players) || !s.players[who-1].here {
		return nil
	}
	return s.players[who-1]
}

// Join lets a player in and gives their number. A player is known by
// their key: one who was here before gets their number, their land and
// their place back, under whatever name they give now. A new player gets
// the next hexagon. The player's first events are a Welcome, every chunk
// of the world, and the players who are here.
func (s *Server) Join(h proto.Hello) (int, error) {
	if h.Version != proto.Version {
		return 0, ErrVersion
	}
	if h.Key == ([32]byte{}) {
		return 0, ErrKey
	}
	name, ok := CleanName(h.Name)
	if !ok {
		return 0, ErrName
	}
	p := s.byKey(h.Key)
	if other := s.named(name); other != nil && other != p {
		return 0, ErrTaken
	}
	switch {
	case p != nil && p.here:
		return 0, ErrHere
	case p == nil && len(s.players) >= s.capacity:
		return 0, ErrFull
	case p == nil:
		p = &player{number: len(s.players) + 1, key: h.Key, bar: proto.DefaultBar()}
		s.newKeeper(p)
		s.players = append(s.players, p)
		x, z := s.home(p.number)
		p.pos = physics.Spawn(s.world, x, z).Pos
	}
	// A lever door may have been closed while this keeper was offline.
	// Reopen it before their first chunks if they return inside its room.
	s.reopenLeverRoom(p.pos, physics.HalfWidth)
	s.makePlan() // quest_scene_plan.go
	p.name, p.here, s.dirty = name, true, true
	stored := s.world.StoredChunks()
	p.out = append(p.out[:0], proto.Welcome{You: p.number, Seed: s.land.Seed, Players: s.land.Players, Zones: s.land.Zones(), Layout: uint8(s.land.Layout), KeepStage: s.land.KeepStage, At: p.pos, Chunks: len(stored)})
	for _, c := range stored {
		p.out = append(p.out, proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])})
	}
	p.out = append(p.out, s.dayClock())
	p.out = p.toldBlueprints(p.out)
	p.out = s.toldBlocks(p.out)
	p.loadsUntil = s.now + loadTime
	p.barSeq = 0
	p.out = append(p.out, proto.Bar{Slots: p.bar})
	p.ownHands()
	s.questJoined(p) // #462
	p.toldProgress(0, p.char.Hand)
	p.fighting, p.blows = false, nil
	s.fit(p)
	p.resetVitals()
	p.toldGear(proto.ActNone, 0, proto.Kept)
	p.out = append(p.out, proto.Deeds{Deeds: p.deeds})
	p.out = append(p.out, proto.Secrets{Finds: p.finds})
	s.tellKeep(p)
	s.toldRecords(p)
	s.toldStands(p) // #604
	p.out = append(p.out, proto.Waystones{Lit: s.waystones})
	s.toldHeroic(p) // #635
	p.out = append(p.out, p.vitals())
	s.potionsJoin(p) // #670
	s.meet(p)
	s.partyNews = true
	s.diaryHere(p, journal.EventJoin)
	return p.number, nil
}

// home is where a player first stands: on their own land, beside their
// hearth, on the side towards the heart.
func (s *Server) home(number int) (x, z float64) {
	g := s.land.Grid()
	x, z = g.Centre(s.land.Layout.Place(number))
	hx, hz := g.Centre(hexgrid.Hex{})
	d := math.Hypot(hx-x, hz-z)
	return x + (hx-x)/d*9, z + (hz-z)/d*9
}

// loadTime is the longest a player who joined or came back is kept from harm while their
// game loads the world, in seconds.
const loadTime = 60

// Leave takes a player off the server. Their land stays theirs.
func (s *Server) Leave(who int) {
	p := s.at(who)
	if p == nil {
		return
	}
	s.sweepLoot(p) // #604
	s.diaryHere(p, journal.EventLeave)
	p.here, p.out, s.dirty = false, nil, true
	p.bossBar = nil
	p.orbs = nil                                     // release the world even if this keeper never rejoins
	p.friendsTold = [dungeon.MaxParty]proto.Vitals{} // their next game knows nothing
	s.lower(p)                                       // observers may see the same keeper return
	p.fighting, p.blows, p.block = false, nil, holding{}
	p.landSteps = landHistory{}
	s.dropOwn(p)
	s.leaveWard(p) // #443
	p.charm = proto.CharmUsed{}
	p.echo = echoes{}
	s.questGone(p) // #462
	s.unwatch(p)
	s.leaveRun(p)    // after p.here: they are told nothing more
	s.quitDungeon(p) // and a dungeon run goes on without them, or ends
	s.leaveParty(p)  // #326
	s.forgetInvites(p)
	s.tell(p, proto.Gone{Who: who})
	// A player always comes back on the land, where they stood on it.
	was := p.in
	p.pos, p.yaw = p.onLand()
	p.aim = p.yaw
	p.in = proto.Land
	if was == proto.Grounds {
		s.groundsLeft()
	}
}

// Events gives what the server has to tell a player since the last call,
// in order, and forgets it. It gives nil for a player who is not here.
func (s *Server) Events(who int) []proto.Event {
	p := s.at(who)
	if p == nil {
		return nil
	}
	s.tellParties()
	s.tellFriends()
	out := p.out
	p.out = nil
	return out
}

func finite(v ...float64) bool {
	for _, f := range v {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
	}
	return true
}

// Handle does what a player asks, if the rules allow it, and tells every
// player what changed. A request that is not allowed, or makes no sense,
// changes nothing and is not an error. It reports how many blocks changed.
func (s *Server) Handle(who int, r proto.Request) int {
	p := s.at(who)
	if p == nil {
		return 0
	}
	// Building is on the land and in the player's own workshop: in the
	// grounds and in a dungeon nothing may be edited.
	w := s.world
	building := p.in == proto.Land
	may := func(x, y, z int) bool { return building && s.land.MayEdit(who, x, y, z) }
	if workshopOwner(p.in) == p.number {
		w, building = s.workshops[p.number], true
		may = func(x, y, z int) bool { return workshop.Inside(x, y, z) }
	}
	// Every edit asks may of a block before it changes it, so asking is
	// where the block as it was is kept: for undo, and to tell one block.
	rec := &recorder{w: w, may: may}
	may = rec.allows
	// The room as it was before a new step in the player's own workshop,
	// kept for Undo once the edit changes something.
	var before []byte
	if workshopOwner(p.in) == p.number && !p.history.open && workshopEdit(r) {
		before = s.roomBytes(p.number)
	}
	var e build.Edit
	undoing := false // the edit is a step undone or redone, not a new one
	if a, ok := r.(proto.QuestAct); ok && a.Act == proto.QuestKnowAll {
		s.knowAll(p) // unlock.go; the other acts are the quests' own
		return 0
	}
	switch r := r.(type) {
	case proto.Moved:
		p.loadsUntil = 0 // their game shows them the world
		if !finite(r.Pos[0], r.Pos[1], r.Pos[2], r.Yaw, r.Aim) || !(math.Abs(r.Rise) <= math.Pi/2) || !s.heed(p, r.Pos) {
			return 0
		}
		r.Pos = p.enclosed(r.Pos) // #670
		s.leaps(p, r.Pos)         // #635
		p.prev, p.pos, p.yaw, p.aim, p.rise = p.pos, r.Pos, r.Yaw, r.Aim, r.Rise
		s.dirty = s.dirty || p.in == proto.Land
		s.tell(p, p.shown())
		s.checkRing(p)
		s.findRooms(p)
		return 0
	case proto.Travel:
		s.travel(p, r.To)
		return 0
	case proto.HeroicAct: // #635
		s.heroicAct(p, r)
		return 0
	case proto.Warp: // #633
		s.warp(p, r)
		return 0
	case proto.ArrivalAct: // #609
		s.arrivalAct(p, r)
		return 0
	case proto.Stance:
		s.stance(p, r.Fighting)
		return 0
	case proto.Strike:
		p.loadsUntil = 0
		s.strike(p, r)
		return 0
	case proto.Roll:
		s.roll(p)
		return 0
	case proto.Block:
		s.block(p, r.On)
		return 0
	case proto.Emote:
		s.emote(p, r)
		return 0
	case proto.Ping:
		s.ping(p, r)
		return 0
	case proto.Motion:
		s.motion(p, r)
		return 0
	case proto.Hold:
		s.hold(p, r)
		return 0
	case proto.DuelAct: // #635
		s.duelRequest(p, r)
		return 0
	case proto.Spar:
		s.sparRequest(p, r.Act)
		return 0
	case proto.DungeonAct:
		s.dungeonRequest(p, r)
		return 0
	case proto.PartyAct:
		s.partyRequest(p, r)
		return 0
	case proto.QuestAct:
		s.questRequest(p, r)
		return 0
	case proto.TalkAct:
		s.talkRequest(p, r)
		return 0
	case proto.PropAct:
		s.propRequest(p, r)
		return 0
	case proto.UseLasting:
		s.useLasting(p, r.ID)
		return 0
	case proto.UpgradeHearth:
		s.upgradeHearth(p)
		return 0
	case proto.UseSecret:
		s.useSecret(p, r.ID)
		return 0
	case proto.Touch:
		s.askStraw(p, r.ID) // #484
		s.ownAsked(p, r.ID) // #469
		return 0
	case proto.Drink: // #670
		s.drink(p)
		return 0
	case proto.TakeLoot: // #604
		s.takeLoot(p, r.ID)
		return 0
	case proto.OpenChest:
		s.openKeepChest(p, r.ID)
		return 0
	case proto.BountyAct:
		s.bountyAct(p, r.Act, r.ID)
		return 0
	case proto.Break:
		if r.Size < 1 || r.Size > build.MaxSize {
			return 0
		}
		e = build.BreakIf(w, r.Cell, r.Size, may)
	case proto.Place:
		if r.Size < 1 || r.Size > build.MaxSize {
			return 0
		}
		// Nobody is walled into a block: not the builder, not anyone else.
		if s.mayUse(p, r.Block) {
			e = build.PlaceIf(w, r.Cell, r.Size, r.Block, may, s.bodies(p.in)...)
		}
		if e.Changed == 0 {
			// A game places the blocks in its own copy of the world before
			// it asks, and may have thought nobody was in the way. Tell it
			// how those chunks are, so its copy is put right.
			// In another world the game is told nothing: it does not
			// place blocks there, and the land's chunks are not that world's.
			if building {
				s.resend(p, w, build.Group(r.Cell, r.Size), r.Size)
			}
			return 0
		}
	case proto.PlacePiece:
		if !build.PieceSize(r.Size) {
			return 0
		}
		if s.mayUse(p, r.Block) {
			e = build.PlacePiecesIf(w, build.Piece{Cell: r.Cell, Sub: r.Sub}, r.Size, r.Block, may, s.bodies(p.in)...)
		}
		// As for Place: the game added the pieces to its own copy first. When
		// only some were added, the block told below puts it right.
		if e.Changed == 0 {
			if building {
				s.resend(p, w, r.Cell, 1)
			}
			return 0
		}
		e.Changed = 1 // pieces of one block
	case proto.BreakPiece:
		if !build.PieceSize(r.Size) {
			return 0
		}
		e = build.BreakPiecesIf(w, build.Piece{Cell: r.Cell, Sub: r.Sub}, r.Size, may)
		if e.Changed == 0 {
			if building {
				s.resend(p, w, r.Cell, 1)
			}
			return 0
		}
		e.Changed = 1 // pieces of one block
	case proto.PlaceFitting:
		if building {
			r.Fitting.Open = false // a game in the same program can send it
			e = build.PlaceFittingIf(w, r.Cell, r.Fitting, s.rules(p, w, may, true))
		}
		if e.Changed == 0 {
			if building {
				s.resend(p, w, r.Cell, 1)
			}
			return 0
		}
	case proto.TakeFitting:
		e = build.TakeFittingIf(w, r.Cell, r.Fitting, may)
		if e.Changed == 0 {
			if building {
				s.resend(p, w, r.Cell, 1)
			}
			return 0
		}
	case proto.Paint:
		if !slices.Contains(build.Brushes, r.Size) {
			return 0
		}
		if s.mayUse(p, r.Block) {
			e = build.PaintIf(w, build.Piece{Cell: r.Cell, Sub: r.Sub}, r.Size, r.Block, may)
		}
		if e.Changed == 0 {
			if building {
				s.resend(p, w, r.Cell, max(1, build.BrushBlocks(r.Size)))
			}
			return 0
		}
	case proto.SaveBlueprint:
		s.saveBlueprint(p, r.Slot, r.Name)
		return 0
	case proto.LoadBlueprint:
		s.loadBlueprint(p, r.Slot)
		return 0
	case proto.DeleteBlueprint:
		s.deleteBlueprint(p, r.Slot)
		return 0
	case proto.PaintBlock:
		s.paintBlock(p, r.Slot, r.Block)
		return 0
	case proto.ForgetBlock:
		s.forgetBlock(p, r.Slot)
		return 0
	case proto.SetBar:
		s.setBar(p, r.Seq, r.Slots)
		return 0
	case proto.PickPerk, proto.PickMastery:
		p.toldProgress(0, p.char.Hand) // the Twists took their place (#477): nothing is kept
		return 0
	case proto.UseCharm:
		s.useCharm(p, r)
		return 0
	case proto.CodexMet:
		s.codexMet(p, r.Entry) // #483
		return 0
	case proto.HoldKey:
		s.holdKey(p, r.On) // the lantern's key (#485)
		return 0
	case proto.PickTwist:
		s.pickTwist(p, r)
		return 0
	case proto.PickLoadout:
		s.pickLoadout(p, r)
		return 0
	case proto.SetWeapon:
		s.setWeapon(p, r.Family)
		return 0
	case proto.Equip, proto.TakeOff, proto.Craft, proto.UpgradePiece, proto.Forge, proto.BreakDown, proto.Gild:
		s.gearRequest(p, r)
		return 0
	case proto.StandAct:
		s.standRequest(p, r) // #604
		return 0
	case proto.RenameBlueprint:
		s.renameBlueprint(p, r.Slot, r.Name)
		return 0
	case proto.DuplicateBlueprint:
		s.duplicateBlueprint(p, r.Slot)
		return 0
	case proto.ClearRoom:
		s.roomStep(p, func(w *world.World) build.Edit { return build.ClearBox(w, workshop.Lo, workshop.Hi) })
		return 0
	case proto.MirrorRoom:
		s.roomStep(p, func(w *world.World) build.Edit { return build.MirrorBox(w, workshop.Lo, workshop.Hi, r.Axis) })
		return 0
	case proto.FillBox:
		if lo, hi, ok := build.Within(r.Lo, r.Hi, workshop.Lo, workshop.Hi); ok && s.mayUse(p, r.Block) {
			s.roomStep(p, func(w *world.World) build.Edit { return build.FillBox(w, lo, hi, r.Block) })
		}
		return 0
	case proto.ReplaceBox:
		if lo, hi, ok := build.Within(r.Lo, r.Hi, workshop.Lo, workshop.Hi); ok && s.mayUse(p, r.To) {
			s.roomStep(p, func(w *world.World) build.Edit { return build.ReplaceBox(w, lo, hi, r.From, r.To) })
		}
		return 0
	case proto.CopyBox:
		s.copyBox(p, r.Lo, r.Hi)
		return 0
	case proto.EditStep:
		p.history.open, p.landSteps.open = false, false
		return 0
	case proto.Undo, proto.Redo:
		_, back := r.(proto.Undo)
		if workshopOwner(p.in) == p.number {
			s.undoStep(p, back)
			return 0
		}
		if !building {
			return 0
		}
		undoing = true
		e = s.landStep(p, back, s.rules(p, w, may, true))
	case proto.Stamp:
		shape := p.clipboard
		if r.Slot != build.Clipboard {
			switch free := keepplan.Free(r.Slot); {
			case free != nil:
				shape = free.Shape // one of the Keep's (#637)
			case r.Slot < 0 || r.Slot >= build.Slots:
				return 0
			default:
				shape = p.shapes[r.Slot]
			}
		}
		if !building || shape == nil {
			return 0
		}
		e = build.Stamp(w, shape, build.Copy{At: r.At, Turn: r.Turn, Mirror: r.Mirror}, s.rules(p, w, may, shape.Fittings > 0))
		// The game stamped its own copy first and may have thought more
		// was allowed: tell it how the whole of the stamp's place is now.
		defer s.resendStamp(p, w, shape, r.At, r.Turn)
	case proto.Chip:
		if !finite(r.From[0], r.From[1], r.From[2], r.Dir[0], r.Dir[1], r.Dir[2], r.Reach, r.Radius) || r.Reach > MaxReach {
			return 0
		}
		e = build.ChipIf(w, r.From, r.Dir, r.Reach, r.Radius, may)
	default:
		return 0
	}
	if e.Changed == 0 {
		return 0
	}
	s.dirty = true // the land and the player's own workshop are both saved (#296)
	step := rec.step()
	s.built(p, r, e.Changed, step)
	if before != nil {
		p.history.push(before)
		p.history.open = true
	}
	if p.in == proto.Land && !undoing {
		p.landSteps.add(step)
	}
	// An edit of one block tells that block: its chunk may be 193 KB of
	// blocks of many types. The client works out which chunks to draw again.
	if len(step.Cells) == 1 {
		for _, o := range s.players {
			if o.here && o.in == p.in {
				o.out = sendCell(o.out, w, step.Cells[0])
			}
		}
		return e.Changed
	}
	// For more, every chunk whose look changed is sent whole, to everyone in
	// the world that changed. A client draws again exactly the chunks it is
	// sent.
	for _, c := range e.Chunks {
		ev := proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])}
		for _, o := range s.players {
			if o.here && o.in == p.in {
				o.out = sendChunk(o.out, ev)
			}
		}
	}
	return e.Changed
}

// rules is what an edit of a player's in w must keep to. count says that
// it may add fittings, so the plot's are counted: once for a request.
func (s *Server) rules(p *player, w *world.World, may build.May, count bool) build.Rules {
	r := build.Rules{May: may, KeepOut: s.bodies(p.in), Has: func(id string) bool { return slices.Contains(p.journal.Opens, id) }}
	if count {
		var own func(x, z int) bool // all of a workshop's
		if p.in == proto.Land {
			own = func(x, z int) bool { return s.land.Owner(s.land.HexAt(x, z)) == p.number }
		}
		r.Fittings = build.FittingsOn(w, own)
	}
	return r
}

// bodies is the space every player in a world fills, which nothing may be
// built in.
func (s *Server) bodies(in int) []build.Box {
	var out []build.Box
	for _, o := range s.players {
		if o.here && o.in == in {
			out = append(out, build.Box{
				Min: [3]float64{o.pos[0] - physics.HalfWidth, o.pos[1], o.pos[2] - physics.HalfWidth},
				Max: [3]float64{o.pos[0] + physics.HalfWidth, o.pos[1] + physics.Height, o.pos[2] + physics.HalfWidth},
			})
		}
	}
	return out
}

// sendChunk adds a changed chunk to what a player is to be told. When the
// same chunk is already waiting in the run of chunks at the end, that one
// is given the new bytes instead, so a game that asks for one edit as
// several grid cubes (a brush off the grid, #280) is sent each chunk once,
// as it is after all of them. Only the run at the end is looked at, of chunks
// and single blocks: any other event before it, such as Entered for another
// world, ends the look.
func sendChunk(out []proto.Event, ev proto.Chunk) []proto.Event {
	if i := waitingChunk(out, ev.At); i >= 0 {
		out[i] = ev
		return out
	}
	return append(out, ev)
}

// sendCell adds the block of w at c, as it is now, to what a player is to be
// told. When its chunk is already waiting in the run at the end, that one is
// given the new bytes instead: a brush off the grid is asked as cubes and
// single blocks, and the game would else be sent its chunk half done.
func sendCell(out []proto.Event, w *world.World, c [3]int) []proto.Event {
	at := [3]int{c[0] / world.ChunkSize, c[1] / world.ChunkSize, c[2] / world.ChunkSize}
	if i := waitingChunk(out, at); i >= 0 {
		out[i] = proto.Chunk{At: at, Data: w.AppendChunk(nil, at[0], at[1], at[2])}
		return out
	}
	return append(out, proto.Cell{At: c, Data: w.AppendCell(nil, c[0], c[1], c[2])})
}

// waitingChunk gives where in out the chunk at waits, in the run of chunks
// and blocks at its end, or -1. No block of that chunk comes after it there:
// sendCell puts such a block in the chunk.
func waitingChunk(out []proto.Event, at [3]int) int {
	for i := len(out) - 1; i >= 0; i-- {
		switch e := out[i].(type) {
		case proto.Cell:
		case proto.Chunk:
			if e.At == at {
				return i
			}
		default:
			return -1
		}
	}
	return -1
}

// resend gives a player the cube of size blocks from low as it is now: the
// block itself for one, and for more every chunk they are in or touch.
func (s *Server) resend(p *player, w *world.World, low [3]int, size int) {
	if size == 1 {
		if world.InWorld(low[0], low[1], low[2]) {
			p.out = sendCell(p.out, w, low)
		}
		return
	}
	seen := map[[3]int]bool{}
	appendAt := func(x, y, z int) {
		if !world.InWorld(x, y, z) {
			return
		}
		c := [3]int{x / world.ChunkSize, y / world.ChunkSize, z / world.ChunkSize}
		if seen[c] {
			return
		}
		seen[c] = true
		p.out = sendChunk(p.out, proto.Chunk{At: c, Data: w.AppendChunk(nil, c[0], c[1], c[2])})
	}
	for y := low[1]; y < low[1]+size; y++ {
		for z := low[2]; z < low[2]+size; z++ {
			for x := low[0]; x < low[0]+size; x++ {
				appendAt(x, y, z)
				for axis := 0; axis < 3; axis++ {
					for _, d := range [2]int{-1, 1} {
						n := [3]int{x, y, z}
						n[axis] += d
						appendAt(n[0], n[1], n[2])
					}
				}
			}
		}
	}
}

// MaxReach is the furthest a chip may be asked to reach, in blocks. It
// bounds the work one request can ask for.
const MaxReach = 64
