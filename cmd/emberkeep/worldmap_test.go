package main

import (
	"math"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// M opens the Map on the land and closes it, and no other place has one.
func TestTheMapIsOfTheLand(t *testing.T) {
	g := fighter()
	g.pressRPG(rpgMap)
	if g.rpg.open != rpgMap || !g.inMenu() {
		t.Fatal("M did not open the Map")
	}
	g.pressRPG(rpgMap)
	if g.rpg.open != rpgNone {
		t.Fatal("M again did not close it")
	}
	for _, realm := range []int{proto.Grounds, proto.Workshop, proto.Dungeon, proto.Scene} {
		g := fighter()
		g.at.realm = realm
		g.pressRPG(rpgMap)
		if g.rpg.open != rpgNone || g.said == "" {
			t.Errorf("in world %d: menu %d, said %q", realm, g.rpg.open, g.said)
		}
	}
}

// A friend's dungeon takes a keeper who looks at the Map: it closes, as it
// is of the land they left. The other menus stay as they did.
func TestTheMapClosesOnTheWayToAnotherWorld(t *testing.T) {
	for _, c := range []struct{ open, want rpgPane }{{rpgMap, rpgNone}, {rpgCharacter, rpgCharacter}} {
		g := fighter()
		g.openRPG(c.open)
		if !g.enters(proto.Entered{World: proto.Dungeon, At: [3]float64{10, 40, 10}}) {
			t.Fatal("did not enter")
		}
		if g.rpg.open != c.want {
			t.Errorf("menu %d is %d in the dungeon", c.open, g.rpg.open)
		}
	}
}

// Off the land, M says why from another menu too, which stays open.
func TestNoMapFromAnotherMenu(t *testing.T) {
	g := fighter()
	g.at.realm = proto.Workshop
	g.openRPG(rpgInventory)
	g.pressRPG(rpgMap)
	if g.rpg.open != rpgInventory || g.said == "" {
		t.Errorf("menu %d, said %q", g.rpg.open, g.said)
	}
}

// The parts of the Map lie in its frame and over no other, at every size of
// the screen the game has: 1024x600 design units is the smallest.
func TestTheMapFitsItsScreen(t *testing.T) {
	for _, a := range [][2]float32{{1024, 600}, {1067, 600}, {1280, 720}, {1920, 1080}, {2560, 1080}} {
		p := planWorldMap(a[0], a[1])
		parts := map[string]ui.Rect{"picture": p.pic, "list": p.side, "close": p.shut, "filters": p.pills}
		for name, r := range parts {
			if r.X < p.frame.X || r.Y < p.frame.Y || r.X+r.W > p.frame.X+p.frame.W+0.01 || r.Y+r.H > p.frame.Y+p.frame.H+0.01 {
				t.Errorf("%v: the %s %+v is out of the frame %+v", a, name, r, p.frame)
			}
			for other, o := range parts {
				if name != other && overlaps(r, o) {
					t.Errorf("%v: the %s is over the %s", a, name, other)
				}
			}
		}
		if rows := p.side.Y + float32(mapKinds)*mapRow; rows > p.far.Y {
			t.Errorf("%v: a full list ends at %v and the buttons start at %v", a, rows, p.far.Y)
		}
		if overlaps(p.near, p.far) || overlaps(p.near, p.me) || p.me.Y+p.me.H > p.side.Y+p.side.H {
			t.Errorf("%v: the buttons %+v %+v %+v", a, p.near, p.far, p.me)
		}
		// Four filters of at most 60 wide words.
		if last := mapPill(p.pills.X+3*(60+48+8), 0, 60); last.X+last.W > p.pills.X+p.pills.W {
			t.Errorf("%v: the filters end at %v", a, last.X+last.W)
		}
	}
}

func opened(w, h, x, z float64) *mapView {
	v := new(mapView)
	v.size(w, h, x, z)
	return v
}

func TestMarksKeepOnTheMap(t *testing.T) {
	pic := ui.Rect{X: 10, Y: 20, W: 400, H: 400}
	v := opened(400, 400, 896, 896)
	if x, y, out := mapPlace(pic, v, 896, 896, 0); out || x != 210 || y != 220 {
		t.Errorf("a mark in the middle is at %v %v (out %v)", x, y, out)
	}
	// The longest mark stays inside at the edge.
	for north := 0.0; north < 800; north++ {
		if _, y, _ := mapPlace(pic, v, 896, 896-north, 0); y-pic.Y < 11.6 {
			t.Fatalf("%v blocks north, a mark is %v from the edge", north, y-pic.Y)
		}
	}
	if x, y, out := mapPlace(pic, v, 1500, 896, 0); !out || x <= 380 || x >= 410 || y != 220 {
		t.Errorf("a mark far to the east is at %v %v (out %v)", x, y, out)
	}
	// Those to find the way to are pinned to the rim, and no others.
	far := []mapMark{{kind: mapFriend, x: 1500, z: 896}, {kind: mapArch, x: 1500, z: 896}, {kind: mapNew, x: 1500, z: 896}}
	if seen := seeMarks(far, v, pic, [mapGroups]bool{}); len(seen) != 1 || seen[0].marks[0].kind != mapFriend || !seen[0].out {
		t.Errorf("beyond the rim: %+v", seen)
	}
}

// Quests at one person are one mark with them all, which looks like the one
// that matters most, and each can be the one chosen.
func TestQuestsAtOnePersonStack(t *testing.T) {
	pic := ui.Rect{W: 400, H: 400}
	v := opened(400, 400, 896, 896)
	marks := []mapMark{
		{kind: mapGoing, x: 896, z: 896, id: "a", line: "A: Pip waits for you"},
		{kind: mapNew, x: 896, z: 896, id: "b", line: "B, from Pip"},
		{kind: mapDone, x: 896, z: 896, id: "c", line: "C: talk to Pip"},
		{kind: mapNew, x: 940, z: 896, id: "d", line: "D, from the Smith"},
	}
	seen := seeMarks(marks, v, pic, [mapGroups]bool{})
	if len(seen) != 2 || len(seen[0].marks) != 3 || seen[0].marks[0].kind != mapDone {
		t.Fatalf("seen %+v", seen)
	}
	title, body := seen[0].words()
	if title != "3 quests here" || body != "C: talk to Pip\nB, from Pip\nA: Pip waits for you" {
		t.Errorf("%q: %q", title, body)
	}
	if markAt(seen, seen[0].x+5, seen[0].y) != 0 || markAt(seen, seen[0].x, seen[0].y+60) != -1 {
		t.Error("the pointer does not find the stack")
	}
	many := mapSeen{marks: make([]mapMark, 12)}
	if _, body := many.words(); !strings.HasSuffix(body, "And 5 more.") {
		t.Errorf("twelve quests: %q", body)
	}
}

// The keeper's arrow is drawn over all, so a quest's pin keeps clear of it.
func TestAQuestIsNotUnderTheArrow(t *testing.T) {
	pic := ui.Rect{W: 400, H: 400}
	v := opened(400, 400, 896, 896)
	for away := -60.0; away < 60; away++ {
		seen := seeMarks([]mapMark{{kind: mapNew, x: 896, z: 896 + away}, {kind: mapYou, x: 896, z: 896}}, v, pic, [mapGroups]bool{})
		q, you := seen[0], seen[1]
		if gap := math.Hypot(float64(q.x-you.x), float64(q.y-you.y)); gap < mapBadge+mapReach-0.01 {
			t.Fatalf("%v blocks away the pin is %v from the arrow", away, gap)
		}
		if _, y := v.at(896, 896+away); math.Abs(float64(q.y+q.foot-200)-y) > 0.01 {
			t.Fatalf("%v blocks away its foot is at %v, want %v", away, q.y+q.foot-200, y)
		}
	}
}

// Each filter takes away its own marks and no other's.
func TestTheFiltersHideTheirOwn(t *testing.T) {
	pic := ui.Rect{W: 800, H: 800}
	v := opened(800, 800, 896, 896)
	v.zoom(0.001, 0, 0, true)
	g := mapKeeper()
	all := seeMarks(g.mapMarks(), v, pic, [mapGroups]bool{})
	for group := mapQuests; group < mapGroups; group++ {
		var off [mapGroups]bool
		off[group] = true
		left := map[mapKind]bool{}
		for _, m := range seeMarks(g.mapMarks(), v, pic, off) {
			left[m.marks[0].kind] = true
		}
		had := false
		for _, m := range all {
			kind := m.marks[0].kind
			own := mapKindOf[kind].group == group
			had = had || own
			if left[kind] == own {
				t.Errorf("%s off: %q shows is %v", mapGroupWords[group], mapKindOf[kind].words, left[kind])
			}
		}
		if !had {
			t.Errorf("%s has no mark to hide", mapGroupWords[group])
		}
	}
}

// mapKeeper is a keeper with some of every mark.
func mapKeeper() *game {
	g := fighter()
	demoMap(g, "map")
	x, _, z := g.land.KeepOrigin()
	g.folk = append(g.folk, castSpot{Key: "pip", At: g.player.Pos}, castSpot{Key: "gardener", At: [3]float64{float64(x) - 196, 200, float64(z) + 18}})
	return g
}

// The Map closes with a fade, and at once with reduced motion.
func TestTheMapFades(t *testing.T) {
	g := fighter()
	g.pressRPG(rpgMap)
	if g.mapShown() != 0 {
		t.Error("the Map is there at once")
	}
	g.rpg.world.age = 1
	if g.mapShown() != 1 {
		t.Error("the Map does not come")
	}
	g.pressRPG(rpgMap)
	if g.rpg.open != rpgNone || g.mapShown() != 1 {
		t.Errorf("closed, it shows %v before it fades", g.mapShown())
	}
	g.settings.ReducedMotion = true
	g.pressRPG(rpgMap)
	if g.mapShown() != 1 {
		t.Error("with reduced motion it fades in")
	}
	g.pressRPG(rpgMap)
	if g.mapShown() != 0 {
		t.Error("with reduced motion it fades out")
	}
}

// The Map is no pause: friends come and go and a quest's news arrives while
// it is open, and what the pointer holds is kept. A mark that is gone takes
// its card with it.
func TestTheWorldGoesOnBehindTheMap(t *testing.T) {
	g := mapKeeper()
	g.openRPG(rpgMap)
	v := &g.rpg.world.view
	v.size(800, 500, 896, 896)
	v.pointer(0, 0, false, true, 0.01, false)
	v.pointer(0, 0, true, true, 0.01, false)
	v.pointer(40, 0, true, true, 0.01, false)
	g.rpg.world.chosen = mapMark{kind: mapFriend, id: "2"}.key()
	delete(g.others, 2)
	g.quests.journal.Quests = nil
	if g.rpg.open != rpgMap || !v.moved {
		t.Error("news took the drag or closed the Map")
	}
	for _, m := range g.mapMarks() {
		if m.key() == g.rpg.world.chosen || m.kind == mapDone || m.kind == mapGoing {
			t.Errorf("a mark that is gone still shows: %+v", m)
		}
	}
	// Another menu's key takes its place, with no drag left when it is back.
	g.pressRPG(rpgCharacter)
	if g.rpg.open != rpgCharacter {
		t.Fatal("C did not open Character")
	}
	g.pressRPG(rpgMap)
	if v := &g.rpg.world.view; v.down || v.moved {
		t.Error("the Map comes back in a drag")
	}
}

// The marks: the doors of the keys the keeper knows, with their rooms'
// names, home, friends, the quest, and the keeper over them all.
func TestTheMapHasItsMarks(t *testing.T) {
	g := fighter()
	g.others = map[int]*other{2: {name: "Bo", shown: [3]float64{900, 0, 910}}}
	g.quests.journal.Opens = []string{mapKey + "smiths_key"}
	g.quests.trail.on, g.quests.trail.goal = true, [3]float64{800, 0, 700}
	count := map[mapKind]mapMark{}
	marks := g.mapMarks()
	for _, m := range marks {
		count[m.kind] = m
	}
	if marks[len(marks)-1].kind != mapYou {
		t.Error("the keeper is not over the other marks")
	}
	if count[mapFriend].name != "Bo" || count[mapQuest].x != 800 || count[mapHome].x == 0 {
		t.Errorf("marks %+v", marks)
	}
	if d, ok := count[mapDoorMark]; !ok || d.name == "" {
		t.Errorf("no door on the map: %+v", marks)
	}
}

// A block that changes is on the Map again.
func TestTheMapForgetsChangedChunks(t *testing.T) {
	w := new(world.World)
	w.Set(500, 9, 500, world.Grass)
	var s scene
	s.whole.m.Begin(500, 500)
	for s.whole.m.Step(w, nil) {
	}
	w.Set(500, 10, 500, world.Brick)
	s.queue([][3]int{{500 / world.ChunkSize, 0, 500 / world.ChunkSize}})
	if !s.whole.m.Step(w, nil) {
		t.Error("a changed chunk queued for meshing is not made again")
	}
}

func TestTheMapFadeYieldsToMenus(t *testing.T) {
	for _, open := range []func(*game){
		func(g *game) { g.toggleGuide() },
		func(g *game) { g.escape() },
		func(g *game) { g.quests.talk = &questTalk{} },
	} {
		g := fighter()
		g.openRPG(rpgMap)
		g.rpg.world.age = 1
		g.closeRPG()
		open(g)
		if !g.inMenu() || g.mapShown() != 0 {
			t.Error("the map still shows over another menu")
		}
	}
}

func TestMarksStackAtTheQuestToFinish(t *testing.T) {
	pic := ui.Rect{W: 900, H: 480}
	v := opened(900, 480, 896, 896)
	v.zoom(0.01, 0, 0, true)
	marks := []mapMark{
		{kind: mapNew, x: 1022, z: 1002},
		{kind: mapDone, x: 1021, z: 973},
	}
	seen := seeMarks(marks, v, pic, [mapGroups]bool{})
	x, y, _ := mapPlace(pic, v, marks[1].x, marks[1].z, 0)
	if len(seen) != 1 || seen[0].x != x || seen[0].y+seen[0].foot != y {
		t.Errorf("the gold pin points away from the Bell-Ringer: %+v", seen)
	}
}

// A stack's count is whole in the picture at its top and right edges, and no
// word lies on it.
func TestAStacksCountIsWhole(t *testing.T) {
	pic := ui.Rect{X: 20, Y: 30, W: 900, H: 480}
	marks := []mapMark{
		{kind: mapNew, x: 1022, z: 1002},
		{kind: mapDone, x: 1021, z: 973},
	}
	for _, edge := range []struct{ right, top float64 }{{100, 13}, {13, 100}, {13, 13}, {100, 100}} {
		v := opened(900, 480, 896, 896)
		v.per, v.to = 0.5, 0.5
		// The quest to finish is this far from the two edges.
		v.x = 1021 - (450-edge.right)/v.per
		v.z = 973 + (240-edge.top-mapLift)/v.per
		seen := seeMarks(marks, v, pic, [mapGroups]bool{})
		if len(seen) != 1 || !mapWithin(float64(seen[0].y-pic.Y), edge.top, 0.01) || !mapWithin(float64(pic.X+pic.W-seen[0].x), edge.right, 0.01) {
			t.Fatalf("%v: %+v", edge, seen)
		}
		r, ok := seen[0].count(pic)
		if !ok || r.X < pic.X || r.Y < pic.Y || r.X+r.W > pic.X+pic.W || r.Y+r.H > pic.Y+pic.H {
			t.Errorf("%v: the count is at %+v", edge, r)
		}
		// Words that would touch only the count's outer side.
		x := r.X + r.W + 2
		if r.X < seen[0].x-mapReach {
			x = r.X - 2
		}
		word := mapLabel{text: "a", w: 0, at: [][2]float32{{x, r.Y + r.H/2}}}
		if got := fitLabels([]mapLabel{word}, marksRoom(seen, pic), pic); len(got) != 0 {
			t.Errorf("%v: words lie on the count: %+v", edge, got)
		}
	}
}

// The arches of a Home world are nearer to each other on the whole Map than a
// mark is wide to the pointer: each is found at its own place.
func TestThePointerFindsTheNearestMark(t *testing.T) {
	plan := planWorldMap(1280, 720)
	var arches []mapMark
	for _, a := range guidesKeeper(guidesHome(t, 0, 0)).mapMarks() {
		if a.kind == mapArch {
			arches = append(arches, a)
		}
	}
	if len(arches) < 2 {
		t.Fatalf("%d arches", len(arches))
	}
	v := opened(float64(plan.pic.W), float64(plan.pic.H), 896, 896)
	seen := seeMarks(arches, v, plan.pic, [mapGroups]bool{})
	for i, one := range seen {
		if got := markAt(seen, one.x, one.y); got != i {
			t.Errorf("the pointer on %q finds %d, not %d", one.marks[0].id, got, i)
		}
	}
	if two := []mapSeen{{x: 10}, {x: 10}}; markAt(two, 10, 0) != 1 {
		t.Error("of two as near, the one on top is not found")
	}
}
