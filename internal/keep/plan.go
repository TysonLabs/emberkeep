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

// version is the $schema_version this package writes. Version 3 (part K7)
// adds the caverns. Versions 1 (part K1) and 2 (part K2) are read too:
// version 2 is version 3 without caverns, and version 1 is version 2 with
// none of the parts K2 added, every part on the Crag's top.
const version = 3

// generator is the version of the code that turns a plan into blocks. It
// is part of Rev: a change to this package that changes the blocks a plan
// gives raises it, so saved worlds stamp their Keep again. The test
// TestTheShippedKeepsBlocks fails when the blocks change and this does not.
const generator = 10 // 10: a torch between every two larders, no window against a house's doorway, and the first giant's kinder face (#459)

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

// Under-deck shapes a ramp may have.
const (
	UnderNone   = ""       // a deck 2 blocks thick and nothing under it
	UnderFill   = "fill"   // stone from down to the deck: a stair or a road on the ground
	UnderArches = "arches" // piers down to down, with round arches between them
	UnderArch   = "arch"   // one arch from end to end, depth thick at the ends
)

// The ends of a ramp that may meet the land.
const (
	LandFrom = "from"
	LandTo   = "to"
)

// Ways a statue may face.
var facings = map[string]bool{"north": true, "south": true, "east": true, "west": true}

// Plan is a Keep as keep.json describes it.
type Plan struct {
	Version  int       `json:"$schema_version"`
	Note     string    `json:"note,omitempty"`
	Crag     Crag      `json:"crag"`
	Chasm    *Chasm    `json:"chasm,omitempty"`
	Ledges   []Ledge   `json:"ledges,omitempty"`
	Terraces []Terrace `json:"terraces,omitempty"`
	Walls    []Wall    `json:"walls"`
	Towers   []Tower   `json:"towers"`
	Halls    []Hall    `json:"halls"`
	Ramps    []Ramp    `json:"ramps,omitempty"`
	Statues  []Statue  `json:"statues,omitempty"`
	// The Hearthyard (optional in version 2, part K5): its dressing, the dungeon
	// arches and the quest board.
	Yard   *Yard  `json:"yard,omitempty"`
	Arches []Arch `json:"arches,omitempty"`
	Board  *Board `json:"board,omitempty"`
	// Hearth is where the Heart's hearth stands, x and z, on the stone
	// under it (part K2: the Hearthyard).
	Hearth *[2]int `json:"hearth,omitempty"`
	// The insides (optional in version 2, part K6): the corridors in the
	// middle ward's terrace and the authored pieces.
	Corridors []Corridor `json:"corridors,omitempty"`
	Pieces    []Piece    `json:"pieces,omitempty"`
	// Caverns are the hall under the Crag (part K7).
	Caverns *Caverns `json:"caverns,omitempty"`
	// The secrets (optional, part K8): hidden rooms, levers and keys.
	Secrets *Secrets `json:"secrets,omitempty"`

	top        int           // the highest block over the Crag's top, plus one
	shapes     []*pieceShape // the pieces' shapes, as Pieces
	pieceBytes []byte        // the pieces' files, for Rev
}

// Chasm is the gorge round the Crag: open from its floor to the sky
// between the Crag's cliff and its outer edge.
type Chasm struct {
	Outer int `json:"outer"` // its outer edge, in blocks from the Keep's middle
	Floor int `json:"floor"` // its floor over the Crag's top (below 0)
	Mist  int `json:"mist"`  // the top of the mist over the Crag's top: the mist thickens from it down to the floor
}

// Ledge is a shelf cut into the Crag's cliff: a band of the Crag between
// two radii, from one way out from the middle round to another (the short
// way), its floor rising evenly from y[0] to y[1] on the way round, and
// open to the sky over it. Ledges laid one inside another and higher make
// a road that switches back up the cliff.
type Ledge struct {
	Name    string `json:"name"`
	Inner   int    `json:"inner"` // the band's inner radius: the rock face behind the shelf
	Outer   int    `json:"outer"` // its outer radius
	From    [2]int `json:"from"`  // the way out from the middle where it starts, x and z (any point on that line)
	To      [2]int `json:"to"`    // the way out where it ends
	Y       [2]int `json:"y"`     // the floor's height over the Crag's top at the start and at the end
	Parapet int    `json:"parapet"`
}

