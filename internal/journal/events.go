package journal

import "time"

// What a line tells of: the word under "event".
const (
	EventMark = "mark" // a player pressed the mark key
	EventNote = "note" // what they typed about it, afterwards
	EventSlow = "slow" // the game was slow on a player's computer

	// The world's own, written by its server.
	EventStart = "start" // the server opened the world
	EventStop  = "stop"  // and closed it
	EventJoin  = "join"
	EventLeave = "leave"
	EventFight = "fight" // written when it is over
	EventFall  = "fall"
	EventXP    = "xp"
	EventLoot  = "loot"
	EventQuest = "quest"
	EventScene = "scene" // a playtest scene started, or started again
)

// WorldFile is the server's file, in Folder of the world's folder.
const WorldFile = "journal.jsonl"

// Head is what every line of the world's journal starts with: the word for
// it, when it was, and the server's own clock in seconds since it started.
type Head struct {
	Event string    `json:"event"`
	At    time.Time `json:"at"`
	T     float64   `json:"t"`
}

// Session is EventStart, and EventStop with the Head alone.
type Session struct {
	Head
	Seed     uint32 `json:"seed,omitempty"`
	Version  string `json:"version,omitempty"`
	Capacity int    `json:"capacity,omitempty"`
}

// Who is a keeper as they were at a line.
type Who struct {
	Keeper string `json:"keeper"`
	Level  int    `json:"level"`
	Weapon string `json:"weapon"`
	// WeaponLevel is their level with that weapon.
	WeaponLevel int `json:"weapon_level,omitempty"`
}

// Where is a place of the world.
type Where struct {
	Place string     `json:"place"`
	Pos   [3]float64 `json:"pos"`
}

// Presence is EventJoin and EventLeave.
type Presence struct {
	Head
	Who
}

// How a fight ended.
const (
	EndWon  = "won"  // every creature in it was beaten
	EndAway = "away" // the last of them got away, and the others were beaten
	EndFell = "fell" // every keeper in it was down
	EndLeft = "left" // it stopped with creatures and keepers still up
)

// Fight is EventFight: the keepers and the creatures that hit one another, to
// the last blow of it. T and At are when it was over.
type Fight struct {
	Head
	Where
	Secs    float64   `json:"secs"`
	End     string    `json:"end"`
	Keepers []Fighter `json:"keepers"`
	Foes    []Foe     `json:"foes"`
}

// Fighter is a keeper's part in a fight.
type Fighter struct {
	Who
	Gave   int `json:"gave"`   // the health they took from the creatures
	Took   int `json:"took"`   // the health they lost
	Lowest int `json:"lowest"` // the least health they had
	Most   int `json:"most"`   // and the most they can have
	Hits   int `json:"hits"`   // the hits they landed
	Struck int `json:"struck"` // the hits that landed on them
	Dodges int `json:"dodges"`
	Blocks int `json:"blocks"`
	Falls  int `json:"falls"`
	// Away and Above are how far from the creature they stood when their
	// hits landed, and how far over it, both in blocks and on average.
	Away  float64 `json:"away"`
	Above float64 `json:"above"`
	// Skills counts the blows they started, by the skill's name.
	Skills map[string]int `json:"skills,omitempty"`
}

// Foe is the creatures of one kind and level in a fight.
type Foe struct {
	Name    string `json:"name"`
	Level   int    `json:"level"`
	Count   int    `json:"count"`
	Beaten  int    `json:"beaten"`
	Health  int    `json:"health"` // of all of them, when whole
	Left    int    `json:"left"`   // of all of them, at the end
	Attacks int    `json:"attacks"`
	Landed  int    `json:"landed"` // how often an attack hit a keeper
}

// Fall is EventFall: a keeper's health was gone.
type Fall struct {
	Head
	Who
	Where
	By      string `json:"by"`
	ByLevel int    `json:"by_level"`
	Harm    int    `json:"harm"` // of the last hit
}

// Scene is a playtest scene (#624): what comes after it was played in it.
type Scene struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Level  int    `json:"level"`
	Weapon string `json:"weapon"`
	// Ask is what the tester is asked afterwards.
	Ask []string `json:"ask,omitempty"`
}

