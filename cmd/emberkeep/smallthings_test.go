package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The kinds the tests use, by their IDs, which are for good.
const (
	testDoor    = 1
	testShutter = 3
	testSign    = 6
	testBarrel  = 7
	testBench   = 8
	testLantern = 3000
	testHanging = 3001
	testLamp    = 3002
)

// smallGame is a build game with a small thing in hand and a line to a
// server that writes down what it is asked.
func smallGame(t *testing.T, id int) (*game, [3]int, *said) {
	t.Helper()
	g, floor := buildGame(t)
	link := new(said)
	g.link = link
	g.bar[g.slot] = proto.BarSlot{Kind: proto.BarFitting, Index: id}
	return g, floor, link
}

// point aims from one place at another, in blocks, as the game's look does.
func (g *game) point(from, to [3]float64) {
	var d [3]float64
	n := 0.0
	for a := range d {
		d[a] = to[a] - from[a]
		n += d[a] * d[a]
	}
	for a := range d {
		d[a] /= math.Sqrt(n)
	}
	g.rayFrom, g.rayDir, g.aimed = from, d, g.valley
	g.target = target{}
	if g.smallInHand() != nil {
		g.target = g.lookSmall(g.valley, from, d)
	}
}

// brickWall puts a wall up at the game's floor, across x.
func brickWall(g *game, floor [3]int) {
	for dy := range 5 {
		for dz := -3; dz <= 3; dz++ {
			g.valley.Set(floor[0]+1, floor[1]+dy, floor[2]+dz, world.Brick)
		}
	}
}

func atf(c [3]int, x, y, z float64) [3]float64 {
	return [3]float64{float64(c[0]) + x, float64(c[1]) + y, float64(c[2]) + z}
}

func TestASmallThingGoesWhereItIsAimedAndTheServerIsAsked(t *testing.T) {
	g, floor, link := smallGame(t, testLantern)
	brickWall(g, floor)
	g.point(atf(floor, -4, 2, 0.5), atf(floor, 1, 2.5, 0.5))
	p, ok := g.smallSpot()
	if !ok || p.why != "" {
		t.Fatalf("a lantern at a wall: %+v, %v", p, ok)
	}
	lo, hi := p.spec.Box(p.home, p.f)
	if hi[0] != (floor[0]+1)*world.Voxels {
		t.Errorf("its back is at voxel %d, and the wall at %d", hi[0], (floor[0]+1)*world.Voxels)
	}
	if mid := float64(lo[1]+hi[1]) / 2 / world.Voxels; math.Abs(mid-float64(floor[1])-2.5) > 0.25 {
		t.Errorf("its middle is %v up, aimed at 2.5", mid-float64(floor[1]))
	}
	if e := g.placeSmall(); e.Changed != 1 || len(link.asked) != 1 || link.asked[0] != proto.Request(proto.PlaceFitting{Cell: p.home, Fitting: p.f}) {
		t.Fatalf("placed %+v, asked %#v", e, link.asked)
	}
	if !g.found["block_small_things"] {
		t.Error("the Codex did not find Small Things")
	}
	// Right after the click the lantern is pointed at: no orange ghost, and
	// a second click puts no second one in it.
	g.point(g.rayFrom, atf(floor, 1, 2.5, 0.5))
	if pv := g.preview(); pv == nil || pv.small != nil || pv.why != "" || len(pv.taking) != 1 {
		t.Errorf("after the click the preview is %+v", pv)
	}
	if e := g.placeSmall(); e.Changed != 0 || g.said != "Something is there" {
		t.Errorf("a second click placed %+v and said %q", e, g.said)
	}
	// And a left click takes it.
	if e := g.leftClick(true); e.Changed != 1 || len(link.asked) != 2 {
		t.Errorf("the left click took %+v, asked %#v", e, link.asked)
	}
}

