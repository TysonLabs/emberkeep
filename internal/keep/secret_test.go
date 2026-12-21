package keep

import (
	"slices"
	"strings"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/world"
)

// The secrets (K8) are checked strictly: a plan with a secret the server
// could not keep, or a keeper could not use, is refused.
func TestBadSecretsAreRefused(t *testing.T) {
	good := string(shippedBytes(t))
	for _, c := range []struct{ name, from, to, want string }{
		{"an id that is not one", `"id": "herb_nook"`, `"id": "Herb Nook"`, `id "Herb Nook"`},
		{"an id used twice", `"id": "reading_nook"`, `"id": "herb_nook"`, `the id "herb_nook"`},
		{"a lever's id a room's", `"id": "root_store_lever"`, `"id": "root_store"`, `the id "root_store"`},
		{"no name", `"name": "the Root Store"`, `"name": ""`, `name ""`},
		{"unknown opener", `"opens": "push", "dress": "garden"`, `"opens": "magic", "dress": "garden"`, `opens "magic"`},
		{"unknown dress", `"dress": "garden"`, `"dress": "kitchen"`, `dress "kitchen"`},
		{"a key door's key unknown", `"key": "smiths_key"`, `"key": "golden_key"`, `key "golden_key" is not one`},
		{"a push door with a key", `"opens": "push", "dress": "garden"`, `"opens": "push", "key": "smiths_key", "dress": "garden"`, "has no key"},
		{"a lever's room unknown", `"room": "root_store"`, `"room": "wine_cellar"`, `room "wine_cellar" is not one`},
		{"a lever for a push room", `"room": "root_store"`, `"room": "herb_nook"`, "opens by push, not by a lever"},
		{"a lever room with no lever", `{"id": "cold_furnace_lever", "room": "cold_furnace", "at": [160, -107], "facing": "west"},`, ``, `"cold_furnace" opens by a lever and has none`},
		{"a key that opens nothing", `"key": "smiths_key", "dress"`, `"key": "gardeners_key", "dress"`, `key "smiths_key" opens no room`},
		{"a key found nowhere", `"sources": [{"kind": "rest", "at": [150, -125]}]`, `"sources": []`, "a key is found in 1 to"},
		{"a key found by a kind not known", `"kind": "rest", "at": [150, -125]`, `"kind": "drop", "at": [150, -125]`, `kind "drop"`},
		{"a room too small", `"width": 9, "deep": 8, "height": 7, "opens": "push", "dress": "garden"`, `"width": 4, "deep": 8, "height": 7, "opens": "push", "dress": "garden"`, "width 4"},
		{"a room off the Crag", `"at": [-160, 100], "facing": "east"`, `"at": [-255, 100], "facing": "east"`, "not inside the Crag"},
		{"a door off the Crag", `"at": [-160, 100], "facing": "east", "pass": 2, "width": 9`, `"at": [43, 257], "facing": "east", "pass": 16, "width": 5`, "not inside the Crag"},
		{"two rooms meeting", `"at": [159, 100], "facing": "west"`, `"at": [-160, 104], "facing": "east"`, "meet"},
		{"no facing", `"at": [-160, 100], "facing": "east"`, `"at": [-160, 100], "facing": "up"`, `facing "up"`},
		{"a passage too long", `"pass": 2, "width": 9, "deep": 8, "height": 7, "opens": "push", "dress": "garden"`, `"pass": 99, "width": 9, "deep": 8, "height": 7, "opens": "push", "dress": "garden"`, "pass 99"},
		{"a room at the Heartfire", `"base": 32, "pass": 2, "width": 9, "deep": 8, "height": 7, "opens": "lever"`, `"base": 196, "pass": 2, "width": 9, "deep": 8, "height": 7, "opens": "lever"`, "the Heartfire's"},
		{"negative xp", `"xp": 25`, `"xp": -1`, "xp -1"},
		{"an unknown field", `"banner": true}`, `"banner": true, "glow": true}`, "glow"},
	} {
		t.Run(c.name, func(t *testing.T) {
			if !strings.Contains(good, c.from) {
				t.Fatalf("the shipped plan has no %q", c.from)
			}
			_, err := Read("keep.json", []byte(strings.Replace(good, c.from, c.to, 1)))
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("got %v, want an error with %q", err, c.want)
			}
		})
	}
}

// The shipped secrets: every room with a door a keeper fits through, a
// lever for every lever room, every key found somewhere and opening a
// room, and the three ways of opening and every tell used.
func TestTheShippedSecrets(t *testing.T) {
	s := MustShipped().Secrets
	if s == nil || len(s.Rooms) < 12 || len(s.Keys) < 3 || len(s.Levers) < 3 || s.XP <= 0 {
		t.Fatalf("the shipped plan's secrets: %+v", s)
	}
	opens := map[string]int{}
	mist, banner := 0, 0
	for _, r := range s.Rooms {
		opens[r.Opens]++
		if r.Mist {
			mist++
		}
	}
	for _, l := range s.Levers {
		if l.Banner {
			banner++
		}
	}
	if opens[OpenPush] == 0 || opens[OpenLever] == 0 || opens[OpenKey] == 0 || mist == 0 || banner == 0 {
		t.Errorf("the rooms open %v, with %d of mist and %d levers behind a banner", opens, mist, banner)
	}
}

