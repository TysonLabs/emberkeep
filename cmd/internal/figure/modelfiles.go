package figure

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io"
	"io/fs"
	"os"
	"sort"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	voxfile "github.com/TysonLabs/emberkeep/internal/vox"
)

// A character can be made in a voxel editor. It is a folder that holds one
// .vox file for each part of the body and a model.json that says how they
// go together. docs/models.md describes it for the people who make them.
//
// The files come from outside the program, so nothing in them is trusted:
// sizes are checked against the limits below, and a part's file is opened
// only inside its own folder.

const (
	modelFile       = "model.json"
	creaturesDir    = "creatures"
	propsDir        = "props"
	gearDir         = "gear"
	maxModelJSON    = 64 << 10
	maxModelFiles   = 32  // characters read from one folder
	maxPartSide     = 128 // voxels along one side of a part
	minVoxelsABlock = 8
	maxVoxelsABlock = 64
)

// modelJSON is the content of a model.json.
type modelJSON struct {
	Name string `json:"name"`
	Note string `json:"note"`
	// How many voxels lie along one block: 16 is about 3 cm for each voxel
	// and 32 about 1.5 cm.
	VoxelsPerBlock int `json:"voxels_per_block"`
	// VaryShades lets the game vary the shade of each voxel a little. Turn
	// it off to have every voxel exactly as it was painted.
	VaryShades bool `json:"vary_shades"`
	// Smooth lists colours, as "#rrggbb", that vary only a little even
	// when VaryShades is on: skin and eyes.
	Smooth []string `json:"smooth,omitempty"`
	// WeaponRaise is how far the weapon points up from straight ahead, in
	// radians.
	WeaponRaise float64             `json:"weapon_raise"`
	Parts       map[string]partJSON `json:"parts"`
}

// partJSON names a part's file and the joint the part turns about, in the
// editor's axes and in voxels from the corner of the model.
type partJSON struct {
	File  string     `json:"file"`
	Joint [3]float64 `json:"joint"`
}

// partNames lists the parts in the order they are written. All but the
// hand and the shield are needed: a character made before the hand was
// its own part (#193) has its hand at the end of its forearm.
var partNames = []string{"hips", "torso", "head", "thigh", "shin", "upper_arm", "forearm", "hand", "weapon", "shield"}

// optionalPart says a part may be left out of a model.json.
func optionalPart(name string) bool { return name == "hand" || name == "shield" }

func (c *sculpt) part(name string) **grid {
	switch name {
	case "hips":
		return &c.hips
	case "torso":
		return &c.torso
	case "head":
		return &c.head
	case "thigh":
		return &c.thigh
	case "shin":
		return &c.shin
	case "upper_arm":
		return &c.upperArm
	case "forearm":
		return &c.forearm
	case "hand":
		return &c.hand
	case "weapon":
		return &c.weapon
	case "shield":
		return &c.shield
	}
	return nil
}

// The editor's axes are not the game's. In the game a part's x runs
// forwards, y up and z to the side. In the editor Z is up and the front of
// a model faces -Y. So the editor's X is the game's z, its Y the game's x,
// both counted from the other end, and its Z the game's y. Two axes are
// turned round together, so nothing is mirrored.

// toVox turns a part into an editor model. palette gives each colour its
// index, and grows as new colours are met.
func (g *grid) toVox(palette *paletteOf) (voxfile.Model, error) {
	if g.nx > voxfile.MaxSide || g.ny > voxfile.MaxSide || g.nz > voxfile.MaxSide {
		return voxfile.Model{}, fmt.Errorf("a part of %d by %d by %d voxels is too large for a .vox file", g.nx, g.ny, g.nz)
	}
	m := voxfile.Model{Size: [3]int{g.nz, g.nx, g.ny}}
	for y := 0; y < g.ny; y++ {
		for z := 0; z < g.nz; z++ {
			for x := 0; x < g.nx; x++ {
				c := g.cells[(y*g.nz+z)*g.nx+x]
				if c.A == 0 {
					continue
				}
				i, err := palette.index(c)
				if err != nil {
					return voxfile.Model{}, err
				}
				m.Voxels = append(m.Voxels, voxfile.Voxel{X: uint8(g.nz - 1 - z), Y: uint8(g.nx - 1 - x), Z: uint8(y), Colour: i})
			}
		}
	}
	return m, nil
}

// paletteOf gives colours their indexes in one .vox file. A colour that
// glows has its own index, apart from the same colour that does not.
type paletteOf struct {
	of    map[[4]uint8]uint8
	file  voxfile.File
	count int
}