func TestASmallThingSaysWhyItCannotGo(t *testing.T) {
	g, floor, link := smallGame(t, testLantern)
	brickWall(g, floor)
	ground, wall := atf(floor, -1, 0, 0.5), atf(floor, 1, 2.5, 0.5)
	from := atf(floor, -4, 2, 0.5)
	for _, c := range []struct {
		id   int
		at   [3]float64
		want string
	}{
		{testLantern, ground, "Try a wall"},
		{testBarrel, wall, "Try the floor"},
		{testDoor, wall, "Try the floor"},
		{testHanging, wall, "Try a ceiling"},
		{testBarrel, ground, ""},
		{testLantern, wall, ""},
	} {
		g.bar[g.slot].Index = c.id
		g.point(from, c.at)
		p, ok := g.smallSpot()
		if !ok || p.why != c.want {
			t.Errorf("thing %d: %v, says %q, want %q", c.id, ok, p.why, c.want)
		}
		// The orange ghost is where the player points, so it is seen.
		lo, hi := p.spec.Box(p.home, p.f)
		for a := range lo {
			if at := c.at[a] * world.Voxels; at < float64(lo[a])-world.Voxels || at > float64(hi[a])+world.Voxels {
				t.Errorf("thing %d is at %v to %v, pointed at %v", c.id, lo, hi, at)
			}
		}
	}
	// Every refusal has words.
	for r := build.NotYours; r <= build.PlotFull; r++ {
		if smallLines[r] == "" && r != build.NoSuch {
			t.Errorf("refusal %d has no words", r)
		}
	}
	// Another keeper's land, and out of reach.
	g.point(from, wall)
	me = 2
	if p, _ := g.smallSpot(); p.why != smallLines[build.NotYours] {
		t.Errorf("on another's land it says %q", p.why)
	}
	if e := g.placeSmall(); e.Changed != 0 || g.said != smallLines[build.NotYours] {
		t.Errorf("a click there placed %+v and said %q", e, g.said)
	}
	me = 1
	g.eye[0] -= 6
	g.point(from, wall)
	if p, ok := g.smallSpot(); !ok || p.why != "Come a little closer" {
		t.Errorf("out of reach: %v %q", ok, p.why)
	}
	if len(link.asked) != 0 {
		t.Errorf("the server was asked %#v", link.asked)
	}
}

func TestALampStandsOnABarrel(t *testing.T) {
	g, floor, _ := smallGame(t, testBarrel)
	g.point(atf(floor, -4, 4, 0.5), atf(floor, 0, 0, 0.5))
	b, ok := g.smallSpot()
	if !ok || g.placeSmall().Changed != 1 {
		t.Fatalf("no barrel: %+v", b)
	}
	lo, hi := b.spec.Box(b.home, b.f)
	top := [3]float64{float64(lo[0]+hi[0]) / 2 / world.Voxels, float64(hi[1]) / world.Voxels, float64(lo[2]+hi[2]) / 2 / world.Voxels}
	for _, id := range []int{testLamp, testBarrel} {
		g.bar[g.slot].Index = id
		g.point(atf(floor, -4, 6, 0.5), top)
		p, ok := g.smallSpot()
		if !ok || p.why != "" {
			t.Fatalf("thing %d on the barrel: %v %q", id, ok, p.why)
		}
		if l, _ := p.spec.Box(p.home, p.f); l[1] != hi[1] {
			t.Errorf("thing %d stands at voxel %d, the barrel's top is %d", id, l[1], hi[1])
		}
	}
}

