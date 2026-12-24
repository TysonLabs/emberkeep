package questprop

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/vox"
	"github.com/TysonLabs/emberkeep/models"
)

// What a thing looks like from one moment to the next (#467), and the things
// that are too large or too round for a piece: .vox files in models/props. A
// part's Piece is a name of either.

// The states a part can be for (Part.When). A thing in a state shows the
// parts for it; when none is for it, it shows those that name no state.
const (
	Held  = "held"  // somebody carries it
	Moves = "moves" // it runs or flies
	Warns = "warns" // something is about to happen to it: "ah, ah"
	Dizzy = "dizzy" // it sits dizzy
	Ready = "ready" // the ring on it closes now: press
)

var states = []string{"", Held, Moves, Warns, Dizzy, Ready}

// Behind is the Model.Held of what slides after its keeper on a rope.
const Behind = "behind"

// FrameTime is how long each of a part's Frames shows, in seconds.
const FrameTime = 0.22

// Now is what a thing is like at a moment.
type Now struct {
	Spot  int    // from 1
	Done  bool   // it was done
	Step  int    // the step its keeper is on, from 0
	State string // one of the states
	Nth   int    // which thing of the step is next, from 1: for Part.Nth
	Look  int    // which of its looks it has, from 0: for Part.Look
}

// Shown gives the name of what a part shows at a time: its Piece, and then
// each of its Frames in turn.
func (p Part) Shown(t float64) string {
	if n := int(t / FrameTime); len(p.Frames) > 0 && n > 0 {
		if i := n % (len(p.Frames) + 1); i > 0 {
			return p.Frames[i-1]
		}
	}
	return p.Piece
}

// Names gives every name a part can show.
func (p Part) Names() []string { return append([]string{p.Piece}, p.Frames...) }

// Shape is a thing of models/props, laid out as a piece is: x east, y up,
// z south, its front to the south.
type Shape struct {
	Size, Anchor [3]int
	PerBlock     int
	Faces        []Face
}

// Face is a rectangle of one colour on a shape. Its place and size are a
// Quad's, in the shape's voxels.
type Face struct {
	detail.Quad
	RGB  [3]uint8
	Glow bool
}

type shapeEntry struct {
	Name     string `json:"name"`
	PerBlock int    `json:"voxels_per_block"`
	Size     [3]int `json:"size"`
	Anchor   [3]int `json:"anchor"`
}

// shapes are the things of models/props by their names.
var shapes = sync.OnceValue(func() map[string]shapeEntry {
	var f struct {
		Props []shapeEntry `json:"props"`
	}
	out := map[string]shapeEntry{}
	if b, err := fs.ReadFile(models.Props, "props/props.json"); err == nil && json.Unmarshal(b, &f) == nil {
		for _, e := range f.Props {
			out[e.Name] = e
		}
	}
	return out
})

// IsShape says whether a name is of models/props.
func IsShape(name string) bool { return shapes()[name].PerBlock > 0 }

// ReadShape reads a thing of models/props. It is built each time: keep it.
func ReadShape(name string) (*Shape, error) {
	e, ok := shapes()[name]
	if !ok || e.PerBlock <= 0 {
		return nil, fmt.Errorf("models/props has no %q", name)
	}
	b, err := fs.ReadFile(models.Props, path.Join("props", name+".vox"))
	if err != nil {
		return nil, err
	}
	f, err := vox.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(f.Models) != 1 || f.Models[0].Size != [3]int{e.Size[0], e.Size[2], e.Size[1]} {
		return nil, fmt.Errorf("%s: it is not the one model of size %v that props.json says", name, e.Size)
	}
	sh := &Shape{Size: e.Size, Anchor: e.Anchor, PerBlock: e.PerBlock}
	cells := make([]uint8, e.Size[0]*e.Size[1]*e.Size[2])
	at := func(c [3]int) uint8 {
		for a, v := range c {
			if v < 0 || v >= e.Size[a] {
				return 0
			}
		}
		return cells[(c[1]*e.Size[2]+c[2])*e.Size[0]+c[0]]
	}
	for _, v := range f.Models[0].Voxels {
		// In the file Z is up, and the front looks along -Y.
		x, y, z := int(v.X), int(v.Z), e.Size[2]-1-int(v.Y)
		cells[(y*e.Size[2]+z)*e.Size[0]+x] = v.Colour
	}
	sh.faces(at, f)
	return sh, nil
}

// faces covers the sides that can be seen, each with rectangles of one
// colour as large as they go.
func (s *Shape) faces(at func([3]int) uint8, f *vox.File) {
	for side := range 6 {
		look := detail.Sides[side]
		axis, u, w := look.Axis, look.RightAxis, look.UpAxis
		out := 1 - 2*(side%2)
		seen := make([]uint8, s.Size[u]*s.Size[w])
		for d := range s.Size[axis] {
			for j := range s.Size[w] {
				for i := range s.Size[u] {
					var c [3]int
					c[axis], c[u], c[w] = d, i, j
					k := at(c)
					c[axis] += out
					if at(c) != 0 {
						k = 0
					}
					seen[j*s.Size[u]+i] = k
				}
			}
			for j := range s.Size[w] {
				for i := 0; i < s.Size[u]; {
					k := seen[j*s.Size[u]+i]
					if k == 0 {
						i++
						continue
					}
					wide, high := 1, 1
					for i+wide < s.Size[u] && seen[j*s.Size[u]+i+wide] == k {
						wide++
					}
				grow:
					for j+high < s.Size[w] {
						for n := range wide {
							if seen[(j+high)*s.Size[u]+i+n] != k {
								break grow
							}
						}
						high++
					}
					for y := range high {
						for n := range wide {
							seen[(j+y)*s.Size[u]+i+n] = 0
						}
					}
					s.Faces = append(s.Faces, face(side, d, i, j, wide, high, f, k))
					i += wide
				}
			}
		}
	}
}

// face is a rectangle of colour k, wide by high voxels, at i, j of slice d.
func face(side, d, i, j, wide, high int, f *vox.File, k uint8) Face {
	look := detail.Sides[side]
	out := Face{Quad: detail.Quad{Side: uint8(side), W: uint16(wide), H: uint16(high)}, Glow: f.Emit[k]}
	out.At[look.RightAxis], out.At[look.UpAxis] = int16(i), int16(j)
	out.At[look.Axis] = int16(d + 1 - side%2) // the plane it lies on
	c := f.Palette[k]
	out.RGB = [3]uint8{c.R, c.G, c.B}
	return out
}
