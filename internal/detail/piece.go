package detail

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// OWNER: PIECES. The format below is the contract (docs/detail.md, "The
// piece format"); the reader's checks and the Library are PIECES's to
// harden. A change of the format is a new PieceVersion and a line in
// docs/tooling.md.

// PieceVersion is the $schema_version of a piece file this game reads.
const PieceVersion = 1

// MaxPieceSide is the longest side a piece may have, in voxels: 4 blocks.
const MaxPieceSide = 4 * Voxels

// The limits of one piece. They are strict so that no file can make a
// cell heavy by mistake: a piece is placed many times, and each time
// every one of its faces goes into a cell's mesh (Policy.MaxQuads).
const (
	// MaxPieceBytes is the longest a piece file may be.
	MaxPieceBytes = 256 << 10
	// MaxPieceName is the longest name a piece may have.
	MaxPieceName = 40
	// MaxPieceVoxels is the most voxels of a piece that may be filled.
	MaxPieceVoxels = 16384
	// MaxPieceQuads is the most faces a piece may have at every voxel,
	// after joining (Quads(false)): what one placement adds to a cell at
	// Level Full. A house's whole budget is 25,000 (docs/detail.md).
	MaxPieceQuads = 1024
	// SolidPieceDeep is how thick a piece that is not Passable may be
	// along its thinnest side, in voxels: one small cube, which is how
	// far detail may stand from the solid shape a body bumps into, and
	// one voxel more, for a piece that lies in a recess one cube deep and
	// stands a voxel proud of it (a house's shutter). Where it is placed
	// is the recipe's to hold: rule 4 of docs/detail.md.
	SolidPieceDeep = Voxels/Cubes + 1
)

// Piece is a small model made of 3 cm voxels: a shutter, a flower box, a
// door leaf, a lantern. One file in data/pieces is one piece. It faces
// south: its front is its +z side (Placement).
type Piece struct {
	// Name is the file's name without ".json": a-z, 0-9 and _.
	Name string
	// Size is how many voxels it is along x (east), y (up) and z (south).
	Size [3]int
	// Anchor is the voxel a Placement puts at its At; it need not be
	// filled.
	Anchor [3]int
	// Passable says a body may pass through it: a hanging sign, a flower.
	// A piece that is not must stay within one small cube of a block's
	// solid shape where a recipe places it.
	Passable bool
	// Sways says some of its voxels move in the wind (Sways gives which):
	// a palette entry of the file said "sway". Glows is the same for
	// voxels lit by themselves, of a material with Glow.
	Sways, Glows bool

	vox  []Material // by (y*Size[2]+z)*Size[0]+x
	sway []bool     // by the same; nil when none sways
	// The faces to draw, at every voxel and at half fineness
	// (piecequads.go), worked out once.
	full, half []PieceQuad
}

// At gives the material of the voxel (x, y, z): Empty outside the piece.
func (p *Piece) At(x, y, z int) Material {
	if x < 0 || x >= p.Size[0] || y < 0 || y >= p.Size[1] || z < 0 || z >= p.Size[2] {
		return Empty
	}
	return p.vox[(y*p.Size[2]+z)*p.Size[0]+x]
}

// Sway reports whether the voxel (x, y, z) moves in the wind.
func (p *Piece) Sway(x, y, z int) bool {
	if p.sway == nil || x < 0 || x >= p.Size[0] || y < 0 || y >= p.Size[1] || z < 0 || z >= p.Size[2] {
		return false
	}
	return p.sway[(y*p.Size[2]+z)*p.Size[0]+x]
}

// pieceFile is a piece as its file writes it.
type pieceFile struct {
	Version int    `json:"$schema_version"`
	Name    string `json:"name"`
	// Size and Anchor are [x, y, z] in voxels.
	Size     [3]int `json:"size"`
	Anchor   [3]int `json:"anchor"`
	Passable bool   `json:"passable,omitempty"`
	// Palette gives each letter of Layers its material.
	Palette []pieceColour `json:"palette"`
	// Layers are the voxels, the lowest layer first. A layer is its rows
	// from north to south, and a row is one letter for each voxel from
	// west to east: a letter of the palette, or "." for none.
	Layers [][]string `json:"layers"`
}

// pieceColour is one letter of a piece's palette: a material by name, or
// a colour of the piece's own.
type pieceColour struct {
	Key string `json:"key"` // one letter: a-z, A-Z or 0-9
	// Material names a defined material ("timber_dark"). Leave it out to
	// give a Colour.
	Material string `json:"material,omitempty"`
	// Colour is "#rrggbb", and Glow says it is lit by itself.
	Colour string `json:"colour,omitempty"`
	Glow   bool   `json:"glow,omitempty"`
	// Sway says the voxels of this letter move in the wind: leaves,
	// flowers, a hanging board. It goes with a material or a colour, and
	// does not change the material: the same green may sway in one
	// letter and stand still in another.
	Sway bool `json:"sway,omitempty"`
}

