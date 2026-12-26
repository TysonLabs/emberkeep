package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/arenas"
	"github.com/TysonLabs/emberkeep/internal/castmodel"
	"github.com/TysonLabs/emberkeep/internal/challenges"
	"github.com/TysonLabs/emberkeep/internal/codex"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/combos"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/daytime"
	"github.com/TysonLabs/emberkeep/internal/detail"
	"github.com/TysonLabs/emberkeep/internal/duel"
	"github.com/TysonLabs/emberkeep/internal/dungeon"
	"github.com/TysonLabs/emberkeep/internal/echo"
	"github.com/TysonLabs/emberkeep/internal/encounter"
	"github.com/TysonLabs/emberkeep/internal/fitting"
	"github.com/TysonLabs/emberkeep/internal/fluidity"
	gearfile "github.com/TysonLabs/emberkeep/internal/gear"
	"github.com/TysonLabs/emberkeep/internal/heroic"
	"github.com/TysonLabs/emberkeep/internal/homekeep"
	"github.com/TysonLabs/emberkeep/internal/jokebook"
	keepplan "github.com/TysonLabs/emberkeep/internal/keep"
	"github.com/TysonLabs/emberkeep/internal/knockback"
	"github.com/TysonLabs/emberkeep/internal/loot"
	"github.com/TysonLabs/emberkeep/internal/playtest"
	"github.com/TysonLabs/emberkeep/internal/pose"
	"github.com/TysonLabs/emberkeep/internal/progress"
	"github.com/TysonLabs/emberkeep/internal/quest"
	"github.com/TysonLabs/emberkeep/internal/questprop"
	"github.com/TysonLabs/emberkeep/internal/rack"
	"github.com/TysonLabs/emberkeep/internal/strictjson"
	"github.com/TysonLabs/emberkeep/internal/survival"
	"github.com/TysonLabs/emberkeep/internal/wildlife"
	"github.com/TysonLabs/emberkeep/internal/zones/zonefile"
)

// -validate DIR (#221): check every data file in a folder with the game's
// own readers, with no window, as design checks a branch before it is
// pushed and as the design branch's workflow does on a push. The folder is
// laid out as the source's data folder (see package datadir). A part that
// is not in it is skipped and named: the game would use its built-in one.

// runValidate runs -validate DIR, alone, and gives the exit code: 0 when
// every file read is good, 1 on a problem, 2 when used wrong.
func runValidate(dir string, given []string, args int) int {
	for _, g := range given {
		if g != "validate" {
			fmt.Fprintf(os.Stderr, "playground: -validate checks a folder on its own: -%s does not go with it\n", g)
			return 2
		}
	}
	if dir == "" || args > 0 {
		fmt.Fprintln(os.Stderr, "playground: give one folder: -validate DIR")
		return 2
	}
	v := validate(dir)
	v.print(os.Stdout)
	if len(v.problems) > 0 {
		return 1
	}
	return 0
}

// validation is what -validate found.
type validation struct {
	dir       string
	problems  []string // each names its file and the field
	checked   int      // data files read
	skipped   []string // parts not in the folder
	unchecked []string // .json files that are not a data file of the game
	advice    []string // what to look at in the quests' text: no problem
}

// retiredFile placed the arms of the first-person view, which is gone. A
// data folder from before may still hold it: it is ignored, whatever is in it.
const retiredFile = "viewmodel/viewmodel.json"

