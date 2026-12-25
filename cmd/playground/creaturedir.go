package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/TysonLabs/emberkeep/cmd/internal/figure"
	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
	"github.com/TysonLabs/emberkeep/internal/pose"
)

// A creature can be shown from a folder of its own, before it is in the
// game (issue #556): -creature-dir DIR reads creature.json and the .vox
// parts in DIR with the game's own reader, and its clips from DIR's
// animation folder. Nothing is built in and nothing else is changed. This
// file also finds a clip by the name -anim gives, for these creatures and
// the built-in ones. See "A creature from a folder" in docs/playground.md.

// external is the creature -creature-dir names.
type external struct {
	dir   string // its folder
	clips string // the folder its clips are read from, or "" for none
	data  string // the -data folder, or ""
	kind  *creature.Kind
	watch watcher
}

// outside is the creature -creature-dir names, or nil. It comes last in
// the list of models: its name may be a built-in creature's.
var outside *external

// clipFolder is where a creature's folder keeps its clips.
const clipFolder = "animation"

// openExternal reads a creature's folder. data is the -data folder, or "".
func openExternal(dir, data string) (*external, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("-creature-dir %s: %w", dir, err)
	}
	if err := isFolder(abs); err != nil {
		return nil, fmt.Errorf("-creature-dir %s: %w", dir, err)
	}
	e := &external{dir: abs, data: data}
	if data != "" {
		if err := isFolder(data); err != nil {
			return nil, fmt.Errorf("-data %s: %w", data, err)
		}
	}
	e.watch.loaded = e.stamp()
	return e, e.read()
}

// isFolder says what is wrong with a path that has to be a folder.
func isFolder(path string) error {
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return errors.New("there is no such folder")
	case err != nil:
		return err
	case !info.IsDir():
		return errors.New("it is a file, not a folder")
	}
	return nil
}

// clipsFrom gives the folder the creature's clips are in: the -data
// folder's animation/<its folder's name> when that is there, whole, as
// -data's clips take the place of a built-in creature's; else the
// animation folder beside its creature.json; else "".
func (e *external) clipsFrom() (string, error) {
	try := []string{filepath.Join(e.dir, clipFolder)}
	if e.data != "" {
		try = slices.Insert(try, 0, filepath.Join(e.data, "animation", filepath.Base(e.dir)))
	}
	for _, dir := range try {
		// Only an absent entry permits fallback. A dangling link is a
		// broken clip folder, which isFolder reports by following it.
		if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err := isFolder(dir); err != nil {
			return "", fmt.Errorf("%s: %w", dir, err)
		}
		return dir, nil
	}
	return "", nil
}

// read reads the creature again from its files. A mistake in them leaves
// the last good one.
func (e *external) read() error {
	from, err := e.clipsFrom()
	if err != nil {
		return err
	}
	var clips fs.FS
	if from != "" {
		clips = os.DirFS(from)
	}
	k, err := creature.ReadKind(os.DirFS(e.dir), filepath.ToSlash(e.dir), clips, filepath.ToSlash(from))
	if err != nil {
		return err
	}
	use, err := e.effects(k, from)
	if err != nil {
		return err
	}
	use()
	e.kind, e.clips = k, from
	return nil
}

// abilitiesFile is where a -data folder keeps the effects a clip's events
// name.
const abilitiesFile = "effects/abilities.json"

