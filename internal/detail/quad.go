package detail

// Side is one of the six ways a face can look. The order and the axes are
// those of internal/mesh's sides, so mesh.Lighter.At takes an index into
// Sides: right x up = normal, and the corners (0,0) (1,0) (1,1) (0,1) in
// (right, up) run counter-clockwise seen from outside.
type Side struct {
	Normal, Right, Up       [3]int
	Axis, RightAxis, UpAxis int // the axes they point along: 0 x, 1 y, 2 z
}

// Sides are +X, -X, +Y, -Y, +Z, -Z.
var Sides = [6]Side{
	{Normal: [3]int{1, 0, 0}, Right: [3]int{0, 0, -1}, Up: [3]int{0, 1, 0}, Axis: 0, RightAxis: 2, UpAxis: 1},
	{Normal: [3]int{-1, 0, 0}, Right: [3]int{0, 0, 1}, Up: [3]int{0, 1, 0}, Axis: 0, RightAxis: 2, UpAxis: 1},
	{Normal: [3]int{0, 1, 0}, Right: [3]int{1, 0, 0}, Up: [3]int{0, 0, -1}, Axis: 1, RightAxis: 0, UpAxis: 2},
	{Normal: [3]int{0, -1, 0}, Right: [3]int{1, 0, 0}, Up: [3]int{0, 0, 1}, Axis: 1, RightAxis: 0, UpAxis: 2},
	{Normal: [3]int{0, 0, 1}, Right: [3]int{1, 0, 0}, Up: [3]int{0, 1, 0}, Axis: 2, RightAxis: 0, UpAxis: 1},
	{Normal: [3]int{0, 0, -1}, Right: [3]int{-1, 0, 0}, Up: [3]int{0, 1, 0}, Axis: 2, RightAxis: 0, UpAxis: 1},
}

// Opposite gives the side that looks the other way.
func Opposite(side int) int { return side ^ 1 }

// sideOf gives the side whose normal is n.
func sideOf(n [3]int) int {
	for i := range Sides {
		if Sides[i].Normal == n {
			return i
		}
	}
	panic("detail: not a side's normal")
}

// Code is the light of a point, packed as internal/mesh packs it into a
// vertex colour (mesh.LightCode): the sky's share, the sun's, and the
// light of glowing blocks. The block shader turns it into a colour with
// the hour's light, so no detail is made again as the day passes.
type Code [3]uint8

// SelfLit is the Code of a face that glows itself (a Material with Glow):
// mesh.SelfLit. A test in internal/mesh holds the two equal.
var SelfLit = Code{0, 0, 255}

// Light gives the light of a small face at p, in world blocks, looking
// along Sides[side]. mesh.Lighter is the game's. It may read the world, so
// the rule of meshing holds: nothing writes to the world while a Build
// runs.
type Light interface {
	At(p [3]float32, side int) [3]uint8
}

// Quad is one flat rectangle of detail, measured in voxels (1/16 block)
// from the lowest corner of its cell. It is the whole of what the client
// needs to draw: where, which way, how large, what colour (Mat, through
// the palette) and the light at its four corners.
type Quad struct {
	// At is the corner of the rectangle with the lowest x, y and z.
	At [3]int16
	// Side is the index into Sides of the way it looks.
	Side uint8
	// W and H are its size along the side's Right and Up axes, in voxels.
	W, H uint16
	Mat  Material
	// Light is the light at the corners (0,0) (1,0) (1,1) (0,1) of
	// (right, up).
	Light [4]Code
}

// Corners gives the quad's four corners in blocks from the cell's lowest
// corner, in the order of Light: counter-clockwise seen from outside. Two
// triangles are corners 0 1 2 and 0 2 3.
func (q *Quad) Corners() [4][3]float32 {
	s := &Sides[q.Side]
	size := [3]int{}
	size[s.RightAxis], size[s.UpAxis] = int(q.W), int(q.H)
	var out [4][3]float32
	for i, c := range [4][2]int{{0, 0}, {1, 0}, {1, 1}, {0, 1}} {
		for a := 0; a < 3; a++ {
			v := int(q.At[a])
			// Along a negative Right or Up the rectangle starts at its
			// far end.
			if d := s.Right[a]; d != 0 && (c[0] == 1) == (d > 0) {
				v += size[a]
			}
			if d := s.Up[a]; d != 0 && (c[1] == 1) == (d > 0) {
				v += size[a]
			}
			out[i][a] = float32(v) / Voxels
		}
	}
	return out
}

// Arrays is quads as the vertex arrays the graphics card takes: two
// triangles a quad, six vertices, with NO index array (the client's
// gpumesh.Upload takes none, and raylib's are 16 bits: 16,383 quads a
// mesh at most). Build makes them on the worker, so the frame thread
// only hands them to the card.
//
//   - Positions: 3 a vertex, in blocks from the cell's lowest corner.
//   - UVs: 2 a vertex, the middle of the material's texel in the palette
//     picture (PaletteUV).
//   - Colours: 4 a vertex: the packed light (Code) and alpha 255, as the
//     chunk mesher writes a whole block's.
//
// They are mesh.Mesh's Positions, UVs and Colors; detail has no Repeats
// (the shader reads 0 for them) and no normals.
type Arrays struct {
	Positions []float32
	UVs       []float32
	Colours   []uint8
}

// QuadBytes is what one quad takes on the graphics card: 6 vertices of 12
// bytes of position, 8 of palette coordinate and 4 of light.
const QuadBytes = 6 * (12 + 8 + 4)

// ArrayQuads is the most quads in one Arrays: about 0.6 MB, so that one
// upload stays inside a frame's upload budget (Policy.UploadBytes) and a
// large cell is sent over several frames.
const ArrayQuads = 4096

// Quads is how many quads the arrays hold.
func (a *Arrays) Quads() int { return len(a.Positions) / 18 }

// Bytes is what the arrays take on the graphics card.
func (a *Arrays) Bytes() int { return a.Quads() * QuadBytes }

// Vertices turns quads into vertex arrays for a palette picture rows
// tall (Palette), at most ArrayQuads quads in each, in the quads' order.
// No quads give nil.
func Vertices(quads []Quad, rows int) []Arrays { return vertices(quads, rows, ArrayQuads) }

func vertices(quads []Quad, rows, most int) []Arrays {
	var out []Arrays
	for len(quads) > 0 {
		n := min(len(quads), most)
		a := Arrays{
			Positions: make([]float32, 0, n*18),
			UVs:       make([]float32, 0, n*12),
			Colours:   make([]uint8, 0, n*24),
		}
		for i := range quads[:n] {
			q := &quads[i]
			c := q.Corners()
			u, v := PaletteUV(q.Mat, rows)
			for _, k := range [6]int{0, 1, 2, 0, 2, 3} {
				a.Positions = append(a.Positions, c[k][0], c[k][1], c[k][2])
				a.UVs = append(a.UVs, u, v)
				l := q.Light[k]
				a.Colours = append(a.Colours, l[0], l[1], l[2], 255)
			}
		}
		out = append(out, a)
		quads = quads[n:]
	}
	return out
}
