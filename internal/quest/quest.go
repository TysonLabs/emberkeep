// Package quest is the quests (#460): the form of a quest file and of the
// cast file, and a keeper's Journal, the record of what they have taken and
// done. The files are in data/quests, one for each quest, and are read
// strictly: a mistake stops the read with a message that says where it is.
// docs/quests.md has the formats.
//
// It is the contract of #461. The rules that move a journal on are in
// play.go and the set pieces in scene.go (#462). The checks of a whole set of quests (that every place, prop and
// creature is there, that a quest can be finished) are #465's.
//
// It does not use the graphics library.
package quest

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/record"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Dir is where the files are, in the data folder, and CastFile the cast's.
const (
	Dir      = "quests"
	CastFile = "cast.json"
)

// version is the version of the files this code reads.
const version = 1

// Limits of what a file may hold.
const (
	MaxID            = record.MaxID // the most bytes of an id
	MaxObjective     = 8            // the most words of an objective
	MaxText          = 160          // the most characters of a line of talk or a hint
	MaxAnswer        = 48           // the most characters of a choice
	MaxSteps         = 40           // the most steps of a quest
	maxName          = 48
	maxObjectiveText = 80 // the most characters of an objective
	maxCount         = 99
	maxMemories      = 3
	maxTough         = 40
)

// IDOK says whether id is one: 1 to MaxID of a to z, 0 to 9 and _, starting
// with a letter.
func IDOK(id string) bool { return record.IDOK(id) }

// Chapters are the parts of the story, in the order the quest log shows
// them.
var Chapters = []Chapter{
	{"lessons", "Pip's Lessons"},
	{"household", "The Household Wakes"},
	{"odd_jobs", "Odd Jobs"},
	{"room", "Room for One More"},
	{"warm_thing", "The Warm Thing Under the Mountain"},
}

// Chapter is a part of the story: its id in a quest file, and its name.
type Chapter struct{ ID, Name string }

// Quest is a quest file.
type Quest struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Chapter string `json:"chapter"`
	// Order is its place in its chapter in the quest log, from 1.
	Order int `json:"order"`
	// Giver is who in the cast gives it.
	Giver string `json:"giver"`
	Icon  string `json:"icon"`
	// IconDone is its picture once it is done, for one whose picture would
	// tell the end of it; "" for Icon.
	IconDone string `json:"icon_done,omitempty"`
	Needs    Needs  `json:"needs"`
	// Props are the things of the quest, seen by the keepers on it only.
	Props []Prop `json:"props,omitempty"`
	Talks []Talk `json:"talks"`
	Steps []Step `json:"steps"`
	// Rewards are given once, as the last step ends.
	Rewards Rewards `json:"rewards"`
	// Memories are the 1 to 3 Memories it gives.
	Memories []Memory `json:"memories"`
	// LeadsTo is a quest a keeper who followed this one is on at once when it
	// is done: the story goes on where they stand. "" is none.
	LeadsTo string `json:"leads_to,omitempty"`

	home bool // it has the words of a Home world (Book.Home)
}

// Teller is who a quest is about, and who tells its Memories: the one who
// takes a seat by it, else its giver.
func (q *Quest) Teller() string {
	if len(q.Rewards.Seats) > 0 {
		return q.Rewards.Seats[0]
	}
	return q.Giver
}

// Needs is what a keeper must have before they may take a quest.
type Needs struct {
	Quests []string `json:"quests,omitempty"` // quests done
	Any    []string `json:"any,omitempty"`    // quests of which one is done
	Level  int      `json:"level,omitempty"`  // the least keeper level
	Weapon string   `json:"weapon,omitempty"` // a weapon type unlocked, by its id
}

// Prop is a kind of thing a quest has. Each of its spots is one of them.
type Prop struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Home  string `json:"home,omitempty"` // its name in a Home world (home.go)
	Model string `json:"model"`
	// Keep is what of the Keep's own it is, one of keepThings.
	Keep  string `json:"keep,omitempty"`
	Spots []Spot `json:"spots"`
}

