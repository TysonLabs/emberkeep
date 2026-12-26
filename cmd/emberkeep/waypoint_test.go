package main

import (
	"math"
	"slices"
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// waypointMap is a keeper with the Map open, its picture, and where a place of
// the land is on the screen.
func waypointMap(t *testing.T) (g *game, see func() []mapSeen, at func(x, z float64) (float32, float32)) {
	t.Helper()
	g = fighter()
	g.valley = flatLand()
	g.player.Pos = [3]float64{wayX + 0.5, wayFloor, wayZ + 0.5}
	g.openRPG(rpgMap)
	pic, v := planWorldMap(1024, 600).pic, &g.rpg.world.view
	v.size(float64(pic.W), float64(pic.H), g.player.Pos[0], g.player.Pos[2])
	v.zoom(100, 0, 0, true)
	see = func() []mapSeen { return seeMarks(g.mapMarks(), v, pic, g.rpg.world.off) }
	at = func(x, z float64) (float32, float32) {
		px, py := v.at(x, z)
		return pic.X + pic.W/2 + float32(px), pic.Y + pic.H/2 + float32(py)
	}
	return g, see, at
}

// The middle of the keeper's land, and the floor these tests give it: about as
// high as the land is there.
const wayX, wayZ, wayFloor = 896, 1507, 191

func flatLand() *world.World {
	w := new(world.World)
	for x := wayX - 50; x <= wayX+50; x++ {
		for z := wayZ - 50; z <= wayZ+50; z++ {
			w.Set(x, wayFloor-1, z, world.Stone)
		}
	}
	return w
}

func pinOnMap(g *game) (out []mapMark) {
	for _, m := range g.mapMarks() {
		if m.kind == mapWaypoint {
			out = append(out, m)
		}
	}
	return out
}

// A right-click on open land drops the one pin, elsewhere moves it, and on the
// pin takes it away. In the mist it is refused, and the pin stays.
func TestARightClickPutsAndClearsTheWaypoint(t *testing.T) {
	g, see, at := waypointMap(t)
	if len(pinOnMap(g)) != 0 {
		t.Fatal("a new game has a waypoint")
	}
	right := func(x, z float64) {
		px, py := at(x, z)
		g.mapRightClick(see(), px, py, x, z)
	}
	x, z := float64(wayX)+40.5, float64(wayZ)+30.5
	right(x, z)
	if p := pinOnMap(g); len(p) != 1 || p[0].x != x || p[0].z != z || g.waypoint.at[1] != wayFloor {
		t.Fatalf("the pin is %+v at %v", p, g.waypoint.at)
	}
	right(x-80, z)
	if p := pinOnMap(g); len(p) != 1 || p[0].x != x-80 {
		t.Fatalf("a second click leaves %+v", p)
	}
	right(5, 5)
	if p := pinOnMap(g); len(p) != 1 || g.waypoint.refused != 1 {
		t.Fatalf("a click in the mist leaves %+v, refused %d", p, g.waypoint.refused)
	}
	right(g.player.Pos[0], g.player.Pos[2])
	if p := pinOnMap(g); len(p) != 1 || p[0].x != x-80 || g.waypoint.refused != 2 {
		t.Fatalf("a click on the keeper leaves %+v", p)
	}
	right(x-80, z)
	if p := pinOnMap(g); len(p) != 0 {
		t.Fatalf("a click on the pin leaves %+v", p)
	}
}

// On a mark the pin is on its place, at its height, and says its name. Both
// can still be pointed at.
func TestTheWaypointGoesOnAMark(t *testing.T) {
	g, see, at := waypointMap(t)
	x, z := float64(wayX)+40.5, float64(wayZ)+30.5
	for h := wayFloor; h < wayFloor+20; h++ { // a tower: the friend is on top
		g.valley.Set(wayX+40, h, wayZ+30, world.Stone)
	}
	g.others = map[int]*other{2: {name: "Bo", shown: [3]float64{x, wayFloor + 20, z}}}
	px, py := at(x, z)
	g.mapRightClick(see(), px+4, py-3, x+2, z-2)
	if g.waypoint.at != [3]float64{x, wayFloor + 20, z} || g.waypoint.name != "Bo" {
		t.Fatalf("the waypoint is %+v", g.waypoint)
	}
	seen := see()
	kinds := map[mapKind]bool{}
	for _, dy := range []float32{-mapStem, mapStem} {
		if i := markAt(seen, px, py+dy); i >= 0 {
			kinds[seen[i].marks[0].kind] = true
		}
	}
	if !kinds[mapWaypoint] || !kinds[mapFriend] {
		t.Errorf("under the pointer are %v", kinds)
	}
}

// The other way: a click shows a card with the button. A second click on the
// same place, or one in the mist, closes it.
func TestAClickShowsTheWaypointsButton(t *testing.T) {
	g, see, at := waypointMap(t)
	m := &g.rpg.world
	click := func(x, z float64) {
		px, py := at(x, z)
		g.mapClick(see(), px, py, x, z)
	}
	chosen := func() (mapMark, bool) {
		for _, s := range see() {
			if m.chosen != "" && s.has(m.chosen) {
				return s.marks[0], true
			}
		}
		return mapMark{}, false
	}
	x, z := float64(wayX)+40.5, float64(wayZ)+30.5
	click(x, z)
	spot, ok := chosen()
	if !ok || waypointWords(spot.kind) != "Set Waypoint" || g.waypoint.on {
		t.Fatalf("open land has the card %+v", spot)
	}
	click(x, z)
	if _, ok := chosen(); ok {
		t.Error("a second click leaves the card")
	}
	click(x, z)
	g.useWaypoint(spot)
	if _, ok := chosen(); ok || !g.waypoint.on || g.waypoint.at[0] != x {
		t.Fatalf("the button leaves the card %v and the waypoint %+v", ok, g.waypoint)
	}
	click(x, z)
	pin, ok := chosen()
	if !ok || waypointWords(pin.kind) != "Clear Waypoint" {
		t.Fatalf("the pin has the card %+v", pin)
	}
	g.useWaypoint(pin)
	if g.waypoint.on {
		t.Error("Clear Waypoint leaves it")
	}
	click(x, z)
	click(5, 5)
	if _, ok := chosen(); ok {
		t.Error("a click in the mist has a card")
	}
	if waypointWords(mapYou) != "" {
		t.Error("the keeper's own mark has a button")
	}
}

// waypointWalk is a keeper on flat land with a quest's mark and a waypoint.
func waypointWalk(t *testing.T) (g *game, quest [3]float64, pass func()) {
	t.Helper()
	g, _ = questGame(t)
	g.valley = flatLand()
	x, z := float64(wayX)+0.5, float64(wayZ)+0.5
	g.player.Pos = [3]float64{x, wayFloor, z}
	g.cam.X, g.cam.Y, g.cam.Z = float32(x), wayFloor+2.7, float32(z)
	pass = func() {
		for range 100 {
			g.passQuests(0.02)
		}
	}
	return g, [3]float64{x + 40, wayFloor, z}, pass
}

// trailEnds checks where the trail ends and whose colour it has.
func trailEnds(t *testing.T, g *game, what string, to [3]float64, own bool) {
	t.Helper()
	tr := &g.quests.trail
	dots := g.questWorldNow().trail
	if !tr.on || tr.goal != to || !tr.path.leads(to) || len(dots) == 0 {
		t.Fatalf("%s: on %v to %v with %d embers, wanted %v", what, tr.on, tr.goal, len(dots), to)
	}
	for _, d := range dots {
		if d.own != own {
			t.Fatalf("%s: an ember has own %v", what, d.own)
		}
	}
}

// The trail goes to the waypoint in its own colour, with a quest and with
// none, and back to the quest when the waypoint is gone. The Map's star stays
// at the quest.
func TestTheTrailLeadsToTheWaypoint(t *testing.T) {
	g, quest, pass := waypointWalk(t)
	own := [3]float64{quest[0] - 40, wayFloor, quest[2] + 40}
	put := func() {
		t.Helper()
		if !g.putWaypoint("", own[0], 0, own[2]) {
			t.Fatal("refused")
		}
		pass()
	}
	put()
	trailEnds(t, g, "with no quest", own, true)
	if _, ok := g.questGoal(); ok {
		t.Error("the Map has a quest's star with no quest")
	}
	g.clearWaypoint()
	if pass(); g.quests.trail.on || len(g.quests.trail.dots) != 0 {
		t.Error("the trail stays when the waypoint is cleared")
	}

	g.questHears(proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{quest}, Within: 3})
	pass()
	trailEnds(t, g, "the quest", quest, false)
	put()
	trailEnds(t, g, "over a quest", own, true)
	stars := 0
	for _, m := range g.mapMarks() {
		if m.kind == mapQuest {
			if stars++; m.x != quest[0] || m.z != quest[2] {
				t.Errorf("the Map's star is %+v", m)
			}
		}
	}
	if stars != 1 {
		t.Errorf("the Map has %d stars", stars)
	}
	g.clearWaypoint()
	pass()
	trailEnds(t, g, "back to the quest", quest, false)

	// On the quest's own place it is the waypoint's too.
	own = quest
	put()
	trailEnds(t, g, "on the quest's place", quest, true)
}

