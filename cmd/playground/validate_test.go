package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// dataFolder makes a data folder of files, by their path in it.
func dataFolder(t *testing.T, files map[string][]byte) string {
	t.Helper()
	dir := t.TempDir()
	for name, b := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// shipped gives a shipped data file.
func shipped(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "data", filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// shippedClips gives every shipped clip file of the player, by its path.
func shippedClips(t *testing.T) map[string][]byte {
	t.Helper()
	names, err := filepath.Glob(filepath.Join("..", "..", "data", "animation", "*.json"))
	if err != nil || len(names) == 0 {
		t.Fatal(names, err)
	}
	out := map[string][]byte{}
	for _, n := range names {
		out["animation/"+filepath.Base(n)] = shipped(t, "animation/"+filepath.Base(n))
	}
	return out
}

func TestTheShippedDataPasses(t *testing.T) {
	v := validate(filepath.Join("..", "..", "data"))
	if len(v.problems) > 0 || len(v.skipped) > 0 || len(v.unchecked) > 0 {
		t.Fatalf("problems %q, skipped %q, not checked %q", v.problems, v.skipped, v.unchecked)
	}
	var all int
	filepath.WalkDir(filepath.Join("..", "..", "data"), func(p string, d os.DirEntry, err error) error {
		if err == nil && filepath.Ext(p) == ".json" {
			all++
		}
		return nil
	})
	if v.checked != all {
		t.Errorf("checked %d files, the data folder has %d", v.checked, all)
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.HasPrefix(out.String(), "OK: ") || strings.Count(out.String(), "\n") != 1 {
		t.Errorf("printed %q, want one OK line", out.String())
	}
}

// The list of what players place is checked with the folder's pieces: one
// that a folder changed to glow no longer fits its number.
func TestTheFittingsAreCheckedWithTheFoldersPieces(t *testing.T) {
	files := map[string][]byte{"fittings/fittings.json": shipped(t, "fittings/fittings.json")}
	about := func() (out []string) {
		for _, p := range validate(dataFolder(t, files)).problems {
			if strings.Contains(p, "fittings") {
				out = append(out, p)
			}
		}
		return out
	}
	if p := about(); len(p) != 0 {
		t.Errorf("the shipped list alone: %q", p)
	}
	files["pieces/barrel.json"] = bytes.Replace(shipped(t, "pieces/barrel.json"), []byte(`"key"`), []byte(`"glow": true, "key"`), 1)
	if p := about(); len(p) != 1 || !strings.Contains(p[0], "barrel") {
		t.Errorf("with a barrel that glows: %q", p)
	}
}

func TestABadFileFailsWithItsFileAndField(t *testing.T) {
	files := shippedClips(t)
	files["animation/slash.json"] = bytes.Replace(files["animation/slash.json"], []byte(`"hit_ms": 332`), []byte(`"hit_ms": 9999`), 1)
	files["effects/impact.json"] = bytes.Replace(shipped(t, "effects/impact.json"), []byte(`"hold_ms": 50`), []byte(`"hold_ms": -1`), 1)
	files["codex/weapons.json"] = []byte(`{"category": {}}`)
	dir := dataFolder(t, files)
	v := validate(dir)
	for _, want := range []string{
		filepath.Join(dir, "animation", "slash.json") + ": hit_ms 9999",
		filepath.Join(dir, "effects", "impact.json") + ": kinds.light.hold_ms is -1",
		filepath.Join(dir, "codex", "weapons.json") + ": no $schema_version",
		// Blending waits for good clips: the run fails already.
	} {
		found := false
		for _, p := range v.problems {
			found = found || strings.HasPrefix(p, want)
		}
		if !found {
			t.Errorf("no problem starting %q in %q", want, v.problems)
		}
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "problem: "+filepath.Join(dir, "animation", "slash.json")) || !strings.Contains(out.String(), "\nFAIL: ") {
		t.Errorf("printed %q", out.String())
	}
}

func TestAPartialFolderIsCheckedAndSaysWhatWasSkipped(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		// A version (#227) alone: it plays beside the built-in clips.
		"animation/slash_v2.json": bytes.Replace(shipped(t, "animation/slash.json"), []byte(`"hit_ms": 332`), []byte(`"hit_ms": 330`), 1),
		"effects/impact.json":     shipped(t, "effects/impact.json"),
		"notes/todo.json":         []byte(`{}`),
	})
	v := validate(dir)
	if len(v.problems) > 0 || v.checked != 2 {
		t.Fatalf("problems %q, checked %d, want none and 2", v.problems, v.checked)
	}
	for _, want := range []string{"effects/vfx.json", "blending/blending.json", "movement/fluidity.json", "codex/", "challenges/", "progress/progress.json", "weapons/", "weapons/mixes/", "gear/gear.json", "dungeons/spring.json", "wildlife/wildlife.json", "daytime/daytime.json", "knockback/knockback.json", "duel/duel.json", "animation/<creature>/"} {
		if !strings.Contains(strings.Join(v.skipped, ","), want) {
			t.Errorf("skipped %q, want %s in it", v.skipped, want)
		}
	}
	if len(v.unchecked) != 1 || v.unchecked[0] != "notes/todo.json" {
		t.Errorf("not checked %q, want notes/todo.json", v.unchecked)
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "OK: "+dir+": 2 data files checked; skipped") {
		t.Errorf("printed %q", out.String())
	}
}

// A folder from when the game had a first-person view may still hold
// viewmodel/viewmodel.json. It is ignored, whatever is in it: no problem,
// not counted, and not named as a file that is not the game's. A folder
// that holds nothing else is still a data folder.
func TestAnOldViewmodelFileIsNotAProblem(t *testing.T) {
	for name, old := range map[string]string{
		"as it shipped":  `{"$schema_version": 1, "right": {"forward": 0.62}}`,
		"broken":         `{ half a file`,
		"of a later day": `{"$schema_version": 7}`,
	} {
		v := validate(dataFolder(t, map[string][]byte{
			"viewmodel/viewmodel.json": []byte(old),
			"effects/impact.json":      shipped(t, "effects/impact.json"),
		}))
		if len(v.problems) > 0 || len(v.unchecked) > 0 || v.checked != 1 {
			t.Errorf("%s: problems %q, not checked %q, checked %d; want none, none and 1", name, v.problems, v.unchecked, v.checked)
		}
		if strings.Contains(strings.Join(v.skipped, ","), "viewmodel") {
			t.Errorf("%s: the retired file is asked for: %q", name, v.skipped)
		}
	}
	if v := validate(dataFolder(t, map[string][]byte{"viewmodel/viewmodel.json": []byte(`{}`)})); len(v.problems) > 0 {
		t.Errorf("alone: problems %q", v.problems)
	}
}

// The movement values (#235) are checked on their own against the
// built-in clips, and against a folder's clips when it has them; a
// missing field and a value out of range each name the file and field.
func TestTheFluidityFileIsChecked(t *testing.T) {
	file := filepath.Join("movement", "fluidity.json")
	good := shipped(t, "movement/fluidity.json")
	for _, c := range []struct {
		files map[string][]byte
		want  string
	}{
		{map[string][]byte{"movement/fluidity.json": bytes.Replace(good, []byte(`"roll_end_buffer_ms": 0`), []byte(`"roll_end_buffer_ms": -5`), 1)},
			": buffer.roll_end_buffer_ms is -5"},
		{map[string][]byte{"movement/fluidity.json": bytes.Replace(good, []byte(`"slam_open_ms": 460,`), nil, 1)},
			`: cancel: no "slam_open_ms"`},
		{map[string][]byte{"movement/fluidity.json": bytes.Replace(good, []byte(`"lean_side_deg"`), []byte(`"lean_sid_deg"`), 1)},
			`: locomotion: unknown field "lean_sid_deg"`},
	} {
		dir := dataFolder(t, c.files)
		v := validate(dir)
		if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, file)) || !strings.Contains(v.problems[0], c.want) {
			t.Errorf("problems %q, want one: %s%s", v.problems, file, c.want)
		}
	}
	// Against a folder's slash that hits at 340, a cancel at 335 is
	// before the hit; against the built-in one it is good.
	early := bytes.Replace(good, []byte(`"slash_open_ms": 420`), []byte(`"slash_open_ms": 335`), 1)
	if v := validate(dataFolder(t, map[string][]byte{"movement/fluidity.json": early})); len(v.problems) > 0 || v.checked != 1 {
		t.Errorf("problems %q, checked %d", v.problems, v.checked)
	}
	files := shippedClips(t)
	for _, clip := range []string{"slash", "combo", "combo-broken"} { // they share slash down's hit (#243)
		f := "animation/" + clip + ".json"
		files[f] = bytes.Replace(files[f], []byte(`"hit_ms": 332`), []byte(`"hit_ms": 340`), 1)
	}
	files["movement/fluidity.json"] = early
	dir := dataFolder(t, files)
	if v := validate(dir); len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, file)+": cancel.slash_open_ms is 335") {
		t.Errorf("problems %q", v.problems)
	}
}