// Terrace is a raised platform of stone: everything inside its outline
// filled from the Crag's top up to top, with an optional crenellated
// parapet round its edge.
type Terrace struct {
	Name    string   `json:"name"`
	Points  [][2]int `json:"points"` // the outline, x and z; the last joins the first
	Top     int      `json:"top"`    // its top over the Crag's top
	Edge    int      `json:"edge"`   // the parapet's thickness inside the outline, 0 for none
	Parapet int      `json:"parapet,omitempty"`
	Crenel  int      `json:"crenel,omitempty"`
}

// Ramp is a straight road, stair or bridge from one point to another: its
// floor rises evenly from one end to the other in whole blocks, so a
// keeper walks up it one block at a time.
type Ramp struct {
	Name    string `json:"name"`
	From    [3]int `json:"from"`  // x, y (the floor's height over the Crag's top) and z
	To      [3]int `json:"to"`    // the other end
	Width   int    `json:"width"` // parapets included
	Parapet int    `json:"parapet"`
	// Clear is the air kept over the floor, cut through whatever is
	// there (a tower's wall, for a bridge between towers); 0 for none.
	Clear   int    `json:"clear"`
	Under   string `json:"under,omitempty"`   // none, fill, arches or arch
	Down    int    `json:"down,omitempty"`    // with fill or arches: how low the stone goes
	Span    int    `json:"span,omitempty"`    // with arches: an arch's opening
	Pier    int    `json:"pier,omitempty"`    // with arches: a pier's length
	Depth   int    `json:"depth,omitempty"`   // with arch: its thickness at the ends
	Covered bool   `json:"covered,omitempty"` // walls as high as clear on both sides, and a roof
	// Steps makes a stair of giant steps this high (part K5): the deck
	// climbs in steps of Steps blocks. Keeper is how wide the keeper stair
	// at each side is, inside the parapets, that climbs a block at a time.
	Steps  int `json:"steps,omitempty"`
	Keeper int `json:"keeper,omitempty"`
	// Land says which end, if any, meets the land: there its floor is the
	// land's surface (Stamp reads it), not y.
	Land string `json:"land,omitempty"`
}

// Statue is a giant keeper of stone on a square pedestal, holding a sword
// point down in front of them.
type Statue struct {
	Name     string `json:"name"`
	At       [2]int `json:"at"`
	Base     int    `json:"base"`     // the statue's feet over the Crag's top
	Height   int    `json:"height"`   // from its feet to the top of its head
	Facing   string `json:"facing"`   // north, south, east or west
	Pedestal int    `json:"pedestal"` // the pedestal's foot over the Crag's top
	Width    int    `json:"width"`    // the pedestal's side
	// Pose is how the figure stands: "" (or "sword") with its hands on a
	// sword's pommel, or "flame" holding a brazier of embers up over its head
	// (part K5).
	Pose string `json:"pose,omitempty"`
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
	Name   string   `json:"name"`
	Points [][2]int `json:"points"` // the middle of the wall, x and z; the last joins the first unless open
	// Open says the line does not close: a wall across a road, from its
	// first point to its last (2 points or more).
	Open      bool   `json:"open,omitempty"`
	Base      int    `json:"base,omitempty"` // the height it stands at over the Crag's top
	Height    int    `json:"height"`         // the wall-walk's height over its base
	Thickness int    `json:"thickness"`      // across, parapets included
	Walk      int    `json:"walk"`           // the wall-walk's width between the parapets
	Crenel    int    `json:"crenel"`         // a merlon's length, a gap's length and the parapet's height
	Gates     []Gate `json:"gates,omitempty"`
	// Buttress is how far apart the buttresses on the wall's outer face
	// are, middle to middle (0: none). Only a closed wall has them.
	Buttress int `json:"buttress,omitempty"`
}