// Mark names one of a prop's things, by its spot from 1: how the journal
// keeps which were found, used or brought.
func (p Prop) Mark(spot int) string { return fmt.Sprintf("%s_%d", p.ID, spot) }

// Spot is where one of a prop's things is.
type Spot struct {
	Place Place `json:"place"`
	// Does is something it does, "" for nothing: "hops_away" as a keeper
	// comes near, until it is caught.
	Does string `json:"does,omitempty"`
	// Behind is the lever or the lock that opens the way to it: the mark is
	// there until that is open.
	Behind *Place `json:"behind,omitempty"`
	// When says for whom it is there (when.go).
	When *When `json:"when,omitempty"`
}

// Place is a place in the world: a point In somewhere, or Near someone or
// something. Within is how near counts, in blocks.
type Place struct {
	// In says from where At is counted, or what the place is as a whole.
	In string `json:"in,omitempty"`
	// ID is the dungeon, with InDungeon, a hidden room of the Keep, with
	// InKeep, in place of At, or a part of a build, with InBuild.
	ID string `json:"id,omitempty"`
	// At is the point, in blocks.
	At *[3]float64 `json:"at,omitempty"`
	// Near is one of the cast, by their id.
	Near   string  `json:"near,omitempty"`
	Within float64 `json:"within,omitempty"`
}

// Where a Place may be In.
const (
	InKeep    = "keep"    // At is from the Keep's middle at the Crag's top, as in keep.json
	InHearth  = "hearth"  // At is from the keeper's own hearth; none is the hearth itself
	InOwnLand = "land"    // anywhere on the keeper's own land: no At
	InScene   = "scene"   // At is from the lowest corner of the quest's scene
	InGrounds = "grounds" // At is a place in the training grounds
	InDungeon = "dungeon" // the start of the dungeon ID: no At
	InBuild   = "build"   // part ID of what the keeper built for the quest; At is from there, and may be left out
)

// DefaultWithin is how near a Place counts when its file does not say.
const DefaultWithin = 4.0

// Reach gives how near the place counts, in blocks.
func (p Place) Reach() float64 {
	if p.Within > 0 {
		return p.Within
	}
	return DefaultWithin
}

// Talk is a talk: what is said, a bubble a line, and at its end the answers
// a keeper may give. A talk can always be skipped.
type Talk struct {
	ID      string   `json:"id"`
	Lines   []Line   `json:"lines"`
	Choices []Choice `json:"choices,omitempty"`
}

// You is the Who of a line the keeper says.
const You = "you"

// Line is one bubble: at most two short sentences.
type Line struct {
	Who  string `json:"who"` // one of the cast, or You
	Text string `json:"text"`
	// Home is the text in a Home world (home.go), with a recording of its own.
	Home string `json:"home,omitempty"`
	// Clip is a movement the speaker makes with it: laugh, think, point...
	Clip string `json:"clip,omitempty"`
	// More says that only "Tell me more" shows it: the extra lore.
	More bool `json:"more,omitempty"`
	// Speech is the spoken line's id (docs/speech.md), once it is recorded.
	Speech string `json:"speech,omitempty"`
	// Wait is a pause before it, in seconds. Cue is a sound event with it,
	// and Picture an icon at the edge of the screen.
	Wait    float64 `json:"wait,omitempty"`
	Cue     string  `json:"cue,omitempty"`
	Picture string  `json:"picture,omitempty"`
	// When says who hears it (when.go).
	When *When `json:"when,omitempty"`
}

// Choice is an answer. None is wrong.
type Choice struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	// Then is the talk that follows, "" for none.
	Then string `json:"then,omitempty"`
	// If is a quest the keeper must have done to be offered it.
	If string `json:"if,omitempty"`
}

