package main

import (
	"math"
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/sound"
	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/audio"
	"github.com/TysonLabs/emberkeep/internal/soundstage"
	"github.com/TysonLabs/emberkeep/internal/synth"
)

// The sound director (docs/audio.md, "The director"): it watches the game
// and tells internal/soundstage what is heard. Nothing in the game waits
// for it or reads it, and a game without one is silent: a picture, a bench
// and a test have g.snd nil, and every method of a nil *director does
// nothing.
//
//	audio_director.go  the start, the frame, and what the others share
//	audio_body.go      the keepers' bodies: steps, jumps, water, blows
//	audio_fight.go     skills in the world, creatures, bosses, the mood
//	audio_twists.go    Twists, masteries and the shared skill parts
//	audio_quests.go    quests, talks and charms
//	audio_together.go  mixes, the lantern, the Old Keeper, Echoes, the Codex
//	audio_events.go    what the server says, and what the player asks of it
//	audio_places.go    zones, walls, fires and water, the Keep, animals
//	loot_drops.go      the sounds of loot on the ground (#604, #607)
//	audio_menus.go     the menus and the settings
//	audio_voices.go    the spoken lines of the talks
//	audio_answers.go   the answers of a talk, read aloud

// sounder is what the director plays on: a soundstage.Stage, or a test's
// list of what it was told.
type sounder interface {
	audio.Cues
	Has(event string) bool
	Loop(key, event string, pos [3]float64, gain float64)
	Speak(who, id string, pos [3]float64) (h audio.Handle, seconds float64)
	Fetch(who, id string)
	Frame(dt float64, sc soundstage.Scene)
	Clear(over float64)
}

type director struct {
	out    sounder
	player *sound.Player // nil in a test
	rnd    *rand.Rand

	ears  [3]float64
	was   float64 // the server's time in the last frame
	first bool    // nothing was seen yet: what is there now is not news

	bodies map[int]*bodySound
	beasts map[int]*beastSound
	shows  map[showKey]*showSound
	fought float64 // the server's time a fight was last seen
	won    float64 // until when it is won, on the game's clock
	boss   int     // the boss whose music and words began
	phase  int

	aimed    aimedBlock
	built    string        // what was built in this frame, so one edit is one sound
	cells    []changedCell // blocks others changed since the last frame
	hand     handSeen
	menus    menusSeen
	achieved int
	reached  int     // how often a waypoint was reached
	answer   float64 // when the player last answered in a talk, on the game's clock
	// quietUntil is until when changed blocks are of the player's own edit, on
	// the clock of the game.
	quietUntil float64

	places      placesHeard
	lasting     lastingHeard // quest_lasting.go
	dragonHeard              // quest_dragon.go
	parts       partsHeard   // audio_twists.go

	together togetherHeard // audio_together.go
	laters   laterHeard    // audio_later.go
	voice    voiceHeard    // audio_voices.go
	read     answerHeard   // audio_answers.go
	loots    lootHeard     // loot_drops.go
}

// startSound opens the loudspeaker and gives the director of a game that is
// played. The window must be open. On a computer with no sound it still
// gives one, which plays nothing.
func startSound() *director {
	t := audio.Built()
	p := sound.Start(t, synth.New(t.Recipes), sound.Speech(data.Audio), glog.Printf)
	d := newDirector(soundstage.New(p.Mixer, p.Library, t, rand.Uint64()))
	d.player = p
	return d
}

func newDirector(out sounder) *director {
	d := &director{out: out, rnd: rand.New(rand.NewPCG(rand.Uint64(), 1))}
	d.forget()
	return d
}

// audible says false when the game looked for an audio device as it started
// and found none.
func (d *director) audible() bool { return d == nil || d.player == nil || d.player.Heard() }

// stop closes the loudspeaker as the game ends.
func (d *director) stop() {
	if d == nil || d.player == nil {
		return
	}
	d.player.Stop()
	if l := d.player.Load(); l.Late > 0 {
		glog.Printf("sound: %d blocks were late; the mixer took %.0f%% of its time as a rule, %.0f%% at worst", l.Late, 100*l.Usual, 100*l.Worst)
	}
}

