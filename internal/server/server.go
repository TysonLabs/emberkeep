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
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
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
}

// player is someone with land on the server, here now or not.
type player struct {
	number int // from 1; the hexagon of this number is theirs
	name   string
	here   bool
	pos    [3]float64
	yaw    float64
	out    []proto.Event // what has not been sent to them yet
}

// Server is one world and the players on it.
type Server struct {
	capacity int
	land     worldgen.Land
	world    *world.World
	players  []*player // by number, less one
}

// Errors that Join gives.
var (
	ErrFull    = errors.New("server: every place on this server is taken")
	ErrName    = errors.New("server: a name is 1 to 24 letters, digits, spaces, - or _")
	ErrHere    = errors.New("server: a player of that name is here already")
	ErrVersion = errors.New("server: the game and the server are different versions")
)

// New makes a server with a new world: the heart alone, and no players.
func New(c Config) (*Server, error) {
	if c.Capacity == 0 {
		c.Capacity = DefaultCapacity
	}
	if c.Capacity < 1 || c.Capacity > worldgen.MaxPlayers {
		return nil, fmt.Errorf("server: the capacity must be from 1 to %d", worldgen.MaxPlayers)
	}
	land := worldgen.New(c.Seed, 0)
	return &Server{capacity: c.Capacity, land: land, world: land.Generate()}, nil
}

// Land returns the land as it is now.
func (s *Server) Land() worldgen.Land { return s.land }

// Capacity returns how many players may have land.
func (s *Server) Capacity() int { return s.capacity }

// World returns the server's world, to read. Only the server changes it.
func (s *Server) World() *world.World { return s.world }

// CleanName gives a name as the server keeps it, and whether it is one: 1
// to proto.MaxName bytes of letters, digits, spaces, - and _, with no space
// at either end and no two together. A name that is too long as it is given
// is refused before it is looked at, so a huge one costs nothing.
func CleanName(name string) (string, bool) {
	if len(name) > proto.MaxName {
		return "", false
	}
	if !utf8.ValidString(name) || strings.ContainsFunc(name, unicode.IsControl) {
		return "", false // a tab or a new line is not a space
	}
	name = strings.Join(strings.Fields(name), " ")
	if name == "" || len(name) > proto.MaxName {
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
func (s *Server) find(name string) *player {
	for _, p := range s.players {
		if strings.EqualFold(p.name, name) {
			return p
		}
	}
	return nil
}

// at gives the player of a number who is here, or nil.
func (s *Server) at(who int) *player {
	if who < 1 || who > len(s.players) || !s.players[who-1].here {
		return nil
	}
	return s.players[who-1]
}

// Join brings a player onto the server, and returns their number. A name
// that has been here before gets its own land back. A new name is given
// the next hexagon, which comes into being as they arrive.
//
// version is the client's proto.Version. The events for the player to
// start from (a Welcome, then every chunk) are waiting in Events.
func (s *Server) Join(name string, version int) (int, error) {
	if version != proto.Version {
		return 0, ErrVersion
	}
	name, ok := CleanName(name)
	if !ok {
		return 0, ErrName
	}
	p := s.find(name)
	switch {
	case p != nil && p.here:
		return 0, ErrHere
	case p == nil && len(s.players) >= s.capacity:
		return 0, ErrFull
	case p == nil:
		before := s.snapshot()
		next, ok := s.land.Join(s.world)
		if !ok {
			return 0, ErrFull
		}
		s.land = next
		p = &player{number: next.Players, name: name}
		s.players = append(s.players, p)
		// Tell those already here that the land has grown.
		changed := s.changedSince(before)
		for _, o := range s.players {
			if o.here {
				o.out = append(o.out, proto.Land{Players: next.Players})
				o.out = append(o.out, changed...)
			}
		}
		x, z := s.home(p.number)
		p.pos = physics.Spawn(s.world, x, z).Pos
	}
	p.here = true
	p.out = append(p.out[:0], proto.Welcome{You: p.number, Seed: s.land.Seed, Players: s.land.Players, Capacity: s.capacity, At: p.pos})
	for _, c := range s.world.StoredChunks() {
		p.out = append(p.out, proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])})
	}
	// Each learns where the other is.
	for _, o := range s.players {
		if o.here && o != p {
			p.out = append(p.out, proto.Player{Who: o.number, Name: o.name, Pos: o.pos, Yaw: o.yaw})
			o.out = append(o.out, proto.Player{Who: p.number, Name: p.name, Pos: p.pos, Yaw: p.yaw})
		}
	}
	return p.number, nil
}