// validate checks the data folder dir.
func validate(dir string) validation {
	v := validation{dir: dir}
	info, err := os.Stat(dir)
	if err != nil {
		v.problem(err)
		return v
	}
	if !info.IsDir() {
		v.problem(fmt.Errorf("%s is not a folder", dir))
		return v
	}
	read := map[string]bool{} // the files read, by their path in dir
	clips := v.clips(read)
	v.effects(read)
	// The blending file and the Echoes name clips, and the movement values are
	// checked against the blows' times: all wait for good clips.
	for _, name := range []string{pose.BlendingFile, fluidity.File, echo.File} {
		switch {
		case clips != nil:
		case v.has(name):
			// The clips have problems already: the run fails.
			v.problems = append(v.problems, v.path(name)+": not checked until the clips it names are good")
			read[name] = true
		default:
			v.skipped = append(v.skipped, name)
		}
	}
	if clips != nil {
		v.file(read, pose.BlendingFile, func(path string, b []byte) error {
			_, err := pose.ReadBlending(path, b, clips)
			return err
		})
		v.file(read, fluidity.File, func(path string, b []byte) error {
			_, err := fluidity.Read(path, b, clips)
			return err
		})
		v.file(read, echo.File, func(path string, b []byte) error {
			_, err := echo.Read(path, b, clips) // each names its clip
			return err
		})
	}
	v.file(read, jokebook.File, func(path string, b []byte) error {
		_, err := jokebook.Read(path, b)
		return err
	})
	v.file(read, animcheck.File, func(path string, b []byte) error {
		_, err := animcheck.Read(path, b)
		return err
	})
	v.folder(read, "codex", func(files fs.FS) []error {
		pages, _ := fs.Glob(files, "codex/*/*.json") // read with them (#469)
		for _, n := range pages {
			read[n] = true
		}
		_, errs := codex.Load(files, "codex")
		return errs
	})
	v.folder(read, "challenges", func(files fs.FS) []error {
		_, errs := challenges.Load(files, "challenges")
		return errs
	})
	// The weapons' skill levels are checked against the folder's
	// progress.json, or the built-in one when the folder has none (#371).
	tuning := progress.Built()
	v.file(read, progress.File, func(path string, b []byte) error {
		t, err := progress.Read(path, b)
		if err == nil {
			tuning = t
		}
		return err
	})
	// A folder's weapons and mixes are one file each (#469): the mixes are
	// checked against the folder's weapons, and the game's own for the rest.
	weapons := maps.Clone(combat.BuiltWeapons())
	v.folder(read, combat.WeaponsDir, func(files fs.FS) []error {
		got, errs := combat.ReadWeapons(files)
		maps.Copy(weapons, got)
		for f := range progress.Types {
			if w := got[f]; w != nil {
				if err := combat.CheckLevels(map[progress.Type]*combat.Weapon{f: w}, tuning); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", combat.WeaponFile(f), err))
				}
			}
		}
		if err := combat.CheckIDs(weapons); err != nil {
			errs = append(errs, err)
		}
		return errs
	})
	v.folder(read, combat.MixesDir, func(files fs.FS) []error {
		_, errs := combat.ReadMixes(files, weapons) // #484
		return errs
	})
	var gearTuning *gearfile.Tuning
	v.file(read, gearfile.File, func(path string, b []byte) error {
		var err error
		gearTuning, err = gearfile.Read(path, b)
		return err
	})
	v.file(read, gearfile.KeepsakesFile, func(path string, b []byte) error {
		_, err := gearfile.ReadKeepsakes(path, b)
		return err
	})
	v.file(read, loot.File, v.catalogue) // the Loot & Gear catalogue (#604)
	var tier *dungeon.Tier
	v.file(read, dungeon.File, func(path string, b []byte) error {
		var err error
		tier, err = dungeon.Read(path, b)
		return err
	})
	v.file(read, wildlife.File, func(path string, b []byte) error {
		_, err := wildlife.Read(path, b)
		return err
	})
	v.file(read, duel.File, func(path string, b []byte) error {
		_, err := duel.Read(path, b)
		return err
	})
	v.file(read, knockback.File, func(path string, b []byte) error {
		_, err := knockback.Read(path, b)
		return err
	})
	v.file(read, rack.File, func(path string, b []byte) error { // the Starter Weapon Rack (#609)
		_, err := rack.Read(path, b)
		return err
	})
	v.file(read, daytime.File, func(path string, b []byte) error {
		_, err := daytime.Read(path, b)
		return err
	})
	var plan *keepplan.Plan
	var wards *keepplan.Wards
	v.file(read, keepplan.File, func(path string, b []byte) error {
		var err error
		plan, err = keepplan.Read(path, b)
		return err
	})
	v.file(read, keepplan.AliveFile, func(path string, b []byte) error {
		// What dresses the Keep is checked against the folder's plan, or
		// the game's when the folder has none.
		p := plan
		if p == nil {
			var err error
			if p, err = keepplan.Shipped(); err != nil {
				return err
			}
		}
		_, err := keepplan.ReadAlive(path, b, p)
		return err
	})
	v.file(read, keepplan.WardsFile, func(path string, b []byte) error {
		// The wards are checked against the folder's plan and dungeons, or
		// the game's when the folder has none (#443).
		p := plan
		if p == nil {
			var err error
			if p, err = keepplan.Shipped(); err != nil {
				return err
			}
		}
		t := tier
		if t == nil {
			t = dungeon.Built()
		}
		var err error
		wards, err = keepplan.ReadWards(path, b, p, t)
		return err
	})
	// The Keep's loot and bounties (#451) are checked against the
	// folder's wards and gear, or the game's when the folder has none.
	lootWith := func() (*keepplan.Wards, *gearfile.Tuning, error) {
		w, g := wards, gearTuning
		if g == nil {
			g = gearfile.Built()
		}
		if w == nil {
			var err error
			if w, err = keepplan.ShippedWards(); err != nil {
				return nil, nil, err
			}
		}
		return w, g, nil
	}
	v.file(read, keepplan.LootFile, func(path string, b []byte) error {
		w, g, err := lootWith()
		p := plan // its keys: the folder's plan, or the game's
		if err == nil && p == nil {
			p, err = keepplan.Shipped()
		}
		if err == nil {
			_, err = keepplan.ReadLoot(path, b, w, g, p)
		}
		return err
	})
	v.file(read, keepplan.BountiesFile, func(path string, b []byte) error {
		w, g, err := lootWith()
		if err == nil {
			_, err = keepplan.ReadBounties(path, b, w, g)
		}
		return err
	})
	// The pieces of the world's fine detail (#459, docs/detail.md).
	v.folder(read, detail.PiecesDir, func(files fs.FS) []error {
		_, errs := detail.LoadPieces(files, detail.PiecesDir)
		return errs
	})
	// What players place of them (docs/fine-building.md). A piece is the
	// folder's, or the game's when the folder has none of that name.
	v.file(read, fitting.File, func(_ string, b []byte) error {
		_, err := fitting.Read(b, func(piece string) ([]byte, error) {
			name := detail.PiecesDir + "/" + piece + ".json"
			if v.has(name) {
				return os.ReadFile(v.path(name))
			}
			return data.Pieces.ReadFile(name)
		})
		if err != nil {
			err = fmt.Errorf("%s: %w", v.dir, err)
		}
		return err
	})
	// The quests and their cast (validatequests.go).
	v.folder(read, quest.Dir, func(files fs.FS) []error {
		scenes, _ := fs.Glob(files, quest.Dir+"/"+quest.ScenesDir+"/*.json") // read with them (#462)
		for _, n := range scenes {
			read[n] = true
		}
		return v.quests(files, tier)
	})
	v.file(read, zonefile.Name, func(path string, b []byte) error { return v.zones(path, b, tier) }) // the leveling zones (#549)
	v.file(read, encounter.Name, v.encounters)                                                       // their encounter pockets (#567)
	v.file(read, survival.File, func(path string, b []byte) error {                                  // potions, orbs and rest (#670)
		_, err := survival.Read(path, b)
		return err
	})
	v.file(read, heroic.File, func(path string, b []byte) error { // the Heroic challenges (#635)
		_, err := heroic.Read(path, b)
		return err
	})
	v.file(read, combos.File, func(path string, b []byte) error { // the bosses' combos (#635)
		_, err := combos.Read(path, b)
		return err
	})
	v.file(read, arenas.File, func(path string, b []byte) error { // the arenas of bosses (#670)
		_, err := arenas.Read(path, b)
		return err
	})
	v.file(read, homekeep.File, func(path string, b []byte) error { return v.homeKeep(path, b, tier) })
	v.folder(read, playtest.Dir, func(files fs.FS) []error { // the playtest scenes (#624)
		if _, err := playtest.Load(files); err != nil {
			return []error{err}
		}
		return nil
	})
	v.folder(read, questprop.Dir, v.questProps) // how their things look (#467)
	// The bodies and movement of the cast (#463, docs/cast.md): all or none.
	v.folder(read, castmodel.Dir, func(files fs.FS) []error {
		for _, sub := range []string{"figures", "clips"} {
			names, _ := fs.Glob(files, castmodel.Dir+"/"+sub+"/*.json")
			for _, n := range names {
				read[n] = true
			}
		}
		if _, err := castmodel.Read(files); err != nil {
			return []error{err}
		}
		return nil
	})
	v.audio(read)  // the sound files (docs/audio.md)
	v.speech(read) // the spoken lines (docs/speech.md)
	v.clipEffects()
	v.checked = len(read)
	read[retiredFile] = true // not listed as a file in the wrong place
	v.unchecked = v.others(read)
	if v.checked == 0 && len(v.problems) == 0 && !v.has(retiredFile) {
		v.problems = append(v.problems, fmt.Sprintf("%s: no data files: a data folder is laid out as the source's data folder (animation/, effects/, blending/, movement/, checks/, codex/, challenges/, progress/, weapons/, gear/, dungeons/, wildlife/, daytime/, knockback/, duel/, keep/, pieces/, fittings/, quests/, castmodel/, questprops/, audio/, echoes/, jokes/, playtest/, world/)", dir))
	}
	return v
}

