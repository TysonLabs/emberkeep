package proto

import (
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The messages of protocol 36: the held block and the parry, duels, Heroic
// bosses and best times (#635), waystones (#633), pings and the arrival
// (#609), and doors (#637). The block, the parry, duels, Heroic bosses, best
// times, waystones and pings are built. Until its feature is built a server
// does nothing with another request here, and sends none of its events.
//
// As in every request, only the form of what is asked was checked when it
// was read (package wire). The server checks the rest: a player who is not
// there, an Act there is none of, a place that is not finite.

// Block says that the player raises their guard, or lowers it. Guarded says
// what comes of it.
type Block struct{ On bool }

// Parried says that keeper Who's block met a blow of creature Thing just as
// it landed.
type Parried struct {
	Who, Thing int
	At         float64
}

// How a blow was a critical one, in Hurt.Crit.
const (
	CritNone    = 0
	CritJump    = 1 // it landed as its keeper fell from a jump
	CritCounter = 2 // it was the first after a parry
)

// What a DuelAct does.
const (
	DuelAsk     = 0 // challenge Who, with Size and EqualGear
	DuelAccept  = 1 // take Who's challenge
	DuelDecline = 2 // refuse it
	DuelLeave   = 3 // take back a challenge, or give up
	DuelRematch = 4
	DuelActs    = 5
)

// DuelAct asks for a duel in the sparring ring, or answers for one.
type DuelAct struct {
	Act       int
	Who       int // the other player
	Size      int // keepers on a side, 1 or 2
	EqualGear bool
}

// The phases of a Duel.
const (
	DuelCounting = 0 // 3, 2, 1, until Until
	DuelFighting = 1
	DuelOver     = 2
	DuelPhases   = 3
	// DuelAsked is a challenge that waits for the answers of those in Teams,
	// until Until. Only they hear of it. Teams[0][0] asked.
	DuelAsked = 3
)

// Duel says how a duel is, when it changes. A DuelOver with Until 0 is its
// last word: the ring is free, or the challenge is off. With an Until the ring
// waits so long for a DuelRematch of each of them. Only keepers in Teams of the
// same duel can hurt each other, while it is DuelFighting.
type Duel struct {
	Run, Phase  int
	Teams       [2][2]int // players; 0 for a place nobody has
	EqualGear   bool
	Score       [2]int // duels each side won since the first of its rematches
	From, Until float64
}

// MaxDuelScores is the most keepers DuelScores holds: as many as a world has.
const MaxDuelScores = 18

// DuelScores is the board beside the ring. It is forgotten when the server
// stops.
type DuelScores struct{ Scores []DuelScore }

// DuelScore is one keeper's line of DuelScores.
type DuelScore struct{ Who, Wins, Streak int }

// HeroicAct asks to turn a boss's Heroic challenge on or off, at its banner.
type HeroicAct struct {
	Boss string // its id
	On   bool
}

// Heroic says that keeper Who turned a boss's Heroic challenge on or off.
type Heroic struct {
	Boss string
	On   bool
	Who  int
	From float64
}

// BestTimes gives the world's best times against the bosses, all of them.
type BestTimes struct{ Bests feats.Bests }

// Warp asks to travel at once: to the lit waystone of a zone, by the zone's
// id; or with Who, to that player of the same party. With neither it is to
// the waystone at home. Up moves who travels.
type Warp struct {
	Waystone string
	Who      int
}

// Why a Warp was not done, in WarpNote.
const (
	WarpUnlit   = 0 // that waystone is not lit
	WarpDanger  = 1 // in a fight, or in danger
	WarpNobody  = 2 // Who is not here, or not of the party
	WarpNoPlace = 3 // there is no safe place there, or from here no way
	WarpNotes   = 4
)

// WarpNote tells a player why their Warp was not done. Waystone and Who are
// the Warp's.
type WarpNote struct {
	Note     int
	Waystone string
	Who      int
}

// Waystones gives every waystone that is lit but the one at home, which
// always is. New is the one that keeper Who lit just now, or "".
type Waystones struct {
	Lit feats.Waystones
	New string
	Who int
}

// What a Ping says.
const (
	PingFollow = 0 // Follow me!
	PingLook   = 1 // Look here!
	PingHeal   = 2 // Need heal!
	Pings      = 3
)

// What the server and the games keep to about signs.
const (
	PingShown = 6.0   // seconds a sign shows
	PingAgain = 3.0   // and until the same keeper may give another
	PingReach = 160.0 // blocks from the keeper that Look here! may be
)

// Ping asks to show the player's party a sign: over the player, or for
// PingLook at the place At.
type Ping struct {
	What int
	At   [3]float64
}

// Pinged shows keeper Who's sign at the place At, until Until.
type Pinged struct {
	Who, What int
	At        [3]float64
	Until     float64
}

// What an ArrivalAct does.
const (
	ArrivalSkip  = 0 // skip the flyover
	ArrivalTake  = 1 // take the weapon Type from the rack
	ArrivalLight = 2 // light the hearth
	ArrivalActs  = 3
)

// ArrivalAct is what a new keeper does in their first minutes.
type ArrivalAct struct {
	Act  int
	Type progress.Type
}

// Arrival tells a player how far their first minutes are. Lit says that the
// hearth of the Home Keep is lit. The flyover is from From until Until, and
// both are 0 when there is none.
type Arrival struct {
	Phase       feats.Arrival
	Lit         bool
	From, Until float64
}

// UseFitting asks to open or shut the door Fitting in the block Cell. Open is
// how the player wants it, so two who use it at once do not undo each other.
// Whether Fitting itself is open is not sent, and does not matter. A Cell
// tells of the change.
type UseFitting struct {
	Cell    [3]int
	Fitting world.Fitting
	Open    bool
}

func (Block) request()      {}
func (DuelAct) request()    {}
func (HeroicAct) request()  {}
func (Warp) request()       {}
func (Ping) request()       {}
func (ArrivalAct) request() {}
func (UseFitting) request() {}

func (Parried) event()    {}
func (Duel) event()       {}
func (DuelScores) event() {}
func (Heroic) event()     {}
func (BestTimes) event()  {}
func (Waystones) event()  {}
func (WarpNote) event()   {}
func (Pinged) event()     {}
func (Arrival) event()    {}
