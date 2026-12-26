package main

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/internal/atlas"
	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/physics"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

func TestShaderLoadFailed(t *testing.T) {
	const defaultID = 7
	for _, test := range []struct {
		name string
		id   uint32
		want bool
	}{
		{"compile failure", 0, true},
		{"link failure fallback", defaultID, true},
		{"custom shader", 12, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := shaderLoadFailed(test.id, defaultID); got != test.want {
				t.Fatalf("shaderLoadFailed(%d, %d) = %t, want %t", test.id, defaultID, got, test.want)
			}
		})
	}
}

func TestThirdPersonPreviewFindsABlockPastReach(t *testing.T) {
	w := new(world.World)
	// The block is 13.5 blocks ahead of the eye: out of the 12-block arm
	// reach, but inside the four-block band where an orange preview shows.
	// From the camera eight blocks behind, its near face is
	// 21.5 blocks away, just beyond the old in-reach pick limit of 21.2.
	cell := [3]int{24, 11, 10}
	if !w.Set(cell[0], cell[1], cell[2], world.Stone) {
		t.Fatal("could not arrange the target")
	}
	g := &game{valley: w, eye: [3]float64{10.5, 10.5, 10.5}}
	g.cam.X, g.cam.Y, g.cam.Z = 2.5, 11.7, 10.5

	got := g.lookAt(0, 0, 16.0/9)
	if got.hit != cell || got.ok || !got.far {
		t.Fatalf("target = %+v, want %v shown past reach", got, cell)
	}
}

func TestFreeFlightCannotLandWithTheBodyAcrossTheBorder(t *testing.T) {
	land := worldgen.New(1, 1)
	grid := land.Grid()
	cx, cz := grid.Centre(hexgrid.Old.Place(1))
	// Player 1 is directly south of the Heart. Put the camera's centre just
	// inside the outer horizontal side, but less than half a body from it.
	x, z := cx, cz+grid.Across()/2-physics.HalfWidth/2
	if !land.Open(x, z) || land.Open(x, z+physics.HalfWidth) {
		t.Fatal("border fixture is not centred just inside the land")
	}
	g := &game{valley: new(world.World), land: land, flying: true}
	g.cam.X, g.cam.Y, g.cam.Z = float32(x), 20, float32(z)
	g.toggleFlying()
	if !g.flying {
		t.Fatal("free flight put the body down partly on closed land")
	}
}

func TestFreeFlightCannotLandAcrossAConcaveBorderVertex(t *testing.T) {
	land := worldgen.New(1, 1)
	grid := land.Grid()
	// Player 1's corner between the Heart to the north and the fogged
	// hexagon of the next player to the north-west.
	px, pz := grid.Centre(hexgrid.Old.Place(1))
	x := px - grid.Side/2 + 0.22
	z := pz - grid.Across()/2 - 0.01
	if !physics.FitsOpen(x, z, land.Open) || land.FitsOpen(x, z, physics.HalfWidth) {
		t.Fatal("concave-border fixture does not have open corners around a closed notch")
	}
	g := &game{valley: new(world.World), land: land, flying: true}
	g.cam.X, g.cam.Y, g.cam.Z = float32(x), 20, float32(z)
	g.toggleFlying()
	if !g.flying {
		t.Fatal("free flight put the body down over a closed notch between placed hexagons")
	}
}

func TestRunRefusesAStartingPlaceOnClosedLand(t *testing.T) {
	old := startPlayers
	startPlayers = 1
	defer func() { startPlayers = old }()
	if err := run(1, "", 1, 1, false, "", 0, 0, false, 0, 0); err == nil {
		t.Fatal("run accepted a starting place where there is no land")
	}
}

