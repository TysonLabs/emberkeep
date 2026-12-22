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
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// A saved world is one file: a line that names it, then, packed with gzip:
//
//	the form (a number), the seed, how many hexagons of land there are,
//	the phase of the day (#400; form 13 on; 8 bytes, a float64)
//	(form 14 on) the Keep's Rev (worldgen.Land.KeepRev, #383): its
//	length, then its bytes
//	(form 16 on) the Keep's hidden rooms whose doors are open (#444), as
//	keep.AppendIDs writes them: by the rooms' ids, not by blocks
//	each player: key, name, where they stand, the way they face, how many
//	blueprints they have, then each: its slot, its name and its bytes as
//	build.TakeBlueprint writes them (chunk form 3, world.AppendRuns);
//	how many bytes their workshop's build has, 0 for none, then those
//	bytes: the room's chunk (workshop.Chunk) as build.TakeBlueprint
//	writes it; how many own blocks they have (#297),
//	then each: its slot, its name, its size, 1 if one face is on all
//	sides (else 0), its finish, and its pixels (myblock.Block); their
//	build bar (#311): for each of its proto.BarSlots slots, its kind and
//	its index (proto.BarSlot); how many bytes their Season 1 progress has
//	(#322), then the record that progress.Character.Append writes, with
//	its own form; how many bytes their gear has (#323), then the record
//	that gear.Kit.Append writes; and how many bytes their dungeon deeds
//	have (#324), then the record that dungeon.Deeds.Append writes; and
//	(form 16 on) how many bytes their finds in the Keep have (#444), then
//	the record that keep.Finds.Append writes; and (form 17 on) how many
//	bytes their ledger in the Keep has (#451), then the record that
//	keep.Ledger.Append writes
//	each chunk that is not all air: where it is, and its blocks as
//	world.AppendRuns writes them, unpacked, since the save is gzipped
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
// whose body overlaps the Heart is moved to their own land. A world of
// form 10 has no Rev, so it gets the Keep when it is first loaded.

const (
	saveMagic = "EMBERKEEP-WORLD\n"
	// saveForm is the form written. Form 17 (#451) is form 16 with each
	// player's ledger in the Keep (ledgerForm): the chests they opened and
	// the bounties they took; a form 16 world is read with nothing opened
	// or taken. Form 16 (#444) is form 15 with the
	// Keep's open doors and each player's finds in it (secretsForm); a
	// form 15 world is read with every door closed and nothing found.
	// Form 15 (#423) is form 14 with its
	// chunks in chunk form 3 (world.AppendChunk: each in its shortest
	// order), which an older game cannot read; forms 12 to 14 are read,
	// their chunks in chunk form 2. Form 14 (#383) is form 13 with the
	// Keep's Rev (keepForm). Form 13 (#400) is form 12 with the time
	// of day (dayForm). Form 12 is the world of #368 (form 10: 512 blocks
	// tall, 56 chunks across, hexagons of 1.25 acres and a Heart of 37 of
	// them) with flowing water (#388): its waterfalls are falling water,
	// and the cells the water has still to look at are kept. A form 12
	// or 13 world is read too: a form 12 world starts at the data's start
	// hour, and either gets the Keep as it loads. Form 11 was
	// never shipped. A world of an older form is refused with ErrOldWorld,
	// and the host starts a new world: forms 1 to 9 had players' plots
	// where the Heart now is, and earlier forms' waterfalls are still
	// water, which would pour out sideways once water flows.
	//
	// Saved worlds carry forward (#441): every form from oldestForm on is
	// read, by upgrading it one form at a time (upgrades), and each has a
	// saved world in testdata/saves that a test loads. A change of the
	// save form adds an upgrade step and a saved world; it never drops a
	// form (docs/architecture.md, "Saved worlds carry forward").
	saveForm = 17
	// oldestForm is the oldest form read: the floor. It never goes up.
	oldestForm = 12
	// dayForm is the first form that holds the time of day.
	dayForm = 13
	// keepForm is the first form that holds the Keep's Rev.
	keepForm = 14
	// secretsForm is the first form that holds the Keep's secrets.
	secretsForm = 16
	// maxSavedFinds is the most bytes a player's finds may take in a file:
	// far more than full lists need.
	maxSavedFinds = 1 << 14
	// ledgerForm is the first form that holds each player's ledger.
	ledgerForm = 17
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
	// maxSavedChunk is the most bytes one chunk may take in a file. It is
	// more than a chunk with every block parted.
	maxSavedChunk = 4 << 20
)

// ErrSave is wrapped by every error about what a saved world holds.
var ErrSave = errors.New("server: not a saved world")

// ErrOldWorld is wrapped, with ErrSave, by the error for a world saved by
// an older Emberkeep, before the land was laid out anew (#368). It
// cannot be read into the new layout: the host starts a new world.
var ErrOldWorld = errors.New("it was made by an older Emberkeep, before the land was laid out anew: start a new world")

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
}

// Snapshot is a world at one moment, ready to be written. Taking it is
// quick; writing it is slow and may be done on another goroutine while the
// server goes on.
type Snapshot struct {
	seed    uint32
	hexes   int
	day     float64  // the phase of the day
	form    uint64   // the form it is written in: saveForm, or a test's older one
	keepRev string   // the Keep in the Heart (Land.KeepRev)
	open    []string // the Keep's open doors, by room (Server.open)
	players []savedPlayer
	at      [][3]int
	chunks  [][]byte
	waiting [][3]int // cells the water has still to look at
}

