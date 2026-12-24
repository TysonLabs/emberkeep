package wildlife

import (
	"math"
	"slices"
	"sort"
)

// Keeper is the player, as the animals see them.
type Keeper struct {
	Pos   [3]float64 // the feet, in blocks
	Speed float64    // over the ground, in blocks a second
}

// group is animals placed together. Birds of one group take off together.
type group struct {
	animals []*Animal
	waited  float64 // seconds the first has waited for the last (line)
}

// visit is a group whose kind keeps its own hours. It is out while part is
// less than the share of its kind that is.
type visit struct {
	kind    int
	part    float64
	habitat uint64
	pick    uint64
	g       *group  // nil while it is not out
	wait    float64 // seconds until it looks again for a way to come or to go
	way     rnd     // chooses that way, another each time
	leaving bool    // its hours are over and it is walking off
}

// Herd is every animal near the camera.
type Herd struct {
	t     *Tuning
	seed  uint32
	night bool
	hour  float64 // on the land's clock, for the kinds that keep hours
	// Ahead is the way the camera looks, of length 1. With none given, it
	// may look every way.
	Ahead [3]float64
	// cells holds the groups placed in each cell of land near the camera,
	// by the cell's coordinates. A cell placed with nothing in it is held
	// too, so it is not looked at again.
	cells map[[2]int][]*group
	// visits holds, for the same cells, the groups that keep their own
	// hours. They stay when the day's animals and the night's change over.
	visits map[[2]int][]*visit
	// flocks are the flocks crossing the sky, and flockSlot the time slot
	// the last was chosen for.
	flocks    []*group
	flockSlot int64
	// SpawnPerFrame is the most cells placed in one update, the nearest
	// first, so walking into new land costs little each frame. 0 places
	// every cell in reach at once, as a picture needs.
	SpawnPerFrame int
	want          [][2]int // the cells to place, kept between updates
}

// New makes an empty herd for a world seed.
func New(t *Tuning, seed uint32) *Herd {
	return &Herd{t: t, seed: seed, cells: map[[2]int][]*group{}, visits: map[[2]int][]*visit{}, hour: noon, flockSlot: math.MinInt64, SpawnPerFrame: 4}
}

// Tuning gives the tuning the herd was made with.
func (h *Herd) Tuning() *Tuning { return h.t }

// Night says whether the night's animals are out.
func (h *Herd) Night() bool { return h.night }

// noon and midnight are the hours of SetNight.
const noon, midnight = 12, 0

// SetNight chooses the day's animals or the night's, at noon or midnight.
func (h *Herd) SetNight(night bool) {
	if night {
		h.SetTime(midnight, true)
	} else {
		h.SetTime(noon, false)
	}
}

// SetTime gives the hour on the land's clock, and whether the night's
// animals are out. When the night comes or goes, the day's animals or the
// night's leave and the land is filled again for the new time. Those that
// keep their own hours come and go by the hour (visits.go).
func (h *Herd) SetTime(hour float64, night bool) {
	h.hour = hour
	if night != h.night {
		h.night = night
		clear(h.cells)
		h.flocks = nil
		h.flockSlot = math.MinInt64
	}
}

// Clear sends every animal away: the world changed.
func (h *Herd) Clear() {
	clear(h.cells)
	clear(h.visits)
	h.flocks = nil
	h.flockSlot = math.MinInt64
}

// Count gives how many animals are near the camera.
func (h *Herd) Count() int {
	n := 0
	h.each(func(a *Animal) { n++ })
	return n
}

func (h *Herd) each(f func(a *Animal)) {
	for _, gs := range h.cells {
		for _, g := range gs {
			for _, a := range g.animals {
				if !a.Gone {
					f(a)
				}
			}
		}
	}
	for _, vs := range h.visits {
		for _, v := range vs {
			if v.g == nil {
				continue
			}
			for _, a := range v.g.animals {
				if !a.Gone {
					f(a)
				}
			}
		}
	}
	for _, g := range h.flocks {
		for _, a := range g.animals {
			if !a.Gone {
				f(a)
			}
		}
	}
}

// Salts keep the different uses of the hash apart.
const (
	saltCell  = 0x5157
	saltFlock = 0xF10C
	saltNight = 0x0717
	saltVisit = 0x40E5
)

