package server

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// A saved world is one file: a line that names it, then, packed with gzip:
//
//	the form (a number), the seed, how many hexagons of land there are,
//	from form 22, how many bytes the record of the zones whose land it
//	has takes (#567), then the record that zonefile.AppendPlacings writes,
//	from form 23, the land's layout and the Home Keep's stage (#549),
//	the phase of the day (#400; 8 bytes, a float64)
//	the Keep's Rev (worldgen.Land.KeepRev, #383): its length, then its
//	bytes
//	the Keep's hidden rooms whose doors are open (#444), as
//	keep.AppendIDs writes them: by the rooms' ids, not by blocks
//	from form 19, how many bytes the firsts have (#483: who found each mix
//	and Echo first), then the record that codex.Firsts.Append writes
//	from form 25, how many bytes the lit waystones have, then the record that
//	feats.Waystones.Append writes (#633); and the same of the best times
//	against the bosses (#635; feats.Bests.Append)
//	each player: key, name, where they stand, the way they face, how many
//	blueprints they have, then each: its slot, its name and its bytes as
//	build.TakeBlueprint writes them (world.AppendRuns);
//	how many bytes their workshop's build has, 0 for none, then those
//	bytes: the room's chunk (workshop.Chunk) as build.TakeBlueprint
//	writes it; how many own blocks they have (#297),
//	then each: its slot, its name, its size, 1 if one face is on all
//	sides (else 0), its finish, and its pixels (myblock.Block); their
//	build bar (#311): for each of its proto.BarSlots slots, its kind and
//	its index (proto.BarSlot); how many bytes their Season 1 progress has
//	(#322), then the record that progress.Character.Append writes, with
//	its own form; how many bytes their gear has (#323), then the record
//	that gear.Kit.Append writes (from form 24 on, its form 4, #604), with
//	what lay on the ground for them in it (Server.wholeKit); and how many bytes their dungeon deeds
//	have (#324), then the record that dungeon.Deeds.Append writes; how
//	many bytes their finds in the Keep have (#444), then the record that
//	keep.Finds.Append writes; and how many bytes their ledger in the Keep
//	has (#451), then the record that keep.Ledger.Append writes; and from
//	form 19, each with how many bytes it has: their journal of the quests
//	(#461; quest.Journal.Append), what they know of the Codex (#483;
//	codex.Known.Append) and their made looks (#487; madelook.Shelf.Append);
//	and from form 25 how far their arrival is (#609; feats.Arrival), 0 to 2
//	each chunk that is not all air, or has a fitting: where it is, and its
//	blocks, small cubes and fittings as world.AppendRuns writes them, unpacked, since the save is gzipped
//	whole (a chunk that is all one block, as most of the rock under the
//	land is, takes a few bytes)
//	how many cells the water has still to look at (#388), then each: x,
//	y and z, so water half way through filling a hole goes on
//
// Every chunk is saved, not only the changed ones, so a saved world does
// not change when the way land is made changes. The Keep is the one
// exception (#383): when a saved world's Keep Rev is not the game's, Load
// makes the Heart again with the game's Keep (worldgen.Land.Restamp).
// Nobody can change the Heart, so nothing anyone built is lost; a keeper
// whose body overlaps the Heart is moved to their own land.