// Memory is a memory of a giant's: a part of the story.
type Memory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Text string `json:"text"`
}

// Rewards are what a quest gives.
type Rewards struct {
	XP      int `json:"xp"`
	Essence int `json:"essence,omitempty"`
	// Weapon is a weapon type it unlocks, by its id, with a first weapon.
	Weapon string `json:"weapon,omitempty"`
	// Keepsake is a keepsake's id (#466).
	Keepsake string `json:"keepsake,omitempty"`
	// Surprise says that the keepsake is not named before the quest is done:
	// its name would tell the end of it.
	Surprise bool `json:"surprise,omitempty"`
	// Opens are the ids of lasting things: a shortcut, a look, a decoration.
	Opens []string `json:"opens,omitempty"`
	// Seats are those of the cast who take their seat in the Great Hall.
	Seats []string `json:"seats,omitempty"`
}

// Step is one objective. Its kind's own data is in the field of that name,
// and no other kind's field is there.
type Step struct {
	ID   string `json:"id"`
	Kind string `json:"kind"`
	// Objective is what to do, in at most 8 plain words, and Icon its
	// picture.
	Objective string `json:"objective"`
	Icon      string `json:"icon"`
	// Home is what of its words is other in a Home world (home.go).
	Home *HomeWords `json:"home,omitempty"`
	// Marker is where the gold mark shows, when it is not where the kind's
	// own data says.
	Marker *Place `json:"marker,omitempty"`
	// Before and After are talks as the step starts and as it is done.
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Hints  Hints  `json:"hints"`
	// Lend is a weapon type the keeper may hold while the step lasts.
	Lend string `json:"lend,omitempty"`
	// In is the set piece the step takes place in (a file in scenes/), for a
	// step that is not a scene itself; "" for the world, or for the quest's
	// nearest scene when a place of the step is in "scene".
	In string `json:"in,omitempty"`

	// Says are talks in the middle of the step, People those who are
	// elsewhere while it lasts, and Look where the camera looks as it starts,
	// one after the other (more_people.go).
	Says   []Say    `json:"says,omitempty"`
	People []Person `json:"people,omitempty"`
	Look   []Place  `json:"look,omitempty"`
	// LookAfter is how many seconds into the step the camera begins to look,
	// and LookFor how long it looks at each place, 0 for the time any takes.
	LookAfter float64 `json:"look_after,omitempty"`
	LookFor   float64 `json:"look_for,omitempty"`
	// Picture is an icon that hangs in the corner of the screen while it
	// lasts: the house to find, the order of the ropes (more_things.go).
	Picture string `json:"picture,omitempty"`
	// Own says that each friend does their own: nothing of it is shared.
	// AnyOrder is a name that steps in a row share when they may be done in
	// any order (Entry.Did). TellAll tells the whole server as it is done
	// (more_scenes.go).
	Own      bool   `json:"own,omitempty"`
	AnyOrder string `json:"any_order,omitempty"`
	TellAll  bool   `json:"tell_all,omitempty"`
	// When says who has it to do: the others go on to the next (when.go).
	When *When `json:"when,omitempty"`

	Talk       *TalkTo     `json:"talk,omitempty"`
	Go         *Go         `json:"go,omitempty"`
	Find       *Find       `json:"find,omitempty"`
	Carry      *Carry      `json:"carry,omitempty"`
	Use        *Use        `json:"use,omitempty"`
	Order      *Order      `json:"order,omitempty"`
	Match      *Match      `json:"match,omitempty"`
	Defeat     *Defeat     `json:"defeat,omitempty"`
	Protect    *Protect    `json:"protect,omitempty"`
	Follow     *Follow     `json:"follow,omitempty"`
	Chase      *Chase      `json:"chase,omitempty"`
	WearOrHold *WearOrHold `json:"wear_or_hold,omitempty"`
	Build      *Build      `json:"build,omitempty"`
	Choose     *Choose     `json:"choose,omitempty"`
	Scene      *Scene      `json:"scene,omitempty"`
}

