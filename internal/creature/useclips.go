package creature

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
)

// Clips are clips read for the creatures, to put in use together: each
// kind's clips by their names.
type Clips map[*Kind]map[string]*Clip

// ReadClips reads the built-in creatures' clips from a folder laid out as
// data/animation is: a folder for each creature, named after its folder
// in models/creatures, read whole. A creature with no folder there has
// the clips built into the program; so has every creature when fsys is
// nil. where names the folder in messages. Nothing is put in use: a
// mistake in any clip, or an attack its clip cannot give, is an error,
// and UseClips puts what is read in use.
func ReadClips(fsys fs.FS, where string) (Clips, error) {
	builtIn, err := fs.Sub(data.Animation, "animation")
	if err != nil {
		return nil, err
	}
	out := Clips{}
	have := map[string]bool{}
	for _, k := range Kinds {
		have[k.Folder] = true
		from, at := builtIn, path.Join("data/animation", k.Folder)
		if fsys != nil {
			if info, err := fs.Stat(fsys, k.Folder); err == nil {
				if !info.IsDir() {
					return nil, fmt.Errorf("%s is not a folder", path.Join(where, k.Folder))
				}
				from, at = fsys, path.Join(where, k.Folder)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
		sub, err := fs.Sub(from, k.Folder)
		if err != nil {
			return nil, err
		}
		clips, err := k.readClipFiles(sub, at)
		if err != nil {
			return nil, err
		}
		out[k] = clips
	}
	if fsys != nil {
		dirs, err := fs.ReadDir(fsys, ".")
		if err != nil {
			return nil, fmt.Errorf("%s: %w", where, err)
		}
		for _, d := range dirs {
			if strings.HasPrefix(d.Name(), ".") || have[d.Name()] {
				continue
			}
			info, err := fs.Stat(fsys, d.Name())
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path.Join(where, d.Name()), err)
			}
			if info.IsDir() {
				return nil, fmt.Errorf("%s: there is no creature called %s: a creature's clips are in a folder named after its folder in models/creatures", path.Join(where, d.Name()), d.Name())
			}
		}
	}
	for _, ac := range slices.Concat(attackClips, specialClips, wildClips, trickClips) {
		k := named(ac.folder)
		c := out[k][ac.clip]
		if c == nil {
			return nil, fmt.Errorf("%s: no clip %s.json for the attack %q", path.Join(where, ac.folder), ac.clip, ac.attack.Name)
		}
		try := *ac.attack
		if err := try.fromClip(k, c); err != nil {
			return nil, fmt.Errorf("%s: %w", path.Join(where, ac.folder), err)
		}
	}
	return out, nil
}

// UseClips puts clips ReadClips read in use: each creature plays them, and
// each attack takes its ground, times and travel from its clip again. The
// clips given are not to be used after.
func UseClips(clips Clips) {
	for k, cs := range clips {
		// A clip that was there before keeps its place in memory, so what
		// holds it (an editor's undo) holds the one in use.
		next := make(map[string]*Clip, len(cs))
		for name, c := range cs {
			if old := k.Clips[name]; old != nil {
				*old = *c
				c = old
			}
			next[name] = c
		}
		k.Clips = next
	}
	for _, ac := range attackClips {
		k := named(ac.folder)
		// ReadClips tried the attack on this clip already.
		_ = k.arm(ac.attack, k.Clips[ac.clip])
	}
	for _, ac := range specialClips {
		k := named(ac.folder)
		_ = k.armSpecial(ac.attack, k.Clips[ac.clip])
	}
	for _, ac := range wildClips {
		k := named(ac.folder)
		_ = k.armWild(ac.attack, k.Clips[ac.clip])
	}
	for _, ac := range trickClips {
		k := named(ac.folder)
		_ = k.armTrick(ac.attack, k.Clips[ac.clip])
	}
}
