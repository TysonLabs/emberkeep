package quest

import (
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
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
	return e.ID == o.ID && e.Done == o.Done && e.Step == o.Step && e.Count == o.Count && slices.Equal(e.Marks, o.Marks) && slices.Equal(e.Choices, o.Choices)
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
	l, ok := with(j.Memories, id)
	j.Memories = l
	return j, ok
}

func (j Journal) Open(id string) (Journal, bool) {
	l, ok := with(j.Opens, id)
	j.Opens = l
	return j, ok
}

func (j Journal) Meet(id string) (Journal, bool) {
	l, ok := with(j.Met, id)
	j.Met = l
	return j, ok
}

func with(l []string, id string) ([]string, bool) {
	i, ok := slices.BinarySearch(l, id)
	if ok {
		return l, false
	}
	return slices.Insert(slices.Clone(l), i, id), true
}

// journalForm is the form of a record Append writes.
const journalForm = 1

// Append adds the journal as a record, for the saved world and the wire:
//
//	the form, 1 if they know it all or 0, the quest followed, then the
//	quests (how many, then each: its id, 1 if done or 0, its step, its
//	count, its marks and its choices), then the Memories, the lasting
//	things and those met
//
// An id is its length and its bytes, and a list how many and then each.
// Numbers are unsigned varints.
func (j Journal) Append(dst []byte) []byte {
	dst = append(binary.AppendUvarint(dst, journalForm), flag(j.KnowsAll))
	dst = appendID(dst, j.Following)
	dst = binary.AppendUvarint(dst, uint64(len(j.Quests)))
	for _, e := range j.Quests {
		dst = append(appendID(dst, e.ID), flag(e.Done))
		dst = binary.AppendUvarint(appendID(dst, e.Step), uint64(e.Count))
		dst = appendIDs(appendIDs(dst, e.Marks), e.Choices)
	}
	return appendIDs(appendIDs(appendIDs(dst, j.Memories), j.Opens), j.Met)
}

func flag(b bool) byte {
	if b {
		return 1
	}
	return 0
}

func appendID(dst []byte, id string) []byte {
	return append(binary.AppendUvarint(dst, uint64(len(id))), id...)
}

func appendIDs(dst []byte, l []string) []byte {
	dst = binary.AppendUvarint(dst, uint64(len(l)))
	for _, id := range l {
		dst = appendID(dst, id)
	}
	return dst
}

// ErrJournal is wrapped by every error about a journal record's bytes.
var ErrJournal = errors.New("quest: not a record of a journal")

// reader reads a journal record and keeps the first fault.
type reader struct {
	b   []byte
	err error
}

func (r *reader) fail(format string, a ...any) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: "+format, append([]any{ErrJournal}, a...)...)
	}
}

func (r *reader) num(most uint64) uint64 {
	n, k := binary.Uvarint(r.b)
	if r.err != nil || k <= 0 || n > most {
		r.fail("a number is missing or over %d", most)
		return 0
	}
	r.b = r.b[k:]
	return n
}

// id reads an id of at most most bytes; "" is one only if none is true.
func (r *reader) id(most int, none bool) string {
	n := int(r.num(uint64(most)))
	if r.err != nil || n == 0 && none {
		return ""
	}
	if len(r.b) < n || !idOK(string(r.b[:n]), most) {
		r.fail("an id is cut short or not one")
		return ""
	}
	id := string(r.b[:n])
	r.b = r.b[n:]
	return id
}

// ids reads a list of at most most ids, each once, and in order if sorted.
func (r *reader) ids(most uint64, long int, sorted bool) []string {
	var l []string
	for i, n := uint64(0), r.num(most); i < n && r.err == nil; i++ {
		id := r.id(long, false)
		if r.err == nil && (sorted && i > 0 && l[i-1] >= id || !sorted && slices.Contains(l, id)) {
			r.fail("%q is out of order or there twice", id)
		}
		l = append(l, id)
	}
	return l
}

// ReadJournal reads a record Append wrote, and gives what is after it. It
// trusts nothing. A quest this game does not have is read as any other: the
// rules leave it alone, and it is there again when its file is.
func ReadJournal(b []byte) (Journal, []byte, error) {
	r := &reader{b: b}
	if form := r.num(1 << 20); r.err == nil && form != journalForm {
		r.fail("it is form %d, and this reads form %d", form, journalForm)
	}
	var j Journal
	j.KnowsAll = r.num(1) == 1
	j.Following = r.id(MaxID, true)
	for i, n := uint64(0), r.num(MaxQuests); i < n && r.err == nil; i++ {
		e := Entry{ID: r.id(MaxID, false), Done: r.num(1) == 1, Step: r.id(MaxID, true), Count: int(r.num(maxTally))}
		e.Marks = r.ids(MaxMarks, maxMark, false)
		e.Choices = r.ids(MaxAnswers, MaxID, false)
		switch {
		case r.err != nil:
		case i > 0 && j.Quests[i-1].ID >= e.ID:
			r.fail("quest %q is out of order or there twice", e.ID)
		case e.Done != (e.Step == ""):
			r.fail("quest %q is done and on a step, or neither", e.ID)
		}
		j.Quests = append(j.Quests, e)
	}
	j.Memories = r.ids(MaxMemories, MaxID, true)
	j.Opens = r.ids(MaxOpens, MaxID, true)
	j.Met = r.ids(MaxMet, MaxID, true)
	if r.err != nil {
		return Journal{}, b, r.err
	}
	return j, r.b, nil
}
