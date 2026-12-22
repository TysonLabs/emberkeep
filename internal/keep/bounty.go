package keep

import (
	"errors"
	"fmt"
	"sync"
	"unicode/utf8"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The quest board's daily bounties (part K10, #451, docs/keep.md "Daily
// bounties"). Each day the board in the Hearthyard offers every keeper on
// the server the same bounties, one from each group, so a family can do
// them together. A keeper takes a bounty at the board, its goal counts as
// they play, and they claim its reward back at the board. Friends near
// share the counting. The day starts at DayStarts o'clock, server time;
// the wards' chests fill again then too. The numbers are in
// data/keep/bounties.json, checked against the wards and the gear.

// BountiesFile is the file's path in the data folder.
const BountiesFile = "keep/bounties.json"

const bountiesVersion = 1

// The kinds of a bounty's goal.
const (
	GoalDefeat = "defeat" // defeat Count creatures in Ward, of Creature's kind if it names one
	GoalChest  = "chest"  // open Count of the Keep's chests
	GoalReach  = "reach"  // come into Ward (Count is 1)
)

// MaxBounties is the most bounties the file may have, and a keeper's
// ledger hold: the wire and the save take no more.
const MaxBounties = 64

// maxGoal is the most a goal may count to.
const maxGoal = 100

// MaxBountyText is the longest a bounty's words may be, in letters: one
// line on the board.
const MaxBountyText = 48

// Bounties is data/keep/bounties.json.
type Bounties struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	// DayStarts is the hour, server time, a new day starts: the board
	// offers new bounties and the wards' chests fill again.
	DayStarts int `json:"day_starts_hour"`
	// Groups is how many bounties the board offers a day: one of each
	// group, from 1 to Groups.
	Groups int `json:"groups"`
	// BoardReach is how near the board a keeper must stand to take or
	// claim a bounty, and ShareReach how near a friend in their party
	// must be to count with them, in blocks.
	BoardReach float64  `json:"board_reach_blocks"`
	ShareReach float64  `json:"share_reach_blocks"`
	List       []Bounty `json:"bounties"`
}

// Bounty is one bounty. ID is saved: never change or reuse one.
type Bounty struct {
	ID     string `json:"id"`
	Group  int    `json:"group"`
	Text   string `json:"text"` // on the board: "Defeat 10 creatures in the Garden Ward"
	Goal   Goal   `json:"goal"`
	Reward Reward `json:"reward"`
}

// Goal is what a bounty asks.
type Goal struct {
	Kind     string `json:"kind"`
	Ward     string `json:"ward,omitempty"`
	Creature string `json:"creature,omitempty"`
	Count    int    `json:"count"`
}

// Bounty gives a bounty by its id.
func (b *Bounties) Bounty(id string) (Bounty, bool) {
	for _, o := range b.List {
		if o.ID == id {
			return o, true
		}
	}
	return Bounty{}, false
}

// Offers gives the bounties the board offers on a day, one of each group
// in group order: each group's bounties in turn, a day each, so the same
// day gives the same offers on every server with the same file.
func (b *Bounties) Offers(day int64) []string {
	var out []string
	for g := 1; g <= b.Groups; g++ {
		var in []string
		for _, o := range b.List {
			if o.Group == g {
				in = append(in, o.ID)
			}
		}
		if len(in) == 0 {
			continue
		}
		// Each group steps on a bounty a day, from its own place, so the
		// groups do not start together.
		n := int64(len(in))
		out = append(out, in[((day+int64(g))%n+n)%n])
	}
	return out
}

// ReadBounties reads and checks data/keep/bounties.json against the
// wards, the creatures' kinds and the gear's tuning.
func ReadBounties(name string, b []byte, w *Wards, t *gear.Tuning) (*Bounties, error) {
	bs, err := readBounties(b, w, t)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return bs, nil
}

func readBounties(b []byte, w *Wards, t *gear.Tuning) (*Bounties, error) {
	if _, err := strictjson.Version(b, bountiesVersion); err != nil {
		return nil, err
	}
	bs := new(Bounties)
	if err := strictjson.Decode(b, bs); err != nil {
		return nil, err
	}
	if err := bs.check(w, t); err != nil {
		return nil, err
	}
	return bs, nil
}