// mix hashes numbers to one, the same every time.
func mix(seed uint32, a, b, c int64) uint64 {
	x := uint64(seed)*0x9E3779B97F4A7C15 ^ uint64(a)*0xBF58476D1CE4E5B9 ^ uint64(b)*0x94D049BB133111EB ^ uint64(c)*0xD6E8FEB86659FD93
	x ^= x >> 31
	x *= 0x7FB5D329728EA185
	x ^= x >> 27
	x *= 0x81DADEF4BC2F8F05
	x ^= x >> 33
	return x
}

// rnd is a small random source that gives the same numbers from the same
// seed on every computer.
type rnd struct{ s uint64 }

func (r *rnd) next() uint64 {
	r.s += 0x9E3779B97F4A7C15
	z := r.s
	z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
	z = (z ^ (z >> 27)) * 0x94D049BB133111EB
	return z ^ (z >> 31)
}

// float gives a number from 0 up to 1.
func (r *rnd) float() float64 { return float64(r.next()>>11) / (1 << 53) }

// intn gives a number from 0 up to n.
func (r *rnd) intn(n int) int { return int(r.next() % uint64(n)) }

// in gives a number from lo to hi.
func (r *rnd) in(lo, hi float64) float64 { return lo + (hi-lo)*r.float() }

// Update moves the herd on by dt seconds. centre is the camera: animals
// live round it. keeper is the player they flee from. now is the time on
// the wall in seconds, which chooses the flocks that cross the sky, so
// every computer of a world sees a flock at the same time.
func (h *Herd) Update(land Terrain, centre [3]float64, k Keeper, now, dt float64) {
	h.forget(centre)
	h.place(land, centre)
	h.flyOver(land, centre, now)
	running := k.Speed > h.t.RunningBlocksS
	for _, gs := range h.cells {
		for _, g := range gs {
			g.update(land, k, running, dt)
		}
	}
	h.visit(land, centre, k, running, dt)
	kept := h.flocks[:0]
	for _, g := range h.flocks {
		g.update(land, k, running, dt)
		for _, a := range g.animals {
			if !a.Gone {
				kept = append(kept, g)
				break
			}
		}
	}
	clear(h.flocks[len(kept):])
	h.flocks = kept
}

func (g *group) update(land Terrain, k Keeper, running bool, dt float64) {
	g.line(dt)
	for _, a := range g.animals {
		if a.Gone {
			continue
		}
		if a.update(land, k, running, dt) && a.Kind.Move == Fly {
			// A bird that takes off takes its group with it.
			for _, b := range g.animals {
				if b != a && !b.Gone && b.st == idle {
					b.takeOff(k)
				}
			}
		}
	}
}

// cellOf gives the cell that holds a point.
func (h *Herd) cellOf(x, z float64) [2]int {
	s := float64(h.t.CellBlocks)
	return [2]int{int(math.Floor(x / s)), int(math.Floor(z / s))}
}

// cellDistance is how far the middle of a cell is from a point, across the
// ground.
func (h *Herd) cellDistance(c [2]int, x, z float64) float64 {
	s := float64(h.t.CellBlocks)
	return math.Hypot((float64(c[0])+0.5)*s-x, (float64(c[1])+0.5)*s-z)
}

// forget drops the cells that are now far from the camera, and their
// animals with them.
func (h *Herd) forget(centre [3]float64) {
	far := h.t.ReachBlocks + float64(h.t.CellBlocks)
	for c := range h.cells {
		if h.cellDistance(c, centre[0], centre[2]) > far {
			delete(h.cells, c)
		}
	}
	for c, vs := range h.visits {
		// One that walked far from its cell may still be in view.
		seen := func(v *visit) bool { return v.g != nil && !h.unseen(v.g, centre) }
		if h.cellDistance(c, centre[0], centre[2]) > far && !slices.ContainsFunc(vs, seen) {
			delete(h.visits, c)
		}
	}
}

