package main

import (
	"errors"
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/cmd/internal/impact"
	"github.com/TysonLabs/emberkeep/internal/combat"
	"github.com/TysonLabs/emberkeep/internal/progress"
)

// The ability effects of data/effects/abilities.json (#355), each played
// again and again on the stage as the game plays it: a shot flies from
// the character to the dummy, a circle lies round the dummy, the boss's
// glow wraps the dummy. Their speeds, sizes and lives are the weapons'
// own (data/weapons/weapons.json). -vfx NAME shows one; -data reloads
// abilities.json while the window is open.

// abilityShow is one ability effect -vfx can show.
type abilityShow struct {
	name    string // its -vfx name
	ability string // its name in abilities.json
	about   string
}

// abilityShows are the ability effects, in the order -vfx lists them.
var abilityShows = []abilityShow{
	{"arrow", "arrow", "the Bow's arrow: its ribbon of cool white light and motes in flight, and its pop where it hits the dummy"},
	{"bow-draw", "bow_draw", "the Bow's full draw: a little star of light at the nock"},
	{"rain-of-arrows", "rain_of_arrows", "Rain of Arrows: streaks of light fall on the dummy's circle, each landing in a puff of cream and gold"},
	{"fire-bolt", "fire_bolt", "the Fire Staff's Fire Bolt: its ribbon, embers and glowing head in flight, and its pop where it hits the dummy"},
	{"burning-ground", "burning_ground", "Burning Ground: a gold rune circle round the dummy, golden flames and rising embers, for its whole life"},
	{"ember-wave", "ember_wave", "the Ember Censer's Ember Wave: a crescent of gold light that sweeps through the dummy, with embers that drift up"},
	{"ring-of-embers", "ring_of_embers", "Ring of Embers: a sky-blue rune circle in front of the character, with sky motes that rise, for its whole life"},
	{"weak-glow", "weak_glow", "the Nature Elemental's weak glow, shown on the dummy: a gold rune circle, gold light rising round it and its core shining"},
	{"double-spark", "double_spark", "the ×2 spark of a blow in the weak glow, shown on the dummy: a gold star burst, twice a playing"},
	{"level-up", "level_up", "a level gained, on the character: a flash of gold light, a gold ring at the feet and gold motes rising round them"},
}

func init() {
	for _, a := range abilityShows {
		registerEffect(effect{name: a.name, motion: "stand", effects: true, ability: a.ability, about: a.about})
	}
}

// Where the ability effects play on the stage: shots leave from in front
// of the character's chest, toward the dummy.
var (
	shotFrom = [3]float64{0.6, 1.4, 0}
	shotDir  = [3]float64{1, 0, 0}
	nockAt   = [3]float64{0.8, 1.3, 0.3}
)

// Moments of a playing, in seconds.
const (
	shotLeaves  = 0.3  // a shot leaves
	arrowLinger = 0.15 // an arrow is seen where it hit, as in the game
	boltLinger  = 0.35 // a fire bolt's pop plays where it hit, as in the game
	spotFrom    = 0.2  // a circle is placed
	drawFull    = 0.4  // the draw is full
	drawGlint   = 0.35 // and glints this long
	sparkTime   = 0.35 // a ×2 spark shows this long
	levelUpTime = 1.4  // a level-up burst lasts this long, as levelBurstTime in the game
)

// sparkAt are the moments of a playing each ×2 spark bursts.
var sparkAt = []float64{0.4, 1.4}

// abilityLoop gives how long one playing of an ability effect lasts.
func abilityLoop(ability string) float64 {
	switch ability {
	case "rain_of_arrows", "burning_ground", "ring_of_embers":
		return spotFrom + spotOf(ability).Seconds + 0.8
	case "ember_wave":
		s := shotOf(progress.EmberCenser)
		return shotLeaves + s.Range/s.Speed + 0.6
	case "weak_glow":
		return 3
	case "double_spark", "bow_draw":
		return 2
	case "level_up":
		return 2.5
	}
	return 1.5
}

