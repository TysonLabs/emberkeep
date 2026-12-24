package main

import (
	"fmt"
	"io/fs"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questcheck"
)

// quests checks the quests and their cast (#461, #465, docs/quests.md):
// each file, then the whole set. tier is the folder's dungeons, or nil for
// the game's. That a keeper can walk to each place is left to cmd/questtool,
// which has the game's land: a tool may not reach that (internal/boundary).
func (v *validation) quests(files fs.FS, tier *dungeon.Tier) []error {
	book, errs := quest.Load(files, quest.Dir)
	if len(errs) > 0 || len(book.Quests) == 0 {
		return errs
	}
	errs = append(errs, book.CheckStages(quest.Dir)...) // the set pieces (#462)
	known, err := questcheck.Game()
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
