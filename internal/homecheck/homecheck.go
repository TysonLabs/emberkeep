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
	// Home is the middle of its hearth, whose own light is no light they made.
	Home [2]float64
	// Across is how far from Home the land may go, in blocks.
	Across int
}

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
}

// Seat is a chair for a giant.
type Seat struct {
	Spot     // the middle of its top, on it
	High int // how far that is over the ground before it
	Back bool
	Foot Cell // the ground before it, where a boot stands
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

const (
	tileSide = 16
	// deep is how far under the land's own ground is looked for a room, and
	// high how far over it, in blocks.
	deep, high = 40, 120
	// nearTiles is how many tiles each way from the keeper are looked at every
	// round, and farTiles how many of the others.
	nearTiles, farTiles = 1, 6

	roomMost   = 12000 // cells of one room: a larger one has passed by then
	roomRoof   = 48    // a roof higher than this is the sky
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
	seatFlat          = 52 // of the 64 blocks of its top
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
	only   bool // only round one place

	todo  []func(budget *int) bool // each says whether it is done
	round []int                    // the tiles of this round
	seen  map[Cell]bool            // cells of the rooms of this round
	rooms []roomAt                 // those found in this round, and their tiles

	found  Found
	rounds int
	at     Cell
}

type roomAt struct {
	tile int
	room Room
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
			t.mine = t.mine || l.Mine(x+d[0], z+d[1])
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
		for i := -nearTiles; i <= nearTiles; i++ {
			for j := -nearTiles; j <= nearTiles; j++ {
				if t := k.tileAt(at[0]+i*tileSide, at[2]+j*tileSide); t >= 0 && k.tiles[t].mine {
					k.round = append(k.round, t)
				}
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
	k.seen, k.rooms = map[Cell]bool{}, nil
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
		return !wild(b) || y > k.land.Ground(x, z)
	}
}

func (k *Look) home(x, z int) bool {
	return math.Hypot(float64(x)+0.5-k.land.Home[0], float64(z)+0.5-k.land.Home[1]) < hearthGlow
}
