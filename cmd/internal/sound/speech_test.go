package sound

import (
	"math"
	"testing"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/soundstage"
)

// A recording goes all the way from its file to the mix: it is heard, it
// follows the voices slider, and it is gone a moment after it is stopped.
func TestASpokenLineIsHeardAndStops(t *testing.T) {
	tab := &audio.Tables{Voices: audio.Built().Voices}
	mix := audio.NewMixer()
	lib := audio.OpenLibrary(tab, fakeMaker{}, Speech(data.Audio), audio.Options{})
	defer lib.Close()
	s := soundstage.New(mix, lib, tab, 1)
	const who, id = "captain", "nobody_said_stop-guard_log_talk-2"
	s.Fetch(who, id)
	lib.Wait()
	loud := func(seconds float64) float64 {
		out := make([]float32, 2*int(48000*seconds))
		mix.Mix(out)
		sum := 0.0
		for _, x := range out {
			sum += float64(x) * float64(x)
		}
		return math.Sqrt(sum / float64(len(out)))
	}
	s.Frame(0, soundstage.Scene{})
	h, n := s.Speak(who, id, [3]float64{4, 0, 0})
	if h == 0 || n < 0.5 {
		t.Fatalf("it is not spoken: %v, %v s", h, n)
	}
	if v := loud(1); v < 0.02 {
		t.Errorf("its loudness is %v", v)
	}
	mix.SetGroup(audio.Voices, 0)
	loud(0.3)
	if v := loud(0.2); v > 1e-4 {
		t.Errorf("with the slider down it is %v", v)
	}
	s.End(h, 0.06)
	mix.SetGroup(audio.Voices, 1)
	loud(0.1)
	if v := loud(0.3); v > 1e-4 || mix.Playing(h) {
		t.Errorf("after it was stopped it is %v", v)
	}
}
