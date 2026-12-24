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
	realms  []realmMaker
}{names: map[string]bool{}, byBlock: map[world.BlockID]Recipe{}}

type placeMaker struct {
	name string
	make func(Site) []Place
}

type realmMaker struct {
	name  string
	realm Realm
	make  func(*world.World) []Place
}

// Realm is which kind of world a Set is for (NewSetFor).
type Realm uint8

// The realms. RealmLand is the land with the Keep. RealmOther is a world
// this package knows nothing of: it has only the block types' recipes.
const (
	RealmOther Realm = iota
	RealmLand
	RealmGrounds  // the training grounds, which are the Sparring arena too
	RealmDungeon  // a dungeon's rooms
	RealmWorkshop // a player's workshop
)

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

// RegisterRealm registers the places of a world that is not the land: a
// dungeon's rooms, the training grounds. make is called once each time
// such a world is entered (NewSetFor), when every chunk of it has come and
// before any of it is meshed. It gets that world and gives its places, or
// none. It must read only blocks that stay as they are while the world is
// open (a dungeon's walls, not its doors), so every client of one world
// gets the same places, and it must not keep w. For the land use
// RegisterPlace: what players build there may not decide where a place is.
func RegisterRealm(name string, realm Realm, make func(w *world.World) []Place) {
	registry.Lock()
	defer registry.Unlock()
	if realm != RealmGrounds && realm != RealmDungeon && realm != RealmWorkshop {
		panic(fmt.Sprintf("detail: recipe %q: RegisterRealm is for the grounds, a dungeon or the workshop, not realm %d", name, realm))
	}
	claimName(name)
	registry.realms = append(registry.realms, realmMaker{name, realm, make})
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
	// plain holds, for each of places, the same place if it may refuse
	// blocks (Plainer), or nil.
	plain []Plainer
	// columns lists the places over each column of chunks, by chunk
	// coordinates.
	columns map[[2]int][]int
	// from is where the world came from, for a world that is a copy of a
	// part of another (NewSetCopy): the block (x, y, z) of it was at
	// (x, y, z) + from.
	from [3]int
}

// NewSet makes the Set of the land from everything registered. site is
// where the Keep stands, or nil for a world without one: it then has only
// the block types' recipes. For any other world see NewSetFor.
func NewSet(site *Site) *Set {
	s, makers, _ := registered(RealmLand)
	if site == nil {
		return s
	}
	for _, m := range makers {
		for _, p := range m.make(*site) {
			s.add(p)
		}
	}
	return s
}

// NewSetFor makes the Set of world w, which is of the given realm: the
// block types' recipes, and the places RegisterRealm registered for the
// realm. On the land the places are those of the Keep at site, as with
// NewSet; elsewhere site is not used. w must be whole, and nothing may
// write to it during the call.
func NewSetFor(realm Realm, w *world.World, site *Site) *Set {
	if realm == RealmLand {
		return NewSet(site)
	}
	s, _, makers := registered(realm)
	for _, m := range makers {
		for _, p := range m.make(w) {
			s.add(p)
		}
	}
	return s
}

// NewSetCopy makes the Set of a world that is a copy of a part of another: a
// quest's set piece, made of a corner of the Keep's yard (RealmLand, with the
// Keep at site) or of the training grounds (RealmGrounds, with no site). from
// is where the copy's lowest corner was in that world. The same recipes dress
// the same blocks in the same way there as in the world it was copied from:
// a recipe is told where the block came from, and reads the copy. A block laid
// over the copy is treated as a change that somebody built.
//
// The makers of the grounds' places are handed an empty world.
func NewSetCopy(realm Realm, site *Site, from [3]int) *Set {
	s := NewSetFor(realm, new(world.World), site)
	s.from = from
	return s
}

// registered gives a Set with every block type's recipe and no place, and
// the makers of the Keep's places and of a realm's, each in the order of
// their names. The makers are not run under the registry's lock.
func registered(realm Realm) (*Set, []placeMaker, []realmMaker) {
	registry.Lock()
	defer registry.Unlock()
	s := NewSetOf(make(map[world.BlockID]Recipe, len(registry.byBlock)))
	for b, r := range registry.byBlock {
		s.byBlock[b] = r
	}
	places := append([]placeMaker(nil), registry.places...)
	sort.Slice(places, func(i, j int) bool { return places[i].name < places[j].name })
	var realms []realmMaker
	for _, m := range registry.realms {
		if m.realm == realm {
			realms = append(realms, m)
		}
	}
	sort.Slice(realms, func(i, j int) bool { return realms[i].name < realms[j].name })
	return s, places, realms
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
	plain, _ := p.(Plainer)
	s.plain = append(s.plain, plain)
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
//   - a place's recipe whose box holds it claims it, or else its type's
//     recipe does. The places are asked in the order of their registered
//     names, and the first that answers wins: one that says the block
//     stays plain (Plainer) ends it too, and no other recipe is asked.
func (s *Set) For(w *world.World, x, y, z int) (Recipe, *Context) {
	if s == nil || !world.InWorld(x, y, z) {
		return nil, nil
	}
	b := w.At(x, y, z)
	if !b.Opaque() || b >= world.CustomBase || b.Shape() != nil || b == world.Banner || b == world.BannerBlue {
		return nil, nil
	}
	ox, oy, oz := x+s.from[0], y+s.from[1], z+s.from[2] // where the block came from
	near := s.columns[[2]int{floorDiv(ox, world.ChunkSize), floorDiv(oz, world.ChunkSize)}]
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
	c := &Context{w: w, from: s.from, X: ox, Y: oy, Z: oz, Block: b, claiming: true}
	for _, i := range near {
		p := s.places[i]
		lo, hi := p.Bounds()
		if ox < lo[0] || ox >= hi[0] || oy < lo[1] || oy >= hi[1] || oz < lo[2] || oz >= hi[2] {
			continue
		}
		if s.plain[i] != nil && s.plain[i].Plain(c) {
			return nil, nil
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
// block at (x, y, z), or keeps it plain (Plainer): For hands the block to the first, and a second is
// two builders who both think the block is theirs. It is for the test
// that holds "one block, one place" (docs/detail.md, "Who owns which
// blocks"); nothing draws with it.
func (s *Set) Claimers(w *world.World, x, y, z int) []string {
	if s == nil || !world.InWorld(x, y, z) {
		return nil
	}
	var out []string
	ox, oy, oz := x+s.from[0], y+s.from[1], z+s.from[2]
	for _, i := range s.columns[[2]int{floorDiv(ox, world.ChunkSize), floorDiv(oz, world.ChunkSize)}] {
		p := s.places[i]
		lo, hi := p.Bounds()
		if ox < lo[0] || ox >= hi[0] || oy < lo[1] || oy >= hi[1] || oz < lo[2] || oz >= hi[2] {
			continue
		}
		c := &Context{w: w, from: s.from, X: ox, Y: oy, Z: oz, Block: w.At(x, y, z), claiming: true}
		if s.plain[i] != nil && s.plain[i].Plain(c) || p.Claims(c) {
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
