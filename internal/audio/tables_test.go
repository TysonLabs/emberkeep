package audio

import (
	"io/fs"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/world"
)

func TestTheBuiltInTables(t *testing.T) {
	b, errs := Load(data.Audio)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if e := b.Events["hits.stone"]; e.Name() != "hits.stone" || e.InGroup() != Effects {
		t.Errorf("%+v", e)
	}
	if errs := b.CheckClips(data.Animation); len(errs) > 0 {
		t.Error(errs)
	}
	p, name := b.PlaceFor("nowhere", "land")
	if p == nil {
		t.Fatal("the land has no place")
	}
	if s, n := b.StateFor("fight", name, 12); s == nil || n != "land.fight" {
		t.Errorf("a fight plays %q", n)
	}
	if s, n := b.StateFor("lullaby", name, 12); s != nil {
		t.Errorf("a lullaby plays %q", n)
	}
}

// Every voice is one of the cast of the quests: tools/speech and the game
// know them by the same ids (docs/speech.md). The two who read the answers
// aloud are nobody in the world: quest.Readers.
func TestVoicesAreInTheCast(t *testing.T) {
	cast, err := data.Quests.ReadFile("quests/cast.json")
	if err != nil {
		t.Fatal(err)
	}
	for n := range Built().Voices {
		if who := strings.TrimPrefix(n, "voices."); who != "hero" && who != "narrator" && !strings.Contains(string(cast), `"id": "`+who+`"`) {
			t.Errorf("%s: no such character in cast.json", n)
		}
	}
}

// with gives the built-in files with one place in one of them changed.
func with(t *testing.T, file, from, to string) fs.FS {
	t.Helper()
	out := fstest.MapFS{}
	_ = fs.WalkDir(data.Audio, ".", func(p string, d fs.DirEntry, _ error) error {
		if !d.IsDir() {
			b, _ := data.Audio.ReadFile(p)
			if p == file {
				s := strings.Replace(string(b), from, to, 1)
				if s == string(b) {
					t.Fatalf("%q is not in %s", from, file)
				}
				b = []byte(s)
			}
			out[p] = &fstest.MapFile{Data: b}
		}
		return nil
	})
	return out
}

func TestAWrongTableIsRefused(t *testing.T) {
	const events, places, land, music, voices = "audio/events/hits.json", "audio/events/places.json", "audio/places/land.json", "audio/music/land.json", "audio/voices/voices.json"
	for _, c := range []struct{ file, from, to, says string }{
		{events, `"recipe": "hits.stone"`, `"recipe": "hits.none"`, `no recipe "hits.none"`},
		{events, `"hits.stone": {`, `"stone.hits": {`, "not in the family hits"},
		{events, `"effects"`, `"music"`, "effects, menus, voices or places"},
		{events, `"effects"`, `"menus"`, "no distance"},
		{events, `"far": 60`, `"far": 2`, "far beyond it"},
		{events, `"variations": 4`, `"variations": 0`, "variations is 0"},
		{events, `"priority": 50`, `"prio": 50`, `unknown field "prio"`},
		{events, `"$schema_version": 1`, `"$schema_version": 2`, "$schema_version 2"},
		{places, `"loop": true`, `"loop": false`, "says otherwise"},
		{land, `"land"`, `"lnad"`, "zone"},
		{land, `"places.meadow_wind"`, `"hits.stone"`, "not a recipe that loops"},
		{land, `"places.bird_a"`, `"places.fire"`, "plays once"},
		{land, `"event": "places.fire"`, `"event": "places.bird_a"`, "that loops"},
		{land, `"embers"`, `"embres"`, "no block called"},
		{land, `[4, 12]`, `[12, 4]`, "the least and the most"},
		{land, `"to": 20`, `"to": 5`, "apart"},
		{music, `"music.land_fight"`, `"places.fire"`, "loops with ring"},
		{music, `"piece": "land.main"`, `"piece": "land.none"`, "no piece"},
		{music, `"fight": 0.24`, `"drums": 0.24`, "no stem"},
		{music, `"mood": "calm"`, `"mood": "fight"`, "has the priority 10 too"},
		{music, `"mood": "calm"`, `"mood": "cross"`, "one of menu, calm"},
		{music, `"start": "bar"`, `"places": ["land.moon"], "start": "bar"`, "no place"},
		{voices, `"duck": 0.5`, `"duck": 5`, "duck is 5"},
	} {
		_, errs := Load(with(t, c.file, c.from, c.to))
		found := false
		for _, err := range errs {
			ok := false
			for f := range strings.SplitSeq("recipes events places music voices", " ") {
				ok = ok || strings.HasPrefix(err.Error(), "audio/"+f+"/")
			}
			if !ok {
				t.Errorf("an error with no file: %v", err)
			}
			found = found || strings.HasPrefix(err.Error(), c.file+": ") && strings.Contains(err.Error(), c.says)
		}
		if !found {
			t.Errorf("%s in %s: got %v, want %q", c.to, c.file, errs, c.says)
		}
	}
}

func TestAStemOfAnotherLengthIsRefused(t *testing.T) {
	_, errs := Load(with(t, "audio/recipes/music.json", `"length_ms": 5000`, `"length_ms": 5001`))
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "same length_ms") {
		t.Error(errs)
	}
}

func TestAClipsUnknownSoundIsFound(t *testing.T) {
	files := fstest.MapFS{"animation/sproutling/hop.json": {Data: []byte(`{"events": [{"ms": 0, "sound": "hits.stone"}, {"ms": 1, "sound": "hits.none"}, {"ms": 2, "vfx": "arrow", "bone": "jaw"}, {"ms": 3, "cue": "glint", "bone": "jaw"}]}`)}}
	errs := Built().CheckClips(files)
	if len(errs) != 1 || errs[0].Error() != `animation/sproutling/hop.json: event 2: there is no sound event "hits.none"` {
		t.Error(errs)
	}
}

func TestDayAndNightShareTheHours(t *testing.T) {
	day, night := &Hours{5, 21}, &Hours{21, 5}
	for h := 0.0; h < 24; h += 0.05 {
		if a, b := day.Share(h), night.Share(h); math.Abs(a+b-1) > 1e-9 {
			t.Errorf("at %.2f: day %v and night %v", h, a, b)
		}
	}
	if day.Share(12) != 1 || night.Share(0) != 1 || night.Share(12) != 0 || (*Hours)(nil).Share(3) != 1 {
		t.Error("the wrong part of the day is heard")
	}
}

func TestBlocksNamed(t *testing.T) {
	for name, n := range map[string]int{"embers": 1, "water": 1, "running water": 7, "falling water": 1, "iron bars": 2, "cheese": 0, "air": 0} {
		if got := BlocksNamed(name); len(got) != n {
			t.Errorf("%s: %v", name, got)
		}
	}
	if BlocksNamed("falling water")[0] != world.Falling {
		t.Error("falling water is another block")
	}
}
