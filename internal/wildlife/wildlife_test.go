package wildlife

import (
	"github.com/TysonLabs/emberkeep/internal/keep"
	"math"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestTheBuiltInFileReads(t *testing.T) {
	b, err := os.ReadFile("../../data/" + File)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Read(File, b); err != nil {
		t.Fatal(err)
	}
	if len(Built().Kinds) == 0 {
		t.Fatal("no kinds")
	}
}

// edited gives the built-in file with one text replaced.
func edited(t *testing.T, from, to string) []byte {
	t.Helper()
	b, err := os.ReadFile("../../data/" + File)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if !strings.Contains(s, from) {
		t.Fatalf("the file has no %q", from)
	}
	return []byte(strings.Replace(s, from, to, 1))
}

func TestMistakesAreRefused(t *testing.T) {
	for _, c := range []struct{ name, from, to, want string }{
		{"no animals drawn", `"visible_cap": 40`, `"visible_cap": 0`, "visible_cap"},
		{"drawn past the reach", `"draw_blocks": 60`, `"draw_blocks": 200`, "draw_blocks"},
		{"an unknown move", `"move": "hop"`, `"move": "swoop"`, "move"},
		{"an unknown habitat", `"habitats": ["meadow"]`, `"habitats": ["moon"]`, "habitat"},
		{"a rabbit on a perch", `"habitats": ["meadow"]`, `"habitats": ["perch"]`, "flying"},
		{"an unknown time", `"when": "day"`, `"when": "noon"`, "when"},
		{"a group of none", `"group_min": 1`, `"group_min": 0`, "group_min"},
		{"wary nearer than shy", `"wary_blocks": 14`, `"wary_blocks": 1`, "shy_blocks"},
		{"a colour that is not one", `"colour": "#d8ccb8"`, `"colour": "beige"`, "colour"},
		{"a box of five numbers", `"box": [-4, 2, -2, 2, 6, 2]`, `"box": [-4, 2, -2, 2, 6]`, "box"},
		{"a box inside out", `"box": [-4, 2, -2, 2, 6, 2]`, `"box": [4, 2, -2, 2, 6, 2]`, "box"},
		{"two bodies", `"role": "head"`, `"role": "body"`, "body"},
		{"an unknown role", `"role": "head"`, `"role": "horn"`, "role"},
		{"a misspelt field", `"glows"`, `"glow"`, "glow"},
		{"another version", `"$schema_version": 1`, `"$schema_version": 2`, "$schema_version"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := Read(File, edited(t, c.from, c.to))
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.HasPrefix(err.Error(), File) {
				t.Fatalf("got %v, want an error about %s that names the file", err, c.want)
			}
		})
	}
}

// valley is a generated world shared by the tests: it takes a moment to
// make.
var valley = sync.OnceValues(func() (worldgen.Land, *world.World) {
	l := worldgen.New(7, 2)
	return l, l.Generate()
})

// heartLand is a place in the Heart's open land, south of the Keep's Crag
// and past the Rim Road (docs/keep.md): the land the tests look round.
const heartLand = 360

// landTerrain is the land as the game gives it: no animals in the fog.
// Its centre is in the Heart's open land south of the Keep, so the cells
// in reach are land, not the Keep's stone.
func landTerrain() (Terrain, [3]float64) {
	l, w := valley()
	x, z := float64(world.WorldSizeX)/2, float64(world.WorldSizeZ)/2+heartLand
	return Terrain{W: w, Allowed: func(x, z int) bool { return l.Mist(float64(x)+0.5, float64(z)+0.5) == 0 }},
		[3]float64{x, float64(l.Ground(int(x), int(z))), z}
}

// filled gives a herd with every cell in reach placed.
func filled(seed uint32, night bool) *Herd {
	land, centre := landTerrain()
	h := New(Built(), seed)
	h.SetNight(night)
	h.SpawnPerFrame = 0
	h.place(land, centre)
	return h
}

func positions(h *Herd) map[[3]float64]string {
	out := map[[3]float64]string{}
	h.each(func(a *Animal) { out[a.Pos] = a.Kind.ID })
	return out
}