func TestChangingLandFreesPlayerFromARaisedRoad(t *testing.T) {
	// With this real seed, the road created for player 3 raises this open
	// column by one block.
	land := worldgen.New(0, 2)
	w := land.Generate()
	const x, z = 567 + world.LandShift, 1268 + world.LandShift // in player 2's land, beside the new road to player 3
	g := newGame(land, w, x+0.5, z+0.5)
	before := g.player.Pos[1]
	next, ok := land.Join(w)
	if !ok || next.Ground(x, z) <= land.Ground(x, z) {
		t.Fatal("raised-road fixture changed")
	}
	g.changeLand(next)
	if g.player.Pos[1] <= before || g.player.Pos[1] < float64(next.Ground(x, z)) {
		t.Fatalf("player remained at y=%v inside ground raised to %d", g.player.Pos[1], next.Ground(x, z))
	}
}

func TestRestartedLoadingIsNotDone(t *testing.T) {
	p := loadProgress{loaded: 10, total: 10}
	if !p.done() {
		t.Fatal("completed loading is not done")
	}
	p.restart()
	if p.done() {
		t.Fatal("a restarted meshing pass still permits world edits")
	}
}

// ownX and ownZ are a place on player 1's land, clear of the roads and the
// hearth, where the tests below build: player 1's hexagon is straight
// south of the Heart, its middle 611 blocks from the heart's.
const ownX, ownZ = world.WorldSizeX/2 - 15, world.WorldSizeZ/2 + 611 + 45

func TestAnEditNeedsTheTargetStillInReach(t *testing.T) {
	w := new(world.World)
	w.Set(ownX+20, 10, ownZ, world.Stone)
	g := &game{valley: w, land: worldgen.New(1, 1), eye: [3]float64{ownX + 10.5, 10.5, ownZ + 0.5}, brush: build.Tiny, bar: proto.DefaultBar()}
	g.target = aimAt([3]int{ownX + 20, 10, ownZ}, [3]int{ownX + 19, 10, ownZ})

	// The player ran on after the press: the block is now 14.5 blocks away.
	g.eye[0] = ownX + 5.5
	if e := g.edit(buildBreak); e.Changed != 0 || w.At(ownX+20, 10, ownZ) != world.Stone {
		t.Errorf("broke a block out of reach: %+v", e)
	}
	if e := g.edit(buildPlace); e.Changed != 0 || w.At(ownX+19, 10, ownZ) != world.Air {
		t.Errorf("placed a block out of reach: %+v", e)
	}
	// Back in reach, both work.
	g.eye[0] = ownX + 10.5
	if e := g.edit(buildPlace); e.Changed != 1 || w.At(ownX+19, 10, ownZ) != world.Planks {
		t.Errorf("in reach, place changed %d blocks and left %v", e.Changed, w.At(ownX+19, 10, ownZ))
	}
	if e := g.edit(buildBreak); e.Changed != 1 || w.At(ownX+20, 10, ownZ) != world.Air {
		t.Errorf("in reach, dig changed %d blocks", e.Changed)
	}
}

