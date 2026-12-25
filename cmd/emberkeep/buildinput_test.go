package main

import (
	"math"
	"reflect"
	"sort"
	"sync"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/build"
	"github.com/TysonLabs/emberkeep/internal/hexgrid"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/view"
	"github.com/TysonLabs/emberkeep/internal/world"
	"github.com/TysonLabs/emberkeep/internal/worldgen"
)

// aimDown aims at the top of the block under an empty cell, at the middle
// of that face: a place of brush 1 fills the cell.
func aimDown(cell [3]int) target {
	hit := [3]int{cell[0], cell[1] - 1, cell[2]}
	return target{hit: hit, before: cell, ok: true, face: build.Face{
		Hit: hit, Normal: [3]int{0, 1, 0},
		At: [3]float64{float64(cell[0]) + 0.5, float64(cell[1]), float64(cell[2]) + 0.5},
	}}
}

// aimAt aims at the face of the block hit that faces the cell before it,
// at the middle of that face.
func aimAt(hit, before [3]int) target {
	f := build.Face{Hit: hit}
	for a := range f.At {
		f.Normal[a] = before[a] - hit[a]
		f.At[a] = float64(hit[a]) + 0.5 + 0.5*float64(f.Normal[a])
	}
	return target{hit: hit, before: before, ok: true, face: f}
}

func TestAPressReleasedWithinTheFrameStillEditsOnce(t *testing.T) {
	var r holdRepeat
	if !r.step(true, false, 1.0/20) {
		t.Fatal("a press let go before the frame did not edit")
	}
	for i := 0; i < 40; i++ {
		if r.step(false, false, 1.0/20) {
			t.Fatalf("frame %d after the click edited again", i)
		}
	}
	// A press acts at once, not when the button comes up.
	if !r.step(true, true, 1.0/20) {
		t.Error("a press did not edit at once")
	}
}

func TestAPressReleasedInTheModeChangeFrameNeverEdits(t *testing.T) {
	g := &game{changingMode: true, clicks: [2]bool{true, false}}
	// update checks the physical buttons before work consumes clicks. The
	// quick press is already up, but its saved event must keep the guard set.
	g.modeButtons(false, false)
	if !g.changingMode {
		t.Fatal("update cleared the mode-change guard before the saved press was consumed")
	}
	if dig, place := g.buildButtons(true, g.clicks, [2]bool{}, 0.016); dig || place {
		t.Errorf("the press from the mode-change frame edited: dig %v place %v", dig, place)
	}
	// On the next frame the event has been consumed; with both physical
	// buttons up, new presses may be accepted again.
	g.clicks = [2]bool{}
	g.modeButtons(false, false)
	if g.changingMode {
		t.Error("the guard remained after the saved press and both buttons were gone")
	}
}

// edits counts the edits of a button pressed and held for seconds at a
// frame rate.
func edits(fps, seconds float64) int {
	var r holdRepeat
	dt := 1 / fps
	n := 0
	for i := 0; float64(i)*dt < seconds; i++ {
		if r.step(i == 0, true, dt) {
			n++
		}
	}
	return n
}

func TestAHeldButtonRepeatsAtTheSameRateAtAnyFrameRate(t *testing.T) {
	const seconds = 3.0
	want := 1 + int(seconds/buildRepeat) // the press, then 5 a second
	for _, fps := range []float64{20, 60, 144, 37} {
		if got := edits(fps, seconds); got < want-1 || got > want+1 {
			t.Errorf("at %v frames a second, %d edits in %v s, want %d (±1)", fps, got, seconds, want)
		}
	}
}

func TestALongStallEditsOnceNotInABurst(t *testing.T) {
	var r holdRepeat
	r.step(true, true, 0.016)
	if !r.step(false, true, 1.5) {
		t.Fatal("no edit after a long frame")
	}
	if r.step(false, true, 0.016) {
		t.Error("the stall's missed edits came in a burst")
	}
	// Time that is not a number, or none, edits nothing and spoils nothing.
	if r.step(false, true, math.NaN()) || r.step(false, true, 0) || r.step(false, true, -1) {
		t.Error("a bad frame time edited")
	}
}