// shotOf gives a family's basic shot, as the weapons file has it.
func shotOf(f progress.Family) combat.Shot {
	if w := combat.Of(f); w != nil && w.Basic.Shot != nil {
		return *w.Basic.Shot
	}
	return combat.Shot{Speed: 30, Range: 12, Width: 1}
}

// spotOf gives the circle an ability's skill places, as the weapons file
// has it.
func spotOf(ability string) combat.Spot {
	f := map[string]progress.Family{"rain_of_arrows": progress.Bow, "burning_ground": progress.FireStaff, "ring_of_embers": progress.EmberCenser}[ability]
	if w := combat.Of(f); w != nil {
		for _, s := range w.Skills {
			if s.Spot != nil {
				return *s.Spot
			}
		}
	}
	return combat.Spot{Radius: 2.5, Seconds: 2}
}

// stagedRun is one run of an ability effect at a moment: where it is,
// and whether it has just hit.
type stagedRun struct {
	id  int
	at  impact.Anchor
	hit bool
}

// shotShown is the arrow drawn on the stage at a moment, if any.
type shotShown struct {
	at [3]float64
	on bool
}

// abilityStage gives the runs of an ability effect at time t of playing
// n, and the arrow to draw. It depends on nothing else, so any moment of
// the time line is the same however it was reached.
func abilityStage(ability string, t float64, n int) ([]stagedRun, shotShown) {
	switch ability {
	case "arrow", "fire_bolt", "ember_wave":
		f := map[string]progress.Family{"arrow": progress.Bow, "fire_bolt": progress.FireStaff, "ember_wave": progress.EmberCenser}[ability]
		s := shotOf(f)
		gone := (t - shotLeaves) * s.Speed
		if gone < 0 {
			return nil, shotShown{}
		}
		end, linger, hits := s.Range, 0.0, ability != "ember_wave"
		if hits {
			end = dummyAt[0] - 0.25 - shotFrom[0] // its front face
			linger = arrowLinger
			if ability == "fire_bolt" {
				linger = boltLinger
			}
		}
		stopped := gone >= end
		if stopped && (!hits || (gone-end)/s.Speed > linger) {
			return nil, shotShown{} // gone: the run ends
		}
		gone = math.Min(gone, end)
		at := [3]float64{shotFrom[0] + shotDir[0]*gone, shotFrom[1], shotFrom[2] + shotDir[2]*gone}
		run := stagedRun{id: n, at: impact.Anchor{At: at, Dir: shotDir, Width: s.Width}, hit: stopped}
		return []stagedRun{run}, shotShown{at: at, on: ability == "arrow"}
	case "rain_of_arrows", "burning_ground", "ring_of_embers":
		sp := spotOf(ability)
		age := t - spotFrom
		if age < 0 || age >= sp.Seconds {
			return nil, shotShown{}
		}
		at := dummyAt
		if ability == "ring_of_embers" {
			at = [3]float64{1.5, 0, 0} // a healing circle round the character's front, so first person sees it too
		}
		return []stagedRun{{id: n, at: impact.Anchor{At: at, Radius: sp.Radius, Age: age, Life: sp.Seconds}}}, shotShown{}
	case "weak_glow":
		core := [3]float64{dummyAt[0] - 0.3, 1.2, dummyAt[2]}
		return []stagedRun{{id: n, at: impact.Anchor{At: [3]float64{dummyAt[0], 0.9, dummyAt[2]}, Radius: 0.75,
			Tip: core, Hand: core, Sockets: true, Age: t, Life: abilityLoop(ability)}}}, shotShown{}
	case "double_spark":
		var out []stagedRun
		for k, from := range sparkAt {
			if t >= from && t < from+sparkTime {
				out = append(out, stagedRun{id: n*len(sparkAt) + k, at: impact.Anchor{At: [3]float64{dummyAt[0], 1.1, dummyAt[2]}, Radius: 0.6}})
			}
		}
		return out, shotShown{}
	case "level_up":
		if t < levelUpTime {
			return []stagedRun{{id: n, at: impact.Anchor{At: [3]float64{0, 0, 0}, Radius: 1, Age: t, Life: levelUpTime}}}, shotShown{}
		}
	case "bow_draw":
		if t >= drawFull && t < drawFull+drawGlint {
			return []stagedRun{{id: n, at: impact.Anchor{At: nockAt, Tip: nockAt, Hand: nockAt, Sockets: true}}}, shotShown{}
		}
	}
	return nil, shotShown{}
}