// A player changes blocks on their own land only: not on the heart, not on
// another player's land, and not on a road.
func TestEditsAreRefusedOffThePlayersOwnLand(t *testing.T) {
	land := worldgen.New(1, 2)
	grid := land.Grid()
	for name, n := range map[string]int{"the heart": 0, "another player's land": 2, "the road at their own hearth": 1} {
		cx, cz := grid.Centre(hexgrid.Old.Place(n))
		x, z := int(cx)+40, int(cz)+40
		if n == 1 {
			hx, hz := home(land)
			x, z = int(hx), int(hz)
		}
		w := new(world.World)
		w.Set(x, 10, z, world.Stone)
		g := &game{valley: w, land: land, brush: build.Tiny, eye: [3]float64{float64(x) + 0.5, 13.5, float64(z) + 0.5}}
		g.target = aimAt([3]int{x, 10, z}, [3]int{x, 11, z})
		g.rayFrom, g.rayDir = g.eye, [3]float64{0, -1, 0}
		if e := g.edit(buildBreak); e.Changed != 0 || w.At(x, 10, z) != world.Stone {
			t.Errorf("%s: dig changed %d blocks", name, e.Changed)
		}
		if e := g.edit(buildPlace); e.Changed != 0 || w.At(x, 11, z) != world.Air {
			t.Errorf("%s: place changed %d blocks", name, e.Changed)
		}
		if e := g.chipAway(); e.Changed != 0 || w.PartAt(x, 10, z) != nil {
			t.Errorf("%s: chip changed %d blocks", name, e.Changed)
		}
	}
	// The same three edits on the player's own open land all work.
	w := new(world.World)
	w.Set(ownX, 10, ownZ, world.Stone)
	g := &game{valley: w, land: land, brush: build.Tiny, eye: [3]float64{ownX + 0.5, 13.5, ownZ + 0.5}, bar: proto.DefaultBar()}
	g.target = aimAt([3]int{ownX, 10, ownZ}, [3]int{ownX, 11, ownZ})
	g.rayFrom, g.rayDir = g.eye, [3]float64{0, -1, 0}
	if e := g.chipAway(); e.Changed == 0 {
		t.Error("on the player's own land, chip changed nothing")
	}
	if e := g.edit(buildPlace); e.Changed != 1 {
		t.Errorf("on the player's own land, place changed %d blocks", e.Changed)
	}
	if e := g.edit(buildBreak); e.Changed != 1 {
		t.Errorf("on the player's own land, dig changed %d blocks", e.Changed)
	}
}

func TestChipDoesNotReachPastTheArm(t *testing.T) {
	w := new(world.World)
	if !w.Set(ownX+11, 10, ownZ, world.Stone) || !w.Set(ownX+28, 10, ownZ, world.Stone) {
		t.Fatal("could not arrange targets")
	}
	// Picking still sees the near block as whole, but its centre has already
	// been chipped away. Chip follows that hole to the next remaining piece.
	w.Carve(ownX+11, 10, ownZ, func(_, sy, sz int) bool { return sy == 4 && sz == 4 })
	g := &game{
		valley:  w,
		land:    worldgen.New(1, 1),
		eye:     [3]float64{ownX + 10.5, 10.5, ownZ + 0.5},
		target:  target{hit: [3]int{ownX + 11, 10, ownZ}, ok: true},
		rayFrom: [3]float64{ownX + 10.5, 10.5, ownZ + 0.5},
		rayDir:  [3]float64{1, 0, 0},
	}
	if e := g.chipAway(); e.Changed != 0 || w.PartAt(ownX+28, 10, ownZ) != nil {
		t.Fatalf("the chip reached a block beyond the arm: %+v", e)
	}
	// With the arm's reach taken away as the reason, the far block is one
	// the player may change: the same chip with a long reach takes it.
	if e := build.ChipIf(w, g.rayFrom, g.rayDir, 40, chipRadius, g.may); e.Changed == 0 {
		t.Fatal("the far block could not be chipped at all, so the test above proves nothing")
	}
}

func TestPlainLookDropsDistantPropPatches(t *testing.T) {
	p := newProps(new(world.World))
	p.patches[[2]int{0, 0}] = propPatch{}
	s := scene{look: plain, props: p}

	if s.prepareProps(float32((propReach+2)*propSpan), 0) {
		t.Fatal("plain look asked to draw props")
	}
	if len(p.patches) != 0 {
		t.Fatalf("plain look kept %d distant prop patches", len(p.patches))
	}
}

// Growing the world moves the same ground cover without changing the
// per-voxel colour variation within a prop.
func TestPropVoxelColourMovesWithTheLand(t *testing.T) {
	const oldX, oldZ, voxel = 700, 410, 3
	want := float32(15589057) / 0x1000000 // the old hash at (oldX*7+voxel, oldZ*13+voxel)
	if got := propVoxelChance(oldX+world.LandShift, oldZ+world.LandShift, voxel); got != want {
		t.Errorf("moved prop voxel chance = %v, want the old value %v", got, want)
	}
}