// place fills the cells in reach that are not placed yet, the nearest
// first.
func (h *Herd) place(land Terrain, centre [3]float64) {
	reach := h.t.ReachBlocks
	lo := h.cellOf(centre[0]-reach, centre[2]-reach)
	hi := h.cellOf(centre[0]+reach, centre[2]+reach)
	h.want = h.want[:0]
	for cz := lo[1]; cz <= hi[1]; cz++ {
		for cx := lo[0]; cx <= hi[0]; cx++ {
			c := [2]int{cx, cz}
			if _, done := h.cells[c]; done || h.cellDistance(c, centre[0], centre[2]) > reach {
				continue
			}
			h.want = append(h.want, c)
		}
	}
	if len(h.want) == 0 {
		return
	}
	sort.Slice(h.want, func(i, j int) bool {
		return h.cellDistance(h.want[i], centre[0], centre[2]) < h.cellDistance(h.want[j], centre[0], centre[2])
	})
	n := len(h.want)
	if h.SpawnPerFrame > 0 {
		n = min(n, h.SpawnPerFrame)
	}
	for _, c := range h.want[:n] {
		h.cells[c] = h.spawn(land, c)
		if _, done := h.visits[c]; !done {
			h.visits[c] = h.expect(land, c)
		}
	}
}

// tries is how many columns of a cell are looked at for a group's place,
// and spreadTries how many for each animal of it.
const tries, spreadTries = 8, 4

// spawn places the groups of one cell, from the seed, the cell and the
// time of day alone.
func (h *Herd) spawn(land Terrain, c [2]int) []*group {
	night := int64(0)
	if h.night {
		night = saltNight
	}
	r := rnd{mix(h.seed, int64(c[0]), int64(c[1]), saltCell+night)}
	var out []*group
	for i := range h.t.Kinds {
		k := &h.t.Kinds[i]
		roll, habitat, pick := r.float(), r.next(), r.next() // the same draws for every kind, so one kind's change moves no other
		if !k.When.Out(h.night) || roll >= h.chance(land, k, c) {
			continue
		}
		if g := h.settle(land, i, c, habitat, pick); g != nil {
			out = append(out, g)
		}
	}
	return out
}

// chance is how likely a cell is to hold a group of a kind.
func (h *Herd) chance(land Terrain, k *Kind, c [2]int) float64 {
	if s := float64(h.t.CellBlocks); k.GroupsByHearth > k.GroupsPerCell && land.byHearth((float64(c[0])+0.5)*s, (float64(c[1])+0.5)*s, h.t.HearthBlocks) {
		return k.GroupsByHearth
	}
	return k.GroupsPerCell
}

// settle places a group of a kind in a cell, from two draws. It gives nil
// where the cell has no place for it.
func (h *Herd) settle(land Terrain, i int, c [2]int, habitat, pick uint64) *group {
	k := &h.t.Kinds[i]
	size := h.t.CellBlocks
	var grounds []Habitat
	for _, x := range k.Habitats {
		if x != Sky {
			grounds = append(grounds, x)
		}
	}
	if len(grounds) == 0 {
		return nil
	}
	land.hearthside = h.t.HearthBlocks
	at := int(habitat % uint64(len(grounds)))
	hab := grounds[at]
	pr := rnd{pick}
	x, z, found := 0, 0, false
	looks := tries
	if k.When == ByHours {
		looks *= 3 // it looks harder, in each of its habitats in turn: it is one that is looked for (#504)
	}
	for t := 0; t < looks && !found; t++ {
		hab = grounds[(at+t/tries)%len(grounds)]
		x, z = c[0]*size+pr.intn(size), c[1]*size+pr.intn(size)
		_, ok := land.fits(hab, x, z)
		found = ok && land.allowed(x, z) && k.InBiome(land.biome(x, z))
	}
	if !found {
		return nil
	}
	g := &group{}
	count := k.GroupMin + pr.intn(k.GroupMax-k.GroupMin+1)
	for j := 0; j < count; j++ {
		for t := 0; t < spreadTries; t++ {
			ax, az := x, z
			if j > 0 {
				ax += int(math.Round(pr.in(-k.SpreadBlocks, k.SpreadBlocks)))
				az += int(math.Round(pr.in(-k.SpreadBlocks, k.SpreadBlocks)))
			}
			col, ok := land.fits(hab, ax, az)
			if !ok || !land.allowed(ax, az) {
				continue
			}
			g.animals = append(g.animals, newAnimal(k, i, col, ax, az, pr.next()))
			break
		}
	}
	if len(g.animals) == 0 {
		return nil
	}
	g.row(land)
	return g
}

