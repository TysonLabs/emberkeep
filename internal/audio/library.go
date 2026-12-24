package audio

import (
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

const (
	// libraryMemory is how much the finished sounds may take, in bytes,
	// when Options does not say. About 23 minutes of one side.
	libraryMemory = 256 << 20
	// inUse is how long after it was last asked for a sound stays in
	// memory in any case.
	inUse = 30 * time.Second
)

// Options are how a library works. The zero Options keep nothing on disk.
type Options struct {
	// Cache is the folder where finished sounds are kept from one start to
	// the next. "" keeps none. It is made when it is not there.
	Cache string
	// Memory is how many bytes of samples are held; Workers how many
	// sounds are made at once. 0 is what suits most computers.
	Memory  int64
	Workers int
	// Log takes a line about what went wrong, and one when every sound is
	// ready. nil says nothing. It is called from several goroutines, and
	// must not call the library.
	Log func(format string, args ...any)
}

// Sounds is the real Library. It makes every sound that the tables' events
// play, in the background: those that were asked for first, then the ones
// that matter most. Beds, music and spoken lines are long, so they are
// read when they are asked for, and with a cache made before that.
//
// What was not asked for lately leaves the memory when it is full, and
// comes back when it is asked for again. The first variation of each event
// stays, so no event is silent once it was made.
type Sounds struct {
	t     *Tables
	m     synth.Maker
	lines Lines
	o     Options
	began time.Time

	mu    sync.Mutex
	work  *sync.Cond // there is something to do
	rest  *sync.Cond // there is nothing left to do
	cache *cache     // nil with none. Set before the workers start
	// items are all sounds by what they are; todo is their order of need,
	// and next the first of it that nobody has looked at.
	items map[item]*held
	todo  []*held
	next  int
	asked []*held // the last asked for is made first
	busy  int     // workers at work
	ready bool    // everything was made once, and that was logged
	shut  bool
	bytes int64
	last  map[*Event]int  // the variation that Take gave
	said  map[string]bool // what was logged
	rnd   *rand.Rand
	kept  int            // how many came from the cache
	ended sync.WaitGroup // the workers, and the tidying of the cache
}

// item is one sound: a recipe's variation, or a spoken line.
type item struct {
	recipe    string
	variation int
	who, id   string
}

// held is what the library knows of one sound.
type held struct {
	item
	sound  *synth.Sound // nil when it is not in memory
	long   bool         // it is read only when it is asked for
	wanted bool         // it was asked for and is still to come
	making bool
	made   bool // it was made, or found in the cache, at least once
	failed bool
	used   time.Time
	need   int
	// first is an event's first variation. Once made it stays in memory,
	// so an event is never silent when it is needed.
	first bool
}

var _ Library = (*Sounds)(nil)

// NewLibrary gives a library that keeps nothing on disk. lines may be nil.
// OpenLibrary has more to choose. Its goroutines run until Close.
func NewLibrary(t *Tables, m synth.Maker, lines Lines) Library {
	return OpenLibrary(t, m, lines, Options{})
}

// OpenLibrary starts a library.
func OpenLibrary(t *Tables, m synth.Maker, lines Lines, o Options) *Sounds {
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	if o.Memory <= 0 {
		o.Memory = libraryMemory
	}
	if o.Workers <= 0 {
		o.Workers = min(4, max(1, runtime.NumCPU()/4)) // the game needs the rest
	}
	l := &Sounds{t: t, m: m, lines: lines, o: o, began: time.Now(), items: map[item]*held{},
		last: map[*Event]int{}, said: map[string]bool{}, rnd: rand.New(rand.NewPCG(1, 2))}
	l.work, l.rest = sync.NewCond(&l.mu), sync.NewCond(&l.mu)
	for _, n := range names(t.Events) {
		e := t.Events[n]
		for v := range max(1, e.Variations) {
			// Each event's first variation comes before any second one.
			l.plan(item{recipe: e.Recipe, variation: v}, 1000*(16-v)+e.Priority, false)
			if v == 0 {
				l.items[item{recipe: e.Recipe}].first = true
			}
		}
	}
	for _, n := range names(t.Places) {
		for _, b := range t.Places[n].Beds {
			l.plan(item{recipe: b.Recipe}, 200, true)
		}
	}
	for _, n := range names(t.Pieces) {
		for _, s := range names(t.Pieces[n].Stems) {
			l.plan(item{recipe: t.Pieces[n].Stems[s]}, 100, true)
		}
	}
	slices.SortStableFunc(l.todo, func(a, b *held) int { return b.need - a.need })
	l.ended.Add(o.Workers)
	go l.start()
	return l
}

func (l *Sounds) plan(i item, need int, long bool) {
	h := l.items[i]
	if h == nil {
		h = &held{item: i, long: long, need: need}
		l.items[i] = h
		l.todo = append(l.todo, h)
	}
	h.need, h.long = max(h.need, need), h.long && long
}

// start opens the cache and then lets the workers go.
func (l *Sounds) start() {
	if l.o.Cache != "" {
		if err := os.MkdirAll(l.o.Cache, 0o755); err != nil {
			l.o.Log("sound: nothing is kept for the next start: %v", err)
		} else {
			l.cache = &cache{dir: l.o.Cache, base: probe(l.t.Recipes, l.m)}
		}
	}
	for range l.o.Workers {
		go l.worker()
	}
}

func (l *Sounds) worker() {
	defer l.ended.Done()
	l.mu.Lock()
	defer l.mu.Unlock()
	for {
		h := l.pick()
		for ; h == nil && !l.shut; h = l.pick() {
			if l.busy == 0 {
				l.rested()
				l.rest.Broadcast()
			}
			l.work.Wait()
		}
		if l.shut {
			return
		}
		h.making = true
		l.busy++
		asked := h.wanted
		l.mu.Unlock()
		s, kept, err := l.make(h, asked)
		l.mu.Lock()
		l.busy--
		h.making = false
		l.finish(h, s, kept, err)
	}
}

// rested logs the first time that there is nothing left to do, and tidies
// the cache.
func (l *Sounds) rested() {
	if l.ready {
		return
	}
	l.ready = true
	l.o.Log("sound: %d sounds are ready after %.1f s, %d of them kept from an earlier start", len(l.todo), time.Since(l.began).Seconds(), l.kept)
	if l.cache != nil {
		l.ended.Add(1)
		go func() {
			defer l.ended.Done()
			l.cache.clean()
		}()
	}
}

// pick gives the sound to make next, or nil.
func (l *Sounds) pick() *held {
	for n := len(l.asked); n > 0; n = len(l.asked) {
		h := l.asked[n-1]
		l.asked = l.asked[:n-1]
		if h.sound == nil && !h.failed && !h.making {
			return h
		}
	}
	for l.next < len(l.todo) {
		h := l.todo[l.next]
		l.next++
		// With no cache a long one is made when it is asked for.
		if !h.made && !h.failed && !h.making && (!h.long || l.cache != nil) {
			return h
		}
	}
	return nil
}

// make gets one sound from the cache, or makes it. For a long one that
// nobody has asked for it is enough that the cache has it: then the sound
// is nil. It holds no lock.
func (l *Sounds) make(h *held, asked bool) (s *synth.Sound, kept bool, err error) {
	if h.who != "" {
		s, err = l.lines(h.who, h.id)
		if err == nil {
			err = usable(s)
		}
		if v := l.t.Voices["voices."+h.who]; err == nil && v != nil && v.Room != nil {
			s = Echo(s, *v.Room)
		}
		return s, false, err
	}
	key := ""
	if l.cache != nil {
		key = l.cache.key(l.t.Recipes, h.recipe, h.variation)
		if l.cache.has(key) {
			if h.long && !asked {
				return nil, true, nil
			}
			if s, err = l.cache.read(key); err == nil {
				return s, true, nil
			}
			l.o.Log("sound: the kept sound of %s: %v; it is made again", h.recipe, err)
		}
	}
	s, err = makeSound(l.m, h.recipe, h.variation)
	if err == nil && l.cache != nil && !l.closed() {
		if err := l.cache.write(key, s); err != nil {
			l.once("the cache", "sound: a sound is not kept for the next start: %v", err)
		}
	}
	return s, false, err
}

// makeSound asks the maker for a sound, and takes nothing that would spoil
// the mix. A fault in the synth costs one sound, not the game.
func makeSound(m synth.Maker, recipe string, variation int) (s *synth.Sound, err error) {
	defer func() {
		if p := recover(); p != nil {
			s, err = nil, fmt.Errorf("the synth failed: %v", p)
		}
	}()
	if s, err = m.Make(recipe, variation); err == nil {
		err = usable(s)
	}
	return s, err
}

func usable(s *synth.Sound) error {
	if s == nil || len(s.L) == 0 || s.R != nil && len(s.R) != len(s.L) {
		return errors.New("it has no samples, or its two sides differ in length")
	}
	for _, side := range [][]float32{s.L, s.R} {
		for i, x := range side {
			if x-x != 0 { // no number, or without end
				return fmt.Errorf("sample %d is %v", i, x)
			}
		}
	}
	return nil
}

func size(s *synth.Sound) int64 { return 4 * int64(len(s.L)+len(s.R)) }

// finish takes what make gave.
func (l *Sounds) finish(h *held, s *synth.Sound, kept bool, err error) {
	wanted := h.wanted
	h.wanted = false
	if err != nil {
		h.failed = true
		if h.who != "" && errors.Is(err, fs.ErrNotExist) {
			return // its speaker has no voice yet: the words are on the screen
		}
		name := h.recipe
		if h.who != "" {
			name = h.who + "/" + h.id
		}
		l.say(name, "sound: %s is silent: %v", name, err)
		return
	}
	if kept && !h.made {
		l.kept++
	}
	h.made = true
	switch {
	case s == nil:
		if wanted { // it was asked for just now
			l.ask(h)
		}
	case wanted:
		h.sound = s
		l.bytes += size(s)
		l.makeRoom()
	case h.first:
		// It is kept even when music that was asked for first fills the
		// memory: that makes room for it.
		h.sound = s
		l.bytes += size(s)
		l.makeRoom()
	case !h.long && l.bytes+size(s) <= l.o.Memory:
		h.sound = s
		l.bytes += size(s)
	}
}

// makeRoom lets go of what was not asked for lately, until the rest fits:
// first the long sounds, then the variations that matter least, and of
// equals the one asked for the longest ago. An event's first variation
// always stays. What still plays stays with the mixer.
func (l *Sounds) makeRoom() {
	for l.bytes > l.o.Memory {
		var old *held
		for _, h := range l.items {
			if h.sound != nil && !h.first && time.Since(h.used) > inUse && (old == nil || h.goesBefore(old)) {
				old = h
			}
		}
		if old == nil {
			return // all of it is in use
		}
		l.bytes -= size(old.sound)
		old.sound = nil
	}
}

// goesBefore says whether h leaves the memory before o does.
func (h *held) goesBefore(o *held) bool {
	switch {
	case h.long != o.long:
		return h.long
	case h.need != o.need:
		return h.need < o.need
	}
	return h.used.Before(o.used)
}

// ask says that a sound is needed now.
func (l *Sounds) ask(h *held) {
	h.used = time.Now()
	if h.sound != nil || h.failed || h.wanted {
		return
	}
	h.wanted = true
	if !h.making {
		l.asked = append(l.asked, h)
		l.work.Signal()
	}
}

func (l *Sounds) closed() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.shut
}

