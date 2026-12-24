package detail

import (
	"fmt"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Material is what one small cube or voxel is made of: an index into the
// material table. Empty (0) is no cube. A Material is never saved or sent:
// its number may differ from one version of the game to the next. Files
// name materials (Piece), and code keeps the value Define gave.
type Material uint16

// Empty is no cube.
const Empty Material = 0

// MaxMaterials is the most materials there can be: the palette the client
// draws from has one texel each.
const MaxMaterials = 4096

// MaterialDef is one material: a flat colour. Variety comes from several
// materials (plaster and plaster_worn), picked by a recipe from a hash of
// the place, never from a random number.
type MaterialDef struct {
	// Name is a-z, 0-9, _ and one optional dot after the owner's prefix:
	// "plaster", "house.shutter_teal".
	Name string
	// RGB is the colour in full light.
	RGB [3]uint8
	// Glow says the material is lit by itself at every hour, as a lit
	// window is. It lights nothing round it: only blocks do (#400).
	Glow bool
	// Grain is the fine surface the client's shader gives the material:
	// none, Speckle or Streaks. It costs no quads.
	Grain Grain
}

// Grain is the fine surface of a material: each 3 cm voxel of the world's
// grid a little lighter or darker, in four shades, and again in patches
// four voxels across. The block shader draws it from the place of the
// point on the world's grid (cmd/emberkeep, grainOf), so it costs no
// quads, runs on from block to block, joins nothing less, and never
// moves. It is in the palette picture's alpha. The zero Grain is a flat
// colour.
//
// The low six bits are the strength: how far the lightest and darkest
// voxels are from the colour, in 255ths of it. Over them 0 is speckle,
// and 1, 2 and 3 are streaks along x, y and z: the voxels drawn out
// eleven long, as the grain of wood.
type Grain uint8

// MaxGrain is the most strength a Grain has.
const MaxGrain = 63

// Speckle gives a Grain of voxels and patches, as stone and plaster
// have: strength is 1 to MaxGrain.
func Speckle(strength int) Grain { return Grain(min(max(strength, 0), MaxGrain)) }

// Streaks gives a Grain drawn out along an axis (0 east, 1 up, 2 south),
// as timber has along its length.
func Streaks(axis, strength int) Grain {
	return Grain(min(max(axis, 0), 2)+1)<<6 | Speckle(strength)
}

var table = struct {
	sync.RWMutex
	defs   []MaterialDef
	byName map[string]Material
	frozen bool
}{defs: []MaterialDef{{Name: "empty"}}, byName: map[string]Material{}}

// Define adds a material and gives its number. Call it from a package
// variable or an init, in the file that owns the material:
//
//	var teal = detail.Define(detail.MaterialDef{Name: "house.shutter_teal", RGB: [3]uint8{47, 127, 117}})
//
// Defining the same name with the same colour again gives the same
// number. It panics on a bad name, a name defined otherwise, a full
// table, or a call after Palette: every one is a mistake in the program,
// found by any test that loads the package.
func Define(d MaterialDef) Material {
	m, err := define(d)
	if err != nil {
		panic("detail: " + err.Error())
	}
	return m
}

// define is Define with the mistake given back: a piece file's colour is
// a mistake in a file, not in the program.
func define(d MaterialDef) (Material, error) {
	table.Lock()
	defer table.Unlock()
	if !goodName(d.Name) {
		return Empty, fmt.Errorf("material name %q: want a-z, 0-9 and _, with at most one dot", d.Name)
	}
	if m, ok := table.byName[d.Name]; ok {
		if table.defs[m] != d {
			return Empty, fmt.Errorf("material %q is defined twice, differently", d.Name)
		}
		return m, nil
	}
	if table.frozen {
		return Empty, fmt.Errorf("material %q defined after Palette was made", d.Name)
	}
	if len(table.defs) >= MaxMaterials {
		return Empty, fmt.Errorf("the material table is full")
	}
	m := Material(len(table.defs))
	table.defs = append(table.defs, d)
	table.byName[d.Name] = m
	return m, nil
}

func goodName(s string) bool {
	dots := 0
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
		case r == '.':
			dots++
		default:
			return false
		}
	}
	return s != "" && s != "empty" && dots <= 1 && s[0] != '.' && s[len(s)-1] != '.'
}

// Named gives the material of a name, as a Piece file names it.
func Named(name string) (Material, bool) {
	table.RLock()
	defer table.RUnlock()
	m, ok := table.byName[name]
	return m, ok
}

// Def gives a material's definition. An unknown number gives Empty's.
func (m Material) Def() MaterialDef {
	table.RLock()
	defer table.RUnlock()
	if int(m) >= len(table.defs) {
		return table.defs[Empty]
	}
	return table.defs[m]
}

// Materials is how many materials are defined, Empty included.
func Materials() int {
	table.RLock()
	defer table.RUnlock()
	return len(table.defs)
}

// PaletteWide is the width of the palette picture, in texels.
const PaletteWide = 64

// Palette gives the colours of every material as a picture, one texel
// each: material m is at column m % PaletteWide of row m / PaletteWide.
// pix is RGBA, 4 bytes a texel, wide by high; the alpha is 255 less the
// material's Grain. The client makes a texture
// of it once, after every piece is loaded, and draws every detail Quad
// with it (PaletteUV). After Palette no material can be defined.
func Palette() (pix []uint8, wide, high int) {
	table.Lock()
	defer table.Unlock()
	table.frozen = true
	return palette()
}

