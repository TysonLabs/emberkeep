package questprop

import (
	"fmt"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/quest"
)

// The sights and sounds of a quest's steps (#473): who sings when, a picture
// that shows over their head, rings of light. They stand beside the models,
// under "cues", by the quest's id. They change nothing in a quest: the game
// plays them for each keeper as their own step goes, and what can be heard
// can be seen too.

// Cue is one sight or sound, or both.
type Cue struct {
	// Step is the step it belongs to. On is what begins it: "" as the step
	// begins, "done" as it is done, or the id of a prop, as one of it is done
	// in the step, and Spot the only one of these, from 1.
	Step string `json:"step"`
	On   string `json:"on,omitempty"`
	Spot int    `json:"spot,omitempty"`
	// After is how long after that it comes, in seconds.
	After float64 `json:"after,omitempty"`
	// Sound is an event of data/audio.
	Sound string `json:"sound,omitempty"`
	// It is over the head of Who of the cast, or at a place; without either
	// it is the keeper's own.
	Who string       `json:"who,omitempty"`
	At  *quest.Place `json:"at,omitempty"`
	// Piece shows there for Seconds, Times as large as it is made, and always
	// turns to the keeper.
	Piece   string  `json:"piece,omitempty"`
	Seconds float64 `json:"seconds,omitempty"`
	Times   float64 `json:"times,omitempty"`
	// Rings are rings of warm light that widen there, one after another: how
	// wide each gets, in blocks.
	Rings []float64 `json:"rings,omitempty"`
	// Look says that the camera looks there as it comes, if the keeper stands.
	Look bool `json:"look,omitempty"`
	// Mood is the music's from this step until the step Until begins.
	Mood  string `json:"mood,omitempty"`
	Until string `json:"until,omitempty"`
}

// CueDone is On for as the step is done.
const CueDone = "done"

// Cues are the cues of the quests, by their ids.
type Cues map[string][]Cue

// Check says what is wrong in the cues of a book's quests. sound and piece
// say whether the game has one by a name.
func (c Cues) Check(b *quest.Book, sound, piece func(string) bool) (errs []error) {
	for id, cues := range c {
		q := b.Quest(id)
		if q == nil {
			errs = append(errs, fmt.Errorf("cues: there is no quest %q", id))
			continue
		}
		for i, u := range cues {
			bad := func(what string) { errs = append(errs, fmt.Errorf("cues: %s[%d]: %s", id, i+1, what)) }
			if q.Step(u.Step) < 0 {
				bad("there is no step " + u.Step)
			}
			if u.Until != "" && q.Step(u.Until) < 0 {
				bad("there is no step " + u.Until)
			}
			if _, ok := q.Prop(u.On); u.On != "" && u.On != CueDone && !ok {
				bad("there is no prop " + u.On)
			}
			if u.Sound != "" && !sound(u.Sound) {
				bad("there is no sound " + u.Sound)
			}
			if u.Piece != "" && (!piece(u.Piece) || !(u.Seconds > 0)) {
				bad("there is no piece " + u.Piece + ", or no time for it")
			}
			if _, ok := b.Cast.Member(u.Who); u.Who != "" && !ok {
				bad("nobody is " + u.Who)
			}
			if u.Sound == "" && u.Piece == "" && len(u.Rings) == 0 && u.Mood == "" {
				bad("it is nothing")
			}
			if !(u.After >= 0 && u.After <= 60 && u.Seconds >= 0 && u.Seconds <= 60 && u.Times >= 0 && u.Times <= 8) || slices.ContainsFunc(u.Rings, func(r float64) bool { return !(r > 0 && r <= 40) }) {
				bad("a time or a size is out of range")
			}
		}
	}
	return errs
}