// problem adds an error: a line of its own for each field a file leaves
// out, each with the file's name (strictjson.Lines).
func (v *validation) problem(err error) { v.problems = append(v.problems, strictjson.Lines(err)...) }

// path gives a file's path in the folder, for messages.
func (v *validation) path(name string) string {
	return filepath.Join(v.dir, filepath.FromSlash(name))
}

// has says whether the folder has a file or folder.
func (v *validation) has(name string) bool {
	_, err := os.Stat(v.path(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		v.problem(err)
	}
	return err == nil
}

// file reads one data file with its reader, or skips it.
func (v *validation) file(read map[string]bool, name string, reader func(path string, b []byte) error) {
	b, err := os.ReadFile(v.path(name))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		v.skipped = append(v.skipped, name)
		return
	case err == nil:
		err = reader(v.path(name), b)
	}
	read[name] = true
	if err != nil {
		v.problem(err)
	}
}

// folder reads a folder of data files, each on its own, or skips it.
func (v *validation) folder(read map[string]bool, name string, reader func(fs.FS) []error) {
	names, err := filepath.Glob(filepath.Join(v.path(name), "*.json"))
	if err != nil || len(names) == 0 {
		v.skipped = append(v.skipped, name+"/")
		return
	}
	for _, n := range names {
		read[name+"/"+filepath.Base(n)] = true
	}
	for _, err := range reader(os.DirFS(v.dir)) {
		// The reader names the file by its path in the folder, with "/".
		file, rest, _ := strings.Cut(err.Error(), ": ")
		v.problems = append(v.problems, v.path(file)+": "+rest)
	}
}

