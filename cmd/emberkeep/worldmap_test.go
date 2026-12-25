package main

import (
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

func TestTheMapFitsItsRoom(t *testing.T) {
	for _, a := range [][2]float32{{1024, 600}, {1280, 720}, {1920, 1080}, {853, 480}} {
		p := paneRect(a[0], a[1])
		room := ui.Rect{X: p.X + rpgPad, Y: p.Y + rpgHead + 16, W: p.W - 2*rpgPad, H: p.H - rpgHead - 16 - rpgFoot - 12}
		pic, list := planWorldMap(room)
		if pic.W != pic.H || pic.X < room.X || pic.Y < room.Y || pic.Y+pic.H > room.Y+room.H || list.X < pic.X+pic.W || list.X+list.W > room.X+room.W+0.01 {
			t.Errorf("%v: map %+v, list %+v in %+v", a, pic, list, room)
		}
		if need := float32(mapKinds)*32 + ui.ButtonHeight; list.H < need {
			t.Errorf("%v: the list is %v tall and needs %v", a, list.H, need)
		}
	}
}

func TestMarksKeepOnTheMap(t *testing.T) {
	pic := ui.Rect{X: 10, Y: 20, W: 400, H: 400}
	if x, y, out := mapPlace(pic, 896, 896, 896, 896, 448); out || x != 210 || y != 120 {
		t.Errorf("a mark halfway north is at %v %v (out %v)", x, y, out)
	}
	// The longest mark, a star of 10 or the arrow, stays inside at the edge.
	for north := 0.0; north < 400; north++ {
		if _, y, _ := mapPlace(pic, 896, 896, 224, 896, 896-north); y-pic.Y < 11.6 {
			t.Fatalf("%v blocks north, a mark is %v from the edge", north, y-pic.Y)
		}
	}
	if x, y, out := mapPlace(pic, 300, 300, 224, 1500, 300); !out || x <= 380 || x >= 410 || y != 220 {
		t.Errorf("a mark far to the east is at %v %v (out %v)", x, y, out)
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