func TestTheSameSeedPlacesTheSameAnimals(t *testing.T) {
	a, b := positions(filled(7, false)), positions(filled(7, false))
	if len(a) < 10 {
		t.Fatalf("only %d animals near the heart", len(a))
	}
	if len(a) != len(b) {
		t.Fatalf("%d animals, then %d", len(a), len(b))
	}
	for p, k := range a {
		if b[p] != k {
			t.Fatalf("a %s at %v the first time, %q the second", k, p, b[p])
		}
	}
	other := positions(filled(8, false))
	same := 0
	for p := range other {
		if a[p] != "" {
			same++
		}
	}
	if same == len(a) {
		t.Fatal("another seed placed the same animals")
	}
}

func TestEveryAnimalIsInItsHabitatAndOutOfTheFog(t *testing.T) {
	land, _ := landTerrain()
	l, _ := valley()
	for _, night := range []bool{false, true} {
		kinds := map[string]int{}
		filled(7, night).each(func(a *Animal) {
			kinds[a.Kind.ID]++
			x, z := int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[2]))
			if l.Mist(float64(x)+0.5, float64(z)+0.5) != 0 {
				t.Errorf("a %s in the fog at %v", a.Kind.ID, a.Pos)
			}
			fits := false
			for _, h := range a.Kind.Habitats {
				_, ok := land.fits(h, x, z)
				fits = fits || ok
			}
			if !fits {
				t.Errorf("a %s at %v, out of its habitats %v", a.Kind.ID, a.Pos, a.Kind.Habitats)
			}
			if a.Kind.Share(map[bool]float64{true: midnight, false: noon}[night], night) == 0 {
				t.Errorf("a %s out at night=%v", a.Kind.ID, night)
			}
		})
		t.Logf("night=%v: %v", night, kinds)
	}
}

func TestTheNightHasItsOwnAnimals(t *testing.T) {
	count := func(night bool) map[string]int {
		n := map[string]int{}
		filled(7, night).each(func(a *Animal) { n[a.Kind.ID]++ })
		return n
	}
	day, night := count(false), count(true)
	if day["firefly"] != 0 || day["owl"] != 0 {
		t.Errorf("by day: %v", day)
	}
	if night["rabbit"] != 0 || night["butterfly"] != 0 || night["songbird"] != 0 {
		t.Errorf("by night: %v", night)
	}
	if night["firefly"] == 0 || day["rabbit"]+day["butterfly"] == 0 {
		t.Errorf("by day %v, by night %v: each time has its own", day, night)
	}
}

// meadow is a flat world of grass, with a pond at x 40 to 50, and the
// kind given placed at (20, 20).
func meadow(t *testing.T, id string) (Terrain, *Animal) {
	t.Helper()
	w := new(world.World)
	for x := 0; x < 64; x++ {
		for z := 0; z < 64; z++ {
			w.Set(x, 9, z, world.Grass)
			if x >= 40 && x < 50 {
				w.Set(x, 7, z, world.Stone)
				w.Set(x, 8, z, world.Water)
				w.Set(x, 9, z, world.Water)
			}
		}
	}
	land := Terrain{W: w}
	t2 := Built()
	for i := range t2.Kinds {
		if k := &t2.Kinds[i]; k.ID == id {
			return land, newAnimal(k, i, land.Column(20, 20), 20, 20, 1)
		}
	}
	t.Fatalf("no kind %s", id)
	return land, nil
}

func run(land Terrain, a *Animal, k Keeper, seconds float64) {
	const dt = 1.0 / 60
	for s := 0.0; s < seconds && !a.Gone; s += dt {
		a.update(land, k, k.Speed > Built().RunningBlocksS, dt)
	}
}

func across(a *Animal, k Keeper) float64 { return math.Hypot(a.Pos[0]-k.Pos[0], a.Pos[2]-k.Pos[2]) }

func TestACalmKeeperMayComeCloseAndARunningOneFrightens(t *testing.T) {
	land, a := meadow(t, "rabbit")
	keeper := Keeper{Pos: [3]float64{a.Pos[0] + 8, 10, a.Pos[2]}, Speed: 9} // a walk, 8 blocks off
	run(land, a, keeper, 0.5)
	if a.st == fleeing {
		t.Fatal("the rabbit fled from a walking keeper 8 blocks away")
	}
	keeper.Speed = 14 // a sprint
	before := across(a, keeper)
	run(land, a, keeper, 1)
	if a.st != fleeing && across(a, keeper) < before+4 {
		t.Fatalf("the rabbit stayed %.1f blocks from a running keeper (was %.1f)", across(a, keeper), before)
	}
	if across(a, keeper) < before+4 {
		t.Fatalf("the rabbit got only %.1f blocks away (was %.1f)", across(a, keeper), before)
	}
	// Close by, even a walk frightens it.
	land, a = meadow(t, "rabbit")
	keeper = Keeper{Pos: [3]float64{a.Pos[0] + 2, 10, a.Pos[2]}, Speed: 0}
	run(land, a, keeper, 0.1)
	if a.st != fleeing {
		t.Fatal("the rabbit stayed beside a keeper 2 blocks away")
	}
}

