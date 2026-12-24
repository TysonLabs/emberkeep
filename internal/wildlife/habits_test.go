package wildlife

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/world"
)

// nobody is a keeper who is nowhere near.
var nobody = Keeper{Pos: [3]float64{1e6, 10, 1e6}}

// A hedgehog somebody comes near rolls up where it is, waits, peeks out and
// goes on, though the keeper stays.
func TestAHedgehogRollsUpPeeksAndGoesOn(t *testing.T) {
	land, a := meadow(t, "hedgehog")
	k := Keeper{Pos: [3]float64{a.Pos[0] + 2, 10, a.Pos[2]}}
	run(land, a, k, 0.5)
	if a.st != curled || a.Curl < 0.95 {
		t.Fatalf("beside a keeper it is %v, curled %.2f", a.st, a.Curl)
	}
	at, peeked := a.Pos, false
	for s := 0.0; s < 8 && a.st == curled; s += 1.0 / 60 {
		run(land, a, k, 1.0/60)
		peeked = peeked || a.st == curled && math.Abs(a.Curl-peek) < 0.02
		if a.Pos[0] != at[0] || a.Pos[2] != at[2] {
			t.Fatal("the ball moved")
		}
	}
	if !peeked || a.st == curled {
		t.Fatalf("peeked %v, and after 8 s it is %v", peeked, a.st)
	}
	run(land, a, k, 6)
	if a.st == curled || a.Curl != 0 || a.Pos == at {
		t.Fatalf("with a kind keeper by it is %v, curled %.2f, at %v (was %v)", a.st, a.Curl, a.Pos, at)
	}
	// One who runs up to it makes it curl again at once, and it stays so.
	run(land, a, Keeper{Pos: [3]float64{a.Pos[0] + 2, 10, a.Pos[2]}, Speed: 14}, 12)
	if a.st != curled || a.Curl != 1 {
		t.Fatalf("beside one who runs it is %v, curled %.2f", a.st, a.Curl)
	}
}

// The young walk behind their mother, each behind the one before.
func TestAHedgehogFamilyWalksInARow(t *testing.T) {
	land, first := meadow(t, "hedgehog")
	g := &group{animals: []*Animal{first}}
	for i := range 2 {
		g.animals = append(g.animals, newAnimal(first.Kind, first.KindIndex, land.Column(20, 20), 20, 20, uint64(i+5)))
	}
	g.row(land)
	gap := first.Kind.Row.GapBlocks
	went, last := 0.0, first.Pos
	for range 60 * 60 {
		g.update(land, nobody, false, 1.0/60)
		went += math.Hypot(first.Pos[0]-last[0], first.Pos[2]-last[2])
		last = first.Pos
		for i, a := range g.animals[1:] {
			b := g.animals[i]
			if d := math.Hypot(a.Pos[0]-b.Pos[0], a.Pos[2]-b.Pos[2]); d > 2.2*gap {
				t.Fatalf("number %d is %.1f blocks behind the one before it", i+2, d)
			}
		}
	}
	if went < 5 {
		t.Fatalf("in a minute they went %.1f blocks", went)
	}
	if first.Size != 1 || g.animals[2].Size != first.Kind.Row.Size {
		t.Fatal("the first is grown up, and the others are small")
	}
}

// A mother whose young one is fenced in waits a while and goes on, and the
// young one joins her again when the fence is gone.
func TestAFencedInYoungOneDoesNotStopItsMother(t *testing.T) {
	land, first := meadow(t, "hedgehog")
	young := newAnimal(first.Kind, first.KindIndex, land.Column(20, 20), 20, 20, 5)
	g := &group{animals: []*Animal{first, young}}
	g.row(land)
	young.Pos = [3]float64{first.Pos[0] - 4, 10, first.Pos[2]}
	x, z := int(young.Pos[0]), int(young.Pos[2])
	fence := func(b world.BlockID) {
		for dx := -1; dx <= 1; dx++ {
			for dz := -1; dz <= 1; dz++ {
				if dx != 0 || dz != 0 {
					land.W.Set(x+dx, 10, z+dz, b)
					land.W.Set(x+dx, 11, z+dz, b)
				}
			}
		}
	}
	fence(world.Planks)
	walk := func(seconds float64) (went float64) {
		for s := 0.0; s < seconds; s += 1.0 / 60 {
			last := first.Pos
			g.update(land, nobody, false, 1.0/60)
			went += math.Hypot(first.Pos[0]-last[0], first.Pos[2]-last[2])
		}
		return went
	}
	if went := walk(waitTime - 2); went > 1 {
		t.Errorf("she went %.1f blocks and did not wait", went)
	}
	if went := walk(60); went < 5 {
		t.Fatalf("in a minute she went %.1f blocks", went)
	}
	fence(world.Air)
	for range 120 {
		if walk(1); math.Hypot(first.Pos[0]-young.Pos[0], first.Pos[2]-young.Pos[2]) < 2*first.Kind.Row.GapBlocks {
			return
		}
	}
	t.Fatal("the young one did not join her again")
}

// Neither the young nor a step goes onto what somebody built.
func TestVisitorsKeepOffWhatIsBuilt(t *testing.T) {
	land, first := meadow(t, "hedgehog")
	for x := 10; x < 20; x++ {
		for z := 10; z < 30; z++ {
			land.W.Set(x, 10, z, world.Planks) // a low roof behind it
		}
	}
	young := newAnimal(first.Kind, first.KindIndex, land.Column(20, 20), 20, 20, 5)
	first.Pos[0], first.Yaw = 20.2, 0
	g := &group{animals: []*Animal{first, young}}
	g.row(land)
	if young.ground != 10 || young.Pos[0] < 20 {
		t.Errorf("the young one was put on the roof, at %v", young.Pos)
	}
	first.Yaw = math.Pi
	first.step(land, 0.45)
	if first.ground != 10 || first.Pos[0] < 20 {
		t.Errorf("it stepped onto the roof, at %v", first.Pos)
	}
}