func TestBorderOfAHexagonFollowsTheGround(t *testing.T) {
	land := worldgen.New(1, 1)
	g := land.Grid()
	mine := hexgrid.Old.Place(1)
	cx, cz := g.Centre(mine)
	// Flat ground 10 high under the whole hexagon and a little beyond.
	w := new(world.World)
	for x := int(cx - g.Side - 4); x < int(cx+g.Side+4); x++ {
		for z := int(cz - g.Side - 4); z < int(cz+g.Side+4); z++ {
			for y := 0; y < 10; y++ {
				w.Set(x, y, z, world.Stone)
			}
		}
	}
	p := newPlot()
	if p.shown || len(p.lines) != 0 {
		t.Fatal("a new border shows something")
	}
	p.toggle(w, g, mine)
	if !p.shown || len(p.lines) == 0 || len(p.lines)%2 != 0 || len(p.posts) < 6 {
		t.Fatalf("shown %v, %d line points and %d posts", p.shown, len(p.lines), len(p.posts))
	}
	// The border is a closed loop on the hexagon's edge, on the ground.
	for j := 0; j < len(p.lines); j += 2 {
		a, b := p.lines[j], p.lines[j+1]
		if next := p.lines[(j+2)%len(p.lines)]; b != next {
			t.Fatalf("segment %d ends at %v and the next starts at %v", j/2, b, next)
		}
		if out := g.Outside(mine, float64(a.X), float64(a.Z)); math.Abs(out) > 1e-3 {
			t.Fatalf("a border point is %v blocks off the hexagon's edge", out)
		}
		if a.Y != 10 {
			t.Fatalf("a border point is at height %v, want 10", a.Y)
		}
	}
	// It takes the ground just inside: with the land outside gone, the
	// border stays up.
	for x := 0; x < world.WorldSizeX; x += 1 {
		for z := 0; z < world.WorldSizeZ; z += 1 {
			if w.At(x, 0, z) != world.Air && g.Outside(mine, float64(x)+0.5, float64(z)+0.5) > 0 {
				for y := 0; y < 10; y++ {
					w.Set(x, y, z, world.Air)
				}
			}
		}
	}
	p.show(w, g, mine)
	low := 0
	for _, at := range p.lines {
		if at.Y != 10 {
			low++
		}
	}
	if low > len(p.lines)/50 {
		t.Errorf("%d of %d border points fell where the land outside is gone", low, len(p.lines))
	}
	p.toggle(w, g, mine)
	if p.shown || len(p.lines) != 0 || len(p.posts) != 0 {
		t.Fatal("the border did not hide")
	}
}

func TestWhose(t *testing.T) {
	land := worldgen.New(1, 2)
	g := land.Grid()
	for n, want := range map[int]string{0: "the heart", 1: "your own land", 2: "the land of player 2", 3: "fogged land", 25: "fogged land", 40: "no land"} {
		x, z := g.Centre(hexgrid.Old.Place(n))
		if got := whose(land, 1, x, z); got != want {
			t.Errorf("hexagon %d is %q, want %q", n, got, want)
		}
	}
	x, z := g.Centre(hexgrid.Old.Place(1))
	if got := whose(land, 2, x, z); got != "the land of player 1" {
		t.Errorf("to player 2, player 1's land is %q", got)
	}
}

func TestGroundAtSkipsTreesAndStopsOnWater(t *testing.T) {
	w := new(world.World)
	w.Set(5, 0, 5, world.Stone)
	w.Set(5, 1, 5, world.Grass)
	w.Set(5, 2, 5, world.Log)
	w.Set(5, 3, 5, world.Leaves)
	if got := groundAt(w, 5, 5); got != 2 {
		t.Errorf("ground under a tree is at %v, want 2", got)
	}
	w.Set(6, 0, 5, world.Sand)
	w.Set(6, 1, 5, world.Water)
	w.Set(6, 2, 5, world.Water)
	if got := groundAt(w, 6, 5); got != 3 {
		t.Errorf("the top of water is at %v, want 3", got)
	}
	if got := groundAt(w, 9, 9); got != 0 {
		t.Errorf("an empty column has ground at %v, want 0", got)
	}
	if got := groundAt(w, -4, 9000); got != 0 {
		t.Errorf("a column outside the world has ground at %v, want 0", got)
	}
}

