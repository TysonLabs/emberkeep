package keep

import (
	"errors"
	"fmt"
	"math"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
)

// What makes the Keep alive (part K11, docs/keep.md "Alive"): the birds
// that circle its towers, the banners in the wind, the Spire's bell at
// dawn and dusk, the light shafts in the Great Hall and the spray where
// the waterfalls land. They are drawn by each game on its own; the server
// knows nothing of them and nothing is sent. Their numbers are in
// data/keep/alive.json.

// AliveFile is the file's path in the data folder.
const AliveFile = "keep/alive.json"

const aliveVersion = 1

// Alive is data/keep/alive.json.
type Alive struct {
	Version int     `json:"$schema_version"`
	Note    string  `json:"note,omitempty"`
	Flocks  []Flock `json:"flocks"`
	Wind    Wind    `json:"wind"`
	Bell    Bell    `json:"bell"`
	Shafts  Shafts  `json:"shafts"`
	Spray   Spray   `json:"spray"`
}

// Flock is a flock of birds that circles a tower and never lands: each
// bird goes round on its own circle, out from the tower's wall, between
// two heights over the tower's top stone, rising and falling as it goes.
type Flock struct {
	Tower string `json:"tower"` // the tower it circles, by its name in keep.json
	Birds int    `json:"birds"`
	// Out is how far from the tower's wall the nearest circle is, and
	// Wide how much farther out the farthest is, in blocks.
	Out  float64 `json:"out_blocks"`
	Wide float64 `json:"wide_blocks"`
	// Low and High are the heights the birds fly between, over the top of
	// the tower's stone, in blocks.
	Low  float64 `json:"low_blocks"`
	High float64 `json:"high_blocks"`
	// Speed is how fast a bird flies, in blocks a second.
	Speed float64 `json:"speed_blocks_s"`
	// Wingspan is a bird's, in blocks.
	Wingspan float64 `json:"wingspan_blocks"`
}

// Wind moves the Keep's banners: Sway is how far a banner's cloth moves,
// in blocks, and Wave how many seconds a wave takes to run down it.
type Wind struct {
	Sway float64 `json:"sway_blocks"`
	Wave float64 `json:"wave_s"`
}

// Bell is the Spire's bell: it tolls at the given hours of the land's
// clock (dawn and dusk), Tolls times, one every Every seconds. While it
// tolls the flocks rise and wheel wider, Startle times as far out and
// Lift blocks higher.
type Bell struct {
	Hours   []float64 `json:"hours"`
	Tolls   int       `json:"tolls"`
	Every   float64   `json:"every_s"`
	Startle float64   `json:"startle"`
	Lift    float64   `json:"lift_blocks"`
}

// Shafts are the light shafts in the Great Hall by day: the sun through
// its lit windows, Long blocks into the hall at most, Strength their
// brightness (0 to 1).
type Shafts struct {
	Hall     string  `json:"hall"` // the hall, by its name in keep.json
	Long     float64 `json:"long_blocks"`
	Strength float64 `json:"strength"`
}

// Spray is the mist where each waterfall lands: Puffs soft puffs, rising
// Rise blocks and spreading Spread blocks as they fade, each in Life
// seconds.
type Spray struct {
	Puffs  int     `json:"puffs"`
	Rise   float64 `json:"rise_blocks"`
	Spread float64 `json:"spread_blocks"`
	Life   float64 `json:"life_s"`
}

// ReadAlive reads and checks alive.json against the plan it dresses.
// name is the file's name, for messages.
func ReadAlive(name string, b []byte, p *Plan) (*Alive, error) {
	a, err := readAlive(b, p)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return a, nil
}

func readAlive(b []byte, p *Plan) (*Alive, error) {
	if _, err := strictjson.Version(b, aliveVersion); err != nil {
		return nil, err
	}
	a := new(Alive)
	if err := strictjson.Decode(b, a); err != nil {
		return nil, err
	}
	if err := a.check(p); err != nil {
		return nil, err
	}
	return a, nil
}

