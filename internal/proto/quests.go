package proto

import (
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/madelook"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The messages of the quests (protocol 29, #461). A game and a server have
// the same quest files, so a message names a quest, a step, a talk, a prop
// or one of the cast by its id, and never carries a text. The server
// decides everything: who may take a quest, and when a step is done.
// docs/quests.md has the formats.

// The acts of QuestAct.
const (
	QuestTake   = 1 // take Quest
	QuestFollow = 2 // show Quest's objective and marker, or "" to follow none
	// QuestKnowAll is "I know all this!" to Pip: the four basic weapons at
	// once, without the lessons.
	QuestKnowAll = 3
	// QuestJoin goes along on friend Who's quest Quest, from where they are.
	QuestJoin = 4
)

// QuestAct asks something of the keeper's quests. The server answers with
// a Journal when it is kept, else with a QuestNote QuestRefused.
type QuestAct struct {
	Act   int
	Quest string
	Who   int // QuestJoin's friend
}

// The acts of TalkAct.
const (
	TalkStart  = 1 // talk to Who, who is near
	TalkEnd    = 2 // Talk was read to its end, or skipped; with no Talk, the pages of Quest's reward were
	TalkAnswer = 3 // Talk's Choice was given
)

// TalkAct is a keeper's part in a talk. A game turns the bubbles itself, at
// the keeper's own speed, and says only when the talk is over.
type TalkAct struct {
	Act    int
	Who    string // one of the cast
	Quest  string // Talk's quest
	Talk   string
	Choice string
}

// The acts of PropAct.
const (
	PropTake = 1 // pick the thing up, or catch it
	PropPut  = 2 // put the thing in hand down At
	PropUse  = 3 // use it where it is: pull, light, ring
	// PropTurn turns it to Turn: a mirror, or a brick in hand (quest.Use.Aim,
	// quest.Carry.Turns).
	PropTurn = 4
)

// PropAct asks to do something with one of a quest's things: the one at
// Spot, from 1, of Prop.
type PropAct struct {
	Act         int
	Quest, Prop string
	Spot        int
	At          [3]float64
	// Turn is the way it is turned, in radians, and Flip whether it is
	// upside down, for PropTurn.
	Turn float64
	Flip bool
}

// Journal tells a keeper their journal: when they join, and when it
// changes.
type Journal struct {
	Journal quest.Journal
}

// The notes of QuestNote.
const (
	NoteQuestTaken   = iota // Quest is taken
	NoteQuestStep           // Step is the step now
	NoteQuestCounted        // Count of Of of the step are done
	NoteQuestDone           // Quest is done: its QuestReward follows
	NoteQuestRefused        // it could not be: not yet, too far, or not there
	NoteQuestNudge          // no progress for 90 seconds: show the step's nudge
	NoteQuestShow           // nor for 3 minutes: show where or how
	NoteQuestAgain          // a wrong one of an order or a match: try again, no blame
	NoteQuestJoined         // friend Who is on Quest too
)

// QuestNote is something to show a keeper about a quest.
type QuestNote struct {
	Note        int
	Quest, Step string
	Count, Of   int
	Who         int     // the friend whose doing it was, 0 for their own
	At          float64 // in server seconds
	// Prop and Spot are the thing it is about: the wrong one of
	// NoteQuestAgain. "" is none.
	Prop string
	Spot int
}

// TalkOpened opens a talk for a keeper: Talk of Quest, said by Who.
type TalkOpened struct {
	Quest, Talk string
	Who         string
	// Small says it is a small bubble over the speaker, that needs no answer
	// and takes no mouse.
	Small bool
}

// QuestReward tells a keeper what a quest gave them, for the end screen.
// The rest is in the quest's file; a weapon or a keepsake is in the Gear
// that came before.
type QuestReward struct {
	Quest       string
	XP, Essence int
	Piece       uint32        // the first weapon's or the keepsake's gear.Piece ID, 0 for none
	Type        progress.Type // the weapon type unlocked; NoWeapon for none
}

// The states of a QuestProp.
const (
	PropHere    = 0 // it is at Pos
	PropCarried = 1 // Who carries it
	PropDone    = 2 // it is at Pos, lit, pulled or in its right place
	PropAway    = 3 // it is not there: taken, or the step is over
)

// QuestProp is one of a quest's things, as this keeper sees it: keepers on
// other steps see their own.
type QuestProp struct {
	Quest, Prop string
	Spot        int
	State       int
	Pos         [3]float64
	Yaw         float64
	Who         int // the carrier, 0 for none
	// Flip says it is upside down. From and Until are its moment, in server
	// seconds: the ring on it closes at Until, or it is dizzy until then. 0
	// is none.
	Flip        bool
	From, Until float64
	// Look is which of its looks a thing has that changes as its step goes
	// on, from 0: a ball of wool that grows.
	Look int
}

// TalkAnswered tells the friends on a quest what keeper Who answered, so that
// all the answers can be shown side by side.
type TalkAnswered struct {
	Who                 int
	Quest, Talk, Choice string
}

// QuestTold tells the whole server that keeper Who's party did a step that
// everyone sees or hears (quest.Step.TellAll).
type QuestTold struct {
	Who         int
	Quest, Step string
	At          float64 // in server seconds
}

// CastAt says where one of the cast is for this keeper, and what they do.
type CastAt struct {
	Who   string
	Shown bool // false: they are not in this world for this keeper
	Awake bool // false: a cold brazier, or asleep
	Pos   [3]float64
	Yaw   float64
	Clip  string  // the movement they make from At, "" for their own idle
	Sees  int     // the keeper they lean to and look at, 0 for none
	At    float64 // in server seconds
	Size  float64 // how many times as large as they are, 0 for once
}

// UseLasting asks to use a lasting thing the keeper has earned
// (quest.Rewards.Opens), by its id: the high lantern, or the way up to supper.
// A keeper who has not, or who is not where it works, gets a QuestNote
// NoteQuestRefused.
type UseLasting struct {
	ID string
}

// MaxMarkers is the most places a QuestMarker has.
const MaxMarkers = 32

// QuestMarker says where the gold marks of the quest followed are, in this
// world; no Marks takes them away.
type QuestMarker struct {
	Quest, Step string
	Marks       [][3]float64
	Within      float64 // how near counts, in blocks
}

// Scene is the world of a quest's set piece (protocol 29): made when it
// starts and gone when it ends, as a Dungeon is. A keeper goes there by
// their quest, not by Travel; Travel to Land leaves it.
const Scene = 4

// SceneState tells the keepers in a set piece how it goes.
type SceneState struct {
	Quest, Scene string
	Phase        int     // from 0; what each is is the scene's own
	From, Until  float64 // server seconds; Until 0 when it ends on what they do
}

func (QuestAct) request() {}
func (TalkAct) request()  {}
func (PropAct) request()  {}

func (UseLasting) request() {}

func (Journal) event()     {}
func (QuestNote) event()   {}
func (TalkOpened) event()  {}
func (QuestReward) event() {}
func (QuestProp) event()   {}
func (CastAt) event()      {}
func (QuestMarker) event() {}
func (SceneState) event()  {}

func (TalkAnswered) event() {}
func (QuestTold) event()    {}

// What a keeper wears and holds (protocol 29, #466, #477, #487).

// PickTwist asks to pick Twist Choice (1 or 2) of place At of a weapon
// type, or with At progress.TwistMastery its mastery Choice, in place of
// the pick before. It is refused while the keeper fights or is in a
// Sparring run, before the weapon reaches that place's level unless an old
// perk's free pick is open (progress.Character.TwistOpen), and, in place of
// another pick, away from a hearth. The server answers with a Progress
// either way.
type PickTwist struct {
	Type   progress.Type
	At     int
	Choice int
}

// MaxKeepsakes is the most keepsakes an Outfit names.
const MaxKeepsakes = 8

// Outfit says what of a keeper's gear others see, besides the weapon of
// Player and Wielded: as their game first hears of them in a world, and when
// it changes. A keeper of whom none came has no Twists, keepsakes or look.
type Outfit struct {
	Who int
	// Twists are the picks of the weapon in hand, for its skills' looks.
	Twists progress.Twists
	// Keepsakes are the ids of the keepsakes worn.
	Keepsakes []string
	// Look is the made look over the weapon in hand, by its ID on Who's
	// shelf, 0 for none. Its MadeLook came before.
	Look uint32
	// Gear is what each slot shows (#604, gear.Kit.Shown).
	Gear [loot.Slots]gear.Shown
	// Lantern says that they have the perk Lantern Light now.
	Lantern bool
}

// UseCharm asks to use the keepsake worn as a charm, At a place it needs.
type UseCharm struct {
	Keepsake string
	At       [3]float64
}

// CharmUsed says that a keeper used a keepsake, from From until Until.
type CharmUsed struct {
	Who         int
	Keepsake    string
	At          [3]float64
	From, Until float64
}

// Made looks (#487).

// SaveLook asks to keep a look the keeper made: a new one with ID 0, else
// in place of theirs with that ID. The server sets its maker, and refuses
// one that is not a look (madelook.Look.Check). It answers with a Looks.
type SaveLook struct {
	Look madelook.Look
}

// The acts of LookAct.
const (
	LookWear   = 1 // look ID over the weapons of Type; ID 0 takes the look off
	LookForget = 2 // look ID is gone
	LookGive   = 3 // a copy of look ID to keeper Who
	LookCopy   = 4 // a copy of look ID to change, a gift's too: "after" its maker
	LookHide   = 5 // the host only: keeper Who's look ID is hidden, or with Off shown again
)

// LookAct asks something of a made look. It is answered with a Looks.
type LookAct struct {
	Act  int
	ID   uint32
	Type progress.Type
	Who  int
	Off  bool
}

// MadeLook tells a game a look of keeper Who's, before the first Outfit
// that names it and when it changes. A Hidden one has all it had: the game
// draws the plain weapon.
type MadeLook struct {
	Who  int
	Look madelook.Look
}

// Looks tells a keeper their own shelf: when they join, and as the answer
// to a SaveLook or a LookAct, with whether that was Refused.
type Looks struct {
	Shelf   madelook.Shelf
	Refused bool
}

func (PickTwist) request() {}
func (UseCharm) request()  {}
func (SaveLook) request()  {}
func (LookAct) request()   {}

func (Outfit) event()    {}
func (CharmUsed) event() {}
func (MadeLook) event()  {}
func (Looks) event()     {}
