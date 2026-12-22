package keep

import (
	"fmt"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Keep's secrets (part K8, docs/keep.md "Secrets"): hidden rooms behind
// doors that a keeper opens by pushing a cracked wall, pulling a lever or
// unlocking with a key; the levers; and the keys, with where each is found.
//
// The plan lays every door closed and every lever up. Which doors are open
// is the server's to keep, per world, by the secrets' ids, never by block
// positions: an id names the same secret when the generator or the plan
// moves it, so a Keep made again opens the same doors again.

// Secrets are the plan's secrets.
type Secrets struct {
	// XP is what finding a hidden room gives a keeper, once for each room.
	XP     int     `json:"xp"`
	Rooms  []Room  `json:"rooms"`
	Levers []Lever `json:"levers,omitempty"`
	Keys   []Key   `json:"keys,omitempty"`
}

// The ways a room's door opens.
const (
	OpenPush  = "push"  // a wall of cracked stone: Tab at it pushes it open, for good
	OpenLever = "lever" // a false wall: its levers open and close it
	OpenKey   = "key"   // iron bars with a gold lock: a keeper with the key opens it, for good
)

// The ways a room is dressed inside.
const (
	DressTreasure = "treasure" // chests and barrels
	DressBooks    = "books"    // walls of books and a chest
	DressShrine   = "shrine"   // a pale pedestal of embers between blue banners
	DressGarden   = "garden"   // ivy on the walls, grass and a bush of leaves
)

var dresses = map[string]bool{DressTreasure: true, DressBooks: true, DressShrine: true, DressGarden: true}

// Kinds of place a key is found (KeySource). Part K10 adds others (a chest,
// a creature's drop) by the key's id.
const SourceRest = "rest" // a stone rest with the key on it, in the open

// Room is a hidden room behind a door in a face of the Keep. At is the
// middle of the door on the face, Facing the way the door looks out; a
// passage Pass blocks long runs back from the door to the room, which is
// Width across and Deep back, Height high inside, all from Base.
type Room struct {
	ID     string `json:"id"`   // saved: never change or reuse one
	Name   string `json:"name"` // shown: "the Herbalist's Nook"
	At     [2]int `json:"at"`
	Facing string `json:"facing"`
	Base   int    `json:"base,omitempty"`
	Pass   int    `json:"pass,omitempty"`
	Width  int    `json:"width"`
	Deep   int    `json:"deep"`
	Height int    `json:"height"`
	Opens  string `json:"opens"`         // push, lever or key
	Key    string `json:"key,omitempty"` // with key: the key's id
	// Mist is a tell: a draught of mist breathes out of the door's
	// cracks while it is closed (drawn by the game).
	Mist  bool   `json:"mist,omitempty"`
	Dress string `json:"dress"`
}

// Lever is a lever on the floor against a wall, its handle up while its
// room's door is closed. A banner may hang over it, its hem just over the
// handle: the tell.
type Lever struct {
	ID     string `json:"id"`
	Room   string `json:"room"` // the room whose door it opens and closes
	At     [2]int `json:"at"`
	Facing string `json:"facing"` // the way out from the wall behind it
	Base   int    `json:"base,omitempty"`
	Banner bool   `json:"banner,omitempty"`
}

// Key is a key that opens the doors of the rooms that name it. A key is
// each keeper's own: each takes their own from its rest, and keeps it.
type Key struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"` // shown: "the Gardener's Key"
	Sources []KeySource `json:"sources"`
}

// KeySource is a place a key is found.
type KeySource struct {
	Kind string `json:"kind"` // rest
	At   [2]int `json:"at"`
	Base int    `json:"base,omitempty"`
}

// The sizes of the secrets, in blocks.
const (
	DoorWide  = 3 // a room's door: as wide as a keeper's stair
	DoorTall  = 5 // and two blocks over a keeper's head
	roomLeast = 5 // the narrowest room inside, and the least high
	roomMost  = 24
	passMost  = 16
	bannerOn  = 8 // a lever's banner: its rod this high over the lever's foot
	// MaxSecrets is the most rooms, levers or keys a plan may have, each:
	// the wire and the save take no more.
	MaxSecrets = 64
	// MaxSecretID is the longest a secret's id may be.
	MaxSecretID = 32
	maxName     = 48
)

