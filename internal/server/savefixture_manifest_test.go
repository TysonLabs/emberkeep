package server

import "github.com/TysonLabs/emberkeep/internal/world"

import keepplan "github.com/TysonLabs/emberkeep/internal/keep"

// fixtureManifest is what a saved world in testdata/saves holds, written
// beside it as JSON by the build that saved it (savefixture_gen_test.go),
// so TestEverySavedFormLoads can check that a newer build loads all of it.
type fixtureManifest struct {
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
