// Package homekeep is the rules of the Home Keep's rebuild (#549): its
// stages, 0 to 4, what a world's keepers do to reach each, and the places
// that open. The stages come from data/world/home_keep.json. The server
// raises the Home Hex by them. See docs/home-keep.md.
//
// It does not use the graphics library.
package homekeep

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the stages are, in the data folder.
const File = "world/home_keep.json"

// version is the version of home_keep.json this code reads.
const version = 1

// Last is the last stage: the Home Keep is whole.
const Last = 4

// What a stage may need.
const (
	Clear      = "clear"       // a solo dungeon cleared
	BringEmber = "bring_ember" // the end dungeon's Spring Ember put in a hearth
)

// Plan is the stages of the Home Keep, 0 to Last, in order.
type Plan struct {
	Version int     `json:"$schema_version"`
	Note    string  `json:"note,omitempty"`
	Stages  []Stage `json:"stages"`
}

// Stage is one stage of the rebuild.
type Stage struct {
	Stage   int     `json:"stage"` // its number: its place in the list, from 0
	Name    string  `json:"name"`
	Needs   *Needs  `json:"needs,omitempty"` // nil for stage 0 only
	Changes string  `json:"changes"`         // what is to be seen, in Design's words
	Opens   []Place `json:"opens,omitempty"`
	// Upgrades is what was open before and looks better from this stage on.
	Upgrades []Upgrade `json:"upgrades,omitempty"`
}

// Needs is what one keeper of the world must have done for a stage.
type Needs struct {
	Do      string `json:"do"`      // Clear or BringEmber
	Dungeon string `json:"dungeon"` // a dungeon's id
}

// Place is something of the Home Keep that opens at a stage.
type Place struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"` // what it is, in Design's words
}

// Upgrade is a place of an earlier stage that this stage makes better: it is
// the same place with the same use, and only its look changes.
type Upgrade struct {
	ID   string `json:"id"`   // the place's
	Line string `json:"line"` // what it is now
}

// Reached gives a world's stage from the stage it had and the deeds of all
// its keepers, those away too. One keeper's deed counts for the whole
// family. The stages come in order, from the ground up: a deed done early
// counts when its stage is next, so one deed may bring several stages. The
// stage never goes back, whoever leaves the world.
func (p *Plan) Reached(before int, keepers []dungeon.Deeds) int {
	at := max(before, 0)
	for at < Last && slices.ContainsFunc(keepers, p.Stages[at+1].Needs.met) {
		at++
	}
	return at
}

// met says whether a keeper has done it. The Spring Ember is home when it is
// in their hearth.
func (n *Needs) met(d dungeon.Deeds) bool {
	if n.Do == BringEmber {
		return d.SeasonDone()
	}
	return d.HasCleared(n.Dungeon)
}

// Opens gives every place that is open at a stage, the first to open first:
// the stage's own and those of all the stages before it.
func (p *Plan) Opens(stage int) []Place {
	var all []Place
	for _, s := range p.Stages {
		if s.Stage <= stage {
			all = append(all, s.Opens...)
		}
	}
	return all
}

// At gives the stage a place opens at, and whether there is such a place.
func (p *Plan) At(place string) (stage int, ok bool) {
	for _, s := range p.Stages {
		if slices.ContainsFunc(s.Opens, func(o Place) bool { return o.ID == place }) {
			return s.Stage, true
		}
	}
	return 0, false
}

// Read reads a home_keep.json. name is the file's name, for messages, and
// tier has the dungeons it may name. Every mistake in what it says is named.
func Read(name string, b []byte, tier *dungeon.Tier) (*Plan, error) {
	p := new(Plan)
	_, err := strictjson.Version(b, version)
	if err == nil {
		err = strictjson.Decode(b, p)
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if errs := p.check(name, tier); len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	return p, nil
}

func (p *Plan) check(name string, tier *dungeon.Tier) (errs []error) {
	bad := func(format string, a ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", name, fmt.Sprintf(format, a...)))
	}
	if len(p.Stages) != Last+1 {
		bad("%d stages: want %d, 0 to %d", len(p.Stages), Last+1, Last)
	}
	needed, places := map[string]bool{}, map[string]bool{}
	for i, s := range p.Stages {
		if s.Stage != i {
			bad("stage %d is where stage %d must be", s.Stage, i)
		}
		if s.Name == "" || s.Changes == "" {
			bad("stage %d: an empty name or changes", i)
		}
		switch n := s.Needs; {
		case i == 0 && n != nil:
			bad("stage 0 has needs: a new world starts at it")
		case i == 0:
		case n == nil:
			bad("stage %d: no needs", i)
		case tier.Any(n.Dungeon) == nil:
			bad("stage %d: there is no dungeon %q", i, n.Dungeon)
		case n.Do != Clear && n.Do != BringEmber:
			bad("stage %d: do %q: want %q or %q", i, n.Do, Clear, BringEmber)
		case (n.Do == BringEmber) != tier.IsEnd(tier.Any(n.Dungeon)):
			bad("stage %d: %q does not go with %q: %q is for the end dungeon, %q for the others", i, n.Do, n.Dungeon, BringEmber, Clear)
		case needed[n.Dungeon]:
			bad("stage %d: an earlier stage needs %q too", i, n.Dungeon)
		default:
			needed[n.Dungeon] = true
		}
		if len(s.Opens)+len(s.Upgrades) == 0 {
			bad("stage %d opens and upgrades nothing", i)
		}
		for _, u := range s.Upgrades {
			if !places[u.ID] {
				bad("stage %d: upgrades %q, which no earlier stage opens", i, u.ID)
			}
			if u.Line == "" {
				bad("stage %d: %s: an empty line", i, u.ID)
			}
		}
		for _, o := range s.Opens {
			if !dungeon.IDOK(o.ID) {
				bad("stage %d: %q is not an id", i, o.ID)
			}
			if o.Name == "" || o.Line == "" {
				bad("stage %d: %s: an empty name or line", i, o.ID)
			}
			if places[o.ID] {
				bad("stage %d: the place %q is there twice", i, o.ID)
			}
			places[o.ID] = true
		}
	}
	return errs
}

// Built gives the stages built into the program. A bad file is a fault of
// the build: it panics.
var Built = sync.OnceValue(func() *Plan {
	b, err := data.World.ReadFile(File)
	if err != nil {
		panic(err)
	}
	p, err := Read(File, b, dungeon.Built())
	if err != nil {
		panic(err)
	}
	return p
})
