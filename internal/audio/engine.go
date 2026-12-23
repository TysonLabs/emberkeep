package audio

import "github.com/TysonLabs/emberkeep/internal/synth"

// Group is a part of the mix with a loudness of its own.
type Group int

// The groups, in the order of GroupNames. Settings has a slider for each of
// Effects, Voices, Music and Places, and one for everything; Menus follows
// the Effects slider.
const (
	Effects Group = iota // fights, creatures, steps, building
	Menus                // the interface: never in a place, never in a room
	Voices               // people speaking; Music and Places step back for them
	Music
	Places // beds, birds, fires, water
	Groups // how many; keep last
)

// GroupNames are the groups as the files write them.
var GroupNames = [Groups]string{"effects", "menus", "voices", "music", "places"}

// GroupNamed gives a group by its name.
func GroupNamed(name string) (Group, bool) {
	for g, n := range GroupNames {
		if n == name {
			return Group(g), true
		}
	}
	return 0, false
}

// Handle is a sound that plays in the mixer. 0 is no sound: it may be
// given to every method, and does nothing.
type Handle uint64

// Play is one sound to start.
type Play struct {
	Sound *synth.Sound // nil plays nothing
	Event *Event       // its group, distance, limits and gain; never nil
	// Pos is where it is, in blocks. Only an Event with a Distance has a
	// place; the others are heard the same everywhere.
	Pos [3]float64
	// At is when it starts, in the mixer's time (Mixer.Now). A time gone
	// by, or 0, is now. Sounds of the same At start on the same sample.
	At float64
	// Gain multiplies the event's own; Speed is times as fast and high.
	// 0 means 1 for both.
	Gain, Speed float64
	// Muffle is how much stands between it and the listener: 0 is
	// nothing, 1 a thick wall. The director works it out.
	Muffle float64
	// FadeIn is how long it takes to be all there, in seconds.
	FadeIn float64
}

// Listener is whose ears it is.
type Listener struct {
	Pos  [3]float64  // the character's head, not the camera: see docs/audio.md
	Yaw  float64     // the way the view looks, in radians, as the game's yaw
	Room *synth.Room // of the place; nil is open air
	// Under says the head is under water: all but Menus, Voices and Music
	// is dull.
	Under bool
}

// Mixer lays sounds together. mixer.go gives the real one:
//
//	func NewMixer() Mixer
//
// Mix is called by the audio thread and everything else by the game's
// thread. So Mix never allocates, never waits for the game and never
// reads the tables; the other methods return at once.
type Mixer interface {
	// Play starts a sound and gives its handle, or 0 when the event's
	// limits (Most, GapMS) or the whole mixer's leave no room for it.
	Play(Play) Handle
	// Move, Muffle and Gain change a sound that plays, smoothly. over is
	// how long the change takes, in seconds.
	Move(h Handle, pos [3]float64)
	Muffle(h Handle, share float64)
	Gain(h Handle, gain, over float64)
	// Stop ends a sound after a fade. 0 still takes a few ms, so that
	// nothing clicks.
	Stop(h Handle, over float64)
	// StopAll ends every sound: the game went to another world.
	StopAll(over float64)
	// Playing says whether a sound still plays or waits for its At.
	Playing(h Handle) bool
	// Listen moves the ears. The director calls it once each frame.
	Listen(Listener)
	// SetGroup is a loudness from Settings, 0 to 1; SetMaster is that of
	// everything.
	SetGroup(g Group, gain float64)
	SetMaster(gain float64)
	// Now is the mixer's time in seconds: it runs on with the samples
	// mixed, so it stands still when nobody calls Mix.
	Now() float64
	// Mix fills out with the next samples, left and right by turns, at
	// synth.Rate, from -1 to 1.
	Mix(out []float32)
}

// Library holds the finished sounds. library.go gives the real one, which
// makes them in the background, those most needed first:
//
//	func NewLibrary(t *Tables, m synth.Maker, lines Lines) Library
//
// Its methods return at once. A sound that is not made yet is nil, and is
// moved to the front.
type Library interface {
	// Event gives a sound event, or nil for a name the tables do not have.
	// Each such name is logged once.
	Event(name string) *Event
	// Take gives one of an event's variations, not the one it gave last.
	Take(e *Event) *synth.Sound
	// Recipe gives a recipe's variation 0: a bed, a stem of music.
	Recipe(name string) *synth.Sound
	// Line gives a spoken line by its speaker and ID (docs/speech.md).
	Line(who, id string) *synth.Sound
}

// Lines reads a spoken line's file into samples. cmd/internal/sound gives
// it, because raylib reads the MP3s. nil is a game with no spoken lines.
type Lines func(who, id string) (*synth.Sound, error)

// Cue is something that happened and may be heard. Game code gives one to
// the director; it never speaks to the mixer.
type Cue struct {
	Event string
	Pos   [3]float64
	// Delay is how long from now it starts, in seconds: for a moment the
	// server has stamped (the game's sclock), so that sound and picture
	// meet. A cue whose moment is more than Late seconds gone is dropped.
	Delay       float64
	Gain, Speed float64 // 0 means 1
}

// Late is how old a moment may be and still be heard. Older ones are what
// a game hears about when it joins.
const Late = 0.25

// Cues is what game code may ask of the director.
type Cues interface {
	Cue(Cue) Handle
	Move(h Handle, pos [3]float64)
	End(h Handle, over float64)
	// Say speaks a line at a place. The words are on the screen in any
	// case.
	Say(who, id string, pos [3]float64) Handle
}

// Silent is a director that plays nothing: tests, pictures, benches and a
// computer with no sound.
type Silent struct{}

func (Silent) Cue(Cue) Handle                            { return 0 }
func (Silent) Move(Handle, [3]float64)                   {}
func (Silent) End(Handle, float64)                       {}
func (Silent) Say(who, id string, pos [3]float64) Handle { return 0 }

var _ Cues = Silent{}
