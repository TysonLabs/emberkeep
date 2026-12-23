// Package fitting is the catalogue of the 3 cm pieces that players put on
// their builds (#459, docs/fine-building.md): which piece each
// world.FittingID is, what it is called, and what it goes on. It also works
// out where one goes when a player aims at a surface, the space it takes,
// and which one a player looks at. The server and the game both use it. It
// draws nothing: internal/detail does that.
package fitting

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// File is the catalogue's file in data.Fittings.
const File = "fittings/fittings.json"

// Mount is what a fitting goes on.
type Mount string

const (
	Floor   Mount = "floor"   // stands on the top of something
	Wall    Mount = "wall"    // its back, z 0, is against a side
	Ceiling Mount = "ceiling" // hangs from an underside
)

// MaxSide is the longest side of a piece that can be a fitting, in voxels:
// four blocks. Pick looks this far from its line for one that reaches in.
const MaxSide = 4 * world.Voxels

// Spec is one kind of fitting.
type Spec struct {
	ID    world.FittingID
	Piece string // the file in data/pieces, without ".json"
	Name  string // what the player reads
	Group string // its heading in the Build Library
	Mount Mount
	// Size and Anchor are the piece's own, in voxels.
	Size, Anchor [3]int
}

// Catalogue is every kind of fitting, in the Build Library's order.
type Catalogue struct {
	list []Spec
	byID map[world.FittingID]int
}

// All lists the kinds. The slice must not be changed.
func (c *Catalogue) All() []Spec { return c.list }

// Spec gives the kind with an ID, or nil. An ID read from a save or sent
// by a player is checked with it.
func (c *Catalogue) Spec(id world.FittingID) *Spec {
	if i, ok := c.byID[id]; ok {
		return &c.list[i]
	}
	return nil
}

var shipped = sync.OnceValues(func() (*Catalogue, error) {
	b, err := data.Fittings.ReadFile(File)
	if err != nil {
		return nil, err
	}
	return Read(b, func(piece string) ([]byte, error) { return data.Pieces.ReadFile("pieces/" + piece + ".json") })
})

// Shipped gives the catalogue in the game's data. It is read once.
func Shipped() (*Catalogue, error) { return shipped() }