// flyOver sends a flock across the sky now and then. Each slot of
// FlockEveryS seconds of the wall clock has a flock or not, from the seed
// and the slot alone.
func (h *Herd) flyOver(land Terrain, centre [3]float64, now float64) {
	slot := int64(math.Floor(now / h.t.FlockEveryS))
	if slot == h.flockSlot {
		return
	}
	h.flockSlot = slot
	r := rnd{mix(h.seed, slot, 0, saltFlock)}
	if r.float() >= h.t.FlockChance {
		return
	}
	var sky []int
	for i := range h.t.Kinds {
		if k := &h.t.Kinds[i]; k.Has(Sky) && k.When.Out(h.night) {
			sky = append(sky, i)
		}
	}
	if len(sky) == 0 {
		return
	}
	i := sky[r.intn(len(sky))]
	k := &h.t.Kinds[i]
	ground := centre[1]
	if c := land.Column(int(math.Floor(centre[0])), int(math.Floor(centre[2]))); c.OK {
		ground = float64(c.Ground)
	}
	heading := r.in(0, 2*math.Pi)
	dx, dz := math.Cos(heading), math.Sin(heading)
	reach := h.t.ReachBlocks
	side := r.in(-0.4, 0.4) * reach
	sx, sz := centre[0]-dx*reach-dz*side, centre[2]-dz*reach+dx*side
	y := ground + r.in(k.HeightBlocks[0], k.HeightBlocks[1])
	g := &group{}
	count := k.GroupMin + r.intn(k.GroupMax-k.GroupMin+1)
	for j := 0; j < count; j++ {
		// A loose V: each bird a little behind and to one side.
		back := float64((j+1)/2) * 1.6
		across := float64((j+1)/2) * 1.4
		if j%2 == 1 {
			across = -across
		}
		a := &Animal{Kind: k, KindIndex: i, Tint: r.intn(len(k.Tints)), rng: rnd{r.next()}}
		a.Pos = [3]float64{sx - dx*back - dz*across, y + r.in(-0.5, 0.5), sz - dz*back + dx*across}
		a.home = [2]float64{a.Pos[0], a.Pos[2]}
		a.Yaw = heading
		a.st = flying
		a.vel = [3]float64{dx * k.SpeedBlocksS, 0, dz * k.SpeedBlocksS}
		a.leave = 2*reach + 8
		a.Clock = r.in(0, 1)
		g.animals = append(g.animals, a)
	}
	h.flocks = append(h.flocks, g)
}

// Visible gives the animals to draw: those within the draw distance of
// the eye, the nearest first, at most the visible cap. It reuses out.
func (h *Herd) Visible(eye [3]float64, out []*Animal) []*Animal {
	out = out[:0]
	most := h.t.DrawBlocks * h.t.DrawBlocks
	h.each(func(a *Animal) {
		if distance2(a.Pos, eye) <= most {
			out = append(out, a)
		}
	})
	sort.Slice(out, func(i, j int) bool { return distance2(out[i].Pos, eye) < distance2(out[j].Pos, eye) })
	if len(out) > h.t.VisibleCap {
		out = out[:h.t.VisibleCap]
	}
	return out
}

func distance2(a, b [3]float64) float64 {
	dx, dy, dz := a[0]-b[0], a[1]-b[1], a[2]-b[2]
	return dx*dx + dy*dy + dz*dz
}

// Lineup gives one animal of each kind for a picture of their figures: in
// a row from (x, z) along the heading yaw, step blocks apart, each facing
// along the row, standing on the ground at height y. The birds and the
// insects are shown with their wings half up, a little over the ground.
// They are not part of a herd and never move. only is "", or the id of one
// kind, to have that one in each of its poses (Poses).
func Lineup(t *Tuning, only string, x, y, z, yaw, step float64) []*Animal {
	var out []*Animal
	for i := range t.Kinds {
		k := &t.Kinds[i]
		if only != "" && k.ID != only {
			continue
		}
		if only != "" {
			return poses(k, i, x, y, z, yaw, step)
		}
		d := float64(i) * step
		a := &Animal{Kind: k, KindIndex: i, Yaw: yaw}
		a.Pos = [3]float64{x + d*math.Cos(yaw), y, z + d*math.Sin(yaw)}
		switch k.Move {
		case Fly, Flutter:
			a.Wings = 0.6
			a.Pos[1] += 1
		case Swim:
			a.Pos[1] += 0.5
		}
		a.Shine = 1
		out = append(out, a)
	}
	return out
}
