package main

import (
	"cmp"
	"fmt"
	"io/fs"
	"slices"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questcheck"
	"github.com/TysonLabs/emberkeep/internal/questprop"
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
	errs = append(errs, book.Offered().CheckStages(quest.Dir)...) // the set pieces (#462)
	known, err := questcheck.Game()
	if err != nil {
		return []error{fmt.Errorf("%s: %w", quest.Dir, err)}
	}
	if tier != nil {
		known.UseTier(tier)
	}
	for _, f := range questcheck.Check(book, known) {
		if quest.Waits(f.Quest) {
			continue // cmd/questtool says what a quest that is not offered yet lacks
		}
		if f.Advice {
			v.advice = append(v.advice, f.String())
		} else {
			errs = append(errs, fmt.Errorf("%s", f))
		}
	}
	return errs
}

// questProps checks how the things of the quests look (#467, docs/quests.md):
// that each piece is the folder's, or the game's, or one of models/props.
func (v *validation) questProps(files fs.FS) []error {
	models, err := questprop.Load(files)
	if err != nil {
		return []error{err}
	}
	var errs []error
	for id, m := range models {
		for _, p := range slices.Concat(m.Here, m.Done) {
			for _, piece := range p.Names() {
				name := detail.PiecesDir + "/" + piece + ".json"
				if _, err := fs.Stat(data.Pieces, name); err != nil && !v.has(name) && !questprop.IsShape(piece) {
					errs = append(errs, fmt.Errorf("%s: %s: there is no piece %q", questprop.Dir, id, piece))
				}
			}
		}
	}
	slices.SortFunc(errs, func(a, b error) int { return cmp.Compare(a.Error(), b.Error()) })
	return errs
}
