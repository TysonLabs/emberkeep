package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

var three = []string{"Wayfarer", "Ironbound", "Emberforged"}

var gear = []string{"Plain sword", "Arming sword", "Keep shield"}

func TestPickTakesANumberOrAName(t *testing.T) {
	for asked, want := range map[string]int{"1": 0, "3": 2, "ironbound": 1, "Emberforged": 2} {
		if got, err := pick(asked, three); err != nil || got != want {
			t.Errorf("pick(%q) = %d, %v; want %d", asked, got, err, want)
		}
	}
	for _, asked := range []string{"0", "4", "-1", "nobody", ""} {
		if _, err := pick(asked, three); err == nil {
			t.Errorf("pick(%q) gave no error", asked)
		}
	}
}

func TestLayoutFitsEveryCellOnTheSheet(t *testing.T) {
	for _, n := range []int{1, 3, 5, 8, 9, 12, 24, 64} {
		g, err := layout(n, 360, 480)
		if err != nil {
			t.Fatalf("%d cells: %v", n, err)
		}
		if g.cols*g.rows < n || g.cols*(g.rows-1) >= n {
			t.Errorf("%d cells: %d columns by %d rows", n, g.cols, g.rows)
		}
		w, h := g.size()
		if w > maxSheet || h > maxSheet {
			t.Errorf("%d cells: the sheet is %dx%d, over %d", n, w, h, maxSheet)
		}
		seen := map[[2]int]bool{}
		for i := 0; i < n; i++ {
			x, y := g.place(i)
			if x < 0 || y < titleRoom || x+g.cellW > w || y+g.cellH+labelRoom > h || seen[[2]int{x, y}] {
				t.Errorf("%d cells: cell %d is at %d,%d on a sheet of %dx%d", n, i, x, y, w, h)
			}
			seen[[2]int{x, y}] = true
		}
	}
	// Wide cells are held to the widest a sheet can be.
	if g, err := layout(12, 1024, 256); err != nil || g.cols > maxSheet/1024 {
		t.Errorf("wide cells: %+v, %v", g, err)
	}
	for _, bad := range [][3]int{{0, 360, 480}, {4, 32, 480}, {4, 360, 2000}, {64, 1024, 1024}} {
		if _, err := layout(bad[0], bad[1], bad[2]); err == nil {
			t.Errorf("layout%v gave no error", bad)
		}
	}
}

func TestParseCell(t *testing.T) {
	if w, h, err := parseCell("360x480"); err != nil || w != 360 || h != 480 {
		t.Errorf("got %d, %d, %v", w, h, err)
	}
	if w, h, err := parseCell("200X100"); err != nil || w != 200 || h != 100 {
		t.Errorf("got %d, %d, %v", w, h, err)
	}
	for _, bad := range []string{"", "360", "x", "360x", "ax4", "3.5x4"} {
		if _, _, err := parseCell(bad); err == nil {
			t.Errorf("parseCell(%q) gave no error", bad)
		}
	}
}

// The camera stands where it is asked to, looks at the middle of the part,
// and is far enough back to see all of it.
func TestTheCameraSeesTheWholePart(t *testing.T) {
	b := pose.Standard
	for _, part := range focusNames {
		f, err := focusOn(part, b)
		if err != nil {
			t.Fatal(err)
		}
		if f.middle <= 0 || f.middle > b.Height() || f.span <= 0 {
			t.Errorf("%s: middle %v, span %v", part, f.middle, f.span)
		}
		for _, angle := range []float64{0, 90, 180, 320} {
			from, at := f.eye(angle)
			dx, dy, dz := float64(from[0]-at[0]), float64(from[1]-at[1]), float64(from[2]-at[2])
			flat := math.Hypot(dx, dz)
			seen := 2 * math.Hypot(flat, dy) * math.Tan(fieldOfView/2*math.Pi/180)
			if seen < f.span {
				t.Errorf("%s at %v: the camera sees %v blocks, the part is %v", part, angle, seen, f.span)
			}
			got := math.Mod(math.Atan2(dz, dx)*180/math.Pi+360, 360)
			if math.Abs(got-angle) > 1e-3 {
				t.Errorf("%s: asked to stand at %v, stands at %v", part, angle, got)
			}
			if at[0] != 0 || at[2] != 0 || math.Abs(float64(at[1])-f.middle) > 1e-6 || dy <= 0 {
				t.Errorf("%s: looks at %v from %v", part, at, from)
			}
		}
	}
	// The whole body's picture has the feet and the top of the head in it.
	f, _ := focusOn("body", b)
	if f.middle-f.span/2 > 0 || f.middle+f.span/2 < b.Height() {
		t.Errorf("the body's picture runs from %v to %v; the body from 0 to %v", f.middle-f.span/2, f.middle+f.span/2, b.Height())
	}
	if _, err := focusOn("tail", b); err == nil {
		t.Error("an unknown part gave no error")
	}
	// A creature has no human Body. When it is the selected model for a
	// line-up, the line-up still uses the standard human framing rather than
	// putting the camera at the origin with a span of zero.
	standard, _ := focusOn("body", pose.Standard)
	selectedCreature, _ := focusOn("body", pose.Body{})
	if selectedCreature != standard {
		t.Errorf("a line-up selected through a creature is framed %+v, want %+v", selectedCreature, standard)
	}
}

