// Package challenges reads each tier's challenges: data/challenges, one
// JSON file per tier. A challenge is a harder way to play a tier, which
// unlocks a decoration. The game shows them in its menu; the playground's
// -validate checks the files. See "Challenges" in docs/ui.md.
package challenges

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"sort"

	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// SchemaVersion is the version of the file format this package reads.
const SchemaVersion = 1

// Challenge is a harder way to play a tier, which unlocks a decoration.
type Challenge struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Body    string `json:"body"`
	Unlocks string `json:"unlocks"`
}

// Tier is a tier's challenges.
type Tier struct {
	ID         string      `json:"id"`
	Name       string      `json:"name"`
	Order      int         `json:"order"`
	Challenges []Challenge `json:"-"`
}

// Load reads every tier's challenges from the .json files of a folder, in
// their order. A file that is wrong is left out, and why is in the errors.
func Load(files fs.FS, dir string) ([]*Tier, []error) {
	names, err := fs.Glob(files, dir+"/*.json")
	if err != nil {
		return nil, []error{err}
	}
	var tiers []*Tier
	var errs []error
	for _, name := range names {
		var f struct {
			Version    int         `json:"$schema_version"`
			Tier       *Tier       `json:"tier"`
			Challenges []Challenge `json:"challenges"`
		}
		b, err := fs.ReadFile(files, name)
		if err == nil {
			_, err = strictjson.Version(b, SchemaVersion)
		}
		if err == nil {
			err = json.Unmarshal(b, &f)
		}
		if err == nil && (f.Tier == nil || f.Tier.Name == "") {
			err = fmt.Errorf("the tier needs a name")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %v", name, err))
			continue
		}
		for _, c := range f.Challenges {
			if c.ID == "" || c.Name == "" || c.Body == "" || c.Unlocks == "" {
				errs = append(errs, fmt.Errorf("%s: challenge %q needs an id, a name, words and what it unlocks", name, c.ID))
				continue
			}
			f.Tier.Challenges = append(f.Tier.Challenges, c)
		}
		tiers = append(tiers, f.Tier)
	}
	sort.SliceStable(tiers, func(i, j int) bool { return tiers[i].Order < tiers[j].Order })
	return tiers, errs
}