// palette is Palette's picture of the materials there are now. The
// table must be locked.
func palette() (pix []uint8, wide, high int) {
	wide, high = PaletteWide, (len(table.defs)+PaletteWide-1)/PaletteWide
	pix = make([]uint8, wide*high*4)
	for i, d := range table.defs {
		// The alpha is the grain: 255 for none, so a palette read as a
		// plain picture is opaque where it is flat.
		copy(pix[i*4:], []uint8{d.RGB[0], d.RGB[1], d.RGB[2], 255 - uint8(d.Grain)})
	}
	return pix, wide, high
}

// PaletteUV gives the texture coordinates of the middle of material m's
// texel in a palette picture high rows tall.
func PaletteUV(m Material, high int) (u, v float32) {
	return (float32(int(m)%PaletteWide) + 0.5) / PaletteWide, (float32(int(m)/PaletteWide) + 0.5) / float32(high)
}

// The materials every recipe may use. A recipe that needs another defines
// it in its own file, with its own prefix ("house.shutter_teal"), and
// never edits this list.
//
// Each has its Grain, so no surface of detail is a flat plastic colour:
// timber's runs up (a post, a board on end); TimberEast and TimberSouth
// are the same timber for a beam that runs east or south.
var (
	Plaster     = Define(MaterialDef{Name: "plaster", RGB: [3]uint8{230, 212, 174}, Grain: Speckle(9)})
	PlasterWorn = Define(MaterialDef{Name: "plaster_worn", RGB: [3]uint8{223, 204, 166}, Grain: Speckle(11)})
	Timber      = Define(MaterialDef{Name: "timber", RGB: [3]uint8{92, 58, 34}, Grain: Streaks(1, 34)})
	TimberDark  = Define(MaterialDef{Name: "timber_dark", RGB: [3]uint8{70, 43, 26}, Grain: Streaks(1, 30)})
	Plank       = Define(MaterialDef{Name: "plank", RGB: [3]uint8{168, 124, 74}, Grain: Streaks(0, 20)})
	PlankDark   = Define(MaterialDef{Name: "plank_dark", RGB: [3]uint8{138, 98, 56}, Grain: Streaks(0, 20)})
	StoneLight  = Define(MaterialDef{Name: "stone_light", RGB: [3]uint8{150, 150, 152}, Grain: Speckle(14)})
	Stone       = Define(MaterialDef{Name: "stone", RGB: [3]uint8{122, 122, 126}, Grain: Speckle(16)})
	StoneDark   = Define(MaterialDef{Name: "stone_dark", RGB: [3]uint8{92, 92, 98}, Grain: Speckle(18)})
	Mortar      = Define(MaterialDef{Name: "mortar", RGB: [3]uint8{74, 74, 78}, Grain: Speckle(10)})
	RoofTile    = Define(MaterialDef{Name: "roof_tile", RGB: [3]uint8{196, 72, 40}, Grain: Speckle(14)})
	RoofTileLit = Define(MaterialDef{Name: "roof_tile_light", RGB: [3]uint8{214, 92, 52}, Grain: Speckle(14)})
	RoofTileDim = Define(MaterialDef{Name: "roof_tile_dark", RGB: [3]uint8{168, 56, 34}, Grain: Speckle(14)})
	Slate       = Define(MaterialDef{Name: "slate", RGB: [3]uint8{84, 92, 108}, Grain: Speckle(14)})
	Iron        = Define(MaterialDef{Name: "iron", RGB: [3]uint8{48, 48, 54}, Grain: Speckle(8)})
	GlassLit    = Define(MaterialDef{Name: "glass_lit", RGB: [3]uint8{255, 214, 120}, Glow: true})
	TimberEast  = Define(MaterialDef{Name: "timber_east", RGB: [3]uint8{92, 58, 34}, Grain: Streaks(0, 34)})
	TimberSouth = Define(MaterialDef{Name: "timber_south", RGB: [3]uint8{92, 58, 34}, Grain: Streaks(2, 34)})
)

// bases holds each built-in block's base material (BaseOf).
var bases = func() (out []Material) {
	for b := world.BlockID(0); b < world.CustomBase && b.Known(); b++ {
		if b == world.Air {
			out = append(out, Empty)
			continue
		}
		c := atlas.Average(b.Tile(world.FaceSide))
		grain := Speckle(12)
		if b.Glows() {
			grain = 0
		}
		out = append(out, Define(MaterialDef{Name: fmt.Sprintf("block.b%d", b), RGB: [3]uint8{c.R, c.G, c.B}, Glow: b.Glows(), Grain: grain}))
	}
	return out
}()

// BaseOf gives the base material of a block type: the mean colour of its
// side tile (atlas.Average). The mesher draws with it what shows of a
// block without detail through the gaps of a dressed block beside it, and
// a recipe may fill with it. A player's own block (My Blocks) and an
// unknown one give Stone's.
func BaseOf(b world.BlockID) Material {
	if int(b) < len(bases) {
		return bases[b]
	}
	return bases[world.Stone]
}
