// Package wildlife is the harmless animals of the land (#387): birds,
// rabbits, squirrels, deer, frogs, butterflies, fireflies and fish. They
// make the world feel alive.
//
// Wildlife lives on each player's computer only. Nothing is sent over the
// network and the server knows nothing of it: each computer places the
// animals from the world seed, the place and the time, so two players
// see much the same animals, and may see slightly different ones. The
// animals are only drawn. They never block building, attacks or
// movement, and nothing can harm them.
//
// The kinds, where each lives, when it is out, how it moves, how shy it
// is and how it looks are in data/wildlife/wildlife.json. The format is in
// "wildlife/wildlife.json" in docs/tooling.md. The reader is strict
// (internal/strictjson), as the other data readers are.
//
// It does not use the graphics library.
package wildlife

import (
	"fmt"
	"strconv"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// File is where the file is, in the data folder.
const File = "wildlife/wildlife.json"

// version is the version of wildlife.json this code reads.
const version = 1

// Habitat is a kind of place an animal is found in.
type Habitat string

const (
	// Meadow is open grass with no tree over it.
	Meadow Habitat = "meadow"
	// Woods is grass under the crown of a tree.
	Woods Habitat = "woods"
	// Shore is dry grass or sand with water a few blocks away.
	Shore Habitat = "shore"
	// Water is a pond or a lake at least 2 blocks deep.
	Water Habitat = "water"
	// Perch is the top of a tree's crown or of something built: a roof or
	// a wall.
	Perch Habitat = "perch"
	// Sky is a flock flying over. Flocks are not placed by place but by
	// time: now and then one crosses the sky over the camera.
	Sky Habitat = "sky"
)

var habitats = []Habitat{Meadow, Woods, Shore, Water, Perch, Sky}

// Move is how an animal gets about.
type Move string

const (
	Hop     Move = "hop"     // rabbits and frogs: bounds over the ground
	Run     Move = "run"     // squirrels and deer: walks and runs on four legs
	Fly     Move = "fly"     // birds: perches, and takes off when frightened
	Flutter Move = "flutter" // butterflies and fireflies: drifts in the air
	Swim    Move = "swim"    // fish: under the water
)

var moves = []Move{Hop, Run, Fly, Flutter, Swim}

// When is the time of day an animal is out.
type When string

const (
	Day   When = "day"
	Night When = "night"
	Any   When = "any"
)

// Out says whether an animal of this time is out by day (night false) or
// by night.
func (w When) Out(night bool) bool {
	return w == Any || (w == Night) == night
}

// The roles a part of a figure can have. The drawing moves each part by
// its role: legs swing with the stride, wings flap, a tail sways and a
// head dips.
const (
	RoleBody      = "body"
	RoleHead      = "head"
	RoleLegFront  = "leg_front"
	RoleLegBack   = "leg_back"
	RoleWingLeft  = "wing_left"
	RoleWingRight = "wing_right"
	RoleTail      = "tail"
)

var roles = []string{RoleBody, RoleHead, RoleLegFront, RoleLegBack, RoleWingLeft, RoleWingRight, RoleTail}

// Tint is the colour name a slab uses for the animal's own colour: one of
// its kind's tints, chosen for each animal.
const Tint = "tint"

// Tuning is a wildlife.json as it is read. Each name ends in its unit:
// blocks, blocks_s (blocks a second), s (seconds).
type Tuning struct {
	Version int `json:"$schema_version"`
	// VisibleCap is the most animals drawn at once: the nearest to the
	// camera.
	VisibleCap int `json:"visible_cap"`
	// Animals live within ReachBlocks of the camera, across the ground,
	// and are drawn within DrawBlocks of it. Past the reach they are
	// forgotten, and placed again from the seed when the camera comes
	// back.
	ReachBlocks float64 `json:"reach_blocks"`
	DrawBlocks  float64 `json:"draw_blocks"`
	// CellBlocks is the side of the square of land each group is placed in.
	CellBlocks int `json:"cell_blocks"`
	// A keeper going faster than RunningBlocksS over the ground is running
	// (a walk is 9, a sprint 14), and frightens animals from further away.
	RunningBlocksS float64 `json:"running_blocks_s"`
	// FlockEveryS is how often a flock may cross the sky, and FlockChance
	// how likely one does each time.
	FlockEveryS float64 `json:"flock_every_s"`
	FlockChance float64 `json:"flock_chance"`
	Kinds       []Kind  `json:"kinds"`
}

// Kind is one kind of animal.
type Kind struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Habitats are where it is found.
	Habitats []Habitat `json:"habitats"`
	// Biomes are the biomes it lives in; none means every biome. Biomes
	// are not built yet (see "The land" in docs/design.md): every place is
	// in every biome until they are.
	Biomes []string `json:"biomes"`
	When   When     `json:"when"`
	// GroupsPerCell is the chance that a cell of land holds a group of it,
	// where the cell has its habitat. A group is GroupMin to GroupMax
	// animals, within SpreadBlocks of each other.
	GroupsPerCell float64 `json:"groups_per_cell"`
	GroupMin      int     `json:"group_min"`
	GroupMax      int     `json:"group_max"`
	SpreadBlocks  float64 `json:"spread_blocks"`
	Move          Move    `json:"move"`
	// It goes about at SpeedBlocksS, and flees at FleeSpeedBlocksS.
	SpeedBlocksS     float64 `json:"speed_blocks_s"`
	FleeSpeedBlocksS float64 `json:"flee_speed_blocks_s"`
	// It flees from a keeper nearer than ShyBlocks, and from a running
	// keeper nearer than WaryBlocks. A walking keeper can come as close as
	// ShyBlocks. 0 for both: it does not flee.
	ShyBlocks  float64 `json:"shy_blocks"`
	WaryBlocks float64 `json:"wary_blocks"`
	// WanderBlocks is how far from where it was placed it goes about.
	WanderBlocks float64 `json:"wander_blocks"`
	// HeightBlocks is the lowest and highest it flies or drifts above the
	// ground, or for a fish how deep under the water's surface it swims.
	HeightBlocks [2]float64 `json:"height_blocks"`
	// Glows says it is drawn at full brightness, as a firefly is.
	Glows bool `json:"glows"`
	// Scale is the side of one voxel of its figure, in 1/16 blocks: 1.5
	// draws a figure half as large again.
	Scale float64 `json:"scale"`
	// Tints are the colours an animal of the kind may have, as #rrggbb:
	// the slabs coloured "tint" take one of them.
	Tints  []string `json:"tints"`
	Figure []Part   `json:"figure"`
}