// clips reads the animation folder: every clip file and version on its
// own, then the folder as the game and the playground read it, and the
// creatures' clips. It gives the clips the blending file may name: the
// folder's, or the built-in ones when it has none; nil when they have
// problems.
func (v *validation) clips(read map[string]bool) map[string]*pose.Action {
	dir := v.path("animation")
	if !v.has("animation") {
		v.skipped = append(v.skipped, "animation/")
		clips, err := pose.BuiltInClips()
		if err != nil {
			v.problem(err)
		}
		return clips
	}
	names, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		v.problem(err)
		return nil
	}
	good := true
	versions := map[string]*pose.Action{}
	for _, n := range names {
		read["animation/"+filepath.Base(n)] = true
		b, err := os.ReadFile(n)
		// The clip readers take a path with "/": they check the file's
		// name against its action (path.Base), on Windows too. The
		// message gives the path as the system writes it.
		slash := filepath.ToSlash(n)
		if err == nil {
			if clip, ok := pose.IsVersion(filepath.Base(n), b); ok {
				var a *pose.Action
				if a, err = pose.ReadVersion(slash, clip, b); err == nil {
					versions[strings.TrimSuffix(filepath.Base(n), ".json")] = a
				}
			} else {
				_, err = pose.ReadClip(slash, b)
			}
		}
		if err != nil && strings.HasPrefix(err.Error(), slash) {
			err = errors.New(n + strings.TrimPrefix(err.Error(), slash))
		}
		if err != nil {
			v.problem(err)
			good = false
		}
	}
	var clips map[string]*pose.Action
	if good {
		// What only the whole folder shows: a clip file for every
		// built-in clip, each the shape the game plays, and the versions
		// beside them. A folder of versions alone plays the built-in clips.
		has, err := pose.HasClipFiles(os.DirFS(dir))
		switch {
		case err != nil:
		case has:
			clips, err = pose.LoadClips(os.DirFS(dir))
		default:
			clips, err = pose.BuiltInClips()
		}
		if err == nil {
			err = pose.CheckVersionsForClips(versions, clips)
		}
		if err != nil {
			v.problem(fmt.Errorf("%s: %w", dir, err))
			clips = nil
		}
	}
	// The creatures' clips, each in a folder named after its creature.
	entries, err := os.ReadDir(dir)
	if err != nil {
		v.problem(err)
		return clips
	}
	beasts := false
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		beasts = true
		files, _ := filepath.Glob(filepath.Join(dir, e.Name(), "*.json"))
		for _, f := range files {
			read["animation/"+e.Name()+"/"+filepath.Base(f)] = true
		}
	}
	if !beasts {
		v.skipped = append(v.skipped, "animation/<creature>/")
		return clips
	}
	if _, err := creature.ReadClips(os.DirFS(dir), dir); err != nil {
		v.problem(err)
	}
	return clips
}

