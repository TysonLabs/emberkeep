package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// book is a data folder's sounds.
type book struct {
	tables *audio.Tables
	maker  synth.Maker
	uses   map[string]use
}

// use is how the game plays a recipe.
type use struct {
	event      string // the first event that plays it
	variations int
	gain       float64 // the loudest
	as         string  // event, bed or stem
}

// item is one sound to work on.
type item struct {
	name      string // of the recipe or the file
	variation int
	recipe    *synth.Recipe // nil for a file
	use       use
	about     string // what a scene file says of itself
	note      string // said beside its name in a picture
	load      func() (*synth.Sound, error)
}

func (it item) label() string {
	if it.recipe == nil {
		return it.name
	}
	return fmt.Sprintf("%s@%d", it.name, it.variation)
}

// open reads a data folder, "" for the built-in one.
func open(dir string) (*book, error) {
	var from fs.FS = data.Audio
	if dir != "" {
		if _, err := os.Stat(filepath.Join(dir, audio.Dir)); err != nil {
			return nil, fmt.Errorf("%s is not a data folder: %w", dir, err)
		}
		from = os.DirFS(dir)
	}
	t, errs := audio.Load(from)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	b := &book{tables: t, maker: synth.New(t.Recipes), uses: map[string]use{}}
	add := func(recipe string, u use) {
		old, ok := b.uses[recipe]
		if ok {
			u.event, u.as = old.event, old.as
			u.gain, u.variations = max(u.gain, old.gain), max(u.variations, old.variations)
		}
		b.uses[recipe] = u
	}
	for _, name := range sorted(t.Events) {
		e := t.Events[name]
		add(e.Recipe, use{name, e.Variations, e.Gain, "event"})
	}
	for _, name := range sorted(t.Places) {
		for _, bed := range t.Places[name].Beds {
			add(bed.Recipe, use{name, 1, bed.Gain, "bed"})
		}
	}
	for _, name := range sorted(t.States) {
		s := t.States[name]
		for stem, gain := range s.Stems {
			if gain > 0 {
				add(t.Pieces[s.Piece].Stems[stem], use{s.Piece, 1, gain, "stem"})
			}
		}
	}
	return b, nil
}

func sorted[T any](m map[string]T) []string {
	var out []string
	for n := range m {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// pick gives the sounds that the command line names, variation by
// variation.
func (b *book) pick(names []string, variations int) ([]item, error) {
	if len(names) == 0 {
		names = []string{"*"}
	}
	var out []item
	seen := map[string]bool{}
	add := func(it item) {
		if !seen[it.label()] {
			seen[it.label()] = true
			out = append(out, it)
		}
	}
	for _, name := range names {
		if strings.HasSuffix(name, ".wav") {
			add(item{name: name, load: func() (*synth.Sound, error) { return readWAV(name) }})
			continue
		}
		if strings.HasSuffix(name, ".json") {
			it, err := b.sceneItem(name)
			if err != nil {
				return nil, err
			}
			add(it)
			continue
		}
		pattern, only := name, -1
		if i := strings.LastIndexByte(name, '@'); i >= 0 {
			v, err := strconv.Atoi(name[i+1:])
			if err != nil || v < 0 {
				return nil, fmt.Errorf("%s: after @ comes a variation, from 0", name)
			}
			pattern, only = name[:i], v
		}
		if !strings.ContainsAny(pattern, ".*?[") {
			pattern += ".*"
		}
		found := false
		for _, n := range sorted(b.tables.Recipes) {
			if ok, err := path.Match(pattern, n); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			} else if !ok {
				continue
			}
			found = true
			u := b.uses[n]
			count := variations
			if count <= 0 {
				count = max(1, u.variations)
			}
			for v := range count {
				if only < 0 {
					add(b.item(n, v))
				}
			}
			if only >= 0 {
				add(b.item(n, only))
			}
		}
		if !found {
			return nil, fmt.Errorf("no recipe is called %s", name)
		}
	}
	return out, nil
}

func (b *book) item(name string, v int) item {
	return item{name: name, variation: v, recipe: b.tables.Recipes[name], use: b.uses[name],
		load: func() (*synth.Sound, error) { return b.maker.Make(name, v) }}
}

// each makes every sound and gives it to do, on half of the computer's
// cores. A sound is let go when do returns. The first error is given back.
func each(items []item, do func(i int, s *synth.Sound) error) error {
	work, errs := make(chan int), make([]error, len(items))
	var wg sync.WaitGroup
	for range max(1, runtime.NumCPU()/2) {
		wg.Go(func() {
			for i := range work {
				s, err := items[i].load()
				if err == nil {
					err = do(i, s)
				}
				errs[i] = err
			}
		})
	}
	for i := range items {
		work <- i
	}
	close(work)
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
