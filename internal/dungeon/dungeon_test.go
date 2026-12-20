package dungeon

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheBuiltInDungeonsRead(t *testing.T) {
	tier := Built()
	if tier.ID != "spring" || tier.Title != "Spring Dungeons" || len(tier.Dungeons) != 3 {
		t.Fatalf("tier %q %q with %d dungeons", tier.ID, tier.Title, len(tier.Dungeons))
	}
	// HearthKeeper's names and lines (#324), and the level bands 1-9.
	want := []struct{ id, name, line string }{
		{"root_cellar", "Flooded Root Cellar", "Splash through a flooded old cellar tangled with roots!"},
		{"glasshouse", "Overgrown Glasshouse", "A sunny glasshouse tangled with vines and blooming flowers."},
		{"old_tree_hollow", "Hollow Under the Old Tree", "A cosy, dim burrow under an old tree, lit by glowing mushrooms."},
	}
	for i, w := range want {
		d := tier.Dungeons[i]
		if d.ID != w.id || d.Name != w.name || d.Line != w.line {
			t.Errorf("dungeon %d is %q %q %q, want %q %q %q", i, d.ID, d.Name, d.Line, w.id, w.name, w.line)
		}
	}
	if tier.Dungeons[0].Levels != [2]int{1, 3} || tier.Dungeons[2].Levels != [2]int{6, 9} {
		t.Errorf("levels %v and %v", tier.Dungeons[0].Levels, tier.Dungeons[2].Levels)
	}
	if tier.End.Name != "Elemental's Garden" || tier.End.Locked != "Clear each Spring dungeon once to open!" {
		t.Errorf("end %+v", tier.End)
	}
	hooks := map[string]string{}
	for _, d := range tier.Dungeons {
		hooks[d.ID] = d.Challenge
	}
	if hooks["root_cellar"] != Flood || hooks["glasshouse"] != Glass || hooks["old_tree_hollow"] != Lights {
		t.Errorf("hooks %v", hooks)
	}
}

// mutate reads the built-in file with one change made to it.
func mutate(t *testing.T, change func(f map[string]any)) error {
	t.Helper()
	b, err := data.Dungeons.ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	var f map[string]any
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	change(f)
	out, _ := json.Marshal(f)
	_, err = Read("test.json", out)
	return err
}

func first(f map[string]any) map[string]any { return f["dungeons"].([]any)[0].(map[string]any) }

func room(f map[string]any, i int) map[string]any {
	return first(f)["rooms"].([]any)[i].(map[string]any)
}

func TestABadFileIsRefused(t *testing.T) {
	cases := map[string]func(f map[string]any){
		"two rooms": func(f map[string]any) {
			d := first(f)
			d["rooms"] = d["rooms"].([]any)[:2]
		},
		"six rooms": func(f map[string]any) {
			d := first(f)
			r := d["rooms"].([]any)
			d["rooms"] = append(r, r[0], r[1])
		},
		"a chest in the first room": func(f map[string]any) { room(f, 0)["chest"] = true },
		"no chest":                  func(f map[string]any) { delete(room(f, 3), "chest") },
		"a tiny room":               func(f map[string]any) { room(f, 1)["width"] = 6 },
		"a kind with no model":      func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["kind"] = "brambleback" },
		"too many foes":             func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["count"] = 11 },
		"a loot that is none":       func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["loot"] = "gold" },
		"a look that is none":       func(f map[string]any) { first(f)["look"] = "castle" },
		"a hook without its look":   func(f map[string]any) { first(f)["challenge"] = Glass; delete(first(f), "flood_seconds") },
		"a flood with no time":      func(f map[string]any) { delete(first(f), "flood_seconds") },
		"levels upside down":        func(f map[string]any) { first(f)["levels"] = []any{3, 1} },
		"a level past the cap":      func(f map[string]any) { first(f)["levels"] = []any{1, 11} },
		"two of one id": func(f map[string]any) {
			f["dungeons"].([]any)[1].(map[string]any)["id"] = "root_cellar"
		},
		"an id that is not one": func(f map[string]any) { first(f)["id"] = "Root Cellar" },
		"no end words":          func(f map[string]any) { f["end"].(map[string]any)["locked"] = "" },
		"weak health":           func(f map[string]any) { first(f)["health"] = 0.1 },
		"a field left out":      func(f map[string]any) { delete(first(f), "harm") },
	}
	for name, change := range cases {
		if err := mutate(t, change); err == nil {
			t.Errorf("%s: read with no error", name)
		}
	}
	if err := mutate(t, func(map[string]any) {}); err != nil {
		t.Fatalf("the file as it is: %v", err)
	}
}