func TestCellsOfEachKindOfSheet(t *testing.T) {
	b := pose.Standard
	views, title, err := request{kind: "views", item: -1, model: 1, motion: "stand"}.cells(three, gear, b)
	if err != nil || len(views) != len(rounds) || !strings.Contains(title, "Ironbound") {
		t.Fatalf("views: %d cells, %q, %v", len(views), title, err)
	}
	for i, c := range views {
		if c.model != 1 || c.angle != rounds[i].angle || c.label != rounds[i].name || c.pose != views[0].pose {
			t.Errorf("view %d: %+v", i, c)
		}
	}

	line, _, err := request{kind: "lineup", item: -1, motion: "run", angle: 40}.cells(three, gear, b)
	if err != nil || len(line) != 3 {
		t.Fatalf("lineup: %d cells, %v", len(line), err)
	}
	for i, c := range line {
		if c.model != i || c.angle != 40 || !strings.Contains(c.label, three[i]) {
			t.Errorf("lineup %d: %+v", i, c)
		}
	}

	run, title, err := request{kind: "motion", item: -1, motion: "run", frames: 10, every: 0.05, angle: 90}.cells(three, gear, b)
	if err != nil || len(run) != 10 || !strings.Contains(title, "0.05") {
		t.Fatalf("motion: %d cells, %q, %v", len(run), title, err)
	}
	if run[0].pose == run[4].pose {
		t.Error("the moments of a run are all the same pose")
	}
	if run[3].label != "4  0.15 s" {
		t.Errorf("the fourth moment is labelled %q", run[3].label)
	}

	roll, title, err := request{kind: "motion", item: -1, motion: "roll", frames: 5, every: 0.05}.cells(three, gear, b)
	if err != nil || roll[0].label != "1  0%" || roll[4].label != "5  100%" || !strings.Contains(title, "start to end") {
		t.Errorf("roll: %v, %q, %v", roll, title, err)
	}

	for name, bad := range map[string]request{
		"item moving": {kind: "motion", item: 0, motion: "run", frames: 4, every: 0.05},
		"item lineup": {kind: "lineup", item: 0, motion: "stand"},
		"movement":    {kind: "views", item: -1, motion: "moonwalk"},
		"frames":      {kind: "motion", item: -1, motion: "run", frames: 0, every: 0.05},
		"many":        {kind: "motion", item: -1, motion: "run", frames: maxFrames + 1, every: 0.05},
		"every":       {kind: "motion", item: -1, motion: "run", frames: 4, every: 0},
		"nan":         {kind: "motion", item: -1, motion: "run", frames: 4, every: math.NaN()},
		"slow":        {kind: "motion", item: -1, motion: "run", frames: 4, every: 5},
		"kind":        {kind: "poster", item: -1, motion: "run"},
	} {
		if _, _, err := bad.cells(three, gear, b); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// The stage's shader has one place for the shadow lookup, as the game's has.
func TestTheStageShaderHasAPlaceForTheShadow(t *testing.T) {
	if strings.Count(stageFragmentShader, "// SHADOW\n") != 1 {
		t.Error("the stage shader has no one place for the shadow lookup")
	}
}

func TestPickItemTakesOwnAndNoneForWhatIsHeld(t *testing.T) {
	for asked, want := range map[string]int{"": ownItems, "own": ownItems, "none": noItems, "2": 1, "keep shield": 2} {
		if got, err := pickItem(asked, gear, "-hold"); err != nil || got != want {
			t.Errorf("-hold %q = %d, %v; want %d", asked, got, err, want)
		}
	}
	// An item to show on its own must be an item.
	for _, asked := range []string{"own", "none", "0", "9", "Spoon"} {
		if _, err := pickItem(asked, gear, "-item"); err == nil {
			t.Errorf("-item %q gave no error", asked)
		}
	}
	if _, err := pickItem("Spoon", gear, "-hold"); err == nil || !strings.Contains(err.Error(), "item") {
		t.Errorf("an unknown item gave %v", err)
	}
}

func TestAnItemOnItsOwnIsShownFromEverySide(t *testing.T) {
	cells, title, err := request{kind: "views", item: 2, motion: "stand"}.cells(three, gear, pose.Standard)
	if err != nil || len(cells) != len(rounds) || title != "Keep shield" {
		t.Fatalf("%d cells, %q, %v", len(cells), title, err)
	}
	for i, c := range cells {
		if c.alone != 2 || c.angle != rounds[i].angle {
			t.Errorf("cell %d: %+v", i, c)
		}
	}
	// A character's cells show no item on its own.
	cells, _, _ = request{kind: "views", item: -1, motion: "stand"}.cells(three, gear, pose.Standard)
	for _, c := range cells {
		if c.alone != -1 {
			t.Errorf("a character's cell shows item %d alone", c.alone)
		}
	}
	if _, _, err := (request{kind: "views", item: 7, motion: "stand"}).cells(three, gear, pose.Standard); err == nil {
		t.Error("an item past the end gave no error")
	}
}

// The picture of an item on its own has all of it in view.
func TestFocusBoxShowsTheWholeItem(t *testing.T) {
	for _, box := range [][2][3]float64{
		{{-0.1, -0.2, -0.05}, {0.1, 2.3, 0.05}},   // a greatsword
		{{-0.45, -0.45, -0.1}, {0.45, 0.45, 0.1}}, // a shield
		{{0, 0, 0}, {0.01, 0.01, 0.01}},           // a speck
	} {
		f := focusBox(box[0], box[1])
		tall := box[1][1] - box[0][1]
		wide := math.Max(box[1][0]-box[0][0], box[1][2]-box[0][2])
		if f.span < tall || f.span < wide || math.Abs(f.middle-tall/2) > 1e-9 || f.span < 0.3 {
			t.Errorf("a box of %v: %+v", box, f)
		}
	}
}

// A sheet of an action shows it from start to end, names the part of it at
// each moment, and marks the one moment the hit lands.
func TestASheetOfAnActionMarksTheHit(t *testing.T) {
	cells, title, err := request{kind: "motion", item: -1, motion: "slash", frames: 8, every: 0.05, angle: 60}.cells(three, gear, pose.Standard)
	if err != nil || len(cells) != 8 || !strings.Contains(title, "the hit lands at") {
		t.Fatalf("%d cells, %q, %v", len(cells), title, err)
	}
	hits := 0
	for i, c := range cells {
		if c.act != pose.Slash {
			t.Fatalf("cell %d is not in the slash", i)
		}
		if c.hit {
			hits++
			if !strings.HasSuffix(c.label, "strike  HIT") {
				t.Errorf("the hit is labelled %q", c.label)
			}
		}
	}
	if hits != 1 {
		t.Errorf("%d cells are marked as the hit", hits)
	}
	if !strings.Contains(cells[0].label, "wind-up") || !strings.Contains(cells[7].label, "recovery") {
		t.Errorf("the first and last cells are labelled %q and %q", cells[0].label, cells[7].label)
	}
	// A block hits nothing: no cell is marked and the title does not say so.
	cells, title, _ = request{kind: "motion", item: -1, motion: "block", frames: 6, every: 0.05}.cells(three, gear, pose.Standard)
	for _, c := range cells {
		if c.hit || c.act != pose.Block {
			t.Errorf("a block's cell: %+v", c.label)
		}
	}
	if strings.Contains(title, "hit") {
		t.Errorf("a block's title is %q", title)
	}
	// A run is in no action.
	cells, _, _ = request{kind: "motion", item: -1, motion: "run", frames: 4, every: 0.05}.cells(three, gear, pose.Standard)
	if cells[2].act != nil || cells[2].hit {
		t.Error("a run's cell is in an action")
	}
	// Held for a sheet of views, an action is at its hit.
	views, _, _ := request{kind: "views", item: -1, motion: "thrust"}.cells(three, gear, pose.Standard)
	if !(views[0].pose.Arm[pose.Right] > 1) {
		t.Errorf("held at the hit of a thrust, the right arm is at %v", views[0].pose.Arm[pose.Right])
	}
	if f := (focus{middle: 2, span: 4}).wider(1.5); f.middle != 2 || f.span != 6 {
		t.Errorf("wider gave %+v", f)
	}
}

// A creature is chosen as a character is, and has its own movements.
func TestSheetsOfACreature(t *testing.T) {
	names := append(append([]string{}, three...), creature.Cinderhound.Name)
	kinds := []*creature.Kind{nil, nil, nil, creature.Cinderhound}
	views, title, err := request{kind: "views", item: -1, model: 3, motion: "stand", kinds: kinds}.cells(names, gear, pose.Body{})
	if err != nil || len(views) != len(rounds) || title != "Cinderhound: stand" {
		t.Fatalf("%d cells, %q, %v", len(views), title, err)
	}
	for _, c := range views {
		if c.beast == nil || len(c.beast.stance) != len(creature.Cinderhound.Rig.Bones) || c.beast.lift != creature.Cinderhound.Stand || c.model != 3 {
			t.Fatalf("a view of the hound: %+v", c)
		}
	}
	lunge, title, err := request{kind: "motion", item: -1, model: 3, motion: "attack", frames: 8, every: 0.05, kinds: kinds}.cells(names, gear, pose.Body{})
	if err != nil || len(lunge) != 8 || !strings.Contains(title, "Ember Lunge") || !strings.Contains(title, "the hit lands at 0.80 s") {
		t.Fatalf("%d cells, %q, %v", len(lunge), title, err)
	}
	hits := 0
	for _, c := range lunge {
		if c.act != creature.Cinderhound.Act || c.beast == nil {
			t.Fatal("a cell of the attack is not in it")
		}
		if c.hit {
			hits++
			if !strings.HasSuffix(c.label, "open  HIT") || c.beast.shift != 4 {
				t.Errorf("the hit: %q, %v blocks along", c.label, c.beast.shift)
			}
		}
	}
	if hits != 1 || lunge[1].beast.shift != 0 {
		t.Errorf("%d hits; in the wind-up it is %v blocks along", hits, lunge[1].beast.shift)
	}
	walk, title, err := request{kind: "motion", item: -1, model: 3, motion: "walk", frames: 4, every: 0.1, kinds: kinds}.cells(names, gear, pose.Body{})
	if err != nil || len(walk) != 4 || walk[1].act != nil || walk[3].label != "4  0.30 s" || !strings.HasSuffix(title, "every 0.1 s") {
		t.Errorf("a walk: %d cells, %q, %v", len(walk), title, err)
	}
	// It has no slash, and a character has no creature's attack.
	for _, r := range []request{
		{kind: "motion", item: -1, model: 3, motion: "slash", frames: 4, every: 0.1, kinds: kinds},
		{kind: "views", item: -1, model: 3, motion: "swim", kinds: kinds},
		{kind: "motion", item: -1, model: 0, motion: "attack", frames: 4, every: 0.1, kinds: kinds},
		{kind: "motion", item: -1, model: 3, motion: "walk", frames: 0, every: 0.1, kinds: kinds},
		{kind: "motion", item: -1, model: 3, motion: "walk", frames: 4, every: 5, kinds: kinds},
	} {
		if _, _, err := r.cells(names, gear, pose.Standard); err == nil {
			t.Errorf("%+v was allowed", r)
		}
	}
	// It stands in a line-up with the characters when it has the movement.
	line, _, err := request{kind: "lineup", item: -1, motion: "stand", kinds: kinds}.cells(names, gear, pose.Standard)
	if err != nil || len(line) != 4 || line[3].beast == nil || line[0].beast != nil || line[3].label != "4 Cinderhound" {
		t.Errorf("a line-up standing: %d cells, %v", len(line), err)
	}
	line, _, err = request{kind: "lineup", item: -1, motion: "slash", kinds: kinds}.cells(names, gear, pose.Standard)
	if err != nil || len(line) != 3 {
		t.Errorf("a line-up slashing: %d cells, %v", len(line), err)
	}
	if _, err := focusKind("head", creature.Cinderhound); err == nil {
		t.Error("a creature's head was looked at alone")
	}
	if f, err := focusKind("body", creature.Cinderhound); err != nil || !(f.span >= creature.Cinderhound.Long && f.middle > 0) {
		t.Errorf("the hound is framed %+v, %v", f, err)
	}
	if err := checkCreatureOptions(creature.Cinderhound, "body", ownItems, false); err != nil {
		t.Errorf("the hound's default options were refused: %v", err)
	}
	for _, option := range []struct {
		part string
		hold int
		fx   bool
	}{{"head", ownItems, false}, {"body", noItems, false}, {"body", 0, false}, {"body", ownItems, true}} {
		if err := checkCreatureOptions(creature.Cinderhound, option.part, option.hold, option.fx); err == nil {
			t.Errorf("the creature accepted -focus %s with hold %d", option.part, option.hold)
		}
	}
}