// Changed reports whether anything has changed since the last Snapshot.
func (s *Server) Changed() bool { return s.dirty }

// Snapshot copies the world as it is now.
func (s *Server) Snapshot() *Snapshot {
	n := &Snapshot{seed: s.land.Seed, hexes: s.land.Players, day: s.day, keepRev: s.land.KeepRev(), open: s.openRooms(), form: saveForm, at: s.world.StoredChunks()}
	for _, p := range s.players {
		pos, yaw := p.onLand()
		var room []byte
		if w := s.workshops[p.number]; w != nil {
			room = build.TakeBlueprint(w, workshop.Chunk)
		}
		n.players = append(n.players, savedPlayer{p.key, p.name, pos, yaw, p.blueprints, p.names, room, p.blocks, p.bar, p.char, p.kit, p.deeds, p.finds, p.ledger})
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
	if n.form >= dayForm {
		real(n.day)
	}
	if n.form >= keepForm {
		num(uint64(len(n.keepRev)))
		b.WriteString(n.keepRev)
	}
	if n.form >= secretsForm {
		b.Write(keepplan.AppendIDs(nil, n.open))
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
		record := p.char.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
		record = p.kit.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
		record = p.deeds.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
		if n.form >= secretsForm {
			record = p.finds.Append(nil)
			num(uint64(len(record)))
			b.Write(record)
		}
		if n.form >= ledgerForm {
			record = p.ledger.Append(nil)
			num(uint64(len(record)))
			b.Write(record)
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
	day     float64 // the phase of the day (dayForm on)
	keepRev string  // the Keep in the Heart (keepForm on)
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
	{12, "the time of day (#400): the data's start hour", func(l *loaded) { l.day = startPhase() }},
	{13, "the Keep's Rev (#383): none, so the Heart gets the Keep", func(l *loaded) { l.keepRev = "" }},
	// world.LoadChunk reads every chunk form, so the chunks stay as read
	// and are written in chunk form 3 at the next save.
	{14, "chunk form 3 (#423): chunks read in chunk form 2", func(*loaded) {}},
	{15, "the Keep's secrets (#444): every door closed, nothing found", func(l *loaded) {
		l.open = nil
		for _, p := range l.s.players {
			p.finds = keepplan.Finds{}
		}
	}},
	{16, "each keeper's ledger (#451): no chest opened, no bounty taken", func(l *loaded) {
		for _, p := range l.s.players {
			p.ledger = keepplan.Ledger{}
		}
	}},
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
	var day float64 // the upgrade from form 12 gives a world the start hour
	if form >= dayForm {
		day = real()
	}
	keepRev := "" // a world of form 12 or 13 has no Keep Rev
	if form >= keepForm {
		keepRev = string(bytes(num(maxKeepRev)))
	}
	var open []string // a world before form 16 has every door closed
	if form >= secretsForm {
		for i, n := uint64(0), num(keepplan.MaxSecrets); i < n && failed == nil; i++ {
			id := string(bytes(num(keepplan.MaxSecretID)))
			if failed == nil && (!keepplan.SecretIDOK(id) || len(open) > 0 && open[len(open)-1] >= id) {
				failed = fmt.Errorf("an open door %q is not a room's id, or is out of order", id)
			}
			open = append(open, id)
		}
	}
	count := int(num(uint64(hexes)))
	if failed != nil || hexes < 1 || !(day >= 0 && day < 1) {
		return bad("its first numbers are wrong")
	}
	length, _ := dayLength(0)
	s := &Server{capacity: hexes, land: worldgen.New(seed, hexes), world: new(world.World), dayLength: length}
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
			bar[j].Kind = proto.BarKind(num(uint64(proto.BarBlueprint)))
			bar[j].Index = int(num(max(build.Slots, world.CustomSlots)))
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
		record = bytes(num(maxSavedDeeds))
		if failed == nil {
			d, rest, err := dungeon.ReadDeeds(record)
			if err == nil && len(rest) > 0 {
				err = fmt.Errorf("%d bytes after the record", len(rest))
			}
			if err != nil {
				failed = fmt.Errorf("player %d's deeds: %v", p.number, err)
			}
			p.deeds = d
		}
		if form >= secretsForm {
			record = bytes(num(maxSavedFinds))
			if failed == nil {
				f, rest, err := keepplan.ReadFinds(record)
				if err == nil && len(rest) > 0 {
					err = fmt.Errorf("%d bytes after the record", len(rest))
				}
				if err != nil {
					failed = fmt.Errorf("player %d's finds: %v", p.number, err)
				}
				p.finds = f
			}
		}
		if form >= ledgerForm {
			record = bytes(num(maxSavedLedger))
			if failed == nil {
				l, rest, err := keepplan.ReadLedger(record)
				if err == nil && len(rest) > 0 {
					err = fmt.Errorf("%d bytes after the record", len(rest))
				}
				if err != nil {
					failed = fmt.Errorf("player %d's ledger: %v", p.number, err)
				}
				p.ledger = s.keptLedger(l)
			}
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
	for s.land.Players < capacity {
		next, ok := s.land.Join(s.world)
		if !ok {
			break
		}
		s.land, s.dirty = next, true
	}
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

// ReadLand reads only the first numbers of a saved world: its seed and
// how many players' hexagons it has. It is quick, so a launcher can tell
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
	return worldgen.New(uint32(seed), int(hexes)), nil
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
