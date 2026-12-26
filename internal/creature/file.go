package creature

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"regexp"
	"strings"

	"github.com/TysonLabs/emberkeep/internal/rig"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/vox"
)

// Creature files: a creature is a folder that holds a creature.json (its
// skeleton, its sizes and how it moves) and a .vox file for each part,
// with its clips in a folder of their own. The game, the server and the
// playground read the same files. A file is read strictly: anything wrong
// stops the read with a message that names the file and the field, and a
// creature is never half read. The format is in docs/models.md.

const (
	// File is the name of a creature's own file in its folder.
	File        = "creature.json"
	fileVersion = 1
	// MaxBones is the most bones a creature may have.
	MaxBones = 256
	// MaxKinds is the most creatures read from one folder.
	MaxKinds = 64

	maxFileBytes    = 256 << 10
	maxPartSide     = 128 // voxels along one side of a part
	minVoxelsABlock = 8
	maxVoxelsABlock = 64
	maxAt           = 4096 // voxels from a bone's parent, at most
)

// creatureFile is a creature.json as it is read. A pointer is a field that
// must be there, checked by the reader so that its message is clear.
type creatureFile struct {
	Version        *int                `json:"$schema_version,omitempty"`
	Name           *string             `json:"name,omitempty"`
	Note           string              `json:"note,omitempty"`
	VoxelsPerBlock *int                `json:"voxels_per_block,omitempty"`
	VaryShades     *bool               `json:"vary_shades,omitempty"`
	Smooth         []string            `json:"smooth,omitempty"`
	Size           *sizeFile           `json:"size,omitempty"`
	Stars          *starsFile          `json:"stars,omitempty"`
	Bones          []boneFile          `json:"bones,omitempty"`
	Gait           *gaitFile           `json:"gait,omitempty"`
	Life           *lifeFile           `json:"life,omitempty"`
	Layers         map[string][]string `json:"layers,omitempty"`
	Looks          map[string]lookFile `json:"looks,omitempty"`
}

type sizeFile struct {
	Long  *float64 `json:"long,omitempty"`
	Tall  *float64 `json:"tall,omitempty"`
	Wide  *float64 `json:"wide,omitempty"`
	Stand *float64 `json:"stand,omitempty"`
}

type starsFile struct {
	Forward *float64 `json:"forward,omitempty"`
	Up      *float64 `json:"up,omitempty"`
}

type boneFile struct {
	Name     *string     `json:"name,omitempty"`
	Parent   *string     `json:"parent,omitempty"`
	At       *[3]float64 `json:"at,omitempty"`
	Part     *string     `json:"part,omitempty"`
	Joint    *[3]float64 `json:"joint,omitempty"`
	MirrorOf *string     `json:"mirror_of,omitempty"`
	Hidden   *bool       `json:"hidden,omitempty"`
	// RestPitch is how far the bone is pitched when nothing turns it, in
	// degrees.
	RestPitch *float64 `json:"rest_pitch,omitempty"`
	// Turns is read by hand: the order of its axes is the order the
	// turns are made in, and a Go map would lose it.
	Turns json.RawMessage `json:"turns,omitempty"`
}

type gaitFile struct {
	Trot   *float64  `json:"trot,omitempty"`
	Stride *float64  `json:"stride,omitempty"`
	Legs   []legFile `json:"legs,omitempty"`
}

type legFile struct {
	Upper  *string     `json:"upper,omitempty"`
	Lower  *string     `json:"lower,omitempty"`
	Walk   *float64    `json:"walk,omitempty"`
	Gallop *float64    `json:"gallop,omitempty"`
	Fold   *string     `json:"fold,omitempty"`
	Rest   *[2]float64 `json:"rest,omitempty"`
}

type lookFile struct {
	Parts map[string]string `json:"parts,omitempty"`
	Hide  []string          `json:"hide,omitempty"`
	Show  []string          `json:"show,omitempty"`
}

// Bone is what a creature's file says of one bone, besides its place in
// the rig.
type Bone struct {
	// Part is the .vox file the bone carries, or "" for a pivot only, and
	// Joint the point in that file it turns about, in the editor's voxels.
	Part  string
	Joint [3]float64
	// Mirror says the part is drawn mirrored: the bone is the left one
	// built from a right one (MirrorOf, or -1).
	Mirror   bool
	MirrorOf int
	// Hidden says the part is not drawn unless a look shows it.
	Hidden bool
	// Turns are the axes the bone turns about, in the order the turns are
	// made, with their limits.
	Turns []Turn
}