// check refuses numbers out of their ranges and names the plan does not
// have.
func (a *Alive) check(p *Plan) error {
	var errs []error
	bad := func(at, format string, args ...any) {
		errs = append(errs, fmt.Errorf("%s: "+format, append([]any{at}, args...)...))
	}
	in := func(at string, v, lo, hi float64) {
		if !(v >= lo && v <= hi) {
			bad(at, "%v is not from %v to %v", v, lo, hi)
		}
	}
	if len(a.Flocks) > 12 {
		bad("flocks", "%d flocks, at most 12", len(a.Flocks))
	}
	for i, f := range a.Flocks {
		at := fmt.Sprintf("flocks[%d]", i)
		if _, ok := p.tower(f.Tower); !ok {
			bad(at, "no tower %q in the plan", f.Tower)
		}
		if f.Birds < 1 || f.Birds > 60 {
			bad(at+".birds", "%d is not from 1 to 60", f.Birds)
		}
		in(at+".out_blocks", f.Out, 2, 80)
		in(at+".wide_blocks", f.Wide, 0, 80)
		in(at+".low_blocks", f.Low, -200, 200)
		in(at+".high_blocks", f.High, f.Low, 200)
		in(at+".speed_blocks_s", f.Speed, 1, 40)
		in(at+".wingspan_blocks", f.Wingspan, 0.5, 6)
	}
	in("wind.sway_blocks", a.Wind.Sway, 0, 1)
	in("wind.wave_s", a.Wind.Wave, 0.5, 20)
	if len(a.Bell.Hours) > 4 {
		bad("bell.hours", "%d hours, at most 4", len(a.Bell.Hours))
	}
	for i, h := range a.Bell.Hours {
		in(fmt.Sprintf("bell.hours[%d]", i), h, 0, 24)
	}
	if a.Bell.Tolls < 1 || a.Bell.Tolls > 24 {
		bad("bell.tolls", "%d is not from 1 to 24", a.Bell.Tolls)
	}
	in("bell.every_s", a.Bell.Every, 0.5, 20)
	in("bell.startle", a.Bell.Startle, 1, 3)
	in("bell.lift_blocks", a.Bell.Lift, 0, 60)
	if _, ok := p.hall(a.Shafts.Hall); !ok {
		bad("shafts.hall", "no hall %q in the plan", a.Shafts.Hall)
	}
	in("shafts.long_blocks", a.Shafts.Long, 1, 120)
	in("shafts.strength", a.Shafts.Strength, 0, 1)
	if a.Spray.Puffs < 0 || a.Spray.Puffs > 64 {
		bad("spray.puffs", "%d is not from 0 to 64", a.Spray.Puffs)
	}
	in("spray.rise_blocks", a.Spray.Rise, 0, 80)
	in("spray.spread_blocks", a.Spray.Spread, 0, 40)
	in("spray.life_s", a.Spray.Life, 0.5, 30)
	return errors.Join(errs...)
}

// tower finds a tower of the plan by its name.
func (p *Plan) tower(name string) (Tower, bool) {
	for _, t := range p.Towers {
		if t.Name == name {
			return t, true
		}
	}
	return Tower{}, false
}

// hall finds a hall of the plan by its name.
func (p *Plan) hall(name string) (Hall, bool) {
	for _, h := range p.Halls {
		if h.Name == name {
			return h, true
		}
	}
	return Hall{}, false
}

// TowerNamed gives a tower of the plan by its name, for what circles it.
func (p *Plan) TowerNamed(name string) (Tower, bool) { return p.tower(name) }

// HallNamed gives a hall of the plan by its name.
func (p *Plan) HallNamed(name string) (Hall, bool) { return p.hall(name) }

var shippedAlive struct {
	alive *Alive
	err   error
	done  bool
}

