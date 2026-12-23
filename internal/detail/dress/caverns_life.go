package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// Who was here: the paint on the walls, the lamplighter's tunnels and
// nook, the causeway's parapet, the wells' stairs.

// cavernsPainted is a painting on a side of a block: side is -1 for none.
type cavernsPainted struct {
	side   int
	piece  string
	mirror bool
}

// paintAt gives what is painted on a block of the hall's wall or a
// tunnel's, at a child's height over the floor. A painted side is a whole
// flat face of the wall: rock over it and under it, and air before all
// three.
func (v *cavernsSite) paintAt(c *detail.Context) cavernsPainted {
	none := cavernsPainted{side: -1}
	high := c.Y - v.floor
	if high < 1 || high > 3 || !cavernsIsRock(c.Block) || c.Open(0, 1, 0) || c.Open(0, -1, 0) {
		return none
	}
	for _, s := range walls {
		n := detail.Sides[s].Normal
		if !cavernsAir(c, n[0], -1, n[2]) || !cavernsAir(c, n[0], 0, n[2]) || !cavernsAir(c, n[0], 1, n[2]) {
			continue
		}
		roll := func(salt, odds uint32) bool { return c.Hash(salt+uint32(s)<<8)%odds == 0 }
		if high == 2 && roll(cavernsSaltSnail, 9) {
			if mirror, ok := v.snailWay(s, c.X, c.Z); ok {
				return cavernsPainted{s, "caverns_snail", mirror}
			}
		}
		if (high == 2 || high == 3) && v.nearExit(c.X, c.Z, 60) {
			if roll(cavernsSaltFamily, 80) {
				return cavernsPainted{s, "caverns_family", false}
			}
			if roll(cavernsSaltHands, 40) {
				return cavernsPainted{s, "caverns_hands", c.Hash(cavernsSaltHands)>>12&1 == 0}
			}
		}
		if high == 2 && v.nearFall(c.X, c.Z, 90) && roll(cavernsSaltBoat, 30) {
			return cavernsPainted{s, "caverns_boat", c.Hash(cavernsSaltBoat)>>12&1 == 0}
		}
	}
	return none
}

// wayOut gives the nearest way out of the hall from the world's column
// (x, z): a tunnel's end, or a well; in a tunnel, its outer end.
func (v *cavernsSite) wayOut(x, z int) (ex, ez int, ok bool) {
	if t := v.tunnelAt(x, v.floor, z); t != nil {
		return v.x + t.From[0], v.z + t.From[1], true
	}
	best := 0
	try := func(p [2]int) {
		dx, dz := v.x+p[0]-x, v.z+p[1]-z
		if d := dx*dx + dz*dz; !ok || d < best {
			ex, ez, best, ok = v.x+p[0], v.z+p[1], d, true
		}
	}
	for i := range v.plan.Tunnels {
		try(v.plan.Tunnels[i].To)
	}
	for i := range v.plan.Wells {
		try(v.plan.Wells[i].At)
	}
	return ex, ez, ok
}

// snailWay reports whether a snail on side s of a wall at column (x, z)
// is mirrored to crawl towards the nearest way out. A snail never lies:
// where the wall runs neither towards it nor away, there is none (!ok).
func (v *cavernsSite) snailWay(s, x, z int) (mirror, ok bool) {
	ex, ez, ok := v.wayOut(x, z)
	if !ok {
		return false, false
	}
	d := ex - x
	if along(s) == 2 {
		d = ez - z
	}
	// Unmirrored it crawls to its piece's east: the way the wall's axis
	// grows if turns says so.
	return (d > 0) != turns[s].with, iabs(d) >= 3
}

func (v *cavernsSite) nearExit(x, z, r int) bool {
	for i := range v.plan.Tunnels {
		if t := v.plan.Tunnels[i].To; cavernsWithin(x, z, v.x+t[0], v.z+t[1], r) || v.tunnelAt(x, v.floor, z) != nil {
			return true
		}
	}
	for i := range v.plan.Wells {
		if w := v.plan.Wells[i].At; cavernsWithin(x, z, v.x+w[0], v.z+w[1], r) {
			return true
		}
	}
	return false
}

func (v *cavernsSite) nearFall(x, z, r int) bool {
	for i := range v.plan.Falls {
		if f := v.plan.Falls[i].At; cavernsWithin(x, z, v.x+f[0], v.z+f[1], r) {
			return true
		}
	}
	return false
}

const (
	cavernsBeam  = 12 // the tunnel's beam is this far over its floor
	cavernsPosts = 6  // its posts are this far apart
)

// dressTunnel: the lowest blocks of a tunnel are a timbered gallery, with
// posts, a beam and a jar of ember on every second post; over that it is
// wild rock.
func (v *cavernsSite) dressTunnel(t *keep.Tunnel, c *detail.Context, out *detail.Block) {
	g := &out.Grid
	high := c.Y - v.floor
	side := -1
	for _, s := range walls {
		if open(c, s) {
			side = s
			break
		}
	}
	off, _ := cavernsTunnelWay(t, c.X-v.x, c.Z-v.z)
	east := iabs(2*(c.X-v.x)+1) / 2 // the same either side of the mirror
	switch {
	case side < 0 || high > cavernsBeam || off < float64(t.Width)/2-1:
		// Wild rock.
	case high == cavernsBeam:
		g.Fill(detail.TimberEast)
		if along(side) == 2 {
			g.Fill(detail.TimberSouth)
		}
		g.Box([3]int{0, 6, 0}, [3]int{cavernsFull, cavernsFull, cavernsFull}, detail.TimberDark)
		return
	case east%cavernsPosts == 0:
		g.Fill(detail.Timber)
		for _, s := range walls {
			if !open(c, s) {
				continue
			}
			for b := 0; b < cavernsFull; b++ {
				for _, a := range [4]int{0, 1, 6, 7} {
					x, y, z := face(s, a, b, 0)
					g.Set(x, y, z, detail.TimberDark)
				}
			}
		}
		cavernsWear(c, g, false)
		n := detail.Sides[side].Normal
		if high == cavernsBeam-1 && cavernsAir(c, n[0], 0, n[2]) && cavernsAir(c, n[0], -1, n[2]) {
			if east/cavernsPosts%2 == 0 {
				stand(out, side, "caverns_jar_arm", 8, 15, 0, 0)
			} else {
				stand(out, side, "caverns_knee", 8, 15, 0, 0)
			}
		}
		return
	}
	paint := v.paintAt(c)
	cavernsRock(c, g, &cavernsWarm, paint.side)
	if paint.side >= 0 {
		put(out, paint.side, paint.piece, 0, 0, 0, 16, paint.mirror)
	}
}