const (
	saveMagic = "EMBERKEEP-WORLD\n"
	// saveForm is the form written. Form 18 (#459 part 5) is the first of
	// the world in fine detail: its chunks are in chunk form 5, with blocks
	// of several types and fittings, and its bars may hold a fitting.
	//
	// Every older form is refused with ErrOldWorld, and its file is left as
	// it is: the owner's decision of 23 December 2026 (#459), as the land,
	// the Keep and what players build in changed together. Saved worlds
	// carry forward again from here (#441): every form from oldestForm on
	// is read, by upgrading it one form at a time (upgrades), and each has a
	// saved world in testdata/saves that a test loads. A change of the save
	// form after form 18 is released adds an upgrade step and a saved world;
	// it never drops a form (docs/architecture.md, "Saved worlds carry
	// forward").
	//
	// Form 19 (#461) is every change of 2.2 at once: the firsts, and each
	// player's journal, Codex and made looks; and in the records of the
	// progress and the gear, the weapon types unlocked, no weapon in hand,
	// the Twists, a weapon's type and the keepsakes (their form 3).
	//
	// Form 20 (#469, #470) is every change of 2.4 at once, all in the records:
	// a progress record of sixteen weapon types, and form 2 of the journal. A
	// game of 2.2 or 2.3 says of it that the world is newer.
	//
	// Form 21 (#472) is every change of 2.5 at once: form 3 of the journal, with
	// where what a keeper built for a quest is.
	//
	// Form 22 (#567) has the zones whose land the world was made with, each
	// with its hexagons: the Bubbling Bog, or none. The hexagons are kept too,
	// as the game's zones file may put a zone elsewhere for later worlds.
	//
	// Form 23 (#549) has the land's layout, a number (hexgrid.Layout), and the
	// Home Keep's stage, 0 to worldgen.MaxKeepStage. An older world has the Old
	// layout and stage 0, and keeps them.
	//
	// Form 24 (#604) has form 4 of the gear record: ten slots, tiers, five
	// rarities, perks, signature pieces, the zones' materials and what is on the
	// armour stands. The record says its own form, and gear.ReadRecord converts
	// an older one. Nothing else in the file is another way: a game of 2.8 says
	// that the world is newer, not that it is broken.
	//
	// Form 25 (#633, #635, #609, #637) has the lit waystones, the best times
	// against the bosses, how far each keeper's arrival is, and in chunks and
	// blueprints whether a door is open (world.Fitting.Open). Its build bars may
	// hold the blocks and the Keep's pieces of #637, which a game of 2.9 calls a
	// broken file in form 24: they must ship in the same release as form 25.
	saveForm = 25
	// oldestForm is the oldest form read: the floor. It never goes up again.
	oldestForm = 18
	// maxSavedFinds is the most bytes a player's finds may take in a file:
	// far more than full lists need.
	maxSavedFinds = 1 << 14
	// maxSavedLedger is the most bytes a player's ledger may take in a
	// file: far more than full lists need.
	maxSavedLedger = 1 << 14
	// maxKeepRev is the most bytes a Keep Rev may take in a file: far
	// more than worldgen.Land.KeepRev gives.
	maxKeepRev = 256
	// maxSavedWaiting is the most cells of water a file may say wait.
	maxSavedWaiting = 1 << 22
	// maxSavedDeeds is the most bytes a player's deeds may take in a file:
	// far more than full lists need.
	maxSavedDeeds = 1 << 14
	// maxSavedProgress is the most bytes a player's progress record may
	// take in a file: far more than form 1 of the record needs.
	maxSavedProgress = 1 << 16
	// maxSavedGear is the most bytes a player's gear record may take in a
	// file: far more than a full pack needs.
	maxSavedGear = 1 << 20
	// maxSavedJournal, maxSavedKnown and maxSavedFirsts are the most bytes
	// of those records in a file, and maxSavedLooks of a full shelf: far
	// more than each needs.
	maxSavedJournal = 1 << 20
	maxSavedKnown   = 1 << 18
	maxSavedFirsts  = 1 << 16
	maxSavedLooks   = (madelook.MaxLooks + 1) * madelook.MaxBytes
	// maxSavedWaystones and maxSavedBests are the most bytes of those records
	// in a file: more than full ones need.
	maxSavedWaystones = 1 << 10
	maxSavedBests     = 1 << 16
	// maxSavedChunk is the most bytes one chunk may take in a file.
	maxSavedChunk = world.MaxChunkBytes
)

// ErrSave is wrapped by every error about what a saved world holds.
var ErrSave = errors.New("server: not a saved world")

// ErrOldWorld is wrapped, with ErrSave, by the error for a world saved by
// an older Emberkeep, before the world was made in fine detail (#459). It
// is never loaded nor written over: the host starts a new world.
var ErrOldWorld = errors.New("it was made by an older Emberkeep, before the world was built in fine detail: start a new world")

// ErrNewWorld is wrapped, with ErrSave, by the error for a world saved by
// a newer Emberkeep, in a form this one does not know. It is never
// loaded nor written over: the host updates Emberkeep.
var ErrNewWorld = errors.New("it was made by a newer Emberkeep: update this one to open it")

// savedPlayer is a player as a saved world holds them.
type savedPlayer struct {
	key        [32]byte
	name       string
	pos        [3]float64
	yaw        float64
	blueprints [build.Slots][]byte // never changed once made, so shared
	names      [build.Slots]string
	room       []byte // the workshop's build, copied; nil for none
	blocks     [world.CustomSlots]*myblock.Block
	bar        [proto.BarSlots]proto.BarSlot
	char       progress.Character
	kit        gear.Kit        // never changed once made, so shared
	deeds      dungeon.Deeds   // the same
	finds      keepplan.Finds  // the same
	ledger     keepplan.Ledger // the same
	journal    quest.Journal   // the same
	known      codex.Known     // the same
	looks      madelook.Shelf  // the same
	arrival    feats.Arrival
}

