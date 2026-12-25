package main

import (
	"errors"
	"io/fs"
	"os"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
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

// encounters checks the encounter pockets (#567): the file, then each
// zone and its levels against the folder's zones, or the game's when the
// folder has none.
func (v *validation) encounters(path string, b []byte) error {
	all, errs := encounter.Read(path, b)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	var own []byte
	var err error
	if v.has(zonefile.Name) {
		own, err = os.ReadFile(v.path(zonefile.Name))
	} else {
		own, err = fs.ReadFile(data.World, zonefile.Name)
	}
	if err != nil {
		return err
	}
	zones, errs := zonefile.Read(zonefile.Name, own)
	if len(errs) > 0 {
		return nil // the zones' own check says what is wrong with them
	}
	for _, t := range all {
		errs = append(errs, t.CheckZone(path, zones)...)
	}
	return errors.Join(errs...)
}

// homeKeep checks the Home Keep's rebuild stages (#549), and the dungeons
// they name: the folder's, or the game's when the folder has none. tier is
// the folder's dungeons, or nil.
func (v *validation) homeKeep(path string, b []byte, tier *dungeon.Tier) error {
	if tier == nil {
		tier = dungeon.Built()
	}
	_, err := homekeep.Read(path, b, tier)
	return err
}