// Read reads a catalogue. piece gives the file of a piece, of which it
// reads the size, the anchor and whether it glows; internal/detail checks
// the rest. An ID is for good: it is in saves. So the file is only added
// to, and a kind that is no longer offered stays in it.
func Read(b []byte, piece func(name string) ([]byte, error)) (*Catalogue, error) {
	if _, err := strictjson.Version(b, 1); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	var file struct {
		Version  int `json:"$schema_version"`
		Fittings []struct {
			ID    int    `json:"id"`
			Piece string `json:"piece"`
			Name  string `json:"name"`
			Group string `json:"group"`
			Mount Mount  `json:"mount"`
		} `json:"fittings"`
	}
	if err := strictjson.Decode(b, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	c := &Catalogue{byID: map[world.FittingID]int{}}
	for i, f := range file.Fittings {
		bad := func(format string, args ...any) (*Catalogue, error) {
			return nil, fmt.Errorf("%s: fittings[%d] (%s): %s", File, i, f.Piece, fmt.Sprintf(format, args...))
		}
		if f.ID < 1 || f.ID >= int(world.FittingEnd) {
			return bad("id %d is not 1 to %d", f.ID, world.FittingEnd-1)
		}
		s := Spec{ID: world.FittingID(f.ID), Piece: f.Piece, Name: f.Name, Group: f.Group, Mount: f.Mount}
		if _, twice := c.byID[s.ID]; twice {
			return bad("id %d is there twice", f.ID)
		}
		if strings.TrimSpace(f.Name) == "" || len(f.Name) > 24 || strings.TrimSpace(f.Group) == "" {
			return bad("it needs a group, and a name of at most 24 letters")
		}
		if f.Mount != Floor && f.Mount != Wall && f.Mount != Ceiling {
			return bad("mount %q is not floor, wall or ceiling", f.Mount)
		}
		raw, err := piece(f.Piece)
		if err != nil {
			return bad("%v", err)
		}
		var p struct {
			Size    [3]int `json:"size"`
			Anchor  [3]int `json:"anchor"`
			Palette []struct {
				Glow bool `json:"glow"`
			} `json:"palette"`
		}
		if err := json.Unmarshal(raw, &p); err != nil {
			return bad("%v", err)
		}
		for a := range p.Size {
			if p.Size[a] < 1 || p.Size[a] > MaxSide || p.Anchor[a] < 0 || p.Anchor[a] >= p.Size[a] {
				return bad("the piece's size %v or anchor %v cannot be a fitting's: at most %d a side", p.Size, p.Anchor, MaxSide)
			}
		}
		glows := false
		for _, e := range p.Palette {
			glows = glows || e.Glow
		}
		if glows != (s.ID.Light() > 0) {
			return bad("a piece that glows has an id from %d up, and no other has", world.LitFitting)
		}
		s.Size, s.Anchor = p.Size, p.Anchor
		c.byID[s.ID] = len(c.list)
		c.list = append(c.list, s)
	}
	return c, nil
}

// reach gives the piece's box about its anchor voxel, mirrored and turned:
// from lo up to, not including, hi.
func (s *Spec) reach(turn uint8, mirror bool) (lo, hi [3]int) {
	for a := range lo {
		lo[a], hi[a] = -s.Anchor[a], s.Size[a]-s.Anchor[a]
	}
	if mirror {
		lo[0], hi[0] = 1-hi[0], 1-lo[0]
	}
	for range turn & 3 {
		lo[0], hi[0], lo[2], hi[2] = 1-hi[2], 1-lo[2], lo[0], hi[0]
	}
	return lo, hi
}

// Box gives the space a fitting takes, in the world's voxels, from lo up
// to, not including, hi. home is the block it is in.
func (s *Spec) Box(home [3]int, f world.Fitting) (lo, hi [3]int) {
	lo, hi = s.reach(f.Turn, f.Mirror)
	for a := range lo {
		at := home[a]*world.Voxels + int(f.At[a])
		lo[a] += at
		hi[a] += at
	}
	return lo, hi
}

// Snap and Fine are the steps, in voxels, that Seat lines a fitting up to:
// a quarter of a block, and one voxel for careful work.
const (
	Snap = world.Voxels / 4
	Fine = 1
)

// Seat works out where a fitting goes when a player aims at a surface.
// voxel is the world's voxel just outside the surface that the line met,
// and face the way the surface looks, one of the six directions. toward is
// the turn whose front looks at the player (Toward), for a fitting that
// stands or hangs; one on a wall turns its back to the wall. The middle of
// the fitting goes to the aimed place, lined up to step. ok is false when
// the fitting does not go on such a surface.
func (s *Spec) Seat(voxel, face [3]int, toward uint8, mirror bool, step int) (home [3]int, f world.Fitting, ok bool) {
	along := -1 // the axis the surface looks along
	for a, d := range face {
		if d == 0 {
			continue
		}
		if along >= 0 || d != 1 && d != -1 {
			return home, f, false
		}
		along = a
	}
	switch s.Mount {
	case Floor:
		ok = along == 1 && face[1] == 1
	case Ceiling:
		ok = along == 1 && face[1] == -1
	case Wall:
		if ok = along == 0 || along == 2; ok {
			toward = Toward(float64(face[0]), float64(face[2]))
		}
	}
	if !ok {
		return home, f, false
	}
	f = world.Fitting{ID: s.ID, Turn: toward & 3, Mirror: mirror}
	lo, hi := s.reach(f.Turn, mirror)
	step = max(step, 1)
	for a := range voxel {
		var at int // where the anchor voxel goes
		switch {
		case a == along && face[a] > 0:
			at = voxel[a] - lo[a]
		case a == along:
			at = voxel[a] + 1 - hi[a]
		default:
			middle := floorDiv(2*voxel[a]+1+step, 2*step) * step
			at = middle - (hi[a]-lo[a])/2 - lo[a]
		}
		home[a] = floorDiv(at, world.Voxels)
		f.At[a] = uint8(at - home[a]*world.Voxels)
	}
	return home, f, true
}

// Toward gives the turn whose front looks most along (x, z): from a
// fitting to the player, for one that stands.
func Toward(x, z float64) uint8 {
	if math.Abs(x) > math.Abs(z) {
		if x < 0 {
			return 1
		}
		return 3
	}
	if z < 0 {
		return 2
	}
	return 0
}

func floorDiv(a, b int) int {
	q := a / b
	if a%b < 0 {
		q--
	}
	return q
}

// Pick finds the first fitting whose box a line meets: from a point, along
// dir, for at most reach blocks. far is how far along it is met, in
// blocks, to compare with the block the same line meets.
func (c *Catalogue) Pick(w *world.World, from, dir [3]float64, reach float64) (home [3]int, f world.Fitting, far float64, ok bool) {
	length := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	if !(length > 0) || math.IsInf(length, 0) || !(reach > 0) || reach > world.ChunkSize {
		return home, f, 0, false
	}
	var lo, hi [3]int
	const pad = MaxSide / world.Voxels
	for a := range from {
		if math.IsNaN(from[a]) || math.Abs(from[a]) > 1e6 {
			return home, f, 0, false
		}
		dir[a] /= length
		end := from[a] + dir[a]*reach
		lo[a] = int(math.Floor(min(from[a], end))) - pad
		hi[a] = int(math.Floor(max(from[a], end))) + pad + 1
	}
	far = math.Inf(1)
	w.EachFitting(lo, hi, func(x, y, z int, g world.Fitting) {
		s := c.Spec(g.ID)
		if s == nil {
			return
		}
		at := [3]int{x, y, z}
		blo, bhi := s.Box(at, g)
		in, out := 0.0, reach
		for a := range from {
			l, h := float64(blo[a])/world.Voxels, float64(bhi[a])/world.Voxels
			if dir[a] == 0 {
				if from[a] < l || from[a] >= h {
					return
				}
				continue
			}
			p, q := (l-from[a])/dir[a], (h-from[a])/dir[a]
			in, out = max(in, min(p, q)), min(out, max(p, q))
		}
		if in <= out && in < far {
			home, f, far, ok = at, g, in, true
		}
	})
	if !ok {
		far = 0
	}
	return home, f, far, ok
}
