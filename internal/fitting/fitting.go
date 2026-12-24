// Package fitting is the catalogue of the 3 cm pieces that players put on
// their builds (#459, docs/fine-building.md): which piece each
// world.FittingID is, what it is called, and what it goes on. It also groups
// and searches them for the Build Library (library.go), and works
// out where one goes when a player aims at a surface, the space it takes,
// and which one a player looks at. The server and the game both use it. It
// draws nothing: internal/detail does that.
package fitting

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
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
	Doorway Mount = "doorway" // stands on the floor, in the middle of an opening if there is one
)

// MaxSide is the longest side of a piece that can be a fitting, in voxels:
// four blocks. Pick looks this far from its line for one that reaches in.
const MaxSide = 4 * world.Voxels

// litMaterial is the one named material that is lit by itself
// (detail.GlassLit). A piece glows by it as by a colour that says "glow". The
// test in internal/detail holds this against what the game draws.
const litMaterial = "glass_lit"

// Spec is one kind of fitting.
type Spec struct {
	ID    world.FittingID
	Piece string // the file in data/pieces, without ".json"
	Name  string // what the player reads
	Group string // its heading in the Build Library
	Mount Mount
	Words []string // what else a player may search for, in small letters
	// Size and Anchor are the piece's own, in voxels.
	Size, Anchor [3]int
	// Earned is the lasting thing (quest.Rewards.Opens) that lets a keeper put
	// it down, "" for one that everybody has.
	Earned string
}

