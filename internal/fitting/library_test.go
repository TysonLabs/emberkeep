package fitting

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The Library's headings are the six of docs/fine-building.md, in its order,
// and hold every kind once. No heading is longer than a child looks through,
// and no two kinds have one name.
func TestTheGroupsHoldEveryKind(t *testing.T) {
	c := shippedT(t)
	var names []string
	var all []world.FittingID
	called := map[string]bool{}
	for _, g := range c.Groups() {
		names = append(names, g.Name)
		if len(g.Kinds) < 8 || len(g.Kinds) > 30 {
			t.Errorf("%s has %d kinds, want 8 to 30", g.Name, len(g.Kinds))
		}
		for i := range g.Kinds {
			s := &g.Kinds[i]
			if s.Group != g.Name || s != c.Spec(s.ID) {
				t.Errorf("%s is under %s", s.Name, g.Name)
			}
			if called[s.Name] {
				t.Errorf("two kinds are called %s", s.Name)
			}
			called[s.Name] = true
			all = append(all, s.ID)
		}
	}
	if want := []string{"Lights", "Doors", "Garden", "Signs", "Home", "Friends", "Gifts"}; !slices.Equal(names, want) {
		t.Errorf("groups %v, want %v", names, want)
	}
	if len(all) != len(c.All()) || len(all) < 60 {
		t.Errorf("the groups hold %d kinds of %d", len(all), len(c.All()))
	}
}

// The IDs of the first catalogue still name the same pieces: they are in
// saves. Add a line for each kind once a version with it is released.
func TestAnIDIsForGood(t *testing.T) {
	c := shippedT(t)
	for id, piece := range map[world.FittingID]string{
		1: "door_leaf", 2: "hearthfolk_door_teal", 3: "house_shutter_teal", 4: "flower_box_geranium", 5: "ivy_patch",
		6: "sign_bread", 7: "barrel", 8: "bench", 9: "hearthfolk_stool", 10: "cat_sleeping", 11: "great_hall_rag_bear",
		3000: "house_lantern", 3001: "road_lamp", 3002: "great_hall_lamp_small", 3003: "sign_candle",
		87: "quest_toy_marble", 88: "quest_toy_boat", 89: "quest_toy_mouse", 90: "quest_childs_drawing", 91: "quest_giant_daisy",
		92: "quest_giant_tulip", 93: "quest_ribbon_first", 94: "quest_trophy_stand", 3017: "quest_giant_sunflower",
	} {
		if s := c.Spec(id); s == nil || s.Piece != piece {
			t.Errorf("fitting %d is no longer %s", id, piece)
		}
	}
}

func TestSearchFindsWhatAChildTypes(t *testing.T) {
	c := shippedT(t)
	for _, q := range []struct {
		text, first string // "" is for nothing found
		has         []string
	}{
		{"lamp", "Hanging Lamp", []string{"Wall Lantern"}},
		{"DOOR", "Wooden Door", []string{"Mouse Door", "Door Mat"}},
		{"  red   do ", "Red Door", nil},
		{"dog", "Paw Sign", []string{"Puppy"}},
		{"flow", "Flower Box", []string{"Tulips"}},
		{"friends", "Sleeping Cat", []string{"Kite"}},
		{"oor", "", nil}, // the middle of a word is not a match
		{"zebra", "", nil},
		{"red zebra", "", nil},
	} {
		var got []string
		for _, s := range c.Search(q.text) {
			got = append(got, s.Name)
		}
		if q.first == "" {
			if len(got) != 0 {
				t.Errorf("%q found %v", q.text, got)
			}
			continue
		}
		if len(got) == 0 || got[0] != q.first {
			t.Errorf("%q found %v, want %s first", q.text, got, q.first)
		}
		for _, n := range q.has {
			if !slices.Contains(got, n) {
				t.Errorf("%q found %v, want %s among them", q.text, got, n)
			}
		}
	}
	if n := len(c.Search(" ")); n != len(c.All()) {
		t.Errorf("no words found %d of %d", n, len(c.All()))
	}
}