func TestTheDoorABodyStandsInIsNotPointedAt(t *testing.T) {
	g, floor, _ := smallGame(t, testBarrel)
	brickWall(g, floor)
	spec := smallKinds().Spec(testBench)
	home, f := besides(spec, [3]int{(floor[0] - 4) * world.Voxels, floor[1] * world.Voxels, floor[2] * world.Voxels}, [3]int{0, 1, 0}, world.Fitting{ID: testBench})
	if !g.valley.AddFitting(home[0], home[1], home[2], f) {
		t.Fatal("no bench")
	}
	lo, hi := spec.Box(home, f)
	in := [3]float64{}
	for a := range in {
		in[a] = float64(lo[a]+hi[a]) / 2 / world.Voxels
	}
	g.point(in, atf(floor, 1, 2.5, 0.5))
	if s, ok := g.smallFirst(); ok {
		t.Fatalf("from inside it, %+v is pointed at", s)
	}
	// One beyond it still is.
	lantern := world.Fitting{ID: testLantern, At: [3]uint8{12, 8, 8}, Turn: 1}
	g.valley.AddFitting(floor[0], floor[1]+2, floor[2], lantern)
	lo, hi = smallKinds().Spec(testLantern).Box([3]int{floor[0], floor[1] + 2, floor[2]}, lantern)
	g.point(in, [3]float64{float64(lo[0]+hi[0]) / 32, float64(lo[1]+hi[1]) / 32, float64(lo[2]+hi[2]) / 32})
	if s, ok := g.smallFirst(); !ok || s.f.ID != testLantern {
		t.Errorf("past the one it is in, %+v is pointed at: %v", s, ok)
	}
	// In third person, one between the camera and the body is not.
	g.third = true
	g.eye = atf(floor, -0.1, 2, 0.5)
	g.point(atf(floor, -8, 3, 0.5), atf(floor, 1, 2.5, 0.5))
	g.eye = atf(floor, 0.99, 2, 0.5)
	if s, ok := g.smallFirst(); ok {
		t.Errorf("behind the player, %+v is pointed at", s)
	}
}

func TestATurnedSignStaysAgainstItsWall(t *testing.T) {
	g, floor, _ := smallGame(t, testSign)
	brickWall(g, floor)
	g.point(atf(floor, -4, 2, 0.5), atf(floor, 1, 2.5, 0.5))
	flat, _ := g.smallSpot()
	for turn := 1; turn < 4; turn++ {
		g.turnHand()
		p, ok := g.smallSpot()
		if !ok || p.why != "" || int(p.f.Turn) != (int(flat.f.Turn)+turn)&3 {
			t.Fatalf("turned %d: %+v, %v", turn, p, ok)
		}
		if _, hi := p.spec.Box(p.home, p.f); hi[0] != (floor[0]+1)*world.Voxels {
			t.Errorf("turned %d it is at voxel %d, the wall at %d", turn, hi[0], (floor[0]+1)*world.Voxels)
		}
	}
}

func TestTurnFlipAndNudgeLastAsLongAsTheThingIsInHand(t *testing.T) {
	g, floor, _ := smallGame(t, testBarrel)
	g.point(atf(floor, -4, 4, 0.5), atf(floor, -1, 0, 0.5))
	was, _ := g.smallSpot()
	g.turnHand()
	g.mirrorHand()
	for range 3 {
		g.nudgeKeys(false, false, false, false, true, false)
	}
	now, ok := g.smallSpot()
	if !ok || now.f.Turn != (was.f.Turn+1)&3 || !now.f.Mirror {
		t.Errorf("turned and flipped it is %+v, was %+v", now.f, was.f)
	}
	low, _ := was.spec.Box(was.home, was.f)
	high, _ := now.spec.Box(now.home, now.f)
	if high[1]-low[1] != 3 {
		t.Errorf("three presses of Page Up moved it %d voxels", high[1]-low[1])
	}
	for range maxSmallNudge + 9 {
		g.nudgeKeys(false, false, false, false, false, true)
	}
	if g.small.nudge[1] != -maxSmallNudge {
		t.Errorf("it can be nudged %d down", -g.small.nudge[1])
	}
	if g.nudge != ([3]int{}) || g.turn != 0 || g.mirror {
		t.Error("the keys moved the blueprint too")
	}
	g.placeSmall()
	if g.holdSmall(); g.small.turn != 1 {
		t.Error("a click forgot the turn")
	}
	g.bar[g.slot].Index = testLamp
	if g.holdSmall(); g.small != (smallHold{id: testLamp}) {
		t.Errorf("another thing in hand keeps %+v", g.small)
	}
	g.bar[g.slot] = proto.BarSlot{Kind: proto.BarBlueprint}
	if g.mirrorHand(); !g.mirror || !g.planCopy().Mirror {
		t.Error("J does not flip a blueprint")
	}
}

