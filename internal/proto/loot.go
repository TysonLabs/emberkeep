package proto

import "github.com/TysonLabs/emberkeep/internal/loot"

// Loot on the ground (#604, "Loot on the ground" in docs/architecture.md).
// A piece on the ground is one keeper's: the server tells nobody else of it,
// and nobody else can take it.

// LootDropped tells a keeper what dropped for them, thrown up from one place.
type LootDropped struct {
	From  [3]float64 // where the pieces pop up
	Drops []LootDrop
}

// MaxDrops is the most pieces in a LootDropped.
const MaxDrops = 16

// LootDrop is one piece of a LootDropped.
type LootDrop struct {
	ID   int // the server's number for it: TakeLoot names it
	Item loot.Item
	To   [3]float64 // where it lies in the end
	At   float64    // when it pops up, on the server's clock
	Seed uint32     // the small differences of its flight (package lootdrop)
}

// TakeLoot asks to pick a piece up. The server checks that it is still there,
// that it is the asker's and that they are near. The answer is a LootNote.
type TakeLoot struct{ ID int }

// LootNote tells a keeper what became of a piece on the ground. After LootTaken
// and LootKept a Found and a Gear follow.
type LootNote struct {
	Note int
	ID   int
}

// LootNote's notes. Add new ones at the end.
const (
	LootTaken = iota // they picked it up
	LootKept         // they left it lying: it is in their pack now
	LootFull         // the pack is full: it still lies there
	LootFar          // they are not near it: it still lies there
	LootNone         // there is no such piece of theirs
	// LootNotes is how many there are.
	LootNotes
)

func (TakeLoot) request()  {}
func (LootDropped) event() {}
func (LootNote) event()    {}