// A sign that stands out from its wall has its picture turned, so the board
// shows and not its edge. A board flat on the wall does not.
func TestAPictureShowsTheBroadSide(t *testing.T) {
	c := shippedT(t)
	for id, want := range map[world.FittingID]uint8{6: 1, 3003: 1, 51: 1, 45: 0, 1: 0, 57: 0, 7: 0, 3000: 0} {
		if s := c.Spec(id); s.PictureTurn() != want {
			t.Errorf("%s: its picture is turned %d, want %d", s.Name, s.PictureTurn(), want)
		}
	}
}

// Every kind touches what it goes on: one that stands has its weight over
// its feet, to a small cube (a pinwheel is stuck in the ground), one on a wall has a voxel at its back, and one that hangs has one
// at its top.
func TestEveryKindTouchesItsMount(t *testing.T) {
	for _, s := range shippedT(t).All() {
		b, err := data.Pieces.ReadFile("pieces/" + s.Piece + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var p struct {
			Layers [][]string `json:"layers"`
		}
		if err := json.Unmarshal(b, &p); err != nil {
			t.Fatal(err)
		}
		back, top, n, sumX, sumZ := 0, 0, 0, 0, 0
		feet := [4]int{MaxSide, -1, MaxSide, -1} // least and most x, least and most z
		for y, layer := range p.Layers {
			for z, row := range layer {
				for x := range len(row) {
					if row[x] == '.' {
						continue
					}
					n, sumX, sumZ = n+1, sumX+x, sumZ+z
					if y == 0 {
						feet = [4]int{min(feet[0], x), max(feet[1], x), min(feet[2], z), max(feet[3], z)}
					}
					if y == s.Size[1]-1 {
						top++
					}
					if z == 0 {
						back++
					}
				}
			}
		}
		switch s.Mount {
		case Floor, Doorway:
			if sumX < (feet[0]-2)*n || sumX > (feet[1]+2)*n || sumZ < (feet[2]-2)*n || sumZ > (feet[3]+2)*n {
				t.Errorf("%s would tip over: its feet are %v and its middle is %d, %d", s.Name, feet, sumX/n, sumZ/n)
			}
		case Wall:
			if back == 0 {
				t.Errorf("%s does not touch its wall", s.Name)
			}
		case Ceiling:
			if top == 0 {
				t.Errorf("%s does not touch its ceiling", s.Name)
			}
		}
	}
}

func TestAGroupStaysTogetherAndNamesDiffer(t *testing.T) {
	entry := func(id, name, group string) string {
		return `{"id": ` + id + `, "piece": "a", "name": "` + name + `", "group": "` + group + `", "mount": "wall"}`
	}
	read := func(entries ...string) error {
		_, err := Read([]byte(`{"$schema_version": 1, "fittings": [`+strings.Join(entries, ",")+`]}`),
			func(string) ([]byte, error) { return []byte(`{"size": [4, 4, 4], "anchor": [0, 0, 0]}`), nil })
		return err
	}
	if err := read(entry("1", "A", "G"), entry("2", "B", "G"), entry("3", "C", "H")); err != nil {
		t.Fatal(err)
	}
	if read(entry("1", "A", "G"), entry("2", "B", "H"), entry("3", "C", "G")) == nil {
		t.Error("a group in two places was read")
	}
	if read(entry("1", "A", "G"), entry("2", "a", "G")) == nil {
		t.Error("two kinds of one name were read")
	}
}

// What a quest gives for the Library is of a thing the game knows, and only of
// that group: nobody looks for one among the others and cannot put it down.
func TestGiftsAreEarned(t *testing.T) {
	for _, s := range shippedT(t).All() {
		if (s.Group == "Gifts") != (s.Earned != "") {
			t.Errorf("%s is in %s and is earned by %q", s.Name, s.Group, s.Earned)
		}
		if s.Earned != "" && !slices.Contains(quest.Lasting, s.Earned) {
			t.Errorf("%s: there is no lasting thing %q", s.Name, s.Earned)
		}
	}
}