// SecretIDOK says whether id is a secret's id: 1 to MaxSecretID of a to z,
// 0 to 9 and _, starting with a letter. The wire and the save check the
// same.
func SecretIDOK(id string) bool {
	if len(id) == 0 || len(id) > MaxSecretID || id[0] < 'a' || id[0] > 'z' {
		return false
	}
	for _, c := range []byte(id) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

// room's box: the columns along the face u (across, from the door's middle)
// and d (out of the face, d = 0 the door's own layer), inside.
func (r Room) across() (lo, hi int) { return -r.Width / 2, r.Width - r.Width/2 }

// back gives the room's inside from d0 (the nearest the door) back to d1,
// both included: d1 < d0 < 0.
func (r Room) back() (d0, d1 int) { return -r.Pass - 1, -r.Pass - r.Deep }

// DoorCell is one block of a closed door: where it is, from the Keep's
// middle and the Crag's top, and the block it is while closed.
type DoorCell struct {
	X, Y, Z int
	Block   world.BlockID
}

// DoorCells gives the blocks of a room's door while it is closed. Open,
// each is air.
func (r Room) DoorCells() []DoorCell {
	var out []DoorCell
	lock := r.Opens == OpenKey
	bars := world.IronBars
	if r.Facing == "east" || r.Facing == "west" {
		bars = world.IronBarsZ
	}
	for u := -DoorWide / 2; u < DoorWide-DoorWide/2; u++ {
		x, z := place(r.At, r.Facing, u, 0)
		for y := 0; y < DoorTall; y++ {
			b := world.KeepStone
			switch r.Opens {
			case OpenPush:
				b = world.CrackedStone
			case OpenKey:
				b = bars
				if u == 0 && y == 1 && lock {
					b = world.GoldLock
				}
			}
			out = append(out, DoorCell{X: x, Y: r.Base + y, Z: z, Block: b})
		}
	}
	return out
}

// Inside gives the room's inside as a box from the Keep's middle and the
// Crag's top: x0, y0, z0 up to x1, y1, z1, not included. A keeper whose
// feet are in it has found the room.
func (r Room) Inside() (x0, y0, z0, x1, y1, z1 int) {
	lo, hi := r.across()
	d0, d1 := r.back()
	ax, az := place(r.At, r.Facing, lo, d0)
	bx, bz := place(r.At, r.Facing, hi-1, d1)
	return min(ax, bx), r.Base, min(az, bz), max(ax, bx) + 1, r.Base + r.Height, max(az, bz) + 1
}

// Front gives the column in front of the door, where a keeper stands to
// open it, from the Keep's middle.
func (r Room) Front() (x, z int) { return place(r.At, r.Facing, 0, 1) }

// secretSpans lays the secrets: each room, its passage and its door,
// closed; each lever, up, under its banner; and each key's rest.
func (p *Plan) secretSpans(out emit) {
	s := p.Secrets
	if s == nil {
		return
	}
	for _, r := range s.Rooms {
		r.spans(lift(out, r.Base))
	}
	for _, l := range s.Levers {
		l.spans(lift(out, l.Base))
	}
	for _, k := range s.Keys {
		for _, src := range k.Sources {
			if src.Kind == SourceRest {
				out(src.At[0], src.At[1], src.Base, src.Base+1, world.KeepStonePale)
				out(src.At[0], src.At[1], src.Base+1, src.Base+2, world.GoldKey)
			}
		}
	}
}

// spans lays a room at its base: a shell of mossy stone round it, its
// floor of flagstones, the air inside, lanterns under its ceiling, its
// dressing, the passage to the door and the door, closed.
func (r Room) spans(out emit) {
	lo, hi := r.across()
	d0, d1 := r.back()
	at := func(u, d int) (int, int) { return place(r.At, r.Facing, u, d) }
	// The shell, then the inside.
	for u := lo - 1; u <= hi; u++ {
		for d := d1 - 1; d <= d0+1; d++ {
			if d == d0+1 && r.Pass == 0 {
				continue // the door's own layer is the face, laid below
			}
			x, z := at(u, d)
			out(x, z, -1, r.Height+1, world.MossStone)
		}
	}
	for u := lo; u < hi; u++ {
		for d := d1; d <= d0; d++ {
			x, z := at(u, d)
			out(x, z, -1, 0, world.Flagstone)
			out(x, z, 0, r.Height, world.Air)
		}
	}
	// The passage, its walls of mossy stone, from the room to the door.
	for d := -r.Pass; d <= 0; d++ {
		for u := -DoorWide/2 - 1; u <= DoorWide-DoorWide/2; u++ {
			x, z := at(u, d)
			if u < -DoorWide/2 || u >= DoorWide-DoorWide/2 {
				if d < 0 {
					out(x, z, -1, DoorTall+1, world.MossStone)
				}
				continue
			}
			out(x, z, -1, 0, world.Flagstone)
			out(x, z, 0, DoorTall, world.Air)
			if d < 0 {
				out(x, z, DoorTall, DoorTall+1, world.MossStone)
			}
		}
	}
	// Lanterns in the back corners, under the ceiling.
	for _, u := range []int{lo, hi - 1} {
		x, z := at(u, d1)
		out(x, z, r.Height-1, r.Height, world.Lantern)
	}
	r.dress(out, at, lo, hi, d0, d1)
	for _, c := range r.DoorCells() {
		out(c.X, c.Z, c.Y-r.Base, c.Y-r.Base+1, c.Block)
	}
}

// dress lays what is in a room against its back wall.
func (r Room) dress(out emit, at func(u, d int) (int, int), lo, hi, d0, d1 int) {
	mid := (lo + hi) / 2
	switch r.Dress {
	case DressTreasure:
		for u := mid - 1; u <= mid; u++ {
			x, z := at(u, d1)
			out(x, z, 0, 1, world.Chest)
		}
		for _, u := range []int{lo, hi - 1} {
			x, z := at(u, d1)
			out(x, z, 0, 2, world.Barrel)
			x, z = at(u, d1+1)
			out(x, z, 0, 1, world.Crate)
		}
	case DressBooks:
		for u := lo; u < hi; u++ {
			x, z := at(u, d1)
			if u == mid {
				out(x, z, 0, 1, world.Chest)
				continue
			}
			out(x, z, 0, r.Height-1, world.Bookshelf)
		}
	case DressShrine:
		x, z := at(mid, d1+1)
		out(x, z, 0, 2, world.KeepStonePale)
		out(x, z, 2, 3, world.Embers)
		for _, u := range []int{mid - 2, mid + 2} {
			if u < lo || u >= hi {
				continue
			}
			x, z := at(u, d1)
			out(x, z, 1, r.Height-1, world.BannerBlue)
		}
	case DressGarden:
		for u := lo; u < hi; u++ {
			for d := d1; d <= d0; d++ {
				x, z := at(u, d)
				out(x, z, -1, 0, world.Grass)
			}
			x, z := at(u, d1-1)
			out(x, z, 0, r.Height, world.Ivy)
		}
		x, z := at(mid, d1)
		out(x, z, 0, 2, world.Leaves)
		out(x, z, 2, 3, world.Chest)
	}
}

// spans lays a lever at its foot, up, with its banner over it.
func (l Lever) spans(out emit) {
	out(l.At[0], l.At[1], 0, 1, world.Lever)
	if l.Banner {
		Hanging{At: l.At, Facing: l.Facing, Top: bannerOn, Length: bannerOn - 1, Width: 3}.spans(out)
	}
}

// Cell gives a lever's cell from the Keep's middle and the Crag's top.
func (l Lever) Cell() (x, y, z int) { return l.At[0], l.Base, l.At[1] }

// checkSecrets checks the secrets (part K8): ids that are ids and used
// once among the rooms, levers and keys; names; sizes; every lever's room
// opening by levers and every lever room with a lever; every key room's key
// a key with a place it is found, and every key opening a room; rooms
// inside the Crag and apart from each other.
func (p *Plan) checkSecrets(bad badFunc, size sizeFunc, position positionFunc, height heightFunc) {
	s := p.Secrets
	if s == nil {
		return
	}
	size("secrets", "xp", s.XP, 0)
	if len(s.Rooms) > MaxSecrets || len(s.Levers) > MaxSecrets || len(s.Keys) > MaxSecrets {
		bad("secrets", "more than %d rooms, levers or keys", MaxSecrets)
	}
	ids := map[string]string{}
	id := func(at, v string) {
		switch {
		case !SecretIDOK(v):
			bad(at, "id %q is not 1 to %d of a-z, 0-9 and _, starting with a letter", v, MaxSecretID)
		case ids[v] != "":
			bad(at, "the id %q is %s's too", v, ids[v])
		default:
			ids[v] = at
		}
	}
	name := func(at, v string) {
		if v == "" || len(v) > maxName {
			bad(at, "name %q is not 1 to %d bytes", v, maxName)
		}
	}
	keys := map[string]bool{}
	for i, k := range s.Keys {
		at := fmt.Sprintf("secrets.keys[%d]", i)
		id(at, k.ID)
		name(at, k.Name)
		keys[k.ID] = true
		if len(k.Sources) == 0 || len(k.Sources) > MaxSecrets {
			bad(at, "%d sources: a key is found in 1 to %d places", len(k.Sources), MaxSecrets)
		}
		for j, src := range k.Sources {
			sat := fmt.Sprintf("%s.sources[%d]", at, j)
			if src.Kind != SourceRest {
				bad(sat, "kind %q is not rest", src.Kind)
			}
			position(sat+".at", src.At)
			height(sat, "base", src.Base)
			if !p.onCrag(src.At[0], src.At[1]) {
				bad(sat, "at %v is not on the Crag", src.At)
			}
		}
	}
	rooms := map[string]Room{}
	used := map[string]bool{}
	for i, r := range s.Rooms {
		at := fmt.Sprintf("secrets.rooms[%d]", i)
		id(at, r.ID)
		name(at, r.Name)
		rooms[r.ID] = r
		position(at+".at", r.At)
		facingOK := facings[r.Facing]
		if !facingOK {
			bad(at, "facing %q is not north, south, east or west", r.Facing)
		}
		height(at, "base", r.Base)
		if r.Pass < 0 || r.Pass > passMost {
			bad(at, "pass %d is not from 0 to %d", r.Pass, passMost)
		}
		sizesOK := true
		for _, v := range []struct {
			name string
			v    int
		}{{"width", r.Width}, {"deep", r.Deep}, {"height", r.Height}} {
			if v.v < roomLeast || v.v > roomMost {
				bad(at, "%s %d is not from %d to %d", v.name, v.v, roomLeast, roomMost)
				sizesOK = false
			}
		}
		if !dresses[r.Dress] {
			bad(at, "dress %q is not treasure, books, shrine or garden", r.Dress)
		}
		switch r.Opens {
		case OpenPush, OpenLever:
			if r.Key != "" {
				bad(at, "a door that opens by %s has no key", r.Opens)
			}
		case OpenKey:
			if !keys[r.Key] {
				bad(at, "key %q is not one of the keys", r.Key)
			}
			used[r.Key] = true
		default:
			bad(at, "opens %q is not push, lever or key", r.Opens)
		}
		if !facingOK || !sizesOK {
			continue
		}
		var off [2]int
		offCrag := false
		r.spans(func(x, z, _, _ int, b world.BlockID) {
			if !offCrag && b != world.Air && !p.onCrag(x, z) {
				off = [2]int{x, z}
				offCrag = true
			}
		})
		if offCrag {
			bad(at, "a block at %v is not inside the Crag (radius %d)", off, p.Crag.Radius)
		}
		if fx, fz := r.Front(); !p.onCrag(fx, fz) {
			bad(at, "its door opens off the Crag at %d, %d", fx, fz)
		}
		if p.Base()+r.Base+r.Height+1 >= Heartfire {
			bad(at, "it reaches block %d, the Heartfire's", Heartfire)
		}
	}
	// No two rooms share a block, shell and passage included.
	for i, a := range s.Rooms {
		for _, b := range s.Rooms[i+1:] {
			if roomsMeet(a, b) {
				bad(fmt.Sprintf("secrets.rooms[%d]", i), "%q and %q meet", a.ID, b.ID)
			}
		}
	}
	for i, k := range s.Keys {
		if !used[k.ID] {
			bad(fmt.Sprintf("secrets.keys[%d]", i), "key %q opens no room", k.ID)
		}
	}
	levered := map[string]bool{}
	for i, l := range s.Levers {
		at := fmt.Sprintf("secrets.levers[%d]", i)
		id(at, l.ID)
		position(at+".at", l.At)
		height(at, "base", l.Base)
		if !facings[l.Facing] {
			bad(at, "facing %q is not north, south, east or west", l.Facing)
		}
		r, ok := rooms[l.Room]
		switch {
		case !ok:
			bad(at, "room %q is not one of the rooms", l.Room)
		case r.Opens != OpenLever:
			bad(at, "room %q opens by %s, not by a lever", l.Room, r.Opens)
		}
		levered[l.Room] = true
		if !p.onCrag(l.At[0], l.At[1]) {
			bad(at, "at %v is not on the Crag", l.At)
		}
	}
	for i, r := range s.Rooms {
		if r.Opens == OpenLever && !levered[r.ID] {
			bad(fmt.Sprintf("secrets.rooms[%d]", i), "room %q opens by a lever and has none", r.ID)
		}
	}
}

// onCrag says whether the column x, z (from the Keep's middle) is on the
// Crag's top: inside its radius.
func (p *Plan) onCrag(x, z int) bool {
	return within(2*x+1, 2*z+1, 2*p.Crag.Radius)
}

// roomsMeet says whether two rooms' boxes, shells and doors included,
// share a column at heights they both reach.
func roomsMeet(a, b Room) bool {
	ax0, ay0, az0, ax1, ay1, az1 := a.outer()
	bx0, by0, bz0, bx1, by1, bz1 := b.outer()
	return ax0 < bx1 && bx0 < ax1 && ay0 < by1 && by0 < ay1 && az0 < bz1 && bz0 < az1
}

// outer is the box round a room's shell, its passage and its door.
func (r Room) outer() (x0, y0, z0, x1, y1, z1 int) {
	x0, y0, z0, x1, y1, z1 = r.Inside()
	fx, fz := place(r.At, r.Facing, 0, 0)
	x0, z0 = min(x0, fx-DoorWide), min(z0, fz-DoorWide)
	x1, z1 = max(x1, fx+DoorWide+1), max(z1, fz+DoorWide+1)
	return x0 - 1, y0 - 1, z0 - 1, x1 + 1, y1 + 1, z1 + 1
}