func TestAHopEndsOnTheGround(t *testing.T) {
	land, a := meadow(t, "rabbit")
	keeper := Keeper{Pos: [3]float64{a.Pos[0] + 2, 10, a.Pos[2]}}
	run(land, a, keeper, 3)
	if a.st != idle {
		t.Fatalf("the rabbit is still %v after its flight", a.st)
	}
	run(land, a, Keeper{Pos: [3]float64{1000, 10, 1000}}, 0.5)
	if a.Pos[1] != 10 || a.hop != 0 {
		t.Fatalf("at rest the rabbit is at height %.2f, hop %.2f: want 10, 0", a.Pos[1], a.hop)
	}
}

func TestAFrogDivesIntoThePond(t *testing.T) {
	land, a := meadow(t, "frog")
	a.Pos[0], a.home[0] = 38.5, 38.5 // on the bank
	keeper := Keeper{Pos: [3]float64{36.5, 10, a.Pos[2]}}
	run(land, a, keeper, 3)
	if !a.Gone {
		t.Fatalf("the frog is at %v, not in the pond", a.Pos)
	}
}

func TestAGroundAnimalCannotSkipAColumnOfFog(t *testing.T) {
	land, a := meadow(t, "deer")
	// A deer fleeing for the longest dt the game passes wildlife covers
	// 1.1 blocks. Put a one-column strip of fog between its start and end.
	a.Pos[0], a.Pos[2], a.Yaw, a.st = 20.95, 20.5, 0, fleeing
	land.Allowed = func(x, z int) bool { return x != 21 }
	a.step(land, a.Kind.FleeSpeedBlocksS*0.1)
	if a.Pos[0] >= 21 {
		t.Fatalf("the deer crossed the fog column to x %.2f", a.Pos[0])
	}
}

func TestBirdsTakeOffTogetherAndFlyAway(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 32; x++ {
		for z := 0; z < 32; z++ {
			w.Set(x, 9, z, world.Grass)
		}
	}
	for y := 10; y < 14; y++ {
		for x := 10; x < 16; x++ {
			w.Set(x, y, 10, world.Brick) // a wall
		}
	}
	land := Terrain{W: w}
	if c := land.Column(12, 10); c.Perch != 14 {
		t.Fatalf("the wall's perch is %d, want 14", c.Perch)
	}
	if c := land.Column(5, 5); c.Perch != 0 {
		t.Fatalf("open grass is a perch at %d", c.Perch)
	}
	t2 := Built()
	var k *Kind
	index := 0
	for i := range t2.Kinds {
		if t2.Kinds[i].ID == "songbird" {
			k, index = &t2.Kinds[i], i
		}
	}
	g := &group{}
	for x := 10; x < 14; x++ {
		g.animals = append(g.animals, newAnimal(k, index, land.Column(x, 10), x, 10, uint64(x)))
	}
	far := Keeper{Pos: [3]float64{12, 10, 30}, Speed: 9}
	for i := 0; i < 60; i++ {
		g.update(land, far, false, 1.0/60)
	}
	for _, a := range g.animals {
		if a.st != idle || a.Pos[1] != 14 {
			t.Fatalf("a bird left its perch with nobody near: %v at %v", a.st, a.Pos)
		}
	}
	near := Keeper{Pos: [3]float64{10.5, 10, 14}, Speed: 9} // near the first bird only
	g.update(land, near, false, 1.0/60)
	for i, a := range g.animals {
		if a.st != flying {
			t.Fatalf("bird %d stayed when its group took off", i)
		}
	}
	for i := 0; i < 60*20; i++ {
		g.update(land, near, false, 1.0/60)
	}
	for i, a := range g.animals {
		if !a.Gone {
			t.Fatalf("bird %d is still about, at %v", i, a.Pos)
		}
	}
}

