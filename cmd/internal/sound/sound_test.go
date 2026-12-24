package sound

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// fakeDevice is a loudspeaker that writes what it hears into memory, and
// asks for a block each millisecond.
type fakeDevice struct {
	missing bool // there is none
	stuck   bool // it opens and never asks
	heard   []float32
	end     chan struct{}
	done    sync.WaitGroup
	closed  int
}

func (d *fakeDevice) open(fill func([]float32)) bool {
	if d.missing {
		return false
	}
	d.end = make(chan struct{})
	d.done.Go(func() {
		tick := time.NewTicker(time.Millisecond)
		defer tick.Stop()
		for !d.stuck {
			select {
			case <-d.end:
				return
			case <-tick.C:
				b := make([]float32, 960)
				fill(b)
				d.heard = append(d.heard, b...)
			}
		}
	})
	return true
}

func (d *fakeDevice) close() {
	d.closed++
	close(d.end)
	d.done.Wait()
}

type fakeMaker struct{}

func (fakeMaker) Make(string, int) (*synth.Sound, error) {
	s := &synth.Sound{L: make([]float32, 4800), Loop: true}
	for i := range s.L {
		s.L[i] = 0.5
	}
	return s, nil
}

func tables() *audio.Tables {
	e := audio.NewEvent("places.fire", audio.Places, 1, nil, true)
	e.Recipe = "places.fire"
	return &audio.Tables{Events: map[string]*audio.Event{"places.fire": e}}
}

func TestSoundIsPlayedAndEndsSoftly(t *testing.T) {
	d := &fakeDevice{}
	p := start(d, tables(), fakeMaker{}, nil, audio.Options{})
	if !p.Heard() {
		t.Fatal("there is a device and it is not used")
	}
	p.Library.(*audio.Sounds).Wait()
	e := p.Library.Event("places.fire")
	h := p.Mixer.Play(audio.Play{Sound: p.Library.Take(e), Event: e})
	for now := p.Mixer.Now(); p.Mixer.Now() < now+0.2; {
		time.Sleep(time.Millisecond)
	}
	if !p.Mixer.Playing(h) {
		t.Error("it does not play")
	}
	p.Stop()
	p.Stop()
	if d.closed != 1 {
		t.Errorf("the device was closed %d times", d.closed)
	}
	loud := false
	for i, x := range d.heard {
		loud = loud || x > 0.49
		if i >= 2 && math.Abs(float64(x-d.heard[i-2])) > 0.01 {
			t.Fatalf("sample %d jumps from %v to %v", i, d.heard[i-2], x)
		}
	}
	if !loud || d.heard[len(d.heard)-1] != 0 {
		t.Errorf("loud %v, and the last sample is %v", loud, d.heard[len(d.heard)-1])
	}
	// Windows' clock is too coarse for one block, so the load may be 0 here;
	// TestTheLoadIsCounted has times of its own.
	if l := p.Load(); !(l.Usual >= 0 && l.Worst >= l.Usual) {
		t.Errorf("load %+v", l)
	}
}

func TestTheLoadIsCounted(t *testing.T) {
	p := &Player{}
	p.load.add(time.Second, 0) // no samples, no share
	if l := p.Load(); l != (Load{}) {
		t.Errorf("a block of nothing counts: %+v", l)
	}
	for range 1000 {
		p.load.add(time.Millisecond, synth.Rate/100) // a tenth of its time
	}
	p.load.add(20*time.Millisecond, synth.Rate/100) // twice its time
	l := p.Load()
	if math.Abs(l.Usual-(0.1+1.9/64)) > 1e-3 || math.Abs(l.Worst-2) > 1e-9 || l.Late != 1 {
		t.Errorf("load %+v", l)
	}
}

func TestADeviceThatStoppedAskingDoesNotHoldTheGame(t *testing.T) {
	d := &fakeDevice{stuck: true}
	p := start(d, tables(), fakeMaker{}, nil, audio.Options{})
	began := time.Now()
	p.Stop()
	if took := time.Since(began); took > 5*patience || d.closed != 1 {
		t.Errorf("Stop took %v, and closed it %d times", took, d.closed)
	}
}

func TestWithNoDeviceEverythingWorksAndNothingPlays(t *testing.T) {
	said := 0
	// The real speaker: in a test it says that there is none.
	for _, d := range []device{&fakeDevice{missing: true}, &speaker{}} {
		p := start(d, tables(), fakeMaker{}, nil, audio.Options{Log: func(string, ...any) { said++ }})
		if p.Heard() {
			t.Fatal("it found a device")
		}
		e := p.Library.Event("places.fire")
		if e == nil || p.Library.Take(e) != nil || p.Library.Recipe("x.y") != nil || p.Library.Line("pip", "x") != nil {
			t.Error("the library has sounds, or not the events")
		}
		h := p.Mixer.Play(audio.Play{Sound: &synth.Sound{L: []float32{1}}, Event: e})
		p.Mixer.Listen(audio.Listener{})
		p.Mixer.Stop(h, 1)
		if h != 0 || p.Mixer.Playing(h) {
			t.Error("something plays")
		}
		a := p.Mixer.Now()
		time.Sleep(2 * time.Millisecond)
		if p.Mixer.Now() <= a {
			t.Error("time stands still")
		}
		p.Stop()
	}
	if said != 2 {
		t.Errorf("it was logged %d times, not once each", said)
	}
}

func TestSpokenLinesAreRead(t *testing.T) {
	mp3, err := os.ReadFile("testdata/note.mp3") // 0.3 s of 440 Hz at 24000 a second
	if err != nil {
		t.Fatal(err)
	}
	read := Speech(fstest.MapFS{"speech/pip/hello.mp3": {Data: mp3}, "speech/pip/junk.mp3": {Data: []byte("not a sound at all")}, "speech/pip/empty.mp3": {}})
	s, err := read("pip", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if n := s.Seconds(); n < 0.29 || n > 0.45 || s.R != nil {
		t.Errorf("it lasts %v s", n)
	}
	turns := 0
	mid := s.L[4800:9600]
	for i := 1; i < len(mid); i++ {
		if mid[i-1] < 0 && mid[i] >= 0 {
			turns++
		}
	}
	if turns < 43 || turns > 45 {
		t.Errorf("%d turns in 0.1 s, want 440 Hz", turns)
	}
	if _, err := read("pip", "none"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a line with no file: %v", err)
	}
	for _, id := range []string{"junk", "empty", "../../x"} {
		if s, err := read("pip", id); err == nil {
			t.Errorf("%s is read as %d samples", id, len(s.L))
		}
	}
}

// Every recording that the game holds can be read, lasts as long as a
// bubble's words may, and is loud enough to be heard and no louder than the
// others.
func TestEveryRecordingIsAGoodSound(t *testing.T) {
	files, err := fs.Glob(data.Audio, "speech/*/*.mp3")
	if err != nil || len(files) == 0 {
		t.Fatal("there are none", err)
	}
	read := Speech(data.Audio)
	for _, f := range files {
		p := strings.Split(strings.TrimSuffix(f, ".mp3"), "/")
		s, err := read(p[1], p[2])
		if err != nil {
			t.Errorf("%s: %v", f, err)
			continue
		}
		loudest := 0.0
		for _, x := range s.L {
			loudest = max(loudest, math.Abs(float64(x)))
		}
		if n := s.Seconds(); n < 0.2 || n > 20 || loudest < 0.05 || loudest > 1 {
			t.Errorf("%s lasts %.1f s, and its loudest sample is %.2f", f, n, loudest)
		}
	}
}
