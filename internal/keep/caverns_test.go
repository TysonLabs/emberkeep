package keep

import (
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// onRock stamps the plan as the land lays it: on whole rock under the
// Crag's floor, block 160, stored as Stone alone.
func onRock(t *testing.T, p *Plan) *world.World {
	t.Helper()
	w := new(world.World)
	n, r := world.ChunkSize, p.Reach()
	for cx := (middle - r) / n; cx <= (middle+r)/n; cx++ {
		for cz := (middle - r) / n; cz <= (middle+r)/n; cz++ {
			for cy := range 160 / n {
				w.FillChunk(cx, cy, cz, world.Stone)
			}
		}
	}
	p.Stamp(w, Site{X: middle, Z: middle, Floor: 160})
	return w
}

// withoutCaverns is the plan with no caverns.
func withoutCaverns(p *Plan) *Plan {
	q := *p
	q.Caverns = nil
	return &q
}

// The great cavern under the Keep (docs/keep.md "The caverns"): the
// Underlake 16 m deep and about 150 m across, the hall 64 m high over it,
// and the Crag's rock over its roof.
func TestTheGreatCavern(t *testing.T) {
	p := MustShipped()
	w := onRock(t, p)
	at := func(x, y, z int) world.BlockID { return w.At(middle+x, p.Base()+y, middle+z) }
	for y := -180; y < -20; y++ {
		want := world.Air
		if y < -148 {
			want = world.Water
		}
		if b := at(40, y, 0); b != want {
			t.Fatalf("at 40, %d, 0 (block %d): %v, want %v", y, p.Base()+y, b, want)
		}
	}
	if !at(40, -20, 0).Solid() || !at(40, -181, 0).Solid() {
		t.Error("no roof over the hall or no bed under the lake")
	}
	wide := 0
	for x := -260; x < 260; x++ {
		if at(x, -149, 20) == world.Water {
			wide++
		}
	}
	if high := (-20 - -148) / world.BlocksPerMetre; high < 60 || wide < 260 {
		t.Errorf("the hall is %d m high and the lake %d blocks across; want 60 m or more, and 260 or more", high, wide)
	}
}

// The caverns change only the rock under the Crag: nothing within 16
// blocks of its top but the wells, and nothing past the hall but the
// tunnels from the Chasm. The Keep's courts, walls, roads and cliff stay
// as they are.
func TestTheCavernsLeaveTheKeepAsItIs(t *testing.T) {
	p := MustShipped()
	a, b := onRock(t, p), onRock(t, withoutCaverns(p))
	v := p.Caverns.layout()
	n := world.ChunkSize
	inWell := func(x, z int) bool {
		for _, wl := range p.Caverns.Wells {
			if _, _, in := wl.in(x, z); in {
				return true
			}
		}
		return false
	}
	inTunnel := func(x, z int) bool {
		for _, tn := range p.Caverns.Tunnels {
			if in, _, _ := band(tn.From, tn.To, tn.Width, x, z); in {
				return true
			}
		}
		return false
	}
	changed := 0
	for _, c := range a.StoredChunks() {
		if string(a.AppendChunk(nil, c[0], c[1], c[2])) == string(b.AppendChunk(nil, c[0], c[1], c[2])) {
			continue
		}
		for i := range n * n * n {
			wx, wy, wz := c[0]*n+i%n, c[1]*n+i/(n*n), c[2]*n+i/n%n
			if a.At(wx, wy, wz) == b.At(wx, wy, wz) {
				continue
			}
			changed++
			x, y, z := wx-middle, wy-p.Base(), wz-middle
			switch {
			case inWell(x, z), inTunnel(x, z) && y >= v.floor:
			case y >= -caveShell:
				t.Fatalf("the caverns change %d, %d, %d, within %d of the Crag's top", x, y, z, caveShell)
			case !within(2*x+1, 2*z+1, 2*(v.reach+1)):
				t.Fatalf("the caverns change %d, %d, %d, past the hall", x, y, z)
			}
		}
	}
	if changed == 0 {
		t.Fatal("the caverns change nothing")
	}
}

// Each waterfall pours from a pocket of still water over the hall's roof,
// lit round its hole with ember ore, down more than 40 m round a glowing
// core into a plunge pool, shallow over a bed of glowing ember.
func TestTheFallsPourIntoTheLake(t *testing.T) {
	p := MustShipped()
	w := onRock(t, p)
	at := func(x, y, z int) world.BlockID { return w.At(middle+x, p.Base()+y, middle+z) }
	if len(p.Caverns.Falls) != 3 {
		t.Fatalf("%d falls, want 3: north, east and west", len(p.Caverns.Falls))
	}
	for _, f := range p.Caverns.Falls {
		x, z := f.At[0]+f.Size/2-1, f.At[1] // in the water, round its glowing core
		if at(x, -149, z) != world.Water {
			t.Errorf("the fall at %v lands on %v, not the lake", f.At, at(x, -149, z))
		}
		y := -148
		for at(x, y, z) == world.Falling {
			y++
		}
		if fell := y + 148; fell < 40*world.BlocksPerMetre || at(x, y, z) != world.Water || at(x, y+pocketDeep, z).Liquid() {
			t.Errorf("the fall at %v falls %d blocks from a pocket of %v: want 80 or more, from %d of still water", f.At, fell, at(x, y, z), pocketDeep)
		}
		lit := false
		for d := -f.Size/2 - 3; d < f.Size/2+3; d++ {
			for h := -148; h < y; h++ {
				lit = lit || at(f.At[0]+d, h, f.At[1]-f.Size/2-2) == world.EmberOre
			}
		}
		if !lit {
			t.Errorf("no ember ore round the hole of the fall at %v", f.At)
		}
		if at(f.At[0]+fallCore-1, -100, f.At[1]) != world.EmberOre {
			t.Errorf("the fall at %v has no glowing core", f.At)
		}
		if bed := -148 - plungeBed - 1; at(x, bed, z) != world.EmberOre || at(x, bed+1, z) != world.Water {
			t.Errorf("the fall at %v has no glowing bed %d under its plunge pool", f.At, plungeBed)
		}
	}
}

// The Ember Root stands under the Spire, from the lake's bed to the roof,
// its seams of ember ore glowing on its face.
func TestTheEmberRootStandsUnderTheSpire(t *testing.T) {
	p := MustShipped()
	w := onRock(t, p)
	at := func(x, y, z int) world.BlockID { return w.At(middle+x, p.Base()+y, middle+z) }
	var spire [2]int
	for _, tw := range p.Towers {
		if tw.Name == "spire" {
			spire = tw.At
		}
	}
	if r := p.Caverns.Root; r == nil || r.At != spire {
		t.Fatalf("the Root is at %v, the Spire at %v", r, spire)
	}
	glow := 0
	for y := -180; y < -20; y++ {
		if !at(spire[0], y, spire[1]).Solid() {
			t.Fatalf("the Root is broken at %d", y)
		}
		for x := -16; x < 16; x++ {
			if at(spire[0]+x, y, spire[1]) == world.EmberOre {
				glow++
			}
		}
	}
	if glow < 100 {
		t.Errorf("%d blocks of ember ore on the Root across its middle, want 100 or more", glow)
	}
}

// The caverns' rough walls, stalactites and pillars still pack small
// enough to send to a keeper joining: after chunk form 4 (#436) the Keep
// has about 0.3 MB of its 25% left (docs/keep.md "Measured (K7)").
func TestTheCavernsAreCheapToSend(t *testing.T) {
	p := MustShipped()
	// What a keeper joining is sent: each chunk in its form 4 (#429).
	cost := func(w *world.World) int {
		n := 0
		var buf []byte
		for _, c := range w.StoredChunks() {
			buf = w.AppendChunk(buf[:0], c[0], c[1], c[2])
			n += len(buf)
		}
		return n
	}
	with, without := cost(onRock(t, p)), cost(onRock(t, withoutCaverns(p)))
	if more := with - without; more > 200000 {
		t.Errorf("the caverns add %d bytes to send, over 200000", more)
	} else {
		t.Logf("the caverns add %d bytes to send", more)
	}
}

// The client finds the hall's falls, for their spray, and the hall, for
// its light and haze.
func TestTheClientFindsTheHallAndItsFalls(t *testing.T) {
	p := MustShipped()
	fs := p.CaveFalls()
	if len(fs) != len(p.Caverns.Falls) {
		t.Fatalf("%d falls for the client, want %d", len(fs), len(p.Caverns.Falls))
	}
	for i, f := range fs {
		if f.Foot != -148 || f.Top <= f.Foot+80 || f.X != float64(p.Caverns.Falls[i].At[0]) {
			t.Errorf("fall %d for the client: %+v", i, f)
		}
	}
	reach, bottom, top, ok := p.Hall()
	if !ok || reach < 200 || bottom != -180 || top != -20 {
		t.Errorf("the hall for the client: reach %d, from %d to %d, ok %v", reach, bottom, top, ok)
	}
}

// Every block of ember ore the caverns lay glows into the hall: it touches
// air or water, none is buried in the rock (the land's own check stops at
// the land's lift, under the hall's roof).
func TestNoEmberIsBuriedInTheCaverns(t *testing.T) {
	p := MustShipped()
	w, before := onRock(t, p), onRock(t, withoutCaverns(p))
	reach, bottom, top, _ := p.Hall()
	buried := 0
	for x := -reach - 2; x <= reach+2; x++ {
		for z := -reach - 2; z <= reach+2; z++ {
			for y := bottom - 2; y <= top+pocketDeep+4; y++ {
				at := func(dx, dy, dz int) world.BlockID {
					return w.At(middle+x+dx, p.Base()+y+dy, middle+z+dz)
				}
				if at(0, 0, 0) != world.EmberOre || before.At(middle+x, p.Base()+y, middle+z) == world.EmberOre {
					continue // not the caverns' ore: the Crag's veins are the Crag's
				}
				open := false
				for _, d := range [6][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0}, {0, 0, 1}, {0, 0, -1}} {
					b := at(d[0], d[1], d[2])
					open = open || b == world.Air || b.Liquid()
				}
				if !open {
					if buried < 5 {
						t.Errorf("ember ore at (%d, %d, %d) from the Keep's middle and top is buried", x, y, z)
					}
					buried++
				}
			}
		}
	}
	if buried > 0 {
		t.Errorf("%d blocks of ember ore buried", buried)
	}
}