func TestALayoutHasEveryRoomJoinedByDoors(t *testing.T) {
	for _, d := range Built().Dungeons {
		lay := Build(d, 7)
		if len(lay.Rooms) != len(d.Rooms) {
			t.Fatalf("%s: %d rooms laid, want %d", d.ID, len(lay.Rooms), len(d.Rooms))
		}
		w := lay.World
		for k, p := range lay.Rooms {
			last := k == len(lay.Rooms)-1
			if (p.Door == nil) != last {
				t.Errorf("%s room %d: door %v, last %v", d.ID, k, p.Door != nil, last)
			}
			for _, c := range p.Door {
				if w.At(c[0], c[1], c[2]) != DoorBlock {
					t.Errorf("%s room %d: the doorway at %v is %v", d.ID, k, c, w.At(c[0], c[1], c[2]))
				}
			}
			if len(p.Door) != DoorWide*DoorTall && !last {
				t.Errorf("%s room %d: %d door blocks", d.ID, k, len(p.Door))
			}
			// The floor under the entry is solid and the entry is clear
			// for a body to stand in.
			e := p.Entry
			x, z := int(math.Floor(e[0])), int(math.Floor(e[2]))
			if !w.At(x, Floor-1, z).Solid() {
				t.Errorf("%s room %d: nothing to stand on at the entry", d.ID, k)
			}
			for y := Floor; y < Floor+3; y++ {
				if w.At(x, y, z) != world.Air {
					t.Errorf("%s room %d: %v in the entry at height %d", d.ID, k, w.At(x, y, z), y)
				}
			}
			if !p.Inside(e, 1) {
				t.Errorf("%s room %d: the entry %v is not inside %v-%v", d.ID, k, e, p.Lo, p.Hi)
			}
			if len(p.Spots) != p.Room.Count() {
				t.Errorf("%s room %d: %d spots for %d foes", d.ID, k, len(p.Spots), p.Room.Count())
			}
			for _, s := range p.Spots {
				if !p.Inside(s, 1.5) {
					t.Errorf("%s room %d: a foe appears at %v, outside", d.ID, k, s)
				}
			}
			// The walls stand all round: nobody walks or jumps out.
			x0, x1, z0, z1 := int(p.Lo[0]), int(p.Hi[0]), int(p.Lo[1]), int(p.Hi[1])
			for y := Floor + DoorTall; y < Floor+WallTall; y++ {
				for _, c := range [][2]int{{x0 - 1, (z0 + z1) / 2}, {x1, (z0 + z1) / 2}, {MidX, z0 - 1}, {MidX, z1}} {
					if !w.At(c[0], y, c[1]).Solid() {
						t.Errorf("%s room %d: no wall at %v height %d", d.ID, k, c, y)
					}
				}
			}
		}
		if lay.Start != lay.Rooms[0].Entry {
			t.Errorf("%s: start %v", d.ID, lay.Start)
		}
	}
}

func TestEachLookHasItsProps(t *testing.T) {
	count := func(l *Layout, k PropKind) int {
		n := 0
		for _, p := range l.Props {
			if p.Kind == k {
				n++
			}
		}
		return n
	}
	tier := Built()
	cellar, glass, hollow := Build(tier.Find("root_cellar"), 1), Build(tier.Find("glasshouse"), 1), Build(tier.Find("old_tree_hollow"), 1)
	if len(cellar.Water) == 0 || count(cellar, Pane) != 0 || count(cellar, Lantern) != 0 {
		t.Errorf("the cellar: %d water, %d panes, %d lanterns", len(cellar.Water), count(cellar, Pane), count(cellar, Lantern))
	}
	if count(glass, Pane) < 10 || count(glass, Flower) < 10 || len(glass.Water) != 0 {
		t.Errorf("the glasshouse: %d panes, %d flowers", count(glass, Pane), count(glass, Flower))
	}
	if count(hollow, Lantern) < 10 || count(hollow, Glowcap) < 20 {
		t.Errorf("the hollow: %d lanterns, %d glowing mushrooms", count(hollow, Lantern), count(hollow, Glowcap))
	}
	for _, l := range []*Layout{cellar, glass, hollow} {
		chests := 0
		for _, p := range l.Props {
			if p.Kind == Chest {
				chests++
				if p.Room < len(l.Rooms)-2 {
					t.Errorf("a chest in room %d of %d", p.Room, len(l.Rooms))
				}
			}
		}
		if chests == 0 {
			t.Error("no chest")
		}
	}
	for _, c := range cellar.Water {
		if cellar.World.At(c[0], c[1], c[2]) != world.Water {
			t.Errorf("flood water at %v is %v", c, cellar.World.At(c[0], c[1], c[2]))
		}
	}
	// The hollow has a roof: it is dim. The glasshouse is open to the sun.
	p := hollow.Rooms[0]
	if !hollow.World.At(MidX, Floor+WallTall, int(p.Lo[1])+3).Solid() {
		t.Error("the hollow has no roof")
	}
	g := glass.Rooms[0]
	if glass.World.At(MidX, Floor+WallTall, int(g.Lo[1])+2).Solid() {
		t.Error("the glasshouse is roofed where the sun should come in")
	}
}

