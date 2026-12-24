package sound

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/synth"
)

// speaker is the computer's own audio device, through raylib. raylib runs
// the callback on the device's thread and turns our rate into the
// device's.
type speaker struct{ stream rl.AudioStream }

// raylib plays a stream in the middle a little softer on each side: this
// makes up for it, so that the mixer alone says how loud things are. See
// MixAudioFrames in raudio.c: 0.5 × x × (3 − x²) with x = 0.5.
const fullVolume = 1 / 0.6875

func (s *speaker) open(fill func(out []float32)) bool {
	if testing.Testing() {
		return false // no test ever makes a noise
	}
	rl.InitAudioDevice()
	if !rl.IsAudioDeviceReady() {
		return false
	}
	s.stream = rl.LoadAudioStream(synth.Rate, 32, 2)
	if !rl.IsAudioStreamValid(s.stream) {
		rl.CloseAudioDevice()
		return false
	}
	rl.SetAudioStreamCallback(s.stream, func(out []float32, _ int) { fill(out) })
	rl.SetAudioStreamVolume(s.stream, fullVolume)
	rl.PlayAudioStream(s.stream)
	return true
}

func (s *speaker) close() {
	rl.StopAudioStream(s.stream)
	rl.UnloadAudioStream(s.stream)
	rl.CloseAudioDevice()
}