func TestTheBuildButtons(t *testing.T) {
	g := &game{}
	press, down := [2]bool{true, false}, [2]bool{true, false}
	// With the mouse free nothing in the world is edited.
	if dig, place := g.buildButtons(false, press, down, 0.016); dig || place {
		t.Error("a press with the mouse free edited")
	}
	if dig, place := g.buildButtons(true, press, down, 0.016); !dig || place {
		t.Errorf("a left press: dig %v place %v", dig, place)
	}
	// Both held: neither repeats, but a new press still acts.
	g = &game{}
	g.buildButtons(true, [2]bool{true, false}, [2]bool{true, false}, 0.016)
	if dig, place := g.buildButtons(true, [2]bool{false, true}, [2]bool{true, true}, 0.016); dig || !place {
		t.Errorf("a right press with the left held: dig %v place %v", dig, place)
	}
	for i := 0; i < 60; i++ {
		if dig, place := g.buildButtons(true, [2]bool{}, [2]bool{true, true}, 0.016); dig || place {
			t.Fatal("a button repeated while both were held")
		}
	}
	// A press held across a mode change, or the click that closed a menu,
	// never edits, even when it is seen as a press.
	g = &game{}
	g.settle()
	if dig, place := g.buildButtons(true, press, down, 0.016); dig || place {
		t.Error("the click that closed a menu edited")
	}
	g.buildButtons(true, [2]bool{}, [2]bool{}, 0.016) // both let go
	if dig, _ := g.buildButtons(true, press, down, 0.016); !dig {
		t.Error("a new press after the release did not edit")
	}
}

func TestTheBuildButtonsResumeAfterAChord(t *testing.T) {
	g := &game{}
	// Start holding left, then press and hold right too. The right press
	// acts, but neither button repeats while both remain down.
	g.buildButtons(true, [2]bool{true, false}, [2]bool{true, false}, 0.016)
	if dig, place := g.buildButtons(true, [2]bool{false, true}, [2]bool{true, true}, 0.016); dig || !place {
		t.Fatalf("a right press into the chord: dig %v place %v", dig, place)
	}
	for i := 0; i < 20; i++ {
		if dig, place := g.buildButtons(true, [2]bool{}, [2]bool{true, true}, 0.05); dig || place {
			t.Fatalf("frame %d repeated while both buttons were held", i)
		}
	}
	// Releasing right leaves left physically held. It resumes its repeat
	// without making the player release and press it again.
	if dig, place := g.buildButtons(true, [2]bool{}, [2]bool{true, false}, buildRepeat); !dig || place {
		t.Errorf("after the chord: dig %v place %v", dig, place)
	}
}

func TestBuildModeTurnsTheCharacterWithTheCapturedMouse(t *testing.T) {
	held := view.Controls{Turn: 1, LeftButton: true, RightButton: true}
	// Captured: the mouse turns the character and the camera, A and D step
	// aside, and the buttons walk nowhere. Since #284 fighting mode steers
	// the same way, so lockedSteering takes no mode.
	st := view.Steer(lockedSteering(held, true))
	if !st.MouseCaptured || !st.MouseTurnsCharacter || st.Forward != 0 || st.Right != 1 || st.KeyTurn != 0 {
		t.Errorf("captured: %+v", st)
	}
	// Mouse free: the buttons steer nothing; A and D turn.
	st = view.Steer(lockedSteering(held, false))
	if st.MouseCaptured || st.MouseTurnsCharacter || st.Forward != 0 || st.KeyTurn != 1 {
		t.Errorf("free: %+v", st)
	}
}

func TestBuildModeCapturesTheMouseInThirdPerson(t *testing.T) {
	g := &game{third: true}
	if !g.wantsMouse(true, false) || g.wantsMouse(false, false) {
		t.Error("in third person build mode the mouse is not captured as Tab says")
	}
	g.at.menu = true
	if g.wantsMouse(true, false) {
		t.Error("with a menu open the mouse is captured")
	}
}

// buildLand is the land of buildGame, made once: it takes seconds.
var buildLand = sync.OnceValue(func() *world.World { return worldgen.New(1, 2).Generate() })

// buildGame is a game on player 1's own land, standing on the ground with
// a floor of stone in front of it.
func buildGame(t *testing.T) (*game, [3]int) {
	t.Helper()
	old := me
	me = 1
	t.Cleanup(func() { me = old })
	l := worldgen.New(1, 2)
	w := buildLand().Clone()
	x, z := l.Grid().Centre(hexgrid.Old.Place(1))
	g := newGame(l, w, x, z)
	ground := [3]int{int(x) + 30, 0, int(z) + 50}
	ground[1] = l.Ground(ground[0], ground[2])
	for dx := -6; dx <= 6; dx++ {
		for dz := -6; dz <= 6; dz++ {
			for dy := -2; dy < 0; dy++ {
				w.Set(ground[0]+dx, ground[1]+dy, ground[2]+dz, world.Stone)
			}
			for dy := 0; dy < 10; dy++ {
				w.Set(ground[0]+dx, ground[1]+dy, ground[2]+dz, world.Air)
			}
		}
	}
	g.player.Pos = [3]float64{float64(ground[0]) - 7.5, float64(ground[1]), float64(ground[2]) + 0.5}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	if !g.may(ground[0], ground[1], ground[2]) {
		t.Fatal("the test's floor is not the player's own land")
	}
	return g, ground
}