func (p *paletteOf) index(c rl.Color) (uint8, error) {
	glows := uint8(0)
	if c.A == alphaGlow {
		glows = 1
	}
	key := [4]uint8{c.R, c.G, c.B, glows}
	if i, ok := p.of[key]; ok {
		return i, nil
	}
	if p.count == 255 {
		return 0, errors.New("a part has more than 255 colours")
	}
	if p.of == nil {
		p.of = map[[4]uint8]uint8{}
	}
	p.count++
	i := uint8(p.count)
	p.of[key] = i
	p.file.Palette[i] = color.RGBA{c.R, c.G, c.B, 255}
	p.file.Emit[i] = glows == 1
	return i, nil
}

func hexOf(c rl.Color) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// fromVox turns an editor file into a part.
func fromVox(f *voxfile.File, joint [3]float64, smooth map[string]bool, voxelsABlock int, exact bool) (*grid, error) {
	if len(f.Models) != 1 {
		return nil, fmt.Errorf("it holds %d models; a part is one model", len(f.Models))
	}
	m := &f.Models[0]
	for _, s := range m.Size {
		if s > maxPartSide {
			return nil, fmt.Errorf("it is %d voxels along one side; the most for a part is %d", s, maxPartSide)
		}
	}
	nx, ny, nz := m.Size[1], m.Size[2], m.Size[0]
	for a, j := range joint {
		// The joint may lie a little outside the part, but not far.
		if !(j >= -maxPartSide && j <= 2*maxPartSide) {
			return nil, fmt.Errorf("joint %v: number %d is out of range", joint, a+1)
		}
	}
	g := newGrid(nx, ny, nz, float32(float64(nx)-joint[1]), float32(joint[2]), float32(float64(nz)-joint[0]))
	g.size, g.exact = 1/float32(voxelsABlock), exact
	var strength []float32 // of each cell's halo; nil for a part with none
	for _, v := range m.Voxels {
		p := f.Palette[v.Colour]
		c := rl.NewColor(p.R, p.G, p.B, 255)
		switch {
		case f.Emit[v.Colour]:
			c.A = alphaGlow
		case smooth[hexOf(c)]:
			c.A = alphaSmooth
		}
		x, y, z := nx-1-int(v.Y), int(v.Z), nz-1-int(v.X)
		g.set(x, y, z, c)
		if s := f.Glow(v.Colour); s > 0 {
			if strength == nil {
				strength = make([]float32, len(g.cells))
			}
			strength[(y*nz+z)*nx+x] = s
		}
	}
	if strength != nil {
		g.spots = g.spotsOf(strength)
	}
	return g, nil
}

// writeModel writes a character into a folder as files for a voxel editor.
func writeModel(dir *os.Root, name, note string, c *sculpt) error {
	doc := modelJSON{Name: name, Note: note, VoxelsPerBlock: int(1/c.hips.voxel() + 0.5), VaryShades: !c.hips.exact,
		WeaponRaise: c.weaponTilt, Parts: map[string]partJSON{}}
	smooth := map[string]bool{}
	for _, part := range partNames {
		g := *c.part(part)
		if g == nil {
			continue
		}
		var palette paletteOf
		m, err := g.toVox(&palette)
		if err != nil {
			return fmt.Errorf("%s: %w", part, err)
		}
		palette.file.Models = []voxfile.Model{m}
		var data bytes.Buffer
		if err := voxfile.Encode(&data, &palette.file); err != nil {
			return fmt.Errorf("%s: %w", part, err)
		}
		file := part + ".vox"
		if err := dir.WriteFile(file, data.Bytes(), 0o644); err != nil {
			return err
		}
		doc.Parts[part] = partJSON{File: file, Joint: [3]float64{float64(float32(g.nz) - g.pz), float64(float32(g.nx) - g.px), float64(g.py)}}
		for _, cell := range g.cells {
			if cell.A == alphaSmooth {
				smooth[hexOf(cell)] = true
			}
		}
	}
	for h := range smooth {
		doc.Smooth = append(doc.Smooth, h)
	}
	sort.Strings(doc.Smooth)
	data, err := json.MarshalIndent(&doc, "", "  ")
	if err != nil {
		return err
	}
	return dir.WriteFile(modelFile, append(data, '\n'), 0o644)
}

// loadedModel is a character read from files.
type loadedModel struct {
	name, note string
	sculpt     *sculpt
}