// Picture gives the quest's picture for who has done it, or not yet.
func (q *Quest) Picture(done bool) string {
	if done && q.IconDone != "" {
		return q.IconDone
	}
	return q.Icon
}

// Hints come by themselves: Nudge after 90 seconds without progress, and
// Show, the answer, after 3 minutes.
type Hints struct {
	Nudge string `json:"nudge"`
	Show  string `json:"show"`
}

// The kinds of a step.
const (
	KindTalk       = "talk"
	KindGo         = "go"
	KindFind       = "find"
	KindCarry      = "carry"
	KindUse        = "use"
	KindOrder      = "order"
	KindMatch      = "match"
	KindDefeat     = "defeat"
	KindProtect    = "protect"
	KindFollow     = "follow"
	KindChase      = "chase"
	KindWearOrHold = "wear_or_hold"
	KindBuild      = "build"
	KindChoose     = "choose"
	KindScene      = "scene"
)

// Kinds are every kind of step.
var Kinds = []string{KindTalk, KindGo, KindFind, KindCarry, KindUse, KindOrder, KindMatch, KindDefeat, KindProtect, KindFollow,
	KindChase, KindWearOrHold, KindBuild, KindChoose, KindScene}

// TalkTo is done when the keeper has had a talk with one of the cast.
type TalkTo struct {
	Who  string `json:"who"`
	Talk string `json:"talk"`
}

// Go is done when the keeper is at a place.
type Go struct {
	To Place `json:"to"`
	// Any are other places that do as well, and Through those to pass before
	// it, in order: each counts.
	Any     []Place `json:"any,omitempty"`
	Through []Place `json:"through,omitempty"`
	// Jumps is how often to jump there, and Still how many seconds to stand
	// there without moving.
	Jumps int     `json:"jumps,omitempty"`
	Still float64 `json:"still,omitempty"`
	// Lights is the prop of the lamps on the way: one for each of Through and
	// the last for To, lit as the keeper is there. Back says that who falls is
	// at once back at the last of these places (more_trail.go).
	Lights string `json:"lights,omitempty"`
	Back   bool   `json:"back,omitempty"`
	// Quiet says that everybody goes on tiptoe, and holds no weapon
	// (more_feast.go).
	Quiet bool `json:"quiet,omitempty"`
}

// Find is done when Count of a prop's things are found.
type Find struct {
	Prop  string `json:"prop"`
	Count int    `json:"count"`
}

// Carry is done when Count of a prop's things are brought to a place.
type Carry struct {
	Prop  string `json:"prop"`
	Count int    `json:"count"`
	To    Place  `json:"to"`
	// Round are those of the cast it goes to one after the other before To:
	// each who is awake for the keeper, and the last three at the least.
	Round []string `json:"round,omitempty"`
	// How is how it is carried, one of carryHows: asleep on the arm, or worn,
	// with the keeper in it.
	How string `json:"how,omitempty"`
	// Turns is how many quarters it must be turned to fit, and Flip that it
	// must be turned over too.
	Turns int  `json:"turns,omitempty"`
	Flip  bool `json:"flip,omitempty"`
}