// A fox has all its habits, never leaves the ground it knows, and never
// stops for good.
func TestAFoxSitsAndPounces(t *testing.T) {
	land, a := meadow(t, "fox")
	did := map[state]int{}
	was, high := idle, 0.0
	for range 60 * 240 {
		run(land, a, nobody, 1.0/60)
		if a.st != was {
			did[a.st]++
			was = a.st
		}
		high = math.Max(high, a.Pos[1])
		if a.Pos[1] < 10-1e-9 {
			t.Fatalf("it is in the ground at %v", a.Pos)
		}
	}
	if did[sitting] == 0 || did[pouncing] == 0 || did[going] < 10 {
		t.Errorf("in four minutes it did %v", did)
	}
	if high < 10.6 || high > 10+leapHigh+0.01 {
		t.Errorf("its highest leap is %.2f", high-10)
	}
}

// A fox that ran away sits down and looks back.
func TestAFoxRunsOffAndLooksBack(t *testing.T) {
	land, a := meadow(t, "fox")
	k := Keeper{Pos: [3]float64{a.Pos[0] - 3, 10, a.Pos[2]}}
	run(land, a, k, 0.3)
	if a.st != fleeing || a.haste != 1 {
		t.Fatalf("beside a keeper it is %v, haste %.1f", a.st, a.haste)
	}
	for s := 0.0; s < 10 && a.st == fleeing; s += 0.1 {
		run(land, a, k, 0.1)
	}
	run(land, a, k, 1.5)
	if a.st != sitting || a.Sit != 1 || math.Abs(a.Look) < 1 {
		t.Fatalf("after its run it is %v, sits %.1f, looks %.2f: want it to look back", a.st, a.Sit, a.Look)
	}
}

// It does not leap where the ground is not level.
func TestAFoxLeapsOnlyOnLevelGround(t *testing.T) {
	land, a := meadow(t, "fox")
	a.Yaw = 0
	if !a.mayLeap(land) {
		t.Fatal("it may not leap on a level meadow")
	}
	land.W.Set(22, 10, 20, world.Grass)
	if a.mayLeap(land) {
		t.Fatal("it would leap into a step")
	}
}

// What sits has its feet on the ground, its brush round them and its head
// level; what is rolled up is all ball.
func TestThePosesHoldTheParts(t *testing.T) {
	_, fox := meadow(t, "fox")
	fox.Sit, fox.Pitch, fox.Tail = 1, sitPitch, 0
	for i := range fox.Kind.Figure {
		p := &fox.Kind.Figure[i]
		h := fox.Hold(p)
		switch p.Role {
		case RoleHead, RoleLegFront, RoleTail:
			if h.Tilt != -sitPitch {
				t.Errorf("the %s is tilted %.2f", p.Role, h.Tilt)
			}
		}
		if p.Role == RoleLegFront {
			shoulder := p.Joint[1]*math.Cos(sitPitch) + p.Joint[0]*math.Sin(sitPitch)
			if foot := shoulder - p.Joint[1]*h.Tall; math.Abs(foot) > 1e-9 {
				t.Errorf("a front foot is %.2f voxels over the ground", foot)
			}
		}
		if p.Role == RoleTail && math.Abs(h.Y) < 1.5 {
			t.Errorf("its tail is turned %.2f: want it round its feet", h.Y)
		}
	}
	_, hog := meadow(t, "hedgehog")
	seen := func(role string) float64 {
		for i := range hog.Kind.Figure {
			if p := &hog.Kind.Figure[i]; p.Role == role {
				return hog.Hold(p).Scale
			}
		}
		t.Fatalf("it has no %s", role)
		return 0
	}
	if seen(RoleBall) != 0 || seen(RoleHead) != 1 {
		t.Error("a hedgehog that walks is no ball")
	}
	hog.Curl = 1
	if seen(RoleBall) != 1 || seen(RoleHead) != 0 || seen(RoleLegFront) != 0 {
		t.Error("a hedgehog rolled up is all ball")
	}
}

// After a hum a squirrel stands level again.
func TestAnAnimalThatListenedStandsUpAgain(t *testing.T) {
	land, a := meadow(t, "squirrel")
	a.hears = true
	run(land, a, nobody, 3)
	if a.Pitch < 0.3 {
		t.Fatalf("it does not sit: pitch %.2f", a.Pitch)
	}
	a.hears = false
	run(land, a, nobody, 3)
	if math.Abs(a.Pitch) > 0.01 {
		t.Fatalf("it is still tipped back by %.2f", a.Pitch)
	}
}

func TestAMeadowByATreeIsTheEdgeOfTheWoods(t *testing.T) {
	land, _ := meadow(t, "fox")
	land.W.Set(10, 13, 10, world.Leaves)
	for _, c := range []struct {
		x, z int
		want bool
	}{{14, 10, true}, {10, 10, false}, {30, 30, false}} {
		if _, ok := land.fits(WoodsEdge, c.x, c.z); ok != c.want {
			t.Errorf("(%d, %d) is the edge of the woods: %v, want %v", c.x, c.z, ok, c.want)
		}
	}
}
