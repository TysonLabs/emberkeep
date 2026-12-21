package keep

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// middle is where the tests stamp the Keep: the world's middle, as the
// Heart's.
const middle = world.WorldSizeX / 2

func shippedBytes(t *testing.T) []byte {
	t.Helper()
	b, err := data.Keep.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func stamped(t *testing.T, p *Plan) *world.World {
	t.Helper()
	w := new(world.World)
	p.Stamp(w, Site{X: middle, Z: middle, Floor: 160})
	return w
}

// blocksHash hashes every stored chunk of a world.
func blocksHash(w *world.World) string {
	h := sha256.New()
	for _, c := range w.StoredChunks() {
		h.Write([]byte{byte(c[0]), byte(c[1]), byte(c[2])})
		h.Write(w.AppendChunk(nil, c[0], c[1], c[2]))
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

func TestTheShippedPlanReads(t *testing.T) {
	p, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	// The scale of docs/keep.md: the Crag 120 over the lowest land, the
	// Spire's stone 199 over the Crag, its battlements' merlons 4 more, so
	// its top block is 510, under the Heartfire's 511.
	if p.Top() != 203 || p.Crag.Height != 120 || p.Base()+p.Top()-1 != Heartfire-1 {
		t.Errorf("top %d, crag %d, highest block %d; want 203, 120 and %d", p.Top(), p.Crag.Height, p.Base()+p.Top()-1, Heartfire-1)
	}
}

// The scale sheet of docs/keep.md, on the lowest land: the Crag's cliff
// 60 m, the Spire's top 161.5 m over the land, the corner towers' stone
// 130 m, the curtain's wall-walk 30 m over the Crag, the footprint about
// 250 m across with the towers.
func TestTheKeepIsAtTheSpecsScale(t *testing.T) {
	p := MustShipped()
	const ground = LowestGround
	w := stamped(t, p)
	base := p.Base()
	highest := func(x, z int) int {
		for y := world.WorldSizeY - 1; y >= 0; y-- {
			if w.At(middle+x, y, middle+z) != world.Air {
				return y + 1
			}
		}
		return 0
	}
	metres := func(blocks int) float64 { return float64(blocks) / world.BlocksPerMetre }
	if got := metres(base - ground); got != 60 {
		t.Errorf("the Crag's cliff is %g m, want 60", got)
	}
	// The Spire's battlements: a merlon on its ring.
	spire := 0
	for x := -28; x < 28; x++ {
		for z := -88 - 28; z < -88+28; z++ {
			spire = max(spire, highest(x, z))
		}
	}
	if spire != base+203 || spire != Heartfire {
		t.Errorf("the Spire's ring is %d high, want %d, up to the Heartfire's block %d", spire, base+203, Heartfire)
	}
	if got := metres(spire - ground); got != 161.5 {
		t.Errorf("the Spire is %g m over the land, want 161.5", got)
	}
	if got := metres(base + 140 - ground); got != 130 {
		t.Errorf("a corner tower's stone is %g m over the land, want 130", got)
	}
	if top := highest(231, 0); top <= base+140 || top > base+140+26 {
		t.Errorf("the east tower's roof peaks at %d, want over %d up to %d", top, base+140, base+166)
	}
	// The curtain's wall-walk on the south side, between the parapets.
	if top := highest(60, 200); top != base+60 {
		t.Errorf("the wall-walk is at %d, want %d", top, base+60)
	}
	// The gate is open from the Crag up to 36.
	if w.At(middle, base, middle+200) != world.Air || w.At(middle, base+35, middle+200) != world.Air || w.At(middle, base+36, middle+200) == world.Air {
		t.Error("the gate is not open 36 blocks high")
	}
	// The footprint from the west tower's outside to the east's.
	west, east := 0, 0
	for x := -300; x < 300; x++ {
		if highest(x, 0) > base {
			west, east = min(west, x), max(east, x)
		}
	}
	across := east - west + 1
	if m := metres(across); m < 240 || m > 260 {
		t.Errorf("the Keep is %g m across, want about 250", m)
	}
}

// The same plan gives the same blocks, every time; and the blocks of the
// shipped plan are the ones recorded here. When this test fails because
// the generator changed what it stamps, raise generator (so saved worlds
// stamp the Keep again) and record the new hash. The hash is over the
// chunks as they are written (world.AppendChunk), so a new chunk form
// changes it too: then record the new hash and keep the generator, since
// the blocks are the same.
func TestTheShippedKeepsBlocks(t *testing.T) {
	p := MustShipped()
	a, b := blocksHash(stamped(t, p)), blocksHash(stamped(t, p))
	if a != b {
		t.Fatalf("the same plan gave other blocks: %s, then %s", a, b)
	}
	const want, wantGenerator = "53389020c2ebcb60c840c9966d3a1910", 2
	if a != want || generator != wantGenerator {
		t.Errorf("the shipped plan's blocks hash to %s with generator %d; recorded %s with generator %d", a, generator, want, wantGenerator)
	}
}

// The plan is symmetric east to west, so its blocks are: the shapes are
// worked out in whole numbers round the Keep's middle.
func TestAMirroredPlanGivesMirroredBlocks(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	base, r := p.Base(), p.Reach()
	for y := base - 2; y < base+p.Top(); y += 3 {
		for z := -r; z < r; z++ {
			for x := 0; x < r; x++ {
				if a, b := w.At(middle+x, y, middle+z), w.At(middle-1-x, y, middle+z); a != b {
					t.Fatalf("at y %d z %d: x %d is %d, x %d is %d", y, z, x, a, -1-x, b)
				}
			}
		}
	}
}

func TestAMirroredWallGivesMirroredBlocksAtCorners(t *testing.T) {
	b, err := json.Marshal(&Plan{
		Version: 1,
		Crag:    Crag{Radius: 1},
		Walls: []Wall{{
			Name: "wall", Points: [][2]int{{0, -30}, {17, -10}, {23, 8}, {0, 27}, {-23, 8}, {-17, -10}},
			Height: 8, Thickness: 5, Walk: 1, Crenel: 1,
			Gates: []Gate{{At: [2]int{0, 27}, Width: 6, Height: 4}},
		}},
		Towers: []Tower{},
		Halls:  []Hall{},
	})
	if err != nil {
		t.Fatal(err)
	}
	p, err := Read("keep.json", b)
	if err != nil {
		t.Fatal(err)
	}
	w := stamped(t, p)
	base, r := p.Base(), p.Reach()
	for y := base; y < base+p.Top(); y++ {
		for z := -r; z < r; z++ {
			for x := 0; x < r; x++ {
				if a, b := w.At(middle+x, y, middle+z), w.At(middle-1-x, y, middle+z); a != b {
					t.Fatalf("at y %d z %d: x %d is %d, x %d is %d", y, z, x, a, -1-x, b)
				}
			}
		}
	}
}

// Everything the Keep stamps is under the Heartfire's block, 511, in
// every world: the Crag's top is at the same height whatever the land
// (Base); and Outside counts exactly the columns it stamps (worldgen
// checks them against the Land's Heart).
func TestEverythingStaysInTheHeartAndUnderTheTop(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	base := p.Base()
	if base+p.Top() > Heartfire {
		t.Errorf("the Keep reaches %d, into the Heartfire's block %d", base+p.Top(), Heartfire)
	}
	r := p.Reach() + 4
	columns := map[[2]int]bool{}
	for x := -r; x < r; x++ {
		for z := -r; z < r; z++ {
			for y := 0; y < world.WorldSizeY; y++ {
				if w.At(middle+x, y, middle+z) == world.Air {
					continue
				}
				columns[[2]int{x, z}] = true
				if y >= Heartfire {
					t.Fatalf("stone at %d, %d, %d: in the Heartfire's block", x, y, z)
				}
			}
		}
	}
	if n := p.Outside(func(x, z int) bool { return columns[[2]int{x, z}] }); n != 0 {
		t.Errorf("Outside counts %d stamped columns as outside", n)
	}
	if n := p.Outside(func(x, z int) bool { return false }); n != len(columns) {
		t.Errorf("Outside counts %d columns, %d are stamped", n, len(columns))
	}
}

// Only the columns Inside allows are written: the Keep never writes
// outside the Heart.
func TestStampWritesOnlyInside(t *testing.T) {
	p := MustShipped()
	w := new(world.World)
	inside := func(x, z int) bool { return x < middle } // the west half
	p.Stamp(w, Site{X: middle, Z: middle, Floor: 160, Inside: inside})
	r := p.Reach()
	west, east := 0, 0
	for x := -r; x < r; x++ {
		for z := -r; z < r; z += 7 {
			if w.At(middle+x, p.Base()+10, middle+z) != world.Air || w.At(middle+x, p.Base()-1, middle+z) != world.Air {
				if x < 0 {
					west++
				} else {
					east++
				}
			}
		}
	}
	if west == 0 || east != 0 {
		t.Errorf("%d columns stamped in the west, %d in the east; want some, none", west, east)
	}
}

func TestRevNamesTheBlocks(t *testing.T) {
	b := shippedBytes(t)
	p := MustShipped()
	if p.Rev() != MustShipped().Rev() || len(p.Rev()) != 32 {
		t.Fatalf("Rev %q", p.Rev())
	}
	noted, err := Read("x", []byte(strings.Replace(string(b), `"note": "The Keep`, `"note": "Other words. The Keep`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if noted.Rev() != p.Rev() {
		t.Error("a change of note changed Rev")
	}
	taller, err := Read("x", []byte(strings.Replace(string(b), `"height": 60`, `"height": 62`, 1)))
	if err != nil {
		t.Fatal(err)
	}
	if taller.Rev() == p.Rev() {
		t.Error("a taller curtain kept Rev")
	}
}

func TestBadPlansAreRefused(t *testing.T) {
	good := string(shippedBytes(t))
	maxInt := int(^uint(0) >> 1)
	for _, c := range []struct{ name, from, to, want string }{
		{"no version", `"$schema_version": 1,`, ``, "no $schema_version"},
		{"other version", `"$schema_version": 1`, `"$schema_version": 2`, "$schema_version 2"},
		{"unknown field", `"crag": {"radius": 262,`, `"crag": {"radius": 262, "radios": 1,`, "radios"},
		{"missing field", `"walk": 6,`, ``, "walk"},
		{"too tall", `"height": 199`, `"height": 200`, "fit under block 511"},
		{"same name", `"name": "west tower"`, `"name": "east tower"`, `"east tower"`},
		{"unknown roof", `"roof": "brazier"`, `"roof": "dome"`, "dome"},
		{"flat tower shorter than its roof", `"height": 100, "roof": "flat", "crenel": 4, "floors": [40, 70]`, `"height": 1, "roof": "flat", "crenel": 4, "floors": []`, "height 1"},
		{"cone without height", `"roof_height": 26, "floors": [30, 70, 110]},
    {"name": "south-east`, `"floors": [30, 70, 110]},
    {"name": "south-east`, "roof_height 0"},
		{"gate off the wall", `"at": [0, 200], "width": 20`, `"at": [0, 180], "width": 20`, "not on the wall's line"},
		{"gate over the wall", `"width": 20, "height": 36`, `"width": 20, "height": 80`, "over the wall's"},
		{"walk wider than the wall", `"walk": 6`, `"walk": 12`, "wider than the wall"},
		{"floor in the roof", `"floors": [36, 72, 108, 144, 180]`, `"floors": [36, 72, 108, 144, 197]`, "floors[4]"},
		{"floor over the plan's limit", `"floors": [36, 72, 108, 144, 180]`, fmt.Sprintf(`"floors": [36, 72, 108, 144, %d]`, maxInt), "floors[4]"},
		{"floors out of order", `"floors": [36, 72, 108, 144, 180]`, `"floors": [36, 108, 72]`, "floors[2]"},
		{"ceiling over the walls", `"inside": 60`, `"inside": 79`, "over the walls' height"},
		{"windows over the ceiling", `"sill": 24`, `"sill": 40`, "over the ceiling"},
		{"windows too wide for every wall", `"windows": {"width": 8, "height": 24, "spacing": 24, "sill": 24}`, `"windows": {"width": 81, "height": 24, "spacing": 82, "sill": 24}`, "windows.width"},
		{"door on no side", `"side": "south"`, `"side": "up"`, `"up"`},
		{"negative size", `"thickness": 10`, `"thickness": -10`, "thickness -10"},
		{"an extra digit", `"radius": 28,`, `"radius": 2800,`, "radius 2800"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(good, c.from) {
				t.Fatalf("the shipped plan has no %q", c.from)
			}
			_, err := Read("keep.json", []byte(strings.Replace(good, c.from, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), "keep.json: ") {
				t.Errorf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}

func TestPositionsOutsideThePlanAreRefused(t *testing.T) {
	good := string(shippedBytes(t))
	minInt := -int(^uint(0)>>1) - 1
	for _, c := range []struct {
		name, from, to, part string
	}{
		{"wall point", `"points": [[231, 0]`, fmt.Sprintf(`"points": [[%d, 0]`, minInt), "walls[0].points[0]"},
		{"gate", `"gates": [{"at": [0, 200]`, fmt.Sprintf(`"gates": [{"at": [%d, 200]`, minInt), "walls[0].gates[0].at"},
		{"tower", `"name": "east tower", "at": [231, 0]`, fmt.Sprintf(`"name": "east tower", "at": [%d, 0]`, minInt), "towers[0].at"},
		{"hall corner", `"min": [-80, -72]`, fmt.Sprintf(`"min": [%d, -72]`, minInt), "halls[0].min"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bad := strings.Replace(good, c.from, c.to, 1)
			if bad == good {
				t.Fatalf("the shipped plan has no %q", c.from)
			}
			_, err := Read("keep.json", []byte(bad))
			if err == nil || !strings.Contains(err.Error(), c.part) {
				t.Errorf("got %v, want an error naming %s", err, c.part)
			}
		})
	}
}