// Has says whether the kind lives in a habitat.
func (k *Kind) Has(h Habitat) bool {
	for _, x := range k.Habitats {
		if x == h {
			return true
		}
	}
	return false
}

// InBiome says whether the kind lives in a biome. "" is every biome.
func (k *Kind) InBiome(b string) bool {
	if len(k.Biomes) == 0 || b == "" {
		return true
	}
	for _, x := range k.Biomes {
		if x == b {
			return true
		}
	}
	return false
}

// Part is one piece of an animal's figure, moved as one.
type Part struct {
	Role string `json:"role"`
	// Joint is the point it turns about, in voxels of 1/16 block from the
	// figure's middle at the ground: x forwards, y up, z to its right.
	Joint [3]float64 `json:"joint"`
	Slabs []Slab     `json:"slabs"`
}

// Slab is a box of voxels: both corners are included.
type Slab struct {
	Box    []int  `json:"box"` // x0, y0, z0, x1, y1, z1
	Colour string `json:"colour"`
}

// RGB gives a colour #rrggbb as its three parts.
func RGB(s string) (r, g, b uint8, ok bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8(v >> 8), uint8(v), true
}

// Read reads a wildlife.json. name is the file's name, for messages.
func Read(name string, b []byte) (*Tuning, error) {
	t, err := read(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return t, nil
}

func read(b []byte) (*Tuning, error) {
	if _, err := strictjson.Version(b, version); err != nil {
		return nil, err
	}
	t := new(Tuning)
	if err := strictjson.Decode(b, t); err != nil {
		return nil, err
	}
	return t, t.check()
}

// figureReach is how far from its middle a slab may reach, in voxels: 4
// blocks.
const figureReach = 64

func between(v, lo, hi float64) bool { return v >= lo && v <= hi }

// check checks what a type cannot: names, ranges and figures.
func (t *Tuning) check() error {
	switch {
	case t.VisibleCap < 1 || t.VisibleCap > 200:
		return fmt.Errorf("visible_cap %d: want 1 to 200", t.VisibleCap)
	case !between(t.ReachBlocks, 16, 160):
		return fmt.Errorf("reach_blocks %g: want 16 to 160", t.ReachBlocks)
	case !between(t.DrawBlocks, 8, t.ReachBlocks):
		return fmt.Errorf("draw_blocks %g: want 8 to reach_blocks (%g)", t.DrawBlocks, t.ReachBlocks)
	case t.CellBlocks < 4 || t.CellBlocks > 64:
		return fmt.Errorf("cell_blocks %d: want 4 to 64", t.CellBlocks)
	case !between(t.RunningBlocksS, 1, 40):
		return fmt.Errorf("running_blocks_s %g: want 1 to 40", t.RunningBlocksS)
	case !between(t.FlockEveryS, 5, 3600):
		return fmt.Errorf("flock_every_s %g: want 5 to 3600", t.FlockEveryS)
	case !between(t.FlockChance, 0, 1):
		return fmt.Errorf("flock_chance %g: want 0 to 1", t.FlockChance)
	case len(t.Kinds) == 0:
		return fmt.Errorf("kinds: none")
	}
	ids := map[string]bool{}
	for i := range t.Kinds {
		k := &t.Kinds[i]
		if err := k.check(); err != nil {
			return fmt.Errorf("kinds[%d] (%s): %w", i+1, k.ID, err)
		}
		if ids[k.ID] {
			return fmt.Errorf("kinds[%d]: id %q is used twice", i+1, k.ID)
		}
		ids[k.ID] = true
	}
	return nil
}

func (k *Kind) check() error {
	switch {
	case k.ID == "" || k.Name == "":
		return fmt.Errorf("an id and a name are needed")
	case len(k.Habitats) == 0:
		return fmt.Errorf("habitats: none")
	case k.When != Day && k.When != Night && k.When != Any:
		return fmt.Errorf("when %q: want day, night or any", k.When)
	case !between(k.GroupsPerCell, 0, 1):
		return fmt.Errorf("groups_per_cell %g: want 0 to 1", k.GroupsPerCell)
	case k.GroupMin < 1 || k.GroupMax < k.GroupMin || k.GroupMax > 12:
		return fmt.Errorf("group_min %d and group_max %d: want 1 <= min <= max <= 12", k.GroupMin, k.GroupMax)
	case !between(k.SpreadBlocks, 0, 32):
		return fmt.Errorf("spread_blocks %g: want 0 to 32", k.SpreadBlocks)
	case !between(k.SpeedBlocksS, 0.1, 30):
		return fmt.Errorf("speed_blocks_s %g: want 0.1 to 30", k.SpeedBlocksS)
	case !between(k.FleeSpeedBlocksS, k.SpeedBlocksS, 40):
		return fmt.Errorf("flee_speed_blocks_s %g: want speed_blocks_s (%g) to 40", k.FleeSpeedBlocksS, k.SpeedBlocksS)
	case !between(k.ShyBlocks, 0, 40) || !between(k.WaryBlocks, k.ShyBlocks, 60):
		return fmt.Errorf("shy_blocks %g and wary_blocks %g: want 0 <= shy <= wary, shy up to 40 and wary up to 60", k.ShyBlocks, k.WaryBlocks)
	case !between(k.WanderBlocks, 0, 48):
		return fmt.Errorf("wander_blocks %g: want 0 to 48", k.WanderBlocks)
	case !between(k.Scale, 0.25, 4):
		return fmt.Errorf("scale %g: want 0.25 to 4", k.Scale)
	case !between(k.HeightBlocks[0], 0, 64) || !between(k.HeightBlocks[1], k.HeightBlocks[0], 64):
		return fmt.Errorf("height_blocks %v: want 0 <= low <= high <= 64", k.HeightBlocks)
	}
	found := false
	for _, m := range moves {
		found = found || k.Move == m
	}
	if !found {
		return fmt.Errorf("move %q: want one of %v", k.Move, moves)
	}
	for _, h := range k.Habitats {
		ok := false
		for _, x := range habitats {
			ok = ok || h == x
		}
		if !ok {
			return fmt.Errorf("habitat %q: want one of %v", h, habitats)
		}
		if (h == Perch || h == Sky) != (k.Move == Fly) {
			return fmt.Errorf("habitat %q with move %q: perches and the sky are for flying animals, and flying animals live only there", h, k.Move)
		}
		if (h == Water) != (k.Move == Swim) {
			return fmt.Errorf("habitat %q with move %q: the water is for swimming animals, and swimming animals live only there", h, k.Move)
		}
	}
	for _, b := range k.Biomes {
		if b == "" {
			return fmt.Errorf("biomes: an empty name")
		}
	}
	if len(k.Tints) == 0 {
		return fmt.Errorf("tints: none; give at least one colour")
	}
	for _, c := range k.Tints {
		if _, _, _, ok := RGB(c); !ok {
			return fmt.Errorf("tints: %q is not a colour #rrggbb", c)
		}
	}
	if len(k.Figure) == 0 {
		return fmt.Errorf("figure: no parts")
	}
	bodies := 0
	for i, p := range k.Figure {
		ok := false
		for _, r := range roles {
			ok = ok || p.Role == r
		}
		if !ok {
			return fmt.Errorf("figure[%d]: role %q: want one of %v", i+1, p.Role, roles)
		}
		if p.Role == RoleBody {
			bodies++
		}
		if len(p.Slabs) == 0 {
			return fmt.Errorf("figure[%d] (%s): no slabs", i+1, p.Role)
		}
		for j, s := range p.Slabs {
			if len(s.Box) != 6 {
				return fmt.Errorf("figure[%d] (%s): slabs[%d]: box has %d numbers: want x0, y0, z0, x1, y1, z1", i+1, p.Role, j+1, len(s.Box))
			}
			for a := 0; a < 3; a++ {
				lo, hi := s.Box[a], s.Box[a+3]
				if lo > hi || lo < -figureReach || hi > figureReach {
					return fmt.Errorf("figure[%d] (%s): slabs[%d]: box %v: each low corner at most its high corner, within %d voxels", i+1, p.Role, j+1, s.Box, figureReach)
				}
			}
			if _, _, _, ok := RGB(s.Colour); !ok && s.Colour != Tint {
				return fmt.Errorf("figure[%d] (%s): slabs[%d]: colour %q: want #rrggbb or %q", i+1, p.Role, j+1, s.Colour, Tint)
			}
		}
	}
	if bodies != 1 {
		return fmt.Errorf("figure: %d parts are the body: want one", bodies)
	}
	return nil
}

var (
	builtOnce sync.Once
	built     *Tuning
)

// Built gives the tuning built into the program. A built-in file that does
// not read is a mistake in the program: a test reads it.
func Built() *Tuning {
	builtOnce.Do(func() {
		b, err := data.Wildlife.ReadFile(File)
		if err == nil {
			built, err = Read(File, b)
		}
		if err != nil {
			panic(err)
		}
	})
	return built
}
