package gear

import (
	"fmt"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// KeepsakesFile is where the keepsakes are, in the data folder.
const KeepsakesFile = "gear/keepsakes.json"

// keepsakesVersion is the version of keepsakes.json this code reads.
const keepsakesVersion = 1

// Keepsake is a named piece a quest gives (#466): a keeper has one of each,
// and it is never broken down or given away. What makes it worth having is
// what it does (Effects), never its numbers: those are an uncommon piece's.
type Keepsake struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// SlotID and LineID are where it is worn and the line it is drawn as.
	// A keepsake is never off its family (OffFamily).
	SlotID string `json:"slot"`
	LineID string `json:"line"`
	// Words say what it does, on its card.
	Words string `json:"words"`
	// Use is how it is used, nil for one that works as long as it is worn.
	Use     *Use     `json:"use,omitempty"`
	Effects []Effect `json:"effects"`

	Slot Slot `json:"-"`
	Line Line `json:"-"`
}

// Use is how a keepsake is used: for Seconds, and again after Wait more.
type Use struct {
	Button  string  `json:"button"` // the words on its button
	Seconds float64 `json:"seconds"`
	Wait    float64 `json:"wait"`
	// Reach is how far from the keeper it may be used, for one that is used
	// at a place; 0 is where the keeper stands.
	Reach float64 `json:"reach_blocks,omitempty"`
	// Party says that only the keeper's party is told.
	Party bool `json:"party,omitempty"`
}

// The kinds of effect a keepsake has.
const (
	EffectLook  = "look"  // Show is seen
	EffectMove  = "move"  // the body moves as Move
	EffectLight = "light" // it lights Blocks round the keeper
	EffectSound = "sound" // Cue is heard; animals within Listen sit down to it
	EffectHelp  = "help"  // friends within Blocks mend Heal every Every seconds, outside a fight
)

// The looks and the moves there are.
var (
	Looks = []string{"flowers", "ghost", "warmth", "mark"}
	Moves = []string{"wobble", "sway"}
)

// Effect is one thing a keepsake does. Each kind has its own fields, and no
// other's.
type Effect struct {
	Kind    string  `json:"kind"`
	Show    string  `json:"show,omitempty"`
	Seconds float64 `json:"seconds,omitempty"` // how long what a look leaves behind lasts
	Move    string  `json:"move,omitempty"`
	Cue     string  `json:"cue,omitempty"`
	Listen  float64 `json:"listen_blocks,omitempty"`
	Blocks  float64 `json:"blocks,omitempty"`
	Heal    int     `json:"heal,omitempty"`
	Every   float64 `json:"every_seconds,omitempty"`
}

// Effect gives a keepsake's first effect of a kind that has show or move
// what ("" for any), and false for none.
func (k *Keepsake) Effect(kind, what string) (Effect, bool) {
	for _, e := range k.Effects {
		if e.Kind == kind && (what == "" || e.Show == what || e.Move == what) {
			return e, true
		}
	}
	return Effect{}, false
}

// maxBlocks is the furthest an effect reaches, and maxSeconds the longest a
// time of one is.
const (
	maxBlocks  = 128
	maxSeconds = 120
)

