// Package proto is what a client and a server say to each other. A client
// sends requests: what its player wants to do. A server sends events: what
// is now true of the world. A client never says what the result of a
// request is; the server works that out and tells everyone.
//
// These are the messages as Go values. A program that holds both the client
// and the server passes them as they are. Package wire is their form as
// bytes, for a network.
package proto

import "github.com/TysonLabs/emberkeep/internal/world"

// Version is the version of these messages. A client and a server must
// have the same one.
const Version = 2

const (
	// MaxName is the most characters a player's name may have.
	MaxName = 24
	// MaxNameBytes is the most bytes those UTF-8 characters may take.
	MaxNameBytes = 4 * MaxName
)

// Hello is what a player gives to join.
type Hello struct {
	Version int
	// Name is what other players see. A player may change it: their land
	// and progress are kept by Key, not by Name.
	Name string
	// Key says who the player is: the public half of a key pair that the
	// game makes the first time it runs. Whoever passes a Hello to a server
	// has already checked that the player holds the other half.
	Key [32]byte
}

// Request is something a client asks for.
type Request interface{ request() }

// Break asks to take away the group of blocks that holds Cell. Size is the
// side of the group in blocks.
type Break struct {
	Cell [3]int
	Size int
}

// Place asks to put a group of blocks where Cell is.
type Place struct {
	Cell  [3]int
	Size  int
	Block world.BlockID
}

// Chip asks to knock small pieces off whatever a ray first meets: from
// From, along Dir, no further than Reach blocks, taking the pieces within
// Radius blocks of where it lands.
type Chip struct {
	From, Dir     [3]float64
	Reach, Radius float64
}

// Moved says where the client's own player now is. The server takes a
// player's word for it: the players on a server know each other.
type Moved struct {
	Pos [3]float64 // the feet, in blocks
	Yaw float64    // the way the body faces, in radians
}

func (Break) request() {}
func (Place) request() {}
func (Chip) request()  {}
func (Moved) request() {}

// Event is something a server tells a client.
type Event interface{ event() }

// Welcome is the first event a client gets. It says which player the
// client is, what the land is, and where the player stands.
type Welcome struct {
	You     int        // the player's number, from 1: it owns the hexagon of that number
	Seed    uint32     // the seed of the land
	Players int        // how many hexagons of land there are: one for each player the server has room for
	At      [3]float64 // where the player's feet are
	// Chunks is how many Chunk events follow at once: the whole world as
	// it is now. A game has the world when it has taken that many.
	Chunks int
}

// Chunk gives the blocks of one chunk, as world.AppendChunk writes them.
// It replaces whatever the client had there.
type Chunk struct {
	At   [3]int // chunk coordinates
	Data []byte
}

// Player says where another player is.
type Player struct {
	Who  int
	Name string
	Pos  [3]float64
	Yaw  float64
}

// Gone says that another player has left.
type Gone struct {
	Who int
}

func (Welcome) event() {}
func (Chunk) event()   {}
func (Player) event()  {}
func (Gone) event()    {}