func TestABadVersionClipFails(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		"animation/slash_v2.json": bytes.Replace(shipped(t, "animation/slash.json"), []byte(`"hit_ms": 332`), []byte(`"hit_ms": 9999`), 1),
	})
	v := validate(dir)
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, "animation", "slash_v2.json")+": hit_ms 9999") {
		t.Errorf("problems %q", v.problems)
	}
}

func TestAFolderWithNoDataFails(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{"clips/slash.json": shipped(t, "animation/slash.json")})
	v := validate(dir)
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], "no data files") {
		t.Errorf("problems %q", v.problems)
	}
}

// without gives a shipped JSON file with fields taken out, each by its
// path ("kinds.stone").
func without(t *testing.T, name string, paths ...string) []byte {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(shipped(t, name), &doc); err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		obj := doc
		parts := strings.Split(p, ".")
		for _, part := range parts[:len(parts)-1] {
			obj = obj[part].(map[string]any)
		}
		delete(obj, parts[len(parts)-1])
	}
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Every field a file leaves out is a problem of its own, with the file
// and the field, in one run (#221): design fixed impact.json one field at
// a time before.
func TestEveryFieldLeftOutIsAProblem(t *testing.T) {
	dir := dataFolder(t, map[string][]byte{
		"effects/impact.json": without(t, "effects/impact.json", "lights", "kinds.stone", "kinds.creature", "kinds.crystal",
			"ground_shape.release_line_blocks", "ground_shape.release_hold_ms", "ground_shape.release_fade_ms"),
		"effects/vfx.json": without(t, "effects/vfx.json", "decals", "shake.up_hz"),
	})
	v := validate(dir)
	impactFile, vfxFile := filepath.Join(dir, "effects", "impact.json"), filepath.Join(dir, "effects", "vfx.json")
	want := []string{
		impactFile + `: no "lights"`,
		impactFile + `: kinds: no "stone"`,
		impactFile + `: kinds: no "creature"`,
		impactFile + `: kinds: no "crystal"`,
		impactFile + `: ground_shape: no "release_line_blocks"`,
		impactFile + `: ground_shape: no "release_hold_ms"`,
		impactFile + `: ground_shape: no "release_fade_ms"`,
		vfxFile + `: no "decals"`,
		vfxFile + `: shake: no "up_hz"`,
	}
	if !slices.Equal(v.problems, want) {
		t.Errorf("problems\n%s\nwant\n%s", strings.Join(v.problems, "\n"), strings.Join(want, "\n"))
	}
	var out bytes.Buffer
	v.print(&out)
	if !strings.Contains(out.String(), "FAIL: "+dir+": 9 problems in 2 data files") {
		t.Errorf("printed %q", out.String())
	}
}

