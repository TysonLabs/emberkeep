package proto

import (
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The messages of the combat epic (protocol 29, #476): what the Twists and
// the new weapons need of the shared skill code (#480), the mixes (#484),
// the Echoes (#486), the Codex (#483) and the Old Keeper (#485); and what
// only a sound needs. A field that names a player is Who, and one that
// names a creature is Thing: the other is 0.

// Triangle is a ground form as Circle and the others are, of the three
// points of a Spot: Join the Stars. No creature's WindUp has it.
const Triangle = 4

// Hold says that the player holds a button down, or lets it go: the bow's
// string from the first moment it is drawn, or a skill that is held.
type Hold struct {
	Skill int // as in Strike
	On    bool
}

// Holding says that a player holds a skill's button since At, or let go.
type Holding struct {
	Who, Skill int
	On         bool
	At         float64
}

// SpotMoved says where a Spot that travels is now, for one whose way is not
// told by its Vel and Follow: it drifts after an enemy, it crawled against
// a wall, or the player it went with is down or gone. It ends the Vel, the
// Follow and the Chase of the Spot.
type SpotMoved struct {
	ID   int
	Pos  [3]float64
	Yaw  float64
	Time float64
}

// Why a Spot ended.
const (
	SpotOver  = 0 // its time was up
	SpotUsed  = 1 // a mix used it up
	SpotBurst = 2 // it burst, in a circle of Radius
)

// SpotEnded says that a Spot ended before its Until, or burst as it did.
type SpotEnded struct {
	ID     int
	Why    int
	Radius float64
	At     float64
}

// How a Shot turned.
const (
	ShotReturns = 0 // it flies back to who threw it
	ShotHops    = 1 // to the next enemy, from Thing
	ShotBounces = 2 // off a wall or the ground
	ShotBack    = 3 // a shield, a bell or a pinwheel turned it back
	ShotSticks  = 4 // it stays in Thing, or in the ground
	ShotCaught  = 5 // who threw it has it again
)

// ShotTurned says that a Shot goes on another way, from Pos at At: as a new
// Shot with the same ID. It comes in place of a ShotEnded. One that returns
// flies at Speed to where its thrower is now, through everything, until a
// ShotTurned with ShotCaught. One that sticks stays in Thing, or at Pos,
// until it is called home (ShotReturns) or a ShotEnded says it is gone. Only
// ID, How, Thing, Pos and At mean something for ShotSticks and ShotCaught.
type ShotTurned struct {
	ID, How int
	Thing   int // what it hopped from or sticks in, 0 for none
	Pos     [3]float64
	Dir     [3]float64
	Speed   float64
	Range   float64
	At      float64
}

// LobStopped says that a creature's lobbed seed (WindUp.Lob) was stopped in
// the air at Pos: its attack lands nothing. With Back it flies back to the
// creature, as a Shot of its own. Ground is the middle of the ground it was
// thrown at, as the At of its WindUp: the others of the same attack still
// land. With the last of them stopped a Cancelled comes too.
type LobStopped struct {
	Thing, By int
	Back      bool
	Pos       [3]float64
	At        float64
	Ground    [3]float64
}

// The states of Status.
const (
	StatusSlow     = 0 // it walks slower: of a keeper, at Amount of their speed (#578)
	StatusHeld     = 1 // it cannot walk
	StatusAsleep   = 2
	StatusDrowsy   = 3
	StatusWander   = 4 // it walks about and forgets whom it was after
	StatusNoThrow  = 5 // it cannot throw
	StatusFloating = 6
	StatusOpen     = 7 // it takes more harm
	StatusHidden   = 8 // of a keeper: creatures do not see them
	StatusHaste    = 9 // of a keeper: they walk faster
	StatusSafe     = 10
	StatusKeeps    = 11 // of a keeper: Amount caught shots go with their next basic attack; Until is always 0, and Amount 0 is none
	// The states of protocol 36.
	StatusStaggered = 12 // of a creature: its guard is broken, and it does nothing (#639)
	StatusCounter   = 13 // of a keeper: their next blow is a CritCounter (#635)
	// The Acorn Slinger's moods. A game plays a clip of his for each.
	StatusGloats = 14 // he hit someone, and shakes his tail at them
	StatusEmpty  = 15 // he pats his satchel: no acorns
	StatusPanics = 16 // he runs away
	StatusDigs   = 17 // he digs for acorns
	StatusPuffed = 18 // he has run too much, and pants
	StatusDazed  = 19 // his own acorn hit him, and he sits
	StatusSpots  = 20 // he has just seen a keeper: he freezes, then squeals to wake his pack
	StatusBoasts = 21 // the same of one who got away before: he shows his bandage and shakes his fist
	// StatusGrudge is no mood: he got away before, and wears his bandage.
	// Amount is 1, and Until is always 0.
	StatusGrudge = 22
	// The states of protocol 37 (#670).
	//
	// StatusAlert is of a creature that has just seen a keeper: it stands for
	// the beat before it attacks. Amount is 1 for the one of its pack that
	// barks, and 0 for the others and for who comes later. The slinger keeps his own, StatusSpots.
	StatusAlert   = 23
	StatusEvading = 24 // of a creature: it gave up, and nothing hurts it until it is home and whole
	StatusDrinks  = 25 // of a keeper: they drank a potion, and its slow part heals until Until
	// StatusRoar is of a boss at half its health, once a fight (#635): it
	// roars until Until, attacks nobody, and fights another way after that.
	StatusRoar = 26
	Statuses   = 27
)

// Status says that a keeper or a creature is in a state until Until, or
// with Until 0 no longer. A later one of the same tells its new end. The
// states of Pinned, Guarded and Warded keep their own messages.
type Status struct {
	Who, Thing int
	What       int
	By         int     // the player whose skill it is
	Amount     float64 // how much: a speed's factor; 0 where there is none
	Until      float64
	At         float64 // when it was told
}

// How a Shoved moves.
const (
	ShovePush = 0
	ShovePull = 1
	ShoveToss = 2 // up by Rise, and down again
	ShoveLift = 3 // up by Rise, and stays while what lifts it does
)

// Shoved says that a keeper or a creature is moved by a skill: along the
// ground to To, and up by Rise at the middle, from From until Until.
type Shoved struct {
	Who, Thing  int
	How         int
	To          [3]float64
	Rise        float64
	From, Until float64
}

// What a Laid is.
const (
	LaidWall    = 0 // solid: Little Wall, Low Wall, the Old Keeper's shield
	LaidPillar  = 1 // solid: Up You Go
	LaidPickup  = 2 // a friend takes it with Touch: a cup, a boot
	LaidTrap    = 3 // it waits for a creature
	LaidStandIn = 4 // creatures go after it: a scarecrow; with Who 0 a straw keeper of the training grounds, which does its Skill at a Touch (#484)
	LaidPlant   = 5
)

// Laid says that a skill put a short-lived thing in the world. It is never
// saved with the land, and no block is changed.
type Laid struct {
	ID          int
	Who         int
	What        int
	Type        progress.Type
	Skill       int
	Twist       int        // as in Spot
	Pos         [3]float64 // the middle of its ground
	Yaw         float64
	Size        [3]float64 // wide (across Yaw), high and deep (along it), in blocks; a pillar's width is across its circle
	Count       int        // how many Touches are left, 0 for any
	From, Until float64
}

// LaidGone says that a Laid is gone at At, before its Until: used up by
// keeper By, set off, broken or put away.
type LaidGone struct {
	ID, By int
	At     float64
}

// Touch asks to take or use a Laid within reach.
type Touch struct{ ID int }

func (Hold) request()  {}
func (Touch) request() {}

func (Holding) event()    {}
func (SpotMoved) event()  {}
func (SpotEnded) event()  {}
func (ShotTurned) event() {}
func (LobStopped) event() {}
func (Status) event()     {}
func (Shoved) event()     {}
func (Laid) event()       {}
func (LaidGone) event()   {}

// CodexMet says that the player met what a Codex entry is about: what the
// game itself sees, a weapon held or a place entered (#483). The server
// keeps it, but for the entries it finds itself: the mixes and the Echoes.
type CodexMet struct{ Entry string }

// Codex tells a keeper what of the Codex they have found: when they join.
// After that a CodexNote tells each change.
type Codex struct{ Known codex.Known }

// Firsts tells who in this world found each mix and Echo first: when a
// keeper joins, and to all when there is a new one.
type Firsts struct{ Firsts codex.Firsts }

// The notes of CodexNote.
const (
	CodexFound = 0 // Entry is found
	CodexHalf  = 1 // a skill of a mix is seen: Entry is the skill, as in codex.Known.Half
	CodexTry   = 2 // Leaves is the best try at an Echo now
	CodexLeaf  = 3 // Leaves of an Echo's leaves are lit in this fight; 0 as they go out
)

// CodexNote tells a keeper something of a Codex entry.
type CodexNote struct {
	What   int
	Entry  string
	Leaves int
	First  bool // CodexFound: they are the first in this world
	At     float64
}

// Mixed says that keeper Who put a skill through With's (Who for their own)
// at Pos, and the mix Mix came of it. What it does comes in its own
// messages: a Spot, a Shot, a Hurt.
type Mixed struct {
	Mix       string
	Who, With int
	Pos       [3]float64
	At        float64
}

// Emote asks to do an Echo the keeper has learned, or with With to join in
// with a friend's, learned or not. "" stops it.
type Emote struct {
	Echo string
	With int
}

// Emoted says that a player does an Echo from At, with With and whoever
// joined them (0 for alone), or with "" that they stopped.
type Emoted struct {
	Who  int
	Echo string
	With int
	At   float64
}

// Lantern tells the party how full its lantern is, from 0 to 1 (#485). It
// says nothing of who filled it.
type Lantern struct {
	Full float64
	At   float64
}

// HoldKey says that the player holds the lantern's key, or lets it go.
type HoldKey struct{ On bool }

// KeyHeld says that a keeper holds the key since At, or let go. While the
// party waits for its friends, From and Until are the time they have; both
// are 0 when he comes without waiting.
type KeyHeld struct {
	Who         int
	On          bool
	From, Until float64
	At          float64
}

// The phases of OldKeeper.
const (
	OldKeeperComes  = 0 // his parts fly together
	OldKeeperStands = 1
	OldKeeperMove   = 2 // his great move, or a part's own: it hits at Until
	OldKeeperStays  = 3 // his shield and lantern are up
	OldKeeperLeaves = 4 // the nod and the goodbye
	OldKeeperGone   = 5
)

// OldKeeper tells the party about their giant.
type OldKeeper struct {
	Phase int
	// Parts is how many keepers built each part, in progress.Family order;
	// a part of 0 is faint. Alone, one keeper's part comes by itself.
	Parts [progress.Families]int
	Alone bool
	Low   bool // under a low ceiling only his arms and lantern come
	Pos   [3]float64
	Yaw   float64
	// Aim is the middle of the great move's circle, of Radius.
	Aim         [3]float64
	Radius      float64
	From, Until float64
}

func (CodexMet) request() {}
func (Emote) request()    {}
func (HoldKey) request()  {}

func (Codex) event()     {}
func (Firsts) event()    {}
func (CodexNote) event() {}
func (Mixed) event()     {}
func (Emoted) event()    {}
func (Lantern) event()   {}
func (KeyHeld) event()   {}
func (OldKeeper) event() {}

// What a keeper's body does. It is for the others' sounds (../audio's plan),
// and the server takes two of them for more: a quest's jumps, and the
// untouchable middle of a dodge roll (#635).

// The motions of Motion.
const (
	MotionJump = 0
	MotionLand = 1
	MotionRoll = 2
	Motions    = 3
)

// Motion says that the player jumped, landed or started a dodge roll. Roll
// is another word: that a blow is given up for it.
type Motion struct {
	What  int
	Force float64 // how hard a landing was, 0 to 1
}

// Motioned says that another player jumped, landed or rolled at Pos.
type Motioned struct {
	Who   int
	What  int
	Force float64
	Pos   [3]float64
	At    float64
}

// What a Built is.
const (
	BuiltPlace = 0 // blocks or a fitting placed
	BuiltBreak = 1 // blocks broken or a fitting taken
	BuiltPaint = 2
	BuiltStamp = 3 // a blueprint, or a box of the workshop
)

// Built says that another player built since the last Tick, last at Pos:
// Count blocks or edits of pieces. Block is what was placed, painted with or
// broken last, world.Air for a fitting or a stamp. The changes themselves
// come in Chunks and Cells.
type Built struct {
	Who   int
	What  int
	Block world.BlockID
	Count int
	Pos   [3]float64
}

func (Motion) request() {}

func (Motioned) event() {}
func (Built) event()    {}

// What a Shot ended on.
const (
	HitNothing = 0 // its range
	HitBlock   = 1 // Block
	HitThing   = 2 // creature Thing
	HitKeeper  = 3 // keeper Thing: a shot that mends
)

// What a Hurt came of.
const (
	CauseBlow   = 0
	CauseShot   = 1
	CauseSpot   = 2 // ground that harms
	CauseBurn   = 3 // a burn that goes on after the hit
	CauseThorns = 4 // a shield, a ward or a keepsake that harms who touches it
	CauseSpark  = 5 // the perk Warm Spark (#604)
)

// PerkSpark says that the perk Warm Spark of the keeper Who throws a spark from
// one creature to another, at a moment; it lands at Lands. A Hurt of CauseSpark
// says what it does.
type PerkSpark struct {
	Who, From, To int
	At, Lands     float64
}

func (PerkSpark) event() {}
