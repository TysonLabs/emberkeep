// Package zones is the leveling zones of the land (#549): each a few
// hexagons with a name, a level band, a tint and an icon, for the map to
// draw. They are data only: nothing of the world's land, plots, quests or
// dungeons changes with them. The file is data/world/zones.json, read by
// package zonefile; the format is in "world/zones.json" in docs/tooling.md.
//
// It does not use the graphics library.
package zones

import (
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"slices"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// Zone is one leveling zone. Its slices are shared: do not change them.
type Zone struct {
	ID, Season, Name   string
	Hexes              []hexgrid.Hex // empty: not placed on the land yet
	MinLevel, MaxLevel int
	Tint               color.RGBA
	Icon               string   // an id
	Quests             []string // quests' ids
	Dungeon            string   // the id of the dungeon with its entrance here, or ""
	Secrets            []string // ids
}

// Placed says whether the zone has hexagons. The map draws nothing for one
// that has none.
func (z Zone) Placed() bool { return len(z.Hexes) > 0 }

// Band gives the level band as players read it: "Lv 1–3".
func (z Zone) Band() string {
	if z.MinLevel == z.MaxLevel {
		return fmt.Sprintf("Lv %d", z.MinLevel)
	}
	return fmt.Sprintf("Lv %d–%d", z.MinLevel, z.MaxLevel)
}

// Set is the zones of a world. The zero Set and a nil *Set are empty.
type Set struct {
	zones []Zone
}

// All gives every zone in the file's order, those not placed too.
func (s *Set) All() []Zone {
	if s == nil {
		return nil
	}
	return slices.Clone(s.zones)
}

// With gives the set with one of its zones on other hexagons, or on none.
func (s *Set) With(id string, hexes []hexgrid.Hex) *Set {
	out := &Set{zones: s.All()}
	for i := range out.zones {
		if out.zones[i].ID == id {
			out.zones[i].Hexes = hexes
		}
	}
	return out
}

// At gives the zone a hexagon is in.
func (s *Set) At(h hexgrid.Hex) (Zone, bool) {
	if s != nil {
		for _, z := range s.zones {
			if slices.Contains(z.Hexes, h) {
				return z, true
			}
		}
	}
	return Zone{}, false
}

// Borders gives the zone's outer edges, each as the hexagon inside it and
// the neighbour outside. The sides between two hexagons of the zone are not
// in it.
func (s *Set) Borders(z Zone) [][2]hexgrid.Hex {
	var out [][2]hexgrid.Hex
	for _, h := range z.Hexes {
		for _, n := range h.Neighbours() {
			if !slices.Contains(z.Hexes, n) {
				out = append(out, [2]hexgrid.Hex{h, n})
			}
		}
	}
	return out
}

// Load reads world/zones.json from a data folder. With no file the set is
// empty and there is no error. With a mistake in the file the set is empty
// too, and the errors say what is wrong. That the quests and dungeons the
// zones name are there is checked by "playground -validate", not here.
func Load(fsys fs.FS) (*Set, []error) {
	b, err := fs.ReadFile(fsys, zonefile.Name)
	if errors.Is(err, fs.ErrNotExist) {
		return &Set{}, nil
	}
	if err != nil {
		return &Set{}, []error{err}
	}
	f, errs := zonefile.Read(zonefile.Name, b)
	if len(errs) > 0 {
		return &Set{}, errs
	}
	s := &Set{}
	for _, r := range f.Zones {
		z := Zone{
			ID: r.ID, Season: r.Season, Name: r.Name, MinLevel: r.Levels[0], MaxLevel: r.Levels[1],
			Icon: r.Icon, Quests: r.Quests, Dungeon: r.Dungeon, Secrets: r.Secrets,
		}
		z.Tint, _ = r.RGBA()
		for _, h := range r.Hexes {
			z.Hexes = append(z.Hexes, hexgrid.Hex{Q: h[0], R: h[1]})
		}
		s.zones = append(s.zones, z)
	}
	return s, nil
}

var built = sync.OnceValue(func() *Set {
	s, errs := Load(data.World)
	if len(errs) > 0 {
		panic(errors.Join(errs...))
	}
	return s
})

// Built gives the zones built into the program. A bad file is a fault of
// the build: it panics, and a test reads it.
func Built() *Set { return built() }
