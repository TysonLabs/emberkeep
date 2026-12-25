package journal

import "time"

// What a line tells of: the word under "event".
const (
	EventMark = "mark" // a player pressed the mark key
	EventNote = "note" // what they typed about it, afterwards
)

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