// The Season 1 progress file (#322) is checked: a good one passes, and a
// Twist level out of order names the file and the field.
func TestTheProgressFileIsChecked(t *testing.T) {
	good := shipped(t, "progress/progress.json")
	if v := validate(dataFolder(t, map[string][]byte{"progress/progress.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"twist_levels": [3, 5, 7, 9]`), []byte(`"twist_levels": [3, 7, 5, 9]`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the Twist levels are not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"progress/progress.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "progress", "progress.json") + ": twist_levels[3]"
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) {
		t.Errorf("problems %q, want one starting %q", v.problems, want)
	}
}

// The gear file (#323) is checked: gild costs that are not five steps
// name the file and the field.
func TestTheGearFileIsChecked(t *testing.T) {
	good := shipped(t, "gear/gear.json")
	if v := validate(dataFolder(t, map[string][]byte{"gear/gear.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"costs": [1, 3, 9, 27, 81]`), []byte(`"costs": [1, 3, 9, 27, 27]`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the gild costs are not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"gear/gear.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "gear", "gear.json") + ": gild.costs[5]"
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) {
		t.Errorf("problems %q, want one starting %q", v.problems, want)
	}
}

// The Loot & Gear catalogue (#604) is checked, and its zones against the
// folder's own.
func TestTheLootCatalogueIsChecked(t *testing.T) {
	good := shipped(t, "gear/catalogue.json")
	if v := validate(dataFolder(t, map[string][]byte{"gear/catalogue.json": good})); len(v.problems) > 0 || v.checked != 1 || len(v.unchecked) > 0 {
		t.Fatalf("the shipped file: problems %q, checked %d, not checked %q", v.problems, v.checked, v.unchecked)
	}
	for old, says := range map[string]string{
		`"salvage": [1, 2, 3, 5, 8]`: `"salvage": [1, 2, 3, 5, 12]`,
		`"zone": "goblin_crags"`:     `"zone": "goblin_bags"`,
	} {
		bad := bytes.Replace(good, []byte(old), []byte(says), 1)
		if bytes.Equal(bad, good) {
			t.Fatalf("%s is not in the shipped file", old)
		}
		dir := dataFolder(t, map[string][]byte{"gear/catalogue.json": bad})
		v := validate(dir)
		if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, "gear", "catalogue.json")+": ") {
			t.Errorf("%s: problems %q, want one that names the file", says, v.problems)
		}
	}
	zones := bytes.Replace(shipped(t, "world/zones.json"), []byte(`"id": "goblin_crags"`), []byte(`"id": "goblin_hills"`), 1)
	v := validate(dataFolder(t, map[string][]byte{"gear/catalogue.json": good, "world/zones.json": zones}))
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], `"goblin_crags" is not in world/zones.json`) {
		t.Errorf("a folder without the zone: problems %q", v.problems)
	}
}