func TestTheMiddleButtonPicksASmallThingAndACube(t *testing.T) {
	g, floor, _ := smallGame(t, testLamp)
	g.point(atf(floor, -4, 4, 0.5), atf(floor, -1, 0, 0.5))
	g.turnHand()
	g.mirrorHand()
	p, _ := g.smallSpot()
	if g.placeSmall().Changed != 1 {
		t.Fatal("no lamp")
	}
	g.pickBar(2)
	lo, hi := p.spec.Box(p.home, p.f)
	mid := [3]float64{float64(lo[0]+hi[0]) / 2 / 16, float64(hi[1]) / 16, float64(lo[2]+hi[2]) / 2 / 16}
	g.point(atf(floor, -4, 4, 0.5), mid)
	g.small = smallHold{}
	g.pickBlock()
	if s := g.smallInHand(); s == nil || s.ID != testLamp || g.small.turn != 1 || !g.small.mirror {
		t.Errorf("picked %+v, held %+v", s, g.small)
	}
	// Of a mixed block, the cube pointed at and not the main type.
	at := [3]int{floor[0], floor[1] + 3, floor[2]}
	for i := range world.Parts {
		b := world.Planks
		if i == 0 {
			b = world.Brick
		}
		for j := range world.Parts {
			for k := range world.Parts {
				g.valley.AddPiece(at[0], at[1], at[2], i, j, k, b)
			}
		}
	}
	g.pickBar(5)
	g.point(atf(at, -3, 0.5, 0.5), atf(at, 0, 0.5, 0.5))
	g.target = target{hit: at, ok: true}
	if g.pickBlock(); g.block() != world.Brick {
		t.Errorf("picked %v from the brick side of a block of planks", g.block())
	}
}

func TestPaintKeepsTheShape(t *testing.T) {
	g, floor := buildGame(t)
	link := new(said)
	g.link = link
	at := [3]int{floor[0], floor[1], floor[2]}
	g.valley.Set(at[0], at[1], at[2], world.Stone)
	for i := range world.Parts {
		g.valley.TakePiece(at[0], at[1], at[2], i, 7, 0)
	}
	left := g.valley.PartAt(at[0], at[1], at[2]).Left()
	g.brush, g.paint = world.Parts, true
	g.bar[g.slot] = proto.BarSlot{Kind: proto.BarBlock, Index: 1} // brick
	g.target = aimAt(at, [3]int{at[0] - 1, at[1], at[2]})
	if pv := g.preview(); pv == nil || !slices.Equal(pv.places, [][3]int{at}) || len(pv.breaks) != 0 {
		t.Fatalf("the preview is %+v", pv)
	}
	if e := g.paintSpot(); e.Changed != 1 || g.valley.At(at[0], at[1], at[2]) != world.Brick || g.valley.PartAt(at[0], at[1], at[2]).Left() != left {
		t.Fatalf("painted %+v", e)
	}
	if want := (proto.Paint{Cell: at, Size: world.Parts, Block: world.Brick}); len(link.asked) != 1 || link.asked[0] != proto.Request(want) {
		t.Errorf("asked %#v, want %#v", link.asked, want)
	}
	// Painted already: nothing to show or ask.
	if g.paintSpot(); len(link.asked) != 1 || g.preview() != nil {
		t.Error("a painted block is painted again")
	}
	// One small cube, with the small brush.
	g.brush = 1
	g.bar[g.slot].Index = 0 // planks
	g.target.tiny, g.target.piece = true, build.Piece{Cell: at, Sub: [3]int{0, 2, 3}}
	if g.paintSpot(); g.valley.CubeAt(at[0], at[1], at[2], 0, 2, 3) != world.Planks || g.valley.At(at[0], at[1], at[2]) != world.Brick {
		t.Error("the small brush did not paint one cube")
	}
	// A left click while N is held breaks nothing.
	if e := g.leftClick(true); e.Changed != 0 {
		t.Error("N and the left button broke a block")
	}
	// A blueprint, a torch or a small thing is no paint.
	for _, b := range []proto.BarSlot{{Kind: proto.BarFitting, Index: testLamp}, {Kind: proto.BarBlueprint}, {Kind: proto.BarBlock, Index: slices.Index(build.Palette, world.Torch)}} {
		g.bar[g.slot], g.said = b, ""
		if e := g.paintSpot(); e.Changed != 0 || g.said != "Pick a block to paint with" {
			t.Errorf("with %+v: %+v, said %q", b, e, g.said)
		}
	}
}

