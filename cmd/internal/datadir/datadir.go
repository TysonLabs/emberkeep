// Package datadir reads the game's data files from a folder on disk, in
// place of the ones built into the program, and reads them again when they
// change. It is for design: the game's -data flag and the playground's use
// it, so a clip or an effect setting can be tried without building the
// game again. Players never use it.
//
// The folder is laid out as the data folder of the source:
//
//	DIR/animation/*.json   one clip file for each action (all of them)
//	DIR/animation/<creature>/*.json   a creature's clips (all of them), in a
//	                       folder named after its folder in models/creatures
//	DIR/effects/*.json     the effect settings: each file impact.Files
//	                       names (impact.json, vfx.json, and those later
//	                       lanes add)
//	DIR/viewmodel/viewmodel.json  where the first-person arms are placed
//	DIR/blending/blending.json    the layer masks and crossfade times
//	DIR/checks/checks.json        the playground's check limits (#220;
//	                              ignored by the game)
//
// A part that is not in the folder comes from the program; so do the clips
// of a creature with no folder of its own. Nothing is put
// in use until every part read is good, so a mistake never leaves the game
// half changed: it keeps what it had and reports the mistake.
//
// It is not safe for concurrent use. The game calls it from its main loop,
// which is also where the server inside the game runs.
package datadir

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/TysonLabs/emberkeep/cmd/internal/animcheck"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/cmd/internal/viewmodel"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// Every is how often, in seconds, the folder is looked at.
const Every = 0.3

// The parts of the folder.
const (
	animationDir = "animation"
	effectsDir   = "effects"
	viewFile     = "viewmodel/viewmodel.json"
	blendFile    = pose.BlendingFile
)

// dataFiles are the game's data files read one by one, besides the clips'
// folder: every effect file, the first-person placement and blending.
// The playground adds its checks file in files.
var dataFiles = func() []string {
	var out []string
	for _, f := range impact.Files {
		out = append(out, effectsDir+"/"+f.Name)
	}
	return append(out, viewFile, blendFile)
}()

// Dir is a data folder in use.
type Dir struct {
	path       string
	withChecks bool    // read the playground-only checks file too
	loaded     string  // the stamp of what is in use
	last       string  // the stamp at the last look
	looked     float64 // seconds since the last look
}

// Open reads a data folder and puts it in use. A folder that is not there,
// or a file in it with a mistake, is an error, and nothing is put in use.
func Open(path string) (*Dir, error) {
	return open(path, false)
}

// OpenPlayground reads a data folder for the playground, including its
// checks/checks.json settings. Open deliberately leaves that file alone:
// the game uses Open and the checks are not game data.
func OpenPlayground(path string) (*Dir, error) {
	return open(path, true)
}

func open(path string, withChecks bool) (*Dir, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", path)
	}
	d := &Dir{path: path, withChecks: withChecks}
	d.last = d.stamp()
	if err := d.load(); err != nil {
		return nil, err
	}
	d.loaded = d.last
	return d, nil
}

// Path gives the folder.
func (d *Dir) Path() string { return d.path }

// Poll lets dt seconds go by, and reads the folder again when its files
// have changed and then stayed the same from one look to the next: an
// editor writes a file a piece at a time. It says whether it read the
// folder, and any mistake found. After a mistake what was in use stays in
// use, and the same files are not read again until they change.
func (d *Dir) Poll(dt float64) (read bool, err error) {
	if d.looked += dt; d.looked < Every {
		return false, nil
	}
	d.looked = 0
	now := d.stamp()
	still := now == d.last
	d.last = now
	if !still || now == d.loaded {
		return false, nil
	}
	d.loaded = now
	return true, d.load()
}

// load reads every part and, when all are good, puts them in use.
func (d *Dir) load() error {
	clips, err := d.clips()
	if err != nil {
		return err
	}
	beasts, err := d.creatureClips()
	if err != nil {
		return err
	}
	effects, err := d.effects()
	if err != nil {
		return err
	}
	view, err := d.viewmodel()
	if err != nil {
		return err
	}
	blend, err := d.blending(clips)
	if err != nil {
		return err
	}
	var checks animcheck.Settings
	if d.withChecks {
		checks, err = d.checks()
		if err != nil {
			return err
		}
	}
	pose.UseClips(clips)
	pose.UseBlending(blend)
	creature.UseClips(beasts)
	for _, use := range effects {
		use()
	}
	viewmodel.Use(view)
	if d.withChecks {
		animcheck.Use(checks)
	}
	return nil
}

func (d *Dir) files() []string {
	if d.withChecks {
		return append(slices.Clone(dataFiles), animcheck.File)
	}
	return dataFiles
}

