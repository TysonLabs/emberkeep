package sound

import (
	"errors"
	"fmt"
	"io/fs"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// Speech reads the spoken lines of a data folder, speech/<who>/<id>.mp3
// (docs/speech.md). It needs no audio device.
func Speech(fsys fs.FS) audio.Lines {
	return func(who, id string) (*synth.Sound, error) {
		name := "speech/" + who + "/" + id + ".mp3"
		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		s, err := decodeMP3(b)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		return s, nil
	}
}

// decodeMP3 gives the samples of an MP3 at our rate, for both ears alike.
func decodeMP3(b []byte) (*synth.Sound, error) {
	if len(b) == 0 {
		return nil, errors.New("it is empty")
	}
	w := rl.LoadWaveFromMemory(".mp3", b, int32(len(b)))
	if !rl.IsWaveValid(w) {
		return nil, errors.New("it is not an MP3 that can be read")
	}
	defer func() { rl.UnloadWave(w) }() // w as it is then: WaveFormat moves its samples
	rl.WaveFormat(&w, synth.Rate, 32, 1)
	if w.SampleRate != synth.Rate || w.Channels != 1 || w.FrameCount == 0 {
		return nil, errors.New("its samples cannot be turned into ours")
	}
	samples := rl.LoadWaveSamples(w)
	defer rl.UnloadWaveSamples(samples)
	return &synth.Sound{L: append([]float32(nil), samples...)}, nil // raylib's memory is not ours to keep
}