// effects reads every effect file in the folder.
func (v *validation) effects(read map[string]bool) {
	if !v.has("effects") {
		v.skipped = append(v.skipped, "effects/")
		return
	}
	for _, f := range impact.Files {
		v.file(read, "effects/"+f.Name, func(path string, b []byte) error {
			_, err := f.Read(path, b)
			return err
		})
	}
}

// others gives the .json files in the folder that are not data files the
// game reads, so a file in the wrong place is seen.
func (v *validation) others(read map[string]bool) []string {
	var out []string
	filepath.WalkDir(v.dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && p != v.dir && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(v.dir, p)
		if err == nil && !d.IsDir() && filepath.Ext(p) == ".json" && !read[filepath.ToSlash(rel)] {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// print writes what was found: each problem, what was skipped and not
// checked, and a last line that says OK or how many problems.
func (v validation) print(w io.Writer) {
	for _, p := range v.problems {
		fmt.Fprintln(w, "problem:", p)
	}
	for _, a := range v.advice {
		fmt.Fprintln(w, "look at:", a)
	}
	if len(v.unchecked) > 0 {
		fmt.Fprintf(w, "not checked (not a data file of the game): %s\n", strings.Join(v.unchecked, ", "))
	}
	skipped := ""
	if len(v.skipped) > 0 {
		skipped = "; skipped, not in the folder (the game uses its built-in ones): " + strings.Join(v.skipped, ", ")
	}
	if len(v.problems) > 0 {
		fmt.Fprintf(w, "FAIL: %s: %d problems in %d data files%s\n", v.dir, len(v.problems), v.checked, skipped)
		return
	}
	fmt.Fprintf(w, "OK: %s: %d data files checked%s\n", v.dir, v.checked, skipped)
}