// stageAbility tells a moment's effects where the ability's runs are at
// a time on the clip, as the game does each frame: each run, a hit, and
// the end of those not told of.
func (p preview) stageAbility(mo *moment, at float64) {
	if p.ability == "" {
		return
	}
	loop := abilityLoop(p.ability)
	n := int(math.Floor(at/loop + nearly))
	runs, shown := abilityStage(p.ability, at-float64(n)*loop, n)
	for _, r := range runs {
		k := impact.AbilityKey{Ability: p.ability, ID: r.id}
		mo.thrown.Track(k, r.at)
		if r.hit {
			mo.thrown.Strike(k, r.at.At)
		}
	}
	mo.thrown.Sweep()
	mo.shot = shown
}

// drawArrow draws the arrow on the stage, as the game does: its shaft,
// tip and feathers.
func drawArrow(s shotShown) {
	if !s.on {
		return
	}
	v := func(p [3]float64) rl.Vector3 { return rl.NewVector3(float32(p[0]), float32(p[1]), float32(p[2])) }
	back := [3]float64{s.at[0] - shotDir[0]*1.1, s.at[1], s.at[2] - shotDir[2]*1.1}
	rl.DrawCylinderEx(v(back), v(s.at), 0.05, 0.05, 6, rl.NewColor(0x9A, 0x6A, 0x3E, 255))
	rl.DrawSphere(v(s.at), 0.08, rl.NewColor(0xF2, 0xEC, 0xDC, 255))
}

// sheetAt is each ability effect's clearest moment, for -vfx-sheet: in
// flight, at its hit, or with its circle full, in ms of a playing.
var sheetAt = map[string]float64{
	"arrow": 0.36, "bow_draw": 0.5, "rain_of_arrows": 1.0, "fire_bolt": 0.36, "burning_ground": 1.2,
	"ember_wave": 0.5, "ring_of_embers": 1.4, "weak_glow": 1.5, "double_spark": 0.5,
	"level_up": 0.35,
}

// vfxSheetShots gives -vfx-sheet's pictures: each ability effect at its
// clearest moment, in third person and then in first person.
func vfxSheetShots() []shot {
	var out []shot
	for _, a := range abilityShows {
		t := sheetAt[a.ability]
		for _, view := range []int{thirdView, firstView} {
			out = append(out, shot{t: t, ability: a.ability, view: view,
				label: fmt.Sprintf("%s, %s, %d ms", a.name, viewNames[view], int(math.Round(t*1000)))})
		}
	}
	return out
}

// vfxSheetTitle is -vfx-sheet's title.
func vfxSheetTitle() string {
	return fmt.Sprintf("The ability effects of abilities.json, %s effects", impact.CurrentQuality())
}

// checkVFXSheet refuses what -vfx-sheet does not go with: it picks the
// effects, the moments and the views itself, and saves its own picture.
func checkVFXSheet(given func(string) bool) error {
	for _, o := range []string{"vfx", "move", "motion", "at", "snap", "out", "frames-out", "view", "cam", "check", "list"} {
		if given(o) {
			return errors.New("-vfx-sheet picks the effects, moments and views itself: leave out -" + o)
		}
	}
	return nil
}
