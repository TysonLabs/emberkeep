package main

import (
	"testing"

	"github.com/TysonLabs/emberkeep/cmd/internal/ui"
	"github.com/TysonLabs/emberkeep/internal/proto"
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