// changedCells lists the cells that differ between two looks at a box of
// the world, sorted.
func snapshot(w *world.World, lo, hi [3]int) map[[3]int]world.BlockID {
	m := map[[3]int]world.BlockID{}
	for x := lo[0]; x <= hi[0]; x++ {
		for y := lo[1]; y <= hi[1]; y++ {
			for z := lo[2]; z <= hi[2]; z++ {
				m[[3]int{x, y, z}] = w.At(x, y, z)
			}
		}
	}
	return m
}

func sorted(cells [][3]int) [][3]int {
	out := append([][3]int(nil), cells...)
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		if a[1] != b[1] {
			return a[1] < b[1]
		}
		return a[2] < b[2]
	})
	return out
}

// TestThePreviewIsWhatChanges: for each brush, face and lean, the cells
// the preview shows are the cells the edit then changes.
func TestThePreviewIsWhatChanges(t *testing.T) {
	// The player stands 7.5 blocks from the pillar: an 8 block brush would
	// reach her, so sizes go to 6 here.
	for _, size := range []int{1, 2, 3, 4, 6} {
		for _, kind := range []buildEdit{buildPlace, buildBreak} {
			for _, lean := range []float64{0.2, 0.7} {
				g, ground := buildGame(t)
				g.brush = size * build.Tiny
				// A pillar to aim at from every side.
				p := [3]int{ground[0], ground[1], ground[2]}
				for dy := 0; dy < 6; dy++ {
					g.valley.Set(p[0], p[1]+dy, p[2], world.Brick)
				}
				hit := [3]int{p[0], p[1] + 2, p[2]}
				for _, n := range [][3]int{{-1, 0, 0}, {0, 0, 1}, {0, 0, -1}, {1, 0, 0}} {
					f := build.Face{Hit: hit, Normal: n}
					for a := range f.At {
						f.At[a] = float64(hit[a]) + lean
						if n[a] > 0 {
							f.At[a] = float64(hit[a] + 1)
						} else if n[a] < 0 {
							f.At[a] = float64(hit[a])
						}
					}
					g.target = target{hit: hit, ok: true, face: f}
					pv := g.preview()
					want := pv.places
					if kind == buildBreak {
						want = pv.breaks
					}
					lo, hi := [3]int{p[0] - 6, p[1] - 3, p[2] - 6}, [3]int{p[0] + 6, p[1] + 9, p[2] + 6}
					before := snapshot(g.valley, lo, hi)
					g.edit(kind)
					var got [][3]int
					for c, b := range snapshot(g.valley, lo, hi) {
						if before[c] != b {
							got = append(got, c)
						}
					}
					if len(want) == 0 || !reflect.DeepEqual(sorted(got), sorted(want)) {
						t.Fatalf("brush %d kind %d face %v lean %v: changed %v, the preview showed %v", size, kind, n, lean, sorted(got), sorted(want))
					}
					// Put the world back for the next face.
					for c, b := range before {
						g.valley.Set(c[0], c[1], c[2], b)
					}
				}
			}
		}
	}
}

func TestThePreviewShowsWhatIsRefusedInOrange(t *testing.T) {
	g, ground := buildGame(t)
	g.brush = 2 * build.Tiny
	// Into the player's own body: the place is refused, and does nothing.
	feet := [3]int{int(math.Floor(g.player.Pos[0])), ground[1], int(math.Floor(g.player.Pos[2]))}
	g.target = aimDown(feet)
	pv := g.preview()
	if len(pv.places) != 0 || len(pv.placeRefuse) == 0 {
		t.Errorf("into the body: places %v, refused %v", pv.places, pv.placeRefuse)
	}
	if e := g.edit(buildPlace); e.Changed != 0 {
		t.Error("a place into the body changed blocks")
	}
	// Out of reach: shown refused, and nothing is edited.
	g.target = aimDown([3]int{ground[0] + 5, ground[1], ground[2]})
	g.player.Pos[0] -= 20
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	g.target.ok, g.target.far = false, true
	pv = g.preview()
	if len(pv.places) != 0 || len(pv.placeRefuse) == 0 || len(pv.breaks) != 0 || len(pv.breakRefuse) == 0 {
		t.Errorf("out of reach: %+v", pv)
	}
	if e := g.edit(buildPlace); e.Changed != 0 {
		t.Error("a place out of reach changed blocks")
	}
	// Nothing aimed at, fighting mode and chipping show nothing.
	g.target = target{}
	if g.preview() != nil {
		t.Error("a preview with nothing aimed at")
	}
	g.target, g.chip = aimDown(ground), true
	if g.preview() != nil {
		t.Error("a preview while chipping")
	}
}