// ShippedAlive gives the alive.json built into the game, checked against
// the shipped plan.
func ShippedAlive() (*Alive, error) {
	if !shippedAlive.done {
		p, err := Shipped()
		var b []byte
		if err == nil {
			b, err = data.Keep.ReadFile(AliveFile)
		}
		if err == nil {
			shippedAlive.alive, err = ReadAlive(AliveFile, b, p)
		}
		shippedAlive.err, shippedAlive.done = err, true
	}
	return shippedAlive.alive, shippedAlive.err
}

// Fall is one of the Crag's waterfalls (K3): the middle of the column it
// falls down, across the level from the Keep's middle, and the heights,
// over the Crag's top, of the stream it falls from and of the pool it
// lands in.
type Fall struct {
	X, Z      float64
	Top, Foot int
}

// Falls gives the Crag's waterfalls, as waterfalls lays them: none with
// no Chasm to fall into.
func (p *Plan) Falls() []Fall {
	r := p.Crag.Radius
	lip := r + cragOut + 2
	if p.Chasm == nil || lip >= p.Chasm.Outer {
		return nil
	}
	bottom := min(min(-p.Crag.Height, -1), p.Chasm.Floor)
	top, foot := -fallBelow+1, bottom+waterDeep
	m := float64(lip) + 0.5
	return []Fall{
		{X: 0, Z: -m, Top: top, Foot: foot}, // north
		{X: m, Z: 0, Top: top, Foot: foot},  // east
		{X: -m, Z: 0, Top: top, Foot: foot}, // west
	}
}

// FlockSpace is the air a flock flies in, round its tower's middle (x, z
// from the Keep's middle): from radius in to radius out across the level,
// and from height low to high over the Crag's top. With the bell's
// startle and lift (1 and 0 when it is not tolling) the circles are that
// many times as far out and the heights that much higher. ok is false
// when the plan has no such tower.
func (p *Plan) FlockSpace(f Flock, startle, lift float64) (x, z, in, out, low, high float64, ok bool) {
	t, ok := p.tower(f.Tower)
	if !ok {
		return 0, 0, 0, 0, 0, 0, false
	}
	top := float64(t.Base + t.Height)
	in = float64(t.Radius) + f.Out
	out = (in + f.Wide) * startle
	return float64(t.At[0]), float64(t.At[1]), in, out, top + f.Low, top + f.High + lift, true
}

// BirdAt is where bird i of a flock is at time secs, in blocks from the
// Keep's middle and over the Crag's top, and the way it heads (radians
// round from east towards south). Each bird keeps to its own circle and
// height band, rising and falling and swinging in and out a little, all
// inside FlockSpace; startle (1 to Bell.Startle) and lift (0 to
// Bell.Lift) widen and raise it while the bell tolls. The same bird at the
// same time is always in the same place.
func (p *Plan) BirdAt(f Flock, i int, secs, startle, lift float64) (at [3]float64, heading float64) {
	x, z, in, _, low, _, ok := p.FlockSpace(f, 1, 0)
	if !ok {
		return at, 0
	}
	// Numbers from 0 to 1 that are the bird's own.
	own := func(salt int) float64 { return float64(hash(i, salt, len(f.Tower), 41)%1000) / 999 }
	band := f.High - f.Low
	// Its circle, and how far it swings in and out of it: a fifth of the
	// flock's width, so it stays in the width.
	r := in + f.Wide*(0.1+0.8*own(1)) + f.Wide*0.1*math.Sin(secs*0.21+own(2)*6.3)
	r *= startle
	// Its height, and its rise and fall, within the band.
	y := low + band*(0.15+0.7*own(3)) + band*0.15*math.Sin(secs*(0.3+0.2*own(4))+own(5)*6.3) + lift
	w := f.Speed / r // radians a second
	a := own(6)*2*math.Pi + w*secs
	return [3]float64{x + r*math.Cos(a), y, z + r*math.Sin(a)}, a + math.Pi/2
}
