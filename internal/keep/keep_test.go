package keep

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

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
		h.Write(w.AppendRuns(nil, c[0], c[1], c[2]))
	}
	return hex.EncodeToString(h.Sum(nil)[:16])
}

func TestTheShippedPlanReads(t *testing.T) {
	p, err := Shipped()
	if err != nil {
		t.Fatal(err)
	}
	// The scale of docs/keep.md: the Crag 120 over the lowest land, the
	// Spire's stone 135 over the citadel's terrace, 64 over the Crag, its
	// battlements' merlons 4 more, so its top block is 510, under the
	// Heartfire's 511.
	if p.Top() != 203 || p.Crag.Height != 120 || p.Base()+p.Top()-1 != Heartfire-1 {
		t.Errorf("top %d, crag %d, highest block %d; want 203, 120 and %d", p.Top(), p.Crag.Height, p.Base()+p.Top()-1, Heartfire-1)
	}
}

// The scale sheet of docs/keep.md, on the lowest land: the Crag's cliff
// 60 m, the Spire's top 161.5 m over the land, the corner towers' stone
// 108 m, the curtain's wall-walk 30 m over the Crag, the three rings
// climbing 16 m at a time, the guardians 43 m tall, the footprint about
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
	for x := -24; x < 24; x++ {
		for z := -90 - 24; z < -90+24; z++ {
			spire = max(spire, highest(x, z))
		}
	}
	if spire != base+203 || spire != Heartfire {
		t.Errorf("the Spire's ring is %d high, want %d, up to the Heartfire's block %d", spire, base+203, Heartfire)
	}
	if got := metres(spire - ground); got != 161.5 {
		t.Errorf("the Spire is %g m over the land, want 161.5", got)
	}
	if got := metres(base + 96 - ground); got != 108 {
		t.Errorf("a corner tower's stone is %g m over the land, want 108", got)
	}
	// Its cone, 48 high, and the iron spike on its tip.
	if top := highest(231, 0); top <= base+96+40 || top > base+96+48+finial {
		t.Errorf("the east tower's roof peaks at %d, want over %d up to %d", top, base+136, base+96+48+finial)
	}
	// The rings climb: the Hearthyard on the Crag, the middle ward's
	// court 32 over it, the citadel's court 64.
	for _, c := range []struct {
		name   string
		x, z   int
		height int
	}{{"the Hearthyard", 60, 150, 0}, {"the middle ward", 120, -50, 32}, {"the citadel", 70, -80, 64}} {
		if top := highest(c.x, c.z); top != base+c.height {
			t.Errorf("%s's ground is at %d, want %d", c.name, top, base+c.height)
		}
	}
	// The guardians: 86 blocks, 43 m, from their feet at 80 under the
	// Crag's top.
	statue := 0
	for x := 14; x < 42; x++ {
		for z := 274; z < 302; z++ {
			statue = max(statue, highest(x, z))
		}
	}
	if got := metres(statue - (base - 80)); got != 43 {
		t.Errorf("the east guardian is %g m tall, want 43", got)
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
	const want, wantGenerator = "987a7ede389d7822087c8c861db9c80a", 10
	if a != want || generator != wantGenerator {
		t.Errorf("the shipped plan's blocks hash to %s with generator %d; recorded %s with generator %d", a, generator, want, wantGenerator)
	}
}

