// Package carve is real carving of the ground in combat places: a hit takes
// whole layers of small cubes (world.Parts) off the top of the floor's
// blocks, at most MostLayers deep, and the ground grows back later. The
// server decides every carve and tells the players in that world with
// proto.Carved and proto.Healed; a game applies them with Apply and Heal.
//
// Carving changes only the look of the ground. Movement, collision, aiming
// and creatures treat a carved block as a whole one, as they do any parted
// block.
//
// Every number is in data/effects/carve.json: the rules per material, the
// footprints per move, the caps, the regrow times and the network budget.
// The design is design/vfx/vfx_destruction_v1.md (sections 2, 3, 4 and 10)
// on the design branch.
//
// It does not use the graphics library.
package carve

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// rulesVersion is the version of carve.json this code reads.
const rulesVersion = 1

// Rules are the numbers of carving, as data/effects/carve.json holds them.
// Each name ends in its unit.
type Rules struct {
	Version int `json:"$schema_version"`
	// MostLayers is how deep a column of small cubes may be carved, in
	// layers below the block's top: 2.
	MostLayers int `json:"most_layers"`
	// FeetAboveFloorMost is how high above the floor a player's feet may be
	// for a blow to carve it: a player in the air does not reach the ground.
	FeetAboveFloorMost float64 `json:"feet_above_floor_most_blocks"`
	// Materials gives, by block name, how many layers a light and a heavy
	// hit take. A block not named here never carves.
	Materials map[string]Material `json:"materials"`
	// Moves gives each move's footprint, by the move's name.
	Moves map[string]Move `json:"moves"`
	// Grounds and Dungeon are the rules of each kind of combat place.
	Grounds Place `json:"grounds"`
	Dungeon Place `json:"dungeon"`
	// MostPerChunk is the most carved blocks one chunk holds at once.
	MostPerChunk int    `json:"most_blocks_per_chunk"`
	Regrow       Regrow `json:"regrow"`
	// HealedBatchMs is the shortest time between two Healed events of one
	// world: blocks that grow back in between are sent together.
	HealedBatchMs float64 `json:"healed_batch_ms"`
	Budget        Budget  `json:"budget"`
}

// Material is how many layers a hit takes from one kind of block, and how
// the faces a carve lays bare look.
type Material struct {
	Light int `json:"light_layers"`
	Heavy int `json:"heavy_layers"`
	// ExposedPercent is how much lighter (more than 0) or darker (less
	// than 0) the faces a carve lays bare are than the block's own tile,
	// in percent of each colour channel: sand -12, dirt -10, stone 8.
	// Only a block with an exposed tile of its own takes one
	// (world.Tile.MadeFrom); grass shows the dirt tile as it is.
	ExposedPercent float64 `json:"exposed_percent,omitempty"`
}

// The weights of a move: a light hit or a heavy one.
const (
	Light = "light"
	Heavy = "heavy"
)

// Move is where one move carves and how hard.
type Move struct {
	Weight string `json:"weight"` // Light or Heavy
	// ClipToBlow keeps the footprint inside the blow's own rectangle (the
	// Shield slam's 6 × 3 strip).
	ClipToBlow bool   `json:"clip_to_blow"`
	Zones      []Zone `json:"zones"`
	// GrowSteps, when 2 or more, carves the move's paths in that many
	// Carved events, each a further equal part of every path from its
	// start: the first at the attack's hit and the last GrowMs after it,
	// evenly apart. The Cinderhound's furrow grows over its skid this way.
	// 0 carves the whole footprint at once, when the travel ends.
	GrowSteps int     `json:"grow_steps,omitempty"`
	GrowMs    float64 `json:"grow_ms,omitempty"`
}

// mostGrowSteps and MostGrowMs bound a growing move, so it stays well
// inside the budget of Carved events. MostGrowMs also keeps every step
// inside the creature's attack: a server makes the steps while the attack
// is under way, and a creature's recovery ends more than 1000 ms after its
// hit (a test in internal/server checks it).
const (
	mostGrowSteps = 8
	MostGrowMs    = 1000
)

