package quest

import (
	"errors"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/record"
)

// Journal is a keeper's own record of the quests (#461): what they took,
// where they are in each, and what lasts of it. The weapon types a quest
// unlocked are in their progress (progress.Weapon.Unlocked) and the
// keepsakes in their gear (gear.Piece.Keepsake), each in one place only.
// The server keeps it in the saved world. A Journal is never changed in
// place: every change gives a new one, so it can be shared with snapshots.
type Journal struct {
	// Quests are those taken or done, in id order, each once.
	Quests []Entry
	// Following is the quest whose objective shows, "" for none.
	Following string
	// Memories are the Memories found, Opens the lasting things a quest gave
	// (Rewards.Opens), and Met those of the cast who are awake for this
	// keeper: ids in order, each once.
	Memories, Opens, Met []string
	// KnowsAll says that the keeper told Pip "I know all this!" and has the
	// four basic weapons without the lessons.
	KnowsAll bool
}

// Entry is a quest a keeper took.
type Entry struct {
	ID   string
	Done bool
	// Step is the id of the step they are on, "" once the quest is done. It
	// is an id, not a number, so that a quest may be given a step more.
	Step string
	// Count is how much of the step is done: things found, foes calmed.
	Count int
	// Marks are which things of the step are done (Prop.Mark), in the order
	// they were, each once.
	Marks []string
	// Choices are the answers given in the quest's talks, in the order they
	// were, for later talks to remember.
	Choices []string
	// Did are the ids of steps further on that are done already, in the order
	// they were: of a group that may be done in any order (Step.AnyOrder).
	Did []string
	// At is where the keeper built what a build step of the quest asked for,
	// as a cell of the land; none is all 0. It stays when the quest is done,
	// for those who come to visit it.
	At [3]int
}

// Limits a record is checked against.
const (
	MaxQuests   = 256
	MaxMarks    = 64
	MaxChoices  = 6  // the most answers of one talk
	MaxAnswers  = 64 // the most answers an Entry keeps
	MaxMemories = 512
	MaxOpens    = 256
	MaxMet      = 64
	maxMark     = MaxID + 3 // an id, _ and a spot
	maxTally    = 1 << 20
)

// same says whether two entries hold the same.
func (e Entry) same(o Entry) bool {
	return e.ID == o.ID && e.Done == o.Done && e.Step == o.Step && e.Count == o.Count && slices.Equal(e.Marks, o.Marks) && slices.Equal(e.Choices, o.Choices) && slices.Equal(e.Did, o.Did) && e.At == o.At
}

// Equal says whether two journals hold the same.
func (j Journal) Equal(o Journal) bool {
	return slices.EqualFunc(j.Quests, o.Quests, Entry.same) && j.Following == o.Following && slices.Equal(j.Memories, o.Memories) &&
		slices.Equal(j.Opens, o.Opens) && slices.Equal(j.Met, o.Met) && j.KnowsAll == o.KnowsAll
}

func (j Journal) find(id string) (int, bool) {
	return slices.BinarySearchFunc(j.Quests, id, func(e Entry, id string) int { return strings.Compare(e.ID, id) })
}

// Quest gives a quest the keeper took, and whether they did.
func (j Journal) Quest(id string) (Entry, bool) {
	if i, ok := j.find(id); ok {
		return j.Quests[i], true
	}
	return Entry{}, false
}

// Done says whether the keeper has done a quest.
func (j Journal) Done(id string) bool { e, _ := j.Quest(id); return e.Done }

// With gives the journal with a quest's entry in place of the one it had,
// or added.
func (j Journal) With(e Entry) Journal {
	i, ok := j.find(e.ID)
	j.Quests = slices.Clone(j.Quests)
	if ok {
		j.Quests[i] = e
	} else {
		j.Quests = slices.Insert(j.Quests, i, e)
	}
	return j
}

// Remember, Open and Meet give the journal with a Memory, a lasting thing
// or one of the cast added, and whether it is new.
func (j Journal) Remember(id string) (Journal, bool) {
	l, ok := record.With(j.Memories, id)
	j.Memories = l
	return j, ok
}

func (j Journal) Open(id string) (Journal, bool) {
	l, ok := record.With(j.Opens, id)
	j.Opens = l
	return j, ok
}

func (j Journal) Meet(id string) (Journal, bool) {
	l, ok := record.With(j.Met, id)
	j.Met = l
	return j, ok
}

// journalForm is the form of a record Append writes. Form 2 (#470) has each
// quest's steps done out of turn, and form 3 (#472) where what was built for it
// is; an older record has none.
const journalForm = 3

// Append adds the journal as a record, for the saved world and the wire:
//
//	the form, 1 if they know it all or 0, the quest followed, then the
//	quests (how many, then each: its id, 1 if done or 0, its step, its
//	count, its marks, its choices,
//	the steps done out of turn and where it was built), then the Memories, the lasting
//	things and those met
func (j Journal) Append(dst []byte) []byte {
	dst = record.Text(record.Flag(record.Num(dst, journalForm), j.KnowsAll), j.Following)
	dst = record.Num(dst, uint64(len(j.Quests)))
	for _, e := range j.Quests {
		dst = record.Text(record.Flag(record.Text(dst, e.ID), e.Done), e.Step)
		dst = record.Texts(record.Texts(record.Texts(record.Num(dst, uint64(e.Count)), e.Marks), e.Choices), e.Did)
		dst = record.Num(dst, uint64(e.At[0]), uint64(e.At[1]), uint64(e.At[2]))
	}
	return record.Texts(record.Texts(record.Texts(dst, j.Memories), j.Opens), j.Met)
}

// ErrJournal is wrapped by every error about a journal record's bytes.
var ErrJournal = errors.New("quest: not a record of a journal")

// ReadJournal reads a record Append wrote, and gives what is after it. It
// trusts nothing. A quest this game does not have is read as any other: the
// rules leave it alone, and it is there again when its file is.
func ReadJournal(b []byte) (Journal, []byte, error) {
	r := &record.Reader{B: b, Kind: ErrJournal}
	form := r.Form(journalForm)
	j := Journal{KnowsAll: r.Flag(), Following: r.ID(MaxID, true)}
	for i, n := uint64(0), r.Num(MaxQuests); i < n && r.Err == nil; i++ {
		e := Entry{ID: r.ID(MaxID, false), Done: r.Flag(), Step: r.ID(MaxID, true), Count: int(r.Num(maxTally))}
		e.Marks = r.IDs(MaxMarks, maxMark, false)
		e.Choices = r.IDs(MaxAnswers, MaxID, false)
		if form >= 2 {
			e.Did = r.IDs(MaxSteps, MaxID, false)
		}
		if form >= 3 {
			for k := range e.At {
				e.At[k] = int(r.Num(maxTally))
			}
		}
		switch {
		case r.Err != nil:
		case i > 0 && j.Quests[i-1].ID >= e.ID:
			r.Fail("quest %q is out of order or there twice", e.ID)
		case e.Done != (e.Step == ""):
			r.Fail("quest %q is done and on a step, or neither", e.ID)
		}
		j.Quests = append(j.Quests, e)
	}
	j.Memories = r.IDs(MaxMemories, MaxID, true)
	j.Opens = r.IDs(MaxOpens, MaxID, true)
	j.Met = r.IDs(MaxMet, MaxID, true)
	if r.Err != nil {
		return Journal{}, b, r.Err
	}
	return j, r.B, nil
}
