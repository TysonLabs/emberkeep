package impact

import (
	"fmt"
	"io/fs"
	"maps"
	"math"
	"path"
	"slices"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/TysonLabs/emberkeep/data"
	"github.com/TysonLabs/emberkeep/internal/creature"
)

// The effects and cues that a creature's clip starts at a bone (#557,
// docs/animation.md, "Effects and cues at a bone"). They are the ability
// effects' own emitters and motes: a burst is what an effect makes at one
// moment, at one place, and nothing after it. It never draws on the
// ground, so it cannot be taken for the telegraph of a hit.

// burstRadius stands for the circle of an effect whose motes start in
// one, in blocks.
const burstRadius = 1.0

// cueReach is how far from its bone the light of a cue may reach, in
// blocks: a cue is on the body, not round it.
const cueReach = 1.5

// Set by readyBoneEffects: the emitters of each burst, by its name.
var (
	burstUses = map[string][]*abilityEmitter{}
	cueUses   = map[string][]*abilityEmitter{}
)

// readyBoneEffects makes ready the bursts of the files in use. A
// creature's own effect comes before a weapon's of the same name.
func readyBoneEffects() {
	burstUses, cueUses = map[string][]*abilityEmitter{}, map[string][]*abilityEmitter{}
	for name, ems := range abilityUses {
		burstUses[name] = burstOf(ems, abilityHits[name])
	}
	for name, a := range tunedAbilities.Creatures {
		burstUses[name] = burstOf(readyEmitters(a), whenCastStart)
	}
	for name, a := range tunedAbilities.Cues {
		cueUses[name] = burstOf(readyEmitters(a), whenCastStart)
	}
}

// burstOf gives the emitters of an effect that a burst fires: those that
// fire once at its hit, in the air, at any level.
func burstOf(ems []*abilityEmitter, hit string) []*abilityEmitter {
	var out []*abilityEmitter
	for _, em := range ems {
		if em.when == hit && !onGround(em.kind) && em.fromLevel <= 1 {
			out = append(out, em)
		}
	}
	return out
}

// BurstLife bounds the lifetime of a burst in seconds, including motes
// started when its first motes end. Followers cannot have followers.
func BurstLife(field, name string) float64 {
	uses := burstUses[name]
	if field == "cue" {
		uses = cueUses[name]
	}
	var life float64
	for _, em := range uses {
		life = max(life, em.life[1])
		for _, f := range em.followers {
			life = max(life, em.life[1]+f.life[1])
		}
	}
	return life
}

// Burst shows a clip's effect (vfx) or cue at a place, once: field is
// which of the two it is, and dir the way the bone points. It stays where
// it starts. The same seed scatters it the same. An effect or a cue the
// files in use do not have shows nothing.
//
// A bone is inside the body, which would hide a small light there: it is
// drawn clear blocks nearer the eye than it is, at the same place in the
// picture.
func (e *Effects) Burst(field, name string, seed uint32, at, dir [3]float64, clear float64) {
	e.BurstFor(0, field, name, seed, at, dir, clear)
}

// StopBursts removes the bursts attached to one creature.
func (e *Effects) StopBursts(id int) {
	if id != 0 {
		e.motes = slices.DeleteFunc(e.motes, func(m mote) bool { return m.burst && m.key.ID == id })
	}
}

// BurstFor makes a burst that can be removed when its creature goes.
func (e *Effects) BurstFor(id int, field, name string, seed uint32, at, dir [3]float64, clear float64) {
	uses := burstUses[name]
	if field == "cue" {
		uses = cueUses[name]
	}
	a := Anchor{At: at, Dir: dir, Radius: burstRadius, Tip: at, Hand: at, Sockets: true, Level: 1}
	run := &abilityRun{key: AbilityKey{Ability: name, ID: id}, now: a, was: a, r: rng{s: seed}, burst: true, clear: clear}
	for _, em := range uses {
		e.fire(run, em, at)
	}
}

// ClearOf gives how far a burst at a creature's bone is drawn towards the
// eye, for a creature so high: past the parts round the bone.
func ClearOf(high float64) float64 { return 0.6 * high }

// GroundClear is the same for a burst on an attack's ground, where the
// keeper it is aimed at stands: past their body.
const GroundClear = 1.7

// towardsEye moves a mote towards the eye by up to clear blocks, and makes
// it smaller, so it covers the same part of the picture.
func towardsEye(l MoteLook, eye rl.Vector3, clear float64) MoteLook {
	to := [3]float64{float64(eye.X) - l.Pos[0], float64(eye.Y) - l.Pos[1], float64(eye.Z) - l.Pos[2]}
	far := math.Hypot(math.Hypot(to[0], to[1]), to[2])
	if far <= 0 {
		return l
	}
	share := math.Min(clear/far, 0.5)
	for i := range to {
		l.Pos[i] += to[i] * share
		l.Vel[i] *= 1 - share // a streak's length
	}
	l.Size *= 1 - share
	return l
}

// ClipEffects are the names a creature's clip may give a vfx and a cue.
type ClipEffects struct{ VFX, Cues []string }