// home is where a player first stands: on their own land, beside their
// hearth, on the side towards the heart.
func (s *Server) home(number int) (x, z float64) {
	g := s.land.Grid()
	x, z = g.Centre(hexgrid.Place(number))
	hx, hz := g.Centre(hexgrid.Hex{})
	d := math.Hypot(hx-x, hz-z)
	return x + (hx-x)/d*9, z + (hz-z)/d*9
}

// snapshot writes every stored chunk, to find later which have changed.
func (s *Server) snapshot() map[[3]int]string {
	out := map[[3]int]string{}
	var buf []byte
	for _, c := range s.world.StoredChunks() {
		buf = s.world.AppendChunk(buf[:0], c[0], c[1], c[2])
		out[c] = string(buf)
	}
	return out
}

// changedSince gives a Chunk event for each chunk that is not as it was in
// a snapshot.
func (s *Server) changedSince(before map[[3]int]string) []proto.Event {
	var out []proto.Event
	seen := map[[3]int]bool{}
	for _, c := range s.world.StoredChunks() {
		seen[c] = true
		data := s.world.AppendChunk(nil, c[0], c[1], c[2])
		if before[c] != string(data) {
			out = append(out, proto.Chunk{At: c, Data: data})
		}
	}
	for c := range before { // a chunk that is now all air
		if !seen[c] {
			out = append(out, proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])})
		}
	}
	return out
}

// Leave takes a player off the server. Their land stays theirs.
func (s *Server) Leave(who int) {
	p := s.at(who)
	if p == nil {
		return
	}
	p.here, p.out = false, nil
	for _, o := range s.players {
		if o.here {
			o.out = append(o.out, proto.Gone{Who: who})
		}
	}
}

// Events gives what the server has to tell a player since the last call,
// in order, and forgets it. It gives nil for a player who is not here.
func (s *Server) Events(who int) []proto.Event {
	p := s.at(who)
	if p == nil {
		return nil
	}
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
	may := func(x, y, z int) bool { return s.land.MayEdit(who, x, y, z) }
	var e build.Edit
	switch r := r.(type) {
	case proto.Moved:
		if !finite(r.Pos[0], r.Pos[1], r.Pos[2], r.Yaw) {
			return 0
		}
		p.pos, p.yaw = r.Pos, r.Yaw
		for _, o := range s.players {
			if o.here && o != p {
				o.out = append(o.out, proto.Player{Who: p.number, Name: p.name, Pos: p.pos, Yaw: p.yaw})
			}
		}
		return 0
	case proto.Break:
		if r.Size < 1 || r.Size > build.MaxSize {
			return 0
		}
		e = build.BreakIf(s.world, r.Cell, r.Size, may)
	case proto.Place:
		if r.Size < 1 || r.Size > build.MaxSize {
			return 0
		}
		// Nobody is walled into a block: not the builder, not anyone else.
		var bodies []build.Box
		for _, o := range s.players {
			if o.here {
				bodies = append(bodies, build.Box{
					Min: [3]float64{o.pos[0] - physics.HalfWidth, o.pos[1], o.pos[2] - physics.HalfWidth},
					Max: [3]float64{o.pos[0] + physics.HalfWidth, o.pos[1] + physics.Height, o.pos[2] + physics.HalfWidth},
				})
			}
		}
		e = build.PlaceIf(s.world, r.Cell, r.Size, r.Block, may, bodies...)
	case proto.Chip:
		if !finite(r.From[0], r.From[1], r.From[2], r.Dir[0], r.Dir[1], r.Dir[2], r.Reach, r.Radius) || r.Reach > MaxReach {
			return 0
		}
		e = build.ChipIf(s.world, r.From, r.Dir, r.Reach, r.Radius, may)
	default:
		return 0
	}
	if e.Changed == 0 {
		return 0
	}
	// Every chunk whose look changed is sent whole: at most a few, and each
	// is small. A client draws again exactly the chunks it is sent.
	for _, c := range e.Chunks {
		ev := proto.Chunk{At: c, Data: s.world.AppendChunk(nil, c[0], c[1], c[2])}
		for _, o := range s.players {
			if o.here {
				o.out = append(o.out, ev)
			}
		}
	}
	return e.Changed
}

// MaxReach is the furthest a chip may be asked to reach, in blocks. It
// bounds the work one request can ask for.
const MaxReach = 64
