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
	e := &tier.End
	if e.Name != "Elemental's Garden" || e.Locked != "Clear each Spring dungeon once to open!" ||
		e.Line != "A wild garden grown around a lost ember. The Nature Elemental is waiting!" {
		t.Errorf("end %q %q %q", e.Name, e.Line, e.Locked)
	}
	// #325: 2 to 3 garden rooms, then the boss's arena; its boss in three
	// phases; the party hook for #326.
	if n := len(e.Rooms); n < 3 || n > 4 || e.Look != Garden || e.Rooms[n-1].Foes[0].Kind != NatureElemental {
		t.Errorf("the end has %d rooms, look %q", n, e.Look)
	}
	if tier.Any(e.ID) != &e.Dungeon || !tier.IsEnd(tier.Any(e.ID)) || tier.IsEnd(tier.Any("glasshouse")) || tier.Any("nowhere") != nil {
		t.Error("Any and IsEnd do not find the end")
	}
	if e.Party(1) != 1 || e.Party(0) != 1 || !(e.Party(4) > e.Party(2)) || e.Party(9) != e.Party(4) {
		t.Errorf("party health %v", e.PartyHealth)
	}
	// Each solo dungeon's last room has its mini-boss, and the Spring
	// enemies' three kinds are used: swarm, bruiser and lobber.
	used := map[string]bool{}
	for i, boss := range []string{DrownedGardener, Bloomwarden, OldRootmother} {
		d := tier.Dungeons[i]
		last := d.Rooms[len(d.Rooms)-1]
		if last.Foes[0].Kind != boss || last.Foes[0].Drops() != LootBoss {
			t.Errorf("%s ends with %+v", d.ID, last.Foes[0])
		}
	}
	for _, d := range append(slices.Clone(tier.Dungeons), &e.Dungeon) {
		for _, r := range d.Rooms {
			for _, f := range r.Foes {
				used[f.Kind] = true
			}
		}
	}
	for _, k := range []string{Sproutling, Brambleback, MireNewt, BloomSpitter} {
		if !used[k] {
			t.Errorf("no dungeon has a %s", k)
		}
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

func end(f map[string]any) map[string]any { return f["end"].(map[string]any) }

func pattern(f map[string]any, name string) map[string]any {
	return end(f)["boss"].(map[string]any)["attacks"].(map[string]any)[name].(map[string]any)
}

func party(f map[string]any) map[string]any { return f["party"].(map[string]any) }

func revive(f map[string]any) map[string]any { return party(f)["revive"].(map[string]any) }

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
		"a chest in the first room":    func(f map[string]any) { room(f, 0)["chest"] = true },
		"no chest":                     func(f map[string]any) { delete(room(f, 3), "chest") },
		"a pack that gives no warning": func(f map[string]any) { first(f)["aggro"].(map[string]any)["alert_s"] = 0.1 },
		"a pack that notices nobody":   func(f map[string]any) { delete(first(f)["aggro"].(map[string]any), "notice") },
		"a tiny room":                  func(f map[string]any) { room(f, 1)["width"] = 6 },
		"a kind that is none":          func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["kind"] = "dragon" },
		// #325: the boss is only in the end's arena, a mini-boss is one in
		// a last room, and the boss's and enemies' numbers keep the rules.
		"the boss in a solo dungeon": func(f map[string]any) { room(f, 3)["foes"].([]any)[1].(map[string]any)["kind"] = NatureElemental },
		"a mini-boss in a first room": func(f map[string]any) {
			room(f, 0)["foes"].([]any)[0].(map[string]any)["kind"] = DrownedGardener
		},
		"two mini-bosses": func(f map[string]any) { room(f, 3)["foes"].([]any)[0].(map[string]any)["count"] = 2 },
		"no mini-boss": func(f map[string]any) {
			room(f, 3)["foes"].([]any)[0].(map[string]any)["kind"] = Brambleback
		},
		"a mini-boss without boss loot": func(f map[string]any) {
			delete(room(f, 3)["foes"].([]any)[0].(map[string]any), "loot")
		},
		"an arena with no boss": func(f map[string]any) {
			rooms := end(f)["rooms"].([]any)
			rooms[len(rooms)-1].(map[string]any)["foes"].([]any)[0].(map[string]any)["kind"] = Sproutling
		},
		"a boss outside its arena": func(f map[string]any) {
			end(f)["rooms"].([]any)[0].(map[string]any)["foes"].([]any)[0].(map[string]any)["kind"] = NatureElemental
		},
		"an end that is not a garden": func(f map[string]any) { end(f)["look"] = Hollow },
		"a quick wind-up": func(f map[string]any) {
			pattern(f, PatternSlam)["windup"] = 0.5
		},
		"a thin fan":      func(f map[string]any) { pattern(f, PatternSweep)["arc"] = 20 },
		"a gap too small": func(f map[string]any) { pattern(f, PatternWalls)["gap"] = 2 },
		"a pattern left out": func(f map[string]any) {
			delete(end(f)["boss"].(map[string]any)["attacks"].(map[string]any), PatternBlast)
		},
		"phases upside down": func(f map[string]any) { end(f)["boss"].(map[string]any)["phases"] = []any{0.33, 0.66} },
		"a party weaker than one": func(f map[string]any) {
			end(f)["party_health"] = []any{1, 0.8, 2, 3}
		},
		"one keeper made stronger": func(f map[string]any) {
			end(f)["party_health"] = []any{1.2, 1.6, 2.2, 2.8}
		},
		// #326: a party makes a run harder, a solo dungeon less than the
		// end, and the revive numbers keep their ranges.
		"a solo dungeon harder than the end": func(f map[string]any) { party(f)["solo_health"] = []any{1, 1.7, 2.2, 2.8} },
		"a solo dungeon as hard as the end":  func(f map[string]any) { party(f)["solo_health"] = []any{1, 1.6, 1.6, 1.9} },
		"a party of one made stronger":       func(f map[string]any) { party(f)["solo_health"] = []any{1.2, 1.3, 1.6, 1.9} },
		"fewer foes for more keepers":        func(f map[string]any) { party(f)["end_foes"] = []any{0, 2, 1, 3} },
		"more foes in a solo dungeon":        func(f map[string]any) { party(f)["solo_foes"] = []any{0, 2, 2, 2} },
		"a revive with no time":              func(f map[string]any) { revive(f)["seconds"] = 0 },
		"a revive with no health":            func(f map[string]any) { revive(f)["health"] = 0 },
		"too many second winds":              func(f map[string]any) { revive(f)["second_winds"] = 9 },
		"no party":                           func(f map[string]any) { delete(f, "party") },
		"an enemy with no numbers":           func(f map[string]any) { delete(f["enemies"].(map[string]any), MireNewt) },
		"numbers for no enemy": func(f map[string]any) {
			f["enemies"].(map[string]any)["dragon"] = f["enemies"].(map[string]any)[Sproutling]
		},
		"too many foes":           func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["count"] = 11 },
		"a loot that is none":     func(f map[string]any) { room(f, 0)["foes"].([]any)[0].(map[string]any)["loot"] = "gold" },
		"a look that is none":     func(f map[string]any) { first(f)["look"] = "castle" },
		"a hook without its look": func(f map[string]any) { first(f)["challenge"] = Glass; delete(first(f), "flood_seconds") },
		"a flood with no time":    func(f map[string]any) { delete(first(f), "flood_seconds") },
		"levels upside down":      func(f map[string]any) { first(f)["levels"] = []any{3, 1} },
		"a level past the cap":    func(f map[string]any) { first(f)["levels"] = []any{1, 11} },
		"two of one id": func(f map[string]any) {
			f["dungeons"].([]any)[1].(map[string]any)["id"] = "root_cellar"
		},
		"an id that is not one": func(f map[string]any) { first(f)["id"] = "Root Cellar" },
		"no end words":          func(f map[string]any) { f["end"].(map[string]any)["locked"] = "" },
		"weak health":           func(f map[string]any) { first(f)["health"] = 0.1 },
		"a field left out":      func(f map[string]any) { delete(first(f), "harm") },
		// #367 part 2: foe levels are within the dungeon's band.
		"no foe level":               func(f map[string]any) { delete(first(f), "foe_level") },
		"a foe level under the band": func(f map[string]any) { f["dungeons"].([]any)[1].(map[string]any)["foe_level"] = 2 },
		"a foe level over the band":  func(f map[string]any) { first(f)["foe_level"] = 4 },
		"a foe's level over the band": func(f map[string]any) {
			room(f, 3)["foes"].([]any)[0].(map[string]any)["level"] = 4
		},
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

