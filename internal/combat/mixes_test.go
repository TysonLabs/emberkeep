package combat

import (
	"encoding/json"
	"io/fs"
	"math"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The game's own file: the ten mixes of the four starter weapons.
func TestTheBuiltInMixes(t *testing.T) {
	want := "golden_arrow smoke_ring fire_whirl rolling_fire pop_goes_the_cloud special_delivery flock_of_arrows puddle_jump warm_blanket one_keeper_band"
	var got []string
	for _, m := range BuiltMixes() {
		f, ok := progress.TypeByID(m.First.Weapon)
		o, also := progress.TypeByID(m.Second.Weapon)
		if ok && also && f < progress.Basics && o < progress.Basics {
			got = append(got, m.ID)
		}
	}
	if strings.Join(got, " ") != want {
		t.Errorf("mixes %v", got)
	}
	bow := Of(progress.Bow)
	if ms := BuiltMixes().With(progress.Bow, &bow.Basic); len(ms) != 1 || ms[0].ID != "golden_arrow" {
		t.Errorf("the arrow's mixes: %v", ms)
	}
	if ms := BuiltMixes().With(progress.FireStaff, &Of(progress.FireStaff).Basic); len(ms) != 0 {
		t.Errorf("a fire bolt is no arrow: %v", ms)
	}
	// A Twist keeps its skill's mixes.
	for _, w := range families {
		if w.twisted == nil {
			continue // it has no Twists yet
		}
		for _, k := range w.twisted.skills {
			for i := range w.Skills {
				if o := &w.Skills[i]; o.ID == k.ID && len(BuiltMixes().With(w.Kind, o)) != len(BuiltMixes().With(w.Kind, &k)) {
					t.Errorf("%s with a Twist has other mixes", k.ID)
				}
			}
		}
	}
}

// changedMix gives the game's own mixes with one changed: null takes a
// field away.
func changedMix(t *testing.T, id, change string) fstest.MapFS {
	t.Helper()
	var c map[string]any
	if err := json.Unmarshal([]byte("{"+change+"}"), &c); err != nil {
		t.Fatalf("not JSON: %s", change)
	}
	names, err := fs.Glob(data.Weapons, MixesDir+"/*.json")
	if err != nil {
		t.Fatal(err)
	}
	out := fstest.MapFS{}
	for _, name := range names {
		b, err := data.Weapons.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if name == MixesDir+"/"+id+".json" {
			var f map[string]any
			if err := json.Unmarshal(b, &f); err != nil {
				t.Fatal(err)
			}
			f["mix"] = merged(f["mix"].(map[string]any), c)
			b, _ = json.Marshal(f)
		}
		out[name] = &fstest.MapFile{Data: b}
	}
	return out
}

func TestAWrongMixIsRefused(t *testing.T) {
	for _, c := range []struct{ id, change, says string }{
		{"golden_arrow", `"harm": 3`, "unknown field"},
		{"golden_arrow", `"id": "Gold"`, "is not 3 to 32"},
		{"golden_arrow", `"id": "smoke_ring"`, "named after its mix"},
		{"golden_arrow", `"name": ""`, "name"},
		{"golden_arrow", `"line": "` + strings.Repeat("a", 61) + `"`, "one short sentence"},
		{"golden_arrow", `"burn": null`, "does 0 things"},
		{"golden_arrow", `"mend": 5`, "rule 9"},
		{"golden_arrow", `"burn": {"harm": 4}`, "more than a quarter"},
		{"golden_arrow", `"burn": {"ticks": 0}`, "burn"},
		{"golden_arrow", `"first": {"weapon": "sword"}`, "not a weapon type"},
		{"golden_arrow", `"first": {"skills": []}`, "needs skills"},
		{"golden_arrow", `"first": {"skills": ["burning"]}`, "has no skill"},
		{"golden_arrow", `"first": {"skills": ["fire_ring"]}`, "leaves nothing on the ground"},
		{"golden_arrow", `"second": {"skills": ["basic", "basic"]}`, "there twice"},
		{"golden_arrow", `"second": {"skills": ["leap_back"]}`, "not a shot"},
		{"golden_arrow", `"first": {"weapon": "ember_censer", "skills": ["ring_of_embers"]}`, "rule 9"},
		{"puddle_jump", `"second": {"weapon": "sword_shield", "skills": ["spin_slash"]}`, "is fire_whirl already"},
		{"puddle_jump", `"burst": {"radius_blocks": 2}`, "smaller than"},
		{"puddle_jump", `"burst": {"radius_blocks": 9}`, "rule 4"},
		{"puddle_jump", `"first": {"weapon": "ember_censer", "skills": ["warm_glow"]}`, "rule 9"},
		{"puddle_jump", `"more": 0.3`, "not the power"},
		{"puddle_jump", `"more": -0.1`, "not the power"},
		{"puddle_jump", `"toss_blocks": 6`, "toss_blocks"},
		{"puddle_jump", `"drowsy": {"slow": 0.5, "seconds": 1}`, "goes with a wave"},
		{"smoke_ring", `"toss_blocks": 1`, "go with a burst"},
		{"smoke_ring", `"drowsy": {"slow": 0}`, "drowsy"},
		{"smoke_ring", `"wave": {"width_blocks": 2}`, "a ring"},
		{"rolling_fire", `"first": {"skills": ["burning_ground"]}, "second": {"skills": ["shield_bang"]}`, "not a strip"},
		{"rolling_fire", `"roll": {"past_blocks": 0}`, "past_blocks"},
		{"special_delivery", `"mend": 101`, "mend"},
		{"special_delivery", `"first": {"skills": ["drowsy_smoke"]}`, "rule 9"},
		{"flock_of_arrows", `"second": {"weapon": "fire_staff", "skills": ["fireball"]}`, "not a shot"},
		{"warm_blanket", `"second": {"skills": ["rekindle"]}`, "gives no ward"},
		{"one_keeper_band", `"within_s": null`, "go together"},
		{"one_keeper_band", `"within_s": 20`, "within_s"},
		{"one_keeper_band", `"wider": 3`, "wider"},
		{"one_keeper_band", `"second": {"skills": ["raise_shield"]}`, "not a dash"},
		{"one_keeper_band", `"first": {"weapon": "ember_censer", "skills": ["warm_glow"]}`, "lies on the ground"},
		{"bowling", `"roll": {"harm": 17}`, "more than a quarter"},
		{"bowling", `"roll": {"harm": null}`, "needs harm"},
		{"bowling", `"first": {"skills": ["shove_wall"]}`, "has no skill"},
		{"rolling_fire", `"roll": {"harm": 5}`, "are a pillar's"},
		{"the_garden_fence", `"flower": {"hold_s": 9}`, "hold_s 0.5 to 5"},
		{"the_garden_fence", `"second": {"skills": ["stinky_cloud"]}`, "no vines"},
		{"room_service", `"lids": {"mend": 60}`, "more than a quarter"},
		{"room_service", `"lids": {"most": 9}`, "most 1 to 8"},
		{"tucked_in", `"tuck": {"touches": 4}`, "touches 1 to 3"},
		{"tucked_in", `"first": {"skills": ["evening_song"]}`, "nobody to sleep"},
		{"the_giant_snowball", `"grow": {"times": 3}`, "times 1.1 to 2"},
		{"the_giant_snowball", `"second": {"skills": ["smoke_pot"]}`, "not a strip that travels"},
		{"the_ghost_parade", `"parade": 9`, "from 2 to 6"},
		{"the_ghost_parade", `"more": 0.3`, "not the power"},
		{"the_ghost_parade", `"second": {"skills": ["basic"]}`, "calls no ghost"},
		{"ding_a_zap", `"still_s": 9`, "still_s"},
		{"ding_a_zap", `"round": {"blocks_s": 0}`, "blocks_s"},
		{"ding_a_zap", `"second": {"skills": ["weather_vane"]}`, "not a shot"},
		{"golden_arrow", `"still_s": 2`, "goes with round"},
		{"little_thundercloud", `"cloud": {"harm": 3}`, "more than a quarter"},
		{"little_thundercloud", `"cloud": {"reach_blocks": 0}`, "reach_blocks"},
		{"little_thundercloud", `"second": {"skills": ["basic"]}`, "stays nowhere"},
	} {
		ms, errs := ReadMixes(changedMix(t, c.id, c.change), families)
		if len(errs) == 0 || !strings.Contains(errs[0].Error(), c.says) || ms.Of(c.id) != nil {
			t.Errorf("%s with %s: %v, want %q", c.id, c.change, errs, c.says)
		}
	}
	if _, errs := ReadMixes(fstest.MapFS{"weapons/mixes/a.json": {Data: []byte(`{"$schema_version": 1, "mixes": []}`)}}, families); len(errs) != 1 {
		t.Error("another version was read")
	}
}

// A mix of a weapon that is planned waits for it: it is checked as far as
// it can be, and is no mix of the game yet.
func TestAMixOfAPlannedWeaponWaits(t *testing.T) {
	planned := progress.Type(0)
	for planned < progress.Types && planned.Built() {
		planned++
	}
	if planned == progress.Types {
		t.Skip("every weapon is built")
	}
	first := `"first": {"weapon": "` + planned.ID() + `", "skills": ["its_own"]}`
	ms, errs := ReadMixes(changedMix(t, "puddle_jump", first), families)
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if ms.Of("puddle_jump") != nil || len(ms) != len(BuiltMixes())-1 {
		t.Errorf("%d mixes, and puddle_jump %v", len(ms), ms.Of("puddle_jump"))
	}
	if _, errs := ReadMixes(changedMix(t, "puddle_jump", first+`, "more": 1`), families); len(errs) == 0 {
		t.Error("its numbers were not checked")
	}
}

// Two grounds touch when any of the one is on the other, either way round.
func TestGroundsMeet(t *testing.T) {
	circle := func(x, z, r float64) Area { return Area{Form: Circle, At: [3]float64{x, 5, z}, Radius: r} }
	strip := func(x, z, yaw, l, w float64) Area {
		return Area{Form: Strip, At: [3]float64{x, 5, z}, Facing: yaw, Length: l, Width: w}
	}
	fan := Area{Form: Sector, At: [3]float64{0, 5, 0}, Radius: 4, Arc: math.Pi / 2}
	high := circle(0, 0, 2)
	high.At[1] += Tall + 1
	for i, c := range []struct {
		a, b Area
		want bool
	}{
		{circle(0, 0, 2), circle(3.9, 0, 2), true},
		{circle(0, 0, 2), circle(4.1, 0, 2), false},
		{circle(0, 0, 2), high, false},
		{circle(5, 2.9, 2), strip(0, 0, 0, 10, 2), true},
		{circle(5, 3.1, 2), strip(0, 0, 0, 10, 2), false},
		{strip(0, 0, 0, 10, 2), strip(5, -5, math.Pi/2, 10, 1), true}, // a cross: no corner in the other
		{strip(0, 0, 0, 10, 2), strip(5, 1.1, math.Pi/2, 10, 1), false},
		{strip(0, 0, 0, 10, 2), strip(9.9, 1, math.Pi/4, 4, 1), true},
		{strip(0, 0, 0, 10, 2), strip(11.5, 2, math.Pi/4, 4, 1), false},
		{fan, strip(3, 0, 0, 5, 1), true},
		{fan, strip(-1, -3, math.Pi, 5, 1), false},
		{fan, circle(0, 5, 1), false},
		{Area{Form: Ring, At: [3]float64{0, 5, 0}, Inner: 3, Radius: 5}, strip(4, 0, 0, 5, 1), true},
		{Area{Form: Triangle, At: [3]float64{0, 5, 0}, B: [2]float64{4, 0}, C: [2]float64{0, 4}}, strip(3, 3, 0, 5, 1), false},
		{Area{Form: Triangle, At: [3]float64{0, 5, 0}, B: [2]float64{4, 0}, C: [2]float64{0, 4}}, strip(-3, 1, 0, 5, 1), true},
		{circle(math.NaN(), 0, 2), circle(0, 0, 2), false},
	} {
		if c.a.Meets(c.b) != c.want || c.b.Meets(c.a) != c.want {
			t.Errorf("%d: %v and %v, want %v", i, c.a.Meets(c.b), c.b.Meets(c.a), c.want)
		}
	}
}