func TestABirdWhosePerchIsBrokenTakesOff(t *testing.T) {
	w := new(world.World)
	for y := 0; y < 14; y++ {
		w.Set(5, y, 5, world.Brick)
	}
	land := Terrain{W: w}
	t2 := Built()
	for i := range t2.Kinds {
		if k := &t2.Kinds[i]; k.ID == "songbird" {
			a := newAnimal(k, i, land.Column(5, 5), 5, 5, 3)
			w.Set(5, 13, 5, world.Air)
			run(land, a, Keeper{Pos: [3]float64{100, 0, 100}}, 1)
			if a.st != flying {
				t.Fatalf("the bird stands on air at %v", a.Pos)
			}
			return
		}
	}
	t.Fatal("no songbird")
}

func TestFishStayInTheWater(t *testing.T) {
	land, _ := meadow(t, "fish")
	t2 := Built()
	for i := range t2.Kinds {
		if k := &t2.Kinds[i]; k.ID == "fish" {
			// The meadow's pond is 3 blocks deep.
			w := land.W
			for x := 40; x < 50; x++ {
				for z := 0; z < 64; z++ {
					w.Set(x, 7, z, world.Water)
					w.Set(x, 6, z, world.Stone)
				}
			}
			a := newAnimal(k, i, land.Column(45, 20), 45, 20, 9)
			for s := 0; s < 60*30; s++ {
				keeper := Keeper{Pos: [3]float64{39, 10, a.Pos[2] + math.Sin(float64(s)/60)*3}, Speed: 14}
				a.update(land, keeper, true, 1.0/60)
				c := land.Column(int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[2])))
				if c.Surface != world.Water || a.Pos[1] > float64(c.Ground) || a.Pos[1] < float64(c.Bed) {
					t.Fatalf("the fish is out of the water at %v", a.Pos)
				}
			}
			return
		}
	}
}

func TestTheNearestAreDrawnUpToTheCap(t *testing.T) {
	h := filled(7, false)
	_, centre := landTerrain()
	eye := [3]float64{centre[0], centre[1] + 2, centre[2]}
	all := h.Count()
	got := h.Visible(eye, nil)
	cap := Built().VisibleCap
	if len(got) > cap {
		t.Fatalf("%d drawn, the cap is %d", len(got), cap)
	}
	for i, a := range got {
		if d := math.Sqrt(distance2(a.Pos, eye)); d > Built().DrawBlocks {
			t.Fatalf("a %s drawn %.0f blocks away", a.Kind.ID, d)
		}
		if i > 0 && distance2(a.Pos, eye) < distance2(got[i-1].Pos, eye) {
			t.Fatal("not the nearest first")
		}
	}
	t.Logf("%d animals near, %d drawn", all, len(got))
}

func TestLandLeftBehindIsForgottenAndComesBackTheSame(t *testing.T) {
	land, centre := landTerrain()
	h := New(Built(), 7)
	h.SpawnPerFrame = 0
	h.Update(land, centre, Keeper{Pos: [3]float64{0, 0, 0}}, 0, 0)
	before := positions(h)
	away := centre
	away[0] += 400
	h.Update(land, away, Keeper{}, 0, 0)
	for c := range h.cells {
		if h.cellDistance(c, centre[0], centre[2]) < Built().ReachBlocks {
			t.Fatalf("cell %v near the old place is still held", c)
		}
	}
	h.Update(land, centre, Keeper{Pos: [3]float64{0, 0, 0}}, 0, 0)
	after := positions(h)
	for p, k := range before {
		if after[p] != k {
			t.Fatalf("a %s at %v did not come back", k, p)
		}
	}
}

func TestFewCellsArePlacedEachFrame(t *testing.T) {
	land, centre := landTerrain()
	h := New(Built(), 7)
	h.SpawnPerFrame = 3
	h.place(land, centre)
	if len(h.cells) != 3 {
		t.Fatalf("%d cells placed in a frame, want 3", len(h.cells))
	}
}

