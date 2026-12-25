package worldgen

import (
	"fmt"
	"hash/fnv"

	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/homehex"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Keep (docs/keep.md) is stamped into the Heart as the land is made,
// after the Heart's terrain and caverns and before the trees, from the plan the game
// ships (data/keep/keep.json, package keep). Its middle is the Heart's
// middle, and its Crag rises from the land there to the same height in
// every world (keep.Plan.Base). Only the Heart's columns are written, and
// the whole Keep fits in the Heart inside the Rim Road
// (TestTheKeepFitsTheHeart): nobody owns the Heart, so nobody can change
// the Keep's blocks (MayEdit). The Chasm round the Crag reaches to just
// inside the Rim Road, and the Causeway leaves the Rim Road due south of
// the middle, from the land's own height there.

// keepSite is where the Keep stands in this land.
func (l Land) keepSite() keep.Site {
	g := l.Grid()
	cx, cz := g.Centre(hexgrid.Hex{})
	return keep.Site{
		X: int(cx), Z: int(cz),
		Floor:  Lift,
		Inside: func(x, z int) bool { return l.HasKeep() && l.KindAt(x, z) == Heart },
	}
}

// HasKeep reports whether the Keep on its Crag stands in this land, with its
// Chasm, caverns and the Rim Road. In the Home layout it does not, and what
// lists or finds a part of it finds none, but for the hearth, the landing, the
// quest board and the dungeons' arches: those stand in the Home Hex
// (homehex.go), and KeepOrigin names its middle.
func (l Land) HasKeep() bool { return l.Layout == hexgrid.Old }

func (l Land) stampKeep(w *world.World) { keep.MustShipped().Stamp(w, l.keepSite()) }

// KeepHearth gives where the Heart's hearth stands in this land: its
// embers' block, in the Keep's Hearthyard (keep.Plan.HearthAt).
func (l Land) KeepHearth() (x, y, z int, ok bool) {
	if !l.HasKeep() {
		x, y, z = l.homeMiddle()
		return x, y, z, true
	}
	p := keep.MustShipped()
	hx, hy, hz, ok := p.HearthAt()
	if !ok {
		return 0, 0, 0, false
	}
	s := l.keepSite()
	return s.X + hx, p.Base() + hy, s.Z + hz, true
}

// KeepBoard gives where the Hearthyard's quest board stands in this land
// (part K10): the middle of its face, at its feet, in the world's blocks,
// and the way it faces.
func (l Land) KeepBoard() (x, y, z int, facing string, ok bool) {
	if !l.HasKeep() {
		x, y, z = l.homeMiddle()
		b := homehex.Board
		return x + b.At[0], y, z + b.At[1], b.Facing, true
	}
	p := keep.MustShipped()
	b := p.Board
	if b == nil {
		return 0, 0, 0, "", false
	}
	s := l.keepSite()
	return s.X + b.At[0], p.Base() + b.Base, s.Z + b.At[1], b.Facing, true
}

// KeepOrigin gives where the Keep's plan positions start in this land, in
// the world's blocks: the Keep's middle (x and z, the corner of four
// columns) and the Crag's top (y). A plan position (x, y, z) is the
// world's (X+x, Y+y, Z+z), as the wards of part K9 (#443) are placed.
func (l Land) KeepOrigin() (x, y, z int) {
	s := l.keepSite()
	return s.X, keep.MustShipped().Base(), s.Z
}

// keepLanding is how far south of the Heart's hearth, on the paving of
// the way in from the gate, a keeper is put who was in the Heart when the
// Keep was made again (KeepLanding): clear of the hearth and of the
// braziers either side of the way.
const keepLanding = 12

// KeepLanding gives where in the Hearthyard a keeper who stood in the
// Heart is put when the Keep is made again round them (#429): the middle
// of the column keepLanding blocks south of the hearth, on the way in from
// the gate.
func (l Land) KeepLanding() (x, z float64, ok bool) {
	hx, _, hz, ok := l.KeepHearth()
	return float64(hx) + 0.5, float64(hz+keepLanding) + 0.5, ok
}

// KeepArch is a dungeon arch of the Keep's Hearthyard in this land
// (keep.ArchWay): walking into its passage offers its dungeon (#429).
// Its box is in the world's blocks.
type KeepArch struct {
	Name, Dungeon          string
	Sealed                 bool
	X0, Z0, X1, Z1, Y0, Y1 int
}

// KeepArches gives the Keep's dungeon arches in this land.
func (l Land) KeepArches() []KeepArch {
	if !l.HasKeep() {
		return l.homeArches()
	}
	p, s := keep.MustShipped(), l.keepSite()
	var out []KeepArch
	for _, a := range p.ArchWays() {
		out = append(out, KeepArch{
			Name: a.Name, Dungeon: a.Dungeon, Sealed: a.Sealed,
			X0: s.X + a.X0, Z0: s.Z + a.Z0, X1: s.X + a.X1, Z1: s.Z + a.Z1,
			Y0: p.Base() + a.Y0, Y1: p.Base() + a.Y1,
		})
	}
	return out
}

// KeepOutside counts the columns of the Keep's stone that are not in this
// land's Heart: 0 when the whole Keep fits, as the shipped plan does.
func (l Land) KeepOutside() int {
	if !l.HasKeep() {
		return 0
	}
	s := l.keepSite()
	return keep.MustShipped().Outside(func(x, z int) bool { return s.Inside(s.X+x, s.Z+z) })
}

// KeepRev names the Keep this land stamps: the plan's Rev, and which of
// the Keep's columns are the Heart's, since the Keep is stamped only in
// the Heart. A saved world keeps it; when it differs from the world's,
// Restamp makes the Keep again, so a Heart that changes shape gets the
// Keep that fits it.
func (l Land) KeepRev() string {
	if !l.HasKeep() {
		return l.homeRev()
	}
	s, reach := l.keepSite(), keep.MustShipped().Reach()
	h := fnv.New64a()
	var b [1]byte
	for x := -reach; x < reach; x++ {
		for z := -reach; z < reach; z++ {
			b[0] = 0
			if s.Inside(s.X+x, s.Z+z) {
				b[0] = 1
			}
			h.Write(b[:])
		}
	}
	return fmt.Sprintf("%s/heart-%x", keep.MustShipped().Rev(), h.Sum64())
}

// Restamp makes the heart again as the land makes it now, the Keep
// included, in a world this land generated, and gives the box of columns
// it may have changed (x0, z0 up to x1, z1, not included). Nobody can
// change the heart, so nothing anyone built is lost. Columns outside the
// heart are left alone.
func (l Land) Restamp(w *world.World) (x0, z0, x1, z1 int) {
	return l.RestampTelling(w, func(x, y, z int, was, is world.BlockID) {})
}

// RestampTelling is Restamp, and tells changed of every cell it changes, with
// the block that was there and the one that is there now.
func (l Land) RestampTelling(w *world.World, changed func(x, y, z int, was, is world.BlockID)) (x0, z0, x1, z1 int) {
	// The heart and the hexagons round it are made again: trees on land
	// next to the heart can reach over its edge.
	near := map[hexgrid.Hex]bool{}
	for _, h := range l.Layout.Heart() {
		near[h] = true
		for _, n := range h.Neighbours() {
			near[n] = true
		}
	}
	var hexes []hexgrid.Hex
	for _, h := range l.Hexes() {
		if near[h] {
			hexes = append(hexes, h)
		}
	}
	fresh := new(world.World)
	l.fill(fresh, hexes)
	g := l.Grid()
	x0, z0, x1, z1 = bounds(g, l.Layout.Heart())
	for x := x0; x < x1; x++ {
		for z := z0; z < z1; z++ {
			if l.KindAt(x, z) != Heart {
				continue
			}
			for y := range max(w.Ceiling(x, z), fresh.Ceiling(x, z)) {
				if was, b := w.At(x, y, z), fresh.At(x, y, z); was != b || w.PartAt(x, y, z) != nil {
					w.Set(x, y, z, b)
					changed(x, y, z, was, b)
				}
			}
		}
	}
	const n = world.ChunkSize
	w.Settle(x0/n, z0/n, (x1+n-1)/n, (z1+n-1)/n)
	return x0, z0, x1, z1
}

// KeepHidden gives the rock round the Keep's caverns that nobody over it
// can see into (keep.Plan.Hidden), for the client: the Keep's middle, the
// radius, the world's height it is under, and the wells' squares in the
// world's columns, [x0, z0, x1, z1), that open it from above. ok is false
// with no caverns.
func (l Land) KeepHidden() (x, z, radius, top float64, wells [][4]float64, ok bool) {
	if !l.HasKeep() {
		return 0, 0, 0, 0, nil, false
	}
	p := keep.MustShipped()
	r, t, ws, ok := p.Hidden()
	if !ok {
		return 0, 0, 0, 0, nil, false
	}
	s := l.keepSite()
	for _, w := range ws {
		wells = append(wells, [4]float64{float64(s.X + w[0]), float64(s.Z + w[1]), float64(s.X + w[2]), float64(s.Z + w[3])})
	}
	return float64(s.X), float64(s.Z), float64(r), float64(p.Base() + t), wells, true
}

// KeepHall gives the Keep's great cavern in this land (keep.Plan.Hall),
// for the client: its middle, its reach across the level, and the world's
// heights of its bottom and its top. ok is false with no caverns.
func (l Land) KeepHall() (x, z, reach, bottom, top float64, ok bool) {
	if !l.HasKeep() {
		return 0, 0, 0, 0, 0, false
	}
	p := keep.MustShipped()
	r, b, t, ok := p.Hall()
	if !ok {
		return 0, 0, 0, 0, 0, false
	}
	s := l.keepSite()
	return float64(s.X), float64(s.Z), float64(r), float64(p.Base() + b), float64(p.Base() + t), true
}

// KeepMist gives the Chasm's mist in this land, for the client to draw
// (keep.Plan.ChasmMist): the Keep's middle, the Chasm's inner and outer
// radius, and the world's heights of the mist's top and the Chasm's floor.
// ok is false when the plan has no Chasm.
func (l Land) KeepMist() (x, z, inner, outer, top, floor float32, ok bool) {
	if !l.HasKeep() {
		return 0, 0, 0, 0, 0, 0, false
	}
	p := keep.MustShipped()
	in, out, t, f, ok := p.ChasmMist()
	if !ok {
		return 0, 0, 0, 0, 0, 0, false
	}
	s := l.keepSite()
	base := p.Base()
	return float32(s.X), float32(s.Z), float32(in), float32(out), float32(base + t), float32(base + f), true
}

// KeepFar gives what the client needs to draw the Keep from far away
// (docs/keep.md "The far view"): the Keep's middle, the reach of its Crag
// (every block of the Crag over the land and of the Keep on it is within
// it of the middle), and the reach of the whole Keep, its Chasm and the
// guardians included. ok is false with no Keep.
func (l Land) KeepFar() (x, z float64, crag, whole int, ok bool) {
	if !l.HasKeep() {
		return 0, 0, 0, 0, false
	}
	p := keep.MustShipped()
	s := l.keepSite()
	return float64(s.X), float64(s.Z), p.CragReach(), p.Reach(), true
}

// KeepHeartfire gives where the Heartfire's flame burns in this land: the
// middle of its block (keep.Heartfire, the world's top block) over the
// Spire's crown. ok is false when the plan has no brazier.
func (l Land) KeepHeartfire() (x, y, z float64, ok bool) {
	if !l.HasKeep() {
		return 0, 0, 0, false
	}
	hx, hz, ok := keep.MustShipped().HeartfireAt()
	if !ok {
		return 0, 0, 0, false
	}
	s := l.keepSite()
	return float64(s.X + hx), keep.Heartfire + 0.5, float64(s.Z + hz), true
}

// KeepSecrets are the Keep's secrets in this land (part K8, keep.Secrets),
// in the world's blocks.
type KeepSecrets struct {
	XP     int // what a room found gives a keeper
	Rooms  []KeepRoom
	Levers []KeepLever
	Keys   []KeepKey
	Rests  []KeepRest
}

// KeepRoom is a hidden room of the Keep.
type KeepRoom struct {
	ID, Name string
	Opens    string // keep.OpenPush, OpenLever or OpenKey
	Key      string // with OpenKey, the key's id
	Mist     bool
	// Door is the door's blocks while it is closed; open, each is air.
	Door []keep.DoorCell
	// The inside: x0, y0, z0 up to x1, y1, z1, not included.
	X0, Y0, Z0, X1, Y1, Z1 int
	// Front is the cell a keeper stands in to open the door: in front of
	// its middle, at its floor.
	Front [3]int
}

// KeepLever is a lever of the Keep: its cell and the room it opens.
type KeepLever struct {
	ID, Room string
	At       [3]int
}

// KeepKey is a key of the Keep.
type KeepKey struct{ ID, Name string }

// KeepRest is a place a key lies in the open: the key's own cell.
type KeepRest struct {
	Key string
	At  [3]int
}

// KeepSecrets gives the Keep's secrets in this land.
func (l Land) KeepSecrets() KeepSecrets {
	if !l.HasKeep() {
		return KeepSecrets{}
	}
	p, s := keep.MustShipped(), l.keepSite()
	var out KeepSecrets
	sec := p.Secrets
	if sec == nil {
		return out
	}
	base := p.Base()
	out.XP = sec.XP
	for _, r := range sec.Rooms {
		x0, y0, z0, x1, y1, z1 := r.Inside()
		fx, fz := r.Front()
		room := KeepRoom{
			ID: r.ID, Name: r.Name, Opens: r.Opens, Key: r.Key, Mist: r.Mist,
			X0: s.X + x0, Y0: base + y0, Z0: s.Z + z0, X1: s.X + x1, Y1: base + y1, Z1: s.Z + z1,
			Front: [3]int{s.X + fx, base + r.Base, s.Z + fz},
		}
		for _, c := range r.DoorCells() {
			room.Door = append(room.Door, keep.DoorCell{X: s.X + c.X, Y: base + c.Y, Z: s.Z + c.Z, Block: c.Block})
		}
		out.Rooms = append(out.Rooms, room)
	}
	for _, lv := range sec.Levers {
		x, y, z := lv.Cell()
		out.Levers = append(out.Levers, KeepLever{ID: lv.ID, Room: lv.Room, At: [3]int{s.X + x, base + y, s.Z + z}})
	}
	for _, k := range sec.Keys {
		out.Keys = append(out.Keys, KeepKey{ID: k.ID, Name: k.Name})
		for _, src := range k.Sources {
			if src.Kind == keep.SourceRest {
				out.Rests = append(out.Rests, KeepRest{Key: k.ID, At: [3]int{s.X + src.At[0], base + src.Base + 1, s.Z + src.At[1]}})
			}
		}
	}
	return out
}

// Room gives the room with an id.
func (k KeepSecrets) Room(id string) (KeepRoom, bool) {
	for _, r := range k.Rooms {
		if r.ID == id {
			return r, true
		}
	}
	return KeepRoom{}, false
}

// Key gives the key with an id.
func (k KeepSecrets) Key(id string) (KeepKey, bool) {
	for _, c := range k.Keys {
		if c.ID == id {
			return c, true
		}
	}
	return KeepKey{}, false
}
