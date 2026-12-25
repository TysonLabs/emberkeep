package playtest

import (
	"slices"

	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// What a scene may name, from the game's data: for a list to pick from.

// Kind is a kind of creature that a scene may put out.
type Kind struct {
	ID     string
	Zone   string // the id of the first zone that has it
	Levels [2]int // the least and the most it has there
	Boss   bool   // a zone's mini-boss, or the last of the mountain's court
	// As is how it is in that zone: its health and harm, and what it is worth.
	As encounter.Creature
}

// Creatures gives the creatures a scene may put out, each once: zone by zone,
// a zone's boss after its others.
func Creatures() (all []Kind) {
	for _, t := range encounter.Built() {
		for _, role := range Roles {
			of := t.Of(role)
			if role == encounter.Pocket && t.FirstPockets != nil {
				of = append(slices.Clone(of), t.FirstPockets.Pocket...)
			}
			for _, c := range of {
				if slices.ContainsFunc(all, func(k Kind) bool { return k.ID == c.ID }) {
					continue
				}
				all = append(all, Kind{ID: c.ID, Zone: t.Zone, Levels: c.Levels, Boss: role == encounter.Arena || role == encounter.Court, As: c})
			}
		}
	}
	slices.SortStableFunc(all, func(a, b Kind) int {
		if a.Zone != b.Zone || a.Boss == b.Boss {
			return 0
		}
		if a.Boss {
			return 1
		}
		return -1
	})
	return all
}

// The kinds of place: which field of a Place its id goes in.
const (
	InZone    = "zone"
	InDungeon = "dungeon"
	AtSpot    = "spot"
)

// Somewhere is a place a scene may start at.
type Somewhere struct {
	Kind, ID, Name string
	Sites          []string // a zone's: the roles of the sites it has creatures for
}

// Places gives the places a scene may start at. How many sites of a role a
// zone has, only its land knows: server.ApplyScene says so of one too many.
func Places() (all []Somewhere) {
	all = append(all, Somewhere{Kind: AtSpot, ID: OwnHearth, Name: "Your hearth"}, Somewhere{Kind: AtSpot, ID: CentralHearth, Name: "The Central Hearth"},
		Somewhere{Kind: AtSpot, ID: TrainingGrounds, Name: "The Training Grounds"})
	for _, z := range zones.Built().All() {
		for _, t := range encounter.Built() {
			if t.Zone != z.ID {
				continue
			}
			at := Somewhere{Kind: InZone, ID: z.ID, Name: z.Name}
			for _, role := range Roles {
				if len(t.Of(role)) > 0 {
					at.Sites = append(at.Sites, role)
				}
			}
			all = append(all, at)
		}
	}
	tier := dungeon.Built()
	for i := range tier.Dungeons {
		all = append(all, Somewhere{Kind: InDungeon, ID: tier.Dungeons[i].ID, Name: tier.Dungeons[i].Name})
	}
	return append(all, Somewhere{Kind: InDungeon, ID: tier.End.ID, Name: tier.End.Name})
}

// Place gives the place as a scene has it: site is of a zone, "" for its first.
func (w Somewhere) Place(site string, nth int) *Place {
	switch w.Kind {
	case InDungeon:
		return &Place{Dungeon: w.ID}
	case AtSpot:
		return &Place{Spot: w.ID}
	}
	if site == "" && len(w.Sites) > 0 {
		site = w.Sites[0]
	}
	return &Place{Zone: w.ID, Site: site, Nth: nth}
}