// checks reads the playground's check limits, or the built-in ones when
// the folder has none.
func (d *Dir) checks() (animcheck.Settings, error) {
	path := filepath.Join(d.path, filepath.FromSlash(animcheck.File))
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return animcheck.BuiltIn()
	}
	if err != nil {
		return animcheck.Settings{}, err
	}
	return animcheck.Read(path, b)
}

func (d *Dir) viewmodel() (viewmodel.Settings, error) {
	path := filepath.Join(d.path, filepath.FromSlash(viewFile))
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return viewmodel.BuiltIn()
	}
	if err != nil {
		return viewmodel.Settings{}, err
	}
	return viewmodel.Read(path, b)
}

// blending reads the blending file, against the clips being put in use: a
// mask or a crossfade may name only those.
func (d *Dir) blending(clips map[string]*pose.Action) (*pose.Blending, error) {
	path := filepath.Join(d.path, filepath.FromSlash(blendFile))
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return pose.BuiltInBlendingFor(clips)
	}
	if err != nil {
		return nil, err
	}
	return pose.ReadBlending(path, b, clips)
}

func (d *Dir) clips() (map[string]*pose.Action, error) {
	dir := filepath.Join(d.path, animationDir)
	if info, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return pose.BuiltInClips()
	} else if err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", dir)
	}
	clips, err := pose.LoadClips(os.DirFS(dir))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", dir, err)
	}
	return clips, nil
}

// creatureClips reads the creatures' clips: from a folder for each in the
// animation folder, or the built-in ones.
func (d *Dir) creatureClips() (creature.Clips, error) {
	dir := filepath.Join(d.path, animationDir)
	if info, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return creature.ReadClips(nil, "")
	} else if err != nil {
		return nil, err
	} else if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a folder", dir)
	}
	return creature.ReadClips(os.DirFS(dir), dir)
}

// effects reads every effect file: from the folder, or the built-in one
// when the folder has none, so a folder made before a file was added
// still plays. It gives what puts each in use.
func (d *Dir) effects() ([]func(), error) {
	var uses []func()
	for _, f := range impact.Files {
		path := filepath.Join(d.path, effectsDir, f.Name)
		b, err := os.ReadFile(path)
		var use func()
		switch {
		case errors.Is(err, fs.ErrNotExist):
			use, err = f.BuiltIn()
		case err == nil:
			use, err = f.Read(path, b)
		}
		if err != nil {
			return nil, err
		}
		uses = append(uses, use)
	}
	return uses, nil
}

// stamp sums up the files of every part that is read: the name, size and
// time of each.
// Two stamps differ when a file was added, taken away or written.
func (d *Dir) stamp() string {
	var lines []string
	parts := []string{animationDir}
	files := d.files()
	for _, f := range files {
		parts = append(parts, filepath.Dir(f))
	}
	// Each creature's clips' folder, and any other folder there: one that
	// is named for no creature is a mistake the read reports.
	if dirs, err := os.ReadDir(filepath.Join(d.path, animationDir)); err == nil {
		for _, f := range dirs {
			if f.Name()[0] == '.' {
				continue
			}
			info, err := os.Stat(filepath.Join(d.path, animationDir, f.Name()))
			if err == nil && info.IsDir() {
				parts = append(parts, animationDir+"/"+f.Name())
				// Keep even an empty folder in the stamp. ReadClips gives an
				// empty known folder a missing-attack error, and an unknown
				// folder its own error.
				lines = append(lines, animationDir+"/"+f.Name()+"\x00folder")
			}
		}
	}
	for _, part := range parts {
		entries, err := os.ReadDir(filepath.Join(d.path, part))
		if err != nil {
			lines = append(lines, part+"\x00none")
			continue
		}
		for _, f := range entries {
			// Only the files the folder is read for: a folder of other
			// files (notes, an editor's copies) costs nothing to watch.
			clips := part == animationDir || filepath.Dir(part) == animationDir
			if filepath.Ext(f.Name()) != ".json" || (!clips && !slices.Contains(files, part+"/"+f.Name())) {
				continue
			}
			// Reading a data file follows a symbolic link, so the stamp must
			// follow it too or a save to its target would go unnoticed.
			info, err := os.Stat(filepath.Join(d.path, part, f.Name()))
			if err != nil {
				continue
			}
			lines = append(lines, fmt.Sprintf("%s/%s\x00%d\x00%d", part, f.Name(), info.Size(), info.ModTime().UnixNano()))
		}
	}
	sort.Strings(lines)
	h := sha256.New()
	for _, l := range lines {
		h.Write([]byte(l))
		h.Write([]byte{'\n'})
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
