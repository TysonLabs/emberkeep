package server

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/feats"
	"github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// fixtureManifest is what a saved world in testdata/saves holds, written
// beside it as JSON by the build that saved it (savefixture_gen_test.go),
// so TestEverySavedFormLoads can check that a newer build loads all of it.
type fixtureManifest struct {
	world string // its name in testdata/saves

	Form    uint64          `json:"form"`
	Commit  string          `json:"commit"` // the commit whose server wrote the world
	Seed    uint32          `json:"seed"`
	Hexes   int             `json:"hexes"`
	Players []fixturePlayer `json:"players"`
	// Cells are blocks players placed on their own land, each x, y, z and
	// the block.
	Cells [][4]int `json:"cells"`
	// Open are the Keep's open doors (form 16 on).
	Open []string `json:"open,omitempty"`
	// Firsts are who found each mix and Echo first (form 19 on).
	Firsts codex.Firsts `json:"firsts,omitempty"`
	// Waystones are the lit ones, and Bests the best times (form 25 on).
	Waystones feats.Waystones `json:"waystones,omitempty"`
	Bests     feats.Bests     `json:"bests,omitempty"`
	// Zones are the zones whose land the world has (form 22 on): none in an
	// older one.
	Zones []zonefile.Placing `json:"zones,omitempty"`
	// Layout and KeepStage are the land's layout and the Home Keep's stage
	// (form 23 on): 0 in an older one.
	Layout    hexgrid.Layout `json:"layout,omitempty"`
	KeepStage uint8          `json:"keep_stage,omitempty"`
	// Fine and Fittings are of form 18 on (#459): small cubes, each its
	// block, its place in it and its type, and fittings with their blocks.
	Fine     [][7]int         `json:"fine,omitempty"`
	Fittings []fixtureFitting `json:"fittings,omitempty"`
}

// fixturePlayer is what a saved world holds of one player.
type fixturePlayer struct {
	Name       string         `json:"name"`
	Level      int            `json:"level"`
	XP         int            `json:"xp"`
	Blueprints map[int]string `json:"blueprints"` // slot: name
	Blocks     map[int]string `json:"blocks"`     // own block slot: name
	Room       bool           `json:"room"`       // has a workshop build
	Bar        [][2]int       `json:"bar"`        // each slot's kind and index
	Pieces     int            `json:"pieces"`
	Essence    int            `json:"essence"`
	Fragments  int            `json:"fragments"`
	Embers     int            `json:"embers"`
	Cleared    []string       `json:"cleared"`
	Hearth     int            `json:"hearth"`
	Keys       []string       `json:"keys,omitempty"`     // form 16 on
	Found      []string       `json:"found,omitempty"`    // form 16 on
	Chests     []string       `json:"chests,omitempty"`   // chests opened, form 17 on
	Bounties   []string       `json:"bounties,omitempty"` // bounties taken, form 17 on
	// What the keeper has of each weapon type, and what they hold and own
	// (only in worlds written since form 19 was made).
	Hand    string          `json:"hand,omitempty"`
	Weapons []fixtureWeapon `json:"weapons,omitempty"`
	// Kit is the gear of a world from before gear record form 4 (#604), and
	// Gear of a later one; sinceBuilt makes the first into the second.
	Kit  []fixturePiece `json:"kit,omitempty"`
	Gear []gear.Piece   `json:"gear,omitempty"`
	Worn []uint32       `json:"worn,omitempty"`
	// Form 24 on (#604): the materials, the armour stands with gear on, and the
	// end-boss defeats without an Epic piece.
	Materials map[string]int `json:"materials,omitempty"`
	Stands    []gear.Stand   `json:"stands,omitempty"`
	Dry       int            `json:"dry,omitempty"`
	// Form 19 on: the weapons' types and the keepsakes of Kit's pieces by
	// their ids, the journal, what they know of the Codex, and the made
	// looks as their record.
	Types     map[uint32]string `json:"types,omitempty"`
	Keepsakes map[uint32]string `json:"keepsakes,omitempty"`
	Journal   *quest.Journal    `json:"journal,omitempty"`
	Known     *codex.Known      `json:"known,omitempty"`
	Looks     []byte            `json:"looks,omitempty"`
	// Form 25 on: how far their arrival is.
	Arrival feats.Arrival `json:"arrival,omitempty"`
}

// fixtureWeapon is a keeper's progress with one weapon type.
type fixtureWeapon struct {
	ID      string  `json:"id"`
	Level   int     `json:"level"`
	XP      int     `json:"xp"`
	Perks   []uint8 `json:"perks"`
	Mastery uint8   `json:"mastery"`
	Loadout []uint8 `json:"loadout"`
	// Form 19 on: a type not unlocked, and its Twists' picks and mastery.
	Locked bool    `json:"locked,omitempty"`
	Twists []uint8 `json:"twists,omitempty"`
}

// fixturePiece is a piece of gear as it was before #604: its id, then its
// slot, quality, line, damage, armour, health, essence and gild.
type fixturePiece [9]int

// carried fills what a player has of each weapon type and their gear.
func (fp *fixturePlayer) carried(p *player) {
	fp.Hand = p.char.Hand.ID()
	for f, w := range p.char.Weapons {
		x := fixtureWeapon{ID: progress.Type(f).ID(), Level: w.Level, XP: w.XP, Perks: slices.Clone(w.Perks[:]), Mastery: w.Mastery, Loadout: slices.Clone(p.char.Loadout[f][:]), Locked: !w.Unlocked}
		if w.Twists != (progress.Twists{}) {
			x.Twists = append(slices.Clone(w.Twists.Picks[:]), w.Twists.Mastery)
		}
		fp.Weapons = append(fp.Weapons, x)
	}
	fp.Gear = slices.Clone(p.kit.Pieces)
	fp.Worn = slices.Clone(p.kit.Worn[:])
}

// form24 fills what form 24 added.
func (fp *fixturePlayer) form24(p *player) {
	fp.Materials, fp.Stands, fp.Dry = p.kit.Materials, p.kit.Stands, p.kit.EndBossDry
}

// kept fills what form 19 added.
func (fp *fixturePlayer) kept(p *player) {
	fp.Types, fp.Keepsakes = map[uint32]string{}, map[uint32]string{}
	for _, g := range p.kit.Pieces {
		if w, ok := g.WeaponType(); ok {
			fp.Types[g.ID] = w.ID()
		}
		if g.Keepsake != "" {
			fp.Keepsakes[g.ID] = g.Keepsake
		}
	}
	fp.Journal, fp.Known, fp.Looks = &p.journal, &p.known, p.looks.Append(nil)
}

// ledgerIDs gives the ids of the chests a ledger has opened and the
// bounties it has taken.
func ledgerIDs(l keepplan.Ledger) (chests, bounties []string) {
	for _, c := range l.Chests {
		chests = append(chests, c.ID)
	}
	for _, b := range l.Bounties {
		bounties = append(bounties, b.ID)
	}
	return chests, bounties
}

type fixtureFitting struct {
	In      [3]int        `json:"in"`
	Fitting world.Fitting `json:"fitting"`
}