// ReadKeepsakes reads a keepsakes.json. name is the file's name, for
// messages.
func ReadKeepsakes(name string, b []byte) ([]Keepsake, error) {
	if _, err := strictjson.Version(b, keepsakesVersion); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var f struct {
		Version   int        `json:"$schema_version"`
		Note      string     `json:"note,omitempty"`
		Keepsakes []Keepsake `json:"keepsakes"`
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	seen := map[string]bool{}
	for i := range f.Keepsakes {
		k := &f.Keepsakes[i]
		if err := k.check(); err != nil {
			return nil, fmt.Errorf("%s: keepsakes[%d]%w", name, i, err)
		}
		if seen[k.ID] {
			return nil, fmt.Errorf("%s: keepsakes[%d].id: %q is there twice", name, i, k.ID)
		}
		seen[k.ID] = true
	}
	return f.Keepsakes, nil
}

// check checks a keepsake, and finds its slot and line. Its errors begin
// with the field's name.
func (k *Keepsake) check() error {
	k.Slot, k.Line = Slot(slices.Index(slotIDs[:], k.SlotID)), Line(slices.Index(lineIDs[:], k.LineID))
	switch {
	case !KeepsakeOK(k.ID):
		return fmt.Errorf(".id: %q is not an id", k.ID)
	case k.Name == "" || len(k.Name) > 32:
		return fmt.Errorf(".name: 1 to 32 letters are needed")
	case k.Words == "" || len(k.Words) > 60:
		return fmt.Errorf(".words: 1 to 60 letters are needed")
	case !k.Slot.Armour() && k.Slot != Charm:
		return fmt.Errorf(".slot: %q is not a slot for armour or a charm", k.SlotID)
	case k.Line < Melee || k.Line > Support:
		return fmt.Errorf(".line: %q is not a family's line", k.LineID)
	case len(k.Effects) == 0:
		return fmt.Errorf(".effects: it does nothing")
	}
	if u := k.Use; u != nil {
		switch {
		case k.Slot != Charm:
			return fmt.Errorf(".use: only a charm is used")
		case u.Button == "" || len(u.Button) > 12:
			return fmt.Errorf(".use.button: 1 to 12 letters are needed")
		case !(u.Seconds > 0) || u.Seconds > maxSeconds:
			return fmt.Errorf(".use.seconds: %v is not above 0 and at most %d", u.Seconds, maxSeconds)
		case !(u.Wait >= 0) || u.Wait > maxSeconds:
			return fmt.Errorf(".use.wait: %v is not from 0 to %d", u.Wait, maxSeconds)
		case !(u.Reach >= 0) || u.Reach > maxBlocks:
			return fmt.Errorf(".use.reach_blocks: %v is not from 0 to %d", u.Reach, maxBlocks)
		}
	}
	for i, e := range k.Effects {
		if err := e.check(); err != nil {
			return fmt.Errorf(".effects[%d]%w", i, err)
		}
	}
	return nil
}

func (e Effect) check() error {
	most := func(name string, v, most float64) error {
		if !(v > 0) || v > most {
			return fmt.Errorf(".%s: %v is not above 0 and at most %v", name, v, most)
		}
		return nil
	}
	want := Effect{Kind: e.Kind}
	switch e.Kind {
	case EffectLook:
		want.Show, want.Seconds = e.Show, e.Seconds
		if !slices.Contains(Looks, e.Show) {
			return fmt.Errorf(".show: %q is not one of %v", e.Show, Looks)
		}
		if !(e.Seconds >= 0) || e.Seconds > maxSeconds {
			return fmt.Errorf(".seconds: %v is not from 0 to %d", e.Seconds, maxSeconds)
		}
	case EffectMove:
		want.Move = e.Move
		if !slices.Contains(Moves, e.Move) {
			return fmt.Errorf(".move: %q is not one of %v", e.Move, Moves)
		}
	case EffectLight:
		want.Blocks = e.Blocks
		if err := most("blocks", e.Blocks, maxBlocks); err != nil {
			return err
		}
	case EffectSound:
		want.Cue, want.Listen = e.Cue, e.Listen
		if !KeepsakeOK(e.Cue) {
			return fmt.Errorf(".cue: %q is not an id", e.Cue)
		}
		if !(e.Listen >= 0) || e.Listen > maxBlocks {
			return fmt.Errorf(".listen_blocks: %v is not from 0 to %d", e.Listen, maxBlocks)
		}
	case EffectHelp:
		want.Heal, want.Every, want.Blocks = e.Heal, e.Every, e.Blocks
		if e.Heal < 1 || e.Heal > 20 {
			return fmt.Errorf(".heal: %d is not from 1 to 20", e.Heal)
		}
		if err := most("every_seconds", e.Every, maxSeconds); err != nil {
			return err
		}
		if err := most("blocks", e.Blocks, maxBlocks); err != nil {
			return err
		}
	default:
		return fmt.Errorf(".kind: %q is not look, move, light, sound or help", e.Kind)
	}
	if e != want {
		return fmt.Errorf(": it has a field that %q has not", e.Kind)
	}
	return nil
}

var (
	keepsakesOnce sync.Once
	keepsakes     []Keepsake
)

// Keepsakes gives the keepsakes built into the program, in the file's order.
func Keepsakes() []Keepsake {
	keepsakesOnce.Do(func() {
		b, err := data.Gear.ReadFile(KeepsakesFile)
		if err == nil {
			keepsakes, err = ReadKeepsakes(KeepsakesFile, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return keepsakes
}

// KeepsakeOf gives the keepsake of an id, and false for none: "" too, and
// one of a game newer than this.
func KeepsakeOf(id string) (*Keepsake, bool) {
	if id == "" {
		return nil, false
	}
	ks := Keepsakes()
	for i := range ks {
		if ks[i].ID == id {
			return &ks[i], true
		}
	}
	return nil, false
}

// GiveKeepsake gives the keeper a keepsake, as a quest does, and the piece.
// A keeper who has it keeps the kit they have, and gets that piece: there
// is one of each. A gift is never lost to a full pack. It gives false for an
// id that is no keepsake's.
func (k Kit) GiveKeepsake(t *Tuning, id string) (Kit, Piece, bool) {
	ks, ok := KeepsakeOf(id)
	if !ok {
		return k, Piece{}, false
	}
	if p, ok := k.Keepsake(id); ok {
		return k, p, true
	}
	n := k.clone()
	p := n.add(t.numbers(Piece{Slot: ks.Slot, Quality: Uncommon, Line: ks.Line, Keepsake: id}, 0))
	return n, p, true
}

// numbers gives p with the numbers of an uncommon piece of its slot: the
// lowest there are (end 0) or the highest (end 1).
func (t *Tuning) numbers(p Piece, end int) Piece {
	if p.Slot < 0 || p.Slot >= Slots {
		return p
	}
	st := t.stats[p.Slot]
	of := func(b *ByQuality) int {
		if b == nil {
			return 0
		}
		return b[Uncommon][end]
	}
	p.Damage, p.Armour, p.Health, p.Essence = of(st.Damage), of(st.Armour), of(st.Health), of(st.Essence)
	return p
}

// renewed gives a keepsake as strong as the best uncommon piece of its slot.
// No number of it goes down.
func (t *Tuning) renewed(p Piece) Piece {
	best := t.numbers(p, 1)
	best.Quality = max(p.Quality, Uncommon)
	best.Damage, best.Armour = max(best.Damage, p.Damage), max(best.Armour, p.Armour)
	best.Health, best.Essence = max(best.Health, p.Health), max(best.Essence, p.Essence)
	return best
}

// Renewable says whether the Hearth can make a piece stronger that is a
// keepsake: it is weaker than the best uncommon piece of its slot.
func (t *Tuning) Renewable(p Piece) bool { return p.Keepsake != "" && t.renewed(p) != p }