// Snapshot is a world at one moment, ready to be written. Taking it is
// quick; writing it is slow and may be done on another goroutine while the
// server goes on.
type Snapshot struct {
	seed    uint32
	hexes   int
	zones   []zonefile.Placing // whose land it was made with, and where
	layout  hexgrid.Layout
	stage   uint8    // the Home Keep's
	day     float64  // the phase of the day
	form    uint64   // the form it is written in: saveForm, or a test's other one
	keepRev string   // the Keep in the Heart (Land.KeepRev)
	open    []string // the Keep's open doors, by room (Server.open)
	firsts  codex.Firsts
	lit     feats.Waystones
	bests   feats.Bests
	players []savedPlayer
	at      [][3]int
	chunks  [][]byte
	waiting [][3]int // cells the water has still to look at

	playtest bool // of a playtest world, which is never saved (#624)
}

// Changed reports whether anything has changed since the last Snapshot.
func (s *Server) Changed() bool { return s.dirty }

// Snapshot copies the world as it is now.
func (s *Server) Snapshot() *Snapshot {
	n := &Snapshot{seed: s.land.Seed, hexes: s.land.Players, zones: s.land.Zones(), layout: s.land.Layout, stage: s.land.KeepStage, day: s.day, keepRev: s.land.KeepRev(), open: s.openRooms(), firsts: s.firsts, lit: s.waystones, bests: s.bests, form: saveForm, at: s.world.StoredChunks(), playtest: s.playtest}
	for _, p := range s.players {
		pos, yaw := p.onLand()
		var room []byte
		if w := s.workshops[p.number]; w != nil {
			room = build.TakeBlueprint(w, workshop.Chunk)
		}
		n.players = append(n.players, savedPlayer{p.key, p.name, pos, yaw, p.blueprints, p.names, room, p.blocks, p.bar, p.char, s.wholeKit(p), p.deeds, p.finds, p.ledger, p.journal, p.known, p.looks, p.arrival})
	}
	for _, c := range n.at {
		n.chunks = append(n.chunks, s.world.AppendRuns(nil, c[0], c[1], c[2]))
	}
	n.waiting = s.water.Waiting()
	s.dirty = false
	return n
}

// WriteTo writes the snapshot as a saved world.
func (n *Snapshot) WriteTo(w io.Writer) (int64, error) {
	if n.playtest {
		return 0, errors.New("server: a playtest world is not saved")
	}
	count := &counter{w: w}
	if _, err := io.WriteString(count, saveMagic); err != nil {
		return count.n, err
	}
	z, _ := gzip.NewWriterLevel(count, gzip.BestSpeed)
	b := bufio.NewWriterSize(z, 1<<16)
	var buf []byte
	num := func(v uint64) { buf = binary.AppendUvarint(buf[:0], v); b.Write(buf) }
	real := func(v float64) { buf = binary.LittleEndian.AppendUint64(buf[:0], math.Float64bits(v)); b.Write(buf) }
	num(n.form)
	num(uint64(n.seed))
	num(uint64(n.hexes))
	if n.form >= 22 {
		data := zonefile.AppendPlacings(nil, n.zones)
		num(uint64(len(data)))
		b.Write(data)
	}
	if n.form >= 23 {
		num(uint64(n.layout))
		num(uint64(n.stage))
	}
	real(n.day)
	num(uint64(len(n.keepRev)))
	b.WriteString(n.keepRev)
	b.Write(keepplan.AppendIDs(nil, n.open))
	record := func(data []byte) { num(uint64(len(data))); b.Write(data) }
	record(n.firsts.Append(nil))
	if n.form >= 25 {
		record(n.lit.Append(nil))
		record(n.bests.Append(nil))
	}
	num(uint64(len(n.players)))
	for _, p := range n.players {
		b.Write(p.key[:])
		num(uint64(len(p.name)))
		b.WriteString(p.name)
		real(p.pos[0])
		real(p.pos[1])
		real(p.pos[2])
		real(p.yaw)
		filled := 0
		for _, data := range p.blueprints {
			if data != nil {
				filled++
			}
		}
		num(uint64(filled))
		for slot, data := range p.blueprints {
			if data != nil {
				num(uint64(slot))
				num(uint64(len(p.names[slot])))
				b.WriteString(p.names[slot])
				num(uint64(len(data)))
				b.Write(data)
			}
		}
		num(uint64(len(p.room)))
		b.Write(p.room)
		painted := 0
		for _, bl := range p.blocks {
			if bl != nil {
				painted++
			}
		}
		num(uint64(painted))
		for slot, bl := range p.blocks {
			if bl == nil {
				continue
			}
			num(uint64(slot))
			num(uint64(len(bl.Name)))
			b.WriteString(bl.Name)
			same := byte(0)
			if bl.Same {
				same = 1
			}
			num(uint64(bl.Size))
			b.Write([]byte{same, byte(bl.Finish)})
			b.Write(bl.Pixels)
		}
		for _, sl := range p.bar {
			num(uint64(sl.Kind))
			num(uint64(sl.Index))
		}
		record(p.char.Append(nil))
		record(p.kit.Append(nil))
		record(p.deeds.Append(nil))
		record(p.finds.Append(nil))
		record(p.ledger.Append(nil))
		record(p.journal.Append(nil))
		record(p.known.Append(nil))
		record(p.looks.Append(nil))
		if n.form >= 25 {
			num(uint64(p.arrival))
		}
	}
	num(uint64(len(n.at)))
	for i, c := range n.at {
		num(uint64(c[0]))
		num(uint64(c[1]))
		num(uint64(c[2]))
		num(uint64(len(n.chunks[i])))
		b.Write(n.chunks[i])
	}
	num(uint64(len(n.waiting)))
	for _, c := range n.waiting {
		num(uint64(c[0]))
		num(uint64(c[1]))
		num(uint64(c[2]))
	}
	if err := b.Flush(); err != nil {
		return count.n, err
	}
	return count.n, z.Close()
}