// cavernsNook is what the lamplighter left in the light of a
// lantern by the wall of the east tunnel, on blocks of its floor from the Keep's middle; and in the west
// tunnel the ring of the fire of another day.
var cavernsNook = []struct {
	at    [2]int
	piece string
	v     [3]int
	turn  int
}{
	{[2]int{175, -168}, "caverns_kettle", [3]int{8, 0, 8}, 1},
	{[2]int{173, -165}, "hearthfolk_stool", [3]int{3, 0, 3}, 0},
	{[2]int{173, -165}, "keepext_mug", [3]int{5, 10, 5}, 0},
	{[2]int{177, -167}, "caverns_satchel", [3]int{15, 0, 8}, 1},
	{[2]int{179, -169}, "fourhalls_book_ladder", [3]int{15, 0, 7}, 1},
	{[2]int{-176, -168}, "caverns_collar", [3]int{8, 0, 8}, 2},
}

func (v *cavernsSite) nookAt(c *detail.Context, out *detail.Block) bool {
	if !cavernsAir(c, 0, 1, 0) {
		return false
	}
	at := [2]int{c.X - v.x, c.Z - v.z}
	found := false
	for i := range cavernsNook {
		if n := &cavernsNook[i]; n.at == at {
			out.Place(n.piece, n.v[0], 16+n.v[1], n.v[2], n.turn, false)
			found = true
		}
	}
	return found
}

// cavernsOilcan is the block of the parapet the lamplighter left the oil
// can on, from the Keep's middle.
var cavernsOilcan = [2]int{4, 97}

// dressParapet: the causeway's low wall, with a coping stone.
func (v *cavernsSite) dressParapet(c *detail.Context, out *detail.Block) {
	g := &out.Grid
	g.Fill(cavernsFlag)
	g.Box([3]int{0, 5, 0}, [3]int{cavernsFull, 6, cavernsFull}, cavernsWarm.deep)
	g.Box([3]int{0, 6, 0}, [3]int{cavernsFull, cavernsFull, cavernsFull}, cavernsCope)
	for _, s := range walls {
		if !open(c, s) {
			continue
		}
		for a := 0; a < cavernsFull; a++ {
			x, y, z := face(s, a, 5, 0)
			g.Set(x, y, z, detail.Empty)
			// A joint between two stones, every block and a half.
			u := a + detail.Cubes*c.Z
			if along(s) == 0 {
				u = a + detail.Cubes*c.X
			}
			if fmod(u, 12) == 0 {
				for b := 0; b < 5; b++ {
					x, y, z := face(s, a, b, 0)
					g.Set(x, y, z, cavernsWarm.deep)
				}
			}
		}
	}
	switch {
	case c.At(0, 1, 0) == world.Lantern:
		cavernsWhole(out, "caverns_collar", 16, int(c.Hash(cavernsSaltPebble))&3)
	case [2]int{c.X - v.x, c.Z - v.z} == cavernsOilcan && cavernsAir(c, 0, 1, 0):
		out.Place("caverns_oilcan", 6, 16, 8, 0, false)
	}
}

// dressWell: a well's steps, with a rope rail on their open side, and
// the rock of its shaft.
func (v *cavernsSite) dressWell(w *keep.Well, c *detail.Context, out *detail.Block) {
	g := &out.Grid
	east := 1 // which way u grows
	if w.At[0] < 0 {
		east = -1
	}
	if c.Block != world.Flagstone {
		cavernsRock(c, g, &cavernsWarm, -1)
		return
	}
	g.Fill(cavernsFlag)
	g.Box([3]int{0, 0, 0}, [3]int{cavernsFull, 1, cavernsFull}, cavernsWarm.deep)
	g.Box([3]int{0, 6, 0}, [3]int{cavernsFull, cavernsFull, cavernsFull}, cavernsFlagLit)
	cavernsWear(c, g, false)
	u, s, _ := cavernsWellAt(w, c.X-v.x, c.Z-v.z)
	down, in, ok := cavernsWellDown(w.Size, u, s)
	if !ok {
		return
	}
	d, n := [2]int{down[0] * east, down[1]}, [2]int{in[0] * east, in[1]}
	side := cavernsSideOf(n[0], n[1])
	// The rail stands on the step that is nearest the open middle.
	if !open(c, side) || !cavernsAir(c, 0, 1, 0) || !c.Open(n[0], 1, n[1]) {
		return
	}
	if lane := map[bool]int{true: s, false: u}[in[0] == 0]; lane != cavernsWellLane-1 && lane != w.Size-cavernsWellLane {
		return
	}
	// The rope falls along the piece's east: mirror it where the stair
	// goes down the other way.
	grows := d[0]+d[1] > 0
	put(out, side, "caverns_rail", 0, 16, -2, 16, grows != turns[side].with)
}
