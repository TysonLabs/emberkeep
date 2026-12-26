package creature

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/models"
)

// Load reads every creature in a folder of creature folders, with the
// clips in a folder of clip folders, one named after each creature. A clip
// folder with no creature of its name is a mistake; the clip files of
// people, beside the clip folders, are not read. modelsWhere and
// clipsWhere name the two folders in messages. The kinds are in the order
// of their folders' names, and any mistake stops the read.
func Load(creatures fs.FS, modelsWhere string, clips fs.FS, clipsWhere string) ([]*Kind, error) {
	dirs, err := fs.ReadDir(creatures, ".")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", modelsWhere, err)
	}
	var out []*Kind
	have := map[string]bool{}
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			continue
		}
		name := d.Name()
		where := path.Join(modelsWhere, name)
		if !nameRule.MatchString(name) {
			return nil, fmt.Errorf("%s: a creature's folder is named in small letters, digits and _", where)
		}
		if len(out) == MaxKinds {
			return nil, fmt.Errorf("%s: more than %d creatures", modelsWhere, MaxKinds)
		}
		folder, err := fs.Sub(creatures, name)
		if err != nil {
			return nil, err
		}
		var clipDir fs.FS
		if clips != nil {
			if info, err := fs.Stat(clips, name); err == nil && info.IsDir() {
				if clipDir, err = fs.Sub(clips, name); err != nil {
					return nil, err
				}
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
		k, err := ReadKind(folder, where, clipDir, path.Join(clipsWhere, name))
		if err != nil {
			return nil, err
		}
		have[name] = true
		out = append(out, k)
	}
	if clips != nil {
		dirs, err := fs.ReadDir(clips, ".")
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s: %w", clipsWhere, err)
		}
		for _, d := range dirs {
			if d.IsDir() && !strings.HasPrefix(d.Name(), ".") && !have[d.Name()] {
				return nil, fmt.Errorf("%s: there is no creature called %s: a creature's clips are in a folder named after its folder in %s", path.Join(clipsWhere, d.Name()), d.Name(), modelsWhere)
			}
		}
	}
	return out, nil
}

// link gives each kind the attack the game plays from one of its clips,
// and its special, its wild attack and its tricks, if it has them.
// clipsWhere names the clips folder in errors.
func link(kinds []*Kind, clipsWhere string) error {
	if err := linkEach(kinds, clipsWhere, attackClips, (*Kind).arm); err != nil {
		return err
	}
	if err := linkEach(kinds, clipsWhere, specialClips, (*Kind).armSpecial); err != nil {
		return err
	}
	if err := linkEach(kinds, clipsWhere, wildClips, (*Kind).armWild); err != nil {
		return err
	}
	return linkEach(kinds, clipsWhere, trickClips, (*Kind).armTrick)
}

// linkEach gives the kinds the attacks of one table, each with arm.
func linkEach(kinds []*Kind, clipsWhere string, table []attackClip, arm func(*Kind, *Attack, *Clip) error) error {
	for _, ac := range table {
		var k *Kind
		for _, kind := range kinds {
			if kind.Folder == ac.folder {
				k = kind
			}
		}
		if k == nil {
			return fmt.Errorf("there is no creature %s for the attack %q", ac.folder, ac.attack.Name)
		}
		file := path.Join(clipsWhere, ac.folder, ac.clip+".json")
		c := k.Clips[ac.clip]
		if c == nil {
			return fmt.Errorf("%s: no clip for the attack %q", file, ac.attack.Name)
		}
		if err := arm(k, ac.attack, c); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if err := k.Check(); err != nil {
			return err
		}
	}
	return nil
}

// BuiltIn reads the creatures built into the program, from
// models/creatures and data/animation, and gives each its attack.
func BuiltIn() ([]*Kind, error) {
	creatures, err := fs.Sub(models.Creatures, "creatures")
	if err != nil {
		return nil, err
	}
	clips, err := fs.Sub(data.Animation, "animation")
	if err != nil {
		return nil, err
	}
	kinds, err := Load(creatures, "models/creatures", clips, "data/animation")
	if err != nil {
		return nil, err
	}
	if err := link(kinds, "data/animation"); err != nil {
		return nil, err
	}
	return kinds, nil
}

// Kinds are the creatures built in, in the order of their folders.
var Kinds = func() []*Kind {
	kinds, err := BuiltIn()
	if err != nil {
		panic("emberkeep: the built-in creatures: " + err.Error())
	}
	return kinds
}()

// named gives a built-in creature by its folder's name.
func named(folder string) *Kind {
	if k := Named(folder); k != nil {
		return k
	}
	panic("emberkeep: no built-in creature " + folder)
}

// Named gives a built-in creature by its folder's name, or nil.
func Named(folder string) *Kind {
	for _, k := range Kinds {
		if k.Folder == folder {
			return k
		}
	}
	return nil
}

var (
	// Cinderhound is a beast on four legs, the first creature that is not
	// a person: a lean hound of ash and ember from the burnt lands. It
	// attacks with the Ember Lunge.
	Cinderhound = named("cinderhound")
	// Sproutling is a small hopping plant: a round green bulb with a sprout
	// on top and two stubby feet. It attacks with the Seedling Hop.
	//
	// STAND-IN. This is the design's stand-in for the sparring review
	// (design/animation/creatures/src/emb17_renderer.patch), not a
	// finished creature: its bones, sizes and parts change when the real
	// model is made.
	Sproutling = named("sproutling")
)
