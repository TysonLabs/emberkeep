package server

import (
	"bufio"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/workshop"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// A saved world is one file: a line that names it, then, packed with gzip:
//
//	the form (a number), the seed, how many hexagons of land there are
//	each player: key, name, where they stand, the way they face, and
//	(form 2) how many blueprints they have, then each: its slot, its name
//	and its bytes as world.AppendChunk writes them, and (form 3) how many
//	bytes their workshop's build has, 0 for none, then those bytes: the
//	room's chunk (workshop.Chunk) as world.AppendChunk writes it, and
//	(form 4) how many own blocks they have (#297), then each: its slot,
//	its name, its size, 1 if one face is on all sides (else 0), its
//	finish, and its pixels (myblock.Block), and (form 5) their build
//	bar (#311): for each of its proto.BarSlots slots, its kind and its
//	index (proto.BarSlot), and (form 6) how many bytes their Season 1
//	progress has (#322), then those bytes: the record that
//	progress.Character.Append writes, with its own form, and (form 7)
//	how many bytes their gear has (#323), then those bytes: the record
//	that gear.Kit.Append writes, with its own form, and (form 8) how
//	many bytes their dungeon deeds have (#324), then those bytes: the
//	record that dungeon.Deeds.Append writes, with its own form
//	each chunk that is not all air: where it is, and its blocks as
//	world.AppendChunk writes them (a chunk that is all one block, as most
//	of the rock under the land is, takes a few bytes). Form 9 is the form
//	of a world 512 blocks tall (#368); the others were 128 blocks tall.
//
// Every chunk is saved, not only the changed ones, so a saved world does
// not change when the way land is made changes.

const (
	saveMagic = "EMBERKEEP-WORLD\n"
	// saveForm is the form written. Form 1 has no blueprints, form 2 no
	// workshop builds, form 3 no own blocks, form 4 no build bars and
	// form 5 no Season 1 progress, form 6 no gear and form 7 no dungeon
	// deeds, and forms 1 to 8 are of a world 128 blocks tall (tallForm);
	// all are still read.
	// A player read from a form without a bar has proto.DefaultBar, one
	// without progress starts Season 1 new (progress.New), and one without
	// gear has the starting kit (gear.Start), and one without deeds has
	// cleared nothing. Since form 4 the chunks are in world's chunk form
	// 2; world reads both.
	saveForm = 9
	// tallForm is the first form of a world 512 blocks tall, with the land
	// lifted by worldgen.Lift and rock under it (#368). A world of an older
	// form was 128 blocks tall: it is lifted as it is read, its chunks
	// moved up by worldgen.RockChunks, the players by worldgen.Lift, and
	// the rock laid under it (worldgen.LayRock), so it is the world the
	// land makes now, with what players built.
	tallForm = 9
	// oldChunksY is how many chunks tall the world of a form before
	// tallForm was.
	oldChunksY = 4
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
	kit        gear.Kit      // never changed once made, so shared
	deeds      dungeon.Deeds // the same
}

// Snapshot is a world at one moment, ready to be written. Taking it is
// quick; writing it is slow and may be done on another goroutine while the
// server goes on.
type Snapshot struct {
	seed    uint32
	hexes   int
	players []savedPlayer
	at      [][3]int
	chunks  [][]byte
}

// Changed reports whether anything has changed since the last Snapshot.
func (s *Server) Changed() bool { return s.dirty }

// Snapshot copies the world as it is now.
func (s *Server) Snapshot() *Snapshot {
	n := &Snapshot{seed: s.land.Seed, hexes: s.land.Players, at: s.world.StoredChunks()}
	for _, p := range s.players {
		pos, yaw := p.onLand()
		var room []byte
		if w := s.workshops[p.number]; w != nil {
			room = build.TakeBlueprint(w, workshop.Chunk)
		}
		n.players = append(n.players, savedPlayer{p.key, p.name, pos, yaw, p.blueprints, p.names, room, p.blocks, p.bar, p.char, p.kit, p.deeds})
	}
	for _, c := range n.at {
		n.chunks = append(n.chunks, s.world.AppendChunk(nil, c[0], c[1], c[2]))
	}
	s.dirty = false
	return n
}

// WriteTo writes the snapshot as a saved world.
func (n *Snapshot) WriteTo(w io.Writer) (int64, error) { return n.writeForm(w, saveForm) }

// writeForm writes the snapshot in a form from 3 up: tests write older
// forms with it, to check they are still read. A form older than tallForm
// is written as the world was then: lowered by worldgen.Lift, without the
// rock under it.
func (n *Snapshot) writeForm(w io.Writer, form uint64) (int64, error) {
	lower := 0
	if form < tallForm {
		lower = worldgen.RockChunks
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
	num(form)
	num(uint64(n.seed))
	num(uint64(n.hexes))
	num(uint64(len(n.players)))
	for _, p := range n.players {
		b.Write(p.key[:])
		num(uint64(len(p.name)))
		b.WriteString(p.name)
		real(p.pos[0])
		real(p.pos[1] - float64(lower*world.ChunkSize))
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
		if form < 4 {
			continue
		}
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
		if form < 5 {
			continue
		}
		for _, sl := range p.bar {
			num(uint64(sl.Kind))
			num(uint64(sl.Index))
		}
		if form < 6 {
			continue
		}
		record := p.char.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
		if form < 7 {
			continue
		}
		record = p.kit.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
		if form < 8 {
			continue
		}
		record = p.deeds.Append(nil)
		num(uint64(len(record)))
		b.Write(record)
	}
	kept := 0
	for _, c := range n.at {
		if c[1] >= lower {
			kept++
		}
	}
	num(uint64(kept))
	for i, c := range n.at {
		if c[1] < lower {
			continue
		}
		num(uint64(c[0]))
		num(uint64(c[1] - lower))
		num(uint64(c[2]))
		num(uint64(len(n.chunks[i])))
		b.Write(n.chunks[i])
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

// Load reads a saved world. If capacity is more than the hexagons the
// saved world has, the land for the new places is added now, which takes
// some seconds for each. A saved world never loses land: if capacity is
// less, the server has room for as many players as there are hexagons.
// Zero means: as the saved world has.
func Load(r io.Reader, capacity int) (*Server, error) {
	bad := func(what string, args ...any) (*Server, error) {
		return nil, fmt.Errorf("%w: %s", ErrSave, fmt.Sprintf(what, args...))
	}
	if capacity < 0 || capacity > worldgen.MaxPlayers {
		return nil, fmt.Errorf("server: the capacity must be from 1 to %d", worldgen.MaxPlayers)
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
		v, err := binary.ReadUvarint(b)
		if failed == nil && (err != nil || v > most) {
			failed = fmt.Errorf("a number is missing or too big")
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
	if failed == nil && (form < 1 || form > saveForm) {
		return bad("it is form %d, and this server reads forms 1 to %d", form, saveForm)
	}
	seed := uint32(num(math.MaxUint32))
	hexes := int(num(worldgen.MaxPlayers))
	count := int(num(uint64(hexes)))
	if failed != nil || hexes < 1 {
		return bad("its first numbers are wrong")
	}
	s := &Server{capacity: hexes, land: worldgen.New(seed, hexes), world: new(world.World)}
	for i := 0; i < count && failed == nil; i++ {
		p := &player{number: i + 1}
		copy(p.key[:], bytes(32))
		raw := string(bytes(num(proto.MaxNameBytes)))
		name, ok := CleanName(raw)
		p.pos = [3]float64{real(), real(), real()}
		if form < tallForm {
			p.pos[1] += worldgen.Lift
		}
		p.yaw = real()
		if form >= 2 {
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
		}
		if form >= 3 {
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
		}
		if form >= 4 {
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
		}
		p.bar = proto.DefaultBar()
		if form >= 5 {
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
		}
		p.char = progress.New()
		if form >= 6 {
			record := bytes(num(maxSavedProgress))
			if failed == nil {
				c, err := progress.ReadRecord(record)
				if err != nil {
					failed = fmt.Errorf("player %d's progress: %v", p.number, err)
				}
				p.char = c
			}
		}
		p.kit = s.startKit(p.char.Hand)
		if form >= 7 {
			record := bytes(num(maxSavedGear))
			if failed == nil {
				k, err := gear.ReadRecord(record, s.gearTuning())
				if err != nil {
					failed = fmt.Errorf("player %d's gear: %v", p.number, err)
				}
				p.kit = k
			}
		}
		if form >= 8 {
			record := bytes(num(maxSavedDeeds))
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
		var cx, cy, cz int
		if form < tallForm {
			// A world from before the land was lifted: its chunks move up.
			cx, cy, cz = int(num(world.WorldChunksX-1)), int(num(oldChunksY-1)), int(num(world.WorldChunksZ-1))
			cy += worldgen.RockChunks
		} else {
			cx, cy, cz = int(num(world.WorldChunksX)), int(num(world.WorldChunksY)), int(num(world.WorldChunksZ))
		}
		data := bytes(num(maxSavedChunk))
		if failed != nil {
			break
		}
		if err := s.world.LoadChunk(cx, cy, cz, data); err != nil {
			failed = fmt.Errorf("chunk %d: %v", i, err)
		}
	}
	if failed == nil {
		// The end of the gzip stream is where its checksum is checked.
		if _, err := b.ReadByte(); err != io.EOF {
			failed = fmt.Errorf("there is more after the last chunk, or the file is damaged")
		}
	}
	if failed != nil {
		return bad("%v", failed)
	}
	if form < tallForm {
		worldgen.LayRock(s.world)
		s.dirty = true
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
	return s, nil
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

// LoadFile reads a saved world from a file. See Load.
func LoadFile(path string, capacity int) (*Server, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Load(bufio.NewReader(f), capacity)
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
	case form < 1 || form > saveForm:
		return bad(fmt.Sprintf("it is form %d, and this reads forms 1 to %d", form, saveForm))
	case seed > math.MaxUint32 || hexes < 1 || hexes > worldgen.MaxPlayers:
		return bad("its first numbers are wrong")
	}
	return worldgen.New(uint32(seed), int(hexes)), nil
}