type counter struct {
	w io.Writer
	n int64
}

func (c *counter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}

// Load reads a saved world. A world of an older form is upgraded to the
// form written now as it is read, one form at a time (upgrades), and the
// Heart is made again when the game's Keep is not the saved world's;
// nothing else in it changes. If capacity is more than the hexagons the
// saved world has, the land for the new places is added now, which takes
// some seconds for each. A saved world never loses land: if capacity is
// less, the server has room for as many players as there are hexagons.
// Zero means: as the saved world has.
func Load(r io.Reader, capacity int) (*Server, error) {
	s, _, err := load(r, capacity)
	return s, err
}

// load is Load, and gives the form the world was saved in as well.
func load(r io.Reader, capacity int) (*Server, uint64, error) {
	if capacity < 0 || capacity > worldgen.MaxPlayers {
		return nil, 0, fmt.Errorf("server: the capacity must be from 1 to %d", worldgen.MaxPlayers)
	}
	l, err := decode(r)
	if err != nil {
		return nil, 0, err
	}
	form := l.form
	l.upgrade()
	return l.finish(capacity), form, nil
}

// loaded is a saved world as it is read: what its form holds, before it
// is upgraded (loaded.upgrade) and made a running server (loaded.finish).
type loaded struct {
	form    uint64
	s       *Server // its land, players and chunks
	day     float64 // the phase of the day
	keepRev string  // the Keep in the Heart
	open    []string
	waiting [][3]int
}

// An upgrade takes a world read in form from to form from+1: it gives
// what the newer form adds the value an older world has. upgrades holds
// one for each form from oldestForm up to saveForm, in order, and
// TestTheSaveFormHasAnUpgradeAndAWorldForEachForm checks that it does.
// A change of the save form adds a step here and a saved world in
// testdata/saves (docs/architecture.md, "Saved worlds carry forward").
type upgrade struct {
	from uint64
	what string
	step func(*loaded)
}

var upgrades = []upgrade{
	{18, "everyone has the four basic weapon types, as before; no quests, Codex, firsts or made looks yet; each old perk leaves its Twist's place free to pick", func(l *loaded) {
		// The records read as empty are right as they are, and an old
		// perk's place is open by itself (progress.Character.TwistOpen).
		for _, p := range l.s.players {
			p.char.UnlockBasics()
		}
	}},
	{19, "the weapon types built since are locked and at level 1; no quest has a step done out of turn", func(*loaded) {
		// progress.Read and quest.ReadJournal give what an older record has
		// not (TestAFormNineteenWorldIsUpgraded).
	}},
	{20, "nothing is built for a quest yet", func(*loaded) {
		// quest.ReadJournal gives an older record no place
		// (TestAFormTwentyWorldIsUpgraded).
	}},
	{21, "it has no Bubbling Bog: its land was made without one", func(*loaded) {
		// decode gives a land with no bog, and nothing here may add one: the
		// world's chunks are the old land (TestAWorldFromBeforeTheBogHasNone).
	}},
	{22, "its land has the Old layout, with the Keep, and no Home Keep to rebuild", func(*loaded) {
		// decode gives the Old layout and stage 0, and nothing here may change
		// them: the world's chunks are that land.
	}},
	{23, "gear is in ten slots and five rarities, with a shield for each Sword & Shield; nothing is on an armour stand", func(*loaded) {
		// gear.ReadRecord converts an older record as decode reads it
		// (internal/gear/older.go, TestSavedKeepersAreNoWeaker).
	}},
	{24, "no waystone is lit but the one at home, there are no best times, every keeper has arrived, and every door is shut", func(l *loaded) {
		// Only the arrival is not right as decode leaves it.
		for _, p := range l.s.players {
			p.arrival = feats.ArrivalDone
		}
	}},
}