// Every foe has a level in its dungeon's band (#367 part 2): the
// dungeon's foe level, or its own for a mini-boss, a strong foe and the
// end boss, at the top of the end's 9 to 10.
func TestEveryFoeHasALevel(t *testing.T) {
	tier := Built()
	for _, d := range append(tier.Dungeons, &tier.End.Dungeon) {
		for _, r := range d.Rooms {
			for _, f := range r.Foes {
				l := d.LevelOf(f)
				if l < d.Levels[0] || l > d.Levels[1] {
					t.Errorf("%s: %s is level %d, outside %v", d.ID, f.Kind, l, d.Levels)
				}
				if MiniBoss(f.Kind) && l <= d.FoeLevel {
					t.Errorf("%s: the mini-boss %s is level %d, not above its foes' %d", d.ID, f.Kind, l, d.FoeLevel)
				}
			}
		}
	}
	arena := tier.End.Rooms[len(tier.End.Rooms)-1].Foes[0]
	if got := tier.End.LevelOf(arena); got != MaxLevel {
		t.Errorf("the end boss is level %d, want %d", got, MaxLevel)
	}
	if tier.Dungeons[0].FoeLevel != 1 {
		t.Errorf("the first dungeon's foes are level %d, want 1: a new keeper meets them at full harm", tier.Dungeons[0].FoeLevel)
	}
}

