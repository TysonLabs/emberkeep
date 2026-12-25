package impact

import (
	"errors"
	"fmt"
	"math"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/lootdrop"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The light over a dropped piece of loot (#604, "Loot on the ground" in
// docs/ui.md): a tall beam in its rarity's colour, the rarity's badge in
// it, sparkles that rise in it, and the motes of its pop. All of it follows
// from the piece and the time, so nothing is kept between frames. The
// numbers are in data/effects/loot.json; the colours are the locked ones of
// package loot and are not data.

// lootVersion is the version of loot.json this code reads.
const lootVersion = 1

// LootFile is the file data/effects/loot.json.
type LootFile struct {
	Version  int     `json:"$schema_version"`
	GrowMS   float64 `json:"grow_ms"` // how long a beam takes to rise once its piece lies
	PopMS    float64 `json:"pop_ms"`  // how long the motes of a pop show
	Rarities struct {
		Common    LootLightFile `json:"common"`
		Uncommon  LootLightFile `json:"uncommon"`
		Rare      LootLightFile `json:"rare"`
		Epic      LootLightFile `json:"epic"`
		Legendary LootLightFile `json:"legendary"`
	} `json:"rarities"`
}

// LootLightFile is the light of one rarity.
type LootLightFile struct {
	BeamBlocks     float64 `json:"beam_blocks"`      // how tall
	BeamWideBlocks float64 `json:"beam_wide_blocks"` // how wide its soft light is
	StrengthShare  float64 `json:"strength_share"`   // how solid it is at its foot
	GlowShare      float64 `json:"glow_share"`       // the light it adds round the piece, at High
	Sparkles       int     `json:"sparkles"`         // how many rise in it
	PopMotes       int     `json:"pop_motes"`        // how many fly as the piece pops up
}

// of gives the light of a rarity.
func (f *LootFile) of(r loot.Rarity) LootLightFile {
	all := &f.Rarities
	switch r {
	case loot.Uncommon:
		return all.Uncommon
	case loot.Rare:
		return all.Rare
	case loot.Epic:
		return all.Epic
	case loot.Legendary:
		return all.Legendary
	}
	return all.Common
}

// ReadLoot reads a loot.json file. name is for messages.
func ReadLoot(name string, b []byte) (LootFile, error) {
	var f LootFile
	if _, err := strictjson.Version(b, lootVersion); err != nil {
		return LootFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := strictjson.Decode(b, &f); err != nil {
		return LootFile{}, fmt.Errorf("%s: %w", name, err)
	}
	if err := f.check(); err != nil {
		return LootFile{}, fmt.Errorf("%s: %w", name, err)
	}
	return f, nil
}

func (f *LootFile) check() error {
	var problems []string
	amount := func(name string, x, least, most float64) {
		if !(x >= least && x <= most) {
			problems = append(problems, fmt.Sprintf("%s is %v: from %v to %v", name, x, least, most))
		}
	}
	amount("grow_ms", f.GrowMS, 0, 2000)
	amount("pop_ms", f.PopMS, 0, 2000)
	for r := loot.Common; r < loot.Rarities; r++ {
		l, at := f.of(r), "rarities."+r.ID()+"."
		amount(at+"beam_blocks", l.BeamBlocks, 1, 12)
		amount(at+"beam_wide_blocks", l.BeamWideBlocks, 0.1, 3)
		amount(at+"strength_share", l.StrengthShare, 0.3, 1)
		amount(at+"glow_share", l.GlowShare, 0, 1)
		amount(at+"sparkles", float64(l.Sparkles), 0, 24)
		amount(at+"pop_motes", float64(l.PopMotes), 0, 40)
		if r == loot.Common {
			continue
		}
		// The ladder: how tall and how rich a beam is says how rare.
		if was := f.of(r - 1); l.BeamBlocks < was.BeamBlocks+0.5 || l.StrengthShare < was.StrengthShare || l.BeamWideBlocks < was.BeamWideBlocks {
			problems = append(problems, fmt.Sprintf("rarities.%s is not taller by half a block and as wide and strong as %s", r.ID(), (r-1).ID()))
		}
	}
	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}
	return nil
}

var tunedLoot LootFile

// UseLoot puts a loot.json in use. It must have been read with ReadLoot.
func UseLoot(f LootFile) { tunedLoot = f }

// LootColour gives a rarity's colour to draw with.
func LootColour(r loot.Rarity) rl.Color {
	c, err := HexColour(r.Colour())
	if err != nil {
		return rl.RayWhite
	}
	return c
}

// lootHeart is the light in the middle of a beam: its colour, most of the
// way to white.
func lootHeart(c rl.Color) rl.Color {
	pale := func(v uint8) uint8 { return uint8(255 - (255-int(v))*3/10) }
	return rl.NewColor(pale(c.R), pale(c.G), pale(c.B), c.A)
}

// LootLight is one piece to light up.
type LootLight struct {
	Rarity loot.Rarity
	At     [3]float64 // where it lies
	Lies   bool
	Since  float64    // how long it has been lying, in seconds
	From   [3]float64 // where it popped up
	Popped float64    // how long ago that was, in seconds; below 0 not yet
	Seed   uint32
}

// MostLoot is the most pieces with a light at once: the nearest.
const MostLoot = 48

// lootMote is a sparkle or a mote of a pop, at a moment.
type lootMote struct {
	at          [3]float64
	size, alpha float64
}

// grown is how far a beam has risen, 0 to 1: all at once with Reduced
// motion.
func (l LootLight) grown(still bool) float64 {
	if !l.Lies {
		return 0
	}
	if still || tunedLoot.GrowMS <= 0 {
		return 1
	}
	t := math.Min(1, l.Since*1000/tunedLoot.GrowMS)
	return 1 - (1-t)*(1-t)
}

// sparkles gives the stars in a piece's beam. They rise slowly; with
// Reduced motion they stand still.
func (l LootLight) sparkles(caps AbilityCaps, still bool) []lootMote {
	f := tunedLoot.of(l.Rarity)
	n := int(math.Round(float64(f.Sparkles) * caps.RateShare))
	if !l.Lies || n <= 0 {
		return nil
	}
	out := make([]lootMote, n)
	for i := range out {
		go1 := lootdrop.Share(l.Seed, uint32(3*i))
		if !still {
			_, go1 = math.Modf(go1 + l.Since*(0.12+0.1*lootdrop.Share(l.Seed, uint32(3*i+1))))
		}
		side := 2 * math.Pi * lootdrop.Share(l.Seed, uint32(3*i+2))
		wide := f.BeamWideBlocks * (0.35 + 0.4*lootdrop.Share(l.Seed, uint32(3*i+1)))
		out[i] = lootMote{
			at:    [3]float64{l.At[0] + wide*math.Cos(side), l.At[1] + 0.2 + go1*f.BeamBlocks*0.85, l.At[2] + wide*math.Sin(side)},
			size:  0.13 + 0.1*lootdrop.Share(l.Seed, uint32(3*i+1)),
			alpha: l.grown(still) * math.Sin(math.Pi*math.Min(1, 0.15+go1*0.85)),
		}
	}
	return out
}

// pop gives the motes that fly as a piece pops up: up and out, and down
// again. Reduced motion shows none.
func (l LootLight) pop(caps AbilityCaps, still bool) []lootMote {
	last := tunedLoot.PopMS / 1000
	n := int(math.Round(float64(tunedLoot.of(l.Rarity).PopMotes) * caps.RateShare))
	if still || n <= 0 || l.Popped < 0 || l.Popped >= last {
		return nil
	}
	t := l.Popped
	out := make([]lootMote, n)
	for i := range out {
		side := 2 * math.Pi * (float64(i) + lootdrop.Share(l.Seed, uint32(90+2*i))) / float64(n)
		fast := 1.4 + 1.6*lootdrop.Share(l.Seed, uint32(91+2*i))
		out[i] = lootMote{
			at:    [3]float64{l.From[0] + fast*t*math.Cos(side), l.From[1] + 0.3 + (3.4+fast)*t - 7*t*t, l.From[2] + fast*t*math.Sin(side)},
			size:  0.16 * (1 - 0.6*t/last),
			alpha: 1 - t/last,
		}
	}
	return out
}

// LootBadge gives the corners of a rarity's badge, in order round its
// middle, X to the right and Y up, inside a circle of 1: the shape says the
// rarity where its colour cannot. A dot, a shield, a diamond, a hexagon and
// a star.
func LootBadge(r loot.Rarity) [][2]float64 {
	ring := func(n int, turn float64, far func(i int) float64) [][2]float64 {
		out := make([][2]float64, n)
		for i := range out {
			s, c := math.Sincos(turn + 2*math.Pi*float64(i)/float64(n))
			out[i] = [2]float64{far(i) * c, far(i) * s}
		}
		return out
	}
	one := func(int) float64 { return 1 }
	switch r {
	case loot.Uncommon:
		return [][2]float64{{0.8, 0.8}, {-0.8, 0.8}, {-0.8, -0.1}, {0, -1}, {0.8, -0.1}}
	case loot.Rare:
		return ring(4, math.Pi/2, one)
	case loot.Epic:
		return ring(6, math.Pi/2, one)
	case loot.Legendary:
		return ring(10, math.Pi/2, func(i int) float64 {
			if i%2 == 1 {
				return 0.45
			}
			return 1
		})
	}
	return ring(16, 0, func(int) float64 { return 0.75 })
}