// savedLand gives the land of a saved world. Its zones are held to the land
// with every place taken: a player's land never comes over one, however far
// the world grows (worldgen.Land.Join).
func savedLand(seed uint32, hexes int, layout, stage uint64, placed []zonefile.Placing) (worldgen.Land, error) {
	if layout > math.MaxUint8 || stage > math.MaxUint8 {
		return worldgen.Land{}, fmt.Errorf("its land's layout or its Keep's stage is too big")
	}
	of := func(players int) (worldgen.Land, error) {
		return worldgen.Make(seed, players, hexgrid.Layout(layout), uint8(stage), placed)
	}
	if _, err := of(worldgen.MaxPlayers); err != nil {
		return worldgen.Land{}, err
	}
	return of(hexes)
}

// readSaved reads a record that is all of data, unless something failed
// already, and says in failed what is wrong with it.
func readSaved[T any](data []byte, failed *error, what string, read func([]byte) (T, []byte, error)) T {
	var none T
	if *failed != nil {
		return none
	}
	v, rest, err := read(data)
	if err == nil && len(rest) > 0 {
		err = fmt.Errorf("%d bytes after the record", len(rest))
	}
	if err != nil {
		*failed = fmt.Errorf("%s: %v", what, err)
		return none
	}
	return v
}

// upgrade takes the world to the form written now, one step at a time.
func (l *loaded) upgrade() {
	for l.form < saveForm {
		upgrades[l.form-oldestForm].step(l)
		l.form++
	}
}