// Use is done when Count of a prop's things are used: a lever pulled, a
// brazier lit, a bell rung.
type Use struct {
	Prop  string `json:"prop"`
	Count int    `json:"count"`
	// Hit is there for a thing that is used by hitting it with a weapon: a
	// hat that is shot off, a pot that is slammed.
	Hit *Hit `json:"hit,omitempty"`
	// Calls is there for a lantern that calls the Old Keeper: it is used by
	// holding the lantern's key, as in a fight (#485), and each step before
	// it with a Hit lights an equal part of it.
	Calls bool `json:"calls,omitempty"`
	// Wakes is the giant whose cold brazier it is: they wait at this thing,
	// asleep, and are awake as the step is done, and not before.
	Wakes string `json:"wakes,omitempty"`
	// OneByOne shows one of the things at a time.
	OneByOne bool `json:"one_by_one,omitempty"`
	// Beat is how many seconds a ring takes to close on it: a press counts
	// as it closes, and after the Show hint at any time.
	Beat float64 `json:"beat,omitempty"`
	// Hold is how many seconds the key is held. Pressing it again and again
	// does too.
	Hold float64 `json:"hold,omitempty"`
	// Aim is the prop of the mirrors that throw a ray on the things: one the
	// ray touches is used. Mirrors is how many of them, from the first.
	Aim     string `json:"aim,omitempty"`
	Mirrors int    `json:"mirrors,omitempty"`
}

// Hit is a blow a thing wants. After the Show hint any blow will do, and the
// use key as well.
type Hit struct {
	// Weapon is the weapon type, "" for any.
	Weapon string `json:"weapon,omitempty"`
	// Skill is the skill's place: 0 for the basic attack, 1 to 4 for the
	// weapon's first four. Left out, any will do.
	Skill *int `json:"skill,omitempty"`
	// Draw is how far a drawn shot must be drawn, from 0 to 1 (the whole way).
	Draw float64 `json:"draw,omitempty"`
}

// Order is done when a prop's things are used in the right order: Spots are
// the spots, from 1. A wrong one starts the row again, and fails nothing.
type Order struct {
	Prop  string `json:"prop"`
	Spots []int  `json:"spots"`
	// Keeps says that a wrong one starts again from there and not from the
	// first. Foes come between two right ones, a turn of them each time.
	Keeps bool `json:"keeps,omitempty"`
	// Back says that a wrong one undoes only the last right one, as a door
	// that shuts beside the one a keeper tries.
	Back bool  `json:"back,omitempty"`
	Foes []Foe `json:"foes,omitempty"`
}

// Match is done when each prop's thing is in its right place.
type Match struct {
	Pairs []Pair `json:"pairs"`
}

// Pair is a prop and where it belongs.
type Pair struct {
	Prop string `json:"prop"`
	To   Place  `json:"to"`
}

// Defeat is done when the foes at a place are calmed.
type Defeat struct {
	Foes []Foe `json:"foes"`
	At   Place `json:"at"`
	// Dodges makes it a step about getting out of the way: it is done when
	// the keeper was that often out of a danger shape that was under them.
	// The foes come again and do not count, until the answer was shown.
	Dodges int `json:"dodges,omitempty"`
	// Also are more places: the foes are shared out over At and these.
	Also []Place `json:"also,omitempty"`
}

// Foe is a kind of creature, as in the wards' file, and how many. Name is
// what the health bar calls it, for one that is special to the quest.
type Foe struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	// Name is who it is, when it is somebody: one of the cast by their name
	// is drawn as themselves, grown big with their bad mood.
	Name string `json:"name,omitempty"`
	// Tough is how many times the health of its kind it has, 0 for once.
	Tough float64 `json:"tough,omitempty"`
	// Friends is how many more come for each friend of the party.
	Friends int `json:"friends,omitempty"`
	// Barks is how many seconds it only stands and looks at a keeper before
	// it may attack, counted from the end of a talk that is open. The next of
	// its turn waits barkNext longer, and one that is hit waits no more.
	Barks float64 `json:"barks,omitempty"`
}

// maxBarks is the longest a creature may wait with its first attack.
const maxBarks = 20

// Protect is done when the waves that come for someone are calmed. Whoever
// it is may be upset and never harmed.
type Protect struct {
	Who   string  `json:"who"`
	At    Place   `json:"at"`
	Waves [][]Foe `json:"waves"`
}