func TestTheSmallThingsAreCountedOnceForAChange(t *testing.T) {
	g, floor, _ := smallGame(t, testBarrel)
	if g.rules(true).Fittings != 0 {
		t.Fatal("a new plot has small things")
	}
	g.valley.AddFitting(floor[0], floor[1], floor[2], world.Fitting{ID: testLamp})
	if g.rules(true).Fittings != 0 {
		t.Error("it is counted in every frame")
	}
	g.hear([]proto.Event{proto.Cell{At: [3]int{0, 0, 0}}})
	if g.rules(true).Fittings != 1 {
		t.Error("it is not counted again when the server changed a block")
	}
}

func TestTheLibraryHasEverySmallThingUnderAHeading(t *testing.T) {
	groups := smallKinds().Groups()
	var names []string
	for _, group := range groups {
		names = append(names, group.Name)
	}
	if want := []string{"Lights", "Doors", "Garden", "Signs", "Home", "Friends", "Gifts"}; !slices.Equal(names, want) {
		t.Fatalf("the headings are %v, want %v", names, want)
	}
	g, link := shopGame(t, false)
	g.at.menu, g.mode = false, building
	n := 0
	for tab := range libTabs {
		if tab.own() || tab == libFavorites {
			continue
		}
		for _, it := range g.libraryItems(tab) {
			b := g.barItemFor(it)
			if b.name == "" || b.empty {
				t.Errorf("%+v is drawn as %+v", it, b)
			}
			if b.small != nil {
				n++
			}
		}
	}
	for _, s := range smallKinds().All() {
		if s.Earned != "" && !g.opened(s.Earned) {
			n++ // a gift that no quest gave yet: it is not shown
		}
	}
	if n != len(smallKinds().All()) || n == 0 {
		t.Errorf("%d things in the tabs of %d", n, len(smallKinds().All()))
	}
	// A click puts it in hand, and the Library is out of the way.
	g.toggleLibrary()
	g.library.tab = libFurniture
	item := proto.BarSlot{Kind: proto.BarFitting, Index: testLantern}
	g.choosePicture(item)
	if g.library.open || g.bar[g.slot] != item || g.said != "Point at a wall and right click" {
		t.Errorf("open %v, in hand %+v, said %q", g.library.open, g.bar[g.slot], g.said)
	}
	if len(link.asked) != 1 {
		t.Errorf("asked %#v", link.asked)
	}
	g.toggleLibrary()
	if g.library.tab != libFurniture {
		t.Error("the Library forgot its tab")
	}
}