// The light on the character follows it into shadow smoothly, and ends at
// the light of where it stands.
func TestTheLightOnTheCharacterFollowsTheLand(t *testing.T) {
	w := new(world.World)
	for x := 0; x < 64; x++ {
		for z := 0; z < 64; z++ {
			w.Set(x, 10, z, world.Stone)
			if x < 32 {
				w.Set(x, 30, z, world.Stone) // a roof over the west half
			}
		}
	}
	g := &game{valley: w, sun: 1}
	g.eye = [3]float64{10.5, 11 + physics.EyeHeight, 10.5}
	g.lightFigure(1.0 / 60)
	if g.sun >= 1 || g.sun < 0.8 {
		t.Errorf("one frame under the roof: sun %v, want a little less than 1", g.sun)
	}
	for i := 0; i < 120; i++ {
		g.lightFigure(1.0 / 60)
	}
	if g.sun > 0.01 {
		t.Errorf("two seconds under the roof: sun %v, want about 0", g.sun)
	}
	g.eye = [3]float64{60.5, 11 + physics.EyeHeight, 60.5}
	g.lightFigure(5) // a long frame goes all the way, and no further
	if g.sun != 1 {
		t.Errorf("in the open after a long frame: sun %v, want 1", g.sun)
	}
}

// The block shader has one place for the lookup of the character's shadow,
// and uses it once the lookup is put in.
func TestTheBlockShaderLooksTheShadowUp(t *testing.T) {
	if strings.Count(blockFragmentShader, "// SHADOW\n") != 1 {
		t.Fatal("the block shader has no one place for the shadow lookup")
	}
	got := figure.WithShadow(blockFragmentShader)
	if strings.Contains(got, "// SHADOW") {
		t.Error("the block shader still has the placeholder")
	}
	def, use := strings.Index(got, "float figureShade(vec3 world)"), strings.Index(got, "figureShade(fragWorld")
	if def < 0 || use < 0 || def > use {
		t.Errorf("the block shader does not define the lookup (%d) before it uses it (%d)", def, use)
	}
}

// The block shader is filled in whole, and takes off a tile's own width
// and height per block on a joined face (mesh.Mesh's Repeats).
func TestTheBlockShaderLaysATileOnEachBlock(t *testing.T) {
	got := blockFragment()
	if strings.Contains(got, "%!") {
		t.Fatalf("the block shader is not filled in:\n%s", got)
	}
	u0, v0, u1, v1 := atlas.UV(0)
	want := fmt.Sprintf("vec2(%s, %s) * floor(fragRepeat)",
		strconv.FormatFloat(float64(u1-u0), 'f', -1, 32), strconv.FormatFloat(float64(v0-v1), 'f', -1, 32))
	// A tile's span is a little under one tile of the atlas: the inset.
	tile := float32(atlas.TileSize) / atlas.Size
	if !strings.Contains(got, want) || u1-u0 > tile || u1-u0 < tile*0.99 || v0-v1 > -tile*0.99 {
		t.Errorf("the block shader does not take off %s", want)
	}
	if !strings.Contains(blockVertexShader, "in vec2 vertexTexCoord2;") {
		t.Error("the block vertex shader does not read the repeats")
	}
}