// readModel reads a character from its folder.
func readModel(dir *os.Root) (*loadedModel, error) {
	data, err := readCapped(dir, modelFile, maxModelJSON)
	if err != nil {
		return nil, err
	}
	var doc modelJSON
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return nil, fmt.Errorf("%s: %w", modelFile, err)
	}
	if doc.VoxelsPerBlock < minVoxelsABlock || doc.VoxelsPerBlock > maxVoxelsABlock {
		return nil, fmt.Errorf("%s: voxels_per_block is %d; it must be from %d to %d", modelFile, doc.VoxelsPerBlock, minVoxelsABlock, maxVoxelsABlock)
	}
	if !(doc.WeaponRaise >= -4 && doc.WeaponRaise <= 4) {
		return nil, fmt.Errorf("%s: weapon_raise must be from -4 to 4", modelFile)
	}
	if doc.Name == "" || len(doc.Name) > 40 || len(doc.Note) > 120 {
		return nil, fmt.Errorf("%s: the name must be 1 to 40 letters, and the note at most 120", modelFile)
	}
	smooth := map[string]bool{}
	for _, h := range doc.Smooth {
		smooth[strings.ToLower(h)] = true
	}
	for part := range doc.Parts {
		if new(sculpt).part(part) == nil {
			return nil, fmt.Errorf("%s: %q is not a part; the parts are %s", modelFile, part, strings.Join(partNames, ", "))
		}
	}
	c := &sculpt{weaponTilt: doc.WeaponRaise, weaponName: doc.Name + "'s weapon", shieldName: doc.Name + "'s shield"}
	for _, part := range partNames {
		p, ok := doc.Parts[part]
		if !ok {
			if optionalPart(part) {
				continue
			}
			return nil, fmt.Errorf("%s: the part %q is missing", modelFile, part)
		}
		raw, err := readCapped(dir, p.File, voxfile.MaxBytes)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", part, err)
		}
		f, err := voxfile.Decode(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", part, p.File, err)
		}
		g, err := fromVox(f, p.Joint, smooth, doc.VoxelsPerBlock, !doc.VaryShades)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", part, p.File, err)
		}
		*c.part(part) = g
	}
	return &loadedModel{name: doc.Name, note: doc.Note, sculpt: c}, nil
}

// readCapped reads a file inside a folder, and refuses one that is too big.
// The folder is an os.Root, so a name cannot reach outside it.
func readCapped(dir *os.Root, name string, most int64) ([]byte, error) {
	f, err := dir.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a file", name)
	}
	data, err := io.ReadAll(io.LimitReader(f, most+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > most {
		return nil, fmt.Errorf("%s is larger than %d bytes", name, most)
	}
	return data, nil
}

// loadModelFiles reads every character in a folder, in the order of their
// folders' names. A character that cannot be read is reported and left
// out; the rest still load. A folder that is not there is only reported if
// the player asked for it by name.
func loadModelFiles(path string, asked bool, report io.Writer) []*loadedModel {
	root, err := os.OpenRoot(path)
	if err != nil {
		if asked || !errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintf(report, "emberkeep: models: %v\n", err)
		}
		return nil
	}
	defer root.Close()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		fmt.Fprintf(report, "emberkeep: models: %v\n", err)
		return nil
	}
	var out []*loadedModel
	for _, e := range entries {
		// A creatures folder holds creatures, not characters (see
		// docs/models.md), a props folder the things of the quests, and a
		// gear folder what a keeper can wear (wear.go);
		// the game's own are in the source's models folder.
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == creaturesDir || e.Name() == propsDir || e.Name() == gearDir {
			continue
		}
		if len(out) == maxModelFiles {
			fmt.Fprintf(report, "emberkeep: models: only the first %d characters are read\n", maxModelFiles)
			break
		}
		dir, err := root.OpenRoot(e.Name())
		if err != nil {
			fmt.Fprintf(report, "emberkeep: model %s: %v\n", e.Name(), err)
			continue
		}
		m, err := readModel(dir)
		dir.Close()
		if err != nil {
			fmt.Fprintf(report, "emberkeep: model %s: %v\n", e.Name(), err)
			continue
		}
		out = append(out, m)
	}
	return out
}

// Export writes the built-in characters to a folder, one folder for
// each. It does not write over a character that is already there.
func Export(path string, report io.Writer) error {
	if err := os.MkdirAll(path, 0o755); err != nil {
		return err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return err
	}
	defer root.Close()
	for i := range gearSets {
		s := &gearSets[i]
		name := strings.ToLower(s.name)
		if err := root.Mkdir(name, 0o755); err != nil {
			return fmt.Errorf("%w (a character that is there is not written over)", err)
		}
		dir, err := root.OpenRoot(name)
		if err != nil {
			return err
		}
		err = writeModel(dir, s.name, s.note, s.sculpt())
		dir.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(report, "wrote %s/%s\n", path, name)
	}
	return nil
}
