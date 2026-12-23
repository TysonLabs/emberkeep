package main

import (
	"fmt"
	"io/fs"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questcheck"
)

// quests checks the quests and their cast (#461, #465, docs/quests.md):
// each file, then the whole set, as cmd/questtool does. tier is the
// folder's dungeons, or nil for the game's. A folder with a cast and no
// quests has nothing to walk to, and is quick.
func (v *validation) quests(files fs.FS, tier *dungeon.Tier) []error {
	book, errs := quest.Load(files, quest.Dir)
	if len(errs) > 0 || len(book.Quests) == 0 {
		return errs
	}
	known, err := questcheck.Game()
	if err == nil {
		known.Ground, err = questcheck.NewGround()
	}
	if err != nil {
		return []error{fmt.Errorf("%s: %w", quest.Dir, err)}
	}
	if tier != nil {
		known.UseTier(tier)
	}
	for _, f := range questcheck.Check(book, known) {
		if f.Advice {
			v.advice = append(v.advice, f.String())
		} else {
			errs = append(errs, fmt.Errorf("%s", f))
		}
	}
	return errs
}