// decode reads a saved world as its form holds it. It trusts nothing in
// the file.
func decode(r io.Reader) (*loaded, error) {
	bad := func(what string, args ...any) (*loaded, error) {
		return nil, fmt.Errorf("%w: %s", ErrSave, fmt.Sprintf(what, args...))
	}
	magic := make([]byte, len(saveMagic))
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != saveMagic {
		return bad("it does not start as one")
	}
	z, err := gzip.NewReader(r)
	if err != nil {
		return bad("%v", err)
	}
	b := bufio.NewReaderSize(z, 1<<16)
	var failed error
	num := func(most uint64) uint64 {
		if failed != nil {
			return 0
		}
		v, err := binary.ReadUvarint(b)
		if err != nil || v > most {
			// 0, not v: a length or an index from a damaged file must not
			// reach make or an array.
			failed = fmt.Errorf("a number is missing or too big")
			return 0
		}
		return v
	}
	bytes := func(n uint64) []byte {
		out := make([]byte, n)
		if _, err := io.ReadFull(b, out); err != nil && failed == nil {
			failed = fmt.Errorf("it stops short")
		}
		return out
	}
	real := func() float64 {
		v := math.Float64frombits(binary.LittleEndian.Uint64(bytes(8)))
		if failed == nil && !finite(v) {
			failed = fmt.Errorf("a place is not a number")
		}
		return v
	}
	form := num(math.MaxUint32)
	if err := checkForm(form); failed == nil && err != nil {
		return nil, err
	}
	seed := uint32(num(math.MaxUint32))
	hexes := int(num(worldgen.MaxPlayers))
	var placed []zonefile.Placing
	if form >= 22 {
		placed = readSaved(bytes(num(zonefile.MaxPlacingBytes)), &failed, "its zones", zonefile.ReadPlacings)
	}
	var layout, stage uint64
	if form >= 23 {
		layout, stage = num(math.MaxUint8), num(math.MaxUint8)
	}
	day := real()
	keepRev := string(bytes(num(maxKeepRev)))
	var open []string
	for i, n := uint64(0), num(keepplan.MaxSecrets); i < n && failed == nil; i++ {
		id := string(bytes(num(keepplan.MaxSecretID)))
		if failed == nil && (!keepplan.SecretIDOK(id) || len(open) > 0 && open[len(open)-1] >= id) {
			failed = fmt.Errorf("an open door %q is not a room's id, or is out of order", id)
		}
		open = append(open, id)
	}
	var firsts codex.Firsts
	if form >= 19 {
		firsts = readSaved(bytes(num(maxSavedFirsts)), &failed, "the firsts", codex.ReadFirsts)
	}
	var lit feats.Waystones
	var bests feats.Bests
	if form >= 25 {
		lit = readSaved(bytes(num(maxSavedWaystones)), &failed, "the waystones", feats.ReadWaystones)
		bests = readSaved(bytes(num(maxSavedBests)), &failed, "the best times", feats.ReadBests)
	}
	count := int(num(uint64(hexes)))
	if failed != nil || hexes < 1 || !(day >= 0 && day < 1) {
		return bad("its first numbers are wrong")
	}
	land, err := savedLand(seed, hexes, layout, stage, placed)
	if err != nil {
		return bad("%v", err)
	}
	length, _ := dayLength(0)
	s := &Server{capacity: hexes, land: land, world: new(world.World), dayLength: length, firsts: firsts, waystones: lit, bests: bests}
	for i := 0; i < count && failed == nil; i++ {
		p := &player{number: i + 1}
		copy(p.key[:], bytes(32))
		raw := string(bytes(num(proto.MaxNameBytes)))
		name, ok := CleanName(raw)
		p.pos = [3]float64{real(), real(), real()}
		p.yaw = real()
		filled := int(num(build.Slots))
		for j := 0; j < filled && failed == nil; j++ {
			slot := int(num(build.Slots - 1))
			name := string(bytes(num(proto.MaxNameBytes)))
			data := bytes(num(maxSavedChunk))
			switch {
			case failed != nil:
			case p.blueprints[slot] != nil:
				failed = fmt.Errorf("player %d has blueprint %d twice", p.number, slot)
			case !p.setBlueprint(slot, name, data):
				failed = fmt.Errorf("player %d's blueprint %d is not one", p.number, slot)
			}
		}
		if room := bytes(num(maxSavedChunk)); failed == nil && len(room) > 0 {
			w, c := workshop.Build(), workshop.Chunk
			if err := w.LoadChunk(c[0], c[1], c[2], room); err != nil {
				failed = fmt.Errorf("player %d's workshop: %v", p.number, err)
			} else {
				if s.workshops == nil {
					s.workshops = map[int]*world.World{}
				}
				s.workshops[p.number] = w
			}
		}
		painted := int(num(world.CustomSlots))
		for j := 0; j < painted && failed == nil; j++ {
			slot := int(num(world.CustomSlots - 1))
			bl := &myblock.Block{Name: string(bytes(num(proto.MaxNameBytes)))}
			bl.Size = int(num(myblock.Large))
			flags := bytes(2)
			bl.Same, bl.Finish = flags[0] == 1, myblock.Finish(flags[1])
			if failed == nil && (bl.Size == myblock.Small || bl.Size == myblock.Large) && flags[0] <= 1 {
				bl.Pixels = bytes(uint64(bl.Size * bl.Size * bl.Faces()))
			}
			clean, named := CleanName(bl.Name)
			switch {
			case failed != nil:
			case p.blocks[slot] != nil:
				failed = fmt.Errorf("player %d has own block %d twice", p.number, slot)
			case bl.Check() != nil || !named || clean != bl.Name:
				failed = fmt.Errorf("player %d's own block %d is not one", p.number, slot)
			default:
				p.blocks[slot] = bl
			}
		}
		p.bar = proto.DefaultBar()
		var bar [proto.BarSlots]proto.BarSlot
		for j := range bar {
			bar[j].Kind = proto.BarKind(num(uint64(proto.BarFitting)))
			bar[j].Index = int(num(uint64(world.FittingEnd)))
			if failed == nil && !barSlotOK(bar[j]) {
				failed = fmt.Errorf("player %d's build bar slot %d is not one", p.number, j+1)
			}
		}
		if failed == nil {
			// A slot naming an empty blueprint or own block slot was
			// emptied when that was: keep it empty.
			p.bar = p.keptBar(bar)
		}
		p.char = progress.New()
		record := bytes(num(maxSavedProgress))
		if failed == nil {
			c, err := progress.ReadRecord(record)
			if err != nil {
				failed = fmt.Errorf("player %d's progress: %v", p.number, err)
			}
			p.char = c
		}
		p.kit = s.startKit(p.char.Hand)
		record = bytes(num(maxSavedGear))
		if failed == nil {
			k, err := gear.ReadRecord(record, s.gearTuning())
			if err != nil {
				failed = fmt.Errorf("player %d's gear: %v", p.number, err)
			}
			p.kit = k
		}
		whose := func(what string) string { return fmt.Sprintf("player %d's %s", p.number, what) }
		p.deeds = readSaved(bytes(num(maxSavedDeeds)), &failed, whose("deeds"), dungeon.ReadDeeds)
		p.finds = readSaved(bytes(num(maxSavedFinds)), &failed, whose("finds"), keepplan.ReadFinds)
		if l := readSaved(bytes(num(maxSavedLedger)), &failed, whose("ledger"), keepplan.ReadLedger); failed == nil {
			p.ledger = s.keptLedger(l)
		}
		if form >= 19 {
			p.journal = readSaved(bytes(num(maxSavedJournal)), &failed, whose("journal"), quest.ReadJournal)
			p.known = readSaved(bytes(num(maxSavedKnown)), &failed, whose("Codex"), codex.ReadKnown)
			p.looks = readSaved(bytes(num(maxSavedLooks)), &failed, whose("looks"), madelook.ReadShelf)
		}
		if form >= 25 {
			p.arrival = feats.Arrival(num(uint64(feats.Arrivals - 1)))
		}
		switch {
		case failed != nil:
		case !ok || name != raw:
			failed = fmt.Errorf("player %d has a name that is not a name", p.number)
		case p.key == [32]byte{} || s.byKey(p.key) != nil:
			failed = fmt.Errorf("player %d has no key, or another player's", p.number)
		case s.named(name) != nil:
			failed = fmt.Errorf("two players are named %s", name)
		}
		p.name = name
		s.players = append(s.players, p)
	}
	chunks := int(num(world.WorldChunksX * world.WorldChunksY * world.WorldChunksZ))
	for i := 0; i < chunks && failed == nil; i++ {
		cx, cy, cz := int(num(world.WorldChunksX)), int(num(world.WorldChunksY)), int(num(world.WorldChunksZ))
		data := bytes(num(maxSavedChunk))
		if failed != nil {
			break
		}
		if err := s.world.LoadChunk(cx, cy, cz, data); err != nil {
			failed = fmt.Errorf("chunk %d: %v", i, err)
		}
	}
	var waiting [][3]int
	for i, count := uint64(0), num(maxSavedWaiting); i < count && failed == nil; i++ {
		x, y, z := num(world.WorldSizeX-1), num(world.WorldSizeY-1), num(world.WorldSizeZ-1)
		waiting = append(waiting, [3]int{int(x), int(y), int(z)})
	}
	if failed == nil {
		// The end of the gzip stream is where its checksum is checked.
		if _, err := b.ReadByte(); err != io.EOF {
			failed = fmt.Errorf("there is more after the cells of water, or the file is damaged")
		}
	}
	if failed != nil {
		return bad("%v", failed)
	}
	return &loaded{form: form, s: s, day: day, keepRev: keepRev, open: open, waiting: waiting}, nil
}

