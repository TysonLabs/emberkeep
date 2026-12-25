package main

import (
	"math"
	"os"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
	"github.com/TysonLabs/emberkeep/internal/zones"
)

// withZones has the Map show the made up zones of testdata.
func withZones(t *testing.T) *zones.Set {
	set, errs := zones.Load(os.DirFS("testdata/mapzones"))
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	pictureZones = set
	t.Cleanup(func() { pictureZones = nil })
	return set
}

// A zone's name and band are on one of its own hexagons, and one that is not
// on the land has none.
func TestZonesAreNamedOnTheirLand(t *testing.T) {
	set := withZones(t)
	g := fighter()
	labels := map[string]landLabel{}
	for _, l := range g.landLabels(mapWorld) {
		labels[l.text] = l
	}
	placed := 0
	for _, z := range set.All() {
		l, ok := labels[z.Name]
		if ok != z.Placed() {
			t.Errorf("%s: placed %v, named %v", z.Name, z.Placed(), ok)
		}
		if !ok {
			continue
		}
		placed++
		if len(l.at) < 3 {
			t.Errorf("%s has only %d places for its name", z.Name, len(l.at))
		}
		for _, at := range l.at {
			if on, _ := set.At(g.land.Grid().At(at[0], at[1])); on.ID != z.ID || l.more != z.Band() {
				t.Errorf("%s is named on %q with %q", z.Name, on.ID, l.more)
			}
		}
	}
	if placed == 0 {
		t.Error("no zone is placed")
	}
}

// The Map shows the bog where this world has it: where a new world gets it,
// elsewhere in a world made when it was elsewhere, and not at all in a world
// from before there was one (#567).
func TestTheMapShowsThisWorldsBog(t *testing.T) {
	const name = "The Bubbling Bog"
	other := hexgrid.Hex{Q: 1, R: 3}
	for what, c := range map[string]struct {
		land worldgen.Land
		at   []hexgrid.Hex
	}{
		"a new world":       {worldgen.Fresh(1, 1), []hexgrid.Hex{{Q: 3, R: 1}, {Q: 4, R: 0}, {Q: 4, R: -1}}},
		"a bog elsewhere":   {worldgen.New(1, 1).WithBog(other), []hexgrid.Hex{other}},
		"an older world":    {worldgen.New(1, 1), nil},
		"every place taken": {worldgen.New(1, worldgen.MaxPlayers), nil},
	} {
		g := fighter()
		g.land = c.land
		var on []hexgrid.Hex
		for _, l := range g.landLabels(mapWorld) {
			if l.text == name {
				for _, at := range l.at {
					on = append(on, c.land.Grid().At(at[0], at[1]))
				}
			}
		}
		if (len(on) > 0) != (c.at != nil) || slices.ContainsFunc(on, func(h hexgrid.Hex) bool { return !slices.Contains(c.at, h) }) {
			t.Errorf("%s: the bog is named on %v, want %v", what, on, c.at)
		}
		for _, h := range c.land.Hexes() {
			if z, _ := mapZones(c.land).At(h); (z.Name == name) != slices.Contains(c.at, h) {
				t.Errorf("%s: %v is in %q", what, h, z.Name)
			}
		}
	}
}

// With no zones placed the Map still tells the Keep and whose the land is.
func TestTheMapNeedsNoZones(t *testing.T) {
	pictureZones = new(zones.Set)
	t.Cleanup(func() { pictureZones = nil })
	var words []string
	for _, l := range fighter().landLabels(mapWorld) {
		words = append(words, l.text)
	}
	if !slices.Contains(words, "The Keep") || !slices.Contains(words, "Your land") {
		t.Errorf("the words are %q", words)
	}
}

