package dungeon

import (
	"math"
	"math/rand/v2"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// A run's blocks (#324): the rooms of a dungeon in a row along +Z, each a
// floor, four walls and, by the look, a roof, joined by doorways that are
// shut with planks while the room's foes are out. Everything is made of
// the built-in blocks. What is not a block (glass panes, lanterns,
// glowing mushrooms, flowers and chests) is a Prop, which the server
// sends and the game draws.

// Where the rooms are, in blocks. Each run has a world of its own, so
// every run puts its rooms at the same place.
const (
	MidX     = 160 // the middle of every room across x; doorways are on it
	NearZ    = 160 // the near wall of the first room
	Floor    = 16  // the height feet stand at: the floor's top is the block below
	WallTall = 7   // walls stand this many blocks above the floor
	DoorWide = 3   // a doorway, across x, centred on MidX
	DoorTall = 4
	// ArenaBack is how far in from the end boss's arena's far wall it
	// stands rooted (#325).
	ArenaBack = 6
)

// PropKind is a kind of prop. Its number is sent (proto.Prop): add new
// kinds at the end.
type PropKind int

const (
	_ PropKind = iota
	// Pane is a glass pane. A hit breaks it (state 1): Glass.
	Pane
	// Lantern is a lantern on a wall. A hit lights it (state 1): Lights.
	Lantern
	// Glowcap is a glowing mushroom, to see by in the dim.
	Glowcap
	// Chest is a chest. A keeper who walks up to it when its room is
	// beaten opens it (state 1).
	Chest
	// Flower is a flower in a bed.
	Flower
	// Tree is a small blossom tree of the garden (#325).
	Tree
	// PropKinds is one more than the last kind.
	PropKinds
)

// Prop is something in a run that is not a block or an enemy.
type Prop struct {
	Kind PropKind
	Pos  [3]float64 // its foot, in blocks
	Yaw  float64    // the way it faces, in radians, as a player's
	Room int        // the room it is in, from 0, in the run's order
}

// Place is a room as one run lays it.
type Place struct {
	Room Room // as in the file
	// Lo and Hi are the inside of its walls, across x and z: [Lo, Hi).
	Lo, Hi [2]float64
	// Entry is where a keeper comes in: just inside its near wall, facing
	// +Z. A keeper who gets up after going down gets up here.
	Entry [3]float64
	// Spots are where its foes appear, one for each foe in the order of
	// Room.Foes, each count in turn.
	Spots [][3]float64
	// Door are the blocks that shut the doorway at its far end, and DoorAt
	// that doorway's middle at the floor. The last room has none.
	Door   [][3]int
	DoorAt [3]float64
	// Grows are where the end boss's seedlings rise, in its arena (#325);
	// none in any other room.
	Grows [][3]float64
}

// Inside says whether a point is inside the room's walls, across the
// ground, at least in blocks from them.
func (p Place) Inside(pos [3]float64, in float64) bool {
	return pos[0] >= p.Lo[0]+in && pos[0] <= p.Hi[0]-in && pos[2] >= p.Lo[1]+in && pos[2] <= p.Hi[1]-in
}

// Keep gives the nearest point to pos at least in blocks inside the walls,
// across the ground.
func (p Place) Keep(pos [3]float64, in float64) [3]float64 {
	pos[0] = max(p.Lo[0]+in, min(p.Hi[0]-in, pos[0]))
	pos[2] = max(p.Lo[1]+in, min(p.Hi[1]-in, pos[2]))
	return pos
}

// Layout is one run's dungeon: its blocks, its rooms in this run's order,
// its props, and the water of a flood.
type Layout struct {
	World    *world.World
	Start    [3]float64
	StartYaw float64
	Rooms    []Place
	Props    []Prop
	// Water are the water blocks that go down in a flood: they become
	// dirt.
	Water [][3]int
}

// DoorBlock is what shuts a doorway; it becomes air when the door opens.
const DoorBlock = world.Planks

// Build lays a dungeon out for one run. The same seed gives the same
// layout; another seed may change the order of the middle rooms without
// a chest (Shuffle), where each foe appears, and where the water, roots,
// panes, lanterns, mushrooms and flowers are.
func Build(d *Dungeon, seed uint64) *Layout {
	r := rand.New(rand.NewPCG(seed, 0x9e3779b97f4a7c15))
	order := make([]int, len(d.Rooms))
	for i := range order {
		order[i] = i
	}
	if d.Shuffle {
		var middle []int
		for i := 1; i < len(order)-1; i++ {
			if !d.Rooms[i].Chest {
				middle = append(middle, i)
			}
		}
		moved := append([]int(nil), middle...)
		r.Shuffle(len(moved), func(i, j int) { moved[i], moved[j] = moved[j], moved[i] })
		for k, at := range middle {
			order[at] = moved[k]
		}
	}
	b := &builder{w: new(world.World), r: r, look: d.Look, lay: &Layout{StartYaw: math.Pi / 2}}
	z := NearZ
	for k, i := range order {
		room := d.Rooms[i]
		lo := MidX - room.Width/2
		p := Place{
			Room:  room,
			Lo:    [2]float64{float64(lo), float64(z)},
			Hi:    [2]float64{float64(lo + room.Width), float64(z + room.Depth)},
			Entry: [3]float64{MidX + 0.5, Floor, float64(z) + 1.5},
		}
		if k < len(order)-1 {
			p.DoorAt = [3]float64{MidX + 0.5, Floor, float64(z+room.Depth) + 0.5}
			for x := MidX - 1; x < MidX-1+DoorWide; x++ {
				for y := Floor; y < Floor+DoorTall; y++ {
					p.Door = append(p.Door, [3]int{x, y, z + room.Depth})
				}
			}
		}
		b.lay.Rooms = append(b.lay.Rooms, p)
		z += room.Depth + 1 // the far wall is the next room's near wall
	}
	for k := range b.lay.Rooms {
		b.shell(k)
	}
	for k := range b.lay.Rooms {
		b.dress(k)
		b.spots(k)
	}
	// The doorways last, so no wall or root is left in one.
	for _, p := range b.lay.Rooms {
		for _, c := range p.Door {
			b.w.Set(c[0], c[1], c[2], DoorBlock)
		}
	}
	b.lay.World, b.lay.Start = b.w, b.lay.Rooms[0].Entry
	return b.lay
}

// builder is a layout being made.
type builder struct {
	w    *world.World
	r    *rand.Rand
	look string
	lay  *Layout
}

func (b *builder) chance(p float64) bool { return b.r.Float64() < p }

// box gives a room's inside as block bounds: x from x0 to x1-1, z from z0
// to z1-1.
func (b *builder) box(k int) (x0, x1, z0, z1 int) {
	p := b.lay.Rooms[k]
	return int(p.Lo[0]), int(p.Hi[0]), int(p.Lo[1]), int(p.Hi[1])
}

// doorway says whether a column is in front of or behind a doorway, where
// nothing is put in the way.
func doorway(x int) bool { return x >= MidX-2 && x <= MidX+2 }

// shell lays a room's floor, walls and roof.
func (b *builder) shell(k int) {
	x0, x1, z0, z1 := b.box(k)
	for x := x0 - 1; x <= x1; x++ {
		for z := z0 - 1; z <= z1; z++ {
			wall := x == x0-1 || x == x1 || z == z0-1 || z == z1
			for y := Floor - 4; y < Floor-1; y++ {
				b.w.Set(x, y, z, world.Stone)
			}
			b.w.Set(x, Floor-1, z, b.ground(x, z, wall))
			if wall {
				for y := Floor; y < Floor+WallTall; y++ {
					b.w.Set(x, y, z, b.wall(x, y, z, x == x0-1 || x == x1))
				}
			}
		}
	}
	switch b.look {
	case Cellar:
		// Old beams across the top, half grown over with leaves: the sky
		// shows through.
		for z := z0 - 1; z <= z1; z++ {
			for x := x0 - 1; x <= x1; x++ {
				switch {
				case (z-z0)%3 == 0:
					b.w.Set(x, Floor+WallTall, z, world.Log)
				case b.chance(0.35):
					b.w.Set(x, Floor+WallTall, z, world.Leaves)
				}
			}
		}
	case Glasshouse:
		// The glasshouse's ribs, open to the sun between them.
		for z := z0; z < z1; z += 4 {
			for x := x0 - 1; x <= x1; x++ {
				b.w.Set(x, Floor+WallTall, z, world.Log)
			}
		}
	case Garden:
		// Open to the sky: nothing overhead.
	case Hollow:
		// Earth overhead, with roots hanging under it.
		for z := z0 - 1; z <= z1; z++ {
			for x := x0 - 1; x <= x1; x++ {
				b.w.Set(x, Floor+WallTall, z, world.Dirt)
				if (z-z0)%4 == 2 && x >= x0 && x < x1 {
					b.w.Set(x, Floor+WallTall-1, z, world.Log)
				}
			}
		}
	}
}

// ground gives a floor block.
func (b *builder) ground(x, z int, wall bool) world.BlockID {
	if wall {
		return world.Stone
	}
	switch b.look {
	case Cellar:
		switch v := b.r.Float64(); {
		case v < 0.12:
			return world.Grass
		case v < 0.42:
			return world.Dirt
		}
		return world.Stone
	case Glasshouse:
		if x >= MidX-1 && x <= MidX+1 {
			return world.Planks // the path down the middle
		}
		return world.Grass
	case Garden:
		if x >= MidX-1 && x <= MidX+1 && b.chance(0.8) {
			return world.Sand // a sandy path down the middle
		}
		if b.chance(0.08) {
			return world.Dirt // a bare patch
		}
		return world.Grass
	}
	if b.chance(0.35) {
		return world.Grass
	}
	return world.Dirt
}

// wall gives a wall block. side is a wall along z, at the room's left or
// right.
func (b *builder) wall(x, y, z int, side bool) world.BlockID {
	top := y == Floor+WallTall-1
	along := z
	if !side {
		along = x
	}
	switch b.look {
	case Cellar:
		switch {
		case along%7 == 0:
			return world.Log // a root down through the old stone
		case top && b.chance(0.5):
			return world.Leaves
		case b.chance(0.25):
			return world.Brick
		}
		return world.Stone
	case Glasshouse:
		switch {
		case y < Floor+2:
			return world.Brick
		case along%4 == 0:
			return world.Log // a post
		case b.chance(0.4):
			return world.Leaves // vines
		}
		return world.Planks
	}
	if b.look == Garden {
		// Hedges with an old post now and then, lower than the other
		// looks' walls at their top: the sky is open.
		switch {
		case along%6 == 0:
			return world.Log
		case y == Floor:
			return world.Brick // the hedge's low wall
		}
		return world.Leaves
	}
	if along%4 == 1 {
		return world.Log
	}
	return world.Dirt
}

// dress puts what makes a room its look: water, roots, panes, lanterns,
// mushrooms, flowers and the chest.
func (b *builder) dress(k int) {
	x0, x1, z0, z1 := b.box(k)
	p := b.lay.Rooms[k]
	prop := func(kind PropKind, x, y, z, yaw float64) {
		b.lay.Props = append(b.lay.Props, Prop{Kind: kind, Pos: [3]float64{x, y, z}, Yaw: yaw, Room: k})
	}
	flowers := func(n int) {
		for range n {
			x, z := x0+1+b.r.IntN(x1-x0-2), z0+2+b.r.IntN(z1-z0-4)
			if b.w.At(x, Floor-1, z) == world.Grass && !doorway(x) {
				prop(Flower, float64(x)+0.5, Floor, float64(z)+0.5, b.r.Float64()*2*math.Pi)
			}
		}
	}
	switch b.look {
	case Cellar:
		// Shallow water along a wall or two.
		for range 2 {
			wide, long := 3+b.r.IntN(3), 3+b.r.IntN(4)
			x := x0
			if b.chance(0.5) {
				x = x1 - wide
			}
			z := z0 + 2 + b.r.IntN(max(1, z1-z0-4-long))
			for dx := 0; dx < wide; dx++ {
				for dz := 0; dz < long && z+dz < z1-1; dz++ {
					if b.w.At(x+dx, Floor-1, z+dz) == world.Water {
						continue
					}
					b.w.Set(x+dx, Floor-2, z+dz, world.Dirt)
					b.w.Set(x+dx, Floor-1, z+dz, world.Water)
					b.lay.Water = append(b.lay.Water, [3]int{x + dx, Floor - 1, z + dz})
				}
			}
		}
		// Roots out of the walls above head height, leafy at the tip.
		for range 3 {
			z := z0 + 2 + b.r.IntN(z1-z0-4)
			long := 2 + b.r.IntN(3)
			y := Floor + 5
			right := b.chance(0.5)
			for i := range long {
				x, tip := x0+i, x0+long
				if right {
					x, tip = x1-1-i, x1-1-long
				}
				b.w.Set(x, y, z, world.Log)
				if i == long-1 {
					b.w.Set(tip, y, z, world.Leaves)
					b.w.Set(x, y-1, z, world.Leaves)
				}
			}
		}
		flowers(4)
	case Glasshouse:
		// A pane between each two posts of the side walls, and cold
		// frames in the beds where the fighting is.
		for z := z0 + 2; z+2 < z1; z += 4 {
			prop(Pane, float64(x0)+0.15, Floor, float64(z), 0)
			prop(Pane, float64(x1)-0.15, Floor, float64(z), math.Pi)
		}
		for range 2 {
			x := float64(x0+2+b.r.IntN(max(1, MidX-3-x0-2))) + 0.5
			if b.chance(0.5) {
				x = float64(MidX+3+b.r.IntN(max(1, x1-2-MidX-3))) + 0.5
			}
			z := float64(z0+3+b.r.IntN(max(1, z1-z0-6))) + 0.5
			prop(Pane, x, Floor, z, math.Pi/2)
		}
		flowers((x1 - x0) * (z1 - z0) / 10)
	case Hollow:
		// Lanterns on the side walls, unlit, and glowing mushrooms in
		// clusters along the walls, so the dim is never dark.
		for _, f := range [2]float64{1.0 / 3, 2.0 / 3} {
			z := math.Floor(float64(z0)+float64(z1-z0)*f) + 0.5
			prop(Lantern, float64(x0)+0.3, Floor+3, z, 0)
			prop(Lantern, float64(x1)-0.3, Floor+3, z, math.Pi)
		}
		for range 4 {
			x := x0
			if b.chance(0.5) {
				x = x1 - 1
			}
			z := z0 + 1 + b.r.IntN(z1-z0-2)
			for range 2 + b.r.IntN(2) {
				dz := b.r.Float64()*2 - 1
				dx := b.r.Float64() * 0.8
				if x == x1-1 {
					dx = -dx
				}
				prop(Glowcap, float64(x)+0.5+dx, Floor, float64(z)+0.5+dz, b.r.Float64()*2*math.Pi)
			}
		}
		flowers(2)
	case Garden:
		// Blossom trees in the corners, and flowers everywhere.
		for _, c := range [4][2]float64{{float64(x0) + 1.5, float64(z0) + 2.5}, {float64(x1) - 1.5, float64(z0) + 2.5}, {float64(x0) + 1.5, float64(z1) - 1.5}, {float64(x1) - 1.5, float64(z1) - 1.5}} {
			prop(Tree, c[0], Floor, c[1], b.r.Float64()*2*math.Pi)
		}
		flowers((x1 - x0) * (z1 - z0) / 6)
	}
	if p.Room.Chest {
		x := float64(MidX) + 0.5
		if p.Door != nil {
			x = float64(x0) + 2.5 // beside the way on, not in it
		}
		prop(Chest, x, Floor, float64(z1)-2.5, -math.Pi/2)
	}
}

// spots picks where a room's foes appear: in its far part, apart from
// each other. The end boss stands rooted in the middle of its arena's far
// half, and its seedlings rise round the middle (#325).
func (b *builder) spots(k int) {
	p := &b.lay.Rooms[k]
	n := p.Room.Count()
	if len(p.Room.Foes) == 1 && p.Room.Foes[0].Kind == NatureElemental {
		mid := (p.Lo[1] + p.Hi[1]) / 2
		p.Spots = [][3]float64{{MidX + 0.5, Floor, p.Hi[1] - ArenaBack}}
		half := (p.Hi[0] - p.Lo[0]) / 2
		for _, at := range [][2]float64{{-0.6, -0.15}, {0.6, -0.15}, {-0.55, 0.25}, {0.55, 0.25}, {-0.25, -0.3}, {0.25, -0.3}, {-0.8, 0.1}, {0.8, 0.1}} {
			p.Grows = append(p.Grows, [3]float64{MidX + 0.5 + at[0]*half, Floor, mid + at[1]*(p.Hi[1]-p.Lo[1])})
		}
		return
	}
	x0, x1 := p.Lo[0]+2, p.Hi[0]-2
	z0, z1 := p.Lo[1]+(p.Hi[1]-p.Lo[1])*0.45, p.Hi[1]-2
	for len(p.Spots) < n {
		var at [3]float64
		for try := 0; try < 30; try++ {
			at = [3]float64{x0 + b.r.Float64()*(x1-x0), Floor, z0 + b.r.Float64()*(z1-z0)}
			apart := true
			for _, o := range p.Spots {
				if math.Hypot(o[0]-at[0], o[2]-at[2]) < 1.6 {
					apart = false
				}
			}
			if apart {
				break
			}
		}
		p.Spots = append(p.Spots, at)
	}
}