// The plan is symmetric east to west, so its blocks are: the shapes are
// worked out in whole numbers round the Keep's middle.
func TestAMirroredPlanGivesMirroredBlocks(t *testing.T) {
	// The Hearthyard's dressing (K5) is free to differ east and west: an
	// old tree on one side, stalls on the other, and the first giant holds
	// its brazier up in its right hand.
	q := *MustShipped()
	q.Yard, q.Arches, q.Board = nil, nil, nil
	// So are the insides (K6): a stair turns one way round its tower, and
	// the pieces stand where they are put.
	q.Corridors, q.Pieces, q.shapes = nil, nil, nil
	q.Towers = nil
	for _, t := range MustShipped().Towers {
		t.Stair, t.StairWay, t.Doors = 0, "", nil
		q.Towers = append(q.Towers, t)
	}
	// So are the secrets (K8): each ward hides its own.
	q.Secrets = nil
	q.Statues = nil
	for _, st := range MustShipped().Statues {
		if st.Pose != PoseFlame {
			q.Statues = append(q.Statues, st)
		}
	}
	p := &q
	w := stamped(t, p)
	base, r := p.Base(), p.Reach()
	for y := 1; y < base+p.Top(); y += 3 {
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
		Crag:    Crag{Radius: 40},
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

func TestOpenWallSquareEndsDoNotClipInteriorStretches(t *testing.T) {
	w := Wall{
		Points:    [][2]int{{0, 0}, {10, 0}, {-10, 4}},
		Open:      true,
		Height:    3,
		Thickness: 2,
	}
	stone := map[[2]int]bool{}
	w.spans(func(x, z, y0, y1 int, b world.BlockID) {
		if b != world.Air && y0 == 0 {
			stone[[2]int{x, z}] = true
		}
	})
	if !stone[[2]int{-5, 3}] {
		t.Error("the wall's second stretch was clipped by the first stretch's square end")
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

// Reach bounds every column spans can emit: Stamp uses it to decide which
// columns to visit, so details that stand proud of a part must be included.
func TestReachContainsTheKeepsLook(t *testing.T) {
	for _, c := range []struct {
		name string
		plan Plan
	}{
		{
			name: "wall buttresses",
			plan: Plan{
				Version: version,
				Crag:    Crag{Radius: 15},
				Towers:  []Tower{},
				Halls:   []Hall{},
				Walls: []Wall{{
					Name:   "wall",
					Points: [][2]int{{10, -10}, {10, 10}, {-10, 10}, {-10, -10}},
					Height: 20, Thickness: 1, Buttress: buttressLeast,
				}},
			},
		},
		{
			name: "cone eaves",
			plan: Plan{
				Version: version,
				Crag:    Crag{Radius: 1},
				Walls:   []Wall{},
				Halls:   []Hall{},
				Towers: []Tower{{
					Name:   "tower",
					Floors: []int{},
					Radius: 2, Wall: 2, Height: 8, Roof: RoofCone, RoofHeight: 20,
				}},
			},
		},
		{
			name: "banners",
			plan: Plan{
				Version: version,
				Crag:    Crag{Radius: 1},
				Walls:   []Wall{},
				Halls:   []Hall{},
				Towers: []Tower{{
					Name:   "tower",
					Floors: []int{},
					Radius: 4, Wall: 4, Height: 40, Roof: RoofFlat, Banners: 4,
				}},
			},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(c.plan)
			if err != nil {
				t.Fatal(err)
			}
			p, err := Read("keep.json", b)
			if err != nil {
				t.Fatal(err)
			}
			r := p.Reach()
			p.spans(func(x, z, y0, y1 int, b world.BlockID) {
				if b != world.Air && y0 < y1 && (x < -r || x >= r || z < -r || z >= r) {
					t.Fatalf("span at %d, %d is outside Reach %d", x, z, r)
				}
			})
		})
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
		{"no version", `"$schema_version": 3,`, ``, "no $schema_version"},
		{"other version", `"$schema_version": 3`, `"$schema_version": 4`, "$schema_version 4"},
		{"unknown field", `"crag": {"radius": 262,`, `"crag": {"radius": 262, "radios": 1,`, "radios"},
		{"missing field", `"walk": 6,`, ``, "walk"},
		{"too tall", `"base": 64, "height": 135`, `"base": 64, "height": 136`, "fit under block 511"},
		{"same name", `"name": "west tower"`, `"name": "east tower"`, `"east tower"`},
		{"unknown roof", `"roof": "brazier"`, `"roof": "dome"`, "dome"},
		{"flat tower shorter than its roof", `"base": 64, "height": 135, "roof": "brazier"`, `"base": 64, "height": 1, "roof": "brazier"`, "height 1"},
		{"cone without height", `"roof_height": 48, "floors": [], "turrets": 4, "banners": 1},
    {"name": "south-east`, `"floors": [], "turrets": 4, "banners": 1},
    {"name": "south-east`, "roof_height 0"},
		{"wall thicker than the tower", `"radius": 20, "wall": 20, "height": 96`, `"radius": 20, "wall": 21, "height": 96`, "thicker than radius 20"},
		{"floors in a solid tower", `"radius": 20, "wall": 20, "height": 96, "roof": "cone", "roof_height": 48, "floors": []`, `"radius": 20, "wall": 20, "height": 96, "roof": "cone", "roof_height": 48, "floors": [30]`, "a solid tower"},
		{"gate off the wall", `"at": [0, 200], "width": 20`, `"at": [0, 180], "width": 20`, "not on the wall's line"},
		{"gate over the wall", `"width": 20, "height": 36`, `"width": 20, "height": 80`, "over the wall's"},
		{"walk wider than the wall", `"walk": 6`, `"walk": 12`, "wider than the wall"},
		{"floor in the roof", `"floors": [30, 60, 86, 120]`, `"floors": [30, 60, 86, 132]`, "floors[3]"},
		{"floor over the plan's limit", `"floors": [30, 60, 86, 120]`, fmt.Sprintf(`"floors": [30, 60, 86, %d]`, maxInt), "floors[3]"},
		{"floors out of order", `"floors": [30, 60, 86, 120]`, `"floors": [30, 86, 60]`, "floors[2]"},
		{"ceiling over the walls", `"inside": 44`, `"inside": 55`, "over the walls' height"},
		{"windows over the ceiling", `"sill": 16`, `"sill": 30`, "over the ceiling"},
		{"windows too wide for every wall", `"windows": {"width": 6, "height": 18, "spacing": 16, "sill": 16}`, `"windows": {"width": 57, "height": 18, "spacing": 58, "sill": 16}`, "windows.width"},
		{"door on no side", `"side": "south"`, `"side": "up"`, `"up"`},
		{"negative size", `"thickness": 10`, `"thickness": -10`, "thickness -10"},
		{"an extra digit", `"radius": 24,`, `"radius": 2400,`, "radius 2400"},
		// Part K2's shapes.
		{"chasm inside the Crag", `"outer": 310`, `"outer": 262`, "chasm: outer 262"},
		{"chasm under the world", `"floor": -148`, `"floor": -400`, "chasm: floor -400"},
		{"mist under the chasm's floor", `"mist": -118`, `"mist": -150`, "chasm: mist -150"},
		{"ledge past the Crag", `"inner": 250, "outer": 262, "from": [-27, 261]`, `"inner": 250, "outer": 263, "from": [-27, 261]`, "not a band inside the Crag"},
		{"ledge with one way", `"from": [-27, 261], "to": [27, 261]`, `"from": [-27, 261], "to": [-27, 261]`, "two ways out"},
		{"ledge with no room for its parapet", `"inner": 250, "outer": 262, "from": [-27, 261]`, `"inner": 260, "outer": 262, "from": [-27, 261]`, "no room for its parapet"},
		{"terrace of two points", `"points": [[150, -50], [75, 80], [-75, 80], [-150, -50], [-75, -180], [75, -180]]`, `"points": [[150, -50], [75, 80]]`, "3 points or more"},
		{"terrace with half a parapet", `"top": 64, "edge": 0`, `"top": 64, "edge": 2`, "a parapet needs both"},
		{"ramp too steep", `"from": [0, 0, 128], "to": [0, 32, 80]`, `"from": [0, 0, 100], "to": [0, 32, 80]`, "steeper than a block up"},
		{"ramp going nowhere", `"from": [0, 0, 128], "to": [0, 32, 80]`, `"from": [0, 0, 128], "to": [0, 32, 128]`, "the same column"},
		{"fill over its deck", `"under": "fill", "down": -2`, `"under": "fill", "down": 0`, "not under its deck"},
		{"unknown under", `"under": "fill", "down": -2`, `"under": "piles", "down": -2`, `"piles"`},
		{"land at neither end", `"land": "from"`, `"land": "middle"`, `"middle"`},
		{"covered ramp too low", `"clear": 8, "covered": true},
    {"name": "spire west walk"`, `"clear": 2, "covered": true},
    {"name": "spire west walk"`, "covered ramp needs"},
		{"statue facing up", `"facing": "south", "pedestal": -148, "width": 30},
    {"name": "west`, `"facing": "up", "pedestal": -148, "width": 30},
    {"name": "west`, `facing "up"`},
		{"pedestal over the statue", `"base": -80, "height": 86, "facing": "south", "pedestal": -148`, `"base": -80, "height": 86, "facing": "south", "pedestal": -70`, "pedestal -70"},
		// Every part stands on the stone of the Keep under it.
		{"tower in the air", `"base": 32, "foot": -32, "height": 100`, `"base": 40, "foot": -32, "height": 100`, "it stands at 40, but the stone under"},
		{"wall in the air", `"base": 64,
      "height": 32,`, `"base": 70,
      "height": 32,`, "it stands at 70, but the stone under"},
		{"hall in the air", `"base": 64,
      "height": 56,`, `"base": 0,
      "height": 56,`, "it stands at 0, but the stone under"},
		{"statue over the Chasm", `"base": -80, "height": 86, "facing": "south", "pedestal": -148`, `"base": -80, "height": 86, "facing": "south", "pedestal": -100`, "(east guardian): it stands at -100"},
		{"hearth off the Keep", `"hearth": [0, 172]`, `"hearth": [0, 500]`, "hearth: it is over no stone"},
		// Part K3's look.
		{"three turrets", `"turrets": 4, "banners": 1},
    {"name": "south-east tower"`, `"turrets": 3, "banners": 1},
    {"name": "south-east tower"`, "turrets 3"},
		{"turrets on a small tower", `"radius": 4, "wall": 4, "base": -88, "height": 40, "roof": "cone", "roof_height": 16, "floors": []`, `"radius": 4, "wall": 4, "base": -88, "height": 40, "roof": "cone", "roof_height": 16, "floors": [], "turrets": 4`, "turrets 4"},
		{"two banners", `"banners": 4`, `"banners": 2`, "banners 2"},
		{"tiles on a flat roof", `"roof": "brazier", "crenel": 4`, `"roof": "brazier", "tiles": true, "crenel": 4`, "tiles roof a cone"},
		{"buttresses too close", `"buttress": 24`, `"buttress": 3`, "buttress 3"},
		{"buttresses on an open wall", `"open": true, "base": -88,`, `"open": true, "buttress": 12, "base": -88,`, "on a closed wall"},
		{"open wall of one point", `[[-24, 259], [0, 260], [24, 259]]`, `[[-24, 259]]`, "open needs 2 points or more"},
		// Part K5's Hearthyard.
		{"statue in no pose", `"pose": "flame"`, `"pose": "dance"`, `pose "dance"`},
		{"steps that do not divide the climb", `"down": -2, "steps": 4`, `"down": -2, "steps": 5`, "steps 5"},
		{"keeper stairs with no giant steps", `"down": -2, "steps": 4, "keeper": 3`, `"down": -2, "keeper": 3`, "needs giant steps"},
		{"keeper stairs too wide", `"down": -2, "steps": 4, "keeper": 3`, `"down": -2, "steps": 4, "keeper": 9`, "room between them"},
		{"path too narrow for paving", `"to": [0, 166], "width": 14`, `"to": [0, 166], "width": 3`, "width 3"},
		{"basins with no room", `"radius": 15, "inner": 10, "middle": 6`, `"radius": 15, "inner": 7, "middle": 6`, "no room for the basins"},
		{"house with no roof", `"roof": "tiles", "door": "north", "chimney": true},
      {"name": "the weaver's house"`, `"roof": "thatch", "door": "north", "chimney": true},
      {"name": "the weaver's house"`, `roof "thatch"`},
		{"house with its door up", `"door": "west", "chimney": true}`, `"door": "up", "chimney": true}`, `door "up"`},
		{"house too narrow", `"min": [50, 172], "max": [64, 188]`, `"min": [50, 172], "max": [53, 188]`, "width (max x - min x) 3"},
		{"eaves under the upper storey", `"storey": 6, "walls": 12`, `"storey": 6, "walls": 9`, "walls 9"},
		{"tree shorter than its crown", `"height": 38, "crown": 12`, `"height": 20, "crown": 12`, "height 20"},
		{"prop of no kind", `"kind": "stall", "at": [32, 166]`, `"kind": "cannon", "at": [32, 166]`, `kind "cannon"`},
		{"hanging into the ground", `"top": 56, "length": 30`, `"top": 56, "length": 60`, "under the ground"},
		{"arch with no dungeon", `"dungeon": "root_cellar"`, `"dungeon": ""`, "no dungeon"},
		{"two arches for a dungeon", `"dungeon": "glasshouse"`, `"dungeon": "root_cellar"`, "a second arch"},
		{"arch too low for its head", `"width": 14, "height": 24, "depth": 16, "sealed"`, `"width": 14, "height": 8, "depth": 16, "sealed"`, "height 8"},
		{"board facing up", `"board": {"at": [16, 131], "facing": "south"}`, `"board": {"at": [16, 131], "facing": "up"}`, `facing "up"`},
		// Part K7's caverns.
		{"caverns in version 2", `"$schema_version": 3`, `"$schema_version": 2`, "caverns are in version 3"},
		{"a hall by the cliff", `"radius": 200, "rough": 12}`, `"radius": 240, "rough": 12}`, "within 16 of the Crag's cliff"},
		{"layers apart", `{"y": [-116, -84], "radius": 180`, `{"y": [-110, -84], "radius": 180`, "not on the layer under it"},
		{"water up high", `"radius": 200, "rough": 12}`, `"radius": 200, "rough": 12, "water": true}`, "only the lowest layer may be water"},
		{"a fall on the island", `{"at": [0, -130], "size": 12}`, `{"at": [0, -90], "size": 12}`, "does not land in the lake"},
		{"a fall on the shore", `{"at": [130, 0], "size": 12}`, `{"at": [170, 0], "size": 12}`, "does not land in the lake"},
		{"an odd fall", `{"at": [130, 0], "size": 12}`, `{"at": [130, 0], "size": 11}`, "size 11 is not even"},
		{"a well in the lake", `{"at": [146, 84], "size": 12}`, `{"at": [80, 100], "size": 12}`, "its foot is in the lake"},
		{"a well outside the hall", `{"at": [146, 84], "size": 12}`, `{"at": [0, 226], "size": 12}`, "its middle is not in the hall"},
		{"an odd well", `{"at": [146, 84], "size": 12}`, `{"at": [146, 84], "size": 13}`, "size 13 is not even"},
		{"a tunnel to nowhere", `"to": [127, -127]`, `"to": [180, -180]`, "is not in the hall"},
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

func TestAWellMustStayInsideTheCrag(t *testing.T) {
	p := *MustShipped()
	c := *p.Caverns
	p.Caverns = &c
	c.Layers = append([]CaveLayer(nil), c.Layers...)
	c.Layers[0].Water = false
	c.Islands, c.Falls, c.Bridges = nil, nil, nil
	c.Wells = []Well{{Size: 400}}
	b, err := json.Marshal(&p)
	if err != nil {
		t.Fatal(err)
	}
	_, err = Read("keep.json", b)
	if err == nil || !strings.Contains(err.Error(), "caverns.wells[0]: it comes within 16 of the Crag's cliff") {
		t.Fatalf("got %v, want an error keeping the well inside the Crag", err)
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
		{"hall corner", `"min": [-50, -66]`, fmt.Sprintf(`"min": [%d, -66]`, minInt), "halls[0].min"},
		{"ledge", `"from": [-27, 261], "to": [27, 261]`, fmt.Sprintf(`"from": [-27, %d], "to": [27, 261]`, minInt), "ledges[0].from"},
		{"terrace point", `"points": [[150, -50]`, fmt.Sprintf(`"points": [[150, %d]`, minInt), "terraces[0].points[0]"},
		{"ramp end", `"from": [0, -112, 318]`, fmt.Sprintf(`"from": [0, -112, %d]`, minInt), "ramps[0].from"},
		{"ramp height", `"from": [0, -112, 318]`, fmt.Sprintf(`"from": [0, %d, 318]`, minInt), "ramps[0]: from y"},
		{"statue", `"at": [28, 288]`, fmt.Sprintf(`"at": [%d, 288]`, minInt), "statues[0].at"},
		{"hearth", `"hearth": [0, 172]`, fmt.Sprintf(`"hearth": [0, %d]`, minInt), "hearth"},
		{"chasm floor", `"floor": -148`, fmt.Sprintf(`"floor": %d`, minInt), "chasm"},
		{"wall base", `"base": 32,
      "height": 40,`, fmt.Sprintf(`"base": %d,
      "height": 40,`, minInt), "walls[1]"},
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

// A plan of version 1 (part K1's, with no part K2 shapes) still reads: the
// parts of version 2 are all optional, and a part's base is 0, the Crag's
// top, as in version 1.
func TestAVersionOnePlanReads(t *testing.T) {
	v1 := `{
  "$schema_version": 1,
  "note": "A K1 plan.",
  "crag": {"radius": 100, "height": 120},
  "walls": [{"name": "curtain", "points": [[60, 0], [0, 60], [-60, 0], [0, -60]], "height": 30, "thickness": 6, "walk": 4, "crenel": 3, "gates": []}],
  "towers": [{"name": "spire", "at": [0, 0], "radius": 10, "wall": 3, "height": 60, "roof": "cone", "roof_height": 20, "floors": [30]}],
  "halls": []
}`
	p, err := Read("v1.json", []byte(v1))
	if err != nil {
		t.Fatal(err)
	}
	if p.Chasm != nil || len(p.Ramps) != 0 || p.Walls[0].Base != 0 || p.Towers[0].Base != 0 {
		t.Errorf("the version 1 plan read as %+v", p)
	}
}

func TestFootingUsesTheGroundThatIsActuallyStamped(t *testing.T) {
	plan := func(base int, terraces []Terrace, ledges []Ledge) []byte {
		t.Helper()
		b, err := json.Marshal(Plan{
			Version:  2,
			Crag:     Crag{Radius: 30},
			Ledges:   ledges,
			Terraces: terraces,
			Walls: []Wall{{
				Name: "wall", Points: [][2]int{{9, 9}, {11, 11}}, Open: true,
				Base: base, Height: 3, Thickness: 1,
			}},
			Towers: []Tower{},
			Halls:  []Hall{},
		})
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	ledge := func(name string, floor int) Ledge {
		return Ledge{Name: name, Inner: 5, Outer: 15, From: [2]int{1, 0}, To: [2]int{0, 1}, Y: [2]int{floor, floor}}
	}

	t.Run("overlapping ledges keep the lowest cut", func(t *testing.T) {
		_, err := Read("keep.json", plan(-5, nil, []Ledge{ledge("lower", -10), ledge("higher", -5)}))
		if err == nil || !strings.Contains(err.Error(), "stands at -5") || !strings.Contains(err.Error(), "at -10") {
			t.Fatalf("got %v, want the floating wall refused over the floor at -10", err)
		}
	})

	t.Run("a terrace restores stone over a ledge", func(t *testing.T) {
		terrace := Terrace{Name: "court", Points: [][2]int{{5, 5}, {15, 5}, {15, 15}, {5, 15}}, Top: 5}
		if _, err := Read("keep.json", plan(5, []Terrace{terrace}, []Ledge{ledge("cut", -10)})); err != nil {
			t.Fatalf("a wall on the stamped terrace was refused: %v", err)
		}
	})
}

func TestRampLandEndUsesTheGroundBeforeTheKeepChangesIt(t *testing.T) {
	p := &Plan{
		Crag: Crag{Radius: 30},
		Ramps: []Ramp{{
			Name: "road", From: [3]int{0, -87, 0}, To: [3]int{10, -87, 0},
			Width: 3, Clear: 3, Land: LandFrom,
		}},
	}
	w := new(world.World)
	const ground = 100
	w.Set(middle, ground, middle, world.Stone)
	p.Stamp(w, Site{X: middle, Z: middle})

	// The ramp clears headroom from the original surface at ground+1. If
	// Stamp reads the land lazily, the Crag has raised this column to Base
	// by then and the ramp instead starts near the Crag's top.
	if got := w.At(middle, ground+1, middle); got != world.Air {
		t.Errorf("block over the original land is %v, want air cleared by the ramp", got)
	}
}

func TestHugeRampCoordinatesAreRefusedWithoutHanging(t *testing.T) {
	if strconv.IntSize < 64 {
		t.Skip("the overflowing slope calculation needs 64-bit ints")
	}
	hugeX, hugeY := int64(3_000_000_000), int64(3_037_000_499)
	b, err := json.Marshal(Plan{
		Version: 2,
		Crag:    Crag{Radius: 30},
		Walls: []Wall{{
			Name: "wall", Points: [][2]int{{-5, -5}, {5, -5}, {0, 5}},
			Height: 3, Thickness: 1,
		}},
		Towers: []Tower{},
		Halls:  []Hall{},
		Ramps: []Ramp{{
			Name: "huge", From: [3]int{0, 0, 0}, To: [3]int{int(hugeX), int(hugeY), 0}, Width: 3,
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() {
		_, err := Read("keep.json", b)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "ramps[0].to") {
			t.Fatalf("got %v, want an error naming ramps[0].to", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Read hung while checking out-of-range ramp coordinates")
	}
}

// Where the Chasm cuts through the land's water, its wall is closed with
// stone at the water's height, so the water stays where the land put it;
// where there is no water, the Chasm stays open.
func TestTheChasmBanksTheLandsWater(t *testing.T) {
	p := MustShipped()
	w := new(world.World)
	out := p.Chasm.Outer
	// A lake on sand due east, just outside the Chasm, 2 deep at blocks
	// 184 and 185, with its bed reaching into the Chasm's ring.
	for x := out - 6; x < out+6; x++ {
		for z := -3; z < 3; z++ {
			for y := 170; y < 184; y++ {
				w.Set(middle+x, y, middle+z, world.Sand)
			}
			if x >= out {
				w.Set(middle+x, 184, middle+z, world.Water)
				w.Set(middle+x, 185, middle+z, world.Water)
			}
		}
	}
	p.Stamp(w, Site{X: middle, Z: middle, Floor: 160})
	for _, y := range []int{184, 185} {
		if b := w.At(middle+out-1, y, middle); b != world.Stone {
			t.Errorf("the Chasm's wall next to the water at %d is %v, want stone", y, b)
		}
		if b := w.At(middle+out, y, middle); b != world.Water {
			t.Errorf("the lake at %d is %v, want water", y, b)
		}
	}
	if b := w.At(middle+out-1, 186, middle); b != world.Air {
		t.Errorf("over the water the Chasm is %v, want air", b)
	}
	if b := w.At(middle+out-1, 183, middle); b != world.Air {
		t.Errorf("under the water the Chasm is %v, want air", b)
	}
}

// topAt gives the height of the highest solid block of a column, from the
// Crag's top, searching from up to down.
func topAt(w *world.World, p *Plan, x, z, up, down int) int {
	for y := p.Base() + up; y > p.Base()+down; y-- {
		if w.At(middle+x, y, middle+z).Solid() {
			return y - p.Base()
		}
	}
	return down
}

// The middle ward's stair climbs in giant steps, Steps blocks high, in its
// middle, and a keeper's stair climbs beside them at a block a step, so a
// keeper never needs to jump more than a block (K5, #429).
func TestTheGreatStairHasGiantStepsAndKeeperStairs(t *testing.T) {
	p := MustShipped()
	var r Ramp
	for _, ramp := range p.Ramps {
		if ramp.Name == "middle ward stair" {
			r = ramp
		}
	}
	if r.Steps == 0 || r.Keeper == 0 {
		t.Fatalf("the middle ward stair has steps %d and keeper stairs %d", r.Steps, r.Keeper)
	}
	w := stamped(t, p)
	from, to := r.To[2]+2, r.From[2]-4
	giant := 0
	for z := from; z < to; z++ {
		a, b := topAt(w, p, 0, z, 60, -10), topAt(w, p, 0, z+1, 60, -10)
		switch {
		case a-b == r.Steps:
			giant++
		case a != b:
			t.Errorf("in the middle the stair goes from %d to %d at z %d", b, a, z)
		}
		for _, x := range []int{-r.Width/2 + 3, r.Width/2 - 3} {
			a, b := topAt(w, p, x, z, 60, -10), topAt(w, p, x, z+1, 60, -10)
			if a-b > 1 || a < b {
				t.Errorf("the keeper stair at x %d goes from %d to %d at z %d", x, b, a, z)
			}
		}
	}
	if giant < 6 {
		t.Errorf("the stair has %d giant steps", giant)
	}
}

// The Hearthyard's fountain holds its water at rest: no water is next to
// air, beside it or under it, so it never flows out (K5).
func TestTheFountainsWaterIsAtRest(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	f := p.Yard.Fountains[0]
	wet := 0
	for x := f.At[0] - f.Radius; x < f.At[0]+f.Radius; x++ {
		for z := f.At[1] - f.Radius; z < f.At[1]+f.Radius; z++ {
			for y := p.Base() - 6; y < p.Base()+4; y++ {
				if w.At(middle+x, y, middle+z) != world.Water {
					continue
				}
				wet++
				for _, n := range [][3]int{{1, 0, 0}, {-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {0, -1, 0}} {
					if w.At(middle+x+n[0], y+n[1], middle+z+n[2]) == world.Air {
						t.Fatalf("water at %d, %d, %d is next to air", x, y-p.Base(), z)
					}
				}
			}
		}
	}
	if wet == 0 {
		t.Error("the fountain has no water")
	}
}

// The first giant holds up a brazier of embers over the fountain (K5).
func TestTheFirstGiantHoldsUpItsEmbers(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	var st Statue
	for _, s := range p.Statues {
		if s.Pose == PoseFlame {
			st = s
		}
	}
	if st.Name == "" {
		t.Fatal("no statue holds the flame")
	}
	embers, iron := 0, 0
	for x := st.At[0] - 20; x < st.At[0]+20; x++ {
		for z := st.At[1] - 20; z < st.At[1]+20; z++ {
			for y := p.Base() + st.Base + st.Height/2; y < p.Base()+st.Base+st.Height+2; y++ {
				switch w.At(middle+x, y, middle+z) {
				case world.Embers:
					embers++
				case world.Iron:
					iron++
				}
			}
		}
	}
	if embers == 0 || iron == 0 {
		t.Errorf("the giant's brazier has %d embers and %d iron", embers, iron)
	}
}

// A hollow tower with a stair (K6) is climbed: every step of its stair has
// a keeper's headroom over it, each step is at most a block from a step
// of the next column of the lane, and its doors are open (#430).
func TestATowerStairIsClimbed(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	climbed := 0
	for _, tw := range p.Towers {
		if tw.Stair == 0 {
			continue
		}
		climbed++
		in := 2 * (tw.Radius - tw.Wall)
		// A floor's top is ground to walk on under the stair, not a step.
		floor := map[int]bool{0: true}
		for _, f := range tw.Floors {
			floor[f+floorThick] = true
		}
		steps := map[[2]int][]int{}
		for x := tw.At[0] - tw.Radius; x < tw.At[0]+tw.Radius; x++ {
			for z := tw.At[1] - tw.Radius; z < tw.At[1]+tw.Radius; z++ {
				dx, dz := 2*(x-tw.At[0])+1, 2*(z-tw.At[1])+1
				if !within(dx, dz, in) || within(dx, dz, in-2*stairLane) {
					continue
				}
				for y := 0; y < tw.Height; y++ {
					at := p.Base() + tw.Base + y
					if w.At(middle+x, at-1, middle+z).Solid() && !w.At(middle+x, at, middle+z).Solid() {
						steps[[2]int{x, z}] = append(steps[[2]int{x, z}], y)
						for h := 0; h < headroom && !floor[y]; h++ {
							if b := w.At(middle+x, at+h, middle+z); b.Solid() {
								t.Errorf("%s: a step at %d, %d, %d has %v over it", tw.Name, x, y, z, b)
							}
						}
					}
				}
			}
		}
		for c, ys := range steps {
			for _, n := range [][2]int{{1, 0}, {0, 1}} {
				next, ok := steps[[2]int{c[0] + n[0], c[1] + n[1]}]
				if !ok {
					continue
				}
				for _, y := range ys {
					best := 1 << 30
					for _, y2 := range next {
						best = min(best, abs(y-y2))
					}
					if best > 1 {
						t.Errorf("%s: the step at %v, height %d, is %d from the next column's", tw.Name, c, y, best)
					}
				}
			}
		}
		for _, d := range tw.Doors {
			fx, fz := facingAxes(d.Way)
			x, z := tw.At[0]+fx*(tw.Radius-1), tw.At[1]+fz*(tw.Radius-1)
			for y := d.Y; y < d.Y+headroom; y++ {
				if b := w.At(middle+x, p.Base()+tw.Base+y, middle+z); b.Solid() {
					t.Errorf("%s: its %s door is shut by %v at %d", tw.Name, d.Way, b, y)
				}
			}
		}
	}
	if climbed == 0 {
		t.Fatal("no tower has a stair")
	}
}

// The insides' pieces are all read, and the 20 first pieces are used.
func TestTheFirstPiecesAreStamped(t *testing.T) {
	p := MustShipped()
	files := map[string]bool{}
	for i, pc := range p.Pieces {
		if p.shapes[i] == nil {
			t.Errorf("piece %q has no shape", pc.Name)
		}
		files[pc.File] = true
	}
	if len(files) < 20 {
		t.Errorf("the plan uses %d pieces' files, want the first 20", len(files))
	}
	w := stamped(t, p)
	for i, pc := range p.Pieces {
		// Each run of a piece that is not turned is where the piece is
		// put, as it is in the piece. (A later piece may stand on an
		// earlier one's place; none of the shipped ones do.)
		if pc.Turn != 0 || p.shapes[i] == nil {
			continue
		}
		for _, r := range p.shapes[i].runs {
			for y := r.y0; y < r.y1; y++ {
				if got := w.At(middle+pc.At[0]+r.x, p.Base()+pc.At[1]+y, middle+pc.At[2]+r.z); got != r.b {
					t.Fatalf("piece %q: %v at %d, %d, %d of it, want %v", pc.Name, got, r.x, y, r.z, r.b)
				}
			}
		}
	}
}

// The Heartfire burns over the Spire, the tower with the brazier, and the
// Crag's reach holds the Keep's towers, walls and halls (#369 K4: the far
// view is made of the columns within it).
func TestTheHeartfireIsOnTheSpireAndTheKeepIsInTheCragsReach(t *testing.T) {
	p := MustShipped()
	x, z, ok := p.HeartfireAt()
	if !ok || x != 0 || z != -90 {
		t.Errorf("the Heartfire is at %d, %d (%v), want over the Spire at 0, -90", x, z, ok)
	}
	reach := float64(p.CragReach())
	if reach != float64(p.Crag.Radius+cragOut) {
		t.Errorf("the Crag's reach is %v", reach)
	}
	in := func(what string, x, z, out float64) {
		if math.Hypot(x, z)+out > reach {
			t.Errorf("%s reaches %.0f from the middle, past the Crag's reach %v", what, math.Hypot(x, z)+out, reach)
		}
	}
	for _, tw := range p.Towers {
		in(tw.Name, float64(tw.At[0]), float64(tw.At[1]), float64(tw.Radius+2))
	}
	for _, w := range p.Walls {
		for _, pt := range w.Points {
			in(w.Name, float64(pt[0]), float64(pt[1]), float64(w.Thickness+buttressDeep))
		}
	}
	for _, h := range p.Halls {
		in(h.Name, float64(h.Min[0]), float64(h.Min[1]), 0)
		in(h.Name, float64(h.Max[0]), float64(h.Max[1]), 0)
	}
	if _, _, ok := (&Plan{}).HeartfireAt(); ok {
		t.Error("a plan with no brazier has a Heartfire")
	}
}

// No house has anything in its doorway: the doorway's two columns are
// open for its four blocks of height, and so are the columns before it
// and behind it. A chimney stood in five front doors once (#459): a house
// with its door in the gable where the chimney goes has its chimney at
// the other gable.
func TestNoHousesDoorwayIsFilled(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	chimneys := 0
	for _, h := range p.Yard.Houses {
		step := [2]int{}
		switch h.Door {
		case "north":
			step[1] = -1
		case "south":
			step[1] = 1
		case "west":
			step[0] = -1
		default:
			step[0] = 1
		}
		doors := 0
		for x := h.Min[0]; x < h.Max[0]; x++ {
			for z := h.Min[1]; z < h.Max[1]; z++ {
				if !h.DoorAt(x, z) {
					continue
				}
				doors++
				for d := -1; d <= 2; d++ { // behind the doorway, in it, and two before it
					for y := 0; y < 4; y++ {
						wx, wy, wz := middle+x+d*step[0], p.Base()+h.Base+y, middle+z+d*step[1]
						if b := w.At(wx, wy, wz); b != world.Air {
							t.Errorf("%s: %v is in its doorway, %d out from the wall and %d up", h.Name, b, d, y)
						}
					}
				}
			}
		}
		if doors != 2 {
			t.Errorf("%s: its doorway has %d columns, want 2", h.Name, doors)
		}
		if !h.Chimney {
			continue
		}
		chimneys++
		// The chimney is there, at a gable: stone from the ground up.
		cx, cz := h.Stack()
		for y := 0; y < h.Walls; y++ {
			if b := w.At(middle+cx, p.Base()+h.Base+y, middle+cz); b != world.KeepStone {
				t.Fatalf("%s: its chimney has %v %d up, want stone", h.Name, b, y)
			}
		}
	}
	if chimneys < 8 {
		t.Errorf("%d houses have a chimney: the plan has lost them", chimneys)
	}
}
