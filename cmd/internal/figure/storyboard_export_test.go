//go:build storyboard

package figure

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math"
	"os"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/rig"
)

// The storyboard kit (tools/storyboard) draws the game's own keepers, held
// things and creatures. This writes them to one file for it:
//
//	STORYBOARD_OUT=tools/storyboard/assets.json go test -tags storyboard -run TestStoryboardExport ./cmd/internal/figure

type boardPart struct {
	Bone int     `json:"bone"`
	Pos  string  `json:"pos"` // float32 x, y, z of each triangle corner
	Nrm  string  `json:"nrm"`
	Col  string  `json:"col"` // four bytes a corner; alpha 0 glows
	Tris int     `json:"tris"`
	Size float32 `json:"size"`
}

type boardFrame struct {
	Motion string        `json:"motion"`
	At     float64       `json:"at"`
	Mats   [][12]float64 `json:"mats"`
}

type boardThing struct {
	Name   string       `json:"name"`
	Slot   string       `json:"slot,omitempty"`
	Alone  bool         `json:"alone,omitempty"`
	At     *rig.Mat     `json:"at,omitempty"`
	Lo     [3]float64   `json:"lo"`
	Hi     [3]float64   `json:"hi"`
	Bones  []rig.Bone   `json:"bones,omitempty"`
	Parts  []boardPart  `json:"parts"`
	Frames []boardFrame `json:"frames,omitempty"`
}

func f32(v []float32) string {
	b := make([]byte, 4*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(x))
	}
	return base64.StdEncoding.EncodeToString(b)
}

func boardPartOf(bone int, g *grid) boardPart {
	pos, nrm, col := g.faces()
	return boardPart{Bone: bone, Pos: f32(pos), Nrm: f32(nrm), Col: base64.StdEncoding.EncodeToString(col), Tris: len(pos) / 9, Size: g.voxel()}
}

// boardPartAt is a grid as it stands in the frame of what it is part of.
func boardPartAt(g *grid, at rig.Mat) boardPart {
	pos, nrm, col := g.faces()
	o := at.Origin()
	for i := 0; i < len(pos); i += 3 {
		p := at.Apply([3]float64{float64(pos[i]), float64(pos[i+1]), float64(pos[i+2])})
		n := at.Apply([3]float64{float64(nrm[i]), float64(nrm[i+1]), float64(nrm[i+2])})
		for k := range 3 {
			pos[i+k], nrm[i+k] = float32(p[k]), float32(n[k]-o[k])
		}
	}
	return boardPart{Pos: f32(pos), Nrm: f32(nrm), Col: base64.StdEncoding.EncodeToString(col), Tris: len(pos) / 9, Size: g.voxel()}
}

func boardItem(it *Item, g *grid) boardThing {
	at := it.at
	return boardThing{Name: it.Name, Slot: it.Slot.String(), Alone: it.Alone, At: &at, Lo: it.Lo, Hi: it.Hi, Parts: []boardPart{boardPartOf(0, g)}}
}

func TestStoryboardExport(t *testing.T) {
	out := os.Getenv("STORYBOARD_OUT")
	if out == "" {
		t.Skip("STORYBOARD_OUT is not set")
	}
	var all struct {
		Keepers   []boardThing `json:"keepers"`
		Items     []boardThing `json:"items"`
		Creatures []boardThing `json:"creatures"`
	}
	bones := voxBody.Rig().Bones
	for i := range gearSets {
		s := &gearSets[i]
		c := s.sculpt()
		k := boardThing{Name: s.name, Bones: bones}
		for bone, g := range c.parts() {
			if g != nil {
				k.Parts = append(k.Parts, boardPartOf(bone, g))
			}
		}
		all.Keepers = append(all.Keepers, k)
		weapon, shield := c.items(false)
		if weapon != nil {
			all.Items = append(all.Items, boardItem(weapon, c.weapon))
		}
		if shield != nil {
			all.Items = append(all.Items, boardItem(shield, c.shield))
		}
	}
	grids := []*grid{bowGrid(), staffGrid(), censerGrid()}
	for i, it := range StarterItems(false) {
		thing := boardItem(it, grids[i])
		if it.bow != nil { // the limbs, at rest; a board draws its own string
			var buf [bowPieces]bowPiece
			for _, p := range it.bow.pieces(&buf) {
				if p.shape < limbParts {
					thing.Parts = append(thing.Parts, boardPartAt(it.bow.grids[p.shape], p.at))
				}
			}
		}
		all.Items = append(all.Items, thing)
	}
	for _, k := range creature.Kinds {
		parts, err := creatureParts(k)
		if err != nil {
			t.Fatal(err)
		}
		c := boardThing{Name: k.Name, Bones: k.Rig.Bones}
		for bone := range k.Rig.Bones {
			if g := parts[bone]; g != nil {
				c.Parts = append(c.Parts, boardPartOf(bone, g))
			}
		}
		place := func(a *creature.Animator, motion string, at float64) {
			s, lift := a.Stance(nil)
			root := rig.Shift(a.Shift(), 0, 0).Then(rig.Scaled(1, a.Squash(), 1)).Then(rig.Shift(0, lift, 0))
			f := boardFrame{Motion: motion, At: at}
			for _, m := range k.Rig.Place(s, root, nil) {
				f.Mats = append(f.Mats, [12]float64(m))
			}
			c.Frames = append(c.Frames, f)
		}
		for _, name := range []string{"stand", "run"} {
			a := creature.Animator{Kind: k}
			a.Settle(creature.Motions[name])
			place(&a, name, 0)
		}
		for i := 0; k.Attack != nil && float64(i)*0.2 < k.Attack.RecoverEnd; i++ {
			a := creature.Animator{Kind: k}
			a.At(creature.Motions["attack"], float64(i)*0.2)
			place(&a, "attack", float64(i)*0.2)
		}
		all.Creatures = append(all.Creatures, c)
	}
	b, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
