package keep

import (
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// The Keep's wards and their monsters (part K9, #443, docs/keep.md
// "Monsters in the open world"): where each ward is, its enemy levels,
// its creatures and where they come out, and the rules every ward keeps
// (how near a keeper wakes it, when it sleeps, how many creatures may be
// awake). The server runs them (internal/server wards.go); the numbers are
// in data/keep/wards.json, checked against the plan. The Hearthyard is
// named in the file too, so the check can hold that no ward touches it.

// WardsFile is the file's path in the data folder.
const WardsFile = "keep/wards.json"

const wardsVersion = 1

// The hard ceilings of the creature caps (#369, the measured creature
// count): beyond these, the server and the network need more work first.
const (
	CeilingAwake  = 60
	CeilingInWard = 15
)

// Wards is data/keep/wards.json.
type Wards struct {
	Version int    `json:"$schema_version"`
	Note    string `json:"note,omitempty"`
	// MostAwake is the most creatures awake in the whole Keep at once,
	// MostInWard the most in one ward.
	MostAwake  int `json:"most_awake"`
	MostInWard int `json:"most_in_ward"`
	// WakeReach is how near a ward's outline a keeper wakes it, and
	// WatchReach how near they see its creatures (are sent their
	// updates), in blocks.
	WakeReach  float64 `json:"wake_reach_blocks"`
	WatchReach float64 `json:"watch_reach_blocks"`
	// SleepAfter is how long after the last keeper left its wake reach a
	// ward sleeps; HealAfter how long after the last keeper left it its
	// creatures are whole again; BackAfter how long after its defeat a
	// creature comes back; RestAfter how long after leaving every ward a
	// keeper's health is whole again; in seconds.
	SleepAfter float64 `json:"sleep_after_s"`
	HealAfter  float64 `json:"heal_after_s"`
	BackAfter  float64 `json:"back_after_s"`
	RestAfter  float64 `json:"rest_after_s"`
	// SpawnClear is how near a keeper may stand to a spawn point for a
	// creature to come out there, in blocks: no creature appears on top
	// of a keeper.
	SpawnClear float64 `json:"spawn_clear_blocks"`
	// Revive is how long a friend stands by a keeper knocked out on the open
	// land to help them up, and Bubble when their Hearth-Bubble opens by
	// itself with no help, from the fall, in seconds (#609). The encounter
	// sites of the land go by them too.
	Revive float64 `json:"revive_s"`
	Bubble float64 `json:"bubble_s"`
	// PartyHealth makes a ward's creatures stronger for one to four
	// keepers in it as they come out.
	PartyHealth [dungeon.MaxParty]float64 `json:"party_health"`
	Hearthyard  Area                      `json:"hearthyard"`
	Wards       []Ward                    `json:"wards"`
}

// Area is a place of the Keep: an outline of points (x and z from the
// Keep's middle, the last joined to the first) and the range of the
// floors in it, over the Crag's top. A keeper is in it when they stand
// inside the outline with their feet in the range.
type Area struct {
	Points [][2]float64 `json:"points"`
	Y      [2]int       `json:"y"`
}

// Ward is one ward and its creatures.
type Ward struct {
	Name string `json:"name"`
	Area
	// Levels are its creatures' levels, lowest first: each creature that
	// has none of its own gets one of them, spread evenly from the first
	// to the last.
	Levels    [2]int       `json:"levels"`
	Creatures []Creature   `json:"creatures"`
	Spawns    [][2]float64 `json:"spawns"`
}

// Creature is some creatures of one kind in a ward.
type Creature struct {
	Kind  string `json:"kind"` // an enemy of the dungeons' file
	Count int    `json:"count"`
	// Level is these creatures' own level, within the ward's: 0 spreads
	// them over the ward's.
	Level int `json:"level,omitempty"`
	// Loot is what each drops (dungeon.LootEnemy when left out): a
	// strong one's drop is its band's strong_drop in loot.json (K10).
	Loot string `json:"loot,omitempty"`
}

// Slot is one creature of a ward: its kind, level and loot, and where it
// comes out.
type Slot struct {
	Kind  string
	Level int
	Loot  string
	At    [2]float64
}

// Slots gives a ward's creatures one by one, each with its spawn point
// (the i-th creature the i-th point) and its level.
func (w Ward) Slots() []Slot {
	n := 0
	for _, c := range w.Creatures {
		n += c.Count
	}
	var out []Slot
	for _, c := range w.Creatures {
		for range c.Count {
			i := len(out)
			level := c.Level
			if level == 0 {
				level = w.Levels[0] + i*(w.Levels[1]-w.Levels[0]+1)/n
			}
			loot := c.Loot
			if loot == "" {
				loot = dungeon.LootEnemy
			}
			out = append(out, Slot{Kind: c.Kind, Level: level, Loot: loot, At: w.Spawns[i]})
		}
	}
	return out
}

// ReadWards reads and checks data/keep/wards.json against a plan, and
// its creatures' kinds against the enemies a dungeons' file has.
func ReadWards(name string, b []byte, p *Plan, t *dungeon.Tier) (*Wards, error) {
	w, err := readWards(b, p, t)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return w, nil
}

func readWards(b []byte, p *Plan, t *dungeon.Tier) (*Wards, error) {
	if _, err := strictjson.Version(b, wardsVersion); err != nil {
		return nil, err
	}
	w := new(Wards)
	if err := strictjson.Decode(b, w); err != nil {
		return nil, err
	}
	if err := w.check(p, t); err != nil {
		return nil, err
	}
	return w, nil
}

// check refuses numbers out of their ranges, unknown kinds, spawn points
// outside their ward, and wards that overlap each other or the
// Hearthyard.
func (w *Wards) check(p *Plan, t *dungeon.Tier) error {
	var errs []error
	bad := func(at, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: "+format, append([]any{at}, args...)...))
	}
	in := func(at string, v, lo, hi float64) {
		if !(v >= lo && v <= hi) {
			bad(at, "%v is not from %v to %v", v, lo, hi)
		}
	}
	if w.MostAwake < 1 || w.MostAwake > CeilingAwake {
		bad("most_awake", "%d is not from 1 to %d", w.MostAwake, CeilingAwake)
	}
	if w.MostInWard < 1 || w.MostInWard > CeilingInWard || w.MostInWard > w.MostAwake {
		bad("most_in_ward", "%d is not from 1 to %d and at most most_awake", w.MostInWard, CeilingInWard)
	}
	in("wake_reach_blocks", w.WakeReach, 0, 64)
	in("watch_reach_blocks", w.WatchReach, w.WakeReach, 128)
	in("sleep_after_s", w.SleepAfter, 1, 600)
	in("heal_after_s", w.HealAfter, 1, 600)
	in("back_after_s", w.BackAfter, 1, 3600)
	in("rest_after_s", w.RestAfter, 1, 600)
	in("spawn_clear_blocks", w.SpawnClear, 0, 32)
	in("revive_s", w.Revive, 0.5, 30)
	in("bubble_s", w.Bubble, w.Revive, 60)
	for i, h := range w.PartyHealth {
		at := fmt.Sprintf("party_health[%d]", i)
		switch {
		case i == 0:
			if h != 1 {
				bad(at, "%v, one keeper's is 1", h)
			}
		default:
			in(at, h, w.PartyHealth[i-1], 4)
		}
	}
	reach := float64(p.Crag.Radius)
	area := func(at string, a Area) {
		if len(a.Points) < 3 {
			bad(at+".points", "%d points, at least 3", len(a.Points))
		}
		for i, pt := range a.Points {
			if math.Hypot(pt[0], pt[1]) > reach {
				bad(fmt.Sprintf("%s.points[%d]", at, i), "%v is off the Crag (radius %v)", pt, reach)
			}
		}
		if a.Y[0] > a.Y[1] || a.Y[0] < -64 || a.Y[1] > Heartfire-p.Base() {
			bad(at+".y", "%v is not a range over the Crag's top", a.Y)
		}
	}
	area("hearthyard", w.Hearthyard)
	names := map[string]bool{}
	for i, wd := range w.Wards {
		at := fmt.Sprintf("wards[%d]", i)
		if wd.Name == "" || names[wd.Name] {
			bad(at+".name", "%q is empty or not unique", wd.Name)
		}
		names[wd.Name] = true
		area(at, wd.Area)
		lo, hi := wd.Levels[0], wd.Levels[1]
		if lo < 1 || hi > dungeon.MaxLevel || lo > hi {
			bad(at+".levels", "%v is not a range of levels from 1 to %d", wd.Levels, dungeon.MaxLevel)
		}
		n := 0
		for j, c := range wd.Creatures {
			cat := fmt.Sprintf("%s.creatures[%d]", at, j)
			if _, ok := t.Enemies[c.Kind]; !ok {
				bad(cat+".kind", "%q is no enemy of the dungeons", c.Kind)
			}
			if c.Count < 1 {
				bad(cat+".count", "%d, at least 1", c.Count)
			}
			if c.Level != 0 && (c.Level < lo || c.Level > hi) {
				bad(cat+".level", "%d is not in the ward's levels %v", c.Level, wd.Levels)
			}
			switch c.Loot {
			case "", dungeon.LootEnemy, dungeon.LootStrong:
			default:
				bad(cat+".loot", "%q is not %q or %q", c.Loot, dungeon.LootEnemy, dungeon.LootStrong)
			}
			n += max(0, c.Count)
		}
		if n < 1 || n > w.MostInWard {
			bad(at+".creatures", "%d creatures, from 1 to most_in_ward (%d)", n, w.MostInWard)
		}
		if len(wd.Spawns) != n {
			bad(at+".spawns", "%d spawn points for %d creatures", len(wd.Spawns), n)
		}
		for j, s := range wd.Spawns {
			sat := fmt.Sprintf("%s.spawns[%d]", at, j)
			// A spawn names a block column; the server puts the creature at
			// its middle (wards.go makeWards).
			x, z := s[0]+0.5, s[1]+0.5
			if len(wd.Points) >= 3 && !Inside(wd.Points, x, z) {
				bad(sat, "%v is outside the ward", s)
			}
			if len(w.Hearthyard.Points) >= 3 && Reach(w.Hearthyard.Points, x, z) < w.SpawnClear+w.WakeReach {
				bad(sat, "%v is nearer the Hearthyard than spawn_clear and wake_reach", s)
			}
			for k := range j {
				if wd.Spawns[k] == s {
					bad(sat, "%v is used twice", s)
				}
			}
		}
	}
	// No two places overlap: not two wards (a keeper is in one ward at a
	// time), and no ward and the Hearthyard (no creature ever walks there).
	places := append([]Area{w.Hearthyard}, func() []Area {
		var a []Area
		for _, wd := range w.Wards {
			a = append(a, wd.Area)
		}
		return a
	}()...)
	name := func(i int) string {
		if i == 0 {
			return "the hearthyard"
		}
		return fmt.Sprintf("wards[%d]", i-1)
	}
	for i := range places {
		for j := i + 1; j < len(places); j++ {
			if len(places[i].Points) >= 3 && len(places[j].Points) >= 3 && Overlap(places[i], places[j]) {
				bad(name(j), "overlaps %s", name(i))
			}
		}
	}
	return errors.Join(errs...)
}

// Inside says whether a point (x, z) is inside an outline.
func Inside(points [][2]float64, x, z float64) bool {
	in := false
	for i, j := 0, len(points)-1; i < len(points); j, i = i, i+1 {
		a, b := points[i], points[j]
		if (a[1] > z) != (b[1] > z) && x < (b[0]-a[0])*(z-a[1])/(b[1]-a[1])+a[0] {
			in = !in
		}
	}
	return in
}

// Reach gives how far a point (x, z) is from an outline: 0 inside it.
func Reach(points [][2]float64, x, z float64) float64 {
	if Inside(points, x, z) {
		return 0
	}
	best := math.Inf(1)
	for i, j := 0, len(points)-1; i < len(points); j, i = i, i+1 {
		a, b := points[j], points[i]
		dx, dz := b[0]-a[0], b[1]-a[1]
		k := 0.0
		if l := dx*dx + dz*dz; l > 0 {
			k = max(0, min(1, ((x-a[0])*dx+(z-a[1])*dz)/l))
		}
		best = min(best, math.Hypot(x-a[0]-k*dx, z-a[1]-k*dz))
	}
	return best
}

// Overlap says whether two areas share a place: their floors' ranges
// meet and their outlines cross, touch, or one contains the other.
func Overlap(a, b Area) bool {
	if len(a.Points) < 3 || len(b.Points) < 3 || a.Y[1] < b.Y[0] || b.Y[1] < a.Y[0] {
		return false
	}
	ax0, az0, ax1, az1 := outlineBox(a.Points)
	bx0, bz0, bx1, bz1 := outlineBox(b.Points)
	if ax1 < bx0 || bx1 < ax0 || az1 < bz0 || bz1 < az0 {
		return false
	}
	for i, ai := range a.Points {
		aj := a.Points[(i+1)%len(a.Points)]
		for j, bi := range b.Points {
			bj := b.Points[(j+1)%len(b.Points)]
			if segmentsMeet(ai, aj, bi, bj) {
				return true
			}
		}
	}
	return Inside(a.Points, b.Points[0][0], b.Points[0][1]) || Inside(b.Points, a.Points[0][0], a.Points[0][1])
}

func segmentsMeet(a, b, c, d [2]float64) bool {
	cross := func(p, q, r [2]float64) float64 {
		return (q[0]-p[0])*(r[1]-p[1]) - (q[1]-p[1])*(r[0]-p[0])
	}
	on := func(p, q, r [2]float64) bool {
		const epsilon = 1e-9
		return math.Abs(cross(p, q, r)) <= epsilon &&
			r[0] >= min(p[0], q[0])-epsilon && r[0] <= max(p[0], q[0])+epsilon &&
			r[1] >= min(p[1], q[1])-epsilon && r[1] <= max(p[1], q[1])+epsilon
	}
	abc, abd, cda, cdb := cross(a, b, c), cross(a, b, d), cross(c, d, a), cross(c, d, b)
	if (abc < 0 && abd > 0 || abc > 0 && abd < 0) && (cda < 0 && cdb > 0 || cda > 0 && cdb < 0) {
		return true
	}
	return on(a, b, c) || on(a, b, d) || on(c, d, a) || on(c, d, b)
}

func outlineBox(points [][2]float64) (x0, z0, x1, z1 float64) {
	x0, z0, x1, z1 = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range points {
		x0, x1 = min(x0, p[0]), max(x1, p[0])
		z0, z1 = min(z0, p[1]), max(z1, p[1])
	}
	return
}

var shippedWards struct {
	once  sync.Once
	wards *Wards
	err   error
}

// ShippedWards gives the game's wards, read once. Servers in tests run
// side by side, so the first read is guarded.
func ShippedWards() (*Wards, error) {
	shippedWards.once.Do(func() {
		p, err := Shipped()
		var b []byte
		if err == nil {
			b, err = data.Keep.ReadFile(WardsFile)
		}
		if err == nil {
			shippedWards.wards, err = ReadWards(WardsFile, b, p, dungeon.Built())
		}
		shippedWards.err = err
	})
	return shippedWards.wards, shippedWards.err
}