// Coming to the waypoint ends it, with one chime, and the quest's trail is
// back. Another floor of the same place is not there yet.
func TestTheWaypointEndsWhereItIsReached(t *testing.T) {
	g, quest, pass := waypointWalk(t)
	h, frame := listening(t, g)
	g.questHears(proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{quest}, Within: 3})
	own := [3]float64{quest[0] - 40, wayFloor, quest[2] + 40}
	g.putWaypoint("", own[0], 0, own[2])
	pass()
	frame(0.02)
	h.take()
	for _, near := range [][3]float64{{own[0], wayFloor, own[2] - 6}, {own[0], wayFloor + 14, own[2]}} {
		g.player.Pos = near
		pass()
		if frame(0.02); !g.waypoint.on || slices.Contains(h.take(), "codex.found") {
			t.Fatalf("it is reached from %v", near)
		}
	}
	g.player.Pos = [3]float64{own[0], wayFloor, own[2] - 4.5}
	pass()
	frame(0.02)
	frame(0.02)
	n := 0
	for _, e := range h.take() {
		if e == "codex.found" {
			n++
		}
	}
	if g.waypoint.on || n != 1 {
		t.Errorf("at the waypoint: on %v, %d chimes", g.waypoint.on, n)
	}
	trailEnds(t, g, "from the waypoint", quest, false)
}