// forget lets go of all that was seen of a world: what the next frame sees
// is there already, and makes no sound by being there.
func (d *director) forget() {
	d.first = true
	d.bodies, d.beasts, d.shows = map[int]*bodySound{}, map[int]*beastSound{}, map[showKey]*showSound{}
	d.cells, d.fought, d.won, d.boss, d.phase = nil, math.Inf(-1), 0, 0, 0
	d.places.leave()
	// Arriving beside a lasting thing is not walking past it. Forget any
	// notes still queued in the old world, and wait until the keeper leaves
	// before either of the new world's proximity sounds may begin.
	d.lasting = lastingHeard{bell: true, wind: true}
	d.parts, d.together, d.laters, d.voice, d.read = partsHeard{}, togetherHeard{}, laterHeard{}, voiceHeard{}, answerHeard{}
	d.loots = lootHeard{}
}

// frame is one frame of sound. shots are the shots and circles as drawn,
// sc has the animals, and ready says the world is there to be seen.
func (d *director) frame(g *game, sc *scene, shots volley, ready bool, dt float64) {
	if d == nil {
		return
	}
	if d.player != nil {
		g.settings.Sound.tune(d.player.Mixer, rl.IsWindowFocused())
	}
	d.hear(g, sc, shots, ready, dt)
}

// hear is frame without the window.
func (d *director) hear(g *game, sc *scene, shots volley, ready bool, dt float64) {
	d.menuSounds(g, sc)
	if !ready || g.busy() {
		d.built, d.cells = "", nil
		d.hush()
		mood := "menu" // the theme, while the land is read
		if ready {
			mood = "calm" // on the way to another world: with no zone, nothing
		}
		d.out.Frame(dt, soundstage.Scene{Ears: d.ears, Mood: mood})
		return
	}
	now := g.sclock.server(g.now())
	if d.first {
		d.was = now
	}
	d.ears = d.head(g)
	d.voiceSounds(g, dt)
	d.answerSounds(g, dt)
	d.waypointSounds(g)
	d.bodySounds(g, dt)
	d.beastSounds(g, now, dt)
	d.showSounds(g, shots)
	d.partsOver(now)
	d.lastsOver(g, now)
	d.togetherSounds(g, now)
	d.bossSounds(g, now)
	d.buildSounds(g)
	where := d.placeSounds(g, sc, dt)
	d.out.Frame(dt, soundstage.Scene{
		Ears: d.ears, Yaw: float64(g.cam.Yaw), Under: underAt(g, d.ears),
		Zones: where, Hour: g.hour(), Mood: d.mood(g, now),
		Muffle: d.places.muffle(g.valley),
	})
	// Stage.Cue checks range against the ears set by Frame, even on arrival.
	d.lootSounds(g, sc)
	d.was, d.first = now, false
}

// head is where the ears are: the character's own head in both views, and
// the camera while it flies free.
func (d *director) head(g *game) [3]float64 {
	if g.flying {
		return [3]float64{float64(g.cam.X), float64(g.cam.Y), float64(g.cam.Z)}
	}
	return g.eye
}

// underAt says whether a point is under water.
func underAt(g *game, p [3]float64) bool {
	y := math.Floor(p[1])
	return p[1]-y < g.valley.WaterHeight(int(math.Floor(p[0])), int(y), int(math.Floor(p[2])))
}

// cue plays an event at a place, now.
func (d *director) cue(event string, pos [3]float64) audio.Handle {
	return d.out.Cue(audio.Cue{Event: event, Pos: pos})
}

// stamped plays an event of a moment the server named. One long gone is
// not heard (audio.Late).
func (d *director) stamped(g *game, event string, pos [3]float64, at float64) audio.Handle {
	return d.out.Cue(audio.Cue{Event: event, Pos: pos, Delay: g.sclock.local(at) - g.now()})
}

// here plays an event that is the player's own, or has no place.
func (d *director) here(event string) audio.Handle { return d.cue(event, d.ears) }

// passed says whether the server's time went past a moment in this frame.
func (d *director) passed(at, now float64) bool { return d.was < at && at <= now }

// up gives a point some blocks over another.
func up(p [3]float64, by float64) [3]float64 { return [3]float64{p[0], p[1] + by, p[2]} }

// of gives where a keeper stands, and whether the game knows them.
func (d *director) of(g *game, who int) ([3]float64, bool) {
	if who == me {
		return g.player.Pos, true
	}
	if o := g.others[who]; o != nil {
		return o.shown, true
	}
	return [3]float64{}, false
}

// enters is the player coming into another world: all of the old one stops.
func (d *director) enters() {
	d.out.Clear(0.4)
	d.forget()
}
