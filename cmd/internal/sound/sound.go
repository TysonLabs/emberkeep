// Package sound plays what internal/audio mixes: the one stream to the
// loudspeaker, where finished sounds are kept, and the reading of the
// spoken lines' files. docs/audio.md is the contract of all the parts.
//
// The game starts it once, in a real run only. Tests, pictures, benches
// and the tools use audio.Silent and never open an audio device.
package sound

import (
	"math"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// Player is the game's sound while it runs. With no audio device its
// mixer and library are there too and may be used in the same way: then
// nothing is made and nothing plays.
type Player struct {
	Mixer   audio.Mixer
	Library audio.Library

	dev   device // nil with no device
	close func() error
	load  meter
}

// device is a loudspeaker. Tests give their own.
type device interface {
	// open starts it: fill is then called for each next block, left and
	// right by turns, on a thread of its own. It says false when there is
	// none.
	open(fill func(out []float32)) bool
	// close ends it. When it returns, fill is not called any more.
	close()
}

// CacheDir is the folder of the finished sounds in the user's cache
// folder. "" is none.
func CacheDir() string {
	base, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "Emberkeep", "sound")
}

// Start opens the audio device and starts to make the sounds in the
// background. Call it on the main thread, once, and Stop at the end. log
// takes a line now and then, from any goroutine; nil is no log.
func Start(t *audio.Tables, m synth.Maker, lines audio.Lines, log func(format string, args ...any)) *Player {
	return start(&speaker{}, t, m, lines, audio.Options{Cache: CacheDir(), Log: log})
}

func start(d device, t *audio.Tables, m synth.Maker, lines audio.Lines, o audio.Options) *Player {
	if o.Log == nil {
		o.Log = func(string, ...any) {}
	}
	p := &Player{Mixer: audio.NewMixer()}
	mix := p.Mixer
	if !d.open(func(out []float32) {
		began := time.Now()
		mix.Mix(out)
		p.load.add(time.Since(began), len(out)/2)
	}) {
		o.Log("sound: there is no audio device; the game is silent")
		p.Mixer, p.Library, p.close = &mute{began: time.Now()}, tablesOnly{t}, func() error { return nil }
		return p
	}
	l := audio.OpenLibrary(t, m, lines, o)
	p.dev, p.Library, p.close = d, l, l.Close
	return p
}

// Heard says whether there is a device.
func (p *Player) Heard() bool { return p.dev != nil }

const (
	lastFade = 0.05 // seconds
	// lastWait is what is mixed before the device closes: the fade, and
	// as much again that the device still holds.
	lastWait = 2 * lastFade
	// patience is how long Stop waits for a device that no longer asks
	// for samples.
	patience = 300 * time.Millisecond
)

// Stop fades everything out, which takes about a tenth of a second, and
// closes the device. A second Stop does nothing.
func (p *Player) Stop() {
	_ = p.close()
	if p.dev == nil {
		return
	}
	p.Mixer.StopAll(lastFade)
	end := p.Mixer.Now() + lastWait
	for until := time.Now().Add(patience); p.Mixer.Now() < end && time.Now().Before(until); {
		time.Sleep(5 * time.Millisecond)
	}
	p.dev.close()
	p.dev = nil
}

// Load is how hard the mixer works: shares of the time that it has for a
// block. At 1 the sound breaks up.
type Load struct {
	Usual, Worst float64
	Late         int // blocks that took longer than they had
}

// Load gives the load since the start.
func (p *Player) Load() Load {
	return Load{Usual: math.Float64frombits(p.load.usual.Load()), Worst: math.Float64frombits(p.load.worst.Load()), Late: int(p.load.late.Load())}
}

// meter measures the callback. Only the audio thread writes it.
type meter struct {
	usual, worst atomic.Uint64
	late         atomic.Int64
}

func (m *meter) add(took time.Duration, samples int) {
	if samples == 0 {
		return
	}
	share := took.Seconds() * synth.Rate / float64(samples)
	usual := math.Float64frombits(m.usual.Load())
	m.usual.Store(math.Float64bits(usual + (share-usual)/64))
	if share > math.Float64frombits(m.worst.Load()) {
		m.worst.Store(math.Float64bits(share))
	}
	if share > 1 {
		m.late.Add(1)
	}
}

// mute is the mixer with no device: nothing ever plays, and time goes on.
type mute struct{ began time.Time }

func (*mute) Play(audio.Play) audio.Handle            { return 0 }
func (*mute) Move(audio.Handle, [3]float64)           {}
func (*mute) Muffle(audio.Handle, float64)            {}
func (*mute) Gain(h audio.Handle, gain, over float64) {}
func (*mute) Stop(audio.Handle, float64)              {}
func (*mute) StopAll(float64)                         {}
func (*mute) Playing(audio.Handle) bool               { return false }
func (*mute) Listen(audio.Listener)                   {}
func (*mute) SetGroup(audio.Group, float64)           {}
func (*mute) SetMaster(float64)                       {}
func (m *mute) Now() float64                          { return time.Since(m.began).Seconds() }
func (*mute) Mix(out []float32)                       { clear(out) }

// tablesOnly is the library with no device: it knows the events and has no
// sounds.
type tablesOnly struct{ t *audio.Tables }

func (l tablesOnly) Event(name string) *audio.Event { return l.t.Events[name] }
func (tablesOnly) Take(*audio.Event) *synth.Sound   { return nil }
func (tablesOnly) Recipe(string) *synth.Sound       { return nil }
func (tablesOnly) Line(who, id string) *synth.Sound { return nil }

var (
	_ audio.Mixer   = (*mute)(nil)
	_ audio.Library = tablesOnly{}
)