// offNewGround takes each keeper home who was saved where the land has been
// made again for more players. In the Home layout a keeper can stand in the
// wild, and it is somebody's plot now, with its hearth and its road. In the Old
// layout that land was fog, where nobody stands.
func (s *Server) offNewGround(before worldgen.Land) {
	if s.land.Layout != hexgrid.Home || s.land.Players == before.Players {
		return
	}
	for _, p := range s.players {
		x, z := int(math.Floor(p.pos[0])), int(math.Floor(p.pos[2]))
		// A road can rise into the side of a keeper on an unchanged column.
		body := physics.Player{Pos: p.pos}
		body.Free(s.world)
		if body.Pos == p.pos && s.land.KindAt(x, z) == before.KindAt(x, z) && s.land.Ground(x, z) == before.Ground(x, z) {
			continue
		}
		hx, hz := s.home(p.number)
		p.pos = physics.Spawn(s.world, hx, hz).Pos
	}
}

// finish makes the world, upgraded to the form written now, a running
// server: the Heart is made again if the game's Keep is not the world's
// (worldgen.Land.Restamp, which leaves players' land alone), the doors
// open again, and the land grows to capacity.
func (l *loaded) finish(capacity int) *Server {
	s := l.s
	s.day = l.day
	if l.keepRev != s.land.KeepRev() {
		s.restampKeep()
	}
	s.raiseHome() // its deeds may bring more than when it was saved (#549)
	// The doors open again by their rooms' ids, whether the Keep was made
	// again or not; ids the Keep no longer has are forgotten.
	for _, id := range l.open {
		if s.open == nil {
			s.open = map[string]bool{}
		}
		s.open[id] = true
	}
	s.layOpen()
	for _, p := range s.players {
		p.finds = s.keptFinds(p.finds)
	}
	before := s.land
	for s.land.Players < capacity {
		next, ok := s.land.Join(s.world)
		if !ok {
			break
		}
		s.land, s.dirty = next, true
	}
	s.offNewGround(before)
	s.capacity = s.land.Players
	// The grounds are not saved: they are made new whenever a server starts,
	// whether the land was generated above or loaded from a save.
	s.openGrounds()
	s.startWater()
	for _, c := range l.waiting {
		s.water.Wake(c)
	}
	return s
}

// SaveFile writes a snapshot to a file. The file is written under another
// name and put in place in one step, so a stop half way leaves the file
// that was there. The file that was there is kept beside it, with .bak
// added to its name.
func (n *Snapshot) SaveFile(path string) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".saving-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing once it has been renamed
	if _, err := n.WriteTo(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if _, err := os.Stat(path); err == nil {
		if err := os.Rename(path, path+".bak"); err != nil {
			return err
		}
	}
	return os.Rename(tmp.Name(), path)
}