func TestALayoutHasEveryRoomJoinedByDoors(t *testing.T) {
	for _, d := range append(slices.Clone(Built().Dungeons), &Built().End.Dungeon) {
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

// The hearth's tier is kept (#325): form 2 records it, and a form 1
// record, written before it, reads with the hearth at 0.
func TestTheHearthIsKeptAndAnOldRecordReads(t *testing.T) {
	var d Deeds
	if d.SeasonDone() {
		t.Fatal("a new keeper has done the season")
	}
	up, ok := d.Upgrade()
	if !ok || up.Hearth != 1 || !up.SeasonDone() || d.Hearth != 0 {
		t.Fatalf("upgraded %+v %v, from %+v", up, ok, d)
	}
	if _, again := up.Upgrade(); again {
		t.Error("the hearth went past the Spring tier")
	}
	up, _ = up.Clear("glasshouse")
	back, rest, err := ReadDeeds(up.Append(nil))
	if err != nil || back.Hearth != 1 || !back.HasCleared("glasshouse") || len(rest) != 0 {
		t.Fatalf("read back %+v: %v", back, err)
	}
	// A form 1 record: the form, one cleared dungeon, no challenges.
	old := []byte{1, 1, 4, 'c', 'a', 'v', 'e', 0, 7}
	back, rest, err = ReadDeeds(old)
	if err != nil || back.Hearth != 0 || !back.HasCleared("cave") || !bytes.Equal(rest, []byte{7}) {
		t.Errorf("a form 1 record: %+v rest %v: %v", back, rest, err)
	}
	// A hearth above the highest tier, and a form from later, are refused.
	bad := Deeds{}.Append(nil)
	bad[len(bad)-3] = MaxHearth + 1 // before the day and its empty list
	if _, _, err := ReadDeeds(bad); !errors.Is(err, ErrRecord) {
		t.Errorf("a hearth too high: %v", err)
	}
	if _, _, err := ReadDeeds([]byte{recordForm + 1, 0, 0, 0}); !errors.Is(err, ErrRecord) {
		t.Errorf("a later form: %v", err)
	}
}

// Each dungeon's first clear of a day is one (#367 part 4): a second
// clear that day is not, a new day starts again, and the day's clears are
// kept in the record; an older record reads with none.
func TestFirstClearOfTheDay(t *testing.T) {
	var d Deeds
	d, first := d.FirstToday("cellar", 100)
	if !first {
		t.Fatal("the first clear was not a first")
	}
	if d, first = d.FirstToday("cellar", 100); first {
		t.Error("a second clear the same day was a first")
	}
	if d, first = d.FirstToday("glasshouse", 100); !first {
		t.Error("another dungeon's first clear was not a first")
	}
	back, rest, err := ReadDeeds(d.Append(nil))
	if err != nil || len(rest) != 0 || back.Day != 100 || !slices.Equal(back.Today, []string{"cellar", "glasshouse"}) {
		t.Fatalf("read back %+v: %v", back, err)
	}
	if _, first = back.FirstToday("cellar", 100); first {
		t.Error("a clear kept in the record was a first again")
	}
	next, first := back.FirstToday("cellar", 101)
	if !first || next.Day != 101 || !slices.Equal(next.Today, []string{"cellar"}) {
		t.Errorf("the next day: %+v, first %v", next, first)
	}
	// A form 2 record: no day, no clears today.
	old := []byte{2, 1, 4, 'c', 'a', 'v', 'e', 0, 1, 7}
	back, rest, err = ReadDeeds(old)
	if err != nil || back.Day != 0 || len(back.Today) != 0 || back.Hearth != 1 || !bytes.Equal(rest, []byte{7}) {
		t.Errorf("a form 2 record: %+v rest %v: %v", back, rest, err)
	}
	if _, first = back.FirstToday("cave", 100); !first {
		t.Error("an old record's next clear was not a first")
	}
	// A day too far, and a list of the day out of order, are refused.
	bad := Deeds{Day: maxDay + 1}.Append(nil)
	if _, _, err := ReadDeeds(bad); !errors.Is(err, ErrRecord) {
		t.Errorf("a day too far: %v", err)
	}
	bad = Deeds{Day: 1, Today: []string{"b", "a"}}.Append(nil)
	if _, _, err := ReadDeeds(bad); !errors.Is(err, ErrRecord) {
		t.Errorf("out of order: %v", err)
	}
}

// The end dungeon is a garden open to the sky, with blossom trees, and its
// boss stands rooted in the far half of its arena, with room for its
// seedlings round the middle (#325).
func TestTheGardenHasItsArena(t *testing.T) {
	e := &Built().End
	lay := Build(&e.Dungeon, 3)
	trees := 0
	for _, p := range lay.Props {
		if p.Kind == Tree {
			trees++
		}
	}
	if trees != 4*len(lay.Rooms) {
		t.Errorf("%d blossom trees in %d rooms", trees, len(lay.Rooms))
	}
	for k, p := range lay.Rooms {
		x, z := int(p.Lo[0])+3, int(p.Lo[1])+3
		for y := Floor; y < Floor+WallTall+2; y++ {
			if y >= Floor+WallTall && lay.World.At(x, y, z) != world.Air {
				t.Errorf("room %d is roofed", k)
			}
		}
	}
	arena := lay.Rooms[len(lay.Rooms)-1]
	boss := arena.Spots[0]
	mid := (arena.Lo[1] + arena.Hi[1]) / 2
	if len(arena.Spots) != 1 || boss[0] != MidX+0.5 || !(boss[2] > mid) || !arena.Inside(boss, 3) {
		t.Errorf("the boss stands at %v in %v-%v", boss, arena.Lo, arena.Hi)
	}
	if len(arena.Grows) < e.Boss.Seedlings {
		t.Fatalf("%d places for %d seedlings", len(arena.Grows), e.Boss.Seedlings)
	}
	for _, g := range arena.Grows {
		if !arena.Inside(g, 2) || math.Hypot(g[0]-boss[0], g[2]-boss[2]) < 4 {
			t.Errorf("a seedling at %v: outside, or under the boss at %v", g, boss)
		}
	}
	for _, p := range lay.Rooms[:len(lay.Rooms)-1] {
		if len(p.Grows) != 0 {
			t.Error("seedlings outside the arena")
		}
	}
}

// The party's numbers (#326): a solo dungeon rises less than the end, one
// keeper meets the file's dungeons, and second winds are for a keeper
// alone.
func TestAPartyMakesARunHarderTheEndMore(t *testing.T) {
	tier := Built()
	solo, end := tier.Dungeons[0], &tier.End.Dungeon
	if tier.Health(solo, 1) != 1 || tier.Health(end, 1) != 1 || tier.MoreFoes(solo, 1) != 0 || tier.MoreFoes(end, 1) != 0 {
		t.Fatalf("one keeper: health %v and %v, more foes %d and %d; want as the file has it",
			tier.Health(solo, 1), tier.Health(end, 1), tier.MoreFoes(solo, 1), tier.MoreFoes(end, 1))
	}
	for n := 2; n <= MaxParty; n++ {
		if !(tier.Health(solo, n) > tier.Health(solo, n-1)-1e-9) || !(tier.Health(solo, n) < tier.Health(end, n)) {
			t.Errorf("%d keepers: solo health %v, end %v; want rising, the solo dungeons less", n, tier.Health(solo, n), tier.Health(end, n))
		}
		if tier.MoreFoes(solo, n) > tier.MoreFoes(end, n) || tier.MoreFoes(end, n) < 1 {
			t.Errorf("%d keepers: more foes %d solo, %d end", n, tier.MoreFoes(solo, n), tier.MoreFoes(end, n))
		}
		if tier.SecondWinds(solo, n) != 0 || tier.SecondWinds(end, n) != 0 {
			t.Errorf("%d keepers have second winds", n)
		}
	}
	if tier.Health(solo, 9) != tier.Health(solo, MaxParty) {
		t.Error("more than four keepers are not four")
	}
	if tier.SecondWinds(solo, 1) != 2 || tier.SecondWinds(end, 1) != 1 {
		t.Errorf("second winds alone: %d solo, %d end; want 2 and 1 (#326 design default)", tier.SecondWinds(solo, 1), tier.SecondWinds(end, 1))
	}
}

// A creature out of a dungeon (the Keep's wards, #443) is as strong as
// the dungeon whose foes are of its level or the nearest below.
func TestBandFollowsTheDungeonsLevels(t *testing.T) {
	tier := Built()
	for _, c := range []struct {
		level        int
		health, harm float64
	}{
		{1, 1.0, 1.0}, {2, 1.0, 1.0}, {3, 1.8, 1.3}, {5, 1.8, 1.3}, {6, 2.8, 1.6}, {8, 2.8, 1.6}, {9, 3.2, 1.8}, {10, 3.2, 1.8}, {0, 1.0, 1.0},
	} {
		if h, m := tier.Band(c.level); h != c.health || m != c.harm {
			t.Errorf("level %d: health %v and harm %v, want %v and %v", c.level, h, m, c.health, c.harm)
		}
	}
}
