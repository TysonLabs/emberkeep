package proto

// The messages of protocol 37: potions, health orbs and sealed boss arenas
// (#670), with the states StatusAlert, StatusEvading and StatusDrinks. The
// potions, the orbs and StatusDrinks are in use (internal/server/potions.go and
// orbs.go); until its feature is built a server sends none of the rest. docs/architecture.md says who sends each and when, and
// which older messages carry the rest: a held block, regeneration, a boss's
// bar on the land and a boss's chain of blows.
//
// Every time is in server seconds. As in every request, only the form was
// checked when it was read (package wire).

// Drink says that the player drinks a Health Potion. Potions answers it,
// drunk or refused.
type Drink struct{}

// Why a Drink was refused, in Potions.Refused.
const (
	DrinkOK     = 0 // it was not: this tells only how the potions are
	DrinkEmpty  = 1 // no charges
	DrinkFull   = 2 // there is nothing to heal
	DrinkSoon   = 3 // Next is still to come
	DrinkCannot = 4 // not now, as while the keeper is down
	DrinkWhys   = 5
)

// Potions tells a keeper how their own potions are: as they join, when that
// changes, and in answer to every Drink. Nobody else hears of it: they see a
// drink by StatusDrinks.
type Potions struct {
	Charges, Most int
	Next          float64 // when the next Drink is allowed; 0 for now
	// From and Until are when the slow part of the last drink heals. 0, 0 is
	// none, or one that was cut short.
	From, Until float64
	Refused     int // DrinkOK, or why the Drink this answers was refused
}

// Where an Orb came from.
const (
	OrbCreature = 0 // a creature that was defeated
	OrbNotch    = 1 // a boss's health went past a notch of its bar
	OrbSources  = 2
)

// Orb tells a keeper of a Health Orb of their own, at rest at Pos. Each keeper
// is told only of theirs. The server picks it up when its keeper is near:
// there is no request for that. A game draws it from From until Until, unless
// an OrbGone comes first.
type Orb struct {
	ID          int
	Source      int
	Thing       int // the creature it springs from; it may be gone already
	Pos         [3]float64
	From, Until float64
}

// What became of an orb, in OrbGone.
const (
	OrbOver   = 0 // nobody took it
	OrbCharge = 1 // its keeper took it: one more potion charge
	OrbHeal   = 2 // its keeper took it with full charges: some health
	OrbEnds   = 3
)

// OrbGone tells a keeper that an orb of their own is gone. Potions tells the
// charge, and Mended the health.
type OrbGone struct {
	ID, Why int
	At      float64
}

// Arena says that a boss's arena is sealed, or how it is now. It is a circle of
// Radius round At, or, with Radius 0, a box that reaches Half (x and z) to each
// side of At. While it is sealed a keeper in Inside does not walk out of it,
// and no other keeper walks in: a game stops its own body at the edge as the
// server does. The whole of it is told again when it changes. It is sealed
// from From; an Until that is not 0 is when it opens, and is its last word. There
// is a seal only while a fight goes on.
type Arena struct {
	Boss        int // the thing, and what tells one arena from another
	At          [3]float64
	Radius      float64
	Half        [2]float64
	From, Until float64
	Inside      []int // the keepers in the fight, at most MaxKeepers
}

func (Drink) request() {}

func (Potions) event() {}
func (Orb) event()     {}
func (OrbGone) event() {}
func (Arena) event()   {}