func TestTheGearGuideMatchesOptionalNoteAndZeroEssenceCosts(t *testing.T) {
	good := shipped(t, "gear/gear.json")
	zeroEssence := bytes.Replace(good,
		[]byte(`"common": {"materials": {"root_fibre": 4}, "essence": 5}`),
		[]byte(`"common": {"materials": {"root_fibre": 4}, "essence": 0}`), 1)
	if bytes.Equal(zeroEssence, good) {
		t.Fatal("the common crafting cost is not in the shipped file")
	}
	for name, file := range map[string][]byte{
		"without the optional note": without(t, "gear/gear.json", "note"),
		"with a zero essence cost":  zeroEssence,
	} {
		if v := validate(dataFolder(t, map[string][]byte{"gear/gear.json": file})); len(v.problems) > 0 || v.checked != 1 {
			t.Errorf("%s: problems %q, checked %d", name, v.problems, v.checked)
		}
	}

	doc := strings.Join(strings.Fields(readGuide(t, "architecture.md")), " ")
	for _, want := range []string{
		"every gameplay field is required, `note` is optional",
		"material counts 1 to 1000000; `essence` may be 0, up to 1000000",
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("the gear data guide does not say %q", want)
		}
	}
}

// The mixes are checked against the weapons of the same folder (#484).
func TestTheMixesAreChecked(t *testing.T) {
	const cloud, arrow = "weapons/mixes/pop_goes_the_cloud.json", "weapons/mixes/golden_arrow.json"
	good, golden, bow := shipped(t, cloud), shipped(t, arrow), shipped(t, "weapons/bow.json")
	if v := validate(dataFolder(t, map[string][]byte{cloud: good, arrow: golden})); len(v.problems) > 0 || v.checked != 2 {
		t.Fatalf("the game's own mixes: %d checked, %q", v.checked, v.problems)
	}
	strong := bytes.Replace(good, []byte(`"more": 0.25`), []byte(`"more": 0.5`), 1)
	other := bytes.ReplaceAll(bow, []byte(`"piercing_arrow"`), []byte(`"big_arrow"`))
	for _, c := range []struct {
		files map[string][]byte
		says  string
	}{
		{map[string][]byte{cloud: strong}, "not the power"},
		{map[string][]byte{arrow: golden, "weapons/bow.json": other}, `no skill "piercing_arrow"`},
	} {
		if v := validate(dataFolder(t, c.files)); len(v.problems) != 1 || !strings.Contains(v.problems[0], c.says) {
			t.Errorf("want %q, got %q", c.says, v.problems)
		}
	}
}

