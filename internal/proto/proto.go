// Package proto is what a client and a server say to each other. A client
// sends requests: what its player wants to do. A server sends events: what
// is now true of the world. A client never says what the result of a
// request is; the server works that out and tells everyone.
//
// These are the messages as Go values. A program that holds both the client
// and the server passes them as they are. Package wire is their form as
// bytes, for a network.
package proto

import (
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/myblock"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// Version is the version of these messages. A client and a server must
// have the same one. Version 5 (#204, #203, #202) added Seed to Strike and
// Blow, Carved and Healed, and Roll and BlowCancelled. Version 6 (#235)
// added Combo to Strike and Blow, and Aim to Moved and Player. Version 7
// (#243) added the finisher as combo step 2, and At to Strike and Blow.
// Version 8 added PlacePiece and BreakPiece, the Tiny brush, the
// Workshop world, and blueprints: SaveBlueprint, LoadBlueprint, Stamp and
// Blueprint. Version 9 added Size to PlacePiece and BreakPiece (the 1/4
// and 1/2 brushes), brushes up to 8 blocks, and travel to the training
// grounds and the workshop from anywhere. Version 10 (#296) added
// DeleteBlueprint: saving an empty workshop no longer empties a slot, and
// EditStep, Undo and Redo for the workshop, RenameBlueprint and
// DuplicateBlueprint, ClearRoom, MirrorRoom, FillBox, ReplaceBox and
// CopyBox, Stamp's build.Clipboard slot, and 100 blueprint slots instead
// of 8. It also has 16-bit blocks, each player's own blocks (#297):
// PaintBlock, ForgetBlock and MyBlock. Version 11 (#311) added each
// player's build bar: SetBar and Bar. Version 12 (#322) added each
// keeper's Season 1 progress: Progress, PickPerk and PickMastery; and the
// starter weapon families (#321): SetWeapon, Wielded, Point on Strike and
// Blow, Family on Blow, Weapon on Player, Shot, ShotEnded, Spot and
// Mended; and each keeper's gear (#323): Gear, Found, Equip, Craft,
// UpgradePiece, Forge, BreakDown and Gild; and dungeon runs (#324): the
// Dungeon world, DungeonAct, DungeonState, DungeonNote, DungeonHaul, Deeds
// and Prop; and parties (#326): PartyAct, Party, Revive, and Winds, Who and
// Name on DungeonState and DungeonNote. Version 13 (#340) added Weak to
// Hurt: the blow landed while the end boss glowed, and did double harm;
// and Draw to Strike (#341): how long the Bow's arrow was drawn, and
// Patch to Spot. Version 14 (#368) is the world 512 blocks tall, with the
// land lifted: a client and a server of another height do not agree on
// where anything is. Version 15 (#367) added Level to
// Thing: each enemy's level. Version 16 (#367 part 4) added For and At to
// Progress, what gave the XP and where; form 2 of the gear record
// (EndBossDry) in Gear; and form 3 of the deeds record (the day's
// clears) in Deeds. The same version (#371, unreleased with it) added
// PickLoadout and each family's loadout in Progress's Character (record
// form 2), and the server refuses a Strike of a skill that is not
// unlocked or not on the fighting bar; and Length, Width and Yaw to Spot,
// for a strip. Version 17 (#368) is the world 56 chunks across with
// hexagons of 1.25 acres and a Heart of 37 of them: players' plots are in
// ring 4, so a client and a server of another layout do not agree on
// whose land is where. Version 18 (#371 S3) added Guarded and Warded: a
// keeper's raised shield and ward.
// Version 19 (#388) has flowing water: the block types world.Flow1 to
// world.Falling, in chunks, which an older game does not know.
// Version 20 (#400) added Clock: the time of day on the land, which the
// server owns.
// Version 21 (#371 S5) added Skill to Shot, the skill's place in the
// weapon, so every game draws each skill's own shot; and Pinned: an enemy
// a Snare Arrow holds.
// Version 22 (#423) sends chunks in chunk form 3 (world.AppendChunk): each
// chunk's runs in whichever order takes the fewest, which an older game
// cannot read.
// Version 23 (#420) has the Keep's own blocks (world.KeepStone to
// world.Flagstone), in chunks, which an older game does not know.
// Version 24 (#429) sends busy chunks packed, in chunk form 4
// (world.AppendChunk), and has the Hearthyard's and the Keep's insides'
// blocks (world.Plaster to world.StainedGlass), which an older game
// cannot read.
// Version 25 (#443) added WardState: the Keep's ward a keeper stands in,
// whose monsters they fight on the land.
// Version 26 (#444) has the Keep's secrets: UseSecret, Secrets and
// SecretNote, XPSecret, and the secrets' blocks (world.CrackedStone to
// world.GoldLock), which an older game does not know.
// Version 27 (#451) has the Keep's loot and bounties: OpenChest,
// BountyAct, KeepChests, KeepLedger, KeepNote and XPBounty.
// Version 28 (#459 part 5) is building in fine detail: PlaceFitting,
// TakeFitting, Paint, Cell and BarFitting; chunk forms 5 and 6, with blocks
// of several types and fittings (world.AppendChunk), which an older game
// cannot read; Undo and Redo on the land; Mirror on Stamp; and StepAside.
// Version 29 (#461) is every change of 2.2 at once. It has the quests
// (quests.go); the picks of the Twists, the keepsakes and the made looks
// (PickTwist, Outfit, UseCharm and the looks' messages); the shared skill
// code's, the Codex's, the Echoes' and the Old Keeper's messages
// (fight.go); Motion and Built, for sounds; more on Strike, Blow, Shot,
// ShotEnded, Spot, Hurt and DungeonNote; Weapon on Craft and Forge; form 3
// of the progress record (types unlocked, no weapon in hand, Twists) and
// of the gear record (weapon types, keepsakes).
//
// Version 30 (#469, #470) is every change of 2.4 at once: all sixteen weapon
// types in the progress record; form 2 of the journal (Entry.Did); more on
// PropAct, QuestNote and QuestProp; and TalkAnswered and QuestTold.
//
// Version 31 (#472, #473) is every change of 2.5 at once: form 3 of the journal
// (Entry.At), Look on QuestProp, Size on CastAt, and UseLasting.
//
// Version 32 (#505) aims shots in all three dimensions: Target on Strike, the
// place under the reticle, and Rise on Moved.
//
// Version 33 (#567) has the Bubbling Bog: its blocks (world.Peat to
// world.LilyPad) in chunks and its creatures on the land, which an older game
// does not know; and Zones on Welcome, which says where this world has it.
//
// Version 34 (#549) has the land's layout and the Home Keep's stage on Welcome,
// and KeepStage, for a stage that comes while players are there.
//
// Version 35 (#604) is Loot & Gear. The gear record in Gear is its form 4, with
// ten slots, tiers, five rarities, perks, signature pieces, the zones' materials
// and armour stands; the pieces in Found and DungeonHaul have the same. Slot in
// Craft and Forge is a loot.Slot, and Craft has Tier and Rarity. Outfit has
// Gear, what each slot shows, and Lantern, a perk that others see. Hurt has
// CauseSpark, and PerkSpark is new, for the perk Warm Spark. New too are LootDropped, TakeLoot and LootNote, for
// loot on the ground; TakeOff, with ActTakeOff; and StandAct and Stand, with
// ActStand and StandsFull, for the Armour Stand, a new fitting.
//
// In these messages a field Family of type progress.Type is the weapon's
// type: the first four types were called families until version 29, and the
// field kept its name. New messages call it Type.
//
// Version 36 is the shared base of #633, #635, #637, #639 and #609: the messages
// of feats.go, Crit on Hurt, Keeper on PlayerHurt, StatusStaggered and
// StatusCounter; and a fitting in a chunk or a Cell may be an open door
// (world.Fitting.Open), which an older game cannot read. A BarSlot and a Stamp
// may name the Keep's free pieces, and a BarSlot the blocks of #637.
//
// Version 37 is the shared base of #670 and of the boss fights of #639 and #635:
// the messages of survive.go, and StatusAlert, StatusEvading and StatusDrinks.
const Version = 37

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

// PlacePiece asks to add small cubes, an eighth of a block on each side,
// of a block type (protocol 8): the brushes under a block. Cell is the
// block they are in, and Sub a place in that block's grid, each 0 to
// world.Parts-1. Size (protocol 9) is how many small cubes on each side: 1,
// 2 or 4, a cube lined up on the grid of that size that holds Sub.
type PlacePiece struct {
	Cell, Sub [3]int
	Size      int
	Block     world.BlockID
}

// BreakPiece asks to take small cubes away (protocol 8). Cell, Sub and
// Size are as for PlacePiece.
type BreakPiece struct {
	Cell, Sub [3]int
	Size      int
}

// PlaceFitting asks to put a fitting, a small thing such as a lantern or a
// sign, in the block Cell (protocol 28). build.CanPlaceFitting has the
// rules. A door is placed shut, whatever its Open says, which is not sent.
type PlaceFitting struct {
	Cell    [3]int
	Fitting world.Fitting
}

// TakeFitting asks to take that very fitting out of the block Cell
// (protocol 28), open or shut: its Open is not sent.
type TakeFitting struct {
	Cell    [3]int
	Fitting world.Fitting
}

// Paint asks to make the small cubes that are there of block type Block,
// and to keep the shape (protocol 28). Size is one of build.Brushes, in
// small cubes. A brush under a block is lined up as for PlacePiece; for one
// of whole blocks Cell is the lowest corner of the cube of blocks and Sub
// is 0 (build.PaintIf).
type Paint struct {
	Cell, Sub [3]int
	Size      int
	Block     world.BlockID
}

// SaveBlueprint asks to keep what is built in the player's workshop as
// the blueprint in Slot, 0 to build.Slots-1, named Name, in place of the
// one there (protocol 8). A name is as a player's name is (MaxName). It
// is asked in the workshop only. An empty workshop saves nothing
// (protocol 10): DeleteBlueprint empties a slot.
type SaveBlueprint struct {
	Slot int
	Name string
}

// PaintBlock asks to keep Block as the player's own block in Slot, 0 to
// world.CustomSlots-1, in place of the one there (#297). It may be asked
// from any world. The block's name is as a player's name is (MaxName),
// and its picture must pass myblock.Block.Check.
type PaintBlock struct {
	Slot  int
	Block myblock.Block
}

// ForgetBlock asks to empty the player's own block slot Slot (#297).
// Blocks of it already placed stay, and look like an unpainted block.
type ForgetBlock struct {
	Slot int
}

// BarSlots is how many slots a player's build bar has (#311): keys 1 to 8.
const BarSlots = 8

// BarKind says what a build bar slot holds (protocol 11).
type BarKind int

const (
	BarEmpty     BarKind = iota // nothing
	BarBlock                    // a built-in block: Index is its place in build.Palette
	BarMyBlock                  // one of the player's own blocks: Index is its slot, 0 to world.CustomSlots-1
	BarBlueprint                // one of the player's blueprints: Index is its slot, 0 to build.Slots-1; or a free piece of the Keep, by its number from keep.FreeSlot (#637)
	BarFitting                  // a fitting: Index is its world.FittingID (protocol 28)
)

// BarSlot is what one slot of a player's build bar holds. An empty slot
// is the zero BarSlot.
type BarSlot struct {
	Kind  BarKind
	Index int
}

// DefaultBar is a new player's build bar: the 8 built-in blocks, in the
// order of build.Palette.
func DefaultBar() [BarSlots]BarSlot {
	var bar [BarSlots]BarSlot
	for i := range bar {
		bar[i] = BarSlot{Kind: BarBlock, Index: i}
	}
	return bar
}

// SetBar asks to keep Slots as the player's build bar (protocol 11). It
// may be asked from any world. A request with a slot that is not one
// (an unknown kind, or an index out of range) changes nothing. A slot
// that names an empty blueprint or own block slot is kept empty. Seq is
// the game's count of SetBars it has sent since it joined, from 1: when
// the server keeps something other than Slots, it answers with a Bar of
// the same Seq.
type SetBar struct {
	Seq   int
	Slots [BarSlots]BarSlot
}

// LoadBlueprint asks to put the blueprint in Slot back in the player's
// workshop, in place of what is built there, to change it (protocol 8).
// It is asked in the workshop only, and refused while a solid block of it
// would be in the player's body.
type LoadBlueprint struct {
	Slot int
}

// DeleteBlueprint asks to empty the player's blueprint slot Slot
// (protocol 10). It may be asked from any world: a slot is the player's
// own.
type DeleteBlueprint struct {
	Slot int
}

// RenameBlueprint asks to give the player's blueprint in Slot the name
// Name, as SaveBlueprint names it (protocol 10). It may be asked from any
// world. The answer is a Blueprint for the slot.
type RenameBlueprint struct {
	Slot int
	Name string
}

// DuplicateBlueprint asks to copy the player's blueprint in Slot into
// their first empty slot, under the same name (protocol 10). It may be
// asked from any world. The answer is a Blueprint for the new slot; with
// no empty slot nothing is done.
type DuplicateBlueprint struct {
	Slot int
}

// ClearRoom asks to empty the room to build of the player's workshop
// (protocol 10). It is one step to undo, and asked in the workshop only.
type ClearRoom struct{}

// MirrorRoom asks to mirror what is built in the player's workshop across
// the room's middle, on Axis 0 (x) or 2 (z) (protocol 10). It is one step
// to undo, and asked in the workshop only.
type MirrorRoom struct {
	Axis int
}

// FillBox asks to fill the empty cells of a box in the player's workshop
// with Block (protocol 10): Lo is the box's lowest corner and Hi the one
// just past it. The part outside the room is left out. One step to undo.
type FillBox struct {
	Lo, Hi [3]int
	Block  world.BlockID
}

// ReplaceBox asks to make every block of type From in a box of the
// player's workshop a block of type To (protocol 10). One step to undo.
type ReplaceBox struct {
	Lo, Hi   [3]int
	From, To world.BlockID
}

// CopyBox asks to keep what is in a box of the player's workshop as the
// player's copy (protocol 10), to paste with Stamp{Slot: build.Clipboard}.
// The copy lasts while the player is connected.
type CopyBox struct {
	Lo, Hi [3]int
}

// EditStep says that the player's next edit begins a new step to undo, in
// their workshop (protocol 10) or on their land (protocol 28): a game sends it when a button is pressed,
// not while it repeats, so one press or one held drag is one step.
type EditStep struct{}

// Undo asks to put the player's workshop back as it was before their last
// step there (protocol 10), or, on the land, their own land (protocol 28).
// It is refused, with StepAside, while something solid would come back where
// a body is. On the land a block that changed since the step is left alone.
type Undo struct{}

// Redo asks to do again the step that Undo took back (protocol 10). A new
// step forgets what could be done again.
type Redo struct{}

// Stamp asks to place a copy of the player's blueprint in Slot, or of the
// Keep's free piece with that number (keep.Free, #637), at At,
// turned Turn quarter turns about the vertical (protocol 8), and flipped
// west to east before that with Mirror (protocol 28): see build.Copy. It
// fills only the empty cells the player may change, as Place does
// (build.StampPlan).
type Stamp struct {
	Slot   int
	At     [3]int
	Turn   int
	Mirror bool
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
	// Aim is the way the player aims, in radians (protocol 6, #235): where
	// the upper body turns in fighting mode. Until the aim step of #235 it
	// is the way the body faces.
	Aim float64
	// Rise is how far up they aim (down below 0), in radians from the
	// middle of the body to the place under the reticle, at most straight
	// up or straight down (protocol 32, #505). It is for a shot that
	// leaves long after its Strike: the end of a held skill.
	Rise float64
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
	// Skill is the place of the skill in the weapon: 0 is the basic
	// attack, and the skills are from 1 in weapons.json's order. The
	// server refuses a skill that is not unlocked or not on the keeper's
	// fighting bar (protocol 14, #371).
	Skill int
	// Combo is the basic attack's step in the one-button combo (protocol
	// 6, #235; 7, #243): 0 slash down, 1 slash up, 2 the shield finisher.
	// Slash up has slash down's harm, reach and shape; the finisher has
	// its own (fluidity.json). A skill's blow is always 0.
	Combo int
	// At is where the combo's clock is as the step starts, in ms from the
	// start of the combo (protocol 7, #243): the combo is one motion, and
	// a step starts at its moment in it or later. The server lands the hit
	// at the step's moment in the combo, counted from At. A skill's blow
	// and slash down are 0.
	At  int
	Yaw float64 // the way the blow faces, in radians: the aim's way (#235), the body's facing when not aiming
	// Seed scatters what the blow throws up: the pieces of the ground,
	// the dust and the sparks. The striker picks it; the server passes it
	// on in Blow, so every game throws the same pieces. It is for the eye
	// only and changes nothing the server decides.
	Seed uint32
	// Point is where a placed skill (a spot, #321) is put: the ground under
	// the reticule, held to the skill's range. Other blows leave it zero.
	// The server holds it to the range again.
	Point [3]float64
	// Draw is how long a drawn shot (the Bow's Arrow, #341) was drawn
	// before it was let go, in ms (protocol 13): the attack button held.
	// The server gives the arrow its power and speed from it
	// (combat.Drawn), and holds it to a full draw. Other blows leave it 0.
	Draw int
	// Press is which press of the skill it is (protocol 29, #480): 0 the
	// first, 1 the second, for a skill that is pressed again.
	Press int
	// Held is how long a held skill was held, in ms.
	Held int
	// Points are the second and third points of a skill put on three
	// (Triangle); Point is the first.
	Points [2][3]float64
	// Target is the place under the reticle (protocol 32, #505): what the
	// line of sight meets, or where it is at the shot's range with nothing
	// in the way. A shot flies from the middle of the body to it, up, down
	// or level. The server refuses a Strike with one that is no number or
	// more than MaxTarget blocks off. All zero is none: the shot flies
	// level, the way Yaw faces.
	Target [3]float64
}

// MaxTarget is the farthest a Strike's Target may be from the feet of who
// strikes, in blocks.
const MaxTarget = 128.0

// SetWeapon asks to hold the starter weapon of a family (protocol 12,
// #321). It is refused while the player fights, is in a Sparring run or
// is in a dungeon. The server answers with a Progress, and tells everyone
// in the player's world a Wielded when it is kept.
type SetWeapon struct {
	Family progress.Type
}

func (SetWeapon) request() {}

// Roll says that the player gives up what they were at for a dodge roll or
// a dash back (protocol 5, #202). That a dodge roll started is Motion. A
// roll cancels the player's blow whose hit has not landed yet: it lands
// nothing, carves nothing, and the server tells the others with
// BlowCancelled. A blow that has landed stays landed. As with Strike, the
// server takes the player's word for when a roll starts.
type Roll struct{}

// The worlds of a server.
const (
	Land    = 0 // the land: everyone's hexagons around the heart
	Grounds = 1 // the training grounds: an arena with a target to practise on
	// Workshop is the player's own workshop (protocol 8): a blank place to
	// build in, with every brush, that only its owner is in. Each player
	// has their own; Travel to Workshop goes to the asker's.
	Workshop = 2
	// Dungeon is a dungeon run (protocol 12, #324): a world of its own,
	// made when the run starts and gone when it ends, that only the
	// keepers in the run are in. A keeper goes there with DungeonAct
	// (DungeonGo), not Travel.
	Dungeon = 3
)

// Travel asks to go to another world of the server. A player goes to the
// training grounds from beside their own hearth, and comes back to where
// they left.
type Travel struct {
	To int // Land, Grounds or Workshop. From a dungeon only Land counts: it leaves the run
}

// The acts of Spar.
const (
	SparStart = 1 // start a run: every player in the training grounds joins it
	SparLeave = 2 // take the player out of the run, with no end screen; the run ends when nobody is left in it
	SparAgain = 3 // start a new run from wave 1, from the end screen, for the players still on it
)

// Spar asks to start, leave or restart the sparring run of the training
// grounds. SparStart counts only from a player in the training grounds whose
// feet are within SparReach blocks of (SparX, SparZ) across the ground, while
// no run goes on. SparLeave counts from a player in a run that goes on, and SparAgain only on
// the end screen (phase SparDone). The server ignores every other Spar, and
// an act it does not know.
type Spar struct {
	Act int // SparStart, SparLeave or SparAgain
}

// The sparring ring in the training grounds: its middle, in blocks, and how
// far from it a player's feet may be, across the ground, for SparStart to
// count. The ring drawn on the sand is smaller, 2.5 blocks in radius, so a
// player who sees their feet inside it is always near enough.
const (
	SparX, SparZ = 96.5, 96.5
	SparReach    = 3.0
)

func (Spar) request()               {}
func (Travel) request()             {}
func (Break) request()              {}
func (Place) request()              {}
func (Chip) request()               {}
func (PlacePiece) request()         {}
func (PlaceFitting) request()       {}
func (TakeFitting) request()        {}
func (Paint) request()              {}
func (SaveBlueprint) request()      {}
func (LoadBlueprint) request()      {}
func (DeleteBlueprint) request()    {}
func (EditStep) request()           {}
func (RenameBlueprint) request()    {}
func (DuplicateBlueprint) request() {}
func (ClearRoom) request()          {}
func (MirrorRoom) request()         {}
func (FillBox) request()            {}
func (ReplaceBox) request()         {}
func (CopyBox) request()            {}
func (PaintBlock) request()         {}
func (ForgetBlock) request()        {}
func (SetBar) request()             {}
func (Undo) request()               {}
func (Redo) request()               {}
func (Stamp) request()              {}
func (BreakPiece) request()         {}
func (Moved) request()              {}
func (Stance) request()             {}
func (Strike) request()             {}
func (Roll) request()               {}

// Event is something a server tells a client.
type Event interface{ event() }

// Welcome is the first event a client gets. It says which player the
// client is, what the land is, and where the player stands.
type Welcome struct {
	You     int    // the player's number, from 1: it owns the hexagon of that number
	Seed    uint32 // the seed of the land
	Players int    // how many hexagons of land there are: one for each player the server has room for
	// Zones is the zones whose land this world was made with, and where
	// (protocol 33): none in a world from before there were any. A game goes
	// by it, and never by its own zones file, which is for worlds made now.
	Zones []zonefile.Placing
	// Layout is the land's layout, and KeepStage how far the Home Keep is
	// rebuilt (protocol 34). A game makes its land from all of these with
	// worldgen.Make, and never from a default of its own.
	Layout    uint8 // the number of a hexgrid.Layout: the tools use this package, and may not know the land
	KeepStage uint8
	At        [3]float64 // where the player's feet are
	// Chunks is how many Chunk events follow at once: the whole world as
	// it is now. A game has the world when it has taken that many.
	Chunks int
}

// KeepStage says that the Home Keep has come to a later stage (protocol 34,
// #549), 1 to worldgen.MaxKeepStage: a game's land is from now on that of the
// Welcome with this stage. It comes to every player who is here, after the
// Chunks that changed, which come only to those on the land: the others get
// the whole land when they come back to it. Only a world with the Home layout
// sends it.
type KeepStage struct {
	Stage uint8
}

// Clock says what time of day it is on the land (protocol 20, #400), so
// every player sees the same hour: Phase is the phase of the day, from 0
// at sunrise to 1 at the next (internal/daytime), and Length how many
// seconds a whole day takes, 0 for a day that stands still. A game runs
// the clock on itself between Clocks. The server sends one when a player
// joins and every ClockEvery seconds after.
type Clock struct {
	Phase  float64
	Length float64
}

// ClockEvery is how often, in seconds, the server sends the time of day
// again, so a game's clock never drifts far from the server's.
const ClockEvery = 30

// Chunk gives the blocks of one chunk, as world.AppendChunk writes them.
// It replaces whatever the client had there.
type Chunk struct {
	At   [3]int // chunk coordinates
	Data []byte
}

// Cell gives one block, with its small cubes and fittings, as
// world.AppendCell writes it (protocol 28). It replaces what the client had
// there. The server sends it in place of the block's whole Chunk for an
// edit of one block. The client works out which chunks to draw again
// (build.PutCell): a changed light may change others.
type Cell struct {
	At   [3]int // the block
	Data []byte
}

// StepAside tells a player that what they asked (undo or redo, or in their
// workshop a blueprint to load or an edit of the whole room) was not done,
// because something solid would be where a body is (protocol 28).
type StepAside struct{}

// Player says where another player is.
type Player struct {
	Who  int
	Name string
	Pos  [3]float64
	Yaw  float64
	Aim  float64 // as in Moved (protocol 6)
	// Weapon is the family of the weapon they hold (protocol 12, #321).
	Weapon progress.Type
}

// Wielded says that a player now holds the weapon of another family
// (protocol 12, #321).
type Wielded struct {
	Who    int
	Family progress.Type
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
	Skill int    // as in Strike
	Combo int    // as in Strike (protocol 6)
	At    int    // as in Strike (protocol 7)
	Seed  uint32 // as in Strike: the striker's
	// Family is the family of the striker's weapon, and Point a placed
	// skill's point, as the server kept it (protocol 12, #321).
	Family progress.Type
	Point  [3]float64
	// Press, Held and Points are as in Strike, as the server kept them
	// (protocol 29).
	Press  int
	Held   int
	Points [2][3]float64
}

// Shot says that an arrow or a bolt flies (protocol 12, #321): from From
// along Dir (a unit vector, after the aim's lean toward an enemy) at Speed
// blocks a second, from the server's time At, at most Range blocks. A game
// moves it itself; ShotEnded says where it stopped. Who threw it, with a
// weapon of Family; Skill is the skill's place in the weapon (0 the basic
// attack, protocol 21, #371 S5), for its look.
type Shot struct {
	ID     int
	Who    int
	Family progress.Type
	Skill  int
	From   [3]float64
	Dir    [3]float64
	Speed  float64
	Range  float64
	At     float64
	// Twist, Mix, Mends and Width are protocol 29's (#480). Twist is the
	// Twist or the mastery it is drawn with: the pick's place and choice as
	// TwistLook gives them, 0 for none. Mix is the mix it is part of, by its
	// Codex entry, "" for none. Mends says it heals friends and harms
	// nothing. Width is how wide it hits, in blocks, 0 for an arrow.
	Twist int
	Mix   string
	Mends bool
	Width float64
}

// TwistLook gives the number of a Twist in Shot, Spot and Laid: its place,
// or progress.TwistMastery, and its choice from 1. 0 is none.
func TwistLook(at, choice int) int { return at*16 + choice }

// ShotEnded says that a shot stopped at Pos: on a solid block, an enemy,
// or at its range (protocol 12).
type ShotEnded struct {
	ID  int
	Pos [3]float64
	// Hit is what it ended on (protocol 29): HitNothing, HitBlock with its
	// Block, HitThing or HitKeeper with whom.
	Hit   int
	Thing int
	Block world.BlockID
}

// Spot says that a placed skill lies on the ground (protocol 12, #321): a
// circle of Radius at At, from the server's time From until Until. Heal
// says it heals friends (the healing ground shape, sky with a dashed edge
// and a plus); otherwise it harms enemies. Who placed it, with a weapon of
// Family; Skill is its place in the weapon.
type Spot struct {
	ID     int
	Who    int
	Family progress.Type
	Skill  int
	At     [3]float64
	Radius float64
	From   float64
	Until  float64
	Heal   bool
	// Patch says it is a Sticky Rain's sticky patch (#322), which harms
	// nothing: a game draws the circle and no rain of arrows (protocol
	// 13, #341).
	Patch bool
	// Length, Width and Yaw are a strip's (protocol 14, #371: Flame
	// Line): a rectangle from At, Length blocks along Yaw and Width
	// across, in place of the circle. Radius is 0 then. A circle has
	// Length 0.
	Length, Width, Yaw float64
	// The rest is protocol 29's (#480). Form is Circle, Strip, Sector, Ring
	// or Triangle; one with a Length is a Strip whatever its Form says.
	// Inner is a ring's safe middle and Arc a fan's width in radians, as in
	// WindUp. Points are a triangle's second and third points, At its first.
	Form       int
	Inner, Arc float64
	Points     [2][3]float64
	// Follow is the player it goes with, and Chase the creature, 0 for
	// none; a fan that goes with a player turns with them (a parry). Vel
	// is the way it travels by itself, in blocks a second. A SpotMoved
	// ends all three: from then on it is where the last one says.
	Follow, Chase int
	Vel           [3]float64
	// Twist and Mix are as in Shot.
	Twist int
	Mix   string
	// Thick makes it a wave (#480): the shape is all the ground it will
	// pass, and it does something only in the Thick blocks behind its
	// front. The front goes at an even speed from From to Until: along a
	// strip from its near end to its far one, or out from a ring's Inner
	// to its Radius. 0 is a spot that lies all over its ground.
	Thick float64
}

// Mended says that a player was healed (protocol 12, #321): Heal is how
// much, after the cap of their most health, Health what they have now. By
// is the player whose skill healed them. A game shows +n in the healing
// colour (#168 item 2).
type Mended struct {
	Who, By      int
	Heal, Health int
}

// Guarded says that a keeper raised their shield (protocol 17, #371 S3:
// Raise Shield): from From to Until, hits from the front take less harm. A held
// block (#635) has its Until far ahead, and is told again as it is lowered.
// A dodge roll, putting the weapon away or going down lowers it at once:
// the server tells it again with Until the moment it was lowered. A game
// shows the gold half-circle in front of the keeper while it is up.
type Guarded struct {
	Who         int
	From, Until float64
}

// Pinned says that a Snare Arrow holds an enemy (protocol 21, #371 S5):
// Thing cannot walk (or walks at half speed: a boss, a rooted creature)
// until Until, server time. A game draws vines round its feet until then,
// or until it is beaten. A later pin of the same thing tells its new end.
type Pinned struct {
	Thing int
	Until float64
}

// Warded says what is left of a keeper's ward (protocol 17, #371 S3:
// Ember Shield): Left harm it still takes until Until. A game is told as
// the ward is given and each time it takes harm; Left 0 is a ward used up
// or gone. By is the player whose skill gave it, 0 when it only changed.
type Warded struct {
	Who, By, Left int
	Until         float64
}

func (Wielded) event()   {}
func (Shot) event()      {}
func (ShotEnded) event() {}
func (Spot) event()      {}
func (Mended) event()    {}
func (Guarded) event()   {}
func (Warded) event()    {}
func (Pinned) event()    {}

// BlowCancelled says that another player's blow was given up before its
// hit: it lands nothing, so a game ends it and shows no hit for it. A
// dodge roll cancels a blow (protocol 5, #202); so do putting the weapon
// away and going down in Sparring (#246, the same event, so no new
// protocol). Seed is the blow's, as in Blow.
type BlowCancelled struct {
	Who  int
	Seed uint32
}

// The kinds of thing.
const (
	Dummy       = 1 // a target to practise on: it takes blows and is whole again
	Sproutling  = 2 // a small hopping plant: Seedling Hop
	Cinderhound = 3 // a hound of ash and ember: Ember Lunge
	Brambleback = 4 // a slow, armoured creature in a bramble shell: Bramble Roll
	// The Spring dungeons' (#325).
	MireNewt        = 5  // a little muddy newt: Mud Lob
	BloomSpitter    = 6  // a flower that spits thorny seeds: Thorn Lob
	DrownedGardener = 7  // the Flooded Root Cellar's mini-boss: Watering Can Splash
	Bloomwarden     = 8  // the Overgrown Glasshouse's mini-boss: Thorn Ring
	OldRootmother   = 9  // the Hollow's mini-boss: Root Sweep and Root Slam
	NatureElemental = 10 // the Elemental's Garden's end boss
	Seedling        = 11 // a seedling the Nature Elemental calls up: it does not attack
	// The Bubbling Bog's (#567).
	BarfBlob      = 12 // a small bouncing blob: Bounce-Splat and Burp-Spit
	BogGoblinMage = 13 // a goblin with a crooked staff: Staff Bolt and Bubbling Hex
	SwampBear     = 14 // the Mossback Swamp Bear: Heavy Claw Swipe and Bog Slam
	BarfHound     = 15 // the Three-Headed Barf Hound: Triple-Bite and Slime-Lob
	// The Mossy Meadowlands' (#570). Its Sproutling and Brambleback have
	// the bodies of kinds 2 and 4, and attacks of their own: 2 and 4 stay
	// as they are in sparring, dungeons, wards and quests.
	MeadowSproutling  = 16 // Headbutt Hop-Lunge and Pollen Pop
	AcornSlinger      = 17 // a squirrel with a slingshot: Acorn Lob and Triple-Acorn Scatter
	MeadowBrambleback = 18 // Horn Charge and Thorn-Shake
	MossyRuinGolem    = 19 // the stone circle's guardian: Heavy Stone-Fist Sweep and Ruin Ground-Stomp
	MeadowSnake       = 20 // it strikes and slithers away: Coil Strike
	GlasswingMoth     = 21 // a floating stained-glass moth: Prism Swoop and Dazzling Dust
	VineLash          = 22 // a rooted garden vine: Vine Whip and Blossom Spin-Lash
	// The Goblin Crags' (#575).
	GoblinScavenger  = 23 // a goblin with a scrap cleaver: Scrap Slash and Spin Leap
	GoblinSapper     = 24 // a goblin with a keg of bombs: Bomb Lob and Big Bomb
	GoblinShaman     = 25 // a masked goblin with a crystal staff: Crystal Bolt and Crystal Hex
	CragTroll        = 26 // a hunched troll with a stone club: Club Chop and Crag Slam
	CrystalTrollBoss = 27 // the Crystal Quarry's great troll: Maul Chop and Crystal Slam
	// The Whispering Amberwood's (#576).
	LanternMyconid  = 28 // a walking mushroom with a glowing cap: Cap Bash and Spore Flash
	HollowScarecrow = 29 // a gourd-headed scarecrow with a scythe: Scythe Sweep and Harvest Whirl
	ShrineWisp      = 30 // a will-o'-wisp in a floating shrine lantern: Ember Spark and Lure Flash
	AmberTreant     = 31 // a tall tree guardian: Branch Haymaker and Root Slam
	ElderOwlbear    = 32 // the horned autumn owlbear: Claw Combo and Wing Gust
	// The mountain's (#578).
	SkeletonWarrior  = 33 // a skeleton with a sword and a round shield: Sword Chop and Shield Bash
	SkeletonMage     = 34 // a skeleton with an ember staff: Ember Bolt and Lava Ring
	KeepPhantom      = 35 // a ghost that floats: Phantom Reach and Chill Pulse
	AshenDreadKnight = 36 // a great knight with a greatsword: Dread Cleave and Dread Slam
	CinderHatchling  = 37 // a small drake: Cinder Bite and Spark Breath
	ObsidianGargoyle = 38 // a winged stone beast: Obsidian Rake and Stone Slam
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
	// Since is when the thing's spawn cue started, in server seconds. During
	// the cue it grows to full size and cannot move, attack or be hurt. Zero
	// for a thing with no cue, such as the dummy.
	Since float64
	// Level is a creature's level (#367 part 2), shown by its health bar: a
	// keeper below it does less harm to it. 0 for none, the dummy.
	Level int
}

// Hurt says that a blow landed on a thing.
type Hurt struct {
	ID     int // the thing
	By     int // the player whose blow it was
	Harm   int // the health it took
	Health int // the thing's health after it
	// Weak says the blow landed while the end boss glowed (its Bloom
	// Blast's wind-up), so it did the boss's weak times the harm (#340).
	Weak bool
	// Cause is what the harm came of (protocol 29): CauseBlow and the
	// others.
	Cause int
	// Crit is how it was a critical blow (protocol 36): CritNone and the
	// others.
	Crit int
}

// Blueprint tells a player what their blueprint in Slot is now
// (protocol 8): a chunk's bytes as world.AppendChunk writes them, or none
// for an empty slot. A player is told each blueprint they have when they
// join, and a slot again when they save to it.
type Blueprint struct {
	Slot int
	Name string // empty for an empty slot
	Data []byte
}

// Bar tells a player what their build bar is (protocol 11): when they
// join (Seq 0), when the server kept something other than a SetBar asked
// (that SetBar's Seq), and when a blueprint or own block on it is
// emptied (the Seq of the last SetBar it heard). A game whose last SetBar
// has another Seq has a newer bar on its way, and keeps its own.
type Bar struct {
	Seq   int
	Slots [BarSlots]BarSlot
}

// MyBlock tells a player what player Who's own block in Slot is now
// (#297): world.Custom(Who-1, Slot) gives its block ID. A Block of size 0
// is an empty slot. Every player is told every block when they join, and
// every player is told a slot again when it changes, so all see the same
// blocks.
type MyBlock struct {
	Who   int
	Slot  int
	Block myblock.Block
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

// Sparring (protocol 4). Times are in server seconds: the server's own
// clock, which starts at 0 when it starts. A game does not share that clock.
// It keeps an offset: the smallest of its own time less the time stamped on
// an event, over every stamped event since it last heard Entered. A server
// stamps each event with the time the thing is due, as the server planned
// it, and never with the time of the tick that sent it.
// Positions are feet, in blocks; yaw is in radians, as in Moved.

// The phases of a sparring run, in SparState.
const (
	SparOff    = 0 // no run goes on: the ring and the dummy are as always
	SparBanner = 1 // the "Wave N" banner shows, from From to Until
	SparSpawn  = 2 // the wave's creatures are in their spawn cue, until Until
	SparFight  = 3 // the creatures are active; Until is 0
	SparClear  = 4 // the wave is beaten: defeated ones fade, "Wave clear!", a breather; until Until
	SparWon    = 5 // the last wave is beaten: "You did it!", until Until
	SparDone   = 6 // the end screen, until a player asks SparAgain, all have left, or 30 s pass (then SparOff); Until is 0
)

// SparState says where the sparring run of the training grounds is. The
// server sends it to every player in the run when the phase changes, and
// SparOff to a player who leaves the run. A player who comes into the
// grounds during a run is not in it, and hears none.
type SparState struct {
	Run   int // the number of the run, from 1, new for each start and Again; 0 with SparOff
	Phase int // SparOff to SparDone
	Wave  int // the wave, from 1; 0 with SparOff
	Waves int // how many waves the run has: 3, or 4 with the bonus wave
	// From is when the phase started and Until when it ends, in server
	// seconds. Until is 0 for a phase that ends on what players do.
	From, Until float64
}

// ThingMoved says that a thing is now somewhere else. It is sent as a
// creature moves, while the server ticks. A game draws the thing moving
// smoothly to it.
type ThingMoved struct {
	ID  int
	Pos [3]float64 // its feet
	Yaw float64
}

// Vanished says that a thing is gone from the world.
type Vanished struct {
	ID   int
	At   float64 // when, in server seconds
	Fade bool    // whether it was defeated and fades out; if not, it goes at once
}

// The attacks of creatures, in WindUp.
const (
	SeedlingHop = 1 // the Sproutling leaps onto a circle
	EmberLunge  = 2 // the Cinderhound lunges down a strip
	BrambleRoll = 3 // the Brambleback rolls down a strip
	// The Spring dungeons' (#325).
	MudLob         = 4  // the Mire Newt lobs a mud seed onto a circle
	ThornLob       = 5  // the Bloom Spitter lobs a thorny seed onto a circle
	Splash         = 6  // the Drowned Gardener tips three splashes in a row
	ThornRing      = 7  // the Bloomwarden's ring of thorns with a safe middle
	RootSweep      = 8  // the Old Rootmother sweeps a fan
	RootSlam       = 9  // the Old Rootmother's root bursts up in a circle
	ElementalSlam  = 10 // the Nature Elemental's Root Slam: a circle under each keeper
	ElementalSweep = 11 // its Root Sweep: a wide fan
	ThornWalls     = 12 // its thorn walls with gaps
	BloomBlast     = 13 // its Bloom Blast: a great circle round it
	FallingPetals  = 14 // its Falling Petals: circles round the keepers
	// The Bubbling Bog's (#567): each creature's attack, then their specials.
	BounceSplat = 15 // the Barf Blob bounces and splats: a circle
	StaffBolt   = 16 // the Bog Goblin Mage's bolt down a strip
	ClawSwipe   = 17 // the Swamp Bear's Heavy Claw Swipe: a strip
	TripleBite  = 18 // the Barf Hound's three heads bite down a strip
	BlobSpit    = 19 // the Barf Blob's Burp-Spit: a strip
	BogHex      = 20 // the Bog Goblin Mage's Bubbling Hex: a circle
	BogSlam     = 21 // the Swamp Bear's Bog Slam: a circle
	SlimeLob    = 22 // the Barf Hound's Slime-Lob: a circle
	// The Mossy Meadowlands' (#570): each creature's attack and special.
	HopLunge     = 23 // the meadow Sproutling leaps onto a circle
	PollenPop    = 24 // its Pollen Pop: a circle round it
	AcornLob     = 25 // the Acorn Slinger's shot down a strip
	AcornScatter = 26 // its Triple-Acorn Scatter: a circle round it
	HornCharge   = 27 // the meadow Brambleback charges down a strip
	ThornShake   = 28 // its Thorn-Shake: a circle round it
	StoneSweep   = 29 // the Mossy Ruin Golem's fist: a strip
	RuinStomp    = 30 // its Ruin Ground-Stomp: a circle round it
	CoilStrike   = 31 // the Meadow Snake springs down a strip
	PrismSwoop   = 32 // the Glasswing Moth's dart down a strip
	DazzlingDust = 33 // its Dazzling Dust: a circle round it
	VineWhip     = 34 // the Vine Lash's whip down a strip
	SpinLash     = 35 // its Blossom Spin-Lash: a circle round it
	// The Goblin Crags' (#575): each creature's attack, then its special.
	ScrapSlash  = 36 // the Goblin Scavenger's two slashes down a strip
	SpinLeap    = 37 // the Goblin Scavenger leaps, spinning, onto a circle
	BombLob     = 38 // the Goblin Sapper's bomb down a strip
	BigBomb     = 39 // the Goblin Sapper's great bomb: a circle
	CrystalBolt = 40 // the Goblin Shaman's bolt down a strip
	CrystalHex  = 41 // the Goblin Shaman's hex: a circle
	ClubChop    = 42 // the Crag Troll's overhead chop: a strip
	CragSlam    = 43 // the Crag Troll's slam: a circle round it
	MaulChop    = 44 // the Crystal Troll Boss's overhead chop: a strip
	CrystalSlam = 45 // the Crystal Troll Boss's slam: a circle round it
	// The Whispering Amberwood's (#576): each creature's attack, then its
	// special.
	CapBash        = 46 // the Lantern Myconid's butt with its cap: a strip
	SporeFlash     = 47 // the Lantern Myconid's puff: a circle round it
	ScytheSweep    = 48 // the Hollow Scarecrow's sweep: a strip
	HarvestWhirl   = 49 // the Hollow Scarecrow's spin: a circle round it
	EmberSpark     = 50 // the Shrine Wisp's spark down a strip
	LureFlash      = 51 // the Shrine Wisp's flash: a circle round it
	BranchHaymaker = 52 // the Amber Treant's swing: a strip
	RootQuake      = 53 // the Amber Treant's Root Slam: a circle round it
	ClawCombo      = 54 // the Elder Owlbear's swipe: a strip
	WingGust       = 55 // the Elder Owlbear leaps onto a circle
	// The mountain's (#578): each creature's attack, then its special.
	SwordChop    = 56 // the Skeleton Warrior's sword down a strip
	ShieldBash   = 57 // the Skeleton Warrior's shield down a strip
	EmberBolt    = 58 // the Skeleton Mage's bolt down a strip
	LavaRing     = 59 // the Skeleton Mage's ring of embers: a circle
	PhantomReach = 60 // the Keep Phantom's reach down a strip
	ChillPulse   = 61 // the Keep Phantom's pulse: a circle round it
	DreadCleave  = 62 // the Ashen Dread-Knight's greatsword: a strip
	DreadSlam    = 63 // the Ashen Dread-Knight's slam: a circle round it
	CinderBite   = 64 // the Cinder Hatchling's bite: a strip
	SparkBreath  = 65 // the Cinder Hatchling's breath down a strip
	ObsidianRake = 66 // the Obsidian Gargoyle's claws: a strip
	StoneSlam    = 67 // the Obsidian Gargoyle leaps onto a circle
	AcornBomb    = 68 // the Acorn Slinger's giant acorn: it lies on its circle with its fuse burning
	AcornBazooka = 69 // its bazooka: a rocket of an acorn down a long strip
	SecondSwipe  = 70 // the Elder Owlbear's other claw, in its combo: a strip
	BloomBurst   = 71 // the Bloomwarden's combo: a circle in the middle of its ring
)

// The forms of the ground an attack covers, in WindUp. They are the same
// numbers as the forms of combat.Area.
const (
	Circle = 0 // a disc of Radius around At
	Strip  = 1 // a rectangle from At, Length along Facing and Width across
	// Sector is a fan from At, Radius long and Arc wide, its middle along
	// Facing (#325).
	Sector = 2
	// Ring is a donut round At, from Inner out to Radius (#325).
	Ring = 3
)

// WindUp says that a creature starts an attack. The ground it will cover is
// fixed now and never moves: a game shows it at once, filling until the hit.
// The creature hits at Start + WindUp, and the server then sends Landed.
type WindUp struct {
	ID     int // the creature
	Attack int // SeedlingHop, EmberLunge, BrambleRoll, …
	Form   int // Circle, Strip, Sector or Ring
	// At is the middle of a circle, a fan's point or a ring's middle, or
	// for a strip the middle of its near end, on the ground.
	At [3]float64
	// Facing is the way a strip or a fan runs from At, as a yaw: 0 is +X,
	// and it grows towards +Z. A circle has a Facing too: the way the
	// creature faces as it attacks.
	Facing float64
	// Radius is a circle's, a fan's or a ring's outside, in blocks. For a
	// strip it is 0, but for an attack that stops short of its target
	// (creature.Attack.Short): then it is how far away the target stood, and
	// a game brings the creature as near to it as the server does.
	Radius float64
	Length float64 // of a strip along Facing, in blocks; 0 otherwise
	Width  float64 // of a strip across Facing, in blocks; 0 otherwise
	Start  float64 // when the wind-up started, in server seconds
	WindUp float64 // how long it lasts, in seconds: the hit is at Start + WindUp
	// Arc is a fan's width, in radians, and Inner a ring's safe middle's
	// radius, in blocks (#325); 0 for the other forms.
	Arc, Inner float64
	// Lob is the speed of a seed a lobber throws at At, in blocks a
	// second, thrown at Start + WindUp - the flight; 0 for an attack that
	// throws nothing.
	Lob float64
}

// An attack of several shapes at once (the Nature Elemental's thorn
// walls, a Root Slam under each keeper, Falling Petals, the Drowned
// Gardener's splashes) comes as a WindUp for each shape, all with the
// same Start: the first sets the creature's attack, the others add
// shapes to it.

// Landed says that a creature's attack hit, at the end of its wind-up.
// The players it hurt each have a PlayerHurt, and those who rolled out of
// it each have a Dodged.
type Landed struct {
	ID int     // the creature
	At float64 // when, in server seconds: the Start + WindUp of its WindUp
}

// Opened says that a creature is open after its attack: it shows stars,
// and does not start another move or attack until Until. Travel already
// begun as part of the attack may finish during the open time.
type Opened struct {
	ID        int
	At, Until float64 // in server seconds
}

// Closed says that a creature's open time is over. It recovers, and then
// may move again.
type Closed struct {
	ID int
	At float64 // in server seconds
}

// Cancelled says that a creature's attack stopped during its wind-up,
// because the creature was defeated. A game fades the ground out with no
// flash. A hit that does not defeat a creature never cancels its attack.
type Cancelled struct {
	ID int
	At float64 // in server seconds
}

// PlayerHurt says that a creature's attack took health from a player, or in
// a duel another keeper's blow.
type PlayerHurt struct {
	Who    int     // the player
	By     int     // the thing whose attack it was, 0 for a keeper's
	Harm   int     // the health it took
	Health int     // the player's health after it
	At     float64 // in server seconds
	Keeper int     // the player whose blow it was, 0 for a thing's (protocol 36)
}

// Downed says that a player's health is gone. The player kneels where they
// are, cannot move, strike or be hurt, and gets up at UpAt. In a dungeon
// run (#326) UpAt is 0 when only a friend can help them up (Revive).
type Downed struct {
	Who      int
	At, UpAt float64 // in server seconds
}

// Up says that a downed player is up again. The server has moved the
// player to Pos: the game of Who moves its own body there, and every game
// draws that player there.
type Up struct {
	Who       int
	Pos       [3]float64 // feet, on the edge of the ring
	Yaw       float64
	Health    int
	SafeUntil float64 // until then the player cannot be hurt, in server seconds
}

// Vitals says what a player's health is, and of what. It is sent when a
// run starts or ends, and when a player comes into the grounds during one.
type Vitals struct {
	Who    int
	Health int
	Most   int // health when whole: 100
}

// Dodged says that a player was inside the ground of an attack during its
// wind-up, and was out of it when it hit: a clean dodge.
type Dodged struct {
	Who   int     // the player
	ID    int     // the creature whose attack it was
	Count int     // the player's clean dodges in this run, with this one
	At    float64 // in server seconds
}

// Embers says what a player earned in a run that is over. Embers are a
// score for this session, not saved.
type Embers struct {
	Who    int
	Dodges int // clean dodges in the run
	Embers int // 1 to 3
}

// Carving (protocol 5, #203). In a combat place, hits take whole layers of
// small cubes off the top of the floor's blocks (see internal/carve). The
// server decides every carve and sends it to every player in that world.
// A player who arrives later gets the carved blocks in the world's chunks.

// CarvedCell is one carved block as it is now. Top has a bit for each of
// the 64 columns of the block's top layer that is gone, and Second for each
// of the layer under it: bit z*8+x, as world.TopLayers gives them. The rest
// of the block is whole.
type CarvedCell struct {
	Block  [3]int // the block, in world block coordinates
	Top    uint64
	Second uint64
}

// Carved says that a hit carved the ground. Each cell gives a block as it
// is now, not what the hit took: a game puts the block as the cell says,
// and the pieces it no longer has are the ones that flew. Seed scatters
// those pieces, so every game throws the same: for a player's blow it is
// the Seed of their Strike, and for a creature's attack the server makes
// it from the world, the creature, the attack and the time of the hit.
type Carved struct {
	World int // Land or Grounds: a game in another world ignores it
	Seed  uint32
	Cells []CarvedCell
}

// Healed says that carved blocks have grown back: each is whole again. A
// game shows them growing back. The server sends at most one every
// healed_batch_ms (250 ms) for a world, with every block that grew back
// since the last; when a run ends, every carved block grows back at once.
type Healed struct {
	World  int
	Blocks [][3]int
}

// PickPerk asked to pick a perk (protocol 12, #322). The Twists took the
// perks' place (PickTwist, #477): the server keeps nothing of it now, and
// answers with a Progress.
type PickPerk struct {
	Family progress.Type
	At     int
	Choice int
}

// PickMastery asked to pick a mastery (protocol 12). PickTwist does that
// now (#477): this one is answered as PickPerk is.
type PickMastery struct {
	Family progress.Type
	Choice int
}

// PickLoadout asks to keep Slots as the skills on the fighting bar of
// weapon family Family (protocol 14, #371): for each slot, keys 1 to 4,
// the level of the skill there (1 the signature skill, else the weapon
// level that unlocks it), 0 for empty. It is refused while the keeper
// fights, as PickTwist is, and when a slot names a skill the weapon does
// not have or has not unlocked, or a skill is in two slots
// (combat.Weapon.CheckLoadout). The server answers with a Progress either
// way; its Character's Loadout is what is kept.
type PickLoadout struct {
	Family progress.Type
	Slots  [progress.BarSlots]uint8
}

func (PickPerk) request()    {}
func (PickMastery) request() {}
func (PickLoadout) request() {}

// Progress tells a keeper their Season 1 progress (protocol 12, #322):
// when they join, after a pick, and after a gain of XP. XP is the XP of
// that gain, for the game's "+XP", and 0 otherwise; Family is the weapon
// family that gained it. The game compares the levels with the last
// Progress to show a level-up. For says what gave the XP and At where, so
// the "+XP" rises from there (protocol 16, #367 part 4).
type Progress struct {
	Character progress.Character
	XP        int
	Family    progress.Type
	For       XPFor
	At        [3]float64
}

// XPFor is what gave a keeper XP (#367 part 4). Its number is sent: add
// new ones at the end.
type XPFor int

const (
	XPNone   XPFor = iota // no XP: the join or a pick; At is not set
	XPEnemy               // an enemy defeated; At is its feet
	XPChest               // a chest opened; At is the chest
	XPClear               // a dungeon cleared; At is the keeper's feet
	XPDaily               // the first clear of a dungeon today; At is the keeper's feet
	XPSecret              // a hidden room of the Keep found (#444); At is the keeper's feet
	XPBounty              // a bounty of the Keep's board claimed (#451); At is the keeper's feet
	XPQuest               // a quest done (protocol 29, #461); At is the keeper's feet
	// XPFors is how many there are.
	XPFors
)

// Season 1 gear (protocol 12, #323). Each request names pieces by their
// gear.Piece ID. Every one is refused while the keeper fights, as PickTwist
// is (Server.mayPick), and the server answers each with a Gear either way,
// with what it did or why not.

// Equip asks to wear a piece from the pack, or for a weapon to hold it:
// the family in hand changes with it, as by SetWeapon.
type Equip struct{ Piece uint32 }

// Craft asks the hearth to make a piece of a slot. One of a Tier is made of
// the tier's material, by the recipe of internal/loot, and Rarity is the one
// the recipe makes: a game that knows another is told NotThat. With no Tier it
// is a common Spring piece of a Line, and Rarity is Common. For a weapon,
// Weapon is its type (protocol 29); a Spring one of another family than the
// line's counts as the line's basic type.
type Craft struct {
	Slot   loot.Slot
	Tier   loot.Tier
	Rarity loot.Rarity
	Weapon progress.Type
	Line   gear.Line
}

// UpgradePiece asks the hearth to make a common Spring piece uncommon.
type UpgradePiece struct{ Piece uint32 }

// Forge asks the hearth to forge an Epic Spring piece of a slot and a line
// from fragments. Weapon is as in Craft.
type Forge struct {
	Slot   loot.Slot
	Line   gear.Line
	Weapon progress.Type
}

// BreakDown asks the hearth to break a piece in the pack down.
type BreakDown struct{ Piece uint32 }

// Gild asks the hearth to gild an Epic Spring piece one level more.
type Gild struct{ Piece uint32 }

func (Equip) request()        {}
func (Craft) request()        {}
func (UpgradePiece) request() {}
func (Forge) request()        {}
func (BreakDown) request()    {}
func (Gild) request()         {}

// GearAct is which request a Gear answers.
type GearAct int

const (
	ActNone      GearAct = iota // on joining, after loot, or after a weapon change
	ActEquip                    // Equip
	ActCraft                    // Craft
	ActUpgrade                  // UpgradePiece
	ActForge                    // Forge
	ActBreakDown                // BreakDown
	ActGild                     // Gild
	ActHearth                   // UpgradeHearth (#325)
	ActTakeOff                  // TakeOff (#604)
	ActStand                    // StandAct (#604)
	// GearActs is how many there are.
	GearActs
)

// UpgradeHearth asks to place a Spring Ember in the asker's hearth
// (#325): it spends one ember from their kit and raises their hearth a
// tier, once. The answer is a Gear with ActHearth, and the Deeds with the
// hearth's new tier when it is kept.
type UpgradeHearth struct{}

// TakeOff asks to take a worn piece off, into the pack (#604). It is refused
// with PackFull when there is no room. With its weapon off, a keeper's hands
// are bare. One that is off already is kept.
type TakeOff struct{ Piece uint32 }

func (TakeOff) request() {}

// Refusal says why a gear request was not kept.
type Refusal int

const (
	Kept        Refusal = iota // it was kept
	NotFighting                // the keeper fights: "Not while fighting!"
	NotDungeon                 // the keeper is in a dungeon (#324): "Not inside a dungeon!"
	NotEnough                  // the keeper cannot pay for it
	PackFull                   // the backpack has no room
	NotThat                    // no such piece, or not one this can be done to
	// NotAgain: the hearth already burns as bright as it can (#325).
	NotAgain
	// StandsFull: as many stands as may be have gear on (#604).
	StandsFull
	// Refusals is how many there are.
	Refusals
)

// Gear tells a keeper their gear (protocol 12, #323): when they join,
// after each gear request (kept or not) and after loot. Act is the
// request it answers, Piece the piece it made, changed or broke down, and
// Refused why it was not kept.
type Gear struct {
	Kit     gear.Kit
	Act     GearAct
	Piece   uint32
	Refused Refusal
}

// Found tells a keeper what a win gave them, for the game's toasts
// (protocol 12, #323). A Gear with the kit follows it.
type Found struct {
	Found gear.Found
}

func (Gear) event()          {}
func (Found) event()         {}
func (Progress) event()      {}
func (Carved) event()        {}
func (Healed) event()        {}
func (SparState) event()     {}
func (ThingMoved) event()    {}
func (Vanished) event()      {}
func (WindUp) event()        {}
func (Landed) event()        {}
func (Opened) event()        {}
func (Closed) event()        {}
func (Cancelled) event()     {}
func (PlayerHurt) event()    {}
func (Downed) event()        {}
func (Up) event()            {}
func (Vitals) event()        {}
func (Dodged) event()        {}
func (Embers) event()        {}
func (Entered) event()       {}
func (Blueprint) event()     {}
func (MyBlock) event()       {}
func (Bar) event()           {}
func (Welcome) event()       {}
func (Clock) event()         {}
func (KeepStage) event()     {}
func (Chunk) event()         {}
func (Player) event()        {}
func (Gone) event()          {}
func (Stanced) event()       {}
func (Blow) event()          {}
func (BlowCancelled) event() {}
func (Thing) event()         {}
func (Hurt) event()          {}

// Dungeon runs (protocol 12, #324). A run is a world of its own
// (Dungeon) for the keepers in it: its rooms, in a row, are joined by
// doors that open when a room's foes are beaten. Times are server
// seconds, as for Sparring; the creatures' events are Sparring's.

// The acts of DungeonAct.
const (
	// DungeonGo starts a run of the dungeon ID for the asker and their
	// party (#326), from anywhere but a Sparring run or another dungeon.
	// Each keeper comes back to where they left the land.
	DungeonGo = 1
	// DungeonLeave takes the asker out of their run, home: early, or from
	// the clear screen. A run with nobody left ends.
	DungeonLeave = 2
	// DungeonAgain starts a new run of the same dungeon from the clear
	// screen, for the keepers still on it. From DungeonFell it is "Try
	// again" (#326): the room the party fell in starts again.
	DungeonAgain = 3
)

// DungeonAct asks to start, leave or run again a dungeon. The server
// ignores one it may not do.
type DungeonAct struct {
	Act int
	ID  string // DungeonGo's dungeon (dungeon.Dungeon.ID); "" for the others
}

func (DungeonAct) request() {}

// The phases of a dungeon run, in DungeonState.
const (
	DungeonOff = 0 // no run: the keeper has left it
	// DungeonStart: the start banner, the dungeon's name and line, from
	// From to Until; then the first room's foes appear.
	DungeonStart = 1
	// DungeonFight: room Room's foes are out, their spawn cue from From.
	// Its door is shut. Until is 0.
	DungeonFight = 2
	// DungeonOpen: room Room is beaten and its door is open. The next
	// room's foes come out when a keeper walks into it. Until is 0.
	DungeonOpen = 3
	// DungeonWon: the last room is beaten; the clear screen comes at
	// Until.
	DungeonWon = 4
	// DungeonClear: the clear screen, from From. It closes at Until, and
	// the keepers still on it go home, unless they pick Again or Leave
	// first.
	DungeonClear = 5
	// DungeonFell: every keeper in the run is down, with no second wind
	// left (#326): "Try again?" from From, with Try again (DungeonAgain)
	// and Leave. It closes at Until, and the keepers go home. Room is the
	// room they fell in.
	DungeonFell = 6
)

// DungeonState says where a keeper's run is. The server sends it to the
// keepers in the run when it changes, and DungeonOff to one who leaves.
type DungeonState struct {
	Run     int    // the number of the run, new for each start and Again; 0 with DungeonOff
	Dungeon string // its dungeon's ID
	Phase   int
	// Room is the room the phase is about, from 0, and Rooms how many the
	// dungeon has.
	Room, Rooms int
	From, Until float64
	// Winds are the second winds a keeper alone has left in the run, of
	// WindsMost at its start (#326); both 0 for a party.
	Winds, WindsMost int
}

// The notes of a run, in DungeonNote: a banner each.
const (
	// NoteLocked: a keeper came to a door that is shut. First is true the
	// first time in the run: "Beat the enemies to open the door!"; after
	// that only the lock shows.
	NoteLocked = 1
	NoteOpen   = 2 // a door opened: "Door open!"
	NoteChest  = 3 // a chest opened for the keepers: "A chest!"
	// NoteChallenge: the run did a challenge, Challenge, for every keeper
	// in it: "Challenge done! Untouched garden".
	NoteChallenge = 4
	// The end dungeon's banners (#325).
	NoteBoss    = 5  // the boss's arena: "Nature Elemental"
	NoteThorns  = 6  // the boss's second phase: "Thorns!"
	NoteBlossom = 7  // its third: "Blossom!"
	NoteWeak    = 8  // it glows gold, the first time: a hit then does double harm
	NoteMend    = 9  // it heals, the first time: "It's healing!"
	NoteCalmed  = 10 // it is beaten: "Nature Elemental calmed!"
	NoteEmber   = 11 // the keeper got the Spring Ember: "You got the Spring Ember!"
	// The party's (#326). NoteFamily: the run did not start, as keepers
	// Who[0] and Who[1] of the party hold weapons of one family: "Two of
	// you picked melee weapons! Pick different kinds." It comes outside
	// a run too, as NoteStarted does: the party the keeper would join, or
	// would start a dungeon with, is in a run: "This adventure already
	// started!".
	NoteFamily  = 12
	NoteStarted = 13
	// NoteHome: keeper Who[0], Name, left the run: "Name went home." with
	// "Keep going?".
	NoteHome = 14
	// NoteWind: the keeper got up by a second wind: "Second wind!".
	NoteWind = 15
	// NoteBack: the run tries again from the way into the room the party
	// fell in: "Back to the last room you cleared!".
	NoteBack = 16
)

// The end boss's phases, in Boss.
const (
	PhaseRoots   = 0
	PhaseThorns  = 1
	PhaseBlossom = 2
)

// The phases of any other boss that has them, in Boss (protocol 37). Its Kind
// tells these numbers from the end boss's.
const (
	PhaseWhole = 0
	PhaseHalf  = 1 // it was at half its health once: only a reset takes it back
)

// Boss tells the keepers in a run about a boss or a mini-boss, for the
// health bar at the top of the screen (#325): when it comes out, and when
// its phase, its health from mending, its weak spot or its mending
// changes. A mini-boss has only a name, and its Phase is -1.
//
// From protocol 37 it may tell of a boss on the land too (#670). Its bar has
// notches at 75, 50 and 25 % of the thing's Most: a game works them out. A
// reset is a Boss with full Health and PhaseWhole again. On the land it goes to
// each keeper in the fight, and one with no Health says that they are in it no
// more: their bar goes.
type Boss struct {
	ID     int // the thing
	Kind   int // its kind, for its name on the bar
	Phase  int // PhaseRoots, PhaseThorns or PhaseBlossom; PhaseWhole or PhaseHalf; -1 for a boss with none
	Health int
	// Weak is when its gold weak spot glows, from and until, in server
	// seconds: a hit on it while it glows takes more. 0, 0 for none.
	Weak [2]float64
	// Mend is when it heals in a blossom-pink patch round MendAt of
	// MendRadius blocks, from and until. 0, 0 for none.
	Mend       [2]float64
	MendAt     [3]float64
	MendRadius float64
}

// DungeonNote is something to show a keeper in a run, at At.
type DungeonNote struct {
	Note      int
	First     bool
	Challenge string // NoteChallenge's challenge ID
	At        float64
	Who       [2]int // NoteFamily's two keepers; NoteHome's one
	Name      string // NoteHome's keeper's name
	// Place is where it happened (protocol 29), for a sound: the door that
	// opens. The zero place is none.
	Place [3]float64
}

// DungeonHaul tells a keeper what the run gave them, for the clear
// screen: every XP gain and every loot of the run, added up. It comes as
// the run reaches DungeonClear.
type DungeonHaul struct {
	XP    int
	Found gear.Found
}

// Deeds tells a keeper the dungeons they have cleared and the challenges
// they have done (dungeon.Deeds): when they join, and when it changes.
type Deeds struct {
	Deeds dungeon.Deeds
}

// Prop is a prop of a run (dungeon.Prop): sent as a keeper comes into the
// run, and again when its state changes. Kind is a dungeon.PropKind. State
// is 0 as laid; 1 is a pane broken, a lantern lit or a chest open.
type Prop struct {
	ID, Kind int
	Pos      [3]float64
	Yaw      float64
	State    int
}

// Parties (#326). A party is one to four keepers on the server who start
// a dungeon run together. A keeper is in a party of their own until they
// join another. Members invite other keepers here; an invited keeper may
// join, unless the party is in a run (NoteStarted). The party stays
// together between runs, and a keeper leaves it with PartyLeave or by
// leaving the server.

// The acts of PartyAct.
const (
	PartyInvite = 1 // invite keeper Who into the asker's party
	PartyJoin   = 2 // join the party of keeper Who, who invited the asker
	PartyLeave  = 3 // leave the asker's party
)

// PartyAct asks to invite, join or leave. The server ignores one it may
// not do.
type PartyAct struct {
	Act int
	Who int
}

// PartyKeeper is a keeper as the party screen shows them.
type PartyKeeper struct {
	Who     int
	Name    string
	Weapon  progress.Type
	Invited bool // in Keepers: the asker's party has invited them
}

// MaxKeepers is the most keepers a Party lists in each of its lists.
const MaxKeepers = 64

// Party tells a keeper their party (Members, them among them, in the
// order they joined), the keepers whose party invited them (Invites), and
// every other keeper here (Keepers), each with their weapon. It is sent
// when any of that changes.
type Party struct {
	Members, Invites, Keepers []PartyKeeper
}

// Revive tells the keepers in a dungeon run how far a downed keeper is
// helped up (#326): Share of the way at At, rising by Rate a second while
// a friend stands by (0 while nobody does). At 1 they are up.
type Revive struct {
	Who         int
	Share, Rate float64
	At          float64
}

// WardState tells a keeper the Keep's ward they stand in (#443): its
// Name and its creatures' Levels, lowest first, as they come in; an
// empty Name as they leave it. Home says they left it by waking in the
// Hearthyard after a fall.
type WardState struct {
	Name   string
	Levels [2]int
	Home   bool
}

func (WardState) event() {}

func (PartyAct) request()      {}
func (Party) event()           {}
func (Revive) event()          {}
func (UpgradeHearth) request() {}
func (Boss) event()            {}
func (DungeonState) event()    {}
func (DungeonNote) event()     {}
func (DungeonHaul) event()     {}
func (Deeds) event()           {}
func (Prop) event()            {}

// The Keep's secrets (#444, docs/keep.md "Secrets"). The server keeps
// which doors are open in the world and each keeper's keys and finds; it
// changes the doors' and levers' blocks and sends their chunks to everyone
// on the land.

// UseSecret asks to use a secret of the Keep the keeper stands at: pull a
// lever (ID the lever's), push a cracked wall or unlock a locked door (ID
// the room's), or take a key from its rest (ID the key's). The server
// checks the keeper is close enough, and answers with a SecretNote.
type UseSecret struct{ ID string }

// Secrets tells a keeper their own finds: the keys they carry and the
// hidden rooms they have found. It comes on joining and when they change.
type Secrets struct{ Finds keep.Finds }

// SecretNote tells keepers near a secret what happened there, or tells the
// keeper who asked why not. ID is the room's, or the key's for SecretKey
// and SecretNeedKey; Who and Name are the keeper who did it.
type SecretNote struct {
	Note int
	ID   string
	Who  int
	Name string
}

// SecretNote's notes. Add new ones at the end.
const (
	SecretOpened  = iota // a door opened: pushed, unlocked or by a lever
	SecretClosed         // a lever closed a door
	SecretFound          // a keeper found a hidden room
	SecretKey            // the keeper took a key (to them only)
	SecretNeedKey        // the door is locked and the keeper has not its key (to them only)
	SecretInside         // the door stays open: someone is inside (to them only)
	SecretHave           // the keeper has that key already (to them only)
	// SecretNotes is how many there are.
	SecretNotes
)

func (UseSecret) request() {}
func (Secrets) event()     {}
func (SecretNote) event()  {}

// The Keep's loot and bounties (#451, docs/keep.md "Loot for each
// keeper" and "Daily bounties"). The server keeps each keeper's ledger:
// the chests they opened and the bounties they took. Every chest and
// every reward is each keeper's own.

// OpenChest asks to open a chest of the Keep the keeper stands at. The
// server checks they are near it and have not opened it (today, for a
// ward's chest), and answers with a KeepNote.
type OpenChest struct{ ID string }

// BountyAct asks to take or claim a bounty of the board the keeper stands
// at. The server answers with a KeepNote.
type BountyAct struct {
	Act int
	ID  string
}

// BountyAct's acts.
const (
	BountyTake  = iota // take a bounty the board offers today
	BountyClaim        // claim a bounty whose goal is reached
	// BountyActs is how many there are.
	BountyActs
)

// KeepChests tells a keeper where the Keep's chests stand, on joining:
// each chest's id, its feet (the middle of its column, on its floor), its
// level, and whether it is a hidden room's (opened once for good) or a
// ward's (opened once a day).
type KeepChests struct{ Chests []ChestSpot }

// ChestSpot is one of the Keep's chests.
type ChestSpot struct {
	ID     string
	Pos    [3]float64
	Level  int
	Secret bool
}

// KeepLedger tells a keeper their ledger, on joining, when it changes and
// when a new day starts: the day, the bounties the board offers that day
// (by id, one of each group) and the ledger itself. A ward's chest is
// open to them when they have not opened it on Day.
type KeepLedger struct {
	Day    int64
	Offers []string
	Ledger keep.Ledger
}

// KeepNote tells a keeper what happened to a chest or a bounty, or why
// not. ID is the chest's or the bounty's; Count is a bounty's count now.
type KeepNote struct {
	Note  int
	ID    string
	Count int
}

// KeepNote's notes. Add new ones at the end.
const (
	NoteChestOpened = iota // the keeper opened a chest: its loot follows (Found, Progress)
	NoteChestEmpty         // the keeper opened it already (today, for a ward's)
	NoteTook               // the keeper took a bounty
	NoteCounted            // a bounty counted one more (Count), not yet done
	NoteDone               // a bounty's goal is reached: claim it at the board
	NoteClaimed            // the keeper claimed a bounty: its reward follows
	NoteNotOffered         // the board does not offer that bounty today
	NoteNotDone            // the bounty is not taken, not done or claimed already
	NoteFar                // the keeper is not near the board or the chest
	// KeepNotes is how many there are.
	KeepNotes
)

func (OpenChest) request() {}
func (BountyAct) request() {}
func (KeepChests) event()  {}
func (KeepLedger) event()  {}
func (KeepNote) event()    {}
func (Cell) event()        {}
func (StepAside) event()   {}