func TestRunsVaryALittle(t *testing.T) {
	d := Built().Find("glasshouse")
	a, again := Build(d, 1), Build(d, 1)
	if !a.World.Same(again.World) || !slices.Equal(a.Rooms[1].Spots, again.Rooms[1].Spots) {
		t.Fatal("the same seed laid two layouts")
	}
	orders, spots := map[int]bool{}, map[[3]float64]bool{}
	for seed := uint64(0); seed < 20; seed++ {
		l := Build(d, seed)
		orders[l.Rooms[1].Room.Count()*100+l.Rooms[2].Room.Count()] = true
		spots[l.Rooms[0].Spots[0]] = true
		// The rooms with a chest stay last.
		if !l.Rooms[len(l.Rooms)-1].Room.Chest || l.Rooms[0].Room.Count() != d.Rooms[0].Count() {
			t.Errorf("seed %d moved the first or the last room", seed)
		}
	}
	if len(orders) < 2 || len(spots) < 10 {
		t.Errorf("%d room orders and %d first spots in 20 runs", len(orders), len(spots))
	}
}

func TestDeedsKeepTheirOrderAndRoundTrip(t *testing.T) {
	var d Deeds
	d, ok := d.Clear("root_cellar")
	d2, ok2 := d.Clear("glasshouse")
	if !ok || !ok2 || !slices.Equal(d2.Cleared, []string{"glasshouse", "root_cellar"}) {
		t.Fatalf("cleared %v", d2.Cleared)
	}
	if len(d.Cleared) != 1 {
		t.Error("Clear changed the deeds it was given")
	}
	if _, again := d2.Clear("glasshouse"); again {
		t.Error("clearing twice is new")
	}
	d2, _ = d2.Finish(Glass)
	if !d2.HasDone(Glass) || d2.HasDone(Flood) || !d2.HasCleared("root_cellar") {
		t.Errorf("deeds %+v", d2)
	}
	b := d2.Append(nil)
	back, rest, err := ReadDeeds(append(b, 9))
	if err != nil || !slices.Equal(back.Cleared, d2.Cleared) || !slices.Equal(back.Done, d2.Done) || !bytes.Equal(rest, []byte{9}) {
		t.Fatalf("read back %+v rest %v: %v", back, rest, err)
	}
	if _, _, err := ReadDeeds(b[:len(b)-2]); !errors.Is(err, ErrRecord) {
		t.Errorf("a short record: %v", err)
	}
	// Out of order is refused: a list is kept sorted.
	bad := Deeds{Cleared: []string{"b", "a"}}.Append(nil)
	if _, _, err := ReadDeeds(bad); err == nil {
		t.Error("an unsorted list was read")
	}
	if _, _, err := ReadDeeds(Deeds{Done: []string{"Not One"}}.Append(nil)); err == nil {
		t.Error("an ID that is not one was read")
	}
	if _, ok := (Deeds{}).Clear(strings.Repeat("a", MaxID+1)); ok {
		t.Error("an ID too long was kept")
	}
}

func TestTheEndOpensWhenEachDungeonIsCleared(t *testing.T) {
	tier := Built()
	var d Deeds
	for i, s := range tier.Dungeons {
		if tier.EndOpen(d) {
			t.Fatalf("open after %d of %d", i, len(tier.Dungeons))
		}
		d, _ = d.Clear(s.ID)
	}
	if !tier.EndOpen(d) {
		t.Error("not open with each cleared")
	}
}