func TestAFlockCrossesTheSkyAtTheSameTimeEverywhere(t *testing.T) {
	land, centre := landTerrain()
	tun := Built()
	crossed := 0
	for slot := 0; slot < 40; slot++ {
		now := float64(slot)*tun.FlockEveryS + 1
		a, b := New(tun, 7), New(tun, 7)
		a.flyOver(land, centre, now)
		b.flyOver(land, centre, now+3) // the other computer, a moment later
		if len(a.flocks) != len(b.flocks) {
			t.Fatalf("slot %d: %d flocks on one computer, %d on the other", slot, len(a.flocks), len(b.flocks))
		}
		if len(a.flocks) == 0 {
			continue
		}
		crossed++
		f := a.flocks[0]
		for i := 0; i < 60*30; i++ {
			f.update(land, Keeper{Pos: centre}, false, 1.0/60)
		}
		for _, bird := range f.animals {
			if !bird.Gone {
				t.Fatalf("slot %d: a bird of the flock is still about at %v", slot, bird.Pos)
			}
		}
	}
	if crossed == 0 || crossed == 40 {
		t.Fatalf("%d flocks in 40 slots", crossed)
	}
}

func TestANewTimeOfDaySendsTheAnimalsAway(t *testing.T) {
	h := filled(7, false)
	if h.Count() == 0 {
		t.Fatal("no animals")
	}
	h.SetNight(true)
	h.each(func(a *Animal) {
		if a.Kind.When != ByHours { // those come and go by themselves (visits_test.go)
			t.Fatalf("a %s of the day stayed at night", a.Kind.ID)
		}
	})
}

// The Heart is alive round the Keep: animals live on its open land, and
// none is ever placed on the Keep's stone, its Crag, walls or roofs, which
// is no animal's habitat.
func TestAnimalsLiveRoundTheKeepAndNeverOnIt(t *testing.T) {
	l, w := valley()
	land := Terrain{W: w, Allowed: func(x, z int) bool { return l.Mist(float64(x)+0.5, float64(z)+0.5) == 0 }}
	mx, mz := float64(world.WorldSizeX)/2, float64(world.WorldSizeZ)/2
	crag := float64(keep.MustShipped().Crag.Radius)
	near := 0
	for _, night := range []bool{false, true} {
		// Round the Crag's south edge: the reach takes in the Keep and the
		// land below its cliff.
		for _, dz := range []float64{-crag, 0, crag} {
			h := New(Built(), 7)
			h.SetNight(night)
			h.SpawnPerFrame = 0
			h.place(land, [3]float64{mx, float64(keep.LowestGround), mz + dz})
			h.each(func(a *Animal) {
				// A column of the Keep has its stone up to the Crag's top.
				x, z := int(math.Floor(a.Pos[0])), int(math.Floor(a.Pos[2]))
				if land.Column(x, z).Ground >= keep.MustShipped().Base() || a.Pos[1] >= float64(keep.MustShipped().Base()) {
					t.Errorf("a %s on the Keep at %v", a.Kind.ID, a.Pos)
				}
				if l.KindAt(int(a.Pos[0]), int(a.Pos[2])) == worldgen.Heart {
					near++
				}
			})
		}
	}
	if near == 0 {
		t.Error("no animal lives in the Heart round the Keep")
	}
	t.Logf("%d animals in the Heart round the Keep", near)
}

// The Keep's walls are no bird's perch, and the grass and trees on its
// Crag are no meadow, wood or perch; the same grass and tree on the land
// are.
func TestTheKeepIsNoHabitat(t *testing.T) {
	w := new(world.World)
	// A wall of the Keep's stone, 6 high.
	for y := 300; y < 306; y++ {
		w.Set(10, y, 10, world.KeepStone)
	}
	// A tree on the Crag's grass, and one on the land's.
	tree := func(x int, rock world.BlockID) {
		w.Set(x, 299, 10, rock)
		w.Set(x, 300, 10, world.Grass)
		for y := 301; y < 305; y++ {
			w.Set(x, y, 10, world.Log)
		}
		w.Set(x, 305, 10, world.Leaves)
	}
	tree(20, world.CragRock)
	tree(30, world.Dirt)
	land := Terrain{W: w}
	if _, ok := land.fits(Perch, 10, 10); ok {
		t.Error("a bird may perch on the Keep's wall")
	}
	for _, h := range []Habitat{Woods, Meadow, Perch} {
		if _, ok := land.fits(h, 20, 10); ok {
			t.Errorf("a tree on the Crag is habitat %v", h)
		}
	}
	for _, h := range []Habitat{Woods, Perch} {
		if _, ok := land.fits(h, 30, 10); !ok {
			t.Errorf("a tree on the land is not habitat %v", h)
		}
	}
}
