package main

import (
	"errors"
	"os"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// zones checks the leveling zones (#549): the file, then that the quests and
// dungeons it names are there. They are the folder's, or the game's when the
// folder has none. tier is the folder's dungeons, or nil.
func (v *validation) zones(path string, b []byte, tier *dungeon.Tier) error {
	f, errs := zonefile.Read(path, b)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if tier == nil {
		tier = dungeon.Built()
	}
	book := quest.Built()
	if v.has(quest.Dir) {
		if own, _ := quest.Load(os.DirFS(v.dir), quest.Dir); own != nil && len(own.Quests) > 0 {
			book = own
		}
	}
	return errors.Join(f.CheckLinks(path,
		func(id string) bool { return book.Quest(id) != nil },
		func(id string) bool { return tier.Any(id) != nil })...)
}