// TestAServerAgreesWithAnEditOffTheGrid: the game asks for a brush that is
// not on the grid as grid cubes, and the server's world comes out the same:
// it has nothing to put right.
func TestAServerAgreesWithAnEditOffTheGrid(t *testing.T) {
	oldPlayers, oldJoin := startPlayers, joinAddr
	startPlayers, joinAddr = 2, ""
	defer func() { startPlayers, joinAddr = oldPlayers, oldJoin }()
	link, welcome, valley, _, err := enter(5, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer link.Close()
	l := worldgen.New(5, 2)
	g := newGame(l, valley, welcome.At[0], welcome.At[2])
	g.link = link
	old := me
	me = welcome.You
	defer func() { me = old }()
	x, z := l.Grid().Centre(hexgrid.Old.Place(welcome.You))
	cell := [3]int{int(x) + 41, 0, int(z) + 39} // odd: off the grid of 2 and 4
	cell[1] = l.Ground(cell[0], cell[2]) | 1
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			valley.Set(cell[0]+dx, cell[1]-1, cell[2]+dz, world.Stone)
		}
	}
	g.player.Pos = [3]float64{float64(cell[0]) - 6, float64(cell[1]), float64(cell[2])}
	g.from = eye(&g.player)
	g.to, g.eye = g.from, g.from
	// The game's copy and the server's differ by the floor laid above; the
	// server is told of it the same way.
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			g.tell(proto.Place{Cell: [3]int{cell[0] + dx, cell[1] - 1, cell[2] + dz}, Size: 1, Block: world.Stone})
		}
	}
	g.hear(link.Events())
	for _, size := range []int{2, 4} {
		g.brush = size * build.Tiny
		g.target = aimDown(cell)
		g.target.face.At[0] += 0.3 // lean to the high side on x
		if e := g.edit(buildPlace); e.Changed == 0 {
			t.Fatalf("brush %d placed nothing", size)
		}
		if again := g.hear(link.Events()); again != nil {
			t.Errorf("brush %d: after the place the server put right %v", size, again)
		}
		g.target = aimDown([3]int{cell[0], cell[1] + size, cell[2]})
		if e := g.edit(buildBreak); e.Changed == 0 {
			t.Fatalf("brush %d broke nothing", size)
		}
		if again := g.hear(link.Events()); again != nil {
			t.Errorf("brush %d: after the break the server put right %v", size, again)
		}
	}
}

// Each edit that changes blocks gives its feedback once; one that changes
// nothing gives none.
func TestAnEditGivesItsFeedbackOnce(t *testing.T) {
	g, ground := buildGame(t)
	g.brush = 4 * build.Tiny
	g.target = aimAt([3]int{ground[0], ground[1] - 1, ground[2]}, ground)
	if e := g.edit(buildBreak); e.Changed == 0 || g.builds != 1 {
		t.Fatalf("a break of %d blocks gave feedback %d times, want 1", e.Changed, g.builds)
	}
	g.target = aimAt([3]int{ground[0], ground[1] + 8, ground[2]}, [3]int{ground[0], ground[1] + 9, ground[2]}) // air: nothing to break
	if e := g.edit(buildBreak); e.Changed != 0 || g.builds != 1 {
		t.Errorf("a break of nothing gave feedback: %d", g.builds)
	}
}

// One press of the left button does one kind of thing
// (docs/fine-building.md, "The left button").
func TestThePressThatTakesASmallThingBreaksNothing(t *testing.T) {
	type edit struct{ pressed, small, chip, first bool }
	for _, r := range []struct {
		name  string
		edits []edit
		want  []leftAct
	}{
		{"a block in hand, held on the lamp and then the wall behind", []edit{{true, false, false, true}, {}, {}}, []leftAct{leftTakes, leftNothing, leftNothing}},
		{"held along a wall over a lamp", []edit{{pressed: true}, {}, {first: true}, {}}, []leftAct{leftBreaks, leftBreaks, leftNothing, leftBreaks}},
		{"a small thing in hand, at the lamp", []edit{{true, true, false, true}, {small: true}}, []leftAct{leftTakes, leftNothing}},
		{"a small thing in hand, at the wall", []edit{{pressed: true, small: true}, {small: true}}, []leftAct{leftNothing, leftNothing}},
		{"a small thing in hand never chips", []edit{{pressed: true, small: true, chip: true}, {small: true, chip: true, first: true}}, []leftAct{leftNothing, leftNothing}},
		{"C chips through a lamp", []edit{{true, false, true, true}, {false, false, true, true}}, []leftAct{leftBreaks, leftBreaks}},
		{"another press", []edit{{pressed: true, first: true}, {}, {pressed: true}}, []leftAct{leftTakes, leftNothing, leftBreaks}},
	} {
		var h leftHold
		for i, e := range r.edits {
			if got := h.next(e.pressed, e.small, e.chip, e.first); got != r.want[i] {
				t.Errorf("%s: edit %d is %d, want %d", r.name, i, got, r.want[i])
			}
		}
	}
}
