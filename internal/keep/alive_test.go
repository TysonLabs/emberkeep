package keep

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheShippedAliveReads(t *testing.T) {
	a, err := ShippedAlive()
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Flocks) == 0 || len(a.Bell.Hours) == 0 || a.Spray.Puffs == 0 {
		t.Errorf("the shipped alive.json is %+v", a)
	}
}

func TestAliveRefusesWhatThePlanDoesNotHave(t *testing.T) {
	p := MustShipped()
	for _, c := range []struct{ json, want string }{
		{`{"$schema_version": 1, "flocks": [{"tower": "nowhere", "birds": 4, "out_blocks": 4, "wide_blocks": 4, "low_blocks": 4, "high_blocks": 8, "speed_blocks_s": 8, "wingspan_blocks": 2}], "wind": {"sway_blocks": 0.3, "wave_s": 2}, "bell": {"hours": [6], "tolls": 3, "every_s": 2, "startle": 1.5, "lift_blocks": 10}, "shafts": {"hall": "great hall", "long_blocks": 40, "strength": 0.2}, "spray": {"puffs": 8, "rise_blocks": 10, "spread_blocks": 8, "life_s": 4}}`, `no tower "nowhere"`},
		{`{"$schema_version": 1, "flocks": [], "wind": {"sway_blocks": 3, "wave_s": 2}, "bell": {"hours": [25], "tolls": 3, "every_s": 2, "startle": 1.5, "lift_blocks": 10}, "shafts": {"hall": "kitchen", "long_blocks": 40, "strength": 0.2}, "spray": {"puffs": 8, "rise_blocks": 10, "spread_blocks": 8, "life_s": 4}}`, `wind.sway_blocks`},
		{`{"$schema_version": 2}`, `reads`},
	} {
		_, err := ReadAlive("alive.json", []byte(c.json), p)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("reading %.60s… gave %v, want an error with %q", c.json, err, c.want)
		}
	}
	_, err := ReadAlive("alive.json", []byte(`{"$schema_version": 1, "flocks": [], "wind": {"sway_blocks": 3, "wave_s": 2}, "bell": {"hours": [25], "tolls": 3, "every_s": 2, "startle": 1.5, "lift_blocks": 10}, "shafts": {"hall": "kitchen", "long_blocks": 40, "strength": 0.2}, "spray": {"puffs": 8, "rise_blocks": 10, "spread_blocks": 8, "life_s": 4}}`), p)
	for _, want := range []string{"bell.hours[0]", `no hall "kitchen"`} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("a bad file gave %v, want an error with %q", err, want)
		}
	}
}

// The Keep's birds never land on it (docs/keep.md "Alive": the Keep is no
// animal's habitat and no bird's perch): every flock flies only in empty
// air round its tower, quiet and startled by the bell, with room for its
// wings, and every bird stays in its flock's air.
func TestTheKeepsBirdsFlyOnlyInEmptyAir(t *testing.T) {
	p := MustShipped()
	a, err := ShippedAlive()
	if err != nil {
		t.Fatal(err)
	}
	w := new(world.World)
	const mid = 1024
	p.Stamp(w, Site{X: mid, Z: mid})
	base := p.Base()
	for _, f := range a.Flocks {
		x, z, in, out, low, high, ok := p.FlockSpace(f, a.Bell.Startle, a.Bell.Lift)
		if !ok {
			t.Fatalf("no tower %q", f.Tower)
		}
		room := math.Ceil(f.Wingspan) + 1
		for bx := int(math.Floor(x - out - room)); bx <= int(math.Ceil(x+out+room)); bx++ {
			for bz := int(math.Floor(z - out - room)); bz <= int(math.Ceil(z+out+room)); bz++ {
				d := math.Hypot(float64(bx)+0.5-x, float64(bz)+0.5-z)
				if d < in-room || d > out+room {
					continue
				}
				for y := int(math.Floor(low - room)); y <= int(math.Ceil(high+room)); y++ {
					if b := w.At(mid+bx, base+y, mid+bz); b != world.Air {
						t.Fatalf("%s's flock flies where block %v is: %d, %d, %d from the middle", f.Tower, b, bx, y, bz)
					}
				}
			}
		}
		for i := range f.Birds {
			for s := 0.0; s < 600; s += 0.7 {
				for _, startled := range []bool{false, true} {
					st, lift := 1.0, 0.0
					if startled {
						st, lift = a.Bell.Startle, a.Bell.Lift
					}
					at, _ := p.BirdAt(f, i, s, st, lift)
					d := math.Hypot(at[0]-x, at[2]-z)
					if d < in-1e-9 || d > out+1e-9 || at[1] < low-1e-9 || at[1] > high+1e-9 {
						t.Fatalf("%s's bird %d at %.1f s is at %v, out of its flock's air", f.Tower, i, s, at)
					}
				}
			}
		}
	}
}

func TestTheWaterfallsAreWhereTheyFall(t *testing.T) {
	p := MustShipped()
	w := new(world.World)
	const mid = 1024
	p.Stamp(w, Site{X: mid, Z: mid})
	falls := p.Falls()
	if len(falls) != 3 {
		t.Fatalf("%d waterfalls, want 3", len(falls))
	}
	for _, f := range falls {
		x, z := mid+int(math.Floor(f.X)), mid+int(math.Floor(f.Z))
		if b := w.At(x, p.Base()+f.Foot-1, z); b != world.Falling && b != world.Water {
			t.Errorf("the waterfall at %v, %v has %v at its foot", f.X, f.Z, b)
		}
		if b := w.At(x, p.Base()+f.Top-2, z); b != world.Falling {
			t.Errorf("the waterfall at %v, %v has %v under its top", f.X, f.Z, b)
		}
	}
}

// K11's sun shafts start at the Great Hall's windows, which the game finds
// by the hall's glass (Hall.Glass). Since K6 that glass is stained glass:
// every wall of the shafts' hall, as stamped, holds it, and no lit window
// is left for the old search to find instead.
func TestTheShaftsHallsWindowsAreItsGlass(t *testing.T) {
	p := MustShipped()
	a, err := ShippedAlive()
	if err != nil {
		t.Fatal(err)
	}
	h, ok := p.HallNamed(a.Shafts.Hall)
	if !ok {
		t.Fatalf("no hall %q", a.Shafts.Hall)
	}
	if h.Glass() != world.StainedGlass {
		t.Errorf("the %s's glass is %v, want stained glass (K6)", h.Name, h.Glass())
	}
	w := new(world.World)
	const mid = 1024
	p.Stamp(w, Site{X: mid, Z: mid})
	base := p.Base()
	sides := map[string]int{}
	for x := h.Min[0]; x < h.Max[0]; x++ {
		for z := h.Min[1]; z < h.Max[1]; z++ {
			side := ""
			switch {
			case z < h.Min[1]+h.Wall:
				side = "north"
			case z >= h.Max[1]-h.Wall:
				side = "south"
			case x < h.Min[0]+h.Wall:
				side = "west"
			case x >= h.Max[0]-h.Wall:
				side = "east"
			default:
				continue
			}
			for y := h.Base; y < h.Base+h.Height; y++ {
				switch w.At(mid+x, base+y, mid+z) {
				case h.Glass():
					sides[side]++
				case world.LitWindow:
					t.Fatalf("a lit window in the %s's %s wall at %d, %d, %d", h.Name, side, x, y, z)
				}
			}
		}
	}
	if len(sides) != 4 {
		t.Errorf("the %s has glass in %d walls, want 4: %v", h.Name, len(sides), sides)
	}
}