// The waypoint is a place of the land: in a dungeon the quest leads, and back
// on the land the waypoint does again.
func TestTheWaypointWaitsInADungeon(t *testing.T) {
	g, quest, pass := waypointWalk(t)
	own := [3]float64{quest[0] - 40, wayFloor, quest[2] + 40}
	g.putWaypoint("", own[0], 0, own[2])
	pass()
	mark := func() {
		g.questHears(proto.QuestMarker{Quest: "late_book", Step: "hear", Marks: [][3]float64{quest}, Within: 3})
	}
	g.at.realm = proto.Dungeon
	g.entered++
	g.quests.enterWorld(g.entered)
	mark()
	pass()
	trailEnds(t, g, "in a dungeon", quest, false)
	at := g.player.Pos
	g.player.Pos = own
	if pass(); !g.waypoint.on {
		t.Error("a place of the dungeon ends it")
	}
	if g.putWaypoint("", own[0], 0, own[2]) {
		t.Error("it is put in a dungeon")
	}
	g.player.Pos, g.at.realm = at, proto.Land
	g.entered++
	g.quests.enterWorld(g.entered)
	mark()
	pass()
	trailEnds(t, g, "back on the land", own, true)
}

// The height of an open spot is that of what is there now, and the land's own
// where no blocks are.
func TestTheWaypointStandsOnWhatIsThere(t *testing.T) {
	g := fighter()
	x, z := wayX+40, wayZ+30
	ground := g.land.Ground(x, z)
	fill := func(b world.BlockID, wide, from, to int) {
		for dx := -wide; dx <= wide; dx++ {
			for dz := -wide; dz <= wide; dz++ {
				for y := from; y <= to; y++ {
					g.valley.Set(x+dx, y, z+dz, b)
				}
			}
		}
	}
	put := func(what string, y float64, want, aside float64) {
		t.Helper()
		if !g.putWaypoint("", float64(x)+0.5, y, float64(z)+0.5) {
			t.Fatalf("%s: refused", what)
		}
		at := g.waypoint.at
		if off := math.Max(math.Abs(at[0]-float64(x)-0.5), math.Abs(at[2]-float64(z)-0.5)); at[1] != want || off != aside {
			t.Errorf("%s: %v, wanted the height %v, %v aside", what, at, want, aside)
		}
	}
	g.valley = new(world.World)
	put("no blocks", 0, float64(ground), 0)
	fill(world.Stone, 8, ground-1, ground-1)
	put("open land", 0, float64(ground), 0)
	put("a friend who flies", float64(ground)+90, float64(ground), 0)
	fill(world.Stone, 0, ground, ground+20)
	put("a trunk", 0, float64(ground), 1)
	fill(world.Stone, 8, ground, ground+20)
	put("a great rock", 0, float64(ground)+21, 0)
	fill(world.Water, 8, ground, ground+20)
	put("a lake", 0, float64(ground)+21, 0)
}

