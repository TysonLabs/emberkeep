package figure

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/creature"
)

// A creature is drawn as a character is: a part from a voxel editor on
// each bone of its skeleton. Its skeleton, its parts and how it moves are
// read from its files by the creature package (models/creatures).

// creatureParts makes a creature's parts from its .vox files: the part for
// each bone that carries one and is not hidden. A bone built as the mirror
// of another carries its part mirrored.
func creatureParts(k *creature.Kind) (map[int]*grid, error) {
	parts := map[int]*grid{}
	for bone, b := range k.Bones {
		if b.Part == "" || b.Hidden {
			continue
		}
		g, err := creaturePart(k, bone, b.Part)
		if err != nil {
			return nil, err
		}
		parts[bone] = g
	}
	return parts, nil
}

// creaturePart makes the part a bone carries from one of the kind's files.
func creaturePart(k *creature.Kind, bone int, file string) (*grid, error) {
	b, f := &k.Bones[bone], k.Parts[file]
	if f == nil {
		return nil, fmt.Errorf("creature %s: bone %s: its part %s was not read", k.Name, k.Rig.Bones[bone].Name, file)
	}
	smooth := map[string]bool{}
	for _, h := range k.Smooth {
		smooth[h] = true
	}
	g, err := fromVox(f, b.Joint, smooth, k.VoxelsPerBlock, !k.VaryShades)
	if err != nil {
		return nil, fmt.Errorf("creature %s: %s: %w", k.Name, file, err)
	}
	if b.Mirror {
		g = g.mirror()
	}
	return g, nil
}

// newCreature makes a creature's model from its kind and its parts. With
// upload set the parts are put on the graphics card, which needs the
// window open.
func newCreature(k *creature.Kind, parts map[int]*grid, upload bool) Model {
	m := Model{Name: k.Name, Note: k.Note, Rig: k.Rig, Kind: k, halos: creatureHalos(len(k.Rig.Bones), parts)}
	if upload {
		v := &voxParts{bones: make([]rl.Mesh, len(k.Rig.Bones))}
		for bone := range k.Rig.Bones {
			if g := parts[bone]; g != nil {
				v.bones[bone] = g.mesh()
				v.order = append(v.order, bone)
			}
		}
		m.vox = v
	}
	return m
}

// LoadCreatures puts the built-in creatures on the graphics card. The
// window must be open. Unload frees them, as it does characters.
func LoadCreatures() []Model {
	if !ready {
		setUp()
		ready = true
	}
	var out []Model
	for _, k := range creature.Kinds {
		parts, err := creatureParts(k)
		if err != nil {
			// The creature package has checked the files, so this is a
			// mistake in the program.
			panic("emberkeep: " + err.Error())
		}
		m := newCreature(k, parts, true)
		if err := m.addLooks(parts, true); err != nil {
			panic("emberkeep: " + err.Error())
		}
		out = append(out, m)
	}
	return out
}

// LoadCreature puts one creature on the graphics card that is not among
// the built-in ones, such as a design's folder the playground was given.
// The window must be open. Its files are not checked beforehand as the
// built-in ones are, so a part that cannot be used is an error here.
// Unload frees it.
func LoadCreature(k *creature.Kind) (Model, error) {
	if !ready {
		setUp()
		ready = true
	}
	parts, err := creatureParts(k)
	if err != nil {
		return Model{}, err
	}
	m := newCreature(k, parts, true)
	if err := m.addLooks(parts, true); err != nil {
		Unload([]Model{m})
		return Model{}, err
	}
	return m, nil
}