// effects reads the effects that the clips' events name (#557): those of
// the -data folder's abilities.json when it has one, else the built-in
// ones. use puts them in use. An event that names an effect there is not
// is refused, as it would show nothing, and so is a cue with no look.
func (e *external) effects(k *creature.Kind, from string) (use func(), err error) {
	f, err := impact.BuiltInAbilities()
	if err != nil {
		return nil, err
	}
	use = func() {}
	if e.data != "" {
		path := filepath.Join(e.data, filepath.FromSlash(abilitiesFile))
		// A link to nothing is a mistake, not a file left out.
		if _, err := os.Lstat(path); err == nil {
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			if f, err = impact.ReadAbilities(path, b); err != nil {
				return nil, err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		use = func() { impact.UseAbilities(f) }
	}
	names, err := impact.ClipEffectsOf(f, data.Effects.ReadFile)
	if err != nil {
		return nil, err
	}
	for _, clip := range slices.Sorted(maps.Keys(k.Clips)) {
		for _, m := range k.Clips[clip].Marks {
			what, name, have := "effect", m.VFX, names.VFX
			if m.Cue != "" {
				what, name, have = "look for the cue", m.Cue, names.Cues
			}
			if !slices.Contains(have, name) {
				return nil, fmt.Errorf("%s: the event at %d ms: there is no %s %q: %s", filepath.Join(from, clip+".json"), int(math.Round(m.At*1000)), what, name, strings.Join(have, ", "))
			}
		}
	}
	return use, nil
}

// stamp sums up the creature's files as the reader opens them: through a
// link to the file it names, so a save behind a link shows too.
func (e *external) stamp() string {
	h := sha256.New()
	add := func(dir, ending string) {
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ending) {
				continue
			}
			if info, err := os.Stat(filepath.Join(dir, f.Name())); err == nil {
				fmt.Fprintf(h, "%s\x00%d\x00%d\n", f.Name(), info.Size(), info.ModTime().UnixNano())
			} else {
				fmt.Fprintf(h, "%s: %v\n", f.Name(), err)
			}
		}
	}
	add(e.dir, creature.File)
	add(e.dir, ".vox")
	if e.data != "" {
		add(filepath.Join(e.data, "effects"), filepath.Base(abilitiesFile))
	}
	if from, err := e.clipsFrom(); err != nil {
		fmt.Fprintf(h, "clips error %v", err)
	} else if from != "" {
		fmt.Fprintf(h, "clips\x00%s\n", from)
		add(from, ".json")
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// look reads the creature again when its files have changed and settled,
// and puts it in the window. A mistake in them is shown at the top left,
// and the last good creature stays.
func (e *external) look(v *viewer) {
	if !e.watch.settled(e.stamp()) {
		return
	}
	was := e.kind
	if err := e.read(); err != nil {
		v.dataTrouble = "creature not read, still showing the last good one: " + err.Error()
		return
	}
	if v.posed.on && v.posed.kind == was {
		v.posed.on, v.paused = false, v.posed.paused
	}
	v.dataTrouble = ""
	v.load()
}

// addExternal puts the creature of -creature-dir after the other models.
// The window must be open.
func addExternal(models []figure.Model) ([]figure.Model, error) {
	if outside == nil {
		return models, nil
	}
	m, err := figure.LoadCreature(outside.kind)
	if err != nil {
		return models, fmt.Errorf("-creature-dir: %w", err)
	}
	return append(models, m), nil
}

// pickModel finds the model asked for, as pick does, or the creature of
// -creature-dir: it is always the last.
func pickModel(asked string, names []string) (int, error) {
	if outside != nil {
		if last := len(names) - 1; last >= 0 && names[last] == outside.kind.Name {
			return last, nil
		}
		return 0, fmt.Errorf("the creature in %s could not be drawn", outside.dir)
	}
	return pick(asked, names)
}

// isExternal says whether a kind is the creature of -creature-dir.
func isExternal(k *creature.Kind) bool { return outside != nil && k != nil && k == outside.kind }

// turntable is the name -anim gives a creature turned once round.
const turntable = "turntable"

// spinning turns the creature in the window (-anim turntable).
var spinning bool

// attackOf gives the clip a creature's attack plays. A built-in creature
// has its attack's. One from a folder has no attack in the game's rules
// yet: its attack is its clip called "attack", or else the one clip it
// has that hits. With none it gives nil, and with several an error that
// names them.
func attackOf(k *creature.Kind) (*creature.Clip, error) {
	if k.AttackClip != nil || !isExternal(k) {
		return k.AttackClip, nil
	}
	if c := k.Clips["attack"]; c != nil {
		return c, nil
	}
	var hits []string
	for name, c := range k.Clips {
		if c.Area != nil {
			hits = append(hits, name)
		}
	}
	sort.Strings(hits)
	switch len(hits) {
	case 0:
		return nil, nil
	case 1:
		return k.Clips[hits[0]], nil
	}
	return nil, fmt.Errorf("%s has %d clips that hit and none is called attack: ask for one of %s", k.Name, len(hits), strings.Join(hits, ", "))
}

// clipOf gives the clip a creature's movement plays: its attack's, one of
// its clips, or nil for a movement of its gait alone. A creature from a
// folder may have a clip of its own for a movement of the gait, such as
// walk: then that plays.
func clipOf(k *creature.Kind, movement string) *creature.Clip {
	if m, ok := creature.Motions[movement]; ok {
		if m.Attack {
			c, _ := attackOf(k)
			return c
		}
		if !isExternal(k) {
			return nil
		}
	}
	return k.Clips[movement]
}

// gaitUnder gives the movement under a clip, or the gait's own movement
// when there is no clip: a clip is laid over a creature that stands.
func gaitUnder(c *creature.Clip, movement string) creature.Motion {
	if m := creature.Motions[movement]; c == nil || m.Attack {
		return m
	}
	return creature.Motion{}
}

// animNames lists every name -anim takes for a creature, or for a
// character when k is nil: the movements, the attack when it has one, its
// clips by their files' names, and the turntable.
func animNames(k *creature.Kind) []string {
	if k == nil {
		return pose.MotionNames()
	}
	var out []string
	for _, name := range creature.MotionNames() {
		if creature.Motions[name].Attack {
			if c, err := attackOf(k); c == nil || err != nil {
				continue
			}
		}
		out = append(out, name)
	}
	var clips []string
	for name := range k.Clips {
		if !slices.Contains(out, name) {
			clips = append(clips, name)
		}
	}
	sort.Strings(clips)
	return append(append(out, clips...), turntable)
}

// resolveAnim gives the movement, as beastMotions lists it, that a name
// asks for: a clip by its file's name, a movement, attack, or turntable.
// It guesses nothing: a name that is none of them is an error that lists
// what there is.
func resolveAnim(k *creature.Kind, who, name string) (string, error) {
	names := animNames(k)
	if k == nil {
		if slices.Contains(names, name) {
			return name, nil
		}
		return "", fmt.Errorf("%s has no movement called %q; the movements are %s", who, name, strings.Join(names, ", "))
	}
	if name == "attack" {
		if _, err := attackOf(k); err != nil {
			return "", err
		}
	}
	if !slices.Contains(names, name) {
		return "", fmt.Errorf("%s has no clip or movement called %q; it has %s", who, name, strings.Join(names, ", "))
	}
	if c, _ := attackOf(k); c != nil && k.Clips[name] == c {
		return "attack", nil // the attack is listed by that name, not its clip's
	}
	return name, nil
}

// printAnims prints the names -anim takes, one a line.
func printAnims(w io.Writer, k *creature.Kind) {
	for _, name := range animNames(k) {
		fmt.Fprintln(w, name)
	}
}

// heldMoment puts a creature in a movement at the moment that shows it
// best in one picture: a clip that hits at its hit, another clip half way
// through.
func heldMoment(k *creature.Kind, movement string) *creature.Animator {
	a := &creature.Animator{Kind: k}
	c := clipOf(k, movement)
	switch c {
	case nil:
		a.Strike(creature.Motions[movement])
		return a
	case k.AttackClip:
		a.Strike(creature.Motions["attack"])
		return a
	}
	at := c.Length() / 2
	if c.Area != nil {
		at = c.Hit
	}
	a.Show(gaitUnder(c, movement), c, at)
	return a
}