// Times gives when a move carves, in seconds from the start of a
// creature's attack: one time for each Carved event of it, in order. hit
// is the attack's hit, and rest when its travel ends (hit for an attack
// that does not travel). A move that grows (GrowSteps) carves first at the
// hit and last GrowMs later; any other move once, when the travel ends.
// Give step i (from 1) of n to the Hit as Step and Steps.
func (r *Rules) Times(move string, hit, rest float64) []float64 {
	m, ok := r.Moves[move]
	if !ok {
		return nil
	}
	if m.GrowSteps < 2 {
		return []float64{max(hit, rest)}
	}
	out := make([]float64, m.GrowSteps)
	for i := range out {
		out[i] = hit + m.GrowMs/1000*float64(i)/float64(m.GrowSteps-1)
	}
	return out
}

// ExposedShares gives, for each exposed tile, how much lighter (more than
// 0) or darker (less than 0) the atlas paints it, as a share: what
// atlas.Image takes.
func (r *Rules) ExposedShares() map[world.Tile]float64 {
	out := map[world.Tile]float64{}
	for name, m := range r.Materials {
		if b, ok := blockNamed(name); ok && m.ExposedPercent != 0 {
			out[b.Exposed()] = m.ExposedPercent / 100
		}
	}
	return out
}

// The shapes of a Zone.
const (
	// Ellipse is centred AheadBlocks forward and RightBlocks to the right
	// of the move's origin, with radii AlongBlocks along the move's facing
	// and AcrossBlocks across it. A disc has the two radii the same.
	Ellipse = "ellipse"
	// Path is a band WidthBlocks wide along the move's travel: the last
	// LastBlocks of it, up to where the travel ends.
	Path = "path"
)

// Zone is one part of a footprint and how many layers it takes. Where
// zones overlap, a column takes the most layers of those it is in.
type Zone struct {
	Shape  string  `json:"shape"` // Ellipse or Path
	Ahead  float64 `json:"ahead_blocks,omitempty"`
	Right  float64 `json:"right_blocks,omitempty"`
	Along  float64 `json:"along_blocks,omitempty"`
	Across float64 `json:"across_blocks,omitempty"`
	Width  float64 `json:"width_blocks,omitempty"`
	Last   float64 `json:"last_blocks,omitempty"`
	Layers int     `json:"layers"`
}

// Place is the rules of one kind of combat place.
type Place struct {
	// MostBlocks is the most carved blocks at once; past it, the block
	// carved longest ago grows back early.
	MostBlocks int `json:"most_blocks"`
	// ArrivalRadius and TargetRadius protect the ground round where
	// players arrive and round the target to practise on: no block that
	// reaches within this of either is carved. 0 for none.
	ArrivalRadius float64 `json:"arrival_radius_blocks"`
	TargetRadius  float64 `json:"target_radius_blocks"`
	// Regrows says whether carved ground grows back after Regrow.AfterMs.
	// Dungeon carves stay for the visit.
	Regrows bool `json:"regrows"`
}

// Regrow is when carved ground grows back.
type Regrow struct {
	// AfterMs is the wait after the last carve on a block.
	AfterMs float64 `json:"after_ms"`
	// TelegraphAfterHitMs is how long an enemy telegraph still shows after
	// its hit (its flash hold and fade out), and TelegraphCancelMs after a
	// cancel: ground under it does not grow back until then.
	TelegraphAfterHitMs float64 `json:"telegraph_after_hit_ms"`
	TelegraphCancelMs   float64 `json:"telegraph_cancel_ms"`
	// How a game shows ground growing back: the missing parts rise over
	// GrowMs, the lower layer in the first half and the top layer in the
	// second, with the mend shimmer on top: ShimmerColour ("#RRGGBB") at
	// ShimmerShare opacity, fading in and out over ShimmerFadeMs.
	GrowMs        float64 `json:"grow_ms"`
	ShimmerColour string  `json:"shimmer_colour"`
	ShimmerShare  float64 `json:"shimmer_share"`
	ShimmerFadeMs float64 `json:"shimmer_fade_ms"`
}

// Shimmer gives the mend shimmer's colour as red, green and blue.
func (g Regrow) Shimmer() [3]uint8 {
	c, _ := hexColour(g.ShimmerColour)
	return c
}

func badColour(s string) bool { _, err := hexColour(s); return err != nil }

// hexColour reads a colour written "#RRGGBB".
func hexColour(s string) ([3]uint8, error) {
	var c [3]uint8
	if len(s) != 7 || s[0] != '#' {
		return c, fmt.Errorf("%q is not a colour written #RRGGBB", s)
	}
	for i := range c {
		v, err := strconv.ParseUint(s[1+2*i:3+2*i], 16, 8)
		if err != nil {
			return c, fmt.Errorf("%q is not a colour written #RRGGBB", s)
		}
		c[i] = uint8(v)
	}
	return c, nil
}