// A weapon's file (#321, #469) is checked: a circle below the size floor of
// skill-shot rule 4 names the file and the field.
func TestTheWeaponsAreChecked(t *testing.T) {
	const name = "weapons/ember_censer.json"
	good := shipped(t, name)
	if v := validate(dataFolder(t, map[string][]byte{name: good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"radius_blocks": 3, "seconds": 5`), []byte(`"radius_blocks": 1, "seconds": 5`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the ring's radius is not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{name: bad, "weapons/spoon.json": good})
	v := validate(dir)
	if len(v.problems) != 2 || !strings.HasPrefix(v.problems[0], filepath.Join(dir, "weapons", "ember_censer.json")+": weapon.skills[1].spot: radius_blocks 1") ||
		!strings.Contains(v.problems[1], "the file is named after its weapon") {
		t.Errorf("problems %q", v.problems)
	}
}

// The weapons' skill levels are held to the folder's progress.json
// (#371): a skill at a level that brings none (7 is a Twist level) is
// named.
func TestTheWeaponsSkillLevelsAreChecked(t *testing.T) {
	bow, tuning := shipped(t, "weapons/bow.json"), shipped(t, "progress/progress.json")
	if v := validate(dataFolder(t, map[string][]byte{"weapons/bow.json": bow, "progress/progress.json": tuning})); len(v.problems) > 0 {
		t.Fatalf("the shipped files: %q", v.problems)
	}
	moved := regexp.MustCompile(`("id": "piercing_arrow",\s*"level": )6`).ReplaceAll(bow, []byte("${1}7"))
	if bytes.Equal(moved, bow) {
		t.Fatal("piercing arrow's level is not in the shipped file")
	}
	v := validate(dataFolder(t, map[string][]byte{"weapons/bow.json": moved, "progress/progress.json": tuning}))
	if len(v.problems) != 1 || !strings.Contains(v.problems[0], "bow.json: bow skills[4] piercing_arrow: level 7 is not one of skill_levels") {
		t.Errorf("problems %q", v.problems)
	}
}

// The dungeons file (#324) is checked: a flood challenge with no time for
// the water names the file and the field.
func TestTheDungeonsFileIsChecked(t *testing.T) {
	good := shipped(t, "dungeons/spring.json")
	if v := validate(dataFolder(t, map[string][]byte{"dungeons/spring.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"flood_seconds": 240`), []byte(`"flood_seconds": 0`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the flood time is not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"dungeons/spring.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "dungeons", "spring.json") + ": "
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) || !strings.Contains(v.problems[0], "flood_seconds") {
		t.Errorf("problems %q, want one starting %q naming flood_seconds", v.problems, want)
	}
}

// The wildlife file (#387) is checked: a rabbit given a perch names the
// file and the field.
func TestTheWildlifeFileIsChecked(t *testing.T) {
	good := shipped(t, "wildlife/wildlife.json")
	if v := validate(dataFolder(t, map[string][]byte{"wildlife/wildlife.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"habitats": ["meadow"]`), []byte(`"habitats": ["perch"]`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the rabbit's habitat is not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"wildlife/wildlife.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "wildlife", "wildlife.json") + ": "
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) || !strings.Contains(v.problems[0], "habitat") {
		t.Errorf("problems %q, want one starting %q naming the habitat", v.problems, want)
	}
}

// The day and night file (#400) is checked: a key out of order names the
// file and the key.
func TestTheDaytimeFileIsChecked(t *testing.T) {
	good := shipped(t, "daytime/daytime.json")
	if v := validate(dataFolder(t, map[string][]byte{"daytime/daytime.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`{"hour": 4.5,`), []byte(`{"hour": 0,`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the key at 4.5 is not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"daytime/daytime.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "daytime", "daytime.json") + ": "
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) || !strings.Contains(v.problems[0], "keys[1]") {
		t.Errorf("problems %q, want one starting %q naming keys[1]", v.problems, want)
	}
}

// The pushes and poise (#639) are checked: a stagger that is too long names
// the file and the field.
func TestTheKnockbackFileIsChecked(t *testing.T) {
	good := shipped(t, "knockback/knockback.json")
	if v := validate(dataFolder(t, map[string][]byte{"knockback/knockback.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"window_s": 2.2`), []byte(`"window_s": 9`), 1)
	dir := dataFolder(t, map[string][]byte{"knockback/knockback.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "knockback", "knockback.json") + ": "
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) || !strings.Contains(v.problems[0], "poise.window_s") {
		t.Errorf("problems %q, want one starting %q naming poise.window_s", v.problems, want)
	}
}

// What makes the Keep alive (#432) is checked against the folder's plan:
// a flock round a tower the plan does not have names the file and the
// field.
func TestTheKeepsAliveFileIsChecked(t *testing.T) {
	plan, good := shipped(t, "keep/keep.json"), shipped(t, "keep/alive.json")
	files := map[string][]byte{"keep/keep.json": plan, "keep/alive.json": good}
	if v := validate(dataFolder(t, files)); len(v.problems) > 0 || v.checked != 2 {
		t.Fatalf("the shipped files: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"tower": "east tower"`), []byte(`"tower": "far tower"`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("the east tower's flock is not in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"keep/keep.json": plan, "keep/alive.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "keep", "alive.json") + ": flocks[1]"
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) {
		t.Errorf("problems %q, want one starting %q", v.problems, want)
	}
}

// The Keep's wards (#443) are checked against the folder's plan and the
// game's dungeons: a creature of a kind no dungeon has names the file and
// the field.
func TestTheKeepsWardsFileIsChecked(t *testing.T) {
	plan, good := shipped(t, "keep/keep.json"), shipped(t, "keep/wards.json")
	files := map[string][]byte{"keep/keep.json": plan, "keep/wards.json": good}
	if v := validate(dataFolder(t, files)); len(v.problems) > 0 || v.checked != 2 {
		t.Fatalf("the shipped files: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"kind": "sproutling"`), []byte(`"kind": "wyrm"`), 1)
	if bytes.Equal(bad, good) {
		t.Fatal("no sproutling in the shipped file")
	}
	dir := dataFolder(t, map[string][]byte{"keep/keep.json": plan, "keep/wards.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "keep", "wards.json") + ": wards[0].creatures[0].kind"
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) {
		t.Errorf("problems %q, want one starting %q", v.problems, want)
	}
}

// The Keep's loot and bounties (#451) are checked against the folder's
// wards and gear: a bounty in a ward the folder's wards do not have names
// the file and the field.
func TestTheKeepsLootAndBountiesAreChecked(t *testing.T) {
	plan, wards := shipped(t, "keep/keep.json"), shipped(t, "keep/wards.json")
	loot, bounties := shipped(t, "keep/loot.json"), shipped(t, "keep/bounties.json")
	files := map[string][]byte{"keep/keep.json": plan, "keep/wards.json": wards, "keep/loot.json": loot, "keep/bounties.json": bounties}
	if v := validate(dataFolder(t, files)); len(v.problems) > 0 || v.checked != 4 {
		t.Fatalf("the shipped files: problems %q, checked %d", v.problems, v.checked)
	}
	renamed := bytes.ReplaceAll(wards, []byte(`"Garden Ward"`), []byte(`"Herb Ward"`))
	files["keep/wards.json"] = renamed
	dir := dataFolder(t, files)
	v := validate(dir)
	want := []string{filepath.Join(dir, "keep", "loot.json") + ": chests[0].ward", filepath.Join(dir, "keep", "bounties.json") + ": bounties[0].goal.ward"}
	for _, w := range want {
		if !slices.ContainsFunc(v.problems, func(p string) bool { return strings.HasPrefix(p, w) }) {
			t.Errorf("problems %q, want one starting %q", v.problems, w)
		}
	}
}

// Pip's jokes are checked: a riddle with no answer names the file and the
// field.
func TestPipsJokesAreChecked(t *testing.T) {
	good := shipped(t, "jokes/pip.json")
	if v := validate(dataFolder(t, map[string][]byte{"jokes/pip.json": good})); len(v.problems) > 0 || v.checked != 1 {
		t.Fatalf("the shipped file: problems %q, checked %d", v.problems, v.checked)
	}
	bad := bytes.Replace(good, []byte(`"answer"`), []byte(`"reply"`), 1)
	dir := dataFolder(t, map[string][]byte{"jokes/pip.json": bad})
	v := validate(dir)
	want := filepath.Join(dir, "jokes", "pip.json") + ": "
	if len(v.problems) != 1 || !strings.HasPrefix(v.problems[0], want) || !strings.Contains(v.problems[0], "reply") {
		t.Errorf("problems %q, want one starting %q naming the field", v.problems, want)
	}
}
