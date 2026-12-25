package server

import (
	"bytes"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// client is what a client keeps: its own copy of the world, made only from
// what the server tells it.
type client struct {
	t       *testing.T
	s       *Server
	who     int
	world   *world.World
	welcome proto.Welcome
	others  map[int]proto.Player
	chunks  int // Chunk events since the last call of hear
	cells   int // single blocks told in the last take
}

// key gives a player's key for a test: the same for the same text.
func key(of string) (k [32]byte) {
	copy(k[:], "key of "+of)
	return k
}

func hello(name string) proto.Hello {
	return proto.Hello{Version: proto.Version, Name: name, Key: key(strings.ToLower(strings.TrimSpace(name)))}
}

// join lets in a player whose key goes with their name.
func join(t *testing.T, s *Server, name string) *client {
	t.Helper()
	return joinAs(t, s, hello(name))
}

func joinAs(t *testing.T, s *Server, h proto.Hello) *client {
	t.Helper()
	name := h.Name
	who, err := s.Join(h)
	if err != nil {
		t.Fatalf("%s could not join: %v", name, err)
	}
	c := &client{t: t, s: s, who: who, world: new(world.World), others: map[int]proto.Player{}}
	events := s.Events(who)
	w, ok := events[0].(proto.Welcome)
	if !ok || w.You != who {
		t.Fatalf("the first event for %s is %#v", name, events[0])
	}
	c.welcome = w
	c.take(events[1:])
	return c
}

func (c *client) take(events []proto.Event) {
	c.t.Helper()
	c.chunks, c.cells = 0, 0
	for _, e := range events {
		switch e := e.(type) {
		case proto.Chunk:
			c.chunks++
			if err := c.world.LoadChunk(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				c.t.Fatalf("a chunk from the server does not load: %v", err)
			}
		case proto.Cell:
			c.cells++
			if err := c.world.LoadCell(e.At[0], e.At[1], e.At[2], e.Data); err != nil {
				c.t.Fatalf("a block from the server does not load: %v", err)
			}
		case proto.Player:
			c.others[e.Who] = e
		case proto.Gone:
			delete(c.others, e.Who)
		case proto.Welcome:
			c.t.Fatal("a second welcome")
		}
	}
}

// hear takes what the server has said, and checks the copy of the world
// against the server's.
func (c *client) hear() {
	c.t.Helper()
	c.take(c.s.Events(c.who))
	if !c.world.Same(c.s.World()) {
		c.t.Fatalf("player %d's copy of the world is not the server's", c.who)
	}
}

// own gives a place on a player's own land where they may build: a cell in
// the air just above the ground.
func own(s *Server, who int) [3]int {
	l := s.Land()
	x, z := l.Grid().Centre(l.Layout.Place(who))
	return awayFromChunkBorders(l, int(x), int(z), func(c [3]int) bool {
		// The tests build a size-2 group here and use the cell two blocks
		// east too. Keep the whole area editable and clear of slopes and
		// trees, rather than checking only its first cell.
		for dx := 0; dx <= 2; dx++ {
			for dy := 0; dy < 2; dy++ {
				for dz := 0; dz < 2; dz++ {
					x, y, z := c[0]+dx, c[1]+dy, c[2]+dz
					if !l.MayEdit(who, x, y, z) || s.World().At(x, y, z) != world.Air {
						return false
					}
				}
			}
		}
		return true
	})
}

// awayFromChunkBorders is a cell on the ground about 40 blocks south-east
// of (x, z), where ok holds, with a few blocks to each chunk border round
// it, so that an edit there, or putting one right, touches its chunk
// alone. The ground is near a chunk border in height (about 194 blocks,
// over the border at 192), so a fixed place would often be on one.
func awayFromChunkBorders(l worldgen.Land, x, z int, ok func([3]int) bool) [3]int {
	inside := func(v int) bool { return v%world.ChunkSize >= 3 && v%world.ChunkSize <= world.ChunkSize-4 }
	for d := 40; d < 100; d++ {
		for e := 40; e < 100; e++ {
			c := [3]int{x + d, l.Ground(x+d, z+e), z + e}
			if inside(c[0]) && inside(c[1]) && inside(c[2]) && ok(c) {
				return c
			}
		}
	}
	return [3]int{x + 40, l.Ground(x+40, z+40), z + 40}
}

func newServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: capacity, Armed: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// oldServer is newServer with a world from before the Home layout (#549): the
// giant Keep in the middle, with its wards, chests and hidden rooms.
func oldServer(t *testing.T, capacity int) *Server {
	t.Helper()
	s, err := New(Config{Seed: 7, Capacity: capacity, Armed: true, OldLayout: true})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOwnFindsAClearEditableBuildArea(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	for who := 1; who <= 2; who++ {
		at := own(s, who)
		for dx := 0; dx <= 2; dx++ {
			for dy := 0; dy < 2; dy++ {
				for dz := 0; dz < 2; dz++ {
					x, y, z := at[0]+dx, at[1]+dy, at[2]+dz
					if !s.Land().MayEdit(who, x, y, z) || s.World().At(x, y, z) != world.Air {
						t.Fatalf("player %d's build area has an unavailable cell at %d,%d,%d", who, x, y, z)
					}
				}
			}
		}
	}
}

func TestANewServer(t *testing.T) {
	t.Parallel()
	for _, c := range []int{-1, worldgen.MaxPlayers + 1} {
		if _, err := New(Config{Capacity: c}); err == nil {
			t.Errorf("a capacity of %d was allowed", c)
		}
	}
	if s, err := New(Config{}); err != nil || s.Capacity() != DefaultCapacity {
		t.Errorf("no capacity given: %v", err)
	}
	// The land for every place is there from the start.
	s := newServer(t, 3)
	if s.Land().Players != 3 || s.Land().Seed != 7 || !s.World().Same(worldgen.Fresh(7, 3).Generate()) || !s.Changed() {
		t.Error("a new server does not hold the land for each of its places")
	}
}

func TestNames(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"Tyson": "Tyson", "  Sir   Bob ": "Sir Bob", "a": "a", "x_y-9": "x_y-9", "Zoë": "Zoë",
		"123456789012345678901234":         "123456789012345678901234",
		strings.Repeat("界", proto.MaxName): strings.Repeat("界", proto.MaxName),
	} {
		if got, ok := CleanName(in); !ok || got != want {
			t.Errorf("%q became %q, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "   ", "1234567890123456789012345", strings.Repeat(" ", proto.MaxName) + "a", "a\nb", "a/b", "<b>", "a\x00", "\xff\xfe", "tab\there!"} {
		if got, ok := CleanName(in); ok {
			t.Errorf("%q was allowed, as %q", in, got)
		}
	}
}

func TestAMultibyteNameIsSaved(t *testing.T) {
	t.Parallel()
	name := strings.Repeat("界", proto.MaxName)
	s := newServer(t, 1)
	join(t, s, name)
	var saved bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&saved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(bytes.NewReader(saved.Bytes()), 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.players[0].name; got != name {
		t.Errorf("saved name is %q, want %q", got, name)
	}
}

func TestJoining(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	for _, c := range []struct {
		h    proto.Hello
		want error
	}{
		{proto.Hello{Version: proto.Version + 1, Name: "Ann", Key: key("ann")}, ErrVersion},
		{proto.Hello{Version: proto.Version - 1, Name: "Ann", Key: key("ann")}, ErrVersion},
		{proto.Hello{Version: proto.Version, Name: "a/b", Key: key("ann")}, ErrName},
		{proto.Hello{Version: proto.Version, Name: "Ann"}, ErrKey},
	} {
		if _, err := s.Join(c.h); !errors.Is(err, c.want) {
			t.Errorf("%+v: %v", c.h, err)
		}
	}
	if len(s.players) != 0 {
		t.Fatal("a refused player was given a place")
	}
	before := new(world.World)
	for _, c := range s.World().StoredChunks() {
		before.LoadChunk(c[0], c[1], c[2], s.World().AppendChunk(nil, c[0], c[1], c[2]))
	}

	ann := join(t, s, "  Ann  ")
	ann.hear()
	if ann.who != 1 || ann.welcome.Players != 2 || ann.welcome.Seed != 7 {
		t.Fatalf("Ann was welcomed with %+v", ann.welcome)
	}
	// She stands on the ground of her own hexagon.
	l := s.Land()
	if at := ann.welcome.At; l.HexAt(int(at[0]), int(at[2])) != l.Layout.Place(1) {
		t.Errorf("Ann starts at %v, which is not her own land", at)
	}
	// Joining makes no land: it was all there.
	if !s.World().Same(before) {
		t.Error("a player joining changed the world")
	}
	if _, err := s.Join(hello("Ann")); !errors.Is(err, ErrHere) {
		t.Errorf("Ann joined twice: %v", err)
	}
	// Another player may not take her name, in any capitals.
	if _, err := s.Join(proto.Hello{Version: proto.Version, Name: "ANN", Key: key("bob")}); !errors.Is(err, ErrTaken) {
		t.Errorf("Bob joined as ANN: %v", err)
	}
	bob := join(t, s, "Bob")
	bob.hear()
	ann.hear()
	if bob.who != 2 || ann.others[2].Name != "Bob" || bob.others[1].Name != "Ann" || ann.chunks != 0 {
		t.Fatalf("Bob is player %d; Ann sees %+v and got %d chunks", bob.who, ann.others, ann.chunks)
	}
	if _, err := s.Join(hello("Cy")); !errors.Is(err, ErrFull) {
		t.Errorf("a third player on a server for two: %v", err)
	}

	// Ann builds, walks, and leaves. Bob is told.
	cell := own(s, 1)
	s.Handle(1, proto.Place{Cell: cell, Size: 1, Block: world.Brick})
	walked := [3]float64{ann.welcome.At[0] + 3, ann.welcome.At[1], ann.welcome.At[2]}
	s.Handle(1, proto.Moved{Pos: walked, Yaw: 2})
	s.Leave(1)
	s.Leave(1)
	s.Leave(99)
	bob.hear()
	if _, there := bob.others[1]; there || s.Events(1) != nil || s.Handle(1, proto.Break{Cell: cell, Size: 1}) != 0 {
		t.Fatal("Ann left, and is still here")
	}
	if _, err := s.Join(hello("Cy")); !errors.Is(err, ErrFull) {
		t.Errorf("Cy took the place of a player who is away: %v", err)
	}

	// She comes back under another name, with the same key: the same
	// player, the same land, the same place, and what she built.
	back := joinAs(t, s, proto.Hello{Version: proto.Version, Name: "Annabel", Key: key("ann")})
	back.hear()
	bob.hear()
	if back.who != 1 || back.welcome.At != walked || back.world.At(cell[0], cell[1], cell[2]) != world.Brick || bob.others[1].Name != "Annabel" {
		t.Errorf("Ann came back as player %d at %v; Bob sees %+v", back.who, back.welcome.At, bob.others[1])
	}
	if s.Handle(1, proto.Break{Cell: cell, Size: 1}) != 1 {
		t.Error("under her new name she may not break what she built")
	}
	// Her old name is free again, and her new one is hers.
	s.Leave(2)
	if _, err := s.Join(proto.Hello{Version: proto.Version, Name: "annabel", Key: key("bob")}); !errors.Is(err, ErrTaken) {
		t.Errorf("Bob took her new name: %v", err)
	}
	if who, err := s.Join(proto.Hello{Version: proto.Version, Name: "Ann", Key: key("bob")}); err != nil || who != 2 {
		t.Errorf("Bob could not take the name she gave up: %d, %v", who, err)
	}
}

func TestSavingAndLoading(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann := join(t, s, "Ann")
	cell := own(s, 1)
	s.Handle(1, proto.Place{Cell: cell, Size: 2, Block: world.Brick})
	s.Handle(1, proto.Chip{From: [3]float64{float64(cell[0]) + 0.5, float64(cell[1]) + 6, float64(cell[2]) + 0.5}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4})
	walked := [3]float64{ann.welcome.At[0] + 2, ann.welcome.At[1], ann.welcome.At[2]}
	s.Handle(1, proto.Moved{Pos: walked, Yaw: 1.5})
	if !s.Changed() {
		t.Fatal("a server that was built on says nothing changed")
	}
	path := filepath.Join(t.TempDir(), "world.emberkeep")
	if err := s.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	if s.Changed() {
		t.Error("a server that was just saved says something changed")
	}
	// Position is saved state too. A save loop that checks Changed must not
	// miss a move made after its last snapshot.
	later := [3]float64{walked[0] + 1, walked[1], walked[2]}
	s.Handle(1, proto.Moved{Pos: later, Yaw: 2})
	if !s.Changed() {
		t.Fatal("a player moved after the snapshot, but the server says nothing changed")
	}
	if _, err := os.Stat(path + ".bak"); err == nil {
		t.Error("a first save left a file from before")
	}

	l, err := LoadFile(path, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !l.World().Same(s.World()) || l.Land() != s.Land() || l.Capacity() != 2 || l.Changed() {
		t.Fatal("the loaded world is not the saved one")
	}
	// Nobody is here after a load. Ann comes back to her place; a new
	// player gets the next hexagon.
	if l.Events(1) != nil {
		t.Error("a player is here on a server that was just loaded")
	}
	back := joinAs(t, l, proto.Hello{Version: proto.Version, Name: "Ann the Second", Key: key("ann")})
	bob := join(t, l, "Bob")
	if back.who != 1 || back.welcome.At != walked || bob.who != 2 || !back.world.Same(s.World()) {
		t.Errorf("after a load Ann is player %d at %v, and Bob is player %d", back.who, back.welcome.At, bob.who)
	}
	// Saved again, the file from before is kept beside it.
	if err := l.Snapshot().SaveFile(path); err != nil {
		t.Fatal(err)
	}
	if old, err := LoadFile(path+".bak", 0); err != nil || len(old.players) != 1 {
		t.Errorf("the file from before: %v", err)
	}
	if again, err := LoadFile(path, 0); err != nil || len(again.players) != 2 || again.players[0].name != "Ann the Second" {
		t.Errorf("the second save: %v", err)
	}
	// A third save, with a file from before already there. The Windows
	// run of this test is what shows that it is replaced there too.
	if err := l.Snapshot().SaveFile(path); err != nil {
		t.Fatalf("a third save with a backup already there: %v", err)
	}
	if current, err := LoadFile(path, 0); err != nil || len(current.players) != 2 {
		t.Errorf("the third save: %v", err)
	}
	if previous, err := LoadFile(path+".bak", 0); err != nil || len(previous.players) != 2 {
		t.Errorf("the backup of the second save: %v", err)
	}

	// A bigger capacity adds land, and keeps what was built. A smaller one
	// takes no land away.
	bigger, err := LoadFile(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	if bigger.Capacity() != 3 || bigger.Land().Players != 3 || !bigger.Changed() || bigger.World().At(cell[0], cell[1], cell[2]) != world.Brick {
		t.Errorf("loaded for three: capacity %d", bigger.Capacity())
	}
	if !bigger.Land().MayEdit(3, own(bigger, 3)[0], own(bigger, 3)[1], own(bigger, 3)[2]) {
		t.Error("the third hexagon is not land a third player may build on")
	}
	if smaller, err := LoadFile(path, 1); err != nil || smaller.Capacity() != 2 {
		t.Errorf("loaded for one: %v", err)
	}
	if _, err := LoadFile(path, worldgen.MaxPlayers+1); err == nil {
		t.Error("a capacity over the most was allowed")
	}
	if _, err := LoadFile(filepath.Join(t.TempDir(), "none"), 2); err == nil || errors.Is(err, ErrSave) {
		t.Errorf("a file that is not there: %v", err)
	}
}

// A file that is not a saved world is refused, and never crashes a server.
func TestASavedWorldThatIsDamaged(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	join(t, s, "Ann")
	var good bytes.Buffer
	if _, err := s.Snapshot().WriteTo(&good); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(bytes.NewReader(good.Bytes()), 0); err != nil {
		t.Fatal(err)
	}
	data := good.Bytes()
	cut := func(n int) []byte { return data[:n] }
	// flip changes a byte and the next: one bit of a packed stream can
	// be a padding bit that unpacks to the same bytes.
	flip := func(i int) []byte {
		out := append([]byte{}, data...)
		out[i] ^= 0x40
		out[i+1] ^= 0x40
		return out
	}
	for name, bad := range map[string][]byte{
		"empty":                nil,
		"only the first line":  cut(len(saveMagic)),
		"another first line":   append([]byte("EMBERKEEP-WORLD?"), data[len(saveMagic):]...),
		"half of it":           cut(len(data) / 2),
		"its last byte gone":   cut(len(data) - 1),
		"a byte changed":       flip(len(data) / 2),
		"its checksum changed": flip(len(data) - 6),
		"more after the end":   append(append([]byte{}, data...), data[len(saveMagic):]...),
		"not gzip":             []byte(saveMagic + "hello, this is not packed"),
	} {
		if _, err := Load(bytes.NewReader(bad), 0); !errors.Is(err, ErrSave) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestBuilding(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	hers, his := own(s, 1), own(s, 2)

	// She builds on her own land; both see it.
	// A group of 8 lines up with its neighbours, so some of it may be in
	// the ground already.
	if n := s.Handle(1, proto.Place{Cell: hers, Size: 2, Block: world.Brick}); n < 1 || n > 8 {
		t.Fatalf("placing a group of 8 changed %d", n)
	}
	ann.hear()
	bob.hear()
	if ann.chunks == 0 || ann.chunks > 8 || bob.chunks != ann.chunks || bob.world.At(hers[0], hers[1], hers[2]) != world.Brick {
		t.Fatalf("after one group, %d and %d chunks were sent", ann.chunks, bob.chunks)
	}
	// Chipping takes pieces off, and the copies keep the pieces too.
	from := [3]float64{float64(hers[0]) + 0.5, float64(hers[1]) + 6, float64(hers[2]) + 0.5}
	if s.Handle(1, proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4}) == 0 {
		t.Fatal("a chip took nothing")
	}
	ann.hear()
	bob.hear()
	parted := false
	for dx := -1; dx <= 2; dx++ {
		for dz := -1; dz <= 2; dz++ {
			for dy := -2; dy <= 3; dy++ {
				parted = parted || bob.world.PartAt(hers[0]+dx, hers[1]+dy, hers[2]+dz) != nil
			}
		}
	}
	if !parted {
		t.Error("Bob's copy has no block with pieces missing")
	}
	if s.Handle(1, proto.Break{Cell: hers, Size: 2}) == 0 {
		t.Fatal("she could not break what she built")
	}
	ann.hear()
	bob.hear()

	// Nobody builds on another's land, or on the heart.
	hx, hz := s.Land().Grid().Centre(hexgrid.Hex{})
	heart := awayFromChunkBorders(s.Land(), int(hx), int(hz), func([3]int) bool { return true })
	for _, r := range []proto.Request{
		proto.Place{Cell: his, Size: 1, Block: world.Brick},
		proto.Break{Cell: [3]int{his[0], his[1] - 1, his[2]}, Size: 1},
		proto.Chip{From: [3]float64{float64(his[0]) + 0.5, float64(his[1]) + 4, float64(his[2]) + 0.5}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4},
		proto.Place{Cell: heart, Size: 1, Block: world.Brick},
	} {
		if n := s.Handle(1, r); n != 0 {
			t.Errorf("%#v on land that is not hers changed %d blocks", r, n)
		}
	}
	// Nor into a player: Bob stands on Ann's land, where she tries to build.
	stand := [3]float64{float64(hers[0]) + 0.5, float64(hers[1]), float64(hers[2]) + 0.5}
	s.Handle(2, proto.Moved{Pos: stand, Yaw: 1})
	if n := s.Handle(1, proto.Place{Cell: hers, Size: 1, Block: world.Brick}); n != 0 {
		t.Errorf("she built %d blocks into Bob", n)
	}
	ann.hear()
	// For each place she was refused she is sent the block again, in case
	// her game had placed it in its own copy. Nothing in them has
	// changed: hear checks her copy against the server's world.
	if ann.cells != 3 || ann.chunks != 0 || ann.others[2].Pos != stand || ann.others[2].Yaw != 1 {
		t.Errorf("refused requests sent %d blocks and %d chunks; Bob is at %v", ann.cells, ann.chunks, ann.others[2].Pos)
	}
	bob.hear()
	if bob.chunks+bob.cells != 0 {
		t.Errorf("Bob was sent %d chunks and %d blocks for what Ann was refused", bob.chunks, bob.cells)
	}
	// Requests that make no sense change nothing.
	nan := math.NaN()
	for _, r := range []proto.Request{
		proto.Place{Cell: hers, Size: 0, Block: world.Brick},
		proto.Place{Cell: hers, Size: 99, Block: world.Brick},
		proto.Place{Cell: hers, Size: 1, Block: world.Water},
		proto.Place{Cell: hers, Size: 1, Block: world.BlockID(250)},
		proto.Place{Cell: [3]int{-5, 1 << 40, 9}, Size: 1, Block: world.Brick},
		proto.Break{Cell: hers, Size: -1},
		proto.Chip{From: [3]float64{nan, 0, 0}, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, 0, 0}, Reach: 10, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 1e9, Radius: 0.4},
		proto.Chip{From: from, Dir: [3]float64{0, -1, 0}, Reach: 10, Radius: math.Inf(1)},
		proto.Moved{Pos: [3]float64{nan, 0, 0}},
		proto.Moved{Pos: stand, Yaw: math.Inf(-1)},
		nil,
	} {
		if n := s.Handle(1, r); n != 0 {
			t.Errorf("%#v changed %d blocks", r, n)
		}
	}
	ann.hear()
	bob.hear()
	if bob.chunks != 0 || bob.others[1].Pos != ann.welcome.At {
		t.Error("requests that make no sense were passed on")
	}
}

func TestResendIncludesChunksWhoseFacesMayChange(t *testing.T) {
	t.Parallel()
	s := newServer(t, 1)
	ann := join(t, s, "Ann")
	ann.hear() // the welcome and initial world

	// A game may have optimistically placed these blocks before the server
	// refuses them. At the low corner of a chunk, removing them can reveal a
	// face in each of the three neighbouring chunks, so those meshes must
	// be rebuilt too.
	s.resend(s.at(ann.who), s.world, [3]int{world.ChunkSize, world.ChunkSize, world.ChunkSize}, 2)
	got := map[[3]int]bool{}
	for _, e := range s.Events(ann.who) {
		if c, ok := e.(proto.Chunk); ok {
			got[c.At] = true
		}
	}
	want := [][3]int{{1, 1, 1}, {0, 1, 1}, {1, 0, 1}, {1, 1, 0}}
	if len(got) != len(want) {
		t.Fatalf("resent chunks are %v, want %v", got, want)
	}
	for _, c := range want {
		if !got[c] {
			t.Errorf("chunk %v was not resent", c)
		}
	}
}

// A brush off the grid comes as several grid cubes, one edit (#280). Each
// chunk they change is sent once, as it is after all of them.
func TestABrushAskedAsCubesSendsEachChunkOnce(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	at := own(s, 1)
	at[0], at[1], at[2] = at[0]|1, (at[1]+3)|1, at[2]|1
	for _, c := range build.Cubes(at, 2) { // 8 cubes of 1: at is odd on every axis
		s.Handle(1, proto.Place{Cell: c.Cell, Size: c.Size, Block: world.Brick})
	}
	events := s.Events(2)
	chunks := map[[3]int]int{}
	for _, e := range events {
		if c, ok := e.(proto.Chunk); ok {
			chunks[c.At]++
		}
	}
	for c, n := range chunks {
		if n != 1 {
			t.Errorf("chunk %v was sent %d times", c, n)
		}
	}
	bob.take(events)
	if !bob.world.Same(s.World()) || bob.world.At(at[0]+1, at[1]+1, at[2]+1) != world.Brick {
		t.Error("Bob's copy is not the server's after the brush")
	}
	ann.hear()
}

func TestSendChunkLooksOnlyAtTheRunAtTheEnd(t *testing.T) {
	t.Parallel()
	a := proto.Chunk{At: [3]int{1, 2, 3}, Data: []byte{1}}
	out := []proto.Event{a, proto.Entered{World: proto.Grounds}, proto.Chunk{At: [3]int{4, 5, 6}}}
	// The same chunk before another event is a chunk of another world: kept.
	out = sendChunk(out, proto.Chunk{At: a.At, Data: []byte{2}})
	if len(out) != 4 || out[0].(proto.Chunk).Data[0] != 1 || out[3].(proto.Chunk).Data[0] != 2 {
		t.Fatalf("a chunk before Entered was merged: %#v", out)
	}
	// In the run at the end: given the new bytes in its place.
	out = sendChunk(out, proto.Chunk{At: a.At, Data: []byte{3}})
	if len(out) != 4 || out[3].(proto.Chunk).Data[0] != 3 {
		t.Errorf("the chunk at the end was not given the new bytes: %#v", out)
	}
}

func TestSendChunkSearchesTheWholeTrailingRun(t *testing.T) {
	t.Parallel()
	a := proto.Chunk{At: [3]int{1, 2, 3}, Data: []byte{1}}
	// The whole run is searched. A busy multiplayer flush can hold more
	// than 64 distinct chunks between two changes to the same one.
	out := []proto.Event{a}
	for i := 0; i < 65; i++ {
		out = append(out, proto.Chunk{At: [3]int{i + 10, 2, 3}})
	}
	out = sendChunk(out, proto.Chunk{At: a.At, Data: []byte{4}})
	if len(out) != 66 || out[0].(proto.Chunk).Data[0] != 4 {
		t.Errorf("a chunk early in the trailing run was not merged: %#v", out)
	}
}

func TestARefusedBrushPutsEachBlockRightOnce(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()

	// Ann's off-grid brush is sent as eight one-cell requests. Bob's latest
	// server position covers all eight, as can happen before Ann receives
	// Bob's movement, so every request is refused and resends its block.
	at := own(s, ann.who)
	at[0], at[1], at[2] = at[0]|1, (at[1]+3)|1, at[2]|1
	s.at(bob.who).pos = [3]float64{float64(at[0] + 1), float64(at[1]), float64(at[2] + 1)}
	for _, c := range build.Cubes(at, 2) {
		ann.world.Set(c.Cell[0], c.Cell[1], c.Cell[2], world.Brick) // as her game did
		if s.Handle(ann.who, proto.Place{Cell: c.Cell, Size: c.Size, Block: world.Brick}) != 0 {
			t.Fatal("a block was put in Bob")
		}
	}
	ann.hear() // her copy is the server's again
	if ann.cells != 8 || ann.chunks != 0 {
		t.Errorf("she was sent %d blocks and %d chunks, want the 8 blocks", ann.cells, ann.chunks)
	}
}

// A brush off the grid is asked as a cube of blocks and many single ones: the
// chunk of the first is told once, as it is after all of them, and never
// half done with blocks after it.
func TestABlockJoinsItsChunkThatWaits(t *testing.T) {
	t.Parallel()
	s := newServer(t, 2)
	ann, bob := join(t, s, "Ann"), join(t, s, "Bob")
	ann.hear()
	bob.hear()
	at := own(s, ann.who)
	at[0], at[1], at[2] = at[0]|1, (at[1]+3)|1, at[2]|1
	for _, c := range build.Cubes(at, 4) {
		s.Handle(ann.who, proto.Place{Cell: c.Cell, Size: c.Size, Block: world.Brick})
	}
	events, told := s.Events(bob.who), map[[3]int]bool{}
	for _, e := range events {
		c, is := e.(proto.Chunk)
		if !is || told[c.At] {
			t.Errorf("Bob was told %T of %v, after its chunk or a second time", e, c.At)
		}
		told[c.At] = true
	}
	if len(told) == 0 {
		t.Error("Bob was told nothing")
	}
	bob.take(events)
	if !bob.world.Same(s.World()) {
		t.Error("Bob's copy is not the server's")
	}
	ann.hear()
}