// ReadClipEffects gives the names that the effect files of a data folder
// have, with the built-in file for each one the folder does not have.
func ReadClipEffects(dir fs.FS) (ClipEffects, error) {
	read := func(name string) ([]byte, error) {
		if b, err := fs.ReadFile(dir, name); err == nil {
			return b, nil
		}
		return fs.ReadFile(data.Effects, name)
	}
	b, err := read("effects/abilities.json")
	if err != nil {
		return ClipEffects{}, err
	}
	f, err := ReadAbilities("effects/abilities.json", b)
	if err != nil {
		return ClipEffects{}, err
	}
	return ClipEffectsOf(f, read)
}

// ClipEffectsOf gives the names that an abilities.json and the weapons' own
// effect files have. weapon reads one of those, by its built-in name.
func ClipEffectsOf(f AbilitiesFile, weapon func(name string) ([]byte, error)) (ClipEffects, error) {
	all := maps.Clone(f.Abilities)
	if all == nil {
		all = map[string]AbilityFile{}
	}
	weapons, err := fs.Glob(data.Effects, "effects/"+weaponsDir+"*.json")
	if err != nil {
		return ClipEffects{}, err
	}
	for _, name := range weapons {
		b, err := weapon(name)
		if err != nil {
			return ClipEffects{}, err
		}
		w, err := ReadWeaponEffects(name, strings.TrimSuffix(path.Base(name), ".json"), b)
		if err != nil {
			return ClipEffects{}, err
		}
		for n, a := range w.Abilities {
			all[n] = a.AbilityFile
		}
	}
	var out ClipEffects
	for name, a := range all {
		if len(burstOf(readyEmitters(a), hitMoment(a))) > 0 {
			out.VFX = append(out.VFX, name)
		}
	}
	for name := range f.Creatures {
		if !slices.Contains(out.VFX, name) {
			out.VFX = append(out.VFX, name)
		}
	}
	slices.Sort(out.VFX)
	out.Cues = slices.Sorted(maps.Keys(f.Cues))
	return out, nil
}

// checkBoneEffects checks the creatures' own effects and the cues.
func checkBoneEffects(f *AbilitiesFile) []string {
	var problems []string
	say := func(format string, a ...any) { problems = append(problems, fmt.Sprintf(format, a...)) }
	for name := range f.Creatures {
		if slices.Contains(AbilityNames, name) {
			say("creatures.%s is a name abilities has", name)
		}
	}
	for name := range f.Cues {
		if !slices.Contains(creature.CueNames, name) {
			say("cues has %q: the cues are %s", name, strings.Join(creature.CueNames, ", "))
		}
	}
	for _, part := range []struct {
		name    string
		effects map[string]AbilityFile
	}{{"creatures", f.Creatures}, {"cues", f.Cues}} {
		for name, a := range part.effects {
			n := part.name + "." + name
			if a.Weapon != "" || a.Ground != nil {
				say("%s: weapon and ground are for an ability", n)
			}
			// The emitters are checked as an ability's, at a socket.
			plain := AbilityFile{Emitters: slices.Clone(a.Emitters)}
			starts := false
			for i := range plain.Emitters {
				e := &plain.Emitters[i]
				en := fmt.Sprintf("%s.emitters[%d]", n, i+1)
				starts = starts || e.When == whenCastStart
				switch {
				case e.When == whenAfter:
				case e.When != whenCastStart || e.Attach != "socket" || e.Socket != "bone":
					say("%s: it fires once at the bone, or after another: attach socket, socket bone, when cast_start", en)
				default:
					e.Socket = "hand"
				}
				if onGround(e.Kind) || e.Kind == kindRibbon || e.Kind == kindDecal {
					say("%s.kind is %q: an effect at a bone is in the air, so it never looks like the ground of a hit", en, e.Kind)
				}
				if e.FromLevel != 0 {
					say("%s.from_level: a creature has no weapon's level", en)
				}
				if part.name == "cues" {
					if e.Flash || e.When == whenAfter {
						say("%s: a cue is one small light: no flash, and nothing after it", en)
					}
					if r := reachOf(e); r > cueReach {
						say("%s reaches %.2f blocks from the bone: a cue reaches at most %v", en, r, cueReach)
					}
				}
			}
			if !starts {
				say("%s has no emitter that fires at cast_start", n)
			}
			problems = append(problems, checkEffect(n, plain, EnemySide)...)
		}
	}
	return problems
}

// reachOf gives the farthest the light of one of an emitter's motes can
// be from where the emitter is, in blocks.
func reachOf(e *AbilityEmitterFile) float64 {
	life := e.LifeMS[1] / 1000
	size := 0.0
	if len(e.SizeBlocks) > 0 {
		size = slices.Max(e.SizeBlocks) / 2 * math.Max(1, math.Max(e.GlowSize, e.Stretch))
	}
	lift := 0.0
	for _, l := range e.LiftBlocks {
		lift = math.Max(lift, math.Abs(l))
	}
	return e.JitterBlocks + lift + e.SpeedBlocksS[1]*life + math.Abs(e.RiseBlocksS2)*life*life/2 + size + e.SwayBlocks
}