func TestThePicturesFitTheLibrary(t *testing.T) {
	g, _ := shopGame(t, false)
	for _, screen := range [][2]float32{{ui.MinWidth, ui.MinHeight}, {1920 / 1.75, 1080 / 1.75}, {1280, 720}, {1920, 1080}} {
		p := planLibrary(screen[0], screen[1])
		for tab := range libTabs {
			if tab.own() {
				continue
			}
			lines := libLines(g.librarySections(tab), smallCols)
			shown := map[proto.BarSlot]bool{}
			for first := 0; first <= libLast(lines, p.body.H); first++ {
				cells, titles := p.pictures(p.body, lines, first)
				for _, c := range cells {
					shown[c.item] = true
					if c.at.X < p.body.X || c.at.X+c.at.W > p.body.X+p.body.W || c.at.Y+c.at.H+float32(ui.Grid+ui.Small) > p.body.Y+p.body.H {
						t.Errorf("on %v, %s from %d: a picture at %v leaves %v", screen, libTabNames[tab], first, c.at, p.body)
					}
				}
				if len(lines) > 0 && len(titles) == 0 {
					t.Errorf("on %v, %s from %d has no heading", screen, libTabNames[tab], first)
				}
			}
			for _, it := range g.libraryItems(tab) {
				if !shown[it] {
					t.Errorf("on %v, %s: the wheel never shows %s", screen, libTabNames[tab], g.barItemFor(it).name)
				}
			}
		}
		if q := p.quick[len(p.quick)-1]; q.Y < p.body.Y+p.body.H || q.Y+q.H > p.foot || q.X+q.W > p.body.X+p.body.W {
			t.Errorf("on %v the strip ends at %v", screen, q)
		}
	}
}

// ghostQuads gives the faces of a small thing's ghost, from the corner of the
// cell returned.
func ghostQuads(t *testing.T, home [3]int, f world.Fitting) ([]detail.Quad, [3]int) {
	t.Helper()
	lib, err := detail.ShippedPieces()
	if err != nil {
		t.Fatal(err)
	}
	cell := detail.CellOf(home[0], home[1], home[2])
	quads, _ := detail.MeshFittings(lib, detail.FlatLight{}, cell, []detail.Fitted{{Home: home, Fitting: f}}, false)
	if len(quads) == 0 {
		t.Fatalf("%+v has no ghost", f)
	}
	return quads, cell.Origin()
}

// The ghost is in the game's own box of the thing, whichever way it is
// turned. The box may be a voxel larger: a piece's size may have a margin.
func TestTheGhostIsInTheBoxOfTheThing(t *testing.T) {
	home := [3]int{40, 41, 42}
	for _, s := range smallKinds().All() {
		for turn := range uint8(4) {
			for _, mirror := range []bool{false, true} {
				f := world.Fitting{ID: s.ID, At: [3]uint8{3, 4, 5}, Turn: turn, Mirror: mirror}
				lo, hi := s.Box(home, f)
				quads, o := ghostQuads(t, home, f)
				from, to := [3]float64{1e9, 1e9, 1e9}, [3]float64{-1e9, -1e9, -1e9}
				for i := range quads {
					for _, c := range quads[i].Corners() {
						for a, v := range c {
							at := (float64(v) + float64(o[a])) * world.Voxels
							from[a], to[a] = min(from[a], at), max(to[a], at)
						}
					}
				}
				for a := range lo {
					if from[a] < float64(lo[a])-0.01 || to[a] > float64(hi[a])+0.01 {
						t.Fatalf("%s, turn %d, mirrored %v: %v to %v, its box is %v to %v", s.Name, turn, mirror, from, to, lo, hi)
					}
				}
			}
		}
	}
}

// The preview's ghost is where the click puts the thing, and the scene is
// given none when there is nothing to place.
func TestTheSceneDrawsTheThingWhereTheClickPutsIt(t *testing.T) {
	g, floor, link := smallGame(t, testLantern)
	brickWall(g, floor)
	if (*preview)(nil).placing() != nil {
		t.Error("no preview has a ghost")
	}
	g.point(atf(floor, -4, 2, 0.5), atf(floor, 1, 2.5, 0.5))
	ghost := g.preview().placing()
	if ghost == nil || ghost.Refused {
		t.Fatalf("the ghost of a lantern at a wall is %+v", ghost)
	}
	if g.placeSmall(); len(link.asked) != 1 || link.asked[0] != proto.Request(proto.PlaceFitting{Cell: ghost.Home, Fitting: ghost.Fitting}) {
		t.Errorf("the ghost was %+v, asked %#v", ghost, link.asked)
	}
	g.point(atf(floor, -4, 2, 0.5), atf(floor, -1, 0, 0.5))
	if ghost := g.preview().placing(); ghost == nil || !ghost.Refused {
		t.Errorf("the ghost of a lantern on the ground is %+v", ghost)
	}
}