// The Map's clicks are heard: one put or cleared, and one refused.
func TestTheWaypointIsHeardOnTheMap(t *testing.T) {
	g, _, _ := waypointMap(t)
	h, frame := listening(t, g)
	frame(0.02)
	h.take()
	g.putWaypoint("", float64(wayX)+40.5, 0, float64(wayZ)+30.5)
	frame(0.02)
	wants(t, h.take(), "menus.toggle")
	g.putWaypoint("", 5, 0, 5)
	frame(0.02)
	wants(t, h.take(), "menus.refuse")
	g.clearWaypoint()
	frame(0.02)
	wants(t, h.take(), "menus.toggle")
}

// The waypoint's card is in the picture on the smallest screen, with a button
// large enough, and off its own mark.
func TestTheWaypointsCardFits(t *testing.T) {
	pic := planWorldMap(1024, 600).pic
	for _, y := range []float32{pic.Y + mapReach, pic.Y + pic.H - mapReach} {
		for x := pic.X + mapReach; x < pic.X+pic.W-mapReach; x += 7 {
			seen := mapSeen{x: x, y: y, marks: []mapMark{{kind: mapSpot}}}
			r, button, _ := cardRoom(seen, 3, pic)
			if r.X < pic.X || r.X+r.W > pic.X+pic.W || r.Y < pic.Y || r.Y+r.H > pic.Y+pic.H {
				t.Fatalf("the card %+v is out of the picture %+v", r, pic)
			}
			if button.H < ui.MinTarget || button.X < r.X || button.X+button.W > r.X+r.W || button.Y+button.H > r.Y+r.H {
				t.Fatalf("the button %+v is out of the card %+v", button, r)
			}
			if r.Has(x, y) {
				t.Fatalf("the card %+v covers its mark at %v, %v", r, x, y)
			}
		}
	}
}

func TestMovingWaypointStopsLeadingToOldPin(t *testing.T) {
	g, old, pass := waypointWalk(t)
	g.putWaypoint("", old[0], 0, old[2])
	pass()
	trailEnds(t, g, "before moving", old, true)
	if !g.putWaypoint("", old[0]-80, 0, old[2]) {
		t.Fatal("replacement refused")
	}
	g.passQuests(0.02)
	for _, dot := range g.quests.trail.dots {
		if dot.want && dot.at[0] > g.player.Pos[0] {
			t.Fatal("still leading east while searching for the pin to the west")
		}
	}
}

func TestWaypointInDeepExcavation(t *testing.T) {
	g := fighter()
	x, z := wayX+40, wayZ+30
	floor := g.land.Ground(x, z) - 32
	for dx := -4; dx <= 4; dx++ {
		for dz := -4; dz <= 4; dz++ {
			g.valley.Set(x+dx, floor-1, z+dz, world.Stone)
		}
	}
	if !g.putWaypoint("", float64(x)+0.5, 0, float64(z)+0.5) || g.waypoint.at[1] != float64(floor) {
		t.Fatalf("pin at %v, want floor at %d", g.waypoint.at, floor)
	}
}

func TestWaypointSpotByMapEdge(t *testing.T) {
	g, see, at := waypointMap(t)
	v := &g.rpg.world.view
	x, z := v.block(40, -v.h/2+6)
	px, py := at(x, z)
	g.mapClick(see(), px, py, x, z)
	if g.rpg.world.chosen != spotKey {
		t.Fatal("open spot not selected")
	}
	for _, s := range see() {
		if s.has(spotKey) {
			return
		}
	}
	t.Fatal("the selected spot has no mark for its card")
}
