// Package keep lays out the Keep, the giants' castle in the Heart, from
// data/keep/keep.json (docs/keep.md). Read checks a plan; Stamp writes its
// blocks into a world; Rev names the blocks a plan gives, so a saved world
// knows when its Keep is out of date.
//
// All positions in a plan are blocks relative to the Keep's middle at the
// top of the Crag: x east, y up, z south. The Keep's middle is a corner
// between four columns (the Heart's middle), so a plan that is symmetric in
// its numbers gives symmetric blocks.
//
// The package does not import the world's layout (worldgen, hexgrid), so
// the design tools may read a plan. Whether a plan fits the Heart is the
// layout's question: Outside counts its stone outside any test of columns,
// and worldgen checks it with the Land's own Heart.
package keep

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// File is the plan's path in the data folder.
const File = "keep/keep.json"

// version is the $schema_version this package reads.
const version = 1

// generator is the version of the code that turns a plan into blocks. It
// is part of Rev: a change to this package that changes the blocks a plan
// gives raises it, so saved worlds stamp their Keep again. The test
// TestTheShippedKeepsBlocks fails when the blocks change and this does not.
const generator = 2

// LowestGround is the lowest the land can be at the Heart's middle: the
// middle of a placed hexagon is levelled at least two blocks over the water
// (worldgen's dry, held to this by a test there). The Crag's top is
// Crag.Height over it in every world (see Base).
const LowestGround = 188

// Heartfire is the top block of the world, block 511: it is kept for the
// Heartfire's flame (part K4), and no stone of the Keep may be in it.
const Heartfire = world.WorldSizeY - 1

// Roofs a tower may have.
const (
	RoofCone    = "cone"    // a stone cone over the top floor
	RoofFlat    = "flat"    // a flat top with a crenellated parapet
	RoofBrazier = "brazier" // flat, with room for the Heartfire's brazier (part K4)
)

// Sides of a hall a door may be on.
var sides = map[string]bool{"north": true, "south": true, "east": true, "west": true}

// Plan is a Keep as keep.json describes it.
type Plan struct {
	Version int     `json:"$schema_version"`
	Note    string  `json:"note,omitempty"`
	Crag    Crag    `json:"crag"`
	Walls   []Wall  `json:"walls"`
	Towers  []Tower `json:"towers"`
	Halls   []Hall  `json:"halls"`

	top int // the highest block over the Crag's top, plus one
}

// Crag is the rock the Keep stands on: plain stone in part K1 (part K2
// adds its cliffs, the Chasm and the waterfalls).
type Crag struct {
	Radius int `json:"radius"` // in blocks from the Keep's middle
	Height int `json:"height"` // its top over the lowest land (LowestGround)
}

// Wall is a thick wall along a closed line of points, with a wall-walk on
// top between crenellated parapets.
type Wall struct {
	Name      string   `json:"name"`
	Points    [][2]int `json:"points"`    // the middle of the wall, x and z; the last joins the first
	Height    int      `json:"height"`    // the wall-walk's height over the Crag
	Thickness int      `json:"thickness"` // across, parapets included
	Walk      int      `json:"walk"`      // the wall-walk's width between the parapets
	Crenel    int      `json:"crenel"`    // a merlon's length, a gap's length and the parapet's height
	Gates     []Gate   `json:"gates,omitempty"`
}