// The words of the Library fit where they are drawn, at the
// smallest window and at the extra large UI size on a full HD screen.
func TestTheWordsOfTheLibraryFit(t *testing.T) {
	for _, screen := range [][2]float32{{ui.MinWidth, ui.MinHeight}, {1920 / 1.75, 1080 / 1.75}} {
		p := planLibrary(screen[0], screen[1])
		for i, name := range libTabNames {
			if w := wideText(name, ui.Small, ui.Strong); w > p.tabs[i].W-libTabPictureSide-3*ui.Grid {
				t.Errorf("on %v the tab %q is %v wide in %v", screen, name, w, p.tabs[i].W)
			}
		}
		for _, line := range []string{libHint, libSmallHint} {
			if w := wideText(line+libMore, ui.Body, ui.Strong); w > p.panel.W-2*barPad {
				t.Errorf("on %v %q is %v wide in %v", screen, line+libMore, w, p.panel.W-2*barPad)
			}
		}
		for _, s := range smallKinds().All() {
			if w := wideText(s.Name, ui.Small, ui.Plain); w > p.pitch-2 {
				t.Errorf("on %v the name %q is cut: %v in %v", screen, s.Name, w, p.pitch-2)
			}
		}
	}
}

// Every face of a ghost turns its front outward, flipped and turned too:
// the back of a face is not drawn.
func TestTheFacesOfTheGhostAreSeenFromOutside(t *testing.T) {
	_, _, rows := detail.Palette()
	for _, turn := range []uint8{0, 1, 2, 3} {
		for _, mirror := range []bool{false, true} {
			f := world.Fitting{ID: testBarrel, Turn: turn, Mirror: mirror}
			// Of a closed shape with its faces outward, the sum of these is
			// its volume; with a face inward it is less.
			volume := 0.0
			quads, _ := ghostQuads(t, [3]int{}, f)
			for _, m := range detail.Vertices(quads, rows) {
				for p := m.Positions; len(p) > 0; p = p[9:] {
					at := func(i int) [3]float64 { return [3]float64{float64(p[3*i]), float64(p[3*i+1]), float64(p[3*i+2])} }
					a, b, c := at(0), at(1), at(2)
					volume += (a[0]*(b[1]*c[2]-b[2]*c[1]) + a[1]*(b[2]*c[0]-b[0]*c[2]) + a[2]*(b[0]*c[1]-b[1]*c[0])) / 6
				}
			}
			s := smallKinds().Spec(f.ID)
			box := float64(s.Size[0]*s.Size[1]*s.Size[2]) / (world.Voxels * world.Voxels * world.Voxels)
			if volume < box/3 || volume > box*1.01 {
				t.Errorf("turn %d, mirrored %v: the faces enclose %.3f of a box of %.3f", turn, mirror, volume, box)
			}
		}
	}
}

// The picture of a shop sign shows its board, not its thin edge.
func TestThePictureOfASignShowsItsBoard(t *testing.T) {
	lo, hi := thingBox(smallKinds().Spec(testSign), detail.CellOf(thingAt[0], thingAt[1], thingAt[2]))
	if hi[0]-lo[0] <= hi[2]-lo[2] {
		t.Errorf("it is seen from its edge: %v to %v", lo, hi)
	}
}

// One block told by the server is a write to the world, which the jobs of
// fine detail read: they are called off before it is taken.
func TestACellCallsTheJobsOfDetailOff(t *testing.T) {
	if !changesBlocks([]proto.Event{proto.StepAside{}, proto.Cell{}}) {
		t.Error("a Cell is taken while the jobs of detail read the world")
	}
	if changesBlocks([]proto.Event{proto.StepAside{}}) {
		t.Error("a word to the player calls the jobs of detail off")
	}
}