// Catalogue is every kind of fitting, in the Build Library's order.
type Catalogue struct {
	list   []Spec
	byID   map[world.FittingID]int
	groups []Group // parts of list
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
			ID     int    `json:"id"`
			Piece  string `json:"piece"`
			Name   string `json:"name"`
			Group  string `json:"group"`
			Mount  Mount  `json:"mount"`
			Words  string `json:"words,omitempty"`
			Earned string `json:"earned,omitempty"`
		} `json:"fittings"`
	}
	if err := strictjson.Decode(b, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", File, err)
	}
	c := &Catalogue{byID: map[world.FittingID]int{}}
	names, groups := map[string]bool{}, map[string]bool{}
	for i, f := range file.Fittings {
		bad := func(format string, args ...any) (*Catalogue, error) {
			return nil, fmt.Errorf("%s: fittings[%d] (%s): %s", File, i, f.Piece, fmt.Sprintf(format, args...))
		}
		if f.ID < 1 || f.ID >= int(world.FittingEnd) {
			return bad("id %d is not 1 to %d", f.ID, world.FittingEnd-1)
		}
		s := Spec{ID: world.FittingID(f.ID), Piece: f.Piece, Name: f.Name, Group: f.Group, Mount: f.Mount, Words: strings.Fields(strings.ToLower(f.Words)), Earned: f.Earned}
		if _, twice := c.byID[s.ID]; twice {
			return bad("id %d is there twice", f.ID)
		}
		if strings.TrimSpace(f.Name) == "" || len(f.Name) > 24 || strings.TrimSpace(f.Group) == "" {
			return bad("it needs a group, and a name of at most 24 letters")
		}
		if name := strings.ToLower(f.Name); names[name] {
			return bad("two are called %q", f.Name)
		} else {
			names[name] = true
		}
		if i == 0 || f.Group != file.Fittings[i-1].Group {
			if groups[f.Group] {
				return bad("the group %q is in two places: put its entries together", f.Group)
			}
			groups[f.Group] = true
		}
		if !slices.Contains([]Mount{Floor, Wall, Ceiling, Doorway}, f.Mount) {
			return bad("mount %q is not floor, wall, ceiling or doorway", f.Mount)
		}
		raw, err := piece(f.Piece)
		if err != nil {
			return bad("%v", err)
		}
		var p struct {
			Size    [3]int `json:"size"`
			Anchor  [3]int `json:"anchor"`
			Palette []struct {
				Material string `json:"material"`
				Glow     bool   `json:"glow"`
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
			glows = glows || e.Glow || e.Material == litMaterial
		}
		if glows != (s.ID.Light() > 0) {
			return bad("a piece that glows has an id from %d up, and no other has", world.LitFitting)
		}
		s.Size, s.Anchor = p.Size, p.Anchor
		c.byID[s.ID] = len(c.list)
		c.list = append(c.list, s)
	}
	for from, i := 0, 1; i <= len(c.list); i++ {
		if i == len(c.list) || c.list[i].Group != c.list[from].Group {
			c.groups = append(c.groups, Group{Name: c.list[from].Group, Kinds: c.list[from:i:i]})
			from = i
		}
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

// Snap is the step, in voxels, that Seat lines the aimed place up to: a
// quarter of a block. For careful work the player moves a fitting by one
// voxel with the arrow keys after that.
const Snap = world.Voxels / 4

// Seat works out where a fitting goes when a player aims at a surface.
// voxel is the world's voxel just outside the surface that the line met,
// and face the way the surface looks, one of the six directions. toward is
// the turn whose front looks at the player (Toward), for a fitting that
// stands or hangs; one on a wall turns its back to the wall. ok is false
// when the fitting does not go on such a surface.
//
// The middle of the fitting goes to the aimed place, lined up to Snap. If
// small cubes are in its way there, it slides along the surface, by up to
// half its size, to the nearest place that is clear of them; if there is
// none, to the one with the least of it in a wall and its anchor voxel
// free. So a player who points at an empty spot in a corner is not told
// that something is there. A Doorway fitting goes to the middle of the
// opening that is aimed at. w is only read.
func (s *Spec) Seat(w *world.World, voxel, face [3]int, toward uint8, mirror bool) (home [3]int, f world.Fitting, ok bool) {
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
	case Floor, Doorway:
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
	from, to := s.reach(f.Turn, mirror)
	var b box
	for a := range voxel {
		b.size[a] = to[a] - from[a]
		b.anchor[a] = -from[a]
		switch {
		case a == along && face[a] > 0:
			b.lo[a] = voxel[a]
		case a == along:
			b.lo[a] = voxel[a] + 1 - b.size[a]
		default:
			b.lo[a] = floorDiv(2*voxel[a]+1+Snap, 2*Snap)*Snap - b.size[a]/2
		}
	}
	if s.Mount == Doorway {
		b.centre(w, voxel, int(f.Turn&1)*2)
	}
	b.settle(w, along)
	for a := range home {
		at := b.lo[a] + b.anchor[a]
		home[a] = floorDiv(at, world.Voxels)
		f.At[a] = uint8(at - home[a]*world.Voxels)
	}
	return home, f, true
}

// box is the space of a fitting that is being seated, in the world's
// voxels: its lowest corner, its size, and its anchor voxel from the
// corner.
type box struct{ lo, size, anchor [3]int }

// cubeAt reports whether the voxel p is in a small cube that is there.
func cubeAt(w *world.World, p [3]int) bool {
	var c, q [3]int
	for a := range p {
		c[a] = floorDiv(p[a], world.Voxels)
		q[a] = (p[a] - c[a]*world.Voxels) / 2
	}
	return w.HasPiece(c[0], c[1], c[2], q[0], q[1], q[2])
}

// isClear reports whether the box from lo of a size holds no part of a small
// cube.
func isClear(w *world.World, lo, size [3]int) bool {
	for y := floorDiv(lo[1], 2) * 2; y < lo[1]+size[1]; y += 2 {
		for z := floorDiv(lo[2], 2) * 2; z < lo[2]+size[2]; z += 2 {
			for x := floorDiv(lo[0], 2) * 2; x < lo[0]+size[0]; x += 2 {
				if cubeAt(w, [3]int{x, y, z}) {
					return false
				}
			}
		}
	}
	return true
}

// centre moves the box, along axis a, to the middle of the opening that the
// voxel aim is in, if there is one it fits: something on both sides, no
// more than twice the box apart.
func (b *box) centre(w *world.World, aim [3]int, a int) {
	slice, one := b.lo, b.size
	one[a] = 1
	open := func(at int) bool { slice[a] = at; return isClear(w, slice, one) }
	if !open(aim[a]) {
		return
	}
	lo, hi := aim[a], aim[a]+1 // the opening, from lo up to hi
	for ; open(lo - 1); lo-- {
		if hi-lo >= 2*b.size[a] {
			return
		}
	}
	for ; open(hi); hi++ {
		if hi-lo >= 2*b.size[a] {
			return
		}
	}
	if hi-lo >= b.size[a] {
		b.lo[a] = lo + (hi-lo-b.size[a])/2
	}
}

// settle slides the box over the surface that looks along an axis until
// it is clear, as Seat says.
func (b *box) settle(w *world.World, along int) {
	if isClear(w, b.lo, b.size) {
		return
	}
	u, v := (along+1)%3, (along+2)%3
	ru, rv := (b.size[u]+1)/2+Snap, (b.size[v]+1)/2+Snap
	ou, ov := b.lo[u]-ru, b.lo[v]-rv
	nu, nv := b.size[u]+2*ru, b.size[v]+2*rv
	// How much is in the way over each place of the surface, added up from
	// the corner, so the sum over any box is four look-ups.
	sum := make([]int, (nu+1)*(nv+1))
	at := func(i, j int) *int { return &sum[i*(nv+1)+j] }
	for i := range nu {
		for j := range nv {
			n := 0
			p := [3]int{}
			p[u], p[v] = ou+i, ov+j
			if i > 0 && p[u]&1 == 1 { // the same small cubes as the voxel before
				n = *at(i, j+1) - *at(i, j) - *at(i-1, j+1) + *at(i-1, j)
			} else {
				for d := range b.size[along] {
					p[along] = b.lo[along] + d
					if cubeAt(w, p) {
						n++
					}
				}
			}
			*at(i+1, j+1) = n + *at(i, j+1) + *at(i+1, j) - *at(i, j)
		}
	}
	best, bestSum, bestFar := b.lo, -1, 0
	for i := 0; i <= 2*ru; i++ {
		for j := 0; j <= 2*rv; j++ {
			n := *at(i+b.size[u], j+b.size[v]) - *at(i, j+b.size[v]) - *at(i+b.size[u], j) + *at(i, j)
			far := (i-ru)*(i-ru) + (j-rv)*(j-rv)
			if bestSum >= 0 && (n > bestSum || n == bestSum && far >= bestFar) {
				continue
			}
			lo := b.lo
			lo[u], lo[v] = ou+i, ov+j
			if n > 0 && cubeAt(w, [3]int{lo[0] + b.anchor[0], lo[1] + b.anchor[1], lo[2] + b.anchor[2]}) {
				continue
			}
			best, bestSum, bestFar = lo, n, far
		}
	}
	b.lo = best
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
	far = math.Inf(1)
	c.Along(w, from, dir, reach, func(at [3]int, g world.Fitting, in float64) {
		if in < far {
			home, f, far, ok = at, g, in, true
		}
	})
	if !ok {
		far = 0
	}
	return home, f, far, ok
}

// Along calls do for every fitting whose box a line meets, in no order of
// distance: from a point, along dir, for at most reach blocks. in is how far
// along the line its box begins, in blocks: 0 when the line starts in it.
func (c *Catalogue) Along(w *world.World, from, dir [3]float64, reach float64, do func(home [3]int, f world.Fitting, in float64)) {
	length := math.Sqrt(dir[0]*dir[0] + dir[1]*dir[1] + dir[2]*dir[2])
	if !(length > 0) || math.IsInf(length, 0) || !(reach > 0) || reach > world.ChunkSize {
		return
	}
	var lo, hi [3]int
	const pad = MaxSide / world.Voxels
	for a := range from {
		if math.IsNaN(from[a]) || math.Abs(from[a]) > 1e6 {
			return
		}
		dir[a] /= length
		end := from[a] + dir[a]*reach
		lo[a] = int(math.Floor(min(from[a], end))) - pad
		hi[a] = int(math.Floor(max(from[a], end))) + pad + 1
	}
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
		if in <= out {
			do(at, g, in)
		}
	})
}