// Turn is one axis a bone turns about, and how far it may turn, in
// degrees. Spin lifts the limits: the bone may go round and round.
type Turn struct {
	Axis   rig.Axis
	Lo, Hi float64
	Spin   bool
}

// Look is one look of a creature, as for a phase of a boss: parts drawn
// from other files, parts hidden, and hidden parts shown.
type Look struct {
	Parts map[int]string // a bone and the .vox file it carries in the look
	Hide  []int
	Show  []int
}

// AxisNames are the names of the axes a bone turns about, as a creature's
// files write them: pitch raises the front, yaw turns to the right, roll
// tips the right side down.
var AxisNames = map[rig.Axis]string{rig.Pitch: "pitch", rig.Yaw: "yaw", rig.Tilt: "roll"}

func axisNamed(name string) (rig.Axis, bool) {
	for a, n := range AxisNames {
		if n == name {
			return a, true
		}
	}
	return rig.None, false
}

var (
	nameRule   = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}$`)
	colourRule = regexp.MustCompile(`^#[0-9a-f]{6}$`)
)

// ReadKind reads a creature from its folder. clips is its clip folder, or
// nil for none. where and clipsWhere name the two folders in messages.
func ReadKind(folder fs.FS, where string, clips fs.FS, clipsWhere string) (*Kind, error) {
	file := path.Join(where, File)
	b, err := readCapped(folder, File, maxFileBytes)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	k, err := readKind(folder, b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	k.Folder = path.Base(where)
	if clips != nil {
		if err := k.readClips(clips, clipsWhere); err != nil {
			return nil, err
		}
	}
	if err := k.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return k, nil
}

func readKind(folder fs.FS, b []byte) (*Kind, error) {
	if _, err := strictjson.Version(b, fileVersion); err != nil {
		return nil, err
	}
	var f creatureFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	switch {
	case f.Name == nil || *f.Name == "" || len(*f.Name) > 40:
		return nil, errors.New("name: 1 to 40 letters")
	case len(f.Note) > 120:
		return nil, errors.New("note: at most 120 letters")
	case f.VoxelsPerBlock == nil:
		return nil, errors.New("no voxels_per_block")
	case *f.VoxelsPerBlock < minVoxelsABlock || *f.VoxelsPerBlock > maxVoxelsABlock:
		return nil, fmt.Errorf("voxels_per_block is %d: it is from %d to %d", *f.VoxelsPerBlock, minVoxelsABlock, maxVoxelsABlock)
	case f.VaryShades == nil:
		return nil, errors.New("no vary_shades: true or false")
	case f.Size == nil:
		return nil, errors.New("no size")
	case len(f.Bones) == 0:
		return nil, errors.New("no bones")
	case len(f.Bones) > MaxBones:
		return nil, fmt.Errorf("bones: %d bones; the most is %d", len(f.Bones), MaxBones)
	}
	k := &Kind{Name: *f.Name, Note: f.Note, VoxelsPerBlock: *f.VoxelsPerBlock, VaryShades: *f.VaryShades,
		Parts: map[string]*vox.File{}, Head: -1, Jaw: -1, Body: -1}
	for i, h := range f.Smooth {
		if !colourRule.MatchString(h) {
			return nil, fmt.Errorf("smooth[%d] is %q: a colour is written #rrggbb", i+1, h)
		}
		k.Smooth = append(k.Smooth, h)
	}
	if err := k.readSize(f.Size, f.Stars); err != nil {
		return nil, err
	}
	if err := k.readBones(folder, f.Bones); err != nil {
		return nil, err
	}
	if f.Gait != nil {
		if err := k.readGait(f.Gait); err != nil {
			return nil, fmt.Errorf("gait: %w", err)
		}
	}
	if f.Life != nil {
		if err := k.readLife(f.Life); err != nil {
			return nil, fmt.Errorf("life: %w", err)
		}
	}
	if err := k.readLayers(f.Layers); err != nil {
		return nil, err
	}
	if err := k.readLooks(folder, f.Looks); err != nil {
		return nil, err
	}
	k.findNamed()
	k.Joints = jointsOf(k)
	if k.Life != nil {
		k.Life.place(k)
	}
	return k, nil
}

// sized checks a length in blocks: above 0 and at most most.
func sized(what string, v *float64, most float64) (float64, error) {
	if v == nil {
		return 0, fmt.Errorf("no %s", what)
	}
	if !(*v > 0 && *v <= most) {
		return 0, fmt.Errorf("%s is %v: it is above 0 and at most %v", what, *v, most)
	}
	return *v, nil
}

func (k *Kind) readSize(s *sizeFile, stars *starsFile) error {
	var err error
	for _, f := range []struct {
		name string
		v    *float64
		to   *float64
	}{{"size.long", s.Long, &k.Long}, {"size.tall", s.Tall, &k.Tall}, {"size.wide", s.Wide, &k.Wide}, {"size.stand", s.Stand, &k.Stand}} {
		if *f.to, err = sized(f.name, f.v, 32); err != nil {
			return err
		}
	}
	k.Over = [2]float64{0, k.Tall}
	if stars != nil {
		if stars.Forward == nil || stars.Up == nil {
			return errors.New("stars needs forward and up")
		}
		if !(math.Abs(*stars.Forward) <= 32 && *stars.Up >= 0 && *stars.Up <= 32) {
			return fmt.Errorf("stars: forward %v and up %v: forward is from -32 to 32 blocks, up from 0 to 32", *stars.Forward, *stars.Up)
		}
		k.Over = [2]float64{*stars.Forward, *stars.Up}
	}
	return nil
}

func (k *Kind) readBones(folder fs.FS, files []boneFile) error {
	bones := make([]rig.Bone, len(files))
	k.Bones = make([]Bone, len(files))
	index := map[string]int{}
	per := float64(k.VoxelsPerBlock)
	for i, bf := range files {
		at := fmt.Sprintf("bones[%d]", i+1)
		if bf.Name == nil || !nameRule.MatchString(*bf.Name) {
			return fmt.Errorf("%s: a bone's name is 1 to 32 small letters, digits and _, starting with a letter", at)
		}
		name := *bf.Name
		at = fmt.Sprintf("%s %q", at, name)
		if _, twice := index[name]; twice {
			return fmt.Errorf("%s: two bones are called %q", at, name)
		}
		b := Bone{MirrorOf: -1}
		rb := rig.Bone{Name: name, Parent: -1}
		if bf.MirrorOf != nil {
			if bf.Parent != nil || bf.At != nil || bf.Part != nil || bf.Joint != nil || bf.Hidden != nil || bf.RestPitch != nil || bf.Turns != nil {
				return fmt.Errorf("%s: a bone with mirror_of has only its name: the rest comes from the bone it mirrors", at)
			}
			src, ok := index[*bf.MirrorOf]
			switch {
			case !ok:
				return fmt.Errorf("%s: mirror_of %q: no bone of that name comes before it", at, *bf.MirrorOf)
			case k.Bones[src].MirrorOf >= 0:
				return fmt.Errorf("%s: mirror_of %q, which is itself a mirror", at, *bf.MirrorOf)
			case bones[src].Parent < 0:
				return fmt.Errorf("%s: the root cannot be mirrored", at)
			}
			b = k.Bones[src]
			b.Mirror, b.MirrorOf = !b.Mirror, src
			b.Turns = append([]Turn(nil), b.Turns...)
			rb.Parent = bones[src].Parent
			// A mirror of a bone on a mirrored parent hangs from the
			// parent's mirror.
			if mirrored := k.Bones[rb.Parent].MirrorOf; mirrored >= 0 {
				rb.Parent = mirrored
			} else {
				for j := range i {
					if k.Bones[j].MirrorOf == rb.Parent {
						rb.Parent = j
					}
				}
			}
			rb.At = [3]float64{bones[src].At[0], bones[src].At[1], -bones[src].At[2]}
			rb.Rest = bones[src].Rest // a pitch is the same on both sides
		} else {
			switch {
			case i == 0 && name != "root":
				return fmt.Errorf("%s: the first bone is the root, and is called root", at)
			case i == 0 && bf.Parent != nil:
				return fmt.Errorf("%s: the first bone is the root, and has no parent", at)
			case i > 0 && bf.Parent == nil:
				return fmt.Errorf("%s: no parent: only the first bone, the root, has none", at)
			}
			if bf.Parent != nil {
				p, ok := index[*bf.Parent]
				if !ok {
					return fmt.Errorf("%s: parent %q: no bone of that name comes before it (a parent is listed before its child)", at, *bf.Parent)
				}
				rb.Parent = p
			}
			if bf.At != nil {
				for a, v := range bf.At {
					if !(math.Abs(v) <= maxAt) {
						return fmt.Errorf("%s: at %v: number %d is not from -%d to %d voxels", at, *bf.At, a+1, maxAt, maxAt)
					}
					rb.At[a] = v / per
				}
				if i == 0 && rb.At != ([3]float64{}) {
					return fmt.Errorf("%s: the root is at [0, 0, 0]: it is where the creature stands", at)
				}
			}
			if bf.RestPitch != nil {
				switch v := *bf.RestPitch; {
				case i == 0:
					return fmt.Errorf("%s: the root has no rest_pitch", at)
				case !(math.Abs(v) <= 180):
					return fmt.Errorf("%s: rest_pitch %v is not from -180 to 180 degrees", at, v)
				default:
					rb.Rest = v * math.Pi / 180
				}
			}
			if bf.Hidden != nil {
				b.Hidden = *bf.Hidden
			}
			switch {
			case bf.Part == nil && bf.Joint != nil:
				return fmt.Errorf("%s: a joint is for a part, and the bone has none", at)
			case bf.Part == nil && b.Hidden:
				return fmt.Errorf("%s: hidden is for a part, and the bone has none", at)
			case bf.Part != nil && bf.Joint == nil:
				return fmt.Errorf("%s: part %q has no joint: the point in the part it turns about", at, *bf.Part)
			case bf.Part != nil:
				if err := k.readPart(folder, *bf.Part); err != nil {
					return fmt.Errorf("%s: part: %w", at, err)
				}
				for a, j := range bf.Joint {
					// The joint may lie a little outside the part, but not far.
					if !(j >= -maxPartSide && j <= 2*maxPartSide) {
						return fmt.Errorf("%s: joint %v: number %d is out of range", at, *bf.Joint, a+1)
					}
				}
				b.Part, b.Joint = *bf.Part, *bf.Joint
			}
			turns, err := readTurns(bf.Turns)
			if err != nil {
				return fmt.Errorf("%s: turns: %w", at, err)
			}
			b.Turns = turns
		}
		bones[i], k.Bones[i], index[name] = rb, b, i
	}
	// A mirror hangs from the mirror of its source's parent when there is
	// one. That parent must already have been listed, just as an explicit
	// parent must be: otherwise the one-pass construction above would
	// silently leave the mirrored child on the source side of the body.
	for i, b := range k.Bones {
		if b.MirrorOf < 0 {
			continue
		}
		parent := bones[b.MirrorOf].Parent
		for j := i + 1; j < len(k.Bones); j++ {
			if k.Bones[j].MirrorOf == parent {
				return fmt.Errorf("bones[%d] %q: its parent %q, the mirror of %q, comes after it (a parent is listed before its child)", i+1, bones[i].Name, bones[j].Name, bones[parent].Name)
			}
		}
	}
	r, err := rig.New(bones)
	if err != nil {
		return fmt.Errorf("bones: %w", err)
	}
	k.Rig = r
	return nil
}

// readTurns reads a bone's turns: an object of axes, in the order the
// turns are made, each with its least and most in degrees, or "spin".
func readTurns(raw json.RawMessage) ([]Turn, error) {
	if raw == nil {
		return nil, nil
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if t, err := d.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New(`write them as {"pitch": [least, most], ...}`)
	}
	var out []Turn
	for d.More() {
		t, err := d.Token()
		if err != nil {
			return nil, err
		}
		name, _ := t.(string)
		axis, ok := axisNamed(name)
		if !ok {
			return nil, fmt.Errorf("%q is not an axis: pitch, yaw or roll", name)
		}
		for _, o := range out {
			if o.Axis == axis {
				return nil, fmt.Errorf("%s is written twice", name)
			}
		}
		var v any
		if err := d.Decode(&v); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		turn := Turn{Axis: axis}
		switch v := v.(type) {
		case string:
			if v != "spin" {
				return nil, fmt.Errorf(`%s is %q: it is [least, most] in degrees, or "spin"`, name, v)
			}
			turn.Spin = true
		case []any:
			if len(v) != 2 {
				return nil, fmt.Errorf("%s has %d numbers: it is [least, most] in degrees", name, len(v))
			}
			var lm [2]float64
			for i := range v {
				n, ok := v[i].(json.Number)
				f, err := n.Float64()
				if !ok || err != nil {
					return nil, fmt.Errorf("%s: [least, most] are numbers of degrees", name)
				}
				lm[i] = f
			}
			if !(lm[0] >= -180 && lm[0] <= lm[1] && lm[1] <= 180) {
				return nil, fmt.Errorf("%s is %v: the least is at most the most, both from -180 to 180 degrees (\"spin\" goes round)", name, lm)
			}
			turn.Lo, turn.Hi = lm[0], lm[1]
		default:
			return nil, fmt.Errorf(`%s: it is [least, most] in degrees, or "spin"`, name)
		}
		out = append(out, turn)
	}
	if _, err := d.Token(); err != nil {
		return nil, err
	}
	return out, nil
}

// readPart reads a .vox file of the folder, once, and checks it.
func (k *Kind) readPart(folder fs.FS, name string) error {
	if k.Parts[name] != nil {
		return nil
	}
	if name != path.Base(name) || name == "." || strings.ContainsAny(name, `/\`) || path.Ext(name) != ".vox" {
		return fmt.Errorf("%q: a part is a .vox file in the creature's own folder", name)
	}
	raw, err := readCapped(folder, name, vox.MaxBytes)
	if err != nil {
		return err
	}
	f, err := vox.Decode(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if len(f.Models) != 1 {
		return fmt.Errorf("%s holds %d models; a part is one model", name, len(f.Models))
	}
	for _, s := range f.Models[0].Size {
		if s > maxPartSide {
			return fmt.Errorf("%s is %d voxels along one side; the most for a part is %d", name, s, maxPartSide)
		}
	}
	k.Parts[name] = f
	return nil
}

// readCapped reads a file, and refuses one that is too big.
func readCapped(folder fs.FS, name string, most int64) ([]byte, error) {
	f, err := folder.Open(name)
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

// bone gives a bone by name, for a message about field.
func (k *Kind) bone(field, name string) (int, error) {
	i, ok := k.Rig.Find(name)
	if !ok {
		return -1, fmt.Errorf("%s: there is no bone called %q", field, name)
	}
	return i, nil
}

// turns says whether a bone turns about an axis.
func (k *Kind) turns(bone int, axis rig.Axis) bool {
	for _, t := range k.Bones[bone].Turns {
		if t.Axis == axis {
			return true
		}
	}
	return false
}

func (k *Kind) readGait(g *gaitFile) error {
	var err error
	if k.Trot, err = sized("trot", g.Trot, 100); err != nil {
		return err
	}
	if k.Stride, err = sized("stride", g.Stride, 32); err != nil {
		return err
	}
	if _, ok := k.Rig.Find("body"); !ok {
		return errors.New("a gait rocks the trunk: it needs a bone called body")
	}
	for i, lf := range g.Legs {
		at := fmt.Sprintf("legs[%d]", i+1)
		if lf.Upper == nil || lf.Lower == nil || lf.Walk == nil || lf.Gallop == nil || lf.Fold == nil || lf.Rest == nil {
			return fmt.Errorf("%s needs upper, lower, walk, gallop, fold and rest", at)
		}
		var l Leg
		if l.Upper, err = k.bone(at+": upper", *lf.Upper); err != nil {
			return err
		}
		if l.Lower, err = k.bone(at+": lower", *lf.Lower); err != nil {
			return err
		}
		if !(*lf.Walk >= 0 && *lf.Walk <= 1 && *lf.Gallop >= 0 && *lf.Gallop <= 1) {
			return fmt.Errorf("%s: walk %v and gallop %v are shares of the stride, from 0 to 1", at, *lf.Walk, *lf.Gallop)
		}
		l.Walk, l.Gallop = *lf.Walk, *lf.Gallop
		switch *lf.Fold {
		case "knee":
			l.Fold = 1
		case "hock":
			l.Fold = -1
		default:
			return fmt.Errorf("%s: fold %q: knee (the lower bone folds back) or hock (it folds forwards)", at, *lf.Fold)
		}
		for j, bone := range [2]int{l.Upper, l.Lower} {
			if !k.turns(bone, rig.Pitch) {
				return fmt.Errorf("%s: %s swings about pitch: give it a pitch in its turns", at, k.Rig.Bones[bone].Name)
			}
			v := lf.Rest[j]
			if lo, hi := k.limits(bone, rig.Pitch); !(v >= lo && v <= hi) {
				return fmt.Errorf("%s: rest %v: %s's pitch is from %v to %v", at, *lf.Rest, k.Rig.Bones[bone].Name, lo, hi)
			}
			l.Rest[j] = v * math.Pi / 180
		}
		k.Legs = append(k.Legs, l)
	}
	k.Gait = true
	return nil
}

// limits gives the least and the most of a bone's turn about an axis, in
// degrees: all the way round for a spin.
func (k *Kind) limits(bone int, axis rig.Axis) (lo, hi float64) {
	for _, t := range k.Bones[bone].Turns {
		if t.Axis == axis {
			if t.Spin {
				return -maxSpin, maxSpin
			}
			return t.Lo, t.Hi
		}
	}
	return 0, 0
}

func (k *Kind) readLayers(layers map[string][]string) error {
	for name, bones := range layers {
		at := "layers." + name
		if !nameRule.MatchString(name) || name == "full" {
			return fmt.Errorf("%s: a layer's name is small letters, digits and _, and not full (full is every bone)", at)
		}
		if len(bones) == 0 {
			return fmt.Errorf("%s: a layer names at least one bone", at)
		}
		in := make([]bool, len(k.Rig.Bones))
		for _, b := range bones {
			i, err := k.bone(at, b)
			if err != nil {
				return err
			}
			if in[i] {
				return fmt.Errorf("%s: %s is named twice", at, b)
			}
			in[i] = true
		}
		if k.Layers == nil {
			k.Layers = map[string][]bool{}
		}
		k.Layers[name] = in
	}
	return nil
}

func (k *Kind) readLooks(folder fs.FS, looks map[string]lookFile) error {
	for name, lf := range looks {
		at := "looks." + name
		if !nameRule.MatchString(name) {
			return fmt.Errorf("%s: a look's name is small letters, digits and _", at)
		}
		look := Look{Parts: map[int]string{}}
		for bone, file := range lf.Parts {
			i, err := k.bone(at+".parts", bone)
			if err != nil {
				return err
			}
			if k.Bones[i].Part == "" {
				return fmt.Errorf("%s.parts: %s has no part to swap: give it a part and a joint", at, bone)
			}
			if err := k.readPart(folder, file); err != nil {
				return fmt.Errorf("%s.parts.%s: %w", at, bone, err)
			}
			look.Parts[i] = file
		}
		for _, list := range []struct {
			field  string
			names  []string
			to     *[]int
			hidden bool
		}{{"hide", lf.Hide, &look.Hide, false}, {"show", lf.Show, &look.Show, true}} {
			for _, bone := range list.names {
				i, err := k.bone(at+"."+list.field, bone)
				if err != nil {
					return err
				}
				switch {
				case k.Bones[i].Part == "":
					return fmt.Errorf("%s.%s: %s has no part to %s", at, list.field, bone, list.field)
				case k.Bones[i].Hidden != list.hidden && list.hidden:
					return fmt.Errorf("%s.show: %s is shown already: show is for a part with \"hidden\": true", at, bone)
				case k.Bones[i].Hidden != list.hidden:
					return fmt.Errorf("%s.hide: %s is hidden already", at, bone)
				}
				*list.to = append(*list.to, i)
			}
		}
		if k.Looks == nil {
			k.Looks = map[string]Look{}
		}
		k.Looks[name] = look
	}
	return nil
}

// findNamed finds the bones the game moves by their names: the body, the
// head, the jaw, and the tail with the bones that hang from it.
func (k *Kind) findNamed() {
	find := func(name string) int {
		if i, ok := k.Rig.Find(name); ok {
			return i
		}
		return -1
	}
	k.Body, k.Head, k.Jaw = find("body"), find("head"), find("jaw")
	k.Tail = nil
	for t := find("tail"); t >= 0; {
		k.Tail = append(k.Tail, t)
		next := -1
		for i, b := range k.Rig.Bones {
			if b.Parent == t {
				if next >= 0 {
					return // the tail forks: it ends here
				}
				next = i
			}
		}
		t = next
	}
}