// Gate is an opening through a wall, from its base up.
type Gate struct {
	At     [2]int `json:"at"` // its middle, on the wall's line
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

// Tower is a round tower: a ring of stone with floors in it and a roof.
type Tower struct {
	Name   string `json:"name"`
	At     [2]int `json:"at"` // its middle, x and z
	Radius int    `json:"radius"`
	Wall   int    `json:"wall"`           // the ring's thickness
	Base   int    `json:"base,omitempty"` // the height it stands at over the Crag's top
	// Foot is how far under its base the tower goes on down, solid, so a
	// tower at the edge of a terrace stands on the ground below it.
	Foot       int    `json:"foot,omitempty"`
	Height     int    `json:"height"` // the top of the stone over its base
	Roof       string `json:"roof"`   // cone, flat or brazier
	RoofHeight int    `json:"roof_height,omitempty"`
	Crenel     int    `json:"crenel,omitempty"` // a flat roof's merlons
	Floors     []int  `json:"floors"`           // the height of each floor over its base
	// Tiles roofs a cone in red tile, not slate.
	Tiles bool `json:"tiles,omitempty"`
	// Turrets is how many small turrets stand on the tower's top, one at
	// each corner between the four ways: 0 or 4.
	Turrets int `json:"turrets,omitempty"`
	// Banners is how many banners hang from it: 1, on the side facing out
	// from the Keep's middle, or 4, one each way.
	Banners int `json:"banners,omitempty"`
	// Stair (part K6) is how high a keeper's stair round the inside of the
	// wall climbs in a turn, starting at the base at StairWay; 0 for none.
	// Doors are cut through the wall.
	Stair    int         `json:"stair,omitempty"`
	StairWay string      `json:"stair_way,omitempty"`
	Doors    []TowerDoor `json:"doors,omitempty"`
}

// Hall is a long hall: a box of walls, a ceiling inside, and a pitched
// roof whose ridge runs along its longer side.
type Hall struct {
	Name    string  `json:"name"`
	Min     [2]int  `json:"min"`            // the outside's corner to the north-west, x and z
	Max     [2]int  `json:"max"`            // the outside's corner to the south-east
	Wall    int     `json:"wall"`           // the walls' thickness
	Base    int     `json:"base,omitempty"` // the height it stands at over the Crag's top
	Height  int     `json:"height"`         // the walls' top over its base
	Inside  int     `json:"inside"`         // the height of the room under the ceiling
	Ridge   int     `json:"ridge"`          // the roof's ridge over its base
	Windows Windows `json:"windows"`
	Doors   []Door  `json:"doors,omitempty"`
	// Furnish (part K6) dresses its inside: "great" for the Great Hall.
	Furnish string `json:"furnish,omitempty"`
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
	if _, err := strictjson.Version(b, 1, 2, version); err != nil {
		return nil, err
	}
	p := new(Plan)
	if err := strictjson.Decode(b, p); err != nil {
		return nil, err
	}
	if p.Version < 3 && p.Caverns != nil {
		return nil, fmt.Errorf("caverns are in version 3 and later, not %d", p.Version)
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
	h.Write(p.pieceBytes) // the pieces' blocks are the plan's too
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
		outside := w.Thickness
		if w.Buttress > 0 {
			outside += buttressDeep
		}
		for _, pt := range w.Points {
			r = max(r, abs(pt[0])+outside, abs(pt[1])+outside)
		}
	}
	for _, t := range p.Towers {
		// A cone's eaves, a banner and a turret stand at most two blocks
		// past the wall.
		outside := t.Radius + 2
		r = max(r, abs(t.At[0])+outside, abs(t.At[1])+outside)
	}
	for _, h := range p.Halls {
		r = max(r, abs(h.Min[0]), abs(h.Min[1]), abs(h.Max[0]), abs(h.Max[1]))
	}
	if p.Chasm != nil {
		r = max(r, p.Chasm.Outer)
	}
	if c := p.Caverns; c != nil {
		for _, l := range c.Layers {
			r = max(r, l.Radius+l.Rough+caveJag+caveVein)
		}
		for _, w := range c.Wells {
			r = max(r, abs(w.At[0])+w.Size/2, abs(w.At[1])+w.Size/2)
		}
		for _, t := range c.Tunnels {
			for _, e := range [][2]int{t.From, t.To} {
				r = max(r, abs(e[0])+t.Width, abs(e[1])+t.Width)
			}
		}
	}
	for _, l := range p.Ledges {
		r = max(r, l.Outer)
	}
	for _, t := range p.Terraces {
		for _, pt := range t.Points {
			r = max(r, abs(pt[0]), abs(pt[1]))
		}
	}
	for _, m := range p.Ramps {
		for _, e := range [][3]int{m.From, m.To} {
			r = max(r, abs(e[0])+m.Width, abs(e[2])+m.Width)
		}
	}
	for _, s := range p.Statues {
		r = max(r, abs(s.At[0])+s.Width, abs(s.At[1])+s.Width, abs(s.At[0])+s.Height, abs(s.At[1])+s.Height)
	}
	r = max(r, p.yardReach(), p.insideReach())
	return r + 1
}

// HearthAt gives where the Heart's hearth stands: x and z, and y, the
// height of the stone under it over the Crag's top. ok is false for a plan
// with no hearth.
func (p *Plan) HearthAt() (x, y, z int, ok bool) {
	if p.Hearth == nil {
		return 0, 0, 0, false
	}
	y, ok = p.support(2*p.Hearth[0], 2*p.Hearth[1])
	return p.Hearth[0], y, p.Hearth[1], ok
}

// HeartfireAt gives where the Heartfire burns: the middle of the first
// tower with a brazier roof, x and z from the Keep's middle. Its flame is
// in block Heartfire, over the tower's crown. ok is false for a plan with
// no brazier.
func (p *Plan) HeartfireAt() (x, z int, ok bool) {
	for _, t := range p.Towers {
		if t.Roof == RoofBrazier {
			return t.At[0], t.At[1], true
		}
	}
	return 0, 0, false
}

// CragReach is how far from the Keep's middle the Crag's cliff may stand
// out: every block of the Crag over the land, and of the Keep on it, is
// within this distance of the middle, on x and z.
func (p *Plan) CragReach() int { return p.Crag.Radius + cragOut }

// Hidden gives the rock round the caverns that nobody over it can see
// into: every block under top (under the Crag's top, negative) and within
// radius of the Keep's middle, inside the cliff's deepest bite and every
// ledge cut in it. The wells open it from above: wells gives each one's
// square, [x0, z0, x1, z1) round the Keep's middle, which is not hidden;
// the tunnels open it only from the Chasm. ok is false for a plan with no
// caverns. The client leaves out its far chunks (#433).
func (p *Plan) Hidden() (radius, top int, wells [][4]int, ok bool) {
	if p.Caverns == nil || len(p.Caverns.Layers) == 0 {
		return 0, 0, nil, false
	}
	for _, w := range p.Caverns.Wells {
		h := w.Size / 2
		wells = append(wells, [4]int{w.At[0] - h, w.At[1] - h, w.At[0] + h, w.At[1] + h})
	}
	radius = p.Crag.Radius - cragIn
	for _, l := range p.Ledges {
		radius = min(radius, l.Inner)
	}
	return radius, -caveShell, wells, true
}

// Hall gives the great cavern's reach across the level from the Keep's
// middle, its bottom (the lake's bed) and its top, over the Crag's top,
// for the client's light and haze in it; ok is false with no caverns.
func (p *Plan) Hall() (reach, bottom, top int, ok bool) {
	c := p.Caverns
	if c == nil || len(c.Layers) == 0 {
		return 0, 0, 0, false
	}
	return c.layout().reach, c.Layers[0].Y[0], c.Layers[len(c.Layers)-1].Y[1], true
}

// CaveFalls gives the caverns' waterfalls as Falls does the Crag's: each
// one's middle, the bottom of the pocket it pours from and the lake's face
// it lands on.
func (p *Plan) CaveFalls() []Fall {
	c := p.Caverns
	if c == nil || len(c.Layers) == 0 {
		return nil
	}
	v := c.layout()
	var fs []Fall
	for i, f := range c.Falls {
		fs = append(fs, Fall{X: float64(f.At[0]), Z: float64(f.At[1]), Top: v.tops[i], Foot: v.floor})
	}
	return fs
}

// ChasmMist gives the Chasm's inner and outer radius, and its mist's top
// and its floor over the Crag's top, for the client's mist; ok is false
// for a plan with no Chasm.
func (p *Plan) ChasmMist() (inner, outer, top, floor int, ok bool) {
	if p.Chasm == nil {
		return 0, 0, 0, 0, false
	}
	return p.Crag.Radius, p.Chasm.Outer, p.Chasm.Mist, p.Chasm.Floor, true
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
	// height checks a height over the Crag's top, which may be below it.
	height := func(at, name string, v int) {
		if v < -limit || v > limit {
			bad(at, "%s %d is not from %d to %d", name, v, -limit, limit)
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
		least := 3
		if w.Open {
			least = 2
		}
		if len(w.Points) < least {
			bad(at, "a wall that is %s needs %d points or more, not %d", map[bool]string{true: "open", false: "closed"}[w.Open], least, len(w.Points))
		}
		for j, pt := range w.Points {
			position(fmt.Sprintf("%s.points[%d]", at, j), pt)
			if (!w.Open || j+1 < len(w.Points)) && pt == w.Points[(j+1)%len(w.Points)] {
				bad(at, "points[%d] and the next are the same point", j)
			}
		}
		height(at, "base", w.Base)
		size(at, "height", w.Height, 1)
		size(at, "thickness", w.Thickness, 1)
		size(at, "walk", w.Walk, 0)
		size(at, "crenel", w.Crenel, 0)
		if w.Walk > w.Thickness {
			bad(at, "walk %d is wider than the wall's thickness %d", w.Walk, w.Thickness)
		}
		if w.Buttress != 0 && (w.Open || w.Buttress < buttressLeast || w.Buttress > limit) {
			bad(at, "buttress %d is not 0, or %d to %d on a closed wall", w.Buttress, buttressLeast, limit)
		}
		for j, g := range w.Gates {
			gat := fmt.Sprintf("%s.gates[%d]", at, j)
			position(gat+".at", g.At)
			size(gat, "width", g.Width, 1)
			size(gat, "height", g.Height, 1)
			if g.Height > w.Height {
				bad(gat, "height %d is over the wall's %d", g.Height, w.Height)
			}
			if len(w.Points) >= least && !onLine(w.Points, w.Open, g.At) {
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
		height(at, "base", t.Base)
		if t.Foot < -limit || t.Foot > 0 {
			bad(at, "foot %d is not from %d to 0", t.Foot, -limit)
		}
		switch {
		case t.Wall > t.Radius:
			bad(at, "wall %d is thicker than radius %d", t.Wall, t.Radius)
		case t.Wall == t.Radius && len(t.Floors) > 0:
			// A wall as thick as the radius is a solid tower.
			bad(at, "a solid tower (wall %d, radius %d) has no floors", t.Wall, t.Radius)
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
		if t.Turrets != 0 && (t.Turrets != 4 || t.Radius < turretLeast) {
			bad(at, "turrets %d is not 0, or 4 on a tower of radius %d or more", t.Turrets, turretLeast)
		}
		if t.Banners != 0 && t.Banners != 1 && t.Banners != 4 {
			bad(at, "banners %d is not 0, 1 or 4", t.Banners)
		}
		if t.Tiles && t.Roof != RoofCone {
			bad(at, "tiles roof a cone, not a %s roof", t.Roof)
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
		height(at, "base", h.Base)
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
	p.checkV2(bad, size, position, height, named)
	p.checkV3(bad, size, position, height, named)
	p.checkInsides(bad, size, position, height, named)

	p.checkCaverns(bad, size, position, height)
	p.checkSecrets(bad, size, position, height)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	// Each part stands on the stone under it: the Crag, a terrace, a
	// ledge or the Chasm's floor.
	p.checkFooting(bad)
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
// layout gives in: the Heart's columns (worldgen.Land.KeepOutside). A
// column whose stone a later part cuts away, as a tunnel of the caverns
// cuts the scree in the Chasm, is not stone, nor is the rock under the
// land the Keep stands on.
func (p *Plan) Outside(in func(x, z int) bool) int {
	type span struct {
		y0, y1 int
		b      world.BlockID
	}
	cols := map[[2]int][]span{}
	add := func(floor int) emit {
		return func(x, z, y0, y1 int, b world.BlockID) {
			if y0 = max(y0, floor); y0 < y1 && !in(x, z) {
				k := [2]int{x, z}
				cols[k] = append(cols[k], span{y0, y1, b})
			}
		}
	}
	// The shapes stand on the rock under the land, which is the land's:
	// they go down to the Chasm's floor, or the lowest land, as Stamp lays
	// them on the land's site. The caverns are carved under it.
	low := -p.Crag.Height
	if p.Chasm != nil {
		low = min(low, p.Chasm.Floor)
	}
	p.overRock(nil, add(low))
	p.cavernSpans(add(deep))
	n := 0
	for _, ss := range cols {
		// The last span over a block wins: from the last span back, a
		// span of stone with a block no later span covers is stone left.
		var later [][2]int
		for i := len(ss) - 1; i >= 0; i-- {
			s := ss[i]
			if s.b != world.Air && !covers(later, s.y0, s.y1) {
				n++
				break
			}
			later = append(later, [2]int{s.y0, s.y1})
		}
	}
	return n
}

// covers reports whether the spans cover every block from y0 up to y1.
func covers(spans [][2]int, y0, y1 int) bool {
	for y0 < y1 {
		next := y0
		for _, s := range spans {
			if s[0] <= y0 && s[1] > next {
				next = s[1]
			}
		}
		if next == y0 {
			return false
		}
		y0 = next
	}
	return true
}

// onLine reports whether a point is on a line of points, closed unless
// open: within half a block of one of its segments.
func onLine(pts [][2]int, open bool, at [2]int) bool {
	for i, a := range pts {
		if open && i+1 == len(pts) {
			break
		}
		if segDist2(a, pts[(i+1)%len(pts)], 2*at[0], 2*at[1]) <= 1 {
			return true
		}
	}
	return false
}