// SceneLine is EventScene.
type SceneLine struct {
	Head
	Who
	Scene Scene `json:"scene"`
}

// XP is EventXP, with the level after it.
type XP struct {
	Head
	Who
	Place string `json:"place"`
	XP    int    `json:"xp"`
	For   string `json:"for"`
	// Up says that it brought a level.
	Up bool `json:"up,omitempty"`
}

// Loot is EventLoot.
type Loot struct {
	Head
	Who
	Place string   `json:"place"`
	Items []string `json:"items"`
}

// What became of a quest's step.
const (
	QuestOn    = "on"    // the step they were at when they joined
	QuestTaken = "taken" // the quest began, at this step
	QuestStep  = "step"  // the step before is done, and this one began
	QuestDone  = "done"  // the quest ended
	QuestNudge = "nudge" // the first hint of the step showed
	QuestShow  = "show"  // the last hint showed
)

// Quest is EventQuest.
type Quest struct {
	Head
	Who
	Quest string `json:"quest"`
	Step  string `json:"step,omitempty"`
	Act   string `json:"act"`
}

// MomentsFile is where a player's game writes its slow moments, apart from
// the marks, so that many of them never push a mark out.
const MomentsFile = "moments.jsonl"

// Slow is EventSlow: a few seconds in which the game was slow.
type Slow struct {
	Event   string     `json:"event"`
	At      time.Time  `json:"at"`
	Seed    uint32     `json:"seed"`
	Server  float64    `json:"server,omitempty"`
	Keeper  string     `json:"keeper"`
	Realm   string     `json:"realm"`
	Place   string     `json:"place"`
	Pos     [3]float64 `json:"pos"`
	Secs    float64    `json:"secs"`     // how long was looked at
	FPS     int        `json:"fps"`      // on average
	WorstMS int        `json:"worst_ms"` // the longest frame
}

// The files of the player's own computer, in Folder of the Emberkeep folder.
const MarksFile = "marks.jsonl"

// Mark is a moment a player marked, as it was when they pressed the key.
type Mark struct {
	Event string    `json:"event"`
	ID    string    `json:"id"`
	At    time.Time `json:"at"`
	// Seed is the world's, and Server the server's own clock in seconds:
	// they find the world's journal and the moment in it, also when the
	// clocks of two computers differ.
	Seed   uint32  `json:"seed"`
	Server float64 `json:"server,omitempty"`

	Keeper string     `json:"keeper"`
	Realm  string     `json:"realm"`
	Place  string     `json:"place"`
	Pos    [3]float64 `json:"pos"`
	Facing float64    `json:"facing"` // the way the body looks, in radians

	Level  int    `json:"level"`
	Weapon string `json:"weapon"`
	Health int    `json:"health"`
	Most   int    `json:"most"`
	Fight  bool   `json:"fight,omitempty"` // a fight was on

	Quest     string `json:"quest,omitempty"`
	Step      string `json:"step,omitempty"`
	Objective string `json:"objective,omitempty"`

	Scene *Scene `json:"scene,omitempty"` // the playtest scene it was in

	Near    []Near `json:"near,omitempty"`
	FPS     int    `json:"fps"`
	Version string `json:"version"`
	Picture string `json:"picture"` // the file beside this one
}

// Near is a creature close by.
type Near struct {
	Name   string  `json:"name"`
	Level  int     `json:"level"`
	Health int     `json:"health"`
	Most   int     `json:"most"`
	Away   float64 `json:"away"` // in blocks
}

// Note is what was typed about a mark.
type Note struct {
	Event string    `json:"event"`
	ID    string    `json:"id"` // the mark's
	At    time.Time `json:"at"`
	Text  string    `json:"text"`
}

// MarkID gives the id of a mark made at a moment. Ids sort by when they were
// made, and the picture of one is named after it.
func MarkID(at time.Time) string { return at.UTC().Format("20060102-150405.000") }

// PictureName gives the file of a mark's picture.
func PictureName(id string) string { return "mark-" + id + ".jpg" }
