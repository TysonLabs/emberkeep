package dress

import (
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// keepExtRole is what a block of the outside is dressed as.
type keepExtRole uint8

const (
	keepExtPlain    keepExtRole = iota // not ours: its type's recipe has it
	keepExtBand                        // a pale belt round a tower or along a wall
	keepExtFriezeLo                    // the lower and the upper block of a belt with pictures
	keepExtFriezeHi                    //
	keepExtStep                        // the weathered top of a dark foot
	keepExtFrame                       // beside a slit, or a window
	keepExtLintel                      // over one
	keepExtJamb                        // beside a gate or a door
	keepExtArch                        // the flat arch over a gate
	keepExtKey                         // its keystone
	keepExtBars                        // the portcullis, the Heartfire's crown
	keepExtCorbels                     // the row of corbels under a top
	keepExtCoping                      // a merlon's top block
	keepExtLoop                        // a merlon with an arrow loop
	keepExtPath                        // the trodden middle of a wall-walk
	keepExtQuoin                       // a buttress's edge
	keepExtLedge                       // a buttress's sloping top
	keepExtFascia                      // the eaves of a cone
	keepExtCap                         // a cone's copper cap
	keepExtSpike                       // its finial
	keepExtFoot                        // the lowest block of a turret's corbels
	keepExtLeaves                      // ivy
	keepExtGroove                      // the Spire's line of embers
	keepExtArcade                      // the Hall's blind arcade
	keepExtHood                        // the pointed hood over a window of the Hall
	keepExtFigureR                     // a statue
	keepExtPlinthR                     // its pedestal
	keepExtRingR                       // the ring stones of a bridge's arch
	keepExtRail                        // a stair's parapet
	keepExtReliefR                     // a hand, or the height chart
)

// keepExtFar are the roles that are still worth their quads at 12 cm.
var keepExtFar = [...]bool{
	keepExtBand: true, keepExtCoping: true, keepExtKey: true,
	keepExtCap: true, keepExtSpike: true, keepExtGroove: true, keepExtArcade: true, keepExtFigureR: true,
	keepExtPlinthR: true, keepExtReliefR: true,
}

// keepExtFriezes are the heights of the Spire's four belts of pictures,
// over its base: by its floors, clear of its slits.
var keepExtFriezes = [4]int{30, 60, 87, 118}

// role says what a block is for: from what the plan lays in its column,
// its height and its type. It reads no more than a few of the six blocks
// that touch it.
func (k *keepExt) role(e *keepExtEntry, x, y, z int, c *detail.Context) keepExtRole {
	ivy := c.Block == world.Ivy
	stone := c.Block == world.KeepStone || c.Block == world.KeepStoneDark
	switch e.kind {
	case keepExtTower:
		if ivy {
			return keepExtLeaves
		}
		if !stone {
			return keepExtPlain
		}
		t := &k.towers[e.i]
		return k.towerRole(e, t, y-t.Base)
	case keepExtTurret:
		t := &k.towers[e.i]
		_, _, foot, rise := keepExtTurretSize(t)
		switch u := y - t.Base; {
		case !stone:
		case u == rise-1:
			return keepExtCorbels
		case u == rise-8:
			return keepExtBand
		case u < foot+t.Radius && c.Open(0, -1, 0):
			return keepExtFoot
		}
	case keepExtCone:
		t := &k.towers[e.i]
		u := y - t.Base
		switch {
		case c.Block == world.Iron && e.flags&keepExtFinial != 0 && u >= int(e.a):
			return keepExtSpike
		case c.Block != world.Slate && c.Block != world.RoofTile:
		case u >= keepExtCapFrom(e)-1:
			return keepExtCap
		case y == int(e.y0) && c.Open(0, -1, 0) && !keepExtWithin(2*(x-t.At[0])+1, 2*(z-t.At[1])+1, 2*(t.Radius-t.Wall)):
			// Inside the wall it is the ceiling of the tower's top room.
			return keepExtFascia
		}
	case keepExtMerlons:
		if stone {
			return keepExtMerlonRole(y, e)
		}
	case keepExtCrown:
		if c.Block == world.Iron {
			return keepExtBars
		}
	case keepExtWallKind:
		if ivy {
			return keepExtLeaves
		}
		return k.wallRole(e, &k.walls[e.i], y, c)
	case keepExtButtress:
		switch {
		case ivy:
			return keepExtLeaves
		case !stone || y < keepExtPlinth:
		case c.Open(0, 1, 0):
			return keepExtLedge
		case (e.a == 0 || e.a == keepExtButtressWide-1) && y&1 == 0:
			return keepExtQuoin
		}
	case keepExtHallFace:
		if ivy {
			return keepExtLeaves
		}
		if stone {
			return k.hallRole(e, y-k.hall.Base)
		}
	case keepExtFigure:
		if c.Block == world.KeepStonePale {
			return keepExtFigureR
		}
		if c.Block == world.Iron {
			return keepExtBars
		}
	case keepExtPedestal:
		if stone {
			t := &k.statues[e.i]
			u := t.Base - y // from the top down, 1 for the top row
			out := max(iabs(int(e.a)), iabs(int(e.b)))
			in := min(iabs(int(e.a)), iabs(int(e.b)))
			switch {
			case u <= keepExtCapDeep:
				return keepExtPlinthR
			case out < t.Width-3:
			case in >= t.Width-5, u == keepExtCapDeep+1, u == 20 || u == 21, y < -110:
				return keepExtPlinthR
			}
		}
	case keepExtRing:
		if stone && c.Open(0, -1, 0) {
			return keepExtRingR
		}
	case keepExtParapet:
		if stone && c.Open(0, 1, 0) {
			return keepExtRail
		}
	case keepExtPanelKind:
		if stone && open(c, k.panels[e.i].side) {
			return keepExtReliefR
		}
		if ivy {
			return keepExtLeaves
		}
	}
	return keepExtPlain
}

// keepExtMerlonRole is the role of a block of a merlon from its place in
// the merlon.
func keepExtMerlonRole(y int, e *keepExtEntry) keepExtRole {
	if y == int(e.y1)-1 {
		return keepExtCoping
	}
	return keepExtPlain
}

// towerRole is the role of a block of a tower's face, u over its base.
func (k *keepExt) towerRole(e *keepExtEntry, t *keep.Tower, u int) keepExtRole {
	if t.Roof == keep.RoofBrazier {
		for _, f := range keepExtFriezes {
			switch u {
			case f:
				return keepExtFriezeLo
			case f + 1:
				return keepExtFriezeHi
			case f - 1, f + 2:
				return keepExtBand
			}
		}
	}
	if t.Radius >= 18 && t.Roof == keep.RoofCone && e.hole == 0 && e.flags&keepExtSlit == 0 {
		// The hub: the third belt of the great towers has a row of
		// diamonds under it, two blocks high.
		switch u {
		case 35:
			return keepExtFriezeLo
		case 36:
			return keepExtFriezeHi
		}
	}
	row := u - (keepExtSlitFrom - 1)
	cut := row >= 0 && t.Radius >= 8 && u-fmod(row, keepExtSlitEvery)+1+keepExtSlitTall <= t.Height-8
	switch at := fmod(row, keepExtSlitEvery); {
	case e.gate != 0 && u < 10 && u >= 0:
		return keepExtJamb
	case e.flags&keepExtDoor != 0 && u == 10:
		return keepExtArch
	case u == keepExtPlinth-1:
		return keepExtStep
	case u == t.Height-1:
		return keepExtCorbels
	case t.Radius < 8:
		if u == t.Height-10 || u == t.Height-22 {
			return keepExtBand
		}
	case !cut:
	case at == 0:
		return keepExtBand
	case at >= 1 && at <= keepExtSlitTall && e.hole != 0:
		return keepExtFrame
	case at == keepExtSlitTall+1 && (e.hole != 0 || e.flags&keepExtSlit != 0):
		return keepExtLintel
	case at >= keepExtSlitTall+2 && e.flags&keepExtSlit != 0 && t.Roof == keep.RoofBrazier:
		return keepExtGroove
	}
	return keepExtPlain
}

// wallRole is the role of a block of a wall.
func (k *keepExt) wallRole(e *keepExtEntry, w *keepExtWall, y int, c *detail.Context) keepExtRole {
	u, h := y-w.Base, w.Height
	face := e.flags&keepExtFace != 0
	if c.Block == world.Iron {
		if face && e.flags&keepExtGate != 0 && u < int(e.b) {
			return keepExtBars
		}
		return keepExtPlain
	}
	if c.Block != world.KeepStone && c.Block != world.KeepStoneDark {
		return keepExtPlain
	}
	big := w.Crenel > 0 && h > 20 && w.Walk > 2 // one of the three rings
	switch {
	case u == h+w.Crenel-1:
		return keepExtCoping
	case u > h && face && e.a%4 == 1 && big && (int(e.a)/w.Crenel)%4 == 0:
		return keepExtLoop
	case u >= h:
	case e.flags&keepExtWalk != 0 && u == h-1:
		return keepExtPath
	case !face:
	case e.gate != 0 && u < int(e.b):
		return keepExtJamb
	case e.flags&keepExtGate != 0 && u >= int(e.b) && u < int(e.b)+6 && k.keyed(w, c.X-k.ox, y):
		return keepExtKey
	case (e.gate != 0 || e.flags&keepExtGate != 0) && (u == int(e.b) || u == int(e.b)+1):
		return keepExtArch
	case u == h-1:
		return keepExtCorbels
	case u == keepExtPlinth-1:
		return keepExtStep
	case w.slits() && u == h-17:
		return keepExtBand
	case w.slits() && big && u >= h-16 && u < h-11 && e.hole != 0:
		return keepExtFrame
	case w.slits() && big && u == h-11 && (e.hole != 0 || e.flags&keepExtSlit != 0):
		return keepExtLintel
	case h >= 60 && u == 22:
		return keepExtBand
	}
	return keepExtPlain
}

// keepExtKeyHalf and keepExtKeyHigh are the size of a keystone: 4 blocks
// wide, 5 high, over the three great gates.
const keepExtKeyHalf, keepExtKeyHigh = 2, 5

// keyed reports whether a column x of a wall, at height y, is in the
// keystone of one of its gates.
func (k *keepExt) keyed(w *keepExtWall, x, y int) bool {
	for _, g := range w.gates {
		if g.width >= 14 && x >= g.at[0]-keepExtKeyHalf && x < g.at[0]+keepExtKeyHalf {
			u := y - w.Base - g.height
			return u >= 0 && u < keepExtKeyHigh
		}
	}
	return false
}

// hallRole is the role of a block of the Great Hall's walls, u over its
// base.
func (k *keepExt) hallRole(e *keepExtEntry, u int) keepExtRole {
	ww := k.hall.Windows
	d := int(e.a) // half blocks from the nearest window's middle
	switch {
	case u == keepExtPlinth-1:
		return keepExtStep
	case u >= k.hall.Height-2:
		return keepExtCorbels
	case d == ww.Width+1 && u >= ww.Sill-1 && u < ww.Sill+ww.Height:
		return keepExtFrame
	case d < ww.Width && u == ww.Sill-1:
		return keepExtBand
	case d <= ww.Width+1 && u >= ww.Sill+ww.Height && u < ww.Sill+ww.Height+4:
		return keepExtHood
	case u >= keepExtArcadeFrom && u < keepExtArcadeFrom+keepExtArcadeHigh:
		return keepExtArcade
	}
	return keepExtPlain
}

// The Hall's blind arcade: arches of a pillar and a niche, over its base.
const keepExtArcadeFrom, keepExtArcadeHigh, keepExtArcadeEach = 40, 8, 4

// keepExtCapFrom is the height over its tower's base where a cone's copper
// cap begins.
func keepExtCapFrom(e *keepExtEntry) int {
	// e.b is the cone's height; its top is nearly that over y0.
	deep := 3
	switch {
	case e.b >= 40:
		deep = 9
	case e.b >= 30:
		deep = 7
	case e.b >= 24:
		deep = 5
	}
	// The cone's own top: the highest rise is a block under e.b.
	return keepExtConeFoot(e) + int(e.b) - 1 - deep
}

// keepExtConeFoot is the height over its tower's base where a cone starts.
// An entry of a cone has its column's top over the tower's base in a, and
// its place in the plan in y0 and y1.
func keepExtConeFoot(e *keepExtEntry) int {
	top := int(e.y1)
	if e.flags&keepExtFinial != 0 {
		top -= keepExtFinialHigh
	}
	return int(e.a) - (top - int(e.y0))
}

// dress paints the block as its role.
func (b *keepExtBlock) dress(r keepExtRole) {
	switch r {
	case keepExtBand:
		b.band()
	case keepExtFriezeLo, keepExtFriezeHi:
		b.frieze(r == keepExtFriezeHi)
	case keepExtStep:
		b.paint(func(q *keepExtCube) detail.Material {
			switch {
			case !q.upright():
				return detail.Empty
			case q.in[1] >= 6:
				return keepExtTrimWorn
			case q.in[1] >= 4:
				return b.shadow()
			}
			return b.moss(q)
		})
	case keepExtFrame:
		b.frame()
	case keepExtLintel:
		b.paint(func(q *keepExtCube) detail.Material {
			switch {
			case q.in[1] >= 6 || b.e.hole != 0 && q.fromHole(b.e.hole) >= 4 && q.upright():
				return detail.Empty
			}
			return keepExtTrim
		})
	case keepExtJamb:
		b.jamb()
	case keepExtArch:
		b.arch()
	case keepExtKey:
		b.keystone()
	case keepExtBars:
		b.bars()
	case keepExtCorbels:
		b.corbels()
	case keepExtCoping:
		b.coping()
	case keepExtLoop:
		b.paint(func(q *keepExtCube) detail.Material {
			if v := q.in[1] + 8*(1-(b.y-int(b.e.y0))&1); q.upright() && fmod(q.a, 8) >= 3 && fmod(q.a, 8) < 5 && v >= 2 && v < 14 ||
				q.upright() && b.y == int(b.e.y1)-3 && fmod(q.a, 8) >= 1 && fmod(q.a, 8) < 7 && q.in[1] >= 6 {
				return keepExtSlot | keepExtCut
			}
			return detail.Empty
		})
	case keepExtPath:
		b.paint(func(q *keepExtCube) detail.Material {
			if q.side != 2 {
				return detail.Empty
			}
			return keepExtWalkway
		})
	case keepExtQuoin:
		long := 4
		if b.y&2 != 0 {
			long = 6
		}
		b.paint(func(q *keepExtCube) detail.Material {
			if q.upright() && q.in[1] > 0 && q.nearEdge(b.c, long) {
				return keepExtTrimWorn
			}
			return detail.Empty
		})
	case keepExtLedge:
		b.paint(func(q *keepExtCube) detail.Material {
			if q.in[1] >= 4 {
				return keepExtTrim
			}
			return detail.Empty
		})
	case keepExtFascia:
		b.paint(func(q *keepExtCube) detail.Material {
			switch {
			case q.side == 3:
				return detail.Timber
			case q.upright() && q.in[1] < 3:
				return detail.TimberDark
			}
			return detail.Empty
		})
	case keepExtCap:
		b.cap()
	case keepExtSpike:
		b.spike()
	case keepExtFoot:
		b.paint(func(q *keepExtCube) detail.Material {
			if q.in[1] < 4 {
				return keepExtTrim
			}
			return detail.Empty
		})
	case keepExtLeaves:
		b.leaves()
	case keepExtGroove:
		b.groove()
	case keepExtArcade:
		b.arcade()
	case keepExtHood:
		b.hood()
	case keepExtFigureR:
		b.figure()
	case keepExtPlinthR:
		b.pedestal()
	case keepExtRingR:
		b.paint(func(q *keepExtCube) detail.Material {
			if !q.upright() && q.side != 3 {
				return detail.Empty
			}
			return keepExtStone(q.a, 0, 12)
		})
	case keepExtRail:
		b.paint(func(q *keepExtCube) detail.Material {
			if q.in[1] >= 6 {
				return keepExtTrim
			}
			if q.in[1] == 5 {
				return keepExtShade | keepExtCut
			}
			return detail.Empty
		})
	case keepExtReliefR:
		b.relief()
	}
}

// nearEdge reports whether a cube of an upright side is within n cubes of
// an edge of it where the wall turns: the next block along is Open.
func (q *keepExtCube) nearEdge(c *detail.Context, n int) bool {
	ax := along(q.side)
	var d [3]int
	d[ax] = 1
	return q.in[ax] < n && c.Open(-d[0], 0, -d[2]) || detail.Cubes-1-q.in[ax] < n && c.Open(d[0], 0, d[2])
}

// moss is the green of a wall's foot: patches on one block in three.
func (b *keepExtBlock) moss(q *keepExtCube) detail.Material {
	h := detail.Hash(fdiv(q.a, 6), b.y, along(q.side), keepExtSaltMoss)
	if h%4 != 0 || q.in[1] >= int(h>>8%4)+1 {
		return detail.Empty
	}
	return keepExtMoss
}

// shadow is the dark line under a course of trim: a groove on a wall. A
// round tower turns at every block or two, and a groove round each of its
// corners is most of a band's quads: there the line is only dark.
func (b *keepExtBlock) shadow() detail.Material {
	if b.e.kind == keepExtWallKind || b.e.kind == keepExtHallFace {
		return keepExtShade | keepExtCut
	}
	return keepExtShade
}

// band is a belt of pale stones with a shadow under it.
func (b *keepExtBlock) band() {
	shadow := b.shadow()
	b.paint(func(q *keepExtCube) detail.Material {
		switch {
		case !q.upright():
			return detail.Empty
		case q.in[1] < 2:
			return shadow
		case shadow == keepExtShade && fmod(q.a, 24) != 0:
			return keepExtTrim
		}
		return keepExtStone(q.a, b.y, 24)
	})
	k := b.e
	if k.kind != keepExtTower || k.flags&keepExtSlit == 0 {
		return
	}
	// A box of flowers under some of the lowest windows that look along
	// an axis: the ones a keeper sees from the ground.
	t := &b.k.towers[k.i]
	if t.Roof == keep.RoofBrazier || b.y-t.Base > 4*keepExtSlitEvery {
		return
	}
	for _, side := range walls {
		s := &detail.Sides[side]
		across, out := k.b, k.a
		if s.Axis == 2 {
			across, out = k.a, k.b
		}
		if across != -1 || int(out)*s.Normal[s.Axis] < 0 || !open(b.c, side) {
			continue
		}
		h := detail.Hash(keepExtMx(t.At[0]), b.y, t.At[1]*8+keepExtSideEven(side), keepExtSaltBox)
		if h%5 >= 2 {
			continue
		}
		piece := "flower_box_geranium"
		if h>>8&1 != 0 {
			piece = "flower_box_meadow"
		}
		put(b.out, side, piece, 2, 6, 0, 28, false)
	}
}

// keepExtSideEven numbers the sides so that east and west are one.
func keepExtSideEven(side int) int {
	if side == 1 {
		return 0
	}
	return side
}

// frieze is one block of a belt two blocks high: diamonds round the great
// towers, and the Spire's row of pictures.
func (b *keepExtBlock) frieze(high bool) {
	spire := b.k.towers[b.e.i].Roof == keep.RoofBrazier
	b.paint(func(q *keepExtCube) detail.Material {
		if !q.upright() {
			return detail.Empty
		}
		v := q.in[1]
		if high {
			v += detail.Cubes
		}
		if !spire {
			if v >= 14 {
				return detail.Empty
			}
			if v < 2 {
				return b.shadow()
			}
			u := fmod(q.a, 12)*2 - 11
			if iabs(u)+iabs(2*v-15) <= 11 {
				if iabs(u)+iabs(2*v-15) <= 3 {
					return keepExtGold
				}
				return keepExtTrim
			}
			return detail.StoneDark
		}
		n := fdiv(q.a, 24)
		u := fmod(q.a, 24)
		pic := &keepExtPictures[fmod(n, len(keepExtPictures))]
		if u >= 4 && u < 20 && pic[7-v/2][(u-4)/2] == '#' {
			return keepExtTrim
		}
		return detail.StoneDark
	})
}

// keepExtPictures are the Spire's: flame, open hand, loaf, hammer, star
// and tree. One letter is two cubes by two.
var keepExtPictures = [6][8]string{
	{"...#....", "...##...", "..####..", ".######.", ".##..##.", ".##..##.", "..####..", "...##..."},
	{"..#.#...", "..#.#.#.", "..#.#.#.", "#.#####.", "#######.", ".######.", "..####..", "..####.."},
	{"........", "..####..", ".##.###.", "###.####", "##.##.##", "########", ".######.", "........"},
	{".######.", ".######.", ".######.", "...##...", "...##...", "...##...", "...##...", "...##..."},
	{"...##...", "...##...", "########", ".######.", "..####..", ".######.", ".##..##.", "##....##"},
	{"...##...", "..####..", ".######.", "..####..", ".######.", "########", "...##...", "...##..."},
}

// frame is the pale upright beside a slit or a window.
func (b *keepExtBlock) frame() {
	if b.e.kind == keepExtHallFace {
		// The window's side of the block is the open one that is not the
		// Hall's own face.
		long := 8
		if b.y&1 != 0 {
			long = 5
		}
		b.paint(func(q *keepExtCube) detail.Material {
			if q.in[1] == 0 {
				return keepExtJoint
			}
			if q.upright() && q.nearOpen(b.c, long) {
				return keepExtTrim
			}
			return detail.Empty
		})
		return
	}
	b.paint(func(q *keepExtCube) detail.Material {
		if q.upright() && q.fromHole(b.e.hole) < 4 {
			return keepExtTrim
		}
		return detail.Empty
	})
}

// nearOpen reports whether a cube is within n cubes of an open side of its
// block other than the one it is seen on.
func (q *keepExtCube) nearOpen(c *detail.Context, n int) bool {
	for _, s := range walls {
		if s == q.side || !open(c, s) {
			continue
		}
		ax := detail.Sides[s].Axis
		d := q.in[ax]
		if detail.Sides[s].Normal[ax] > 0 {
			d = detail.Cubes - 1 - d
		}
		if d < n {
			return true
		}
	}
	return false
}

// jamb is a stone of a gate's or a door's side: long and short in turn.
func (b *keepExtBlock) jamb() {
	long := 8
	if b.y&1 != 0 {
		long = 5
	}
	b.paint(func(q *keepExtCube) detail.Material {
		switch {
		case !q.upright() || q.fromHole(b.e.gate) >= long:
			return detail.Empty
		case q.in[1] == 0:
			return keepExtJoint
		}
		if b.y&3 == 0 {
			return keepExtTrimWorn
		}
		return keepExtTrim
	})
}

// arch is the flat arch over a gate: two rows of stones that lean out from
// the middle. Over a tower's door it is one row.
func (b *keepExtBlock) arch() {
	row, from := 0, 0
	if b.e.kind == keepExtWallKind {
		w := &b.k.walls[b.e.i]
		row = b.y - w.Base - int(b.e.b)
		for _, g := range w.gates {
			from = g.at[0] * detail.Cubes
		}
	}
	b.paint(func(q *keepExtCube) detail.Material {
		if q.side == 3 {
			return keepExtTrimWorn
		}
		if !q.upright() {
			return detail.Empty
		}
		a := q.a
		if ax := detail.Sides[q.side].Axis; ax == 2 && from != 0 {
			a = keepExtMx(q.p[0] - from)
		}
		v := row*detail.Cubes + q.in[1]
		s := a - v/4
		if fmod(s, 12) == 0 {
			return keepExtJoint
		}
		if fdiv(s, 12)&1 == 0 {
			return keepExtTrim
		}
		return keepExtTrimWorn
	})
}

// keystone is the great stone in the middle of a gate's arch, with a
// carved flame.
func (b *keepExtBlock) keystone() {
	w := &b.k.walls[b.e.i]
	v0 := (b.y - w.Base - int(b.e.b)) * detail.Cubes
	b.paint(func(q *keepExtCube) detail.Material {
		if q.side == 3 {
			return keepExtTrim
		}
		if detail.Sides[q.side].Axis != 2 {
			return detail.Empty
		}
		a, v := q.a, v0+q.in[1]
		// A border, narrower at the foot: a wedge.
		edge := 11 + v/8
		switch {
		case a > edge:
			return detail.Empty
		case a > edge-2 || v < 2 || v >= keepExtKeyHigh*detail.Cubes-2:
			return keepExtPaleLit
		}
		row := (keepExtKeyHigh*detail.Cubes - 5 - v) / 2
		if row >= 0 && row < len(keepExtFlame) && a/2 < len(keepExtFlame[row]) {
			switch keepExtFlame[row][a/2] {
			case '#':
				return keepExtGold
			case 'o':
				return keepExtEmber
			}
		}
		return keepExtShade | keepExtCut
	})
}

// keepExtFlame is half a flame, from its middle out; one letter is two
// cubes by two, and 'o' is its glowing heart.
var keepExtFlame = [...]string{
	"#....", "#....", "##...", "##...", "###..", "###..", "####.", "o###.", "oo##.", "oo###", "oo###", "oo##.", "o###.", "###..", "##...",
}

// bars makes a slab of iron a grille: bars each way with dark between, and
// a rivet where some cross.
func (b *keepExtBlock) bars() {
	crown := b.e.kind != keepExtWallKind
	b.paint(func(q *keepExtCube) detail.Material {
		u, v := fmod(q.a, 8), q.in[1]
		up, level := u < 3, v < 2
		switch {
		case !q.upright():
			return keepExtBar
		case up && level && fmod(fdiv(q.a, 8)+b.y, 2) == 0 && u == 1 && v == 0:
			return detail.StoneLight
		case up || level:
			return keepExtBar
		case crown:
			return keepExtEmber | keepExtCut
		}
		return keepExtSlot
	})
}

// corbels is the row of little stones under the top of a wall or a tower.
func (b *keepExtBlock) corbels() {
	top := b.y+1 == int(b.e.y1) || b.e.kind == keepExtWallKind
	b.paint(func(q *keepExtCube) detail.Material {
		switch {
		case !q.upright():
			return detail.Empty
		case !top:
			// The Hall's two rows: the lower is a plain belt.
			return detail.Empty
		case q.in[1] >= 6:
			return keepExtTrim
		case fmod(q.a, 16) < 8:
			return keepExtTrimWorn
		}
		return keepExtShade | keepExtCut
	})
}

// coping is the top block of a merlon: a pale cap over a shadow line. The
// three rings of walls differ: the citadel's has a line of gold, and so
// has the Spire's.
func (b *keepExtBlock) coping() {
	gold := false
	if b.e.kind == keepExtWallKind {
		gold = b.k.walls[b.e.i].Base == b.k.hall.Base
	} else {
		gold = b.k.towers[b.e.i].Roof == keep.RoofBrazier
	}
	b.paint(func(q *keepExtCube) detail.Material {
		v := q.in[1]
		switch {
		case !q.upright():
			return keepExtTrim
		case v >= 6:
			return keepExtTrim
		case v >= 4 && gold:
			return keepExtGold
		case v >= 4:
			return keepExtTrim
		case v == 3:
			return keepExtShade | keepExtCut
		}
		return detail.Empty
	})
}

// cap is a cone's top in old copper: seams up it, and a zigzag where it
// ends on the slates.
func (b *keepExtBlock) cap() {
	t := &b.k.towers[b.e.i]
	from := (t.Base + keepExtCapFrom(b.e)) * detail.Cubes
	b.paint(func(q *keepExtCube) detail.Material {
		a := q.a
		if !q.upright() {
			a = keepExtMx(q.p[0])
			if b.z == t.At[1] {
				a = q.p[2]
			}
		}
		if zig := iabs(fmod(a, 8)*2-7) / 2 * 2; q.p[1] < from-zig {
			return detail.Empty
		}
		if q.upright() && fmod(a, 6) == 0 {
			return keepExtCopperDim
		}
		return keepExtCopper
	})
}

// spike is a block of the finial: copper with a ring of gold, its corners
// cut.
func (b *keepExtBlock) spike() {
	t := &b.k.towers[b.e.i]
	u := b.y - t.Base - int(b.e.a)
	b.paint(func(q *keepExtCube) detail.Material {
		m := keepExtCopper
		if u == 1 && q.in[1] >= 2 && q.in[1] < 6 {
			return keepExtGold
		}
		if q.upright() && q.nearEdge(b.c, 1) {
			return keepExtCopperDim | keepExtCut
		}
		return m
	})
}

// leaves is a block of ivy: a green with lighter patches, thinning out
// where the ivy ends.
func (b *keepExtBlock) leaves() {
	b.out.Grid.Fill(detail.StoneDark)
	b.paint(func(q *keepExtCube) detail.Material {
		v := q.p[1]
		if !q.upright() {
			v = q.p[2]
		}
		row := fdiv(v, 4)
		h := detail.Hash(fdiv(q.a+row&1*4, 8), row, along(q.side), keepExtSaltIvy)
		if q.upright() {
			// At the edge of the ivy half the patches are gone.
			ax := along(q.side)
			var d [3]int
			d[ax] = 1
			if (q.in[ax] < 4 && !b.c.Same(-d[0], 0, -d[2]) || q.in[ax] >= 4 && !b.c.Same(d[0], 0, d[2]) || q.in[1] >= 4 && !b.c.Same(0, 1, 0)) && h>>12&1 == 0 {
				return detail.Empty
			}
		}
		switch h % 9 {
		case 0, 1, 2:
			return keepExtIvyB
		case 3:
			return keepExtIvyC
		}
		return keepExtIvyA
	})
	for _, side := range walls {
		if !open(b.c, side) || b.k.behindLeaf(b.x, b.z) {
			continue
		}
		if h := detail.Hash(keepExtMx(b.x), b.y, b.z*4+keepExtSideEven(side), keepExtSaltSpray); h%30 == 0 {
			stand(b.out, side, "keepext_ivy_spray", 8, 8, 0, 0)
		}
	}
}

// behindLeaf reports whether a column stands by a gate that has leaves:
// ivy there is behind the open leaf, and must not grow through it.
func (k *keepExt) behindLeaf(x, z int) bool {
	for i := range k.walls {
		for _, g := range k.walls[i].gates {
			if g.at[0] == 0 && iabs(z-g.at[1]) <= k.walls[i].Thickness/2+1 && keepExtMx(x) <= g.width/2+1 {
				return true
			}
		}
	}
	return false
}

// groove is the Spire's line of embers: a slot up the middle of a way
// between two slits, with a stud of ember every two blocks.
func (b *keepExtBlock) groove() {
	t := &b.k.towers[b.e.i]
	b.paint(func(q *keepExtCube) detail.Material {
		if !q.upright() {
			return detail.Empty
		}
		// Twice the cube's distance from the tower's middle, each way.
		dx := iabs(2*(q.p[0]-t.At[0]*detail.Cubes) + 1)
		dz := iabs(2*(q.p[2]-t.At[1]*detail.Cubes) + 1)
		if min(dx, dz, iabs(dx-dz)) > 6 {
			return detail.Empty
		}
		if fmod(q.p[1], 16) < 6 {
			return keepExtEmber
		}
		return keepExtSlot | keepExtCut
	})
}

// arcade is the Hall's row of blind arches.
func (b *keepExtBlock) arcade() {
	v0 := (b.y - b.k.hall.Base - keepExtArcadeFrom) * detail.Cubes
	const each, high = keepExtArcadeEach * detail.Cubes, keepExtArcadeHigh * detail.Cubes
	mid := (b.k.hall.Min[1] + b.k.hall.Max[1]) / 2 * detail.Cubes
	b.paint(func(q *keepExtCube) detail.Material {
		if !q.upright() {
			return detail.Empty
		}
		a := q.a
		if detail.Sides[q.side].Axis == 0 {
			a = keepExtMx(q.p[2] - mid)
		}
		v := v0 + q.in[1]
		u := iabs(2*fmod(a, each) + 1 - each) // from the niche's middle, twice
		switch {
		case v < 4 || v >= high-4:
			return keepExtStone(a, 0, 24)
		case u >= each-8: // a pillar, 4 cubes each side of the line
			return keepExtTrim
		case v >= high-16 && u*u/4+(v-high+16)*(v-high+16) > 12*12:
			return keepExtTrimWorn
		}
		return keepExtShade | keepExtCut
	})
}

// hood is the pointed hood drawn over a window of the Hall.
func (b *keepExtBlock) hood() {
	h := &b.k.hall
	v0 := (b.y - h.Base - h.Windows.Sill - h.Windows.Height) * detail.Cubes
	mid := (h.Min[1] + h.Max[1]) / 2
	b.paint(func(q *keepExtCube) detail.Material {
		if q.side == 3 {
			return keepExtTrim
		}
		if !q.upright() {
			return detail.Empty
		}
		// Cubes from the middle of the nearest window: windows stand every
		// Spacing from the middle of the side.
		a := q.p[0]
		if detail.Sides[q.side].Axis == 0 {
			a = q.p[2] - mid*detail.Cubes
		}
		each := h.Windows.Spacing * detail.Cubes
		a = fmod(a+each/2, each) - each/2
		a = iabs(2*a+1) / 2
		v := v0 + q.in[1]
		rise := 28 - a*28/32 // the hood's line at a
		switch {
		case v >= rise && v < rise+4:
			return keepExtTrim
		case v < rise:
			if a < 5 && v >= 6 && v < 16 {
				return keepExtGold
			}
			return detail.StoneDark
		}
		return detail.Empty
	})
}