// A room's door is three blocks wide and five high, flush with the face:
// cracked stone to push, plain stone for a lever, iron bars with a gold
// lock for a key; and the room is stamped closed, lit and dressed.
func TestARoomIsStampedClosed(t *testing.T) {
	p := MustShipped()
	w := stamped(t, p)
	base := p.Base()
	for _, r := range p.Secrets.Rooms {
		cells := r.DoorCells()
		if len(cells) != DoorWide*DoorTall {
			t.Fatalf("room %q's door has %d blocks", r.ID, len(cells))
		}
		locks := 0
		for _, c := range cells {
			got := w.At(middle+c.X, base+c.Y, middle+c.Z)
			if got != c.Block {
				t.Errorf("room %q: %v in its door at %d, %d, %d, want %v", r.ID, got, c.X, c.Y, c.Z, c.Block)
			}
			if c.Block == world.GoldLock {
				locks++
			}
			want := map[string][]world.BlockID{
				OpenPush: {world.CrackedStone}, OpenLever: {world.KeepStone},
				OpenKey: {world.IronBars, world.IronBarsZ, world.GoldLock},
			}[r.Opens]
			if !slices.Contains(want, c.Block) {
				t.Errorf("room %q opens by %s with a door of %v", r.ID, r.Opens, c.Block)
			}
		}
		if (locks == 1) != (r.Opens == OpenKey) {
			t.Errorf("room %q (%s) has %d gold locks", r.ID, r.Opens, locks)
		}
		x0, y0, z0, x1, _, z1 := r.Inside()
		lit := false
		for x := x0; x < x1; x++ {
			for z := z0; z < z1; z++ {
				if w.At(middle+x, base+y0-1, middle+z) == world.Air {
					t.Errorf("room %q has no floor at %d, %d", r.ID, x, z)
				}
				lit = lit || w.At(middle+x, base+y0+r.Height-1, middle+z) == world.Lantern
			}
		}
		if !lit {
			t.Errorf("room %q has no lantern", r.ID)
		}
	}
}

// Finds go to bytes and back, and a record that is not one is refused.
func TestFindsGoToBytesAndBack(t *testing.T) {
	f, _ := Finds{}.Take("smiths_key")
	f, _ = f.Take("gardeners_key")
	f, _ = f.Find("herb_nook")
	if _, again := f.Find("herb_nook"); again {
		t.Error("a room found twice is new")
	}
	if !slices.Equal(f.Keys, []string{"gardeners_key", "smiths_key"}) {
		t.Errorf("keys are %v, not in order", f.Keys)
	}
	b := f.Append(nil)
	got, rest, err := ReadFinds(b)
	if err != nil || len(rest) != 0 || !slices.Equal(got.Keys, f.Keys) || !slices.Equal(got.Found, f.Found) {
		t.Fatalf("read back %+v, %d left, %v", got, len(rest), err)
	}
	for name, bad := range map[string][]byte{
		"no form":       nil,
		"another form":  {2, 0, 0},
		"short":         b[:len(b)-1],
		"out of order":  Finds{Keys: []string{"b", "a"}}.Append(nil),
		"twice":         Finds{Found: []string{"a", "a"}}.Append(nil),
		"not an id":     Finds{Keys: []string{"Big Key"}}.Append(nil),
		"too many":      append([]byte{1}, 65, 0),
		"a long id":     Finds{Keys: []string{strings.Repeat("a", MaxSecretID+1)}}.Append(nil),
		"an empty id":   Finds{Keys: []string{""}}.Append(nil),
		"a digit first": Finds{Keys: []string{"9a"}}.Append(nil),
	} {
		if _, _, err := ReadFinds(bad); err == nil {
			t.Errorf("%s: read with no error", name)
		}
	}
	if (Finds{}).Has("x") || (Finds{}).HasFound("x") {
		t.Error("no finds has something")
	}
}

// Every room and key of the shipped plan has a Codex entry that its find
// unlocks, and every such entry names a room or a key the plan has.
func TestEverySecretHasACodexEntry(t *testing.T) {
	book, wrong := codex.Load(data.Codex, "codex")
	if len(wrong) > 0 {
		t.Fatalf("the Codex has wrong entries: %v", wrong)
	}
	s := MustShipped().Secrets
	ids := map[string]bool{}
	for _, r := range s.Rooms {
		ids[r.ID] = true
	}
	for _, k := range s.Keys {
		ids[k.ID] = true
	}
	for id := range ids {
		f := codex.Found{}
		book.Begin(f)
		if got := book.Meet(f, codex.FindSecret, id); len(got) != 1 {
			t.Errorf("finding %q unlocks %d Codex entries, want 1", id, len(got))
		}
	}
	for _, c := range book.Categories {
		for _, e := range c.Entries {
			if e.Unlock.Type == codex.FindSecret && !ids[e.Unlock.Target] {
				t.Errorf("Codex entry %q is found by %q, which is no secret of the Keep", e.ID, e.Unlock.Target)
			}
		}
	}
}