// Follow is done when the keeper has walked with someone to the end of
// their path.
type Follow struct {
	Who string `json:"who,omitempty"`
	// Prop is a thing that leads the way in place of Who: a ball that rolls,
	// and grows on the way (more_trail.go).
	Prop string  `json:"prop,omitempty"`
	Path []Place `json:"path"`
	// Also are more who walk along.
	Also []string `json:"also,omitempty"`
}

// Chase is done when the keeper has caught someone or something Catches
// times: one of the cast (Who) or a prop.
type Chase struct {
	Who     string  `json:"who,omitempty"`
	Prop    string  `json:"prop,omitempty"`
	Path    []Place `json:"path"`
	Catches int     `json:"catches"`
}

// WearOrHold is done while the keeper holds a weapon type or wears a
// keepsake: one of the two.
type WearOrHold struct {
	Weapon   string `json:"weapon,omitempty"`
	Keepsake string `json:"keepsake,omitempty"`
}

// Build is done when what is on the keeper's own land passes every check.
type Build struct {
	Checks []BuildCheck `json:"checks"`
	// Counts says that the step counts the things of its one check, and not
	// the checks: 3 of 6 flowers (more_builds.go).
	Counts bool `json:"counts,omitempty"`
}

// BuildCheck is one thing a build needs. It is forgiving on purpose.
type BuildCheck struct {
	// What is one of BuildWhat.
	What string `json:"what"`
	// Count is how many, or for a room how many blocks of floor.
	Count int `json:"count"`
	// Of are the blocks or fittings that count, by their names, for
	// "blocks" and "fittings".
	Of []string `json:"of,omitempty"`
}

// BuildWhat are the things a build may be asked for.
var BuildWhat = []string{"room", "door", "light", "seat", "blocks", "fittings", CheckWayIn, CheckBed, CheckFlowers, CheckSeat, CheckBack}

// Choose is done when the keeper has given one of a talk's answers.
type Choose struct {
	Who  string `json:"who"`
	Talk string `json:"talk"`
}

// Scene is done when the quest's set piece is: a world of its own, as a
// dungeon run is, that only the keepers on the quest are in.
type Scene struct {
	ID string `json:"id"`
	// At is there for a scene that is no set piece: it plays in the world, at
	// this place, and the keeper stays where they are (more_builds.go).
	At *Place `json:"at,omitempty"`
	// Seconds is how long it plays, 0 for as long as its set piece's file says.
	Seconds float64 `json:"seconds,omitempty"`
	// Foes are who is in it, for a set piece that is a fight.
	Foes []Foe `json:"foes,omitempty"`
	// Mends are things a fight can be won by being kind to (#468).
	Mends *Mends `json:"mends,omitempty"`
	// Waves is in how many turns the foes come up, 0 for all at once.
	Waves int `json:"waves,omitempty"`
	// Hit is there for a fight that harms nobody: each foe counts once, as
	// this hits it.
	Hit *Hit `json:"hit,omitempty"`
}

// Mends are a prop's things that a healing circle mends, in a scene with
// foes. Each one that is mended takes a share of a foe's bad mood away.
type Mends struct {
	Prop string `json:"prop"`
	// Share is how much of its whole health a foe loses for each, above 0
	// and at most 1.
	Share float64 `json:"share"`
	// Half is a talk said in small bubbles when half of the foes' health is
	// gone, "" for none.
	Half string `json:"half,omitempty"`
}

// Talk gives a talk of the quest by its id.
func (q *Quest) Talk(id string) (Talk, bool) {
	i := slices.IndexFunc(q.Talks, func(t Talk) bool { return t.ID == id })
	if i < 0 {
		return Talk{}, false
	}
	return q.Talks[i], true
}

// Step gives a step's place in the quest by its id, or -1.
func (q *Quest) Step(id string) int {
	return slices.IndexFunc(q.Steps, func(s Step) bool { return s.ID == id })
}

