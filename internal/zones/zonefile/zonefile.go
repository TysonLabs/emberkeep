// Package zonefile reads and checks world/zones.json, the leveling zones of
// the land (#549). The game uses it through package zones. It is on its own
// because the design tools check the file too (cmd/playground -validate),
// and a tool may not reach the hexagons' package (internal/boundary): here
// a hexagon is its two axial numbers [q, r], as in the file. See
// "world/zones.json" in docs/tooling.md.
package zonefile

import (
	"fmt"
	"image/color"
	"regexp"
	"slices"
	"strconv"

	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// Name is where the file is, in the data folder.
const Name = "world/zones.json"

// version is the version of zones.json this code reads.
const version = 1

// MaxHexes is the most hexagons a zone has.
const MaxHexes = 3

// File is a zones.json as it is read.
type File struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	Zones   []Zone `json:"zones"`
}

// Zone is one zone as the file says it.
type Zone struct {
	ID      string   `json:"id"`
	Season  string   `json:"season"`
	Name    string   `json:"name"`
	Hexes   [][2]int `json:"hexes"`   // axial [q, r]; empty: not placed yet
	Levels  [2]int   `json:"levels"`  // the least and the most
	Tint    string   `json:"tint"`    // #rrggbb
	Icon    string   `json:"icon"`    // an id
	Quests  []string `json:"quests"`  // quests' ids
	Dungeon string   `json:"dungeon"` // a dungeon's id; "" for none
	Secrets []string `json:"secrets"` // ids
}

// Read reads a zones.json. name is the file's name, for messages: each
// error starts with it. A file with a mistake gives no File.
func Read(name string, b []byte) (*File, []error) {
	f := new(File)
	_, err := strictjson.Version(b, version)
	if err == nil {
		err = strictjson.Decode(b, f)
	}
	if err != nil {
		return nil, []error{fmt.Errorf("%s: %w", name, err)}
	}
	if errs := f.check(name); len(errs) > 0 {
		return nil, errs
	}
	return f, nil
}

var idForm = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// check checks what the file alone shows.
func (f *File) check(name string) (errs []error) {
	ids, tints, taken := map[string]bool{}, map[color.RGBA]string{}, map[[2]int]string{}
	for i, z := range f.Zones {
		bad := func(format string, a ...any) { errs = append(errs, z.fault(name, i, format, a...)) }
		if ids[z.ID] {
			bad("id: another zone has it")
		}
		ids[z.ID] = true
		for _, v := range [][2]string{{"id", z.ID}, {"season", z.Season}, {"icon", z.Icon}} {
			if !idForm.MatchString(v[1]) {
				bad("%s %q: want small letters, digits and _, a letter first", v[0], v[1])
			}
		}
		for _, s := range z.Secrets {
			if !idForm.MatchString(s) {
				bad("secrets %q: want small letters, digits and _, a letter first", s)
			}
		}
		if z.Name == "" {
			bad("name is empty")
		}
		if lo, hi := z.Levels[0], z.Levels[1]; lo < 1 || hi < lo || hi > progress.MaxLevel {
			bad("levels [%d, %d]: want the least and the most, from 1 to %d", lo, hi, progress.MaxLevel)
		}
		if c, ok := z.RGBA(); !ok {
			bad("tint %q: want #rrggbb", z.Tint)
		} else if danger(c) {
			bad("tint %s: red and orange are for danger only (docs/ui.md)", z.Tint)
		} else if other, ok := tints[c]; ok {
			bad("tint %s: %s has it", z.Tint, other)
		} else {
			tints[c] = z.ID
		}
		if len(z.Hexes) > MaxHexes {
			bad("has %d hexes, want %d at most", len(z.Hexes), MaxHexes)
		}
		for _, h := range z.Hexes {
			if other, ok := taken[h]; ok {
				bad("hex [%d, %d] is already in %s", h[0], h[1], other)
			}
			taken[h] = z.ID
			if !InLand(h[0], h[1]) {
				bad("hex [%d, %d] is outside the world's land", h[0], h[1])
			}
		}
	}
	return errs
}

func (z Zone) fault(name string, i int, format string, a ...any) error {
	return fmt.Errorf("%s: zones[%d] (%s): %s", name, i+1, z.ID, fmt.Sprintf(format, a...))
}

// CheckLinks checks that the quests and dungeons the zones name are there.
// A nil function leaves its links unchecked.
func (f *File) CheckLinks(name string, quest, dungeon func(id string) bool) (errs []error) {
	for i, z := range f.Zones {
		for _, q := range z.Quests {
			if quest != nil && !quest(q) {
				errs = append(errs, z.fault(name, i, "there is no quest %q", q))
			}
		}
		if z.Dungeon != "" && dungeon != nil && !dungeon(z.Dungeon) {
			errs = append(errs, z.fault(name, i, "there is no dungeon %q", z.Dungeon))
		}
	}
	return errs
}

// landRings is the farthest ring with land: the fog round the last plots.
const landRings = 5

// noLand are the hexagons of that ring that no world has: they touch only
// places of ring 4 that no player gets.
var noLand = [][2]int{{2, 3}, {3, 2}, {4, 1}, {5, -2}, {5, -1}, {5, 0}}

// InLand says whether the hexagon [q, r] is land in a world with every
// player's place taken. It says what worldgen.Land.Kind does, which a tool
// may not reach: a test of package zones holds the two together.
func InLand(q, r int) bool {
	far := func(v int) bool { return v < -landRings || v > landRings }
	return !far(q) && !far(r) && !far(q+r) && !slices.Contains(noLand, [2]int{q, r})
}

// RGBA gives the zone's tint, and whether it is a colour #rrggbb.
func (z Zone) RGBA() (color.RGBA, bool) {
	if len(z.Tint) != 7 || z.Tint[0] != '#' {
		return color.RGBA{}, false
	}
	v, err := strconv.ParseUint(z.Tint[1:], 16, 32)
	return color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, err == nil
}

// danger says whether a colour looks like the reds and oranges that are kept
// for danger: a strong colour within 40 degrees of red towards yellow, or
// 15 towards pink.
func danger(c color.RGBA) bool {
	r, g, b := int(c.R), int(c.G), int(c.B)
	least := min(g, b)
	strong := r > max(g, b) && 2*(r-least) >= r
	return strong && 60*(g-b) <= 40*(r-least) && 60*(b-g) <= 15*(r-least)
}