func TestAPatchsSphereHoldsItsProps(t *testing.T) {
	m := propPatch{lo: 20, hi: 23}
	middle, r := m.sphere(2, 5)
	for _, c := range [][3]float64{
		{2 * propSpan, 20, 5 * propSpan},         // a near corner, low
		{3 * propSpan, 23, 6 * propSpan},         // the far corner, high
		{2*propSpan + 16, 21.5, 5*propSpan + 16}, // the middle
		{3 * propSpan, 20, 5 * propSpan},         // another corner
	} {
		d := math.Sqrt((c[0]-middle[0])*(c[0]-middle[0]) + (c[1]-middle[1])*(c[1]-middle[1]) + (c[2]-middle[2])*(c[2]-middle[2]))
		if d > r {
			t.Errorf("a prop at %v is %v from the middle, outside the sphere of %v", c, d, r)
		}
	}
	if r > propSpan {
		t.Errorf("a patch's sphere is %v, larger than the patch needs", r)
	}
}

// The Keep's caverns are not drawn from over the Crag, far from the
// camera: from the Keep or the sky over it, the hall's walls and the Root
// cost nothing to draw. Near ones are, down a well; and all are from the
// Chasm, or down in the caverns (#433).
func TestTheKeepsCavernsAreLeftOutFromAbove(t *testing.T) {
	l := worldgen.New(1, 1)
	var k keepRock
	k.x, k.z, k.radius, k.top, k.wells, k.ok = l.KeepHidden()
	if !k.ok {
		t.Fatal("the shipped Keep has no caverns")
	}
	hall := [3]float64{k.x - 112, 208, k.z - 16} // the chunk over the lake west of the Root
	sky := [3]float64{k.x + 120, 400, k.z}       // the -bench flight
	yard := [3]float64{k.x + 146, k.top + 20, k.z + 84}
	if !k.hides(sky, hall) || !k.hides(yard, hall) {
		t.Error("the hall is drawn from over the Keep")
	}
	if k.hides(yard, [3]float64{k.x + 146, 176, k.z + 84}) {
		t.Error("the shore under a well is left out from the well's top")
	}
	if k.hides([3]float64{k.x + 300, 170, k.z - 300}, hall) || k.hides([3]float64{k.x, 200, k.z}, hall) {
		t.Error("the hall is left out from the Chasm or from in it")
	}
	if k.hides(sky, [3]float64{k.x + 16, k.top + 16, k.z - 16}) {
		t.Error("a chunk at the Crag's top is left out")
	}
	// Flying high over the Hearthyard, a keeper sees down a well to its
	// stair far under them (Codex confirmation F1).
	if k.hides([3]float64{k.x + 110, k.top + 218, k.z + 60}, [3]float64{k.x + 146, 240, k.z + 84}) {
		t.Error("a well's stair is left out")
	}
	if k.hides(sky, [3]float64{k.x + k.radius, 208, k.z}) {
		t.Error("a chunk by the Crag's cliff is left out")
	}
	bed := [3]float64{k.x + 112, 112, k.z}
	if k.deepHides([3]float64{k.x, 170, k.z}, bed) {
		t.Error("the Underlake's bed is left out through its transparent water from inside the cavern")
	}
	if !k.deepHides([3]float64{k.x, 400, k.z}, bed) {
		t.Error("the Underlake's bed is drawn from over the Keep")
	}
}

