package figure

import (
	"maps"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/gpumesh"
)

// A creature's looks (#639): the same skeleton with some parts drawn from
// other files, some hidden, and hidden ones shown (creature.Look). Which
// look it wears is Figure.Look.

// lookParts is one look of a creature's model.
type lookParts struct {
	vox   *voxParts // nil with no graphics card
	own   []int     // the bones whose part is this look's own, not the model's
	halos []boneSpot
}

// addLooks makes the looks of a creature's model. parts are its own parts.
func (m *Model) addLooks(parts map[int]*grid, upload bool) error {
	k := m.Kind
	for _, name := range slices.Sorted(maps.Keys(k.Looks)) {
		look := k.Looks[name]
		worn := maps.Clone(parts)
		for _, bone := range look.Hide {
			delete(worn, bone)
		}
		own := map[int]string{}
		for _, bone := range look.Show {
			own[bone] = k.Bones[bone].Part
		}
		for bone, file := range look.Parts {
			if worn[bone] != nil || own[bone] != "" { // one that is hidden stays hidden
				own[bone] = file
			}
		}
		for bone, file := range own {
			g, err := creaturePart(k, bone, file)
			if err != nil {
				return err
			}
			worn[bone] = g
		}
		l := &lookParts{own: slices.Sorted(maps.Keys(own)), halos: creatureHalos(len(k.Rig.Bones), worn)}
		if upload {
			l.vox = &voxParts{bones: make([]rl.Mesh, len(k.Rig.Bones))}
			for bone := range k.Rig.Bones {
				switch {
				case worn[bone] == nil:
					continue
				case own[bone] != "":
					l.vox.bones[bone] = worn[bone].mesh()
				default:
					l.vox.bones[bone] = m.vox.bones[bone]
				}
				l.vox.order = append(l.vox.order, bone)
			}
		}
		if m.looks == nil {
			m.looks = map[string]*lookParts{}
		}
		m.looks[name] = l
	}
	return nil
}

// unloadLooks takes the looks' own parts off the graphics card.
func (m *Model) unloadLooks() {
	for _, l := range m.looks {
		if l.vox != nil {
			for _, bone := range l.own {
				gpumesh.Free(&l.vox.bones[bone])
			}
		}
	}
	m.looks = nil
}

// parts gives what a creature is drawn with: its look's, or its own for no
// look or one it does not have.
func (f *Figure) parts() (*voxParts, []boneSpot) {
	if l := f.Model.looks[f.Look]; l != nil {
		return l.vox, l.halos
	}
	return f.Model.vox, f.Model.halos
}