// once logs a line one time for each thing. say does so under the lock.
func (l *Sounds) once(thing, format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.say(thing, format, args...)
}

func (l *Sounds) say(thing, format string, args ...any) {
	if !l.said[thing] {
		l.said[thing] = true
		l.o.Log(format, args...)
	}
}

func (l *Sounds) Event(name string) *Event {
	e := l.t.Events[name]
	if e == nil {
		l.once(name, "sound: there is no sound event %q", name)
	}
	return e
}

func (l *Sounds) Take(e *Event) *synth.Sound {
	if e == nil || e.Recipe == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	var have [16]int
	n := 0
	last, again := l.last[e]
	for v := min(max(1, e.Variations), len(have)) - 1; v >= 0; v-- { // the first is made first
		h := l.items[item{recipe: e.Recipe, variation: v}]
		if h == nil {
			continue
		}
		l.ask(h)
		if h.sound != nil && !(again && v == last) {
			have[n] = v
			n++
		}
	}
	if n > 0 {
		last = have[l.rnd.IntN(n)]
		l.last[e] = last
	}
	if h := l.items[item{recipe: e.Recipe, variation: last}]; h != nil {
		return h.sound // the same again when it is the only one there is
	}
	return nil
}

func (l *Sounds) Recipe(name string) *synth.Sound {
	l.mu.Lock()
	defer l.mu.Unlock()
	i := item{recipe: name}
	h := l.items[i]
	if h == nil {
		if l.t.Recipes[name] == nil {
			l.say(name, "sound: there is no recipe %q", name)
			return nil
		}
		h = &held{item: i, long: true}
		l.items[i] = h
	}
	l.ask(h)
	return h.sound
}

func (l *Sounds) Line(who, id string) *synth.Sound {
	if l.lines == nil || who == "" {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	i := item{who: who, id: id}
	h := l.items[i]
	if h == nil {
		h = &held{item: i, long: true}
		l.items[i] = h
	}
	l.ask(h)
	return h.sound
}

// Wait returns when everything there is to make is made, and what was
// asked for is there. It is for tools and tests: the game never waits.
func (l *Sounds) Wait() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for !l.shut && (l.busy > 0 || len(l.asked) > 0 || !l.ready) {
		l.rest.Wait()
	}
}

// Close ends the work. It does not wait: a sound that is being made is
// thrown away when it is done. What was given stays good.
func (l *Sounds) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.shut = true
	l.work.Broadcast()
	l.rest.Broadcast()
	return nil
}