// Gate is an opening through a wall, from the Crag up.
type Gate struct {
	At     [2]int `json:"at"` // its middle, on the wall's line
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Tower is a round tower: a ring of stone with floors in it and a roof.
type Tower struct {
	Name       string `json:"name"`
	At         [2]int `json:"at"` // its middle, x and z
	Radius     int    `json:"radius"`
	Wall       int    `json:"wall"`   // the ring's thickness
	Height     int    `json:"height"` // the top of the stone over the Crag
	Roof       string `json:"roof"`   // cone, flat or brazier
	RoofHeight int    `json:"roof_height,omitempty"`
	Crenel     int    `json:"crenel,omitempty"` // a flat roof's merlons
	Floors     []int  `json:"floors"`           // the height of each floor over the Crag
}

// Hall is a long hall: a box of walls, a ceiling inside, and a pitched
// roof whose ridge runs along its longer side.
type Hall struct {
	Name    string  `json:"name"`
	Min     [2]int  `json:"min"`    // the outside's corner to the north-west, x and z
	Max     [2]int  `json:"max"`    // the outside's corner to the south-east
	Wall    int     `json:"wall"`   // the walls' thickness
	Height  int     `json:"height"` // the walls' top over the Crag
	Inside  int     `json:"inside"` // the height of the room under the ceiling
	Ridge   int     `json:"ridge"`  // the roof's ridge over the Crag
	Windows Windows `json:"windows"`
	Doors   []Door  `json:"doors,omitempty"`
}

// Windows are open arches along every wall of a hall, spaced evenly from
// the middle of each wall.
type Windows struct {
	Width   int `json:"width"`
	Height  int `json:"height"`
	Spacing int `json:"spacing"` // from the middle of one to the middle of the next
	Sill    int `json:"sill"`    // the bottom's height over the Crag
}

// Door is an opening in the middle of a side of a hall, from the floor up.
type Door struct {
	Side   string `json:"side"` // north, south, east or west
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Read reads and checks a plan. name is the file's name, for messages.
func Read(name string, b []byte) (*Plan, error) {
	p, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return p, nil
}

func read(b []byte) (*Plan, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	p := new(Plan)
	if err := strictjson.Decode(b, p); err != nil {
		return nil, err
	}
	if err := p.check(); err != nil {
		return nil, err
	}
	return p, nil
}

var shipped struct {
	plan *Plan
	err  error
	done bool
}

// Shipped gives the plan built into the game, data/keep/keep.json. Its
// tests check it reads.
func Shipped() (*Plan, error) {
	if !shipped.done {
		b, err := data.Keep.ReadFile(File)
		if err == nil {
			shipped.plan, err = Read(File, b)
		}
		shipped.err, shipped.done = err, true
	}
	return shipped.plan, shipped.err
}

// MustShipped is Shipped for code that cannot go on without the Keep.
func MustShipped() *Plan {
	p, err := Shipped()
	if err != nil {
		panic(err)
	}
	return p
}

// Rev names the blocks the plan gives: a hash of the plan and of the code
// that stamps it. Two plans with the same Rev stamp the same blocks.
func (p *Plan) Rev() string {
	c := *p
	c.Note = "" // words for people, not blocks
	b, err := json.Marshal(c)
	if err != nil {
		panic(err) // a Plan is plain numbers and strings
	}
	h := sha256.New()
	fmt.Fprintf(h, "keep generator %d\n", generator)
	h.Write(b)
	return hex.EncodeToString(h.Sum(nil)[:16])
}

// Top is how high the Keep stands over the Crag's top, in blocks: its
// highest block is Top-1 over it.
func (p *Plan) Top() int { return p.top }

// Reach is how far from the Keep's middle a block of the plan may be, on
// x and on z: every block is in the square of this half-width round it.
func (p *Plan) Reach() int {
	r := p.Crag.Radius
	for _, w := range p.Walls {
		for _, pt := range w.Points {
			r = max(r, abs(pt[0])+w.Thickness, abs(pt[1])+w.Thickness)
		}
	}
	for _, t := range p.Towers {
		r = max(r, abs(t.At[0])+t.Radius, abs(t.At[1])+t.Radius)
	}
	for _, h := range p.Halls {
		r = max(r, abs(h.Min[0]), abs(h.Min[1]), abs(h.Max[0]), abs(h.Max[1]))
	}
	return r + 1
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// limit is the most any length or position in a plan may be: more than
// the Heart reaches, so a typo of an extra digit is refused before it is
// drawn.
const limit = 1000

// check refuses a plan that is not one the generator can stamp in the
// Heart: lengths that are not positive or are too big, parts over the top
// of the world, names used twice. Whether it fits in the Heart is checked
// by the layout (Outside).
func (p *Plan) check() error {
	var errs []error
	bad := func(at, what string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: %s", at, fmt.Sprintf(what, args...)))
	}
	size := func(at, name string, v, least int) {
		if v < least || v > limit {
			bad(at, "%s %d is not from %d to %d", name, v, least, limit)
		}
	}
	position := func(at string, p [2]int) {
		if p[0] < -limit || p[0] > limit {
			bad(at, "x %d is not from %d to %d", p[0], -limit, limit)
		}
		if p[1] < -limit || p[1] > limit {
			bad(at, "z %d is not from %d to %d", p[1], -limit, limit)
		}
	}
	size("crag", "radius", p.Crag.Radius, 1)
	size("crag", "height", p.Crag.Height, 0)
	names := map[string]string{}
	named := func(at, name string) {
		switch {
		case name == "":
			bad(at, "no name")
		case names[name] != "":
			bad(at, "the name %q is %s's too", name, names[name])
		default:
			names[name] = at
		}
	}
	if len(p.Walls)+len(p.Towers)+len(p.Halls) == 0 {
		bad("plan", "no walls, towers or halls")
	}
	for i, w := range p.Walls {
		at := fmt.Sprintf("walls[%d]", i)
		named(at, w.Name)
		if len(w.Points) < 3 {
			bad(at, "a closed wall needs 3 points or more, not %d", len(w.Points))
		}
		for j, pt := range w.Points {
			position(fmt.Sprintf("%s.points[%d]", at, j), pt)
			if pt == w.Points[(j+1)%len(w.Points)] {
				bad(at, "points[%d] and the next are the same point", j)
			}
		}
		size(at, "height", w.Height, 1)
		size(at, "thickness", w.Thickness, 1)
		size(at, "walk", w.Walk, 0)
		size(at, "crenel", w.Crenel, 0)
		if w.Walk > w.Thickness {
			bad(at, "walk %d is wider than the wall's thickness %d", w.Walk, w.Thickness)
		}
		for j, g := range w.Gates {
			gat := fmt.Sprintf("%s.gates[%d]", at, j)
			position(gat+".at", g.At)
			size(gat, "width", g.Width, 1)
			size(gat, "height", g.Height, 1)
			if g.Height > w.Height {
				bad(gat, "height %d is over the wall's %d", g.Height, w.Height)
			}
			if len(w.Points) >= 3 && !onLine(w.Points, g.At) {
				bad(gat, "at %v is not on the wall's line", g.At)
			}
		}
	}
	for i, t := range p.Towers {
		at := fmt.Sprintf("towers[%d]", i)
		named(at, t.Name)
		position(at+".at", t.At)
		size(at, "radius", t.Radius, 2)
		size(at, "wall", t.Wall, 1)
		size(at, "height", t.Height, 1)
		if t.Wall >= t.Radius {
			bad(at, "wall %d leaves no room inside radius %d", t.Wall, t.Radius)
		}
		switch t.Roof {
		case RoofCone:
			size(at, "roof_height", t.RoofHeight, 1)
			if t.Crenel != 0 {
				bad(at, "a cone roof has no crenels")
			}
		case RoofFlat, RoofBrazier:
			size(at, "crenel", t.Crenel, 0)
			if t.Height < roofThick {
				bad(at, "height %d is shorter than its %d-block roof", t.Height, roofThick)
			}
			if t.RoofHeight != 0 {
				bad(at, "a %s roof has no roof_height", t.Roof)
			}
		default:
			bad(at, "roof %q is not cone, flat or brazier", t.Roof)
		}
		last := 0
		for j, f := range t.Floors {
			fat := fmt.Sprintf("%s.floors[%d]", at, j)
			if f < 1 || f > limit {
				size(fat, "height", f, 1)
				continue
			}
			if f <= last || f > t.Height-roofThick-floorThick {
				bad(at, "floors[%d] %d is not over the one below and under the roof", j, f)
			}
			last = f
		}
	}
	for i, h := range p.Halls {
		at := fmt.Sprintf("halls[%d]", i)
		named(at, h.Name)
		position(at+".min", h.Min)
		position(at+".max", h.Max)
		wide, deep := h.Max[0]-h.Min[0], h.Max[1]-h.Min[1]
		size(at, "width (max x - min x)", wide, 3)
		size(at, "depth (max z - min z)", deep, 3)
		size(at, "wall", h.Wall, 1)
		size(at, "inside", h.Inside, 1)
		if 2*h.Wall >= min(wide, deep) {
			bad(at, "walls %d thick leave no room inside", h.Wall)
		}
		if h.Inside+floorThick > h.Height {
			bad(at, "inside %d and its ceiling are over the walls' height %d", h.Inside, h.Height)
		}
		size(at, "height", h.Height, 1)
		if h.Ridge < h.Height || h.Ridge > h.Height+limit {
			bad(at, "ridge %d is under the walls' height %d", h.Ridge, h.Height)
		}
		ww := h.Windows
		size(at, "windows.width", ww.Width, 1)
		size(at, "windows.height", ww.Height, 1)
		size(at, "windows.sill", ww.Sill, 0)
		size(at, "windows.spacing", ww.Spacing, ww.Width+1)
		if ww.Width >= 1 && ww.Width <= limit && ww.Width > min(wide, deep)-4*h.Wall {
			bad(at, "windows.width %d does not fit every wall between its corners", ww.Width)
		}
		if ww.Sill+ww.Height > h.Inside {
			bad(at, "windows reach %d, over the ceiling at %d", ww.Sill+ww.Height, h.Inside)
		}
		seen := map[string]bool{}
		for j, d := range h.Doors {
			dat := fmt.Sprintf("%s.doors[%d]", at, j)
			if !sides[d.Side] {
				bad(dat, "side %q is not north, south, east or west", d.Side)
			}
			if seen[d.Side] {
				bad(dat, "a second door on the %s side", d.Side)
			}
			seen[d.Side] = true
			size(dat, "width", d.Width, 1)
			size(dat, "height", d.Height, 1)
			long := wide
			if d.Side == "east" || d.Side == "west" {
				long = deep
			}
			if d.Width > long-2*h.Wall {
				bad(dat, "width %d is wider than the wall inside", d.Width)
			}
			if d.Height > h.Inside {
				bad(dat, "height %d is over the ceiling at %d", d.Height, h.Inside)
			}
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	// The plan's numbers are good: lay it out, and check where it goes.
	top := 0
	p.spans(func(x, z, y0, y1 int, b world.BlockID) {
		if b != world.Air {
			top = max(top, y1)
		}
	})
	p.top = top
	if most := Heartfire - LowestGround - p.Crag.Height; top > most {
		bad("plan", "it stands %d blocks over the Crag; with the Crag's top at %d (%d over the lowest land, %d), %d fit under block %d, the Heartfire's", top, LowestGround+p.Crag.Height, p.Crag.Height, LowestGround, most, Heartfire)
	}
	return errors.Join(errs...)
}

// Outside counts the columns of stone of the plan for which in (columns
// relative to the Keep's middle) says false: 0 when the plan fits. The
// layout gives in: the Heart's columns (worldgen.Land.KeepOutside).
func (p *Plan) Outside(in func(x, z int) bool) int {
	seen := map[[2]int]bool{}
	p.spans(func(x, z, y0, y1 int, b world.BlockID) {
		if b != world.Air && !in(x, z) {
			seen[[2]int{x, z}] = true
		}
	})
	return len(seen)
}

// onLine reports whether a point is on a closed line of points: within
// half a block of one of its segments.
func onLine(pts [][2]int, at [2]int) bool {
	for i, a := range pts {
		if segDist2(a, pts[(i+1)%len(pts)], 2*at[0], 2*at[1]) <= 1 {
			return true
		}
	}
	return false
}
