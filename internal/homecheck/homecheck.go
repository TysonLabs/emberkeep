// Package homecheck looks at what a keeper built on their land for a quest
// (#472): a room with a way in, a light, a bed, a window with flowers by it, and
// a seat for a giant. It asks what is there, and never how it looks. It is
// forgiving: a dirt hut passes as a palace does.
//
// It only reads the world. A Look at a whole land is far too much for one tick
// of the server, so it goes in small pieces: Work does so much of it and no
// more, near the keeper first, and Found is what is known by now. No room is
// searched past roomMost cells, whatever somebody builds.
package homecheck

import (
	"math"
	"slices"

	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Cell is a block's place.
type Cell = [3]int

// Land is a keeper's own land.
type Land struct {
	W *world.World
	// Mine says whether a column is theirs, and Ground gives the height of the
	// land there as it was before anybody built.
	Mine   func(x, z int) bool
	Ground func(x, z int) int
	// Fixed says whether the ground of a column is a road or a hearth, which
	// nobody can change: a bridge is no work of theirs. It may be nil.
	Fixed func(x, z int) bool
	// Home is the middle of its hearth, whose own light is no light they made.
	Home [2]float64
	// Across is how far from Home the land may go, in blocks.
	Across int

	cols *columns
}

// columns are what Mine and Ground said of each column: they are slow to work
// out, and never change.
type columns struct {
	x0, z0, side int
	known        []int16 // 0 not asked yet, 1 not theirs, else 2 and the ground
	fixed        []bool
}

// Kept gives the land with what it says of its columns remembered. Every Look
// at a kept one shares that.
func (l Land) Kept() Land {
	side := 2*l.Across + 4*tileSide
	l.cols = &columns{int(math.Floor(l.Home[0])) - side/2, int(math.Floor(l.Home[1])) - side/2, side, make([]int16, side*side), make([]bool, side*side)}
	return l
}

// at gives whether a column is the keeper's and how high its ground is. new
// says that it had to be worked out.
func (l *Land) at(x, z int) (mine bool, ground int, fresh bool) {
	i, j := x-l.cols.x0, z-l.cols.z0
	if i < 0 || j < 0 || i >= l.cols.side || j >= l.cols.side {
		return false, 0, false
	}
	k := &l.cols.known[j*l.cols.side+i]
	if *k == 0 {
		*k, fresh = 1, true
		if world.InWorld(x, 0, z) && l.Mine(x, z) {
			*k = int16(l.Ground(x, z)) + 2
			l.cols.fixed[j*l.cols.side+i] = l.Fixed != nil && l.Fixed(x, z)
		}
	}
	return *k > 1, int(*k) - 2, fresh
}

func (l *Land) mine(x, z int) bool { is, _, _ := l.at(x, z); return is }

// fixed says whether nobody can change the ground of a column of theirs.
func (l *Land) fixed(x, z int) bool {
	return l.mine(x, z) && l.cols.fixed[(z-l.cols.z0)*l.cols.side+x-l.cols.x0]
}

func (l *Land) ground(x, z int) int { _, g, _ := l.at(x, z); return g }

// Spot is a place with a way it looks: Out is the way out of the door or the
// window, and the way who sits on the seat looks.
type Spot struct {
	At  Cell
	Out [2]int
}

// Room is a place with a roof, walls most of the way round and a way in.
type Room struct {
	// In is a cell of its floor where a keeper can stand.
	In Cell
	// Door is where somebody at the door stands, outside. Fits says that a
	// keeper can walk in there.
	Door Spot
	Fits bool
	// Floor is how many blocks of floor it has, and Lo and Hi its corners.
	Floor  int
	Lo, Hi Cell
	bed    *Cell // a bed that is only blocks
	light  *Cell // a block in it that shines, at any height
	// more are the other parts of a room so large that it was gone over in
	// parts.
	more []span3
}

// span3 is the lowest and the highest cell of a part of a room.
type span3 struct{ lo, hi Cell }

// Seat is a chair for a giant.
type Seat struct {
	Spot     // the middle of its top, on it
	High int // how far that is over the ground before it
	Back bool
	Foot Cell // the ground before it, where a boot stands
	from Cell // the lowest corner of its square
}

// Found is what a Look has found.
type Found struct {
	Room   *Room
	Light  *Cell
	Bed    *Cell // on it
	Window *Spot
	// Flowers is how many there are by the windows of the land.
	Flowers int
	Seat    *Seat
}

// places gives where all of it is.
func (f *Found) places() (out []Cell) {
	if f.Room != nil {
		out = append(out, f.Room.In)
	}
	if f.Window != nil {
		out = append(out, f.Window.At)
	}
	if f.Seat != nil {
		out = append(out, f.Seat.At, f.Seat.from)
	}
	for _, c := range []*Cell{f.Light, f.Bed} {
		if c != nil {
			out = append(out, *c)
		}
	}
	return out
}

const (
	tileSide = 16
	// deep is how far under the land's own ground is looked for a room, and
	// high how far over it, in blocks.
	deep, high = 32, 120
	// nearTiles is how many tiles each way from the keeper are looked at every
	// round, and farTiles how many of the others.
	nearTiles, farTiles = 1, 8

	roomMost   = 40000 // cells gone over at once: a larger room is so many parts
	roomRoof   = 48    // a roof higher than this is one only with walls round the place
	roomBody   = 3     // cells a keeper needs to stand
	rayFar     = 34
	rayAll     = 16
	rayEnough  = 10
	madeEnough = 6
	tileSeeds  = 20
	besideRoom = 8 // a light or a bed this near a room is the room's

	flowersNear = 3
	boxOf       = 3 // flowers in a box of them

	seatSide          = 8
	seatFlat          = 52 // of the 64 blocks of its top, with the arms and the back that stand on it
	seatLeft          = 4  // how wide and how deep the place to sit on is at least, with those on it
	seatLow, seatHigh = 5, 14
	backHigh          = 4
	backFar           = 16

	hearthGlow = 4.0
	// aThing is how many of a block's 512 small cubes make it a wall. A wall
	// one small cube thick has 64.
	aThing = 40
)

// Look is a search of a land that goes on, a little at a time.
type Look struct {
	land   Land
	cat    *fitting.Catalogue
	x0, z0 int // the lowest corner of tile 0, 0
	side   int // tiles each way
	tiles  []tile
	order  []int // the tiles that have land of the keeper's, for the far rounds
	next   int
	all    bool
	only   bool // only round one place

	todo  []func(budget *int) bool // each says whether it is done
	round []int                    // the tiles of this round
	seen  map[Cell]int32           // cells of the rooms of this round, and which flood was there
	joins []int32                  // of each flood, another that came to the same room, or itself
	rooms []roomAt                 // those found in this round, and their tiles

	found  Found
	rounds int
	at     Cell
}

type roomAt struct {
	tile  int
	flood int32
	room  Room
}

// tile is what there is on 16 by 16 columns of the land.
type tile struct {
	mine         bool
	top          [tileSide * tileSide]int16 // the highest wall of each column, -1 for not yet
	lights, beds []Cell
	doors        []Cell
	seeds        []Cell
	windows      []Spot
	flowers      []flower
	rooms        []Room
	seat         *Seat
	count        int // of the flowers that are by a window
	window       *Spot
}

type flower struct {
	lo, hi Cell // the blocks it is in
	n      int
}

// New begins to look at a whole land.
func New(l Land) *Look { return begin(l, Cell{}, 0) }

// Beside begins to look only round one place of it, for what was found there
// before.
func Beside(l Land, at Cell) *Look { return begin(l, at, 2) }

func begin(l Land, at Cell, tiles int) *Look {
	if l.cols == nil {
		l = l.Kept()
	}
	k := &Look{land: l}
	k.cat, _ = fitting.Shipped() // its test reads it
	reach := l.Across
	mid := [2]int{int(math.Floor(l.Home[0])), int(math.Floor(l.Home[1]))}
	if tiles > 0 {
		k.only, k.at, mid, reach = true, at, [2]int{at[0], at[2]}, tiles*tileSide
	}
	k.x0, k.z0 = floorTo(mid[0]-reach), floorTo(mid[1]-reach)
	k.side = max((mid[0]+reach-k.x0)/tileSide, (mid[1]+reach-k.z0)/tileSide) + 1
	k.tiles = make([]tile, k.side*k.side)
	for i := range k.tiles {
		t := &k.tiles[i]
		for c := range t.top {
			t.top[c] = -1
		}
		x, z := k.corner(i)
		for _, d := range [...][2]int{{0, 0}, {15, 0}, {0, 15}, {15, 15}, {8, 8}} {
			t.mine = t.mine || l.mine(x+d[0], z+d[1])
		}
		if t.mine {
			k.order = append(k.order, i)
		}
	}
	return k
}

func floorTo(v int) int { return int(math.Floor(float64(v)/tileSide)) * tileSide }

func (k *Look) corner(i int) (x, z int) {
	return k.x0 + i%k.side*tileSide, k.z0 + i/k.side*tileSide
}

// tileAt gives the tile of a column, or -1.
func (k *Look) tileAt(x, z int) int {
	i, j := floorTo(x-k.x0)/tileSide, floorTo(z-k.z0)/tileSide
	if i < 0 || j < 0 || i >= k.side || j >= k.side {
		return -1
	}
	return j*k.side + i
}

// Rounds is how often it has looked round the keeper: with 0 nothing is known.
func (k *Look) Rounds() int { return k.rounds }

// All says whether the whole land was looked over once: before that, something
// that is not found yet may be there.
func (k *Look) All() bool { return k.all }

// Found gives what is known.
func (k *Look) Found() Found { return k.found }

// Work looks on, for a keeper who stands at a place. budget is about how many
// blocks it may ask for.
func (k *Look) Work(at Cell, budget int) {
	for budget > 0 {
		if len(k.todo) == 0 {
			if k.round != nil {
				k.judge()
				k.rounds++
				k.all = k.all || k.only || k.next >= len(k.order)
				k.round = nil
				return
			}
			k.plan(at)
		}
		if !k.todo[0](&budget) {
			return
		}
		k.todo = k.todo[1:]
	}
}

// plan makes the next round: the tiles round the keeper, and some of the rest.
func (k *Look) plan(at Cell) {
	if k.only {
		k.round = slices.Clone(k.order)
	} else {
		k.at = at
		if k.next == 0 { // the nearest first, the first time over the land
			from := func(i int) int {
				x, z := k.corner(i)
				return max(abs(x+tileSide/2-at[0]), abs(z+tileSide/2-at[2]))
			}
			slices.SortStableFunc(k.order, func(a, b int) int { return from(a) - from(b) })
		}
		// The first time, what is near the keeper is looked at again only
		// every third round: an old house at the far end counts soon too.
		if k.next == 0 || k.next >= len(k.order) || k.rounds%3 == 0 {
			for i := -nearTiles; i <= nearTiles; i++ {
				for j := -nearTiles; j <= nearTiles; j++ {
					if t := k.tileAt(at[0]+i*tileSide, at[2]+j*tileSide); t >= 0 && k.tiles[t].mine {
						k.round = append(k.round, t)
					}
				}
			}
		}
		// What was found is looked at every time: it may be gone.
		for _, c := range k.found.places() {
			if t := k.tileAt(c[0], c[2]); t >= 0 && !slices.Contains(k.round, t) {
				k.round = append(k.round, t)
			}
		}
		for n := 0; n < min(farTiles, len(k.order)); n++ {
			if t := k.order[k.next%len(k.order)]; !slices.Contains(k.round, t) {
				k.round = append(k.round, t)
			}
			k.next++
		}
	}
	if k.round == nil {
		k.round = []int{}
	}
	k.seen, k.joins, k.rooms = map[Cell]int32{}, nil, nil
	for _, i := range k.round {
		k.todo = append(k.todo, k.scan(i))
	}
	if t := k.tileAt(k.at[0], k.at[2]); t >= 0 && k.tiles[t].mine {
		// The room the keeper is in, or it was in.
		for up := range 2 {
			k.todo = append(k.todo, k.flood(t, Cell{k.at[0], k.at[1] + up, k.at[2]}))
		}
	}
	for _, i := range k.round {
		k.todo = append(k.todo, k.roomsOf(i))
	}
	for _, i := range k.round {
		k.todo = append(k.todo, k.seats(i))
	}
	k.todo = append(k.todo, func(*int) bool { return true })
}

// wall says whether a block is one: a whole one, or enough small cubes.
func (k *Look) wall(x, y, z int) bool {
	b := k.land.W.At(x, y, z)
	if !b.Solid() {
		return false
	}
	p := k.land.W.PartAt(x, y, z)
	return p == nil || p.Left() >= aThing
}

// wild says whether a block is of what the land is made of by itself.
func wild(b world.BlockID) bool {
	switch b {
	case world.Grass, world.Dirt, world.Stone, world.Sand, world.EmberOre, world.Log, world.Leaves, world.Water:
		return true
	}
	return false
}

// made says whether a wall is one that a keeper put there: nothing stands
// over the ground by itself but trees, whose trunks are no three logs in a row.
func (k *Look) made(x, y, z int) bool {
	switch b := k.land.W.At(x, y, z); b {
	case world.Leaves, world.Water:
		return false
	case world.Log:
		for a := 0; a <= 2; a += 2 {
			row := 1
			for _, d := range [2]int{1, -1} {
				for n := 1; n <= 2; n++ {
					c := Cell{x, y, z}
					c[a] += d * n
					if k.land.W.At(c[0], c[1], c[2]) != world.Log {
						break
					}
					row++
				}
			}
			if row >= 3 {
				return true
			}
		}
		return false
	default:
		return y > k.land.ground(x, z) || !wild(b) && !k.land.fixed(x, z)
	}
}

// shines says whether a block gives light that is not the land's own.
func (k *Look) shines(c Cell, b world.BlockID) bool {
	return b.Glows() && !k.home(c[0], c[2]) && (b != world.EmberOre || c[1] > k.land.ground(c[0], c[2]))
}

func (k *Look) home(x, z int) bool {
	return math.Hypot(float64(x)+0.5-k.land.Home[0], float64(z)+0.5-k.land.Home[1]) < hearthGlow
}