// LoadFile reads a saved world from a file. See Load. A world of an older
// form is upgraded as it is read; before anything is written over it, the
// file as it was is copied beside it as path.bak-formN (N its form), unless
// that copy is there already. If the copy cannot be made, the world is not
// loaded.
func LoadFile(path string, capacity int) (*Server, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	s, form, err := load(bufio.NewReader(f), capacity)
	f.Close()
	if err != nil || form == saveForm {
		return s, err
	}
	backup := OldFormBackup(path, int(form))
	if err := copyOnce(path, backup); err != nil {
		return nil, fmt.Errorf("the world is of an older form (%d) and is upgraded as it loads, but the file as it was could not be kept as %s first: %w", form, backup, err)
	}
	s.upgradedFrom = int(form)
	return s, nil
}

// OldFormBackup names the copy LoadFile keeps of a world file of an older
// form before it is upgraded.
func OldFormBackup(path string, form int) string {
	return fmt.Sprintf("%s.bak-form%d", path, form)
}

// UpgradedFrom gives the form of the file LoadFile upgraded the world
// from, or 0 if the world was not upgraded.
func (s *Server) UpgradedFrom() int { return s.upgradedFrom }

// SaveForm is the form a saved world is written in now.
const SaveForm = saveForm

// copyOnce copies the file at from to a new file to, written under another
// name and put in place in one step. A file already at to is kept.
func copyOnce(from, to string) error {
	if _, err := os.Lstat(to); err == nil {
		return nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	tmp, err := os.CreateTemp(filepath.Dir(to), ".keeping-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // does nothing once it has been renamed
	if _, err := io.Copy(tmp, src); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), to)
}

// ReadLand reads only the first numbers of a saved world: its seed, how
// many players' hexagons it has, where its zones are and its layout. It is quick, so a launcher can tell
// one world's land from another's without loading it. Like Load, it
// trusts nothing in the file.
func ReadLand(r io.Reader) (worldgen.Land, error) {
	bad := func(what string) (worldgen.Land, error) {
		return worldgen.Land{}, fmt.Errorf("%w: %s", ErrSave, what)
	}
	magic := make([]byte, len(saveMagic))
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != saveMagic {
		return bad("it does not start as one")
	}
	z, err := gzip.NewReader(r)
	if err != nil {
		return bad(err.Error())
	}
	defer z.Close()
	b := bufio.NewReaderSize(z, 64)
	form, err1 := binary.ReadUvarint(b)
	seed, err2 := binary.ReadUvarint(b)
	hexes, err3 := binary.ReadUvarint(b)
	switch {
	case err1 != nil || err2 != nil || err3 != nil:
		return bad("its first numbers are missing")
	case checkForm(form) != nil:
		return worldgen.Land{}, checkForm(form)
	case seed > math.MaxUint32 || hexes < 1 || hexes > worldgen.MaxPlayers:
		return bad("its first numbers are wrong")
	}
	var placed []zonefile.Placing
	if form >= 22 {
		n, err := binary.ReadUvarint(b)
		if err != nil || n > zonefile.MaxPlacingBytes {
			return bad("its zones are missing")
		}
		data := make([]byte, n)
		if _, err := io.ReadFull(b, data); err != nil {
			return bad(err.Error())
		}
		var failed error
		if placed = readSaved(data, &failed, "its zones", zonefile.ReadPlacings); failed != nil {
			return bad(failed.Error())
		}
	}
	var layout, stage uint64
	if form >= 23 {
		var err1, err2 error
		layout, err1 = binary.ReadUvarint(b)
		stage, err2 = binary.ReadUvarint(b)
		if err1 != nil || err2 != nil {
			return bad("its land's layout is missing")
		}
	}
	land, err := savedLand(uint32(seed), int(hexes), layout, stage, placed)
	if err != nil {
		return bad(err.Error())
	}
	return land, nil
}

// checkForm returns nil for the forms this server reads, ErrOldWorld (with
// ErrSave) for a form an older Emberkeep wrote, ErrNewWorld (with ErrSave)
// for a form a newer one wrote, and ErrSave for 0.
func checkForm(form uint64) error {
	switch {
	case form >= 1 && form < oldestForm:
		return fmt.Errorf("%w: form %d: %w", ErrSave, form, ErrOldWorld)
	case form > saveForm && form <= math.MaxUint32:
		return fmt.Errorf("%w: it is form %d, and this reads forms %d to %d: %w", ErrSave, form, oldestForm, saveForm, ErrNewWorld)
	case form < oldestForm || form > saveForm:
		return fmt.Errorf("%w: it is form %d, and this reads forms %d to %d", ErrSave, form, oldestForm, saveForm)
	}
	return nil
}