// Budget is the most carving one world may send. A carve past it is not
// made.
type Budget struct {
	CarvedPerS int `json:"carved_per_s"` // Carved events in any 1 s
	BytesPerS  int `json:"bytes_per_s"`  // bytes of Carved and Healed events in any 1 s
}

// The move names the server carves with.
const (
	Swing           = "swing"
	Slam            = "slam"
	SproutlingLand  = "sproutling_land"
	CinderhoundSkid = "cinderhound_skid"
	BramblebackRoll = "brambleback_roll"
)

// moveNames are the moves a carve.json must give, and the only ones.
var moveNames = []string{Swing, Slam, SproutlingLand, CinderhoundSkid, BramblebackRoll}

// Read reads a carve.json. name is for messages.
func Read(name string, b []byte) (*Rules, error) {
	if _, err := strictjson.Version(b, rulesVersion); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	var r Rules
	if err := strictjson.Decode(b, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if err := r.check(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return &r, nil
}

// BuiltIn reads the carve.json built into the program.
func BuiltIn() (*Rules, error) {
	b, err := data.Effects.ReadFile("effects/carve.json")
	if err != nil {
		return nil, err
	}
	return Read("carve.json", b)
}

// MustBuiltIn is BuiltIn for a program that cannot run without it. The
// built-in file is checked by the tests.
func MustBuiltIn() *Rules {
	r, err := builtIn()
	if err != nil {
		panic(err)
	}
	return r
}

var builtIn = sync.OnceValues(BuiltIn)

var tuned atomic.Pointer[Rules]

// Tuned gives the rules in use: those of Use, or the built-in ones. The
// rules it gives are never changed; Use puts others in their place.
func Tuned() *Rules {
	if r := tuned.Load(); r != nil {
		return r
	}
	return MustBuiltIn()
}

// Use puts rules in use, as a game or the playground does when design's
// -data folder has a carve.json. A server takes the rules in use when it
// starts.
func Use(r *Rules) { tuned.Store(r) }

// blockNamed gives the block of a name.
func blockNamed(name string) (world.BlockID, bool) {
	for b := world.BlockID(1); b.Known(); b++ {
		if b.String() == name {
			return b, true
		}
	}
	return 0, false
}

func (r *Rules) check() error {
	pos := func(v float64) bool { return v > 0 && !math.IsInf(v, 0) }
	non := func(v float64) bool { return v >= 0 && !math.IsInf(v, 0) }
	switch {
	case r.MostLayers < 1 || r.MostLayers > 2:
		// Only the top two layers are sent (proto.Carved) and stored.
		return fmt.Errorf("most_layers is %d: it is 1 or 2", r.MostLayers)
	case !non(r.FeetAboveFloorMost):
		return fmt.Errorf("feet_above_floor_most_blocks is %v", r.FeetAboveFloorMost)
	case r.MostPerChunk < 1:
		return fmt.Errorf("most_blocks_per_chunk is %d", r.MostPerChunk)
	case !pos(r.Regrow.AfterMs) || !non(r.Regrow.TelegraphAfterHitMs) || !non(r.Regrow.TelegraphCancelMs):
		return fmt.Errorf("regrow: every time is a number of ms, and after_ms is more than 0")
	case !pos(r.Regrow.GrowMs) || !non(r.Regrow.ShimmerFadeMs) || r.Regrow.ShimmerFadeMs*2 > r.Regrow.GrowMs:
		return fmt.Errorf("regrow: grow_ms is more than 0, and shimmer_fade_ms at most half of it")
	case !(r.Regrow.ShimmerShare >= 0 && r.Regrow.ShimmerShare <= 1):
		return fmt.Errorf("regrow: shimmer_share is from 0 to 1")
	case badColour(r.Regrow.ShimmerColour):
		return fmt.Errorf("regrow: shimmer_colour %q is not written #RRGGBB", r.Regrow.ShimmerColour)
	case !pos(r.HealedBatchMs):
		return fmt.Errorf("healed_batch_ms is %v", r.HealedBatchMs)
	case r.Budget.CarvedPerS < 1 || r.Budget.BytesPerS < 64:
		return fmt.Errorf("budget: carved_per_s is at least 1 and bytes_per_s at least 64")
	}
	for name, p := range map[string]Place{"grounds": r.Grounds, "dungeon": r.Dungeon} {
		if p.MostBlocks < 1 || !non(p.ArrivalRadius) || !non(p.TargetRadius) {
			return fmt.Errorf("%s: most_blocks is at least 1 and each radius a number of blocks", name)
		}
	}
	for name, m := range r.Materials {
		if _, ok := blockNamed(name); !ok {
			return fmt.Errorf("materials: %q is not a block", name)
		}
		if m.Light < 0 || m.Heavy < 0 || m.Light > r.MostLayers || m.Heavy > r.MostLayers {
			return fmt.Errorf("materials.%s: layers are from 0 to most_layers", name)
		}
		if !(m.ExposedPercent > -100 && m.ExposedPercent <= 100) {
			return fmt.Errorf("materials.%s: exposed_percent is %v: more than -100 and at most 100", name, m.ExposedPercent)
		}
		b, _ := blockNamed(name)
		if _, own := b.Exposed().MadeFrom(); m.ExposedPercent != 0 && !own {
			return fmt.Errorf("materials.%s: exposed_percent: %s shows the %s tile where it is cut and has no tint of its own", name, name, tileName(b.Exposed()))
		}
	}
	for name := range r.Moves {
		if !slices.Contains(moveNames, name) {
			return fmt.Errorf("moves: %q is not a move; the moves are %v", name, moveNames)
		}
	}
	for _, name := range moveNames {
		m, ok := r.Moves[name]
		if !ok {
			return fmt.Errorf("moves: %q is missing", name)
		}
		if m.Weight != Light && m.Weight != Heavy {
			return fmt.Errorf("moves.%s: weight is %q: it is light or heavy", name, m.Weight)
		}
		switch {
		case m.GrowSteps == 0:
			if m.GrowMs != 0 {
				return fmt.Errorf("moves.%s: grow_ms goes with grow_steps of 2 or more", name)
			}
		case m.GrowSteps < 2 || m.GrowSteps > mostGrowSteps:
			return fmt.Errorf("moves.%s: grow_steps is %d: from 2 to %d, or 0 for none", name, m.GrowSteps, mostGrowSteps)
		case !(m.GrowMs > 0 && m.GrowMs <= MostGrowMs):
			return fmt.Errorf("moves.%s: grow_ms is %v: more than 0 and at most %d", name, m.GrowMs, MostGrowMs)
		}
		for i, z := range m.Zones {
			at := fmt.Sprintf("moves.%s.zones[%d]", name, i+1)
			if z.Layers < 1 || z.Layers > r.MostLayers {
				return fmt.Errorf("%s: layers is %d: from 1 to most_layers", at, z.Layers)
			}
			if !finite(z.Ahead, z.Right) {
				return fmt.Errorf("%s: ahead and right are numbers of blocks", at)
			}
			switch z.Shape {
			case Ellipse:
				if !pos(z.Along) || !pos(z.Across) || z.Width != 0 || z.Last != 0 {
					return fmt.Errorf("%s: an ellipse has along and across radii, and no width or last", at)
				}
				if z.Along > maxReach || z.Across > maxReach || math.Hypot(z.Ahead, z.Right) > maxReach {
					return fmt.Errorf("%s: an ellipse reaches at most %v blocks", at, maxReach)
				}
			case Path:
				if !pos(z.Width) || !pos(z.Last) || z.Along != 0 || z.Across != 0 || z.Ahead != 0 || z.Right != 0 {
					return fmt.Errorf("%s: a path has a width and last blocks, and nothing else", at)
				}
				if z.Width > maxReach || z.Last > maxReach {
					return fmt.Errorf("%s: a path is at most %v blocks", at, maxReach)
				}
			default:
				return fmt.Errorf("%s: shape is %q: it is ellipse or path", at, z.Shape)
			}
			if m.GrowSteps >= 2 && z.Shape != Path {
				return fmt.Errorf("%s: only a path grows: grow_steps does not go with an %s", at, z.Shape)
			}
		}
	}
	return nil
}

// tileName names a tile by the block whose top it is, for messages.
func tileName(t world.Tile) string {
	for b := world.BlockID(1); b.Known(); b++ {
		if b.Tile(world.FaceTop) == t {
			return b.String()
		}
	}
	return strconv.Itoa(int(t))
}

// maxReach bounds a footprint, in blocks, so one hit is little work.
const maxReach = 16.0

func finite(v ...float64) bool {
	for _, f := range v {
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return false
		}
	}
	return true
}