// ReadPiece reads a piece file. name is the file's name, for the errors
// and to check against the piece's own. A colour of the piece's own is
// defined as a material named by the colour ("piece.c_2a6f66", or
// "piece.g_..." for one that glows), so every piece must be read before
// Palette is made.
func ReadPiece(name string, b []byte) (*Piece, error) {
	p, err := readPiece(strings.TrimSuffix(path.Base(name), ".json"), b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return p, nil
}

func readPiece(want string, b []byte) (*Piece, error) {
	if len(b) > MaxPieceBytes {
		return nil, fmt.Errorf("the file is %d bytes: a piece is at most %d", len(b), MaxPieceBytes)
	}
	if _, err := strictjson.Version(b, PieceVersion); err != nil {
		return nil, err
	}
	var f pieceFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	if !goodName(f.Name) || strings.Contains(f.Name, ".") {
		return nil, fmt.Errorf("name %q: want a-z, 0-9 and _", f.Name)
	}
	if len(f.Name) > MaxPieceName {
		return nil, fmt.Errorf("name %q: at most %d letters", f.Name, MaxPieceName)
	}
	if f.Name != want {
		return nil, fmt.Errorf("name %q: the file is named %q", f.Name, want)
	}
	for a, n := range f.Size {
		if n < 1 || n > MaxPieceSide {
			return nil, fmt.Errorf("size %v: each side is 1 to %d voxels", f.Size, MaxPieceSide)
		}
		if f.Anchor[a] < 0 || f.Anchor[a] >= n {
			return nil, fmt.Errorf("anchor %v: it is not in the piece's size %v", f.Anchor, f.Size)
		}
	}
	if !f.Passable && min(f.Size[0], f.Size[1], f.Size[2]) > SolidPieceDeep {
		return nil, fmt.Errorf("size %v: a piece that is not passable is at most %d voxels thick one way, so it stays close to what a body bumps into", f.Size, SolidPieceDeep)
	}
	// The file is checked whole before any colour of its own is defined,
	// so a file that is refused leaves nothing in the material table.
	type entry struct {
		c    pieceColour
		m    Material
		used bool
	}
	keys := map[byte]*entry{}
	for _, c := range f.Palette {
		if len(c.Key) != 1 || !(c.Key[0] >= 'a' && c.Key[0] <= 'z' || c.Key[0] >= 'A' && c.Key[0] <= 'Z' || c.Key[0] >= '0' && c.Key[0] <= '9') {
			return nil, fmt.Errorf("palette key %q: want one letter or digit", c.Key)
		}
		if _, twice := keys[c.Key[0]]; twice {
			return nil, fmt.Errorf("palette key %q is given twice", c.Key)
		}
		if _, err := c.def(); err != nil {
			return nil, fmt.Errorf("palette key %q: %w", c.Key, err)
		}
		keys[c.Key[0]] = &entry{c: c}
	}
	if len(f.Layers) != f.Size[1] {
		return nil, fmt.Errorf("layers: there are %d, and the size %v says %d", len(f.Layers), f.Size, f.Size[1])
	}
	filled := 0
	for y, layer := range f.Layers {
		if len(layer) != f.Size[2] {
			return nil, fmt.Errorf("layer %d: it has %d rows, and the size %v says %d", y, len(layer), f.Size, f.Size[2])
		}
		for z, row := range layer {
			if len(row) != f.Size[0] {
				return nil, fmt.Errorf("layer %d, row %d: it has %d letters, and the size %v says %d", y, z, len(row), f.Size, f.Size[0])
			}
			for x := 0; x < len(row); x++ {
				if row[x] == '.' {
					continue
				}
				e, ok := keys[row[x]]
				if !ok {
					return nil, fmt.Errorf("layer %d, row %d: %q is not in the palette", y, z, row[x:x+1])
				}
				e.used = true
				filled++
			}
		}
	}
	if filled == 0 {
		return nil, fmt.Errorf("layers: the piece has no voxel")
	}
	if filled > MaxPieceVoxels {
		return nil, fmt.Errorf("layers: %d voxels are filled: a piece has at most %d", filled, MaxPieceVoxels)
	}
	// A letter nothing uses is a mistake in the file, and its colour
	// would take a place in the palette for nothing.
	for _, c := range f.Palette {
		if !keys[c.Key[0]].used {
			return nil, fmt.Errorf("palette key %q: no voxel uses it", c.Key)
		}
	}
	p := &Piece{Name: f.Name, Size: f.Size, Anchor: f.Anchor, Passable: f.Passable, vox: make([]Material, f.Size[0]*f.Size[1]*f.Size[2])}
	for _, c := range f.Palette {
		e := keys[c.Key[0]]
		m, err := c.material()
		if err != nil {
			return nil, fmt.Errorf("palette key %q: %w", c.Key, err)
		}
		e.m = m
		p.Glows = p.Glows || m.Def().Glow
		if c.Sway && p.sway == nil {
			p.sway, p.Sways = make([]bool, len(p.vox)), true
		}
	}
	for y, layer := range f.Layers {
		for z, row := range layer {
			for x := 0; x < len(row); x++ {
				if row[x] == '.' {
					continue
				}
				e, i := keys[row[x]], (y*f.Size[2]+z)*f.Size[0]+x
				p.vox[i] = e.m
				if e.c.Sway {
					p.sway[i] = true
				}
			}
		}
	}
	p.full, p.half = pieceQuads(p, false), pieceQuads(p, true)
	if n := len(p.full); n > MaxPieceQuads {
		return nil, fmt.Errorf("the piece has %d faces: at most %d. Put fewer colours side by side, so that faces join", n, MaxPieceQuads)
	}
	return p, nil
}

// def checks a palette entry and gives its material's definition: of a
// colour of the piece's own, or of the material it names.
func (c pieceColour) def() (MaterialDef, error) {
	if (c.Material == "") == (c.Colour == "") {
		return MaterialDef{}, fmt.Errorf("give a material or a colour, one of them")
	}
	if c.Material != "" {
		if c.Glow {
			return MaterialDef{}, fmt.Errorf("glow goes with a colour; material %q glows or not by itself", c.Material)
		}
		m, ok := Named(c.Material)
		if !ok || m == Empty {
			return MaterialDef{}, fmt.Errorf("no material is named %q", c.Material)
		}
		return m.Def(), nil
	}
	var rgb [3]uint8
	if len(c.Colour) != 7 || c.Colour[0] != '#' {
		return MaterialDef{}, fmt.Errorf("colour %q: want #rrggbb", c.Colour)
	}
	for i := 0; i < 3; i++ {
		v, err := strconv.ParseUint(c.Colour[1+2*i:3+2*i], 16, 8)
		if err != nil || strings.ContainsAny(c.Colour[1+2*i:3+2*i], "+-") {
			return MaterialDef{}, fmt.Errorf("colour %q: want #rrggbb", c.Colour)
		}
		rgb[i] = uint8(v)
	}
	// The material is named by its colour, so every piece that uses a
	// colour shares one material, and a file read again after a change
	// never meets its old self.
	kind := "c"
	if c.Glow {
		kind = "g"
	}
	return MaterialDef{Name: fmt.Sprintf("piece.%s_%02x%02x%02x", kind, rgb[0], rgb[1], rgb[2]), RGB: rgb, Glow: c.Glow}, nil
}

// material gives the material of a palette entry, defining a colour of
// the piece's own.
func (c pieceColour) material() (Material, error) {
	d, err := c.def()
	if err != nil {
		return Empty, err
	}
	if c.Material != "" {
		m, _ := Named(c.Material)
		return m, nil
	}
	return define(d)
}

// Library is the pieces a Placement may name. It is not changed after it
// is made, so any number of goroutines may use one.
type Library struct {
	byName map[string]*Piece
}

// NewLibrary makes a Library of the given pieces. Two with one name is an
// error.
func NewLibrary(pieces ...*Piece) (*Library, error) {
	l := &Library{byName: make(map[string]*Piece, len(pieces))}
	for _, p := range pieces {
		if l.byName[p.Name] != nil {
			return nil, fmt.Errorf("two pieces are named %q", p.Name)
		}
		l.byName[p.Name] = p
	}
	return l, nil
}

// Piece gives the piece of a name, or nil.
func (l *Library) Piece(name string) *Piece {
	if l == nil {
		return nil
	}
	return l.byName[name]
}

// Names lists the pieces' names, sorted.
func (l *Library) Names() []string {
	out := make([]string, 0, len(l.byName))
	for n := range l.byName {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// PiecesDir is the folder of the piece files in the game's data.
const PiecesDir = "pieces"

// LoadPieces reads every piece file (*.json) of the folder dir of files,
// each on its own: it gives the pieces that read, and an error for each
// file that did not, which names the file by its path in files.
func LoadPieces(files fs.FS, dir string) (*Library, []error) {
	names, err := fs.Glob(files, path.Join(dir, "*.json"))
	if err != nil {
		return nil, []error{err}
	}
	sort.Strings(names)
	var pieces []*Piece
	var errs []error
	for _, n := range names {
		b, err := fs.ReadFile(files, n)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", n, err))
			continue
		}
		p, err := ReadPiece(n, b)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		pieces = append(pieces, p)
	}
	lib, err := NewLibrary(pieces...)
	if err != nil {
		errs = append(errs, err)
	}
	return lib, errs
}

var shipped struct {
	once sync.Once
	lib  *Library
	err  error
}

// ShippedPieces gives the game's own pieces, data/pieces, read once.
func ShippedPieces() (*Library, error) {
	shipped.once.Do(func() {
		lib, errs := LoadPieces(data.Pieces, PiecesDir)
		shipped.lib, shipped.err = lib, errors.Join(errs...)
	})
	return shipped.lib, shipped.err
}
