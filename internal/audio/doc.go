// Package audio is how Emberkeep sounds, without an audio device: which
// sound each game event plays (events), what a place sounds like (places),
// which music plays when (music), how each character's voice is heard
// (voices), and the mixer that lays it all together into samples.
//
// It never imports raylib. The one stream to the loudspeaker is in
// cmd/internal/sound, and what happens in the game reaches this package
// through the director in cmd/emberkeep/audio_*.go. docs/audio.md is the
// contract of all of them, and says who owns which file.
//
// Places are in blocks (0.5 m), as everywhere in the game: x, y up, z.
// Times are in seconds in code, and in milliseconds in fields ending _ms.
package audio