// The side between two hexagons is one side long and lies between them.
func TestAHexagonsSide(t *testing.T) {
	grid := fighter().land.Grid()
	h := hexgrid.Hex{Q: 2, R: -3}
	x, z := grid.Centre(h)
	for _, n := range h.Neighbours() {
		a, b := mapEdge(grid, h, n)
		nx, nz := grid.Centre(n)
		if long := math.Hypot(a[0]-b[0], a[1]-b[1]); math.Abs(long-grid.Side) > 1e-6 {
			t.Errorf("to %v: %v long, want %v", n, long, grid.Side)
		}
		if mid := math.Hypot((a[0]+b[0])/2-(x+nx)/2, (a[1]+b[1])/2-(z+nz)/2); mid > 1e-6 {
			t.Errorf("to %v: %v from the middle between them", n, mid)
		}
	}
}

// Words are whole, in the picture and over nothing else, the first ones
// first.
func TestLabelsKeepClear(t *testing.T) {
	pic := ui.Rect{W: 400, H: 300}
	got := fitLabels([]mapLabel{
		{at: [][2]float32{{200, 100}}, w: 80, text: "first"},
		{at: [][2]float32{{230, 105}}, w: 80, text: "over the first"},
		{at: [][2]float32{{390, 200}}, w: 80, text: "cut by the rim"},
		{at: [][2]float32{{100, 200}}, w: 80, text: "over a mark"},
		{at: [][2]float32{{200, 100}, {200, 250}}, w: 80, text: "has a second place"},
	}, []ui.Rect{{X: 90, Y: 190, W: 20, H: 20}}, pic)
	if len(got) != 2 || got[0].text != "first" || got[1].at[0] != [2]float32{200, 250} {
		t.Errorf("%+v", got)
	}
}

// Whose a plot is stands in its hexagon where there is room, else right under
// it or over it, and the keeper's own land comes before all other words.
func TestAPlotsNameHasPlacesOutsideIt(t *testing.T) {
	withZones(t)
	g := fighter()
	own := g.landLabels(mapWorld)[0]
	if own.text != "Your land" {
		t.Fatalf("the first words are %q", own.text)
	}
	v, side := aMap(own.at[0][0], own.at[0][1]), g.land.Grid().Side
	if got := own.places(side, 1, v); len(got) != 4 || got[0][1] >= got[2][1] || got[1][1] >= got[0][1] || got[3][1] >= got[1][1] {
		t.Errorf("narrow words may be at %v", got)
	}
	if got := own.places(side, 5000, v); len(got) != 2 {
		t.Errorf("words too wide for it may be at %v", got)
	}
}

// A plot's name goes in the upper half of its hexagon when only that is free.
func TestAPlotsNameGoesInItsUpperHalf(t *testing.T) {
	g := fighter()
	own, side := g.landLabels(mapWorld)[0], g.land.Grid().Side
	pic := ui.Rect{W: 900, H: 480}
	// The lower places are under the foot of the picture, the one over the
	// hexagon is covered by a mark.
	v := opened(900, 480, own.at[0][0], own.at[0][1]-side*0.8)
	v.per, v.to = 0.6, 0.6
	x, y := v.at(own.at[0][0], own.at[0][1])
	below := pic.H/2 + float32(y) // the lower half's place
	pic.H = below + 2
	_, over := v.at(own.at[0][0], own.at[0][1]-side*(0.87+mapAside))
	mark := ui.Rect{X: pic.W/2 + float32(x) - mapReach, Y: 240 + float32(over) - 2*mapReach, W: 2 * mapReach, H: 2 * mapReach}
	l := mapLabel{text: own.text, w: 50}
	for _, p := range own.places(side, l.w, v) {
		l.at = append(l.at, [2]float32{pic.W/2 + p[0], 240 + p[1]})
	}
	got := fitLabels([]mapLabel{l}, []ui.Rect{mark}, pic)
	_, middle := v.at(own.at[0][0], own.at[0][1]-side*mapAside)
	if len(got) != 1 || got[0].at[0][1] >= 240+float32(middle) {
		t.Errorf("your land's name is at %+v", got)
	}
}