// From in the great cavern, the Keep over its roof and the land past the
// Chasm are not drawn: rock stands between, but for the wells and the
// tunnels (#433).
func TestTheKeepIsLeftOutFromTheCavern(t *testing.T) {
	l := worldgen.New(1, 1)
	var h keepHall
	h.x, h.z, h.reach, h.bottom, h.top, h.ok = l.KeepHall()
	_, _, _, outer, _, _, _ := l.KeepMist()
	var k keepRock
	k.x, k.z, k.radius, k.top, k.wells, k.ok = l.KeepHidden()
	h.chasm, h.wells = float64(outer), k.wells
	if !h.ok {
		t.Fatal("the shipped Keep has no caverns")
	}
	in := [3]float64{h.x + 120, 256, h.z} // the -bench flight
	if !h.in(in) {
		t.Fatal("the -bench flight is not in the hall")
	}
	if !h.hides(in, [3]float64{h.x, h.top + 80, h.z}) {
		t.Error("the Keep over the roof is drawn from the hall")
	}
	if !h.hides(in, [3]float64{h.x + h.chasm + 80, 176, h.z}) {
		t.Error("the land past the Chasm is drawn from the hall")
	}
	w := k.wells[0]
	if h.hides(in, [3]float64{(w[0] + w[2]) / 2, h.top + 80, (w[1] + w[3]) / 2}) {
		t.Error("the sky end of a well is left out from the hall")
	}
	if h.hides(in, [3]float64{h.x + h.chasm - 16, 176, h.z}) || h.hides(in, [3]float64{h.x - 120, 208, h.z}) {
		t.Error("the Chasm or the hall is left out from the hall")
	}
	if h.hides([3]float64{h.x, 400, h.z}, [3]float64{h.x, h.top + 80, h.z}) {
		t.Error("the Keep is left out from over it")
	}
}

// Far chunks deep in the rock are not drawn while the camera is over the
// rock; near ones are, and all are once the camera is down in it (#368).
func TestChunksDeepInTheRockAreLeftOutFromAbove(t *testing.T) {
	ground := [3]float64{1000, 195, 1000}
	deep := [3]float64{1016 + 96, 112, 1016}
	if !underRock(ground, deep) {
		t.Error("a far cavern chunk is drawn from the ground")
	}
	if underRock(ground, [3]float64{1016, 112, 1016}) {
		t.Error("a cavern chunk under the camera is left out")
	}
	if underRock(ground, [3]float64{1016 + 96, 144, 1016}) {
		t.Error("a chunk of the ways in's depth is left out")
	}
	if underRock([3]float64{1000, 150, 1000}, deep) {
		t.Error("a cavern chunk is left out with the camera down in the rock")
	}
}

// A torch is put as a whole block even with a brush under a block (#400):
// it has its own shape, so the aim is at blocks, not small cubes.
func TestATorchIsAimedAsAWholeBlock(t *testing.T) {
	w := new(world.World)
	cell := [3]int{14, 11, 10}
	w.Set(cell[0], cell[1], cell[2], world.Stone)
	g := &game{valley: w, eye: [3]float64{10.5, 11.5, 10.5}, brush: 1}
	g.cam.X, g.cam.Y, g.cam.Z = 10.5, 11.5, 10.5
	g.bar = proto.DefaultBar()
	if got := g.lookAt(0, 0, 16.0/9); !got.tiny {
		t.Fatalf("with a block and a small brush the aim is %+v, want small cubes", got)
	}
	g.bar[0] = proto.BarSlot{Kind: proto.BarBlock, Index: slices.Index(build.Palette, world.Torch)}
	if got := g.lookAt(0, 0, 16.0/9); got.tiny || got.hit != cell {
		t.Fatalf("with a torch the aim is %+v, want the whole block %v", got, cell)
	}
}

func TestTheCameraAgainstAWallDoesNotExtendChipReach(t *testing.T) {
	w := new(world.World)
	g := &game{valley: w, land: worldgen.New(1, 1), chip: true,
		eye: [3]float64{ownX + 10.5, 13.3, ownZ + 0.5}}
	w.Set(ownX+9, 14, ownZ, world.Stone)
	w.Set(ownX+13, 14, ownZ, world.Stone)
	w.Carve(ownX+13, 14, ownZ, func(_, sy, sz int) bool { return sy == 4 && sz == 4 })
	w.Set(ownX+28, 14, ownZ, world.Stone)
	frame(g)
	g.target = g.lookAt(0, 0, 1)
	if !g.reachable() || g.target.hit[0] != ownX+13 {
		t.Fatalf("expected the near block under the reticle, got %+v", g.target)
	}
	if e := g.chipAway(); e.Changed != 0 {
		t.Fatal("chipped through the hole beyond the arm's reach")
	}
}