// check refuses numbers out of their ranges, ids that are not ids or are
// used twice, groups with no bounty, goals that name no ward or a
// creature that is not in it, and rewards the gear refuses.
func (b *Bounties) check(w *Wards, t *gear.Tuning) error {
	var errs []error
	bad := func(at, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: "+format, append([]any{at}, args...)...))
	}
	if b.DayStarts < 0 || b.DayStarts > 23 {
		bad("day_starts_hour", "%d is not from 0 to 23", b.DayStarts)
	}
	if b.Groups < 1 || b.Groups > 6 {
		bad("groups", "%d is not from 1 to 6", b.Groups)
	}
	if !(b.BoardReach >= 2 && b.BoardReach <= 32) {
		bad("board_reach_blocks", "%v is not from 2 to 32", b.BoardReach)
	}
	if !(b.ShareReach >= 0 && b.ShareReach <= 128) {
		bad("share_reach_blocks", "%v is not from 0 to 128", b.ShareReach)
	}
	if len(b.List) > MaxBounties {
		bad("bounties", "%d bounties, at most %d", len(b.List), MaxBounties)
	}
	wards := map[string]Ward{}
	for _, wd := range w.Wards {
		wards[wd.Name] = wd
	}
	ids := map[string]bool{}
	groups := map[int]bool{}
	for i, o := range b.List {
		at := fmt.Sprintf("bounties[%d]", i)
		if !SecretIDOK(o.ID) || ids[o.ID] {
			bad(at+".id", "%q is not an id (a to z, 0 to 9 and _) or is used twice", o.ID)
		}
		ids[o.ID] = true
		if o.Group < 1 || o.Group > b.Groups {
			bad(at+".group", "%d is not from 1 to groups (%d)", o.Group, b.Groups)
		}
		groups[o.Group] = true
		if o.Text == "" || utf8.RuneCountInString(o.Text) > MaxBountyText {
			bad(at+".text", "%q is empty or over %d letters", o.Text, MaxBountyText)
		}
		g := o.Goal
		wd, inWard := wards[g.Ward]
		switch g.Kind {
		case GoalDefeat:
			if !inWard {
				bad(at+".goal.ward", "%q is no ward of wards.json", g.Ward)
			} else if g.Creature != "" && !hasCreature(wd, g.Creature) {
				bad(at+".goal.creature", "%q is not a creature of %s", g.Creature, g.Ward)
			}
		case GoalChest:
			if g.Ward != "" || g.Creature != "" {
				bad(at+".goal", "a chest goal names no ward or creature")
			}
		case GoalReach:
			if !inWard {
				bad(at+".goal.ward", "%q is no ward of wards.json", g.Ward)
			}
			if g.Creature != "" || g.Count != 1 {
				bad(at+".goal", "a reach goal names no creature and counts 1")
			}
		default:
			bad(at+".goal.kind", "%q is not %s, %s or %s", g.Kind, GoalDefeat, GoalChest, GoalReach)
		}
		if g.Count < 1 || g.Count > maxGoal {
			bad(at+".goal.count", "%d is not from 1 to %d", g.Count, maxGoal)
		}
		if err := checkReward(at+".reward", o.Reward, t); err != nil {
			errs = append(errs, err)
		}
	}
	for g := 1; g <= b.Groups; g++ {
		if !groups[g] {
			bad("bounties", "no bounty in group %d", g)
		}
	}
	return errors.Join(errs...)
}

func hasCreature(w Ward, kind string) bool {
	for _, c := range w.Creatures {
		if c.Kind == kind {
			return true
		}
	}
	return false
}

var shippedBounties struct {
	once     sync.Once
	bounties *Bounties
	err      error
}

// ShippedBounties gives the game's bounties, read once.
func ShippedBounties() (*Bounties, error) {
	shippedBounties.once.Do(func() {
		w, err := ShippedWards()
		var b []byte
		if err == nil {
			b, err = data.Keep.ReadFile(BountiesFile)
		}
		if err == nil {
			shippedBounties.bounties, err = ReadBounties(BountiesFile, b, w, gear.Built())
		}
		shippedBounties.err = err
	})
	return shippedBounties.bounties, shippedBounties.err
}