// Prop gives a prop of the quest by its id.
func (q *Quest) Prop(id string) (Prop, bool) {
	i := slices.IndexFunc(q.Props, func(p Prop) bool { return p.ID == id })
	if i < 0 {
		return Prop{}, false
	}
	return q.Props[i], true
}

// Read reads a quest file. name is the file's name, for messages: the
// quest's id must be the file's.
func Read(name string, b []byte) (*Quest, error) {
	q := new(Quest)
	if err := decode(b, q); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := q.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if want := strings.TrimSuffix(path.Base(name), ".json"); q.ID != want {
		return nil, fmt.Errorf("%s: id %q is not the file's name", name, q.ID)
	}
	return q, nil
}

func decode(b []byte, v any) error {
	if _, err := strictjson.Version(b, version); err != nil {
		return err
	}
	return strictjson.Decode(b, v)
}

// Book is the cast and every quest.
type Book struct {
	Cast *Cast
	// Quests are in the quest log's order: by chapter, then by Order.
	Quests []*Quest
	// Stages are the set pieces, by their files' names.
	Stages []*Stage
}

// Quest gives a quest by its id, or nil.
func (b *Book) Quest(id string) *Quest {
	for _, q := range b.Quests {
		if q.ID == id {
			return q
		}
	}
	return nil
}

// Load reads the cast and every quest of a folder, and checks them against
// each other: each speaker is in the cast, each quest needed is there, and
// no quest needs itself, also through others. It gives every fault.
func Load(files fs.FS, dir string) (*Book, []error) {
	var errs []error
	names, err := fs.Glob(files, path.Join(dir, "*.json"))
	if err != nil {
		return nil, []error{err}
	}
	book := &Book{}
	for _, name := range names {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if path.Base(name) == CastFile {
			book.Cast, err = ReadCast(name, b)
		} else {
			var q *Quest
			if q, err = Read(name, b); err == nil {
				book.Quests = append(book.Quests, q)
			}
		}
		if err != nil {
			errs = append(errs, err)
		}
	}
	var wrong []error
	book.Stages, wrong = loadStages(files, dir)
	errs = append(errs, wrong...)
	if book.Cast == nil && len(errs) == 0 {
		errs = append(errs, fmt.Errorf("%s: no %s", dir, CastFile))
	}
	if len(errs) > 0 {
		return nil, errs
	}
	slices.SortStableFunc(book.Quests, func(a, b *Quest) int {
		if c := chapterAt(a.Chapter) - chapterAt(b.Chapter); c != 0 {
			return c
		}
		return a.Order - b.Order
	})
	if errs := book.check(dir); len(errs) > 0 {
		return nil, errs
	}
	return book, nil
}

var written = sync.OnceValue(func() *Book {
	b, errs := Load(data.Quests, Dir)
	if len(errs) > 0 {
		panic(errors.Join(errs...))
	}
	return b
})

func chapterAt(id string) int {
	return slices.IndexFunc(Chapters, func(c Chapter) bool { return c.ID == id })
}

