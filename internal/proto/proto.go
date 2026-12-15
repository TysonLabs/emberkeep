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
const Version = 3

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

// Stance says whether the player's weapon is out: fighting mode, or not.
type Stance struct {
	Fighting bool
}

// Strike says that the player starts a blow. It names what is aimed and
// never a result: the server works out what the blow lands on, when its
// hit moment comes. As with Moved, the server takes a player's word for
// when a blow may start.
type Strike struct {
	Skill int     // the place of the skill in the weapon: 0 is the basic attack
	Yaw   float64 // the way the body faces, in radians
}

// The worlds of a server.
const (
	Land    = 0 // the land: everyone's hexagons around the heart
	Grounds = 1 // the training grounds: an arena with a target to practise on
)

// Travel asks to go to another world of the server. A player goes to the
// training grounds from beside their own hearth, and comes back to where
// they left.
type Travel struct {
	To int // Land or Grounds
}

func (Travel) request() {}
func (Break) request()  {}
func (Place) request()  {}
func (Chip) request()   {}
func (Moved) request()  {}
func (Stance) request() {}
func (Strike) request() {}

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

// Stanced says whether another player's weapon is out.
type Stanced struct {
	Who      int
	Fighting bool
}

// Blow says that another player starts a blow.
type Blow struct {
	Who   int
	Skill int // as in Strike
}

// The kinds of thing.
const (
	Dummy = 1 // a target to practise on: it takes blows and is whole again
)

// Thing says that something that is not a player is in the world, where
// it is and how it is. It is sent when the thing is first seen, and again
// when it changes other than by a blow.
type Thing struct {
	ID     int // from 1; not a player's number
	Kind   int
	Pos    [3]float64 // its feet
	Yaw    float64
	Health int
	Most   int // its health when whole
}

// Hurt says that a blow landed on a thing.
type Hurt struct {
	ID     int // the thing
	By     int // the player whose blow it was
	Harm   int // the health it took
	Health int // the thing's health after it
}

// Entered says that the player is now in another world of the server.
// Everything the game knew of the world it was in is over: the chunks, the
// other players and the things. What follows is the new world's chunks,
// then the players and the things that are there. Until a game has heard
// Entered, the server still takes what it says as said in the old world,
// so a game that has asked to travel says nothing more until it hears.
type Entered struct {
	World  int        // Land or Grounds
	At     [3]float64 // where the player's feet are
	Yaw    float64
	Chunks int // how many Chunk events follow
}

func (Entered) event() {}
func (Welcome) event() {}
func (Chunk) event()   {}
func (Player) event()  {}
func (Gone) event()    {}
func (Stanced) event() {}
func (Blow) event()    {}
func (Thing) event()   {}
func (Hurt) event()    {}
