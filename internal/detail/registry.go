package detail

import (
	"fmt"
	"sort"
	"sync"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The registry: what every recipe file adds itself to, from an init, so
// no list of recipes is kept by hand.
var registry = struct {
	sync.Mutex
	names   map[string]bool
	byBlock map[world.BlockID]Recipe
	places  []placeMaker
}{names: map[string]bool{}, byBlock: map[world.BlockID]Recipe{}}

type placeMaker struct {
	name string
	make func(Site) []Place
}

func claimName(name string) {
	if !goodName(name) {
		panic(fmt.Sprintf("detail: recipe name %q: want a-z, 0-9 and _", name))
	}
	if registry.names[name] {
		panic(fmt.Sprintf("detail: recipe %q is registered twice", name))
	}
	registry.names[name] = true
}

// RegisterBlock has r dress every block of the given types, wherever it
// is in the world: in the Keep, and in what players build. It panics if a
// type already has a recipe, or the name is taken: two files that want
// one block type must be made one recipe.
func RegisterBlock(r Recipe, types ...world.BlockID) {
	registry.Lock()
	defer registry.Unlock()
	claimName(r.Name())
	for _, b := range types {
		if b >= world.CustomBase || !b.Opaque() || b.Shape() != nil {
			panic(fmt.Sprintf("detail: recipe %q: block %v cannot be dressed", r.Name(), b))
		}
		if old, taken := registry.byBlock[b]; taken {
			panic(fmt.Sprintf("detail: block %v has two recipes, %q and %q", b, old.Name(), r.Name()))
		}
		registry.byBlock[b] = r
	}
}

// RegisterPlace registers the recipes of one kind of place. make is
// called once for a world (NewSet) and gives one Place for each such
// place in it: for each house of the Keep's plan, say. It gives none in a
// world without them.
func RegisterPlace(name string, make func(Site) []Place) {
	registry.Lock()
	defer registry.Unlock()
	claimName(name)
	registry.places = append(registry.places, placeMaker{name, make})
}

// Registered lists the names of the registered recipes, sorted.
func Registered() []string {
	registry.Lock()
	defer registry.Unlock()
	out := make([]string, 0, len(registry.names))
	for n := range registry.names {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Set is the recipes of one world, ready to be asked. It is not changed
// after NewSet, so any number of goroutines may use one. A nil *Set
// dresses nothing: detail is off.
type Set struct {
	byBlock map[world.BlockID]Recipe
	places  []Place
	// columns lists the places over each column of chunks, by chunk
	// coordinates.
	columns map[[2]int][]int
}

// NewSet makes the Set of a world from everything registered. site is
// where the Keep stands, or nil for a world without one: it then has only
// the block types' recipes.
func NewSet(site *Site) *Set {
	registry.Lock()
	defer registry.Unlock()
	s := &Set{byBlock: make(map[world.BlockID]Recipe, len(registry.byBlock)), columns: map[[2]int][]int{}}
	for b, r := range registry.byBlock {
		s.byBlock[b] = r
	}
	if site == nil {
		return s
	}
	makers := append([]placeMaker(nil), registry.places...)
	sort.Slice(makers, func(i, j int) bool { return makers[i].name < makers[j].name })
	for _, m := range makers {
		for _, p := range m.make(*site) {
			s.add(p)
		}
	}
	return s
}

// NewSetOf makes a Set of the given recipes alone, for tests: blocks maps
// block types to their recipe.
func NewSetOf(blocks map[world.BlockID]Recipe, places ...Place) *Set {
	s := &Set{byBlock: blocks, columns: map[[2]int][]int{}}
	if s.byBlock == nil {
		s.byBlock = map[world.BlockID]Recipe{}
	}
	for _, p := range places {
		s.add(p)
	}
	return s
}

func (s *Set) add(p Place) {
	i := len(s.places)
	s.places = append(s.places, p)
	lo, hi := p.Bounds()
	const n = world.ChunkSize
	for cz := floorDiv(lo[2], n); cz <= floorDiv(hi[2]-1, n); cz++ {
		for cx := floorDiv(lo[0], n); cx <= floorDiv(hi[0]-1, n); cx++ {
			s.columns[[2]int{cx, cz}] = append(s.columns[[2]int{cx, cz}], i)
		}
	}
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((-a + b - 1) / b)
	}
	return a / b
}

// For gives the recipe that dresses the block at (x, y, z), with the
// Context to hand it, or nil for a block drawn as today. A block is
// dressed only if all of this holds:
//
//   - it is a built-in opaque block that fills its cell, and not banner
//     cloth (which moves in the wind);
//   - it is whole: a block that has lost pieces is drawn as today;
//   - no side of it touches water;
//   - at least one side of it can be seen;
//   - a place's recipe whose box holds it claims it (the first registered
//     name wins), or else its type's recipe does.
func (s *Set) For(w *world.World, x, y, z int) (Recipe, *Context) {
	if s == nil || !world.InWorld(x, y, z) {
		return nil, nil
	}
	b := w.At(x, y, z)
	if !b.Opaque() || b >= world.CustomBase || b.Shape() != nil || b == world.Banner || b == world.BannerBlue {
		return nil, nil
	}
	near := s.columns[[2]int{x / world.ChunkSize, z / world.ChunkSize}]
	block := s.byBlock[b]
	if block == nil && len(near) == 0 {
		return nil, nil
	}
	if w.PartAt(x, y, z) != nil {
		return nil, nil
	}
	seen := false
	for i := range Sides {
		n := &Sides[i].Normal
		nx, ny, nz := x+n[0], y+n[1], z+n[2]
		if w.At(nx, ny, nz).Liquid() {
			return nil, nil
		}
		seen = seen || !covers(w, nx, ny, nz)
	}
	if !seen {
		return nil, nil
	}
	c := &Context{w: w, X: x, Y: y, Z: z, Block: b, claiming: true}
	for _, i := range near {
		p := s.places[i]
		lo, hi := p.Bounds()
		if x < lo[0] || x >= hi[0] || y < lo[1] || y >= hi[1] || z < lo[2] || z >= hi[2] {
			continue
		}
		if p.Claims(c) {
			c.claiming = false
			return p, c
		}
	}
	if block != nil && block.Claims(c) {
		c.claiming = false
		return block, c
	}
	return nil, nil
}

// Places gives the places of the Set, in the order they are asked.
func (s *Set) Places() []Place {
	if s == nil {
		return nil
	}
	return append([]Place(nil), s.places...)
}

// Claimers gives the names of every place of the Set that claims the
// block at (x, y, z): For hands the block to the first, and a second is
// two builders who both think the block is theirs. It is for the test
// that holds "one block, one place" (docs/detail.md, "Who owns which
// blocks"); nothing draws with it.
func (s *Set) Claimers(w *world.World, x, y, z int) []string {
	if s == nil || !world.InWorld(x, y, z) {
		return nil
	}
	var out []string
	for _, i := range s.columns[[2]int{x / world.ChunkSize, z / world.ChunkSize}] {
		p := s.places[i]
		lo, hi := p.Bounds()
		if x < lo[0] || x >= hi[0] || y < lo[1] || y >= hi[1] || z < lo[2] || z >= hi[2] {
			continue
		}
		if p.Claims(&Context{w: w, X: x, Y: y, Z: z, Block: w.At(x, y, z), claiming: true}) {
			out = append(out, p.Name())
		}
	}
	return out
}

// BlockOwners gives the name of the recipe registered for each block
// type: the list a table of owners is held against.
func BlockOwners() map[world.BlockID]string {
	registry.Lock()
	defer registry.Unlock()
	out := make(map[world.BlockID]string, len(registry.byBlock))
	for b, r := range registry.byBlock {
		out[b] = r.Name()
	}
	return out
}

// Dresses reports whether detail is drawn for the block at (x, y, z) of
// w. It is a mesh.Dresser: the chunk mesher asks it for every face of a
// whole block it draws, with the world it is meshing, and the faces of a
// dressed block go to the chunk's Dressed meshes. The answer depends
// only on the block and the six that touch its sides (Reach).
func (s *Set) Dresses(w *world.World, x, y, z int) bool {
	r, _ := s.For(w, x, y, z)
	return r != nil
}

// Dressing is at which levels detail is drawn for a block: the values
// of mesh.Dressing (a test in internal/mesh holds the two equal; this
// package cannot import that one).
type Dressing uint8

// The dressings.
const (
	// NotDressed is a block drawn as today.
	NotDressed Dressing = iota
	// DressedAll is a block drawn in detail at every level.
	DressedAll
	// DressedNear is a block drawn in detail at Fine and Full, and as
	// the plain block at Coarse: its recipe is PlainWhenCoarse.
	DressedNear
)

// Dressing is Dresses with the levels. The client hands it to the chunk
// mesher as its mesh.Dresser.
func (s *Set) Dressing(w *world.World, x, y, z int) Dressing {
	r, _ := s.For(w, x, y, z)
	switch {
	case r == nil:
		return NotDressed
	case plainWhenCoarse(r):
		return DressedNear
	}
	return DressedAll
}