// check checks the files against each other.
func (b *Book) check(dir string) []error {
	var errs []error
	for i, q := range b.Quests {
		bad := func(f string, a ...any) {
			errs = append(errs, fmt.Errorf("%s/%s.json: %s", dir, q.ID, fmt.Sprintf(f, a...)))
		}
		for _, who := range q.speakers() {
			if _, ok := b.Cast.Member(who); !ok {
				bad("%q is not in the cast", who)
			}
		}
		for _, id := range q.Needs.Quests {
			if b.Quest(id) == nil {
				bad("needs.quests: there is no quest %q", id)
			}
		}
		for _, t := range q.Talks {
			for _, c := range t.Choices {
				if c.If != "" && b.Quest(c.If) == nil {
					bad("talk %s: there is no quest %q", t.ID, c.If)
				}
			}
		}
		b.checkWhens(q, bad)
		for _, id := range q.Needs.Any {
			if b.Quest(id) == nil {
				bad("needs.any: there is no quest %q", id)
			}
		}
		if q.LeadsTo != "" {
			if o := b.Quest(q.LeadsTo); o == nil {
				bad("leads_to: there is no quest %q", q.LeadsTo)
			} else if !slices.Contains(o.Needs.Quests, q.ID) {
				bad("leads_to: %s does not need this quest, so it may be done already", q.LeadsTo)
			}
		}
		if i > 0 && b.Quests[i-1].Chapter == q.Chapter && b.Quests[i-1].Order == q.Order {
			bad("order: %s is %d in the chapter too", b.Quests[i-1].ID, q.Order)
		}
		for _, m := range q.Memories {
			for _, o := range b.Quests[:i] {
				if slices.ContainsFunc(o.Memories, func(x Memory) bool { return x.ID == m.ID }) {
					bad("memories: %s gives %q too", o.ID, m.ID)
				}
			}
		}
	}
	if len(errs) > 0 {
		return errs
	}
	// A quest is free when every quest it needs is; one that never comes
	// free needs itself.
	free := map[string]bool{}
	ready := func(q *Quest) bool {
		return !slices.ContainsFunc(q.Needs.Quests, func(id string) bool { return !free[id] }) &&
			(len(q.Needs.Any) == 0 || slices.ContainsFunc(q.Needs.Any, func(id string) bool { return free[id] }))
	}
	for changed := true; changed; {
		changed = false
		for _, q := range b.Quests {
			if !free[q.ID] && ready(q) {
				free[q.ID], changed = true, true
			}
		}
	}
	for _, q := range b.Quests {
		if !free[q.ID] {
			errs = append(errs, fmt.Errorf("%s/%s.json: needs.quests: it can never be taken, as what it needs needs it", dir, q.ID))
		}
	}
	return errs
}

// speakers gives every one of the cast a quest names, each once.
func (q *Quest) speakers() []string {
	out := []string{q.Giver}
	add := func(who string) {
		if who != "" && who != You && !slices.Contains(out, who) {
			out = append(out, who)
		}
	}
	for _, t := range q.Talks {
		for _, l := range t.Lines {
			add(l.Who)
		}
	}
	for _, who := range q.Rewards.Seats {
		add(who)
	}
	q.whens(func(_ string, w *When) { add(w.Awake) })
	q.places(func(_ string, p *Place) { add(p.Near) })
	for _, s := range q.Steps {
		for _, y := range s.Says {
			add(y.Who)
		}
		for _, p := range s.People {
			add(p.Who)
		}
		if s.Carry != nil {
			for _, who := range s.Carry.Round {
				add(who)
			}
		}
		switch {
		case s.Talk != nil:
			add(s.Talk.Who)
		case s.Protect != nil:
			add(s.Protect.Who)
		case s.Follow != nil:
			add(s.Follow.Who)
			for _, who := range s.Follow.Also {
				add(who)
			}
		case s.Chase != nil:
			add(s.Chase.Who)
		case s.Choose != nil:
			add(s.Choose.Who)
		case s.Use != nil:
			add(s.Use.Wakes)
		}
	}
	return out
}

// text checks something a player reads.
func text(at, s string, most int) error {
	switch {
	case strings.TrimSpace(s) != s || s == "":
		return fmt.Errorf("%s: it is empty, or starts or ends with a space", at)
	case !utf8.ValidString(s) || strings.ContainsAny(s, "\n\r\t"):
		return fmt.Errorf("%s: it is not one line of text", at)
	case utf8.RuneCountInString(s) > most:
		return fmt.Errorf("%s: %d characters, and the most is %d", at, utf8.RuneCountInString(s), most)
	}
	return nil
}

func weapon(at, id string) error {
	if _, ok := progress.TypeByID(id); id != "" && !ok {
		return fmt.Errorf("%s: %q is not a weapon type", at, id)
	}
	return nil
}
