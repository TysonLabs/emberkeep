package pose

import (
	"errors"
	"fmt"
	"io/fs"
	"math"
	"sort"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The blending file (issue #202): data/blending/blending.json. It holds
// two things that design tunes without code:
//
//   - The layer masks. A mask gives each bone a weight from 0 to 1: how
//     much of a clip the bone takes while the body moves (walks, runs,
//     sprints, is in the air or dodges). 1 is the clip as keyed, 0 is the
//     movement under it. Standing still, every bone takes the whole clip,
//     whatever the mask says, so a clip looks the same there as it did
//     before masks. The "default" mask names every bone; a mask named
//     after a clip changes the bones it names for that clip only.
//   - The crossfades. When one clip gives way to another, the body blends
//     from the first to the second over a time, in place of snapping:
//     from an action back to the stance, from one action into the next,
//     and from standing in a stance into walking.
//
// The format is in docs/animation.md, "Layers and crossfades".

// blendingVersion is the version of the blending file this code reads.
const blendingVersion = 1

// The names a crossfade may use besides a clip's.
const (
	// FadeStand is the body standing on its feet with no stance.
	FadeStand = "stand"
	// FadeWalk is the body moving on foot: a walk, a run or a sprint.
	FadeWalk = "walk"
	// FadeRoll is a dodge roll taking over the action that is going: it
	// is a crossfade's to only.
	FadeRoll = "roll"
	// FadeAny matches any name.
	FadeAny = "*"
	// maskDefault is the mask of a clip with no mask of its own.
	maskDefault = "default"
	maxFadeMS   = 2000
)

// BoneNames are the names of the person's bones, in the order of the rig.
var BoneNames = func() []string {
	r := Standard.Rig()
	out := make([]string, len(r.Bones))
	for i, b := range r.Bones {
		out[i] = b.Name
	}
	return out
}()

// boneNamed gives a bone's place in BoneNames, or -1.
func boneNamed(name string) int {
	for i, n := range BoneNames {
		if n == name {
			return i
		}
	}
	return -1
}

// Blending is a blending file as it is used.
type Blending struct {
	masks map[string][]float64 // by clip name, and "default": a weight for each bone
	fades map[[2]string]float64
}

type blendingFile struct {
	Version    int                           `json:"$schema_version"`
	Masks      map[string]map[string]float64 `json:"masks"`
	Crossfades []crossfadeFile               `json:"crossfades"`
}

type crossfadeFile struct {
	From string  `json:"from"`
	To   string  `json:"to"`
	MS   float64 `json:"ms"`
}

// ReadBlending reads a blending file. name is the file's name, for
// messages. clips are the clips it may name, by name: a mask or a
// crossfade that names a clip that is not there is a mistake.
func ReadBlending(name string, b []byte, clips map[string]*Action) (*Blending, error) {
	out, err := readBlending(b, clips)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return out, nil
}

func readBlending(b []byte, clips map[string]*Action) (*Blending, error) {
	var f blendingFile
	if err := strictjson.Decode(b, &f); err != nil {
		return nil, err
	}
	switch {
	case f.Version != blendingVersion:
		return nil, fmt.Errorf("$schema_version %d: this game reads version %d", f.Version, blendingVersion)
	case f.Masks[maskDefault] == nil:
		return nil, errors.New(`masks: no "default" mask`)
	}
	out := &Blending{masks: map[string][]float64{}, fades: map[[2]string]float64{}}
	def, err := readMask(maskDefault, f.Masks[maskDefault], nil)
	if err != nil {
		return nil, err
	}
	out.masks[maskDefault] = def
	names := make([]string, 0, len(f.Masks))
	for n := range f.Masks {
		names = append(names, n)
	}
	sort.Strings(names) // the first mistake is always the same one
	for _, n := range names {
		if n == maskDefault {
			continue
		}
		if clips[n] == nil {
			return nil, fmt.Errorf("masks: %q is not a clip: a mask is \"default\" or named after a clip", n)
		}
		m, err := readMask(n, f.Masks[n], def)
		if err != nil {
			return nil, err
		}
		out.masks[n] = m
	}
	known := func(n string) bool { return n == FadeStand || n == FadeWalk || n == FadeAny || clips[n] != nil }
	for i, c := range f.Crossfades {
		at := fmt.Sprintf("crossfades[%d]", i+1)
		switch {
		case !known(c.From):
			return nil, fmt.Errorf("%s: from %q: a clip, %q, %q or %q", at, c.From, FadeStand, FadeWalk, FadeAny)
		case !known(c.To) && c.To != FadeRoll:
			return nil, fmt.Errorf("%s: to %q: a clip, %q, %q, %q or %q", at, c.To, FadeStand, FadeWalk, FadeRoll, FadeAny)
		case c.From == c.To && (c.From == FadeStand || c.From == FadeWalk):
			return nil, fmt.Errorf("%s: from %s to %s is no change", at, c.From, c.To)
		case math.IsNaN(c.MS) || c.MS < 0 || c.MS > maxFadeMS:
			return nil, fmt.Errorf("%s: ms %v: it is from 0 to %d", at, c.MS, maxFadeMS)
		}
		pair := [2]string{c.From, c.To}
		if _, twice := out.fades[pair]; twice {
			return nil, fmt.Errorf("%s: from %s to %s is there twice", at, c.From, c.To)
		}
		out.fades[pair] = c.MS / 1000
	}
	return out, nil
}

// readMask reads one mask. A mask other than the default may leave bones
// out: they take the default's weight.
func readMask(name string, m map[string]float64, def []float64) ([]float64, error) {
	out := make([]float64, len(BoneNames))
	copy(out, def)
	for bone, w := range m {
		i := boneNamed(bone)
		switch {
		case i < 0:
			return nil, fmt.Errorf("masks: %s: no bone called %q", name, bone)
		case math.IsNaN(w) || w < 0 || w > 1:
			return nil, fmt.Errorf("masks: %s: %s is %v: a weight is from 0 to 1", name, bone, w)
		}
		out[i] = w
	}
	if def == nil {
		for _, n := range BoneNames {
			if _, ok := m[n]; !ok {
				return nil, fmt.Errorf("masks: default: no weight for %s: the default mask names every bone", n)
			}
		}
	}
	return out, nil
}

// blending is the blending file in use. The zero value has no masks and
// no crossfades: every bone takes the whole clip, and nothing fades.
var blending = &Blending{}

// BlendingInUse gives the blending file in use.
func BlendingInUse() *Blending { return blending }

// UseBlending puts a blending file in use.
func UseBlending(b *Blending) {
	if b == nil {
		b = &Blending{}
	}
	blending = b
}

// BuiltInBlending reads the blending file built into the program, against
// the clips in use.
func BuiltInBlending() (*Blending, error) {
	return BuiltInBlendingFor(AllClips())
}

// BuiltInBlendingFor reads the built-in blending file against a set of
// clips: those that a data folder is putting in use.
func BuiltInBlendingFor(clips map[string]*Action) (*Blending, error) {
	b, err := fs.ReadFile(data.Blending, BlendingFile)
	if err != nil {
		return nil, err
	}
	return ReadBlending(BlendingFile, b, clips)
}

// BlendingFile is where the blending file is, in the data folder.
const BlendingFile = "blending/blending.json"

// Crossfade gives how long the body takes to blend from one clip to
// another, in seconds: from and to are clip names, FadeStand or FadeWalk.
// The most exact entry wins: both names, then from with any to, then any
// from with to, then any with any. With no entry it is 0: a snap, as
// before crossfades.
func Crossfade(from, to string) float64 {
	return blending.crossfade(from, to)
}

func (b *Blending) crossfade(from, to string) float64 {
	for _, pair := range [][2]string{{from, to}, {from, FadeAny}, {FadeAny, to}, {FadeAny, FadeAny}} {
		if s, ok := b.fades[pair]; ok {
			return s
		}
	}
	return 0
}

// MaskWeight gives the weight a clip's mask gives a bone, from 0 to 1: 1
// when there is no mask, or no such bone.
func MaskWeight(clip, bone string) float64 {
	i := boneNamed(bone)
	if i < 0 {
		return 1
	}
	m := blending.mask(clip)
	if m == nil {
		return 1
	}
	return m[i]
}

// mask gives a clip's mask: its own, or the default, or nil for none.
func (b *Blending) mask(clip string) []float64 {
	if m := b.masks[clip]; m != nil {
		return m
	}
	return b.masks[maskDefault]
}

// jointWeights gives each joint's weight for a clip while the body moves a
// share move of the way, from 0 standing to 1: 1 at 0, and the mask's
// weight for the joint's bone at 1. all1 says every weight is 1.
func jointWeights(clip string, move float64) (w [jointCount]float64, all1 bool) {
	all1 = true
	m := blending.mask(clip)
	for j := range Joints {
		w[j] = 1
		if m == nil || !(move > 0) {
			continue
		}
		if b := jointBone[j]; b >= 0 && m[b] != 1 {
			w[j] = 1 + (m[b]-1)*math.Min(move, 1)
			all1 = false
		}
	}
	return w, all1
}

// jointBone is each joint's bone's place in BoneNames.
var jointBone = func() (out [jointCount]int) {
	for j := range Joints {
		out[j] = boneNamed(Joints[j].Bone)
	}
	return out
}()
